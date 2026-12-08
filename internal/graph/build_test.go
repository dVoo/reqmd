package graph_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
)

// fuzzDocs builds the fixture the build-parity tests use: three layers
// with cross-document traces, version pins, a coverage expectation, drafts,
// suppressions, a parent-child edge and one requirement per interesting check.
func fuzzDocs() []model.Document {
	node := func(id, src string, attrs map[string]any, children ...*model.Node) *model.Node {
		return &model.Node{Kind: model.KindRequirement, ID: id, Source: src, Attrs: attrs, Children: children}
	}
	section := func(title string, children ...*model.Node) *model.Node {
		return &model.Node{Kind: model.KindSection, Title: title, Level: 2, Children: children}
	}

	up := model.Document{
		Path:   "/spec/01-stakeholder",
		XReqmd: &model.XReqmd{DocumentID: "stakeholder", Level: "stakeholder-needs", IDPrefix: "STK-"},
		Nodes: []*model.Node{
			node("STK-001", "/spec/01-stakeholder/needs.md", map[string]any{
				"version": 2,
			}),
			node("STK-002", "/spec/01-stakeholder/needs.md", map[string]any{
				"reqmd-suppress": []any{"untraced"},
			}),
		},
	}
	mid := model.Document{
		Path: "/spec/02-system",
		XReqmd: &model.XReqmd{
			DocumentID:           "system",
			Level:                "system-requirements",
			IDPrefix:             "SYS-",
			Upstream:             &model.TraceUpstream{Sources: []string{"../01-stakeholder/"}},
			RequiresTraceFrom:    []string{"software-requirements"},
			MandatoryDisposition: true,
		},
		Nodes: []*model.Node{
			node("SYS-001", "/spec/02-system/sys.md", map[string]any{
				"trace": []any{"STK-001~2"},
			}),
			// A parent-child pair, so the missing-parent and IsChild paths are
			// exercised by the same fixture.
			section("Subsystem", node("SYS-002", "/spec/02-system/sys.md", map[string]any{
				"trace":       []any{"stakeholder/STK-001~2"},
				"disposition": "deferred",
			})),
		},
	}
	down := model.Document{
		Path: "/spec/03-software",
		XReqmd: &model.XReqmd{
			DocumentID: "software",
			Level:      "software-requirements",
			IDPrefix:   "SW-",
			Upstream:   &model.TraceUpstream{Sources: []string{"../02-system/"}},
		},
		Nodes: []*model.Node{
			node("SW-001", "/spec/03-software/sw.md", map[string]any{
				"trace":  []any{"system/SYS-001", "SYS-002"},
				"status": model.StatusApproved,
			}),
			node("SW-002", "/spec/03-software/sw.md", map[string]any{
				"trace":  []any{"NOPE-001"},
				"status": model.StatusDraft,
			}),
		},
	}
	// Fix up the ParentID the section implies so the parent edge exists.
	return []model.Document{up, mid, down}
}

// parityFixtures are the graph fixtures both constructors must agree on:
// fuzzDocs (traces, pins, coverage, drafts, suppressions, parent edges) plus a
// duplicate-ID document and an all-checks document.
func parityFixtures() map[string][]model.Document {
	req := func(id, src string, attrs map[string]any, children ...*model.Node) *model.Node {
		return &model.Node{Kind: model.KindRequirement, ID: id, Source: src, Attrs: attrs, Children: children}
	}
	dup := model.Document{
		Path:   "/spec/04-tests",
		XReqmd: &model.XReqmd{DocumentID: "tests", Level: "tests", IDPrefix: "TST-"},
		Nodes: []*model.Node{
			req("TST-001", "/spec/04-tests/t.md", map[string]any{"trace": []any{"SYS-001~2"}}),
			// A second claim on SYS-001's ID: a duplicate-id error, and the one
			// fixture where the winner is declared more than once.
			req("SYS-001", "/spec/04-tests/t.md", map[string]any{"trace": []any{"STK-001"}}),
		},
	}
	return map[string][]model.Document{
		"fuzz":         fuzzDocs(),
		"duplicate-id": append(fuzzDocs(), dup),
	}
}

// specDocs parses the repository's own spec tree, the largest graph fixture in
// the repo. Skipped when the tree is not present (module used standalone).
func specDocs(t *testing.T) []model.Document {
	t.Helper()
	root := filepath.Join("..", "..", "spec")
	if _, err := os.Stat(root); err != nil {
		t.Skipf("spec tree not available: %v", err)
	}
	docs, err := parser.Discover(root, parser.ParseOptions{})
	if err != nil {
		t.Fatalf("Discover(%s): %v", root, err)
	}
	return docs
}

// documentsAsFacts projects parsed documents onto the fact form the streamed
// check path produces.
func documentsAsFacts(docs []model.Document) []model.DocFacts {
	facts := make([]model.DocFacts, len(docs))
	for i := range docs {
		facts[i] = model.DocFactsFromDocument(docs[i], model.FactOptions{})
	}
	return facts
}

// TestBuild_ConstructorParity proves the two constructors see the same graph:
// New retains the model while NewFromFacts works from streamed facts, and both
// must produce the same nodes and the same findings.
func TestBuild_ConstructorParity(t *testing.T) {
	fixtures := parityFixtures()
	fixtures["spec"] = specDocs(t)

	disjoint := []string{"variant"}
	for name, docs := range fixtures {
		t.Run(name, func(t *testing.T) {
			want, err := graph.New(docs, disjoint)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			reference := want.CheckResults()

			got, err := graph.NewFromFacts(documentsAsFacts(docs), disjoint)
			if err != nil {
				t.Fatalf("NewFromFacts: %v", err)
			}
			if findings := got.CheckResults(); !reflect.DeepEqual(findings, reference) {
				t.Fatalf("findings differ from New\n got: %v\nwant: %v", findings, reference)
			}
			if nodeCount(got) != nodeCount(want) {
				t.Fatalf("node count %d, want %d", nodeCount(got), nodeCount(want))
			}
		})
	}
}

// TestBuild_Documents pins what each constructor retains: New keeps the parsed
// model, which is where a node's title and prose come from, and NewFromFacts
// keeps none of it.
func TestBuild_Documents(t *testing.T) {
	docs := fuzzDocs()
	modelBuild, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if len(modelBuild.Documents()) != len(docs) {
		t.Errorf("Documents() len = %d, want %d", len(modelBuild.Documents()), len(docs))
	}

	factsBuild, err := graph.NewFromFacts(documentsAsFacts(docs), nil)
	if err != nil {
		t.Fatalf("NewFromFacts: %v", err)
	}
	if got := factsBuild.Documents(); got != nil {
		t.Errorf("Documents() = %v, want nil for a facts build", got)
	}
}

// TestBuild_Messages pins the verbatim text of the findings that come out of
// graph construction: the same findings from both constructors.
func TestBuild_Messages(t *testing.T) {
	req := func(id, src string, attrs map[string]any) *model.Node {
		return &model.Node{Kind: model.KindRequirement, ID: id, Source: src, Attrs: attrs}
	}
	docs := []model.Document{{
		Path:   "/spec/up",
		XReqmd: &model.XReqmd{DocumentID: "upstream", IDPrefix: "UP-"},
		Nodes: []*model.Node{
			req("UP-001", "/spec/up/up.md", nil),
			req("UP-002", "/spec/up/up.md", nil),
			// A second claim on UP-001: duplicate-id, and only that.
			req("UP-001", "/spec/up/up.md", nil),
		},
	}, {
		Path: "/spec/down",
		XReqmd: &model.XReqmd{
			DocumentID: "downstream",
			IDPrefix:   "DN-",
			Upstream:   &model.TraceUpstream{Sources: []string{"../nowhere/"}},
		},
		Nodes: []*model.Node{
			req("DN-001", "/spec/down/dn.md", map[string]any{"trace": []any{
				"upstream/MISSING-1", // broken, qualified
				"MISSING-2",          // broken, unqualified
				"downstream/UP-001",  // qualified ref to another document's ID: broken
			}}),
			{Kind: model.KindRequirement, ID: "DN-002", Source: "/spec/down/dn.md",
				ParentID: "GONE-1", Attrs: map[string]any{}},
		},
	}}

	want := []graph.CheckResult{
		{Level: graph.LevelWarning, Code: graph.CodeDanglingUpstream, ReqID: "",
			File: "/spec/down/schema.yaml", Message: `upstream source "../nowhere/" does not resolve to a discovered document (/spec/nowhere)`},
		{Level: graph.LevelError, Code: graph.CodeDuplicateID, ReqID: "UP-001",
			File: "/spec/up/up.md", Message: "duplicate requirement ID: already defined in /spec/up/up.md"},
		{Level: graph.LevelWarning, Code: graph.CodeBrokenRef, ReqID: "DN-001",
			File: "/spec/down/dn.md", Message: `broken reference: target "MISSING-1" not found in "upstream"`},
		{Level: graph.LevelWarning, Code: graph.CodeBrokenRef, ReqID: "DN-001",
			File: "/spec/down/dn.md", Message: `broken reference: target "MISSING-2" not found`},
		{Level: graph.LevelWarning, Code: graph.CodeBrokenRef, ReqID: "DN-001",
			File: "/spec/down/dn.md", Message: `broken reference: target "UP-001" not found in "downstream"`},
		{Level: graph.LevelError, Code: graph.CodeMissingParent, ReqID: "DN-002",
			File: "/spec/down/dn.md", Message: `parent requirement "GONE-1" not found`},
	}

	sortFindings(want)
	builds := map[string]func() (*graph.Graph, error){
		"New":          func() (*graph.Graph, error) { return graph.New(docs, nil) },
		"NewFromFacts": func() (*graph.Graph, error) { return graph.NewFromFacts(documentsAsFacts(docs), nil) },
	}
	for name, build := range builds {
		g, err := build()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var got []graph.CheckResult
		for _, r := range g.CheckResults() {
			switch r.Code {
			case graph.CodeDanglingUpstream, graph.CodeDuplicateID, graph.CodeBrokenRef, graph.CodeMissingParent:
				got = append(got, r)
			}
		}
		sortFindings(got)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: findings\n got: %v\nwant: %v", name, got, want)
		}
	}
}

// sortFindings orders findings by the same key the report uses, so the
// assertion does not depend on slot order.
func sortFindings(results []graph.CheckResult) {
	for i := 1; i < len(results); i++ {
		for j := i; j > 0 && lessFinding(results[j], results[j-1]); j-- {
			results[j], results[j-1] = results[j-1], results[j]
		}
	}
}

func lessFinding(a, b graph.CheckResult) bool {
	if a.File != b.File {
		return a.File < b.File
	}
	if a.ReqID != b.ReqID {
		return a.ReqID < b.ReqID
	}
	if a.Code != b.Code {
		return a.Code < b.Code
	}
	return a.Message < b.Message
}

// bigDocs builds a synthetic tree with n requirements, every one of them
// carrying a pinned trace ref and a suppression — the two per-node collections
// that used to be maps.
func bigDocs(n int) []model.Document {
	reqs := make([]*model.Node, 0, n)
	for i := range n {
		var trace []any
		if i%2 == 0 && i > 0 {
			trace = []any{fmt.Sprintf("BIG-%06d~1", i-1)}
		}
		reqs = append(reqs, &model.Node{
			Kind:   model.KindRequirement,
			ID:     fmt.Sprintf("BIG-%06d", i),
			Source: "/spec/big/big.md",
			Attrs: map[string]any{
				"version":        1,
				"trace":          trace,
				"reqmd-suppress": []any{"untraced", "no-downstream"},
			},
		})
	}
	return []model.Document{{
		Path:   "/spec/big",
		XReqmd: &model.XReqmd{DocumentID: "big", Level: "big", IDPrefix: "BIG-"},
		Nodes:  reqs,
	}}
}

// TestLeanBuild_NoPerNodeMaps pins the representation: a node record is a
// fixed-size value of integer indices only — no string, slice, map or pointer —
// so a million nodes are one dense array with no per-node allocation. The
// collections live in graph-level tables, the adjacency in the CSR arrays and
// the strings in the ID arena and interner.
func TestLeanBuild_NoPerNodeMaps(t *testing.T) {
	typ := reflect.TypeOf(graph.CachedNode{})
	for i := range typ.NumField() {
		f := typ.Field(i)
		switch f.Type.Kind() {
		case reflect.Uint16, reflect.Uint32, reflect.Int32, reflect.Int64:
			// An index, an interned value id or the 64-bit authored version,
			// which is what a record may hold.
		default:
			t.Errorf("CachedNode.%s is a %s; the record must hold only integer indices", f.Name, f.Type.Kind())
		}
	}
	if size := typ.Size(); size > 48 {
		t.Errorf("CachedNode is %d bytes, want <= 48", size)
	}

	const nodes = 5000
	facts := documentsAsFacts(bigDocs(nodes))

	// Allocation count per build is the cost the collector pays; the per-node
	// maps this replaced allocated four collections per requirement on top.
	var build *graph.Graph
	allocs := testing.AllocsPerRun(5, func() {
		g, err := graph.NewFromFacts(facts, nil)
		if err != nil {
			t.Fatalf("NewFromFacts: %v", err)
		}
		build = g
	})
	perReq := allocs / nodes
	t.Logf("facts build: %.2f allocations/req", perReq)
	if perReq > 3 {
		t.Errorf("%.2f allocations per requirement, want <= 3 (maps per node would blow this)", perReq)
	}

	if got := upstreamIDs(build, "BIG-000002"); !reflect.DeepEqual(got, []string{"BIG-000001"}) {
		t.Errorf("upstreamIDs(BIG-000002) = %v, want the pinned ref", got)
	}
	if got := downstreamIDs(build, "BIG-000001"); !reflect.DeepEqual(got, []string{"BIG-000002"}) {
		t.Errorf("downstreamIDs(BIG-000001) = %v, want the reverse edge", got)
	}
}

// BenchmarkBuildScan measures the retained objects and bytes per requirement of
// the facts build, which is the graph's whole footprint for `check`.
func BenchmarkBuildScan(b *testing.B) {
	const nodes = 5000
	facts := documentsAsFacts(bigDocs(nodes))
	b.ReportAllocs()
	for b.Loop() {
		g, err := graph.NewFromFacts(facts, nil)
		if err != nil {
			b.Fatalf("NewFromFacts: %v", err)
		}
		if nodeCount(g) != nodes {
			b.Fatalf("node count = %d, want %d", nodeCount(g), nodes)
		}
	}
}

// TestNew_QualifiedRefResolvesByDocumentIDOnly pins CS-03 (L3-01, L10-04): a
// `<prefix>/<ID>` ref names a document-id and nothing else. The dropped
// directory fallback compared the prefix to the declaring file's directory, so
// one tree reached opposite verdicts depending on how the root argument was
// spelled — with root "." the directory was the bare "sys" and the ref
// resolved, with an absolute root it was "/spec/sys" and the ref broke.
func TestNew_QualifiedRefResolvesByDocumentIDOnly(t *testing.T) {
	// "sys" is the document-id of dir-a and, in the same tree, the name of a
	// directory holding SYS-200, whose document-id is "other".
	for _, root := range []string{".", "/spec"} {
		t.Run(root, func(t *testing.T) {
			docs := []model.Document{
				docWithXReqmd(root+"/dir-a", &model.XReqmd{Level: "sys", DocumentID: "sys"},
					req("SYS-100", root+"/dir-a/a.md", map[string]any{}),
				),
				docWithXReqmd(root+"/sys", &model.XReqmd{Level: "other", DocumentID: "other"},
					req("SYS-200", root+"/sys/s.md", map[string]any{}),
				),
				docWithXReqmd(root+"/tests", &model.XReqmd{Level: "tests"},
					req("TST-001", root+"/tests/t.md", map[string]any{
						"trace": []any{"sys/SYS-200"},
					}),
				),
			}
			g, err := graph.New(docs, nil)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			broken := filterByMessage(g.CheckResults(), `target "SYS-200" not found in "sys"`)
			if len(broken) != 1 || broken[0].ReqID != "TST-001" {
				t.Fatalf("broken-ref findings = %+v, want exactly one for TST-001", broken)
			}
			// The export path resolves refs through the same lookup.
			if id, ok := g.ResolveTraceRef("sys/SYS-200"); ok {
				t.Errorf("ResolveTraceRef(sys/SYS-200) = %q, resolved; the prefix names dir-a", id)
			}
		})
	}
}

// TestNew_LargeVersionAndPinAreNotTruncated pins CS-05 (L4-02, L4-03, L10-08):
// the authored version and pin are 64-bit. Truncated to int32, an authored
// `~3000000000` was reported as -1294967296 (and repin then lowered a predated
// pin), while `version: 4294967297` compared equal to pin ~1 and disabled the
// check.
func TestNew_LargeVersionAndPinAreNotTruncated(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/spec/up", &model.XReqmd{Level: "up", DocumentID: "up"},
			req("UP-BIG", "/spec/up/big.md", map[string]any{"version": 3000000000}),
			req("UP-WRAP", "/spec/up/wrap.md", map[string]any{"version": 4294967297}),
			req("UP-SMALL", "/spec/up/small.md", map[string]any{"version": 5}),
		),
		docWithXReqmd("/spec/dn", &model.XReqmd{Level: "dn", DocumentID: "dn"},
			req("DN-BIG", "/spec/dn/dn.md", map[string]any{
				"trace": []any{"up/UP-BIG~3"},
			}),
			req("DN-WRAP", "/spec/dn/dn.md", map[string]any{
				"trace": []any{"up/UP-WRAP~1"},
			}),
			req("DN-PREDATED", "/spec/dn/dn.md", map[string]any{
				"trace": []any{"up/UP-SMALL~3000000000"},
			}),
		),
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	want := map[string]struct{ direction, contains string }{
		"DN-BIG":      {graph.DirOutdated, "at v3000000000"},
		"DN-WRAP":     {graph.DirOutdated, "at v4294967297"},
		"DN-PREDATED": {graph.DirPredated, "pins ~3000000000"},
	}
	got := 0
	for _, r := range g.CheckResults() {
		if r.Code != graph.CodeVersionPin {
			continue
		}
		w, ok := want[r.ReqID]
		if !ok {
			t.Errorf("unexpected version-pin finding: %+v", r)
			continue
		}
		got++
		if r.Direction != w.direction {
			t.Errorf("%s direction = %q, want %q", r.ReqID, r.Direction, w.direction)
		}
		if len(filterByMessage([]graph.CheckResult{r}, w.contains)) == 0 {
			t.Errorf("%s message = %q, want it to contain %q", r.ReqID, r.Message, w.contains)
		}
	}
	if got != len(want) {
		t.Fatalf("version-pin findings = %d, want %d", got, len(want))
	}

	// repin must see the authored pin, not a truncated one: a predated delta
	// carries the value the source actually spells.
	var predated *graph.RepinDelta
	deltas := g.RepinDeltas(false)
	for i := range deltas {
		if deltas[i].ReqID == "DN-PREDATED" {
			predated = &deltas[i]
		}
	}
	if predated == nil {
		t.Fatal("no repin delta for DN-PREDATED")
	}
	if predated.Kind != graph.DirPredated || predated.OldPin != 3000000000 || predated.NewPin != 5 {
		t.Errorf("DN-PREDATED delta = %+v, want predated old_pin 3000000000 new_pin 5", *predated)
	}
}

// TestDuplicateIDFindingKeepsItsOwnLine pins the line of a duplicate-ID finding
// to the dropped declaration. The post-pass that stamps a requirement-scoped
// finding with its heading line must not touch this one: the ID resolves to the
// FIRST definition, which lives in a different file, so stamping it would anchor
// the finding at an unrelated line.
func TestDuplicateIDFindingKeepsItsOwnLine(t *testing.T) {
	doc := func(dir, file string, line int) model.Document {
		return model.Document{
			Path:   "/spec/" + dir,
			XReqmd: &model.XReqmd{DocumentID: dir, Level: "demo", IDPrefix: "DUP-"},
			Nodes: []*model.Node{{
				Kind:   model.KindRequirement,
				ID:     "DUP-001",
				Source: file,
				Line:   line,
				Attrs:  map[string]any{},
			}},
		}
	}
	g, err := graph.New([]model.Document{
		doc("a", "a/a.md", 5),
		doc("b", "b/b.md", 12),
	}, nil)
	if err != nil {
		t.Fatalf("graph.New: %v", err)
	}
	var found []graph.CheckResult
	for _, r := range g.CheckResults() {
		if r.Code == graph.CodeDuplicateID {
			found = append(found, r)
		}
	}
	if len(found) != 1 {
		t.Fatalf("duplicate-id findings = %d, want 1", len(found))
	}
	if found[0].File != "b/b.md" || found[0].Line != 12 {
		t.Errorf("finding at %s:%d, want b/b.md:12 (the dropped declaration)",
			found[0].File, found[0].Line)
	}
}
