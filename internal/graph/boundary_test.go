package graph_test

import (
	"path/filepath"
	"sort"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// threeLayerChain builds /docs/up ← /docs/mid ← /docs/leaf with one
// requirement each and the given upstream source spellings, so boundary
// inference can be exercised without depending on how the root path was
// spelled when discovery ran.
func threeLayerChain(upstreamSources []string) []model.Document {
	return []model.Document{
		docWithXReqmd("/docs/up", &model.XReqmd{DocumentID: "up", Level: "up"},
			req("UP-001", "/docs/up/up.md", map[string]any{}),
		),
		docWithXReqmd("/docs/mid", &model.XReqmd{
			DocumentID: "mid", Level: "mid",
			Upstream: &model.TraceUpstream{Sources: upstreamSources},
		},
			req("MID-001", "/docs/mid/mid.md", map[string]any{"trace": []any{"UP-001"}}),
		),
		docWithXReqmd("/docs/leaf", &model.XReqmd{
			DocumentID: "leaf", Level: "leaf",
			Upstream: &model.TraceUpstream{Sources: []string{"../mid"}},
		},
			req("LEAF-001", "/docs/leaf/leaf.md", map[string]any{"trace": []any{"MID-001"}}),
		),
	}
}

// TestBoundaries_RelativeSourceSpellings pins the regression that made every
// `upstream.sources` entry dead: the raw source string used to be compared
// against the document path, so nothing ever matched and every document was
// treated as a leaf. All spellings that name the same directory must produce
// the same topology.
func TestBoundaries_RelativeSourceSpellings(t *testing.T) {
	for _, src := range []string{"../up", "../up/", "/docs/up", "./../up"} {
		t.Run(src, func(t *testing.T) {
			g, err := graph.New(threeLayerChain([]string{src}), nil)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			g.CheckResults() // populates the boundary caches

			assertDirs(t, "root", rootDirs(g), []string{"/docs/up"})
			assertDirs(t, "leaf", leafDirs(g), []string{"/docs/leaf"})

			// /docs/mid is neither root nor leaf: its requirements must be
			// checked for both edges.
			for _, r := range g.CheckResults() {
				if r.ReqID == "MID-001" {
					t.Errorf("unexpected finding for a correctly traced mid-layer requirement: %+v", r)
				}
			}
		})
	}
}

// TestBoundaries_PathSpellingIndependence checks that a document path spelled
// with "." or a trailing separator, or invoked absolutely, yields the same
// topology: the check output must not depend on how the root was typed.
func TestBoundaries_PathSpellingIndependence(t *testing.T) {
	variants := map[string]string{
		"/docs/up":    "/docs/up",
		"./docs/up/":  "docs/up",
		"/docs//up/.": "/docs/up",
	}
	for spelled, want := range variants {
		t.Run(spelled, func(t *testing.T) {
			docs := threeLayerChainSpelled(spelled)
			g, err := graph.New(docs, nil)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			g.CheckResults()
			assertDirs(t, "root", rootDirs(g), []string{want})
		})
	}
}

// threeLayerChainSpelled is threeLayerChain with the root document's path
// spelled by the caller.
func threeLayerChainSpelled(upSpelling string) []model.Document {
	docs := threeLayerChain([]string{"../up"})
	docs[0].Path = upSpelling
	docs[0].Nodes[0].Source = filepath.Join(upSpelling, "up.md")
	docs[1].XReqmd.Upstream.Sources = []string{filepath.Join(upSpelling, "..", "up")}
	docs[1].Nodes[0].Source = "/docs/mid/mid.md"
	return docs
}

// TestBoundaries_ParityWithExporter locks the single-implementation contract:
// the Pass 2 graph checks and the HTML export must classify every document
// identically, so a boundary can never mean one thing in the report and
// another in the exported page.
func TestBoundaries_ParityWithExporter(t *testing.T) {
	docs := threeLayerChain([]string{"../up"})
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	g.CheckResults()

	roots := make(map[string]bool)
	for _, d := range rootDirs(g) {
		roots[d] = true
	}
	leaves := make(map[string]bool)
	for _, d := range leafDirs(g) {
		leaves[d] = true
	}

	for dir, b := range model.ComputeDocBoundaries(docs) {
		if b.IsRoot != roots[dir] {
			t.Errorf("%s: exporter IsRoot=%v, graph root=%v", dir, b.IsRoot, roots[dir])
		}
		if b.IsLeaf != leaves[dir] {
			t.Errorf("%s: exporter IsLeaf=%v, graph leaf=%v", dir, b.IsLeaf, leaves[dir])
		}
	}
}

// TestNew_DuplicateDocumentID checks that two documents claiming one
// document-id is an ERROR: it silently misroutes every `id/REQ` reference.
func TestNew_DuplicateDocumentID(t *testing.T) {
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/a", &model.XReqmd{DocumentID: "shared", Level: "a"},
			req("A-001", "/docs/a/a.md", map[string]any{"trace": []any{"B-001"}}),
		),
		docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "shared", Level: "b"},
			req("B-001", "/docs/b/b.md", map[string]any{}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var found int
	for _, r := range g.CheckResults() {
		if r.Code != graph.CodeDuplicateDocumentID {
			continue
		}
		found++
		if r.Level != graph.LevelError {
			t.Errorf("duplicate document-id level = %q, want ERROR", r.Level)
		}
		if r.File != filepath.Join("/docs/b", "schema.yaml") {
			t.Errorf("duplicate document-id file = %q, want the second schema", r.File)
		}
	}
	if found != 1 {
		t.Errorf("duplicate-document-id findings = %d, want 1", found)
	}

	// The first definition keeps ownership, so a qualified ref into the first
	// document still resolves (a ref into the second one does not — that is
	// exactly the misrouting the ERROR reports).
	if id, ok := g.ResolveTraceRef("shared/A-001"); !ok || id != "A-001" {
		t.Errorf("ResolveTraceRef = %q, %v; want A-001, true", id, ok)
	}
	if _, ok := g.ResolveTraceRef("shared/B-001"); ok {
		t.Error("shared/B-001 resolved through the colliding document-id")
	}
}

// TestNew_DanglingUpstream checks that an `upstream.sources` entry naming no
// discovered document is reported (a typo silently changes the topology).
func TestNew_DanglingUpstream(t *testing.T) {
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{
			Level:    "sys",
			Upstream: &model.TraceUpstream{Sources: []string{"../02-systm/"}},
		},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var found int
	for _, r := range g.CheckResults() {
		if r.Code != graph.CodeDanglingUpstream {
			continue
		}
		found++
		if r.Level != graph.LevelWarning {
			t.Errorf("dangling-upstream level = %q, want WARNING", r.Level)
		}
	}
	if found != 1 {
		t.Errorf("dangling-upstream findings = %d, want 1", found)
	}
}

// TestCheckResults_EveryFindingHasCode guards the machine-readable contract:
// a finding without a Code cannot be gated on by --strict policies or tooling.
func TestCheckResults_EveryFindingHasCode(t *testing.T) {
	// One document per defect family, so nearly every check fires.
	docs := []model.Document{
		docWithXReqmd("/docs/a", &model.XReqmd{
			DocumentID:           "shared",
			Level:                "a",
			IDPrefix:             "A-",
			MandatoryDisposition: true,
			Upstream:             &model.TraceUpstream{Sources: []string{"../nowhere"}},
		},
			req("A-001", "/docs/a/a.md", map[string]any{
				"trace":       []any{"A-001", "MISSING-001", "shared/A-002"},
				"disposition": "deferred",
			}),
			req("WRONG-PREFIX-1", "/docs/a/a.md", map[string]any{}),
			req("A-002", "/docs/a/a.md", map[string]any{"trace": []any{"A-001"}}),
		),
		docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "shared", Level: "b", IDPrefix: "B-"},
			req("A-001", "/docs/b/b.md", map[string]any{}),
		),
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	results := g.CheckResults()
	if len(results) == 0 {
		t.Fatal("expected findings, got none")
	}
	for _, r := range results {
		if r.Code == "" {
			t.Errorf("finding without a Code: %+v", r)
		}
	}
}

// TestIDPrefixes_SameDocumentSharedPrefix verifies a document split over
// several .md files may use one prefix without tripping the collision rule,
// and that findings stay deterministic across runs.
func TestIDPrefixes_SameDocumentSharedPrefix(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/a", &model.XReqmd{Level: "a", IDPrefix: "A-"},
			req("A-001", "/docs/a/one.md", map[string]any{}),
			req("A-002", "/docs/a/two.md", map[string]any{}),
			req("A-003", "/docs/a/three.md", map[string]any{}),
		),
	}
	for range 5 {
		g, err := graph.New(docs, nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		for _, r := range g.CheckResults() {
			if r.Code == graph.CodeIDPrefix {
				t.Fatalf("unexpected id-prefix finding for a multi-file document: %+v", r)
			}
		}
	}
}

// rootDirs and leafDirs read the graph's boundary inference through the
// per-document summary the exporter and serve use.
func rootDirs(g *graph.Graph) []string { return boundaryDirs(g, true) }
func leafDirs(g *graph.Graph) []string { return boundaryDirs(g, false) }

func boundaryDirs(g *graph.Graph, wantRoot bool) []string {
	var dirs []string
	for i := range g.DocCount() {
		s := g.DocSummary(uint32(i))
		if inSet := s.IsRoot; wantRoot {
			if !inSet {
				continue
			}
		} else if !s.IsLeaf {
			continue
		}
		dirs = append(dirs, s.Dir)
	}
	sort.Strings(dirs)
	return dirs
}

// assertDirs compares a sorted path slice against the expectation.
func assertDirs(t *testing.T, label string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s dirs = %v, want %v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s dirs = %v, want %v", label, got, want)
		}
	}
}

// TestCheckResults_Deterministic checks that two runs over the same documents
// produce byte-identical findings. Every check group walks Go maps, so without
// sorting the reported order (and therefore any golden output a user diffs)
// would change from run to run.
func TestCheckResults_Deterministic(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/a", &model.XReqmd{
			DocumentID: "shared", Level: "a", IDPrefix: "A-",
			MandatoryDisposition: true,
			Upstream:             &model.TraceUpstream{Sources: []string{"../nowhere"}},
		},
			req("A-001", "/docs/a/a.md", map[string]any{
				"trace":       []any{"A-002", "MISSING-001"},
				"disposition": "deferred",
				"version":     2,
			}),
			req("A-002", "/docs/a/a.md", map[string]any{"trace": []any{"A-001~1"}}),
			req("BAD-PREFIX", "/docs/a/a.md", map[string]any{}),
		),
		docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "shared", Level: "b", IDPrefix: "B-"},
			req("A-001", "/docs/b/b.md", map[string]any{}),
		),
	}

	var want []graph.CheckResult
	for run := range 8 {
		g, err := graph.New(docs, nil)
		if err != nil {
			t.Fatalf("run %d: New: %v", run, err)
		}
		got := g.CheckResults()
		if len(got) == 0 {
			t.Fatal("fixture produced no findings")
		}
		if run == 0 {
			want = got
			continue
		}
		if len(got) != len(want) {
			t.Fatalf("run %d: %d findings, want %d", run, len(got), len(want))
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("run %d finding %d = %+v, want %+v", run, i, got[i], want[i])
			}
		}
	}
}
