package reporter

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// mustUnmarshal decodes JSON string into a map for assertion checks.
func mustUnmarshal(t *testing.T, raw string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("invalid JSON: %v\nraw:\n%s", err, raw)
	}
	return m
}

// The command paths stream into cmd.OutOrStdout(); the tests below render the
// same output through those streaming writers.
func textReport(t *testing.T, r *Report) string {
	t.Helper()
	var b strings.Builder
	if err := r.FormatTo(&b); err != nil {
		t.Fatalf("FormatTo: %v", err)
	}
	return b.String()
}

func jsonReport(t *testing.T, r *Report) string {
	t.Helper()
	var b strings.Builder
	if err := r.FormatJSONTo(&b); err != nil {
		t.Fatalf("FormatJSONTo: %v", err)
	}
	return b.String()
}

func listText(t *testing.T, docs []DocumentSummary) string {
	t.Helper()
	var b strings.Builder
	if err := FormatListTo(&b, docs); err != nil {
		t.Fatalf("FormatListTo: %v", err)
	}
	return b.String()
}

func listJSON(t *testing.T, docs []DocumentSummary) string {
	t.Helper()
	var b strings.Builder
	if err := FormatListJSONTo(&b, docs); err != nil {
		t.Fatalf("FormatListJSONTo: %v", err)
	}
	return b.String()
}

func statsText(t *testing.T, docs []DocumentSummary, totalReqs int) string {
	t.Helper()
	var b strings.Builder
	if err := FormatStatsTo(&b, docs, totalReqs); err != nil {
		t.Fatalf("FormatStatsTo: %v", err)
	}
	return b.String()
}

func statsJSON(t *testing.T, docs []DocumentSummary, totalReqs int) string {
	t.Helper()
	var b strings.Builder
	if err := FormatStatsJSONTo(&b, docs, totalReqs); err != nil {
		t.Fatalf("FormatStatsJSONTo: %v", err)
	}
	return b.String()
}

// --- ExitCode ---

func TestExitCode(t *testing.T) {
	tests := []struct {
		name   string
		report Report
		want   int
	}{
		{
			name:   "empty report returns 0",
			report: Report{},
			want:   0,
		},
		{
			name: "only validation errors returns 1",
			report: Report{
				ValErrors: []ValidationError{
					{File: "a.md", ReqID: "R1", Message: "bad"},
				},
			},
			want: 1,
		},
		{
			name: "only parse errors returns 2",
			report: Report{
				ParseErrors: []ParseError{
					{File: "a.md", Message: "unreadable"},
				},
			},
			want: 2,
		},
		{
			name: "both validation and parse errors returns 2",
			report: Report{
				ValErrors: []ValidationError{
					{File: "a.md", ReqID: "R1", Message: "bad"},
				},
				ParseErrors: []ParseError{
					{File: "b.md", Message: "unreadable"},
				},
			},
			want: 2,
		},
		{
			name: "all valid returns 0",
			report: Report{
				TotalReqs: 5,
			},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.report.ExitCode(); got != tt.want {
				t.Errorf("ExitCode() = %d, want %d", got, tt.want)
			}
		})
	}
}

// --- Format (empty) ---

func TestFormat_Empty(t *testing.T) {
	r := Report{}
	got := textReport(t, &r)
	if !strings.Contains(got, "Summary: 0 total, 0 valid, 0 invalid, 0 parse errors") {
		t.Errorf("empty report format should contain summary line\ngot:\n%s", got)
	}
}

// --- Format (validation errors) ---

func TestFormat_WithValidationErrors(t *testing.T) {
	r := Report{
		TotalReqs: 5,
		DocHeaders: []DocHeader{
			{Path: "docs", Title: "test", ReqCount: 5, ReqIDs: []string{"IVI-FUN-001", "IVI-FUN-002", "IVI-FUN-003", "IVI-FUN-004", "IVI-FUN-005"}},
		},
		ValErrors: []ValidationError{
			{File: "docs/ivi.md", ReqID: "IVI-FUN-001", Message: "missing required \"title\""},
			{File: "docs/ivi.md", ReqID: "IVI-FUN-003", Message: "missing required \"asil\""},
		},
	}
	r.NewIndex()
	got := textReport(t, &r)

	// Should show the doc header
	if !strings.Contains(got, "Schema : test") {
		t.Errorf("format should include Schema title\ngot:\n%s", got)
	}
	// Should contain per-req error lines with req IDs
	if !strings.Contains(got, "❌  IVI-FUN-001  missing required \"title\"") {
		t.Errorf("format should include first error\ngot:\n%s", got)
	}
	if !strings.Contains(got, "❌  IVI-FUN-003  missing required \"asil\"") {
		t.Errorf("format should include second error\ngot:\n%s", got)
	}
	// Should have ✅ for clean reqs
	if !strings.Contains(got, "✅  IVI-FUN-002") {
		t.Errorf("format should show clean reqs\ngot:\n%s", got)
	}
	// Should have correct summary counts
	if !strings.Contains(got, "Summary: 5 total, 3 valid, 2 invalid, 0 parse errors") {
		t.Errorf("format should show correct summary\ngot:\n%s", got)
	}
}

// --- Format (new format with DocHeaders) ---

func TestFormat_WithNewFormat(t *testing.T) {
	r := Report{
		TotalReqs: 2,
		DocHeaders: []DocHeader{
			{Path: "spec/example", Title: "ivi-srs-001 — IVI Attributes", ReqCount: 2, ReqIDs: []string{"R1", "R2"}},
		},
		ValErrors: []ValidationError{
			{File: "spec/example/ivi.md", ReqID: "R2", Message: "missing required: asil"},
		},
		GraphChecks: []graph.CheckResult{
			{Level: "WARNING", ReqID: "R1", File: "spec/example/ivi.md", Message: "reference SYS-001 not found"},
			{Level: "WARNING", ReqID: "R2", File: "spec/example/ivi.md", Message: "no upstream reference"},
		},
	}
	r.NewIndex()
	got := textReport(t, &r)

	// Should contain doc header fields
	if !strings.Contains(got, "Schema : ivi-srs-001") {
		t.Errorf("format should include Schema title\ngot:\n%s", got)
	}
	if !strings.Contains(got, "File   : spec/example") {
		t.Errorf("format should include File path\ngot:\n%s", got)
	}

	// R1 has trace warnings → ⚠ not ✅
	if !strings.Contains(got, "⚠  R1  attributes valid (see trace checks below)") {
		t.Errorf("format should show R1 with warning status\ngot:\n%s", got)
	}

	// R2 has a validation error → ❌
	if !strings.Contains(got, "❌  R2  missing required: asil") {
		t.Errorf("format should show R2 with error\ngot:\n%s", got)
	}

	// Graph warning message for R1
	if !strings.Contains(got, "reference SYS-001 not found") {
		t.Errorf("format should include graph warning message\ngot:\n%s", got)
	}

	// Graph warning message for R2 (missing-downstream WARNING)
	if !strings.Contains(got, "no upstream reference") {
		t.Errorf("format should include graph warning message\ngot:\n%s", got)
	}

	// Summary line
	if !strings.Contains(got, "Summary: 2 total, 1 valid, 1 invalid, 0 parse errors, 2 warnings") {
		t.Errorf("format should show correct summary\ngot:\n%s", got)
	}
}

// --- Duplicate requirement IDs ---

// A document holding the same requirement ID three times lists that ID three
// times in ReqIDs; every finding bucketed to the ID must still print once, and
// the ID counts as the one requirement it is — not as three.
func TestFormat_DuplicateReqIDPrintsFindingsOnce(t *testing.T) {
	r := Report{
		TotalReqs: 1,
		DocHeaders: []DocHeader{
			{Path: "spec/dup", Title: "dup-srs", ReqCount: 1, ReqIDs: []string{"DUP-001", "DUP-001", "DUP-001"}},
		},
		GraphChecks: []graph.CheckResult{
			{Level: graph.LevelError, Code: graph.CodeDuplicateID, ReqID: "DUP-001", File: "spec/dup/a.md", Message: "duplicate requirement ID: already defined in a.md"},
			{Level: graph.LevelWarning, Code: graph.CodeBrokenRef, ReqID: "DUP-001", File: "spec/dup/a.md", Message: "reference SYS-001 not found"},
		},
	}
	r.NewIndex()
	got := textReport(t, &r)

	for _, msg := range []string{"duplicate requirement ID", "reference SYS-001 not found"} {
		if n := strings.Count(got, msg); n != 1 {
			t.Errorf("finding %q printed %d times, want 1\ngot:\n%s", msg, n, got)
		}
	}
	// A duplicate ID is not a trace check: its declaration was dropped before
	// tracing, so the status line names it instead of pointing at the checks.
	if n := strings.Count(got, "DUP-001  duplicate ID (see findings below)"); n != 1 {
		t.Errorf("requirement line printed %d times, want 1\ngot:\n%s", n, got)
	}
	// The duplicated ID is one rendered requirement, invalid by its graph
	// error: the triple must not count the dropped declaration as a second one.
	if !strings.Contains(got, "Summary: 1 total, 0 valid, 1 invalid, 0 parse errors") {
		t.Errorf("summary should count the three declarations as one invalid requirement\ngot:\n%s", got)
	}
}

// TestFindingsDetail pins which annotation a requirement's status line carries
// when its findings are printed below it: a duplicate ID names itself, and a
// non-trace attribute check points at the findings rather than at trace checks
// that hold nothing for it. A duplicate outranks the generic wording.
func TestFindingsDetail(t *testing.T) {
	trace := graph.CheckResult{Level: graph.LevelWarning, Code: graph.CodeBrokenRef}
	dup := graph.CheckResult{Level: graph.LevelError, Code: graph.CodeDuplicateID}
	cases := []struct {
		name   string
		checks []graph.CheckResult
		want   string
	}{
		{"duplicate-id", []graph.CheckResult{dup}, "duplicate ID (see findings below)"},
		{"attribute-check", []graph.CheckResult{{Level: graph.LevelError, Code: graph.CodeMandatoryDisposition}}, "attributes valid (see findings below)"},
		{"trace-check", []graph.CheckResult{trace}, "attributes valid (see trace checks below)"},
		{"duplicate-and-trace", []graph.CheckResult{dup, trace}, "duplicate ID (see findings below)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := findingsDetail(tc.checks); got != tc.want {
				t.Errorf("findingsDetail = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFormatJSON_DuplicateReqIDRendersOnce(t *testing.T) {
	r := Report{
		TotalReqs: 1,
		DocHeaders: []DocHeader{
			{Path: "spec/dup", Title: "dup-srs", ReqCount: 1, ReqIDs: []string{"DUP-001", "DUP-001", "DUP-001"}},
		},
		GraphChecks: []graph.CheckResult{
			{Level: graph.LevelError, ReqID: "DUP-001", File: "spec/dup/a.md", Message: "duplicate requirement ID: already defined in a.md"},
		},
	}
	r.NewIndex()
	m := mustUnmarshal(t, jsonReport(t, &r))

	summary := m["summary"].(map[string]any)
	if summary["total"].(float64) != 1 || summary["valid"].(float64) != 0 || summary["invalid"].(float64) != 1 {
		t.Errorf("summary = %v, want 1 total, 0 valid, 1 invalid", summary)
	}

	reqs := m["documents"].([]any)[0].(map[string]any)["requirements"].([]any)
	if len(reqs) != 1 {
		t.Fatalf("requirements len = %d, want 1", len(reqs))
	}
	if checks := reqs[0].(map[string]any)["checks"].([]any); len(checks) != 1 {
		t.Fatalf("checks len = %d, want 1", len(checks))
	}
}

// --- Format (empty with DocHeaders) ---

func TestFormat_EmptyWithDocHeaders(t *testing.T) {
	r := Report{
		DocHeaders: []DocHeader{
			{Path: "spec/example", Title: "ivi-srs-001", ReqCount: 0},
		},
	}
	r.NewIndex()
	got := textReport(t, &r)

	// Should still show the doc header
	if !strings.Contains(got, "Schema : ivi-srs-001") {
		t.Errorf("format should include Schema title\ngot:\n%s", got)
	}
	if !strings.Contains(got, "File   : spec/example  (0 requirements)") {
		t.Errorf("format should include File path\ngot:\n%s", got)
	}

	// Should show empty summary
	if !strings.Contains(got, "Summary: 0 total, 0 valid, 0 invalid, 0 parse errors") {
		t.Errorf("empty report with doc headers should show zero summary\ngot:\n%s", got)
	}
}

// --- ExitCode with graph errors ---

func TestExitCode_GraphErrorChangesExitCode(t *testing.T) {
	r := Report{
		TotalReqs: 2,
		GraphChecks: []graph.CheckResult{
			{Level: "ERROR", ReqID: "R1", File: "spec/example/ivi.md", Message: "cycle detected: R1 → R2 → R1"},
		},
	}
	if got := r.ExitCode(); got != 1 {
		t.Errorf("ExitCode() with graph ERROR = %d, want 1", got)
	}
}

// --- Format (parse errors) ---

func TestFormat_WithParseErrors(t *testing.T) {
	r := Report{
		TotalReqs: 1,
		ParseErrors: []ParseError{
			{File: "docs/broken.md", Message: "yaml: line 3: unmarshal errors"},
		},
	}
	got := textReport(t, &r)

	if !strings.Contains(got, "PARSE ERROR") {
		t.Errorf("format should contain PARSE ERROR heading\ngot:\n%s", got)
	}
	if !strings.Contains(got, "docs/broken.md") {
		t.Errorf("format should contain the file path\ngot:\n%s", got)
	}
	if !strings.Contains(got, "yaml: line 3: unmarshal errors") {
		t.Errorf("format should contain the parse error message\ngot:\n%s", got)
	}
	if !strings.Contains(got, "Summary: 1 total, 1 valid, 0 invalid, 1 parse errors") {
		t.Errorf("format should show correct summary\ngot:\n%s", got)
	}
}

// --- FormatList ---

func TestFormatListTo(t *testing.T) {
	docs := []DocumentSummary{
		{
			Path:       "spec/example",
			Properties: []string{"status", "asil"},
			Rows: []NodeRow{
				{ID: "IVI-FUN-001", Attrs: map[string]any{"status": "approved", "asil": "B"}},
				{ID: "IVI-FUN-002", Attrs: map[string]any{"status": "draft", "asil": "A"}},
			},
		},
	}
	got := listText(t, docs)

	// Should contain document heading
	if !strings.Contains(got, "=== spec/example ===") {
		t.Errorf("list table should include document path heading\ngot:\n%s", got)
	}
	// Should contain header columns
	if !strings.Contains(got, "ID") {
		t.Errorf("list table should have ID header\ngot:\n%s", got)
	}
	if !strings.Contains(got, "status") {
		t.Errorf("list table should have status header\ngot:\n%s", got)
	}
	if !strings.Contains(got, "asil") {
		t.Errorf("list table should have asil header\ngot:\n%s", got)
	}
	// Should contain requirement IDs
	if !strings.Contains(got, "IVI-FUN-001") {
		t.Errorf("list table should contain IVI-FUN-001\ngot:\n%s", got)
	}
	if !strings.Contains(got, "IVI-FUN-002") {
		t.Errorf("list table should contain IVI-FUN-002\ngot:\n%s", got)
	}
	// Should contain attribute values
	if !strings.Contains(got, "approved") {
		t.Errorf("list table should contain 'approved'\ngot:\n%s", got)
	}
	if !strings.Contains(got, "draft") {
		t.Errorf("list table should contain 'draft'\ngot:\n%s", got)
	}
	if !strings.Contains(got, "B") {
		t.Errorf("list table should contain asil value B\ngot:\n%s", got)
	}
	if !strings.Contains(got, "A") {
		t.Errorf("list table should contain asil value A\ngot:\n%s", got)
	}
}

func TestFormatList_WithTitle(t *testing.T) {
	docs := []DocumentSummary{
		{
			Path:       "spec/example",
			Properties: []string{"status"},
			Rows: []NodeRow{
				{ID: "IVI-FUN-001", Title: "Login req", Attrs: map[string]any{"status": "approved"}},
				{ID: "IVI-FUN-002", Title: "", Attrs: map[string]any{"status": "draft"}},
			},
		},
	}
	got := listText(t, docs)

	// Row with title should show "ID: Title" format
	if !strings.Contains(got, "IVI-FUN-001: Login req") {
		t.Errorf("list table should show ID: Title when Title is present\ngot:\n%s", got)
	}
	// Row without title should show just ID
	if !strings.Contains(got, "IVI-FUN-002") {
		t.Errorf("list table should contain IVI-FUN-002\ngot:\n%s", got)
	}
}

func TestFormatListJSON_WithTitle(t *testing.T) {
	docs := []DocumentSummary{
		{
			Path:       "spec/example",
			Properties: []string{"status"},
			Rows: []NodeRow{
				{ID: "R1", Title: "Login req", Attrs: map[string]any{"status": "approved"}},
				{ID: "R2", Title: "", Attrs: map[string]any{"status": "draft"}},
			},
		},
	}
	got := listJSON(t, docs)
	m := mustUnmarshal(t, got)

	docsArr := m["documents"].([]any)
	doc := docsArr[0].(map[string]any)
	rows := doc["rows"].([]any)

	// R1 should have title field
	r1 := rows[0].(map[string]any)
	if r1["id"] != "R1" {
		t.Errorf("req[0] id = %v", r1["id"])
	}
	if r1["title"] != "Login req" {
		t.Errorf("req[0] title = %v, want 'Login req'", r1["title"])
	}
	// R2 should omit title when empty (omitempty)
	r2 := rows[1].(map[string]any)
	if r2["id"] != "R2" {
		t.Errorf("req[1] id = %v", r2["id"])
	}
	if _, hasTitle := r2["title"]; hasTitle {
		t.Errorf("req[1] should not have title field when empty, got title = %v", r2["title"])
	}
}

// --- FormatStats ---

func TestFormatStatsTo(t *testing.T) {
	docs := []DocumentSummary{
		{
			Path:       "spec/example",
			Properties: []string{"status"},
			ReqCount:   3,
			Rows: []NodeRow{
				{ID: "R1", Attrs: map[string]any{"status": "approved"}},
				{ID: "R2", Attrs: map[string]any{"status": "draft"}},
				{ID: "R3", Attrs: map[string]any{"status": "approved"}},
			},
		},
	}
	got := statsText(t, docs, 3)

	// Should contain total requirements line
	if !strings.Contains(got, "Requirements: 3") {
		t.Errorf("stats table should show Requirements: 3\ngot:\n%s", got)
	}
	// Should contain document count
	if !strings.Contains(got, "Documents:    1") {
		t.Errorf("stats table should show Documents: 1\ngot:\n%s", got)
	}
	// Should contain document heading with req count
	if !strings.Contains(got, "=== spec/example (3 reqs) ===") {
		t.Errorf("stats table should include doc heading\ngot:\n%s", got)
	}
	// Should contain property name
	if !strings.Contains(got, "status:") {
		t.Errorf("stats table should include property name 'status'\ngot:\n%s", got)
	}
	// Should contain grouped counts (approved: 2, draft: 1)
	if !strings.Contains(got, "approved") || !strings.Contains(got, "2") {
		t.Errorf("stats table should show approved count of 2\ngot:\n%s", got)
	}
	if !strings.Contains(got, "draft") || !strings.Contains(got, "1") {
		t.Errorf("stats table should show draft count of 1\ngot:\n%s", got)
	}
}

// --- JSON output ---

func TestFormatJSON_Simple(t *testing.T) {
	r := Report{
		TotalReqs: 5,
		DocHeaders: []DocHeader{
			{Path: "spec/example", Title: "ivi-srs-001", ReqCount: 5, ReqIDs: []string{"R1", "R2", "R3", "R4", "R5"}},
		},
		ValErrors: []ValidationError{
			{File: "spec/example/ivi.md", ReqID: "R1", Message: "missing required \"title\""},
		},
		GraphChecks: []graph.CheckResult{
			{Level: "WARNING", ReqID: "R2", File: "spec/example/ivi.md", Message: "broken reference: SYS-001"},
			{Level: "WARNING", ReqID: "R3", File: "spec/example/ivi.md", Message: "no upstream reference"},
		},
	}
	r.NewIndex()
	got := jsonReport(t, &r)
	m := mustUnmarshal(t, got)

	// Version
	if v := m["version"].(float64); v != 1 {
		t.Errorf("version = %v, want 1", v)
	}
	// Exit code
	if ec := m["exit_code"].(float64); ec != 1 {
		t.Errorf("exit_code = %v, want 1", ec)
	}
	// Summary
	sm := m["summary"].(map[string]any)
	if sm["total"].(float64) != 5 {
		t.Errorf("summary.total = %v, want 5", sm["total"])
	}
	if sm["invalid"].(float64) != 1 {
		t.Errorf("summary.invalid = %v, want 1", sm["invalid"])
	}
	if sm["warnings"].(float64) != 2 {
		t.Errorf("summary.warnings = %v, want 2", sm["warnings"])
	}
	// Documents
	docs := m["documents"].([]any)
	if len(docs) != 1 {
		t.Fatalf("documents len = %d, want 1", len(docs))
	}
	doc := docs[0].(map[string]any)
	if doc["path"] != "spec/example" {
		t.Errorf("doc path = %v", doc["path"])
	}
	// Requirements
	reqs := doc["requirements"].([]any)
	if len(reqs) != 5 {
		t.Fatalf("requirements len = %d, want 5", len(reqs))
	}
	// R1 = has schema validation error
	r1 := reqs[0].(map[string]any)
	if r1["valid"] != false {
		t.Errorf("R1 valid = %v, want false", r1["valid"])
	}
	r1checks := r1["checks"].([]any)
	if len(r1checks) < 1 {
		t.Fatal("R1 should have at least 1 check")
	}
	c0 := r1checks[0].(map[string]any)
	if c0["level"] != "ERROR" {
		t.Errorf("R1 check[0] level = %v, want ERROR", c0["level"])
	}
	// R2 = valid with trace warning
	r2 := reqs[1].(map[string]any)
	if r2["valid"] != true {
		t.Errorf("R2 valid = %v, want true", r2["valid"])
	}
	r2checks := r2["checks"].([]any)
	if len(r2checks) != 1 {
		t.Fatalf("R2 checks len = %d, want 1", len(r2checks))
	}
	chk := r2checks[0].(map[string]any)
	if chk["level"] != "WARNING" {
		t.Errorf("R2 check level = %v", chk["level"])
	}
	// Parse errors should be empty
	pes := m["parse_errors"].([]any)
	if len(pes) != 0 {
		t.Errorf("parse_errors len = %d, want 0", len(pes))
	}
}

func TestFormatJSON_Empty(t *testing.T) {
	r := Report{}
	r.NewIndex()
	got := jsonReport(t, &r)
	m := mustUnmarshal(t, got)

	if v := m["version"].(float64); v != 1 {
		t.Errorf("version = %v, want 1", v)
	}
	if ec := m["exit_code"].(float64); ec != 0 {
		t.Errorf("exit_code = %v, want 0", ec)
	}
	sm := m["summary"].(map[string]any)
	if sm["total"].(float64) != 0 {
		t.Errorf("summary.total = %v, want 0", sm["total"])
	}
}

func TestFormatJSON_ParseErrors(t *testing.T) {
	r := Report{
		ParseErrors: []ParseError{
			{File: "broken.md", Message: "yaml: line 3: unmarshal errors"},
		},
	}
	got := jsonReport(t, &r)
	m := mustUnmarshal(t, got)

	if ec := m["exit_code"].(float64); ec != 2 {
		t.Errorf("exit_code = %v, want 2", ec)
	}
	pes := m["parse_errors"].([]any)
	if len(pes) != 1 {
		t.Fatalf("parse_errors len = %d, want 1", len(pes))
	}
	pe := pes[0].(map[string]any)
	if pe["file"] != "broken.md" {
		t.Errorf("parse_error file = %v", pe["file"])
	}
}

// TestFormatJSON_GraphErrors pins the summary of a report whose only failure is
// a graph ERROR on a requirement that passed the schema. The old numbers were
// 2 valid + 1 invalid for one invalid requirement: the same requirement was
// counted as valid (Pass 1 clean) and as invalid (graph error) at once. The
// requirement is invalid exactly once, so valid is 2-1 and the triple closes.
func TestFormatJSON_GraphErrors(t *testing.T) {
	r := Report{
		TotalReqs: 2,
		DocHeaders: []DocHeader{
			{Path: "docs", Title: "test", ReqCount: 2, ReqIDs: []string{"A", "B"}},
		},
		GraphChecks: []graph.CheckResult{
			{Level: "ERROR", ReqID: "A", File: "docs/a.md", Message: "circular dependency detected: A->B->A"},
		},
	}
	r.NewIndex()
	got := jsonReport(t, &r)
	m := mustUnmarshal(t, got)

	if ec := m["exit_code"].(float64); ec != 1 {
		t.Errorf("exit_code with graph error = %v, want 1", ec)
	}
	sm := m["summary"].(map[string]any)
	total, valid, invalid := int(sm["total"].(float64)), int(sm["valid"].(float64)), int(sm["invalid"].(float64))
	if total != 2 || valid != 1 || invalid != 1 {
		t.Errorf("summary = %d total, %d valid, %d invalid; want 2 total, 1 valid, 1 invalid", total, valid, invalid)
	}
	if total != valid+invalid {
		t.Errorf("summary is not self-consistent: %d total != %d valid + %d invalid", total, valid, invalid)
	}
	if !strings.Contains(textReport(t, &r), "Summary: 2 total, 1 valid, 1 invalid, 0 parse errors") {
		t.Errorf("text summary disagrees with the JSON summary\ngot:\n%s", textReport(t, &r))
	}
}

func TestFormatListJSONTo(t *testing.T) {
	docs := []DocumentSummary{
		{
			Path:       "spec/example",
			Properties: []string{"status", "asil"},
			Rows: []NodeRow{
				{ID: "R1", Attrs: map[string]any{"status": "approved", "asil": "B"}},
				{ID: "R2", Attrs: map[string]any{"status": "draft"}},
			},
		},
	}
	got := listJSON(t, docs)
	m := mustUnmarshal(t, got)

	docsArr := m["documents"].([]any)
	if len(docsArr) != 1 {
		t.Fatalf("documents len = %d, want 1", len(docsArr))
	}
	doc := docsArr[0].(map[string]any)
	if doc["path"] != "spec/example" {
		t.Errorf("path = %v", doc["path"])
	}
	rows := doc["rows"].([]any)
	if len(rows) != 2 {
		t.Fatalf("requirements len = %d, want 2", len(rows))
	}
	r1 := rows[0].(map[string]any)
	if r1["id"] != "R1" {
		t.Errorf("req[0] id = %v", r1["id"])
	}
}

func TestFormatStatsJSONTo(t *testing.T) {
	docs := []DocumentSummary{
		{
			Path:       "spec/example",
			Properties: []string{"status"},
			ReqCount:   3,
			Rows: []NodeRow{
				{ID: "R1", Attrs: map[string]any{"status": "approved"}},
				{ID: "R2", Attrs: map[string]any{"status": "draft"}},
				{ID: "R3", Attrs: map[string]any{"status": "approved"}},
			},
		},
	}
	got := statsJSON(t, docs, 3)
	m := mustUnmarshal(t, got)

	if m["total_requirements"].(float64) != 3 {
		t.Errorf("total_requirements = %v, want 3", m["total_requirements"])
	}
	if m["total_documents"].(float64) != 1 {
		t.Errorf("total_documents = %v, want 1", m["total_documents"])
	}
	docsArr := m["documents"].([]any)
	doc := docsArr[0].(map[string]any)
	astats := doc["attribute_stats"].(map[string]any)
	statusCounts := astats["status"].(map[string]any)
	if statusCounts["approved"].(float64) != 2 {
		t.Errorf("approved count = %v, want 2", statusCounts["approved"])
	}
	if statusCounts["draft"].(float64) != 1 {
		t.Errorf("draft count = %v, want 1", statusCounts["draft"])
	}
}

func TestFormatTo_ResultsSection(t *testing.T) {
	r := &Report{}
	r.GraphChecks = []graph.CheckResult{
		{Level: graph.LevelWarning, Code: graph.CodeUnboundResult, Message: "unbound-result: CTRF test Boot declares x-reqmd but binds nothing"},
		{Level: graph.LevelError, Code: graph.CodeVersionPin, ReqID: "RESULT:TEST-001", Message: "outdated version pin: upstream TEST-001 is at v4, this requirement still pins ~3"},
	}

	text := textReport(t, r)
	if !strings.Contains(text, "Verification results") {
		t.Error("text report should include a Verification results section")
	}
	if !strings.Contains(text, "unbound-result:") || !strings.Contains(text, "RESULT:TEST-001") {
		t.Error("text results section should list the findings")
	}

	var parsed struct {
		Results []struct {
			ID      string `json:"id"`
			Level   string `json:"level"`
			Message string `json:"message"`
		} `json:"results"`
	}
	raw := jsonReport(t, r)
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, raw)
	}
	if len(parsed.Results) != 2 {
		t.Fatalf("results = %d, want 2", len(parsed.Results))
	}
	if parsed.Results[0].ID != "" || parsed.Results[1].ID != "RESULT:TEST-001" {
		t.Errorf("results IDs = %q, %q; want '' and RESULT:TEST-001", parsed.Results[0].ID, parsed.Results[1].ID)
	}
}

// TestFormatListTo_Golden pins the streamed table bytes directly. Column widths
// are constants, so a formatter regression is visible here without an A/B run
// against an old binary. The fixtures cover the shapes those widths were chosen
// for: a section row, a titled requirement, an absent attribute, a multi-line
// attribute value (printed raw, historical behaviour), and a value wider than
// its column (printed in full, never truncated).
func TestFormatListTo_Golden(t *testing.T) {
	cases := []struct {
		name string
		docs []DocumentSummary
		want string
	}{
		{
			name: "sections, titles, missing and sanitized multi-line attributes",
			docs: []DocumentSummary{{
				Path: "spec/example", Properties: []string{"note", "status"}, ReqCount: 2, ItemCount: 1,
				Rows: []NodeRow{
					{Kind: model.KindSection, Title: "Preamble"},
					{Kind: model.KindRequirement, ID: "REQ-001", Title: "First", Attrs: map[string]any{"note": "line one\nline two", "status": "approved"}},
					{Kind: model.KindRequirement, ID: "REQ-002", Attrs: map[string]any{"status": "draft"}},
				},
			}},
			// A multi-line value is sanitized: the row stays one line with a
			// fixed column count.
			want: "=== spec/example ===\nType       | ID                       | note         | status       | \n----------------------------------------------------------------------\nsection    | Preamble                 |              |              | \nreq        | REQ-001: First           | line one line two | approved     | \nreq        | REQ-002                  |              | draft        | \n\n",
		},
		{
			name: "value wider than its column",
			docs: []DocumentSummary{{
				Path: "spec/long", Properties: []string{"status"}, ReqCount: 1,
				Rows: []NodeRow{
					{Kind: model.KindRequirement, ID: "REQ-WITH-A-VERY-LONG-IDENTIFIER-THAT-EXCEEDS-THE-COLUMN", Title: "A title that runs past the id column width", Attrs: map[string]any{"status": "approved"}},
				},
			}},
			want: "=== spec/long ===\nType       | ID                       | status       | \n-------------------------------------------------------\nreq        | REQ-WITH-A-VERY-LONG-IDENTIFIER-THAT-EXCEEDS-THE-COLUMN: A title that runs past the id column width | approved     | \n\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf strings.Builder
			if err := FormatListTo(&buf, tc.docs); err != nil {
				t.Fatalf("FormatListTo: %v", err)
			}
			if got := buf.String(); got != tc.want {
				t.Errorf("FormatListTo bytes differ\n--- got ---\n%q\n--- want ---\n%q", got, tc.want)
			}
			if got := listText(t, tc.docs); got != tc.want {
				t.Errorf("FormatList bytes differ from the pinned table\n--- got ---\n%q", got)
			}
		})
	}
}

// TestFormatListTo_SanitizesMultilineAndPipe: a value carrying a newline,
// carriage return, tab or pipe used to break the row grid — the extra line had no
// columns at all and a pipe read as a separator. Each run of them collapses to a
// single space, so every row is one line with the header's column count.
func TestFormatListTo_SanitizesMultilineAndPipe(t *testing.T) {
	docs := []DocumentSummary{{
		Path: "spec/example", Properties: []string{"note", "status"}, ReqCount: 2,
		Rows: []NodeRow{
			{Kind: model.KindRequirement, ID: "REQ-001", Attrs: map[string]any{"note": "a\r\nb\tc|d", "status": "approved"}},
			{Kind: model.KindRequirement, ID: "REQ-002", Attrs: map[string]any{"note": "plain", "status": "draft"}},
		},
	}}
	var buf bytes.Buffer
	if err := FormatListTo(&buf, docs); err != nil {
		t.Fatalf("FormatListTo: %v", err)
	}
	out := buf.String()
	if strings.ContainsAny(out, "\r\t") {
		t.Errorf("output carries a carriage return or tab: %q", out)
	}
	// header, separator, two rows, the document heading and the trailing blank.
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 5 {
		t.Fatalf("lines = %d, want 4 table lines + heading:\n%s", len(lines), out)
	}
	for _, line := range lines[1:] {
		if strings.HasPrefix(line, "---") {
			continue
		}
		// Type, ID and the document's properties, each with a trailing
		// separator.
		if got, want := strings.Count(line, "|"), len(docs[0].Properties)+2; got != want {
			t.Errorf("line %q has %d separators, want %d", line, got, want)
		}
	}
	if !strings.Contains(out, "a b c d") {
		t.Errorf("sanitized value missing from output:\n%s", out)
	}
}

// TestFormatListTo_SanitizesIDTitleAndPropertyNames: the ID/title column and the
// header row were printed raw, so a heading like `## R-1 | alpha: beta<TAB>` or a
// schema property named `a|b` added a column and the table stopped being a fixed
// grid. Both now go through sanitizeCell, so every row carries exactly the
// header's cell count — and a title without those characters is unchanged.
func TestFormatListTo_SanitizesIDTitleAndPropertyNames(t *testing.T) {
	docs := []DocumentSummary{{
		Path: "spec/example", Properties: []string{"a|b\tc", "status"}, ReqCount: 2,
		Rows: []NodeRow{
			{Kind: model.KindRequirement, ID: "R-1 | alpha", Title: "beta\tgamma\ndelta", Attrs: map[string]any{"a|b\tc": "x", "status": "approved"}},
			{Kind: model.KindRequirement, ID: "REQ-002", Title: "Plain title", Attrs: map[string]any{"status": "draft"}},
		},
	}}
	var buf strings.Builder
	if err := FormatListTo(&buf, docs); err != nil {
		t.Fatalf("FormatListTo: %v", err)
	}
	out := buf.String()
	if strings.ContainsAny(out, "\r\t") {
		t.Errorf("output carries a carriage return or tab: %q", out)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	// Document heading, header, separator, two rows.
	if len(lines) != 5 {
		t.Fatalf("lines = %d, want 5:\n%s", len(lines), out)
	}
	wantCells := len(docs[0].Properties) + 3 // Type, ID + one per property + the empty tail
	for _, line := range lines[1:] {
		if strings.HasPrefix(line, "---") {
			continue
		}
		if got := len(strings.Split(line, "|")); got != wantCells {
			t.Errorf("line %q has %d cells, want %d", line, got, wantCells)
		}
	}
	if !strings.Contains(out, "R-1 alpha: beta gamma delta") {
		t.Errorf("sanitized ID/title cell missing from output:\n%s", out)
	}
	// A plain ID and title is byte-identical to the unsanitized rendering.
	plain := DocumentSummary{
		Path: "spec/plain", Properties: []string{"status"}, ReqCount: 1,
		Rows: []NodeRow{
			{Kind: model.KindRequirement, ID: "REQ-001", Title: "First", Attrs: map[string]any{"status": "approved"}},
		},
	}
	var plainBuf strings.Builder
	if err := FormatListTo(&plainBuf, []DocumentSummary{plain}); err != nil {
		t.Fatalf("FormatListTo: %v", err)
	}
	want := "=== spec/plain ===\n" +
		"Type       | ID                       | status       | \n" +
		"-------------------------------------------------------\n" +
		"req        | REQ-001: First           | approved     | \n" +
		"\n"
	if got := plainBuf.String(); got != want {
		t.Errorf("plain table changed\n--- got ---\n%q\n--- want ---\n%q", got, want)
	}
}
