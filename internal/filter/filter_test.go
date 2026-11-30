package filter

import (
	"fmt"
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

func testReq(id, title string, attrs map[string]any) *model.Node {
	return &model.Node{
		Kind:  model.KindRequirement,
		ID:    id,
		Title: title,
		Attrs: attrs,
	}
}

func testDocs() []model.Document {
	return []model.Document{
		{
			Path:       "spec/sw",
			Properties: []string{"status", "trace", "version", "variant", "priority"},
			Nodes: []*model.Node{
				testReq("SW-001", "Parser", map[string]any{
					"status":   "approved",
					"version":  3,
					"variant":  []any{"Base", "Premium"},
					"priority": "High",
				}),
				testReq("SW-002", "Schema", map[string]any{
					"status":   "draft",
					"variant":  []any{"Sport"},
					"priority": "Critical",
				}),
				testReq("SW-003", "Common", map[string]any{
					"status":   "approved",
					"priority": "Medium",
				}),
			},
		},
		{
			Path:       "spec/stk",
			Properties: []string{"status", "source", "category"},
			Nodes: []*model.Node{
				testReq("STK-001", "Safety goal", map[string]any{
					"status":   "approved",
					"source":   "Safety",
					"category": "Validation",
				}),
			},
		},
	}
}

func validAttrsFor(docs []model.Document) map[string]struct{} {
	return BuildValidAttrs(docs)
}

func TestCompileAndMatch_Equality(t *testing.T) {
	docs := testDocs()
	f, err := Compile(`status == "approved"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	match, err := f.Match(testReq("X", "", map[string]any{"status": "approved"}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if !match {
		t.Fatal("approved req should match")
	}

	match, err = f.Match(testReq("Y", "", map[string]any{"status": "draft"}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if match {
		t.Fatal("draft req should not match")
	}
}

func TestCompileAndMatch_ArrayIn(t *testing.T) {
	docs := testDocs()
	f, err := Compile(`"Premium" in variant`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	match, err := f.Match(testReq("SW-001", "", map[string]any{"variant": []any{"Base", "Premium"}}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if !match {
		t.Fatal("req with [Base, Premium] should match \"Premium\" in variant")
	}

	match, err = f.Match(testReq("SW-002", "", map[string]any{"variant": []any{"Sport"}}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if match {
		t.Fatal("req with [Sport] should not match \"Premium\" in variant")
	}
}

func TestCompileAndMatch_NilAttribute(t *testing.T) {
	docs := testDocs()
	// SW-003 has no variant attr — should be nil, not match.
	f, err := Compile(`"Premium" in variant`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	match, err := f.Match(testReq("SW-003", "", map[string]any{"status": "approved"}))
	if err != nil {
		t.Fatalf("Match on nil variant: %v", err)
	}
	if match {
		t.Fatal("req without variant attr should not match \"Premium\" in variant")
	}
}

func TestCompileAndMatch_NilCoalescing(t *testing.T) {
	docs := testDocs()
	// Expression handles absence: variant == nil or "Base" in variant
	f, err := Compile(`variant == nil or "Base" in variant`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	// Req with no variant attr should match (variant == nil).
	match, err := f.Match(testReq("SW-003", "", map[string]any{"status": "approved"}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if !match {
		t.Fatal("req without variant should match `variant == nil or \"Base\" in variant`")
	}

	// Req with [Base, Premium] should match.
	match, err = f.Match(testReq("SW-001", "", map[string]any{"variant": []any{"Base", "Premium"}}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if !match {
		t.Fatal("req with [Base, Premium] should match")
	}

	// Req with [Sport] should not match.
	match, err = f.Match(testReq("SW-002", "", map[string]any{"variant": []any{"Sport"}}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if match {
		t.Fatal("req with [Sport] should not match")
	}
}

// TestMatch_MissingAttributeIsNonMatch pins the documented absence rule for
// expressions that do not guard it: a requirement lacking a referenced
// attribute evaluates it to nil, and the expression simply does not match
// instead of aborting the whole run. Both evaluation shapes are covered — a
// nil reaching a comparison operator (`version > 3`) and a nil reaching a
// field access (`meta.owner`).
func TestMatch_MissingAttributeIsNonMatch(t *testing.T) {
	docs := testDocs()
	f, err := Compile(`version > 3`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	match, err := f.Match(testReq("SW-003", "Common", map[string]any{"status": "approved"}))
	if err != nil {
		t.Fatalf("Match on a missing version must not fail: %v", err)
	}
	if match {
		t.Fatal("req without version must not match version > 3")
	}

	f, err = Compile(`meta.owner == "alice"`, map[string]struct{}{"meta": {}})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	match, err = f.Match(testReq("ND-002", "No meta", map[string]any{"status": "approved"}))
	if err != nil {
		t.Fatalf("Match on a missing meta must not fail: %v", err)
	}
	if match {
		t.Fatal(`req without meta must not match meta.owner == "alice"`)
	}
}

// TestMatch_TypeErrorStaysFatal keeps the narrow reading of absence narrow: an
// expression whose two concrete operand types do not compare is a mistake in
// the filter, not a missing attribute, so it still aborts the run. A non-bool
// result keeps failing the same way.
func TestMatch_TypeErrorStaysFatal(t *testing.T) {
	docs := testDocs()
	f, err := Compile(`priority > 3`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if _, err := f.Match(testReq("SW-001", "Parser", map[string]any{"priority": "High"})); err == nil {
		t.Fatal("string > int is a type error in the expression and must stay fatal")
	}

	f, err = Compile(`id matches "["`, validAttrsFor(docs))
	if err == nil {
		t.Fatal("an invalid regexp must stay fatal (it is rejected when the expression compiles)")
	}

	f, err = Compile(`version * 2`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if _, err := f.Match(testReq("SW-001", "Parser", map[string]any{"version": 3})); err == nil {
		t.Fatal("a non-bool result must stay fatal")
	}
}

func TestCompileAndMatch_NumericComparison(t *testing.T) {
	docs := testDocs()
	f, err := Compile(`version > 2`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	match, err := f.Match(testReq("X", "", map[string]any{"version": 3}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if !match {
		t.Fatal("version 3 > 2 should match")
	}

	match, err = f.Match(testReq("Y", "", map[string]any{"version": 1}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if match {
		t.Fatal("version 1 > 2 should not match")
	}
}

func TestCompileAndMatch_BuiltInIDAndTitle(t *testing.T) {
	docs := testDocs()
	f, err := Compile(`id startsWith "SW-"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	match, err := f.Match(testReq("SW-001", "Parser", nil))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if !match {
		t.Fatal("SW-001 should match id startsWith \"SW-\"")
	}

	match, err = f.Match(testReq("STK-001", "Safety", nil))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if match {
		t.Fatal("STK-001 should not match id startsWith \"SW-\"")
	}
}

func TestCompileAndMatch_BooleanComposition(t *testing.T) {
	docs := testDocs()
	f, err := Compile(`status == "approved" and priority == "High"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	match, err := f.Match(testReq("X", "", map[string]any{"status": "approved", "priority": "High"}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if !match {
		t.Fatal("approved + High should match")
	}

	match, err = f.Match(testReq("Y", "", map[string]any{"status": "approved", "priority": "Medium"}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if match {
		t.Fatal("approved + Medium should not match")
	}
}

func TestCompile_SyntaxError(t *testing.T) {
	docs := testDocs()
	_, err := Compile(`status ==`, validAttrsFor(docs))
	if err == nil {
		t.Fatal("expected syntax error for incomplete expression")
	}
}

func TestCompile_UnknownAttribute(t *testing.T) {
	docs := testDocs()
	_, err := Compile(`nonexistent == "foo"`, validAttrsFor(docs))
	if err == nil {
		t.Fatal("expected error for unknown attribute")
	}
}

func TestCompile_EmptyExpression(t *testing.T) {
	_, err := Compile("", validAttrsFor(testDocs()))
	if err == nil {
		t.Fatal("expected error for empty expression")
	}
}

func TestCompile_AllowsExprBuiltins(t *testing.T) {
	docs := testDocs()
	// expr renders a built-in call as a BuiltinNode, never as an identifier, so
	// the strict typo check never sees the function name.
	for _, src := range []string{`len(variant) > 0`, `id startsWith "SW-"`, `count(trace) > 0`} {
		if _, err := Compile(src, validAttrsFor(docs)); err != nil {
			t.Errorf("Compile(%q) = %v, want the builtin to be accepted in strict mode", src, err)
		}
	}
	// An unknown bare identifier is still rejected: the builtin name is not an
	// allowlist entry that lets arbitrary names through.
	if _, err := Compile(`stringz(variant) == ""`, validAttrsFor(docs)); err == nil {
		t.Error("Compile with an unknown function name should fail the typo check")
	}
}

func TestCompile_AllowsCrossSchemaAttribute(t *testing.T) {
	docs := testDocs()
	// `source` is only in spec/stk schema, not in spec/sw.
	// Global typo check: valid because it exists in at least one schema.
	_, err := Compile(`source == "Safety"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("attribute from a different schema should be valid: %v", err)
	}
}

func TestFilterDocs(t *testing.T) {
	docs := testDocs()
	f, err := Compile(`status == "approved"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	filtered, err := f.FilterDocs(docs)
	if err != nil {
		t.Fatalf("FilterDocs: %v", err)
	}

	// spec/sw: SW-001 (approved), SW-002 (draft), SW-003 (approved) → 2 match
	if got := len(filtered[0].Requirements()); got != 2 {
		t.Fatalf("spec/sw: expected 2 reqs, got %d", got)
	}
	// spec/stk: STK-001 (approved) → 1 match
	if got := len(filtered[1].Requirements()); got != 1 {
		t.Fatalf("spec/stk: expected 1 req, got %d", got)
	}

	// Verify IDs
	if filtered[0].Requirements()[0].ID != "SW-001" {
		t.Fatalf("expected SW-001, got %s", filtered[0].Requirements()[0].ID)
	}
	if filtered[0].Requirements()[1].ID != "SW-003" {
		t.Fatalf("expected SW-003, got %s", filtered[0].Requirements()[1].ID)
	}
}

func TestFilterDocs_PreservesDocStructure(t *testing.T) {
	docs := testDocs()
	// Filter that matches nothing in spec/sw
	f, err := Compile(`source == "Safety"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	filtered, err := f.FilterDocs(docs)
	if err != nil {
		t.Fatalf("FilterDocs: %v", err)
	}

	// spec/sw should still be present (with 0 reqs)
	if filtered[0].Path != "spec/sw" {
		t.Fatalf("spec/sw should be preserved, got path %s", filtered[0].Path)
	}
	if len(filtered[0].Requirements()) != 0 {
		t.Fatalf("spec/sw should have 0 reqs, got %d", len(filtered[0].Requirements()))
	}
	// spec/stk should have 1 req
	if len(filtered[1].Requirements()) != 1 {
		t.Fatalf("spec/stk should have 1 req, got %d", len(filtered[1].Requirements()))
	}
}

func TestFilterDocs_DoesNotMutateOriginal(t *testing.T) {
	docs := testDocs()
	originalCount := len(docs[0].Requirements())

	f, err := Compile(`status == "approved"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	_, err = f.FilterDocs(docs)
	if err != nil {
		t.Fatalf("FilterDocs: %v", err)
	}

	if len(docs[0].Requirements()) != originalCount {
		t.Fatalf("original docs mutated: expected %d reqs, got %d", originalCount, len(docs[0].Requirements()))
	}
}

func TestFilterDocs_KeepsSectionsThatStillLeadSomewhere(t *testing.T) {
	docs := testDocs()
	docs[0].Nodes = []*model.Node{
		{Kind: model.KindSection, Title: "Section", Body: "Section intro.", Children: []*model.Node{
			testReq("SW-001", "Parser", map[string]any{"status": "approved"}),
			testReq("SW-002", "Schema", map[string]any{"status": "draft"}),
		}},
		{Kind: model.KindSection, Title: "Note", Body: "A leaf information item."},
		{Kind: model.KindSection, Title: "Empty heading"},
	}
	f, err := Compile(`status == "approved"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	filtered, err := f.FilterDocs(docs)
	if err != nil {
		t.Fatalf("FilterDocs: %v", err)
	}

	nodes := filtered[0].Nodes
	if len(nodes) != 2 {
		t.Fatalf("expected 2 top-level nodes (folder + leaf note), got %d: %+v", len(nodes), titles(nodes))
	}
	folder := nodes[0]
	if folder.Kind != model.KindSection || folder.Title != "Section" {
		t.Fatalf("nodes[0] = %v %q, want section Section", folder.Kind, folder.Title)
	}
	if len(folder.Children) != 1 || folder.Children[0].ID != "SW-001" {
		t.Fatalf("folder children = %+v, want [SW-001] (SW-002 pruned)", folder.Children)
	}
	if nodes[1].Kind != model.KindSection || nodes[1].Title != "Note" {
		t.Fatalf("nodes[1] = %v %q, want leaf section Note", nodes[1].Kind, nodes[1].Title)
	}
	if reqs := filtered[0].Requirements(); len(reqs) != 1 || reqs[0].ID != "SW-001" {
		t.Fatalf("Requirements() = %+v, want [SW-001]", reqs)
	}
}

// A section that had children but lost them all to the filter is context for
// content that is gone: it is dropped even when it carries prose.
func TestFilterDocs_DropsSectionThatLostAllChildren(t *testing.T) {
	docs := testDocs()
	docs[0].Nodes = []*model.Node{
		{Kind: model.KindSection, Title: "Draft chapter", Body: "Introduces draft-only requirements.", Children: []*model.Node{
			testReq("SW-001", "Parser", map[string]any{"status": "draft"}),
		}},
		{Kind: model.KindSection, Title: "Approved chapter", Children: []*model.Node{
			testReq("SW-002", "Schema", map[string]any{"status": "approved"}),
		}},
	}
	f, err := Compile(`status == "approved"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	filtered, err := f.FilterDocs(docs)
	if err != nil {
		t.Fatalf("FilterDocs: %v", err)
	}
	nodes := filtered[0].Nodes
	if len(nodes) != 1 || nodes[0].Title != "Approved chapter" {
		t.Fatalf("top-level nodes = %+v, want only [Approved chapter]", titles(nodes))
	}
}

// A leaf section is content: it survives a filter even with no requirements in
// sight. A rationale-only section counts as content too.
func TestFilterDocs_KeepsLeafSectionsAndPreamble(t *testing.T) {
	docs := testDocs()
	docs[0].Nodes = []*model.Node{
		{Kind: model.KindSection, Level: 0, Body: "Preamble prose."},
		{Kind: model.KindSection, Title: "Decision note", Rationale: "Because."},
		{Kind: model.KindSection, Title: "Approved", Children: []*model.Node{
			testReq("SW-001", "Parser", map[string]any{"status": "approved"}),
		}},
	}
	f, err := Compile(`status == "approved"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	filtered, err := f.FilterDocs(docs)
	if err != nil {
		t.Fatalf("FilterDocs: %v", err)
	}
	nodes := filtered[0].Nodes
	if len(nodes) != 3 {
		t.Fatalf("top-level nodes = %+v, want preamble, leaf note and section", titles(nodes))
	}
	if nodes[0].Level != 0 || nodes[0].Body != "Preamble prose." {
		t.Fatalf("nodes[0] = %+v, want surviving preamble", nodes[0])
	}
	if nodes[1].Title != "Decision note" || nodes[1].Rationale != "Because." {
		t.Fatalf("nodes[1] = %+v, want surviving rationale-only section", nodes[1])
	}
}

// titles is a debug helper for prune assertions.
func titles(nodes []*model.Node) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, fmt.Sprintf("%q(body=%q,children=%d)", n.Title, n.Body, len(n.Children)))
	}
	return out
}

func TestFilterDocs_ReattachesChildrenOfPrunedReq(t *testing.T) {
	docs := testDocs()
	child := testReq("SW-CHILD", "Child", map[string]any{"status": "approved"})
	docs[0].Nodes = []*model.Node{
		{Kind: model.KindRequirement, ID: "SW-PARENT", Title: "Parent", Attrs: map[string]any{"status": "draft"}, Children: []*model.Node{child}},
	}
	f, err := Compile(`status == "approved"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	filtered, err := f.FilterDocs(docs)
	if err != nil {
		t.Fatalf("FilterDocs: %v", err)
	}

	nodes := filtered[0].Nodes
	if len(nodes) != 1 || nodes[0].ID != "SW-CHILD" {
		t.Fatalf("pruned parent's child should be re-attached: %+v", nodes)
	}
}

// FilterDocsAndIDs must return exactly what FilterDocs returns: the same
// pruned tree (nested sections, a container that only partly matches, a pruned
// requirement whose child survives) and the matching-ID set, from a single
// evaluation pass.
func TestFilterDocsAndIDs_MatchesSeparateCalls(t *testing.T) {
	docs := testDocs()
	child := testReq("SW-CHILD", "Child", map[string]any{"status": "approved"})
	docs[0].Nodes = []*model.Node{
		{Kind: model.KindSection, Title: "Chapter", Body: "Chapter intro.", Children: []*model.Node{
			testReq("SW-001", "Parser", map[string]any{"status": "approved"}),
			{Kind: model.KindSection, Title: "Drafts", Body: "Draft-only work.", Children: []*model.Node{
				testReq("SW-002", "Schema", map[string]any{"status": "draft"}),
			}},
			{Kind: model.KindSection, Title: "Approved", Children: []*model.Node{
				testReq("SW-003", "Common", map[string]any{"status": "approved"}),
			}},
		}},
		{Kind: model.KindSection, Level: 0, Body: "Preamble prose."},
		{Kind: model.KindRequirement, ID: "SW-PARENT", Title: "Parent", Attrs: map[string]any{"status": "draft"}, Children: []*model.Node{child}},
	}
	f, err := Compile(`status == "approved"`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	wantDocs, err := f.FilterDocs(docs)
	if err != nil {
		t.Fatalf("FilterDocs: %v", err)
	}
	gotDocs, gotIDs, err := f.FilterDocsAndIDs(docs)
	if err != nil {
		t.Fatalf("FilterDocsAndIDs: %v", err)
	}

	if !reflect.DeepEqual(gotDocs, wantDocs) {
		t.Fatalf("docs differ from FilterDocs:\n got %v\nwant %v", titles(gotDocs[0].Nodes), titles(wantDocs[0].Nodes))
	}
	// Pin the expectation so the comparison cannot pass with both sides wrong:
	// the partly matching chapter survives with its approved content, the
	// draft-only folder is dropped, and the pruned parent's child is re-attached.
	wantTop := []string{
		`"Chapter"(body="Chapter intro.",children=2)`,
		`""(body="Preamble prose.",children=0)`,
		`"Child"(body="",children=0)`,
	}
	if got := titles(gotDocs[0].Nodes); !reflect.DeepEqual(got, wantTop) {
		t.Fatalf("top-level nodes = %v, want %v", got, wantTop)
	}
	wantChapter := []string{
		`"Parser"(body="",children=0)`,
		`"Approved"(body="",children=1)`,
	}
	if got := titles(gotDocs[0].Nodes[0].Children); !reflect.DeepEqual(got, wantChapter) {
		t.Fatalf("chapter children = %v, want %v", got, wantChapter)
	}
	wantIDs := map[string]struct{}{"SW-001": {}, "SW-003": {}, "SW-CHILD": {}, "STK-001": {}}
	if !maps.Equal(gotIDs, wantIDs) {
		t.Fatalf("ID set = %v, want %v", gotIDs, wantIDs)
	}
}

func TestExprAndRefs(t *testing.T) {
	docs := testDocs()
	f, err := Compile(`status == "approved" and "Base" in variant`, validAttrsFor(docs))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	if f.Expr() != `status == "approved" and "Base" in variant` {
		t.Fatalf("Expr(): got %q", f.Expr())
	}

	// refs should be deduplicated and sorted: status, variant
	refs := f.Refs()
	if len(refs) != 2 {
		t.Fatalf("expected 2 refs, got %d: %v", len(refs), refs)
	}
	if refs[0] != "status" || refs[1] != "variant" {
		t.Fatalf("expected [status variant], got %v", refs)
	}
}

func TestBuildValidAttrs(t *testing.T) {
	docs := testDocs()
	valid := BuildValidAttrs(docs)

	// Should include schema properties from both docs
	for _, attr := range []string{"status", "trace", "version", "variant", "priority", "source", "category"} {
		if _, ok := valid[attr]; !ok {
			t.Errorf("expected %q in valid attrs", attr)
		}
	}
	// Should include built-in vars
	for _, attr := range []string{"id", "title"} {
		if _, ok := valid[attr]; !ok {
			t.Errorf("expected built-in %q in valid attrs", attr)
		}
	}
}

// undeclaredDocs is testDocs plus a requirement carrying an attribute that
// no schema declares (`owner`), the relaxed-filtering scenario.
func undeclaredDocs() []model.Document {
	docs := testDocs()
	docs[0].Nodes = append(docs[0].Nodes, testReq("SW-004", "Undeclared", map[string]any{
		"status": "approved",
		"owner":  "alice",
	}))
	return docs
}

func TestBuildFoundAttrs(t *testing.T) {
	found := BuildFoundAttrs(undeclaredDocs())
	if _, ok := found["owner"]; !ok {
		t.Error("BuildFoundAttrs should collect attributes present on requirements")
	}
	if _, ok := BuildValidAttrs(undeclaredDocs())["owner"]; ok {
		t.Error("BuildValidAttrs must not contain an undeclared attribute")
	}
}

// TestCompileForDocs_StrictRejectsUndeclared pins the default behavior: the
// global typo check rejects attributes that no schema declares.
func TestCompileForDocs_StrictRejectsUndeclared(t *testing.T) {
	_, _, err := CompileForDocs(undeclaredDocs(), `owner == "alice"`, false)
	if err == nil {
		t.Fatal("strict mode should reject an attribute not declared in any schema")
	}
}

// TestCompileForDocs_RelaxedAllowsFoundAttr is the relaxed-filter contract:
// an attribute present on a requirement becomes filterable even though no
// schema.yaml declares it, and the deviation is reported as a warning.
func TestCompileForDocs_RelaxedAllowsFoundAttr(t *testing.T) {
	docs := undeclaredDocs()
	f, warnings, err := CompileForDocs(docs, `owner == "alice"`, true)
	if err != nil {
		t.Fatalf("relaxed mode should allow a present-but-undeclared attribute: %v", err)
	}
	if len(warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d: %v", len(warnings), warnings)
	}
	if !strings.Contains(warnings[0], "owner") {
		t.Fatalf("warning should name the attribute, got %q", warnings[0])
	}

	match, err := f.Match(docs[0].Nodes[3])
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if !match {
		t.Fatal("SW-004 has owner=alice and should match")
	}
	if match, _ := f.Match(docs[0].Nodes[0]); match {
		t.Fatal("SW-001 has no owner and should not match")
	}
}

// TestCompileForDocs_RelaxedWarnsOnTrulyUnknown verifies relaxed mode turns
// a genuine typo into a warning instead of aborting the run.
func TestCompileForDocs_RelaxedWarnsOnTrulyUnknown(t *testing.T) {
	f, warnings, err := CompileForDocs(undeclaredDocs(), `nonexistent == "x"`, true)
	if err != nil {
		t.Fatalf("relaxed mode should not fail on an unknown attribute: %v", err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "nonexistent") {
		t.Fatalf("expected one warning naming 'nonexistent', got %v", warnings)
	}
	// AllowUndefinedVariables makes the unknown name evaluate to nil, so
	// nothing matches rather than erroring.
	match, err := f.Match(testReq("X", "", map[string]any{"status": "approved"}))
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if match {
		t.Fatal("an unknown attribute should not match any requirement")
	}
}

// TestCompileForDocs_RelaxedDeclaredAttrNoWarning keeps relaxed mode quiet
// for expressions that only use declared attributes.
func TestCompileForDocs_RelaxedDeclaredAttrNoWarning(t *testing.T) {
	_, warnings, err := CompileForDocs(undeclaredDocs(), `status == "approved"`, true)
	if err != nil {
		t.Fatalf("CompileForDocs: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("declared attributes must not warn, got %v", warnings)
	}
}

// TestCompileForDocs_EmptyExpression asserts the no-filter fast path.
func TestCompileForDocs_EmptyExpression(t *testing.T) {
	f, warnings, err := CompileForDocs(undeclaredDocs(), "", true)
	if err != nil || f != nil || warnings != nil {
		t.Fatalf("empty expression should yield (nil, nil, nil), got (%v, %v, %v)", f, warnings, err)
	}
}

// TestInSet pins the filter membership rule: a nil set means no filter is
// active, so every ID passes.
func TestInSet(t *testing.T) {
	tests := []struct {
		name string
		set  map[string]struct{}
		id   string
		want bool
	}{
		{name: "nil set passes", set: nil, id: "REQ-1", want: true},
		{name: "empty set rejects", set: map[string]struct{}{}, id: "REQ-1", want: false},
		{name: "present passes", set: map[string]struct{}{"REQ-1": {}}, id: "REQ-1", want: true},
		{name: "absent rejects", set: map[string]struct{}{"REQ-2": {}}, id: "REQ-1", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := InSet(tt.set, tt.id); got != tt.want {
				t.Errorf("InSet(%v, %q) = %v, want %v", tt.set, tt.id, got, tt.want)
			}
		})
	}
}
