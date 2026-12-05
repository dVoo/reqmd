package workspace

import (
	"context"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/reporter"
)

const testSchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "workspace-test"
title: "Workspace Test"
type: object
required: [priority]
properties:
  priority:
    type: string
    enum: [Low, High]
additionalProperties: false
`

// writeSpec creates a two-document V-model: sys ← sw, one requirement each.
func writeSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, "sys/schema.yaml", testSchema+"x-reqmd:\n  document-id: sys\n  level: system\n  id-prefix: SYS-\n")
	write(t, root, "sys/sys.md", "# System\n\n## SYS-001: Platform\n```reqmd\npriority: High\n```\nProse.\n")
	write(t, root, "sw/schema.yaml", testSchema+"x-reqmd:\n  document-id: sw\n  level: software\n  id-prefix: SW-\n  upstream:\n    sources:\n      - ../sys/\n")
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: Low\ntrace: [sys/SYS-001]\n```\nProse.\n")
	return root
}

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// reportText renders a report through the streaming writer the check command
// uses.
func reportText(t *testing.T, r *reporter.Report) string {
	t.Helper()
	var b strings.Builder
	if err := r.FormatTo(&b); err != nil {
		t.Fatalf("FormatTo: %v", err)
	}
	return b.String()
}

// freshReport opens a brand-new workspace over the current on-disk state and
// returns its formatted report, i.e. the answer a cold `reqmd check` gives.
func freshReport(t *testing.T, root string) string {
	t.Helper()
	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return reportText(t, ws.Report())
}

// TestApply_MatchesColdRun is the soundness contract of an incremental watch:
// after any edit, the resident report must be exactly what a fresh full run
// produces. Incremental speed may never weaken a check.
func TestApply_MatchesColdRun(t *testing.T) {
	root := writeSpec(t)
	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
		t.Fatalf("cold report mismatch:\n got:\n%s\nwant:\n%s", got, want)
	}

	cases := []struct {
		name   string
		mutate func()
	}{
		{
			name: "edit a requirement attribute",
			mutate: func() {
				write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: High\ntrace: [sys/SYS-001]\n```\nProse.\n")
			},
		},
		{
			name: "break a trace reference",
			mutate: func() {
				write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: Low\ntrace: [sys/SYS-999]\n```\nProse.\n")
			},
		},
		{
			name: "add a requirement",
			mutate: func() {
				write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: Low\ntrace: [sys/SYS-001]\n```\n\n## SW-002: Second\n```reqmd\npriority: High\ntrace: [sys/SYS-001]\n```\n")
			},
		},
		{
			name: "violate the schema",
			mutate: func() {
				write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: Extreme\ntrace: [sys/SYS-001]\n```\n")
			},
		},
		{
			name: "add a multi-file document file",
			mutate: func() {
				write(t, root, "sw/more.md", "# More\n\n## SW-010: Extra\n```reqmd\npriority: Low\ntrace: [sys/SYS-001]\n```\n")
			},
		},
		{
			name: "change the document schema",
			mutate: func() {
				write(t, root, "sw/schema.yaml", testSchema+"x-reqmd:\n  document-id: sw\n  level: software\n  id-prefix: SW-\n  upstream:\n    sources:\n      - ../sys/\n  requires-trace-from: []\n")
			},
		},
		{
			// A broken schema still lists its document's requirements in the
			// header (the cold run does), it just never counts or validates
			// them. The report must match the cold one either way.
			name: "break the document schema",
			mutate: func() {
				// Valid YAML, invalid JSON Schema: the document compiles to an
				// error, which is the case a cold check still lists IDs for.
				write(t, root, "sw/schema.yaml", "type: 42\n")
			},
		},
		{
			name: "delete a file from a multi-file document",
			mutate: func() {
				write(t, root, "sw/extra.md", "# Extra\n\n## SW-020: Extra\n```reqmd\npriority: Low\ntrace: [sys/SYS-001]\n```\n")
			},
		},
		{
			name: "delete a whole document directory",
			mutate: func() {
				if err := os.RemoveAll(filepath.Join(root, "sw")); err != nil {
					t.Fatal(err)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mutate()
			changed := changedPaths(t, root)
			res, err := ws.Apply(ChangeSet{Paths: changed, FullRescan: true})
			if err != nil {
				t.Fatalf("Apply: %v", err)
			}
			if res.Changed == 0 {
				t.Fatal("Apply reported no change")
			}
			if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
				t.Fatalf("report after %q differs from a cold run:\n got:\n%s\nwant:\n%s", tc.name, got, want)
			}
		})
	}
}

// changedPaths lists every currently watched file in the tree, which is a
// superset of what a watcher would report (Apply filters by content hash).
func changedPaths(t *testing.T, root string) []string {
	t.Helper()
	var paths []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil //nolint:nilerr // best-effort test helper
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

// TestApply_NoOpTouchDoesNothing pins the hash short-circuit: an editor touch
// or a duplicate event must not re-parse or re-check anything.
func TestApply_NoOpTouchDoesNothing(t *testing.T) {
	root := writeSpec(t)
	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	path := filepath.Join(root, "sw", "sw.md")
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
	res, err := ws.Apply(ChangeSet{Paths: []string{path}})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if res.Changed != 0 {
		t.Errorf("changed = %d, want 0 for a content-identical touch", res.Changed)
	}
}

// TestApply_SchemaEditInvalidatesDisjointCheck: a resident session that already
// carries a disjoint-check set must re-validate it even though the set itself did
// not change. Editing schema.yaml so the attribute is gone or no longer an array
// used to hit syncDisjoint's unchanged-set early return, so watch/serve stayed
// green on a tree a cold check rejects.
func TestApply_SchemaEditInvalidatesDisjointCheck(t *testing.T) {
	const variantProps = `  variant:
    type: %s
    items:
      type: string
`
	tests := []struct {
		name  string
		props string
		want  string
	}{
		{
			name:  "attribute retyped to a string",
			props: fmt.Sprintf(variantProps, "string"),
			want:  `disjoint-check attribute "variant" is not an array in any schema.yaml`,
		},
		{
			name:  "attribute removed from the schema",
			props: "  owner:\n    type: string\n",
			want:  `disjoint-check attribute "variant" is declared in no schema.yaml`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := func(props string) string {
				return `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Variant Requirements"
type: object
properties:
` + props + "x-reqmd:\n  document-id: sw\n  id-prefix: SW-\n  disjoint-check: variant\n"
			}
			root := t.TempDir()
			write(t, root, "sw/schema.yaml", schema(fmt.Sprintf(variantProps, "array")))
			write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\nstatus: approved\nvariant: [Base]\n```\n")

			ws, _, err := Open(Options{Root: root})
			if err != nil {
				t.Fatalf("Open on a valid disjoint-check set: %v", err)
			}

			schemaPath := filepath.Join(root, "sw", "schema.yaml")
			write(t, root, "sw/schema.yaml", schema(tc.props))
			_, gotErr := ws.Apply(ChangeSet{Paths: []string{schemaPath}})
			if gotErr == nil || !strings.Contains(gotErr.Error(), tc.want) {
				t.Fatalf("Apply error = %v, want one containing %q", gotErr, tc.want)
			}

			// The resident session must fail exactly where a cold run fails.
			_, _, coldErr := Open(Options{Root: root})
			if coldErr == nil || coldErr.Error() != gotErr.Error() {
				t.Errorf("cold run error = %v, want the resident error %v", coldErr, gotErr)
			}
		})
	}
}

// TestOpen_OnlyTouchedFileIsReparsed proves the per-file granularity: editing
// one file of a document leaves the other file's parsed nodes untouched (same
// pointer), so a large document does not pay for a full re-parse.
func TestOpen_OnlyTouchedFileIsReparsed(t *testing.T) {
	root := writeSpec(t)
	write(t, root, "sw/second.md", "# Second\n\n## SW-002: Other\n```reqmd\npriority: Low\ntrace: [sys/SYS-001]\n```\n")
	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	second := filepath.Join(root, "sw", "second.md")
	before := ws.DocEntry(filepath.Join(root, "sw")).Files[second]
	if before == nil {
		t.Fatal("second.md not loaded")
	}

	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: High\ntrace: [sys/SYS-001]\n```\nProse changed.\n")
	if _, err := ws.Apply(ChangeSet{Paths: []string{filepath.Join(root, "sw", "sw.md")}}); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	after := ws.DocEntry(filepath.Join(root, "sw")).Files[second]
	if after != before {
		t.Error("editing sw.md re-parsed second.md; per-file granularity lost")
	}
}

// TestWatch_DeliversChangedPaths checks the watcher reports the file that
// changed, including an atomic-save style write.
func TestWatch_DeliversChangedPaths(t *testing.T) {
	root := writeSpec(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	changes, err := Watch(ctx, WatchOptions{Root: root, Debounce: 20 * time.Millisecond})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}

	target := filepath.Join(root, "sw", "sw.md")
	// Atomic save: write a temp file, then rename it over the target.
	tmp := target + ".tmp"
	write(t, root, "sw/sw.md.tmp", "# Software\n\n## SW-001: Client\n```reqmd\npriority: High\ntrace: [sys/SYS-001]\n```\n")
	if err := os.Rename(tmp, target); err != nil {
		t.Fatal(err)
	}

	deadline := time.After(5 * time.Second)
	for {
		select {
		case cs, ok := <-changes:
			if !ok {
				t.Fatal("watch channel closed")
			}
			if slices.Contains(cs.Paths, target) {
				return
			}
		case <-deadline:
			t.Fatal("watcher did not report the changed file")
		}
	}
}

// TestApply_ResultsChangeRebuildsVerdicts checks that a changed results file
// is re-read and re-synthesized.
func TestApply_ResultsChangeRebuildsVerdicts(t *testing.T) {
	root := writeSpec(t)
	// The measure under test needs `verify` in its schema.
	measureSchema := `$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "workspace-measure-test"
title: "Workspace Measure Test"
type: object
required: [priority, verify]
properties:
  priority:
    type: string
    enum: [Low, High]
  verify:
    type: string
    enum: [Test]
additionalProperties: false
x-reqmd:
  document-id: sw
  level: software
  id-prefix: SW-
  upstream:
    sources:
      - ../sys/
`
	write(t, root, "sw/schema.yaml", measureSchema)
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: Low\nverify: Test\ntrace: [sys/SYS-001]\n```\n")

	results := t.TempDir()
	ctrf := filepath.Join(results, "run.ctrf.json")
	writeCTRF(t, ctrf, "passed")

	ws, _, err := Open(Options{Root: root, ResultsPaths: []string{results}})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if !hasCheck(ws, "verdict") {
		t.Fatalf("expected a verdict finding, got %v", ws.CheckResults())
	}

	writeCTRF(t, ctrf, "failed")
	res, err := ws.Apply(ChangeSet{Paths: []string{ctrf}})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if !hasCheck(ws, "failing-verdict") {
		t.Errorf("a failing verdict was not reported after the results change: %v", ws.CheckResults())
	}
	// A results-only cycle moves no document file, but it does change verdicts
	// and counts: a consumer that gates on Changed would keep serving the old
	// ones, so the cycle says what it changed.
	if res.Changed != 0 {
		t.Errorf("changed = %d, want 0 (no document file moved)", res.Changed)
	}
	if !res.Results {
		t.Error("a results-only cycle was not reported as one")
	}
}

// writeCTRF writes a one-test CTRF report for SW-001 with the given status.
func writeCTRF(t *testing.T, path, status string) {
	t.Helper()
	body := `{"results":{"tool":{"name":"go-test"},"summary":{"tests":1,"passed":1,"failed":0,"pending":0,"skipped":0,"other":0,"start":1700000000000,"stop":1700000000500},"tests":[{"name":"TestClient","status":"` + status + `","duration":5,"extra":{"x-reqmd":{"id":"SW-001"}}}]}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// hasCheck reports whether a finding with the given code exists.
func hasCheck(ws *Workspace, code string) bool {
	for _, c := range ws.CheckResults() {
		if c.Code == code {
			return true
		}
	}
	return false
}

// TestApply_RelativeRootSpelling checks that a change set with an absolute path
// and a workspace opened with a relative root agree (paths are cleaned).
func TestApply_AbsolutePaths(t *testing.T) {
	root := writeSpec(t)
	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	abs, err := filepath.Abs(filepath.Join(root, "sys", "sys.md"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "sys/sys.md", "# System\n\n## SYS-001: Platform\n```reqmd\npriority: Low\n```\n")
	res, err := ws.Apply(ChangeSet{Paths: []string{abs}})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if res.Changed != 1 {
		t.Fatalf("changed = %d, want 1", res.Changed)
	}
	if !strings.Contains(reportText(t, ws.Report()), "SYS-001") {
		t.Error("report lost the edited requirement")
	}
}

// TestResult_CountsPass1AndParseErrors pins the summary contract: a cycle that
// reports findings must not print "0 errors". Pass 1 violations and parse
// failures are errors in every other output, so they are errors here too.
func TestResult_CountsPass1AndParseErrors(t *testing.T) {
	root := writeSpec(t)
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: Extreme\ntrace: [sys/SYS-001]\n```\n")
	ws, res, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if len(ws.Report().ValErrors) == 0 {
		t.Fatal("fixture should violate the schema")
	}
	if res.Errors == 0 {
		t.Error("cold result reported 0 errors while the schema rejects a requirement")
	}
}

// TestOpen_IgnoreCodesDropsFindings pins `watch --ignore`: a finding whose code
// is ignored is gone from the report and the cycle counts, so strict no longer
// fails on it — exactly what `check --ignore` does.
func TestOpen_IgnoreCodesDropsFindings(t *testing.T) {
	root := writeSpec(t)
	// SWX-001 does not carry the document's declared SW- prefix: an ERROR.
	write(t, root, "sw/sw.md", "# Software\n\n## SWX-001: Client\n```reqmd\npriority: Low\ntrace: [sys/SYS-001]\n```\nProse.\n")

	ws, res, err := Open(Options{Root: root, Strict: true})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if res.Errors == 0 || ws.Report().ExitCode() == 0 {
		t.Fatalf("fixture should report a failing ERROR (errors=%d)", res.Errors)
	}

	ws, res, err = Open(Options{Root: root, Strict: true, IgnoreCodes: []string{graph.CodeIDPrefix}})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if res.Errors != 0 || res.Warnings != 0 {
		t.Errorf("ignored finding still counted: errors=%d warnings=%d", res.Errors, res.Warnings)
	}
	if code := ws.Report().ExitCode(); code != 0 {
		t.Errorf("exit code = %d after ignoring the only finding, want 0", code)
	}
	for _, c := range ws.Report().GraphChecks {
		if c.Code == graph.CodeIDPrefix {
			t.Errorf("ignored finding still in the report: %+v", c)
		}
	}
}

// TestApply_ParseErrorKeepsSessionAlive checks that a broken file does not stop
// the session: the file's requirements disappear, the problem becomes a parse
// error in the report, and the next cycle still runs (so `reqmd watch --json` emits
// an event for the cycle instead of dying).
func TestApply_ParseErrorKeepsSessionAlive(t *testing.T) {
	root := writeSpec(t)
	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if len(ws.Report().DocHeaders) != 2 {
		t.Fatalf("documents = %d, want 2", len(ws.Report().DocHeaders))
	}

	broken := filepath.Join(root, "sw", "sw.md")
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: [unclosed\n```\n")

	res, err := ws.Apply(ChangeSet{Paths: []string{broken}})
	if err != nil {
		t.Fatalf("Apply returned an error for a parse failure: %v", err)
	}
	if len(ws.Report().ParseErrors) != 1 {
		t.Fatalf("parse errors = %v, want exactly one", ws.Report().ParseErrors)
	}
	if res.Errors == 0 {
		t.Error("cycle reported 0 errors for an unparsable file")
	}
	// The tree is still usable: repairing the file restores the requirement.
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: Low\ntrace: [sys/SYS-001]\n```\n")
	if _, err := ws.Apply(ChangeSet{Paths: []string{broken}}); err != nil {
		t.Fatalf("Apply after repair: %v", err)
	}
	if len(ws.Report().ParseErrors) != 0 {
		t.Errorf("parse errors not cleared: %v", ws.Report().ParseErrors)
	}
	if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
		t.Errorf("repaired report differs from a cold run:\n got:\n%s\nwant:\n%s", got, want)
	}
}

// TestOpen_ParseErrorDoesNotAbortColdStart checks that a cold start survives the
// files that do not read or parse, exactly as an edit does: `reqmd watch` and
// `reqmd serve` would otherwise die on startup for the one error a live session
// must survive, while a schema that fails to compile keeps them alive.
func TestOpen_ParseErrorDoesNotAbortColdStart(t *testing.T) {
	root := writeSpec(t)
	// The broken file replaces sw.md, so the document keeps its schema and one of
	// the two documents keeps its requirement.
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: [unclosed\n```\n")

	ws, res, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open returned an error for a parse failure: %v", err)
	}
	report := ws.Report()
	if len(report.ParseErrors) != 1 {
		t.Fatalf("parse errors = %v, want exactly one", report.ParseErrors)
	}
	if got, want := report.ParseErrors[0].File, filepath.Join(root, "sw", "sw.md"); got != want {
		t.Errorf("parse error file = %q, want %q", got, want)
	}
	if !strings.HasPrefix(report.ParseErrors[0].Message, "parsing: ") {
		t.Errorf("parse error message = %q, want the parse verb and no repeated path", report.ParseErrors[0].Message)
	}
	if code := report.ExitCode(); code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if res.Errors == 0 {
		t.Error("cold start reported 0 errors for an unparsable file")
	}
	if len(report.DocHeaders) != 2 || report.TotalReqs != 1 {
		t.Errorf("documents = %d, total = %d; want both documents and the one requirement that parsed",
			len(report.DocHeaders), report.TotalReqs)
	}

	// A schema that cannot be parsed is this document's schema failure: the
	// session still starts, its requirements are unvalidated, and they stay out of
	// the counts.
	write(t, root, "sw/schema.yaml", "title: [unclosed\n")
	ws, _, err = Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open returned an error for a schema that does not parse: %v", err)
	}
	report = ws.Report()
	if len(report.ParseErrors) != 2 {
		t.Fatalf("parse errors = %v, want the broken file and the broken schema", report.ParseErrors)
	}
	var schemaRow bool
	for _, pe := range report.ParseErrors {
		if pe.File == filepath.Join(root, "sw") && strings.HasPrefix(pe.Message, "compiling schema: ") {
			schemaRow = true
		}
	}
	if !schemaRow {
		t.Errorf("parse errors = %v, want a schema row for the document", report.ParseErrors)
	}
	if code := report.ExitCode(); code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}

// TestOpen_ParseErrorPerDocument checks that every document reports its own
// unparsable file: the per-directory workers run in parallel and write into the
// same error set, so a lost or torn update would drop one document's row.
func TestOpen_ParseErrorPerDocument(t *testing.T) {
	root := writeSpec(t)
	broken := "# Broken\n\n## SW-001: Client\n```reqmd\npriority: [unclosed\n```\n"
	write(t, root, "sys/sys.md", broken)
	write(t, root, "sw/sw.md", broken)

	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open returned an error for parse failures: %v", err)
	}
	var files []string
	for _, pe := range ws.Report().ParseErrors {
		files = append(files, pe.File)
	}
	want := []string{filepath.Join(root, "sw", "sw.md"), filepath.Join(root, "sys", "sys.md")}
	if !slices.Equal(files, want) {
		t.Errorf("parse error files = %v, want %v", files, want)
	}
}

// --- randomized edit fuzz ------------------------------------------------
//
// The fuzz tree is an in-memory model rendered to disk, so a random edit is one
// model change plus a re-render, and the watcher contract (report the changed
// paths, deletions included) stays realistic.

// fuzzReq is one requirement, rendered into its file's Markdown.
type fuzzReq struct {
	attrs   map[string]any
	id      string
	title   string
	section string // non-empty: nested under this section heading
	body    string
}

// fuzzFile is one .md file of a document, with its requirements in order.
type fuzzFile struct {
	reqs []*fuzzReq
	name string
}

// fuzzDoc is one document directory of the fuzz tree.
type fuzzDoc struct {
	requiresTraceFrom    []string // nil = undeclared, empty = explicit opt-out
	dir                  string
	docID                string
	level                string
	prefix               string
	title                string
	upstream             []string
	disjointCheck        []string
	mandatoryDisposition bool
	ignoreStatus         bool
	files                []*fuzzFile
}

// fuzzProperties is the shared property block: every attribute the mutations
// touch, declared so no run is dominated by undeclared-attribute noise. The
// built-in attributes (status, trace, version, ...) are injected by Compile and
// must not be redeclared here: a schema that redeclares one does not compile.
const fuzzProperties = `  priority:
    type: string
    enum: [Low, High]
  reqmd-suppress:
    type: array
    items:
      type: string
  variant:
    type: array
    items:
      type: string
`

// seedTree is the fuzz start state: three linked layers with pins, a coverage
// expectation, a suppression, a parked disposition, a broken ref and a
// disjoint-attribute conflict — so every edit lands in a tree that already has
// findings.
func seedTree() []*fuzzDoc {
	return []*fuzzDoc{
		{
			dir: "01-stakeholder", docID: "stakeholder", level: "stakeholder-needs",
			prefix: "STK-", title: "Stakeholder Needs",
			files: []*fuzzFile{{name: "needs.md", reqs: []*fuzzReq{
				{id: "STK-001", title: "Need one", attrs: map[string]any{
					"priority": "High", "version": 2, "variant": []any{"a", "b"},
				}},
				{id: "STK-002", title: "Need two", attrs: map[string]any{
					"priority": "Low", "reqmd-suppress": []any{"untraced"},
				}},
			}}},
		},
		{
			dir: "02-system", docID: "system", level: "system-requirements",
			prefix: "SYS-", title: "System Requirements",
			upstream:             []string{"../01-stakeholder/"},
			requiresTraceFrom:    []string{"software-requirements"},
			mandatoryDisposition: true,
			files: []*fuzzFile{{name: "sys.md", reqs: []*fuzzReq{
				{id: "SYS-001", title: "Platform", attrs: map[string]any{
					"priority": "High", "trace": []any{"STK-001~2"}, "variant": []any{"a", "b"},
				}},
				{id: "SYS-002", title: "Subsystem part", section: "Subsystem", attrs: map[string]any{
					"priority": "Low", "trace": []any{"stakeholder/STK-001~2"},
					"disposition": "deferred", "variant": []any{"b"},
				}},
			}}},
		},
		{
			dir: "03-software", docID: "software", level: "software-requirements",
			prefix: "SW-", title: "Software Requirements",
			upstream:      []string{"../02-system/"},
			disjointCheck: []string{"variant"},
			files: []*fuzzFile{
				{name: "sw.md", reqs: []*fuzzReq{
					{id: "SW-001", title: "Client", attrs: map[string]any{
						"priority": "High", "trace": []any{"system/SYS-001", "SYS-002"}, "variant": []any{"b"},
					}},
					{id: "SW-002", title: "Draft client", attrs: map[string]any{
						"priority": "Low", "status": "draft", "trace": []any{"GONE-001"},
					}},
				}},
				{name: "extra.md", reqs: []*fuzzReq{
					{id: "SW-010", title: "Extra", attrs: map[string]any{
						"priority": "High", "trace": []any{"system/SYS-002"}, "variant": []any{"c"},
					}},
				}},
			},
		},
	}
}

// flowList renders a YAML flow sequence; an empty slice is the explicit `[]`
// opt-out, which is not the same as an undeclared attribute.
func flowList(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	return "[" + strings.Join(items, ", ") + "]"
}

// schema renders the document's schema.yaml.
func (d *fuzzDoc) schema() string {
	var b strings.Builder
	fmt.Fprintf(&b, "$schema: \"https://json-schema.org/draft/2020-12/schema\"\n")
	fmt.Fprintf(&b, "$id: %q\n", d.docID+"-fuzz")
	fmt.Fprintf(&b, "title: %q\ntype: object\nrequired: [priority]\nproperties:\n%s", d.title, fuzzProperties)
	fmt.Fprintf(&b, "x-reqmd:\n  document-id: %s\n  level: %s\n  id-prefix: %s\n", d.docID, d.level, d.prefix)
	if len(d.upstream) > 0 {
		b.WriteString("  upstream:\n    sources:\n")
		for _, src := range d.upstream {
			fmt.Fprintf(&b, "      - %s\n", src)
		}
	}
	if d.requiresTraceFrom != nil {
		fmt.Fprintf(&b, "  requires-trace-from: %s\n", flowList(d.requiresTraceFrom))
	}
	if len(d.disjointCheck) > 0 {
		fmt.Fprintf(&b, "  disjoint-check: %s\n", flowList(d.disjointCheck))
	}
	if d.mandatoryDisposition {
		b.WriteString("  mandatory-disposition: true\n")
	}
	if d.ignoreStatus {
		b.WriteString("  ignore-status: true\n")
	}
	return b.String()
}

// markdown renders one file of the document.
func (f *fuzzFile) markdown(title string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", title)
	section := ""
	for _, r := range f.reqs {
		if r.section != section {
			section = r.section
			if section != "" {
				fmt.Fprintf(&b, "## %s\n\n", section)
			}
		}
		level := "##"
		if r.section != "" {
			level = "###"
		}
		fmt.Fprintf(&b, "%s %s: %s\n```reqmd\n%s```\n", level, r.id, r.title, renderAttrs(r.attrs))
		if r.body != "" {
			fmt.Fprintf(&b, "%s\n", r.body)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// renderAttrs renders a reqmd block body in a stable (sorted-key) form.
func renderAttrs(attrs map[string]any) string {
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(attrs)) {
		switch v := attrs[k].(type) {
		case string:
			fmt.Fprintf(&b, "%s: %s\n", k, v)
		case int:
			fmt.Fprintf(&b, "%s: %d\n", k, v)
		case []any:
			items := make([]string, len(v))
			for i, item := range v {
				items[i] = fmt.Sprint(item)
			}
			fmt.Fprintf(&b, "%s: [%s]\n", k, strings.Join(items, ", "))
		default:
			panic(fmt.Sprintf("fuzz: unrenderable attribute %s: %T", k, attrs[k]))
		}
	}
	return b.String()
}

// writeFuzzTree renders the model to root, writing only files whose content
// changed. It returns every rendered path plus the paths that had to be deleted,
// which is exactly a watcher's change batch.
func writeFuzzTree(t *testing.T, root string, docs []*fuzzDoc) (paths, removed []string) {
	t.Helper()
	rendered := make(map[string]string)
	for _, d := range docs {
		dir := filepath.Join(root, d.dir)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		rendered[filepath.Join(dir, "schema.yaml")] = d.schema()
		for _, f := range d.files {
			rendered[filepath.Join(dir, f.name)] = f.markdown(d.title)
		}
	}
	for path, content := range rendered {
		paths = append(paths, path)
		if cur, err := os.ReadFile(path); err == nil && string(cur) == content {
			continue
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	paths = slices.Sorted(slices.Values(paths))

	// Whatever is on disk and no longer rendered was deleted by this edit.
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil //nolint:nilerr // best-effort test helper
		}
		if _, ok := rendered[path]; ok {
			return nil
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		removed = append(removed, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths, removed
}

// reqSlot locates one requirement in the model so a mutation can edit or drop
// it in place.
type reqSlot struct {
	doc  *fuzzDoc
	file *fuzzFile
	idx  int
}

// slots flattens the model into requirement positions, in document/file order.
func slots(docs []*fuzzDoc) []reqSlot {
	var out []reqSlot
	for _, d := range docs {
		for _, f := range d.files {
			for i := range f.reqs {
				out = append(out, reqSlot{doc: d, file: f, idx: i})
			}
		}
	}
	return out
}

// mutateTree applies one random edit, of the kinds a developer actually makes:
// attribute edits, prose edits, add, delete, rename, duplicate-ID promotion and
// schema edits. It may also add or drop a whole file or document directory.
func mutateTree(rnd *rand.Rand, docs []*fuzzDoc, nextID *int) {
	all := slots(docs)
	if len(all) == 0 {
		return
	}
	pick := all[rnd.Intn(len(all))]
	target := pick.file.reqs[pick.idx]

	switch rnd.Intn(14) {
	case 0: // flip the status
		if target.attrs["status"] == "draft" {
			target.attrs["status"] = "approved"
		} else {
			target.attrs["status"] = "draft"
		}
	case 1: // bump or reset the version (feeds the version-pin check)
		target.attrs["version"] = 1 + rnd.Intn(4)
	case 2: // add a trace ref to another requirement
		other := all[rnd.Intn(len(all))]
		refs, _ := target.attrs["trace"].([]any)
		target.attrs["trace"] = append(refs, other.file.reqs[other.idx].id)
	case 3: // drop the last trace ref
		if refs, ok := target.attrs["trace"].([]any); ok && len(refs) > 0 {
			target.attrs["trace"] = refs[:len(refs)-1]
		}
	case 4: // break a trace ref
		if refs, ok := target.attrs["trace"].([]any); ok && len(refs) > 0 {
			refs[rnd.Intn(len(refs))] = "GONE-999"
		}
	case 5: // park a requirement without a reason
		target.attrs["disposition"] = "deferred"
		delete(target.attrs, "disposition-reason")
	case 6: // toggle a suppression
		if _, ok := target.attrs["reqmd-suppress"]; ok {
			delete(target.attrs, "reqmd-suppress")
		} else {
			target.attrs["reqmd-suppress"] = []any{"untraced"}
		}
	case 7: // pin or unpin a ref
		if refs, ok := target.attrs["trace"].([]any); ok && len(refs) > 0 {
			if str, ok := refs[0].(string); ok {
				if bare, _, pinned := model.StripPin(str); pinned {
					refs[0] = bare
				} else {
					refs[0] = fmt.Sprintf("%s~%d", bare, 1+rnd.Intn(3))
				}
			}
		}
	case 8: // rename the requirement
		*nextID++
		target.id = fmt.Sprintf("%s%d-%s", pick.doc.prefix, *nextID, "R")
	case 9: // add a requirement
		*nextID++
		pick.file.reqs = append(pick.file.reqs, &fuzzReq{
			id:    fmt.Sprintf("%s%d", pick.doc.prefix, *nextID),
			title: "Added",
			attrs: map[string]any{"priority": "High", "trace": []any{target.id}},
		})
	case 10: // delete a requirement
		pick.file.reqs = append(pick.file.reqs[:pick.idx], pick.file.reqs[pick.idx+1:]...)
	case 11: // duplicate an ID into another document (promotion material)
		other := docs[rnd.Intn(len(docs))]
		if len(other.files) > 0 {
			other.files[0].reqs = append(other.files[0].reqs, &fuzzReq{
				id:    target.id,
				title: "Dup",
				attrs: map[string]any{"priority": "Low", "trace": []any{target.id}},
			})
		}
	case 12: // schema edit: coverage expectation, status opt-out or disjoint set
		doc := docs[rnd.Intn(len(docs))]
		switch rnd.Intn(3) {
		case 0:
			if doc.requiresTraceFrom == nil {
				doc.requiresTraceFrom = []string{}
			} else {
				doc.requiresTraceFrom = nil
			}
		case 1:
			doc.ignoreStatus = !doc.ignoreStatus
		case 2:
			if len(doc.disjointCheck) == 0 {
				doc.disjointCheck = []string{"variant"}
			} else {
				doc.disjointCheck = nil
			}
		}
	case 13: // file-level edit: add a requirement file, or drop one
		doc := docs[rnd.Intn(len(docs))]
		switch {
		case len(doc.files) > 1 && rnd.Intn(2) == 0:
			doc.files = doc.files[:len(doc.files)-1]
		default:
			*nextID++
			doc.files = append(doc.files, &fuzzFile{
				name: fmt.Sprintf("added%d.md", *nextID),
				reqs: []*fuzzReq{{
					id:    fmt.Sprintf("%s%d", doc.prefix, *nextID),
					title: "File",
					attrs: map[string]any{"priority": "Low", "trace": []any{target.id}},
				}},
			})
		}
	}
}

// TestApply_FuzzMatchesColdCheck is the soundness gate for the resident
// workspace: after every random edit the rebuilt findings must be exactly what a
// cold check of the same tree produces — same codes, messages, order and
// counts. A single mismatch means `reqmd watch` can report a different truth
// than `reqmd check`.
func TestApply_FuzzMatchesColdCheck(t *testing.T) {
	const steps = 200
	cases := []struct {
		name string
		opts Options
	}{
		{name: "facts"},
		{name: "filter", opts: Options{FilterExpr: `priority == "High"`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			docs := seedTree()
			writeFuzzTree(t, root, docs)
			opts := tc.opts
			opts.Root = root
			ws, _, err := Open(opts)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}

			rnd := rand.New(rand.NewSource(20261127))
			nextID := 100
			codes := make(map[string]bool)
			for step := range steps {
				mutateTree(rnd, docs, &nextID)
				paths, removed := writeFuzzTree(t, root, docs)
				// Alternate the full rescan: a watcher sends one when a
				// directory appears or the event queue overflows, and neither
				// variant may change a finding.
				cs := ChangeSet{Paths: append(paths, removed...), FullRescan: step%2 == 0}
				if _, err := ws.Apply(cs); err != nil {
					t.Fatalf("step %d: Apply: %v", step, err)
				}
				cold, _, err := Open(opts)
				if err != nil {
					t.Fatalf("step %d: cold Open: %v", step, err)
				}
				want, got := cold.CheckResults(), ws.CheckResults()
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("step %d: rebuilt findings diverged from a cold check\n rebuilt: %v\n    cold: %v", step, got, want)
				}
				// A filtered step may legitimately have no findings; the
				// non-vacuity check is the distinct-code assertion below.
				for _, c := range want {
					codes[c.Code] = true
				}
			}
			if len(codes) < 4 {
				t.Errorf("the fuzz only ever produced %d distinct finding codes (%v)", len(codes), slices.Sorted(maps.Keys(codes)))
			}
		})
	}
}

// TestOpen_FilterScopesDuplicateIDSurvivor pins the resident session to the same
// filtered view a cold `check` computes. DUP-001 is declared twice — doc a's
// High declaration first, doc b's Low one second — so the graph analyses doc a's
// declaration only and the view is derived from that survivor, not from the
// union of matching declarations. A filter matching only doc b drops the ID from
// the graph's view entirely; a filter matching doc a keeps it and its findings.
// Deriving the view from the union reported doc a's duplicate-id finding under a
// row drawn from doc b, and made `reqmd watch` disagree with `reqmd check`.
func TestOpen_FilterScopesDuplicateIDSurvivor(t *testing.T) {
	root := t.TempDir()
	for _, doc := range []struct{ dir, priority string }{{"a", "High"}, {"b", "Low"}} {
		write(t, root, doc.dir+"/schema.yaml", testSchema+"x-reqmd:\n  document-id: "+doc.dir+"\n  level: software\n  id-prefix: DUP-\n  requires-trace-from: []\n")
		write(t, root, doc.dir+"/"+doc.dir+".md", "# "+doc.dir+"\n\n## DUP-001: dup\n```reqmd\npriority: "+doc.priority+"\n```\nProse.\n")
	}

	// Only the dropped declaration matches: the ID leaves the graph's view, so
	// there is nothing to report — including the duplicate-id finding, which
	// would describe the surviving declaration the filter excluded.
	dropped, _, err := Open(Options{Root: root, FilterExpr: `priority == "Low"`})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := dropped.Report().TotalReqs; got != 1 {
		t.Errorf("filtered requirements = %d, want 1 (%v)", got, dropped.Report().DocHeaders)
	}
	for _, c := range dropped.CheckResults() {
		if c.ReqID == "DUP-001" {
			t.Errorf("filtered-out declaration leaked a finding: %+v", c)
		}
	}

	// Only the surviving declaration matches: the ID stays in the graph's view
	// and carries its findings.
	survivor, _, err := Open(Options{Root: root, FilterExpr: `priority == "High"`})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := survivor.Report().TotalReqs; got != 1 {
		t.Errorf("filtered requirements = %d, want 1 (%v)", got, survivor.Report().DocHeaders)
	}
	var codes []string
	for _, c := range survivor.CheckResults() {
		if c.ReqID == "DUP-001" {
			codes = append(codes, c.Code)
		}
	}
	if !slices.Contains(codes, graph.CodeDuplicateID) {
		t.Errorf("findings for the surviving declaration = %v, want the duplicate-id finding", codes)
	}
}

// TestOpen_FilterParity pins the --filter contract of the resident session: the
// expression runs per requirement while its attribute map is still alive, the
// relaxed warnings come out exactly as a cold whole-tree compile produces them,
// and an expression that matches nothing scopes the graph to the empty set
// instead of resetting to check-everything.
func TestOpen_FilterParity(t *testing.T) {
	root := writeSpec(t)
	// `owner` is present on a requirement but declared in no schema.yaml, which
	// is the case --relaxed-filter exists for.
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: Low\nowner: bob\ntrace: [sys/SYS-001]\n```\nProse.\n")

	docs, err := parser.Discover(root, parser.ParseOptions{})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	_, wantWarnings, err := filter.CompileForDocs(docs, `owner == "bob"`, true)
	if err != nil {
		t.Fatalf("CompileForDocs: %v", err)
	}
	if len(wantWarnings) == 0 {
		t.Fatal("fixture should produce a relaxed warning")
	}

	ws, _, err := Open(Options{Root: root, FilterExpr: `owner == "bob"`, RelaxedFilter: true})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := ws.FilterWarnings(); !slices.Equal(got, wantWarnings) {
		t.Errorf("relaxed warnings = %q, want %q", got, wantWarnings)
	}
	if got := ws.Report().TotalReqs; got != 1 {
		t.Errorf("filtered requirements = %d, want 1 (%v)", got, ws.Report().DocHeaders)
	}

	// An expression matching nothing must scope the graph to the empty set, not
	// reset it to check everything.
	empty, _, err := Open(Options{Root: root, FilterExpr: `priority == "None"`})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := empty.Report().TotalReqs; got != 0 {
		t.Errorf("requirements = %d, want 0 for a filter matching nothing", got)
	}
	for _, c := range empty.CheckResults() {
		if c.ReqID != "" {
			t.Fatalf("a filter matching nothing still checked %s: %v", c.ReqID, c)
		}
	}

	// A name no schema declares is a compile error in strict mode, with the
	// wording a cold run uses.
	if _, _, err := Open(Options{Root: root, FilterExpr: `owner == "bob"`}); err == nil ||
		!strings.Contains(err.Error(), `unknown attribute "owner"`) {
		t.Errorf("strict filter error = %v, want the unknown-attribute error", err)
	}
}

// TestApply_ResultsFileInDocDirDoesNotShadowItsFiles pins the results-path test:
// a single results file lives inside one of the spec tree's own directories, so
// matching the parent directory made every .md edit beside it a results-only
// cycle that was never reloaded.
func TestApply_ResultsFileInDocDirDoesNotShadowItsFiles(t *testing.T) {
	root := writeSpec(t)
	ctrf := filepath.Join(root, "sw", "ci.ctrf.json")
	writeCTRF(t, ctrf, "passed")

	ws, _, err := Open(Options{Root: root, ResultsPaths: []string{ctrf}})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	before := ws.Report().TotalReqs

	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\npriority: Low\ntrace: [sys/SYS-001]\n```\nProse.\n\n## SW-002: Second\n```reqmd\npriority: High\ntrace: [sys/SYS-001]\n```\nProse.\n")
	res, err := ws.Apply(ChangeSet{Paths: []string{filepath.Join(root, "sw", "sw.md")}})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if res.Changed != 1 {
		t.Errorf("changed = %d, want 1: the edit beside the results file was swallowed", res.Changed)
	}
	if got := ws.Report().TotalReqs; got != before+1 {
		t.Errorf("reqs = %d, want %d: the edit was not reloaded", got, before+1)
	}

	cold, _, err := Open(Options{Root: root, ResultsPaths: []string{ctrf}})
	if err != nil {
		t.Fatalf("cold Open: %v", err)
	}
	if got, want := reportText(t, ws.Report()), reportText(t, cold.Report()); got != want {
		t.Error("the resident report diverged from a cold run after an edit beside the results file")
	}
}

// nextChange waits for the next change batch the watcher delivers.
func nextChange(t *testing.T, changes <-chan ChangeSet) ChangeSet {
	t.Helper()
	select {
	case cs, ok := <-changes:
		if !ok {
			t.Fatal("watch channel closed")
		}
		return cs
	case <-time.After(5 * time.Second):
		t.Fatal("watcher reported no change")
		return ChangeSet{}
	}
}

// waitRescan waits for a change batch that forces a rescan.
func waitRescan(t *testing.T, changes <-chan ChangeSet) ChangeSet {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case cs, ok := <-changes:
			if !ok {
				t.Fatal("watch channel closed")
			}
			if cs.FullRescan {
				return cs
			}
		case <-deadline:
			t.Fatal("no change batch forced a rescan")
		}
	}
}

// applyUntilParity applies change batches until the resident report equals a
// cold run, and fails when it does not within the deadline. It is the
// after-an-edit half of every watcher test.
func applyUntilParity(t *testing.T, ws *Workspace, changes <-chan ChangeSet, root string) {
	t.Helper()
	want := freshReport(t, root)
	deadline := time.After(5 * time.Second)
	for {
		if got := reportText(t, ws.Report()); got == want {
			return
		}
		select {
		case cs := <-changes:
			if _, err := ws.Apply(cs); err != nil {
				t.Fatalf("Apply: %v", err)
			}
		case <-deadline:
			t.Fatal("the resident report never caught up with a cold run")
		}
	}
}

// TestWatch_PreExistingDirGainsSchema pins the watch set: fsnotify is per
// directory, so a schema.yaml written into a directory that existed before the
// session started is only seen when that directory is watched too — not just the
// directories that were documents at startup.
func TestWatch_PreExistingDirGainsSchema(t *testing.T) {
	root := writeSpec(t)
	// hw/ exists from the start but is not a document: it has no schema.yaml.
	write(t, root, "hw/hw.md", "# Hardware\n\n## HW-001: Board\n```reqmd\npriority: High\n```\nProse.\n")

	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	changes, err := Watch(ctx, WatchOptions{Root: root, Debounce: 20 * time.Millisecond})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}

	write(t, root, "hw/schema.yaml", testSchema+"x-reqmd:\n  document-id: hw\n  level: hardware\n  id-prefix: HW-\n")

	if _, err := ws.Apply(waitRescan(t, changes)); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
		t.Error("a schema.yaml created in a pre-existing directory left the session stale")
	}
}

// TestWatch_DocumentDirectoryRenameStaysCurrent pins the rescan the watcher
// owes a renamed document directory: the rename delivers a directory event with
// no file path of its own, so the pending rescan must be debounced and flushed
// like any edit, and the watches must be re-aligned with the renamed tree. The
// edit inside the renamed directory is the part that only the re-alignment can
// see.
func TestWatch_DocumentDirectoryRenameStaysCurrent(t *testing.T) {
	root := writeSpec(t)

	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	changes, err := Watch(ctx, WatchOptions{Root: root, Debounce: 20 * time.Millisecond})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}

	if err := os.Rename(filepath.Join(root, "sys"), filepath.Join(root, "sys2")); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.Apply(waitRescan(t, changes)); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	// An edit inside the renamed directory arrives under a path the watcher
	// only knows after the watches were re-aligned.
	write(t, root, "sys2/sys.md", "# System\n\n## SYS-001: Platform\n```reqmd\npriority: High\n```\nProse.\n\n## SYS-002: Second\n```reqmd\npriority: Low\n```\nProse.\n")
	applyUntilParity(t, ws, changes, root)
}

// TestWatch_ReplacedRootStaysCurrent pins the root's parent watch: a root
// renamed away and recreated keeps its path but not its inode, so the watch on
// the old tree reports nothing and the new tree would stay invisible.
func TestWatch_ReplacedRootStaysCurrent(t *testing.T) {
	root := writeSpec(t)
	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	changes, err := Watch(ctx, WatchOptions{Root: root, Debounce: 20 * time.Millisecond})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}

	if err := os.Rename(root, root+"-moved"); err != nil {
		t.Fatal(err)
	}
	write(t, root, "sys/schema.yaml", testSchema+"x-reqmd:\n  document-id: sys\n  level: system\n  id-prefix: SYS-\n")
	write(t, root, "sys/sys.md", "# System\n\n## SYS-900: Replaced\n```reqmd\npriority: High\n```\nProse.\n")

	applyUntilParity(t, ws, changes, root)
}

// TestWatch_HiddenMarkdownIsWatched pins the ignore list: a leading dot is not
// an editor artifact, and `.hidden.md` is a spec file for check, ls and export,
// so the resident session must watch it like any other.
func TestWatch_HiddenMarkdownIsWatched(t *testing.T) {
	root := writeSpec(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	changes, err := Watch(ctx, WatchOptions{Root: root, Debounce: 20 * time.Millisecond})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}

	target := filepath.Join(root, "sw", ".hidden.md")
	write(t, root, "sw/.hidden.md", "# Software\n\n## SW-002: Hidden\n```reqmd\npriority: High\ntrace: [sys/SYS-001]\n```\nProse.\n")

	for {
		cs := nextChange(t, changes)
		if slices.Contains(cs.Paths, target) {
			return
		}
	}
}

// TestIsIgnoredName_OnlyEditorArtifacts pins what the ignore list is for: the
// temp and lock names an editor leaves in the same event batch as the real file.
// A dotted name is not one of them.
func TestIsIgnoredName_OnlyEditorArtifacts(t *testing.T) {
	for _, name := range []string{".hidden.md", "notes.md", "schema.yaml", ".config.yaml"} {
		if isIgnoredName(name) {
			t.Errorf("isIgnoredName(%q) = true: a real spec file must be watched", name)
		}
	}
	for _, name := range []string{"notes.md~", ".#notes.md", ".notes.md.swp", "notes.md.swo", "notes.md.tmp", "notes.md.temp", "4913"} {
		if !isIgnoredName(name) {
			t.Errorf("isIgnoredName(%q) = false: an editor artifact must not trigger a re-check", name)
		}
	}
}

// brokenFileAttr is a reqmd block that does not parse, so the file is a parse
// error of its document.
const brokenFileAttr = "```reqmd\npriority: [unclosed\n```\n"

// TestApply_DeletedDocDirDropsParseErrors: a document directory that vanished is
// no longer a document, so the file failures it used to contribute must vanish
// too. Leaving them behind kept PARSE ERROR rows and exit 2 alive forever in a
// session whose tree a cold run would call clean.
func TestApply_DeletedDocDirDropsParseErrors(t *testing.T) {
	root := writeSpec(t)
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n"+brokenFileAttr)

	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := len(ws.Report().ParseErrors); got != 1 {
		t.Fatalf("parse errors = %d, want the broken file", got)
	}

	if err := os.RemoveAll(filepath.Join(root, "sw")); err != nil {
		t.Fatalf("removing the document directory: %v", err)
	}
	if _, err := ws.Apply(ChangeSet{FullRescan: true}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if got := len(ws.Report().ParseErrors); got != 0 {
		t.Errorf("parse errors after the document directory vanished = %v, want none", ws.Report().ParseErrors)
	}
	if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
		t.Errorf("report after the directory vanished differs from a cold run:\n got:\n%s\nwant:\n%s", got, want)
	}
}

// TestApply_UnreadableSchemaRecovers: a schema read that failed must not leave
// the last successful hash behind. With the stale hash kept, the next event
// carrying the same bytes short-circuited the hash check and the failure became
// permanent.
func TestApply_UnreadableSchemaRecovers(t *testing.T) {
	root := writeSpec(t)
	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	schemaPath := filepath.Join(root, "sw", "schema.yaml")

	if err := os.Chmod(schemaPath, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	if _, err := os.ReadFile(schemaPath); err == nil {
		_ = os.Chmod(schemaPath, 0o600)
		t.Skip("permissions are not enforced for this user")
	}
	if _, err := ws.Apply(ChangeSet{Paths: []string{schemaPath}}); err != nil {
		t.Fatalf("Apply with an unreadable schema: %v", err)
	}
	if got := len(ws.Report().ParseErrors); got != 1 {
		t.Fatalf("parse errors = %d, want the unreadable schema", got)
	}

	// The bytes never changed; only the permissions did.
	if err := os.Chmod(schemaPath, 0o600); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	if _, err := ws.Apply(ChangeSet{Paths: []string{schemaPath}}); err != nil {
		t.Fatalf("Apply after the schema became readable: %v", err)
	}
	if got := len(ws.Report().ParseErrors); got != 0 {
		t.Errorf("parse errors after the schema became readable = %v, want none", ws.Report().ParseErrors)
	}
	if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
		t.Errorf("recovered report differs from a cold run:\n got:\n%s\nwant:\n%s", got, want)
	}
}

// TestApply_BrokenRelativeRefRecovers: a document schema whose relative $ref does
// not resolve records no dependency (it never got that far), so the file the ref
// names is not a schema path. While a schema is broken, any schema file event has
// to recompile, or the document could never be repaired by creating the file.
func TestApply_BrokenRelativeRefRecovers(t *testing.T) {
	root := t.TempDir()
	write(t, root, "sw/schema.yaml", `$schema: https://json-schema.org/draft/2020-12/schema
title: Software
type: object
properties:
  asil:
    type: string
allOf:
  - $ref: ../shared/base.yaml
x-reqmd:
  document-id: sw
`)
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Parser\n```reqmd\nasil: A\n```\n")

	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := len(ws.Report().ParseErrors); got != 1 {
		t.Fatalf("parse errors = %d, want the unresolved $ref", got)
	}

	write(t, root, "shared/base.yaml", `$schema: https://json-schema.org/draft/2020-12/schema
title: Shared base
type: object
properties:
  asil:
    type: string
`)
	if _, err := ws.Apply(ChangeSet{Paths: []string{filepath.Join(root, "shared", "base.yaml")}}); err != nil {
		t.Fatalf("Apply creating the missing ref target: %v", err)
	}
	if got := len(ws.Report().ParseErrors); got != 0 {
		t.Errorf("parse errors after creating the ref target = %v, want none", ws.Report().ParseErrors)
	}
	if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
		t.Errorf("recovered report differs from a cold run:\n got:\n%s\nwant:\n%s", got, want)
	}
}

// TestOpen_BrokenSchemaCompilesFilterPermissively: a schema that does not
// compile leaves the declared attribute set incomplete, so a --filter expression
// naming a name no schema declares is not "unknown" — the schema error is the
// finding. The session must stay resident (exit 2, never 1) and print no
// unknown-attribute warning.
func TestOpen_BrokenSchemaCompilesFilterPermissively(t *testing.T) {
	root := t.TempDir()
	write(t, root, "sw/schema.yaml", `$schema: https://json-schema.org/draft/2020-12/schema
title: Software
type: object
properties:
  owner:
    type: string
allOf:
  - $ref: ./missing.yaml
x-reqmd:
  document-id: sw
`)
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Parser\n```reqmd\nowner: alice\n```\n")

	ws, res, err := Open(Options{Root: root, FilterExpr: `nosuch == "x"`})
	if err != nil {
		t.Fatalf("Open with a broken schema and a filter = %v, want the session to stay resident", err)
	}
	if got := ws.FilterWarnings(); len(got) != 0 {
		t.Errorf("FilterWarnings = %v, want none: relaxation came from the broken schema, not --relaxed-filter", got)
	}
	if res.Errors == 0 {
		t.Error("the broken schema did not fail the cycle")
	}
	if got := ws.Report().ExitCode(); got != 2 {
		t.Errorf("exit code = %d, want 2 (the schema error decides it)", got)
	}
}

// inlineSchema is a document schema that declares the filter's attributes
// inline, i.e. what "repair by inlining" produces instead of composing a
// vendored base. withNosuch decides whether the attribute the --filter names is
// declared: without it, a strict filter compile fails.
func inlineSchema(withNosuch bool) string {
	s := `$schema: https://json-schema.org/draft/2020-12/schema
title: Software
type: object
properties:
  variant:
    type: string
    enum: [Base, Premium]
`
	if withNosuch {
		s += "  nosuch:\n    type: string\n"
	}
	return s + `x-reqmd:
  document-id: sw
`
}

// coldAnswer opens a fresh workspace with the given options and returns its
// report text, its exit code and the error the cold run fails with, so a
// resident cycle can be compared with what `reqmd check` says about the same
// tree.
func coldAnswer(t *testing.T, opts Options) (text string, code int, err error) {
	t.Helper()
	cold, _, err := Open(opts)
	if err != nil {
		return "", 0, err
	}
	return reportText(t, cold.Report()), cold.Report().ExitCode(), nil
}

// applyCycle applies one non-rescan batch naming paths and fails unless the
// cycle was rejected with the filter compile failure, returning that error so a
// caller can compare it with the cold run's.
func applyCycle(t *testing.T, ws *Workspace, paths ...string) error {
	t.Helper()
	_, err := ws.Apply(ChangeSet{Paths: paths})
	if err == nil {
		t.Fatal("the cycle was applied; a filter that no longer compiles must fail it")
	}
	if !strings.Contains(err.Error(), `unknown attribute "nosuch"`) {
		t.Fatalf("Apply error = %v, want the unknown-attribute compile failure", err)
	}
	return err
}

// assertMatchesColdRun fails unless the resident report and exit code are exactly
// what a cold run over the same tree produces.
func assertMatchesColdRun(t *testing.T, ws *Workspace, opts Options) {
	t.Helper()
	wantText, wantCode, err := coldAnswer(t, opts)
	if err != nil {
		t.Fatalf("the cold run failed: %v", err)
	}
	if got := reportText(t, ws.Report()); got != wantText {
		t.Fatalf("the resident report differs from a cold run:\n got:\n%s\nwant:\n%s", got, wantText)
	}
	if got := ws.Report().ExitCode(); got != wantCode {
		t.Errorf("resident exit code = %d, want the cold run's %d", got, wantCode)
	}
}

// TestApply_DocumentSchemaEditRecompilesFilter is the inline-repair direction of
// the filter-invalidation bug: a document's own schema.yaml edit moves the
// declared attribute set exactly as a vendored base edit does, so the compiled
// --filter has to be rebuilt with it. The resident session starts with an
// uncompilable schema (which relaxes the filter compile) and repairs it by
// inlining the properties: the filter now compiles strictly and fails, which is
// a cycle that cannot be applied, not a filtered view to publish.
func TestApply_DocumentSchemaEditRecompilesFilter(t *testing.T) {
	root := t.TempDir()
	write(t, root, "sw/schema.yaml", filterBrokenLeaf)
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Parser\n```reqmd\nvariant: Base\n```\n")
	schemaPath := filepath.Join(root, "sw", "schema.yaml")

	opts := Options{Root: root, FilterExpr: `nosuch == "x"`}
	ws, _, err := Open(opts)
	if err != nil {
		t.Fatalf("Open with a broken schema and a filter = %v, want the session to stay resident", err)
	}
	before := reportText(t, ws.Report())

	write(t, root, "sw/schema.yaml", inlineSchema(false))
	cycleErr := applyCycle(t, ws, schemaPath)
	// The same tree is exactly what a cold run refuses with, so the failure is
	// the cold run's, not a resident-only artifact.
	if _, _, coldErr := coldAnswer(t, opts); coldErr == nil || coldErr.Error() != cycleErr.Error() {
		t.Fatalf("cold run = %v, want the resident cycle's %v", coldErr, cycleErr)
	}
	if got := reportText(t, ws.Report()); got != before {
		t.Fatalf("the failed cycle published a report:\n got:\n%s\nwant:\n%s", got, before)
	}

	// The fix declares the attribute the filter names. The next cycle is a plain
	// incremental batch naming the schema.yaml, and it converges.
	write(t, root, "sw/schema.yaml", inlineSchema(true))
	if _, err := ws.Apply(ChangeSet{Paths: []string{schemaPath}}); err != nil {
		t.Fatalf("Apply after the inline repair declared the attribute: %v", err)
	}
	assertMatchesColdRun(t, ws, opts)
}

// TestApply_RemovedDeclarationInvalidatesFilter is the other direction: the
// filter compiles strictly at startup, and deleting the declaration it depends
// on must fail the cycle that sees the edit rather than keep validating against
// the attribute picture the filter was compiled with.
func TestApply_RemovedDeclarationInvalidatesFilter(t *testing.T) {
	root := t.TempDir()
	write(t, root, "sw/schema.yaml", inlineSchema(true))
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Parser\n```reqmd\nvariant: Base\nnosuch: x\n```\n")
	schemaPath := filepath.Join(root, "sw", "schema.yaml")

	opts := Options{Root: root, FilterExpr: `nosuch == "x"`}
	ws, _, err := Open(opts)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	before := reportText(t, ws.Report())

	write(t, root, "sw/schema.yaml", inlineSchema(false))
	cycleErr := applyCycle(t, ws, schemaPath)
	if _, _, coldErr := coldAnswer(t, opts); coldErr == nil || coldErr.Error() != cycleErr.Error() {
		t.Fatalf("cold run = %v, want the resident cycle's %v", coldErr, cycleErr)
	}
	if got := reportText(t, ws.Report()); got != before {
		t.Fatalf("the failed cycle published a report:\n got:\n%s\nwant:\n%s", got, before)
	}

	// Restoring the declaration makes the filter valid again; the next
	// incremental cycle equals a cold run.
	write(t, root, "sw/schema.yaml", inlineSchema(true))
	if _, err := ws.Apply(ChangeSet{Paths: []string{schemaPath}}); err != nil {
		t.Fatalf("Apply after the declaration came back: %v", err)
	}
	assertMatchesColdRun(t, ws, opts)
}

// TestApply_NonFilterFailureReReadsTheTree pins the dirty branch: a cycle can
// fail for a reason other than the --filter (here a results read), and the next
// cycle cannot trust the tree it left behind. The failed batch also named a file
// of a document directory that did not exist yet, which is what makes the cycle
// a rescan; the failure arrives before the walk, so the directory is not even
// staged. The fix — the results file comes back — names only that file, so an
// incremental cycle that trusted the half-applied tree would never read the new
// document directory and would report a tree a cold run does not.
func TestApply_NonFilterFailureReReadsTheTree(t *testing.T) {
	root := writeSpec(t)
	resultsDir := t.TempDir()
	ctrf := filepath.Join(resultsDir, "run.ctrf.json")
	writeCTRF(t, ctrf, "passed")
	opts := Options{Root: root, ResultsPaths: []string{ctrf}}

	ws, _, err := Open(opts)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	before := reportText(t, ws.Report())

	write(t, root, "hw/schema.yaml", `$schema: https://json-schema.org/draft/2020-12/schema
title: Hardware
type: object
properties:
  priority:
    type: string
    enum: [Low, High]
x-reqmd:
  document-id: hw
  level: hardware
`)
	write(t, root, "hw/hw.md", "# Hardware\n\n## HW-001: Board\n```reqmd\npriority: High\n```\n")
	// The runner rewrites its report in the same debounce window.
	if err := os.Remove(ctrf); err != nil {
		t.Fatalf("removing the results file: %v", err)
	}
	if _, err := ws.Apply(ChangeSet{Paths: []string{ctrf, filepath.Join(root, "hw", "hw.md")}}); err == nil {
		t.Fatal("the cycle with an unreadable results path did not fail")
	}
	if got := reportText(t, ws.Report()); got != before {
		t.Fatalf("the failed cycle changed the report:\n got:\n%s\nwant:\n%s", got, before)
	}

	writeCTRF(t, ctrf, "passed")
	if _, err := ws.Apply(ChangeSet{Paths: []string{ctrf}}); err != nil {
		t.Fatalf("Apply after the results file returned: %v", err)
	}
	assertMatchesColdRun(t, ws, opts)
	if !strings.Contains(reportText(t, ws.Report()), "HW-001") {
		t.Error("the report does not list the document directory the failed cycle named")
	}
}
