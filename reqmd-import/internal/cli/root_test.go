package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/reqmd-import/exchange"
)

const schemaURL = "https://reqmd.dev/exchange/v1/schema.json"

const bundleJSON = `{
  "$schema": "` + schemaURL + `",
  "documents": [
    {"key": "root", "title": "Imported proxies", "x-reqmd": {"id-prefix": "IMP-", "type": "imported-requirements", "dir": "."}},
    {"key": "alpha", "title": "Package: alpha",
     "x-reqmd": {"id-prefix": "IMP-alpha-", "dir": "alpha", "file": "package.md"},
     "properties": {"x-reqmd.imported": {"type": "boolean"}},
     "items": [{"kind": "requirement", "key": "Foo-abc1234", "title": "Foo",
                "fields": {"x-reqmd.imported": true}}]}
  ]
}`

// exitCodeOf reports the process exit code the command's error carries: a
// failure that does not classify itself is a verdict about the bundle.
func exitCodeOf(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error")
	}
	var coder interface{ ExitCode() int }
	if errors.As(err, &coder) {
		return coder.ExitCode()
	}
	return 1
}

func TestRunFromFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "bundle.json")
	if err := os.WriteFile(src, []byte(bundleJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")

	var outBuf, errBuf bytes.Buffer
	cmd := NewRootCmd("test")
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{src, "-o", out})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr: %s)", err, errBuf.String())
	}

	for _, want := range []string{"schema.yaml", "alpha/schema.yaml", "alpha/package.md"} {
		if _, err := os.Stat(filepath.Join(out, want)); err != nil {
			t.Errorf("missing output %s: %v", want, err)
		}
	}
	if !strings.Contains(errBuf.String(), "wrote 3 file(s)") {
		t.Errorf("summary should report file count; got %q", errBuf.String())
	}
}

// TestRunUpstreamFlag pins the repeatable --upstream flag: every rendered
// document receives the tokens in its schema.yaml.
func TestRunUpstreamFlag(t *testing.T) {
	out := t.TempDir()

	var outBuf, errBuf bytes.Buffer
	cmd := NewRootCmd("test")
	cmd.SetIn(strings.NewReader(bundleJSON))
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"-o", out, "--upstream", "system-requirements", "--upstream", "stakeholder-needs"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr: %s)", err, errBuf.String())
	}
	for _, rel := range []string{"schema.yaml", filepath.Join("alpha", "schema.yaml")} {
		schema, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil {
			t.Fatalf("reading %s: %v", rel, err)
		}
		for _, want := range []string{"upstream:", "system-requirements", "stakeholder-needs"} {
			if !strings.Contains(string(schema), want) {
				t.Errorf("%s missing %q:\n%s", rel, want, schema)
			}
		}
	}
}

func TestRunFromStdin(t *testing.T) {
	out := t.TempDir()

	var outBuf, errBuf bytes.Buffer
	cmd := NewRootCmd("test")
	cmd.SetIn(strings.NewReader(bundleJSON))
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"-", "-o", out})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr: %s)", err, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(out, "alpha", "package.md")); err != nil {
		t.Errorf("missing alpha/package.md: %v", err)
	}
}

// TestRunFromStdinWithoutArgument pins the pipe-friendly default: no positional
// argument means stdin, so `reqmd-code ./src | reqmd-import -o spec/x` works.
func TestRunFromStdinWithoutArgument(t *testing.T) {
	out := t.TempDir()

	var outBuf, errBuf bytes.Buffer
	cmd := NewRootCmd("test")
	cmd.SetIn(strings.NewReader(bundleJSON))
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"-o", out})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr: %s)", err, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(out, "alpha", "package.md")); err != nil {
		t.Errorf("missing alpha/package.md: %v", err)
	}
}

// TestRunValidateOnly covers the conformance path for third-party producers:
// report every violation, need no -o, and touch no file.
func TestRunValidateOnly(t *testing.T) {
	absent := filepath.Join(t.TempDir(), "never-created")

	var outBuf, errBuf bytes.Buffer
	cmd := NewRootCmd("test")
	cmd.SetIn(strings.NewReader(bundleJSON))
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	// -o is accepted but must not be read or planned.
	cmd.SetArgs([]string{"--validate-only", "-o", absent})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr: %s)", err, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "bundle is valid") {
		t.Errorf("want the validity report on stderr, got %q (stdout %q)", errBuf.String(), outBuf.String())
	}
	if outBuf.Len() != 0 {
		t.Errorf("--validate-only must keep stdout empty, got %q", outBuf.String())
	}
	if _, err := os.Stat(absent); err == nil {
		t.Errorf("--validate-only must not create the output directory %s", absent)
	}

	// No -o at all is the normal conformance invocation.
	var stdout, stderr bytes.Buffer
	bare := NewRootCmd("test")
	bare.SetIn(strings.NewReader(bundleJSON))
	bare.SetOut(&stdout)
	bare.SetErr(&stderr)
	bare.SetArgs([]string{"--validate-only"})
	if err := bare.Execute(); err != nil {
		t.Fatalf("Execute without -o: %v (stderr: %s)", err, stderr.String())
	}
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "bundle is valid") {
		t.Errorf("report = stdout %q / stderr %q, want stderr only", stdout.String(), stderr.String())
	}

	// A broken bundle reports more than one problem in the same run.
	errCmd := NewRootCmd("test")
	errCmd.SetIn(strings.NewReader(`{"$schema":"` + schemaURL + `","documents":[
	  {"key":"d","title":"D","items":[
	    {"kind":"bogus","title":"a"},
	    {"kind":"requirement","title":"no key"}]}]}`))
	errCmd.SetOut(&bytes.Buffer{})
	errCmd.SetErr(&bytes.Buffer{})
	errCmd.SetArgs([]string{"--validate-only"})
	err := errCmd.Execute()
	if got := exitCodeOf(t, err); got != 1 {
		t.Errorf("exit code = %d, want 1 for a bundle whose content is wrong", got)
	}
	msg := err.Error()
	if !strings.Contains(msg, "kind \"bogus\"") || !strings.Contains(msg, "without a key") {
		t.Errorf("violations should be batched, got:\n%s", msg)
	}
}

// TestDefaultImportedFrom pins the renderer's origin defaulting: it applies only
// when writing (not --validate-only), only when an output directory is given,
// falls back to the directory's base name, keeps a producer's explicit value,
// and refuses a filesystem root as a group name.
func TestDefaultImportedFrom(t *testing.T) {
	newBundle := func() *exchange.Bundle {
		return &exchange.Bundle{
			Schema: schemaURL,
			Documents: []exchange.Document{
				{Key: "a", Title: "A", XReqmd: &exchange.XReqmd{}},
				{Key: "b", Title: "B", XReqmd: &exchange.XReqmd{ImportedFrom: "explicit"}},
			},
		}
	}

	tests := []struct {
		name     string
		outDir   string
		validate bool
		wantA    string
		wantB    string
	}{
		{"validate only skips", "spec/imported", true, "", "explicit"},
		{"no output dir", "", false, "", "explicit"},
		{"base name", "spec/00-doors", false, "00-doors", "explicit"},
		{"root skipped", "/", false, "", "explicit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := newBundle()
			defaultImportedFrom(b, tt.outDir, tt.validate)
			if got := b.Documents[0].XReqmd.ImportedFrom; got != tt.wantA {
				t.Errorf("doc a ImportedFrom = %q, want %q", got, tt.wantA)
			}
			if got := b.Documents[1].XReqmd.ImportedFrom; got != tt.wantB {
				t.Errorf("doc b ImportedFrom = %q, want %q", got, tt.wantB)
			}
		})
	}
}

// TestRunOutputIsRequired pins the required-flag contract: rendering without -o
// is an invocation error (exit 2, usage line), and "-" is not a directory.
func TestRunOutputIsRequired(t *testing.T) {
	var outBuf, errBuf bytes.Buffer
	cmd := NewRootCmd("test")
	cmd.SetIn(strings.NewReader(bundleJSON))
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs(nil)
	err := cmd.Execute()
	if got := exitCodeOf(t, err); got != 2 {
		t.Errorf("exit code = %d, want 2 for a missing -o", got)
	}
	for _, want := range []string{`required flag "output" not set`, "Usage:", "reqmd-import"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should carry %q; got:\n%s", want, err)
		}
	}

	dash := NewRootCmd("test")
	dash.SetIn(strings.NewReader(bundleJSON))
	dash.SetOut(&bytes.Buffer{})
	dash.SetErr(&bytes.Buffer{})
	dash.SetArgs([]string{"-", "-o", "-"})
	err = dash.Execute()
	if got := exitCodeOf(t, err); got != 2 {
		t.Errorf("exit code = %d, want 2 for -o -", got)
	}
	if !strings.Contains(err.Error(), `output must be a directory, not "-"`) {
		t.Errorf("error = %v, want the -o - refusal", err)
	}
}

// TestRunRejectsTooManyArgs pins the argument-count failure: usage line, exit 2.
func TestRunRejectsTooManyArgs(t *testing.T) {
	cmd := NewRootCmd("test")
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"a.json", "b.json", "-o", t.TempDir()})
	err := cmd.Execute()
	if got := exitCodeOf(t, err); got != 2 {
		t.Errorf("exit code = %d, want 2 for a wrong argument count", got)
	}
	if !strings.Contains(err.Error(), "Usage:") {
		t.Errorf("an argument-count failure should print the usage line; got:\n%s", err)
	}
}

// TestRunStatusMap covers the renderer-side status mapping flag: the flag is
// repeatable, every mapping it carries is applied, and an unmapped value falls
// back with a warning on stderr.
func TestRunStatusMap(t *testing.T) {
	out := t.TempDir()
	b := `{"$schema":"` + schemaURL + `","documents":[{"key":"d","title":"D","items":[
	  {"kind":"requirement","key":"1","title":"Mapped","status":"In Review"},
	  {"kind":"requirement","key":"2","title":"Mapped2","status":"Obsolete"},
	  {"kind":"requirement","key":"3","title":"Unmapped","status":"Legacy"}]}]}`

	var outBuf, errBuf bytes.Buffer
	cmd := NewRootCmd("test")
	cmd.SetIn(strings.NewReader(b))
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"-o", out, "--status-map", "In Review=review", "--status-map", "Obsolete=obsolete"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr: %s)", err, errBuf.String())
	}
	md, err := os.ReadFile(filepath.Join(out, "d", "requirements.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"status: review", "status: obsolete"} {
		if !strings.Contains(string(md), want) {
			t.Errorf("missing %q:\n%s", want, md)
		}
	}
	if !strings.Contains(string(md), "x-reqmd.source-status: Legacy") {
		t.Errorf("unmapped status should keep its provenance:\n%s", md)
	}
	if !strings.Contains(errBuf.String(), `status "Legacy"`) {
		t.Errorf("an unmapped status should warn on stderr, got %q", errBuf.String())
	}
}

func TestRunRejectsBadBundle(t *testing.T) {
	out := t.TempDir()
	cmd := NewRootCmd("test")
	cmd.SetIn(strings.NewReader(`{"$schema":"nope","documents":[]}`))
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"-", "-o", out})
	err := cmd.Execute()
	if got := exitCodeOf(t, err); got != 1 {
		t.Errorf("exit code = %d, want 1 for an unsupported schema URL", got)
	}
}

// TestRunRejectsMissingBundle pins the other half of the exit-code contract: a
// bundle that could not be opened is 2, not a verdict about its content.
func TestRunRejectsMissingBundle(t *testing.T) {
	cmd := NewRootCmd("test")
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{filepath.Join(t.TempDir(), "absent.json"), "-o", t.TempDir()})
	err := cmd.Execute()
	if got := exitCodeOf(t, err); got != 2 {
		t.Errorf("exit code = %d, want 2 for an unreadable bundle", got)
	}
	if !strings.Contains(err.Error(), "open bundle") {
		t.Errorf("error = %v, want an open-bundle message", err)
	}
}

// TestRunRejectsMalformedStatusMap pins that a flag value the command cannot
// use is the invocation being wrong (2), not a verdict about the bundle.
func TestRunRejectsMalformedStatusMap(t *testing.T) {
	cmd := NewRootCmd("test")
	cmd.SetIn(strings.NewReader(bundleJSON))
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"-o", t.TempDir(), "--status-map", "In Review"})
	err := cmd.Execute()
	if got := exitCodeOf(t, err); got != 2 {
		t.Errorf("exit code = %d, want 2 for a malformed --status-map", got)
	}
	if !strings.Contains(err.Error(), "invalid --status-map") {
		t.Errorf("error = %v, want an invalid --status-map message", err)
	}
}

// TestRunRejectsUnknownFlag pins the other invocation failure: an unparsable
// flag is exit 2 with the usage line, not a data verdict.
func TestRunRejectsUnknownFlag(t *testing.T) {
	cmd := NewRootCmd("test")
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--bogus", "-o", t.TempDir()})
	err := cmd.Execute()
	if got := exitCodeOf(t, err); got != 2 {
		t.Errorf("exit code = %d, want 2 for an unknown flag", got)
	}
	if !strings.Contains(err.Error(), "unknown flag: --bogus") || !strings.Contains(err.Error(), "Usage:") {
		t.Errorf("error = %v, want the parse failure plus usage", err)
	}
}

// TestRootReportsVersion pins the dev-build fallback: with no ldflags there is
// no version string, and cobra would otherwise omit --version entirely.
func TestRootReportsVersion(t *testing.T) {
	var outBuf bytes.Buffer
	cmd := NewRootCmd("")
	cmd.SetOut(&outBuf)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--version"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !strings.Contains(outBuf.String(), "(devel)") {
		t.Errorf("--version = %q, want the (devel) fallback", outBuf.String())
	}
}
