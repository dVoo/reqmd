package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// writeFile writes content to rel under dir, creating parent directories.
func writeFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// runCmd executes a cobra command with args, capturing stdout+stderr. Errors and
// usage are silenced the way the root command silences them, so what a test sees
// is what main prints, not cobra's own "Error:" line.
func runCmd(t *testing.T, cmd *cobra.Command, args ...string) (string, error) {
	t.Helper()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs(args)
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true
	err := cmd.Execute()
	return buf.String(), err
}

// ansiSeq matches the color escapes the text reporters emit.
var ansiSeq = regexp.MustCompile("\x1b\\[[0-9;]*m")

// stripANSI removes the color escapes, so a test pins the text a terminal shows.
func stripANSI(s string) string {
	return ansiSeq.ReplaceAllString(s, "")
}

// mdReq renders a requirement heading plus its ```reqmd YAML block.
func mdReq(id, title, attrs string) string {
	return fmt.Sprintf("## %s: %s\n```reqmd\n%s```\n\n", id, title, attrs)
}

// variantSchema is a minimal schema declaring the custom `variant`
// attribute. `status`, `trace`, and `requires-trace-from` are reqmd
// built-ins injected automatically, so they need no declaration.
const variantSchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Test Requirements"
type: object
properties:
  variant:
    type: array
    items:
      type: string
      enum: [Base, Premium]
additionalProperties: false
`

// verifySchema adds the custom `verify` attribute used by measures in the
// --filter + --results test.
const verifySchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Test Requirements"
type: object
properties:
  variant:
    type: array
    items:
      type: string
      enum: [Base, Premium]
  verify:
    type: string
    enum: [Test, Review]
additionalProperties: false
`

// writeVariantSpec creates a single-document spec with SW-001 (Base) and
// SW-002 (Premium). Returns the spec root.
func writeVariantSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", variantSchema)
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+
		mdReq("SW-001", "Base parser", "status: approved\nvariant: [Base]\n")+
		mdReq("SW-002", "Premium schema", "status: approved\nvariant: [Premium]\n"))
	return root
}

// writeDisjointSpec creates a two-doc spec whose only trace link (SW-001
// [Base] → SYS-001 [Premium]) has zero variant overlap. Returns the root.
func writeDisjointSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sys\n")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-001", "Platform", "status: approved\nvariant: [Premium]\n"))
	writeFile(t, root, "sw/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sw\n  upstream: [sys]\n")
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Base client", "status: approved\nvariant: [Base]\ntrace: [sys/SYS-001]\n"))
	return root
}

// writeDisjointCleanSpec is like writeDisjointSpec but the trace link
// overlaps (SW-001 [Base, Premium] → SYS-001 [Premium]) and the sw
// schema declares `x-reqmd.disjoint-check: variant`.
func writeDisjointCleanSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sys\n")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-001", "Platform", "status: approved\nvariant: [Premium]\n"))
	writeFile(t, root, "sw/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sw\n  type: software\n  upstream: [sys]\n  disjoint-check: variant\n")
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Premium client", "status: approved\nvariant: [Base, Premium]\ntrace: [sys/SYS-001]\n"))
	return root
}

// writeCoverageSpec creates a two-doc V-model: SYS-001 (Base) expects
// coverage from the software level; its only provider SW-001 (Premium)
// traces to it. Returns the root.
func writeCoverageSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sys\n  type: system\n")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-001", "Platform", "status: approved\nvariant: [Base]\nrequires-trace-from: [software]\n"))
	writeFile(t, root, "sw/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sw\n  type: software\n  upstream: [sys]\n")
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Premium client", "status: approved\nvariant: [Premium]\ntrace: [sys/SYS-001]\n"))
	return root
}

// writeMeasureSpec creates a single-doc spec with one Base measure
// (verify: Test) that a manual result can trace to.
func writeMeasureSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", verifySchema+"\nx-reqmd:\n  document-id: sw\n")
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Base measure", "status: approved\nvariant: [Base]\nverify: Test\n"))
	return root
}

// writeManualResult creates a manual-results dir with a single result of
// the given outcome tracing to measureID. Returns the results dir.
func writeManualResult(t *testing.T, measureID, outcome string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "schema.yaml", `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Manual Results"
type: object
properties:
  x-reqmd.outcome:
    type: string
    enum: [pass, fail, skipped, inconclusive]
  x-reqmd.verified-at:
    type: string
additionalProperties: false
`)
	writeFile(t, dir, "results.md", "# Results\n\n"+mdReq("RESULT-1", "review", fmt.Sprintf("x-reqmd.outcome: %s\nx-reqmd.verified-at: 2025-01-15\ntrace: [%s]\n", outcome, measureID)))
	return dir
}

// gitHelper returns a closure that runs git commands in dir with a
// hermetic identity, failing the test on any error.
func gitHelper(t *testing.T, dir string) func(args ...string) {
	t.Helper()
	return func(args ...string) {
		cmd := exec.CommandContext(context.Background(), "git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "HOME="+dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

// captureStderr runs fn with os.Stderr redirected and returns what was written.
// Filter warnings are printed straight to stderr (they are not part of a
// command's output stream), so this is the only way to assert on them.
//
// The pipe is drained while fn runs: a pipe buffers 64 KiB, so reading only
// after fn returns deadlocks a command that writes more than that.
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stderr = w
	type captured struct {
		data []byte
		err  error
	}
	done := make(chan captured, 1)
	go func() {
		data, readErr := io.ReadAll(r)
		done <- captured{data: data, err: readErr}
	}()
	defer func() {
		os.Stderr = orig
		_ = r.Close()
	}()
	fn()
	if err := w.Close(); err != nil {
		t.Fatalf("closing the stderr pipe: %v", err)
	}
	got := <-done
	if got.err != nil {
		t.Fatalf("reading the captured stderr: %v", got.err)
	}
	return string(got.data)
}

// TestCaptureStderrDrainsConcurrently pins the concurrent read: a command that
// writes more than the pipe's 64 KiB buffer would block forever on the write if
// the read only started after it returned.
func TestCaptureStderrDrainsConcurrently(t *testing.T) {
	const lines = 200
	got := captureStderr(t, func() {
		for range lines {
			fmt.Fprintln(os.Stderr, strings.Repeat("x", 1024))
		}
	})
	if want := lines * (1024 + 1); len(got) != want {
		t.Errorf("captured %d bytes, want %d", len(got), want)
	}
}
