package cli

import (
	"bytes"
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/dVoo/reqmd/internal/exporter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/workspace"

	"github.com/spf13/cobra"
)

// defaultPageCacheBytes bounds the rendered-page cache. A paginated page is a
// few hundred kilobytes, so this holds a working set of pages without ever
// competing with the graph for memory.
const defaultPageCacheBytes = 256 << 20

// staleBodyWait is the §3.6 torn-read budget: how long a request waits for the
// in-flight snapshot publish before giving up on a document's prose.
const staleBodyWait = 2 * time.Second

func newServeCmd() *cobra.Command {
	var (
		addr         string
		debounce     time.Duration
		headless     bool
		noOpen       bool
		resultsPaths []string
	)

	cmd := &cobra.Command{
		Use:   "serve <root>",
		Short: "Watch requirements and serve live-reloading HTML",
		Long: `Watch a requirements directory tree and serve a live-reloading
HTML preview via HTTP.

The root URL serves the project home (catalog, project-wide health, exception
queues, and cross-document search); each document has Document, Table, Trace,
and Coverage views. The browser auto-reloads via Server-Sent Events (SSE).

serve keeps the whole tree resident and re-checks it incrementally on every
save, running the same passes as ` + "`reqmd check`" + ` (schema validation, trace
graph, coverage) and reporting the error and warning counts per cycle. Pages are
rendered on demand from that graph as raw HTML with no further indexing step, so
an edit republishes a snapshot instead of rebuilding a second in-memory model.
Nobody keeps a whole-tree title map or per-requirement link map around: trace
labels and deep links are graph lookups, and a document's Markdown is read (and
hash-checked against the snapshot) only when one of its pages is requested.

On a tree above 25,000 requirements documents paginate at 1,000 requirements a
page (?page=N), and the project home searches through /api/search instead of
embedding the requirement index.

The served preview always contains the whole tree: serve takes no attribute
scoping flags. Narrowing happens in the viewer, whose toolbar and URL state
scope the rendered tables, trace, and coverage views client-side.

With --results, verification results (CTRF or manual) are loaded and
rendered as verdict badges on measure cards. Result file changes also
trigger a re-check.

Use --headless for terminal-only re-check output without the HTTP server.`,
		Example: `  reqmd serve spec/
  reqmd serve spec/ --addr :9090
  reqmd serve spec/ --headless
  reqmd serve spec/ --results tests/ --results ci/ctrf.json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runServe(args[0], addr, debounce, headless, noOpen, resultsPaths)
		},
	}

	cmd.Flags().StringVar(&addr, "addr", "localhost:8080", "HTTP server address")
	cmd.Flags().DurationVar(&debounce, "debounce", 500*time.Millisecond, "Debounce window for file events")
	cmd.Flags().BoolVar(&headless, "headless", false, "Terminal-only mode (no HTTP server)")
	cmd.Flags().StringArrayVar(&resultsPaths, "results", nil, "Load ephemeral verification results (CTRF .ctrf.json or manual-results dirs) and render verdict badges. Repeatable. Results paths are also watched for changes.")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "Do not open a browser on start")
	return cmd
}

func runServe(root string, addr string, debounce time.Duration, headless bool, noOpen bool, resultsPaths []string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolving root: %w", err)
	}
	if _, err := os.Stat(root); err != nil {
		return fmt.Errorf("root %s does not exist: %w", root, err)
	}

	// Resolve results paths to absolute and warn about missing ones.
	absResults := make([]string, 0, len(resultsPaths))
	for _, rp := range resultsPaths {
		abs, err := filepath.Abs(rp)
		if err != nil {
			return fmt.Errorf("resolving results path %s: %w", rp, err)
		}
		if _, err := os.Stat(abs); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: results path %s does not exist: %v\n", abs, err)
		}
		absResults = append(absResults, abs)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	srv, res, err := newServeData(root, absResults, headless)
	if err != nil {
		return fmt.Errorf("initial build: %w", err)
	}
	srv.addr = addr
	srv.logStatus("initial check", res)

	if !headless {
		if err := srv.startHTTP(ctx); err != nil {
			return err
		}
		if !noOpen {
			url := "http://" + addr
			if err := openBrowser(url); err != nil {
				fmt.Fprintf(os.Stderr, "Open browser at %s\n", url)
			}
		}
	} else {
		fmt.Fprintf(os.Stderr, "Watching %s... (headless mode)\n", root)
		fmt.Fprintf(os.Stderr, "Press Ctrl+C to stop\n")
	}

	return srv.watch(ctx, debounce)
}

// serveSnapshot is the immutable view a request renders from. It is replaced
// wholesale after every re-check, so a request never observes a half-patched
// graph, and it holds no per-requirement derived state: pages read the graph,
// and a document's prose is loaded (and hash-checked) on demand.
type serveSnapshot struct {
	graph      *graph.Graph
	docs       []model.Document
	boundaries map[string]exporter.DocBoundary
	// outPaths maps a document directory to its page-1 output file name.
	outPaths map[string]string
	// byOutPath maps an output file name to its graph document index.
	byOutPath map[string]uint32
	// files holds each document's .md files and the content hashes they had
	// when this snapshot was built.
	files map[string][]workspace.FileHash
	// rctx carries the document chain topology. The documents in docs hold no
	// requirement nodes, so its cross-document link map stays empty: links are
	// resolved from the graph.
	rctx  *exporter.RenderContext
	hooks exporter.RenderHooks
	reqs  int
}

// serveData holds shared state for the serve command.
type serveData struct {
	ws           *workspace.Workspace
	root         string
	addr         string
	resultsPaths []string
	cache        *pageCache
	sseClients   map[chan struct{}]struct{}
	snap         *serveSnapshot
	mu           sync.RWMutex
	sseMu        sync.Mutex
	headless     bool
	liveReload   bool
	staleWait    time.Duration
	hooks        exporter.RenderHooks
}

// newServeData opens the resident workspace and builds the render snapshot.
func newServeData(root string, resultsPaths []string, headless bool) (*serveData, workspace.Result, error) {
	// Bodies stay on disk: a page loads its own document's Markdown on demand.
	// Titles and source refs stay resident because search, trace-link labels and
	// queue notes read them from the graph.
	ws, res, err := workspace.Open(workspace.Options{
		Root:           root,
		ResultsPaths:   resultsPaths,
		KeepBodies:     false,
		KeepTitles:     true,
		KeepSourceRefs: true,
	})
	if err != nil {
		return nil, res, err
	}
	s := &serveData{
		ws:           ws,
		root:         root,
		resultsPaths: resultsPaths,
		cache:        newPageCache(defaultPageCacheBytes),
		headless:     headless,
		liveReload:   !headless,
		staleWait:    staleBodyWait,
		hooks: exporter.RenderHooks{
			// A serve page addresses its siblings by query only, keeping the base
			// URL of the page the reader is already on.
			PageURL:          func(_ string, page int) string { return fmt.Sprintf("?page=%d", page) },
			PageByRank:       true,
			LiveReloadScript: !headless,
		},
	}
	snap, err := s.buildSnapshot()
	if err != nil {
		return nil, res, err
	}
	s.snap = snap
	return s, res, nil
}

// buildSnapshot derives every rendering input from the workspace. It runs
// after the workspace's own re-check, so it never races a mutation.
//
// The graph's dense query state is filled on demand: its fill is a sync.Once and
// runs the verdict roll-ups inside it, so the first request pays it once and no
// concurrent reader can race it. Prewarming here would repeat a whole-node pass
// on every edit for a page nobody may be looking at.
func (s *serveData) buildSnapshot() (*serveSnapshot, error) {
	g := s.ws.Graph()

	docs := s.ws.Documents()
	rctx, err := exporter.NewRenderContext(docs, s.root)
	if err != nil {
		return nil, fmt.Errorf("building render context: %w", err)
	}
	outPaths := exporter.OutputPaths(docs)
	snap := &serveSnapshot{
		graph:      g,
		docs:       docs,
		boundaries: exporter.ComputeDocBoundaries(docs),
		outPaths:   outPaths,
		byOutPath:  make(map[string]uint32, len(docs)),
		files:      s.ws.FileHashes(),
		rctx:       rctx,
		hooks:      s.hooks,
	}
	for i, doc := range docs {
		snap.byOutPath[outPaths[doc.Path]] = uint32(i)
		snap.reqs += len(doc.Requirements())
	}
	// A body-less document reports no requirements, so the count comes from the
	// graph; that is also the number the pagination threshold compares against.
	snap.reqs = 0
	for i := range docs {
		snap.reqs += int(g.DocSummary(uint32(i)).Count)
	}
	if snap.hooks.Paginates(snap.reqs) {
		snap.hooks.SearchEndpoint = "/api/search"
	}
	snap.hooks.Graph = g
	snap.hooks.QueueHref = s.queueHref(snap)
	return snap, nil
}

// snapshot returns the current immutable view.
func (s *serveData) snapshot() *serveSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snap
}

// publish installs a new snapshot and drops every rendered page, which was
// rendered from the graph the new snapshot replaces.
func (s *serveData) publish(snap *serveSnapshot) {
	s.mu.Lock()
	s.snap = snap
	s.mu.Unlock()
	s.cache.reset()
}

// logStatus prints one cycle's check status.
func (s *serveData) logStatus(label string, res workspace.Result) {
	status := fmt.Sprintf("%d reqs, %d errors, %d warnings", res.Reqs, res.Errors, res.Warnings)
	if res.Errors == 0 && res.Warnings == 0 {
		status = "✅  " + status
	} else if res.Errors > 0 {
		status = "❌  " + status
	} else {
		status = "⚠  " + status
	}
	fmt.Fprintf(os.Stderr, "\r[%s] %s: %s (%s)\n", time.Now().Format("15:04:05"), label, status, formatMS(res.Duration))
}

// startHTTP starts the preview server.
func (s *serveData) startHTTP(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/events", s.sseHandler)
	mux.HandleFunc("/api/search", s.searchHandler)
	mux.HandleFunc("/", s.fileHandler)

	httpSrv := &http.Server{
		Addr:              s.addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		// Shutdown must outlive the canceled parent, so derive a context that
		// ignores the parent's cancellation.
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()
	go func() {
		fmt.Fprintf(os.Stderr, "Serving at http://%s\n", s.addr)
		fmt.Fprintf(os.Stderr, "Press Ctrl+C to stop\n")
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "HTTP server error: %v\n", err)
		}
	}()
	return nil
}

// watch applies change batches until Ctrl-C, notifying the browser after every
// successful re-check.
func (s *serveData) watch(ctx context.Context, debounce time.Duration) error {
	changes, err := workspace.Watch(ctx, workspace.WatchOptions{
		Root:         s.root,
		ResultsPaths: s.resultsPaths,
		Debounce:     debounce,
		Logf: func(format string, args ...any) {
			fmt.Fprintf(os.Stderr, "[%s] %s\n", time.Now().Format("15:04:05"), fmt.Sprintf(format, args...))
		},
	})
	if err != nil {
		return fmt.Errorf("watching %s: %w", s.root, err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case cs, ok := <-changes:
			if !ok {
				return nil
			}
			if err := s.apply(cs); err != nil {
				fmt.Fprintf(os.Stderr, "[%s] re-check error: %v\n", time.Now().Format("15:04:05"), err)
				continue
			}
		}
	}
}

// apply folds a change set into the workspace, publishes the snapshot behind it
// and tells the browser to reload. Rendering happens later, per request, so an
// edit never re-renders a page nobody is looking at.
func (s *serveData) apply(cs workspace.ChangeSet) error {
	res, err := s.ws.Apply(cs)
	if err != nil {
		return err
	}
	if res.Changed == 0 {
		return nil
	}
	snap, err := s.buildSnapshot()
	if err != nil {
		return err
	}
	s.publish(snap)

	s.logStatus(fmt.Sprintf("%d file(s) changed", res.Changed), res)
	s.notifyClients()
	return nil
}

// notifyClients signals every connected browser to reload.
func (s *serveData) notifyClients() {
	if s.headless {
		return
	}
	s.sseMu.Lock()
	defer s.sseMu.Unlock()
	for client := range s.sseClients {
		select {
		case client <- struct{}{}:
		default:
		}
	}
}

// openBrowser opens the given URL in the default system browser.
func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.CommandContext(context.Background(), "xdg-open", url)
	case "darwin":
		cmd = exec.CommandContext(context.Background(), "open", url)
	case "windows":
		cmd = exec.CommandContext(context.Background(), "rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return fmt.Errorf("unsupported platform %q to open browser", runtime.GOOS)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("opening browser: %w", err)
	}
	return nil
}

// sseHandler implements Server-Sent Events for live-reload.
func (s *serveData) sseHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	client := make(chan struct{}, 1)
	s.sseMu.Lock()
	if s.sseClients == nil {
		s.sseClients = make(map[chan struct{}]struct{})
	}
	s.sseClients[client] = struct{}{}
	s.sseMu.Unlock()

	defer func() {
		s.sseMu.Lock()
		delete(s.sseClients, client)
		s.sseMu.Unlock()
	}()

	// Send initial connected event
	_, _ = fmt.Fprintf(w, "event: connected\ndata: \n\n")
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-client:
			_, _ = fmt.Fprintf(w, "event: reload\ndata: \n\n")
			flusher.Flush()
		}
	}
}

// fileHandler serves rendered pages, rendering the requested one on demand.
func (s *serveData) fileHandler(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	body, err := s.page(name, pageNumber(r))
	if err != nil {
		if errors.Is(err, errStaleBodies) {
			w.Header().Set("Retry-After", "1")
			http.Error(w, "requirements changed while rendering; retry", http.StatusServiceUnavailable)
			return
		}
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(body)
}

// pageNumber parses the ?page=N query. Anything unparsable is page 1, which is
// also what the renderer clamps.
func pageNumber(r *http.Request) int {
	n := 0
	if raw := r.URL.Query().Get("page"); raw != "" {
		_, _ = fmt.Sscanf(raw, "%d", &n)
	}
	if n < 1 {
		return 1
	}
	return n
}

// errStaleBodies reports that a document's Markdown no longer matches the
// snapshot's hashes, so rendering it would show prose newer than the graph.
var errStaleBodies = errors.New("document prose changed since the snapshot")

// page returns a page's bytes, rendering it at most once at a time.
//
// A hash mismatch means a re-check is in flight: the request waits for the new
// snapshot (up to staleWait), retries once against it, and reports 503 rather
// than render prose the graph does not describe.
func (s *serveData) page(name string, page int) ([]byte, error) {
	key := name
	if page > 1 {
		key = fmt.Sprintf("%s?page=%d", name, page)
	}
	for attempt := 0; ; attempt++ {
		snap := s.snapshot()
		body, err := s.cache.render(key, func() ([]byte, error) {
			return s.render(snap, name, page)
		})
		if err == nil {
			return body, nil
		}
		if !errors.Is(err, errStaleBodies) || attempt > 0 {
			return nil, err
		}
		if !s.waitForSnapshot(snap) {
			return nil, err
		}
	}
}

// waitForSnapshot waits up to staleWait for a newer snapshot to be published.
func (s *serveData) waitForSnapshot(old *serveSnapshot) bool {
	deadline := time.Now().Add(s.staleWait)
	for {
		if s.snapshot() != old {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// render renders one page of the current snapshot.
func (s *serveData) render(snap *serveSnapshot, name string, page int) ([]byte, error) {
	if name == "index.html" {
		return s.renderIndex(snap)
	}
	docIdx, ok := snap.byOutPath[name]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	return s.renderDoc(snap, docIdx, page)
}

// renderDoc renders one page of one document through the shared renderer.
func (s *serveData) renderDoc(snap *serveSnapshot, docIdx uint32, page int) ([]byte, error) {
	doc := snap.docs[docIdx]
	hooks := snap.hooks
	// The prose is not resident: the renderer asks for it, and the load verifies
	// every file hash against this snapshot first.
	hooks.LoadDocBodies = func(uint32) (model.Document, error) {
		return s.loadDocBodies(snap, docIdx)
	}
	chain := snap.rctx.BuildChainGraph(doc)
	// All pages are served at the HTTP root, so chain cards link by file name.
	exporter.BasenameChainGraph(&chain)

	var buf bytes.Buffer
	err := exporter.RenderDocPage(&buf, exporter.DocPageSpec{
		Analysis:    exporter.DocAnalysis(snap.graph, docIdx),
		Doc:         doc,
		DocIdx:      docIdx,
		Properties:  doc.Properties,
		Boundary:    snap.boundaries[doc.Path],
		Chain:       chain,
		ResolveLink: snap.resolveLink(docIdx, page),
		Slug:        exporter.DocSlug(snap.outPaths[doc.Path]),
		Page:        page,
		Hooks:       hooks,
	})
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// renderIndex renders the project home from the graph.
func (s *serveData) renderIndex(snap *serveSnapshot) ([]byte, error) {
	project := exporter.NewGraphProjectIndex(snap.graph, snap.docs, func(docPath string) string {
		return snap.outPaths[docPath]
	}, snap.hooks)
	var buf bytes.Buffer
	if err := exporter.RenderIndex(&buf, project); err != nil {
		return nil, fmt.Errorf("exporting project index: %w", err)
	}
	return buf.Bytes(), nil
}

// resolveLink maps a requirement ID to an href relative to the page being
// rendered, carrying the page a paginated document puts the requirement on.
func (snap *serveSnapshot) resolveLink(curDoc uint32, curPage int) func(string) string {
	return func(reqID string) string {
		idx, ok := snap.graph.LookupID(reqID)
		if !ok {
			return "#" + reqID
		}
		docIdx := snap.graph.DocIndex(idx)
		page := exporter.PageOf(snap.graph, idx, snap.hooks)
		if docIdx == curDoc && page == curPage {
			return "#" + reqID
		}
		return snap.docHref(docIdx, page) + "#" + reqID
	}
}

// docHref is a document's page-1 URL, or the given page's URL.
func (snap *serveSnapshot) docHref(docIdx uint32, page int) string {
	if int(docIdx) >= len(snap.docs) {
		return "#"
	}
	href := snap.outPaths[snap.docs[docIdx].Path]
	if page > 1 {
		href = fmt.Sprintf("%s?page=%d", href, page)
	}
	return href
}

// queueHref is the deep link a project-home queue item points at: the page that
// holds the requirement, keeping the queue's URL state.
func (s *serveData) queueHref(snap *serveSnapshot) func(docPath, reqID, query string) string {
	return func(docPath, reqID, query string) string {
		href := snap.outPaths[docPath]
		page := 1
		if idx, ok := snap.graph.LookupID(reqID); ok {
			page = exporter.PageOf(snap.graph, idx, snap.hooks)
		}
		if page > 1 {
			if query != "" {
				query += "&"
			}
			query += fmt.Sprintf("page=%d", page)
		}
		if query != "" {
			href += "?" + query
		}
		return href + "#" + reqID
	}
}

// loadDocBodies reads one document's Markdown and assembles its content tree.
// Every file is hashed first: a mismatch means the tree on disk is newer than
// the graph, so the caller must wait for the next snapshot instead of rendering
// mismatched content.
func (s *serveData) loadDocBodies(snap *serveSnapshot, docIdx uint32) (model.Document, error) {
	stub := snap.docs[docIdx]
	files := snap.files[stub.Path]
	if len(files) == 0 {
		// A document can hold a schema only (an umbrella directory whose files
		// live below it). It still has a page - the exporter writes one - so
		// render the empty stub instead of answering 404.
		stub.Nodes = nil
		stub.Meta = make(map[string]any)
		return stub, nil
	}
	doc := stub
	doc.Nodes = nil
	doc.Meta = make(map[string]any)
	for i, file := range files {
		src, err := os.ReadFile(file.Path)
		if err != nil {
			return model.Document{}, errStaleBodies
		}
		if sha256.Sum256(src) != file.Hash {
			return model.Document{}, errStaleBodies
		}
		nodes, title, meta, err := parser.ParseSrc(src, file.Path, parser.ParseOptions{AllowChunking: true})
		if err != nil {
			return model.Document{}, err
		}
		doc.Nodes = append(doc.Nodes, nodes...)
		if i == 0 {
			doc.Title = title
		}
		for k, v := range meta {
			if _, ok := doc.Meta[k]; !ok {
				doc.Meta[k] = v
			}
		}
	}
	return doc, nil
}

// searchHit is one /api/search row. The project home's client renders doc, id
// and title and follows href, so the row carries both the rendered label and the
// document the requirement lives in.
type searchHit struct {
	ID       string `json:"id"`
	Title    string `json:"title,omitempty"`
	Doc      string `json:"doc"`
	Document string `json:"document"`
	Page     int    `json:"page"`
	Href     string `json:"href"`
}

// searchLimit caps one /api/search response, so a one-letter query cannot
// return a million rows.
const searchLimit = 200

// searchHandler answers the cross-document search above the pagination
// threshold, where the project home no longer embeds the requirement index.
func (s *serveData) searchHandler(w http.ResponseWriter, r *http.Request) {
	snap := s.snapshot()
	hits := []searchHit{}
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		for _, h := range snap.graph.Search(q, searchLimit) {
			page := exporter.PageOf(snap.graph, mustIndex(snap.graph, h.ID), snap.hooks)
			doc := ""
			if int(h.DocIdx) < len(snap.docs) {
				doc = docName(snap.docs[h.DocIdx])
			}
			hits = append(hits, searchHit{
				ID:       h.ID,
				Title:    h.Title,
				Doc:      doc,
				Document: doc,
				Page:     page,
				Href:     snap.docHref(h.DocIdx, page) + "#" + h.ID,
			})
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(hits)
}

// mustIndex resolves a search hit's ID back to its node slot. The ID comes from
// the same graph, so a miss cannot happen; -1 makes PageOf answer page 1.
func mustIndex(g *graph.Graph, id string) uint32 {
	if idx, ok := g.LookupID(id); ok {
		return idx
	}
	return ^uint32(0)
}

// docName is a document's display name: its heading title, else its directory
// name.
func docName(doc model.Document) string {
	if doc.Title != "" {
		return doc.Title
	}
	return filepath.Base(doc.Path)
}

// pageCache is a byte-bounded LRU of rendered pages with per-key single-flight:
// two concurrent requests for the same page render it once.
type pageCache struct {
	mu      sync.Mutex
	maxSize int
	size    int
	// gen is bumped by reset, so a render that finishes for a superseded
	// snapshot cannot be cached as if it described the current one.
	gen     int
	order   *list.List
	entries map[string]*list.Element
	calls   map[string]*pageCall
}

// pageEntry is one cached page body.
type pageEntry struct {
	key  string
	gen  int
	body []byte
}

// pageCall is one in-flight render other requests for the same key wait on.
type pageCall struct {
	done chan struct{}
	gen  int
	body []byte
	err  error
}

// newPageCache returns a cache holding at most maxSize bytes of pages.
func newPageCache(maxSize int) *pageCache {
	return &pageCache{
		maxSize: maxSize,
		order:   list.New(),
		entries: make(map[string]*list.Element),
		calls:   make(map[string]*pageCall),
	}
}

// reset drops every cached page and invalidates in-flight results.
func (c *pageCache) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.gen++
	c.size = 0
	c.order.Init()
	c.entries = make(map[string]*list.Element)
	// In-flight renders belong to the superseded snapshot; a new request must
	// start its own rather than join them.
	c.calls = make(map[string]*pageCall)
}

// load returns a cached page for the current generation.
func (c *pageCache) load(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if e := el.Value.(*pageEntry); e.gen != c.gen {
		c.removeLocked(el)
		return nil, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*pageEntry).body, true
}

// store caches one page, evicting the least recently used pages until the cache
// fits its byte budget.
func (c *pageCache) store(key string, gen int, body []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if gen != c.gen {
		return // the snapshot changed while this page rendered
	}
	if el, ok := c.entries[key]; ok {
		c.removeLocked(el)
	}
	c.entries[key] = c.order.PushFront(&pageEntry{key: key, gen: c.gen, body: body})
	c.size += len(body)
	for c.size > c.maxSize && c.order.Len() > 1 {
		c.removeLocked(c.order.Back())
	}
}

// removeLocked drops one entry and its bytes.
func (c *pageCache) removeLocked(el *list.Element) {
	e := el.Value.(*pageEntry)
	c.size -= len(e.body)
	c.order.Remove(el)
	delete(c.entries, e.key)
}

// render returns the page for key, rendering it through fn at most once at a
// time. Concurrent requests for the same key share that one render.
func (c *pageCache) render(key string, fn func() ([]byte, error)) ([]byte, error) {
	for attempt := 0; ; attempt++ {
		if body, ok := c.load(key); ok {
			return body, nil
		}
		c.mu.Lock()
		if call, busy := c.calls[key]; busy {
			c.mu.Unlock()
			<-call.done
			c.mu.Lock()
			stale := call.gen != c.gen
			c.mu.Unlock()
			// A render that finished for a superseded snapshot must not be
			// served as if it described the current one.
			if stale && attempt < 3 {
				continue
			}
			return call.body, call.err
		}
		gen := c.gen
		call := &pageCall{done: make(chan struct{}), gen: gen}
		c.calls[key] = call
		c.mu.Unlock()

		body, err := fn()

		c.mu.Lock()
		if c.calls[key] == call {
			delete(c.calls, key)
		}
		call.body, call.err = body, err
		c.mu.Unlock()
		close(call.done)
		if err == nil {
			c.store(key, gen, body)
		}
		return body, err
	}
}
