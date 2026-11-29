package reporter

import (
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
)

// TestExitCode_Strict pins the CI gate: without --strict a partial-subtree
// check that only reports warnings exits 0 (a false green), and INFO-level
// verdicts must never fail a run even in strict mode.
func TestExitCode_Strict(t *testing.T) {
	warnOnly := func(strict bool) Report {
		return Report{
			Strict: strict,
			GraphChecks: []graph.CheckResult{
				{Level: graph.LevelWarning, Code: graph.CodeBrokenRef, ReqID: "R1", Message: "broken reference"},
			},
		}
	}
	withoutStrict, withStrict := warnOnly(false), warnOnly(true)
	if got := withoutStrict.ExitCode(); got != 0 {
		t.Errorf("non-strict warnings = %d, want 0", got)
	}
	if got := withStrict.ExitCode(); got != 1 {
		t.Errorf("strict warnings = %d, want 1", got)
	}

	infoOnly := Report{
		Strict: true,
		GraphChecks: []graph.CheckResult{
			{Level: graph.LevelInfo, Code: graph.CodeVerdict, ReqID: "R1", Message: "verified: pass"},
		},
	}
	if got := infoOnly.ExitCode(); got != 0 {
		t.Errorf("strict INFO only = %d, want 0", got)
	}

	// Strict must not weaken the hard failures.
	strictValErr := Report{Strict: true, ValErrors: []ValidationError{{ReqID: "R1"}}}
	if got := strictValErr.ExitCode(); got != 1 {
		t.Errorf("strict validation error = %d, want 1", got)
	}
	strictParseErr := Report{Strict: true, ParseErrors: []ParseError{{File: "a.md"}}}
	if got := strictParseErr.ExitCode(); got != 2 {
		t.Errorf("strict parse error = %d, want 2", got)
	}
}

// TestFormatJSONTo_StrictFlag checks the machine-readable summary advertises the
// active gate, so an IDE or CI script can tell why exit_code is 1.
func TestFormatJSONTo_StrictFlag(t *testing.T) {
	r := &Report{Strict: true, GraphChecks: []graph.CheckResult{
		{Level: graph.LevelWarning, Code: graph.CodeUntraced, ReqID: "R1", Message: "untraced"},
	}}
	r.NewIndex()
	m := mustUnmarshal(t, jsonReport(t, r))
	summary := m["summary"].(map[string]any)
	if strict, _ := summary["strict"].(bool); !strict {
		t.Error(`summary.strict = false, want true`)
	}
	if m["exit_code"].(float64) != 1 {
		t.Errorf("exit_code = %v, want 1", m["exit_code"])
	}
}

// TestFormatTo_DocumentFindings checks document-scoped findings (a duplicate
// document-id or a dangling upstream source has no owning requirement) are
// rendered instead of being silently dropped.
func TestFormatTo_DocumentFindings(t *testing.T) {
	r := &Report{}
	r.GraphChecks = []graph.CheckResult{
		{
			Level:   graph.LevelError,
			Code:    graph.CodeDuplicateDocumentID,
			File:    "spec/b/schema.yaml",
			Message: `duplicate document-id "shared": already declared by spec/a`,
		},
		{
			Level:   graph.LevelWarning,
			Code:    graph.CodeDanglingUpstream,
			File:    "spec/c/schema.yaml",
			Message: `upstream source "../02-systm/" does not resolve to a discovered document`,
		},
	}
	r.NewIndex()

	text := textReport(t, r)
	for _, want := range []string{"Documents", "duplicate document-id", "does not resolve", "spec/b/schema.yaml"} {
		if !strings.Contains(text, want) {
			t.Errorf("text report missing %q:\n%s", want, text)
		}
	}

	m := mustUnmarshal(t, jsonReport(t, r))
	findings, _ := m["document_findings"].([]any)
	if len(findings) != 2 {
		t.Fatalf("document_findings = %d, want 2\n%s", len(findings), jsonReport(t, r))
	}
	first := findings[0].(map[string]any)
	if first["code"] != graph.CodeDuplicateDocumentID {
		t.Errorf("first finding code = %v, want %q", first["code"], graph.CodeDuplicateDocumentID)
	}
}
