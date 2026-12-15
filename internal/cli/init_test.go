package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInit_GenericPreset checks the default preset renders a schema and an
// example document with the requested prefix.
func TestInit_GenericPreset(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-spec")

	_, err := runCmd(t, newInitCmd(), dir, "--id-prefix", "REQ-")
	if err != nil {
		t.Fatalf("init: %v", err)
	}

	schema := readFileString(t, filepath.Join(dir, "schema.yaml"))
	for _, want := range []string{`type: "requirements"`, `document-id: "my-spec"`, `id-prefix: "REQ-"`, `title: "my-spec Requirements"`} {
		if !strings.Contains(schema, want) {
			t.Errorf("schema.yaml missing %q:\n%s", want, schema)
		}
	}

	example := readFileString(t, filepath.Join(dir, "requirements.md"))
	if !strings.Contains(example, "## REQ-001") {
		t.Errorf("example does not use the id-prefix:\n%s", example)
	}
}

// TestInit_ResultsPreset checks the results preset overrides type and prefix
// so the scaffolded directory is a valid manual-results document.
func TestInit_ResultsPreset(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "results")

	_, err := runCmd(t, newInitCmd(), dir, "--preset", "results")
	if err != nil {
		t.Fatalf("init: %v", err)
	}

	schema := readFileString(t, filepath.Join(dir, "schema.yaml"))
	for _, want := range []string{"type: verify-results", `id-prefix: "VR"`, "x-reqmd.outcome"} {
		if !strings.Contains(schema, want) {
			t.Errorf("results schema missing %q:\n%s", want, schema)
		}
	}
}

// TestInit_CustomPresetDir checks a preset directory renders both templates
// with the schema variables. The preset owns the type, so a custom preset
// renders the default type rather than one supplied on the command line.
func TestInit_CustomPresetDir(t *testing.T) {
	preset := t.TempDir()
	writeFile(t, preset, "schema.yaml.tmpl", "x-reqmd:\n  type: \"{{ .Type }}\"\n  id-prefix: {{ .IDPrefix }}\n")
	writeFile(t, preset, "example.md.tmpl", "# {{ .Title }}\n\n## {{ .IDPrefix }}001\n```reqmd\nstatus: draft\n```\n")

	target := filepath.Join(t.TempDir(), "custom")
	_, err := runCmd(t, newInitCmd(), target, "--preset", preset, "--id-prefix", "SC-")
	if err != nil {
		t.Fatalf("init: %v", err)
	}

	schema := readFileString(t, filepath.Join(target, "schema.yaml"))
	if !strings.Contains(schema, "id-prefix: SC-") || !strings.Contains(schema, `type: "requirements"`) {
		t.Errorf("custom schema not rendered with variables:\n%s", schema)
	}
	example := readFileString(t, filepath.Join(target, "requirements.md"))
	if !strings.Contains(example, "SC-001") {
		t.Errorf("custom example not rendered:\n%s", example)
	}
}

// TestInit_ExistingFilesNeedForce checks an existing document aborts the run
// unless --force is given.
func TestInit_ExistingFilesNeedForce(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "existing")
	if _, err := runCmd(t, newInitCmd(), dir); err != nil {
		t.Fatalf("first init: %v", err)
	}

	if _, err := runCmd(t, newInitCmd(), dir); err == nil {
		t.Fatal("expected an error when the schema already exists")
	}

	if _, err := runCmd(t, newInitCmd(), dir, "--force"); err != nil {
		t.Fatalf("init --force: %v", err)
	}
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(b)
}

// minimalPresetSchema is a valid schema for custom-preset fixtures.
const minimalPresetSchema = `x-reqmd:
  type: requirements
$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "p"
title: "P"
type: object
properties: {}
additionalProperties: false
`

// TestInit_EveryPresetPassesCheck is the init contract: a fresh scaffold from
// any built-in preset, with or without an --id-prefix override, checks clean.
func TestInit_EveryPresetPassesCheck(t *testing.T) {
	for _, tc := range []struct{ preset, prefix string }{
		{"generic", ""}, {"generic", "SYS"},
		{"aspice", ""}, {"aspice", "SYS"},
		{"results", ""}, {"results", "MY"},
	} {
		t.Run(tc.preset+"_"+tc.prefix, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "tree")
			args := []string{dir, "--preset", tc.preset}
			if tc.prefix != "" {
				args = append(args, "--id-prefix", tc.prefix)
			}
			if out, err := runCmd(t, newInitCmd(), args...); err != nil {
				t.Fatalf("init: %v\n%s", err, out)
			}
			if out, err := runCmd(t, newCheckCmd(), "--strict", dir); err != nil {
				t.Fatalf("fresh %s scaffold does not check clean: %v\n%s", tc.preset, err, out)
			}
		})
	}
}

// TestInit_HostileIDPrefixNeverWritesBrokenTree pins the invariant behind
// L9-03: a prefix is user data, so init either rejects it loudly or writes a
// tree that passes check — never a tree that fails its own scaffold.
func TestInit_HostileIDPrefixNeverWritesBrokenTree(t *testing.T) {
	for _, prefix := range []string{"A: B", "[A]", "{A}", "- R", "A #B", "A\nB"} {
		dir := filepath.Join(t.TempDir(), "tree")
		if _, err := runCmd(t, newInitCmd(), dir, "--id-prefix", prefix); err != nil {
			if _, statErr := os.Stat(filepath.Join(dir, "schema.yaml")); statErr == nil {
				t.Errorf("prefix %q: rejected but left schema.yaml behind", prefix)
			}
			continue
		}
		if out, err := runCmd(t, newCheckCmd(), dir); err != nil {
			t.Errorf("prefix %q: init accepted it but check failed: %v\n%s", prefix, err, out)
		}
	}
}

// TestInit_QuotesInterpolatedSchemaValues checks user data is YAML-quoted, so
// a target directory containing a double quote still yields a loadable schema.
func TestInit_QuotesInterpolatedSchemaValues(t *testing.T) {
	dir := filepath.Join(t.TempDir(), `a"b`)
	if out, err := runCmd(t, newInitCmd(), dir); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}

	schema := readFileString(t, filepath.Join(dir, "schema.yaml"))
	for _, want := range []string{`$id: "a\"b"`, `title: "a\"b Requirements"`, `id-prefix: "REQ"`} {
		if !strings.Contains(schema, want) {
			t.Errorf("schema.yaml missing %q:\n%s", want, schema)
		}
	}
	if out, err := runCmd(t, newCheckCmd(), dir); err != nil {
		t.Errorf("scaffold in a quoted directory does not check clean: %v\n%s", err, out)
	}
}

// TestInit_CustomPresetPrefersExampleOverReadme checks a README.md in a shared
// preset directory is not scaffolded as the requirements document.
func TestInit_CustomPresetPrefersExampleOverReadme(t *testing.T) {
	preset := t.TempDir()
	writeFile(t, preset, "schema.yaml", minimalPresetSchema)
	writeFile(t, preset, "README.md", "# Preset readme\n")
	writeFile(t, preset, "example.md", "# Example\n\n## SC-001\n```reqmd\nstatus: draft\n```\n")

	target := filepath.Join(t.TempDir(), "out")
	if out, err := runCmd(t, newInitCmd(), target, "--preset", preset); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(target, "README.md")); err == nil {
		t.Error("README.md was scaffolded as the requirements document")
	}
	if example := readFileString(t, filepath.Join(target, "example.md")); !strings.Contains(example, "## SC-001") {
		t.Errorf("example.md was not scaffolded:\n%s", example)
	}
	if out, err := runCmd(t, newCheckCmd(), target); err != nil {
		t.Errorf("custom scaffold does not check clean: %v\n%s", err, out)
	}
}

// TestInit_CustomPresetWithoutRequirementsFails checks a preset whose example
// carries no requirement block fails loudly instead of scaffolding an empty doc.
func TestInit_CustomPresetWithoutRequirementsFails(t *testing.T) {
	preset := t.TempDir()
	writeFile(t, preset, "schema.yaml", minimalPresetSchema)
	writeFile(t, preset, "README.md", "# Only a readme\n")

	_, err := runCmd(t, newInitCmd(), filepath.Join(t.TempDir(), "out"), "--preset", preset)
	if err == nil || !strings.Contains(err.Error(), "contains no requirements") {
		t.Fatalf("err = %v, want an example-contains-no-requirements error", err)
	}
}

// TestInit_FailedTemplateWritesNothing checks a render failure is atomic: no
// partial schema.yaml is left behind, so a retry works without --force.
func TestInit_FailedTemplateWritesNothing(t *testing.T) {
	preset := t.TempDir()
	writeFile(t, preset, "schema.yaml.tmpl", minimalPresetSchema)
	writeFile(t, preset, "example.md.tmpl", "# {{ .Title }}\n{{ if }}\n")

	target := filepath.Join(t.TempDir(), "out")
	if _, err := runCmd(t, newInitCmd(), target, "--preset", preset); err == nil {
		t.Fatal("expected the broken template to fail the run")
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		t.Fatalf("reading target: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("failed init left %d file(s) behind", len(entries))
	}

	writeFile(t, preset, "example.md.tmpl", "# {{ .Title }}\n\n## REQ-001\n```reqmd\nstatus: draft\n```\n")
	if out, err := runCmd(t, newInitCmd(), target, "--preset", preset); err != nil {
		t.Fatalf("retry after fixing the template: %v\n%s", err, out)
	}
}

// TestInit_CustomPresetPlainFilesVerbatim checks plain preset files are not
// parsed as Go templates, so prose containing {{ }} scaffolds unchanged.
func TestInit_CustomPresetPlainFilesVerbatim(t *testing.T) {
	preset := t.TempDir()
	writeFile(t, preset, "schema.yaml", minimalPresetSchema)
	writeFile(t, preset, "example.md", "# T\n\n## REQ-001\n```reqmd\nstatus: draft\n```\n\nUse {{ .Values.note }} in your chart.\n")

	target := filepath.Join(t.TempDir(), "out")
	if out, err := runCmd(t, newInitCmd(), target, "--preset", preset); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	if example := readFileString(t, filepath.Join(target, "example.md")); !strings.Contains(example, "{{ .Values.note }}") {
		t.Errorf("plain example was rendered as a template:\n%s", example)
	}
}

// TestInit_BuiltinPresetBeatsLocalDirectory checks a directory named like a
// built-in preset in the working directory cannot shadow it.
func TestInit_BuiltinPresetBeatsLocalDirectory(t *testing.T) {
	work := t.TempDir()
	if err := os.Mkdir(filepath.Join(work, "generic"), 0o750); err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)

	if out, err := runCmd(t, newInitCmd(), "out", "--preset", "generic"); err != nil {
		t.Fatalf("built-in generic was shadowed by ./generic: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(work, "out", "requirements.md")); err != nil {
		t.Errorf("built-in generic scaffold missing requirements.md: %v", err)
	}
}
