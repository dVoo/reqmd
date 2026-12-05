package exporter

import (
	"path/filepath"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

// makeDoc constructs a minimal model.Document with the given path, title and
// optional x-reqmd block. Requirements are empty (the chain graph doesn't need
// any) and the schema title is the bare title string.
func makeDoc(path, title string, xr *model.XReqmd) model.Document {
	return model.Document{
		Path:        path,
		SchemaTitle: title,
		XReqmd:      xr,
	}
}

// makeXReqmd is a tiny constructor for XReqmd pointer values.
func makeXReqmd(sources []string) *model.XReqmd {
	return &model.XReqmd{
		Upstream: &model.TraceUpstream{
			Sources: sources,
		},
	}
}

func TestBuildChainGraphSimpleLinear(t *testing.T) {
	// root → mid → leaf
	docs := []model.Document{
		makeDoc("/docs/root", "Root", nil),
		makeDoc("/docs/mid", "Mid", makeXReqmd([]string{"../root"})),
		makeDoc("/docs/leaf", "Leaf", makeXReqmd([]string{"../mid"})),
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
	if len(g.Downstream) != 1 {
		t.Fatalf("Downstream tiers = %d, want 1", len(g.Downstream))
	}
	if len(g.Downstream[0].Cards) != 1 || g.Downstream[0].Cards[0].Title != "Leaf" {
		t.Errorf("downstream tier 0 = %+v, want [Leaf]", g.Downstream[0].Cards)
	}
}

func TestBuildChainGraphParallelBranches(t *testing.T) {
	// root_a, root_b → mid
	docs := []model.Document{
		makeDoc("/docs/root_a", "Root A", nil),
		makeDoc("/docs/root_b", "Root B", nil),
		makeDoc("/docs/mid", "Mid", makeXReqmd([]string{"../root_a", "../root_b"})),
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
		makeDoc("/docs/ext", "External Spec", &model.XReqmd{External: true}),
		makeDoc("/docs/mid", "Mid", makeXReqmd([]string{"../ext"})),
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
	// a → b → a (cycle)
	docs := []model.Document{
		makeDoc("/docs/a", "A", makeXReqmd([]string{"../b"})),
		makeDoc("/docs/b", "B", makeXReqmd([]string{"../a"})),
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
	// root → a → b → leaf (3 levels away from leaf)
	docs := []model.Document{
		makeDoc("/docs/root", "Root", nil),
		makeDoc("/docs/a", "A", makeXReqmd([]string{"../root"})),
		makeDoc("/docs/b", "B", makeXReqmd([]string{"../a"})),
		makeDoc("/docs/leaf", "Leaf", makeXReqmd([]string{"../b"})),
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
	// A root doc with no upstream sources: empty upstream, no downstream either.
	docs := []model.Document{
		makeDoc("/docs/root", "Root", nil),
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
		makeDoc("a/sys", "A System", nil),
		makeDoc("b/sys", "B System", makeXReqmd([]string{"../../a/sys/"})),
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

// TestBuildChainGraphAbsoluteSource pins that an absolute upstream source names
// the document directory directly: the chain then agrees with the boundary view
// (model.ComputeDocBoundaries) instead of nesting the path under the declaring
// document.
func TestBuildChainGraphAbsoluteSource(t *testing.T) {
	root := "/docs/root"
	docs := []model.Document{
		makeDoc(root, "Root", nil),
		makeDoc("/docs/leaf", "Leaf", makeXReqmd([]string{root})),
	}
	rctx, err := NewRenderContext(docs, "/docs")
	if err != nil {
		t.Fatalf("NewRenderContext: %v", err)
	}
	leaf := docs[1]
	g := rctx.BuildChainGraph(leaf)
	if len(g.Upstream) != 1 || len(g.Upstream[0].Cards) != 1 || g.Upstream[0].Cards[0].DirName != "root" {
		t.Fatalf("upstream = %+v, want the root document", g.Upstream)
	}
	if b := model.ComputeDocBoundaries(docs)[root]; !b.IsRoot || b.IsLeaf {
		t.Errorf("boundary = %+v, want root and not leaf", b)
	}
}
