package cli

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dVoo/reqmd/internal/exporter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/search"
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
	// serve always searches through its endpoint: it holds no bodies, so the
	// offline index an export inlines is never built here.
	if !strings.Contains(body, `data-search-endpoint="/api/search"`) {
		t.Error("project home does not carry the search endpoint")
	}
	if strings.Contains(body, `id="project-reqs"`) {
		t.Error("serve must not embed the offline search payload")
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

// TestServePageKeyClampsToLastPage pins the cache key: an unbounded ?page=N
// must not cache a byte-identical copy of the only page per value.
func TestServePageKeyClampsToLastPage(t *testing.T) {
	root := writeCoverageSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	const docPage = "/sys-requirements.html"
	if rec := serveGet(t, srv, docPage); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	for page := 2; page <= 20; page++ {
		if rec := serveGet(t, srv, fmt.Sprintf("%s?page=%d", docPage, page)); rec.Code != http.StatusOK {
			t.Fatalf("page %d: status = %d, want 200", page, rec.Code)
		}
	}
	srv.cache.mu.Lock()
	entries := len(srv.cache.entries)
	srv.cache.mu.Unlock()
	if entries != 1 {
		t.Errorf("cache holds %d entries, want 1: every ?page= value clamps to the only page", entries)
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

// searchSchema declares the custom `variant` attribute and the imported-proxy
// flag, so a test can filter on an attribute and pin the imported exclusion.
const searchSchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Search Requirements"
type: object
properties:
  variant:
    type: array
    items:
      type: string
      enum: [Base, Premium]
  x-reqmd.imported:
    type: boolean
additionalProperties: false
`

// writeSearchSpec builds two documents: sys holds an approved and a draft
// requirement, sw holds an approved client tracing sys plus an imported proxy.
func writeSearchSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sys/schema.yaml", searchSchema+"\nx-reqmd:\n  document-id: sys\n  level: system\n")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+
		mdReq("SYS-001", "Platform temperature", "status: approved\nvariant: [Base]\n")+
		mdReq("SYS-002", "Draft telemetry", "status: draft\nvariant: [Premium]\n"))
	writeFile(t, root, "sw/schema.yaml", searchSchema+"\nx-reqmd:\n  document-id: sw\n  level: software\n  upstream:\n    sources:\n      - ../sys/\n")
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+
		mdReq("SW-001", "Temperature client", "status: approved\nvariant: [Premium]\ntrace: [sys/SYS-001]\n")+
		mdReq("IMP-001", "Imported proxy", "x-reqmd.imported: true\ntrace: [sys/SYS-001]\n"))
	return root
}

// serveSearch calls the search endpoint and decodes the response envelope.
func serveSearch(t *testing.T, srv *serveData, target string) (search.Response, *httptest.ResponseRecorder) {
	t.Helper()
	rec := httptest.NewRecorder()
	srv.searchHandler(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("%s status = %d, want 200", target, rec.Code)
	}
	var resp search.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decoding %s: %v", target, err)
	}
	return resp, rec
}

// searchIDs lists the hit IDs of a response.
func searchIDs(resp search.Response) []string {
	ids := make([]string, 0, len(resp.Hits))
	for _, hit := range resp.Hits {
		ids = append(ids, hit.ID)
	}
	return ids
}

// sortedIDs lists a response's hit IDs in sorted order, for set comparisons:
// BM25 order is a ranking, not part of the contract under test here.
func sortedIDs(resp search.Response) []string {
	ids := searchIDs(resp)
	sort.Strings(ids)
	return ids
}

// TestServeSearchHandler covers the /api/search envelope: one documented hit, the
// no-store answer, and an empty result that still serializes as [].
func TestServeSearchHandler(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}

	resp, rec := serveSearch(t, srv, "/api/search?q=platform")
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("content type = %q, want application/json; charset=utf-8", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
	if resp.Query != "platform" || resp.Total != 1 || len(resp.Hits) != 1 {
		t.Fatalf("query=%q total=%d hits=%v, want one SYS-001 hit", resp.Query, resp.Total, searchIDs(resp))
	}
	hit := resp.Hits[0]
	want := search.Hit{
		ID:        "SYS-001",
		DocID:     "sys",
		DocTitle:  "System",
		Level:     "system",
		Status:    "approved",
		Verdict:   "none",
		Title:     "Platform temperature",
		Href:      "sys-requirements.html#SYS-001",
		MatchKind: "text",
	}
	if hit.ID != want.ID || hit.DocID != want.DocID || hit.DocTitle != want.DocTitle ||
		hit.Level != want.Level || hit.Status != want.Status || hit.Verdict != want.Verdict ||
		hit.Title != want.Title || hit.Href != want.Href || hit.MatchKind != want.MatchKind {
		t.Errorf("hit = %+v, want %+v", hit, want)
	}
	if resp.Semantic.Enabled || resp.Semantic.Status != "off" {
		t.Errorf("semantic = %+v, want the disabled state", resp.Semantic)
	}
	if got := resp.Facets["doc"]["sys"]; got != 1 {
		t.Errorf("facets[doc][sys] = %d, want 1", got)
	}
	if got := resp.Facets["status"]["approved"]; got != 1 {
		t.Errorf("facets[status][approved] = %d, want 1", got)
	}

	// A miss is an empty list, never null: the client iterates it.
	miss, rec := serveSearch(t, srv, "/api/search?q=nothing-matches-this")
	if miss.Total != 0 || len(miss.Hits) != 0 {
		t.Errorf("miss returned %d hits, want none", len(miss.Hits))
	}
	if !strings.Contains(rec.Body.String(), `"hits":[]`) {
		t.Errorf("empty result must serialize hits as []: %s", rec.Body.String())
	}
	if len(miss.Facets) != 4 {
		t.Errorf("facets = %v, want the four dimensions", miss.Facets)
	}
}

// TestServeSearchFilters covers the doc, level, status, verdict and attr filters
// and the facets they scope.
func TestServeSearchFilters(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	for _, tc := range []struct {
		name   string
		target string
		want   []string
	}{
		{"unfiltered", "/api/search?q=temperature", []string{"SW-001", "SYS-001"}},
		{"doc", "/api/search?q=temperature&doc=sys", []string{"SYS-001"}},
		{"level", "/api/search?q=temperature&level=system", []string{"SYS-001"}},
		{"verdict none", "/api/search?q=temperature&verdict=none", []string{"SW-001", "SYS-001"}},
		{"verdict pass", "/api/search?q=temperature&verdict=pass", nil},
		{"status draft", "/api/search?q=telemetry&status=draft", []string{"SYS-002"}},
		{"status approved excludes the draft", "/api/search?q=telemetry&status=approved", nil},
		{"attr", "/api/search?q=temperature&attr=variant%3DPremium", []string{"SW-001"}},
		{"attr and status", "/api/search?q=telemetry&attr=variant%3DPremium&status=draft", []string{"SYS-002"}},
		{"attr and doc", "/api/search?q=telemetry&attr=variant%3DPremium&doc=sw", nil},
		{"two attrs are ANDed", "/api/search?q=temperature&attr=variant%3DPremium&attr=safety.asil%3DD", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp, _ := serveSearch(t, srv, tc.target)
			if got := sortedIDs(resp); !slices.Equal(got, tc.want) {
				t.Fatalf("hits = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestServeSearchEmptyQueryWithFilter pins the documented empty-query answer: no
// hits, but facets over the records the filters select.
func TestServeSearchEmptyQueryWithFilter(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	resp, _ := serveSearch(t, srv, "/api/search?doc=sys")
	if resp.Total != 0 || len(resp.Hits) != 0 {
		t.Errorf("total=%d hits=%v, want none without a query", resp.Total, searchIDs(resp))
	}
	if got := resp.Facets["doc"]["sys"]; got != 2 {
		t.Errorf("facets[doc][sys] = %d, want 2", got)
	}
	if _, ok := resp.Facets["doc"]["sw"]; ok {
		t.Errorf("facets = %v, want no records from the filtered-out document", resp.Facets)
	}
	if got := resp.Facets["status"]["draft"]; got != 1 {
		t.Errorf("facets[status][draft] = %d, want 1", got)
	}
}

// TestServeSearchExcludesImported pins that an imported code proxy is served by
// the graph but never indexed.
func TestServeSearchExcludesImported(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	if _, ok := srv.snapshot().graph.LookupID("IMP-001"); !ok {
		t.Fatal("the fixture must serve the imported proxy as a requirement")
	}
	resp, _ := serveSearch(t, srv, "/api/search?q=proxy")
	if resp.Total != 0 || len(resp.Hits) != 0 {
		t.Errorf("imported proxy was indexed: %v", searchIDs(resp))
	}
	// It is not counted in a facet either: sw holds one authored requirement.
	resp, _ = serveSearch(t, srv, "/api/search")
	if got := resp.Facets["doc"]["sw"]; got != 1 {
		t.Errorf("facets[doc][sw] = %d, want 1", got)
	}
}

// TestServeSearchLimit covers the documented limit default and maximum.
func TestServeSearchLimit(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "many/schema.yaml", searchSchema+"\nx-reqmd:\n  document-id: many\n  level: many\n")
	var b strings.Builder
	b.WriteString("# Many\n\n")
	for i := 1; i <= 60; i++ {
		b.WriteString(mdReq(fmt.Sprintf("MANY-%03d", i), fmt.Sprintf("Widget %d", i), "status: approved\n"))
	}
	writeFile(t, root, "many/many.md", b.String())

	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	for _, tc := range []struct {
		name    string
		target  string
		wantHit int
	}{
		{"default", "/api/search?q=widget", 20},
		{"explicit", "/api/search?q=widget&limit=5", 5},
		{"above the maximum", "/api/search?q=widget&limit=999", 50},
		{"unparsable", "/api/search?q=widget&limit=many", 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp, _ := serveSearch(t, srv, tc.target)
			if resp.Total != 60 {
				t.Errorf("total = %d, want 60", resp.Total)
			}
			if len(resp.Hits) != tc.wantHit {
				t.Errorf("hits = %d, want %d", len(resp.Hits), tc.wantHit)
			}
		})
	}
}

// TestServeSearchMethodNotAllowed pins GET-only.
func TestServeSearchMethodNotAllowed(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	rec := httptest.NewRecorder()
	srv.searchHandler(rec, httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/search?q=widget", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

// TestServeSearchBeforeIndex pins the cold-start answer: no published index is an
// empty response, not a 404.
func TestServeSearchBeforeIndex(t *testing.T) {
	srv := &serveData{}
	resp, rec := serveSearch(t, srv, "/api/search?q=anything")
	if resp.Total != 0 || len(resp.Hits) != 0 {
		t.Errorf("total=%d hits=%v, want an empty answer", resp.Total, searchIDs(resp))
	}
	if resp.Semantic.Enabled || resp.Semantic.Status != "off" {
		t.Errorf("semantic = %+v, want the disabled state", resp.Semantic)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("the empty answer must not be cacheable either")
	}
}

// TestServeSearchIncrementalRebuild pins the per-file record cache: an edit
// reprojects the changed file only, a new file joins the index and a deleted
// file's records and cache entry go.
func TestServeSearchIncrementalRebuild(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	swPath := filepath.Join(root, "sw", "sw.md")
	sysPath := filepath.Join(root, "sys", "sys.md")
	if len(srv.searchCache[swPath].recs) == 0 || len(srv.searchCache[sysPath].recs) == 0 {
		t.Fatalf("cache = %d entries, want one per file", len(srv.searchCache))
	}
	swRecs := &srv.searchCache[swPath].recs[0]

	// Editing sys must leave sw's records untouched, so its file is never
	// re-read or re-parsed.
	writeFile(t, root, "sys/sys.md", "# System\n\n"+
		mdReq("SYS-001", "Platform temperature", "status: approved\nvariant: [Base]\n")+
		mdReq("SYS-002", "Draft telemetry", "status: draft\nvariant: [Premium]\n")+
		mdReq("SYS-003", "Fresh control loop", "status: approved\nvariant: [Base]\n"))
	if err := srv.apply(workspace.ChangeSet{Paths: []string{sysPath}}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if got := &srv.searchCache[swPath].recs[0]; got != swRecs {
		t.Error("an untouched file was reprojected instead of reused")
	}
	resp, _ := serveSearch(t, srv, "/api/search?q=control")
	if len(resp.Hits) != 1 || resp.Hits[0].ID != "SYS-003" {
		t.Errorf("hits = %v, want the newly added SYS-003", searchIDs(resp))
	}

	// Deleting a file drops its records from the index and the cache. The query
	// names the requirement's own title, not the new file's h1: the h1 of the
	// document's first file is its display title, and that is a facet of the
	// document, not of the file under test.
	extra := filepath.Join(root, "sw", "extra.md")
	writeFile(t, root, "sw/extra.md", "# Extra\n\n"+mdReq("EXT-001", "Extra widget", "status: approved\n"))
	if err := srv.apply(workspace.ChangeSet{Paths: []string{extra}}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if resp, _ := serveSearch(t, srv, "/api/search?q=widget"); len(resp.Hits) != 1 || resp.Hits[0].ID != "EXT-001" {
		t.Errorf("hits = %v, want the added EXT-001", searchIDs(resp))
	}
	if err := os.Remove(extra); err != nil {
		t.Fatalf("removing %s: %v", extra, err)
	}
	if err := srv.apply(workspace.ChangeSet{Paths: []string{extra}}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if _, ok := srv.searchCache[extra]; ok {
		t.Error("a deleted file kept its cache entry")
	}
	if resp, _ := serveSearch(t, srv, "/api/search?q=widget"); len(resp.Hits) != 0 {
		t.Errorf("a deleted file kept its records: %v", searchIDs(resp))
	}
}

// TestServeSearchIndexPublishesWithSnapshot pins that an index becomes
// searchable only together with the snapshot it was projected from: a request
// must never search the next tree while pages still render this one.
func TestServeSearchIndexPublishesWithSnapshot(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	sysPath := filepath.Join(root, "sys", "sys.md")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+
		mdReq("SYS-001", "Platform temperature", "status: approved\nvariant: [Base]\n")+
		mdReq("SYS-003", "Fresh control loop", "status: approved\nvariant: [Base]\n"))
	// Re-check the workspace without publishing: this is the window between
	// projecting the next tree and installing it.
	if _, err := srv.ws.Apply(workspace.ChangeSet{Paths: []string{sysPath}}); err != nil {
		t.Fatalf("applying to the workspace: %v", err)
	}
	next, err := srv.buildSnapshot()
	if err != nil {
		t.Fatalf("buildSnapshot: %v", err)
	}
	if _, ok := srv.snapshot().graph.LookupID("SYS-003"); ok {
		t.Fatal("the fixture published the next snapshot too early")
	}
	if resp, _ := serveSearch(t, srv, "/api/search?q=control"); len(resp.Hits) != 0 {
		t.Fatalf("hits = %v before the publish, want none: the index ran ahead of the pages", searchIDs(resp))
	}
	// The next snapshot's index describes exactly the tree it travels with.
	for _, rec := range next.search.Records() {
		if _, ok := next.graph.LookupID(rec.ID); !ok {
			t.Errorf("indexed %s, which the snapshot's graph does not hold", rec.ID)
		}
	}

	srv.publish(next)
	resp, _ := serveSearch(t, srv, "/api/search?q=control")
	if len(resp.Hits) != 1 || resp.Hits[0].ID != "SYS-003" {
		t.Fatalf("hits = %v after the publish, want SYS-003", searchIDs(resp))
	}
	if body := serveGet(t, srv, "/sys-requirements.html").Body.String(); !strings.Contains(body, "SYS-003") {
		t.Error("the published page does not carry the requirement the index now finds")
	}
}

// TestServeSearchHashMismatchKeepsCache pins decision D2's mid-edit rule: a file
// whose bytes no longer match the snapshot's hash keeps its previous records, and
// the mismatch never fails the snapshot. The cache entry's hash is neither the
// snapshot's nor the disk's, so neither the cache hit nor the freshness check can
// short-circuit past the mismatch branch.
func TestServeSearchHashMismatchKeepsCache(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	sysPath := filepath.Join(root, "sys", "sys.md")
	cached := srv.searchCache[sysPath]
	var fileHash [32]byte
	for _, files := range srv.snapshot().files {
		for _, f := range files {
			if f.Path == sysPath {
				fileHash = f.Hash
			}
		}
	}
	// The bytes on disk move, the workspace does not: a half-written file.
	writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-003", "Half written", "status: approved\n"))
	disk, err := os.ReadFile(sysPath)
	if err != nil {
		t.Fatalf("reading %s: %v", sysPath, err)
	}
	diskHash := sha256.Sum256(disk)
	stale := [32]byte{0x5a}
	if stale == fileHash || stale == diskHash || fileHash == diskHash {
		t.Fatal("the fixture must give the cache entry, the snapshot and the disk three different hashes")
	}
	srv.searchCache[sysPath] = cachedFileRecords{hash: stale, recs: cached.recs}

	var snap *serveSnapshot
	var buildErr error
	out := captureStderr(t, func() { snap, buildErr = srv.buildSnapshot() })
	if buildErr != nil {
		t.Fatalf("a mid-edit hash mismatch failed the snapshot: %v", buildErr)
	}
	if strings.Contains(out, "warning: search") {
		t.Errorf("stderr = %q, want no warning: the cached records are still indexed", out)
	}
	srv.publish(snap)

	// The previous records survive, and nothing from the bytes no snapshot
	// agrees with enters the index.
	if resp, _ := serveSearch(t, srv, "/api/search?q=telemetry"); len(resp.Hits) != 1 || resp.Hits[0].ID != "SYS-002" {
		t.Errorf("hits = %v, want the records the snapshot describes", searchIDs(resp))
	}
	if resp, _ := serveSearch(t, srv, "/api/search?q=platform"); len(resp.Hits) != 1 || resp.Hits[0].ID != "SYS-001" {
		t.Errorf("hits = %v, want the cached SYS-001", searchIDs(resp))
	}
	if resp, _ := serveSearch(t, srv, "/api/search?q=half"); len(resp.Hits) != 0 {
		t.Errorf("hits = %v, want nothing from the bytes no snapshot agrees with", searchIDs(resp))
	}
	// A fresh projection would have written the file hash back, so the stale one
	// proves the records came from the cache rather than a re-parse.
	if got := srv.searchCache[sysPath].hash; got != stale {
		t.Errorf("cache hash = %x, want the mismatch to keep the entry it could not refresh", got)
	}
}

// TestServeSearchColdReadLossWarns pins decision D2's one lossy path: a file
// with no cached records that cannot be projected loses its requirements for the
// cycle, so it must say so instead of dropping them silently.
func TestServeSearchColdReadLossWarns(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	sysPath := filepath.Join(root, "sys", "sys.md")
	// No cache entry and no matching bytes: the cold path loses the file.
	delete(srv.searchCache, sysPath)
	writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-009", "Unindexed control loop", "status: approved\n"))
	var snap *serveSnapshot
	var buildErr error
	out := captureStderr(t, func() { snap, buildErr = srv.buildSnapshot() })
	if buildErr != nil {
		t.Fatalf("a cold read loss failed the snapshot: %v", buildErr)
	}
	if !strings.Contains(out, "warning: search: "+sysPath) {
		t.Errorf("stderr = %q, want one warning naming %s", out, sysPath)
	}
	if got := strings.Count(out, sysPath); got != 1 {
		t.Errorf("the warning named %s %d times, want once per cycle", sysPath, got)
	}
	srv.publish(snap)

	// The other files' requirements are still indexed.
	resp, _ := serveSearch(t, srv, "/api/search?q=client")
	if len(resp.Hits) != 1 || resp.Hits[0].ID != "SW-001" {
		t.Fatalf("hits = %v, want the untouched document's SW-001", searchIDs(resp))
	}
	if resp, _ := serveSearch(t, srv, "/api/search?q=unindexed"); len(resp.Hits) != 0 {
		t.Errorf("hits = %v, want nothing from the file that could not be projected", searchIDs(resp))
	}
}

// TestServeSearchVerdictRefreshOnCacheHit pins that a verdict moved by a results
// file reaches the index even though the requirement's markdown is byte-identical:
// the cache hit re-derives the verdict, the facet and the filter follow it.
func TestServeSearchVerdictRefreshOnCacheHit(t *testing.T) {
	root := writeMeasureSpec(t)
	ctrf := filepath.Join(t.TempDir(), "run.ctrf.json")
	writeCTRFStatus(t, ctrf, "passed")
	srv, _, err := newServeData(root, []string{ctrf}, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	mdPath := filepath.Join(root, "sw", "sw.md")
	recs := &srv.searchCache[mdPath].recs[0]

	resp, _ := serveSearch(t, srv, "/api/search?q=measure")
	if len(resp.Hits) != 1 || resp.Hits[0].Verdict != "pass" {
		t.Fatalf("hits = %+v, want the passing verdict", resp.Hits)
	}
	if got := resp.Facets["verdict"]["pass"]; got != 1 {
		t.Errorf("facets[verdict][pass] = %d, want 1", got)
	}

	// Only the result moves: the markdown, and so its cache entry, stay put.
	writeCTRFStatus(t, ctrf, "failed")
	if err := srv.apply(workspace.ChangeSet{Paths: []string{ctrf}}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if got := &srv.searchCache[mdPath].recs[0]; got != recs {
		t.Error("an unchanged file was reprojected instead of reused")
	}

	resp, _ = serveSearch(t, srv, "/api/search?q=measure")
	if len(resp.Hits) != 1 || resp.Hits[0].Verdict != "fail" {
		t.Fatalf("hits = %+v, want the flipped verdict", resp.Hits)
	}
	if got := resp.Facets["verdict"]["fail"]; got != 1 {
		t.Errorf("facets[verdict][fail] = %d, want 1", got)
	}
	if _, ok := resp.Facets["verdict"]["pass"]; ok {
		t.Errorf("facets = %v, want no stale pass count", resp.Facets)
	}
	if hit, _ := serveSearch(t, srv, "/api/search?q=measure&verdict=fail"); len(hit.Hits) != 1 || hit.Hits[0].ID != "SW-001" {
		t.Errorf("verdict=fail hits = %v, want SW-001", searchIDs(hit))
	}
	if none, _ := serveSearch(t, srv, "/api/search?q=measure&verdict=pass"); len(none.Hits) != 0 {
		t.Errorf("verdict=pass hits = %v, want none", searchIDs(none))
	}
}

// TestServeSearchRefreshesCachedDocFields pins that a cache hit re-derives the
// fields a record inherits from the graph rather than from its own file: a
// schema-only cycle leaves every markdown file untouched, yet the index must
// agree with the page it is served beside.
func TestServeSearchRefreshesCachedDocFields(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	schemaPath := filepath.Join(root, "sys", "schema.yaml")
	writeFile(t, root, "sys/schema.yaml", searchSchema+"\nx-reqmd:\n  document-id: sys2\n  level: system2-level\n")
	if err := srv.apply(workspace.ChangeSet{Paths: []string{schemaPath}}); err != nil {
		t.Fatalf("apply: %v", err)
	}

	resp, _ := serveSearch(t, srv, "/api/search?q=platform")
	if len(resp.Hits) != 1 {
		t.Fatalf("hits = %v, want one SYS-001 hit", searchIDs(resp))
	}
	hit := resp.Hits[0]
	if hit.DocID != "sys2" || hit.Level != "system2-level" {
		t.Errorf("hit docId=%q level=%q, want the re-read schema's sys2/system2-level", hit.DocID, hit.Level)
	}
	if got := resp.Facets["doc"]["sys2"]; got != 1 {
		t.Errorf("facets[doc][sys2] = %d, want 1: the doc facet must follow the schema too", got)
	}
}

// TestServeSearchConcurrentReads hits the endpoint while a rebuild swaps the
// index, under -race.
func TestServeSearchConcurrentReads(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				rec := httptest.NewRecorder()
				srv.searchHandler(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/search?q=temperature", nil))
				if rec.Code != http.StatusOK {
					t.Errorf("status = %d during a rebuild", rec.Code)
					return
				}
			}
		}()
	}

	sysPath := filepath.Join(root, "sys", "sys.md")
	for i := range 5 {
		writeFile(t, root, "sys/sys.md", "# System\n\n"+
			mdReq("SYS-001", "Platform temperature", "status: approved\nvariant: [Base]\n")+
			mdReq(fmt.Sprintf("SYS-%03d", i+2), "Draft telemetry", "status: draft\nvariant: [Premium]\n"))
		if err := srv.apply(workspace.ChangeSet{Paths: []string{sysPath}}); err != nil {
			t.Fatalf("apply: %v", err)
		}
	}
	close(stop)
	wg.Wait()
}

// TestServeSearchRefreshesCachedRecordKey pins that a cache hit re-derives the
// record's global key as well: a schema edit that renames a document leaves every
// markdown file byte-identical, yet a key still spelling the old document
// collides in the index and in the engine's row maps.
func TestServeSearchRefreshesCachedRecordKey(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	schemaPath := filepath.Join(root, "sys", "schema.yaml")
	writeFile(t, root, "sys/schema.yaml", searchSchema+"\nx-reqmd:\n  document-id: sys2\n  level: system\n")
	if err := srv.apply(workspace.ChangeSet{Paths: []string{schemaPath}}); err != nil {
		t.Fatalf("apply: %v", err)
	}

	keys := make(map[string]string, 3)
	for _, rec := range srv.snapshot().search.Records() {
		if want := rec.DocID + "/" + rec.ID; rec.Key != want {
			t.Errorf("%s key = %q, want %q", rec.ID, rec.Key, want)
		}
		if prev, ok := keys[rec.Key]; ok {
			t.Errorf("%s and %s share the key %q", prev, rec.ID, rec.Key)
		}
		keys[rec.Key] = rec.ID
	}
	if _, ok := keys["sys/SYS-001"]; ok {
		t.Errorf("keys = %v, want no record still named by the old document id", keys)
	}
	for _, want := range []string{"sys2/SYS-001", "sys2/SYS-002", "sw/SW-001"} {
		if _, ok := keys[want]; !ok {
			t.Errorf("keys = %v, want %s", keys, want)
		}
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
	bigIdx := snap.byOutPath["big-requirements.html"]
	if !snap.hooks.Paginates(int(snap.graph.DocSummary(bigIdx).Count)) {
		t.Fatalf("doc count = %d, want above the pagination threshold", snap.graph.DocSummary(bigIdx).Count)
	}
	// serve always wires its search endpoint, well below any former threshold.
	if snap.hooks.SearchEndpoint != "/api/search" {
		t.Errorf("SearchEndpoint = %q, want /api/search", snap.hooks.SearchEndpoint)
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
	// The closing angle bracket keeps the check on a real attribute: prose and
	// comments in the inlined assets talk about href="" too.
	if strings.Contains(body2, `href="">`) {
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
	if !strings.Contains(homeBody, `data-search-endpoint="/api/search"`) {
		t.Error("project home does not carry the search endpoint")
	}
	if strings.Contains(homeBody, `id="project-reqs"`) {
		t.Error("serve must not embed the offline search payload")
	}

	// A hit on a paginated document links to the page that holds it. An exact ID
	// ranks first, so the hit is the requirement itself.
	resp, _ := serveSearch(t, srv, "/api/search?q=BIG-01500")
	if len(resp.Hits) == 0 || resp.Hits[0].ID != "BIG-01500" {
		t.Fatalf("hits = %v, want BIG-01500 first", searchIDs(resp))
	}
	if got := resp.Hits[0].Href; got != "big-requirements.html?page=2#BIG-01500" {
		t.Errorf("paginated hit href = %q, want big-requirements.html?page=2#BIG-01500", got)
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
	hooks := exporter.RenderHooks{PageURL: exporter.PageOutputPath, LiveReloadScript: true, SearchEndpoint: "/api/search"}
	boundaries := model.ComputeDocBoundaries(docs)
	// serve injects each page's search identity; mirror the same docID rule so
	// the export side carries the identical searchDocId byte for byte.
	searchDocID := func(doc model.Document) string {
		docIdx, ok := exporter.DocIndexByPath(g, doc.Path)
		if !ok {
			return ""
		}
		summary := g.DocSummary(docIdx)
		if summary.DocumentID != "" {
			return summary.DocumentID
		}
		rel, err := filepath.Rel(root, doc.Path)
		if err != nil || rel == "." {
			return filepath.Base(doc.Path)
		}
		return filepath.ToSlash(filepath.Clean(rel))
	}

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
			Slug:        exporter.DocSlug(current),
			Page:        1,
			Hooks:       hooks,
			SearchDocID: searchDocID(doc),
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

// TestServeDocHrefEncodesPageName pins that a served page's name is
// percent-encoded in every href while the routing map stays keyed on the raw
// file name: the browser asks for /a%23b-requirements.html and net/http decodes
// the path before the handler looks it up.
func TestServeDocHrefEncodesPageName(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a#b/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: doc\n")
	writeFile(t, root, "a#b/doc.md", "# Doc\n\n"+mdReq("DOC-001", "Requirement", "status: approved\nvariant: [Base]\n"))

	srv, _, err := newServeData(root, nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	snap := srv.snapshot()
	href := snap.docHref(0, 1)
	if href != "a%23b-requirements.html" {
		t.Fatalf("docHref = %q, want the encoded page name", href)
	}
	if req := snap.reqHref(0, "DOC-001"); req != href+"#DOC-001" {
		t.Errorf("reqHref = %q, want %q", req, href+"#DOC-001")
	}
	if home := serveGet(t, srv, "/").Body.String(); !strings.Contains(home, `href="a%23b-requirements.html"`) {
		t.Error("the project home links a document by its raw, splittable name")
	}
	rec := serveGet(t, srv, "/"+href)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /%s status = %d, want 200", href, rec.Code)
	}
}

// TestServeSearchHead pins HEAD on /api/search: the GET headers with no body,
// while other methods still answer 405 with the allowed set.
func TestServeSearchHead(t *testing.T) {
	srv, _, err := newServeData(writeSearchSpec(t), nil, nil)
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	rec := httptest.NewRecorder()
	srv.searchHandler(rec, httptest.NewRequestWithContext(context.Background(), http.MethodHead, "/api/search?q=widget", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("HEAD status = %d, want 200", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("HEAD answered a %d-byte body", rec.Body.Len())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want the GET type", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}

	rec = httptest.NewRecorder()
	srv.searchHandler(rec, httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/search?q=widget", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d, want 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("Allow = %q, want \"GET, HEAD\"", allow)
	}
}

// TestServeSSEClientCap pins the live-reload cap: past maxSSEClients the
// handler answers 503 with a retry hint instead of holding another connection.
func TestServeSSEClientCap(t *testing.T) {
	srv := &serveData{sseClients: make(map[chan struct{}]struct{})}
	for range maxSSEClients {
		srv.sseClients[make(chan struct{}, 1)] = struct{}{}
	}
	rec := httptest.NewRecorder()
	srv.sseHandler(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/events", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 past the cap", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "5" {
		t.Errorf("Retry-After = %q, want 5", got)
	}
	if len(srv.sseClients) != maxSSEClients {
		t.Errorf("clients = %d, want the cap unchanged", len(srv.sseClients))
	}
}

// TestServeSSELiveReload keeps the live-reload stream working under the cap and
// the per-write deadline: a client connects, the watcher publishes, and the
// client reads the reload event.
func TestServeSSELiveReload(t *testing.T) {
	srv := &serveData{}
	ts := httptest.NewServer(http.HandlerFunc(srv.sseHandler))
	defer ts.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL, nil)
	if err != nil {
		t.Fatalf("building request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	lines := make(chan string, 8)
	go func() {
		br := bufio.NewReader(resp.Body)
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				close(lines)
				return
			}
			lines <- strings.TrimSpace(line)
		}
	}()

	// The connected event is written after the client is registered, so it is
	// the signal that a publish will reach it.
	waitForSSELine(t, lines, "event: connected")
	srv.notifyClients()
	waitForSSELine(t, lines, "event: reload")
}

// waitForSSELine reads lines until want arrives, failing the test if the stream
// closes first.
func waitForSSELine(t *testing.T, lines <-chan string, want string) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatalf("stream closed before %q", want)
			}
			if line == want {
				return
			}
		case <-deadline:
			t.Fatalf("no %q within the deadline", want)
		}
	}
}
