package graph_test

import (
	"path/filepath"
	"sort"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// threeLayerChain builds /docs/up ← /docs/mid ← /docs/leaf with one
// requirement each and the given upstream tokens for the middle layer.
func threeLayerChain(midUpstream []string) []model.Document {
	return []model.Document{
		docWithXReqmd("/docs/up", &model.XReqmd{DocumentID: "up", Type: "up-goals"},
			req("UP-001", "/docs/up/up.md", map[string]any{}),
		),
		docWithXReqmd("/docs/mid", &model.XReqmd{
			DocumentID: "mid", Type: "mid-requirements",
			Upstream: midUpstream,
		},
			req("MID-001", "/docs/mid/mid.md", map[string]any{"trace": []any{"UP-001"}}),
		),
		docWithXReqmd("/docs/leaf", &model.XReqmd{
			DocumentID: "leaf", Type: "leaf-tests",
			Upstream: []string{"mid"},
		},
			req("LEAF-001", "/docs/leaf/leaf.md", map[string]any{"trace": []any{"MID-001"}}),
		),
	}
}

// TestBoundaries_TokenResolution pins the token-based topology: a document-id
// token and a type token both resolve to the declared upstream document, and
// the same three-layer topology results.
func TestBoundaries_TokenResolution(t *testing.T) {
	for _, token := range []string{"up", "up-goals"} {
		t.Run(token, func(t *testing.T) {
			g, err := graph.New(threeLayerChain([]string{token}), nil)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			g.CheckResults()

			assertDirs(t, "root", rootDirs(g), []string{"/docs/up"})
			assertDirs(t, "leaf", leafDirs(g), []string{"/docs/leaf"})

			for _, r := range g.CheckResults() {
				if r.ReqID == "MID-001" {
					t.Errorf("unexpected finding for a correctly traced mid-layer requirement: %+v", r)
				}
			}
		})
	}
}

// TestBoundaries_PathSpellingIndependence checks that a document path spelled
// with "." or a trailing separator yields the same topology: token resolution
// never looks at paths, so the check output cannot depend on how the path was
// typed.
func TestBoundaries_PathSpellingIndependence(t *testing.T) {
	variants := map[string]string{
		"/docs/up":    "/docs/up",
		"./docs/up/":  "docs/up",
		"/docs//up/.": "/docs/up",
	}
	for spelled, want := range variants {
		t.Run(spelled, func(t *testing.T) {
			docs := threeLayerChain([]string{"up"})
			docs[0].Path = spelled
			docs[0].Nodes[0].Source = filepath.Join(spelled, "up.md")
			g, err := graph.New(docs, nil)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			g.CheckResults()
			assertDirs(t, "root", rootDirs(g), []string{want})
		})
	}
}

// TestBoundaries_SelfEdgeExcluded: a document naming itself upstream is not
// referenced by another distinct document, so it stays a leaf, while the
// non-empty upstream keeps it off the root boundary.
func TestBoundaries_SelfEdgeExcluded(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/solo", &model.XReqmd{
			DocumentID: "solo", Type: "solo-type", Upstream: []string{"solo"},
		},
			req("SOLO-001", "/docs/solo/solo.md", map[string]any{"trace": []any{"SOLO-001"}}),
		),
	}
	b := model.ComputeDocBoundaries(docs)["/docs/solo"]
	if b.IsRoot {
		t.Error("self-edge document must not be a root (upstream is non-empty)")
	}
	if !b.IsLeaf {
		t.Error("self-edge must not make the document non-leaf")
	}
}

// TestBoundaries_UnresolvedTokenNotRoot: an unknown upstream token is a warning
// but still keeps the document off the root boundary.
func TestBoundaries_UnresolvedTokenNotRoot(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{
			DocumentID: "sys", Type: "sys-type", Upstream: []string{"missing"},
		},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{}),
		),
	}
	b := model.ComputeDocBoundaries(docs)["/docs/sys"]
	if b.IsRoot {
		t.Error("unresolved upstream token must not turn the document into a root")
	}
	if !b.IsLeaf {
		t.Error("unreferenced document should be a leaf")
	}
}

// TestBoundaries_ExternalRoot: an external document is a root even when it
// declares upstream tokens.
func TestBoundaries_ExternalRoot(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/ext", &model.XReqmd{
			DocumentID: "ext", Type: "ext-type", External: true, Upstream: []string{"up"},
		}),
		docWithXReqmd("/docs/up", &model.XReqmd{DocumentID: "up", Type: "up-type"}),
	}
	if b := model.ComputeDocBoundaries(docs)["/docs/ext"]; !b.IsRoot {
		t.Error("external document must be a root boundary")
	}
}

// TestBoundaries_TypeTokenMultipleDocs: a type token resolves to every
// document declaring that type, so all of them are referenced by the downstream
// document.
func TestBoundaries_TypeTokenMultipleDocs(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/a", &model.XReqmd{DocumentID: "a", Type: "shared-type"}),
		docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "b", Type: "shared-type"}),
		docWithXReqmd("/docs/c", &model.XReqmd{
			DocumentID: "c", Type: "leaf-type", Upstream: []string{"shared-type"},
		}),
	}
	bounds := model.ComputeDocBoundaries(docs)
	for _, dir := range []string{"/docs/a", "/docs/b"} {
		if bounds[dir].IsLeaf {
			t.Errorf("%s: leaf = true, want false (matched by type token)", dir)
		}
	}
	if !bounds["/docs/c"].IsLeaf {
		t.Error("/docs/c should be leaf")
	}
}

// TestBoundaries_ParityWithExporter locks the single-implementation contract:
// the Pass 2 graph checks and the HTML export must classify every document
// identically, so a boundary can never mean one thing in the report and
// another in the exported page.
func TestBoundaries_ParityWithExporter(t *testing.T) {
	docs := threeLayerChain([]string{"up"})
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
		docWithXReqmd("/docs/a", &model.XReqmd{DocumentID: "shared", Type: "type-a"},
			req("A-001", "/docs/a/a.md", map[string]any{}),
		),
		docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "shared", Type: "type-b"},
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

// TestNew_DocTokenCollision checks that a document-id colliding with a document
// type (same doc or cross-doc) is an ERROR on the declaring document's schema.
func TestNew_DocTokenCollision(t *testing.T) {
	t.Run("cross-doc", func(t *testing.T) {
		g, err := graph.New([]model.Document{
			docWithXReqmd("/docs/a", &model.XReqmd{DocumentID: "shared", Type: "type-a"},
				req("A-001", "/docs/a/a.md", map[string]any{}),
			),
			docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "other", Type: "shared"},
				req("B-001", "/docs/b/b.md", map[string]any{}),
			),
		}, nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		var found int
		for _, r := range g.CheckResults() {
			if r.Code != graph.CodeDocTokenCollision {
				continue
			}
			found++
			if r.Level != graph.LevelError {
				t.Errorf("collision level = %q, want ERROR", r.Level)
			}
			if r.File != filepath.Join("/docs/a", "schema.yaml") {
				t.Errorf("collision file = %q, want /docs/a/schema.yaml", r.File)
			}
			want := `document-id "shared" collides with document type "shared" (document-id and type namespaces must be disjoint)`
			if r.Message != want {
				t.Errorf("collision message = %q, want %q", r.Message, want)
			}
		}
		if found != 1 {
			t.Errorf("doc-token-collision findings = %d, want 1", found)
		}
	})

	t.Run("same-doc", func(t *testing.T) {
		g, err := graph.New([]model.Document{
			docWithXReqmd("/docs/a", &model.XReqmd{DocumentID: "same", Type: "same"},
				req("A-001", "/docs/a/a.md", map[string]any{}),
			),
		}, nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		var found int
		for _, r := range g.CheckResults() {
			if r.Code == graph.CodeDocTokenCollision {
				found++
			}
		}
		if found != 1 {
			t.Errorf("same-doc collision findings = %d, want 1", found)
		}
	})
}

// TestNew_UnknownUpstream checks that an upstream token naming no declared
// document-id or type is reported as a WARNING.
func TestNew_UnknownUpstream(t *testing.T) {
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{DocumentID: "sys", Type: "sys-type", Upstream: []string{"typo-token"}},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var found int
	for _, r := range g.CheckResults() {
		if r.Code != graph.CodeUnknownUpstream {
			continue
		}
		found++
		if r.Level != graph.LevelWarning {
			t.Errorf("unknown-upstream level = %q, want WARNING", r.Level)
		}
	}
	if found != 1 {
		t.Errorf("unknown-upstream findings = %d, want 1", found)
	}
}

// TestUndeclaredUpstream checks outbound upstream enforcement: a cross-document
// trace edge must target a document matched by the source document's upstream
// tokens. Same-document traces are always allowed, omitted/empty upstream is
// strict, type tokens cover every document of that type, and suppression works.
func TestUndeclaredUpstream(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{DocumentID: "sys", Type: "system-requirements"},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{}),
		),
		docWithXReqmd("/docs/sw", &model.XReqmd{
			DocumentID: "sw", Type: "software-requirements", Upstream: []string{"system-requirements"},
		},
			req("SW-001", "/docs/sw/sw.md", map[string]any{"trace": []any{"SYS-001"}}),
			req("SW-002", "/docs/sw/sw.md", map[string]any{"trace": []any{"SW-001"}}),
			req("SW-003", "/docs/sw/sw.md", map[string]any{"trace": []any{"MISSING-DOC"}}),
		),
		docWithXReqmd("/docs/other", &model.XReqmd{DocumentID: "other", Type: "other-type"},
			req("OTH-001", "/docs/other/other.md", map[string]any{}),
		),
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var got []graph.CheckResult
	for _, r := range g.CheckResults() {
		if r.Code == graph.CodeUndeclaredUpstream {
			got = append(got, r)
		}
	}
	// SW-001 traces into the type-matched system document (allowed); SW-002 is
	// same-document (allowed); SW-003 is a broken ref, not an upstream
	// violation. So no undeclared-upstream finding should fire.
	if len(got) != 0 {
		t.Errorf("unexpected undeclared-upstream findings: %+v", got)
	}

	// Now trace across documents into an undeclared target.
	docs[1].Nodes[0].Attrs["trace"] = []any{"SYS-001", "other/OTH-001"}
	// Document-id qualified refs need OTH-001 in document other; add another
	// requirement tracing there by bare ID.
	docs[1].Nodes = append(docs[1].Nodes, req("SW-004", "/docs/sw/sw.md", map[string]any{"trace": []any{"OTH-001"}}))
	g, err = graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got = nil
	for _, r := range g.CheckResults() {
		if r.Code == graph.CodeUndeclaredUpstream {
			got = append(got, r)
		}
	}
	if len(got) != 2 {
		t.Fatalf("undeclared-upstream findings = %d (%+v), want 2 (SW-001 and SW-004)", len(got), got)
	}
	for _, r := range got {
		if r.Level != graph.LevelError {
			t.Errorf("undeclared-upstream level = %q, want ERROR", r.Level)
		}
	}

	// reqmd-suppress: [undeclared-upstream] silences the source requirement.
	docs[1].Nodes[3].Suppressions = []string{"undeclared-upstream"}
	g, err = graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got = nil
	for _, r := range g.CheckResults() {
		if r.Code == graph.CodeUndeclaredUpstream {
			got = append(got, r)
		}
	}
	if len(got) != 1 || got[0].ReqID != "SW-001" {
		t.Errorf("suppressed findings = %+v, want only SW-001", got)
	}

	// Omitted upstream is strict: a fresh document with no upstream tokens may
	// not trace to another document at all.
	strict := []model.Document{
		docWithXReqmd("/docs/a", &model.XReqmd{DocumentID: "a-doc", Type: "a-type"},
			req("A-001", "/docs/a/a.md", map[string]any{}),
		),
		docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "b-doc", Type: "b-type"},
			req("B-001", "/docs/b/b.md", map[string]any{"trace": []any{"A-001"}}),
		),
	}
	g, err = graph.New(strict, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got = nil
	for _, r := range g.CheckResults() {
		if r.Code == graph.CodeUndeclaredUpstream {
			got = append(got, r)
		}
	}
	if len(got) != 1 || got[0].ReqID != "B-001" {
		t.Errorf("strict upstream findings = %+v, want one on B-001", got)
	}
}

// TestCheckResults_EveryFindingHasCode guards the machine-readable contract:
// a finding without a Code cannot be gated on by --strict policies or tooling.
func TestCheckResults_EveryFindingHasCode(t *testing.T) {
	// One document per defect family, so nearly every check fires.
	docs := []model.Document{
		docWithXReqmd("/docs/a", &model.XReqmd{
			DocumentID:           "shared",
			Type:                 "type-a",
			IDPrefix:             "A-",
			MandatoryDisposition: true,
			Upstream:             []string{"nowhere"},
		},
			req("A-001", "/docs/a/a.md", map[string]any{
				"trace":       []any{"A-001", "MISSING-001", "shared/A-002"},
				"disposition": "deferred",
			}),
			req("WRONG-PREFIX-1", "/docs/a/a.md", map[string]any{}),
			req("A-002", "/docs/a/a.md", map[string]any{"trace": []any{"A-001"}}),
		),
		docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "shared", Type: "type-b", IDPrefix: "B-"},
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
		docWithXReqmd("/docs/a", &model.XReqmd{Type: "type-a", IDPrefix: "A-"},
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
			DocumentID: "shared", Type: "type-a", IDPrefix: "A-",
			MandatoryDisposition: true,
			Upstream:             []string{"nowhere"},
		},
			req("A-001", "/docs/a/a.md", map[string]any{
				"trace":       []any{"A-002", "MISSING-001"},
				"disposition": "deferred",
				"version":     2,
			}),
			req("A-002", "/docs/a/a.md", map[string]any{"trace": []any{"A-001~1"}}),
			req("BAD-PREFIX", "/docs/a/a.md", map[string]any{}),
		),
		docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "shared", Type: "type-b", IDPrefix: "B-"},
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
