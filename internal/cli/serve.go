package cli

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/dVoo/reqmd/internal/exporter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/workspace"

	"github.com/spf13/cobra"
)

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
graph, coverage) and reporting the error and warning counts per cycle. Only the
pages that actually changed are re-rendered, and each one lazily: saving a file
in a large tree does not re-render the pages you are not looking at.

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
// graph.
type serveSnapshot struct {
	docs       []model.Document
	analysis   *exporter.Analysis
	graph      *graph.Graph
	rctx       *exporter.RenderContext
	boundaries map[string]exporter.DocBoundary
	titleMap   map[string]string
	// byOutPath maps a served file name to the document directory behind it.
	byOutPath map[string]string
	reqs      int
}

// serveData holds shared state for the serve command.
type serveData struct {
	ws           *workspace.Workspace
	root         string
	addr         string
	resultsPaths []string
	pages        map[string][]byte
	sseClients   map[chan struct{}]struct{}
	dirty        map[string]bool
	snap         *serveSnapshot
	mu           sync.RWMutex
	sseMu        sync.Mutex
	headless     bool
}

// newServeData opens the resident workspace and builds the render snapshot.
func newServeData(root string, resultsPaths []string, headless bool) (*serveData, workspace.Result, error) {
	ws, res, err := workspace.Open(workspace.Options{
		Root:         root,
		ResultsPaths: resultsPaths,
		KeepBodies:   true,
	})
	if err != nil {
		return nil, res, err
	}
	s := &serveData{
		ws:           ws,
		root:         root,
		resultsPaths: resultsPaths,
		pages:        make(map[string][]byte),
		dirty:        make(map[string]bool),
		headless:     headless,
	}
	snap, err := buildServeSnapshot(ws, root)
	if err != nil {
		return nil, res, err
	}
	s.snap = snap
	s.markAllDirty()
	return s, res, nil
}

// buildServeSnapshot derives every rendering input from the workspace.
func buildServeSnapshot(ws *workspace.Workspace, root string) (*serveSnapshot, error) {
	docs := ws.Documents()
	titleMap := exporter.BuildTitleMap(docs)
	rctx, err := exporter.NewRenderContext(docs, root)
	if err != nil {
		return nil, fmt.Errorf("building render context: %w", err)
	}
	snap := &serveSnapshot{
		docs:       docs,
		graph:      ws.Graph(),
		rctx:       rctx,
		boundaries: exporter.ComputeDocBoundaries(docs),
		titleMap:   titleMap,
		byOutPath:  make(map[string]string, len(docs)),
	}
	snap.analysis = exporter.NewAnalysis(snap.graph, titleMap)
	for _, doc := range docs {
		snap.byOutPath[outPathFor(doc.Path)] = doc.Path
		snap.reqs += len(doc.Requirements())
	}
	return snap, nil
}

// outPathFor is the served file name of a document page.
func outPathFor(docPath string) string {
	return filepath.Base(docPath) + "-requirements.html"
}

// markAllDirty marks every page for re-render on first request.
func (s *serveData) markAllDirty() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.markAllDirtyLocked()
}

// markAllDirtyLocked is markAllDirty for callers that already hold the lock.
func (s *serveData) markAllDirtyLocked() {
	for outPath := range s.snap.byOutPath {
		s.dirty[outPath] = true
	}
	s.dirty["index.html"] = true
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

// apply folds a change set into the workspace, republishes the snapshot, marks
// the affected pages dirty and tells the browser to reload.
func (s *serveData) apply(cs workspace.ChangeSet) error {
	res, err := s.ws.Apply(cs)
	if err != nil {
		return err
	}
	if res.Changed == 0 {
		return nil
	}
	snap, err := buildServeSnapshot(s.ws, s.root)
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.snap = snap
	// Every document page embeds cross-document chain data, so a change in one
	// document can invalidate the page of another. Pages are rendered on
	// request, which means marking them all dirty costs nothing until a page is
	// actually visited — and a visit then always renders from the latest
	// snapshot instead of showing stale cross-document state.
	s.markAllDirtyLocked()
	s.mu.Unlock()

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

// fileHandler serves rendered pages, rendering a dirty page on demand.
func (s *serveData) fileHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" || path == "" {
		path = "/index.html"
	}
	if len(path) > 0 && path[0] == '/' {
		path = path[1:]
	}

	content, err := s.page(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Inject live-reload script before </body>
	lrScript := []byte(`<script>new EventSource('/events').addEventListener('reload',()=>location.reload());</script>`)
	bodyEnd := bytes.LastIndex(content, []byte("</body>"))
	if bodyEnd >= 0 {
		_, _ = w.Write(content[:bodyEnd])
		_, _ = w.Write(lrScript)
		_, _ = w.Write(content[bodyEnd:])
	} else {
		_, _ = w.Write(content)
		_, _ = w.Write(lrScript)
	}
}

// page returns a page's bytes, rendering it when it is dirty or unseen.
func (s *serveData) page(outPath string) ([]byte, error) {
	s.mu.RLock()
	cached, haveCache := s.pages[outPath]
	isDirty := s.dirty[outPath]
	snap := s.snap
	s.mu.RUnlock()
	if haveCache && !isDirty {
		return cached, nil
	}

	var (
		rendered []byte
		err      error
	)
	if outPath == "index.html" {
		rendered, err = s.renderIndex(snap)
	} else if _, ok := snap.byOutPath[outPath]; ok {
		rendered, err = s.renderDoc(snap, outPath)
	} else {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.pages[outPath] = rendered
	delete(s.dirty, outPath)
	s.mu.Unlock()
	return rendered, nil
}

// renderDoc renders one document page.
func (s *serveData) renderDoc(snap *serveSnapshot, outPath string) ([]byte, error) {
	dir := snap.byOutPath[outPath]
	var doc model.Document
	for _, d := range snap.docs {
		if d.Path == dir {
			doc = d
			break
		}
	}
	if doc.Path == "" {
		return nil, fmt.Errorf("not found")
	}

	var exp exporter.HTML
	exp.SetAnalysis(snap.analysis)
	exp.SetBoundary(snap.boundaries[doc.Path])
	// serve holds the whole tree and pages are requested by page, not by output
	// file: pagination needs page routes (a later unit), so until then a
	// document renders as the single page it always was.
	exp.SetHooks(exporter.RenderHooks{NoPagination: true})

	chainGraph := snap.rctx.BuildChainGraph(doc)
	// In serve mode all files are served at HTTP root, so collapse every card
	// path to its basename.
	exporter.BasenameChainGraph(&chainGraph)
	exp.SetDocChainGraph(chainGraph)

	// ResolveLink uses filesystem-relative paths; convert to URL paths (just
	// the filename) since all files are at HTTP root in serve mode.
	absOutPath := filepath.Join(doc.Path, outPath)
	rawResolveLink := snap.rctx.ResolveLink(absOutPath)
	exp.SetResolveLink(func(reqID string) string {
		return filepath.Base(rawResolveLink(reqID))
	})

	var buf bytes.Buffer
	if err := exp.Export(&buf, doc, doc.Properties); err != nil {
		return nil, fmt.Errorf("exporting %s: %w", doc.Path, err)
	}
	return buf.Bytes(), nil
}

// renderIndex renders the project home.
func (s *serveData) renderIndex(snap *serveSnapshot) ([]byte, error) {
	project := exporter.NewProjectIndex(snap.docs, snap.analysis, snap.titleMap, func(docPath string) string {
		return outPathFor(docPath)
	})
	var buf bytes.Buffer
	if err := project.Export(&buf); err != nil {
		return nil, fmt.Errorf("exporting project index: %w", err)
	}
	return buf.Bytes(), nil
}
