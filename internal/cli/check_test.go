package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/repin"
	"github.com/dVoo/reqmd/internal/reporter"

	"github.com/spf13/cobra"
)

// jsonCheckSummary captures the parts of `check --json` output that the
// filter/disjoint tests assert on.
type jsonCheckSummary struct {
	Summary struct {
		Filter   string `json:"filter"`
		Total    int    `json:"total"`
		Valid    int    `json:"valid"`
		Warnings int    `json:"warnings"`
	} `json:"summary"`
	ExitCode int `json:"exit_code"`
}

func TestCheckCmd_FilterScopesValidation(t *testing.T) {
	root := writeVariantSpec(t)

	// Unfiltered: both requirements are validated.
	out, err := runCmd(t, newCheckCmd(), "--json", root)
	if err != nil {
		t.Fatalf("unfiltered check failed: %v\n%s", err, out)
	}
	var rep jsonCheckSummary
	if err = json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, out)
	}
	if rep.Summary.Total != 2 {
		t.Fatalf("unfiltered total = %d, want 2", rep.Summary.Total)
	}
	if rep.Summary.Valid != 2 {
		t.Fatalf("unfiltered valid = %d, want 2", rep.Summary.Valid)
	}
	if rep.Summary.Filter != "" {
		t.Fatalf("unfiltered filter = %q, want empty", rep.Summary.Filter)
	}

	// Filtered to Base: only SW-001 is validated, and the JSON summary
	// carries the filter expression (RFC §3.1).
	filter := `"Base" in variant`
	out, err = runCmd(t, newCheckCmd(), "--filter", filter, "--json", root)
	if err != nil {
		t.Fatalf("filtered check failed: %v\n%s", err, out)
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, out)
	}
	if rep.Summary.Total != 1 {
		t.Fatalf("filtered total = %d, want 1", rep.Summary.Total)
	}
	if rep.Summary.Filter != filter {
		t.Fatalf("filter field = %q, want %q", rep.Summary.Filter, filter)
	}
}

func TestCheckCmd_FilterUnknownAttributeFails(t *testing.T) {
	root := writeVariantSpec(t)
	_, err := runCmd(t, newCheckCmd(), "--filter", `nonexistent == "x"`, root)
	if err == nil {
		t.Fatal("expected compile-time error for unknown attribute")
	}
	if !strings.Contains(err.Error(), "unknown attribute") {
		t.Fatalf("error = %q, want mention of unknown attribute", err)
	}
}

func TestCheckCmd_FilterSyntaxErrorFails(t *testing.T) {
	root := writeVariantSpec(t)
	_, err := runCmd(t, newCheckCmd(), "--filter", `status ==`, root)
	if err == nil {
		t.Fatal("expected compile-time syntax error")
	}
}

// TestCheckCmd_FilterBuiltinTraceVar verifies the RFC §2.3 built-in
// attribute `trace` is accepted by the typo check even though it is not
// declared in the fixture schema.
func TestCheckCmd_FilterBuiltinTraceVar(t *testing.T) {
	root := writeDisjointSpec(t)
	out, err := runCmd(t, newCheckCmd(), "--filter", `"sys/SYS-001" in trace`, "--json", root)
	if err != nil {
		t.Fatalf("filter on built-in trace should compile: %v\n%s", err, out)
	}
	var rep jsonCheckSummary
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, out)
	}
	if rep.Summary.Total != 1 {
		t.Fatalf("trace filter total = %d, want 1 (only SW-001 traces to SYS-001)", rep.Summary.Total)
	}
}

func TestCheckCmd_DisjointCheckFlag(t *testing.T) {
	root := writeDisjointSpec(t)

	_, err := runCmd(t, newCheckCmd(), "--disjoint-check", "variant", root)
	if err == nil {
		t.Fatal("expected disjoint-attribute ERROR")
	}
	var exitErr *reporter.ExitCodeError
	if !errors.As(err, &exitErr) || exitErr.Code != 1 {
		t.Fatalf("error = %v, want ExitCodeError{Code: 1}", err)
	}
}

// TestCheckCmd_DisjointCheckClean verifies the disjoint check is off by
// default and passes when variants overlap.
func TestCheckCmd_DisjointCheckClean(t *testing.T) {
	root := writeDisjointSpec(t)
	if out, err := runCmd(t, newCheckCmd(), root); err != nil {
		t.Fatalf("check without --disjoint-check should pass: %v\n%s", err, out)
	}

	root = writeDisjointCleanSpec(t)
	if out, err := runCmd(t, newCheckCmd(), root); err != nil {
		t.Fatalf("disjoint check with overlapping variants should pass: %v\n%s", err, out)
	}
}

// TestCheckCmd_DisjointCheckSchemaDecl verifies the check is enabled via
// x-reqmd.disjoint-check in schema.yaml (RFC §3.5).
func TestCheckCmd_DisjointCheckSchemaDecl(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sys\n  disjoint-check: variant\n")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-001", "Platform", "status: approved\nvariant: [Premium]\n"))
	writeFile(t, root, "sw/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sw\n  type: software\n  upstream: [sys]\n  disjoint-check: variant\n")
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Base client", "status: approved\nvariant: [Base]\ntrace: [sys/SYS-001]\n"))

	_, err := runCmd(t, newCheckCmd(), root)
	if err == nil {
		t.Fatal("expected disjoint-attribute ERROR from schema declaration")
	}
	var exitErr *reporter.ExitCodeError
	if !errors.As(err, &exitErr) || exitErr.Code != 1 {
		t.Fatalf("error = %v, want ExitCodeError{Code: 1}", err)
	}
}

// TestCheckCmd_FilterWithResults verifies the --filter + --results
// interplay: a measure in the filter set reports its failing verdict even
// though the synthesized RESULT node is not itself in the filter set; a
// measure excluded by the filter is not reported.
func TestCheckCmd_FilterWithResults(t *testing.T) {
	root := writeMeasureSpec(t)
	results := writeManualResult(t, "SW-001", "fail")

	// Measure in the filter set → failing verdict reported (exit 1).
	_, err := runCmd(t, newCheckCmd(), "--results", results, "--filter", `"Base" in variant`, root)
	if err == nil {
		t.Fatal("expected failing-verdict ERROR for SW-001")
	}
	var exitErr *reporter.ExitCodeError
	if !errors.As(err, &exitErr) || exitErr.Code != 1 {
		t.Fatalf("error = %v, want ExitCodeError{Code: 1}", err)
	}

	// Measure excluded by the filter → no verdict checks, clean run.
	out, err := runCmd(t, newCheckCmd(), "--results", results, "--filter", `"Premium" in variant`, "--json", root)
	if err != nil {
		t.Fatalf("filtered-out measure should not fail: %v\n%s", err, out)
	}
	var rep jsonCheckSummary
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, out)
	}
	if rep.Summary.Total != 0 {
		t.Fatalf("Premium-filtered total = %d, want 0", rep.Summary.Total)
	}
}

// TestCheckCmd_RequiresTraceFromDocumentDefault verifies the
// x-reqmd.requires-trace-from document default end-to-end through schema.yaml:
// a requirement without its own attribute inherits the default.
func TestCheckCmd_RequiresTraceFromDocumentDefault(t *testing.T) {
	writeSpec := func(traceToSystem bool) string {
		root := t.TempDir()
		writeFile(t, root, "sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sys\n  type: system\n  requires-trace-from: [software]\n")
		// SYS-001 declares no requires-trace-from; it inherits [software]
		// from the document default.
		writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-001", "Platform", "status: approved\n"))
		writeFile(t, root, "sw/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sw\n  type: software\n  upstream: [sys]\n")
		trace := ""
		if traceToSystem {
			trace = "trace: [sys/SYS-001]\n"
		}
		writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Client", "status: approved\n"+trace))
		return root
	}

	// Covered: the inherited [software] default is satisfied.
	out, err := runCmd(t, newCheckCmd(), writeSpec(true))
	if err != nil {
		t.Fatalf("check with satisfied document default should pass: %v\n%s", err, out)
	}
	if strings.Contains(out, "no upstream trace") {
		t.Errorf("unexpected coverage warning with satisfied default:\n%s", out)
	}

	// Uncovered: no software requirement traces to SYS-001 → WARNING (exit 0).
	out, err = runCmd(t, newCheckCmd(), writeSpec(false))
	if err != nil {
		t.Fatalf("coverage warnings should not fail the run: %v\n%s", err, out)
	}
	if !strings.Contains(out, `no upstream trace: no approved requirement from "software" traces to this item`) {
		t.Errorf("expected inherited-default coverage warning, got:\n%s", out)
	}
}

// writeUnboundResultsDir creates a results dir containing one CTRF report
// whose test declares x-reqmd but binds to nothing (case only). Returns the
// results dir path.
func writeUnboundResultsDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "run.ctrf.json", `{
		"results": {
			"tool": {"name": "gotest"},
			"summary": {"tests": 1, "passed": 1},
			"tests": [{
				"name": "Boot", "status": "passed", "duration": 1,
				"extra": {"x-reqmd": {"case": "BOOT-TIME"}}
			}]
		}
	}`)
	return dir
}

// TestCheckCmd_IgnoreCode verifies unbound-result warnings surface by default
// and are dropped by --ignore unbound-result.
func TestCheckCmd_IgnoreCode(t *testing.T) {
	root := writeMeasureSpec(t)
	results := writeUnboundResultsDir(t)

	countWarnings := func(args ...string) int {
		t.Helper()
		out, err := runCmd(t, newCheckCmd(), append(args, "--json", root)...)
		if err != nil {
			t.Fatalf("check should pass: %v\n%s", err, out)
		}
		var rep jsonCheckSummary
		if err := json.Unmarshal([]byte(out), &rep); err != nil {
			t.Fatalf("unmarshal: %v\n%s", err, out)
		}
		return rep.Summary.Warnings
	}

	if w := countWarnings("--results", results); w != 1 {
		t.Errorf("warnings without flag = %d, want 1 (unbound-result)", w)
	}
	if w := countWarnings("--results", results, "--ignore", "unbound-result"); w != 0 {
		t.Errorf("warnings with --ignore unbound-result = %d, want 0", w)
	}

	// --ignore drops the finding before the exit code is computed, so --strict
	// stops failing on it.
	if out, err := runCmd(t, newCheckCmd(), "--results", results, "--strict", root); err == nil {
		t.Fatalf("--strict should fail on the unbound-result warning, got exit nil\n%s", out)
	}
	if out, err := runCmd(t, newCheckCmd(), "--results", results, "--strict", "--ignore", "unbound-result", root); err != nil {
		t.Fatalf("--ignore must drop the finding before the exit code: %v\n%s", err, out)
	}
}

// TestCheckCmd_RelaxedFilterAllowsUndeclared pins the --relaxed-filter
// contract: an attribute present on requirements but declared in no
// schema.yaml is rejected by the default typo check and accepted — with a
// warning instead of an error — when the flag is set.
func TestCheckCmd_RelaxedFilterAllowsUndeclared(t *testing.T) {
	root := t.TempDir()
	// No additionalProperties: false, so the undeclared attribute itself
	// still validates; only the filter typo check is under test here.
	writeFile(t, root, "req/schema.yaml", `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Test Requirements"
type: object
`)
	writeFile(t, root, "req/req.md", "# Spec\n\n"+
		mdReq("REQ-001", "Owned by Alice", "status: approved\nowner: alice\n")+
		mdReq("REQ-002", "Owned by Bob", "status: approved\nowner: bob\n"))

	// Default (strict): `owner` is declared nowhere → compile-time error.
	if _, err := runCmd(t, newCheckCmd(), "--filter", `owner == "alice"`, root); err == nil {
		t.Fatal("strict mode should reject an attribute not declared in any schema")
	} else if !strings.Contains(err.Error(), "unknown attribute") {
		t.Fatalf("error = %q, want mention of unknown attribute", err)
	}

	// Relaxed: compiles and scopes validation to the matching requirement.
	out, err := runCmd(t, newCheckCmd(), "--filter", `owner == "alice"`, "--relaxed-filter", "--json", root)
	if err != nil {
		t.Fatalf("relaxed filter should succeed: %v\n%s", err, out)
	}
	var rep jsonCheckSummary
	if jerr := json.Unmarshal([]byte(out), &rep); jerr != nil {
		t.Fatalf("parsing JSON: %v\n%s", jerr, out)
	}
	if rep.Summary.Total != 1 {
		t.Fatalf("total = %d, want 1 (only REQ-001)", rep.Summary.Total)
	}
	if rep.Summary.Valid != 1 {
		t.Fatalf("valid = %d, want 1", rep.Summary.Valid)
	}
}

// writeWarningOnlySpec creates a two-document tree whose only finding is a
// WARNING: a mid-layer requirement with a broken reference. Without --strict
// this is a false green in CI.
func writeWarningOnlySpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sys\n  id-prefix: SYS-\n")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-001", "Platform", "status: approved\nvariant: [Base]\n"))
	writeFile(t, root, "sw/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sw\n  id-prefix: SW-\n  upstream: [sys]\n")
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Client", "status: approved\nvariant: [Base]\ntrace: [sys/SYS-001, sys/SYS-999]\n"))
	return root
}

// TestCheckCmd_ReportStreamsBeforeExitError pins the streaming contract of the
// check pipeline: the report is written to the command's writer during the run,
// and the exit-code error is returned afterwards, so no caller ever buffers a
// report string just to print it. The finding must be on the writer even though
// the run reports failure.
func TestCheckCmd_ReportStreamsBeforeExitError(t *testing.T) {
	root := writeDisjointSpec(t)

	out, err := runCmd(t, newCheckCmd(), "--disjoint-check", "variant", root)
	var exitErr *reporter.ExitCodeError
	if !errors.As(err, &exitErr) || exitErr.Code != 1 {
		t.Fatalf("error = %v, want ExitCodeError{Code: 1}", err)
	}
	if !strings.Contains(out, "disjoint-attribute") {
		t.Fatalf("report missing the disjoint finding:\n%s", out)
	}

	out, err = runCmd(t, newCheckCmd(), "--disjoint-check", "variant", "--json", root)
	var rep jsonCheckSummary
	// cobra appends the usage text to the same buffer on error, so decode the
	// report value only.
	if uerr := json.NewDecoder(strings.NewReader(out)).Decode(&rep); uerr != nil {
		t.Fatalf("json report is not complete: %v\n%s", uerr, out)
	}
	if rep.ExitCode != 1 {
		t.Fatalf("json exit_code = %d, want 1", rep.ExitCode)
	}
	if !errors.As(err, &exitErr) {
		t.Fatalf("error = %v, want ExitCodeError", err)
	}
}

// TestCheckCmd_StrictGate verifies --strict turns WARNING-only findings into a
// failing exit code while the default run stays green, and that the JSON
// summary advertises the gate.
func TestCheckCmd_StrictGate(t *testing.T) {
	root := writeWarningOnlySpec(t)

	out, err := runCmd(t, newCheckCmd(), "--json", root)
	if err != nil {
		t.Fatalf("default check should exit 0 on warnings: %v\n%s", err, out)
	}
	var rep struct {
		Summary struct {
			Warnings int  `json:"warnings"`
			Strict   bool `json:"strict"`
		} `json:"summary"`
		ExitCode int `json:"exit_code"`
	}
	if uerr := json.Unmarshal([]byte(out), &rep); uerr != nil {
		t.Fatalf("unmarshal: %v\n%s", uerr, out)
	}
	if rep.Summary.Warnings == 0 {
		t.Fatalf("fixture should produce a warning, got %s", out)
	}
	if rep.Summary.Strict || rep.ExitCode != 0 {
		t.Fatalf("default run: strict=%v exit_code=%d, want false/0", rep.Summary.Strict, rep.ExitCode)
	}

	out, err = runCmd(t, newCheckCmd(), "--strict", "--json", root)
	if err == nil {
		t.Fatalf("--strict should fail on a warning-only tree, got exit nil\n%s", out)
	}
	var exitErr *reporter.ExitCodeError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("--strict error = %v, want exit code 1", err)
	}
	// The cobra error line is appended to the captured output, so match the
	// JSON fields textually instead of unmarshalling the whole buffer.
	for _, want := range []string{`"strict": true`, `"exit_code": 1`} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %s\n%s", want, out)
		}
	}
}

// TestCheckCmd_MultiFileDocumentOrder pins the order a streamed Pass 1 has to
// preserve for the report: a document's files contribute their requirements in
// file order, and --filter narrows the view without reordering it.
func TestCheckCmd_MultiFileDocumentOrder(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", variantSchema+"x-reqmd:\n  document-id: sw\n")
	writeFile(t, root, "sw/a.md", "# Software A\n\n"+
		mdReq("SW-001", "First", "status: approved\nvariant: [Base]\n")+
		mdReq("SW-002", "Second", "status: approved\nvariant: [Premium]\n"))
	writeFile(t, root, "sw/b.md", "# Software B\n\n"+
		mdReq("SW-003", "Third", "status: approved\nvariant: [Base]\n"))

	// decodeIDs reads the requirement IDs of the first document section, which
	// the reporter emits in document order.
	decodeIDs := func(out string, args ...string) []string {
		t.Helper()
		var rep struct {
			Documents []struct {
				Requirements []struct {
					ID string `json:"id"`
				} `json:"requirements"`
			} `json:"documents"`
		}
		if err := json.Unmarshal([]byte(out), &rep); err != nil {
			t.Fatalf("unmarshal: %v\n%s", err, out)
		}
		if len(rep.Documents) != 1 {
			t.Fatalf("documents = %d, want 1", len(rep.Documents))
		}
		ids := make([]string, 0, len(rep.Documents[0].Requirements))
		for _, req := range rep.Documents[0].Requirements {
			ids = append(ids, req.ID)
		}
		return ids
	}

	out, err := runCmd(t, newCheckCmd(), "--json", root)
	if err != nil {
		t.Fatalf("check failed: %v\n%s", err, out)
	}
	if got, want := strings.Join(decodeIDs(out), ","), "SW-001,SW-002,SW-003"; got != want {
		t.Fatalf("requirement order = %s, want %s", got, want)
	}

	out, err = runCmd(t, newCheckCmd(), "--json", "--filter", `"Base" in variant`, root)
	if err != nil {
		t.Fatalf("filtered check failed: %v\n%s", err, out)
	}
	if got, want := strings.Join(decodeIDs(out), ","), "SW-001,SW-003"; got != want {
		t.Fatalf("filtered requirement order = %s, want %s", got, want)
	}
}

// writeBrokenSpecTree writes one document with a file that parses and a file
// whose reqmd block is not valid YAML: the tree every tree-reading command must
// report on rather than abort.
func writeBrokenSpecTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", variantSchema+"x-reqmd:\n  document-id: sw\n")
	writeFile(t, root, "sw/good.md", "# Software\n\n"+
		mdReq("SW-001", "Good", "status: approved\nvariant: [Base]\n"))
	writeFile(t, root, "sw/bad.md", "# Software B\n\n"+
		mdReq("SW-002", "Broken", "status: [unclosed\n"))
	return root
}

// requireExitCode asserts the process status a command returned.
func requireExitCode(t *testing.T, err error, want int) {
	t.Helper()
	var exitErr *reporter.ExitCodeError
	if !errors.As(err, &exitErr) {
		t.Fatalf("error = %v, want an exit code of %d", err, want)
	}
	if exitErr.Code != want {
		t.Fatalf("exit code = %d, want %d", exitErr.Code, want)
	}
}

// TestCheckCmd_ParseErrorReportsInsteadOfAborting pins the documented contract on
// check: a file that cannot be read or parsed is a parse error (exit 2), the
// report still exists, and --json still emits one object — the same path a
// schema that fails to compile already took.
func TestCheckCmd_ParseErrorReportsInsteadOfAborting(t *testing.T) {
	root := writeBrokenSpecTree(t)

	out, err := runCmd(t, newCheckCmd(), "--json", root)
	requireExitCode(t, err, 2)

	var rep struct {
		ParseErrors []struct {
			File    string `json:"file"`
			Message string `json:"message"`
		} `json:"parse_errors"`
		Summary struct {
			Total       int `json:"total"`
			ParseErrors int `json:"parse_errors"`
		} `json:"summary"`
		ExitCode int `json:"exit_code"`
	}
	if uerr := json.Unmarshal([]byte(out), &rep); uerr != nil {
		t.Fatalf("check --json is not one JSON object: %v\n%s", uerr, out)
	}
	if len(rep.ParseErrors) != 1 {
		t.Fatalf("parse_errors = %v, want the broken file", rep.ParseErrors)
	}
	if want := filepath.Join(root, "sw", "bad.md"); rep.ParseErrors[0].File != want {
		t.Errorf("parse error file = %q, want %q", rep.ParseErrors[0].File, want)
	}
	if !strings.HasPrefix(rep.ParseErrors[0].Message, "parsing: ") {
		t.Errorf("message = %q, want the parse verb and no repeated path", rep.ParseErrors[0].Message)
	}
	if rep.Summary.ParseErrors != 1 || rep.ExitCode != 2 {
		t.Errorf("summary = %+v, exit_code = %d; want 1 parse error and exit code 2", rep.Summary, rep.ExitCode)
	}
	// The file that parsed is still checked: the failure costs one file, not the tree.
	if rep.Summary.Total != 1 {
		t.Errorf("total = %d, want the one requirement that parsed", rep.Summary.Total)
	}

	// The text form prints a PARSE ERROR section and the same summary.
	out, err = runCmd(t, newCheckCmd(), root)
	requireExitCode(t, err, 2)
	if !strings.Contains(out, "PARSE ERROR — "+filepath.Join(root, "sw", "bad.md")) {
		t.Errorf("text report has no parse-error section:\n%s", out)
	}
	if !strings.Contains(out, "1 parse errors") {
		t.Errorf("text summary does not count the parse error:\n%s", out)
	}
}

// TestListStatsExportCmd_ParseErrorExitsTwo pins that the commands that print
// their own output format collect the same failure: they still write their
// documented output, and the run reports exit 2. `export json` is the exception:
// like `export html` it ships nothing rather than a partial set of tables.
func TestListStatsExportCmd_ParseErrorExitsTwo(t *testing.T) {
	root := writeBrokenSpecTree(t)

	cases := []struct {
		name string
		cmd  func() *cobra.Command
		args []string
		// exports is true for the export commands, whose documented output is
		// written files rather than stdout.
		exports bool
		// shipsNothing is true for the export that refuses to leave a partial
		// result behind: no file at all, only the reported errors.
		shipsNothing bool
		isJSON       bool
	}{
		{name: "ls", cmd: newListCmd},
		{name: "ls-json", cmd: newListCmd, args: []string{"--json"}, isJSON: true},
		{name: "stats", cmd: newStatsCmd},
		{name: "stats-json", cmd: newStatsCmd, args: []string{"--json"}, isJSON: true},
		{name: "export-csv", cmd: newCsvCmd, exports: true},
		{name: "export-json", cmd: newJSONCmd, exports: true, shipsNothing: true},
		{name: "export-html", cmd: newHTMLCmd, exports: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// One output directory per case, so a sibling export's files can never
			// satisfy this case's expectation.
			outDir := t.TempDir()
			args := append([]string{}, tc.args...)
			if tc.exports {
				args = append(args, "-o", outDir)
			}
			out, err := runCmd(t, tc.cmd(), append(args, root)...)
			requireExitCode(t, err, 2)
			if tc.exports {
				written, rerr := os.ReadDir(outDir)
				if rerr != nil {
					t.Fatalf("read output dir: %v", rerr)
				}
				if tc.shipsNothing {
					if len(written) != 0 {
						t.Fatalf("export wrote %d file(s) on a parse error, want none", len(written))
					}
					return
				}
				if len(written) == 0 {
					t.Fatal("no output written: the export must still run for the files that parsed")
				}
				return
			}
			if strings.TrimSpace(out) == "" {
				t.Fatalf("stdout is empty: the documented output must still be written")
			}
			if tc.isJSON && !json.Valid([]byte(out)) {
				t.Fatalf("stdout is not valid JSON:\n%s", out)
			}
		})
	}
}

// TestRepinCmd_ParseErrorEmitsEnvelope pins that repin reports the same failure
// the same way: its documented envelope is written (every list empty, --json
// still one object) and the run exits 2.
func TestRepinCmd_ParseErrorEmitsEnvelope(t *testing.T) {
	root := writeBrokenSpecTree(t)

	out, err := runCmd(t, newRepinCmd(), "--json", root)
	requireExitCode(t, err, 2)

	var envelope struct {
		Apply  *repin.ApplyReport `json:"apply"`
		ByFile map[string]int     `json:"by_file"`
		Deltas []json.RawMessage  `json:"deltas"`
	}
	if uerr := json.Unmarshal([]byte(out), &envelope); uerr != nil {
		t.Fatalf("repin --json is not one JSON object: %v\n%s", uerr, out)
	}
	if envelope.Apply != nil {
		t.Errorf("apply = %+v, want null: nothing was written", envelope.Apply)
	}
	if envelope.Deltas == nil || len(envelope.Deltas) != 0 {
		t.Errorf("deltas = %v, want an empty array", envelope.Deltas)
	}
	if envelope.ByFile == nil || len(envelope.ByFile) != 0 {
		t.Errorf("by_file = %v, want an empty object", envelope.ByFile)
	}
}

// writeDuplicateUnderFilterSpec creates three documents in which DUP-001 is
// declared twice: doc a holds the first (low priority) declaration with a trace
// to a missing requirement, doc b the second (high priority) one, and doc sys
// the trace target the second declaration resolves against.
func writeDuplicateUnderFilterSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sys\n  type: system\n  requires-trace-from: []\n")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+
		mdReq("SYS-001", "Platform", "status: approved\nvariant: [Base]\n"))
	writeFile(t, root, "a/schema.yaml", dupPrioritySchema+"\n  document-id: a\n  type: software\n  upstream: [sys]\n  requires-trace-from: []\n")
	writeFile(t, root, "a/a.md", "# A\n\n"+
		mdReq("DUP-001", "first", "status: approved\npriority: low\ntrace: [sys/GONE-001]\n"))
	writeFile(t, root, "b/schema.yaml", dupPrioritySchema+"\n  document-id: b\n  type: software\n  upstream: [sys]\n  requires-trace-from: []\n")
	writeFile(t, root, "b/b.md", "# B\n\n"+
		mdReq("DUP-001", "second", "status: approved\npriority: high\ntrace: [sys/SYS-001]\n"))
	return root
}

// dupPrioritySchema is the schema shared by the duplicate-ID fixture's two
// documents; the caller appends the document's own x-reqmd tail.
const dupPrioritySchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Test Requirements"
type: object
properties:
  priority:
    type: string
    enum: [low, high]
additionalProperties: false
x-reqmd:`

// TestCheckCmd_FilterScopesDuplicateIDDeclarations pins the check/ls agreement
// for a duplicated ID under --filter. The graph keeps the first declaration and
// drops the rest, so a filter that only matches the *dropped* declaration must
// not make the checks analyse the surviving declaration it excluded: doc a's
// declaration is low priority (filtered out) and carries a broken reference,
// doc b's is the high-priority declaration the filter selects. The view is
// therefore doc b's single requirement, exactly what ls lists, and the run is
// clean. Analysing doc a instead used to report its broken reference under the
// filtered ID and count it in summary.invalid.
func TestCheckCmd_FilterScopesDuplicateIDDeclarations(t *testing.T) {
	root := writeDuplicateUnderFilterSpec(t)
	filter := `priority == "high"`

	out, err := runCmd(t, newCheckCmd(), "--json", "--filter", filter, root)
	if err != nil {
		t.Fatalf("filtered check should be clean: %v\n%s", err, out)
	}
	var rep struct {
		Documents []struct {
			Path string `json:"path"`
			Reqs []struct {
				ID     string `json:"id"`
				Checks []struct {
					Code    string `json:"code"`
					Source  string `json:"source"`
					Message string `json:"message"`
				} `json:"checks"`
			} `json:"requirements"`
		} `json:"documents"`
		Summary struct {
			Total   int `json:"total"`
			Invalid int `json:"invalid"`
		} `json:"summary"`
		ExitCode int `json:"exit_code"`
	}
	if uerr := json.Unmarshal([]byte(out), &rep); uerr != nil {
		t.Fatalf("unmarshal: %v\n%s", uerr, out)
	}
	if rep.Summary.Total != 1 || rep.Summary.Invalid != 0 || rep.ExitCode != 0 {
		t.Fatalf("total/invalid/exit_code = %d/%d/%d, want 1/0/0\n%s",
			rep.Summary.Total, rep.Summary.Invalid, rep.ExitCode, out)
	}
	var shown []string
	for _, doc := range rep.Documents {
		for _, r := range doc.Reqs {
			shown = append(shown, doc.Path+":"+r.ID)
			for _, c := range r.Checks {
				t.Errorf("filtered-out declaration leaked a finding: %+v", c)
			}
		}
	}
	if len(shown) != 1 || !strings.HasSuffix(shown[0], "b:DUP-001") {
		t.Fatalf("filtered view = %v, want doc b's DUP-001 declaration", shown)
	}

	// ls selects the same declaration, so the two views hold one requirement.
	lsOut, err := runCmd(t, newListCmd(), "--json", "--filter", filter, root)
	if err != nil {
		t.Fatalf("ls --filter: %v", err)
	}
	var list struct {
		Documents []struct {
			Rows []struct {
				Kind string `json:"kind"`
				ID   string `json:"id"`
			} `json:"rows"`
		} `json:"documents"`
	}
	if uerr := json.Unmarshal([]byte(lsOut), &list); uerr != nil {
		t.Fatalf("unmarshal ls: %v\n%s", uerr, lsOut)
	}
	listed := 0
	for _, doc := range list.Documents {
		for _, row := range doc.Rows {
			if row.Kind == "req" {
				listed++
			}
		}
	}
	if listed != rep.Summary.Total {
		t.Fatalf("ls lists %d requirements, check counted %d", listed, rep.Summary.Total)
	}
}

// TestCheckCmd_DisjointCheckUnknownOrNonArrayErrors: a disjoint-check name no
// schema declares (a typo, or a rename that missed the schema) used to make the
// gate compare nothing and pass silently. A name declared as something other than
// an array is just as unusable. Both are startup errors naming the attribute.
func TestCheckCmd_DisjointCheckUnknownOrNonArrayErrors(t *testing.T) {
	nonArraySchema := `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Test Requirements"
type: object
properties:
  variant:
    type: string
`
	for _, tc := range []struct {
		name   string
		schema string
		flags  []string
		want   string
	}{
		{
			name:   "flag names an undeclared attribute",
			schema: variantSchema,
			flags:  []string{"--disjoint-check", "variants"},
			want:   `disjoint-check attribute "variants" is declared in no schema.yaml`,
		},
		{
			name:   "schema declares a non-array attribute",
			schema: variantSchema + "\nx-reqmd:\n  document-id: sw\n  disjoint-check: priority\n",
			want:   `disjoint-check attribute "priority" is declared in no schema.yaml`,
		},
		{
			name:   "a declared non-array attribute",
			schema: nonArraySchema + "\nx-reqmd:\n  document-id: sw\n  disjoint-check: variant\n",
			want:   `disjoint-check attribute "variant" is not an array in any schema.yaml`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, "sw/schema.yaml", tc.schema)
			writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Base client", "status: approved\nvariant: [Base]\n"))
			args := append(append([]string{}, tc.flags...), root)
			out, err := runCmd(t, newCheckCmd(), args...)
			if err == nil {
				t.Fatalf("check accepted a disjoint-check set the schemas cannot support:\n%s", out)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want one containing %q", err, tc.want)
			}
		})
	}
}

// TestCheckCmd_DisjointCheckDoesNotMaskSchemaError: a schema that does not
// compile is a PARSE ERROR (exit 2), and it declares none of its properties. The
// disjoint-check set was validated against the remaining schemas first, so a
// broken schema.yaml aborted the run with exit 1 and "declared in no
// schema.yaml" instead of the schema error that caused it. The set is validated
// only when every schema compiled — the rule --filter already follows.
func TestCheckCmd_DisjointCheckDoesNotMaskSchemaError(t *testing.T) {
	const brokenSchema = "title: [unclosed\n"
	brokenSpec := func(t *testing.T) string {
		t.Helper()
		root := t.TempDir()
		writeFile(t, root, "sw/schema.yaml", brokenSchema)
		writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Base client", "status: approved\nvariant: [Base]\n"))
		return root
	}
	tests := []struct {
		name string
		// spec builds the tree; the returned args are the flags to pass.
		spec func(t *testing.T) (root string, flags []string)
	}{
		{
			name: "--disjoint-check names an attribute only the broken schema declares",
			spec: func(t *testing.T) (string, []string) {
				return brokenSpec(t), []string{"--disjoint-check", "variant"}
			},
		},
		{
			name: "x-reqmd.disjoint-check in a healthy schema, attribute only in the broken one",
			spec: func(t *testing.T) (string, []string) {
				root := brokenSpec(t)
				writeFile(t, root, "sys/schema.yaml", `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "System Requirements"
type: object
properties:
  owner:
    type: string
x-reqmd:
  document-id: sys
  disjoint-check: variant
`)
				writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-001", "Platform", "status: approved\nowner: alice\n"))
				return root, nil
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root, flags := tc.spec(t)
			out, err := runCmd(t, newCheckCmd(), append(flags, root)...)
			if err == nil {
				t.Fatalf("check accepted a tree whose schema does not compile:\n%s", out)
			}
			var exitErr *reporter.ExitCodeError
			if !errors.As(err, &exitErr) || exitErr.Code != 2 {
				t.Fatalf("error = %v, want ExitCodeError{Code: 2}", err)
			}
			if strings.Contains(out, "disjoint-check attribute") {
				t.Errorf("output masks the schema failure with the disjoint-check error:\n%s", out)
			}
			if !strings.Contains(out, "compiling schema: ") {
				t.Errorf("output does not report the schema failure:\n%s", out)
			}
		})
	}
}
