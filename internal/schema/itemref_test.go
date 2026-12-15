package schema

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

func TestItemRefFormatValidation(t *testing.T) {
	raw := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"depends-on": map[string]any{"type": "string", "format": ItemRefFormat},
			"related": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "string", "format": ItemRefFormat},
			},
		},
	}
	c, err := Compile(raw, ".", nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	valid := map[string]any{
		"depends-on": "power/POWER-001~2",
		"related":    []any{"SW-002", "power/POWER-001"},
	}
	if err := c.Validate(valid); err != nil {
		t.Fatalf("valid item refs rejected: %v", err)
	}
	for _, bad := range []map[string]any{
		{"depends-on": "not-a-ref"},
		{"related": []any{"power/POWER-001", "bad ref"}},
	} {
		if err := c.Validate(bad); err == nil {
			t.Errorf("invalid item ref accepted: %v", bad)
		}
	}
}

func TestExtractItemRefFields_ShapesAndInheritance(t *testing.T) {
	dir := t.TempDir()
	base := []byte(`$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  inherited:
    type: string
    format: item-ref
`)
	if err := os.WriteFile(filepath.Join(dir, "base.yaml"), base, 0o600); err != nil {
		t.Fatal(err)
	}
	raw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"allOf":   []any{map[string]any{"$ref": "base.yaml"}},
		"properties": map[string]any{
			"depends-on": map[string]any{"type": "string", "format": ItemRefFormat},
			"related": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "string", "format": ItemRefFormat},
			},
			"links": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"peer": map[string]any{"type": "string", "format": ItemRefFormat},
					"more": map[string]any{
						"type":  "array",
						"items": map[string]any{"type": "string", "format": ItemRefFormat},
					},
				},
			},
			"dotted.ref": map[string]any{"type": "string", "format": ItemRefFormat},
		},
	}
	c, err := Compile(raw, dir, nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	want := []model.ItemRefField{
		{Segments: []string{"depends-on"}, Path: "depends-on"},
		{Segments: []string{"dotted.ref"}, Path: "dotted.ref"},
		{Segments: []string{"inherited"}, Path: "inherited"},
		{Segments: []string{"links", "more"}, Path: "links.more", Array: true},
		{Segments: []string{"links", "peer"}, Path: "links.peer"},
		{Segments: []string{"related"}, Path: "related", Array: true},
	}
	if !reflect.DeepEqual(c.ItemRefFields, want) {
		t.Errorf("ItemRefFields = %+v, want %+v", c.ItemRefFields, want)
	}
	// The inherited field is validated through the same shared format rule.
	if err := c.Validate(map[string]any{"inherited": "SW-001"}); err != nil {
		t.Errorf("valid inherited item ref rejected: %v", err)
	}
	if err := c.Validate(map[string]any{"inherited": "bad ref"}); err == nil {
		t.Error("invalid inherited item ref accepted")
	}
}

// TestExtractItemRefFields_ArrayOfObjectsNotProjected pins that item-ref fields
// nested inside an array of objects are not registered: model.itemRefValues
// projects scalar, string-array and nested-map paths only, so advertising an
// array-of-objects field would promise a check that never runs.
func TestExtractItemRefFields_ArrayOfObjectsNotProjected(t *testing.T) {
	raw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"entries": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"depends-on": map[string]any{"type": "string", "format": ItemRefFormat},
					},
				},
			},
			"related": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "string", "format": ItemRefFormat},
			},
		},
	}
	c, err := Compile(raw, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	want := []model.ItemRefField{{Segments: []string{"related"}, Path: "related", Array: true}}
	if !reflect.DeepEqual(c.ItemRefFields, want) {
		t.Errorf("ItemRefFields = %+v, want %+v (array-of-objects nested field must not be registered)", c.ItemRefFields, want)
	}
}
