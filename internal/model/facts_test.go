package model

import (
	"reflect"
	"testing"
)

// factNode is a requirement carrying every attribute the fact projection reads.
func factNode() *Node {
	return &Node{
		Kind:         KindRequirement,
		ID:           "SW-001",
		Title:        "Client",
		ParentID:     "SW-000",
		Level:        2,
		Source:       "sw/sw.md",
		Body:         "prose the facts must not carry",
		Suppressions: []string{"untraced"},
		Attrs: map[string]any{
			AttrStatus:            "draft",
			AttrDisposition:       "deferred",
			AttrDispositionReason: "waiting for HW",
			AttrVerify:            "test",
			AttrResultOutcome:     "fail",
			AttrVersion:           7,
			AttrRequiresTraceFrom: []any{"system", "stakeholder"},
			AttrTrace:             []any{"sys/SYS-001~3", "SYS-002", 42},
			"variant":             []any{"Base"},
		},
	}
}

// TestFactFromNode_ProjectsChecksFields pins the projection the graph reads: a
// fact carries the attribute values the checks need, with the version pin split
// off the trace ref and no attribute map left behind.
func TestFactFromNode_ProjectsChecksFields(t *testing.T) {
	xr := &XReqmd{IDPrefix: "SW-", External: true, MandatoryDisposition: true}
	got := FactFromNode(factNode(), xr, FactOptions{KeepTitles: true, KeepSourceRefs: true, DisjointAttrs: []string{"variant", "asil"}})

	if got.ID != "SW-001" || got.Title != "Client" || got.ParentID != "SW-000" || got.File != "sw/sw.md" {
		t.Errorf("identity fields = %+v", got)
	}
	if got.Level != 2 || got.Kind != KindRequirement {
		t.Errorf("level/kind = %d/%v", got.Level, got.Kind)
	}
	if got.Status != "draft" || got.Disposition != "deferred" || got.DispositionReason != "waiting for HW" {
		t.Errorf("lifecycle fields = %+v", got)
	}
	if !got.HasDispositionReason {
		t.Error("HasDispositionReason must be true when a reason is authored")
	}
	if got.Verify != "test" || got.Outcome != "fail" || got.Version != 7 {
		t.Errorf("verification fields = %+v", got)
	}
	if !got.HasRequiresTraceFrom || !reflect.DeepEqual(got.RequiresTraceFrom, []string{"system", "stakeholder"}) {
		t.Errorf("requires-trace-from = %v (set=%v)", got.RequiresTraceFrom, got.HasRequiresTraceFrom)
	}
	if !reflect.DeepEqual(got.Suppressions, []string{"untraced"}) {
		t.Errorf("suppressions = %v", got.Suppressions)
	}
	if !got.IsChild || got.IsResult || !got.External || !got.MandatoryDisposition {
		t.Errorf("flags = %+v", got)
	}
	if !reflect.DeepEqual(got.Disjoint, map[string][]string{"variant": {"Base"}}) {
		t.Errorf("disjoint = %v, want only the present attribute", got.Disjoint)
	}
	want := []TraceRefFact{
		{Ref: "sys/SYS-001", SourceRef: "sys/SYS-001~3", Pin: 3, Pinned: true},
		{Ref: "SYS-002", SourceRef: "SYS-002"},
	}
	if !reflect.DeepEqual(got.TraceRefs, want) {
		t.Errorf("trace refs = %+v, want %+v (non-string items dropped)", got.TraceRefs, want)
	}
}

// TestFactFromNode_RequiresTraceFromPresence pins the three-way
// requires-trace-from state the coverage check distinguishes: absent (inherit
// the document default), explicitly empty (the opt-out) and declared.
func TestFactFromNode_RequiresTraceFromPresence(t *testing.T) {
	cases := []struct {
		name string
		val  any
		set  bool
	}{
		{name: "absent", val: nil, set: false},
		{name: "explicitly empty", val: []any{}, set: true},
		{name: "declared", val: []any{"system"}, set: true},
		// A scalar is not a list, so it declares nothing and the document
		// default still applies — the graph reads the attribute the same way.
		{name: "scalar", val: "system", set: false},
	}
	for _, tc := range cases {
		node := factNode()
		delete(node.Attrs, AttrRequiresTraceFrom)
		if tc.val != nil {
			node.Attrs[AttrRequiresTraceFrom] = tc.val
		}
		got := FactFromNode(node, nil, FactOptions{})
		if got.HasRequiresTraceFrom != tc.set {
			t.Errorf("%s: HasRequiresTraceFrom = %v, want %v", tc.name, got.HasRequiresTraceFrom, tc.set)
		}
		if !tc.set && got.RequiresTraceFrom != nil {
			t.Errorf("%s: RequiresTraceFrom = %v, want nil", tc.name, got.RequiresTraceFrom)
		}
		if tc.name == "explicitly empty" && got.RequiresTraceFrom == nil {
			t.Error("explicitly empty must stay a non-nil empty slice: it is the opt-out")
		}
	}
}

// TestFactFromNode_OptOutProjection pins what a facts-only caller keeps: no
// titles, no source refs, no disjoint values unless asked for.
func TestFactFromNode_OptOutProjection(t *testing.T) {
	got := FactFromNode(factNode(), nil, FactOptions{})
	if got.Title != "" {
		t.Errorf("title = %q, want it dropped", got.Title)
	}
	if got.TraceRefs[0].SourceRef != "" {
		t.Errorf("source ref = %q, want it dropped", got.TraceRefs[0].SourceRef)
	}
	if got.Disjoint != nil {
		t.Errorf("disjoint = %v, want nil without configured attributes", got.Disjoint)
	}
	if got.External || got.MandatoryDisposition {
		t.Error("document declarations need an x-reqmd block")
	}
}

// TestDocFactsFromDocument_FlattensRequirements pins the projection of a
// synthesized document (the verification-results pseudo-document) onto facts:
// one file, its requirements in document order.
func TestDocFactsFromDocument_FlattensRequirements(t *testing.T) {
	doc := Document{
		Path:       "<verify-results>",
		Synthetic:  true,
		XReqmd:     &XReqmd{Level: "results"},
		Title:      "Results",
		Properties: []string{AttrResultOutcome},
		Nodes: []*Node{
			// A section holding a requirement proves the walk is depth-first.
			{Kind: KindSection, Title: "Group", Children: []*Node{
				{Kind: KindRequirement, ID: "TC:BOOT", Source: "run.ctrf.json", Attrs: map[string]any{AttrTrace: []any{"SW-001"}}},
			}},
			{Kind: KindRequirement, ID: "RESULT:SW-001", Source: "run.ctrf.json", Attrs: map[string]any{AttrResultOutcome: "pass"}},
		},
	}
	got := DocFactsFromDocument(doc, FactOptions{})
	if got.Path != "<verify-results>" || !got.Synthetic || got.XReqmd != doc.XReqmd {
		t.Fatalf("document fields = %+v", got)
	}
	if len(got.Files) != 1 || len(got.Files[0].Reqs) != 2 {
		t.Fatalf("files/requirements = %+v, want one file with two requirements", got.Files)
	}
	reqs := got.Files[0].Reqs
	if reqs[0].ID != "TC:BOOT" || reqs[1].ID != "RESULT:SW-001" {
		t.Fatalf("requirement order = %s, %s", reqs[0].ID, reqs[1].ID)
	}
	if !reqs[1].IsResult || reqs[0].IsResult {
		t.Error("IsResult must follow the RESULT: prefix")
	}
	if got.Files[0].Reqs[1].Outcome != "pass" {
		t.Errorf("outcome = %q, want pass", got.Files[0].Reqs[1].Outcome)
	}
}
