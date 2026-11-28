package exporter

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

// pagedDoc is a document of `sections` top-level sections, each holding
// `perSection` requirements.
func pagedDoc(sections, perSection int) model.Document {
	doc := model.Document{
		Path:       "/spec/paged",
		Schema:     schemaWithTitle("Paged"),
		Properties: []string{"status"},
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

// TestRenderDocPageSinglePage pins that below the threshold the shared renderer
// emits exactly the page HTML.Export emits, with no pagination markup.
func TestRenderDocPageSinglePage(t *testing.T) {
	doc := basicDoc()
	an := analysisFor(t, doc)

	var want strings.Builder
	if err := (&HTML{}).Export(&want, doc, doc.Properties); err != nil {
		t.Fatalf("HTML.Export: %v", err)
	}
	var got strings.Builder
	if err := RenderDocPage(&got, DocPageSpec{Analysis: an, Doc: doc, Properties: doc.Properties}); err != nil {
		t.Fatalf("RenderDocPage: %v", err)
	}
	// HTML.Export carries no analysis; compare against an explicitly nil one.
	var plain strings.Builder
	if err := RenderDocPage(&plain, DocPageSpec{Doc: doc, Properties: doc.Properties}); err != nil {
		t.Fatalf("RenderDocPage: %v", err)
	}
	if plain.String() != want.String() {
		t.Error("RenderDocPage differs from HTML.Export below the pagination threshold")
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
	if err := RenderDocPage(&buf, DocPageSpec{Analysis: analysisFor(t, doc), Doc: doc, Properties: doc.Properties, Slug: "paged", Page: 2, Hooks: hooks}); err != nil {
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

	// --single-file keeps one page per document.
	one := RenderHooks{NoPagination: true}
	if got := DocPageCount(doc, one); got != 1 {
		t.Errorf("NoPagination pages = %d, want 1", got)
	}
}

// TestRenderIndexSearchPayload covers the search-index carve-out: below the
// threshold the index is embedded and the page is unchanged; above it the
// payload is omitted and a note or a search endpoint takes its place.
func TestRenderIndexSearchPayload(t *testing.T) {
	small := pagedDoc(2, 5)
	an := analysisFor(t, small)
	href := func(string) string { return "page.html" }

	build := func(docs []model.Document, hooks RenderHooks) string {
		p := NewProjectIndex(docs, an, BuildTitleMap(docs), href)
		p.SetHooks(hooks)
		var buf strings.Builder
		if err := RenderIndex(&buf, p); err != nil {
			t.Fatalf("RenderIndex: %v", err)
		}
		return buf.String()
	}

	below := build([]model.Document{small}, RenderHooks{})
	if !strings.Contains(below, `id="project-reqs"`) {
		t.Error("below the threshold the search index must stay embedded")
	}
	var want strings.Builder
	p := NewProjectIndex([]model.Document{small}, an, BuildTitleMap([]model.Document{small}), href)
	if err := p.Export(&want); err != nil {
		t.Fatalf("ProjectIndex.Export: %v", err)
	}
	if below != want.String() {
		t.Error("RenderIndex differs from ProjectIndex.Export below the threshold")
	}

	above := build([]model.Document{small}, pagerHooks(5, 5))
	if strings.Contains(above, `id="project-reqs"`) {
		t.Error("above the threshold the inline search payload must be omitted")
	}
	if !strings.Contains(above, searchPlaceholder) {
		t.Error("an archival export above the threshold must explain the missing search")
	}

	served := build([]model.Document{small}, RenderHooks{PaginationThreshold: 5, SearchEndpoint: "/api/search"})
	if strings.Contains(served, `id="project-reqs"`) {
		t.Error("a served index above the threshold must not embed the payload")
	}
	if !strings.Contains(served, `data-search-endpoint="/api/search"`) {
		t.Error("a served index must wire the search input to its endpoint")
	}
}
