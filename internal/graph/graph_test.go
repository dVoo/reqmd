package graph_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/schema"
)

// ---------------------------------------------------------------------------
// Helper factories
// ---------------------------------------------------------------------------

func req(id string, source string, attrs map[string]any) *model.Node {
	return &model.Node{
		Kind:   model.KindRequirement,
		ID:     id,
		Source: source,
		Attrs:  attrs,
	}
}

func doc(path string, reqs ...*model.Node) model.Document {
	return model.Document{
		Path: path,
		Schema: map[string]any{
			"$id":   path + "/schema.yaml",
			"title": "Test",
		},
		Nodes:  reqs,
		XReqmd: &model.XReqmd{Level: "test"},
	}
}

// nodeCount is the graph's requirement count in its dense (uint32) form.
func nodeCount(g *graph.Graph) int { return int(g.NodeCount32()) }

// upstreamIDs returns the requirement IDs a requirement's outbound edges point
// at, i.e. the adjacency the dense query surface exposes.
func upstreamIDs(g *graph.Graph, id string) []string {
	slot, ok := g.LookupID(id)
	if !ok {
		return nil
	}
	return edgeIDs(g.Outbound(slot))
}

// downstreamIDs returns the requirement IDs that trace to a requirement.
func downstreamIDs(g *graph.Graph, id string) []string {
	slot, ok := g.LookupID(id)
	if !ok {
		return nil
	}
	return edgeIDs(g.Inbound(slot))
}

// docWithXReqmd creates a document with a custom XReqmd configuration.
func docWithXReqmd(path string, xr *model.XReqmd, reqs ...*model.Node) model.Document {
	return model.Document{
		Path: path,
		Schema: map[string]any{
			"$id":   path + "/schema.yaml",
			"title": "Test",
		},
		Nodes:  reqs,
		XReqmd: xr,
	}
}

// ---------------------------------------------------------------------------
// 1. Empty docs
// ---------------------------------------------------------------------------

func TestNew_EmptyDocs(t *testing.T) {
	g, err := graph.New(nil, nil)
	if err != nil {
		t.Fatalf("New(nil, nil) returned error: %v", err)
	}
	if got := nodeCount(g); got != 0 {
		t.Errorf("nodeCount = %d, want 0", got)
	}
	got := g.CheckResults()
	if len(got) != 0 {
		t.Errorf("CheckResults = %v, want empty", got)
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func TestNew_SingleDocNoTraces(t *testing.T) {
	// A single doc with no upstream is inferred as a root boundary.
	// All requirements in it get orphan suppressed (they're at the top of the V-model).
	// But they still get missing-downstream warnings unless the doc is also a leaf.
	// A doc that has no upstream AND isn't referenced by anyone else is both root and leaf.
	g, err := graph.New([]model.Document{
		doc("/docs/login",
			req("REQ-001", "/docs/login/login.md", map[string]any{
				"title": "Login",
				"asil":  "B",
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if got := nodeCount(g); got != 1 {
		t.Errorf("nodeCount = %d, want 1", got)
	}

	// Single doc with no upstream sources:
	//   → root boundary inferred → orphan suppressed
	//   → not referenced by anyone → leaf boundary inferred → missing-downstream suppressed
	// Result: no warnings at all.
	results := g.CheckResults()
	for _, r := range results {
		t.Errorf("unexpected check result: %v", r)
	}
}

// ---------------------------------------------------------------------------
// 3. Valid trace — two requirements, one traces to the other
// ---------------------------------------------------------------------------

func TestNew_ValidTrace(t *testing.T) {
	g, err := graph.New([]model.Document{
		doc("/docs/ivi",
			req("IVI-FUN-001", "/docs/ivi/ivi-startup.md", map[string]any{
				"title": "Startup animation",
				"trace": []any{"IVI-FUN-002"},
			}),
			req("IVI-FUN-002", "/docs/ivi/ivi-startup.md", map[string]any{
				"title": "Splash screen",
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if got := nodeCount(g); got != 2 {
		t.Errorf("nodeCount = %d, want 2", got)
	}

	results := g.CheckResults()

	// No broken refs (all trace targets exist)
	var brokenRefs int
	for _, r := range results {
		if r.Level == "WARNING" && r.Message != "untraced: no downstream reference" && r.Message != "no upstream reference" {
			brokenRefs++
		}
	}
	if brokenRefs != 0 {
		t.Errorf("broken refs = %d, want 0", brokenRefs)
	}

	// No circular
	for _, r := range results {
		if r.Level == "ERROR" {
			t.Errorf("unexpected ERROR: %+v", r)
		}
	}

	// Single doc with no upstream sources → root boundary → orphan suppressed
	// Single doc → not referenced by anyone else → leaf boundary → missing-downstream suppressed
	// So no warnings expected at all.
	var orphans, missing int
	for _, r := range results {
		switch r.Message {
		case "untraced: no downstream reference":
			orphans++
		case "no upstream reference":
			missing++
		}
	}
	if orphans != 0 {
		t.Errorf("orphans = %d, want 0 (root boundary suppresses)", orphans)
	}
	if missing != 0 {
		t.Errorf("missing downstream = %d, want 0 (leaf boundary suppresses)", missing)
	}

	// Neighbours, read through the dense query surface.
	up := upstreamIDs(g, "IVI-FUN-001")
	if len(up) != 1 || up[0] != "IVI-FUN-002" {
		t.Errorf("IVI-FUN-001 upstream = %v, want [IVI-FUN-002]", up)
	}
	down := downstreamIDs(g, "IVI-FUN-001")
	if len(down) != 0 {
		t.Errorf("IVI-FUN-001 downstream = %v, want empty", down)
	}
}

// ---------------------------------------------------------------------------
// 4. Dangling trace — one req traces to a non-existent ID
// ---------------------------------------------------------------------------

func TestNew_DanglingTrace(t *testing.T) {
	g, err := graph.New([]model.Document{
		doc("/docs/ivi",
			req("IVI-FUN-001", "/docs/ivi/ivi-startup.md", map[string]any{
				"title": "Startup",
				"trace": []any{"DOES-NOT-EXIST"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if got := nodeCount(g); got != 1 {
		t.Errorf("nodeCount = %d, want 1", got)
	}

	cr := g.CheckResults()

	// Filter for broken refs
	var dl []graph.CheckResult
	for _, r := range cr {
		if strings.Contains(r.Message, "broken reference") {
			dl = append(dl, r)
		}
	}
	if len(dl) != 1 {
		t.Fatalf("broken refs count = %d, want 1", len(dl))
	}
	if dl[0].Level != "WARNING" {
		t.Errorf("level = %q, want WARNING", dl[0].Level)
	}
	if dl[0].ReqID != "IVI-FUN-001" {
		t.Errorf("ReqID = %q, want IVI-FUN-001", dl[0].ReqID)
	}
	if dl[0].File != "/docs/ivi/ivi-startup.md" {
		t.Errorf("File = %q, want /docs/ivi/ivi-startup.md", dl[0].File)
	}
	if !regexp.MustCompile(`broken reference.*DOES-NOT-EXIST`).MatchString(dl[0].Message) {
		t.Errorf("Message = %q, want broken reference referencing DOES-NOT-EXIST", dl[0].Message)
	}
}

// ---------------------------------------------------------------------------
// 5. Circular trace — A→B→C→A
// ---------------------------------------------------------------------------

func TestNew_CircularTrace(t *testing.T) {
	g, err := graph.New([]model.Document{
		doc("/docs/circ",
			req("A", "/docs/circ/a.md", map[string]any{
				"trace": []any{"B"},
			}),
			req("B", "/docs/circ/b.md", map[string]any{
				"trace": []any{"C"},
			}),
			req("C", "/docs/circ/c.md", map[string]any{
				"trace": []any{"A"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if got := nodeCount(g); got != 3 {
		t.Errorf("nodeCount = %d, want 3", got)
	}

	results := g.CheckResults()
	var circularErrors int
	for _, r := range results {
		if r.Level == "ERROR" && strings.Contains(r.Message, "circular dependency") {
			circularErrors++
		}
	}
	if circularErrors == 0 {
		t.Fatal("expected at least one circular ERROR, got none")
	}
}

// ---------------------------------------------------------------------------
// 6. Orphan detection — A→B means A has no incoming → orphan
// ---------------------------------------------------------------------------

func TestNew_OrphanDetection(t *testing.T) {
	g, err := graph.New([]model.Document{
		doc("/docs/sys",
			req("A", "/docs/sys/a.md", map[string]any{
				"trace": []any{"B"},
			}),
			req("B", "/docs/sys/b.md", map[string]any{}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	results := g.CheckResults()
	var orphanIDs []string
	for _, r := range results {
		if r.Message == "untraced: no downstream reference" {
			orphanIDs = append(orphanIDs, r.ReqID)
		}
	}

	// Single doc with no upstream → inferred as root boundary → orphan suppressed for all.
	// So actually no orphan warnings expected.
	if len(orphanIDs) != 0 {
		t.Errorf("orphan count = %d, want 0 (root boundary suppresses), got %v", len(orphanIDs), orphanIDs)
	}
}

// ---------------------------------------------------------------------------
// 7. Orphan suppression via directory boundary (no upstream sources)
// ---------------------------------------------------------------------------

// TestNew_LeafBoundarySuppressesUntraced closes the gap left when the leaf rule
// was added to the check: a requirement at the bottom of the V has no possible
// downstream tracer, so generic untraced must stay silent there.
func TestNew_LeafBoundarySuppressesUntraced(t *testing.T) {
	root := docWithXReqmd("/docs/root", &model.XReqmd{Level: "root"},
		req("ROOT", "/docs/root/root.md", map[string]any{"trace": []any{"MID"}}),
	)
	mid := docWithXReqmd("/docs/mid", &model.XReqmd{
		Level:    "mid",
		Upstream: &model.TraceUpstream{Sources: []string{"/docs/root"}},
	},
		req("MID", "/docs/mid/mid.md", map[string]any{"trace": []any{"LEAF"}}),
	)
	leaf := docWithXReqmd("/docs/leaf", &model.XReqmd{
		Level:    "leaf",
		Upstream: &model.TraceUpstream{Sources: []string{"/docs/mid"}},
	},
		req("LEAF", "/docs/leaf/leaf.md", map[string]any{}),
	)

	g, err := graph.New([]model.Document{root, mid, leaf}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, r := range g.CheckResults() {
		if r.Message == "untraced: no downstream reference" {
			t.Errorf("leaf-boundary requirement warned as untraced: %v", r)
		}
	}
}

func TestNew_RootBoundarySuppressesOrphan(t *testing.T) {
	// Two docs: root doc (no upstream) and child doc (traces to root).
	// Root doc's requirements should not get orphan warnings.
	rootDoc := docWithXReqmd("/docs/root", &model.XReqmd{Level: "root"},
		req("ROOT", "/docs/root/root.md", map[string]any{
			"trace": []any{"CHILD"},
		}),
	)
	childDoc := docWithXReqmd("/docs/child", &model.XReqmd{
		Level:    "child",
		Upstream: &model.TraceUpstream{Sources: []string{"/docs/root"}},
	},
		req("CHILD", "/docs/child/child.md", map[string]any{}),
	)

	g, err := graph.New([]model.Document{rootDoc, childDoc}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	results := g.CheckResults()
	var orphans, missing int
	for _, r := range results {
		switch r.Message {
		case "untraced: no downstream reference":
			orphans++
		case "no upstream reference":
			missing++
		}
	}
	// ROOT is in a root boundary dir → orphan suppressed, and it has no
	// upstream to trace to, so no no-downstream warning either.
	// CHILD is traced to by ROOT → not untraced. Its document declares an
	// upstream source but the requirement declares no trace → exactly one
	// no-downstream warning.
	if orphans != 0 {
		t.Errorf("orphans = %d, want 0 (root boundary suppresses)", orphans)
	}
	// CHILD has no outgoing trace although its document has an upstream.
	if missing != 1 {
		t.Errorf("missing downstream = %d, want 1 (CHILD declares no trace), got results: %v", missing, results)
	}
}

// ---------------------------------------------------------------------------
// 8. Orphan and missing-downstream when NOT in a boundary directory
// ---------------------------------------------------------------------------

func TestNew_NonBoundaryOrphanAndMissing(t *testing.T) {
	// Middle doc in a 3-layer chain should NOT be a boundary.
	// Requirements in it without connections should get warnings.
	upDoc := docWithXReqmd("/docs/up", &model.XReqmd{Level: "up"},
		req("UP-001", "/docs/up/up.md", map[string]any{}),
	)
	midDoc := docWithXReqmd("/docs/mid", &model.XReqmd{
		Level:    "mid",
		Upstream: &model.TraceUpstream{Sources: []string{"../up"}},
	},
		req("MID-001", "/docs/mid/mid.md", map[string]any{
			"trace": []any{"UP-001"},
		}),
		// MID-002 declares nothing: its document has an upstream source, so
		// it must trace somewhere, and nothing traces to it either.
		req("MID-002", "/docs/mid/mid.md", map[string]any{}),
	)
	leafDoc := docWithXReqmd("/docs/leaf", &model.XReqmd{
		Level:    "leaf",
		Upstream: &model.TraceUpstream{Sources: []string{"../mid"}},
	},
		req("LEAF-001", "/docs/leaf/leaf.md", map[string]any{
			"trace": []any{"MID-001"},
		}),
	)

	g, err := graph.New([]model.Document{upDoc, midDoc, leafDoc}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	results := g.CheckResults()
	var orphans, missing int
	for _, r := range results {
		switch r.Message {
		case "untraced: no downstream reference":
			orphans++
		case "no upstream reference":
			missing++
		}
	}
	// UP-001 sits in a root document: no upstream to trace to, so no
	// no-downstream warning; MID-001 traces to it, so it is not untraced.
	// MID-001 is traced to by LEAF-001 and traces to UP-001: clean.
	// MID-002 has neither an inbound nor an outbound edge and lives in a
	// middle layer: exactly one untraced and one no-upstream warning.
	// LEAF-001 traces to MID-001: clean.
	if orphans != 1 {
		t.Errorf("orphans = %d, want 1 (MID-002 is untraced), got results: %v", orphans, results)
	}
	if missing != 1 {
		t.Errorf("missing downstream = %d, want 1 (MID-002 declares no trace), got results: %v", missing, results)
	}
}

// ---------------------------------------------------------------------------
// 9. Orphan suppression via disposition (no root boundary, but disposition set)
// ---------------------------------------------------------------------------

func TestNew_DispositionSuppressesOrphan(t *testing.T) {
	g, err := graph.New([]model.Document{
		doc("/docs/sys",
			req("A", "/docs/sys/a.md", map[string]any{
				"disposition": "deferred",
				"trace":       []any{"B"},
			}),
			req("B", "/docs/sys/b.md", map[string]any{}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	results := g.CheckResults()
	var orphans, missingDispo int
	for _, r := range results {
		switch r.Message {
		case "untraced: no downstream reference":
			orphans++
		case "no upstream reference":
			missingDispo++
		}
	}
	// A has disposition set → no orphan WARNING even though no incoming (also root boundary suppresses)
	// B has no outgoing, but B is in a leaf boundary dir (not referenced by others) → missing-downstream suppressed
	if orphans != 0 {
		t.Errorf("orphans = %d, want 0 (disposition + root boundary suppresses)", orphans)
	}
	// Actually both are in the same single doc with no upstream → root boundary; and it's not referenced → leaf boundary
	// So missing-downstream is also suppressed. But B has no disposition...
	// The boundary inference means: if the doc IS a leaf, ALL its requirements get missing-downstream suppressed.
	// So 0 missing-downstream warnings.
	if missingDispo != 0 {
		t.Errorf("missing downstream = %d, want 0 (leaf boundary suppresses)", missingDispo)
	}
}

// ---------------------------------------------------------------------------
// 10. Disposition without rationale — deferred/rejected with no rationale
// ---------------------------------------------------------------------------

func TestNew_DispositionWithoutRationale(t *testing.T) {
	g, err := graph.New([]model.Document{
		doc("/docs/sys",
			req("A", "/docs/sys/a.md", map[string]any{
				"disposition": "deferred",
			}),
			req("B", "/docs/sys/b.md", map[string]any{
				"disposition":        "rejected",
				"disposition-reason": "Rejected per review 2025-01-15.",
			}),
			req("C", "/docs/sys/c.md", map[string]any{
				"disposition": "implemented",
			}),
			req("D", "/docs/sys/d.md", map[string]any{
				"disposition": "rejected",
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	results := g.CheckResults()
	var dispWarnings []string
	for _, r := range results {
		if r.Level == "WARNING" && r.Message != "untraced: no downstream reference" && r.Message != "no upstream reference" {
			dispWarnings = append(dispWarnings, r.ReqID)
		}
	}

	// A: deferred, no rationale → WARNING
	// B: rejected, has rationale  → no WARNING
	// C: implemented, no rationale → no WARNING (implemented doesn't need rationale)
	// D: rejected, no rationale   → WARNING
	if len(dispWarnings) != 2 {
		t.Fatalf("disposition rationale warnings = %v, want [A, D]", dispWarnings)
	}
	got := make(map[string]bool)
	for _, id := range dispWarnings {
		got[id] = true
	}
	if !got["A"] {
		t.Error("missing warning for A (deferred, no rationale)")
	}
	if !got["D"] {
		t.Error("missing warning for D (rejected, no rationale)")
	}
}

// ---------------------------------------------------------------------------
// 11. `needs` attribute — explicit coverage expectations
// ---------------------------------------------------------------------------

func TestNew_NeedsCoverageSatisfied(t *testing.T) {
	// Top-level stakeholder requirement declares needs: [system, software] —
	// both documents are present and contain requirements that trace to it.
	stkDoc := docWithXReqmd("/docs/stakeholder", &model.XReqmd{
		Level:      "stakeholder-needs",
		DocumentID: "stakeholder",
		IDPrefix:   "STK-",
	},
		req("STK-001", "/docs/stakeholder/needs.md", map[string]any{
			"requires-trace-from": []any{"system", "software"},
		}),
	)
	sysDoc := docWithXReqmd("/docs/system", &model.XReqmd{
		Level:      "system-requirements",
		DocumentID: "system",
		Upstream: &model.TraceUpstream{
			Sources: []string{"/docs/stakeholder"},
		},
		IDPrefix: "SYS-",
	},
		req("SYS-001", "/docs/system/features.md", map[string]any{
			"trace": []any{"stakeholder/STK-001"},
		}),
	)
	swDoc := docWithXReqmd("/docs/software", &model.XReqmd{
		Level:      "software-requirements",
		DocumentID: "software",
		Upstream: &model.TraceUpstream{
			Sources: []string{"/docs/system"},
		},
		IDPrefix: "SW-",
	},
		req("SW-001", "/docs/software/components.md", map[string]any{
			"trace": []any{"stakeholder/STK-001"},
		}),
	)

	g, err := graph.New([]model.Document{stkDoc, sysDoc, swDoc}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	cr := g.CheckResults()
	for _, r := range cr {
		if strings.Contains(r.Message, "no upstream trace") || strings.Contains(r.Message, "unknown coverage source") {
			t.Errorf("unexpected coverage warning: %+v", r)
		}
	}
}

func TestNew_NeedsCoverageMissing(t *testing.T) {
	// STK-001 declares needs: [system] but no requirement from the
	// system document traces to it → WARNING.
	stkDoc := docWithXReqmd("/docs/stakeholder", &model.XReqmd{
		Level:      "stakeholder-needs",
		DocumentID: "stakeholder",
		IDPrefix:   "STK-",
	},
		req("STK-001", "/docs/stakeholder/needs.md", map[string]any{
			"requires-trace-from": []any{"system"},
		}),
	)
	// system doc exists but does NOT trace to STK-001.
	sysDoc := docWithXReqmd("/docs/system", &model.XReqmd{
		Level:      "system-requirements",
		DocumentID: "system",
		IDPrefix:   "SYS-",
	},
		req("SYS-001", "/docs/system/features.md", map[string]any{
			"title": "Unrelated",
		}),
	)

	g, err := graph.New([]model.Document{stkDoc, sysDoc}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	cr := g.CheckResults()
	var missing int
	for _, r := range cr {
		if r.Message == "no upstream trace: no approved requirement from \"system\" traces to this item" {
			missing++
		}
	}
	if missing != 1 {
		t.Errorf("no upstream trace warnings = %d, want 1; results: %v", missing, cr)
	}
}

func TestNew_NeedsCoverageUnknownTarget(t *testing.T) {
	// STK-001 declares needs: [nonexistent] — neither a document-id nor a level.
	stkDoc := docWithXReqmd("/docs/stakeholder", &model.XReqmd{
		Level:      "stakeholder-needs",
		DocumentID: "stakeholder",
		IDPrefix:   "STK-",
	},
		req("STK-001", "/docs/stakeholder/needs.md", map[string]any{
			"requires-trace-from": []any{"nonexistent"},
		}),
	)
	g, err := graph.New([]model.Document{stkDoc}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	cr := g.CheckResults()
	var unknown int
	for _, r := range cr {
		if r.Message == "unknown coverage source: \"nonexistent\"" {
			unknown++
		}
	}
	if unknown != 1 {
		t.Errorf("unknown coverage warnings = %d, want 1; results: %v", unknown, cr)
	}
}

func TestNew_NeedsEmptySaysNoCoverageExpected(t *testing.T) {
	// STK-001 declares needs: [] (explicitly empty) — no coverage warning,
	// even when the document has no downstream requirements.
	stkDoc := docWithXReqmd("/docs/stakeholder", &model.XReqmd{
		Level:      "stakeholder-needs",
		DocumentID: "stakeholder",
		IDPrefix:   "STK-",
	},
		req("STK-001", "/docs/stakeholder/needs.md", map[string]any{
			"requires-trace-from": []any{},
		}),
	)
	g, err := graph.New([]model.Document{stkDoc}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	cr := g.CheckResults()
	for _, r := range cr {
		if r.Message == "untraced: no downstream reference" {
			t.Errorf("explicit empty needs: [] should suppress generic orphan: %+v", r)
		}
	}
}

func TestNew_NeedsSuppressesGenericOrphan(t *testing.T) {
	// STK-001 declares needs: [system], which IS satisfied (system doc has
	// a req that traces to STK-001). The generic orphan check should NOT
	// fire because the needs check covers it.
	stkDoc := docWithXReqmd("/docs/stakeholder", &model.XReqmd{
		Level:      "stakeholder-needs",
		DocumentID: "stakeholder",
		IDPrefix:   "STK-",
	},
		req("STK-001", "/docs/stakeholder/needs.md", map[string]any{
			"requires-trace-from": []any{"system"},
		}),
	)
	sysDoc := docWithXReqmd("/docs/system", &model.XReqmd{
		Level:      "system-requirements",
		DocumentID: "system",
		IDPrefix:   "SYS-",
	},
		req("SYS-001", "/docs/system/features.md", map[string]any{
			"trace": []any{"stakeholder/STK-001"},
		}),
	)
	g, err := graph.New([]model.Document{stkDoc, sysDoc}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	cr := g.CheckResults()
	for _, r := range cr {
		if r.Message == "untraced: no downstream reference" {
			t.Errorf("satisfied needs should suppress generic orphan: %+v", r)
		}
	}
}

// ---------------------------------------------------------------------------
// x-reqmd.requires-trace-from document default (SYS-FMT-003)
// ---------------------------------------------------------------------------

func TestXReqmdDefault_InheritedAndSatisfied(t *testing.T) {
	// STK-001 does not declare requires-trace-from; the stakeholder
	// document's default [system] is inherited and satisfied by SYS-001.
	stkDoc := docWithXReqmd("/docs/stk", &model.XReqmd{
		Level:             "stakeholder-needs",
		DocumentID:        "stakeholder",
		RequiresTraceFrom: []string{"system"},
	},
		req("STK-001", "/docs/stk/needs.md", map[string]any{}),
	)
	sysDoc := docWithXReqmd("/docs/sys", &model.XReqmd{
		Level:      "system-requirements",
		DocumentID: "system",
	},
		req("SYS-001", "/docs/sys/features.md", map[string]any{
			"trace": []any{"stakeholder/STK-001"},
		}),
	)
	g, err := graph.New([]model.Document{stkDoc, sysDoc}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if w := filterByMessage(g.CheckResults(), "no upstream trace"); len(w) != 0 {
		t.Errorf("inherited default should be satisfied, got warnings: %v", w)
	}
}

func TestXReqmdDefault_InheritedMissingCoverageWarns(t *testing.T) {
	// Two requirements inherit the [system] default; the system doc does
	// not trace to either, so both report missing coverage.
	stkDoc := docWithXReqmd("/docs/stk", &model.XReqmd{
		Level:             "stakeholder-needs",
		DocumentID:        "stakeholder",
		RequiresTraceFrom: []string{"system"},
	},
		req("STK-001", "/docs/stk/needs.md", map[string]any{}),
		req("STK-002", "/docs/stk/needs.md", map[string]any{}),
	)
	sysDoc := docWithXReqmd("/docs/sys", &model.XReqmd{
		Level:      "system-requirements",
		DocumentID: "system",
	},
		req("SYS-001", "/docs/sys/features.md", map[string]any{}),
	)
	g, err := graph.New([]model.Document{stkDoc, sysDoc}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	w := filterByMessage(g.CheckResults(), `no upstream trace: no approved requirement from "system" traces to this item`)
	if len(w) != 2 {
		t.Errorf("missing-coverage warnings = %d, want 2 (one per inheriting requirement); results: %v", len(w), g.CheckResults())
	}
}

// TestSuppress_UsesFindingCode pins that a finding's own machine code is its
// suppression name. The coverage check used to compare against the internal
// "requires-trace-from-coverage" name, so the documented
// `reqmd-suppress: [missing-coverage]` silently did nothing.
func TestSuppress_UsesFindingCode(t *testing.T) {
	// explicitCoverageFixture: STK-001 expects coverage from "system", which
	// never traces to it -> exactly one missing-coverage finding.
	explicitCoverage := func(suppress ...string) *graph.Graph {
		stkDoc := docWithXReqmd("/docs/stk", &model.XReqmd{
			Level:             "stakeholder-needs",
			DocumentID:        "stakeholder",
			RequiresTraceFrom: []string{"system"},
		}, req("STK-001", "/docs/stk/needs.md", map[string]any{}))
		sysDoc := docWithXReqmd("/docs/sys", &model.XReqmd{
			Level:      "system-requirements",
			DocumentID: "system",
		}, req("SYS-001", "/docs/sys/features.md", map[string]any{}))
		stkDoc.Nodes[0].Suppressions = suppress
		g, err := graph.New([]model.Document{stkDoc, sysDoc}, nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		return g
	}

	// genericCoverageFixture: MID has no inbound and no outbound trace, sits
	// in neither a root nor a leaf boundary, so it reports untraced AND
	// no-downstream.
	genericCoverage := func(suppress ...string) *graph.Graph {
		root := docWithXReqmd("/docs/root", &model.XReqmd{Level: "root"},
			req("ROOT", "/docs/root/root.md", map[string]any{}))
		mid := docWithXReqmd("/docs/mid", &model.XReqmd{
			Level:    "mid",
			Upstream: &model.TraceUpstream{Sources: []string{"/docs/root"}},
		}, req("MID", "/docs/mid/mid.md", map[string]any{}))
		leaf := docWithXReqmd("/docs/leaf", &model.XReqmd{
			Level:    "leaf",
			Upstream: &model.TraceUpstream{Sources: []string{"/docs/mid"}},
		}, req("LEAF", "/docs/leaf/leaf.md", map[string]any{}))
		mid.Nodes[0].Suppressions = suppress
		g, err := graph.New([]model.Document{root, mid, leaf}, nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		return g
	}

	cases := []struct {
		name    string
		build   func(...string) *graph.Graph
		id      string
		suppres []string
		present []string
		absent  []string
	}{
		{
			name: "missing-coverage suppressed", build: explicitCoverage, id: "STK-001",
			suppres: []string{"missing-coverage"}, absent: []string{"missing-coverage"},
		},
		{
			name: "unrelated code leaves missing-coverage", build: explicitCoverage, id: "STK-001",
			suppres: []string{"version-pin"}, present: []string{"missing-coverage"},
		},
		{
			name: "untraced suppressed", build: genericCoverage, id: "MID",
			suppres: []string{"untraced"}, absent: []string{"untraced"}, present: []string{"no-downstream"},
		},
		{
			name: "no-downstream suppressed", build: genericCoverage, id: "MID",
			suppres: []string{"no-downstream"}, absent: []string{"no-downstream"}, present: []string{"untraced"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := map[string]bool{}
			for _, r := range tc.build(tc.suppres...).CheckResults() {
				if r.ReqID == tc.id {
					got[r.Code] = true
				}
			}
			for _, code := range tc.present {
				if !got[code] {
					t.Errorf("%s: finding %q missing, want present", tc.id, code)
				}
			}
			for _, code := range tc.absent {
				if got[code] {
					t.Errorf("%s: finding %q present, want suppressed", tc.id, code)
				}
			}
		})
	}
}

func TestXReqmdDefault_EmptyDefaultOptsOutDocument(t *testing.T) {
	// An empty document default means every requirement in the document
	// expects no downstream coverage: neither coverage warnings nor the
	// generic boundary fallback fire, even with no inbound/outbound.
	stkDoc := docWithXReqmd("/docs/stk", &model.XReqmd{
		Level:             "stakeholder-needs",
		DocumentID:        "stakeholder",
		RequiresTraceFrom: []string{},
	},
		req("STK-001", "/docs/stk/needs.md", map[string]any{}),
		req("STK-002", "/docs/stk/needs.md", map[string]any{}),
	)
	g, err := graph.New([]model.Document{stkDoc}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	res := g.CheckResults()
	if w := filterByMessage(res, "no upstream trace"); len(w) != 0 {
		t.Errorf("empty default should suppress coverage warnings: %v", w)
	}
	if w := filterByMessage(res, "untraced"); len(w) != 0 {
		t.Errorf("empty default should suppress generic untraced: %v", w)
	}
	if w := filterByMessage(res, "no upstream reference"); len(w) != 0 {
		t.Errorf("empty default should suppress generic no-downstream: %v", w)
	}
}

func TestXReqmdDefault_RequirementEmptyOverridesDefault(t *testing.T) {
	// STK-002 declares requires-trace-from: [] — it opts out of the [system]
	// document default. Only STK-001 (which inherits) reports missing coverage.
	stkDoc := docWithXReqmd("/docs/stk", &model.XReqmd{
		Level:             "stakeholder-needs",
		DocumentID:        "stakeholder",
		RequiresTraceFrom: []string{"system"},
	},
		req("STK-001", "/docs/stk/needs.md", map[string]any{}),
		req("STK-002", "/docs/stk/needs.md", map[string]any{
			"requires-trace-from": []any{},
		}),
	)
	sysDoc := docWithXReqmd("/docs/sys", &model.XReqmd{
		Level:      "system-requirements",
		DocumentID: "system",
	},
		req("SYS-001", "/docs/sys/features.md", map[string]any{}),
	)
	g, err := graph.New([]model.Document{stkDoc, sysDoc}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	w := filterByMessage(g.CheckResults(), `no upstream trace: no approved requirement from "system" traces to this item`)
	if len(w) != 1 {
		t.Errorf("missing-coverage warnings = %d, want 1 (only the inheriting STK-001); results: %v", len(w), g.CheckResults())
	}
	if len(w) == 1 && w[0].ReqID != "STK-001" {
		t.Errorf("missing-coverage warning should be for STK-001, got %q", w[0].ReqID)
	}
}

func TestXReqmdDefault_RequirementTokensOverrideDefault(t *testing.T) {
	// STK-002 overrides the [system] document default with [software]. Its
	// coverage is satisfied by a software-level inbound; STK-001 inherits the
	// default and is satisfied by a system-level inbound.
	stkDoc := docWithXReqmd("/docs/stk", &model.XReqmd{
		Level:             "stakeholder-needs",
		DocumentID:        "stakeholder",
		RequiresTraceFrom: []string{"system"},
	},
		req("STK-001", "/docs/stk/needs.md", map[string]any{}),
		req("STK-002", "/docs/stk/needs.md", map[string]any{
			"requires-trace-from": []any{"software"},
		}),
	)
	sysDoc := docWithXReqmd("/docs/sys", &model.XReqmd{
		Level:      "system-requirements",
		DocumentID: "system",
	},
		req("SYS-001", "/docs/sys/features.md", map[string]any{
			"trace": []any{"stakeholder/STK-001"},
		}),
	)
	swDoc := docWithXReqmd("/docs/sw", &model.XReqmd{
		Level:      "software-requirements",
		DocumentID: "software",
	},
		req("SW-001", "/docs/sw/components.md", map[string]any{
			"trace": []any{"stakeholder/STK-002"},
		}),
	)
	g, err := graph.New([]model.Document{stkDoc, sysDoc, swDoc}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if w := filterByMessage(g.CheckResults(), "no upstream trace"); len(w) != 0 {
		t.Errorf("override should satisfy coverage independently of the default, got warnings: %v", w)
	}
}

func TestXReqmdDefault_LevelTokenResolves(t *testing.T) {
	// The document default may name a level; it expands to every document
	// declaring that level (two software docs at the same level here).
	stkDoc := docWithXReqmd("/docs/stk", &model.XReqmd{
		Level:             "stakeholder-needs",
		DocumentID:        "stakeholder",
		RequiresTraceFrom: []string{"software-requirements"},
	},
		req("STK-001", "/docs/stk/needs.md", map[string]any{}),
	)
	swDocA := docWithXReqmd("/docs/sw-a", &model.XReqmd{
		Level:      "software-requirements",
		DocumentID: "software-a",
	},
		req("SW-A-001", "/docs/sw-a/components.md", map[string]any{
			"trace": []any{"stakeholder/STK-001"},
		}),
	)
	swDocB := docWithXReqmd("/docs/sw-b", &model.XReqmd{
		Level:      "software-requirements",
		DocumentID: "software-b",
	},
		req("SW-B-001", "/docs/sw-b/components.md", map[string]any{}),
	)
	g, err := graph.New([]model.Document{stkDoc, swDocA, swDocB}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if w := filterByMessage(g.CheckResults(), "no upstream trace"); len(w) != 0 {
		t.Errorf("level-token default should be satisfied by any doc at the level, got warnings: %v", w)
	}
}

func TestXReqmdDefault_UnknownTokenWarns(t *testing.T) {
	stkDoc := docWithXReqmd("/docs/stk", &model.XReqmd{
		Level:             "stakeholder-needs",
		DocumentID:        "stakeholder",
		RequiresTraceFrom: []string{"nonexistent"},
	},
		req("STK-001", "/docs/stk/needs.md", map[string]any{}),
	)
	g, err := graph.New([]model.Document{stkDoc}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	w := filterByMessage(g.CheckResults(), `unknown coverage source: "nonexistent"`)
	if len(w) != 1 {
		t.Errorf("unknown-coverage warnings = %d, want 1; results: %v", len(w), g.CheckResults())
	}
}

func TestXReqmdDefault_StatusGateAppliesToInheritedDefault(t *testing.T) {
	// STK-001 inherits the [system] default. Its only inbound, SYS-001, is
	// draft — so coverage is missing and the message reports the draft ignored.
	stkDoc := docWithXReqmd("/docs/stk", &model.XReqmd{
		Level:             "stakeholder-needs",
		DocumentID:        "stakeholder",
		RequiresTraceFrom: []string{"system"},
	},
		req("STK-001", "/docs/stk/needs.md", map[string]any{}),
	)
	sysDoc := docWithXReqmd("/docs/sys", &model.XReqmd{
		Level:      "system-requirements",
		DocumentID: "system",
	},
		req("SYS-001", "/docs/sys/features.md", map[string]any{
			"status": "draft",
			"trace":  []any{"stakeholder/STK-001"},
		}),
	)
	g, err := graph.New([]model.Document{stkDoc, sysDoc}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	w := filterByMessage(g.CheckResults(), "no upstream trace")
	if len(w) != 1 {
		t.Fatalf("missing-coverage warnings = %d, want 1 (draft inbound ignored); results: %v", len(w), g.CheckResults())
	}
	if !strings.Contains(w[0].Message, "(1 draft downstreams ignored)") {
		t.Errorf("message should report the ignored draft inbound, got %q", w[0].Message)
	}
}

func TestNew_QualifiedTraceByDocumentID(t *testing.T) {
	// Reference uses document-id (not directory path) to disambiguate
	// the trace target.
	stkDoc := docWithXReqmd("/docs/stakeholder", &model.XReqmd{
		Level:      "stakeholder-needs",
		DocumentID: "stakeholder",
		IDPrefix:   "STK-",
	},
		req("STK-001", "/docs/stakeholder/needs.md", map[string]any{}),
	)
	sysDoc := docWithXReqmd("/docs/system", &model.XReqmd{
		Level:      "system-requirements",
		DocumentID: "system",
		IDPrefix:   "SYS-",
	},
		req("SYS-001", "/docs/system/features.md", map[string]any{
			"trace": []any{"stakeholder/STK-001"},
		}),
	)

	g, err := graph.New([]model.Document{stkDoc, sysDoc}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	up := upstreamIDs(g, "SYS-001")
	if len(up) != 1 || up[0] != "STK-001" {
		t.Errorf("SYS-001 upstream = %v, want [STK-001]", up)
	}

	cr := g.CheckResults()
	for _, r := range cr {
		if strings.Contains(r.Message, "broken reference") {
			t.Errorf("unexpected broken reference warning: %+v", r)
		}
	}
}

// ---------------------------------------------------------------------------
// 12. Neighbors — A traces to B and C
// ---------------------------------------------------------------------------

func TestNeighbors(t *testing.T) {
	g, err := graph.New([]model.Document{
		doc("/docs/sys",
			req("A", "/docs/sys/a.md", map[string]any{
				"trace": []any{"B", "C"},
			}),
			req("B", "/docs/sys/b.md", map[string]any{}),
			req("C", "/docs/sys/c.md", map[string]any{}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	// A traces to B and C → A's upstream (parents) = [B, C]
	upA := upstreamIDs(g, "A")
	if len(upA) != 2 {
		t.Fatalf("upstreamIDs(A) = %v, want [B, C] (len 2)", upA)
	}
	upSet := make(map[string]bool)
	for _, id := range upA {
		upSet[id] = true
	}
	if !upSet["B"] {
		t.Errorf("upstreamIDs(A) missing B, got %v", upA)
	}
	if !upSet["C"] {
		t.Errorf("upstreamIDs(A) missing C, got %v", upA)
	}

	// Nothing traces to A → A's downstream (children) = []
	downA := downstreamIDs(g, "A")
	if len(downA) != 0 {
		t.Errorf("downstreamIDs(A) = %v, want empty", downA)
	}

	// B doesn't trace to anything → B's upstream = []
	upB := upstreamIDs(g, "B")
	if len(upB) != 0 {
		t.Errorf("upstreamIDs(B) = %v, want empty", upB)
	}

	// A traces to B → B's downstream (children) = [A]
	downB := downstreamIDs(g, "B")
	if len(downB) != 1 || downB[0] != "A" {
		t.Errorf("downstreamIDs(B) = %v, want [A]", downB)
	}
}

// ---------------------------------------------------------------------------
// 13. Neighbors — non-existent reqID
// ---------------------------------------------------------------------------

func TestNeighbors_NonExistent(t *testing.T) {
	g, err := graph.New([]model.Document{
		doc("/docs/sys",
			req("A", "/docs/sys/a.md", map[string]any{
				"trace": []any{"B"},
			}),
			req("B", "/docs/sys/b.md", map[string]any{}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if got := upstreamIDs(g, "Z"); got != nil {
		t.Errorf("upstreamIDs(Z) = %v, want nil", got)
	}
	if got := downstreamIDs(g, "Z"); got != nil {
		t.Errorf("downstreamIDs(Z) = %v, want nil", got)
	}
}

// ---------------------------------------------------------------------------
// 14. Title
// ---------------------------------------------------------------------------

func TestTitle(t *testing.T) {
	tests := []struct {
		name   string
		schema any
		want   string
	}{
		{
			name:   "nil",
			schema: nil,
			want:   "",
		},
		{
			name:   "not a map",
			schema: 42,
			want:   "",
		},
		{
			name:   "empty map",
			schema: map[string]any{},
			want:   "",
		},
		{
			name: "only title",
			schema: map[string]any{
				"title": "My Schema",
			},
			want: "My Schema",
		},
		{
			name: "$id only",
			schema: map[string]any{
				"$id": "ivi-startup",
			},
			want: "ivi-startup",
		},
		{
			name: "$id and title",
			schema: map[string]any{
				"$id":   "ivi-startup",
				"title": "IVI Startup Requirements",
			},
			want: "ivi-startup — IVI Startup Requirements",
		},
		{
			name: "$id empty string, title set",
			schema: map[string]any{
				"$id":   "",
				"title": "Fallback",
			},
			want: "Fallback",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := schema.Title(tt.schema)
			if got != tt.want {
				t.Errorf("Title = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNew_CrossDocTrace(t *testing.T) {
	g, err := graph.New([]model.Document{
		doc("/docs/ivi",
			req("IVI-FUN-001", "/docs/ivi/ivi-startup.md", map[string]any{
				"trace": []any{"SAFETY-001"},
			}),
		),
		doc("/docs/safety",
			req("SAFETY-001", "/docs/safety/reqs.md", map[string]any{
				"asil": "D",
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if got := nodeCount(g); got != 2 {
		t.Errorf("nodeCount = %d, want 2", got)
	}

	// No broken refs (cross-doc trace is valid)
	cr := g.CheckResults()
	var brokenRefs int
	for _, r := range cr {
		if strings.Contains(r.Message, "broken reference") {
			brokenRefs++
		}
	}
	if brokenRefs != 0 {
		t.Errorf("broken refs = %d, want 0", brokenRefs)
	}

	// IVI-FUN-001 traces to SAFETY-001 → IVI's upstream = [SAFETY-001]
	up := upstreamIDs(g, "IVI-FUN-001")
	if len(up) != 1 || up[0] != "SAFETY-001" {
		t.Errorf("upstreamIDs(IVI-FUN-001) = %v, want [SAFETY-001]", up)
	}

	// IVI traces to SAFETY → SAFETY's downstream = [IVI-FUN-001]
	down := downstreamIDs(g, "SAFETY-001")
	if len(down) != 1 || down[0] != "IVI-FUN-001" {
		t.Errorf("downstreamIDs(SAFETY-001) = %v, want [IVI-FUN-001]", down)
	}
}

// ---------------------------------------------------------------------------
// 15. Multiple broken refs from same requirement
// ---------------------------------------------------------------------------

func TestNew_MultipleBrokenRefs(t *testing.T) {
	g, err := graph.New([]model.Document{
		doc("/docs/ivi",
			req("IVI-FUN-001", "/docs/ivi/ivi-startup.md", map[string]any{
				"trace": []any{"MISSING-A", "MISSING-B", "MISSING-C"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	cr := g.CheckResults()
	var dl []graph.CheckResult
	for _, r := range cr {
		if strings.Contains(r.Message, "broken reference") {
			dl = append(dl, r)
		}
	}
	if len(dl) != 3 {
		t.Fatalf("broken refs count = %d, want 3", len(dl))
	}
	for _, r := range dl {
		if r.Level != "WARNING" {
			t.Errorf("level = %q, want WARNING", r.Level)
		}
		if r.ReqID != "IVI-FUN-001" {
			t.Errorf("ReqID = %q, want IVI-FUN-001", r.ReqID)
		}
	}
}

// ---------------------------------------------------------------------------
// 16. External suppresses orphan
// ---------------------------------------------------------------------------

func TestNew_ExternalSuppressesOrphan(t *testing.T) {
	extDoc := docWithXReqmd("/docs/aspice", &model.XReqmd{
		Level:    "external",
		External: true,
		IDPrefix: "ASP-",
	},
		req("ASP-BP-001", "/docs/aspice/bp.md", map[string]any{
			"title": "Base practice",
		}),
	)

	g, err := graph.New([]model.Document{extDoc}, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	results := g.CheckResults()
	for _, r := range results {
		if r.Message == "untraced: no downstream reference" {
			t.Errorf("external doc should suppress orphan: %+v", r)
		}
	}
}

// ---------------------------------------------------------------------------
// 17. Child requirement suppresses orphan via IsChild
// ---------------------------------------------------------------------------

func TestNew_ChildSuppressesOrphan(t *testing.T) {
	// Manually set ParentID to simulate a sub-requirement
	g2docs := []model.Document{
		{
			Path:   "/docs/sys",
			Schema: map[string]any{"$id": "/docs/sys/schema.yaml", "title": "Test"},
			Nodes: []*model.Node{
				{ID: "SYS-001", Source: "/docs/sys/sys.md", Attrs: map[string]any{"title": "Parent"}},
				{ID: "SYS-001-001", ParentID: "SYS-001", Source: "/docs/sys/sys.md", Attrs: map[string]any{"title": "Child"}},
			},
			XReqmd: &model.XReqmd{Level: "test"},
		},
	}
	g2, err := graph.New(g2docs, nil)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	results := g2.CheckResults()
	for _, r := range results {
		// Sub-requirement should not get orphan warning
		if r.ReqID == "SYS-001-001" && r.Message == "untraced: no downstream reference" {
			t.Errorf("sub-requirement should not get orphan warning: %+v", r)
		}
	}
}

// ---------------------------------------------------------------------------
// 18. Duplicate ID across documents
// ---------------------------------------------------------------------------

func TestNew_DuplicateIDAcrossDocuments(t *testing.T) {
	// Two documents both have STK-001 — this is a data integrity violation
	docA := docWithXReqmd("/docs/a", &model.XReqmd{Level: "stakeholder", IDPrefix: "STK-"},
		req("STK-001", "/docs/a/needs.md", map[string]any{}),
	)
	docB := docWithXReqmd("/docs/b", &model.XReqmd{Level: "stakeholder", IDPrefix: "STK-"},
		req("STK-001", "/docs/b/needs.md", map[string]any{}),
	)

	g, _ := graph.New([]model.Document{docA, docB}, nil)

	// Should have ERROR for duplicate STK-001
	cr := g.CheckResults()
	var dupErrors int
	for _, r := range cr {
		if strings.Contains(r.Message, "duplicate requirement ID") && r.Level == graph.LevelError {
			dupErrors++
		}
	}
	if dupErrors != 1 {
		t.Errorf("duplicate ID errors = %d, want 1; results: %v", dupErrors, cr)
	}

	// Node count should be 1 (first definition wins, second is skipped)
	if got := nodeCount(g); got != 1 {
		t.Errorf("nodeCount = %d, want 1 (second duplicate skipped)", got)
	}
}

// ---------------------------------------------------------------------------
// 19. Prefix collision is WARNING, not ERROR
// ---------------------------------------------------------------------------

func TestNew_PrefixCollisionIsError(t *testing.T) {
	// Two documents with same prefix but different IDs — prefix collision is ERROR
	docA := docWithXReqmd("/docs/a", &model.XReqmd{Level: "stakeholder-a", IDPrefix: "STK-"},
		req("STK-001", "/docs/a/needs.md", map[string]any{}),
	)
	docB := docWithXReqmd("/docs/b", &model.XReqmd{Level: "stakeholder-b", IDPrefix: "STK-"},
		req("STK-002", "/docs/b/needs.md", map[string]any{}),
	)

	g, _ := graph.New([]model.Document{docA, docB}, nil)

	// Should have ERROR for prefix collision
	cr := g.CheckResults()
	var prefixErrors int
	for _, r := range cr {
		if strings.Contains(r.Message, "prefix") && strings.Contains(r.Message, "collision") {
			if r.Level == graph.LevelError {
				prefixErrors++
			}
		}
	}
	if prefixErrors != 1 {
		t.Errorf("prefix collision errors = %d, want 1; results: %v", prefixErrors, cr)
	}
}

// ---------------------------------------------------------------------------
// 20. Version-pin checks — current, outdated, predated, no-pin, missing version, external, suppressed
// ---------------------------------------------------------------------------

func TestNew_VersionPinCurrent(t *testing.T) {
	// UP-001 is at v3 and downstream pins ~3 → no finding.
	g, err := graph.New([]model.Document{
		doc("/docs/up",
			req("UP-001", "/docs/up/up.md", map[string]any{
				"version": 3,
			}),
		),
		doc("/docs/down",
			req("DN-001", "/docs/down/down.md", map[string]any{
				"trace": []any{"UP-001~3"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, r := range g.CheckResults() {
		if r.Code == "version-pin" {
			t.Errorf("unexpected version-pin finding: %+v", r)
		}
	}
}

func TestNew_VersionPinOutdated(t *testing.T) {
	// UP-001 is at v5 and downstream pins ~3 → outdated ERROR.
	g, err := graph.New([]model.Document{
		doc("/docs/up",
			req("UP-001", "/docs/up/up.md", map[string]any{
				"version": 5,
			}),
		),
		doc("/docs/down",
			req("DN-001", "/docs/down/down.md", map[string]any{
				"trace": []any{"UP-001~3"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	results := g.CheckResults()
	var vp []graph.CheckResult
	for _, r := range results {
		if r.Code == "version-pin" {
			vp = append(vp, r)
		}
	}
	if len(vp) != 1 {
		t.Fatalf("version-pin findings = %d, want 1; results: %v", len(vp), results)
	}
	if vp[0].Level != graph.LevelError {
		t.Errorf("level = %q, want ERROR", vp[0].Level)
	}
	if vp[0].Direction != "outdated" {
		t.Errorf("direction = %q, want outdated", vp[0].Direction)
	}
	if vp[0].ReqID != "DN-001" {
		t.Errorf("ReqID = %q, want DN-001", vp[0].ReqID)
	}
	if !strings.Contains(vp[0].Message, "outdated") || !strings.Contains(vp[0].Message, "v5") || !strings.Contains(vp[0].Message, "~3") {
		t.Errorf("Message = %q, want it to mention outdated, v5, ~3", vp[0].Message)
	}
}

func TestNew_VersionPinPredated(t *testing.T) {
	// UP-001 is at v2 and downstream pins ~5 → predated ERROR.
	g, err := graph.New([]model.Document{
		doc("/docs/up",
			req("UP-001", "/docs/up/up.md", map[string]any{
				"version": 2,
			}),
		),
		doc("/docs/down",
			req("DN-001", "/docs/down/down.md", map[string]any{
				"trace": []any{"UP-001~5"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	results := g.CheckResults()
	var vp []graph.CheckResult
	for _, r := range results {
		if r.Code == "version-pin" {
			vp = append(vp, r)
		}
	}
	if len(vp) != 1 {
		t.Fatalf("version-pin findings = %d, want 1; results: %v", len(vp), results)
	}
	if vp[0].Level != graph.LevelError {
		t.Errorf("level = %q, want ERROR", vp[0].Level)
	}
	if vp[0].Direction != "predated" {
		t.Errorf("direction = %q, want predated", vp[0].Direction)
	}
	if !strings.Contains(vp[0].Message, "predated") || !strings.Contains(vp[0].Message, "v2") || !strings.Contains(vp[0].Message, "~5") {
		t.Errorf("Message = %q, want it to mention predated, v2, ~5", vp[0].Message)
	}
}

func TestNew_VersionPinDeterministicOrder(t *testing.T) {
	// Two downstream requirements each pin two upstreams at stale versions.
	// Findings must be emitted sorted by (ReqID, targetID) regardless of
	// Go's randomized map iteration order, and be identical across runs.
	g, err := graph.New([]model.Document{
		doc("/docs/up",
			req("UP-001", "/docs/up/up.md", map[string]any{"version": 5}),
			req("UP-002", "/docs/up/up.md", map[string]any{"version": 4}),
		),
		doc("/docs/down",
			req("DN-001", "/docs/down/down.md", map[string]any{
				"trace": []any{"UP-001~3", "UP-002~2"},
			}),
			req("DN-002", "/docs/down/down.md", map[string]any{
				"trace": []any{"UP-002~2", "UP-001~3"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	collect := func() []string {
		var vp []string
		for _, r := range g.CheckResults() {
			if r.Code == "version-pin" {
				vp = append(vp, r.ReqID+" "+r.Message)
			}
		}
		return vp
	}
	first := collect()
	if len(first) != 4 {
		t.Fatalf("version-pin findings = %d, want 4; results: %v", len(first), first)
	}
	want := []string{
		"DN-001 outdated version pin: upstream UP-001 is at v5, this requirement still pins ~3",
		"DN-001 outdated version pin: upstream UP-002 is at v4, this requirement still pins ~2",
		"DN-002 outdated version pin: upstream UP-001 is at v5, this requirement still pins ~3",
		"DN-002 outdated version pin: upstream UP-002 is at v4, this requirement still pins ~2",
	}
	for i := range want {
		if first[i] != want[i] {
			t.Fatalf("finding %d = %q, want %q; all: %v", i, first[i], want[i], first)
		}
	}
	// Repeat: same Graph, fresh iteration -> identical order.
	for i := range 10 {
		if got := collect(); !slicesEqual(got, first) {
			t.Fatalf("run %d order changed: %v", i, got)
		}
	}
}

// slicesEqual is a tiny string-slice equality helper for the test above.
func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestNew_VersionPinNoPinIsClean(t *testing.T) {
	// No pin at all → check is silent (no finding).
	g, err := graph.New([]model.Document{
		doc("/docs/up",
			req("UP-001", "/docs/up/up.md", map[string]any{
				"version": 5,
			}),
		),
		doc("/docs/down",
			req("DN-001", "/docs/down/down.md", map[string]any{
				"trace": []any{"UP-001"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, r := range g.CheckResults() {
		if r.Code == "version-pin" {
			t.Errorf("unpinned trace should not emit version-pin finding: %+v", r)
		}
	}
}

func TestNew_VersionPinUpstreamNoVersionIsClean(t *testing.T) {
	// Pin is present but upstream has no version → no finding (no ground truth).
	g, err := graph.New([]model.Document{
		doc("/docs/up",
			req("UP-001", "/docs/up/up.md", map[string]any{}),
		),
		doc("/docs/down",
			req("DN-001", "/docs/down/down.md", map[string]any{
				"trace": []any{"UP-001~3"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, r := range g.CheckResults() {
		if r.Code == "version-pin" {
			t.Errorf("upstream without version should not emit version-pin finding: %+v", r)
		}
	}
}

func TestNew_VersionPinExternalUpstreamIsClean(t *testing.T) {
	// External upstream: version is out of our control → skip the check.
	upDoc := docWithXReqmd("/docs/ext", &model.XReqmd{
		Level:    "external",
		External: true,
	},
		req("UP-001", "/docs/ext/up.md", map[string]any{
			"version": 1,
		}),
	)
	dnDoc := doc("/docs/down",
		req("DN-001", "/docs/down/down.md", map[string]any{
			"trace": []any{"UP-001~3"},
		}),
	)
	g, err := graph.New([]model.Document{upDoc, dnDoc}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, r := range g.CheckResults() {
		if r.Code == "version-pin" {
			t.Errorf("external upstream should skip version-pin check: %+v", r)
		}
	}
}

func TestNew_VersionPinSuppression(t *testing.T) {
	// reqmd-suppress: [version-pin] opts out per-node. The parser extracts
	// this attr into Requirement.Suppressions; we set it directly here.
	dnReq := req("DN-001", "/docs/down/down.md", map[string]any{
		"trace": []any{"UP-001~3"},
	})
	dnReq.Suppressions = []string{"version-pin"}

	g, err := graph.New([]model.Document{
		doc("/docs/up",
			req("UP-001", "/docs/up/up.md", map[string]any{
				"version": 5,
			}),
		),
		doc("/docs/down", dnReq),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, r := range g.CheckResults() {
		if r.Code == "version-pin" {
			t.Errorf("suppressed node should not emit version-pin finding: %+v", r)
		}
	}
}

func TestNew_VersionPinChildWithPin(t *testing.T) {
	// Child requirement pins to its parent — child must be re-verified on parent bump.
	// Parent has v3, child pins ~2 → outdated ERROR on the child.
	docs := []model.Document{
		{
			Path:   "/docs/sys",
			Schema: map[string]any{"$id": "/docs/sys/schema.yaml", "title": "Test"},
			Nodes: []*model.Node{
				{ID: "PARENT", Source: "/docs/sys/sys.md", Attrs: map[string]any{
					"version": 3,
				}},
				{ID: "CHILD", ParentID: "PARENT", Source: "/docs/sys/sys.md", Attrs: map[string]any{
					"trace": []any{"PARENT~2"},
				}},
			},
			XReqmd: &model.XReqmd{Level: "test"},
		},
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	results := g.CheckResults()
	var vp []graph.CheckResult
	for _, r := range results {
		if r.Code == "version-pin" {
			vp = append(vp, r)
		}
	}
	if len(vp) != 1 {
		t.Fatalf("version-pin findings = %d, want 1; results: %v", len(vp), results)
	}
	if vp[0].ReqID != "CHILD" {
		t.Errorf("ReqID = %q, want CHILD", vp[0].ReqID)
	}
	if vp[0].Direction != "outdated" {
		t.Errorf("direction = %q, want outdated", vp[0].Direction)
	}
}

func TestNew_VersionPinQualifiedRef(t *testing.T) {
	// Qualified ref "doc-id/ID~N" must have the pin extracted and the
	// doc-id prefix resolved normally.
	upDoc := docWithXReqmd("/docs/up", &model.XReqmd{
		Level:      "up",
		DocumentID: "upstream",
		IDPrefix:   "UP-",
	},
		req("UP-001", "/docs/up/up.md", map[string]any{
			"version": 7,
		}),
	)
	dnDoc := docWithXReqmd("/docs/down", &model.XReqmd{
		Level:      "down",
		DocumentID: "downstream",
		IDPrefix:   "DN-",
	},
		req("DN-001", "/docs/down/down.md", map[string]any{
			"trace": []any{"upstream/UP-001~3"},
		}),
	)
	g, err := graph.New([]model.Document{upDoc, dnDoc}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	results := g.CheckResults()
	var vp []graph.CheckResult
	for _, r := range results {
		if r.Code == "version-pin" {
			vp = append(vp, r)
		}
	}
	if len(vp) != 1 {
		t.Fatalf("version-pin findings = %d, want 1; results: %v", len(vp), results)
	}
	if vp[0].Direction != "outdated" {
		t.Errorf("direction = %q, want outdated", vp[0].Direction)
	}
	if vp[0].ReqID != "DN-001" {
		t.Errorf("ReqID = %q, want DN-001", vp[0].Direction)
	}
}

// ---------------------------------------------------------------------------
// Status lifecycle tests
// ---------------------------------------------------------------------------

// T3: missing status attr → default (approved). A node with no `status`
// attr is treated as approved, so it counts as a coverage provider.
func TestStatus_DefaultIsApproved(t *testing.T) {
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{
			Level:      "system-requirements",
			DocumentID: "system",
		},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{
				// no `status` attribute
				"trace": []any{"STK-001"},
			}),
		),
		docWithXReqmd("/docs/stk", &model.XReqmd{
			Level:      "stakeholder-needs",
			DocumentID: "stakeholder",
		},
			req("STK-001", "/docs/stk/stk.md", map[string]any{
				"requires-trace-from": []any{"system"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// STK-001 needs [system]; SYS-001 (no status → default approved) is a
	// coverage provider → no missing-coverage warning expected.
	for _, r := range g.CheckResults() {
		if r.Message == "no upstream trace: no approved requirement from \"system\" traces to this item" {
			t.Errorf("default-approved upstream should satisfy coverage, got: %+v", r)
		}
	}
}

// T4: a draft inbound does NOT satisfy coverage. STK-001 needs [system]
// but the only system doc is draft → missing-coverage warning.
func TestStatus_DraftDoesNotProvideCoverage(t *testing.T) {
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{
			Level:      "system-requirements",
			DocumentID: "system",
		},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{
				"status": "draft",
				"trace":  []any{"STK-001"},
			}),
		),
		docWithXReqmd("/docs/stk", &model.XReqmd{
			Level:      "stakeholder-needs",
			DocumentID: "stakeholder",
		},
			req("STK-001", "/docs/stk/stk.md", map[string]any{
				"requires-trace-from": []any{"system"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var missing int
	for _, r := range g.CheckResults() {
		if strings.Contains(r.Message, "no upstream trace") {
			missing++
		}
	}
	if missing != 1 {
		t.Errorf("missing-coverage warnings = %d, want 1 (draft does not cover)", missing)
	}
}

// T5: an approved inbound DOES satisfy coverage.
func TestStatus_ApprovedProvidesCoverage(t *testing.T) {
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{
			Level:      "system-requirements",
			DocumentID: "system",
		},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{
				"status": "approved",
				"trace":  []any{"STK-001"},
			}),
		),
		docWithXReqmd("/docs/stk", &model.XReqmd{
			Level:      "stakeholder-needs",
			DocumentID: "stakeholder",
		},
			req("STK-001", "/docs/stk/stk.md", map[string]any{
				"requires-trace-from": []any{"system"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, r := range g.CheckResults() {
		if strings.Contains(r.Message, "no upstream trace") {
			t.Errorf("approved upstream should satisfy coverage, got: %+v", r)
		}
	}
}

// T6: case-insensitive — "APPROVED" still counts as approved.
func TestStatus_ApprovedIsCaseInsensitive(t *testing.T) {
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{
			Level:      "system-requirements",
			DocumentID: "system",
		},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{
				"status": "APPROVED",
				"trace":  []any{"STK-001"},
			}),
		),
		docWithXReqmd("/docs/stk", &model.XReqmd{
			Level:      "stakeholder-needs",
			DocumentID: "stakeholder",
		},
			req("STK-001", "/docs/stk/stk.md", map[string]any{
				"requires-trace-from": []any{"system"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, r := range g.CheckResults() {
		if strings.Contains(r.Message, "no upstream trace") {
			t.Errorf("APPROVED should pass case-insensitive check, got: %+v", r)
		}
	}
}

// T11: ignore-status: true document → all requirements are coverage
// providers regardless of their `status` value (even draft).
func TestStatus_IgnoreStatusOptsOut(t *testing.T) {
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{
			Level:        "system-requirements",
			DocumentID:   "system",
			IgnoreStatus: true,
		},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{
				"status": "draft", // would normally be filtered out
				"trace":  []any{"STK-001"},
			}),
		),
		docWithXReqmd("/docs/stk", &model.XReqmd{
			Level:      "stakeholder-needs",
			DocumentID: "stakeholder",
		},
			req("STK-001", "/docs/stk/stk.md", map[string]any{
				"requires-trace-from": []any{"system"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, r := range g.CheckResults() {
		if strings.Contains(r.Message, "no upstream trace") {
			t.Errorf("ignore-status should bypass status gate, got: %+v", r)
		}
	}
}

// T13: updated checkNeedsCoverage message includes "(%d draft downstreams
// ignored)" when at least one inbound is filtered by the status gate.
func TestStatus_MessageMentionsDraftCount(t *testing.T) {
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{
			Level:      "system-requirements",
			DocumentID: "system",
		},
			// Two inbounds — both draft → no coverage, draftCount=2.
			req("SYS-A", "/docs/sys/a.md", map[string]any{
				"status": "draft",
				"trace":  []any{"STK-001"},
			}),
			req("SYS-B", "/docs/sys/b.md", map[string]any{
				"status": "draft",
				"trace":  []any{"STK-001"},
			}),
		),
		docWithXReqmd("/docs/stk", &model.XReqmd{
			Level:      "stakeholder-needs",
			DocumentID: "stakeholder",
		},
			req("STK-001", "/docs/stk/stk.md", map[string]any{
				"requires-trace-from": []any{"system"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var found string
	for _, r := range g.CheckResults() {
		if strings.Contains(r.Message, "no upstream trace") {
			found = r.Message
		}
	}
	if found == "" {
		t.Fatal("expected a missing-coverage warning")
	}
	if !strings.Contains(found, "(2 draft downstreams ignored)") {
		t.Errorf("message should mention 2 draft downstreams, got: %q", found)
	}
}

// T16: when draftCount == 0, message has no parenthetical. This is the
// classic case where the need simply has no inbound at all (orphan-ish).
func TestStatus_MessageHasNoParentheticalWhenZeroDrafts(t *testing.T) {
	// Use a single doc with no upstream — but the doc has an `upstream`
	// so it isn't a root dir. We use two docs: an upstream dir with no
	// requirements (so no inbound exists) and the test target.
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{
			Level:      "system-requirements",
			DocumentID: "system",
		},
		// no requirements at all in the system dir
		),
		docWithXReqmd("/docs/stk", &model.XReqmd{
			Level:      "stakeholder-needs",
			DocumentID: "stakeholder",
			Upstream:   &model.TraceUpstream{Sources: []string{"/docs/sys"}},
		},
			req("STK-001", "/docs/stk/stk.md", map[string]any{
				"requires-trace-from": []any{"system"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var found string
	var allResults []graph.CheckResult
	for _, r := range g.CheckResults() {
		allResults = append(allResults, r)
		if strings.Contains(r.Message, "no upstream trace") {
			found = r.Message
		}
	}
	if found == "" {
		t.Fatalf("expected a missing-coverage warning; got all results: %+v", allResults)
	}
	if strings.Contains(found, "draft downstreams ignored") {
		t.Errorf("message should not have parenthetical when draftCount == 0, got: %q", found)
	}
}

// T19: ignore-status + additional-status-values combination. The ignore
// flag bypasses the status gate entirely, AND the schema accepts the
// extension value.
func TestStatus_IgnoreAndAdditionsCombination(t *testing.T) {
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{
			Level:        "system-requirements",
			DocumentID:   "system",
			IgnoreStatus: true,
			// the model doesn't carry additional-status-values into the
			// graph — that's a compile-time concern. The graph just
			// treats all nodes in an ignore-status dir as coverage
			// providers, regardless of the literal status value.
		},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{
				"status": "review", // extension value, would normally be filtered
				"trace":  []any{"STK-001"},
			}),
		),
		docWithXReqmd("/docs/stk", &model.XReqmd{
			Level:      "stakeholder-needs",
			DocumentID: "stakeholder",
		},
			req("STK-001", "/docs/stk/stk.md", map[string]any{
				"requires-trace-from": []any{"system"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, r := range g.CheckResults() {
		if strings.Contains(r.Message, "no upstream trace") {
			t.Errorf("ignore-status should cover any status value, got: %+v", r)
		}
	}
}

// T7: schema-level reject of capitalized status. Compile fails when
// user puts `status: Implemented` in a reqmd block that doesn't match
// the new built-in enum. (The validator catches it; we mirror the test
// here on the graph side: an uppercase status attr in the data is
// treated as a non-coverage provider because it's not "approved".)
func TestStatus_UnknownValueIsNotApproved(t *testing.T) {
	g, err := graph.New([]model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{
			Level:      "system-requirements",
			DocumentID: "system",
		},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{
				"status": "Implemented", // legacy value — not in [draft, approved]
				"trace":  []any{"STK-001"},
			}),
		),
		docWithXReqmd("/docs/stk", &model.XReqmd{
			Level:      "stakeholder-needs",
			DocumentID: "stakeholder",
		},
			req("STK-001", "/docs/stk/stk.md", map[string]any{
				"requires-trace-from": []any{"system"},
			}),
		),
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// The graph layer doesn't validate status values; that's done by
	// the schema layer. But for the coverage gate, an unknown value is
	// treated as not-approved, so coverage is missing.
	var missing int
	for _, r := range g.CheckResults() {
		if strings.Contains(r.Message, "no upstream trace") {
			missing++
		}
	}
	if missing != 1 {
		t.Errorf("unknown status value should not satisfy coverage, missing = %d, want 1", missing)
	}
}

// T15 (graph-side counterpart): schemas with `additionalProperties: false`
// (e.g. 00-aspice, 01-stakeholder) must still parse and inject the
// built-in `status` attribute. The full Validate() path is exercised
// against the real spec/ tree by the CLI check command. Here we just
// confirm the graph builds without panic on a flat additionalProperties
// schema that contains `status` in the resulting attribute set.
func TestStatus_AdditionalPropertiesFalseGraphBuilds(t *testing.T) {
	g, err := graph.New([]model.Document{
		{
			Path: "/docs/x",
			Schema: map[string]any{
				"$id":                  "/docs/x/schema.yaml",
				"title":                "T15",
				"additionalProperties": false,
			},
			Nodes: []*model.Node{
				{ID: "X-001", Source: "/docs/x/x.md", Attrs: map[string]any{
					"status": "approved",
				}},
			},
			XReqmd: &model.XReqmd{Level: "x"},
		},
	}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if nodeCount(g) != 1 {
		t.Errorf("nodeCount = %d, want 1", nodeCount(g))
	}
	// Confirm the graph lookup methods work on the additionalProperties: false doc.
	_ = upstreamIDs(g, "X-001")
	_ = downstreamIDs(g, "X-001")
}

// T14: full pipeline against the migrated spec/ tree. The 4 migrated
// dirs (01a, 02, 03, 04) plus 00 and 01 must all build a graph
// successfully and produce no coverage errors stemming from the status
// gate. The graph must reflect the new status values without errors.
func TestStatus_FullPipelineAgainstMigratedSpec(t *testing.T) {
	// The test runs from internal/graph/, so spec/ is ../../spec/.
	docs, err := parser.Discover("../../spec", parser.ParseOptions{})
	if err != nil {
		t.Fatalf("parser.Discover: %v", err)
	}
	if len(docs) == 0 {
		t.Fatal("Discover returned no documents")
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("graph.New: %v", err)
	}

	// All 4 migrated dirs + 00-aspice + 01-stakeholder must be present.
	wantDirs := map[string]bool{
		"../../spec/00-aspice":              false,
		"../../spec/01-stakeholder":         false,
		"../../spec/01a-aspice-stakeholder": false,
		"../../spec/02-system":              false,
		"../../spec/03-software":            false,
		"../../spec/04-tests":               false,
	}
	for _, d := range docs {
		key := d.Path
		if _, ok := wantDirs[key]; ok {
			wantDirs[key] = true
		}
	}
	for dir, seen := range wantDirs {
		if !seen {
			t.Errorf("missing spec dir in Discover: %s", dir)
		}
	}

	// The graph should not report any coverage-gate errors triggered by
	// the new status rule. (Existing graph warnings are tolerated.)
	for _, r := range g.CheckResults() {
		if r.Level == graph.LevelError {
			t.Errorf("unexpected ERROR after migration: %+v", r)
		}
	}
}

// Helpers
// ---------------------------------------------------------------------------

// TestNew_HeadingParentEdgeIsNotATraceRef pins CS-16 (L3-03): a heading parent
// edge is structure, not a reference. Walking it as one produced a circular
// ERROR for a tree whose exported trace graph is acyclic, reported
// disjoint-attribute ERRORs between a parent and its child, and let mere
// nesting satisfy a requires-trace-from expectation.
func TestNew_HeadingParentEdgeIsNotATraceRef(t *testing.T) {
	t.Run("circular", func(t *testing.T) {
		// SW-001 traces its own child SW-002; SW-002 traces downstream. The
		// only closed loop is SW-002 --parent--> SW-001 --trace--> SW-002.
		docs := []model.Document{
			{
				Path:   "/spec/software",
				Schema: map[string]any{"$id": "/spec/software/schema.yaml", "title": "Software"},
				Nodes: []*model.Node{
					req("SW-001", "/spec/software/sw.md", map[string]any{
						"trace": []any{"SW-002"},
					}),
					{Kind: model.KindRequirement, ID: "SW-002", ParentID: "SW-001",
						Source: "/spec/software/sw.md", Attrs: map[string]any{
							"trace": []any{"SYS-002"},
						}},
				},
				XReqmd: &model.XReqmd{Level: "software"},
			},
			doc("/spec/system",
				req("SYS-002", "/spec/system/system.md", map[string]any{"trace": []any{}}),
			),
		}
		g, err := graph.New(docs, nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if got := filterByMessage(g.CheckResults(), "circular dependency"); len(got) != 0 {
			t.Errorf("circular findings = %+v, want none: the trace graph is acyclic", got)
		}
	})

	t.Run("disjoint-attribute", func(t *testing.T) {
		docs := []model.Document{
			{
				Path:   "/spec/sys",
				Schema: map[string]any{"$id": "/spec/sys/schema.yaml", "title": "System"},
				Nodes: []*model.Node{
					req("SYS-001", "/spec/sys/sys.md", map[string]any{
						"variant": []any{"Base"},
					}),
					{Kind: model.KindRequirement, ID: "SYS-001-001", ParentID: "SYS-001",
						Source: "/spec/sys/sys.md", Attrs: map[string]any{
							"variant": []any{"Sport"},
						}},
				},
				XReqmd: &model.XReqmd{Level: "sys"},
			},
		}
		g, err := graph.New(docs, nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		g.SetDisjointAttrs([]string{"variant"})
		if got := filterByCode(g.CheckResults()); len(got) != 0 {
			t.Errorf("disjoint-attribute findings = %+v, want none: a parent edge is not a trace link", got)
		}
	})

	t.Run("coverage", func(t *testing.T) {
		// SYS-001 expects to be traced from its own document; only its heading
		// child is there, which is nesting, not a trace.
		docs := []model.Document{
			{
				Path:   "/spec/sys",
				Schema: map[string]any{"$id": "/spec/sys/schema.yaml", "title": "System"},
				Nodes: []*model.Node{
					req("SYS-001", "/spec/sys/sys.md", map[string]any{
						"requires-trace-from": []any{"sys"},
					}),
					{Kind: model.KindRequirement, ID: "SYS-001-001", ParentID: "SYS-001",
						Source: "/spec/sys/sys.md", Attrs: map[string]any{}},
				},
				XReqmd: &model.XReqmd{Level: "sys", DocumentID: "sys"},
			},
		}
		g, err := graph.New(docs, nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		got := filterByMessage(g.CheckResults(), `no upstream trace: no approved requirement from "sys"`)
		if len(got) != 1 || got[0].ReqID != "SYS-001" {
			t.Errorf("missing-coverage findings = %+v, want one for SYS-001", got)
		}
	})
}

// TestNew_CoverageTokensDedupedAndDraftsScoped pins CS-16 (L3-06, L4-S3): a
// requires-trace-from token spelled twice is one expectation, and the draft
// shortfall counts each draft downstream once, only from the documents the
// token names. Before, the tokens produced byte-identical findings and the
// draft count was a per-node running total across every token.
func TestNew_CoverageTokensDedupedAndDraftsScoped(t *testing.T) {
	top := docWithXReqmd("/spec/top", &model.XReqmd{Level: "top", DocumentID: "top"},
		req("TOP-001", "/spec/top/t.md", map[string]any{
			"requires-trace-from": []any{"mid", "other", "mid"},
		}),
	)
	// One draft downstream, naming TOP-001 twice.
	mid := docWithXReqmd("/spec/mid", &model.XReqmd{Level: "mid", DocumentID: "mid"},
		req("MID-001", "/spec/mid/m.md", map[string]any{
			"status": "draft",
			"trace":  []any{"top/TOP-001", "top/TOP-001"},
		}),
	)
	other := docWithXReqmd("/spec/other", &model.XReqmd{Level: "other", DocumentID: "other"})
	g, err := graph.New([]model.Document{top, mid, other}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	misses := filterByMessage(g.CheckResults(), "no upstream trace")
	if len(misses) != 2 {
		t.Fatalf("missing-coverage findings = %d (%+v), want 2: one per distinct token", len(misses), misses)
	}
	fromMid := filterByMessage(misses, `from "mid"`)
	if len(fromMid) != 1 {
		t.Fatalf(`findings naming "mid" = %d, want 1`, len(fromMid))
	}
	if got := filterByMessage(fromMid, "(1 draft downstreams ignored)"); len(got) != 1 {
		t.Errorf(`"mid" message = %q, want it to count exactly 1 draft downstream`, fromMid[0].Message)
	}
	fromOther := filterByMessage(misses, `from "other"`)
	if len(fromOther) != 1 {
		t.Fatalf(`findings naming "other" = %d, want 1`, len(fromOther))
	}
	if got := filterByMessage(fromOther, "draft"); len(got) != 0 {
		t.Errorf(`"other" message = %q, want no draft count: no requirement traces from it`, fromOther[0].Message)
	}
}
