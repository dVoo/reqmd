package exchange

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

func TestRenderDocument(t *testing.T) {
	items := []renderedItem{
		{
			ID:     "IMP-foo-StructA-abc1234",
			Title:  "StructA",
			Status: "approved",
			Body:   "StructA description.",
			Fields: map[string]any{
				"x-reqmd.imported":    true,
				"x-reqmd.source-file": "internal/foo/a.go",
				"x-reqmd.source-line": 12,
			},
		},
		{
			ID:     "IMP-foo-StructA-Method1-xyz5678",
			Title:  "Method1",
			Status: "approved",
			Depth:  1,
			Body:   "Method1 description.",
		},
	}
	var out strings.Builder
	writeDocumentHead(&out, "Package: foo", "This file is auto-generated. Do not edit by hand.")
	for _, it := range items {
		s, err := renderItem(it)
		if err != nil {
			t.Fatalf("renderItem: %v", err)
		}
		out.WriteString(s)
	}
	got := out.String()

	checks := []string{
		"# Package: foo",
		GeneratedMarker,
		"This file is auto-generated. Do not edit by hand.",
		"## IMP-foo-StructA-abc1234: StructA",
		"### IMP-foo-StructA-Method1-xyz5678: Method1",
		"x-reqmd.imported: true",
		"x-reqmd.source-file: internal/foo/a.go",
		"x-reqmd.source-line: 12",
		"status: approved",
		"trace: []",
		"```yaml reqmd",
		"StructA description.",
	}
	for _, want := range checks {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in rendered output:\n%s", want, got)
		}
	}

	// Parent heading must come before the child heading.
	if strings.Index(got, "## IMP-foo-StructA-abc1234") > strings.Index(got, "### IMP-foo-StructA-Method1") {
		t.Error("parent heading should come before child heading")
	}
}

func TestRenderItemHeadingDepth(t *testing.T) {
	top, err := renderItem(renderedItem{ID: "IMP-bar-Const-c0nst", Title: "Const", Status: "approved"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(top, "## IMP-bar-Const-c0nst") {
		t.Errorf("top-level requirement should use ##, got: %q", firstLine(top))
	}
	child, err := renderItem(renderedItem{ID: "IMP-bar-Sub-sub0", Title: "Sub", Status: "approved", Depth: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(child, "### IMP-bar-Sub-sub0") {
		t.Errorf("child requirement should use ###, got: %q", firstLine(child))
	}
}

func TestRenderItemFieldsDeterministic(t *testing.T) {
	// Attrs render in sorted key order regardless of map iteration order.
	r := renderedItem{ID: "IMP-x-Y-0000000", Title: "Y", Status: "approved", Fields: map[string]any{
		"zeta":  1,
		"alpha": "a",
		"mid":   []any{"p", "q"},
	}}
	first, err := renderItem(r)
	if err != nil {
		t.Fatal(err)
	}
	second, err := renderItem(r)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Error("renderItem must be deterministic across calls")
	}
	alpha, mid, zeta := strings.Index(first, "alpha:"), strings.Index(first, "mid:"), strings.Index(first, "zeta:")
	if alpha >= mid || mid >= zeta {
		t.Errorf("attrs not sorted; got:\n%s", first)
	}
	if !strings.Contains(first, "mid:\n  - p\n  - q\n") {
		t.Errorf("list attr not rendered as a YAML block list:\n%s", first)
	}
	if !strings.Contains(first, "zeta: 1\n") {
		t.Errorf("numeric attr not rendered verbatim:\n%s", first)
	}
}

// TestKindOfAgreesWithValidation pins the shared classifier: every value the
// rules accept, the writer renders, and every value they reject, it rejects too.
func TestKindOfAgreesWithValidation(t *testing.T) {
	values := []any{
		nil, "s", true, 1, int64(2), 1.5, json.Number("3"),
		[]any{}, []any{"a", 1}, []string{"b"}, []any{nil},
		map[string]any{"a": 1}, []any{[]any{"nested"}},
	}
	for _, v := range values {
		_, renderErr := renderItem(renderedItem{ID: "X-1", Title: "T", Fields: map[string]any{"a": v}})
		validateErr := checkScalarValue("a", v)
		if (renderErr == nil) != (validateErr == nil) {
			t.Errorf("%#v: validation error = %v, render error = %v; they must agree", v, validateErr, renderErr)
		}
	}
}

func TestRenderItemUnsupportedFieldType(t *testing.T) {
	_, err := renderItem(renderedItem{ID: "IMP-x-Y-0000000", Fields: map[string]any{
		"nested": map[string]any{"a": "b"},
	}})
	if err == nil {
		t.Fatal("expected an error for a nested-map attribute")
	}
	if !strings.Contains(err.Error(), "unsupported value type") {
		t.Errorf("unexpected error: %v", err)
	}
}

// TestRenderSection covers the two section shapes: a titled section renders a
// heading with no reqmd block, and an untitled section renders as a plain prose
// block (the document preamble and untitled sections use the same form).
func TestRenderSection(t *testing.T) {
	titled, err := renderItem(renderedItem{Kind: KindSection, Title: "Hydraulics", Body: "Prose."})
	if err != nil {
		t.Fatalf("renderItem: %v", err)
	}
	want := "## Hydraulics\nProse.\n\n"
	if titled != want {
		t.Errorf("titled section = %q, want %q", titled, want)
	}
	if strings.Contains(titled, "```reqmd") || strings.Contains(titled, "```yaml reqmd") {
		t.Error("a section must never render a reqmd block")
	}

	untitled, err := renderItem(renderedItem{Kind: KindSection, Body: "Preamble."})
	if err != nil {
		t.Fatalf("renderItem: %v", err)
	}
	if untitled != "Preamble.\n\n" {
		t.Errorf("untitled section = %q, want plain prose", untitled)
	}
}

func TestQuoteIfNeeded(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", `""`},
		{"foo", "foo"},
		{"/tmp/source.go", "/tmp/source.go"},
		{"IMP-foo-Bar-abc1234", "IMP-foo-Bar-abc1234"},
		{"weird:name", `"weird:name"`},
		{"weird # comment", `"weird # comment"`},
		{`say "hi"`, `"say \"hi\""`},
		{"it's fine", `"it's fine"`},
		{"line1\nline2", `"line1\nline2"`},
		{"col1\tcol2", `"col1\tcol2"`},
		{" foo", `" foo"`},
		{"foo ", `"foo "`},
		{"\tfoo", `"\tfoo"`},
		{"-foo", `"-foo"`},
		{"*foo", `"*foo"`},
		{`C:\Users\foo`, `"C:\\Users\\foo"`},
		{"[a, b]", `"[a, b]"`},
		{"{a: b}", `"{a: b}"`},
		{"a,b", `"a,b"`},
		{"50%", `"50%"`},
		// Values reqmd's attr scanner would retype if left plain (null, bool,
		// integer) must be quoted so they stay strings.
		{"null", `"null"`},
		{"Null", `"Null"`},
		{"NULL", `"NULL"`},
		{"~", `"~"`},
		{"true", `"true"`},
		{"True", `"True"`},
		{"false", `"false"`},
		{"123", `"123"`},
		{"007", `"007"`},
		{"-5", `"-5"`},
		// The scanner leaves floats and other non-integer numbers as strings,
		// so these stay plain — quoting them would be churn, not safety.
		{"yes", "yes"},
		{"no", "no"},
		{"1.5", "1.5"},
		{"2e3", "2e3"},
	}
	for _, c := range cases {
		if got := quoteIfNeeded(c.in); got != c.want {
			t.Errorf("quoteIfNeeded(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestQuoteIfNeededRoundTrip(t *testing.T) {
	for _, in := range []string{
		"line1\nline2",
		"col1\tcol2",
		`say "hi"`,
		`C:\Users\foo`,
		"normal",
		"",
		`weird: "value" with \backslash`,
		"[not, a, list]",
		"50%",
	} {
		quoted := quoteIfNeeded(in)
		var out any
		if err := yaml.Unmarshal([]byte(quoted), &out); err != nil {
			t.Fatalf("yaml.Unmarshal(%q): %v", quoted, err)
		}
		if out != in {
			t.Errorf("round-trip lost data: in=%q out=%v", in, out)
		}
	}
}

// TestRenderItemEscapesHeadingMarkdown pins that heading text carrying inline
// Markdown metacharacters stays literal, so a package or symbol named
// `__init__` keeps its underscores in the parsed ID and title.
func TestRenderItemEscapesHeadingMarkdown(t *testing.T) {
	out, err := renderItem(renderedItem{
		ID:     "IMP-__init__-Parse-1234567",
		Title:  "__init__ *x*",
		Status: "approved",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `## IMP-\_\_init\_\_-Parse-1234567: \_\_init\_\_ \*x\*`
	if got := firstLine(out); got != want {
		t.Errorf("heading = %q, want %q", got, want)
	}
	sec, err := renderItem(renderedItem{Kind: KindSection, Title: "a_b"})
	if err != nil {
		t.Fatal(err)
	}
	if got := firstLine(sec); got != `## a\_b` {
		t.Errorf("section heading = %q, want %q", got, `## a\_b`)
	}
}

// TestRenderItemHeadingSplitsOnTheFirstColonSpace pins the heading grammar the
// exchange validator relies on: reqmd reads a requirement ID as the heading
// text before the first ": ", so the writer must emit exactly that separator
// and must leave a bare colon inside the ID alone (escaping it, or cutting at
// the first ':', would silently change the ID reqmd reads back).
func TestRenderItemHeadingSplitsOnTheFirstColonSpace(t *testing.T) {
	out, err := renderItem(renderedItem{ID: "A:B-1", Title: "T: sub", Status: "approved"})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := firstLine(out), "## A:B-1: T: sub"; got != want {
		t.Fatalf("heading = %q, want %q", got, want)
	}
	id, title, found := strings.Cut(strings.TrimPrefix(firstLine(out), "## "), ": ")
	if !found || id != "A:B-1" || title != "T: sub" {
		t.Errorf("heading splits into (%q, %q); want (\"A:B-1\", \"T: sub\")", id, title)
	}
}

// TestWriteDocumentHeadEscapesTitle pins the document h1 escaping: an
// emphasis-like title must not lose its underscores.
func TestWriteDocumentHeadEscapesTitle(t *testing.T) {
	var out strings.Builder
	writeDocumentHead(&out, "Package: __init__", "")
	if got := firstLine(out.String()); got != "# Package: \\_\\_init\\_\\_" {
		t.Errorf("title = %q, want escaped underscores", got)
	}
}
