package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRefuseEscapingLinks pins the snapshot boundary: a committed link that
// stays inside the extraction is allowed, one that leaves it is refused.
func TestRefuseEscapingLinks(t *testing.T) {
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "doc.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("doc.md", filepath.Join(root, "inside.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := refuseEscapingLinks(root); err != nil {
		t.Fatalf("an in-tree link was refused: %v", err)
	}

	if err := os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(root, "leak.md")); err != nil {
		t.Fatal(err)
	}
	err := refuseEscapingLinks(root)
	if err == nil {
		t.Fatal("a link leaving the tree was allowed")
	}
	if !strings.Contains(err.Error(), "leak.md") {
		t.Errorf("error does not name the link: %v", err)
	}
}
