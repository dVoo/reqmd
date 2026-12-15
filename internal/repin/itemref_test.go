package repin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const itemRefDownSchema = `type: object
properties:
  depends-on:
    type: string
    format: item-ref
  links:
    type: object
    properties:
      peer:
        type: string
        format: item-ref
`

const itemRefUpSchema = `type: object
x-reqmd:
  document-id: up
  type: system-requirements
`

func writeItemRefRepinTree(t *testing.T, downBlock, prose string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "upstream/schema.yaml", itemRefUpSchema)
	writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\ntitle: Up\nversion: 3\n```\nUpstream prose.\n")
	writeFile(t, root, "downstream/schema.yaml", itemRefDownSchema)
	writeFile(t, root, "downstream/dn.md", "## DN-001\n```reqmd\ntitle: Down\n"+downBlock+"```\n"+prose+"\n")
	return root
}

func TestBuildAndApply_ItemRefScalar(t *testing.T) {
	root := writeItemRefRepinTree(t, "depends-on: up/UP-001~1\n", "Surrounding prose mentions UP-001~1 and stays untouched.")
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 1 || res.Deltas[0].Kind != "outdated" || res.Deltas[0].Attr != "depends-on" {
		t.Fatalf("Build = %+v, want one outdated item-ref delta on depends-on", res)
	}
	rep, err := Apply(root, res.Deltas)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if rep.Applied != 1 {
		t.Errorf("Applied = %d, want 1", rep.Applied)
	}
	got, err := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	if !strings.Contains(s, "depends-on: up/UP-001~3") {
		t.Errorf("item-ref pin not updated:\n%s", s)
	}
	if !strings.Contains(s, "Surrounding prose mentions UP-001~1 and stays untouched.") {
		t.Errorf("surrounding prose was modified:\n%s", s)
	}
	res2, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build after apply: %v", err)
	}
	if len(res2.Deltas) != 0 {
		t.Errorf("Build after apply = %+v, want no deltas", res2)
	}
}

func TestBuildAndApply_ItemRefFlowList(t *testing.T) {
	root := writeItemRefRepinTree(t, "depends-on: [up/UP-001~1]\n", "Prose.")
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 1 || res.Deltas[0].Kind != "outdated" {
		t.Fatalf("Build = %+v, want one outdated delta", res)
	}
	if _, err := Apply(root, res.Deltas); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "depends-on: [up/UP-001~3]") {
		t.Errorf("flow-list item-ref pin not updated:\n%s", got)
	}
}

// TestBuild_NestedItemRefIsSafelySkipped pins the deferred nested-object
// rewrite: repin does not emit a delta for a nested YAML field and leaves the
// block byte-identical instead of corrupting it.
func TestBuild_NestedItemRefIsSafelySkipped(t *testing.T) {
	root := writeItemRefRepinTree(t, "links:\n  peer: up/UP-001~1\n", "Prose.")
	before, err := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 0 {
		t.Fatalf("Build = %+v, want nested item-ref delta skipped", res)
	}
	if _, err := Apply(root, res.Deltas); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	after, err := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Errorf("nested item-ref block changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// TestBuildAndApply_ItemRefLiteralDottedTopLevel covers a dotted schema path
// authored as a top-level YAML key (`links.peer:`). It is top-level YAML and
// must be repinned even though its schema segments are deeper than one.
func TestBuildAndApply_ItemRefLiteralDottedTopLevel(t *testing.T) {
	root := writeItemRefRepinTree(t, "links.peer: up/UP-001~1\n", "Prose stays.")
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 1 || res.Deltas[0].Kind != "outdated" || res.Deltas[0].Attr != "links.peer" {
		t.Fatalf("Build = %+v, want one outdated delta on links.peer", res)
	}
	rep, err := Apply(root, res.Deltas)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if rep.Applied != 1 {
		t.Errorf("Applied = %d, want 1", rep.Applied)
	}
	got, err := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	if !strings.Contains(s, "links.peer: up/UP-001~3") {
		t.Errorf("literal dotted item-ref pin not updated:\n%s", s)
	}
	if !strings.Contains(s, "Prose stays.") {
		t.Errorf("prose was modified:\n%s", s)
	}
}
