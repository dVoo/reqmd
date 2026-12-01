package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestBaselineDiff_TwoTagFilter compares two tags of the repository named on
// the command line and verifies --filter scopes both snapshots (RFC §3.3). A
// missing second ref diffs against HEAD.
func TestBaselineDiff_TwoTagFilter(t *testing.T) {
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	base := "# Software\n\n" +
		mdReq("SW-001", "Base parser", "status: approved\nvariant: [Base]\n") +
		mdReq("SW-002", "Premium schema", "status: approved\nvariant: [Premium]\n")
	writeFile(t, repo, "sw/schema.yaml", variantSchema)
	writeFile(t, repo, "sw/sw.md", base)
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")

	writeFile(t, repo, "sw/sw.md", base+mdReq("SW-003", "Premium export", "status: approved\nvariant: [Premium]\n"))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	// Unfiltered: SW-003 appears as added.
	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2")
	if err != nil {
		t.Fatalf("baseline diff failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "SW-003") {
		t.Fatalf("unfiltered diff should show SW-003 added:\n%s", out)
	}

	// Omitting the second ref diffs the first against HEAD (v2 here).
	out, err = runCmd(t, newBaselineDiffCmd(), repo, "v1")
	if err != nil {
		t.Fatalf("baseline diff against HEAD failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "SW-003") {
		t.Fatalf("HEAD diff should show SW-003 added:\n%s", out)
	}

	// Filter to Base: SW-003 (Premium) is excluded from both snapshots.
	out, err = runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2", "--filter", `"Base" in variant`)
	if err != nil {
		t.Fatalf("baseline diff --filter failed: %v\n%s", err, out)
	}
	if strings.Contains(out, "SW-003") {
		t.Fatalf("filtered diff should not show SW-003:\n%s", out)
	}
}

// baseSchema is the v1 schema of the tests below: it declares no `variant`
// attribute, so a filter on `variant` is undeclared for that snapshot.
const baseSchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Test Requirements"
type: object
additionalProperties: false
`

// TestBaselineDiff_FilterAttributeIntroducedInSecondTag pins that the filter
// is compiled against the union of both snapshots: filtering on an attribute
// that only the newer tag declares is the canonical use of the flag and must
// diff instead of aborting. Filtering stays before diffing, so the requirement
// carrying the new attribute appears as added, and the reversed diff mirrors it.
func TestBaselineDiff_FilterAttributeIntroducedInSecondTag(t *testing.T) {
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	writeFile(t, repo, "sw/schema.yaml", baseSchema)
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Base parser", "status: approved\n"))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")

	// v2 declares `variant` and introduces SW-002 with variant: [Premium].
	writeFile(t, repo, "sw/schema.yaml", variantSchema)
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+
		mdReq("SW-001", "Base parser", "status: approved\n")+
		mdReq("SW-002", "Premium export", "status: approved\nvariant: [Premium]\n"))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2", "--filter", `"Premium" in variant`)
	if err != nil {
		t.Fatalf("filtering on an attribute introduced in %q failed: %v\n%s", "v2", err, out)
	}
	if !strings.Contains(out, "SW-002") || !strings.Contains(out, "added") {
		t.Fatalf("expected SW-002 added in the filtered diff:\n%s", out)
	}

	reversed, err := runCmd(t, newBaselineDiffCmd(), repo, "v2", "v1", "--filter", `"Premium" in variant`)
	if err != nil {
		t.Fatalf("reversed filtered diff failed: %v\n%s", err, reversed)
	}
	if !strings.Contains(reversed, "SW-002") || !strings.Contains(reversed, "removed") {
		t.Fatalf("expected SW-002 removed in the reversed diff:\n%s", reversed)
	}
}

// TestBaselineDiff_RelaxedFilterWarnsOnce pins that --relaxed-filter renders
// the compile-time warning a single time: the expression is compiled once, not
// once per snapshot.
func TestBaselineDiff_RelaxedFilterWarnsOnce(t *testing.T) {
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	writeFile(t, repo, "sw/schema.yaml", variantSchema)
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Base parser", "status: approved\nvariant: [Base]\n"))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Base parser", "status: approved\nvariant: [Base]\n")+
		mdReq("SW-002", "Premium schema", "status: approved\nvariant: [Premium]\n"))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2", "--relaxed-filter", "--filter", `nosuch == "x"`)
	if err != nil {
		t.Fatalf("baseline diff --relaxed-filter failed: %v\n%s", err, out)
	}
	if got := strings.Count(out, "warning:"); got != 1 {
		t.Fatalf("want exactly 1 warning, got %d:\n%s", got, out)
	}
}

// baselineBaseID is the canonical $id of the vendored base the tests below
// compose, and composedBase is that vendored file.
const baselineBaseID = "https://example.com/reqmd/base.json"

func baselineBase(extraProps string) string {
	return `$schema: "https://json-schema.org/draft/2020-12/schema"
$id: ` + baselineBaseID + `
title: "Shared base"
type: object
properties:
  asil:
    type: string
    enum: [A, B]
` + extraProps
}

// baselineLeaf composes two shared schemas: one by relative ref, one by its
// canonical $id.
const baselineLeaf = `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Test Requirements"
type: object
allOf:
  - $ref: ../shared/local.yaml
  - $ref: ` + baselineBaseID + `
`

// TestBaselineDiff_ComposedSchemaProjection: each snapshot compiles against its
// own vendored bytes, and the schema diff compares the compiled projection, so an
// edit confined to a composed base is reported. The working tree is left with a
// broken base: a snapshot that read it instead of the tag's copy would fail the
// whole run.
func TestBaselineDiff_ComposedSchemaProjection(t *testing.T) {
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	writeFile(t, repo, ".reqmd/schemas/base.yaml", baselineBase(""))
	writeFile(t, repo, "shared/local.yaml", `$schema: "https://json-schema.org/draft/2020-12/schema"
type: object
properties:
  variant:
    type: string
`)
	writeFile(t, repo, "sw/schema.yaml", baselineLeaf)
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Parser", "asil: A\n"))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")

	// v2 moves the vendored base and nothing else.
	writeFile(t, repo, ".reqmd/schemas/base.yaml", baselineBase("  owner:\n    type: string\n"))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	// Uncommitted working-tree edit: redefining a built-in makes the schema
	// uncompilable, so a snapshot reading it would abort the run.
	writeFile(t, repo, ".reqmd/schemas/base.yaml", `$schema: "https://json-schema.org/draft/2020-12/schema"
$id: `+baselineBaseID+`
type: object
properties:
  status:
    type: string
`)

	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2")
	if err != nil {
		t.Fatalf("baseline diff over a composed schema failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Schema Changes") {
		t.Fatalf("a change confined to the composed base produced no schema delta:\n%s", out)
	}
	if !strings.Contains(out, "properties.owner") {
		t.Fatalf("the schema delta does not name the inherited property:\n%s", out)
	}
}

// TestBaselineDiff_InRepoSchemaDirIsNotADocument: a --schema-dir that lives
// inside the repository is a shared definition, never a document directory, and
// that has to hold for the extracted snapshots too — the exclusion list is made
// of snapshot paths, not working-tree ones.
func TestBaselineDiff_InRepoSchemaDirIsNotADocument(t *testing.T) {
	repo := t.TempDir()
	t.Setenv("REQMD_SCHEMA_DIR", filepath.Join(repo, "schemas"))
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	writeFile(t, repo, "schemas/schema.yaml", baselineBase(""))
	writeFile(t, repo, "sw/schema.yaml", `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Test Requirements"
type: object
allOf:
  - $ref: `+baselineBaseID+`
`)
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Parser", "asil: A\n"))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Parser", "asil: B\n"))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2")
	if err != nil {
		t.Fatalf("baseline diff with an in-repo --schema-dir failed: %v\n%s", err, out)
	}
	if strings.Contains(out, "--- schemas/ ---") {
		t.Fatalf("the --schema-dir became a document in a snapshot:\n%s", out)
	}
	if !strings.Contains(out, "--- sw/ ---") {
		t.Fatalf("the requirement document is missing from the diff:\n%s", out)
	}
}
