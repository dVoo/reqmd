package graph_test

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// queryFixture is the graph every query invariant runs against: a V-model chain
// whose top document declares no upstream, a requirement covered only by a
// draft inbound (missing coverage with a draft count), a cycle, an unresolved
// reference, a version pin, a duplicate ID and a parent-child edge.
func queryFixture() []model.Document {
	up := docWithXReqmd("/docs/up", &model.XReqmd{DocumentID: "up", Level: "up"},
		req("UP-001", "/docs/up/up.md", map[string]any{
			"version": 2, "requires-trace-from": []any{"mid"},
		}),
		// Its only inbound is MID-004, which is a draft: a draft does not
		// satisfy coverage, it is only counted.
		req("UP-002", "/docs/up/up.md", map[string]any{
			"requires-trace-from": []any{"mid"},
		}),
	)
	up.Title = "Upstream"

	mid := docWithXReqmd("/docs/mid", &model.XReqmd{
		DocumentID: "mid", Level: "mid",
		Upstream: &model.TraceUpstream{Sources: []string{"../up"}},
	},
		// Covered upstream, and a version-pinned link that is outdated (UP-001
		// is at v2).
		req("MID-001", "/docs/mid/mid.md", map[string]any{
			"trace": []any{"UP-001~1"}, "verify": "test",
		}),
		req("MID-004", "/docs/mid/mid.md", map[string]any{
			"status": "draft", "trace": []any{"UP-002"},
		}),
		// A nested child: the parent edge is part of the outbound adjacency.
		&model.Node{Kind: model.KindRequirement, ID: "MID-005", Title: "Child", ParentID: "MID-001",
			Source: "/docs/mid/mid.md", Attrs: map[string]any{}},
		req("MID-DUP", "/docs/mid/mid.md", map[string]any{}),
		req("MID-DUP", "/docs/mid/mid.md", map[string]any{"trace": []any{"UP-001"}}),
	)
	mid.Title = "Middle"

	leaf := docWithXReqmd("/docs/leaf", &model.XReqmd{
		DocumentID: "leaf", Level: "leaf",
		Upstream: &model.TraceUpstream{Sources: []string{"../mid"}},
	},
		req("LEAF-001", "/docs/leaf/leaf.md", map[string]any{"trace": []any{"MID-001"}}),
		req("LEAF-002", "/docs/leaf/leaf.md", map[string]any{"trace": []any{"LEAF-003"}}),
		req("LEAF-003", "/docs/leaf/leaf.md", map[string]any{"trace": []any{"LEAF-002"}}),
		req("LEAF-004", "/docs/leaf/leaf.md", map[string]any{"trace": []any{"NOPE-1"}}),
	)
	leaf.Title = "Leaf"

	return []model.Document{up, mid, leaf}
}

// resultDocs appends a synthetic results document that verifies MID-001, so the
// dense verification state has a verdict to report.
func resultDocs() []model.Document {
	docs := queryFixture()
	res := docWithXReqmd("/docs/results", &model.XReqmd{DocumentID: "results", Level: "results"},
		req("RESULT:R1", "/docs/results/results.md", map[string]any{
			"trace": []any{"MID-001"}, "verify": "test", "x-reqmd.outcome": "pass",
		}),
	)
	res.Synthetic = true
	return append(docs, res)
}

// buildFixture builds the graph from docs with every retention option the
// exporter path uses.
func buildFixture(t *testing.T, docs []model.Document) *graph.Graph {
	t.Helper()
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("graph.New: %v", err)
	}
	return g
}

// TestQueryGraph_StatesAreSpecific locks the fixture's semantics: every dense
// state array is checked against values derived by hand from the fixture, so a
// broken fill cannot pass.
func TestQueryGraph_StatesAreSpecific(t *testing.T) {
	g := buildFixture(t, resultDocs())

	draftOnly, ok := g.LookupID("UP-002")
	if !ok {
		t.Fatal("UP-002 missing")
	}
	// Its only inbound is a draft, so coverage is missing and the draft count
	// explains the shortfall.
	if got := g.CoverageState(draftOnly); got != graph.CovMissing {
		t.Errorf("UP-002 coverage = %v, want %v", got, graph.CovMissing)
	}
	if got := g.CoverageDetail(draftOnly).Drafts; got != 1 {
		t.Errorf("UP-002 drafts = %d, want 1", got)
	}

	covered, _ := g.LookupID("UP-001")
	if got := g.CoverageState(covered); got != graph.CovCovered {
		t.Errorf("UP-001 coverage = %v, want %v", got, graph.CovCovered)
	}

	mid, _ := g.LookupID("MID-001")
	if got := g.VerificationState(mid); got != graph.VerdictPass {
		t.Errorf("MID-001 verification = %v, want %v", got, graph.VerdictPass)
	}
	detail := g.VerificationDetail(mid)
	if detail.Outcome != "pass" || len(detail.Evidence) != 1 {
		t.Errorf("MID-001 detail = %+v, want outcome pass with one evidence item", detail)
	}
	if !detail.Eligible {
		t.Error("MID-001 is an approved measure, so it must be verdict-eligible")
	}

	// The authored pin is reported with its health, not silently dropped.
	links := g.TraceLinks(mid)
	if len(links) != 1 || !links[0].Resolved || !links[0].Pinned || links[0].Direction != graph.DirOutdated {
		t.Errorf("MID-001 links = %+v, want one resolved outdated pin", links)
	}

	// A cycle does not change link reporting: both edges stay visible.
	cyc, _ := g.LookupID("LEAF-002")
	if got := len(g.Outbound(cyc)); got != 1 {
		t.Errorf("LEAF-002 outbound = %d edges, want 1", got)
	}
	if got := len(g.Inbound(cyc)); got != 1 {
		t.Errorf("LEAF-002 inbound = %d edges, want 1", got)
	}

	// An unresolved ref is reported, not dropped, and stays out of the
	// adjacency.
	broken, _ := g.LookupID("LEAF-004")
	if links := g.TraceLinks(broken); len(links) != 1 || links[0].Resolved {
		t.Errorf("LEAF-004 links = %+v, want one unresolved ref", links)
	}
	if got := g.Outbound(broken); len(got) != 0 {
		t.Errorf("LEAF-004 outbound = %+v, want none", got)
	}

	// The document with no upstream is the V-model top; nothing names the leaf
	// document as an upstream.
	upIdx := docIndex(t, g, "/docs/up")
	if s := g.DocSummary(upIdx); !s.IsRoot || s.IsLeaf {
		t.Errorf("up summary = %+v, want root, not leaf", s)
	}
	if s := g.DocSummary(upIdx); s.DocumentID != "up" || s.Level != "up" || s.Title != "Upstream" {
		t.Errorf("up summary identity = %+v", s)
	}
	leafIdx := docIndex(t, g, "/docs/leaf")
	if s := g.DocSummary(leafIdx); s.IsRoot || !s.IsLeaf {
		t.Errorf("leaf summary = %+v, want leaf, not root", s)
	}

	// The resolved upstream chain, in document indices.
	if got, want := g.DocUpstream(leafIdx), []uint32{docIndex(t, g, "/docs/mid")}; !reflect.DeepEqual(got, want) {
		t.Errorf("leaf upstream = %v, want %v", got, want)
	}
	if got := g.DocUpstream(upIdx); len(got) != 0 {
		t.Errorf("up upstream = %v, want none", got)
	}
}

// TestQueryGraph_Titles pins where a title comes from: a model build reads the
// retained node, a facts build its own title table, and both answer the same.
func TestQueryGraph_Titles(t *testing.T) {
	g := buildFixture(t, queryFixture())
	slot, _ := g.LookupID("MID-005")
	if got := g.Title(slot); got != "Child" {
		t.Errorf("model build Title = %q, want %q", got, "Child")
	}

	// The check path projects titles onto its facts (model.FactOptions); the
	// graph stores them because it has no model to read.
	docs := queryFixture()
	facts := make([]model.DocFacts, len(docs))
	for i := range docs {
		facts[i] = model.DocFactsFromDocument(docs[i], model.FactOptions{KeepTitles: true})
	}
	fromFacts, err := graph.NewFromFacts(facts, nil)
	if err != nil {
		t.Fatalf("NewFromFacts: %v", err)
	}
	for idx := range g.NodeCount32() {
		want := g.Title(idx)
		if want == "" {
			continue
		}
		factSlot, ok := fromFacts.LookupID(g.IDString(idx))
		if !ok {
			t.Fatalf("%s missing from the facts build", g.IDString(idx))
		}
		if got := fromFacts.Title(factSlot); got != want {
			t.Errorf("%s title = %q in the facts build, want %q", g.IDString(idx), got, want)
		}
	}
}

// TestQueryGraph_Search checks the linear ID/title scan, including its cap and
// determinism (document order).
func TestQueryGraph_Search(t *testing.T) {
	g := buildFixture(t, queryFixture())

	leafDoc := docIndex(t, g, "/docs/leaf")
	hits := g.Search("leaf", 0)
	if len(hits) != 4 {
		t.Fatalf("Search(leaf) = %d hits, want 4: %+v", len(hits), hits)
	}
	for i, h := range hits {
		want := fmt.Sprintf("LEAF-00%d", i+1)
		if h.ID != want {
			t.Errorf("hit %d = %s, want %s", i, h.ID, want)
		}
		if h.DocIdx != leafDoc {
			t.Errorf("hit %d doc = %d, want %d", i, h.DocIdx, leafDoc)
		}
	}
	if got := len(g.Search("leaf", 2)); got != 2 {
		t.Errorf("Search with limit 2 = %d hits", got)
	}
	// Title matches count too, and the hit carries the title.
	titled := g.Search("Child", 0)
	if len(titled) != 1 || titled[0].ID != "MID-005" || titled[0].Title != "Child" {
		t.Errorf("Search(Child) = %+v, want the MID-005 title hit", titled)
	}
	if got := g.Search("", 0); got != nil {
		t.Errorf("empty query = %v, want nil", got)
	}
}

// TestQueryGraph_FilterInvalidatesDenseState proves the coverage array is
// recomputed for the active --filter view instead of going stale.
func TestQueryGraph_FilterInvalidatesDenseState(t *testing.T) {
	g := buildFixture(t, queryFixture())
	up, _ := g.LookupID("UP-001")
	if got := g.CoverageState(up); got != graph.CovCovered {
		t.Fatalf("before filter: %v, want covered", got)
	}

	// Drop MID-001 from the view: it can no longer cover UP-001.
	g.SetFilter(map[string]struct{}{"UP-001": {}})
	if got := g.CoverageState(up); got != graph.CovMissing {
		t.Errorf("after filter: %v, want missing", got)
	}
	if !g.InFilter(up) {
		t.Error("UP-001 is in the filter set")
	}
	if mid, _ := g.LookupID("MID-001"); g.InFilter(mid) {
		t.Error("MID-001 is outside the filter set")
	}
}

func edgeIDs(views []graph.EdgeView) []string {
	if len(views) == 0 {
		return nil
	}
	ids := make([]string, len(views))
	for i, v := range views {
		ids[i] = v.ID
	}
	return ids
}

func docIndex(t *testing.T, g *graph.Graph, dir string) uint32 {
	t.Helper()
	for i := range g.DocCount() {
		if g.DocSummary(uint32(i)).Dir == dir {
			return uint32(i)
		}
	}
	t.Fatalf("document %s not found", dir)
	return 0
}

// TestQueryGraph_CoverageDetailMisses locks the unmet-expectation detail the
// HTML coverage chip renders: the missing source names, which of them are
// unknown, and the draft count.
func TestQueryGraph_CoverageDetailMisses(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/a", &model.XReqmd{DocumentID: "a", Level: "a"},
			req("A-1", "/docs/a/a.md", map[string]any{"requires-trace-from": []any{"b"}}),
			req("A-2", "/docs/a/a.md", map[string]any{"requires-trace-from": []any{"ghost"}}),
			req("A-3", "/docs/a/a.md", map[string]any{"requires-trace-from": []any{"b"}}),
		),
		docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "b", Level: "b",
			Upstream: &model.TraceUpstream{Sources: []string{"../a"}}},
			req("B-1", "/docs/b/b.md", map[string]any{"status": "draft", "trace": []any{"A-1"}}),
			req("B-2", "/docs/b/b.md", map[string]any{"trace": []any{"A-3"}}),
		),
	}
	g := buildFixture(t, docs)

	lookup := func(id string) uint32 {
		t.Helper()
		idx, ok := g.LookupID(id)
		if !ok {
			t.Fatalf("%s missing", id)
		}
		return idx
	}

	// A-1 is covered only by a draft, so its miss names the source and the
	// draft is counted.
	a1 := g.CoverageDetail(lookup("A-1"))
	if a1.State != graph.CovMissing || a1.Drafts != 1 {
		t.Errorf("A-1 = %+v, want missing coverage with one draft", a1)
	}
	if want := []graph.CoverageMiss{{From: "b", Kind: graph.CoverageMissMissing}}; !reflect.DeepEqual(a1.Misses, want) {
		t.Errorf("A-1 misses = %+v, want %+v", a1.Misses, want)
	}

	// A-2 names a source that resolves to no document-id or level.
	a2 := g.CoverageDetail(lookup("A-2"))
	if a2.State != graph.CovUnresolved {
		t.Errorf("A-2 state = %v, want unresolved", a2.State)
	}
	if want := []graph.CoverageMiss{{From: "ghost", Kind: graph.CoverageMissUnknown}}; !reflect.DeepEqual(a2.Misses, want) {
		t.Errorf("A-2 misses = %+v, want %+v", a2.Misses, want)
	}

	// A-3 is covered by B-2 and carries no explanation.
	a3 := g.CoverageDetail(lookup("A-3"))
	if a3.State != graph.CovCovered || a3.Misses != nil || a3.Drafts != 0 {
		t.Errorf("A-3 = %+v, want covered with no misses", a3)
	}
}

// TestQueryGraph_DocSchemaTitleFallsBackToID pins the schema-title fallback on a
// document whose schema declares only `$id`: the summary names it, exactly as
// the report does, instead of showing nothing.
func TestQueryGraph_DocSchemaTitleFallsBackToID(t *testing.T) {
	doc := docWithXReqmd("/docs/id-only", &model.XReqmd{DocumentID: "id-only", Level: "id-only"},
		req("IO-1", "/docs/id-only/io.md", map[string]any{}))
	doc.Schema = map[string]any{"$id": "/docs/id-only/schema.yaml"}
	g := buildFixture(t, []model.Document{doc})

	if got := g.DocSummary(0).SchemaTitle; got != "/docs/id-only/schema.yaml" {
		t.Errorf("SchemaTitle = %q, want the $id", got)
	}
}

// TestQueryGraph_SyntheticFlag pins the authored/evidence split the exporter
// uses to decide which nodes may appear as trace links.
func TestQueryGraph_SyntheticFlag(t *testing.T) {
	g := buildFixture(t, resultDocs())

	res, ok := g.LookupID("RESULT:R1")
	if !ok {
		t.Fatal("RESULT:R1 missing")
	}
	if !g.Synthetic(res) {
		t.Error("RESULT:R1 must be synthetic")
	}
	mid, _ := g.LookupID("MID-001")
	if g.Synthetic(mid) {
		t.Error("MID-001 is an authored requirement")
	}
	if g.Synthetic(g.NodeCount32()) || g.Synthetic(g.NodeCount32()+1000) {
		t.Error("an out-of-range slot must not be synthetic")
	}
	// A synthetic document's summary says so.
	for doc := uint32(0); int(doc) < g.DocCount(); doc++ {
		s := g.DocSummary(doc)
		if want := s.Dir == "/docs/results"; s.Synthetic != want {
			t.Errorf("%s Synthetic = %v, want %v", s.Dir, s.Synthetic, want)
		}
	}
}

// TestQueryGraph_DocSummaryMetadata pins the authored document metadata the
// HTML export reads (status opt-out, extra status values, upstream sources,
// ID prefix and the schema-title fallback).
func TestQueryGraph_DocSummaryMetadata(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/a", &model.XReqmd{
			DocumentID:             "a",
			Level:                  "a",
			IDPrefix:               "A-",
			IgnoreStatus:           true,
			AdditionalStatusValues: []string{"review"},
		}, req("A-1", "/docs/a/a.md", map[string]any{})),
		docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "b", Level: "b",
			Upstream: &model.TraceUpstream{Sources: []string{"../a"}}},
			req("B-1", "/docs/b/b.md", map[string]any{})),
	}
	g := buildFixture(t, docs)

	a := g.DocSummary(docIndex(t, g, "/docs/a"))
	if a.IDPrefix != "A-" || !a.IgnoreStatus {
		t.Errorf("doc a = %+v, want prefix A- and ignore-status", a)
	}
	if !reflect.DeepEqual(a.AdditionalStatusValues, []string{"review"}) {
		t.Errorf("doc a additional status = %v, want [review]", a.AdditionalStatusValues)
	}
	// The fixture schema carries an $id and a title and the document no h1: the
	// summary keeps the h1 and the schema title apart so the exporter can fall
	// back, and spells the schema title the way the report does.
	if want := "/docs/a/schema.yaml — Test"; a.SchemaTitle != want || a.Title != "" {
		t.Errorf("doc a titles = %q / schema %q, want empty h1 and schema %q", a.Title, a.SchemaTitle, want)
	}

	b := g.DocSummary(docIndex(t, g, "/docs/b"))
	if !reflect.DeepEqual(b.UpstreamSources, []string{"../a"}) {
		t.Errorf("doc b upstream = %v, want [../a]", b.UpstreamSources)
	}
	if b.IgnoreStatus || len(b.AdditionalStatusValues) != 0 {
		t.Errorf("doc b = %+v, want no status extensions", b)
	}
}

// querySnapshot is a canonical rendering of every QueryGraph answer, so a
// concurrent read can be compared against a serial one.
func querySnapshot(g *graph.Graph) string {
	var sb strings.Builder
	for doc := uint32(0); int(doc) < g.DocCount(); doc++ {
		fmt.Fprintf(&sb, "doc %d %+v %v\n", doc, g.DocSummary(doc), g.DocUpstream(doc))
		start, count := g.DocNodeRange(doc)
		for s := start; s < start+count; s++ {
			fmt.Fprintf(&sb, "%d %s|%s|%d|%v|%v|%+v|%+v|%v|%+v|%+v|%+v|%v\n",
				s, g.IDString(s), g.Title(s), g.DocIndex(s), g.Synthetic(s),
				g.CoverageState(s), g.CoverageDetail(s), g.VerificationState(s),
				g.VerificationDetail(s), g.Outbound(s), g.Inbound(s),
				g.TraceLinks(s), g.InFilter(s))
		}
	}
	for _, q := range []string{"", "MID", "up-00"} {
		fmt.Fprintf(&sb, "search %q %+v\n", q, g.Search(q, 0))
	}
	return sb.String()
}

// TestQueryGraph_ConcurrentQueries runs the whole query surface from several
// goroutines at once. Under -race this proves the lazy fill and the verdict
// memos are single-fill and read-only afterwards, which is what lets the HTML
// export render pages on a worker pool and serve read a live snapshot.
func TestQueryGraph_ConcurrentQueries(t *testing.T) {
	for _, prewarm := range []bool{false, true} {
		name := "lazy-first-touch"
		if prewarm {
			name = "prewarmed"
		}
		t.Run(name, func(t *testing.T) {
			g := buildFixture(t, resultDocs())
			if prewarm {
				g.Prewarm()
			}
			want := querySnapshot(g)

			const workers = 8
			var wg sync.WaitGroup
			fail := make(chan string, workers)
			start := make(chan struct{})
			for range workers {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-start // all workers hit the fill together
					if got := querySnapshot(g); got != want {
						fail <- got
					}
				}()
			}
			close(start)
			wg.Wait()
			close(fail)
			for got := range fail {
				t.Fatalf("concurrent query snapshot differs:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}
