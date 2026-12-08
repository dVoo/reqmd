package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/diff"
	"github.com/dVoo/reqmd/internal/reporter"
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

// TestBaselineDiff_FilterMatchingNothingWarns pins the honest report of a filter
// that matches no requirement in either snapshot: the run still succeeds, but it
// says so instead of reading as "the spec did not change", and the report names
// the filter it ran with.
func TestBaselineDiff_FilterMatchingNothingWarns(t *testing.T) {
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

	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2", "--filter", `id == "NOPE"`)
	if err != nil {
		t.Fatalf("baseline diff --filter failed: %v\n%s", err, out)
	}
	want := `warning: filter "id == \"NOPE\"" matched 0 requirements in v1 and v2`
	if got := strings.Count(out, want); got != 1 {
		t.Fatalf("want exactly 1 %q, got %d:\n%s", want, got, out)
	}
	if !strings.Contains(out, `Filter: id == "NOPE"`) {
		t.Errorf("report should name the active filter:\n%s", out)
	}

	// A filter that matches something prints no such warning.
	out, err = runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2", "--filter", `"Base" in variant`)
	if err != nil {
		t.Fatalf("baseline diff --filter failed: %v\n%s", err, out)
	}
	if strings.Contains(out, "matched 0 requirements") {
		t.Errorf("a matching filter must not warn:\n%s", out)
	}
}

// TestBaselineDiff_DuplicateIDWarns pins the duplicate-ID warning: the diff keeps
// the first declaration (the one the graph's identity uses) and reports the
// duplicate once instead of dropping it silently.
func TestBaselineDiff_DuplicateIDWarns(t *testing.T) {
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	dup := "# Software\n\n" +
		mdReq("SW-001", "Base parser", "status: approved\n") +
		mdReq("SW-001", "Base parser again", "status: draft\n")
	writeFile(t, repo, "sw/schema.yaml", variantSchema)
	writeFile(t, repo, "sw/sw.md", dup)
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")

	writeFile(t, repo, "sw/sw.md", strings.Replace(dup, "status: approved", "status: deprecated", 1))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2")
	if err != nil {
		t.Fatalf("baseline diff failed: %v\n%s", err, out)
	}
	if want := `warning: duplicate requirement ID "SW-001" in sw`; strings.Count(out, want) != 1 {
		t.Fatalf("want exactly 1 %q in:\n%s", want, out)
	}
	if !strings.Contains(out, "~ SW-001  (modified)") {
		t.Errorf("the first declaration's change should be reported:\n%s", out)
	}
	if strings.Contains(out, "(added)") || strings.Contains(out, "(removed)") {
		t.Errorf("a duplicate ID must not look added or removed:\n%s", out)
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
	// The compile warning must appear once. The zero-match warning the other
	// assertion pins is a separate, correct warning for this expression.
	if got := strings.Count(out, `unknown attribute "nosuch"`); got != 1 {
		t.Fatalf("want exactly 1 compile warning, got %d:\n%s", got, out)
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

	// v2 moves the vendored base and nothing else: a property appears and the
	// enum of an existing one gains a value.
	writeFile(t, repo, ".reqmd/schemas/base.yaml", strings.Replace(baselineBase("  owner:\n    type: string\n"), "enum: [A, B]", "enum: [A, B, C]", 1))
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
	// A widened enum is the other half of the projection contract: a delta that
	// only reported added keys would leave it uncovered. The enum is a set, so the
	// line names the whole set rather than the appended index.
	if want := `properties.asil.enum: [A, B] → [A, B, C]`; !strings.Contains(out, want) {
		t.Fatalf("the schema delta does not carry %q:\n%s", want, out)
	}
	// A property the base introduced is reported leaf by leaf.
	if want := `properties.owner.type: <nil> → [string]`; !strings.Contains(out, want) {
		t.Fatalf("the schema delta does not carry %q:\n%s", want, out)
	}
}

// deltaSchema renders a schema whose projection exercises every leaf shape the
// baseline diff prints: a type set that gains a branch, a required flag and an
// array's items enum.
func deltaSchema(ownerBranches, itemsEnum string, required string) string {
	return `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Test Requirements"
type: object
` + required + `properties:
  owner:
    anyOf:
` + ownerBranches + `  priority:
    type: string
  variant:
    type: array
    items:
      type: string
      enum: [` + itemsEnum + `]
`
}

// TestBaselineDiff_SchemaDeltaShapes drives the shapes the docs promise through
// the command: a type set that gains a member, a required flag that flips, and an
// array's items enum that widens. Each is one line naming the whole set, so a
// reviewer reads the change rather than an index that shifted.
func TestBaselineDiff_SchemaDeltaShapes(t *testing.T) {
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	writeFile(t, repo, "sw/schema.yaml", deltaSchema("      - type: string\n", "Base", ""))
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Parser", "owner: alice\n"))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")

	writeFile(t, repo, "sw/schema.yaml", deltaSchema("      - type: string\n      - type: integer\n", "Base, Premium", "required: [priority]\n"))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	want := `--- Schema Changes ---
sw/
  ~ properties.owner.type: [string] → [string, integer]
  ~ properties.priority.required: <nil> → true
  ~ properties.variant.items.enum: [Base] → [Base, Premium]
`
	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2")
	if err != nil {
		t.Fatalf("baseline diff failed: %v\n%s", err, out)
	}
	if !strings.Contains(stripANSI(out), want) {
		t.Fatalf("schema delta =\n%s\nwant it to contain\n%s", stripANSI(out), want)
	}

	// The reverse direction mirrors every line, including the required flag.
	reversed := `sw/
  ~ properties.owner.type: [string, integer] → [string]
  ~ properties.priority.required: true → <nil>
  ~ properties.variant.items.enum: [Base, Premium] → [Base]
`
	out, err = runCmd(t, newBaselineDiffCmd(), repo, "v2", "v1")
	if err != nil {
		t.Fatalf("reversed baseline diff failed: %v\n%s", err, out)
	}
	if !strings.Contains(stripANSI(out), reversed) {
		t.Fatalf("reversed schema delta =\n%s\nwant it to contain\n%s", stripANSI(out), reversed)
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

// brokenFilterSchema composes a $ref that does not resolve, so the document's
// schema fails to compile.
const brokenFilterSchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Broken"
type: object
properties:
  owner:
    type: string
allOf:
  - $ref: ./missing.yaml
`

// writeBrokenSchemaSpec creates a single-document tree whose schema cannot
// compile.
func writeBrokenSchemaSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", brokenFilterSchema)
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Parser", "owner: alice\n"))
	return root
}

// TestCheckCmd_BrokenSchemaFilterExitsTwo pins the tree rule on the streamed
// pipeline: a filter naming an attribute no schema declares is not an error while
// a schema is broken (that error already sets exit 2), and it must not warn
// either — relaxation came from the failure, not from --relaxed-filter.
func TestCheckCmd_BrokenSchemaFilterExitsTwo(t *testing.T) {
	root := writeBrokenSchemaSpec(t)
	var err error
	stderr := captureStderr(t, func() {
		_, err = runCmd(t, newCheckCmd(), "--filter", `nosuch == "x"`, root)
	})
	var exitErr *reporter.ExitCodeError
	if !errors.As(err, &exitErr) || exitErr.Code != 2 {
		t.Fatalf("check = %v, want exit 2 (the schema error)\\n%s", err, stderr)
	}
	if strings.Contains(stderr, "unknown attribute") {
		t.Fatalf("stderr = %q, want no unknown-attribute warning beside the schema error", stderr)
	}
}

// TestListCmd_BrokenSchemaFilterIsPermissive is the same rule on the content-tree
// pipeline: the filter compiles permissively and prints no spurious warning.
func TestListCmd_BrokenSchemaFilterIsPermissive(t *testing.T) {
	root := writeBrokenSchemaSpec(t)
	var err error
	stderr := captureStderr(t, func() {
		_, err = runCmd(t, newListCmd(), "--filter", `nosuch == "x"`, root)
	})
	var exitErr *reporter.ExitCodeError
	if !errors.As(err, &exitErr) || exitErr.Code != 2 {
		t.Fatalf("ls = %v, want exit 2 (the schema error)\\n%s", err, stderr)
	}
	if strings.Contains(stderr, "unknown attribute") {
		t.Fatalf("stderr = %q, want no unknown-attribute warning beside the schema error", stderr)
	}
}

// TestBaselineDiff_UnknownSchemaDirIsAnError: a --schema-dir that exists in the
// working tree and in neither snapshot is a typo. Every other command exits 1 for
// it, so baseline diff must too instead of silently reporting no schema changes.
func TestBaselineDiff_UnknownSchemaDirIsAnError(t *testing.T) {
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")
	writeFile(t, repo, "sw/schema.yaml", variantSchema)
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Parser", "status: approved\nvariant: [Base]\n"))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")
	git("tag", "v2")

	out, err := runCmd(t, NewRootCmd(""), "baseline", "diff", repo, "v1", "v2", "--schema-dir", filepath.Join(repo, "nosuchdir"))
	if err == nil {
		t.Fatalf("baseline diff with a nonexistent --schema-dir succeeded:\n%s", out)
	}
	var exitErr *reporter.ExitCodeError
	if errors.As(err, &exitErr) {
		t.Fatalf("err = %v, want a plain command error (exit 1), not a verdict exit code", err)
	}
	if !strings.Contains(err.Error(), "schema directory") || !strings.Contains(err.Error(), "nosuchdir") {
		t.Fatalf("error = %q, want the shared schema-directory message", err)
	}
}

// TestBaselineDiff_HistoricalSchemaDirIsSkipped: a --schema-dir that a snapshot
// predates (or lost) is history, not a typo, so the diff stays quiet about it.
func TestBaselineDiff_HistoricalSchemaDirIsSkipped(t *testing.T) {
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")
	writeFile(t, repo, "vendored/base.yaml", variantSchema)
	writeFile(t, repo, "sw/schema.yaml", variantSchema)
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Parser", "status: approved\nvariant: [Base]\n"))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")
	git("rm", "-r", "-q", "vendored")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	// The directory is gone from the working tree and from v2, but v1 has it.
	out, err := runCmd(t, NewRootCmd(""), "baseline", "diff", repo, "v1", "v2", "--schema-dir", filepath.Join(repo, "vendored"))
	if err != nil {
		t.Fatalf("baseline diff with a historical --schema-dir failed: %v\n%s", err, out)
	}
}

// nestedBase is the vendored base of the subdirectory tests: an $id-addressed
// schema directory inside the repository, below the repository root and beside
// the spec tree.
func nestedBase(enum string) string {
	return `$schema: "https://json-schema.org/draft/2020-12/schema"
$id: ` + baselineBaseID + `
title: "Shared base"
type: object
properties:
  asil:
    type: string
    enum: [` + enum + `]
`
}

// nestedLeaf composes it by canonical $id, which only a registry that indexed the
// schema directory resolves.
const nestedLeaf = `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Test Requirements"
type: object
allOf:
  - $ref: ` + baselineBaseID + `
`

// writeNestedRepo commits a spec tree in a repository subdirectory whose schema
// composes an in-repo vendored base, and tags v1 and v2 with an enum-only change
// between them. It returns the repository root; the spec root is "spec".
func writeNestedRepo(t *testing.T) (string, func(args ...string)) {
	t.Helper()
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	writeFile(t, repo, "vendored/base.yaml", nestedBase("A, B"))
	writeFile(t, repo, "spec/sw/schema.yaml", nestedLeaf)
	writeFile(t, repo, "spec/sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Parser", "asil: A\n"))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")

	writeFile(t, repo, "vendored/base.yaml", nestedBase("A, B, C"))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")
	return repo, git
}

// TestBaselineDiff_SpecSubdirectoryInRepoSchemaDir: <root> is the spec tree, a
// repository subdirectory, and --schema-dir ./vendored points at a sibling of it.
// The compared repository is the git work tree, so that directory is in the
// repository: it is read from each snapshot, and the spec root's own subtree is
// what is discovered. Reading it from the working tree instead would either miss
// the enum change or abort on the broken working-tree copy below.
func TestBaselineDiff_SpecSubdirectoryInRepoSchemaDir(t *testing.T) {
	repo, _ := writeNestedRepo(t)

	// Uncommitted working-tree divergence: a redefined built-in makes the base
	// uncompilable, so any snapshot that read it would fail the whole run.
	writeFile(t, repo, "vendored/base.yaml", `$schema: "https://json-schema.org/draft/2020-12/schema"
$id: `+baselineBaseID+`
type: object
properties:
  status:
    type: string
`)
	t.Chdir(repo)

	out, err := runCmd(t, NewRootCmd(""), "baseline", "diff", "spec", "v1", "v2", "--schema-dir", "./vendored")
	if err != nil {
		t.Fatalf("baseline diff with a spec-subdirectory root failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "--- sw/ ---") {
		t.Fatalf("the spec subtree is missing from the diff:\n%s", out)
	}
	if want := `properties.asil.enum: [A, B] → [A, B, C]`; !strings.Contains(out, want) {
		t.Fatalf("the schema delta does not carry %q (the vendored dir was not read from the snapshots):\n%s", want, out)
	}
}

// TestBaselineDiff_InRepoSchemaDirOnlyAtTag: the same layout, but the vendored
// directory is gone from the working tree. It is still part of both snapshots, so
// the diff reads it there; a registry that treated it as outside the repository
// would keep the working-tree path and fail on a directory that exists only at the
// tags.
func TestBaselineDiff_InRepoSchemaDirOnlyAtTag(t *testing.T) {
	repo, _ := writeNestedRepo(t)
	if err := os.RemoveAll(filepath.Join(repo, "vendored")); err != nil {
		t.Fatalf("removing the working-tree schema dir: %v", err)
	}
	t.Chdir(repo)

	out, err := runCmd(t, NewRootCmd(""), "baseline", "diff", "spec", "v1", "v2", "--schema-dir", "./vendored")
	if err != nil {
		t.Fatalf("baseline diff with a schema dir present only at the tags failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Schema Changes") {
		t.Fatalf("a change confined to the tag-only vendored base produced no schema delta:\n%s", out)
	}
	if want := `properties.asil.enum: [A, B] → [A, B, C]`; !strings.Contains(out, want) {
		t.Fatalf("the schema delta does not carry %q:\n%s", want, out)
	}
}

// TestBaselineDiff_SpecRootMissingAtTag: a ref that predates the spec tree has
// nothing to compare, and the failure names that repository path and the ref —
// never the temp directory the snapshot was extracted into — so the message
// stays a snapshot discovery error a caller can act on.
func TestBaselineDiff_SpecRootMissingAtTag(t *testing.T) {
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	writeFile(t, repo, "README.md", "# before the spec tree\n")
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")

	writeFile(t, repo, "spec/sw/schema.yaml", variantSchema)
	writeFile(t, repo, "spec/sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Parser", "status: approved\n"))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	out, err := runCmd(t, newBaselineDiffCmd(), filepath.Join(repo, "spec"), "v1", "v2")
	if err == nil {
		t.Fatalf("diffs of a ref without the spec root succeeded:\n%s", out)
	}
	msg := err.Error()
	if !strings.Contains(msg, `spec does not exist in the tree at "v1"`) {
		t.Fatalf("error = %q, want the spec root and the ref named", msg)
	}
	if strings.Contains(msg, "reqmd-baseline-") {
		t.Fatalf("error = %q, want no temp extraction path", msg)
	}
}

// TestBaselineDiff_ParseErrorNamesNoTempPath: a tag whose document schema does
// not compile is an ordinary parse error (exit 2) that the diff reports row by
// row. Both the file and the message must be spelled the way the caller knows
// the tree — the spec root, never the temp extraction directory a snapshot is
// read from — or a developer cannot act on the row and the same failure looks
// different on every run.
func TestBaselineDiff_ParseErrorNamesNoTempPath(t *testing.T) {
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	writeFile(t, repo, "spec/sw/schema.yaml", variantSchema)
	writeFile(t, repo, "spec/sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Parser", "status: approved\n"))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")

	// The newer ref composes a base that does not exist: the schema does not
	// compile, so its message names the file the $ref could not resolve.
	writeFile(t, repo, "spec/sw/schema.yaml", variantSchema+"allOf:\n  - $ref: ../shared/base.yaml\n")
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	out, err := runCmd(t, newBaselineDiffCmd(), filepath.Join(repo, "spec"), "v1", "v2")
	var exitErr *reporter.ExitCodeError
	if !errors.As(err, &exitErr) || exitErr.Code != 2 {
		t.Fatalf("error = %v, want the parse-error exit code 2\n%s", err, out)
	}
	if strings.Contains(out, "reqmd-baseline-") {
		t.Fatalf("the parse error names the temp extraction directory:\n%s", out)
	}
	if !strings.Contains(out, "sw/schema.yaml") {
		t.Fatalf("the parse error does not name the document schema:\n%s", out)
	}
}

// mdProseReq renders a requirement whose prose follows the attribute fence: a
// body paragraph and, when non-empty, a *Rationale: line.
func mdProseReq(id, title, attrs, body, rationale string) string {
	s := mdReq(id, title, attrs)
	if body != "" {
		s += body + "\n\n"
	}
	if rationale != "" {
		s += "*Rationale: " + rationale + "\n\n"
	}
	return s
}

// writeProseRepo commits one document whose single requirement carries the given
// body and rationale, then commits the second version of the same prose and tags
// both. attrs stays identical across the tags: every change below is prose.
func writeProseRepo(t *testing.T, body1, rationale1, body2, rationale2 string) (string, func(args ...string)) {
	t.Helper()
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	writeFile(t, repo, "sw/schema.yaml", variantSchema)
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+mdProseReq("SW-001", "Parser", "status: approved\n", body1, rationale1))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")

	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+mdProseReq("SW-001", "Parser", "status: approved\n", body2, rationale2))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")
	return repo, git
}

// TestBaselineDiff_BodyChange pins that a body rewrite is a reviewable change
// even with every attribute identical: the requirement is modified, only the body
// block is rendered, and its lines carry the unified-diff markers.
func TestBaselineDiff_BodyChange(t *testing.T) {
	repo, _ := writeProseRepo(t,
		"The parser shall accept a spec tree.\nIt shall be fast.",
		"Speed matters.",
		"The parser shall accept a spec tree.\nIt shall be fast enough.",
		"Speed matters.")

	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2")
	if err != nil {
		t.Fatalf("baseline diff failed: %v\n%s", err, out)
	}
	text := stripANSI(out)
	for _, want := range []string{
		"~ SW-001  (modified)",
		"      body:\n",
		"        -It shall be fast.\n",
		"        +It shall be fast enough.\n",
		"  The parser shall accept a spec tree.\n", // context line keeps its marker
		"Summary: 1 modified, 0 unchanged",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("report =\n%s\nwant it to contain %q", text, want)
		}
	}
	if strings.Contains(text, "rationale:") {
		t.Fatalf("an unchanged rationale must print no block:\n%s", text)
	}
}

// TestBaselineDiff_RationaleChange is the same contract for the *Rationale: line
// alone: the body diff stays silent and the rationale block is rendered.
func TestBaselineDiff_RationaleChange(t *testing.T) {
	repo, _ := writeProseRepo(t,
		"The parser shall accept a spec tree.",
		"Speed matters.",
		"The parser shall accept a spec tree.",
		"The standard requires it.")

	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2")
	if err != nil {
		t.Fatalf("baseline diff failed: %v\n%s", err, out)
	}
	text := stripANSI(out)
	for _, want := range []string{
		"~ SW-001  (modified)",
		"      rationale:\n",
		"        -Speed matters.\n",
		"        +The standard requires it.\n",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("report =\n%s\nwant it to contain %q", text, want)
		}
	}
	if strings.Contains(text, "      body:") {
		t.Fatalf("an unchanged body must print no block:\n%s", text)
	}
}

// TestBaselineDiff_ProseFormattingNoiseIsUnchanged: an editor rewrite that only
// flips line endings and adds trailing spaces changes no line of prose, so the
// requirement is unchanged and nothing is printed for it.
func TestBaselineDiff_ProseFormattingNoiseIsUnchanged(t *testing.T) {
	body1 := "The parser shall accept a spec tree.\n\nIt shall be fast."
	noisy := strings.ReplaceAll(body1, "\n", " \r\n") // CRLF + trailing space per line
	repo, _ := writeProseRepo(t, body1, "Speed matters.", noisy, "Speed matters.")

	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2")
	if err != nil {
		t.Fatalf("baseline diff failed: %v\n%s", err, out)
	}
	text := stripANSI(out)
	if strings.Contains(text, "(modified)") || strings.Contains(text, "body:") {
		t.Fatalf("line-ending and trailing-space noise reported as a change:\n%s", text)
	}
	if !strings.Contains(text, "Summary: 1 unchanged") {
		t.Fatalf("report =\n%s\nwant the requirement counted unchanged", text)
	}
}

// TestBaselineDiff_JSONProseDiff pins the machine-readable side: --json carries
// bodyDiff and rationaleDiff with their counts, and omits the field for prose that
// did not change (a body-only change carries no rationaleDiff key at all).
func TestBaselineDiff_JSONProseDiff(t *testing.T) {
	repo, _ := writeProseRepo(t,
		"The parser shall accept a spec tree.\nIt shall be fast.",
		"Speed matters.",
		"The parser shall accept a spec tree.\nIt shall be fast enough.",
		"The standard requires it.")

	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2", "--json")
	if err != nil {
		t.Fatalf("baseline diff --json failed: %v\n%s", err, out)
	}
	var result diff.Result
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("unmarshaling %q: %v", out, err)
	}
	if len(result.Documents) != 1 || len(result.Documents[0].Reqs) != 1 {
		t.Fatalf("result = %+v, want one document with one requirement", result)
	}
	req := result.Documents[0].Reqs[0]
	if req.Category != diff.Modified {
		t.Fatalf("category = %q, want %q", req.Category, diff.Modified)
	}
	if req.BodyDiff == nil {
		t.Fatalf("bodyDiff = nil, want the body change:\n%s", out)
	}
	if req.BodyDiff.Added != 1 || req.BodyDiff.Removed != 1 || req.BodyDiff.Omitted != 0 {
		t.Errorf("bodyDiff counts = +%d/-%d/%d omitted, want +1/-1/0",
			req.BodyDiff.Added, req.BodyDiff.Removed, req.BodyDiff.Omitted)
	}
	if !slices.Contains(req.BodyDiff.Lines, "-It shall be fast.") {
		t.Errorf("bodyDiff lines = %q, want the removed line", req.BodyDiff.Lines)
	}
	if req.RationaleDiff == nil {
		t.Fatalf("rationaleDiff = nil, want the rationale change:\n%s", out)
	}
	if want := "+The standard requires it."; !slices.Contains(req.RationaleDiff.Lines, want) {
		t.Errorf("rationaleDiff lines = %q, want %q", req.RationaleDiff.Lines, want)
	}
}
