package exporter

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// graphFor builds the requirement graph the views read their state from.
func graphFor(t *testing.T, docs ...model.Document) graph.QueryGraph {
	t.Helper()
	return filteredGraph(t, nil, docs...)
}

// filteredGraph builds the same graph with an active --filter view holding
// exactly keep. A nil keep means unfiltered.
func filteredGraph(t *testing.T, keep []string, docs ...model.Document) graph.QueryGraph {
	t.Helper()
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("graph.New: %v", err)
	}
	if keep != nil {
		set := make(map[string]struct{}, len(keep))
		for _, id := range keep {
			set[id] = struct{}{}
		}
		g.SetFilter(set)
	}
	return g
}

// exportPage renders one document without a graph and returns the HTML.
func exportPage(t *testing.T, doc model.Document, props []string) string {
	t.Helper()
	return exportPageGraph(t, nil, doc, props)
}

// exportPageGraph renders one document against a graph and returns the HTML.
func exportPageGraph(t *testing.T, g graph.QueryGraph, doc model.Document, props []string) string {
	t.Helper()
	var buf strings.Builder
	if err := RenderDocPage(&buf, DocPageSpec{Graph: g, Doc: doc, Properties: props}); err != nil {
		t.Fatalf("HTML export: %v", err)
	}
	return buf.String()
}

// pageModelOf extracts and decodes the embedded page model.
func pageModelOf(t *testing.T, output string) pageModel {
	t.Helper()
	re := regexp.MustCompile(`(?s)<script type="application/json" id="req-model">(.*?)</script>`)
	m := re.FindStringSubmatch(output)
	if m == nil {
		t.Fatal("req-model script not found")
	}
	var model pageModel
	if err := json.Unmarshal([]byte(m[1]), &model); err != nil {
		t.Fatalf("decoding req-model: %v", err)
	}
	return model
}

func basicDoc() model.Document {
	return model.Document{
		Path:        "/test/doc",
		SchemaTitle: "Test Export",
		Properties:  []string{"status", "asil", "maturity", "verify"},
		Nodes: []*model.Node{
			{
				ID: "REQ-001",
				Attrs: map[string]any{
					"status":   "approved",
					"asil":     "B",
					"maturity": "released",
					"verify":   "Test",
				},
				Body:      "The system shall do X.",
				Rationale: "Required for safety.",
			},
			{
				ID:    "REQ-002",
				Attrs: map[string]any{"status": "draft"},
				Body:  "The system shall do Y.",
			},
		},
	}
}

func TestHTMLExport(t *testing.T) {
	doc := basicDoc()
	out := exportPage(t, doc, doc.Properties)

	if !strings.Contains(out, "<!DOCTYPE html>") || !strings.Contains(out, `<html lang="en">`) {
		t.Error("missing doctype or lang")
	}
	if !strings.Contains(out, "<title>Test Export</title>") || !strings.Contains(out, "<h1>Test Export</h1>") {
		t.Error("missing document title")
	}

	// One quiet card per requirement, content visible by default.
	if !strings.Contains(out, `<article class="req" id="REQ-001"`) {
		t.Error("missing REQ-001 card")
	}
	if !strings.Contains(out, `class="req__id">REQ-001</code>`) {
		t.Error("missing REQ-001 id in the card header")
	}
	if !strings.Contains(out, "The system shall do X.") {
		t.Error("missing body text")
	}
	if !strings.Contains(out, "Required for safety.") {
		t.Error("missing rationale")
	}
	// Plain counts only: parent/child is the internal content model and the
	// nested suffix appears only when a document actually nests requirements.
	if !strings.Contains(out, ">2 requirements<") {
		t.Error("missing requirement count")
	}
	if strings.Contains(out, "parents,") {
		t.Error("doc header exposes the internal parent/child vocabulary")
	}

	// Progressive disclosure: attributes live in a collapsed detail block, and
	// its summary says what opening it reveals.
	if !strings.Contains(out, `<details class="req__detail">`) {
		t.Error("missing progressive-disclosure detail block")
	}
	if !strings.Contains(out, `class="req__detail-meta">4 attributes<`) {
		t.Error("missing detail summary counts")
	}
	if !strings.Contains(out, "<dt>Status</dt>") || !strings.Contains(out, "<dd>approved</dd>") {
		t.Error("missing attribute grid entries")
	}

	// The header shows the status mix as one proportional bar plus a legend.
	if !strings.Contains(out, `class="statusbar"`) || !strings.Contains(out, `class="statusbar__seg"`) {
		t.Error("missing status distribution bar")
	}

	// Server-rendered outline (works without JavaScript).
	if !strings.Contains(out, `class="toc"`) || !strings.Contains(out, `data-toc-for="REQ-001"`) {
		t.Error("missing server-rendered outline")
	}

	// Exactly one reading view is visible; analytical views are empty shells
	// that render on demand.
	for _, view := range []string{"document", "table", "trace", "coverage"} {
		if !strings.Contains(out, `data-view-panel="`+view+`"`) {
			t.Errorf("missing view shell %q", view)
		}
	}
	if !strings.Contains(out, `<section class="view view--document" data-view-panel="document">`) {
		t.Error("document view must be visible by default")
	}
	if !strings.Contains(out, `<section class="view" data-view-panel="table" hidden>`) {
		t.Error("table view must start hidden and empty")
	}
	if !strings.Contains(out, `<section class="view" data-view-panel="trace" hidden></section>`) {
		t.Error("trace view must start as an empty shell")
	}

	// Shared model + palette/shortcuts overlays.
	if !strings.Contains(out, `<script type="application/json" id="req-model">`) {
		t.Error("missing shared view model")
	}
	if !strings.Contains(out, `id="palette"`) || !strings.Contains(out, `id="shortcuts"`) {
		t.Error("missing palette or shortcuts overlay")
	}
}

// TestHTMLExportSectionFolderWrapsChildren pins the folder contract: a section
// with children is a collapsible details block that actually contains them, so
// clicking the summary folds the content.
func TestHTMLExportSectionFolderWrapsChildren(t *testing.T) {
	doc := model.Document{
		Path:        "/test/doc",
		SchemaTitle: "Folders",
		Nodes: []*model.Node{
			{
				Kind:  model.KindSection,
				Title: "Group",
				Level: 2,
				Children: []*model.Node{
					{Kind: model.KindRequirement, ID: "REQ-001", Attrs: map[string]any{"status": "approved"}},
				},
			},
		},
	}
	out := exportPage(t, doc, nil)

	summary := strings.Index(out, `<summary class="item__head">`)
	child := strings.Index(out, `id="REQ-001"`)
	closeTag := strings.Index(out[summary:], "</details>")
	if summary < 0 || child < 0 || closeTag < 0 {
		t.Fatalf("missing folder markup (summary=%d child=%d details=%d)", summary, child, closeTag)
	}
	if child < summary || summary+closeTag < child {
		t.Error("child requirement is not inside the section's details element")
	}
}

// TestHTMLExportRequirementChildrenGrouped pins that a requirement's children
// (methods, sub-requirements, doc sections) sit in one container after it, so
// the content frame shows the same hierarchy as the outline.
func TestHTMLExportRequirementChildrenGrouped(t *testing.T) {
	doc := model.Document{
		Path:        "/test/tree",
		SchemaTitle: "Tree",
		Nodes: []*model.Node{
			{
				Kind: model.KindRequirement, ID: "REQ-P", Level: 2,
				Attrs: map[string]any{"status": "approved"},
				Children: []*model.Node{
					{Kind: model.KindRequirement, ID: "REQ-C", Level: 3, Attrs: map[string]any{"status": "approved"}},
					{Kind: model.KindSection, Title: "Doc part", Level: 4},
				},
			},
		},
	}
	out := exportPage(t, doc, nil)

	parentClose := strings.Index(out, "</article>")
	group := strings.Index(out, `<div class="req__children">`)
	child := strings.Index(out, `id="REQ-C"`)
	section := strings.Index(out, `id="sec-doc-part"`)
	mainClose := strings.Index(out, "</main>")
	if parentClose < 0 || group < 0 || child < 0 || section < 0 {
		t.Fatalf("missing nesting markup (article=%d group=%d child=%d section=%d)", parentClose, group, child, section)
	}
	if !(parentClose < group && group < child && child < section && section < mainClose) {
		t.Error("children are not grouped after their parent requirement")
	}
	// Native heading depth: the nested requirement is h3, its doc section h4.
	if !strings.Contains(out, `<h3 class="req__title"><code class="req__id">REQ-C</code>`) {
		t.Error("nested requirement loses its native heading level")
	}
	if !strings.Contains(out, `<h4 class="item__title">Doc part</h4>`) {
		t.Error("doc section loses its native heading level")
	}
}

// TestHTMLExportHeaderEyebrow pins the document identity line above the title.
func TestHTMLExportHeaderEyebrow(t *testing.T) {
	doc := basicDoc()
	doc.XReqmd = &model.XReqmd{DocumentID: "doc", Level: "software"}
	out := exportPage(t, doc, doc.Properties)

	want := `class="doc-head__eyebrow"><span>software</span><span aria-hidden="true">·</span><code>doc</code></p>`
	if !strings.Contains(out, want) {
		t.Errorf("missing document eyebrow %q", want)
	}
}

// TestHTMLExportOfflineContent is the Phase 0/1 regression guard: primary
// content is visible by default, and nothing loads from a CDN.
func TestHTMLExportOfflineContent(t *testing.T) {
	doc := basicDoc()
	out := exportPage(t, doc, doc.Properties)

	if strings.Contains(out, "x-cloak") {
		t.Error("primary content must not use x-cloak")
	}
	if strings.Contains(out, "cdn.jsdelivr.net") || strings.Contains(out, "unpkg.com") {
		t.Error("export must not load assets from a CDN")
	}
	if strings.Contains(out, "alpinejs") || strings.Contains(out, "x-data") {
		t.Error("export must not depend on Alpine.js")
	}
	// The card markup contains no hidden/suppression hooks.
	if strings.Contains(out, `hidden id="REQ-001"`) {
		t.Error("requirement cards must not be hidden by default")
	}
	// The favicon is inlined too: a data URI, not a file or a network request.
	if !strings.Contains(out, `<link rel="icon" type="image/svg+xml" href="data:image/svg+xml;base64,`) {
		t.Error("missing inline data-URI favicon")
	}
	// The stylesheet and controller are inlined.
	if !strings.Contains(out, "reqmd HTML export") {
		t.Error("embedded stylesheet missing")
	}
	if !strings.Contains(out, "reqmd HTML export client") {
		t.Error("embedded client script missing")
	}
}

func TestHTMLExportHTMLEscaping(t *testing.T) {
	doc := model.Document{
		Path:        "/test/doc",
		SchemaTitle: "Test",
		Nodes: []*model.Node{
			{
				ID:        "REQ-&",
				Attrs:     map[string]any{"status": "a < b & c > d"},
				Body:      "Body with <tag> & stuff",
				Rationale: "Rationale with \"quotes\" & <angle>",
			},
		},
	}
	out := exportPage(t, doc, []string{"status"})

	if strings.Contains(out, ">REQ-&<") || !strings.Contains(out, "REQ-&amp;") {
		t.Error("requirement ID must be HTML-escaped")
	}
	if strings.Contains(out, "a < b") {
		t.Error("attribute value must be HTML-escaped")
	}
	if strings.Contains(out, "<tag>") {
		t.Error("raw HTML in the body must be stripped")
	}
	if strings.Contains(out, `"quotes"`) {
		t.Error("rationale quotes must be escaped")
	}
}

// TestHTMLExportModelIsHTMLSafe pins that author-controlled values in the
// embedded JSON cannot break out of the script element.
func TestHTMLExportModelIsHTMLSafe(t *testing.T) {
	doc := model.Document{
		Path:        "/test/esc",
		SchemaTitle: "Esc",
		Properties:  []string{"status", "note"},
		Nodes: []*model.Node{{
			ID:    "SYS-001",
			Title: `Quote " and <tag>`,
			Attrs: map[string]any{
				"status": "approved",
				"note":   `</script><script>alert(1)</script>`,
			},
			Body: "Body.",
		}},
	}
	out := exportPage(t, doc, doc.Properties)
	if strings.Contains(out, "</script><script>alert(1)</script>") {
		t.Error("attribute value broke out of the model script element")
	}
	if !strings.Contains(out, `\u003c/script\u003e`) {
		t.Error("JSON should use HTML-safe escaping for < and >")
	}
}

// TestHTMLExportModelOmitsBodies verifies the duplicate-data fix: the reading
// view is the only representation of requirement prose.
func TestHTMLExportModelOmitsBodies(t *testing.T) {
	doc := basicDoc()
	doc.Nodes[0].Rationale = "A very distinctive rationale."
	out := exportPage(t, doc, doc.Properties)
	m := pageModelOf(t, out)
	data, _ := json.Marshal(m)
	if strings.Contains(string(data), "The system shall do X.") {
		t.Error("model must not duplicate requirement body")
	}
	if strings.Contains(string(data), "A very distinctive rationale.") {
		t.Error("model must not duplicate requirement rationale")
	}
	if !strings.Contains(out, "A very distinctive rationale.") {
		t.Error("rationale should still be in the server-rendered Document view")
	}
}

func TestHTMLExportTraceAttributeNotInGrid(t *testing.T) {
	doc := basicDoc()
	doc.Nodes[0].Attrs[model.AttrTrace] = []any{"REQ-002"}
	doc.Properties = append([]string{model.AttrTrace}, doc.Properties...)
	out := exportPage(t, doc, doc.Properties)
	if strings.Contains(out, `data-attr="trace"`) {
		t.Error("trace must not appear in the attribute grid")
	}
	if strings.Contains(out, "&lt;dt&gt;Trace&lt;/dt&gt;") {
		t.Error("trace label must not render")
	}
}

func TestHTMLExportArrayPillsAndNestedObjects(t *testing.T) {
	doc := model.Document{
		Path:        "/test/doc",
		SchemaTitle: "Array Test",
		Properties:  []string{"aspice-bp", "status", "metadata", "flags", "counter"},
		Nodes: []*model.Node{
			{
				ID: "REQ-001",
				Attrs: map[string]any{
					"aspice-bp": []string{"SYS2-BP2", "SWE1-BP2"},
					"status":    "Draft",
					"metadata":  map[string]any{"source": "legacy", "priority": 2},
					"flags":     []any{true, 42, nil, "fast"},
					"counter":   uint64(18446744073709551615),
				},
				Body: "Body.",
			},
			{
				ID: "REQ-002",
				Attrs: map[string]any{
					"aspice-bp": []any{},
					"status":    "Draft",
				},
				Body: "Body.",
			},
		},
	}
	out := exportPage(t, doc, doc.Properties)

	for _, want := range []string{
		`class="attr__pills"`, `class="attr__pill"`, "SYS2-BP2", "SWE1-BP2",
		"true", "42", `<dd>—</dd>`,
		// An unsigned value beyond int64 must render, not blank out.
		"18446744073709551615",
		`class="attrs__row attrs__row--block"`, `class="attr__map"`,
		`<dt class="attr__map-key">source</dt>`, `<dd class="attr__map-val">legacy</dd>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestHTMLExport_ToolbarOmittedFiltersNote(t *testing.T) {
	scalarOnly := exportPage(t, basicDoc(), basicDoc().Properties)
	if strings.Contains(scalarOnly, `<p class="toolbar__note">`) {
		t.Error("a document without structured attributes must not emit the note")
	}

	structured := model.Document{
		Path:       "/test/doc",
		Properties: []string{"status", "code", "meta", "risks"},
		Nodes: []*model.Node{
			{ID: "REQ-001", Attrs: map[string]any{
				"status": "approved",
				"code":   "A",
				"meta":   map[string]any{"owner": "billing-team"},
				"risks":  []any{map[string]any{"severity": "high"}},
			}},
			{ID: "REQ-002", Attrs: map[string]any{"status": "draft", "code": "B"}},
		},
	}
	out := exportPage(t, structured, structured.Properties)
	if got := strings.Count(out, `class="toolbar__note"`); got != 1 {
		t.Errorf("toolbar note count = %d, want exactly one", got)
	}
	for _, want := range []string{
		`>Meta, Risks</span>) are searchable above, or via CLI <code>--filter</code>.`,
		`title="Meta, Risks"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("toolbar note missing %q", want)
		}
	}
	for _, attr := range []string{"meta", "risks"} {
		if strings.Contains(out, `data-filter-group="`+attr+`"`) {
			t.Errorf("structured attribute %q must not keep a filter menu", attr)
		}
	}

	// Past the inline limit the note folds, and the title keeps the full list.
	long := model.Document{Path: "/test/doc"}
	attrs := map[string]any{}
	for _, name := range []string{"alpha_map", "beta_map", "gamma_map", "delta_map", "epsilon_map", "zeta_map", "eta_map"} {
		attrs[name] = map[string]any{"k": name}
	}
	long.Nodes = []*model.Node{{ID: "REQ-001", Attrs: attrs}}
	out = exportPage(t, long, nil)
	for _, want := range []string{
		`>Alpha Map, Beta Map, Delta Map, Epsilon Map, Eta Map, +2 more</span>`,
		`title="Alpha Map, Beta Map, Delta Map, Epsilon Map, Eta Map, Gamma Map, Zeta Map"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("truncated toolbar note missing %q", want)
		}
	}
}

// TestFormatAttrHTML_ArrayOfObjects verifies a flat array of objects renders as
// a table over the sorted union of keys, with markers for absent cells.
func TestFormatAttrHTML_ArrayOfObjects(t *testing.T) {
	value := []any{
		map[string]any{"name": "alpha", "size": 1},
		map[string]any{"name": "beta"},
	}
	out := formatAttrHTML(value)
	for _, want := range []string{
		`class="attr__table-wrap"`, `class="attr__table"`, `<thead>`, `<tbody>`,
		`<th scope="col">name</th>`, `<th scope="col">size</th>`,
		`<td class="attr__empty">—</td>`, `<td>alpha</td>`, `<td>beta</td>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
	// Columns are sorted, not in first-seen order.
	if strings.Index(out, "name</th>") > strings.Index(out, "size</th>") {
		t.Errorf("columns are not sorted: %s", out)
	}
	if strings.Contains(out, `class="attr__items"`) {
		t.Errorf("a flat object array must keep its table: %s", out)
	}
}

// TestFormatAttrHTML_NestedObjectArray verifies that an array whose items carry
// nested objects renders as stacked blocks, never as a table with a box floating
// inside a cell.
func TestFormatAttrHTML_NestedObjectArray(t *testing.T) {
	value := []any{
		map[string]any{"name": "alpha", "extra": map[string]any{"nested": true}},
		map[string]any{"name": "beta"},
	}
	out := formatAttrHTML(value)
	for _, want := range []string{
		`class="attr__items"`, `#1`, `#2`,
		`class="attr__map"`, `<dt class="attr__map-key">extra</dt>`,
		`<dt class="attr__map-key">nested</dt>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, `class="attr__table"`) {
		t.Errorf("a nested object array must not render a table: %s", out)
	}
	// Nested markup is rendered once, never escaped back into text.
	for _, unwanted := range []string{"&lt;pre", "&lt;dl", "&lt;table"} {
		if strings.Contains(out, unwanted) {
			t.Errorf("nested markup double-escaped: %q in %s", unwanted, out)
		}
	}
}

// TestFormatAttrHTML_StackedObjectArray covers the shapes that reach the stacked
// block renderer: nesting, recursion, too many columns, an empty item beside a
// nested one, and folding past the inline limit.
func TestFormatAttrHTML_StackedObjectArray(t *testing.T) {
	nested := formatAttrHTML([]any{map[string]any{"extra": map[string]any{"nested": true}}})
	for _, want := range []string{`class="attr__items"`, `class="attr__map"`, `<dt class="attr__map-key">extra</dt>`} {
		if !strings.Contains(nested, want) {
			t.Errorf("nested item missing %q in %s", want, nested)
		}
	}

	// A three-level recursive tree stays unfolded, one rail per level.
	tree := map[string]any{
		"label": "root",
		"child": map[string]any{"label": "mid", "child": map[string]any{"label": "leaf"}},
	}
	recursive := formatAttrHTML(tree)
	if strings.Contains(recursive, `class="attr__fold"`) {
		t.Errorf("a three-level tree must not fold: %s", recursive)
	}
	if got := strings.Count(recursive, `class="attr__map"`); got != 3 {
		t.Errorf("map count = %d, want 3 rails: %s", got, recursive)
	}

	// Past maxAttrTableCols a flat object spends its width on stacked blocks.
	wide := map[string]any{}
	for i := range maxAttrTableCols + 1 {
		wide[fmt.Sprintf("k%d", i)] = i
	}
	over := formatAttrHTML([]any{wide})
	if !strings.Contains(over, `class="attr__items"`) || strings.Contains(over, `class="attr__table"`) {
		t.Errorf("a %d-column array must stack, not table: %s", maxAttrTableCols+1, over)
	}

	// An empty item keeps its slot and shows the missing marker.
	empty := formatAttrHTML([]any{
		map[string]any{"label": "x", "extra": map[string]any{"y": 1}},
		map[string]any{},
	})
	if strings.Count(empty, `class="attr__item"`) != 2 || !strings.Contains(empty, `class="attr__empty">—</span>`) {
		t.Errorf("an empty item beside a nested one must render its marker: %s", empty)
	}

	// Nine nested items fold, and the fold holds the stacked blocks.
	many := make([]any, maxAttrInlineItems+1)
	for i := range many {
		many[i] = map[string]any{"index": i, "extra": map[string]any{"at": i}}
	}
	folded := formatAttrHTML(many)
	for _, want := range []string{
		`<summary class="attr__fold-toggle">9 items</summary>`, `class="attr__items"`, `#9`,
	} {
		if !strings.Contains(folded, want) {
			t.Errorf("folded stack missing %q in %s", want, folded)
		}
	}
}

// TestLinkifyAttrText covers the link grammar: what becomes an anchor, what the
// anchor says, what stays inert, and that a hostile value cannot escape an
// attribute.
func TestLinkifyAttrText(t *testing.T) {
	httpAnchor := func(u, text string) string {
		return `<a class="attr__link" href="` + u + `" target="_blank" rel="noopener noreferrer">` + text + `</a>`
	}
	for _, tc := range []struct{ name, in, want string }{
		{"whole url", "https://example.com/billing", httpAnchor("https://example.com/billing", "https://example.com/billing")},
		{"trailing comma", "https://example.com/x,", httpAnchor("https://example.com/x", "https://example.com/x") + ","},
		{"trailing period", "https://example.com/x.", httpAnchor("https://example.com/x", "https://example.com/x") + "."},
		{"balanced parens", "https://en.wikipedia.org/wiki/Foo_(bar)", httpAnchor("https://en.wikipedia.org/wiki/Foo_(bar)", "https://en.wikipedia.org/wiki/Foo_(bar)")},
		{"unmatched paren", "https://en.wikipedia.org/wiki/Foo_(bar))", httpAnchor("https://en.wikipedia.org/wiki/Foo_(bar)", "https://en.wikipedia.org/wiki/Foo_(bar)") + ")"},
		{"query ampersand", "https://example.com/x?a=1&b=2", httpAnchor("https://example.com/x?a=1&amp;b=2", "https://example.com/x?a=1&amp;b=2")},
		{"bare email", "ops@example.com", `<a class="attr__link" href="mailto:ops@example.com">ops@example.com</a>`},
		{"mailto link", "mailto:ops@example.com", `<a class="attr__link" href="mailto:ops@example.com">ops@example.com</a>`},
		{"prose around a url", "See https://example.com/x for details", "See " + httpAnchor("https://example.com/x", "https://example.com/x") + " for details"},
	} {
		got := linkifyAttrText(tc.in)
		if got != tc.want {
			t.Errorf("%s: linkifyAttrText(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
		if strings.Contains(got, "&amp;amp;") {
			t.Errorf("%s: value was escaped twice: %q", tc.name, got)
		}
		if strings.Contains(got, "mailto:mailto:") {
			t.Errorf("%s: mailto prefix doubled: %q", tc.name, got)
		}
	}

	// Shapes that look linkable but are paths, schemes, or SSH remotes stay text.
	for _, inert := range []string{
		"javascript:alert(1)",
		"internal/billing/export.go",
		"git@github.com:org/repo",
		"myhttps://x",
	} {
		got := linkifyAttrText(inert)
		if got != inert || strings.Contains(got, "attr__link") {
			t.Errorf("linkifyAttrText(%q) = %q, want inert text", inert, got)
		}
	}

	// A quote or an angle bracket ends a match instead of opening an attribute.
	for _, hostile := range []string{
		`https://x.example/"onclick="alert(1)`,
		`https://x.example/<script>alert(1)</script>`,
	} {
		got := linkifyAttrText(hostile)
		for _, leaked := range []string{`<script`, `"onclick=`} {
			if strings.Contains(got, leaked) {
				t.Errorf("linkifyAttrText(%q) leaked %q: %s", hostile, leaked, got)
			}
		}
		if strings.Count(got, "<a ") != 1 {
			t.Errorf("linkifyAttrText(%q) = %q, want exactly one anchor", hostile, got)
		}
	}
}

// TestFormatAttrHTML_LinksOnlyInValues verifies links land in scalar values,
// pills, table cells and map values, and never in a key or a column head.
func TestFormatAttrHTML_LinksOnlyInValues(t *testing.T) {
	const url = "https://example.com/billing"
	out := formatAttrHTML(map[string]any{
		"target": url,
		"links":  []any{url + "?a=1&b=2"},
		"rows":   []any{map[string]any{"href": url}},
		"nested": map[string]any{"ref": url},
	})
	if got := strings.Count(out, `class="attr__link"`); got != 4 {
		t.Errorf("link count = %d, want 4 (value, pill, cell, map value): %s", got, out)
	}

	labelled := formatAttrHTML(map[string]any{
		url:    "scalar",
		"rows": []any{map[string]any{url: url}},
	})
	for _, want := range []string{
		`<dt class="attr__map-key">` + url + `</dt>`,
		`<th scope="col">` + url + `</th>`,
	} {
		if !strings.Contains(labelled, want) {
			t.Errorf("label missing %q in %s", want, labelled)
		}
	}
	for _, unwanted := range []string{`<dt class="attr__map-key"><a`, `<th scope="col"><a`} {
		if strings.Contains(labelled, unwanted) {
			t.Errorf("a label became a link: %q in %s", unwanted, labelled)
		}
	}
}

// TestHTMLExport_StackedItemsAndLinksAreServerRendered proves the exported page
// itself carries the stacked blocks and the anchor, so print and a no-JS reader
// keep both.
func TestHTMLExport_StackedItemsAndLinksAreServerRendered(t *testing.T) {
	doc := model.Document{
		Path:       "/test/doc",
		Properties: []string{"target", "risks"},
		Nodes: []*model.Node{{ID: "REQ-001", Attrs: map[string]any{
			"target": "https://example.com/billing",
			"risks": []any{
				map[string]any{"severity": "high", "mitigation": map[string]any{"owner": "billing-team"}},
				map[string]any{"severity": "low"},
			},
		}}},
	}
	out := exportPage(t, doc, doc.Properties)
	for _, want := range []string{
		`<ol class="attr__items">`,
		`<span class="attr__item-idx" aria-hidden="true">#1</span>`,
		`<span class="attr__item-idx" aria-hidden="true">#2</span>`,
		`<a class="attr__link" href="https://example.com/billing" target="_blank" rel="noopener noreferrer">https://example.com/billing</a>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("page missing %q", want)
		}
	}
}

// TestFormatAttrHTML_MixedAndNestedArrays covers the shapes that are neither a
// scalar list nor a table: mixed items, nested arrays, and empty objects.
func TestFormatAttrHTML_MixedAndNestedArrays(t *testing.T) {
	mixed := formatAttrHTML([]any{1, map[string]any{"a": 1}, nil})
	for _, want := range []string{`class="attr__list"`, `<li>1</li>`, `<li><em>null</em></li>`, `class="attr__map"`} {
		if !strings.Contains(mixed, want) {
			t.Errorf("mixed array missing %q in %s", want, mixed)
		}
	}

	pairs := formatAttrHTML([]any{[]any{"a", "b"}, []any{1, 2}})
	if !strings.Contains(pairs, `class="attr__list"`) || strings.Count(pairs, `class="attr__pills"`) != 2 {
		t.Errorf("array of arrays should nest pills under a list: %s", pairs)
	}

	blank := formatAttrHTML([]any{map[string]any{}})
	if strings.Contains(blank, "<thead>") {
		t.Errorf("an empty key union must not emit an empty table head: %s", blank)
	}
	if !strings.Contains(blank, `class="attr__list"`) {
		t.Errorf("an empty key union should fall back to a list: %s", blank)
	}
}

// nestedAttrMap builds a map tree depth levels deep, one key per level.
func nestedAttrMap(depth int) map[string]any {
	m := map[string]any{"leaf": "bottom"}
	for range depth - 1 {
		m = map[string]any{"next": m}
	}
	return m
}

// TestFormatAttrHTML_FoldingAndDepthCap verifies long arrays fold, deep trees
// fold once, and runaway nesting degrades to a JSON fallback instead of
// recursing without bound.
func TestFormatAttrHTML_FoldingAndDepthCap(t *testing.T) {
	long := make([]any, maxAttrInlineItems+1)
	for i := range long {
		long[i] = i
	}
	folded := formatAttrHTML(long)
	if !strings.Contains(folded, `<summary class="attr__fold-toggle">9 items</summary>`) {
		t.Errorf("9 items should fold with a count summary: %s", folded)
	}
	if !strings.Contains(folded, `class="attr__pills"`) {
		t.Errorf("folded array should keep its pills inside: %s", folded)
	}
	if eight := formatAttrHTML(long[:maxAttrInlineItems]); strings.Contains(eight, `class="attr__fold"`) {
		t.Errorf("8 items must stay inline: %s", eight)
	}

	deep := formatAttrHTML(nestedAttrMap(maxAttrFoldDepth + 1))
	if !strings.Contains(deep, `<summary class="attr__fold-toggle">1 field</summary>`) {
		t.Errorf("a 4-level map should fold at depth %d: %s", maxAttrFoldDepth, deep)
	}

	runaway := formatAttrHTML(nestedAttrMap(maxAttrDepth + 2))
	if !strings.Contains(runaway, `class="attr__json"`) {
		t.Errorf("a %d-level tree should hit the JSON fallback: %s", maxAttrDepth+2, runaway)
	}
}

// TestFormatAttrHTML_EscapesAndRawPatternKeys verifies attribute HTML escapes
// hostile content while patternProperties keys keep their literal spelling.
func TestFormatAttrHTML_EscapesAndRawPatternKeys(t *testing.T) {
	out := formatAttrHTML(map[string]any{
		"<script>": "<script>alert(1)</script>",
		"de":       "Hallo",
		"en":       "Hello",
	})
	if strings.Contains(out, "<script>") {
		t.Errorf("script tag was not escaped: %s", out)
	}
	for _, want := range []string{
		`<dt class="attr__map-key">&lt;script&gt;</dt>`,
		"&lt;script&gt;alert(1)&lt;/script&gt;",
		`<dt class="attr__map-key">de</dt>`,
		`<dt class="attr__map-key">en</dt>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q in %s", want, out)
		}
	}
	// Nested keys must not go through formatAttrLabel.
	for _, unwanted := range []string{">De<", ">En<"} {
		if strings.Contains(out, unwanted) {
			t.Errorf("nested key was title-cased: %q in %s", unwanted, out)
		}
	}

	fallback := formatAttrHTML(map[string]any{"deep": nestedAttrMap(maxAttrDepth + 2), "x": "<script>"})
	if strings.Contains(fallback, "<script>") {
		t.Errorf("JSON fallback was not escaped: %s", fallback)
	}
}

// TestHTMLExport_BlockRowModifierAndUndeclaredObject verifies a compound
// attribute spans the grid even when it is undeclared.
func TestHTMLExport_BlockRowModifierAndUndeclaredObject(t *testing.T) {
	doc := model.Document{
		Path:        "/test/doc",
		SchemaTitle: "Block Test",
		Properties:  []string{"status"},
		Nodes: []*model.Node{
			{
				ID:    "REQ-001",
				Attrs: map[string]any{"status": "Draft", "extra": map[string]any{"a": 1}},
				Body:  "Body.",
			},
		},
	}
	out := exportPage(t, doc, doc.Properties)
	if !strings.Contains(out, `class="attrs__row attrs__row--undeclared attrs__row--block" data-attr="extra"`) {
		t.Errorf("undeclared object row should span the grid: %s", out)
	}
}

func TestHTMLExportItems(t *testing.T) {
	doc := model.Document{
		Path:        "/test/doc",
		SchemaTitle: "Test Export",
		Nodes: []*model.Node{
			{
				Kind:  model.KindSection,
				Title: "Section One",
				Level: 1,
				Body:  "Container prose.",
				Children: []*model.Node{
					{ID: "REQ-001", Attrs: map[string]any{"status": "approved"}, Body: "Req body."},
				},
			},
			{Kind: model.KindSection, Title: "Note", Level: 2, Body: "Some note."},
		},
	}
	out := exportPage(t, doc, []string{"status"})

	if !strings.Contains(out, `<section class="item item--section" id="sec-section-one"`) {
		t.Error("section with children missing")
	}
	if !strings.Contains(out, "Section One") || !strings.Contains(out, "Container prose.") {
		t.Error("container content missing")
	}
	if !strings.Contains(out, `<article class="req req--child" id="REQ-001"`) {
		t.Error("child card missing")
	}
	if !strings.Contains(out, `<section class="item item--section" id="sec-note"`) {
		t.Error("leaf section missing")
	}
	if !strings.Contains(out, "1 requirement · 2 items") {
		t.Error("doc count line missing")
	}
	m := pageModelOf(t, out)
	var types []string
	for _, n := range m.Nodes {
		types = append(types, n.Type)
	}
	// The client uses an empty type as "this is a requirement"; only
	// non-requirement nodes carry a kind string.
	if len(types) != 3 || types[0] != "section" || types[1] != "" || types[2] != "section" {
		t.Errorf("model types = %v, want [section \"\" section]", types)
	}
}

// TestHTMLExport_UndeclaredAttributeRendered verifies undeclared attributes
// still render (flagged) and feed the filter menu.
func TestHTMLExport_UndeclaredAttributeRendered(t *testing.T) {
	doc := model.Document{
		Path:        "/test/doc",
		SchemaTitle: "Undeclared Attrs",
		Properties:  []string{"status", "trace"},
		Nodes: []*model.Node{{
			ID: "REQ-001",
			Attrs: map[string]any{
				"status": "approved",
				"owner":  "alice",
				"team":   "platform",
			},
			Body: "Uses undeclared attributes.",
		}},
	}
	out := exportPage(t, doc, doc.Properties)

	if !strings.Contains(out, `<div class="attrs__row" data-attr="status">`) {
		t.Error("declared attribute should render without the undeclared modifier")
	}
	for _, name := range []string{"owner", "team"} {
		want := `<div class="attrs__row attrs__row--undeclared" data-attr="` + name + `">`
		if !strings.Contains(out, want) {
			t.Errorf("undeclared attribute %q missing; want %s", name, want)
		}
	}
	if !strings.Contains(out, "<dt>Owner</dt>") || !strings.Contains(out, "<dd>alice</dd>") {
		t.Error("undeclared attribute should render its label and value")
	}
	if strings.Index(out, `data-attr="owner"`) > strings.Index(out, `data-attr="team"`) {
		t.Error("undeclared attributes should be alphabetical")
	}
	if strings.Contains(out, `data-attr="trace"`) {
		t.Error("trace must not appear in the attribute grid")
	}
}

// TestHTMLExportTraceLinkState checks pins, versions, and link health in the
// shared model and the server-rendered links.
func TestHTMLExportTraceLinkState(t *testing.T) {
	up := model.Document{
		Path:        "/test/up",
		SchemaTitle: "Up",
		XReqmd:      &model.XReqmd{DocumentID: "up", Level: "system"},
		Nodes: []*model.Node{{
			ID: "UP-001", Source: "/test/up/up.md", Title: "Upstream requirement",
			Attrs: map[string]any{"status": "approved", "version": 3},
			Body:  "up",
		}},
	}
	down := model.Document{
		Path:        "/test/down",
		SchemaTitle: "Down",
		Properties:  []string{"status", "trace"},
		XReqmd:      &model.XReqmd{DocumentID: "down", Level: "software"},
		Nodes: []*model.Node{{
			ID: "SW-001", Source: "/test/down/down.md", Title: "Downstream requirement",
			Attrs: map[string]any{
				"status": "approved",
				"trace":  []any{"up/UP-001~2", "up/MISSING"},
			},
			Body: "down",
		}},
	}
	an := graphFor(t, up, down)
	out := exportPageGraph(t, an, down, down.Properties)
	m := pageModelOf(t, out)

	var sw *pageNode
	for i := range m.Nodes {
		if m.Nodes[i].ID == "SW-001" {
			sw = &m.Nodes[i]
		}
	}
	if sw == nil {
		t.Fatal("SW-001 missing from model")
	}
	if len(sw.Up) != 2 {
		t.Fatalf("up links = %d, want 2", len(sw.Up))
	}
	if sw.Up[0].ID != "UP-001" || !sw.Up[0].Resolved || sw.Up[0].Direction != graph.DirOutdated || sw.Up[0].Version != 3 {
		t.Errorf("resolved link = %+v, want outdated UP-001 at v3", sw.Up[0])
	}
	if sw.Up[1].Resolved {
		t.Errorf("dangling link = %+v, want unresolved", sw.Up[1])
	}
	if !strings.Contains(out, "link__pin--outdated") {
		t.Error("outdated pin should render with its stale modifier")
	}
	if !strings.Contains(out, `<span class="link link--broken" title="unresolved reference">`) {
		t.Error("unresolved reference should render as broken")
	}
}

// TestHTMLExportDownstreamLinkDirection pins that a requirement's inbound
// links appear as Down (who traces to it), never as Up.
func TestHTMLExportDownstreamLinkDirection(t *testing.T) {
	doc := model.Document{
		Path:        "/test/up",
		SchemaTitle: "Up",
		XReqmd:      &model.XReqmd{DocumentID: "up", Level: "system"},
		Nodes: []*model.Node{{
			ID: "UP-001", Source: "/test/up/up.md", Title: "Upstream requirement",
			Attrs: map[string]any{"status": "approved"},
			Body:  "up",
		}},
	}
	child := model.Document{
		Path:        "/test/down",
		SchemaTitle: "Down",
		XReqmd:      &model.XReqmd{DocumentID: "down", Level: "software"},
		Nodes: []*model.Node{{
			ID: "SW-001", Source: "/test/down/down.md", Title: "Downstream requirement",
			Attrs: map[string]any{"trace": []any{"up/UP-001"}},
			Body:  "down",
		}},
	}
	m := pageModelOf(t, exportPageGraph(t, graphFor(t, doc, child), doc, nil))
	var up *pageNode
	for i := range m.Nodes {
		if m.Nodes[i].ID == "UP-001" {
			up = &m.Nodes[i]
		}
	}
	if up == nil {
		t.Fatal("UP-001 missing")
	}
	if len(up.Up) != 0 {
		t.Errorf("UP-001 up links = %+v, want none", up.Up)
	}
	if len(up.Down) != 1 || up.Down[0].ID != "SW-001" {
		t.Errorf("UP-001 down links = %+v, want SW-001", up.Down)
	}
}

// TestMatrixTooltipDirection pins the client's direction-specific matrix
// tooltip, the regression from the old downstream matrix.
func TestMatrixTooltipDirection(t *testing.T) {
	// Upstream: row requirement traces to the column.
	if !strings.Contains(js, "dir === 'up' ? n.id + ' → ' + (col.id || col.ref)") {
		t.Error("matrix tooltip must render row → column for the upstream direction")
	}
	// Downstream: the column requirement traces to the row.
	if !strings.Contains(js, "(col.id || col.ref) + ' → ' + n.id") {
		t.Error("matrix tooltip must render column → row for the downstream direction")
	}
}

// TestHTMLExportCoverageStates checks that coverage comes from graph
// semantics, not link presence: a draft downstream does not cover.
func TestHTMLExportCoverageStates(t *testing.T) {
	system := model.Document{
		Path:        "/test/system",
		SchemaTitle: "System",
		XReqmd:      &model.XReqmd{DocumentID: "system", Level: "system", RequiresTraceFrom: []string{"software"}},
		Nodes: []*model.Node{
			{ID: "SYS-COVERED", Source: "/test/system/a.md", Attrs: map[string]any{"status": "approved"}},
			{ID: "SYS-MISSING", Source: "/test/system/b.md", Attrs: map[string]any{"status": "approved", "requires-trace-from": []any{"software"}}},
		},
	}
	software := model.Document{
		Path:        "/test/software",
		SchemaTitle: "Software",
		XReqmd:      &model.XReqmd{DocumentID: "software", Level: "software"},
		Nodes: []*model.Node{
			{ID: "SW-APPROVED", Source: "/test/software/a.md", Attrs: map[string]any{"status": "approved", "trace": []any{"system/SYS-COVERED"}}},
			{ID: "SW-DRAFT", Source: "/test/software/b.md", Attrs: map[string]any{"status": "draft", "trace": []any{"system/SYS-MISSING"}}},
		},
	}
	out := exportPageGraph(t, graphFor(t, system, software), system, nil)

	if !strings.Contains(out, `id="SYS-COVERED" data-status="approved" data-coverage="covered"`) {
		t.Error("approved downstream should cover SYS-COVERED")
	}
	if !strings.Contains(out, `id="SYS-MISSING" data-status="approved" data-coverage="missing-coverage"`) {
		t.Error("draft downstream must not cover SYS-MISSING")
	}
	if !strings.Contains(out, "chip--coverage-missing") {
		t.Error("missing coverage should be surfaced as a chip")
	}
}

// TestHTMLExportNoVerdictIsFirstClass verifies unverified eligible measures
// show a no-verdict chip and are marked eligible in the model, so the client
// denominator includes them.
func TestHTMLExportNoVerdictIsFirstClass(t *testing.T) {
	doc := model.Document{
		Path:        "/test/measures",
		SchemaTitle: "Measures",
		Nodes: []*model.Node{
			{ID: "TST-NONE", Source: "/test/measures/a.md", Attrs: map[string]any{"status": "approved", "verify": "Test"}},
			{ID: "TST-PASS", Source: "/test/measures/b.md", Attrs: map[string]any{"status": "approved", "verify": "Test"}},
		},
	}
	results := model.Document{
		Path:  "<verify-results>",
		Nodes: []*model.Node{{ID: "RESULT:TST-PASS", Source: "ci/run.ctrf.json", Attrs: map[string]any{model.AttrResultOutcome: "pass", model.AttrTrace: []any{"TST-PASS"}}}},
	}
	out := exportPageGraph(t, graphFor(t, doc, results), doc, nil)

	if !strings.Contains(out, "chip--no-verdict") || !strings.Contains(out, "no verdict") {
		t.Error("eligible measure without a result should show a no-verdict chip")
	}
	m := pageModelOf(t, out)
	for _, n := range m.Nodes {
		if strings.HasPrefix(n.ID, "RESULT:") {
			t.Errorf("synthetic result node %q must not appear in the page model", n.ID)
		}
		for _, l := range append(n.Up, n.Down...) {
			if strings.HasPrefix(l.ID, "RESULT:") || strings.HasPrefix(l.ID, "TC:") {
				t.Errorf("node %q links to synthetic %q; results are evidence, not trace links", n.ID, l.ID)
			}
		}
		switch n.ID {
		case "TST-NONE":
			if !n.Eligible || n.Verdict != "" {
				t.Errorf("TST-NONE = %+v, want eligible with no verdict", n)
			}
		case "TST-PASS":
			if !n.Eligible || n.Verdict != "pass" {
				t.Errorf("TST-PASS = %+v, want eligible pass", n)
			}
		}
	}
}

// TestHTMLExportEvidenceList keeps the rolled-up evidence rendering.
func TestHTMLExportEvidenceList(t *testing.T) {
	doc := model.Document{
		Path:        "/test/doc",
		SchemaTitle: "Test Export",
		Nodes: []*model.Node{{
			ID: "REQ-001", Source: "/test/doc/req.md",
			Attrs: map[string]any{"status": "approved", "verify": "Test"},
			Body:  "The system shall boot.",
		}},
	}
	// A synthesized test case traces to the measure; its result traces to
	// the case, which is how the graph derives the evidence description.
	results := model.Document{
		Path:      "<verify-results>",
		Synthetic: true,
		Nodes: []*model.Node{
			{ID: "TC:BOOT-TIME", Source: "<verify-results>", Body: "Measures boot time.\n\n```go\nboot()\n```", Attrs: map[string]any{model.AttrTrace: []any{"REQ-001"}}},
			{ID: "RESULT:REQ-001#BOOT-TIME", Source: "ci/run.ctrf.json", Attrs: map[string]any{model.AttrResultOutcome: "pass", model.AttrTrace: []any{"TC:BOOT-TIME"}}},
		},
	}
	out := exportPageGraph(t, graphFor(t, doc, results), doc, nil)

	for _, want := range []string{"evidence", "Evidence (1)", "BOOT-TIME", "evidence__desc", "Measures boot time."} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

// TestHTMLExportLargeDocumentBound guards against quadratic hidden markup:
// a large document's output grows linearly and emits no matrix/table DOM.
func TestHTMLExportLargeDocumentBound(t *testing.T) {
	const n = 300
	nodes := make([]*model.Node, 0, n)
	for i := range n {
		id := fmt.Sprintf("REQ-%04d", i)
		attrs := map[string]any{"status": "approved"}
		if i > 0 {
			attrs[model.AttrTrace] = []any{fmt.Sprintf("REQ-%04d", i-1)}
		}
		nodes = append(nodes, &model.Node{
			ID: id, Source: fmt.Sprintf("/test/large/%s.md", id), Attrs: attrs,
			Body: "A requirement body of moderate length.",
		})
	}
	doc := model.Document{
		Path:        "/test/large",
		SchemaTitle: "Large",
		Properties:  []string{"status", "trace"},
		Nodes:       nodes,
	}
	out := exportPageGraph(t, graphFor(t, doc), doc, doc.Properties)

	if len(out) > n*8000 {
		t.Errorf("output = %d bytes for %d requirements; expected linear, bounded markup", len(out), n)
	}
	// Analytical views are generated client-side: no server-rendered table
	// or matrix markup exists before a view is selected.
	if strings.Contains(out, `<table class="grid" id="req-table">`) {
		t.Error("table view markup must not be emitted before it is selected")
	}
	if strings.Contains(out, `class="matrix__cell matrix__cell--on"`) {
		t.Error("matrix cells must not be emitted before the matrix is selected")
	}
	// Every requirement is still present in the reading view.
	for _, id := range []string{"REQ-0000", "REQ-0150", "REQ-0299"} {
		if !strings.Contains(out, `id="`+id+`"`) {
			t.Errorf("requirement %s missing from the reading view", id)
		}
	}
}

// TestProjectIndex checks the project home page content and queues.
func TestProjectIndex(t *testing.T) {
	system := model.Document{
		Path:        "/spec/system",
		SchemaTitle: "System",
		XReqmd:      &model.XReqmd{DocumentID: "system", Level: "system", RequiresTraceFrom: []string{"software"}},
		Nodes: []*model.Node{
			{ID: "SYS-001", Source: "/spec/system/a.md", Title: "Covered item", Attrs: map[string]any{"status": "approved"}},
			{ID: "SYS-002", Source: "/spec/system/b.md", Title: "Uncovered item", Attrs: map[string]any{"status": "approved"}},
			{ID: "TST-001", Source: "/spec/system/c.md", Title: "Unverified measure", Attrs: map[string]any{"status": "approved", "verify": "Test"}},
		},
	}
	software := model.Document{
		Path:        "/spec/software",
		SchemaTitle: "Software",
		XReqmd:      &model.XReqmd{DocumentID: "software", Level: "software"},
		Nodes: []*model.Node{
			{ID: "SW-001", Source: "/spec/software/a.md", Attrs: map[string]any{"status": "approved", "trace": []any{"system/SYS-001"}}},
		},
	}
	docs := []model.Document{system, software}
	p := NewProjectIndex(graphFor(t, docs...), docs, func(path string) string { return "page-" + strings.TrimPrefix(path, "/spec/") + ".html" }, RenderHooks{})

	var buf strings.Builder
	if err := p.Export(&buf); err != nil {
		t.Fatalf("project export: %v", err)
	}
	out := buf.String()

	for _, want := range []string{
		`data-page="project"`, "Documents", "System", "Software",
		"Missing coverage", "Missing verdicts", "Unverified measure",
		"page-system.html?view=document&amp;f=state.coverage%3Amissing-coverage#SYS-002",
		`<script src="search-index.js" defer></script>`,
		`class="tile__bar"`, `class="catalog__level">system<`, `class="cell-bar"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("project page missing %q", want)
		}
	}
	if strings.Contains(out, "cdn.jsdelivr.net") {
		t.Error("project page must not load assets from a CDN")
	}
}

// TestProjectIndexImportedGroups pins the imported-document presentation: one
// folded group per import origin, the zero-requirement umbrella folded into the
// group summary (not a row), a hide-imported toggle, and imported queue rows
// tagged so the toggle can drop them.
func TestProjectIndexImportedGroups(t *testing.T) {
	system := model.Document{
		Path: "/spec/system", SchemaTitle: "System",
		XReqmd: &model.XReqmd{DocumentID: "system", Level: "system"},
		Nodes: []*model.Node{
			{ID: "SYS-001", Source: "/spec/system/a.md", Title: "Authored", Attrs: map[string]any{"status": "approved", "verify": "Test"}},
		},
	}
	umbrella := model.Document{
		Path: "/spec/imported", SchemaTitle: "Imported proxies",
		XReqmd: &model.XReqmd{ImportedFrom: "imported"},
	}
	code := model.Document{
		Path: "/spec/imported/parser", SchemaTitle: "Package: parser",
		XReqmd: &model.XReqmd{ImportedFrom: "imported"},
		Nodes: []*model.Node{
			{ID: "IMP-PAR-001", Source: "/spec/imported/parser/a.md", Title: "Parse", Attrs: map[string]any{"status": "approved", "x-reqmd.imported": true, "verify": "Test"}},
		},
	}
	doors := model.Document{
		Path: "/spec/00-doors", SchemaTitle: "Doors module",
		XReqmd: &model.XReqmd{ImportedFrom: "00-doors"},
		Nodes: []*model.Node{
			{ID: "DRS-001", Source: "/spec/00-doors/a.md", Title: "Stakeholder", Attrs: map[string]any{"status": "approved", "verify": "Test"}},
		},
	}
	docs := []model.Document{system, umbrella, code, doors}
	p := NewProjectIndex(graphFor(t, docs...), docs, func(path string) string { return "page.html" }, RenderHooks{})

	var buf strings.Builder
	if err := p.Export(&buf); err != nil {
		t.Fatalf("project export: %v", err)
	}
	out := buf.String()

	for _, want := range []string{
		`<details class="catalog-group" data-imported-group="imported"`,
		`<details class="catalog-group" data-imported-group="00-doors"`,
		`data-hide-imported`,
		`4 documents · 3 imported`,
		`Package: parser`,
		`Doors module`,
		`data-authored-total="1" data-imported-total="2"`,
		`<li data-imported>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("project page missing %q", want)
		}
	}
	// The umbrella doc contributes to its group summary, never a catalog row.
	if strings.Contains(out, `<a href="page.html">Imported proxies</a>`) {
		t.Error("zero-requirement umbrella imported doc rendered as a catalog row")
	}
	if !strings.Contains(out, `id="catalog"`) {
		t.Error("authored catalog table missing")
	}
}

// TestHTMLExportMermaidDiagram covers diagram rendering: the fence becomes a
// client-rendered container carrying the pinned runtime, and a page without a
// diagram stays free of that external request. It also pins the theme handoff:
// goldmark-diagram's hard-coded light-only initialise call must be rewritten to
// pick the palette from the `dark` class, and app.js re-renders on toggle. The
// client bundle carries the click-to-enlarge wiring, which clones the rendered
// svg into an overlay instead of re-rendering or moving it.
func TestHTMLExportMermaidDiagram(t *testing.T) {
	doc := basicDoc()
	// Two diagrams on one page: the pinned runtime must still be loaded once.
	doc.Nodes[0].Body = "```mermaid\ngraph TD\n  A --> B\n```\n\n" +
		"```mermaid\ngraph LR\n  C --> D\n```\n"

	out := exportPage(t, doc, doc.Properties)
	for _, want := range []string{
		`<pre class="mermaid">`,
		`<script src="` + mermaidCDN + `"></script>`,
		`theme: document.documentElement.classList.contains`,
		`mermaid.run`,
		`cloneNode(true)`,
		`Enlarge diagram`,
		`overlay__panel--lightbox`,
		`cursor: zoom-in`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("diagram page missing %q", want)
		}
	}
	if n := strings.Count(out, mermaidCDN); n != 1 {
		t.Errorf("page with two diagrams references the runtime %d times, want 1", n)
	}
	// app.js bundles its own re-initialise call for theme toggles, so count
	// only the inline page init (startOnLoad: true).
	if n := strings.Count(out, `mermaid.initialize({ startOnLoad: true`); n != 1 {
		t.Errorf("page with two diagrams initialises Mermaid inline %d times, want 1", n)
	}
	if strings.Contains(out, mermaidInitUpstream) {
		t.Errorf("diagram page still carries the upstream light-only %q", mermaidInitUpstream)
	}

	plain := exportPage(t, basicDoc(), basicDoc().Properties)
	if strings.Contains(plain, "cdn.jsdelivr.net") {
		t.Error("page without a diagram must stay free of external scripts")
	}
}

// TestHTMLExportAlert covers the extension that replaced fenced divs: a GitHub
// alert block in a body renders as a styled callout with its kind-specific
// class, not as a plain blockquote.
func TestHTMLExportAlert(t *testing.T) {
	doc := basicDoc()
	doc.Nodes[0].Body = "> [!WARNING]\n> Watch out.\n\n> [!TIP]\n> A tip.\n"

	out := exportPage(t, doc, doc.Properties)
	for _, want := range []string{
		`class="markdown-alert markdown-alert-warning"`,
		`class="markdown-alert markdown-alert-tip"`,
		`class="markdown-alert-title"`,
		"Watch out.",
		"A tip.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("alert output missing %q", want)
		}
	}
}

// TestHTMLExportMermaidNoFalsePositive pins SW-EXP-004 for the cases where the
// body text mentions a mermaid fence but renders no diagram: the runtime is
// loaded for a fenced mermaid block the renderer draws, never for text that
// only spells the fence out (an inline code span, or a fence nested inside
// another example).
func TestHTMLExportMermaidNoFalsePositive(t *testing.T) {
	for name, body := range map[string]string{
		"inline code span": "prose with ` ```mermaid ` inline code.\n",
		"nested example":   "````md\n```mermaid\ngraph TD; A-->B\n```\n````\n",
		"indented code":    "    ```mermaid\n    graph TD; A-->B\n    ```\n",
	} {
		doc := basicDoc()
		doc.Nodes[0].Body = body
		out := exportPage(t, doc, doc.Properties)
		if strings.Contains(out, mermaidCDN) {
			t.Errorf("%s: page with no diagram loads the Mermaid runtime", name)
		}
	}
}

// TestHTMLExportMermaidFenceForms pins that every fence form the renderer draws
// a diagram for still loads the runtime: a tilde fence, a longer fence, and an
// info string with a leading space.
func TestHTMLExportMermaidFenceForms(t *testing.T) {
	for name, body := range map[string]string{
		"tilde":  "~~~mermaid\ngraph TD; A-->B\n~~~\n",
		"long":   "````mermaid\ngraph TD; A-->B\n````\n",
		"spaced": "``` mermaid\ngraph TD; A-->B\n```\n",
	} {
		doc := basicDoc()
		doc.Nodes[0].Body = body
		out := exportPage(t, doc, doc.Properties)
		if !strings.Contains(out, mermaidCDN) {
			t.Errorf("%s: diagram page does not load the Mermaid runtime", name)
		}
	}
}

// TestRenderDocPageIndexHref pins the app-bar brand link. The default
// per-document-directory layout writes the page one level below the project
// home, so the page has to carry the caller's relative href; without one the
// renderer keeps the sibling literal that serve and export -o rely on.
func TestRenderDocPageIndexHref(t *testing.T) {
	doc := basicDoc()

	var sibling strings.Builder
	if err := RenderDocPage(&sibling, DocPageSpec{Doc: doc, Properties: doc.Properties}); err != nil {
		t.Fatalf("RenderDocPage: %v", err)
	}
	if !strings.Contains(sibling.String(), `<a class="app-bar__brand" href="index.html">`) {
		t.Error("default page does not link to a sibling index.html")
	}

	var nested strings.Builder
	err := RenderDocPage(&nested, DocPageSpec{Doc: doc, Properties: doc.Properties, IndexHref: "../index.html"})
	if err != nil {
		t.Fatalf("RenderDocPage: %v", err)
	}
	if !strings.Contains(nested.String(), `<a class="app-bar__brand" href="../index.html">`) {
		t.Error("page does not use the relative project-home href")
	}
}

// TestHTMLExportFilteredTraceTargets pins L5-03: a trace target that resolved
// in the full tree but sits outside the --filter view has no anchor on any
// exported page. It must render as a non-clickable "excluded by filter" span
// and keep Resolved true, so neither the coverage view nor the client counts it
// as a broken reference, while a genuinely unresolved ref stays link--broken.
func TestHTMLExportFilteredTraceTargets(t *testing.T) {
	up := model.Document{
		Path:        "/test/up",
		SchemaTitle: "Up",
		XReqmd:      &model.XReqmd{DocumentID: "up", Level: "system"},
		Nodes: []*model.Node{
			{ID: "UP-001", Source: "/test/up/a.md", Title: "Kept upstream", Attrs: map[string]any{"status": "approved"}},
			{ID: "UP-002", Source: "/test/up/b.md", Title: "Filtered upstream", Attrs: map[string]any{"status": "approved"}},
		},
	}
	down := model.Document{
		Path:        "/test/down",
		SchemaTitle: "Down",
		XReqmd:      &model.XReqmd{DocumentID: "down", Level: "software"},
		Nodes: []*model.Node{{
			ID: "SW-001", Source: "/test/down/a.md", Title: "Consumer",
			Attrs: map[string]any{"status": "approved", "trace": []any{"up/UP-001", "up/UP-002", "up/MISSING"}},
		}},
	}
	render := func(g graph.QueryGraph, doc model.Document) string {
		t.Helper()
		var buf strings.Builder
		resolve := func(id string) string { return "up-requirements.html#" + id }
		if err := RenderDocPage(&buf, DocPageSpec{Graph: g, Doc: doc, ResolveLink: resolve}); err != nil {
			t.Fatalf("rendering %s: %v", doc.Path, err)
		}
		return buf.String()
	}

	// The view keeps SW-001 and UP-001, so UP-002 resolves but is not exported.
	out := render(filteredGraph(t, []string{"SW-001", "UP-001"}, up, down), down)
	if !strings.Contains(out, `href="up-requirements.html#UP-001"`) {
		t.Error("an in-view trace target must stay a live cross-page link")
	}
	if !strings.Contains(out, `<span class="link link--filtered" title="excluded by filter">`) {
		t.Error("a filtered-out trace target must render as an excluded span")
	}
	if strings.Contains(out, "up-requirements.html#UP-002") || strings.Contains(out, `href="#UP-002"`) {
		t.Error("a filtered-out trace target must not carry an href")
	}
	if !strings.Contains(out, `<span class="link link--broken" title="unresolved reference">`) {
		t.Error("an unresolved reference must still render as broken")
	}

	m := pageModelOf(t, out)
	var sw *pageNode
	for i := range m.Nodes {
		if m.Nodes[i].ID == "SW-001" {
			sw = &m.Nodes[i]
		}
	}
	if sw == nil || len(sw.Up) != 3 {
		t.Fatalf("SW-001 up links = %+v, want three", sw)
	}
	if l := sw.Up[0]; !l.Resolved || l.FilteredOut || l.Href == "" {
		t.Errorf("in-view link = %+v, want resolved with an href", l)
	}
	if l := sw.Up[1]; !l.Resolved || !l.FilteredOut || l.Href != "" {
		t.Errorf("filtered-out link = %+v, want resolved, excluded, and href-less", l)
	}
	if l := sw.Up[2]; l.Resolved || l.FilteredOut {
		t.Errorf("unresolved link = %+v, want neither resolved nor filtered out", l)
	}

	// The reverse direction: with SW-001 outside the view, UP-001's "Traced
	// from" column shows it as excluded instead of linking into the software
	// page, which holds no SW-001 anchor.
	downOut := render(filteredGraph(t, []string{"UP-001"}, up, down), up)
	if strings.Contains(downOut, "up-requirements.html#SW-001") {
		t.Error("a filtered-out downstream source must not carry an href")
	}
	if !strings.Contains(downOut, `<span class="link link--filtered" title="excluded by filter">`) {
		t.Error("a filtered-out downstream source must render as an excluded span")
	}
}

// TestProjectIndexFilterScope pins that the project home describes the exported
// view: a filtered-out requirement gets no queue row and no catalog count, so
// nothing on the home page links to an anchor the filtered export never writes.
func TestProjectIndexFilterScope(t *testing.T) {
	system := model.Document{
		Path:        "/spec/system",
		SchemaTitle: "System",
		XReqmd:      &model.XReqmd{DocumentID: "system", Level: "system", RequiresTraceFrom: []string{"software"}},
		Nodes: []*model.Node{
			{ID: "SYS-001", Source: "/spec/system/a.md", Title: "Covered item", Attrs: map[string]any{"status": "approved"}},
			{ID: "SYS-002", Source: "/spec/system/b.md", Title: "Filtered uncovered item", Attrs: map[string]any{"status": "approved"}},
			{ID: "SYS-003", Source: "/spec/system/c.md", Title: "Kept uncovered item", Attrs: map[string]any{"status": "approved"}},
		},
	}
	software := model.Document{
		Path:        "/spec/software",
		SchemaTitle: "Software",
		XReqmd:      &model.XReqmd{DocumentID: "software", Level: "software"},
		Nodes: []*model.Node{
			{ID: "SW-001", Source: "/spec/software/a.md", Attrs: map[string]any{"status": "approved", "trace": []any{"system/SYS-001"}}},
		},
	}
	docs := []model.Document{system, software}
	g := filteredGraph(t, []string{"SYS-001", "SYS-003", "SW-001"}, docs...)
	p := NewProjectIndex(g, docs, func(path string) string { return "page-" + strings.TrimPrefix(path, "/spec/") + ".html" }, RenderHooks{})

	var buf strings.Builder
	if err := p.Export(&buf); err != nil {
		t.Fatalf("project export: %v", err)
	}
	out := buf.String()

	// The queue still renders and still links its in-view member.
	if !strings.Contains(out, "Missing coverage") || !strings.Contains(out, "f=state.coverage%3Amissing-coverage#SYS-003") {
		t.Error("the queue must keep its in-view members")
	}
	if strings.Contains(out, "SYS-002") {
		t.Error("a filtered-out requirement must not appear on the project home")
	}

	for _, d := range p.docs {
		if d.Path != "/spec/system" {
			continue
		}
		if d.Requirements != 2 {
			t.Errorf("system requirements = %d, want the 2 in-view items", d.Requirements)
		}
	}
}

// TestHTMLExportMultiFileH1Section covers a document merged from several .md
// files: the first file's h1 is the title, a later file's h1 is a level-1
// section. The untitled preamble still renders in the body but must not produce
// an empty outline entry, and the section's children nest one heading level
// below it.
func TestHTMLExportMultiFileH1Section(t *testing.T) {
	doc := model.Document{
		Path:        "/test/composed",
		Title:       "Doc Title",
		SchemaTitle: "Composed",
		Nodes: []*model.Node{
			{Kind: model.KindSection, Level: 0, Body: "Intro prose."},
			{
				Kind: model.KindSection, Level: 1, Title: "Composition", Body: "Chapter prose.",
				Children: []*model.Node{
					{Kind: model.KindRequirement, ID: "REQ-002", Level: 2, Title: "Second", Attrs: map[string]any{"status": "approved"}},
				},
			},
			{
				Kind: model.KindSection, Level: 2, Title: "", Body: "Untitled prose.",
				Children: []*model.Node{
					{Kind: model.KindRequirement, ID: "REQ-003", Level: 3, Title: "Third", Attrs: map[string]any{"status": "approved"}},
				},
			},
		},
	}
	out := exportPage(t, doc, nil)

	// The preamble renders in the reading view...
	if !strings.Contains(out, `<section class="item item--section" id="sec-preamble"`) {
		t.Fatal("untitled preamble is not rendered in the document view")
	}
	if !strings.Contains(out, "Intro prose.") {
		t.Error("untitled preamble loses its body")
	}
	// ...but never as an outline entry with an empty label.
	if strings.Contains(out, `data-toc-for="sec-preamble"`) || strings.Contains(out, `data-toc-for="sec-preamble-2"`) {
		t.Error("an untitled section must not produce an outline entry")
	}
	if strings.Contains(out, `<span class="toc__title"></span>`) {
		t.Error("outline holds an entry with an empty label")
	}

	// A level-1 section is a folder headed like a top-level item, and its
	// children render one heading level below it.
	if !strings.Contains(out, "<details open>\n<summary class=\"item__head\"><h2 class=\"item__title\">Composition</h2>") {
		t.Error("level-1 section does not render as an h2 folder")
	}
	if !strings.Contains(out, `<h3 class="req__title"><code class="req__id">REQ-002</code>`) {
		t.Error("a requirement under a level-1 section is not rendered as h3")
	}

	// The outline nests the requirement under its section, and an untitled
	// section with children still shows those children.
	section := strings.Index(out, `data-toc-for="sec-composition"`)
	nested := strings.Index(out, `data-toc-for="REQ-002"`)
	orphanChild := strings.Index(out, `data-toc-for="REQ-003"`)
	if section < 0 || nested < 0 || orphanChild < 0 {
		t.Fatalf("outline entries missing (section=%d nested=%d orphan=%d)", section, nested, orphanChild)
	}
	if section > nested {
		t.Error("requirement outline entry is not nested under its section")
	}
	if nested > orphanChild {
		t.Error("outline order does not follow document order")
	}
}

// TestHTMLExport_NonJSONAttrReturnsError: a non-finite YAML float (.nan, .inf) is
// not JSON. The model encoder used to discard json.Marshal's error and emit an
// empty <script id="req-model"></script>, which left the client rendering
// silently blank table, trace and coverage views.
func TestHTMLExport_NonJSONAttrReturnsError(t *testing.T) {
	doc := model.Document{
		Path:       "/test/doc",
		Properties: []string{"status", "ratio"},
		Nodes: []*model.Node{{
			ID:    "REQ-001",
			Attrs: map[string]any{"status": "approved", "ratio": math.NaN()},
		}},
	}
	var buf strings.Builder
	err := RenderDocPage(&buf, DocPageSpec{Doc: doc, Properties: doc.Properties})
	if err == nil {
		t.Fatal("RenderDocPage accepted a non-JSON attribute value")
	}
	if !strings.Contains(err.Error(), "encoding the page model") {
		t.Errorf("error = %v, want the page-model encoding failure", err)
	}
}

// countingWriter counts the bytes a render pushes into it and keeps none.
type countingWriter struct{ n int }

func (w *countingWriter) Write(p []byte) (int, error) {
	w.n += len(p)
	return len(p), nil
}

// TestHTMLExport_NonJSONAttrWritesNothing: the page model is encoded before the
// page head reaches the writer, so a failed render streams no partial page to a
// caller that resolves an error by writing out what it got.
func TestHTMLExport_NonJSONAttrWritesNothing(t *testing.T) {
	doc := model.Document{
		Path:       "/test/doc",
		Properties: []string{"status", "ratio"},
		Nodes: []*model.Node{{
			ID:    "REQ-001",
			Attrs: map[string]any{"status": "approved", "ratio": math.Inf(1)},
		}},
	}
	w := &countingWriter{}
	if err := RenderDocPage(w, DocPageSpec{Doc: doc, Properties: doc.Properties}); err == nil {
		t.Fatal("RenderDocPage accepted a non-JSON attribute value")
	}
	if w.n != 0 {
		t.Fatalf("failed render wrote %d bytes, want 0: the page model must be encoded first", w.n)
	}
}

// TestHTMLExport_FilterCheckboxEscapesCR: HTML normalizes a raw carriage return
// in an attribute value to a line feed, so a filter chip whose value contains one
// never matched the JSON model's value. The checkbox value keeps it as a
// character reference.
func TestHTMLExport_FilterCheckboxEscapesCR(t *testing.T) {
	doc := model.Document{
		Path:       "/test/doc",
		Properties: []string{"status", "note"},
		Nodes: []*model.Node{
			{ID: "REQ-001", Attrs: map[string]any{"status": "approved", "note": "line one\rline two"}},
			{ID: "REQ-002", Attrs: map[string]any{"status": "approved", "note": "other"}},
		},
	}
	out := exportPage(t, doc, doc.Properties)
	if strings.Contains(out, `value="line one`+"\r") {
		t.Error("a raw carriage return reached the checkbox value")
	}
	if !strings.Contains(out, `value="line one&#13;line two"`) {
		t.Error("the filter checkbox value does not preserve the carriage return")
	}
}
