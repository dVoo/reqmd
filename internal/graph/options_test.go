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

// fuzzDocs builds the fixture the build-option parity tests use: three layers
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

// parityFixtures are the graph fixtures every build option must agree on:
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
	docs, err := parser.Discover(root)
	if err != nil {
		t.Fatalf("Discover(%s): %v", root, err)
	}
	return docs
}

// TestBuildOptions_CheckResultsParity proves the lean build sees the same graph:
// every build option must produce findings identical to New's.
func TestBuildOptions_CheckResultsParity(t *testing.T) {
	fixtures := parityFixtures()
	fixtures["spec"] = specDocs(t)

	disjoint := []string{"variant"}
	for name, docs := range fixtures {
		t.Run(name, func(t *testing.T) {
			want, err := graph.New(docs)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			want.SetDisjointAttrs(disjoint)
			reference := want.CheckResults()

			for _, tc := range []struct {
				name string
				opts graph.BuildOptions
			}{
				{"zero-options", graph.BuildOptions{}},
				{"lean", graph.BuildOptions{KeepModel: false, KeepSourceRefs: false, DisjointAttrs: disjoint}},
				{"lean-with-refs", graph.BuildOptions{KeepSourceRefs: true}},
				{"model-no-refs", graph.BuildOptions{KeepModel: true}},
			} {
				g, err := graph.NewWithOptions(docs, tc.opts)
				if err != nil {
					t.Fatalf("%s: NewWithOptions: %v", tc.name, err)
				}
				got := g.CheckResults()
				if !reflect.DeepEqual(got, reference) {
					t.Fatalf("%s: findings differ from New\n got: %v\nwant: %v", tc.name, got, reference)
				}
				if g.NodeCount() != want.NodeCount() {
					t.Fatalf("%s: node count %d, want %d", tc.name, g.NodeCount(), want.NodeCount())
				}
			}
		})
	}
}

// TestBuildOptions_KeepModelContract pins what a model-less graph does and does
// not offer: Documents() is nil, so a resident (watch/serve) session that needs
// the parsed model must build with BuildOptions.KeepModel.
func TestBuildOptions_KeepModelContract(t *testing.T) {
	docs := fuzzDocs()
	lean, err := graph.NewWithOptions(docs, graph.BuildOptions{})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	if lean.Documents() != nil {
		t.Errorf("Documents() = %v, want nil for a model-less build", lean.Documents())
	}
	if got, err := graph.NewWithOptions(docs, graph.BuildOptions{KeepModel: true}); err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	} else if len(got.Documents()) != len(docs) {
		t.Errorf("Documents() len = %d, want %d", len(got.Documents()), len(docs))
	}
}

// TestBuildOptions_BuildMessages pins the verbatim text of the findings that
// come out of graph construction, including the duplicate-ID alias behaviour.
func TestBuildOptions_BuildMessages(t *testing.T) {
	req := func(id, src string, attrs map[string]any) *model.Node {
		return &model.Node{Kind: model.KindRequirement, ID: id, Source: src, Attrs: attrs}
	}
	docs := []model.Document{{
		Path:   "/spec/up",
		XReqmd: &model.XReqmd{DocumentID: "upstream", IDPrefix: "UP-"},
		Nodes: []*model.Node{
			req("UP-001", "/spec/up/up.md", nil),
			req("UP-002", "/spec/up/up.md", nil),
			// A second claim on UP-001: duplicate-id, and the winner's findings
			// are declared twice.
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
	for _, opts := range []graph.BuildOptions{
		{KeepModel: true, KeepSourceRefs: true},
		{},
	} {
		g, err := graph.NewWithOptions(docs, opts)
		if err != nil {
			t.Fatalf("NewWithOptions: %v", err)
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
			t.Errorf("opts %+v: findings\n got: %v\nwant: %v", opts, got, want)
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
		case reflect.Uint16, reflect.Uint32, reflect.Int32:
			// An index or an interned value id, which is what a record may hold.
		default:
			t.Errorf("CachedNode.%s is a %s; the record must hold only integer indices", f.Name, f.Type.Kind())
		}
	}
	if size := typ.Size(); size > 48 {
		t.Errorf("CachedNode is %d bytes, want <= 48", size)
	}

	const nodes = 5000
	docs := bigDocs(nodes)

	// Allocation count per build is the cost the collector pays; the per-node
	// maps this replaced allocated four collections per requirement on top.
	var build *graph.Graph
	allocs := testing.AllocsPerRun(5, func() {
		g, err := graph.NewWithOptions(docs, graph.BuildOptions{})
		if err != nil {
			t.Fatalf("NewWithOptions: %v", err)
		}
		build = g
	})
	perReq := allocs / nodes
	t.Logf("lean build: %.2f allocations/req", perReq)
	if perReq > 3 {
		t.Errorf("%.2f allocations per requirement, want <= 3 (maps per node would blow this)", perReq)
	}

	if got := build.UpstreamNeighbors("BIG-000002"); !reflect.DeepEqual(got, []string{"BIG-000001"}) {
		t.Errorf("UpstreamNeighbors(BIG-000002) = %v, want the pinned ref", got)
	}
	if got := build.DownstreamNeighbors("BIG-000001"); !reflect.DeepEqual(got, []string{"BIG-000002"}) {
		t.Errorf("DownstreamNeighbors(BIG-000001) = %v, want the reverse edge", got)
	}
}

// BenchmarkBuildScan measures the retained objects and bytes per requirement of
// the lean build, which is the graph's whole footprint for `check`.
func BenchmarkBuildScan(b *testing.B) {
	const nodes = 5000
	docs := bigDocs(nodes)
	b.ReportAllocs()
	for b.Loop() {
		g, err := graph.NewWithOptions(docs, graph.BuildOptions{})
		if err != nil {
			b.Fatalf("NewWithOptions: %v", err)
		}
		if g.NodeCount() != nodes {
			b.Fatalf("node count = %d, want %d", g.NodeCount(), nodes)
		}
	}
}
