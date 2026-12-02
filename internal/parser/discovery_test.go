package parser_test

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/schema"
)

const discoverySchema = `$id: https://example.com/schema.json
type: object
title: demo
x-reqmd:
  document-id: demo
properties:
  owner:
    type: string
`

const discoveryDoc = `# Demo

## REQ-A1: a requirement
` + "```reqmd\nstatus: approved\n```\n"

// plainSchema is a shared definition: a valid schema with no $id of its own.
const plainSchema = `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  asil:
    type: string
`

// writeDiscoveryFile writes one fixture file, creating its directory.
func writeDiscoveryFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

// requirementIDs renders the assembled tree's requirement IDs in order.
func requirementIDs(docs []model.Document) []string {
	var ids []string
	for _, doc := range docs {
		for _, req := range doc.Requirements() {
			ids = append(ids, req.ID)
		}
	}
	return ids
}

func mustDiscover(t *testing.T, root string) []string {
	t.Helper()
	docs, err := parser.Discover(root, parser.ParseOptions{})
	if err != nil {
		t.Fatalf("Discover(%s): %v", root, err)
	}
	return requirementIDs(docs)
}

// TestDiscover_FollowsSymlinkedDocDir pins that a document directory reached
// through a symlink is validated instead of silently skipped: a symlinked
// directory used to be invisible to filepath.Walk, so the tree reported one
// requirement and exited 0 with the linked requirements hidden.
func TestDiscover_FollowsSymlinkedDocDir(t *testing.T) {
	root := t.TempDir()
	writeDiscoveryFile(t, filepath.Join(root, "shared", "schema.yaml"), discoverySchema)
	writeDiscoveryFile(t, filepath.Join(root, "shared", "b.md"), discoveryDoc)
	writeDiscoveryFile(t, filepath.Join(root, "spec", "schema.yaml"), discoverySchema)
	writeDiscoveryFile(t, filepath.Join(root, "spec", "a.md"), discoveryDoc)
	if err := os.Symlink(filepath.Join(root, "shared"), filepath.Join(root, "spec", "hw")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	if got, want := mustDiscover(t, filepath.Join(root, "spec")), []string{"REQ-A1", "REQ-A1"}; len(got) != len(want) {
		t.Errorf("requirements = %v, want two documents (%v)", got, want)
	}
}

// TestDiscover_FollowsSymlinkedRoot pins the same rule for the root argument
// itself: pointing at a symlink to the tree must validate the tree, not report
// that no schema exists.
func TestDiscover_FollowsSymlinkedRoot(t *testing.T) {
	root := t.TempDir()
	writeDiscoveryFile(t, filepath.Join(root, "spec", "schema.yaml"), discoverySchema)
	writeDiscoveryFile(t, filepath.Join(root, "spec", "a.md"), discoveryDoc)
	link := filepath.Join(root, "speclink")
	if err := os.Symlink(filepath.Join(root, "spec"), link); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	if got := mustDiscover(t, link); len(got) != 1 {
		t.Errorf("requirements = %v, want the linked tree's one requirement", got)
	}
}

// TestDiscover_SymlinkCycleTerminates pins the canonical-path cycle guard: a
// link back up the tree must not make discovery run forever or count a document
// twice.
func TestDiscover_SymlinkCycleTerminates(t *testing.T) {
	root := t.TempDir()
	writeDiscoveryFile(t, filepath.Join(root, "spec", "schema.yaml"), discoverySchema)
	writeDiscoveryFile(t, filepath.Join(root, "spec", "a.md"), discoveryDoc)
	if err := os.Symlink(root, filepath.Join(root, "spec", "loop")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	if got := mustDiscover(t, root); len(got) != 1 {
		t.Errorf("requirements = %v, want 1 (a link loop must not duplicate a document)", got)
	}
}

// TestMDFiles_RejectsNonRegular pins that a *.md entry which is not a regular
// file is refused loudly: reading a FIFO blocks forever, so the run must
// terminate with a diagnostic instead of hanging.
func TestMDFiles_RejectsNonRegular(t *testing.T) {
	if err := syscall.Mkfifo(filepath.Join(t.TempDir(), "probe"), 0o600); err != nil {
		t.Skipf("mkfifo unsupported: %v", err)
	}
	root := t.TempDir()
	writeDiscoveryFile(t, filepath.Join(root, "spec", "schema.yaml"), discoverySchema)
	writeDiscoveryFile(t, filepath.Join(root, "spec", "a.md"), discoveryDoc)
	if err := syscall.Mkfifo(filepath.Join(root, "spec", "pipe.md"), 0o600); err != nil {
		t.Fatalf("mkfifo: %v", err)
	}

	_, err := parser.Discover(filepath.Join(root, "spec"), parser.ParseOptions{})
	if err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("err = %v, want a not-a-regular-file error", err)
	}
}

// TestDiscover_RejectsNonRegularSchema is the same guard for the schema file of
// a document directory.
func TestDiscover_RejectsNonRegularSchema(t *testing.T) {
	if err := syscall.Mkfifo(filepath.Join(t.TempDir(), "probe"), 0o600); err != nil {
		t.Skipf("mkfifo unsupported: %v", err)
	}
	root := t.TempDir()
	writeDiscoveryFile(t, filepath.Join(root, "spec", "a.md"), discoveryDoc)
	if err := syscall.Mkfifo(filepath.Join(root, "spec", "schema.yaml"), 0o600); err != nil {
		t.Fatalf("mkfifo: %v", err)
	}

	_, err := parser.Discover(filepath.Join(root, "spec"), parser.ParseOptions{})
	if err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("err = %v, want a not-a-regular-file error", err)
	}
}

// TestDiscover_RootSpellingIndependent pins that the root argument's spelling
// does not change the discovered documents: "." and the absolute path are the
// same tree.
func TestDiscover_RootSpellingIndependent(t *testing.T) {
	root := t.TempDir()
	writeDiscoveryFile(t, filepath.Join(root, "spec", "schema.yaml"), discoverySchema)
	writeDiscoveryFile(t, filepath.Join(root, "spec", "a.md"), discoveryDoc)
	writeDiscoveryFile(t, filepath.Join(root, "spec", "sub", "schema.yaml"), discoverySchema)
	writeDiscoveryFile(t, filepath.Join(root, "spec", "sub", "b.md"), discoveryDoc)

	t.Chdir(root)
	relative := mustDiscover(t, "spec")
	absolute := mustDiscover(t, filepath.Join(root, "spec"))
	dotted := mustDiscover(t, "./spec/")
	if len(relative) != 2 || len(absolute) != 2 || len(dotted) != 2 {
		t.Fatalf("requirements = %v / %v / %v, want two each", relative, absolute, dotted)
	}
}

// TestDocDirs_SkipsReqmdAndSchemaDirs: neither tool metadata (.reqmd) nor a
// configured schema directory is a document, even when it holds a schema.yaml.
// A vendored schema is a shared definition, and treating it as a document would
// validate its own requirements against itself.
func TestDocDirs_SkipsReqmdAndSchemaDirs(t *testing.T) {
	root := t.TempDir()
	writeDiscoveryFile(t, filepath.Join(root, "doc", "schema.yaml"), discoverySchema)
	writeDiscoveryFile(t, filepath.Join(root, "doc", "doc.md"), discoveryDoc)
	writeDiscoveryFile(t, filepath.Join(root, ".reqmd", "schemas", "schema.yaml"), plainSchema)
	writeDiscoveryFile(t, filepath.Join(root, ".reqmd", "schemas", "base.yaml"), plainSchema)
	vendored := filepath.Join(root, "vendored")
	writeDiscoveryFile(t, filepath.Join(vendored, "schema.yaml"), discoverySchema)
	writeDiscoveryFile(t, filepath.Join(vendored, "base.yaml"), plainSchema)

	dirs, err := parser.DocDirs(root, []string{vendored})
	if err != nil {
		t.Fatalf("DocDirs: %v", err)
	}
	want := filepath.Join(root, "doc")
	if len(dirs) != 1 || dirs[0] != want {
		t.Fatalf("DocDirs = %v, want [%s]", dirs, want)
	}

	// The same exclusion applies to a full Discover.
	docs, err := parser.Discover(root, parser.ParseOptions{Registry: mustRegistry(t, []string{vendored}, root)})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(docs) != 1 || docs[0].Path != want {
		t.Fatalf("Discover documents = %d, want only %s", len(docs), want)
	}
}

// mustRegistry indexes the given schema directories for a discovery test.
func mustRegistry(t *testing.T, dirs []string, root string) *schema.SchemaRegistry {
	t.Helper()
	reg, err := schema.NewSchemaRegistry(dirs, root)
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	return reg
}

// TestDiscover_RelativeRootSkipsRelativeSchemaDir pins the canonical skip set:
// the registry spells its directories absolute while a walk of a relative root
// keys on paths relative to it, so `reqmd check . --schema-dir ./schemas` used to
// descend into the schema directory and report its schema.yaml as a document.
func TestDiscover_RelativeRootSkipsRelativeSchemaDir(t *testing.T) {
	root := t.TempDir()
	writeDiscoveryFile(t, filepath.Join(root, "schemas", "schema.yaml"), plainSchema)
	writeDiscoveryFile(t, filepath.Join(root, "spec", "schema.yaml"), discoverySchema)
	writeDiscoveryFile(t, filepath.Join(root, "spec", "a.md"), discoveryDoc)

	t.Chdir(root)
	reg, err := schema.NewSchemaRegistry([]string{"./schemas"}, ".")
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	docs, err := parser.Discover(".", parser.ParseOptions{Registry: reg})
	if err != nil {
		t.Fatalf("Discover(.): %v", err)
	}
	if len(docs) != 1 {
		t.Fatalf("documents = %d, want 1 (the schema directory is not a document)", len(docs))
	}
	if got := requirementIDs(docs); len(got) != 1 {
		t.Errorf("requirements = %v, want the one in spec/", got)
	}
}

// TestDiscover_RelativeRootAbsoluteSymlinkVisitsOnce pins the other half of the
// same mismatch: with a relative root, the cycle guard's EvalSymlinks keys stayed
// relative for real directories but absolute for an in-tree absolute link, so one
// directory was walked twice and its requirements counted twice (a false
// duplicate-ID failure).
func TestDiscover_RelativeRootAbsoluteSymlinkVisitsOnce(t *testing.T) {
	root := t.TempDir()
	writeDiscoveryFile(t, filepath.Join(root, "spec", "schema.yaml"), discoverySchema)
	writeDiscoveryFile(t, filepath.Join(root, "spec", "a.md"), discoveryDoc)
	if err := os.Symlink(filepath.Join(root, "spec"), filepath.Join(root, "spec", "self")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	t.Chdir(root)
	docs, err := parser.Discover(".", parser.ParseOptions{})
	if err != nil {
		t.Fatalf("Discover(.): %v", err)
	}
	if got := requirementIDs(docs); len(got) != 1 {
		t.Errorf("requirements = %v, want 1 (the linked directory is visited once)", got)
	}
}
