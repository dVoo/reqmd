package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dVoo/reqmd/internal/exporter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/workspace"
)

// serveGet serves one request from the handler and returns the recorder.
func serveGet(t *testing.T, srv *serveData, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	srv.fileHandler(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil))
	return rec
}

// servedIDs lists the requirement IDs the snapshot's graph holds.
func servedIDs(srv *serveData) map[string]bool {
	g := srv.snapshot().graph
	ids := make(map[string]bool, g.NodeCount32())
	for doc := 0; doc < g.DocCount(); doc++ {
		if g.DocSummary(uint32(doc)).Synthetic {
			continue
		}
		start, count := g.DocNodeRange(uint32(doc))
		for s := start; s < start+count; s++ {
			ids[g.IDString(s)] = true
		}
	}
	return ids
}

// TestServeDiscover_WholeTree verifies the serve pipeline builds the graph
// and exports from the full tree: every requirement is served and coverage
// resolves across documents.
func TestServeDiscover_WholeTree(t *testing.T) {
	root := writeCoverageSpec(t)

	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	got := servedIDs(srv)
	if len(got) != 2 || !got["SYS-001"] || !got["SW-001"] {
		t.Fatalf("served requirements = %v, want SYS-001 and SW-001", got)
	}

	// Coverage is computed over the full tree: SW-001 traces to SYS-001.
	for _, res := range srv.ws.CheckResults() {
		if res.ReqID == "SYS-001" && strings.Contains(res.Message, "no upstream trace") {
			t.Fatal("SYS-001 should be covered by SW-001")
		}
	}
}

// TestServeProjectHome verifies `/` serves the project home page instead of
// redirecting to the first document.
func TestServeProjectHome(t *testing.T) {
	root := writeCoverageSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	rec := serveGet(t, srv, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("/ status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `data-page="project"`) {
		t.Error("/ did not serve the project home")
	}
	if !strings.Contains(body, "sys-requirements.html") || !strings.Contains(body, "sw-requirements.html") {
		t.Error("project home missing document catalog links")
	}
	// Below the threshold the search index stays embedded, as in the export.
	if !strings.Contains(body, `id="project-reqs"`) {
		t.Error("project home should embed the search payload below the threshold")
	}
}

// TestServeBodiesWaitForSnapshot covers the torn-read contract: a stale
// document hash waits for the in-flight re-check, then renders the new prose.
func TestServeBodiesWaitForSnapshot(t *testing.T) {
	root := writeCoverageSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	path := filepath.Join(root, "sys", "sys.md")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-002", "Renamed", "status: approved\n"))

	go func() {
		time.Sleep(30 * time.Millisecond)
		if err := srv.apply(workspace.ChangeSet{Paths: []string{path}}); err != nil {
			t.Errorf("apply: %v", err)
		}
	}()

	rec := serveGet(t, srv, "/sys-requirements.html")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 after waiting for the publish", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "SYS-002") {
		t.Error("served page does not carry the fresh prose")
	}
}

// TestServeBodiesStale503 pins the persistent-mismatch answer: no snapshot ever
// catches up, so the request refuses to render mismatched prose.
func TestServeBodiesStale503(t *testing.T) {
	root := writeCoverageSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	srv.staleWait = 20 * time.Millisecond
	writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-003", "Unapplied", "status: approved\n"))

	rec := serveGet(t, srv, "/sys-requirements.html")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "1" {
		t.Errorf("Retry-After = %q, want \"1\"", got)
	}
}

// TestPageCacheEvictsByBytes keeps the cache inside its byte budget.
func TestPageCacheEvictsByBytes(t *testing.T) {
	c := newPageCache(100)
	c.store("a", c.gen, bytes.Repeat([]byte("a"), 60))
	c.store("b", c.gen, bytes.Repeat([]byte("b"), 60))
	if _, ok := c.load("a"); ok {
		t.Error("a should have been evicted by b")
	}
	if _, ok := c.load("b"); !ok {
		t.Error("b should still be cached")
	}
	// A reset invalidates everything: no page may outlive its snapshot.
	c.reset()
	if _, ok := c.load("b"); ok {
		t.Error("reset must drop cached pages")
	}
}

// TestPageCacheDropsSupersededRender is the reload regression: a page rendered
// for snapshot N must neither be cached nor handed to a request after snapshot
// N+1 is published, or a reload keeps showing pre-edit content until the next
// edit.
func TestPageCacheDropsSupersededRender(t *testing.T) {
	c := newPageCache(1 << 20)
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = c.render("k", func() ([]byte, error) {
			close(started)
			<-release
			return []byte("old"), nil
		})
	}()
	<-started
	c.reset() // publish a new snapshot while the render is in flight
	close(release)
	<-done
	if body, ok := c.load("k"); ok {
		t.Fatalf("a superseded render was cached: %q", body)
	}
	renders := 0
	body, err := c.render("k", func() ([]byte, error) {
		renders++
		return []byte("new"), nil
	})
	if err != nil || string(body) != "new" || renders != 1 {
		t.Fatalf("body=%q err=%v renders=%d, want the fresh render", body, err, renders)
	}
}

// TestPageCacheSingleFlight renders one page once for two concurrent requests.
func TestPageCacheSingleFlight(t *testing.T) {
	c := newPageCache(1 << 20)
	var renders int32
	start := make(chan struct{})
	type result struct {
		body []byte
		err  error
	}
	results := make(chan result, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			body, err := c.render("k", func() ([]byte, error) {
				atomic.AddInt32(&renders, 1)
				time.Sleep(20 * time.Millisecond)
				return []byte("body"), nil
			})
			results <- result{body: body, err: err}
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	if got := atomic.LoadInt32(&renders); got != 1 {
		t.Errorf("renders = %d, want 1", got)
	}
	for r := range results {
		if r.err != nil {
			t.Errorf("render: %v", r.err)
		}
		if string(r.body) != "body" {
			t.Errorf("body = %q, want the shared render", r.body)
		}
	}
}

// TestServeSearchHandler covers /api/search hits and misses.
func TestServeSearchHandler(t *testing.T) {
	root := writeCoverageSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	search := func(query string) []searchHit {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/search?q="+query, nil)
		srv.searchHandler(rec, req)
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Fatalf("content type = %q, want JSON", ct)
		}
		var hits []searchHit
		if err := json.Unmarshal(rec.Body.Bytes(), &hits); err != nil {
			t.Fatalf("decoding hits: %v", err)
		}
		return hits
	}

	hits := search("SYS-001")
	if len(hits) != 1 {
		t.Fatalf("hits = %d, want 1", len(hits))
	}
	if hits[0].ID != "SYS-001" || hits[0].Doc != "System" || hits[0].Page != 1 {
		t.Errorf("hit = %+v, want SYS-001 in System on page 1", hits[0])
	}
	if hits[0].Href != "sys-requirements.html#SYS-001" {
		t.Errorf("href = %q, want the document page deep link", hits[0].Href)
	}

	if got := search("nothing-matches-this"); len(got) != 0 {
		t.Errorf("miss returned %d hits, want none", len(got))
	}
}

// writePaginatedSpec builds a tree above the pagination threshold: one document
// with 25,001 requirements (so page 2 exists) whose first requirement links to a
// page-2 requirement that is itself in the broken-trace queue.
func writePaginatedSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "big/schema.yaml", variantSchema)
	var b strings.Builder
	b.WriteString("# Big\n\n")
	for i := 1; i <= exporter.DefaultPaginationThreshold+1; i++ {
		attrs := "status: approved\n"
		switch i {
		case 1:
			attrs += "trace: [BIG-01500]\n"
		case 1500:
			attrs += "trace: [MISSING-999]\n"
		}
		fmt.Fprintf(&b, "## BIG-%05d: Requirement %d\n```reqmd\n%s```\n\n", i, i, attrs)
	}
	writeFile(t, root, "big/big.md", b.String())
	writeFile(t, root, "small/schema.yaml", variantSchema)
	writeFile(t, root, "small/small.md", "# Small\n\n"+mdReq("SML-001", "Small", "status: approved\n"))
	return root
}

// TestServePagination covers the on-demand page routes: page 1 links to page 2,
// page 2 is a real page with its own requirements, a cross-page trace link and a
// project-home queue link both address the page that holds the requirement.
func TestServePagination(t *testing.T) {
	root := writePaginatedSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	snap := srv.snapshot()
	if !snap.hooks.Paginates(snap.reqs) {
		t.Fatalf("reqs = %d, want above the pagination threshold", snap.reqs)
	}
	// Pagination and the search payload have separate thresholds: 2,001
	// requirements paginate, but the project is far below the 25,000 search
	// threshold, so it keeps its embedded index and wires no endpoint.
	if snap.hooks.SearchEndpoint != "" {
		t.Errorf("SearchEndpoint = %q, want none below the search threshold", snap.hooks.SearchEndpoint)
	}

	// Page 2 holds requirement ranks 1000..1999, i.e. BIG-01001..BIG-02000.
	page2 := serveGet(t, srv, "/big-requirements.html?page=2")
	if page2.Code != http.StatusOK {
		t.Fatalf("page 2 status = %d, want 200", page2.Code)
	}
	body2 := page2.Body.String()
	if !strings.Contains(body2, `id="BIG-01500"`) {
		t.Error("page 2 does not hold BIG-01500")
	}
	if strings.Contains(body2, `id="BIG-00001"`) || strings.Contains(body2, `id="BIG-02001"`) {
		t.Error("page 2 leaked requirements from another page")
	}
	if !strings.Contains(body2, `href="?page=1"`) || !strings.Contains(body2, `href="?page=3"`) {
		t.Error("page 2 is missing its pager links")
	}
	if strings.Contains(body2, `href=""`) {
		t.Error("page 2 rendered an empty href")
	}

	// Page 1's trace link to a page-2 requirement carries the page, so the
	// deep link lands on the requirement.
	page1 := serveGet(t, srv, "/big-requirements.html")
	if page1.Code != http.StatusOK {
		t.Fatalf("page 1 status = %d, want 200", page1.Code)
	}
	if !strings.Contains(page1.Body.String(), `big-requirements.html?page=2#BIG-01500`) {
		t.Error("page 1 does not deep-link BIG-01500 to page 2")
	}
	if !strings.Contains(page1.Body.String(), `href="?page=2"`) {
		t.Error("page 1 is missing its next-page link")
	}

	// The project home queue points at the page holding the queue's item.
	home := serveGet(t, srv, "/")
	if home.Code != http.StatusOK {
		t.Fatalf("home status = %d, want 200", home.Code)
	}
	homeBody := home.Body.String()
	if !strings.Contains(homeBody, "big-requirements.html?view=coverage&amp;page=2#BIG-01500") {
		t.Error("project-home queue link does not point at the requirement's page")
	}
	// Pagination and the search payload have separate thresholds: this project
	// is above the pagination one (2,001 requirements) but far below the search
	// one (25,000), so it keeps the offline search index and wires no endpoint.
	if strings.Contains(homeBody, `data-search-endpoint="/api/search"`) {
		t.Error("project home below the search threshold must keep the embedded index")
	}
	if !strings.Contains(homeBody, `id="project-reqs"`) {
		t.Error("project home below the search threshold must embed the search payload")
	}
}

// TestServePageMatchesExport below the pagination threshold: the served page and
// the served project home are byte-identical to the exported ones.
func TestServePageMatchesExport(t *testing.T) {
	root := writeCoverageSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}

	docs, err := parser.Discover(root, parser.ParseOptions{})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("graph.New: %v", err)
	}
	rctx, err := exporter.NewRenderContext(docs, root)
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	names := exporter.OutputPaths(docs)
	pageOf := make(map[string]string, len(docs))
	for id, doc := range docs {
		_ = id
		for _, req := range doc.Requirements() {
			pageOf[req.ID] = names[doc.Path]
		}
	}
	// serve always injects the live-reload script, so the export side carries it
	// too: the comparison then covers everything else byte for byte.
	hooks := exporter.RenderHooks{PageURL: exporter.PageOutputPath, LiveReloadScript: true}
	boundaries := model.ComputeDocBoundaries(docs)

	for _, doc := range docs {
		var want bytes.Buffer
		chain := rctx.BuildChainGraph(doc)
		exporter.BasenameChainGraph(&chain)
		current := names[doc.Path]
		if err := exporter.RenderDocPage(&want, exporter.DocPageSpec{
			Graph:      g,
			Doc:        doc,
			Properties: doc.Properties,
			Boundary:   boundaries[doc.Path],
			Chain:      chain,
			ResolveLink: func(reqID string) string {
				target, ok := pageOf[reqID]
				if !ok || target == current {
					return "#" + reqID
				}
				return target + "#" + reqID
			},
			Slug:  exporter.DocSlug(current),
			Page:  1,
			Hooks: hooks,
		}); err != nil {
			t.Fatalf("RenderDocPage %s: %v", doc.Path, err)
		}
		rec := serveGet(t, srv, "/"+current)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", current, rec.Code)
		}
		if got := rec.Body.String(); got != want.String() {
			t.Errorf("%s differs from the exported page", current)
		}
	}

	// The project home too.
	var want bytes.Buffer
	project := exporter.NewProjectIndex(g, docs, func(docPath string) string {
		return names[docPath]
	}, hooks)
	if err := project.Export(&want); err != nil {
		t.Fatalf("project export: %v", err)
	}
	rec := serveGet(t, srv, "/")
	if got := rec.Body.String(); got != want.String() {
		t.Errorf("index.html differs from the exported page (%d vs %d bytes)", len(got), want.Len())
	}
}

// TestServeSnapshotHoldsNoWholeTreeModel keeps the M3 decoupling honest: the
// snapshot carries the graph and metadata only, never per-requirement state,
// a title map or a link map.
func TestServeSnapshotHoldsNoWholeTreeModel(t *testing.T) {
	root := writeCoverageSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	snap := srv.snapshot()
	for _, doc := range snap.docs {
		if nodes := doc.Requirements(); len(nodes) != 0 {
			t.Fatalf("%s retained %d requirement bodies", doc.Path, len(nodes))
		}
	}
	// Titles and source refs still come from the graph, which is what the page
	// renderer reads instead of a whole-tree map.
	if srv.ws.Graph().Title(0) == "" {
		t.Error("graph dropped requirement titles, which serve renders")
	}
}

// TestBrowserURL covers the --open URL: a host-less listen address (":9090",
// which serve's own example uses) must still yield a URL the browser accepts.
func TestBrowserURL(t *testing.T) {
	for _, tc := range []struct {
		addr string
		want string
	}{
		{":9090", "http://localhost:9090"},
		{"localhost:8080", "http://localhost:8080"},
		{"127.0.0.1:8080", "http://127.0.0.1:8080"},
		{"[::1]:8080", "http://[::1]:8080"},
	} {
		if got := browserURL(tc.addr); got != tc.want {
			t.Errorf("browserURL(%q) = %q, want %q", tc.addr, got, tc.want)
		}
	}
}

// TestServeApply_ResultsOnlyCycleRepublishes pins serve's republish gate: a
// results-file edit moves no document file, so a gate on Changed alone left the
// served verdicts and the home-page fail count at their old values while the
// tree's check had already failed.
func TestServeApply_ResultsOnlyCycleRepublishes(t *testing.T) {
	root := writeMeasureSpec(t)
	ctrf := filepath.Join(t.TempDir(), "run.ctrf.json")
	writeCTRFStatus(t, ctrf, "passed")

	srv, _, err := newServeData(root, []string{ctrf}, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	page := "/" + srv.snapshot().outPaths[filepath.Join(root, "sw")]
	if body := serveGet(t, srv, page).Body.String(); !strings.Contains(body, "chip--pass") {
		t.Fatalf("initial page does not report the passing verdict")
	}

	writeCTRFStatus(t, ctrf, "failed")
	if err := srv.apply(workspace.ChangeSet{Paths: []string{ctrf}}); err != nil {
		t.Fatalf("apply: %v", err)
	}

	if body := serveGet(t, srv, page).Body.String(); !strings.Contains(body, "chip--fail") {
		t.Error("the served page still reports the old verdict after a results-file edit")
	}
	if !strings.Contains(serveGet(t, srv, "/").Body.String(), "1 fail") {
		t.Error("the home page still reports the old fail count after a results-file edit")
	}
}

// writeCTRFStatus writes a one-test CTRF report bound to SW-001.
func writeCTRFStatus(t *testing.T, path, status string) {
	t.Helper()
	writeFile(t, filepath.Dir(path), filepath.Base(path), `{"results":{"tool":{"name":"go-test"},"summary":{"tests":1,"passed":1,"failed":0,"pending":0,"skipped":0,"other":0,"start":1700000000000,"stop":1700000000500},"tests":[{"name":"TestBase","status":"`+status+`","duration":5,"extra":{"x-reqmd":{"id":"SW-001"}}}]}}`)
}

// TestServeMultiFileH1Section pins that serve reads a document's bodies the way
// `export html` does: a document's later .md file keeps its h1 as a titled
// section, so the page shows a section heading and an outline entry instead of
// an untitled preamble.
func TestServeMultiFileH1Section(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "doc/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: doc\n")
	writeFile(t, root, "doc/01-intro.md", "# Doc Title\n\nIntro prose.\n\n"+mdReq("REQ-001", "First", "status: approved\n"))
	writeFile(t, root, "doc/02-chap.md", "# Chapter One\n\nChapter prose.\n\n"+mdReq("REQ-002", "Second", "status: approved\n"))

	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}

	// The export path is the reference: whatever Discover builds, serve renders.
	docs, err := parser.Discover(root, parser.ParseOptions{})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(docs) != 1 || docs[0].Title != "Doc Title" {
		t.Fatalf("docs = %d, want one titled document", len(docs))
	}
	var chapter *model.Node
	for _, n := range docs[0].Nodes {
		if n.Title == "Chapter One" {
			chapter = n
		}
	}
	if chapter == nil || chapter.Level != 1 {
		t.Fatalf("the second file's h1 is not a level-1 section in the exported tree")
	}

	target := "/" + exporter.OutputPaths(docs)[docs[0].Path]
	rec := serveGet(t, srv, target)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s status = %d, want 200", target, rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `<h2 class="item__title">Chapter One</h2>`) {
		t.Error("served page does not render the second file's h1 as a section heading")
	}
	if !strings.Contains(body, `data-toc-for="sec-chapter-one"`) {
		t.Error("served outline has no entry for the second file's h1")
	}
	if strings.Contains(body, `<span class="toc__title"></span>`) {
		t.Error("served outline holds an entry with an empty label")
	}
	if !strings.Contains(body, "Chapter prose.") || !strings.Contains(body, "Intro prose.") {
		t.Error("served page lost the prose of one of the files")
	}
}
