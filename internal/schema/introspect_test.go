package schema

import (
	"slices"
	"testing"
)

// propsByName indexes a compiled schema's projection for assertions.
func propsByName(t *testing.T, c *Compiled) map[string]PropertyInfo {
	t.Helper()
	out := make(map[string]PropertyInfo, len(c.Props))
	for _, p := range c.Props {
		out[p.Name] = p
	}
	return out
}

// TestCompile_InheritedProperties covers the composed case: a leaf composes a
// shared base with allOf + a relative $ref. The inherited property is projected,
// the base's required list binds through the composition, and the leaf's
// narrower enum/type win while keeping the leaf's order.
func TestCompile_InheritedProperties(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
title: Shared base
type: object
required: [asil]
properties:
  asil:
    type: string
    enum: [QM, A, B, C, D]
    title: ASIL level
  owner:
    type: string
    description: Owning team
`,
		"schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
title: Leaf
type: object
required: [maturity]
properties:
  asil:
    type: [string, "null"]
    enum: [B, A]
  maturity:
    type: string
    enum: [Concept, Production]
  priority:
    type: string
allOf:
  - $ref: ./base.yaml
`,
	})
	c := mustCompileDir(t, dir, nil)

	// Deterministic order: the leaf's authored keys, then the inherited names
	// alphabetically, then the built-ins.
	wantOrder := []string{"asil", "maturity", "priority", "owner", "trace", "disposition", "disposition-reason", "requires-trace-from", "version", "status"}
	if got := c.PropertyNames(); !slices.Equal(got, wantOrder) {
		t.Fatalf("PropertyNames = %v, want %v", got, wantOrder)
	}

	props := propsByName(t, c)
	asil := props["asil"]
	if !asil.Required {
		t.Error("asil.Required = false, want true: the base's required list binds through allOf")
	}
	if want := []string{"string"}; !slices.Equal(asil.Types, want) {
		t.Errorf("asil.Types = %v, want %v (intersected with the base)", asil.Types, want)
	}
	if want := []any{"B", "A"}; !slices.Equal(asil.Enum, want) {
		t.Errorf("asil.Enum = %v, want %v (intersected, leaf order kept)", asil.Enum, want)
	}
	if asil.Title != "ASIL level" {
		t.Errorf("asil.Title = %q, want the inherited title", asil.Title)
	}

	if !props["maturity"].Required {
		t.Error("maturity.Required = false, want true: the leaf's own required list binds")
	}
	if props["priority"].Required {
		t.Error("priority.Required = true, want false")
	}
	owner := props["owner"]
	if owner.Required {
		t.Error("owner.Required = true, want false")
	}
	if owner.Description != "Owning team" || owner.BuiltIn {
		t.Errorf("owner = %+v, want the inherited description and no BuiltIn flag", owner)
	}
	if !props["status"].BuiltIn {
		t.Error("status.BuiltIn = false, want true")
	}
}

// TestCompile_OptionalBranchesOnlyRegisterProperties: a property only an anyOf
// or oneOf branch declares is part of the attribute universe, but never
// required: any single branch satisfying the instance may omit it.
func TestCompile_OptionalBranchesOnlyRegisterProperties(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"properties": map[string]any{
			"kind": map[string]any{"type": "string"},
		},
		"anyOf": []any{
			map[string]any{
				"required":   []any{"a"},
				"properties": map[string]any{"a": map[string]any{"type": "string"}},
			},
		},
		"oneOf": []any{
			map[string]any{
				"required":   []any{"b"},
				"properties": map[string]any{"b": map[string]any{"type": "integer"}},
			},
		},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	props := propsByName(t, c)
	for _, name := range []string{"a", "b"} {
		p, ok := props[name]
		if !ok {
			t.Fatalf("%s missing from the projection: %v", name, c.PropertyNames())
		}
		if p.Required {
			t.Errorf("%s.Required = true, want false: an optional branch never binds", name)
		}
	}
	if want := []string{"integer"}; !slices.Equal(props["b"].Types, want) {
		t.Errorf("b.Types = %v, want %v", props["b"].Types, want)
	}
}

// TestCompile_CyclicRefTerminates: a schema that composes itself terminates,
// both at the object level (allOf back to the root) and at the property level
// (an array whose items are the definition that declares it).
func TestCompile_CyclicRefTerminates(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema": Draft2020Schema,
		"$id":     "cyclic",
		"type":    "object",
		"properties": map[string]any{
			"name": map[string]any{"type": "string"},
			"tree": map[string]any{
				"type":  "array",
				"items": map[string]any{"$ref": "#/$defs/node"},
			},
		},
		"allOf": []any{map[string]any{"$ref": "#/$defs/wrapper"}},
		"$defs": map[string]any{
			"node": map[string]any{
				"type":     "object",
				"required": []any{"name"},
				"properties": map[string]any{
					"name":  map[string]any{"type": "string"},
					"child": map[string]any{"$ref": "#/$defs/node"},
				},
			},
			"wrapper": map[string]any{
				"required":   []any{"name"},
				"properties": map[string]any{"name": map[string]any{"type": "string", "enum": []any{"x"}}},
			},
		},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	props := propsByName(t, c)
	if !props["name"].Required {
		t.Error("name.Required = false, want true: the wrapper's required list binds through $ref")
	}
	if want := []any{"x"}; !slices.Equal(props["name"].Enum, want) {
		t.Errorf("name.Enum = %v, want %v (narrowed through allOf/$ref)", props["name"].Enum, want)
	}
	tree := props["tree"]
	if tree.Items == nil || !slices.Equal(tree.Items.Types, []string{"object"}) {
		t.Fatalf("tree.Items = %+v, want the cyclic items schema's type", tree.Items)
	}
}

// TestCompile_Title pins the schema title spelling: "$id — title", "$id",
// "title", or nothing.
func TestCompile_Title(t *testing.T) {
	tests := []struct {
		name   string
		schema map[string]any
		want   string
	}{
		{name: "empty", schema: map[string]any{}, want: ""},
		{name: "only title", schema: map[string]any{"title": "My Schema"}, want: "My Schema"},
		{name: "$id only", schema: map[string]any{"$id": "ivi-startup"}, want: "ivi-startup"},
		{
			name:   "$id and title",
			schema: map[string]any{"$id": "ivi-startup", "title": "IVI Startup Requirements"},
			want:   "ivi-startup — IVI Startup Requirements",
		},
		{name: "$id empty string, title set", schema: map[string]any{"$id": "", "title": "Fallback"}, want: "Fallback"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Compile(tt.schema, t.TempDir(), nil)
			if err != nil {
				t.Fatalf("Compile: %v", err)
			}
			if c.Title() != tt.want {
				t.Errorf("Title = %q, want %q", c.Title(), tt.want)
			}
		})
	}
}

// TestCompile_DefaultsAndConst: Const is a one-value enum, and the outer
// declaration's default wins over an inherited one.
func TestCompile_DefaultsAndConst(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  mode:
    type: string
    default: inherited
  level:
    type: string
`,
		"schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  mode:
    default: authored
  level:
    const: high
allOf:
  - $ref: ./base.yaml
`,
	})
	c := mustCompileDir(t, dir, nil)
	props := propsByName(t, c)
	if got := props["mode"].Default; got != "authored" {
		t.Errorf("mode.Default = %v, want the outer declaration's value", got)
	}
	if want := []any{"high"}; !slices.Equal(props["level"].Enum, want) {
		t.Errorf("level.Enum = %v, want %v from const", props["level"].Enum, want)
	}
}
