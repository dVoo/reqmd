package exporter

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

// makeDoc constructs a minimal model.Document with the given path, title,
// document-id/type tokens and optional upstream tokens.
func makeDoc(path, title string, xr *model.XReqmd) model.Document {
	return model.Document{
		Path:        path,
		SchemaTitle: title,
		XReqmd:      xr,
	}
}

// makeXReqmd is a tiny constructor for XReqmd pointer values with upstream
// tokens.
func makeXReqmd(tokens []string) *model.XReqmd {
	return &model.XReqmd{
		Upstream: tokens,
	}
}

func reqNode(id string, traces ...string) *model.Node {
	attrs := map[string]any{}
	if len(traces) > 0 {
		list := make([]any, len(traces))
		for i, t := range traces {
			list[i] = t
		}
		attrs[model.AttrTrace] = list
	}
	return &model.Node{Kind: model.KindRequirement, ID: id, Title: id, Attrs: attrs}
}

func TestBuildChainGraphSimpleLinear(t *testing.T) {
	// root ← mid ← leaf, declared by explicit document-id tokens.
	docs := []model.Document{
		makeDoc("/docs/root", "Root", &model.XReqmd{DocumentID: "root", Type: "root-type"}),
		makeDoc("/docs/mid", "Mid", &model.XReqmd{DocumentID: "mid", Type: "mid-type", Upstream: []string{"root"}}),
		makeDoc("/docs/leaf", "Leaf", &model.XReqmd{DocumentID: "leaf", Type: "leaf-type", Upstream: []string{"mid"}}),
	}
	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}

	midDoc := docs[1]
	g := rctx.BuildChainGraph(midDoc)

	if g.Current.Title != "Mid" {
		t.Errorf("Current.Title = %q, want %q", g.Current.Title, "Mid")
	}
	if !g.Current.IsCurrent {
		t.Error("Current.IsCurrent should be true")
	}
	if len(g.Upstream) != 1 {
		t.Fatalf("Upstream tiers = %d, want 1", len(g.Upstream))
	}
	if len(g.Upstream[0].Cards) != 1 || g.Upstream[0].Cards[0].Title != "Root" {
		t.Errorf("upstream tier 0 = %+v, want [Root]", g.Upstream[0].Cards)
	}
	if !g.Upstream[0].Cards[0].Planned {
		t.Error("an explicit document-id upstream target with zero real traces should be planned")
	}
	if len(g.Downstream) != 1 {
		t.Fatalf("Downstream tiers = %d, want 1", len(g.Downstream))
	}
	if len(g.Downstream[0].Cards) != 1 || g.Downstream[0].Cards[0].Title != "Leaf" {
		t.Errorf("downstream tier 0 = %+v, want [Leaf]", g.Downstream[0].Cards)
	}
	if !g.Downstream[0].Cards[0].Planned {
		t.Error("an explicit document-id downstream target with zero real traces should be planned")
	}
}

func TestBuildChainGraphParallelBranches(t *testing.T) {
	// root_a, root_b ← mid
	docs := []model.Document{
		makeDoc("/docs/root_a", "Root A", &model.XReqmd{DocumentID: "root-a", Type: "root-type"}),
		makeDoc("/docs/root_b", "Root B", &model.XReqmd{DocumentID: "root-b", Type: "root-type"}),
		makeDoc("/docs/mid", "Mid", &model.XReqmd{DocumentID: "mid", Type: "mid-type", Upstream: []string{"root-a", "root-b"}}),
	}
	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}

	g := rctx.BuildChainGraph(docs[2])

	if len(g.Upstream) != 1 {
		t.Fatalf("Upstream tiers = %d, want 1 (parallel branches in same tier)", len(g.Upstream))
	}
	if len(g.Upstream[0].Cards) != 2 {
		t.Fatalf("upstream tier 0 cards = %d, want 2", len(g.Upstream[0].Cards))
	}
	titles := map[string]bool{
		g.Upstream[0].Cards[0].Title: true,
		g.Upstream[0].Cards[1].Title: true,
	}
	if !titles["Root A"] || !titles["Root B"] {
		t.Errorf("upstream tier 0 titles = %v, want {Root A, Root B}", titles)
	}
}

func TestBuildChainGraphExternalFlag(t *testing.T) {
	docs := []model.Document{
		makeDoc("/docs/ext", "External Spec", &model.XReqmd{DocumentID: "ext", Type: "ext-type", External: true}),
		makeDoc("/docs/mid", "Mid", &model.XReqmd{DocumentID: "mid", Type: "mid-type", Upstream: []string{"ext"}}),
	}
	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}

	g := rctx.BuildChainGraph(docs[1])
	if len(g.Upstream) != 1 || len(g.Upstream[0].Cards) != 1 {
		t.Fatalf("unexpected upstream: %+v", g.Upstream)
	}
	if !g.Upstream[0].Cards[0].IsExternal {
		t.Error("external upstream card should have IsExternal=true")
	}
}

func TestBuildChainGraphCycle(t *testing.T) {
	// a ← b ← a (cycle)
	docs := []model.Document{
		makeDoc("/docs/a", "A", &model.XReqmd{DocumentID: "a", Type: "a-type", Upstream: []string{"b"}}),
		makeDoc("/docs/b", "B", &model.XReqmd{DocumentID: "b", Type: "b-type", Upstream: []string{"a"}}),
	}
	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}

	g := rctx.BuildChainGraph(docs[0])
	// a's upstream: b; b's upstream: a (but a is the current → already visited) →
	// no further tiers. So a sees exactly 1 upstream card.
	if len(g.Upstream) != 1 || len(g.Upstream[0].Cards) != 1 {
		t.Fatalf("unexpected upstream for cycle: %+v", g.Upstream)
	}
	if g.Upstream[0].Cards[0].Title != "B" {
		t.Errorf("upstream card = %q, want B", g.Upstream[0].Cards[0].Title)
	}
}

func TestBuildChainGraphDeeperLevels(t *testing.T) {
	// root ← a ← b ← leaf (3 levels away from leaf)
	docs := []model.Document{
		makeDoc("/docs/root", "Root", &model.XReqmd{DocumentID: "root", Type: "root-type"}),
		makeDoc("/docs/a", "A", &model.XReqmd{DocumentID: "a", Type: "a-type", Upstream: []string{"root"}}),
		makeDoc("/docs/b", "B", &model.XReqmd{DocumentID: "b", Type: "b-type", Upstream: []string{"a"}}),
		makeDoc("/docs/leaf", "Leaf", &model.XReqmd{DocumentID: "leaf", Type: "leaf-type", Upstream: []string{"b"}}),
	}
	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}

	// Looking from B: upstream = [Root, A] (Root farthest, A closest);
	// downstream = [Leaf].
	g := rctx.BuildChainGraph(docs[2])
	if len(g.Upstream) != 2 {
		t.Fatalf("Upstream tiers = %d, want 2", len(g.Upstream))
	}
	// Farthest tier first.
	if g.Upstream[0].Cards[0].Title != "Root" {
		t.Errorf("upstream[0] title = %q, want Root (farthest)", g.Upstream[0].Cards[0].Title)
	}
	if g.Upstream[1].Cards[0].Title != "A" {
		t.Errorf("upstream[1] title = %q, want A (closest)", g.Upstream[1].Cards[0].Title)
	}
	if len(g.Downstream) != 1 || g.Downstream[0].Cards[0].Title != "Leaf" {
		t.Errorf("downstream = %+v, want [Leaf]", g.Downstream)
	}
}

func TestBuildChainGraphNoUpstream(t *testing.T) {
	// A root doc with no upstream tokens: empty upstream, no downstream either.
	docs := []model.Document{
		makeDoc("/docs/root", "Root", &model.XReqmd{DocumentID: "root", Type: "root-type"}),
	}
	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}

	g := rctx.BuildChainGraph(docs[0])
	if g.HasContent() {
		t.Errorf("root-only graph should have no content, got %+v", g)
	}
}

func TestBuildChainGraphTypeTokenZeroTracesOmitted(t *testing.T) {
	// A type token naming an upstream document with zero real traces is omitted
	// from the chain; the same token with real traces is shown with the count.
	root := model.Document{
		Path:   "/docs/root",
		Title:  "Root",
		XReqmd: &model.XReqmd{DocumentID: "root", Type: "root-type"},
		Nodes:  []*model.Node{reqNode("ROOT-1")},
	}
	mid := model.Document{
		Path:   "/docs/mid",
		Title:  "Mid",
		XReqmd: &model.XReqmd{DocumentID: "mid", Type: "mid-type", Upstream: []string{"root-type"}},
		Nodes:  []*model.Node{reqNode("MID-1")},
	}
	docs := []model.Document{root, mid}
	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	g := rctx.BuildChainGraph(mid)
	if len(g.Upstream) != 0 {
		t.Fatalf("type token with zero real traces should be omitted, got %+v", g.Upstream)
	}

	// Add a real trace pair MID-1 -> ROOT-1: the card appears with count 1.
	docs[1].Nodes[0] = reqNode("MID-1", "ROOT-1")
	rctx, err = NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	g = rctx.BuildChainGraph(docs[1])
	if len(g.Upstream) != 1 || len(g.Upstream[0].Cards) != 1 {
		t.Fatalf("real trace pair should show the card, got %+v", g.Upstream)
	}
	card := g.Upstream[0].Cards[0]
	if card.TraceCount != 1 {
		t.Errorf("card TraceCount = %d, want 1", card.TraceCount)
	}
	if card.Planned || card.Violating {
		t.Errorf("card = %+v, want neither planned nor violation", card)
	}
}

func TestBuildChainGraphRealTraceViolation(t *testing.T) {
	// mid declares no upstream but traces across documents into root: the card
	// is shown with the count and marked as a violation.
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
			XReqmd: &model.XReqmd{DocumentID: "mid", Type: "mid-type"},
			Nodes:  []*model.Node{reqNode("MID-1", "ROOT-1"), reqNode("MID-2", "ROOT-1")},
		},
	}
	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	g := rctx.BuildChainGraph(docs[1])
	if len(g.Upstream) != 1 || len(g.Upstream[0].Cards) != 1 {
		t.Fatalf("violating real trace should show the card, got %+v", g.Upstream)
	}
	card := g.Upstream[0].Cards[0]
	if card.TraceCount != 2 {
		t.Errorf("card TraceCount = %d, want 2", card.TraceCount)
	}
	if !card.Violating {
		t.Error("card should be marked Violating when the trace is not covered by upstream tokens")
	}
}

func TestDocChainGraphWithoutPlanned(t *testing.T) {
	g := DocChainGraph{
		Upstream: []ChainTier{{
			Label: "Upstream",
			Cards: []ChainCard{
				{Title: "Planned", Planned: true},
				{Title: "Real", TraceCount: 2},
			},
		}},
		Downstream: []ChainTier{{
			Label: "Downstream",
			Cards: []ChainCard{{Title: "Only Planned", Planned: true}},
		}},
	}
	filtered := g.withoutPlanned()
	if len(filtered.Upstream) != 1 || len(filtered.Upstream[0].Cards) != 1 || filtered.Upstream[0].Cards[0].Title != "Real" {
		t.Errorf("filtered upstream = %+v, want only Real", filtered.Upstream)
	}
	if len(filtered.Downstream) != 0 {
		t.Errorf("filtered downstream = %+v, want no tiers after hiding planned cards", filtered.Downstream)
	}
}

func TestResolveAndRelativizeChainOutputs(t *testing.T) {
	g := &DocChainGraph{
		Upstream: []ChainTier{{Cards: []ChainCard{
			{DirName: "01-stakeholder", DocDir: "/spec/01-stakeholder", Path: "01-stakeholder-requirements.html"},
		}}},
		Downstream: []ChainTier{{Cards: []ChainCard{
			{IsCurrent: true, DirName: "02-system", DocDir: "/spec/02-system", Path: ""},
			{DirName: "03-software", DocDir: "/spec/03-software", Path: "03-software-requirements.html"},
		}}},
	}
	ResolveChainOutputs(g, func(docDir string) string {
		return "/export/" + filepath.Base(docDir) + "-requirements.html"
	})
	if got := g.Upstream[0].Cards[0].Path; got != "/export/01-stakeholder-requirements.html" {
		t.Errorf("upstream Path = %q, want resolved output path", got)
	}
	if got := g.Downstream[0].Cards[1].Path; got != "/export/03-software-requirements.html" {
		t.Errorf("downstream Path = %q, want resolved output path", got)
	}
	// Current card is untouched.
	if got := g.Downstream[0].Cards[0].Path; got != "" {
		t.Errorf("current Path = %q, want unchanged", got)
	}

	RelativizeChainGraph(g, "/export")
	if got := g.Upstream[0].Cards[0].Path; got != "01-stakeholder-requirements.html" {
		t.Errorf("relative upstream Path = %q, want flat sibling name", got)
	}
	if got := g.Downstream[0].Cards[1].Path; got != "03-software-requirements.html" {
		t.Errorf("relative downstream Path = %q, want flat sibling name", got)
	}
}

// TestResolveChainOutputsUsesFullDocDir pins that cards resolve on the full
// document directory: two documents sharing a leaf directory name are two
// different pages, so a leaf-name lookup would send both cards to one page.
func TestResolveChainOutputsUsesFullDocDir(t *testing.T) {
	docs := []model.Document{
		makeDoc("a/sys", "A System", &model.XReqmd{DocumentID: "a-sys", Type: "a-type"}),
		makeDoc("b/sys", "B System", &model.XReqmd{DocumentID: "b-sys", Type: "b-type", Upstream: []string{"a-sys"}}),
	}
	rctx, err := NewRenderContext(docs, ".")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	g := rctx.BuildChainGraph(docs[1])
	if len(g.Upstream) != 1 || len(g.Upstream[0].Cards) != 1 {
		t.Fatalf("upstream = %+v, want the a/sys document", g.Upstream)
	}
	card := g.Upstream[0].Cards[0]
	if card.DocDir != "a/sys" {
		t.Errorf("card.DocDir = %q, want the full document directory a/sys", card.DocDir)
	}
	if card.DirName != "sys" {
		t.Errorf("card.DirName = %q, want the basename sys", card.DirName)
	}
	// The values differ from the seed names BuildChainGraph derives, so the
	// assertions below only pass when the resolver actually ran.
	outPath := map[string]string{"a/sys": "pages/a-sys.html", "b/sys": "pages/b-sys.html"}
	ResolveChainOutputs(&g, func(docDir string) string {
		out, ok := outPath[docDir]
		if !ok {
			t.Errorf("resolved on %q, want the full document directory", docDir)
			return ""
		}
		return out
	})
	// Read the resolved card back from the graph: asserting on the copy taken
	// before the call would pass even if resolution did nothing.
	if got := g.Upstream[0].Cards[0].Path; got != "pages/a-sys.html" {
		t.Errorf("upstream card Path = %q, want a/sys's own page", got)
	}
	if g.Current.Path != "" || g.Current.DocDir != "b/sys" {
		t.Errorf("current = %+v, want b/sys with no path", g.Current)
	}
}

// TestRelativizeChainGraphUsesSlashes pins the separator of the relative card
// path: it is rendered as an href, so a Windows build must not leak
// filepath.Separator into the link.
func TestRelativizeChainGraphUsesSlashes(t *testing.T) {
	g := &DocChainGraph{
		Upstream: []ChainTier{{Cards: []ChainCard{
			{DirName: "01-stakeholder", DocDir: filepath.FromSlash("spec/01-stakeholder"),
				Path: filepath.FromSlash("out/01-stakeholder-requirements.html")},
		}}},
	}
	RelativizeChainGraph(g, filepath.FromSlash("out/pages"))
	got := g.Upstream[0].Cards[0].Path
	if want := "../01-stakeholder-requirements.html"; got != want {
		t.Errorf("relative Path = %q, want the slash-separated href %q", got, want)
	}
}

// TestBuildChainGraphTypeTokenNameResolves pins that a type token resolves to
// the documents declaring that type, without any path resolution.
func TestBuildChainGraphTypeTokenNameResolves(t *testing.T) {
	docs := []model.Document{
		makeDoc("/docs/root", "Root", &model.XReqmd{DocumentID: "root", Type: "goal-type"}),
		makeDoc("/docs/leaf", "Leaf", &model.XReqmd{DocumentID: "leaf", Type: "leaf-type", Upstream: []string{"goal-type"}}),
	}
	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	// Add a real trace so the type-token target is shown.
	docs[0].Nodes = []*model.Node{reqNode("ROOT-1")}
	docs[1].Nodes = []*model.Node{reqNode("LEAF-1", "ROOT-1")}
	rctx, err = NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	g := rctx.BuildChainGraph(docs[1])
	if len(g.Upstream) != 1 || len(g.Upstream[0].Cards) != 1 || g.Upstream[0].Cards[0].DirName != "root" {
		t.Fatalf("upstream = %+v, want the root document", g.Upstream)
	}
}

// TestRenderHidesPlannedCardsWhenFiltered pins RenderHooks.Filtered: planned
// cards render in an unfiltered page and disappear in a filtered one.
func TestRenderHidesPlannedCardsWhenFiltered(t *testing.T) {
	doc := model.Document{
		Path:        "/test/doc",
		SchemaTitle: "Test Doc",
		XReqmd:      &model.XReqmd{DocumentID: "test", Type: "test-type"},
		Nodes:       []*model.Node{{Kind: model.KindRequirement, ID: "REQ-001", Title: "R", Attrs: map[string]any{}}},
	}
	chain := DocChainGraph{
		Upstream: []ChainTier{{Level: -1, Label: "Upstream", Cards: []ChainCard{
			{Title: "Planned Upstream", DirName: "planned", Path: "planned.html", Planned: true},
		}}},
		Current: ChainCard{Title: "Test Doc", DirName: "test", IsCurrent: true},
	}
	render := func(filtered bool) string {
		var buf strings.Builder
		if err := RenderDocPage(&buf, DocPageSpec{
			Doc: doc, Chain: chain, Hooks: RenderHooks{Filtered: filtered},
		}); err != nil {
			t.Fatalf("RenderDocPage: %v", err)
		}
		return buf.String()
	}
	if unfiltered := render(false); !strings.Contains(unfiltered, `class="chain-card chain-card--planned"`) || !strings.Contains(unfiltered, "Planned Upstream") {
		t.Error("unfiltered page should render the planned card")
	}
	if filtered := render(true); strings.Contains(filtered, "Planned Upstream") || strings.Contains(filtered, `class="chain-card chain-card--planned"`) {
		t.Error("filtered page should hide planned cards")
	}
}

// Horizontal item-ref links are not trace edges, so they must not create
// vertical document-chain cards in either direction.
func TestBuildChainGraphIgnoresItemRefs(t *testing.T) {
	target := makeDoc("/docs/system", "System", &model.XReqmd{DocumentID: "system", Type: "system-requirements"})
	target.Nodes = []*model.Node{reqNode("SYS-001")}
	source := makeDoc("/docs/software", "Software", &model.XReqmd{DocumentID: "software", Type: "software-requirements"})
	source.ItemRefFields = []model.ItemRefField{{Segments: []string{"depends-on"}, Path: "depends-on"}}
	source.Nodes = []*model.Node{{
		Kind:  model.KindRequirement,
		ID:    "SW-001",
		Title: "SW-001",
		Attrs: map[string]any{"depends-on": "system/SYS-001"},
	}}
	rctx, err := NewRenderContext([]model.Document{target, source}, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	if g := rctx.BuildChainGraph(source); g.HasContent() {
		t.Errorf("item-ref created vertical chain cards upstream: %+v", g)
	}
	if g := rctx.BuildChainGraph(target); g.HasContent() {
		t.Errorf("item-ref created vertical chain cards downstream: %+v", g)
	}
}
