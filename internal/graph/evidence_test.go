package graph

import (
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/dVoo/reqmd/internal/model"
)

// evidenceChain builds the three-level chain SYS-001 ← TEST-001 ← RESULT,
// plus a direct result on SYS-001, with the tests document status supplied
// by the caller (approved is a coverage provider, draft is not).
func evidenceChain(t *testing.T, testStatus string) *Graph {
	t.Helper()
	sys := model.Document{
		Path:   "/docs/sys",
		Nodes:  []*model.Node{evidenceReq("SYS-001", "/docs/sys/sys.md", map[string]any{"verify": "Test"})},
		XReqmd: &model.XReqmd{Level: "system-requirements"},
	}
	tests := model.Document{
		Path: "/docs/tests",
		Nodes: []*model.Node{evidenceReq("TEST-001", "/docs/tests/t.md", map[string]any{
			"verify": "Test",
			"status": testStatus,
			"trace":  []any{"SYS-001"},
		})},
		XReqmd: &model.XReqmd{Level: "test-specs"},
	}
	results := model.Document{
		Path: "<verify-results>",
		Nodes: []*model.Node{
			evidenceReq("RESULT:SYS-001", "sys.ctrf.json", map[string]any{
				model.AttrResultOutcome: "pass",
				model.AttrTrace:         []any{"SYS-001"},
			}),
			evidenceReq("RESULT:TEST-001#BOOT-TIME", "tests.ctrf.json", map[string]any{
				model.AttrResultOutcome: "fail",
				model.AttrTrace:         []any{"TEST-001"},
			}),
		},
		XReqmd: &model.XReqmd{Level: "verify-results"},
	}
	g, err := New([]model.Document{sys, tests, results}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return g
}

// evidenceReq builds a requirement node for the graph.
func evidenceReq(id, source string, attrs map[string]any) *model.Node {
	return &model.Node{Kind: model.KindRequirement, ID: id, Source: source, Attrs: attrs}
}

// TestMeasureEvidence_CachedMatchesUncached compares the cached roll-up with
// the freshly computed one (first call uncached, second served from the
// cache) across a multi-level chain.
func TestMeasureEvidence_CachedMatchesUncached(t *testing.T) {
	for _, status := range []string{model.StatusApproved, model.StatusDraft} {
		t.Run(status, func(t *testing.T) {
			g := evidenceChain(t, status)
			self1, items1, drafts1 := g.measureEvidence("SYS-001")
			self2, items2, drafts2 := g.measureEvidence("SYS-001")
			if !reflect.DeepEqual(self1, self2) || !reflect.DeepEqual(items1, items2) || drafts1 != drafts2 {
				t.Errorf("cached result differs: (%v,%v,%d) vs (%v,%v,%d)",
					self1, items1, drafts1, self2, items2, drafts2)
			}
			if len(self1) != 1 || self1[0].File != "sys.ctrf.json" {
				t.Errorf("self = %+v, want the direct SYS-001 result", self1)
			}
			wantDrafts := 0
			if status == model.StatusDraft {
				wantDrafts = 1
			}
			if drafts1 != wantDrafts {
				t.Errorf("drafts = %d, want %d", drafts1, wantDrafts)
			}
			if status == model.StatusApproved && (len(items1) != 2 || items1[1].Case != "BOOT-TIME") {
				t.Errorf("items = %+v, want direct result plus the downstream case", items1)
			}
			if status == model.StatusDraft && len(items1) != 1 {
				t.Errorf("items = %+v, want the direct result only", items1)
			}
		})
	}
}

// TestMeasureEvidence_Memoized proves the roll-up is served from the cache:
// after the first call a stale answer is returned until the cache is
// invalidated by the production invalidation path (SetFilter).
func TestMeasureEvidence_Memoized(t *testing.T) {
	g := evidenceChain(t, model.StatusApproved)
	_, before, _ := g.measureEvidence("SYS-001")
	if cached, ok := g.evidenceCache["SYS-001"]; !ok || !reflect.DeepEqual(cached.items, before) {
		t.Fatalf("first call did not cache %+v (cache: %+v)", before, cached)
	}

	// Overwrite the cached answer: a recomputed roll-up would not carry the
	// marker, so the next call proves the answer came from the cache.
	marker := []EvidenceItem{{Case: "sentinel", Outcome: "pass"}}
	g.evidenceCache["SYS-001"] = evidenceResult{items: marker}
	if _, items, _ := g.measureEvidence("SYS-001"); !reflect.DeepEqual(items, marker) {
		t.Errorf("second call recomputed instead of using the cache: %+v", items)
	}

	g.SetFilter(nil) // invalidates the evidence cache
	if _, items, _ := g.measureEvidence("SYS-001"); !reflect.DeepEqual(items, before) {
		t.Errorf("items after invalidation = %+v, want the recomputed %+v", items, before)
	}
}

// TestMeasureEvidence_SetFilterInvalidates ensures filter-scoped evidence is
// recomputed after SetFilter instead of reusing the pre-filter answer.
func TestMeasureEvidence_SetFilterInvalidates(t *testing.T) {
	g := evidenceChain(t, model.StatusApproved)
	if _, items, _ := g.measureEvidence("SYS-001"); len(items) != 2 {
		t.Fatalf("unfiltered items = %+v, want 2", items)
	}

	g.SetFilter(map[string]struct{}{"SYS-001": {}})
	_, items, _ := g.measureEvidence("SYS-001")
	if len(items) != 1 || items[0].Outcome != "pass" {
		t.Errorf("filtered items = %+v, want only the direct passing result", items)
	}
	if nv, ok := g.MeasureVerdicts()["SYS-001"]; !ok || nv.Outcome != "pass" {
		t.Errorf("post-filter verdict = %+v (ok=%v), want pass", nv, ok)
	}
}

// TestMeasureVerdicts_NoResultsSkipsRollup pins the early exit every verdict
// query shares: without result nodes no evidence is gathered at all.
func TestMeasureVerdicts_NoResultsSkipsRollup(t *testing.T) {
	g, err := New([]model.Document{{
		Path:   "/docs/sys",
		Nodes:  []*model.Node{evidenceReq("SYS-001", "/docs/sys/sys.md", map[string]any{"verify": "Test"})},
		XReqmd: &model.XReqmd{Level: "system-requirements"},
	}}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if verdicts := g.MeasureVerdicts(); verdicts != nil {
		t.Errorf("verdicts = %+v, want nil without result nodes", verdicts)
	}
	if g.evidenceCache != nil {
		t.Errorf("evidence cache populated without result nodes: %+v", g.evidenceCache)
	}
}

// evidenceResultDoc wraps synthesized result nodes in a synthetic document, as
// internal/verify produces.
func evidenceResultDoc(nodes ...*model.Node) model.Document {
	return model.Document{Path: "<verify-results>", Nodes: nodes, Synthetic: true}
}

func resultNode(id, outcome, source string, traces ...string) *model.Node {
	trace := make([]any, len(traces))
	for i, t := range traces {
		trace[i] = t
	}
	return evidenceReq(id, source, map[string]any{
		model.AttrResultOutcome: outcome,
		model.AttrTrace:         trace,
	})
}

// TestMeasureEvidence_DiamondDraftCountedOnce pins the diamond rule: a draft
// intermediary reachable through two approved paths is still one ignored
// draft, not two.
func TestMeasureEvidence_DiamondDraftCountedOnce(t *testing.T) {
	sys := model.Document{
		Path:   "/docs/sys",
		Nodes:  []*model.Node{evidenceReq("SYS-001", "/docs/sys/sys.md", map[string]any{"verify": "Test"})},
		XReqmd: &model.XReqmd{Level: "system-requirements"},
	}
	tests := model.Document{
		Path: "/docs/tests",
		Nodes: []*model.Node{
			evidenceReq("TEST-A", "/docs/tests/t.md", map[string]any{"verify": "Test", "trace": []any{"SYS-001"}}),
			evidenceReq("TEST-B", "/docs/tests/t.md", map[string]any{"verify": "Test", "trace": []any{"SYS-001"}}),
			// DRAFT is reachable from both TEST-A and TEST-B.
			evidenceReq("DRAFT-C", "/docs/tests/t.md", map[string]any{
				"verify": "Test", "status": model.StatusDraft,
				"trace": []any{"TEST-A", "TEST-B"},
			}),
		},
		XReqmd: &model.XReqmd{Level: "test-specs"},
	}
	g, err := New([]model.Document{sys, tests, evidenceResultDoc(resultNode("RESULT:DRAFT-C", "pass", "c.ctrf.json", "DRAFT-C"))}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, items, drafts := g.measureEvidence("SYS-001"); len(items) != 0 || drafts != 1 {
		t.Errorf("items = %+v, drafts = %d; want 0 items and exactly 1 ignored draft", items, drafts)
	}
}

// TestMeasureEvidence_CycleTerminates proves a trace cycle neither hangs nor
// caches a truncated evidence set.
func TestMeasureEvidence_CycleTerminates(t *testing.T) {
	sys := model.Document{
		Path: "/docs/sys",
		Nodes: []*model.Node{
			evidenceReq("SYS-001", "/docs/sys/sys.md", map[string]any{"verify": "Test", "trace": []any{"SYS-002"}}),
			evidenceReq("SYS-002", "/docs/sys/sys.md", map[string]any{"verify": "Test", "trace": []any{"SYS-001"}}),
		},
		XReqmd: &model.XReqmd{Level: "system-requirements"},
	}
	g, err := New([]model.Document{sys, evidenceResultDoc(resultNode("RESULT:SYS-002", "fail", "b.ctrf.json", "SYS-002"))}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, items, _ := g.measureEvidence("SYS-001")
	if len(items) != 1 || items[0].Outcome != "fail" {
		t.Errorf("items = %+v, want the single fail result reached through the cycle", items)
	}
	if _, ok := g.evidenceCache["SYS-001"]; ok {
		t.Error("a truncated (cyclic) evidence set must not be cached")
	}
}

// longChain builds a chain R-0 ← R-1 ← ... ← R-(n-1) of n requirements where
// only the topmost one has a result, so every node's evidence closure reaches
// it through the whole remainder of the chain: a memoized walk is O(n), a
// per-requirement walk is O(n²).
func longChain(n int) (*Graph, error) {
	nodes := make([]*model.Node, 0, n)
	for i := range n {
		id := "R-" + strconv.Itoa(i)
		attrs := map[string]any{"verify": "Test"}
		if i > 0 {
			attrs["trace"] = []any{"R-" + strconv.Itoa(i-1)}
		}
		nodes = append(nodes, evidenceReq(id, "/docs/chain/c.md", attrs))
	}
	docsSlice := []model.Document{
		{
			Path:   "/docs/chain",
			Nodes:  nodes,
			XReqmd: &model.XReqmd{Level: "system-requirements", IgnoreStatus: true},
		},
		evidenceResultDoc(resultNode("RESULT:R-TOP", "pass", "chain.ctrf.json", "R-"+strconv.Itoa(n-1))),
	}
	return New(docsSlice, nil)
}

// TestMeasureEvidence_LongChainLinear guards the quadratic regression on a
// realistic deep --results chain: every node's roll-up must complete without
// re-walking the whole closure per node.
func TestMeasureEvidence_LongChainLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("long chain")
	}
	const n = 5000
	if n > 5000 {
		t.Fatalf("unexpected")
	}
	g, err := longChain(n)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	start := time.Now()
	for i := range n {
		if _, items, _ := g.measureEvidence("R-" + strconv.Itoa(i)); len(items) != 1 {
			t.Fatalf("R-%d: items = %+v, want the single chain result", i, items)
		}
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("rolling up a %d-node chain took %v; the closure walk is not memoized", n, elapsed)
	}
}

// BenchmarkMeasureEvidence_LongChain reports the per-node cost of the roll-up
// on a deep chain.
func BenchmarkMeasureEvidence_LongChain(b *testing.B) {
	const n = 5000
	g, err := longChain(n)
	if err != nil {
		b.Fatalf("New: %v", err)
	}
	b.ResetTimer()
	for range b.N {
		g.SetFilter(nil) // invalidate the cache to measure a cold pass
		for i := range n {
			_, _, _ = g.measureEvidence("R-" + strconv.Itoa(i))
		}
	}
}

// TestMeasureVerdicts_ScopedToFilter pins the verdict table to the graph's
// --filter view. A measure outside the view has no requirements row in the
// export, so its verdict must not become an orphan results row.
func TestMeasureVerdicts_ScopedToFilter(t *testing.T) {
	sys := model.Document{
		Path: "/docs/sys",
		Nodes: []*model.Node{
			evidenceReq("SYS-001", "/docs/sys/sys.md", map[string]any{"verify": "Test"}),
			evidenceReq("SYS-002", "/docs/sys/sys.md", map[string]any{"verify": "Test"}),
		},
		XReqmd: &model.XReqmd{Level: "system-requirements"},
	}
	results := model.Document{
		Path: "<verify-results>",
		Nodes: []*model.Node{
			evidenceReq("RESULT:SYS-001", "run.ctrf.json", map[string]any{
				model.AttrResultOutcome: "pass",
				model.AttrTrace:         []any{"SYS-001"},
			}),
			evidenceReq("RESULT:SYS-002", "run.ctrf.json", map[string]any{
				model.AttrResultOutcome: "fail",
				model.AttrTrace:         []any{"SYS-002"},
			}),
		},
		XReqmd: &model.XReqmd{Level: "verify-results"},
	}
	g, err := New([]model.Document{sys, results}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if v := g.MeasureVerdicts(); len(v) != 2 {
		t.Fatalf("unfiltered verdicts = %v, want both measures", v)
	}

	g.SetFilter(map[string]struct{}{"SYS-001": {}})
	v := g.MeasureVerdicts()
	if _, ok := v["SYS-002"]; ok {
		t.Errorf("verdict for a filtered-out measure leaked: %+v", v)
	}
	if nv, ok := v["SYS-001"]; !ok || nv.Outcome != "pass" {
		t.Errorf("in-view verdict = %+v (ok=%v), want pass", nv, ok)
	}
}
