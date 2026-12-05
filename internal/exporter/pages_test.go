package exporter

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// pagedDoc is a document of `sections` top-level sections, each holding
// `perSection` requirements.
func pagedDoc(sections, perSection int) model.Document {
	doc := model.Document{
		Path:        "/spec/paged",
		SchemaTitle: "Paged",
		Properties:  []string{"status"},
	}
	for s := range sections {
		sec := &model.Node{Kind: model.KindSection, Title: fmt.Sprintf("Section %d", s)}
		for r := range perSection {
			sec.Children = append(sec.Children, &model.Node{
				Kind:   model.KindRequirement,
				ID:     fmt.Sprintf("REQ-%d-%d", s, r),
				Title:  fmt.Sprintf("Requirement %d %d", s, r),
				Source: "/spec/paged/a.md",
				Attrs:  map[string]any{"status": "approved"},
			})
		}
		doc.Nodes = append(doc.Nodes, sec)
	}
	return doc
}

// pagerHooks paginates aggressively so a small fixture exercises the >threshold
// code path.
func pagerHooks(threshold, size int) RenderHooks {
	return RenderHooks{
		PageURL:             PageOutputPath,
		PaginationThreshold: threshold,
		PageSize:            size,
	}
}

// TestOutputPaths keeps the plain leaf-based name while leaf names are unique
// (so existing exports stay byte-identical) and disambiguates collisions with
// parent segments.
func TestOutputPaths(t *testing.T) {
	unique := []model.Document{{Path: "/spec/01-a"}, {Path: "/spec/02-b"}}
	got := OutputPaths(unique)
	if got["/spec/01-a"] != "01-a-requirements.html" || got["/spec/02-b"] != "02-b-requirements.html" {
		t.Fatalf("unique leaf names = %v, want plain page names", got)
	}

	colliding := []model.Document{
		{Path: "/spec/system"},
		{Path: "/spec/software"},
		{Path: "/x/system"},
		{Path: "/y/system"},
	}
	got = OutputPaths(colliding)
	if got["/spec/system"] != "spec-system-requirements.html" || got["/x/system"] != "x-system-requirements.html" {
		t.Errorf("colliding names = %v, want parent-segment prefixes", got)
	}
	if got["/spec/software"] != "software-requirements.html" {
		t.Errorf("software = %q, want the plain leaf name", got["/spec/software"])
	}
	seen := map[string]bool{}
	for dir, name := range got {
		if seen[name] {
			t.Errorf("two documents map to %q", name)
		}
		seen[name] = true
		if strings.ContainsAny(name, `/\`) {
			t.Errorf("%s = %q, want a bare file name", dir, name)
		}
	}

	// A plain leaf name is never stolen by a disambiguated candidate.
	mixed := []model.Document{{Path: "/a/x-sys"}, {Path: "/b/x/sys"}, {Path: "/c/x/sys"}}
	got = OutputPaths(mixed)
	seen = map[string]bool{}
	for _, name := range got {
		if seen[name] {
			t.Fatalf("mixed collisions map to %q twice: %v", name, got)
		}
		seen[name] = true
	}
}

// TestCSVOutputPaths pins that the CSV file names disambiguate exactly like the
// page names: a flat -o directory would otherwise let two documents whose
// directory leaf names match overwrite each other at exit 0.
func TestCSVOutputPaths(t *testing.T) {
	unique := []model.Document{{Path: "/spec/01-a"}, {Path: "/spec/02-b"}}
	got := CSVOutputPaths(unique)
	if got["/spec/01-a"] != "01-a-requirements.csv" || got["/spec/02-b"] != "02-b-requirements.csv" {
		t.Fatalf("unique leaf names = %v, want plain CSV names", got)
	}

	colliding := []model.Document{{Path: "/x/api"}, {Path: "/y/api"}}
	got = CSVOutputPaths(colliding)
	if got["/x/api"] != "x-api-requirements.csv" || got["/y/api"] != "y-api-requirements.csv" {
		t.Fatalf("colliding names = %v, want parent-segment prefixes", got)
	}
	seen := map[string]bool{}
	for dir, name := range got {
		if seen[name] {
			t.Errorf("two documents map to %q", name)
		}
		seen[name] = true
		if strings.ContainsAny(name, `/\`) {
			t.Errorf("%s = %q, want a bare file name", dir, name)
		}
		if !strings.HasSuffix(name, ".csv") {
			t.Errorf("%s = %q, want a .csv file name", dir, name)
		}
	}
}

// TestPageHref pins the href encoding of output paths: identity on ordinary
// ASCII names (so existing exports stay byte-identical), one escape per path
// segment for a name the browser would otherwise split, and a path that decodes
// back to the file on disk.
func TestPageHref(t *testing.T) {
	tests := []struct{ path, want string }{
		{"sys-requirements.html", "sys-requirements.html"},
		{"../../index.html", "../../index.html"},
		{"a/sys/sys-requirements-p2.html", "a/sys/sys-requirements-p2.html"},
		{"a#b-requirements.html", "a%23b-requirements.html"},
		{"a?x=1-requirements.html", "a%3Fx=1-requirements.html"},
		{"a%b-requirements.html", "a%25b-requirements.html"},
		{"a:b", "a%3Ab"},
		{"a#b/a#b-requirements.html", "a%23b/a%23b-requirements.html"},
		{"a b", "a%20b"},
		{"d\u00f3c-requirements.html", "d%C3%B3c-requirements.html"},
	}
	for _, tt := range tests {
		if got := PageHref(tt.path); got != tt.want {
			t.Errorf("PageHref(%q) = %q, want %q", tt.path, got, tt.want)
		}
		if decoded, err := url.PathUnescape(PageHref(tt.path)); err != nil || decoded != tt.path {
			t.Errorf("PageHref(%q) decodes to %q (err %v), want the path back", tt.path, decoded, err)
		}
	}
}

// TestRenderDocPageSinglePage pins that below the threshold the shared renderer
// emits one page with no pagination markup.
func TestRenderDocPageSinglePage(t *testing.T) {
	doc := basicDoc()

	var plain strings.Builder
	if err := RenderDocPage(&plain, DocPageSpec{Doc: doc, Properties: doc.Properties}); err != nil {
		t.Fatalf("RenderDocPage: %v", err)
	}
	if strings.Contains(plain.String(), `class="pager"`) {
		t.Error("a single-page document must not carry pagination navigation")
	}
	if DocPageCount(doc, RenderHooks{}) != 1 {
		t.Error("a small document must render as one page")
	}
}

// TestRenderDocPagePaginates covers the >threshold contract: 1,000-size pages
// of whole top-level subtrees, page-local content, and the pager links.
func TestRenderDocPagePaginates(t *testing.T) {
	doc := pagedDoc(5, 5) // 25 requirements in 5 sections of 5
	hooks := pagerHooks(10, 10)

	pages := DocumentPages(doc, hooks)
	if len(pages) != 3 {
		t.Fatalf("pages = %d, want 3", len(pages))
	}
	if len(pages[0]) != 10 || len(pages[2]) != 5 {
		t.Errorf("page sizes = %d/%d, want 10/5", len(pages[0]), len(pages[2]))
	}
	if DocPageCount(doc, hooks) != len(pages) {
		t.Error("DocPageCount disagrees with DocumentPages")
	}

	var buf strings.Builder
	if err := RenderDocPage(&buf, DocPageSpec{Graph: graphFor(t, doc), Doc: doc, Properties: doc.Properties, Slug: "paged", Page: 2, Hooks: hooks}); err != nil {
		t.Fatalf("RenderDocPage: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		`Page 2 of 3`,
		`requirements 11–20 of 25`,
		`rel="next" href="paged-requirements-p3.html"`,
		`rel="prev" href="paged-requirements.html"`,
		`id="REQ-2-0"`,
		`id="REQ-3-4"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("page 2 missing %q", want)
		}
	}
	// A section is never split across pages, so page 1's requirements are
	// absent.
	if strings.Contains(out, `id="REQ-0-0"`) || strings.Contains(out, `id="REQ-4-0"`) {
		t.Error("page 2 leaked requirements from another page")
	}
}

// hasSearchIndexTag reports whether a page references the export index as a
// script tag. The inlined client bundle mentions the file name too, so the
// check is on the markup, not the bare string.
func hasSearchIndexTag(page string) bool {
	return strings.Contains(page, `search-index.js" defer></script>`)
}

// TestRenderIndexSearchMode covers the endpoint as the single mode switch: a
// served home wires the client to the live endpoint and references no index
// file, while an exported home references the offline index and no endpoint.
// The palette chrome is the same in both, so the home is searchable either way.
func TestRenderIndexSearchMode(t *testing.T) {
	small := pagedDoc(2, 5)
	href := func(string) string { return "page.html" }

	build := func(hooks RenderHooks) string {
		p := NewProjectIndex(graphFor(t, small), []model.Document{small}, href, hooks)
		var buf strings.Builder
		if err := RenderIndex(&buf, p); err != nil {
			t.Fatalf("RenderIndex: %v", err)
		}
		return buf.String()
	}
	chrome := []string{
		`data-page="project"`,
		`data-action="palette"`,
		`id="palette"`,
		`id="shortcuts"`,
		`data-palette-scope`,
	}

	exported := build(RenderHooks{})
	if !strings.Contains(exported, `<script src="search-index.js" defer></script>`) {
		t.Error("an export must reference the offline search index at the export root")
	}
	if strings.Contains(exported, "data-search-endpoint") {
		t.Error("an export must not carry a search endpoint")
	}
	if strings.Contains(exported, "data-root-prefix") {
		t.Error("the project home is written at the export root and carries no prefix")
	}
	for _, want := range chrome {
		if !strings.Contains(exported, want) {
			t.Errorf("exported home is missing %q", want)
		}
	}

	var want strings.Builder
	p := NewProjectIndex(graphFor(t, small), []model.Document{small}, href, RenderHooks{})
	if err := p.Export(&want); err != nil {
		t.Fatalf("ProjectIndex.Export: %v", err)
	}
	if exported != want.String() {
		t.Error("RenderIndex differs from ProjectIndex.Export")
	}

	// Pagination alone does not affect the index reference: the endpoint decides.
	pagerOnly := build(RenderHooks{PaginationThreshold: 5, PageSize: 5})
	if !hasSearchIndexTag(pagerOnly) {
		t.Error("pagination alone must not drop the offline search index reference")
	}

	served := build(RenderHooks{PaginationThreshold: 5, PageSize: 5, SearchEndpoint: "/api/search"})
	if hasSearchIndexTag(served) {
		t.Error("a served home must not reference the export index file")
	}
	if !strings.Contains(served, `data-search-endpoint="/api/search"`) {
		t.Error("a served home must carry the search endpoint")
	}
	for _, want := range chrome {
		if !strings.Contains(served, want) {
			t.Errorf("served home is missing %q", want)
		}
	}
}

// TestRenderDocPageSearchIndexScript pins the page side of the export index:
// every exported document page loads the one file by its root prefix, before
// the inline app script, with no ES module and no server-only reference.
func TestRenderDocPageSearchIndexScript(t *testing.T) {
	render := func(hooks RenderHooks, indexHref string) string {
		var buf strings.Builder
		err := RenderDocPage(&buf, DocPageSpec{Doc: pagedDoc(2, 2), IndexHref: indexHref, Hooks: hooks})
		if err != nil {
			t.Fatalf("RenderDocPage: %v", err)
		}
		return buf.String()
	}

	flat := render(RenderHooks{}, "index.html")
	if !strings.Contains(flat, `<script src="search-index.js" defer></script>`) {
		t.Error("a flat export page must load the index beside it")
	}

	nested := render(RenderHooks{}, "../index.html")
	if !strings.Contains(nested, `<script src="../search-index.js" defer></script>`) {
		t.Error("a nested export page must climb to the index at the export root")
	}

	for name, out := range map[string]string{"flat": flat, "nested": nested} {
		if strings.Contains(out, `type="module"`) {
			t.Errorf("%s page uses an ES module, which file:// blocks", name)
		}
		// The inline app script is the first bare <script> in the page; the index
		// reference must precede it, so the client can read the file it loads.
		if strings.Index(out, "search-index.js") > strings.Index(out, "<script>\n") {
			t.Errorf("%s page references the index after the inline app script", name)
		}
	}

	served := render(RenderHooks{SearchEndpoint: "/api/search"}, "index.html")
	if hasSearchIndexTag(served) {
		t.Error("a served page must not reference the export index file")
	}
	if !strings.Contains(served, `data-search-endpoint="/api/search"`) {
		t.Error("a served page must carry the live search endpoint")
	}
}

// unevenDoc is a document of two sections with 3 and 12 requirements, which
// tells rank pagination (serve) apart from subtree packing (export html).
func unevenDoc() model.Document {
	doc := pagedDoc(0, 0)
	doc.Nodes = nil
	for s, count := range []int{3, 12} {
		sec := &model.Node{Kind: model.KindSection, Title: fmt.Sprintf("Section %d", s)}
		for r := range count {
			sec.Children = append(sec.Children, &model.Node{
				Kind:   model.KindRequirement,
				ID:     fmt.Sprintf("REQ-%d-%d", s, r),
				Title:  fmt.Sprintf("Requirement %d %d", s, r),
				Source: "/spec/paged/a.md",
				Attrs:  map[string]any{"status": "approved"},
			})
		}
		doc.Nodes = append(doc.Nodes, sec)
	}
	return doc
}

// TestRenderDocPageRankPagination pins serve's page slicing: exactly pageSize
// requirements per page in rank order, a spanning section kept (pruned) on both
// pages, and the same pager links as subtree packing.
func TestRenderDocPageRankPagination(t *testing.T) {
	doc := unevenDoc()
	hooks := pagerHooks(10, 10)
	hooks.PageByRank = true

	if got := DocPageCount(doc, hooks); got != 2 {
		t.Fatalf("pages = %d, want 2", got)
	}
	pages := DocumentPages(doc, hooks)
	if len(pages[0]) != 10 || len(pages[1]) != 5 {
		t.Fatalf("page sizes = %d/%d, want 10/5", len(pages[0]), len(pages[1]))
	}

	render := func(page int) string {
		var buf strings.Builder
		err := RenderDocPage(&buf, DocPageSpec{
			Graph: graphFor(t, doc), Doc: doc, Properties: doc.Properties,
			Slug: "paged", Page: page, Hooks: hooks,
		})
		if err != nil {
			t.Fatalf("RenderDocPage(%d): %v", page, err)
		}
		return buf.String()
	}
	first, second := render(1), render(2)
	if !strings.Contains(first, `id="REQ-0-2"`) || !strings.Contains(first, `id="REQ-1-6"`) {
		t.Error("page 1 should hold ranks 1-10")
	}
	if !strings.Contains(second, `requirements 11–15 of 15`) {
		t.Errorf("page 2 pager text is wrong")
	}
	if !strings.Contains(second, `id="REQ-1-7"`) || strings.Contains(second, `id="REQ-1-0"`) {
		t.Error("page 2 should hold ranks 11-15 only")
	}
	// The section spanning the boundary keeps its heading on both pages.
	if !strings.Contains(second, "Section 1") {
		t.Error("page 2 lost the heading of the section it continues")
	}
	if !strings.Contains(first, `rel="next" href="paged-requirements-p2.html"`) {
		t.Error("page 1 is missing its next-page link")
	}
}

// TestPageOf pins the O(1) requirement-to-page answer serve builds deep links
// from.
func TestPageOf(t *testing.T) {
	doc := pagedDoc(4, 30) // 120 requirements in rank order
	g, err := graph.New([]model.Document{doc}, nil)
	if err != nil {
		t.Fatalf("graph.New: %v", err)
	}
	hooks := pagerHooks(100, 10)
	idx, ok := g.LookupID("REQ-2-5") // rank 65
	if !ok {
		t.Fatal("REQ-2-5 missing from the graph")
	}
	if got := PageOf(g, idx, hooks); got != 7 {
		t.Errorf("PageOf(REQ-2-5) = %d, want 7", got)
	}
	// Below the threshold everything is page 1.
	if got := PageOf(g, idx, pagerHooks(1000, 10)); got != 1 {
		t.Errorf("PageOf below the threshold = %d, want 1", got)
	}
}
