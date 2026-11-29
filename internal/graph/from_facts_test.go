package graph

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
)

// writeFactCorpus lays out a tree that produces every graph-build finding a
// streamed Pass 1 could lose: a duplicate requirement ID, a broken qualified
// ref, a broken bare ref, a missing parent, a cycle, a version pin, a document
// default coverage expectation, a duplicate document-id, a dangling upstream
// source and a disjoint-attribute conflict.
func writeFactCorpus(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	block := func(id, title, attrs string) string {
		return "## " + id + ": " + title + "\n\n```reqmd\n" + attrs + "```\n\n"
	}
	schema := func(id, prefix, level, extra string) string {
		return `$schema: "https://json-schema.org/draft/2020-12/schema"
$id: ` + id + `
title: ` + id + ` requirements
type: object
properties:
  variant:
    type: array
    items:
      type: string
x-reqmd:
  document-id: ` + id + `
  id-prefix: ` + prefix + `
  level: ` + level + `
` + extra
	}

	write("sys/schema.yaml", schema("sys", "SYS-", "system", ""))
	write("sys/sys.md", "# System\n\n"+
		block("SYS-001", "Platform", "status: approved\nvariant: [Premium]\nversion: 4\nverify: test\n")+
		block("SYS-002", "Pinned downstream", "status: approved\nvariant: [Base]\ntrace: [sw/SW-002~1]\nverify: test\n")+
		block("SYS-003", "Broken bare ref", "status: approved\nvariant: [Base]\ntrace: [NOPE-1]\n"))

	write("mid/schema.yaml", schema("mid", "MID-", "mid", `  requires-trace-from: [system]
  disjoint-check: variant
  upstream:
    sources:
      - ../sys/
`))
	write("mid/mid.md", "# Mid\n\n"+
		block("MID-001", "Cycle A", "status: approved\nvariant: [Premium]\ntrace: [MID-002]\n")+
		block("MID-002", "Cycle B", "status: approved\nvariant: [Base]\ntrace: [MID-001]\n")+
		block("MID-003", "Broken qualified ref", "status: draft\nvariant: [Base]\ndisposition: deferred\ntrace: [sys/SYS-404]\n")+
		// A nested child requirement: ParentID must survive the projection.
		"### MID-004: Child\n\n```reqmd\nstatus: approved\nvariant: [Base]\n```\n\n")

	write("sw/schema.yaml", schema("sw", "SW-", "software", `  upstream:
    sources:
      - ../mid/
      - ../nowhere/
`))
	write("sw/a.md", "# Software A\n\n"+
		block("SW-001", "Client", "status: approved\nvariant: [Base]\nversion: 3\ntrace: [mid/MID-001~1]\n"))
	// b.md re-declares SW-001: the duplicate must replay its edges and finding.
	write("sw/b.md", "# Software B\n\n"+
		block("SW-002", "Server", "status: approved\nvariant: [Base]\nversion: 3\ntrace: [mid/MID-002]\n")+
		block("SW-001", "Client again", "status: approved\nvariant: [Base]\ntrace: [MID-003]\n")+
		block("XX-009", "Wrong prefix", "status: approved\nvariant: [Base]\n"))

	// A second document claiming the same document-id, so the duplicate
	// document-id finding has to survive the facts path too.
	write("dup/schema.yaml", schema("sys", "DUP-", "dup", ""))
	write("dup/dup.md", "# Dup\n\n"+block("DUP-001", "Dup", "status: approved\n"))
	return root
}

// TestNewFromFacts_MatchesNew pins the contract the streamed Pass 1 depends on:
// a graph built from facts is the graph built from the parsed documents. It
// compares node slots, the findings and the repin deltas (which cover the
// source-form refs, pins and resolved edges).
func TestNewFromFacts_MatchesNew(t *testing.T) {
	root := writeFactCorpus(t)
	disjoint := []string{"variant"}

	// The model side parses body-less like `check` does, so prose is not part
	// of the comparison: facts never carry it.
	docs, err := parser.Discover(root, parser.ParseOptions{DropBodies: true})
	if err != nil {
		t.Fatalf("DiscoverWithoutBodies: %v", err)
	}
	want, err := New(docs, disjoint)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	facts, err := parser.StreamFacts(root, parser.FactsOptions{
		Fact: model.FactOptions{DisjointAttrs: disjoint, KeepSourceRefs: true},
	})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}
	got, err := NewFromFacts(facts.Docs, facts.DisjointAttrs)
	if err != nil {
		t.Fatalf("NewFromFacts: %v", err)
	}

	compareGraphs(t, want, got)

	// The same must hold with a filter active: it changes the check view, never
	// the graph.
	inView := map[string]struct{}{"SYS-001": {}, "MID-001": {}, "MID-003": {}, "SW-002": {}}
	want.SetFilter(inView)
	got.SetFilter(inView)
	compareGraphs(t, want, got)
}

// compareGraphs compares two graphs slot for slot and finding for finding.
func compareGraphs(t *testing.T, want, got *Graph) {
	t.Helper()
	// The cases that exercise the whole finding set, not just the nodes.
	if w, g := want.CheckResults(), got.CheckResults(); !reflect.DeepEqual(w, g) {
		t.Errorf("findings differ:\nwant %+v\ngot  %+v", w, g)
	}
	if w, g := want.RepinDeltas(true), got.RepinDeltas(true); !reflect.DeepEqual(w, g) {
		t.Errorf("repin deltas differ:\nwant %+v\ngot  %+v", w, g)
	}
	if !reflect.DeepEqual(want.docMeta, got.docMeta) {
		t.Errorf("document metadata differs:\nwant %+v\ngot  %+v", want.docMeta, got.docMeta)
	}

	if len(want.nodes) != len(got.nodes) {
		t.Fatalf("node count = %d, want %d", len(got.nodes), len(want.nodes))
	}
	for i := range want.nodes {
		if !reflect.DeepEqual(want.nodes[i], got.nodes[i]) {
			t.Errorf("node %d differs:\nwant %+v\ngot  %+v", i, want.nodes[i], got.nodes[i])
		}
	}
}

// TestNewFromFacts_DuplicateIsDropped pins the build rule for a repeated ID:
// the first definition keeps the slot and its edges, the declaration is
// reported exactly once and contributes nothing else — no second node, no
// edges, no findings of its own.
func TestNewFromFacts_DuplicateIsDropped(t *testing.T) {
	root := writeFactCorpus(t)
	facts, err := parser.StreamFacts(root, parser.FactsOptions{})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}
	g, err := NewFromFacts(facts.Docs, nil)
	if err != nil {
		t.Fatalf("NewFromFacts: %v", err)
	}
	if len(g.duplicateIDs) != 1 || g.duplicateIDs[0].ReqID != "SW-001" {
		t.Fatalf("duplicate findings = %+v, want one for SW-001", g.duplicateIDs)
	}
	slot, ok := g.lookup("SW-001")
	if !ok {
		t.Fatal("SW-001 is not indexed")
	}
	if filepath.Base(g.fileOf(slot)) != "a.md" {
		t.Errorf("SW-001 resolves to %s, want the first definition in a.md", g.fileOf(slot))
	}
	// The duplicate in b.md traces to MID-003; only the winner's own edge
	// survives.
	if out := strings.Join(g.outIDs(slot), ","); out != "MID-001" {
		t.Errorf("SW-001 outbound = %q, want only the first declaration's edge", out)
	}
	// One node answers to the ID, and exactly one ERROR reports the repeat.
	var named int
	for idx := range g.NodeCount32() {
		if g.IDString(idx) == "SW-001" {
			named++
		}
	}
	if named != 1 {
		t.Errorf("%d nodes named SW-001, want 1", named)
	}
	var dupes int
	for _, res := range g.CheckResults() {
		if res.Code != CodeDuplicateID {
			continue
		}
		dupes++
		if res.Level != LevelError || res.ReqID != "SW-001" {
			t.Errorf("duplicate-id finding = %+v, want one ERROR for SW-001", res)
		}
	}
	if dupes != 1 {
		t.Errorf("%d duplicate-id findings, want 1", dupes)
	}
}

// TestNewFromFacts_CoverageIsFilterScoped pins that the filter narrows the
// per-requirement checks on a facts graph: MID-001 inherits the document's
// requires-trace-from default and is only reported as uncovered while it is in
// view.
func TestNewFromFacts_CoverageIsFilterScoped(t *testing.T) {
	root := writeFactCorpus(t)
	facts, err := parser.StreamFacts(root, parser.FactsOptions{})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}
	g, err := NewFromFacts(facts.Docs, nil)
	if err != nil {
		t.Fatalf("NewFromFacts: %v", err)
	}
	uncovered := func() bool {
		for _, res := range g.CheckResults() {
			if res.Code == CodeMissingCoverage && res.ReqID == "MID-001" {
				return true
			}
		}
		return false
	}
	if !uncovered() {
		t.Fatal("MID-001 should miss coverage from the system layer without a filter")
	}
	g.SetFilter(map[string]struct{}{"SYS-002": {}})
	if uncovered() {
		t.Error("MID-001 must not be checked while it is outside the filter view")
	}
}

// TestNewFromFacts_ResultDocumentJoinsGraph pins the --results path: facts
// projected from the synthesized results document carry the outcome and the
// RESULT: prefix, so the outcome-gated checks and the filter bypass behave as
// they do on a model build.
func TestNewFromFacts_ResultDocumentJoinsGraph(t *testing.T) {
	root := writeFactCorpus(t)
	facts, err := parser.StreamFacts(root, parser.FactsOptions{})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}
	synth := model.DocFactsFromDocument(model.Document{
		Path:      "<verify-results>",
		Synthetic: true,
		XReqmd:    &model.XReqmd{Level: "results"},
		Nodes: []*model.Node{{
			Kind:   model.KindRequirement,
			ID:     "RESULT:SYS-001",
			Source: "run.ctrf.json",
			Attrs: map[string]any{
				model.AttrResultOutcome: "fail",
				model.AttrTrace:         []any{"SYS-001"},
				model.AttrStatus:        model.StatusApproved,
			},
		}},
	}, model.FactOptions{})
	g, err := NewFromFacts(append(facts.Docs, synth), nil)
	if err != nil {
		t.Fatalf("NewFromFacts: %v", err)
	}
	if !g.hasResultNodes() {
		t.Fatal("result node did not register as a result")
	}
	var failing bool
	for _, res := range g.CheckResults() {
		if res.Code == CodeFailingVerdict && res.ReqID == "SYS-001" {
			failing = true
		}
	}
	if !failing {
		t.Error("no failing-verdict finding for the measure with a failing result")
	}
}

// TestCSR_EdgeOrder pins the adjacency assembly: a node's outbound edges are its
// trace refs in declaration order followed by the parent edge, an unresolved ref
// contributes a finding but no edge, and the reverse direction is in document
// (slot) order. Every finding and every repin delta depends on that order.
func TestCSR_EdgeOrder(t *testing.T) {
	docs := []model.DocFacts{{
		Path:   "/spec/csr",
		XReqmd: &model.XReqmd{DocumentID: "csr", IDPrefix: "C-"},
		Files: []model.FileFacts{{Reqs: []model.ReqFact{
			{ID: "C-001", File: "/spec/csr/a.md"},
			{ID: "C-002", File: "/spec/csr/a.md", ParentID: "C-001", IsChild: true,
				TraceRefs: []model.TraceRefFact{
					{Ref: "C-001", Pin: 2, Pinned: true},
					{Ref: "C-009"},
					{Ref: "csr/C-001", SourceRef: "csr/C-001"},
				}},
		}}},
	}, {
		Path:   "/spec/csr2",
		XReqmd: &model.XReqmd{DocumentID: "csr2", IDPrefix: "D-"},
		Files: []model.FileFacts{{Reqs: []model.ReqFact{
			{ID: "D-001", File: "/spec/csr2/b.md", TraceRefs: []model.TraceRefFact{{Ref: "C-001"}}},
		}}},
	}}
	g, err := NewFromFacts(docs, nil)
	if err != nil {
		t.Fatalf("NewFromFacts: %v", err)
	}

	slot, ok := g.lookup("C-002")
	if !ok {
		t.Fatal("C-002 is not indexed")
	}
	targets, meta := g.edges.outs(slot)
	if len(targets) != 3 {
		t.Fatalf("C-002 outbound = %v, want the two resolved refs and the parent edge", g.outIDs(slot))
	}
	for _, dst := range targets {
		if got := g.ids.str(dst); got != "C-001" {
			t.Errorf("outbound target = %q, want C-001", got)
		}
	}
	if !meta[0].isTrace() || !meta[1].isTrace() {
		t.Error("the first two edges must be trace edges")
	}
	if meta[2].isTrace() {
		t.Error("the parent edge must be the last one and flagged as a parent edge")
	}
	if refs := g.sourceRefs(slot); len(refs) != 3 {
		t.Errorf("source refs = %v, want every authored ref including the unresolved one", refs)
	}

	// The reverse direction is in document order: C-002 (slot 1) three times,
	// then D-001 (slot 2).
	root, _ := g.lookup("C-001")
	if got := strings.Join(g.inIDs(root), ","); got != "C-002,C-002,C-002,D-001" {
		t.Errorf("C-001 inbound = %q, want document order", got)
	}
}
