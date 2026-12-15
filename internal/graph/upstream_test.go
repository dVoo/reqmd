package graph_test

import (
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

func findingsWithCode(g *graph.Graph, code string) []graph.CheckResult {
	var out []graph.CheckResult
	for _, r := range g.CheckResults() {
		if r.Code == code {
			out = append(out, r)
		}
	}
	return out
}

// TestUndeclaredUpstream_MessageAndClassification pins the exact message, the
// blamed source requirement, and that a bare (oblique) trace ref into an
// undeclared document is caught while a same-document trace is not.
func TestUndeclaredUpstream_MessageAndClassification(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{DocumentID: "sys-main", Type: "system-requirements"},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{}),
		),
		docWithXReqmd("/docs/other", &model.XReqmd{DocumentID: "other-doc", Type: "other-type"},
			req("OTH-001", "/docs/other/other.md", map[string]any{}),
		),
		docWithXReqmd("/docs/sw", &model.XReqmd{
			DocumentID: "sw-main", Type: "software-requirements", Upstream: []string{"system-requirements"},
		},
			req("SW-001", "/docs/sw/sw.md", map[string]any{"trace": []any{"SYS-001"}}),
			req("SW-002", "/docs/sw/sw.md", map[string]any{"trace": []any{"OTH-001"}}),
			req("SW-003", "/docs/sw/sw.md", map[string]any{"trace": []any{"SW-001"}}),
		),
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got := findingsWithCode(g, graph.CodeUndeclaredUpstream)
	if len(got) != 1 {
		t.Fatalf("undeclared-upstream findings = %+v, want only SW-002", got)
	}
	r := got[0]
	want := `traces to OTH-001 (document-id "other-doc", type "other-type"), which is not permitted by upstream: [system-requirements]`
	if r.Level != graph.LevelError || r.ReqID != "SW-002" || r.File != "/docs/sw/sw.md" || r.Message != want {
		t.Errorf("finding = %+v, want ERROR SW-002 /docs/sw/sw.md %q", r, want)
	}
}

// TestUndeclaredUpstream_OmittedAndEmptyStrict pins that omitted and explicitly
// empty upstream are both a strict top boundary, with the source identified by
// document-id when declared and by directory otherwise.
func TestUndeclaredUpstream_OmittedAndEmptyStrict(t *testing.T) {
	for name, upstream := range map[string][]string{"omitted": nil, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			docs := []model.Document{
				docWithXReqmd("/docs/a", &model.XReqmd{DocumentID: "a-doc", Type: "a-type"},
					req("A-001", "/docs/a/a.md", map[string]any{}),
				),
				docWithXReqmd("/docs/b", &model.XReqmd{DocumentID: "b-doc", Type: "b-type", Upstream: upstream},
					req("B-001", "/docs/b/b.md", map[string]any{"trace": []any{"A-001"}}),
				),
			}
			g, err := graph.New(docs, nil)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			got := findingsWithCode(g, graph.CodeUndeclaredUpstream)
			want := `traces to A-001 (document-id "a-doc", type "a-type"), but document "b-doc" declares no upstream targets (top boundary)`
			if len(got) != 1 || got[0].Message != want {
				t.Errorf("findings = %+v, want one %q", got, want)
			}
		})
	}

	// No declared document-id: the source document is named by its path.
	docs := []model.Document{
		docWithXReqmd("/docs/a", &model.XReqmd{DocumentID: "a-doc", Type: "a-type"},
			req("A-001", "/docs/a/a.md", map[string]any{}),
		),
		docWithXReqmd("/docs/b", &model.XReqmd{Type: "b-type"},
			req("B-001", "/docs/b/b.md", map[string]any{"trace": []any{"A-001"}}),
		),
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got := findingsWithCode(g, graph.CodeUndeclaredUpstream)
	want := `traces to A-001 (document-id "a-doc", type "a-type"), but document "/docs/b" declares no upstream targets (top boundary)`
	if len(got) != 1 || got[0].Message != want {
		t.Errorf("findings = %+v, want one %q", got, want)
	}
}

// TestUndeclaredUpstream_UnknownTokenSuppressAndIgnore pins that an unknown
// upstream token does not suppress the violation, reqmd-suppress silences it,
// and graph.FilterCodes (--ignore) drops it while keeping the unknown-token
// warning.
func TestUndeclaredUpstream_UnknownTokenSuppressAndIgnore(t *testing.T) {
	sys := docWithXReqmd("/docs/sys", &model.XReqmd{DocumentID: "sys-doc", Type: "sys-type"},
		req("SYS-001", "/docs/sys/sys.md", map[string]any{}),
	)
	sw := docWithXReqmd("/docs/sw", &model.XReqmd{
		DocumentID: "sw-doc", Type: "sw-type", Upstream: []string{"bogus"},
	},
		req("SW-001", "/docs/sw/sw.md", map[string]any{"trace": []any{"SYS-001"}}),
	)
	g, err := graph.New([]model.Document{sys, sw}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	undeclared := findingsWithCode(g, graph.CodeUndeclaredUpstream)
	want := `traces to SYS-001 (document-id "sys-doc", type "sys-type"), which is not permitted by upstream: [bogus]`
	if len(undeclared) != 1 || undeclared[0].Message != want {
		t.Fatalf("undeclared = %+v, want one %q", undeclared, want)
	}
	if unknown := findingsWithCode(g, graph.CodeUnknownUpstream); len(unknown) != 1 || unknown[0].Level != graph.LevelWarning {
		t.Errorf("unknown-upstream = %+v, want one WARNING that survives the violation", unknown)
	}

	kept := graph.FilterCodes(g.CheckResults(), []string{graph.CodeUndeclaredUpstream})
	for _, r := range kept {
		if r.Code == graph.CodeUndeclaredUpstream {
			t.Errorf("FilterCodes left an undeclared-upstream finding: %+v", r)
		}
	}
	foundUnknown := false
	for _, r := range kept {
		if r.Code == graph.CodeUnknownUpstream {
			foundUnknown = true
		}
	}
	if !foundUnknown {
		t.Error("FilterCodes dropped the unrelated unknown-upstream warning")
	}

	// reqmd-suppress: [undeclared-upstream] silences only the violation.
	sw.Nodes[0].Suppressions = []string{"undeclared-upstream"}
	g, err = graph.New([]model.Document{sys, sw}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := findingsWithCode(g, graph.CodeUndeclaredUpstream); len(got) != 0 {
		t.Errorf("suppressed undeclared findings = %+v, want none", got)
	}
	if got := findingsWithCode(g, graph.CodeUnknownUpstream); len(got) != 1 {
		t.Errorf("unknown-upstream findings = %+v, want still one", got)
	}
}

// TestUndeclaredUpstream_SkipsSyntheticResultAndSectionNodes pins the skip
// rules: synthetic documents, RESULT: nodes and section nodes never produce an
// undeclared-upstream finding.
func TestUndeclaredUpstream_SkipsSyntheticResultAndSectionNodes(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{DocumentID: "sys-doc", Type: "sys-type"},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{}),
		),
		{
			Path:      "<verify-results>",
			Synthetic: true,
			XReqmd:    &model.XReqmd{Type: "verify-results"},
			Nodes: []*model.Node{
				{Kind: model.KindRequirement, ID: "RESULT:SYS-001", Source: "<verify-results>", Attrs: map[string]any{"trace": []any{"SYS-001"}}},
				{Kind: model.KindRequirement, ID: "TC:case-1", Source: "<verify-results>", Attrs: map[string]any{"trace": []any{"SYS-001"}}},
			},
		},
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := findingsWithCode(g, graph.CodeUndeclaredUpstream); len(got) != 0 {
		t.Errorf("synthetic findings = %+v, want none", got)
	}

	// A RESULT: node in an authored document is also skipped.
	docs = []model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{DocumentID: "sys-doc", Type: "sys-type"},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{}),
		),
		docWithXReqmd("/docs/other", &model.XReqmd{DocumentID: "other", Type: "other-type"},
			req("RESULT:SYS-001", "/docs/other/other.md", map[string]any{"trace": []any{"SYS-001"}}),
		),
	}
	g, err = graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := findingsWithCode(g, graph.CodeUndeclaredUpstream); len(got) != 0 {
		t.Errorf("result-node findings = %+v, want none", got)
	}

	// A section node reaching the graph through streamed facts is skipped.
	facts := []model.DocFacts{
		{
			Path:   "/docs/sys",
			XReqmd: &model.XReqmd{DocumentID: "sys-doc", Type: "sys-type"},
			Files: []model.FileFacts{{Reqs: []model.ReqFact{{
				ID: "SYS-001", Kind: model.KindRequirement, File: "/docs/sys/sys.md",
			}}}},
		},
		{
			Path:   "/docs/sec",
			XReqmd: &model.XReqmd{DocumentID: "sec-doc", Type: "sec-type"},
			Files: []model.FileFacts{{Reqs: []model.ReqFact{{
				ID: "SEC-001", Kind: model.KindSection, File: "/docs/sec/sec.md",
				TraceRefs: []model.TraceRefFact{{Ref: "SYS-001"}},
			}}}},
		},
	}
	g, err = graph.NewFromFacts(facts, nil)
	if err != nil {
		t.Fatalf("NewFromFacts: %v", err)
	}
	if got := findingsWithCode(g, graph.CodeUndeclaredUpstream); len(got) != 0 {
		t.Errorf("section-node findings = %+v, want none", got)
	}
}

// TestUndeclaredUpstream_SkipsCaseKeyedTCNodeInAuthoredDocument pins that an
// authored TC: node (absent Synthetic/IsResult flags) is still skipped by
// outbound upstream enforcement, matching Graph.Synthetic.
func TestUndeclaredUpstream_SkipsCaseKeyedTCNodeInAuthoredDocument(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/sys", &model.XReqmd{DocumentID: "sys-doc", Type: "sys-type"},
			req("SYS-001", "/docs/sys/sys.md", map[string]any{}),
		),
		docWithXReqmd("/docs/other", &model.XReqmd{DocumentID: "other", Type: "other-type"},
			req("TC:BOOT", "/docs/other/other.md", map[string]any{"trace": []any{"SYS-001"}}),
		),
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := findingsWithCode(g, graph.CodeUndeclaredUpstream); len(got) != 0 {
		t.Errorf("authored TC: node findings = %+v, want none", got)
	}
}

// TestUndeclaredUpstream_TokenTargets pins that a type token covers every
// document of that type while a document-id token covers exactly one document.
func TestUndeclaredUpstream_TokenTargets(t *testing.T) {
	makeDocs := func(upstream []string) []model.Document {
		return []model.Document{
			docWithXReqmd("/docs/sys-a", &model.XReqmd{DocumentID: "sys-a", Type: "system-requirements"},
				req("SYS-A-001", "/docs/sys-a/sys.md", map[string]any{}),
			),
			docWithXReqmd("/docs/sys-b", &model.XReqmd{DocumentID: "sys-b", Type: "system-requirements"},
				req("SYS-B-001", "/docs/sys-b/sys.md", map[string]any{}),
			),
			docWithXReqmd("/docs/sw", &model.XReqmd{DocumentID: "sw", Type: "software-requirements", Upstream: upstream},
				req("SW-001", "/docs/sw/sw.md", map[string]any{"trace": []any{"SYS-A-001"}}),
				req("SW-002", "/docs/sw/sw.md", map[string]any{"trace": []any{"SYS-B-001"}}),
			),
		}
	}

	g, err := graph.New(makeDocs([]string{"system-requirements"}), nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := findingsWithCode(g, graph.CodeUndeclaredUpstream); len(got) != 0 {
		t.Errorf("type-token findings = %+v, want none", got)
	}

	g, err = graph.New(makeDocs([]string{"sys-a"}), nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got := findingsWithCode(g, graph.CodeUndeclaredUpstream)
	if len(got) != 1 || got[0].ReqID != "SW-002" {
		t.Errorf("document-id-token findings = %+v, want only SW-002", got)
	}
}

// TestRequiresTraceFrom_AndOrAndItemOverride pins the inbound coverage rules:
// multiple tokens AND, documents sharing a type OR, and a per-item list
// resolving through the same document-id/type resolver.
func TestRequiresTraceFrom_AndOrAndItemOverride(t *testing.T) {
	t.Run("and", func(t *testing.T) {
		makeDocs := func(swTraces bool) []model.Document {
			swAttrs := map[string]any{}
			if swTraces {
				swAttrs["trace"] = []any{"TOP-001"}
			}
			return []model.Document{
				docWithXReqmd("/docs/top", &model.XReqmd{DocumentID: "top", Type: "top-type"},
					req("TOP-001", "/docs/top/top.md", map[string]any{
						"requires-trace-from": []any{"system-requirements", "software-requirements"},
					}),
				),
				docWithXReqmd("/docs/sys", &model.XReqmd{DocumentID: "sys", Type: "system-requirements"},
					req("SYS-001", "/docs/sys/sys.md", map[string]any{"trace": []any{"TOP-001"}}),
				),
				docWithXReqmd("/docs/sw", &model.XReqmd{DocumentID: "sw", Type: "software-requirements"},
					req("SW-001", "/docs/sw/sw.md", swAttrs),
				),
			}
		}

		g, err := graph.New(makeDocs(true), nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if got := findingsWithCode(g, graph.CodeMissingCoverage); len(got) != 0 {
			t.Errorf("both satisfied: missing-coverage = %+v, want none", got)
		}

		g, err = graph.New(makeDocs(false), nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		got := findingsWithCode(g, graph.CodeMissingCoverage)
		if len(got) != 1 || got[0].ReqID != "TOP-001" ||
			got[0].Message != `no upstream trace: no approved requirement from "software-requirements" traces to this item` {
			t.Errorf("AND miss = %+v, want the software-requirements expectation only", got)
		}
	})

	t.Run("or", func(t *testing.T) {
		makeDocs := func(swATraces bool) []model.Document {
			swAAttrs := map[string]any{}
			if swATraces {
				swAAttrs["trace"] = []any{"TOP-001"}
			}
			return []model.Document{
				docWithXReqmd("/docs/top", &model.XReqmd{
					DocumentID: "top", Type: "top-type", RequiresTraceFrom: []string{"software-requirements"},
				},
					req("TOP-001", "/docs/top/top.md", map[string]any{}),
				),
				docWithXReqmd("/docs/sw-a", &model.XReqmd{DocumentID: "sw-a", Type: "software-requirements"},
					req("SW-A-001", "/docs/sw-a/sw.md", swAAttrs),
				),
				docWithXReqmd("/docs/sw-b", &model.XReqmd{DocumentID: "sw-b", Type: "software-requirements"},
					req("SW-B-001", "/docs/sw-b/sw.md", map[string]any{}),
				),
			}
		}

		g, err := graph.New(makeDocs(true), nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if got := findingsWithCode(g, graph.CodeMissingCoverage); len(got) != 0 {
			t.Errorf("OR satisfied by one document: missing-coverage = %+v, want none", got)
		}

		g, err = graph.New(makeDocs(false), nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if got := findingsWithCode(g, graph.CodeMissingCoverage); len(got) != 1 {
			t.Errorf("OR miss = %+v, want one missing-coverage finding", got)
		}
	})

	t.Run("item override", func(t *testing.T) {
		docs := []model.Document{
			docWithXReqmd("/docs/top", &model.XReqmd{
				DocumentID: "top", Type: "top-type", RequiresTraceFrom: []string{"system-requirements"},
			},
				req("TOP-001", "/docs/top/top.md", map[string]any{
					"requires-trace-from": []any{"software"},
				}),
			),
			docWithXReqmd("/docs/sw", &model.XReqmd{DocumentID: "software", Type: "software-requirements"},
				req("SW-001", "/docs/sw/sw.md", map[string]any{"trace": []any{"TOP-001"}}),
			),
		}
		g, err := graph.New(docs, nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		for _, r := range g.CheckResults() {
			if r.ReqID == "TOP-001" && (r.Code == graph.CodeMissingCoverage || r.Code == graph.CodeUnknownCoverageSource) {
				t.Errorf("item override should resolve document-id software, got %+v", r)
			}
		}
	})
}

// TestDocTokenCollision_NoDerivedDocumentID pins that directory names never
// become document-ids: only declared values participate in collision detection.
func TestDocTokenCollision_NoDerivedDocumentID(t *testing.T) {
	docs := []model.Document{
		docWithXReqmd("/docs/foo", &model.XReqmd{Type: "bar"},
			req("FOO-001", "/docs/foo/foo.md", map[string]any{}),
		),
		docWithXReqmd("/docs/bar", &model.XReqmd{Type: "foo"},
			req("BAR-001", "/docs/bar/bar.md", map[string]any{}),
		),
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := findingsWithCode(g, graph.CodeDocTokenCollision); len(got) != 0 {
		t.Errorf("directory names produced a doc-token-collision: %+v", got)
	}
}
