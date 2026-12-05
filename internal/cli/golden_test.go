package cli

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/reporter"
)

// updateGolden regenerates testdata/golden.txt instead of comparing.
var updateGolden = flag.Bool("update", false, "rewrite testdata/golden.txt")

const (
	goldenSpec    = "testdata/golden/spec"
	goldenResults = "testdata/golden/results"
	goldenFile    = "testdata/golden.txt"
)

// goldenCase is one command invocation whose stdout and exit code are pinned.
// When outFiles is true the command writes into a temp directory and the
// written tree is pinned instead of stdout.
type goldenCase struct {
	name     string
	args     []string
	outFiles bool
}

func goldenCases() []goldenCase {
	return []goldenCase{
		{name: "check", args: []string{"check", goldenSpec}},
		{name: "check-strict", args: []string{"check", "--strict", goldenSpec}},
		{name: "check-json", args: []string{"check", "--json", goldenSpec}},
		{name: "check-results", args: []string{"check", "--results", goldenResults, goldenSpec}},
		{name: "check-filter", args: []string{"check", "--filter", `"Premium" in variant`, goldenSpec}},
		{name: "ls", args: []string{"ls", goldenSpec}},
		{name: "ls-json", args: []string{"ls", "--json", goldenSpec}},
		{name: "ls-filter", args: []string{"ls", "--filter", `"Premium" in variant`, goldenSpec}},
		{name: "stats", args: []string{"stats", goldenSpec}},
		{name: "stats-json", args: []string{"stats", "--json", goldenSpec}},
		{name: "export-csv", args: []string{"export", "csv", goldenSpec}, outFiles: true},
		{name: "export-json", args: []string{"export", "json", goldenSpec}, outFiles: true},
		{name: "export-html", args: []string{"export", "html", goldenSpec}, outFiles: true},
	}
}

// TestGolden pins the observable output of every read-only command. It is the
// regression gate for refactors: a byte difference here is a behaviour change
// that has to be intended. Regenerate with `go test ./internal/cli -update`.
func TestGolden(t *testing.T) {
	var got strings.Builder
	for _, tc := range goldenCases() {
		fmt.Fprintf(&got, "=== %s ===\n%s", tc.name, runGoldenCase(t, tc))
	}

	if *updateGolden {
		if err := os.WriteFile(goldenFile, []byte(got.String()), 0o600); err != nil {
			t.Fatalf("writing golden: %v", err)
		}
		return
	}

	want, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatalf("reading golden: %v", err)
	}
	if got.String() == string(want) {
		return
	}
	t.Errorf("output differs from %s; rerun with -update if the change is intended:\n%s",
		goldenFile, firstDiff(string(want), got.String()))
}

func runGoldenCase(t *testing.T, tc goldenCase) string {
	t.Helper()
	args := tc.args
	var outDir string
	if tc.outFiles {
		outDir = t.TempDir()
		args = append(append([]string{}, args...), "-o", outDir)
	}

	out, err := runCmd(t, NewRootCmd(""), args...)
	exit := 0
	if err != nil {
		codeErr, ok := err.(*reporter.ExitCodeError)
		if !ok {
			t.Fatalf("%s: unexpected error: %v", tc.name, err)
		}
		exit = codeErr.Code
	}

	if tc.outFiles {
		out = writtenTree(t, outDir)
	}
	return fmt.Sprintf("exit %d\n%s\n", exit, out)
}

// writtenTree renders every file a command wrote, so a size or content change
// shows up as a readable diff. Pages and scripts are pinned by digest: they are
// large, generated, and their exact bytes are covered by the exporter tests.
func writtenTree(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "--- %s (%d bytes)\n", rel, len(data))
		if strings.HasSuffix(rel, ".html") || strings.HasSuffix(rel, ".js") {
			fmt.Fprintf(&b, "sha256 %x\n", sha256.Sum256(data))
			return nil
		}
		b.Write(data)
		if len(data) > 0 && data[len(data)-1] != '\n' {
			b.WriteString("\n")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("collecting output files: %v", err)
	}
	return b.String()
}

// firstDiff reports the first differing line so a failure is readable.
func firstDiff(want, got string) string {
	wantLines := strings.Split(want, "\n")
	gotLines := strings.Split(got, "\n")
	for i := 0; i < len(wantLines) && i < len(gotLines); i++ {
		if wantLines[i] != gotLines[i] {
			return fmt.Sprintf("line %d:\n  want: %q\n  got:  %q", i+1, wantLines[i], gotLines[i])
		}
	}
	return fmt.Sprintf("line count: want %d, got %d", len(wantLines), len(gotLines))
}
