package reporter

import (
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
)

// TestFindingsDetail_UndeclaredUpstreamIsTraceCheck pins that an
// undeclared-upstream finding is classified with the trace checks, so the
// requirement's status line points at the trace checks section.
func TestFindingsDetail_UndeclaredUpstreamIsTraceCheck(t *testing.T) {
	got := findingsDetail([]graph.CheckResult{{
		Level: graph.LevelError,
		Code:  graph.CodeUndeclaredUpstream,
	}})
	if want := "attributes valid (see trace checks below)"; got != want {
		t.Errorf("findingsDetail = %q, want %q", got, want)
	}
}
