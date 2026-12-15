package model

import (
	"reflect"
	"testing"
)

func TestFactFromNode_ProjectsItemRefs(t *testing.T) {
	node := &Node{
		Kind: KindRequirement,
		ID:   "SW-001",
		Attrs: map[string]any{
			"depends-on": "power/POWER-001~2",
			"related":    []any{"SYS-002", "power/POWER-001~1", 42},
			"links": map[string]any{
				"peer": "peer/PEER-001",
			},
			"dotted.ref": "power/POWER-002",
		},
	}
	fields := []ItemRefField{
		{Segments: []string{"depends-on"}, Path: "depends-on"},
		{Segments: []string{"related"}, Path: "related", Array: true},
		{Segments: []string{"links", "peer"}, Path: "links.peer"},
		{Segments: []string{"dotted.ref"}, Path: "dotted.ref"},
	}
	got := FactFromNode(node, nil, FactOptions{KeepSourceRefs: true, ItemRefFields: fields})
	want := []ItemRefFact{
		{Field: "depends-on", Path: "depends-on", Segments: []string{"depends-on"}, Raw: "power/POWER-001~2", SourceRef: "power/POWER-001~2", Ref: "power/POWER-001", Pin: 2, Pinned: true},
		{Field: "related", Path: "related", Segments: []string{"related"}, Raw: "SYS-002", SourceRef: "SYS-002", Ref: "SYS-002"},
		{Field: "related", Path: "related", Segments: []string{"related"}, Raw: "power/POWER-001~1", SourceRef: "power/POWER-001~1", Ref: "power/POWER-001", Pin: 1, Pinned: true},
		{Field: "links.peer", Path: "links.peer", Segments: []string{"links", "peer"}, Raw: "peer/PEER-001", SourceRef: "peer/PEER-001", Ref: "peer/PEER-001"},
		{Field: "dotted.ref", Path: "dotted.ref", Segments: []string{"dotted.ref"}, Raw: "power/POWER-002", SourceRef: "power/POWER-002", Ref: "power/POWER-002"},
	}
	if !reflect.DeepEqual(got.ItemRefs, want) {
		t.Errorf("ItemRefs = %+v, want %+v", got.ItemRefs, want)
	}

	withoutSource := FactFromNode(node, nil, FactOptions{ItemRefFields: fields})
	for _, ref := range withoutSource.ItemRefs {
		if ref.SourceRef != "" {
			t.Errorf("SourceRef = %q, want dropped without KeepSourceRefs", ref.SourceRef)
		}
	}
}

func TestFactFromNode_ItemRefLiteralDottedFallback(t *testing.T) {
	node := &Node{
		Kind: KindRequirement,
		ID:   "SW-002",
		Attrs: map[string]any{
			"links.peer": "power/POWER-001",
		},
	}
	fields := []ItemRefField{{Segments: []string{"links", "peer"}, Path: "links.peer"}}
	got := FactFromNode(node, nil, FactOptions{ItemRefFields: fields})
	if len(got.ItemRefs) != 1 || got.ItemRefRef() != "power/POWER-001" {
		t.Errorf("ItemRefs = %+v, want literal dotted key fallback", got.ItemRefs)
	}
}

func (f ReqFact) ItemRefRef() string {
	if len(f.ItemRefs) == 0 {
		return ""
	}
	return f.ItemRefs[0].Ref
}

func TestDocFactsFromDocument_UsesDocumentItemRefFields(t *testing.T) {
	doc := Document{
		Path:          "/doc",
		ItemRefFields: []ItemRefField{{Segments: []string{"depends-on"}, Path: "depends-on"}},
		Nodes: []*Node{{
			Kind:  KindRequirement,
			ID:    "SW-001",
			Attrs: map[string]any{"depends-on": "SYS-001~3"},
		}},
	}
	facts := DocFactsFromDocument(doc, FactOptions{KeepSourceRefs: true})
	if len(facts.ItemRefFields) != 1 || facts.ItemRefFields[0].Path != "depends-on" {
		t.Errorf("DocFacts.ItemRefFields = %+v", facts.ItemRefFields)
	}
	if len(facts.Files) != 1 || len(facts.Files[0].Reqs[0].ItemRefs) != 1 {
		t.Fatalf("DocFacts item refs = %+v", facts.Files)
	}
	if got := facts.Files[0].Reqs[0].ItemRefs[0]; got.Ref != "SYS-001" || got.Pin != 3 || !got.Pinned {
		t.Errorf("item ref = %+v", got)
	}
}
