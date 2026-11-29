package reporter

import (
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// TestBuild_ValidCountsInvalidOnce pins the summary contract the streamed check
// and the resident workspace share: a requirement with several Pass-1 findings
// is invalid once, and a document whose schema failed to compile lists its
// requirements without counting or validating them.
func TestBuild_ValidCountsInvalidOnce(t *testing.T) {
	docs := []model.DocFacts{
		{
			Path:        "sys",
			SchemaTitle: "System",
			Files: []model.FileFacts{{
				Reqs: []model.ReqFact{{ID: "SYS-001"}, {ID: "SYS-002"}},
				ValErrors: []model.FactFinding{
					{File: "sys/a.md", ReqID: "SYS-001", Message: "one"},
					{File: "sys/a.md", ReqID: "SYS-001", Message: "two"},
				},
			}},
		},
		{
			Path:      "broken",
			SchemaErr: "bad $ref",
			Files: []model.FileFacts{{
				Reqs: []model.ReqFact{{ID: "BRK-001"}},
			}},
		},
	}

	r := Build(docs, nil, "", nil, []graph.CheckResult{{Level: graph.LevelWarning, ReqID: "SYS-002"}}, false)

	if r.TotalReqs != 2 {
		t.Errorf("TotalReqs = %d, want 2 (the unvalidated document is not counted)", r.TotalReqs)
	}
	if len(r.ValErrors) != 2 {
		t.Errorf("ValErrors = %d, want both findings kept", len(r.ValErrors))
	}
	if len(r.DocHeaders) != 2 || r.DocHeaders[1].ReqCount != 1 || !r.DocHeaders[1].Unvalidated {
		t.Errorf("DocHeaders = %+v, want the schema-error document listed with 1 unvalidated req", r.DocHeaders)
	}
	if len(r.ParseErrors) != 1 || r.ParseErrors[0].File != "broken" {
		t.Errorf("ParseErrors = %+v, want one schema error for broken", r.ParseErrors)
	}
	if got := textReport(t, r); !strings.Contains(got, "Summary: 2 total, 1 valid, 1 invalid, 1 parse errors") {
		t.Errorf("summary should count SYS-001 invalid once\ngot:\n%s", got)
	}
}

// TestBuild_SummaryTripleSelfConsistent pins the summary as one consistent
// triple: a document that declares the same ID twice and fails both
// declarations is one requirement, invalid once, so total == valid + invalid in
// both renderings. The old expectation was 3 total / 2 valid / 1 invalid: it
// counted the duplicated ID's two declarations and reported the ID as valid and
// invalid at the same time.
func TestBuild_SummaryTripleSelfConsistent(t *testing.T) {
	docs := []model.DocFacts{{
		Path:        "dup",
		SchemaTitle: "Dup",
		Files: []model.FileFacts{{
			Reqs: []model.ReqFact{{ID: "DUP-001"}, {ID: "DUP-001"}, {ID: "DUP-002"}},
			ValErrors: []model.FactFinding{
				{File: "dup/a.md", ReqID: "DUP-001", Message: "missing required \"title\""},
				{File: "dup/b.md", ReqID: "DUP-001", Message: "missing required \"asil\""},
			},
		}},
	}}

	r := Build(docs, nil, "", nil, nil, false)

	if r.DocHeaders[0].ReqCount != 2 || len(r.DocHeaders[0].ReqIDs) != 2 {
		t.Errorf("ReqCount/ReqIDs = %d/%v, want 2/[DUP-001 DUP-002]", r.DocHeaders[0].ReqCount, r.DocHeaders[0].ReqIDs)
	}
	if got := textReport(t, r); !strings.Contains(got, "Summary: 2 total, 1 valid, 1 invalid, 0 parse errors") {
		t.Errorf("text summary should count the duplicated ID once\ngot:\n%s", got)
	}

	sm, _ := mustUnmarshal(t, jsonReport(t, r))["summary"].(map[string]any)
	total, valid, invalid := int(sm["total"].(float64)), int(sm["valid"].(float64)), int(sm["invalid"].(float64))
	if total != 2 || valid != 1 || invalid != 1 {
		t.Errorf("JSON summary = %d total, %d valid, %d invalid; want 2 total, 1 valid, 1 invalid", total, valid, invalid)
	}
	if total != valid+invalid {
		t.Errorf("summary is not self-consistent: %d total != %d valid + %d invalid", total, valid, invalid)
	}
}

// TestBuild_GraphErrorDoesNotAlsoCountValid is the duplicate-ID repro: the
// graph keeps the first declaration of an ID and reports the duplicate as an
// ERROR, so the report renders one row that is invalid. The old arithmetic
// reported "1 total, 1 valid, 1 invalid" — the same requirement valid and
// invalid at once.
func TestBuild_GraphErrorDoesNotAlsoCountValid(t *testing.T) {
	docs := []model.DocFacts{{
		Path:        "spec",
		SchemaTitle: "Demo",
		Files: []model.FileFacts{{
			Reqs: []model.ReqFact{{ID: "REQ-001"}, {ID: "REQ-001"}},
		}},
	}}
	checks := []graph.CheckResult{{
		Level: graph.LevelError, Code: graph.CodeDuplicateID, ReqID: "REQ-001",
		File: "spec/d.md", Message: "duplicate requirement ID: already defined in spec/d.md",
	}}

	r := Build(docs, nil, "", nil, checks, false)

	if r.TotalReqs != 1 {
		t.Errorf("TotalReqs = %d, want 1", r.TotalReqs)
	}
	if got := textReport(t, r); !strings.Contains(got, "Summary: 1 total, 0 valid, 1 invalid, 0 parse errors") {
		t.Errorf("the duplicate ID is one invalid requirement\ngot:\n%s", got)
	}

	// Same shape plus a clean requirement: the graph error costs exactly one
	// of the two counted requirements.
	docs[0].Files[0].Reqs = append(docs[0].Files[0].Reqs, model.ReqFact{ID: "REQ-002"})
	r = Build(docs, nil, "", nil, checks, false)
	if got := textReport(t, r); !strings.Contains(got, "Summary: 2 total, 1 valid, 1 invalid, 0 parse errors") {
		t.Errorf("summary should be 2 total, 1 valid, 1 invalid\ngot:\n%s", got)
	}
}

// TestBuild_NonRequirementFindingsDoNotInflateInvalid pins that graph findings
// with no counted requirement — document-level findings, results-level findings
// attributed to synthesized nodes, loader warnings — leave the summary triple
// at every-requirement-valid. They used to be added to invalid on top of
// TotalReqs-ValidReqs, so a clean tree with one document finding reported a
// smaller valid count than it had requirements.
func TestBuild_NonRequirementFindingsDoNotInflateInvalid(t *testing.T) {
	docs := []model.DocFacts{{
		Path:        "spec",
		SchemaTitle: "Demo",
		Files: []model.FileFacts{{
			Reqs: []model.ReqFact{{ID: "REQ-001"}, {ID: "REQ-002"}},
		}},
	}}
	checks := []graph.CheckResult{
		{Level: graph.LevelError, Code: graph.CodeDuplicateDocumentID, File: "spec/b/schema.yaml",
			Message: `document-id "demo" is declared twice`},
		{Level: graph.LevelError, Code: graph.CodeFailingVerdict, ReqID: "RESULT:TC-1",
			File: "ci.ctrf.json", Message: "failing verdict: rolled-up verification result is fail"},
		{Level: graph.LevelWarning, Code: graph.CodeUnboundResult, Message: "unbound-result: TEST-X declares x-reqmd but binds nothing"},
	}

	r := Build(docs, nil, "", nil, checks, false)

	if got := textReport(t, r); !strings.Contains(got, "Summary: 2 total, 2 valid, 0 invalid, 0 parse errors") {
		t.Errorf("document/results findings must not inflate invalid\ngot:\n%s", got)
	}
	if got := r.ExitCode(); got != 1 {
		t.Errorf("ExitCode = %d, want 1 (the findings still fail the run)", got)
	}
}

// TestBuild_SummaryMatchesRows pins the invariant on the builders' own output:
// the summary total is the number of rendered requirement rows, the document
// req_count fields add up to it, and valid + invalid closes the triple. A
// document whose schema failed to compile renders its rows (with no validity
// claim) but contributes to none of the three tallies.
func TestBuild_SummaryMatchesRows(t *testing.T) {
	docs := []model.DocFacts{
		{
			Path:        "spec/a",
			SchemaTitle: "A",
			Files: []model.FileFacts{{
				Reqs: []model.ReqFact{{ID: "A-1"}, {ID: "A-1"}, {ID: "A-2"}},
			}},
		},
		{
			Path:        "spec/b",
			SchemaTitle: "B",
			Files: []model.FileFacts{{
				Reqs: []model.ReqFact{{ID: "B-1"}, {ID: "B-2"}, {ID: "B-3"}},
				ValErrors: []model.FactFinding{
					{File: "spec/b/b.md", ReqID: "B-2", Message: "missing required \"title\""},
					{File: "spec/b/b.md", ReqID: "B-2", Message: "missing required \"asil\""},
				},
			}},
		},
		{
			Path:      "spec/broken",
			SchemaErr: "dangling $ref",
			Files: []model.FileFacts{{
				Reqs: []model.ReqFact{{ID: "BRK-1"}},
			}},
		},
	}
	checks := []graph.CheckResult{{
		Level: graph.LevelError, Code: graph.CodeDuplicateID, ReqID: "A-1",
		File: "spec/a/a.md", Message: "duplicate requirement ID: already defined in spec/a/a.md",
	}}

	r := Build(docs, nil, "", nil, checks, false)
	m := mustUnmarshal(t, jsonReport(t, r))
	summary := m["summary"].(map[string]any)
	total := int(summary["total"].(float64))
	valid := int(summary["valid"].(float64))
	invalid := int(summary["invalid"].(float64))

	reqCount, rows := 0, 0
	for _, doc := range m["documents"].([]any) {
		d := doc.(map[string]any)
		reqs := d["requirements"].([]any)
		if d["path"] == "spec/broken" {
			// Listed with its row, but counted in none of the tallies.
			if len(reqs) != 1 || d["req_count"].(float64) != 1 {
				t.Errorf("unvalidated document = %d rows, req_count %v; want 1/1", len(reqs), d["req_count"])
			}
			if _, present := reqs[0].(map[string]any)["valid"]; present {
				t.Errorf(`unvalidated row carries a "valid" field`)
			}
			continue
		}
		rows += len(reqs)
		reqCount += int(d["req_count"].(float64))
	}
	if rows != 5 {
		t.Fatalf("rendered rows of validated documents = %d, want 5 (2+3)", rows)
	}
	if reqCount != rows || reqCount != total {
		t.Errorf("sum of req_count = %d, rendered rows = %d, summary.total = %d; want all equal", reqCount, rows, total)
	}
	if total != 5 || valid != 3 || invalid != 2 {
		t.Errorf("summary = %d/%d/%d, want 5 total, 3 valid, 2 invalid", total, valid, invalid)
	}
	if total != valid+invalid {
		t.Errorf("summary is not self-consistent: %d total != %d valid + %d invalid", total, valid, invalid)
	}
}

// TestBuild_UnvalidatedDocumentOmitsValid is the schema-compile-failure repro:
// the document is listed with its requirement row, but the row claims nothing.
// The text form used to print "all attributes valid" for it while the summary
// counted it zero times.
func TestBuild_UnvalidatedDocumentOmitsValid(t *testing.T) {
	docs := []model.DocFacts{{
		Path:      "spec",
		SchemaErr: `resolving schema: JSON Pointer "/$defs/missing": no key "missing" in map`,
		Files: []model.FileFacts{{
			Reqs: []model.ReqFact{{ID: "D-001"}},
		}},
	}}

	r := Build(docs, nil, "", nil, nil, false)

	text := textReport(t, r)
	if !strings.Contains(text, "not validated: schema did not compile") {
		t.Errorf("text report must mark the requirement unvalidated\ngot:\n%s", text)
	}
	if strings.Contains(text, "all attributes valid") {
		t.Errorf("text report must not claim validity for an unvalidated requirement\ngot:\n%s", text)
	}

	doc := mustUnmarshal(t, jsonReport(t, r))["documents"].([]any)[0].(map[string]any)
	reqs := doc["requirements"].([]any)
	if len(reqs) != 1 {
		t.Fatalf("requirements = %d, want the single listed row", len(reqs))
	}
	req := reqs[0].(map[string]any)
	if _, present := req["valid"]; present {
		t.Errorf(`requirement %v carries a "valid" field, want it omitted`, req)
	}
	if doc["req_count"].(float64) != 1 {
		t.Errorf("req_count = %v, want 1 (the row is listed)", doc["req_count"])
	}
}
