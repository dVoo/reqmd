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

	if r.TotalReqs != 2 || r.ValidReqs != 1 {
		t.Errorf("Total/Valid = %d/%d, want 2/1", r.TotalReqs, r.ValidReqs)
	}
	if len(r.ValErrors) != 2 {
		t.Errorf("ValErrors = %d, want both findings kept", len(r.ValErrors))
	}
	if len(r.DocHeaders) != 2 || r.DocHeaders[1].ReqCount != 1 {
		t.Errorf("DocHeaders = %+v, want the schema-error document listed with 1 req", r.DocHeaders)
	}
	if len(r.ParseErrors) != 1 || r.ParseErrors[0].File != "broken" {
		t.Errorf("ParseErrors = %+v, want one schema error for broken", r.ParseErrors)
	}
}

// TestBuild_SummaryTripleSelfConsistent pins the summary as one consistent
// triple: a document that declares the same ID twice and fails both
// declarations counts that requirement once, so total == valid + invalid in
// both renderings instead of counting the duplicated ID's findings.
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

	if got := textReport(t, r); !strings.Contains(got, "Summary: 3 total, 2 valid, 1 invalid, 0 parse errors") {
		t.Errorf("text summary should count the duplicated ID once\ngot:\n%s", got)
	}

	sm, _ := mustUnmarshal(t, jsonReport(t, r))["summary"].(map[string]any)
	total, valid, invalid := int(sm["total"].(float64)), int(sm["valid"].(float64)), int(sm["invalid"].(float64))
	if total != 3 || valid != 2 || invalid != 1 {
		t.Errorf("JSON summary = %d total, %d valid, %d invalid; want 3 total, 2 valid, 1 invalid", total, valid, invalid)
	}
	if total != valid+invalid {
		t.Errorf("summary is not self-consistent: %d total != %d valid + %d invalid", total, valid, invalid)
	}
}
