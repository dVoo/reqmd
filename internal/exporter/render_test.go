package exporter

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

// testDoc builds a document with a container, requirement children, and an
// info item so the render data covers every node kind.
func testDoc() model.Document {
	child := &model.Node{
		Kind:     model.KindRequirement,
		ID:       "SYS-002",
		Title:    "Child requirement",
		Level:    3,
		Body:     "Child body.",
		ParentID: "SYS-001",
		Attrs:    map[string]any{"status": "draft", "priority": "High"},
	}
	root := &model.Node{
		Kind:     model.KindRequirement,
		ID:       "SYS-001",
		Title:    "Root requirement",
		Level:    2,
		Body:     "Root body.",
		Attrs:    map[string]any{"status": "approved", "priority": "Low", "owner": "alice"},
		Children: []*model.Node{child},
	}
	container := &model.Node{
		Kind:     model.KindSection,
		Title:    "Section",
		Level:    2,
		Body:     "Container body.",
		Children: []*model.Node{root},
	}
	info := &model.Node{Kind: model.KindSection, Title: "Note", Level: 2, Body: "Info body."}
	return model.Document{
		Path:        "/test/doc",
		Title:       "Test Document",
		SchemaTitle: "Schema Title",
		Nodes:       []*model.Node{container, info},
		XReqmd:      &model.XReqmd{DocumentID: "test", Level: "system"},
	}
}

// TestBuildRenderData_SlugAnchors covers the section anchor rules: a slug from
// the title, a deterministic suffix on collisions, and a fixed anchor for the
// untitled preamble.
func TestBuildRenderData_SlugAnchors(t *testing.T) {
	mk := func(title string) *model.Node {
		return &model.Node{Kind: model.KindSection, Title: title, Level: 2}
	}
	first := mk("General")
	second := mk("General")
	preamble := &model.Node{Kind: model.KindSection, Level: 0, Body: "Intro."}
	weird := mk("  Brakes / Hydraulics (v2)  ")
	req := &model.Node{Kind: model.KindRequirement, ID: "SYS-001", Title: "Real", Level: 2}

	rd := buildRenderData(model.Document{
		Path:  "/test/doc",
		Nodes: []*model.Node{first, second, preamble, weird, req},
	})

	want := map[*model.Node]string{
		first:    "sec-general",
		second:   "sec-general-2",
		preamble: "sec-preamble",
		weird:    "sec-brakes-hydraulics-v2",
		req:      "SYS-001",
	}
	for node, expected := range want {
		if got := rd.Anchors[node]; got != expected {
			t.Errorf("anchor for %q = %q, want %q", node.Title, got, expected)
		}
	}
}

// TestBuildRenderData_SlugNeverShadowsRequirementID guards the collision rule:
// a requirement whose ID happens to look like a section slug keeps its own
// anchor, and the section takes the next free suffix.
func TestBuildRenderData_SlugNeverShadowsRequirementID(t *testing.T) {
	req := &model.Node{Kind: model.KindRequirement, ID: "sec-general", Title: "Real", Level: 2}
	section := &model.Node{Kind: model.KindSection, Title: "General", Level: 2}

	rd := buildRenderData(model.Document{Path: "/test/doc", Nodes: []*model.Node{req, section}})

	if got := rd.Anchors[req]; got != "sec-general" {
		t.Errorf("requirement anchor = %q, want its own ID", got)
	}
	if got := rd.Anchors[section]; got != "sec-general-2" {
		t.Errorf("section anchor = %q, want sec-general-2", got)
	}
}

func TestBuildRenderData(t *testing.T) {
	doc := testDoc()
	rd := buildRenderData(doc)

	if got, want := len(rd.Nodes), len(doc.Nodes); got != want {
		t.Errorf("Nodes = %d, want %d", got, want)
	}
	// Requirements anchor on their ID; items get stable generated anchors.
	container := doc.Nodes[0]
	if got := rd.Anchors[container]; got != "sec-section" {
		t.Errorf("section anchor = %q, want sec-section", got)
	}
	if got := rd.Anchors[container.Children[0]]; got != "SYS-001" {
		t.Errorf("requirement anchor = %q, want SYS-001", got)
	}
	if got := rd.Anchors[container.Children[0].Children[0]]; got != "SYS-002" {
		t.Errorf("child anchor = %q, want SYS-002", got)
	}
	if got := rd.Anchors[doc.Nodes[1]]; got != "sec-note" {
		t.Errorf("leaf section anchor = %q, want sec-note", got)
	}

	// Filters collect values from every requirement; status is ordered
	// built-ins first.
	if got, want := rd.Filters["status"], []string{"draft", "approved"}; !reflect.DeepEqual(got, want) {
		t.Errorf("status filter = %v, want %v", got, want)
	}
	if got, want := rd.Filters["priority"], []string{"High", "Low"}; !reflect.DeepEqual(got, want) {
		t.Errorf("priority filter = %v, want %v", got, want)
	}
	if _, ok := rd.Filters["trace"]; ok {
		t.Error("trace must never become a filter")
	}

	// Status breakdown counts the implicit approved default.
	if len(rd.StatusBreakdown) != 2 {
		t.Fatalf("status breakdown = %+v, want 2 entries", rd.StatusBreakdown)
	}
	if rd.StatusBreakdown[0].Value != "draft" || rd.StatusBreakdown[0].Count != 1 {
		t.Errorf("breakdown[0] = %+v", rd.StatusBreakdown[0])
	}
	if rd.StatusBreakdown[1].Value != "approved" || rd.StatusBreakdown[1].Count != 1 {
		t.Errorf("breakdown[1] = %+v", rd.StatusBreakdown[1])
	}
}

func TestBuildRenderDataIgnoreStatus(t *testing.T) {
	doc := testDoc()
	doc.XReqmd.IgnoreStatus = true
	rd := buildRenderData(doc)
	if _, ok := rd.Filters["status"]; ok {
		t.Error("status filter must be hidden for ignore-status documents")
	}
	if len(rd.StatusBreakdown) != 0 {
		t.Error("status breakdown must be hidden for ignore-status documents")
	}
}

func TestBuildFiltersOmitsSingleValueAttrs(t *testing.T) {
	reqs := []*model.Node{
		{ID: "A", Attrs: map[string]any{"status": "approved", "owner": "alice"}},
		{ID: "B", Attrs: map[string]any{"status": "approved", "owner": "alice"}},
	}
	doc := model.Document{Path: "/d"}
	got, omitted := buildFilters(reqs, doc)
	if len(got) != 0 {
		t.Errorf("filters = %v, want empty (single distinct values)", got)
	}
	if len(omitted) != 0 {
		t.Errorf("omitted = %v, want empty (nothing structured)", omitted)
	}
}

// TestBuildFilters_ExcludesStructuredAndMixedAttrs guards the whole attribute:
// one structured value anywhere disqualifies the menu, and scalar arrays and
// trace keep their existing treatment.
func TestBuildFilters_ExcludesStructuredAndMixedAttrs(t *testing.T) {
	reqs := []*model.Node{
		{ID: "A", Attrs: map[string]any{
			"meta":   map[string]any{"owner": "billing-team"},
			"risks":  []any{map[string]any{"severity": "high"}, map[string]any{"severity": "low"}},
			"matrix": []any{[]any{1, 2}, []any{3, 4}},
			"fixes":  "SW-001",
			"tags":   []any{"billing", "export"},
			"trace":  []any{"remote/REMOTE-001"},
			"status": "approved",
			"owner":  "alice",
		}},
		{ID: "B", Attrs: map[string]any{
			"fixes":  map[string]any{"commit": "abc"},
			"tags":   []any{"ledger"},
			"status": "draft",
			"owner":  "bob",
		}},
	}
	filters, omitted := buildFilters(reqs, model.Document{Path: "/d"})

	for _, attr := range []string{"meta", "risks", "matrix", "fixes"} {
		if _, ok := filters[attr]; ok {
			t.Errorf("filters contains %q; structured attributes must not get a menu", attr)
		}
	}
	if got, want := filters["tags"], []string{"billing", "export", "ledger"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tags filter = %v, want %v", got, want)
	}
	wantOmitted := []string{"fixes", "matrix", "meta", "risks"}
	if !reflect.DeepEqual(omitted, wantOmitted) {
		t.Errorf("omitted = %v, want %v", omitted, wantOmitted)
	}
}

func TestBuildFiltersStatusOrdering(t *testing.T) {
	reqs := []*model.Node{
		{ID: "A", Attrs: map[string]any{"status": "review"}},
		{ID: "B", Attrs: map[string]any{"status": "approved"}},
		{ID: "C", Attrs: map[string]any{"status": "draft"}},
		{ID: "D", Attrs: map[string]any{"status": "zzz"}},
	}
	doc := model.Document{XReqmd: &model.XReqmd{AdditionalStatusValues: []string{"review"}}}
	filters, omitted := buildFilters(reqs, doc)
	got := filters["status"]
	want := []string{"draft", "approved", "review", "zzz"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("status filter = %v, want %v", got, want)
	}
	if len(omitted) != 0 {
		t.Errorf("omitted = %v, want empty", omitted)
	}
}

func TestNormalizeAttrValue(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want []string
	}{
		{"nil", nil, nil},
		{"string", "x", []string{"x"}},
		{"int", 3, []string{"3"}},
		{"bool", true, []string{"true"}},
		{"string slice", []string{"a", "b"}, []string{"a", "b"}},
		{"any slice", []any{"a", 1, nil, map[string]any{"x": 1}}, []string{"a", "1"}},
		{"nested array slice", []any{[]any{1, 2}, "ok"}, []string{"ok"}},
		{"string slice element", []any{[]string{"a"}, "ok"}, []string{"ok"}},
		{"map", map[string]any{"x": 1}, nil},
		{"empty any slice", []any{}, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeAttrValue(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("normalizeAttrValue(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestSortedStatusValues(t *testing.T) {
	got := sortedStatusValues(
		[]string{"zzz", "b-review", "approved", "draft"},
		[]string{"b-review"},
	)
	want := []string{"draft", "approved", "b-review", "zzz"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sortedStatusValues = %v, want %v", got, want)
	}
}

func TestItemHeadingTagNativeLevels(t *testing.T) {
	// Top-level items never render as h1 (that is the document title); nested
	// items keep their native depth, still capped at h6.
	tests := []struct {
		level   int
		isChild bool
		want    string
	}{
		{0, false, "h2"},
		{1, false, "h2"},
		{2, false, "h2"},
		{3, false, "h3"},
		{6, false, "h6"},
		{7, false, "h6"},
		{2, true, "h3"},
		{3, true, "h3"},
		{4, true, "h4"},
		{7, true, "h6"},
		// A nested node at the document's own heading depth still renders below
		// the title: an h2 child of a level-1 section is an h3.
		{0, true, "h3"},
		{1, true, "h3"},
	}
	for _, tt := range tests {
		if got := itemHeadingTag(tt.level, tt.isChild); got != tt.want {
			t.Errorf("itemHeadingTag(%d, %v) = %q, want %q", tt.level, tt.isChild, got, tt.want)
		}
	}
}

func TestDocTitleFallback(t *testing.T) {
	if got := docTitle(model.Document{Path: "/p"}); got != "" {
		t.Errorf("docTitle without title = %q, want empty", got)
	}
	if got := docTitle(model.Document{Title: "H1"}); got != "H1" {
		t.Errorf("docTitle = %q, want H1", got)
	}
	if got := docTitle(model.Document{SchemaTitle: "Schema"}); got != "Schema" {
		t.Errorf("docTitle schema fallback = %q, want Schema", got)
	}
}

func TestAttributeColumns(t *testing.T) {
	doc := testDoc()
	doc.Properties = []string{"status", "trace", "priority", "owner"}
	got := attributeColumns(doc, doc.Properties)
	want := []string{"priority", "owner"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("attributeColumns = %v, want %v", got, want)
	}
}

func TestBuildPageModel(t *testing.T) {
	doc := testDoc()
	rd := buildRenderData(doc)
	m := buildPageModel(doc, rd, nil, nil, doc.Properties)

	if m.Doc.Title != "Test Document" {
		t.Errorf("doc title = %q", m.Doc.Title)
	}
	if m.Doc.Level != "system" || m.Doc.DocumentID != "test" {
		t.Errorf("doc meta = %+v", m.Doc)
	}
	if m.DefaultStatus != model.StatusApproved {
		t.Errorf("default status = %q", m.DefaultStatus)
	}
	if len(m.Nodes) != 4 {
		t.Fatalf("nodes = %d, want 4", len(m.Nodes))
	}
	// Node order is document order, depth-first: container, SYS-001,
	// SYS-002, info.
	wantIDs := []string{"sec-section", "SYS-001", "SYS-002", "sec-note"}
	for i, id := range wantIDs {
		if m.Nodes[i].ID != id {
			t.Errorf("node[%d].ID = %q, want %q", i, m.Nodes[i].ID, id)
		}
	}
	var container *pageNode
	for i := range m.Nodes {
		if m.Nodes[i].ID == "sec-section" {
			container = &m.Nodes[i]
		}
	}
	if container == nil || container.Type != "section" {
		t.Errorf("section node = %+v, want type section", container)
	}
	// The model deliberately carries no body: the Document view is the single
	// representation of requirement prose.
	data, _ := json.Marshal(m)
	if strings.Contains(string(data), "Root body.") {
		t.Error("page model must not duplicate requirement bodies")
	}
	if strings.Contains(string(data), `"trace"`) {
		t.Error("page model must not carry the raw trace attribute")
	}
}

func TestBuildPageModelResolveLink(t *testing.T) {
	doc := testDoc()
	rd := buildRenderData(doc)
	m := buildPageModel(doc, rd, nil, func(id string) string { return "other.html#" + id }, doc.Properties)
	var sys *pageNode
	for i := range m.Nodes {
		if m.Nodes[i].ID == "SYS-001" {
			sys = &m.Nodes[i]
		}
	}
	if sys == nil {
		t.Fatal("SYS-001 not in model")
	}
	if sys.Attrs["status"] != "approved" {
		t.Errorf("attrs = %v", sys.Attrs)
	}
}

func TestDocTitleFallsBackToDirBaseInExport(t *testing.T) {
	var buf strings.Builder
	doc := model.Document{Path: "/no/title", Nodes: []*model.Node{{ID: "R-1"}}}
	if err := RenderDocPage(&buf, DocPageSpec{Doc: doc}); err != nil {
		t.Fatalf("export: %v", err)
	}
	if !strings.Contains(buf.String(), "<title>title</title>") {
		t.Error("title should fall back to the document directory base name")
	}
}

// TestRootPrefix pins the prefix that turns a root-relative export href into a
// page-relative one: empty beside index.html, "../" per directory level below.
func TestRootPrefix(t *testing.T) {
	tests := []struct {
		indexHref string
		want      string
	}{
		{"index.html", ""},
		{"../index.html", "../"},
		{"../../index.html", "../../"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := rootPrefix(tt.indexHref); got != tt.want {
			t.Errorf("rootPrefix(%q) = %q, want %q", tt.indexHref, got, tt.want)
		}
	}
}

// TestRenderDocPageBodyChrome pins the body attributes the client reads: the
// page kind, the root prefix of a page below the export root, and the search
// endpoint only when serving.
func TestRenderDocPageBodyChrome(t *testing.T) {
	doc := model.Document{Path: "/spec/leaf", Title: "Leaf", Nodes: []*model.Node{{ID: "LEAF-001", Kind: model.KindRequirement}}}

	render := func(spec DocPageSpec) string {
		var buf strings.Builder
		if err := RenderDocPage(&buf, spec); err != nil {
			t.Fatalf("RenderDocPage: %v", err)
		}
		return buf.String()
	}

	root := render(DocPageSpec{Doc: doc})
	if !strings.Contains(root, `<body data-page="document">`) {
		t.Error("a page at the export root carries no prefix")
	}
	if strings.Contains(root, "data-search-endpoint") {
		t.Error("an exported page carries no search endpoint")
	}

	nested := render(DocPageSpec{Doc: doc, IndexHref: "../index.html"})
	if !strings.Contains(nested, `data-root-prefix="../"`) {
		t.Error("a page one level below the export root needs the ../ prefix")
	}
	if !strings.Contains(nested, `class="icon-btn" data-action="palette"`) {
		t.Error("a document page keeps its palette button")
	}

	served := render(DocPageSpec{Doc: doc, Hooks: RenderHooks{SearchEndpoint: "/api/search"}})
	if !strings.Contains(served, `data-search-endpoint="/api/search"`) {
		t.Error("a served page must carry the search endpoint")
	}
}

// TestRenderDocPageEscapesFilterAttributeNames pins the attribute context of
// the filter toolbar: an attribute name is written into data-filter-attr and
// data-filter-group, so a name carrying markup must be escaped instead of
// closing the attribute and injecting an element.
func TestRenderDocPageEscapesFilterAttributeNames(t *testing.T) {
	hostile := `"><img src=x onerror=alert(1)>`
	doc := model.Document{Path: "/spec/leaf", Title: "Leaf", Nodes: []*model.Node{
		{ID: "LEAF-001", Kind: model.KindRequirement, Attrs: map[string]any{hostile: "a"}},
		{ID: "LEAF-002", Kind: model.KindRequirement, Attrs: map[string]any{hostile: "b"}},
	}}
	var buf strings.Builder
	if err := RenderDocPage(&buf, DocPageSpec{Doc: doc}); err != nil {
		t.Fatalf("RenderDocPage: %v", err)
	}
	page := buf.String()
	if i := strings.Index(page, "<img"); i >= 0 {
		start := max(0, i-80)
		t.Errorf("an attribute name broke out of its filter markup: %q", page[start:min(len(page), i+80)])
	}
	escaped := `&#34;&gt;&lt;img src=x onerror=alert(1)&gt;`
	for _, attr := range []string{"data-filter-attr", "data-filter-group", "data-filter-count"} {
		if !strings.Contains(page, attr+`="`+escaped) {
			t.Errorf("%s is missing the escaped attribute name", attr)
		}
	}
}

// TestLiveReloadDispatchesCancelableReload pins the SSE contract: the snippet
// announces the reload through a cancelable event and reloads only when it was
// not cancelled, so the client can hold the page open mid-search.
func TestLiveReloadDispatchesCancelableReload(t *testing.T) {
	for _, want := range []string{
		"new EventSource('/events')",
		"new CustomEvent('reqmd:reload',{cancelable:true})",
		"if(document.dispatchEvent(",
		"location.reload()",
	} {
		if !strings.Contains(liveReloadScript, want) {
			t.Errorf("liveReloadScript is missing %q", want)
		}
	}
	if strings.Contains(liveReloadScript, "import ") || strings.Contains(liveReloadScript, "type=\"module\"") {
		t.Error("the reload snippet must stay a classic script")
	}
}
