package graph_test

import (
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

var dependsOnField = []model.ItemRefField{{Segments: []string{"depends-on"}, Path: "depends-on"}}

func itemRefDocs(docID, typ, path, reqID string, attrs map[string]any) model.Document {
	return model.Document{
		Path:          path,
		XReqmd:        &model.XReqmd{DocumentID: docID, Type: typ},
		ItemRefFields: dependsOnField,
		Nodes:         []*model.Node{req(reqID, path+"/req.md", attrs)},
	}
}

func checkResultsWithCode(results []graph.CheckResult, code string) []graph.CheckResult {
	var out []graph.CheckResult
	for _, r := range results {
		if r.Code == code {
			out = append(out, r)
		}
	}
	return out
}

func TestItemRef_PeerCrossDocumentPasses(t *testing.T) {
	docs := []model.Document{
		itemRefDocs("power", "power-requirements", "/power", "POWER-001", map[string]any{"version": 3}),
		itemRefDocs("sw", "software-requirements", "/sw", "SW-001", map[string]any{"depends-on": "power/POWER-001"}),
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	results := g.CheckResults()
	if got := checkResultsWithCode(results, graph.CodeUndeclaredUpstream); len(got) != 0 {
		t.Errorf("item-ref must not trigger undeclared-upstream: %+v", got)
	}
	for _, r := range results {
		if r.Level == graph.LevelError {
			t.Errorf("unexpected error for cross-subsystem item-ref peer: %+v", r)
		}
	}
	sw, _ := g.LookupID("SW-001")
	out := g.OutboundItemRefs(sw)
	if len(out) != 1 || !out[0].Resolved || out[0].TargetID != "POWER-001" || out[0].Field != "depends-on" {
		t.Errorf("OutboundItemRefs = %+v", out)
	}
	power, _ := g.LookupID("POWER-001")
	in := g.InboundItemRefs(power)
	if len(in) != 1 || in[0].SourceID != "SW-001" || in[0].Field != "depends-on" {
		t.Errorf("InboundItemRefs = %+v", in)
	}

	// The facts path must expose the same horizontal links.
	facts := []model.DocFacts{
		model.DocFactsFromDocument(docs[0], model.FactOptions{KeepSourceRefs: true}),
		model.DocFactsFromDocument(docs[1], model.FactOptions{KeepSourceRefs: true}),
	}
	gf, err := graph.NewFromFacts(facts, nil)
	if err != nil {
		t.Fatalf("NewFromFacts: %v", err)
	}
	swf, _ := gf.LookupID("SW-001")
	outf := gf.OutboundItemRefs(swf)
	if len(outf) != 1 || !outf[0].Resolved || outf[0].TargetID != "POWER-001" {
		t.Errorf("facts OutboundItemRefs = %+v", outf)
	}
}

func TestItemRef_BrokenTargetReportsBrokenRefNamingField(t *testing.T) {
	docs := []model.Document{
		itemRefDocs("power", "power-requirements", "/power", "POWER-001", map[string]any{"version": 1}),
		itemRefDocs("sw", "software-requirements", "/sw", "SW-001", map[string]any{"depends-on": "power/POWER-999"}),
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got := checkResultsWithCode(g.CheckResults(), graph.CodeBrokenRef)
	if len(got) != 1 {
		t.Fatalf("broken-ref findings = %+v, want 1", got)
	}
	if got[0].Level != graph.LevelError || got[0].ReqID != "SW-001" {
		t.Errorf("broken item-ref finding = %+v", got[0])
	}
	if !strings.Contains(got[0].Message, `attribute "depends-on"`) || !strings.Contains(got[0].Message, "power/POWER-999") {
		t.Errorf("broken item-ref message = %q, want field and target named", got[0].Message)
	}
	sw, _ := g.LookupID("SW-001")
	if out := g.OutboundItemRefs(sw); len(out) != 1 || out[0].Resolved {
		t.Errorf("broken outbound view = %+v, want unresolved view", out)
	}
}

func TestItemRef_StalePinReportsVersionPinNamingField(t *testing.T) {
	docs := []model.Document{
		itemRefDocs("power", "power-requirements", "/power", "POWER-001", map[string]any{"version": 3}),
		itemRefDocs("sw", "software-requirements", "/sw", "SW-001", map[string]any{"depends-on": "power/POWER-001~1"}),
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got := checkResultsWithCode(g.CheckResults(), graph.CodeVersionPin)
	if len(got) != 1 {
		t.Fatalf("version-pin findings = %+v, want 1", got)
	}
	if got[0].Level != graph.LevelWarning || got[0].Direction != graph.DirOutdated || !strings.Contains(got[0].Message, `depends-on`) {
		t.Errorf("item-ref version-pin finding = %+v, want outdated WARNING naming the field", got[0])
	}
}

func TestItemRef_MutualConflictsDoNotTriggerCircular(t *testing.T) {
	field := []model.ItemRefField{{Segments: []string{"conflicts-with"}, Path: "conflicts-with"}}
	docs := []model.Document{
		{
			Path:          "/a",
			XReqmd:        &model.XReqmd{DocumentID: "a", Type: "a-type"},
			ItemRefFields: field,
			Nodes:         []*model.Node{req("A-001", "/a/a.md", map[string]any{"conflicts-with": "b/B-001"})},
		},
		{
			Path:          "/b",
			XReqmd:        &model.XReqmd{DocumentID: "b", Type: "b-type"},
			ItemRefFields: field,
			Nodes:         []*model.Node{req("B-001", "/b/b.md", map[string]any{"conflicts-with": "a/A-001"})},
		},
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := checkResultsWithCode(g.CheckResults(), graph.CodeCircular); len(got) != 0 {
		t.Errorf("horizontal conflicts-with refs must not trigger circular: %+v", got)
	}
}

func TestItemRef_DependsOnDoesNotSatisfyCoverageOrDisjoint(t *testing.T) {
	core := model.Document{
		Path:   "/core",
		XReqmd: &model.XReqmd{DocumentID: "core", Type: "core-requirements"},
		Nodes: []*model.Node{req("CORE-001", "/core/core.md", map[string]any{
			"requires-trace-from": []any{"software"},
			"variant":             []any{"Premium"},
		})},
	}
	sw := itemRefDocs("sw", "software", "/sw", "SW-001", map[string]any{
		"depends-on": "core/CORE-001",
		"variant":    []any{"Base"},
	})
	core.XReqmd.Upstream = []string{"software"}
	sw.XReqmd.Upstream = []string{"core"}
	g, err := graph.New([]model.Document{core, sw}, []string{"variant"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	results := g.CheckResults()
	if got := checkResultsWithCode(results, graph.CodeDisjointAttribute); len(got) != 0 {
		t.Errorf("item-ref must not trigger disjoint-check: %+v", got)
	}
	var missing bool
	for _, r := range results {
		if r.ReqID == "CORE-001" && r.Code == graph.CodeMissingCoverage {
			missing = true
		}
	}
	if !missing {
		t.Errorf("item-ref satisfied requires-trace-from coverage; results = %+v", results)
	}
}
