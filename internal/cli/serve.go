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
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dVoo/reqmd/internal/exporter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/search"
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
		open         bool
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

On a document above 2,000 requirements documents paginate at 1,000 requirements a
page (?page=N), and the project home searches through /api/search instead of
embedding the requirement index.

The served preview always contains the whole tree: serve takes no attribute
scoping flags. Narrowing happens in the viewer, whose toolbar and URL state
scope the rendered tables, trace, and coverage views client-side.

With --results, verification results (CTRF or manual) are loaded and
rendered as verdict badges on measure cards. Result file changes also
trigger a re-check.

With --open, the preview URL is opened in the default browser once the
server is listening.`,
		Example: `  reqmd serve spec/
  reqmd serve spec/ --addr :9090 --open
  reqmd serve spec/ --results tests/ --results ci/ctrf.json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runServe(args[0], addr, debounce, open, resultsPaths, schemaDirectories(cmd))
		},
	}

	cmd.Flags().StringVar(&addr, "addr", "localhost:8080", "HTTP server address")
	cmd.Flags().DurationVar(&debounce, "debounce", defaultDebounce, debounceUsage)
	addResultsFlag(cmd, &resultsPaths, "Renders verdict badges on measure cards; results paths are also watched for changes.")
	cmd.Flags().BoolVar(&open, "open", false, "Open the preview URL in the default browser on start")
	return cmd
}

func runServe(root string, addr string, debounce time.Duration, open bool, resultsPaths []string, schemaDirs []string) error {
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

	srv, res, err := newServeData(root, absResults, schemaDirs)
	if err != nil {
		return fmt.Errorf("initial build: %w", err)
	}
	srv.addr = addr
	srv.logStatus("initial check", res)

	if err := srv.startHTTP(ctx); err != nil {
		return err
	}
	if open {
		url := browserURL(addr)
		if err := openBrowser(url); err != nil {
			fmt.Fprintf(os.Stderr, "Open browser at %s\n", url)
		}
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
	boundaries map[string]model.DocBoundary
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
}

// cachedFileRecords is one .md file's projected search records plus the content
// hash they were projected from, so an unchanged file costs no read.
type cachedFileRecords struct {
	hash [32]byte
	recs []search.Record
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
	staleWait    time.Duration
	hooks        exporter.RenderHooks
	// searchCache holds each file's records. Only buildSnapshot touches it, and
	// buildSnapshot runs serially, so it needs no lock of its own.
	searchCache map[string]cachedFileRecords
	// search is the published index. A request reads it while a rebuild is in
	// flight, so the swap is atomic and the index itself is immutable.
	search atomic.Pointer[search.TextIndex]
}

// newServeData opens the resident workspace and builds the render snapshot.
func newServeData(root string, resultsPaths, schemaDirs []string) (*serveData, workspace.Result, error) {
	// Bodies stay on disk: a page loads its own document's Markdown on demand.
	// Titles and source refs stay resident because search, trace-link labels and
	// queue notes read them from the graph.
	ws, res, err := workspace.Open(workspace.Options{
		Root:           root,
		ResultsPaths:   resultsPaths,
		KeepTitles:     true,
		KeepSourceRefs: true,
		SchemaDirs:     schemaDirs,
	})
	if err != nil {
		return nil, res, err
	}
	s := &serveData{
		ws:           ws,
		root:         root,
		resultsPaths: resultsPaths,
		cache:        newPageCache(defaultPageCacheBytes),
		staleWait:    staleBodyWait,
		searchCache:  make(map[string]cachedFileRecords),
		hooks: exporter.RenderHooks{
			// A serve page addresses its siblings by query only, keeping the base
			// URL of the page the reader is already on.
			PageURL:          func(_ string, page int) string { return fmt.Sprintf("?page=%d", page) },
			PageByRank:       true,
			LiveReloadScript: true,
			// serve always searches through its own endpoint: it keeps no bodies,
			// so the offline index an export embeds cannot be built here.
			SearchEndpoint: "/api/search",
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
// runs the verdict roll-ups inside it, so no concurrent reader can race it. The
// search projection reads DocSummary, LookupID, DocIndex and VerificationState
// for every requirement, so that fill happens on every rebuild regardless.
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
		boundaries: model.ComputeDocBoundaries(docs),
		outPaths:   outPaths,
		byOutPath:  make(map[string]uint32, len(docs)),
		files:      s.ws.FileHashes(),
		rctx:       rctx,
		hooks:      s.hooks,
	}
	for i, doc := range docs {
		snap.byOutPath[outPaths[doc.Path]] = uint32(i)
	}
	snap.hooks.QueueHref = s.queueHref(snap)
	// The records describe this snapshot, so they are rebuilt from it before it
	// is published: a request must never search a tree the snapshot predates.
	s.rebuildSearch(snap)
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
	return watchChanges(ctx, workspace.WatchOptions{
		Root:         s.root,
		ResultsPaths: s.resultsPaths,
		ExtraDirs:    s.ws.WatchDirs,
		Debounce:     debounce,
	}, s.apply)
}

// apply folds a change set into the workspace, publishes the snapshot behind it
// and tells the browser to reload. Rendering happens later, per request, so an
// edit never re-renders a page nobody is looking at.
func (s *serveData) apply(cs workspace.ChangeSet) error {
	res, err := s.ws.Apply(cs)
	if err != nil {
		return err
	}
	if res.Changed == 0 && !res.Results {
		return nil // a duplicate event: nothing moved, so nothing to republish
	}
	snap, err := s.buildSnapshot()
	if err != nil {
		return err
	}
	s.publish(snap)

	s.logStatus(changeLabel(res)+" changed", res)
	s.notifyClients()
	return nil
}

// notifyClients signals every connected browser to reload.
func (s *serveData) notifyClients() {
	s.sseMu.Lock()
	defer s.sseMu.Unlock()
	for client := range s.sseClients {
		select {
		case client <- struct{}{}:
		default:
		}
	}
}

// browserURL is the URL --open hands to the browser. A listen address may omit
// its host (":9090", as the serve examples use), which is not a valid URL host,
// so such an address opens on localhost.
func browserURL(addr string) string {
	if strings.HasPrefix(addr, ":") {
		addr = "localhost" + addr
	}
	return "http://" + addr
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
		Graph:       snap.graph,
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
	project := exporter.NewProjectIndex(snap.graph, snap.docs, func(docPath string) string {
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
		stub.Meta = make(map[string]any)
		return stub, nil
	}
	doc := stub
	doc.Meta = make(map[string]any)
	for i, file := range files {
		src, err := os.ReadFile(file.Path)
		if err != nil {
			return model.Document{}, errStaleBodies
		}
		if sha256.Sum256(src) != file.Hash {
			return model.Document{}, errStaleBodies
		}
		nodes, title, meta, err := parser.ParseSrc(src, file.Path, parser.ParseOptions{AllowChunking: true, H1AsSection: i > 0})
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

// searchJob is one document file to project for the current snapshot.
type searchJob struct {
	docIdx    uint32
	file      workspace.FileHash
	h1Section bool
}

// rebuildSearch reprojects every document file's requirements into records and
// publishes the resulting index. serve holds no bodies, so a file is read,
// hash-checked and parsed only when its content moved; a file that cannot be
// read, or that changed under the workspace mid-cycle, keeps its previous
// records — the next watcher cycle catches up, and a torn read never fails the
// snapshot.
func (s *serveData) rebuildSearch(snap *serveSnapshot) {
	if s.searchCache == nil {
		s.searchCache = make(map[string]cachedFileRecords)
	}
	jobs := make([]searchJob, 0, len(snap.files))
	for i, doc := range snap.docs {
		for j, file := range snap.files[doc.Path] {
			jobs = append(jobs, searchJob{docIdx: uint32(i), file: file, h1Section: j > 0})
		}
	}
	recs := make([][]search.Record, len(jobs))
	fresh := make([]bool, len(jobs))
	// A cold start pays every file's parse, so it fans out; an incremental
	// rebuild touches a handful of files and stays serial.
	workers := 1
	if len(s.searchCache) == 0 && len(jobs) > 1 {
		workers = min(runtime.NumCPU(), len(jobs))
	}
	work := func(worker int) {
		for i := worker; i < len(jobs); i += workers {
			recs[i], fresh[i] = s.fileRecords(snap, jobs[i], workers == 1)
		}
	}
	if workers == 1 {
		work(0)
	} else {
		var wg sync.WaitGroup
		wg.Add(workers)
		for w := range workers {
			go func(worker int) {
				defer wg.Done()
				work(worker)
			}(w)
		}
		wg.Wait()
	}

	// The cache is written here, in document and file order, never on the
	// workers: buildSnapshot is the only writer and it stays serial.
	seen := make(map[string]bool, len(jobs))
	docs := make(map[uint32]search.Doc, len(snap.docs))
	all := make([]search.Record, 0, len(jobs)*8)
	for i, job := range jobs {
		seen[job.file.Path] = true
		if fresh[i] {
			s.searchCache[job.file.Path] = cachedFileRecords{hash: job.file.Hash, recs: recs[i]}
		} else {
			// The file did not move, but a cached record also carries state that
			// lives outside it - the document identity, the verdict and the href -
			// and the graph can move without the file moving. Re-derive those from
			// this snapshot so a cache hit never serves a stale facet.
			doc, ok := docs[job.docIdx]
			if !ok {
				doc = s.searchDoc(snap, job.docIdx)
				docs[job.docIdx] = doc
			}
			refreshRecords(doc, recs[i])
		}
		all = append(all, recs[i]...)
	}
	for path := range s.searchCache {
		if !seen[path] {
			delete(s.searchCache, path) // the file or its document is gone
		}
	}
	search.SortRecords(all)
	s.search.Store(search.NewTextIndex(all))
}

// fileRecords projects one file's requirements into records. It reports whether
// they are freshly projected, and so belong in the cache under this snapshot's
// hash.
func (s *serveData) fileRecords(snap *serveSnapshot, job searchJob, allowChunking bool) ([]search.Record, bool) {
	prev, cached := s.searchCache[job.file.Path]
	if cached && prev.hash == job.file.Hash {
		return prev.recs, false
	}
	src, err := os.ReadFile(job.file.Path)
	if err != nil {
		return prev.recs, false
	}
	if sha256.Sum256(src) != job.file.Hash {
		// The bytes on disk are newer than the graph, so index the ones the
		// graph describes instead of a tree no snapshot agrees with.
		return prev.recs, false
	}
	// The options mirror loadDocBodies: a document's later files keep their h1
	// as a section, and the tree is parsed the way its page is rendered.
	nodes, _, _, err := parser.ParseSrc(src, job.file.Path, parser.ParseOptions{
		AllowChunking: allowChunking,
		H1AsSection:   job.h1Section,
	})
	if err != nil {
		return prev.recs, false
	}
	return projectRecords(s.searchDoc(snap, job.docIdx), nodes), true
}

// projectRecords walks one file's tree in document order and keeps one record
// per authored requirement; sections and imported proxies project to nothing.
func projectRecords(doc search.Doc, nodes []*model.Node) []search.Record {
	var out []search.Record
	var walk func(nodes []*model.Node)
	walk = func(nodes []*model.Node) {
		for _, n := range nodes {
			if rec, ok := search.RecordFrom(doc, n); ok {
				out = append(out, rec)
			}
			walk(n.Children)
		}
	}
	walk(nodes)
	return out
}

// searchDoc is the document context one file's requirements are projected into.
// serve keeps neither bodies nor attribute maps, so the identity comes from the
// graph and the verdict is a graph lookup.
func (s *serveData) searchDoc(snap *serveSnapshot, docIdx uint32) search.Doc {
	summary := snap.graph.DocSummary(docIdx)
	doc := snap.docs[docIdx]
	return search.Doc{
		ID:    s.docID(summary, doc),
		Title: docDisplayTitle(doc),
		Level: summary.Level,
		Href:  func(reqID string) string { return snap.reqHref(docIdx, reqID) },
		// The graph spells "no verdict" empty; search spells it "none".
		Verdict: func(reqID string) string {
			idx, ok := snap.graph.LookupID(reqID)
			if !ok {
				return ""
			}
			return snap.graph.VerificationState(idx).String()
		},
	}
}

// refreshRecords re-derives the fields a record inherits from its document
// rather than from its own file.
func refreshRecords(doc search.Doc, recs []search.Record) {
	for i := range recs {
		r := &recs[i]
		r.DocID, r.DocTitle, r.Level = doc.ID, doc.Title, doc.Level
		r.Verdict = doc.VerdictOf(r.ID)
		if doc.Href != nil {
			r.Href = doc.Href(r.ID)
		}
	}
}

// docID names a document in the index: its x-reqmd document-id, else its path
// relative to the served root.
func (s *serveData) docID(summary graph.DocSummary, doc model.Document) string {
	if summary.DocumentID != "" {
		return summary.DocumentID
	}
	rel, err := filepath.Rel(s.root, doc.Path)
	if err != nil || rel == "." {
		return filepath.Base(doc.Path)
	}
	return filepath.ToSlash(filepath.Clean(rel))
}

// docDisplayTitle is a document's display name: its heading title, else the
// title its schema declares, else its directory name.
func docDisplayTitle(doc model.Document) string {
	if doc.Title != "" {
		return doc.Title
	}
	if doc.SchemaTitle != "" {
		return doc.SchemaTitle
	}
	return filepath.Base(doc.Path)
}

// reqHref is a requirement's URL inside the served preview: the page that holds
// it plus its anchor.
func (snap *serveSnapshot) reqHref(docIdx uint32, reqID string) string {
	page := 1
	// An ID shared by two documents resolves to one node, so the page is only
	// trustworthy when the node really belongs to this document.
	if idx, ok := snap.graph.LookupID(reqID); ok && snap.graph.DocIndex(idx) == docIdx {
		page = exporter.PageOf(snap.graph, idx, snap.hooks)
	}
	return snap.docHref(docIdx, page) + "#" + reqID
}

// searchQuery reads one /api/search request: free text plus the facet filters
// the client keeps in its URL state.
func searchQuery(r *http.Request) search.Query {
	q := r.URL.Query()
	query := search.Query{
		Q:       strings.TrimSpace(q.Get("q")),
		Doc:     q.Get("doc"),
		Level:   q.Get("level"),
		Status:  q.Get("status"),
		Verdict: q.Get("verdict"),
		Attrs:   q["attr"],
	}
	// An unparsable limit stays 0, which the index reads as its default; it also
	// clamps anything above its maximum.
	if raw := q.Get("limit"); raw != "" {
		query.Limit, _ = strconv.Atoi(raw)
	}
	return query
}

// searchHandler answers GET /api/search from the published index. An index that
// does not exist yet answers an empty response rather than 404: an empty tree is
// a valid tree to search.
func (s *serveData) searchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	query := searchQuery(r)
	resp := emptySearchResponse(query)
	if idx := s.search.Load(); idx != nil {
		resp = idx.Search(query)
	}
	if resp.Hits == nil {
		resp.Hits = []search.Hit{}
	}
	if resp.Facets == nil {
		resp.Facets = search.Facets{}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// Every answer describes the tree as it was a moment ago, so nothing may
	// cache it.
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		fmt.Fprintf(os.Stderr, "writing search response: %v\n", err)
	}
}

// emptySearchResponse is the envelope a client always gets: hits is [] rather
// than null, and the semantic engine is off until a later changeset adds one.
func emptySearchResponse(q search.Query) search.Response {
	return search.Response{
		Query:    q.Q,
		Hits:     []search.Hit{},
		Facets:   search.Facets{},
		Semantic: search.Semantic{Status: "off"},
	}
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
