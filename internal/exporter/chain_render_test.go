package exporter

import (
	"reflect"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// TestRenderChainCardHybridStates pins the rendered hybrid card states: a real
// trace count badge, a violation accent, and a planned card's dashed class with
// its 0/planned hint.
func TestRenderChainCardHybridStates(t *testing.T) {
	doc := model.Document{
		Path:        "/test/doc",
		SchemaTitle: "Test Doc",
		XReqmd:      &model.XReqmd{DocumentID: "test", Type: "test-type"},
		Nodes:       []*model.Node{{Kind: model.KindRequirement, ID: "REQ-001", Title: "R", Attrs: map[string]any{}}},
	}
	chain := DocChainGraph{
		Upstream: []ChainTier{{Level: -1, Label: "Upstream", Cards: []ChainCard{
			{Title: "Real", DirName: "real", Path: "real.html", TraceCount: 3},
			{Title: "Bad", DirName: "bad", Path: "bad.html", TraceCount: 2, Violating: true},
			{Title: "Planned", DirName: "planned", Path: "planned.html", Planned: true},
		}}},
		Current: ChainCard{Title: "Test Doc", DirName: "test", IsCurrent: true},
	}
	var buf strings.Builder
	if err := RenderDocPage(&buf, DocPageSpec{Doc: doc, Chain: chain}); err != nil {
		t.Fatalf("RenderDocPage: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		`class="chain-card"`,
		`data-traces="3"`,
		`data-traces="2"`,
		`3 traces`,
		`2 traces`,
		`class="chain-card chain-card--violation"`,
		`data-violation="true"`,
		`upstream violation`,
		`class="chain-card chain-card--planned"`,
		`data-planned="true"`,
		`0 traces · planned`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered chain missing %q", want)
		}
	}
	if strings.Contains(out, `aria-current="page" data-traces`) {
		t.Error("current chain card must not carry a relation data-traces attribute")
	}
}

// TestBuildChainGraphFilteredExcludesPlannedFromBFS pins that a filtered chain
// drops planned edges before tier BFS: a real-trace tier is still shown while a
// planned-only chain disappears entirely.
func TestBuildChainGraphFilteredExcludesPlannedFromBFS(t *testing.T) {
	docs := []model.Document{
		makeDoc("/docs/root", "Root", &model.XReqmd{DocumentID: "root", Type: "root-type"}),
		makeDoc("/docs/mid", "Mid", &model.XReqmd{DocumentID: "mid", Type: "mid-type", Upstream: []string{"root"}}),
		makeDoc("/docs/leaf", "Leaf", &model.XReqmd{DocumentID: "leaf", Type: "leaf-type", Upstream: []string{"mid"}}),
	}
	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	unfiltered := rctx.BuildChainGraph(docs[2])
	if len(unfiltered.Upstream) != 2 {
		t.Fatalf("unfiltered upstream tiers = %+v, want Root then Mid", unfiltered.Upstream)
	}

	rctx.SetFiltered(true)
	filtered := rctx.BuildChainGraph(docs[2])
	if len(filtered.Upstream) != 0 {
		t.Errorf("filtered planned-only chain upstream = %+v, want empty", filtered.Upstream)
	}

	// A real trace edge survives the filter.
	docs[1].Nodes = []*model.Node{reqNode("MID-001", "ROOT-001")}
	docs[2].Nodes = []*model.Node{reqNode("LEAF-001", "MID-001")}
	rctx, err = NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	rctx.SetFiltered(true)
	filtered = rctx.BuildChainGraph(docs[2])
	if len(filtered.Upstream) == 0 || filtered.Upstream[len(filtered.Upstream)-1].Cards[0].Title != "Mid" {
		t.Errorf("filtered real-trace chain upstream = %+v, want Mid", filtered.Upstream)
	}
	if got := filtered.Upstream[len(filtered.Upstream)-1].Cards[0].TraceCount; got != 1 {
		t.Errorf("Mid TraceCount = %d, want 1", got)
	}
}

// TestLoadTraceGraphFilteredCounts pins that LoadTraceGraph counts only trace
// pairs whose both ends are inside the active filter, so a filtered chain does
// not invent cards from out-of-view targets.
func TestLoadTraceGraphFilteredCounts(t *testing.T) {
	docs := []model.Document{
		{
			Path:   "/docs/root",
			Title:  "Root",
			XReqmd: &model.XReqmd{DocumentID: "root", Type: "root-type"},
			Nodes:  []*model.Node{reqNode("ROOT-1")},
		},
		{
			Path:   "/docs/mid",
			Title:  "Mid",
			XReqmd: &model.XReqmd{DocumentID: "mid", Type: "mid-type", Upstream: []string{"root"}},
			Nodes:  []*model.Node{reqNode("MID-1", "ROOT-1")},
		},
		{
			Path:   "/docs/leaf",
			Title:  "Leaf",
			XReqmd: &model.XReqmd{DocumentID: "leaf", Type: "leaf-type", Upstream: []string{"mid"}},
			Nodes:  []*model.Node{reqNode("LEAF-1", "MID-1")},
		},
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("graph.New: %v", err)
	}
	g.SetFilter(map[string]struct{}{"LEAF-1": {}, "MID-1": {}})

	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	rctx.LoadTraceGraph(g)
	rctx.SetFiltered(true)
	chain := rctx.BuildChainGraph(docs[2])
	if len(chain.Upstream) != 1 || len(chain.Upstream[0].Cards) != 1 {
		t.Fatalf("filtered chain upstream = %+v, want one Mid tier", chain.Upstream)
	}
	card := chain.Upstream[0].Cards[0]
	if card.Title != "Mid" || card.TraceCount != 1 || card.Planned || card.Violating {
		t.Errorf("Mid card = %+v, want real trace count 1 and no violation", card)
	}
}

// TestDocTracesParityWithGraphOnDuplicateIDs pins the document-attribute
// fallback against LoadTraceGraph on duplicate IDs and mixed qualified/bare
// refs: the first declaration owns an ID tree-wide, and a qualified ref
// resolves only when the prefix names that owner's document-id.
func TestDocTracesParityWithGraphOnDuplicateIDs(t *testing.T) {
	docs := []model.Document{
		{
			Path:   "/docs/a",
			Title:  "A",
			XReqmd: &model.XReqmd{DocumentID: "a", Type: "type-a"},
			Nodes:  []*model.Node{reqNode("DUP-001"), reqNode("A-001")},
		},
		{
			Path:   "/docs/b",
			Title:  "B",
			XReqmd: &model.XReqmd{DocumentID: "b", Type: "type-b", Upstream: []string{"a", "b"}},
			Nodes:  []*model.Node{reqNode("DUP-001"), reqNode("B-001")},
		},
		{
			Path:   "/docs/c",
			Title:  "C",
			XReqmd: &model.XReqmd{DocumentID: "c", Type: "type-c", Upstream: []string{"a", "b"}},
			Nodes:  []*model.Node{reqNode("C-001", "DUP-001", "b/DUP-001", "b/B-001")},
		},
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("graph.New: %v", err)
	}
	fallback, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	fallback.ensureTraces()
	loaded, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	loaded.LoadTraceGraph(g)
	want := map[tracePair]int{{src: 2, dst: 0}: 1, {src: 2, dst: 1}: 1}
	if !reflect.DeepEqual(fallback.traces, loaded.traces) {
		t.Errorf("fallback traces = %+v, graph traces = %+v", fallback.traces, loaded.traces)
	}
	if !reflect.DeepEqual(loaded.traces, want) {
		t.Errorf("graph traces = %+v, want %+v", loaded.traces, want)
	}
}
