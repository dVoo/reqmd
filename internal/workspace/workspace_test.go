package workspace

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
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

// freshReport opens a brand-new workspace over the current on-disk state and
// returns its formatted report, i.e. the answer a cold `reqmd check` gives.
func freshReport(t *testing.T, root string) string {
	t.Helper()
	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return ws.Report().Format()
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
	if got, want := ws.Report().Format(), freshReport(t, root); got != want {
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
			if got, want := ws.Report().Format(), freshReport(t, root); got != want {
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

// TestOpen_DropBodies keeps the memory diet honest: check --watch must not
// retain prose, while serve must.
func TestOpen_KeepBodiesOption(t *testing.T) {
	root := writeSpec(t)

	lean, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	for _, doc := range lean.Documents() {
		for _, n := range doc.Nodes {
			if n.Body != "" || n.Rationale != "" {
				t.Errorf("%s: body/rationale retained with KeepBodies false: %q", n.Title, n.Body)
			}
		}
	}

	full, _, err := Open(Options{Root: root, KeepBodies: true})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	var bodies int
	for _, doc := range full.Documents() {
		for _, n := range doc.Nodes {
			if n.Body != "" {
				bodies++
			}
		}
	}
	if bodies == 0 {
		t.Error("KeepBodies true dropped prose")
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
	if _, err := ws.Apply(ChangeSet{Paths: []string{ctrf}}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if !hasCheck(ws, "failing-verdict") {
		t.Errorf("a failing verdict was not reported after the results change: %v", ws.CheckResults())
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
	if !strings.Contains(ws.Report().Format(), "SYS-001") {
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

// TestApply_ParseErrorKeepsSessionAlive checks that a broken file does not stop
// the session: the file's requirements disappear, the problem becomes a parse
// error in the report, and the next cycle still runs (so `--watch --json` emits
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
	if got, want := ws.Report().Format(), freshReport(t, root); got != want {
		t.Errorf("repaired report differs from a cold run:\n got:\n%s\nwant:\n%s", got, want)
	}
}
