package cli

import (
	"strings"
	"testing"
)

func TestCheckJSONReportsItemRefFindings(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "power/schema.yaml", `type: object
x-reqmd:
  document-id: power
  type: power-requirements
`)
	writeFile(t, root, "power/power.md", "## POWER-001\n```reqmd\nversion: 3\n```\n")
	writeFile(t, root, "sw/schema.yaml", `type: object
properties:
  depends-on:
    type: string
    format: item-ref
  related:
    type: array
    items:
      type: string
      format: item-ref
`)
	writeFile(t, root, "sw/sw.md", "## SW-001\n```reqmd\ndepends-on: power/POWER-001~1\nrelated: [power/POWER-999]\n```\n")

	out, err := runCmd(t, newCheckCmd(), "--json", root)
	if err == nil {
		t.Fatalf("check --json succeeded, want findings:\n%s", out)
	}
	for _, want := range []string{
		`"code": "broken-ref"`,
		`attribute \"related\"`,
		`power/POWER-999`,
		`"code": "version-pin"`,
		`depends-on`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("check --json output missing %q:\n%s", want, out)
		}
	}
}

func TestCheckJSONBrokenItemRefIsError(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", `type: object
properties:
  depends-on:
    type: string
    format: item-ref
`)
	writeFile(t, root, "sw/sw.md", "## SW-001\n```reqmd\ndepends-on: power/POWER-999\n```\n")

	out, err := runCmd(t, newCheckCmd(), "--json", root)
	if err == nil {
		t.Fatalf("check --json succeeded for a broken item-ref, want error:\n%s", out)
	}
	for _, want := range []string{
		`"level": "ERROR"`,
		`"code": "broken-ref"`,
		`"exit_code": 1`,
		`attribute \"depends-on\"`,
		`power/POWER-999`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("check --json output missing %q:\n%s", want, out)
		}
	}
}
