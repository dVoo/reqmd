package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

const itemRefSchemaYAML = `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  depends-on:
    type: string
    format: item-ref
  related:
    type: array
    items:
      type: string
      format: item-ref
  links:
    type: object
    properties:
      peer:
        type: string
        format: item-ref
  dotted.ref:
    type: string
    format: item-ref
`

const itemRefDocMD = "## SW-001: Client\n```reqmd\ndepends-on: power/POWER-001~2\nrelated: [SYS-002, power/POWER-001~1]\nlinks:\n  peer: peer/PEER-001\ndotted.ref: power/POWER-002\n```\nBody prose.\n"

func writeItemRefTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "sw")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "schema.yaml"), []byte(itemRefSchemaYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sw.md"), []byte(itemRefDocMD), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestDiscover_PopulatesDocumentItemRefFields(t *testing.T) {
	root := writeItemRefTree(t)
	docs, err := Discover(root, ParseOptions{})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(docs) != 1 {
		t.Fatalf("docs = %d, want 1", len(docs))
	}
	want := []model.ItemRefField{
		{Segments: []string{"depends-on"}, Path: "depends-on"},
		{Segments: []string{"dotted.ref"}, Path: "dotted.ref"},
		{Segments: []string{"links", "peer"}, Path: "links.peer"},
		{Segments: []string{"related"}, Path: "related", Array: true},
	}
	got := docs[0].ItemRefFields
	if len(got) != len(want) {
		t.Fatalf("Document.ItemRefFields = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i].Path != want[i].Path || got[i].Array != want[i].Array || len(got[i].Segments) != len(want[i].Segments) {
			t.Errorf("field[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestStreamFacts_PopulatesDocAndReqItemRefs(t *testing.T) {
	root := writeItemRefTree(t)
	facts, err := StreamFacts(root, FactsOptions{Fact: model.FactOptions{KeepSourceRefs: true}})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}
	if len(facts.Docs) != 1 {
		t.Fatalf("docs = %d, want 1", len(facts.Docs))
	}
	doc := facts.Docs[0]
	if len(doc.ItemRefFields) != 4 {
		t.Fatalf("DocFacts.ItemRefFields = %+v, want 4", doc.ItemRefFields)
	}
	if len(doc.Files) != 1 || len(doc.Files[0].Reqs) != 1 {
		t.Fatalf("files = %+v", doc.Files)
	}
	refs := doc.Files[0].Reqs[0].ItemRefs
	if len(refs) != 5 {
		t.Fatalf("ItemRefs = %+v, want 5", refs)
	}
	first := refs[0]
	if first.Field != "depends-on" || first.Ref != "power/POWER-001" || first.Pin != 2 || !first.Pinned || first.SourceRef != "power/POWER-001~2" {
		t.Errorf("first item ref = %+v", first)
	}
	foundNested := false
	for _, ref := range refs {
		if ref.Field == "links.peer" && ref.Ref == "peer/PEER-001" {
			foundNested = true
		}
	}
	if !foundNested {
		t.Errorf("nested item ref links.peer missing from %+v", refs)
	}
}
