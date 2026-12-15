package exporter

import (
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

// The boundary computation lives in internal/model; these cases pin its
// topology rules where the HTML export reads them.

func TestComputeBoundaries_MixedTopology(t *testing.T) {
	// Doc A: root (no upstream tokens) — referenced by B → not leaf.
	// Doc B: has upstream pointing at A → not root. Referenced by C → not leaf.
	// Doc C: has upstream pointing at B → not root. Not referenced → leaf.
	// Doc X: external → forced root. Not referenced → leaf.
	// Doc D: has upstream pointing at B (not root) AND referenced by E (not leaf).
	// Doc E: has upstream pointing at D (not root) AND not referenced → leaf.
	docs := []model.Document{
		{Path: "/spec/A", XReqmd: &model.XReqmd{DocumentID: "a", Type: "a-type"}},
		{Path: "/spec/B", XReqmd: &model.XReqmd{DocumentID: "b", Type: "b-type", Upstream: []string{"a"}}},
		{Path: "/spec/C", XReqmd: &model.XReqmd{DocumentID: "c", Type: "c-type", Upstream: []string{"b"}}},
		{Path: "/spec/X", XReqmd: &model.XReqmd{DocumentID: "x", Type: "x-type", External: true}},
		{Path: "/spec/D", XReqmd: &model.XReqmd{DocumentID: "d", Type: "d-type", Upstream: []string{"b"}}},
		{Path: "/spec/E", XReqmd: &model.XReqmd{DocumentID: "e", Type: "e-type", Upstream: []string{"d"}}},
	}

	got := model.ComputeDocBoundaries(docs)
	want := map[string]model.DocBoundary{
		"/spec/A": {IsRoot: true, IsLeaf: false},  // root, but referenced by B
		"/spec/B": {IsRoot: false, IsLeaf: false}, // middle: has up + referenced by C,D
		"/spec/C": {IsRoot: false, IsLeaf: true},  // leaf end
		"/spec/X": {IsRoot: true, IsLeaf: true},   // external + unreferenced
		"/spec/D": {IsRoot: false, IsLeaf: false}, // middle: has up + referenced by E
		"/spec/E": {IsRoot: false, IsLeaf: true},  // leaf end
	}
	if len(got) != len(want) {
		t.Fatalf("got %d docs, want %d", len(got), len(want))
	}
	for path, w := range want {
		g, ok := got[path]
		if !ok {
			t.Errorf("missing entry for %q", path)
			continue
		}
		if g != w {
			t.Errorf("%q: got %+v, want %+v", path, g, w)
		}
	}
	// Extra-keys guard: reject unexpected entries.
	for path := range got {
		if _, ok := want[path]; !ok {
			t.Errorf("unexpected extra entry for %q", path)
		}
	}
}

func TestComputeBoundaries_ExternalOverridesSources(t *testing.T) {
	// External doc with upstream tokens should still be root.
	docs := []model.Document{
		{Path: "/spec/ext", XReqmd: &model.XReqmd{
			DocumentID: "ext", Type: "ext-type", External: true,
			Upstream: []string{"something"},
		}},
	}
	got := model.ComputeDocBoundaries(docs)
	if got["/spec/ext"].IsRoot != true {
		t.Errorf("external doc with upstream tokens should be root, got %+v", got["/spec/ext"])
	}
}

func TestComputeBoundaries_NilXReqmd(t *testing.T) {
	// Doc with no x-reqmd at all: should be root, and leaf if unreferenced.
	docs := []model.Document{
		{Path: "/spec/nil"},
	}
	got := model.ComputeDocBoundaries(docs)
	want := model.DocBoundary{IsRoot: true, IsLeaf: true}
	if got["/spec/nil"] != want {
		t.Errorf("nil-xreqmd standalone: got %+v, want %+v", got["/spec/nil"], want)
	}
}

func TestComputeBoundaries_EmptySources(t *testing.T) {
	// Doc with x-reqmd but no upstream tokens: should still be root.
	docs := []model.Document{
		{Path: "/spec/empty", XReqmd: &model.XReqmd{Upstream: []string{}}},
	}
	got := model.ComputeDocBoundaries(docs)
	if got["/spec/empty"].IsRoot != true {
		t.Errorf("empty-upstream doc should be root, got %+v", got["/spec/empty"])
	}
}

func TestComputeBoundaries_TypeTokenMarksAllDeclaringDocs(t *testing.T) {
	docs := []model.Document{
		{Path: "/spec/a", XReqmd: &model.XReqmd{DocumentID: "a", Type: "shared-type"}},
		{Path: "/spec/b", XReqmd: &model.XReqmd{DocumentID: "b", Type: "shared-type"}},
		{Path: "/spec/c", XReqmd: &model.XReqmd{DocumentID: "c", Type: "c-type", Upstream: []string{"shared-type"}}},
	}
	got := model.ComputeDocBoundaries(docs)
	if got["/spec/a"].IsLeaf || got["/spec/b"].IsLeaf {
		t.Errorf("type-token targets should not be leaves: a=%+v b=%+v", got["/spec/a"], got["/spec/b"])
	}
}
