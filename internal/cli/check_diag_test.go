package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestCheckWarnsOnDirWithoutSchema pins the silent-skip guard: a directory that
// holds .md files but no schema.yaml validates nothing, so `check` names it
// instead of letting a whole document directory disappear from the report. It
// stays a warning — exit code and stdout are unchanged.
func TestCheckWarnsOnDirWithoutSchema(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "good/schema.yaml", "type: object\n")
	writeFile(t, root, "good/g.md", "# Good\n\n## REQ-1: fine\n```reqmd\n```\n")
	writeFile(t, root, "forgot/schema.yaml.bak", "type: object\n")
	writeFile(t, root, "forgot/f.md", "# Forgotten\n\n## REQ-9: never validated\n```reqmd\n```\n")

	var out string
	var err error
	stderr := captureStderr(t, func() {
		out, err = runCmd(t, newCheckCmd(), root)
	})
	if err != nil {
		t.Fatalf("check failed: %v\n%s", err, out)
	}
	want := "warning: " + filepath.Join(root, "forgot") + " has .md files but no schema.yaml"
	if !strings.Contains(stderr, want) {
		t.Errorf("stderr is missing %q:\n%s", want, stderr)
	}
	if !strings.Contains(out, "1 total") {
		t.Errorf("the warning must not change the report:\n%s", out)
	}
}

// TestCheckNoSchemaWarningOnCleanTree pins that a tree where every .md file
// belongs to a document prints no such warning.
func TestCheckNoSchemaWarningOnCleanTree(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "good/schema.yaml", "type: object\n")
	writeFile(t, root, "good/g.md", "# Good\n\n## REQ-1: fine\n```reqmd\n```\n")

	var out string
	var err error
	stderr := captureStderr(t, func() {
		out, err = runCmd(t, newCheckCmd(), root)
	})
	if err != nil {
		t.Fatalf("check failed: %v\n%s", err, out)
	}
	if strings.Contains(stderr, "has .md files but no schema.yaml") {
		t.Errorf("a fully covered tree must not warn:\n%s", stderr)
	}
}
