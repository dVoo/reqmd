package parser_test

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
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
