package diff

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/schema"

	"gopkg.in/yaml.v3"
)

func TestDiff_Empty(t *testing.T) {
	result := Diff(nil, nil, nil, nil, "v1", "v2")

	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.Tag1 != "v1" || result.Tag2 != "v2" {
		t.Errorf("tags: want v1/v2, got %s/%s", result.Tag1, result.Tag2)
	}
	if len(result.Documents) != 0 {
		t.Errorf("expected no documents, got %d", len(result.Documents))
	}
	if result.Added != 0 || result.Removed != 0 || result.Modified != 0 || result.Unchanged != 0 {
		t.Errorf("expected zero totals, got added=%d removed=%d modified=%d unchanged=%d",
			result.Added, result.Removed, result.Modified, result.Unchanged)
	}
}

func TestDiff_Added(t *testing.T) {
	docs1 := []model.Document{{Path: "doc"}}
	docs2 := []model.Document{{
		Path: "doc",
		Nodes: []*model.Node{{
			ID:    "REQ-001",
			Title: "New Requirement",
			Attrs: map[string]any{"status": "draft"},
		}},
	}}

	result := Diff(docs1, docs2, nil, nil, "v1", "v2")

	if result.Added != 1 {
		t.Fatalf("expected 1 added, got %d", result.Added)
	}
	if len(result.Documents) != 1 {
		t.Fatalf("expected 1 document, got %d", len(result.Documents))
	}

	rd := result.Documents[0].Reqs[0]
	if rd.Category != Added {
		t.Errorf("expected category %s, got %s", Added, rd.Category)
	}
	if rd.ID != "REQ-001" {
		t.Errorf("expected ID REQ-001, got %s", rd.ID)
	}
}

func TestDiff_Removed(t *testing.T) {
	docs1 := []model.Document{{
		Path: "doc",
		Nodes: []*model.Node{{
			ID:    "REQ-001",
			Title: "Old Requirement",
			Attrs: map[string]any{"status": "approved"},
		}},
	}}
	docs2 := []model.Document{{Path: "doc"}}

	result := Diff(docs1, docs2, nil, nil, "v1", "v2")

	if result.Removed != 1 {
		t.Fatalf("expected 1 removed, got %d", result.Removed)
	}

	rd := result.Documents[0].Reqs[0]
	if rd.Category != Removed {
		t.Errorf("expected category %s, got %s", Removed, rd.Category)
	}
	if rd.Title != "Old Requirement" {
		t.Errorf("expected title 'Old Requirement', got %s", rd.Title)
	}
}

func TestDiff_Modified(t *testing.T) {
	docs1 := []model.Document{{
		Path: "doc",
		Nodes: []*model.Node{{
			ID:    "REQ-001",
			Title: "Requirement",
			Attrs: map[string]any{"status": "draft"},
		}},
	}}
	docs2 := []model.Document{{
		Path: "doc",
		Nodes: []*model.Node{{
			ID:    "REQ-001",
			Title: "Requirement",
			Attrs: map[string]any{"status": "approved"},
		}},
	}}

	result := Diff(docs1, docs2, nil, nil, "v1", "v2")

	if result.Modified != 1 {
		t.Fatalf("expected 1 modified, got %d", result.Modified)
	}
	if result.Unchanged != 0 {
		t.Fatalf("expected 0 unchanged, got %d", result.Unchanged)
	}

	rd := result.Documents[0].Reqs[0]
	if rd.Category != Modified {
		t.Errorf("expected category %s, got %s", Modified, rd.Category)
	}
	if len(rd.AttrChanges) != 1 {
		t.Fatalf("expected 1 attr change, got %d", len(rd.AttrChanges))
	}
	ac := rd.AttrChanges[0]
	if ac.Key != "status" {
		t.Errorf("expected key status, got %s", ac.Key)
	}
	if ac.OldVal != "draft" {
		t.Errorf("expected old value draft, got %v", ac.OldVal)
	}
	if ac.NewVal != "approved" {
		t.Errorf("expected new value approved, got %v", ac.NewVal)
	}
}

func TestDiff_TypeChangeIsModified(t *testing.T) {
	// r3labs/diff refuses to compare values whose types differ. A type change is
	// exactly what a reviewer must see, so it must never be reported unchanged.
	for _, tc := range []struct {
		name   string
		before any
		after  any
	}{
		{"scalar to list", "x", []any{"x", "y"}},
		{"scalar to map", "s", map[string]any{"k": "s"}},
		{"bool to string", true, "true"},
		{"list to string", []any{"a", "b"}, "a,b"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			docs1 := []model.Document{{Path: "doc", Nodes: []*model.Node{{ID: "REQ-001", Attrs: map[string]any{"val": tc.before}}}}}
			docs2 := []model.Document{{Path: "doc", Nodes: []*model.Node{{ID: "REQ-001", Attrs: map[string]any{"val": tc.after}}}}}

			result := Diff(docs1, docs2, nil, nil, "v1", "v2")

			if result.Modified != 1 || result.Unchanged != 0 {
				t.Fatalf("modified=%d unchanged=%d, want 1/0", result.Modified, result.Unchanged)
			}
			changes := result.Documents[0].Reqs[0].AttrChanges
			if len(changes) != 1 || changes[0].Key != "val" {
				t.Fatalf("attr changes = %v, want one change on val", changes)
			}
		})
	}
}

func TestDiff_Unchanged(t *testing.T) {
	docs := []model.Document{{
		Path: "doc",
		Nodes: []*model.Node{{
			ID:    "REQ-001",
			Title: "Requirement",
			Attrs: map[string]any{"status": "approved"},
		}},
	}}

	result := Diff(docs, docs, nil, nil, "v1", "v2")

	if result.Unchanged != 1 {
		t.Fatalf("expected 1 unchanged, got %d", result.Unchanged)
	}
	if result.Modified != 0 || result.Added != 0 || result.Removed != 0 {
		t.Errorf("expected only unchanged, got added=%d removed=%d modified=%d",
			result.Added, result.Removed, result.Modified)
	}

	rd := result.Documents[0].Reqs[0]
	if rd.Category != Unchanged {
		t.Errorf("expected category %s, got %s", Unchanged, rd.Category)
	}
}

func TestDiff_Mixed(t *testing.T) {
	docs1 := []model.Document{
		{
			Path: "a",
			Nodes: []*model.Node{
				{ID: "REQ-A1", Title: "A1", Attrs: map[string]any{"status": "approved"}},
				{ID: "REQ-A2", Title: "A2", Attrs: map[string]any{"status": "approved"}},
			},
		},
		{
			Path: "b",
			Nodes: []*model.Node{
				{ID: "REQ-B1", Title: "B1", Attrs: map[string]any{"status": "approved"}},
			},
		},
	}

	docs2 := []model.Document{
		{
			Path: "a",
			Nodes: []*model.Node{
				{ID: "REQ-A1", Title: "A1", Attrs: map[string]any{"status": "approved"}},
				{ID: "REQ-A2", Title: "A2", Attrs: map[string]any{"status": "draft"}},
			},
		},
		{
			Path: "c",
			Nodes: []*model.Node{
				{ID: "REQ-C1", Title: "C1", Attrs: map[string]any{"status": "draft"}},
			},
		},
	}

	result := Diff(docs1, docs2, nil, nil, "v1", "v2")

	if result.Added != 1 {
		t.Errorf("expected 1 added, got %d", result.Added)
	}
	if result.Removed != 1 {
		t.Errorf("expected 1 removed, got %d", result.Removed)
	}
	if result.Modified != 1 {
		t.Errorf("expected 1 modified, got %d", result.Modified)
	}
	if result.Unchanged != 1 {
		t.Errorf("expected 1 unchanged, got %d", result.Unchanged)
	}

	if len(result.Documents) != 3 {
		t.Fatalf("expected 3 documents, got %d", len(result.Documents))
	}
}

// TestDiff_SectionMove verifies that moving a requirement to another chapter is
// reported as a modification with a "parent" delta, even though no attribute
// changed: sections are context, and a move changes what the requirement is
// about.
func TestDiff_SectionMove(t *testing.T) {
	build := func(chapter string) []model.Document {
		return []model.Document{{
			Path: "doc",
			Nodes: []*model.Node{{
				Kind:  model.KindSection,
				Title: chapter,
				Level: 2,
				Children: []*model.Node{{
					Kind:  model.KindRequirement,
					ID:    "SYS-001",
					Title: "Parser",
					Level: 3,
					Attrs: map[string]any{"status": "approved"},
				}},
			}},
		}}
	}

	result := Diff(build("Hydraulics"), build("Electronics"), nil, nil, "v1", "v2")

	if result.Modified != 1 {
		t.Fatalf("modified = %d, want 1 (section move)", result.Modified)
	}
	req := result.Documents[0].Reqs[0]
	if req.SectionPath != "Electronics" {
		t.Errorf("SectionPath = %q, want Electronics", req.SectionPath)
	}
	if len(req.AttrChanges) != 1 {
		t.Fatalf("attr changes = %+v, want exactly one parent delta", req.AttrChanges)
	}
	got := req.AttrChanges[0]
	if got.Key != "parent" || got.OldVal != "Hydraulics" || got.NewVal != "Electronics" {
		t.Errorf("delta = %+v, want parent Hydraulics -> Electronics", got)
	}

	// A requirement that stayed put is unchanged.
	same := Diff(build("Hydraulics"), build("Hydraulics"), nil, nil, "v1", "v2")
	if same.Modified != 0 || same.Unchanged != 1 {
		t.Errorf("unchanged comparison = modified %d / unchanged %d, want 0/1", same.Modified, same.Unchanged)
	}
}

// TestDiff_TitleChange verifies that the heading text is diffed like an
// attribute: the heading is the requirement statement, so a retitle is a
// modification and must not be reported as unchanged.
func TestDiff_TitleChange(t *testing.T) {
	build := func(title string) []model.Document {
		return []model.Document{{
			Path: "doc",
			Nodes: []*model.Node{{
				Kind:  model.KindRequirement,
				ID:    "SYS-001",
				Title: title,
				Attrs: map[string]any{"status": "approved"},
			}},
		}}
	}

	assertRetitle := func(t *testing.T, result *Result, oldTitle, newTitle string) {
		t.Helper()
		if result.Modified != 1 || result.Unchanged != 0 {
			t.Fatalf("modified/unchanged = %d/%d, want 1/0", result.Modified, result.Unchanged)
		}
		req := result.Documents[0].Reqs[0]
		if req.Category != Modified {
			t.Errorf("category = %s, want %s", req.Category, Modified)
		}
		if req.Title != newTitle {
			t.Errorf("title = %q, want the new title %q", req.Title, newTitle)
		}
		if len(req.AttrChanges) != 1 {
			t.Fatalf("attr changes = %+v, want exactly one title delta", req.AttrChanges)
		}
		got := req.AttrChanges[0]
		if got.Key != "title" || got.OldVal != oldTitle || got.NewVal != newTitle {
			t.Errorf("delta = %+v, want title %q -> %q", got, oldTitle, newTitle)
		}
	}

	oldTitle, newTitle := "Boot the system", "Boot the infotainment unit"
	assertRetitle(t, Diff(build(oldTitle), build(newTitle), nil, nil, "v1", "v2"), oldTitle, newTitle)
	// The diff stays symmetric: the reverse comparison mirrors old and new.
	assertRetitle(t, Diff(build(newTitle), build(oldTitle), nil, nil, "v2", "v1"), newTitle, oldTitle)
}

// TestDiff_ArrayElementKey verifies that an array-element change is named after
// its attribute, not after the bare slice index r3labs reports in the path.
func TestDiff_ArrayElementKey(t *testing.T) {
	build := func(variant []any) []model.Document {
		return []model.Document{{
			Path: "doc",
			Nodes: []*model.Node{{
				Kind:  model.KindRequirement,
				ID:    "SYS-001",
				Title: "Parser",
				Attrs: map[string]any{"variant": variant},
			}},
		}}
	}

	assertKey := func(t *testing.T, result *Result, key string, oldVal, newVal any) {
		t.Helper()
		req := result.Documents[0].Reqs[0]
		if len(req.AttrChanges) != 1 {
			t.Fatalf("attr changes = %+v, want exactly one array delta", req.AttrChanges)
		}
		got := req.AttrChanges[0]
		if got.Key != key || got.OldVal != oldVal || got.NewVal != newVal {
			t.Errorf("delta = %+v, want %s %v -> %v", got, key, oldVal, newVal)
		}
	}

	result := Diff(build([]any{"A", "B"}), build([]any{"A", "C"}), nil, nil, "v1", "v2")
	assertKey(t, result, "variant[1]", "B", "C")

	// Symmetric: the reverse comparison reports the same key, mirrored values.
	reverse := Diff(build([]any{"A", "C"}), build([]any{"A", "B"}), nil, nil, "v2", "v1")
	assertKey(t, reverse, "variant[1]", "C", "B")
}

// TestDiff_ChangeKeyNamesContainers pins where a change key takes its name from:
// a slice element renders as an index, a map key keeps its own name even when it
// is spelled like a number, and a top-level attribute is the bare key.
func TestDiff_ChangeKeyNamesContainers(t *testing.T) {
	for _, tc := range []struct {
		name     string
		path     []string
		old, new map[string]any
		want     string
	}{
		{
			name: "slice element",
			path: []string{"variant", "1"},
			old:  map[string]any{"variant": []any{"A", "B"}},
			new:  map[string]any{"variant": []any{"A", "C"}},
			want: "variant[1]",
		},
		{
			name: "string slice element",
			path: []string{"variant", "1"},
			old:  map[string]any{"variant": []string{"A", "B"}},
			new:  map[string]any{"variant": []string{"A", "C"}},
			want: "variant[1]",
		},
		{
			name: "map with a numeric key",
			path: []string{"matrix", "1"},
			old:  map[string]any{"matrix": map[string]any{"1": 1}},
			new:  map[string]any{"matrix": map[string]any{"1": 2}},
			want: "matrix.1",
		},
		{
			name: "nested map with a numeric key",
			path: []string{"a", "b", "1"},
			old:  map[string]any{"a": map[string]any{"b": map[string]any{"1": 1}}},
			new:  map[string]any{"a": map[string]any{"b": map[string]any{"1": 2}}},
			want: "a.b.1",
		},
		{
			name: "top-level key",
			path: []string{"status"},
			old:  map[string]any{"status": "draft"},
			new:  map[string]any{"status": "approved"},
			want: "status",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := changeKey(tc.path, tc.old, tc.new); got != tc.want {
				t.Errorf("changeKey(%v) = %q, want %q", tc.path, got, tc.want)
			}
		})
	}
}

// TestDiff_NumericMapKeyIsNotAnIndex pins the end-to-end fix: a map whose key
// looks like an index is named by that key, not rendered as a slice element.
func TestDiff_NumericMapKeyIsNotAnIndex(t *testing.T) {
	build := func(v int) []model.Document {
		return []model.Document{{
			Path: "doc",
			Nodes: []*model.Node{{
				Kind:  model.KindRequirement,
				ID:    "SYS-001",
				Title: "Parser",
				Attrs: map[string]any{"matrix": map[string]any{"1": v}},
			}},
		}}
	}

	result := Diff(build(1), build(2), nil, nil, "v1", "v2")
	req := result.Documents[0].Reqs[0]
	if len(req.AttrChanges) != 1 {
		t.Fatalf("attr changes = %+v, want exactly one delta", req.AttrChanges)
	}
	if got := req.AttrChanges[0].Key; got != "matrix.1" {
		t.Errorf("key = %q, want %q", got, "matrix.1")
	}
}

// TestDiff_DuplicateIDKeepsFirstDeclaration pins the duplicate-ID fix: a second
// declaration of an ID is reported instead of silently replacing the first, so the
// first declaration's change is the one the diff shows.
func TestDiff_DuplicateIDKeepsFirstDeclaration(t *testing.T) {
	build := func(first, second string) []model.Document {
		return []model.Document{{
			Path: "doc",
			Nodes: []*model.Node{
				{Kind: model.KindRequirement, ID: "REQ-001", Title: "First", Attrs: map[string]any{"status": first}},
				{Kind: model.KindRequirement, ID: "REQ-001", Title: "Second", Attrs: map[string]any{"status": second}},
			},
		}}
	}

	result := Diff(build("draft", "draft"), build("approved", "draft"), nil, nil, "v1", "v2")

	if want := []DuplicateReq{{ID: "REQ-001", DocPath: "doc"}}; !slices.Equal(result.Duplicates, want) {
		t.Errorf("duplicates = %+v, want %+v", result.Duplicates, want)
	}
	req := result.Documents[0].Reqs[0]
	if req.Category != Modified {
		t.Fatalf("category = %s, want %s: the first declaration changed", req.Category, Modified)
	}
	if len(req.AttrChanges) != 1 || req.AttrChanges[0].Key != "status" ||
		req.AttrChanges[0].OldVal != "draft" || req.AttrChanges[0].NewVal != "approved" {
		t.Errorf("attr changes = %+v, want the first declaration's status delta", req.AttrChanges)
	}
	if result.Modified != 1 {
		t.Errorf("Modified = %d, want 1", result.Modified)
	}
}

// projection builds a one-document schema set from a property map, the shape the
// compiled projection has when it reaches the diff.
func projection(props map[string]any) map[string]map[string]any {
	return map[string]map[string]any{"doc": {"properties": props}}
}

// schemaLines renders a schema diff's changes as `path: old → new`, the exact
// lines the reporter prints.
func schemaLines(t *testing.T, schemas1, schemas2 map[string]map[string]any) []string {
	t.Helper()
	var lines []string
	for _, sd := range SchemasWithDiffer(schemas1, schemas2) {
		for _, ch := range sd.Changes {
			lines = append(lines, ch.Path+": "+showValue(ch.OldVal)+" → "+showValue(ch.NewVal))
		}
	}
	return lines
}

// showValue mirrors the reporter's leaf rendering so a shape can be pinned once,
// here, without importing the package that renders it.
func showValue(v any) string {
	switch val := v.(type) {
	case nil:
		return "<nil>"
	case string:
		return `"` + val + `"`
	case []string:
		return "[" + strings.Join(val, ", ") + "]"
	case []any:
		parts := make([]string, len(val))
		for i, item := range val {
			parts[i] = fmt.Sprintf("%v", item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case map[string]any:
		if len(val) == 0 {
			return "{}"
		}
	}
	return fmt.Sprintf("%v", v)
}

// TestSchemas_Shapes pins every shape the baseline diff prints for a schema
// change: a property added or removed is reported leaf by leaf, a `type` or
// `enum` list is a set (so a reorder is no change), and an unconstrained `{}`
// property is one line rather than none.
func TestSchemas_Shapes(t *testing.T) {
	risk := map[string]any{
		"type":     []string{"string"},
		"enum":     []any{"low", "high"},
		"required": true,
	}

	for _, tc := range []struct {
		name     string
		old, new map[string]any
		want     []string
	}{
		{
			name: "property added with several members",
			old:  map[string]any{},
			new:  map[string]any{"risk": risk},
			want: []string{
				"properties.risk.enum: <nil> → [low, high]",
				"properties.risk.required: <nil> → true",
				"properties.risk.type: <nil> → [string]",
			},
		},
		{
			name: "unconstrained property added",
			old:  map[string]any{},
			new:  map[string]any{"notes": map[string]any{}},
			want: []string{"properties.notes: <nil> → {}"},
		},
		{
			name: "property removed",
			old:  map[string]any{"risk": risk},
			new:  map[string]any{},
			want: []string{
				"properties.risk.enum: [low, high] → <nil>",
				"properties.risk.required: true → <nil>",
				"properties.risk.type: [string] → <nil>",
			},
		},
		{
			name: "unconstrained property removed",
			old:  map[string]any{"notes": map[string]any{}},
			new:  map[string]any{},
			want: []string{"properties.notes: {} → <nil>"},
		},
		{
			name: "type set gains a member",
			old:  map[string]any{"owner": map[string]any{"type": []string{"string"}}},
			new:  map[string]any{"owner": map[string]any{"type": []string{"string", "integer"}}},
			want: []string{"properties.owner.type: [string] → [string, integer]"},
		},
		{
			name: "enum set gains a member",
			old:  map[string]any{"asil": map[string]any{"enum": []any{"A", "B"}}},
			new:  map[string]any{"asil": map[string]any{"enum": []any{"A", "B", "C"}}},
			want: []string{"properties.asil.enum: [A, B] → [A, B, C]"},
		},
		{
			name: "enum reordered",
			old:  map[string]any{"asil": map[string]any{"enum": []any{"A", "B", "C"}}},
			new:  map[string]any{"asil": map[string]any{"enum": []any{"C", "A", "B"}}},
			want: nil,
		},
		{
			name: "enum numbers spelled differently",
			old:  map[string]any{"count": map[string]any{"enum": []any{1, 2}}},
			new:  map[string]any{"count": map[string]any{"enum": []any{2.0, 1.0}}},
			want: nil,
		},
		{
			name: "object-valued enum member reordered",
			old:  map[string]any{"mode": map[string]any{"enum": []any{map[string]any{"k": 1, "v": "a"}}}},
			new:  map[string]any{"mode": map[string]any{"enum": []any{map[string]any{"v": "a", "k": 1.0}}}},
			want: nil,
		},
		{
			name: "type reordered",
			old:  map[string]any{"owner": map[string]any{"type": []string{"string", "integer"}}},
			new:  map[string]any{"owner": map[string]any{"type": []string{"integer", "string"}}},
			want: nil,
		},
		{
			name: "required flipped on",
			old:  map[string]any{"priority": map[string]any{"type": []string{"string"}}},
			new:  map[string]any{"priority": map[string]any{"type": []string{"string"}, "required": true}},
			want: []string{"properties.priority.required: <nil> → true"},
		},
		{
			name: "required flipped off",
			old:  map[string]any{"priority": map[string]any{"type": []string{"string"}, "required": true}},
			new:  map[string]any{"priority": map[string]any{"type": []string{"string"}}},
			want: []string{"properties.priority.required: true → <nil>"},
		},
		{
			name: "items gain an enum",
			old:  map[string]any{"variant": map[string]any{"type": []string{"array"}, "items": map[string]any{"type": []string{"string"}}}},
			new:  map[string]any{"variant": map[string]any{"type": []string{"array"}, "items": map[string]any{"type": []string{"string"}, "enum": []any{"Base", "Premium"}}}},
			want: []string{"properties.variant.items.enum: <nil> → [Base, Premium]"},
		},
		{
			name: "items enum widened",
			old:  map[string]any{"variant": map[string]any{"items": map[string]any{"enum": []any{"Base"}}}},
			new:  map[string]any{"variant": map[string]any{"items": map[string]any{"enum": []any{"Base", "Premium"}}}},
			want: []string{"properties.variant.items.enum: [Base] → [Base, Premium]"},
		},
		{
			name: "enum before type on one property",
			old:  map[string]any{"asil": map[string]any{"type": []string{"string"}, "enum": []any{"A"}}},
			new:  map[string]any{"asil": map[string]any{"type": []string{"string", "integer"}, "enum": []any{"A", "B"}}},
			want: []string{
				"properties.asil.enum: [A] → [A, B]",
				"properties.asil.type: [string] → [string, integer]",
			},
		},
		{
			name: "no change",
			old:  map[string]any{"risk": risk},
			new:  map[string]any{"risk": risk},
			want: nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := schemaLines(t, projection(tc.old), projection(tc.new))
			if !slices.Equal(got, tc.want) {
				t.Errorf("changes = %q, want %q", got, tc.want)
			}
			// A schema comparison is a set comparison in both directions: the
			// reverse reports the same lines, mirrored.
			var mirrored []string
			for _, line := range schemaLines(t, projection(tc.new), projection(tc.old)) {
				mirrored = append(mirrored, line)
			}
			if len(mirrored) != len(tc.want) {
				t.Errorf("reverse changes = %q, want %d mirrored lines", mirrored, len(tc.want))
			}
		})
	}
}

// TestSchemas_TopLevelKeys pins the coarse half of the shape: a schema that
// appeared or vanished reports its top-level keys instead of a leaf walk.
func TestSchemas_TopLevelKeys(t *testing.T) {
	result := SchemasWithDiffer(
		map[string]map[string]any{"doc": nil},
		map[string]map[string]any{"doc": {"properties": map[string]any{"a": "string"}}},
	)
	if len(result) != 1 || !slices.Equal(result[0].Added, []string{"properties"}) {
		t.Fatalf("result = %+v, want one added top-level key", result)
	}
	if len(result[0].Changes) != 0 {
		t.Errorf("changes = %+v, want none beside the top-level keys", result[0].Changes)
	}
}

func TestSchemas_NoChange(t *testing.T) {
	schemas1 := map[string]map[string]any{
		"doc1": {"properties": map[string]any{"a": "string"}},
	}
	schemas2 := map[string]map[string]any{
		"doc1": {"properties": map[string]any{"a": "string"}},
	}
	result := SchemasWithDiffer(schemas1, schemas2)
	if len(result) != 0 {
		t.Fatalf("expected 0 schema diffs, got %d", len(result))
	}
}

func TestSubmodules_Empty(t *testing.T) {
	result := Submodules(map[string]string{}, map[string]string{})
	if len(result) != 0 {
		t.Errorf("expected empty result, got %d entries", len(result))
	}
}

func TestSubmodules_NilMaps(t *testing.T) {
	result := Submodules(nil, nil)
	if len(result) != 0 {
		t.Errorf("expected empty result from nil maps, got %d entries", len(result))
	}
}

func TestSubmodules_NoChange(t *testing.T) {
	subs := map[string]string{
		"vendor/a": "aaa1111111111111111111111111111111111111",
		"vendor/b": "bbb2222222222222222222222222222222222222",
	}
	result := Submodules(subs, subs)
	if len(result) != 0 {
		t.Errorf("expected empty result (no changes), got %d entries", len(result))
	}
}

func TestSubmodules_Added(t *testing.T) {
	subs1 := map[string]string{
		"vendor/a": "aaa1111111111111111111111111111111111111",
	}
	subs2 := map[string]string{
		"vendor/a": "aaa1111111111111111111111111111111111111",
		"vendor/b": "bbb2222222222222222222222222222222222222",
	}
	result := Submodules(subs1, subs2)
	if len(result) != 1 {
		t.Fatalf("expected 1 change, got %d", len(result))
	}
	if result[0].Path != "vendor/b" {
		t.Errorf("expected vendor/b, got %s", result[0].Path)
	}
	if result[0].Status != "added" {
		t.Errorf("expected status=added, got %s", result[0].Status)
	}
	if result[0].OldSHA != "" {
		t.Errorf("expected empty OldSHA, got %s", result[0].OldSHA)
	}
	if result[0].NewSHA != "bbb2222222222222222222222222222222222222" {
		t.Errorf("unexpected NewSHA: %s", result[0].NewSHA)
	}
}

func TestSubmodules_Removed(t *testing.T) {
	subs1 := map[string]string{
		"vendor/a": "aaa1111111111111111111111111111111111111",
		"vendor/b": "bbb2222222222222222222222222222222222222",
	}
	subs2 := map[string]string{
		"vendor/a": "aaa1111111111111111111111111111111111111",
	}
	result := Submodules(subs1, subs2)
	if len(result) != 1 {
		t.Fatalf("expected 1 change, got %d", len(result))
	}
	if result[0].Path != "vendor/b" {
		t.Errorf("expected vendor/b, got %s", result[0].Path)
	}
	if result[0].Status != "removed" {
		t.Errorf("expected status=removed, got %s", result[0].Status)
	}
	if result[0].OldSHA != "bbb2222222222222222222222222222222222222" {
		t.Errorf("unexpected OldSHA: %s", result[0].OldSHA)
	}
	if result[0].NewSHA != "" {
		t.Errorf("expected empty NewSHA, got %s", result[0].NewSHA)
	}
}

func TestSubmodules_Updated(t *testing.T) {
	subs1 := map[string]string{
		"vendor/a": "aaa1111111111111111111111111111111111111",
	}
	subs2 := map[string]string{
		"vendor/a": "ccc3333333333333333333333333333333333333",
	}
	result := Submodules(subs1, subs2)
	if len(result) != 1 {
		t.Fatalf("expected 1 change, got %d", len(result))
	}
	if result[0].Path != "vendor/a" {
		t.Errorf("expected vendor/a, got %s", result[0].Path)
	}
	if result[0].Status != "updated" {
		t.Errorf("expected status=updated, got %s", result[0].Status)
	}
	if result[0].OldSHA != "aaa1111111111111111111111111111111111111" {
		t.Errorf("unexpected OldSHA: %s", result[0].OldSHA)
	}
	if result[0].NewSHA != "ccc3333333333333333333333333333333333333" {
		t.Errorf("unexpected NewSHA: %s", result[0].NewSHA)
	}
}

func TestSubmodules_Mixed(t *testing.T) {
	subs1 := map[string]string{
		"vendor/a": "aaa1111111111111111111111111111111111111",
		"vendor/b": "bbb2222222222222222222222222222222222222",
		"vendor/c": "ccc3333333333333333333333333333333333333",
	}
	subs2 := map[string]string{
		"vendor/a": "aaa1111111111111111111111111111111111111", // unchanged
		"vendor/b": "ddd4444444444444444444444444444444444444", // updated
		// vendor/c removed
		"vendor/d": "eee5555555555555555555555555555555555555", // added
	}
	result := Submodules(subs1, subs2)
	if len(result) != 3 {
		t.Fatalf("expected 3 changes, got %d", len(result))
	}
	// Verify sort order: b, c, d (alphabetical)
	if result[0].Path != "vendor/b" || result[0].Status != "updated" {
		t.Errorf("result[0]: expected vendor/b updated, got %s %s", result[0].Path, result[0].Status)
	}
	if result[1].Path != "vendor/c" || result[1].Status != "removed" {
		t.Errorf("result[1]: expected vendor/c removed, got %s %s", result[1].Path, result[1].Status)
	}
	if result[2].Path != "vendor/d" || result[2].Status != "added" {
		t.Errorf("result[2]: expected vendor/d added, got %s %s", result[2].Path, result[2].Status)
	}
}

func TestSubmodules_SortedOutput(t *testing.T) {
	subs1 := map[string]string{
		"z/vendor": "aaa1111111111111111111111111111111111111",
		"a/vendor": "bbb2222222222222222222222222222222222222",
		"m/vendor": "ccc3333333333333333333333333333333333333",
	}
	subs2 := map[string]string{
		"z/vendor": "ddd4444444444444444444444444444444444444",
		"a/vendor": "eee5555555555555555555555555555555555555",
		"m/vendor": "fff6666666666666666666666666666666666666",
	}
	result := Submodules(subs1, subs2)
	if len(result) != 3 {
		t.Fatalf("expected 3 changes, got %d", len(result))
	}
	if result[0].Path != "a/vendor" {
		t.Errorf("expected first result a/vendor, got %s", result[0].Path)
	}
	if result[1].Path != "m/vendor" {
		t.Errorf("expected second result m/vendor, got %s", result[1].Path)
	}
	if result[2].Path != "z/vendor" {
		t.Errorf("expected third result z/vendor, got %s", result[2].Path)
	}
}

// compiledProjection writes a leaf schema composing base.yaml and returns the
// compiled property projection — the shape baseline diff actually compares.
func compiledProjection(t *testing.T, base, leaf string) map[string]any {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{"base.yaml": base, "schema.yaml": leaf} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, "schema.yaml"))
	if err != nil {
		t.Fatalf("reading schema.yaml: %v", err)
	}
	var doc any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decoding schema.yaml: %v", err)
	}
	reg, err := schema.NewSchemaRegistry(nil, dir)
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	c, err := schema.Compile(doc, dir, reg)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	return schema.Projection(c)
}

// TestSchemas_CompiledProjection is the unit-level pin for the shape baseline
// diff compares: two compiled projections, so a delta a composed base owns is
// visible. The CLI test pins the wiring; this one pins the comparison itself.
func TestSchemas_CompiledProjection(t *testing.T) {
	// The new base also moves the required flag off asil and onto a property it
	// introduces, so the projection shows both a removed and an added constraint.
	base := func(owner bool) string {
		required := "[asil]"
		extra := ""
		if owner {
			required = "[owner]"
			extra = "  owner:\n    type: string\n"
		}
		return `$schema: https://json-schema.org/draft/2020-12/schema
type: object
required: ` + required + `
properties:
  asil:
    type: string
    enum: [A, B]
` + extra
	}
	leaf := func(itemEnum string) string {
		items := "    items:\n      type: string\n"
		if itemEnum != "" {
			items = "    items:\n      type: string\n      enum: [" + itemEnum + "]\n"
		}
		return `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: ./base.yaml
properties:
  variant:
    type: array
` + items
	}

	before := compiledProjection(t, base(false), leaf(""))
	after := compiledProjection(t, base(true), leaf("Base, Premium"))

	schemas1 := map[string]map[string]any{"doc": before}
	schemas2 := map[string]map[string]any{"doc": after}

	paths := make(map[string]bool)
	for _, sd := range SchemasWithDiffer(schemas1, schemas2) {
		for _, ch := range sd.Changes {
			paths[ch.Path] = true
		}
	}
	// owner exists only in the new base: the projection carries it, so the diff
	// sees a property the leaf's own schema.yaml never mentions.
	if !slices.ContainsFunc(slices.Collect(maps.Keys(paths)), func(p string) bool { return strings.Contains(p, "owner") }) {
		t.Errorf("changes = %v, want a delta naming the composed property owner", paths)
	}
	if !slices.ContainsFunc(slices.Collect(maps.Keys(paths)), func(p string) bool { return strings.Contains(p, "variant.items") }) {
		t.Errorf("changes = %v, want a delta naming the array items change", paths)
	}
	if !slices.ContainsFunc(slices.Collect(maps.Keys(paths)), func(p string) bool { return strings.Contains(p, "asil.required") }) {
		t.Errorf("changes = %v, want a delta naming asil's new required flag", paths)
	}

	// An identical projection reports nothing, which is what makes a schema
	// delta mean "the projection changed", not "the file changed".
	if got := SchemasWithDiffer(schemas1, map[string]map[string]any{"doc": before}); len(got) != 0 {
		t.Errorf("identical projections produced %+v", got)
	}
}

// proseDocs builds a single-document pair whose one requirement differs only in
// the body and rationale, so the prose diff is the only source of a change.
func proseDocs(body1, body2, rationale1, rationale2 string) ([]model.Document, []model.Document) {
	req := func(body, rationale string) *model.Node {
		return &model.Node{
			ID:        "REQ-001",
			Title:     "Requirement",
			Attrs:     map[string]any{"status": "approved"},
			Body:      body,
			Rationale: rationale,
		}
	}
	return []model.Document{{Path: "doc", Nodes: []*model.Node{req(body1, rationale1)}}},
		[]model.Document{{Path: "doc", Nodes: []*model.Node{req(body2, rationale2)}}}
}

func TestDiff_BodyOnlyModification(t *testing.T) {
	docs1, docs2 := proseDocs("old body", "new body", "same rationale", "same rationale")

	result := Diff(docs1, docs2, nil, nil, "v1", "v2")

	if result.Modified != 1 || result.Unchanged != 0 {
		t.Fatalf("modified=%d unchanged=%d, want 1/0", result.Modified, result.Unchanged)
	}
	rd := result.Documents[0].Reqs[0]
	if rd.Category != Modified {
		t.Fatalf("category = %s, want %s", rd.Category, Modified)
	}
	if len(rd.AttrChanges) != 0 {
		t.Errorf("attrChanges = %v, want none for a prose-only edit", rd.AttrChanges)
	}
	if rd.BodyDiff == nil {
		t.Fatal("bodyDiff is nil, want a diff")
	}
	if rd.RationaleDiff != nil {
		t.Errorf("rationaleDiff = %+v, want nil", rd.RationaleDiff)
	}
	if want := []string{"-old body", "+new body"}; !slices.Equal(rd.BodyDiff.Lines, want) {
		t.Errorf("body lines = %q, want %q", rd.BodyDiff.Lines, want)
	}
	if rd.BodyDiff.Added != 1 || rd.BodyDiff.Removed != 1 || rd.BodyDiff.Omitted != 0 {
		t.Errorf("body counts = +%d/-%d omitted=%d, want +1/-1 omitted=0",
			rd.BodyDiff.Added, rd.BodyDiff.Removed, rd.BodyDiff.Omitted)
	}
}

func TestDiff_RationaleOnlyModification(t *testing.T) {
	docs1, docs2 := proseDocs("same body", "same body", "old why", "new why")

	result := Diff(docs1, docs2, nil, nil, "v1", "v2")

	if result.Modified != 1 || result.Unchanged != 0 {
		t.Fatalf("modified=%d unchanged=%d, want 1/0", result.Modified, result.Unchanged)
	}
	rd := result.Documents[0].Reqs[0]
	if rd.Category != Modified {
		t.Fatalf("category = %s, want %s", rd.Category, Modified)
	}
	if rd.BodyDiff != nil {
		t.Errorf("bodyDiff = %+v, want nil", rd.BodyDiff)
	}
	if rd.RationaleDiff == nil {
		t.Fatal("rationaleDiff is nil, want a diff")
	}
	if want := []string{"-old why", "+new why"}; !slices.Equal(rd.RationaleDiff.Lines, want) {
		t.Errorf("rationale lines = %q, want %q", rd.RationaleDiff.Lines, want)
	}
}

func TestDiff_FormattingOnlyProseChangeIsUnchanged(t *testing.T) {
	// CRLF, a lone CR, trailing spaces/tabs and leading/trailing blank lines are
	// editor noise, not edits: none of them may mark a requirement modified.
	docs1, docs2 := proseDocs("line one\r\nline two\r\n", "line one \t\r\nline two\t \r\n\r\n", "", "\r\n")

	result := Diff(docs1, docs2, nil, nil, "v1", "v2")

	if result.Modified != 0 || result.Unchanged != 1 {
		t.Fatalf("modified=%d unchanged=%d, want 0/1", result.Modified, result.Unchanged)
	}
	rd := result.Documents[0].Reqs[0]
	if rd.Category != Unchanged {
		t.Fatalf("category = %s, want %s", rd.Category, Unchanged)
	}
	if rd.BodyDiff != nil || rd.RationaleDiff != nil {
		t.Errorf("formatting-only change produced bodyDiff=%+v rationaleDiff=%+v", rd.BodyDiff, rd.RationaleDiff)
	}
}

func TestDiff_ProsePreservesBlankLinesAndIndentation(t *testing.T) {
	docs1, docs2 := proseDocs("a\nb", "a\n\n    b", "", "")

	result := Diff(docs1, docs2, nil, nil, "v1", "v2")

	rd := result.Documents[0].Reqs[0]
	if rd.BodyDiff == nil {
		t.Fatal("bodyDiff is nil, want a diff")
	}
	// The inserted blank line and the four-space indent are content: they must
	// survive normalization and appear verbatim in the diff.
	want := []string{" a", "-b", "+", "+    b"}
	if !slices.Equal(rd.BodyDiff.Lines, want) {
		t.Errorf("body lines = %q, want %q", rd.BodyDiff.Lines, want)
	}
	if rd.BodyDiff.Added != 2 || rd.BodyDiff.Removed != 1 {
		t.Errorf("body counts = +%d/-%d, want +2/-1", rd.BodyDiff.Added, rd.BodyDiff.Removed)
	}
}

func TestDiff_ProseContextKeepsIndentation(t *testing.T) {
	docs1, docs2 := proseDocs("  indented\nold", "  indented\nnew", "", "")

	result := Diff(docs1, docs2, nil, nil, "v1", "v2")

	rd := result.Documents[0].Reqs[0]
	if rd.BodyDiff == nil {
		t.Fatal("bodyDiff is nil, want a diff")
	}
	want := []string{"   indented", "-old", "+new"}
	if !slices.Equal(rd.BodyDiff.Lines, want) {
		t.Errorf("body lines = %q, want %q", rd.BodyDiff.Lines, want)
	}
}

func TestDiff_ProseEmptyToNonEmptyAndBack(t *testing.T) {
	t.Run("empty to nonempty", func(t *testing.T) {
		docs1, docs2 := proseDocs("", "a\nb", "", "")
		result := Diff(docs1, docs2, nil, nil, "v1", "v2")
		rd := result.Documents[0].Reqs[0]
		if rd.Category != Modified || rd.BodyDiff == nil {
			t.Fatalf("category=%s bodyDiff=%+v, want modified with a diff", rd.Category, rd.BodyDiff)
		}
		if want := []string{"+a", "+b"}; !slices.Equal(rd.BodyDiff.Lines, want) {
			t.Errorf("lines = %q, want %q", rd.BodyDiff.Lines, want)
		}
		if rd.BodyDiff.Added != 2 || rd.BodyDiff.Removed != 0 {
			t.Errorf("counts = +%d/-%d, want +2/-0", rd.BodyDiff.Added, rd.BodyDiff.Removed)
		}
	})

	t.Run("nonempty to empty", func(t *testing.T) {
		docs1, docs2 := proseDocs("a\nb", "", "", "")
		result := Diff(docs1, docs2, nil, nil, "v1", "v2")
		rd := result.Documents[0].Reqs[0]
		if rd.Category != Modified || rd.BodyDiff == nil {
			t.Fatalf("category=%s bodyDiff=%+v, want modified with a diff", rd.Category, rd.BodyDiff)
		}
		if want := []string{"-a", "-b"}; !slices.Equal(rd.BodyDiff.Lines, want) {
			t.Errorf("lines = %q, want %q", rd.BodyDiff.Lines, want)
		}
		if rd.BodyDiff.Added != 0 || rd.BodyDiff.Removed != 2 {
			t.Errorf("counts = +%d/-%d, want +0/-2", rd.BodyDiff.Added, rd.BodyDiff.Removed)
		}
	})
}

func TestDiffText_MultiHunkHeaders(t *testing.T) {
	oldLines := make([]string, 20)
	newLines := make([]string, 20)
	for i := range oldLines {
		oldLines[i] = fmt.Sprintf("l%02d", i+1)
		newLines[i] = oldLines[i]
	}
	newLines[1] = "X"  // line 2
	newLines[18] = "Y" // line 19

	got := diffText(strings.Join(oldLines, "\n"), strings.Join(newLines, "\n"))
	if got == nil {
		t.Fatal("diffText returned nil, want a diff")
	}

	var headers []string
	for _, line := range got.Lines {
		if strings.HasPrefix(line, "@@") {
			headers = append(headers, line)
		}
	}
	// The first hunk starts at line 1, so its header is omitted; the second
	// hunk shows one because lines were elided before it.
	if want := []string{"@@ -17,4 +17,4 @@"}; !slices.Equal(headers, want) {
		t.Errorf("headers = %q, want %q", headers, want)
	}
	if len(got.Lines) != 11 {
		t.Errorf("line count = %d, want 11 (%q)", len(got.Lines), got.Lines)
	}
}

func TestDiffText_SingleHunkAtStartOmitsHeader(t *testing.T) {
	got := diffText("one\ntwo\nthree\nfour\nfive\nsix", "one\nX\nthree\nfour\nfive\nsix")
	if got == nil {
		t.Fatal("diffText returned nil, want a diff")
	}
	if want := []string{" one", "-two", "+X", " three", " four"}; !slices.Equal(got.Lines, want) {
		t.Errorf("lines = %q, want %q", got.Lines, want)
	}
}

func TestDiffText_CapsRenderedLines(t *testing.T) {
	oldLines := make([]string, 100)
	newLines := make([]string, 100)
	for i := range oldLines {
		oldLines[i] = fmt.Sprintf("old %03d", i)
		newLines[i] = fmt.Sprintf("new %03d", i)
	}

	got := diffText(strings.Join(oldLines, "\n"), strings.Join(newLines, "\n"))
	if got == nil {
		t.Fatal("diffText returned nil, want a diff")
	}
	if len(got.Lines) != textDiffMaxLines {
		t.Errorf("kept %d lines, want %d", len(got.Lines), textDiffMaxLines)
	}
	// The render is truncated; the counts describe the whole diff.
	if got.Added != 100 || got.Removed != 100 {
		t.Errorf("counts = +%d/-%d, want +100/-100", got.Added, got.Removed)
	}
	if want := 200 - textDiffMaxLines; got.Omitted != want {
		t.Errorf("omitted = %d, want %d", got.Omitted, want)
	}
	if got.Lines[0] != "-old 000" || got.Lines[textDiffMaxLines-1] != "+new 099" {
		t.Errorf("truncated lines = %q … %q, want the head and the tail of the diff",
			got.Lines[0], got.Lines[textDiffMaxLines-1])
	}
	// Half the kept lines come from the front and half from the back, so a
	// wholesale rewrite still shows both the removed and the added text.
	if got.Lines[textDiffMaxLines/2-1] != "-old 019" || got.Lines[textDiffMaxLines/2] != "+new 080" {
		t.Errorf("truncation boundary = %q → %q, want the delete head then the insert tail",
			got.Lines[textDiffMaxLines/2-1], got.Lines[textDiffMaxLines/2])
	}
}

func TestDiffText_LCSGuardFallsBackToWholeReplacement(t *testing.T) {
	// 700 x 700 exceeds the LCS cell budget. Half the lines are shared, so an
	// aligned diff would report ~350 changes; the fallback reports all 700 of
	// each, which is the only way the test can tell the guard was taken.
	const n = 700
	oldLines := make([]string, n)
	newLines := make([]string, n)
	for i := range oldLines {
		if i >= 2 && i%2 == 0 {
			oldLines[i] = fmt.Sprintf("shared %d", i)
			newLines[i] = oldLines[i]
			continue
		}
		oldLines[i] = fmt.Sprintf("old %d", i)
		newLines[i] = fmt.Sprintf("new %d", i)
	}

	got := diffText(strings.Join(oldLines, "\n"), strings.Join(newLines, "\n"))
	if got == nil {
		t.Fatal("diffText returned nil, want a diff")
	}
	if got.Added != n || got.Removed != n {
		t.Fatalf("counts = +%d/-%d, want +%d/-%d (fallback)", got.Added, got.Removed, n, n)
	}
	if len(got.Lines) != textDiffMaxLines {
		t.Errorf("kept %d lines, want %d", len(got.Lines), textDiffMaxLines)
	}
	if want := 2*n - textDiffMaxLines; got.Omitted != want {
		t.Errorf("omitted = %d, want %d", got.Omitted, want)
	}
	if got.Lines[0] != "-old 0" {
		t.Errorf("first line = %q, want a removal", got.Lines[0])
	}
}

func TestDiffText_FirstHunkHeaderWhenChangeIsNotAtStart(t *testing.T) {
	oldLines := make([]string, 10)
	newLines := make([]string, 10)
	for i := range oldLines {
		oldLines[i] = fmt.Sprintf("l%02d", i+1)
		newLines[i] = oldLines[i]
	}
	newLines[4] = "X" // line 5

	got := diffText(strings.Join(oldLines, "\n"), strings.Join(newLines, "\n"))
	if got == nil {
		t.Fatal("diffText returned nil, want a diff")
	}
	// One hunk, but lines were elided before it, so it needs a header naming
	// the line it starts at even though it is the first hunk.
	want := []string{"@@ -3,5 +3,5 @@", " l03", " l04", "-l05", "+X", " l06", " l07"}
	if !slices.Equal(got.Lines, want) {
		t.Errorf("lines = %q, want %q", got.Lines, want)
	}
}

func TestDiffText_HunkMergeGapBoundary(t *testing.T) {
	// Two changes separated by exactly textDiffMaxGap unchanged lines merge
	// into one hunk; one more line splits them and elides the middle once.
	for _, tc := range []struct {
		gap     int
		headers []string
		elided  bool
		wantLen int
	}{
		{gap: textDiffMaxGap, headers: nil, elided: false, wantLen: 11},
		{gap: textDiffMaxGap + 1, headers: []string{"@@ -6,5 +6,5 @@"}, elided: true, wantLen: 12},
	} {
		t.Run(fmt.Sprintf("gap=%d", tc.gap), func(t *testing.T) {
			const n = 12
			oldLines := make([]string, n)
			newLines := make([]string, n)
			for i := range oldLines {
				oldLines[i] = fmt.Sprintf("l%02d", i+1)
				newLines[i] = oldLines[i]
			}
			// Changes at index 1 and at 1+gap+1, so exactly gap lines sit between.
			second := 1 + tc.gap + 1
			newLines[1] = "X"
			newLines[second] = "Y"

			got := diffText(strings.Join(oldLines, "\n"), strings.Join(newLines, "\n"))
			if got == nil {
				t.Fatal("diffText returned nil, want a diff")
			}
			var headers []string
			for _, line := range got.Lines {
				if strings.HasPrefix(line, "@@") {
					headers = append(headers, line)
				}
			}
			if !slices.Equal(headers, tc.headers) {
				t.Errorf("headers = %q, want %q", headers, tc.headers)
			}
			if l05 := slices.Contains(got.Lines, " l05"); l05 == tc.elided {
				t.Errorf("elided middle line = %v, want %v (lines %q)", l05, !tc.elided, got.Lines)
			}
			if len(got.Lines) != tc.wantLen {
				t.Errorf("line count = %d, want %d (%q)", len(got.Lines), tc.wantLen, got.Lines)
			}
		})
	}
}

func TestDiffText_LCSGuardCellBoundary(t *testing.T) {
	// 400 x 1000 is exactly the cell budget: the table runs, so the shared lines
	// align. One more old line overshoots and the unaligned fallback reports
	// every line on both sides.
	build := func(n int) (a, b []string) {
		a = make([]string, n)
		for i := range a {
			if i%2 == 0 {
				a[i] = fmt.Sprintf("shared %d", i)
			} else {
				a[i] = fmt.Sprintf("old %d", i)
			}
		}
		b = slices.Clone(a)
		for i := 1; i < n; i += 2 {
			b[i] = fmt.Sprintf("new %d", i)
		}
		for i := 0; i < 1000-n; i++ {
			b = append(b, fmt.Sprintf("extra %d", i))
		}
		return a, b
	}

	for _, tc := range []struct {
		name       string
		n          int
		wantFallbk bool
	}{
		{name: "at budget", n: 400, wantFallbk: false},
		{name: "over budget", n: 401, wantFallbk: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := build(tc.n)
			if cells := len(a) * len(b); (cells > textDiffMaxCells) != tc.wantFallbk {
				t.Fatalf("fixture is %d cells, want it to be %s the budget", cells,
					map[bool]string{true: "over", false: "within"}[tc.wantFallbk])
			}
			ops := lcsOps(a, b)
			if tc.wantFallbk {
				if len(ops) != len(a)+len(b) {
					t.Errorf("ops = %d, want %d (whole replacement)", len(ops), len(a)+len(b))
				}
				return
			}
			if len(ops) >= len(a)+len(b) {
				t.Errorf("ops = %d, want fewer than %d (aligned)", len(ops), len(a)+len(b))
			}
		})
	}
}

func TestDiff_AddedAndRemovedCarryNoProseDiff(t *testing.T) {
	withProse := func() []model.Document {
		return []model.Document{{Path: "doc", Nodes: []*model.Node{{
			ID:        "REQ-001",
			Title:     "Requirement",
			Attrs:     map[string]any{"status": "approved"},
			Body:      "the body",
			Rationale: "the why",
		}}}}
	}

	t.Run("added", func(t *testing.T) {
		result := Diff([]model.Document{{Path: "doc"}}, withProse(), nil, nil, "v1", "v2")
		rd := result.Documents[0].Reqs[0]
		if rd.Category != Added {
			t.Fatalf("category = %s, want %s", rd.Category, Added)
		}
		if rd.BodyDiff != nil || rd.RationaleDiff != nil {
			t.Errorf("added requirement has bodyDiff=%+v rationaleDiff=%+v, want nil", rd.BodyDiff, rd.RationaleDiff)
		}
	})

	t.Run("removed", func(t *testing.T) {
		result := Diff(withProse(), []model.Document{{Path: "doc"}}, nil, nil, "v1", "v2")
		rd := result.Documents[0].Reqs[0]
		if rd.Category != Removed {
			t.Fatalf("category = %s, want %s", rd.Category, Removed)
		}
		if rd.BodyDiff != nil || rd.RationaleDiff != nil {
			t.Errorf("removed requirement has bodyDiff=%+v rationaleDiff=%+v, want nil", rd.BodyDiff, rd.RationaleDiff)
		}
	})
}

func TestTextDiff_JSONOmitemptyShape(t *testing.T) {
	marshal := func(v any) string {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		return string(b)
	}

	bodyOnly := ReqDiff{
		ID:       "REQ-001",
		Category: Modified,
		DocPath:  "doc",
		BodyDiff: &TextDiff{Lines: []string{"-a", "+b"}, Added: 1, Removed: 1},
	}
	got := marshal(bodyOnly)
	for _, absent := range []string{"rationaleDiff", "attrChanges", "omitted"} {
		if strings.Contains(got, absent) {
			t.Errorf("marshaled %s contains %q, want omitted", got, absent)
		}
	}
	for _, present := range []string{`"bodyDiff"`, `"lines"`, `"added"`, `"removed"`} {
		if !strings.Contains(got, present) {
			t.Errorf("marshaled %s missing %q", got, present)
		}
	}

	// Omitted only appears when non-zero, and a plain ReqDiff carries neither
	// prose diff.
	if strings.Contains(marshal(&TextDiff{Lines: []string{"+a"}, Added: 1}), "omitted") {
		t.Error("zero Omitted was marshaled")
	}
	if got := marshal(&TextDiff{Lines: []string{"+a"}, Added: 1, Omitted: 9}); !strings.Contains(got, `"omitted":9`) {
		t.Errorf("marshaled %s missing omitted count", got)
	}
	if got := marshal(ReqDiff{ID: "REQ-001", Category: Unchanged, DocPath: "doc"}); strings.Contains(got, "Diff") {
		t.Errorf("unchanged requirement marshaled %s, want no prose diffs", got)
	}

	// The shape round-trips.
	var back ReqDiff
	if err := json.Unmarshal([]byte(marshal(bodyOnly)), &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if back.BodyDiff == nil || !slices.Equal(back.BodyDiff.Lines, bodyOnly.BodyDiff.Lines) ||
		back.BodyDiff.Added != 1 || back.BodyDiff.Removed != 1 {
		t.Errorf("round-trip = %+v, want %+v", back.BodyDiff, bodyOnly.BodyDiff)
	}
	if back.RationaleDiff != nil {
		t.Errorf("round-trip rationaleDiff = %+v, want nil", back.RationaleDiff)
	}
}
