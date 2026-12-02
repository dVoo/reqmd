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

// TestCompile_AnyOfUnionsTypes: anyOf branches are alternatives, so a property
// constrained by them may be of any of their types. The enum is unknowable when
// one branch states none, and must stay nil rather than be narrowed to the other
// branch's values.
func TestCompile_AnyOfUnionsTypes(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"properties": map[string]any{
			"kind": map[string]any{
				"anyOf": []any{
					map[string]any{"type": "string", "enum": []any{"a", "b"}},
					map[string]any{"type": "integer"},
				},
			},
			// integer is a subset of number, so allowing both allows number.
			"amount": map[string]any{
				"anyOf": []any{
					map[string]any{"type": "number"},
					map[string]any{"type": "integer"},
				},
			},
			// A branch that states no type allows anything, so the union states
			// none: the other half of the union rule, where one branch is silent
			// about the type and another states one.
			"untyped": map[string]any{
				"anyOf": []any{
					map[string]any{"type": "string"},
					map[string]any{"enum": []any{"a"}},
				},
			},
		},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	props := propsByName(t, c)
	if want := []string{"string", "integer"}; !slices.Equal(props["kind"].Types, want) {
		t.Errorf("kind.Types = %v, want %v (the union of the branches)", props["kind"].Types, want)
	}
	if props["kind"].Enum != nil {
		t.Errorf("kind.Enum = %v, want nil: one branch states no enum", props["kind"].Enum)
	}
	if want := []string{"number"}; !slices.Equal(props["amount"].Types, want) {
		t.Errorf("amount.Types = %v, want %v (integer is a subset of number)", props["amount"].Types, want)
	}
	if got := props["untyped"]; got.Types != nil || got.Enum != nil {
		t.Errorf("untyped = %+v, want no type and no enum: one branch states neither", got)
	}
}

// TestCompile_UnionAcrossBranches: several object-level anyOf/oneOf branches that
// declare the same property are alternatives too, so their projections union
// instead of intersecting to nothing.
func TestCompile_UnionAcrossBranches(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"anyOf": []any{
			map[string]any{"properties": map[string]any{"kind": map[string]any{"type": "string", "enum": []any{"a"}}}},
			map[string]any{"properties": map[string]any{"kind": map[string]any{"type": "integer"}}},
		},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	kind := propsByName(t, c)["kind"]
	if want := []string{"string", "integer"}; !slices.Equal(kind.Types, want) {
		t.Errorf("kind.Types = %v, want %v", kind.Types, want)
	}
	if kind.Enum != nil {
		t.Errorf("kind.Enum = %v, want nil", kind.Enum)
	}
}

// TestCompile_OneOfUnionsEnums: when every branch states values, the union is the
// set the property may take.
func TestCompile_OneOfUnionsEnums(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"properties": map[string]any{
			"kind": map[string]any{
				"oneOf": []any{
					map[string]any{"type": "string", "enum": []any{"safety"}},
					map[string]any{"type": "string", "enum": []any{"performance"}},
				},
			},
		},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	kind := propsByName(t, c)["kind"]
	if want := []any{"safety", "performance"}; !slices.Equal(kind.Enum, want) {
		t.Errorf("kind.Enum = %v, want %v (union, first-declaration order)", kind.Enum, want)
	}
}

// TestCompile_AllOfIntegerNarrowsNumber pins the type lattice: integer is a
// subset of number, so their intersection is integer.
func TestCompile_AllOfIntegerNarrowsNumber(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"properties": map[string]any{
			"count": map[string]any{
				"type":  "number",
				"allOf": []any{map[string]any{"type": "integer"}},
			},
		},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if want := []string{"integer"}; !slices.Equal(propsByName(t, c)["count"].Types, want) {
		t.Errorf("count.Types = %v, want %v", propsByName(t, c)["count"].Types, want)
	}
}

// TestCompile_IfDoesNotNarrow: an `if` tests a value; it never constrains it,
// and a one-sided then/else says nothing about the values the other side allows.
// `{if: X, then: A}` also accepts every value X does not match, so the projection
// must not claim A's enum — Validate({kind: y}) succeeds while a narrowed
// projection would report A's values as the only ones.
func TestCompile_IfDoesNotNarrow(t *testing.T) {
	cond := map[string]any{
		"properties": map[string]any{"kind": map[string]any{"const": "safety"}},
	}

	t.Run("then only", func(t *testing.T) {
		c, err := Compile(map[string]any{
			"$schema": Draft2020Schema,
			"type":    "object",
			"properties": map[string]any{
				"kind": map[string]any{"type": "string"},
			},
			"if": cond,
			"then": map[string]any{
				"properties": map[string]any{"kind": map[string]any{"enum": []any{"safety", "security"}}},
			},
		}, t.TempDir(), nil)
		if err != nil {
			t.Fatalf("Compile: %v", err)
		}
		kind := propsByName(t, c)["kind"]
		if want := []string{"string"}; !slices.Equal(kind.Types, want) {
			t.Errorf("kind.Types = %v, want %v", kind.Types, want)
		}
		if kind.Enum != nil {
			t.Errorf("kind.Enum = %v, want nil: a one-sided then leaves the enum unconstrained", kind.Enum)
		}
	})

	// The mirror case: `{if: X, else: B}` also allows every value X matches,
	// which no branch states, so B's values are unconstrained too — while the
	// names B mentions stay in the attribute universe.
	t.Run("else only", func(t *testing.T) {
		c, err := Compile(map[string]any{
			"$schema": Draft2020Schema,
			"type":    "object",
			"properties": map[string]any{
				"kind": map[string]any{"type": "string"},
			},
			"if": cond,
			"else": map[string]any{
				"properties": map[string]any{
					"kind": map[string]any{"enum": []any{"feature"}},
					"mode": map[string]any{"enum": []any{"fast"}},
				},
			},
		}, t.TempDir(), nil)
		if err != nil {
			t.Fatalf("Compile: %v", err)
		}
		props := propsByName(t, c)
		if want := []string{"string"}; !slices.Equal(props["kind"].Types, want) {
			t.Errorf("kind.Types = %v, want %v", props["kind"].Types, want)
		}
		if props["kind"].Enum != nil {
			t.Errorf("kind.Enum = %v, want nil: a one-sided else leaves the enum unconstrained", props["kind"].Enum)
		}
		if mode, ok := props["mode"]; !ok {
			t.Error("mode is missing: a one-sided else still names its attributes")
		} else if mode.Enum != nil || mode.Types != nil {
			t.Errorf("mode = %+v, want no constraint: the value may come from the untaken branch", mode)
		}
	})
}

// TestCompile_TwoSidedIfUnionsThenElse: with both branches present the value does
// come from one alternative or the other, so the then and else metadata union
// instead of narrowing to the first branch.
func TestCompile_TwoSidedIfUnionsThenElse(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"properties": map[string]any{
			"kind": map[string]any{"type": "string"},
		},
		"if": map[string]any{
			"properties": map[string]any{"kind": map[string]any{"const": "safety"}},
		},
		"then": map[string]any{
			"properties": map[string]any{"kind": map[string]any{
				"enum": []any{"safety", "security"},
			}},
		},
		"else": map[string]any{
			"properties": map[string]any{"kind": map[string]any{
				"enum": []any{"feature"},
			}},
		},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	kind := propsByName(t, c)["kind"]
	if want := []any{"safety", "security", "feature"}; !slices.Equal(kind.Enum, want) {
		t.Errorf("kind.Enum = %v, want %v (then and else union)", kind.Enum, want)
	}
	if want := []string{"string"}; !slices.Equal(kind.Types, want) {
		t.Errorf("kind.Types = %v, want %v", kind.Types, want)
	}
}

// TestUnionProperty_Items pins the items rule: an array's element schema is only
// projected when every branch states one (then it is the union of the item
// projections), because a branch that states no items allows any element.
func TestUnionProperty_Items(t *testing.T) {
	str := PropertyInfo{Types: []string{"string"}}
	integer := PropertyInfo{Types: []string{"integer"}}

	t.Run("every branch states items", func(t *testing.T) {
		got := unionProperty([]*PropertyInfo{{Items: &str}, {Items: &integer}})
		if got.Items == nil {
			t.Fatal("Items = nil, want the union of the branches' item schemas")
		}
		if want := []string{"string", "integer"}; !slices.Equal(got.Items.Types, want) {
			t.Errorf("Items.Types = %v, want %v", got.Items.Types, want)
		}
	})

	t.Run("one branch states no items", func(t *testing.T) {
		got := unionProperty([]*PropertyInfo{{Items: &str}, {Types: []string{"array"}}})
		if got.Items != nil {
			t.Errorf("Items = %+v, want nil: the branch without items allows any element", got.Items)
		}
	})
}

// TestCompile_AnyOfItemsIsNotCopiedFromOneBranch: the same rule through a real
// compilation, where the unsound answer used to be visible: anyOf [{items:
// string}, {items: integer}] projects no item type while [1] validates.
func TestCompile_AnyOfItemsIsNotCopiedFromOneBranch(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"properties": map[string]any{
			"same": map[string]any{"anyOf": []any{
				map[string]any{"items": map[string]any{"type": "string"}},
				map[string]any{"items": map[string]any{"type": "integer"}},
			}},
			"mixed": map[string]any{"anyOf": []any{
				map[string]any{"items": map[string]any{"type": "string"}},
				map[string]any{"type": "array"},
			}},
		},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	props := propsByName(t, c)
	same := props["same"]
	if same.Items == nil {
		t.Fatal("same.Items = nil, want the union of both branches' item schemas")
	}
	if want := []string{"string", "integer"}; !slices.Equal(same.Items.Types, want) {
		t.Errorf("same.Items.Types = %v, want %v", same.Items.Types, want)
	}
	if mixed := props["mixed"]; mixed.Items != nil {
		t.Errorf("mixed.Items = %+v, want nil: one branch accepts any array element", mixed.Items)
	}
}

// TestCompile_PrefixItemsIsNotAnItemType: with `prefixItems` the `items`
// schema describes only the elements after the tuple prefix, so it is not the
// array's element schema. Projecting it would reject a value the compiled
// schema accepts ([1, "s"] below), which is the same unsoundness the union
// rule guards against. The projection therefore states no item type, and every
// value the schema accepts is accepted when the projection is applied as a
// schema of its own.
func TestCompile_PrefixItemsIsNotAnItemType(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"properties": map[string]any{
			"tuple": map[string]any{
				"type":        "array",
				"prefixItems": []any{map[string]any{"type": "integer"}},
				"items":       map[string]any{"type": "string"},
			},
			// Without a prefix the `items` schema is the element schema, so it
			// must survive: the rule drops a tuple's items only.
			"ints": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "integer"},
			},
		},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	props := propsByName(t, c)
	if got := props["tuple"].Items; got != nil {
		t.Errorf("tuple.Items = %+v, want nil: items after a prefixItems tuple is not the element schema", got)
	}
	if err := c.Validate(map[string]any{"tuple": []any{1, "s"}}); err != nil {
		t.Fatalf("the compiled schema rejects [1, \"s\"]: %v", err)
	}
	if err := c.Validate(map[string]any{"ints": []any{1, 2}}); err != nil {
		t.Fatalf("the compiled schema rejects [1, 2] for ints: %v", err)
	}
	if got := props["ints"].Items; got == nil {
		t.Error("ints.Items = nil, want the element schema of an array without prefixItems")
	} else if want := []string{"integer"}; !slices.Equal(got.Types, want) {
		t.Errorf("ints.Items.Types = %v, want %v", got.Types, want)
	}
	// The projection applied as a schema of its own must accept what the compiled
	// schema accepts, or baseline diff would report a type the schema does not
	// enforce.
	for _, accepted := range []map[string]any{
		{"tuple": []any{1, "s"}, "ints": []any{1, 2}},
		{"tuple": []any{7}, "ints": []any{}},
	} {
		proj := projectionSchema(props)
		pm, err := Compile(map[string]any{
			"$schema":    Draft2020Schema,
			"type":       "object",
			"properties": proj,
		}, t.TempDir(), nil)
		if err != nil {
			t.Fatalf("compiling the projection: %v", err)
		}
		if err := pm.Validate(accepted); err != nil {
			t.Errorf("the projection rejects %v, which the compiled schema accepts: %v", accepted, err)
		}
	}
}

// projectionSchema renders the projected metadata of the given properties back as
// a JSON Schema: exactly the types, enums and item schemas the projection states.
// Applied to a value the compiled schema accepts, it is the soundness check.
func projectionSchema(props map[string]PropertyInfo) map[string]any {
	out := make(map[string]any, len(props))
	for _, p := range props {
		if p.BuiltIn {
			continue // reqmd injects these; a schema.yaml may not declare them
		}
		out[p.Name] = projectedValue(p)
	}
	return out
}

// projectedValue renders one projected property's stated metadata as a schema.
func projectedValue(p PropertyInfo) map[string]any {
	s := map[string]any{}
	switch len(p.Types) {
	case 0:
	case 1:
		s["type"] = p.Types[0]
	default:
		s["type"] = p.Types
	}
	if p.Enum != nil {
		s["enum"] = p.Enum
	}
	if p.Items != nil {
		s["items"] = projectedValue(*p.Items)
	}
	return s
}

// TestCompile_ContradictoryCompositionKeepsWhatItHas: an empty intersection is a
// real answer ("no common type"), not a reason to fabricate one.
func TestCompile_ContradictoryCompositionKeepsWhatItHas(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"properties": map[string]any{
			"kind": map[string]any{
				"type":  "string",
				"enum":  []any{"a"},
				"allOf": []any{map[string]any{"type": "integer"}},
			},
		},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	proj := Projection(c)["properties"].(map[string]any)["kind"].(map[string]any)
	if _, ok := proj["type"]; ok {
		t.Errorf("projection states type %v, want none for an empty intersection", proj["type"])
	}
	enum, ok := proj["enum"].([]any)
	if !ok {
		t.Fatalf("projection enum = %v, want the surviving enum", proj["enum"])
	}
	if want := []any{"a"}; !slices.Equal(enum, want) {
		t.Errorf("projection enum = %v, want %v (the rest survives)", enum, want)
	}
}

// TestPropertyNames_BuiltinTailOrder pins the complete built-in tail: a
// projection of a schema with no own properties is exactly the six injected
// attributes in display order. A prefix-only assertion would let a reordering
// of builtinDefs (or a name dropped from the injected set) through.
func TestPropertyNames_BuiltinTailOrder(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
additionalProperties: false
`,
	})
	c := mustCompileDir(t, dir, nil)
	want := []string{"trace", "disposition", "disposition-reason", "requires-trace-from", "version", "status"}
	if got := c.PropertyNames(); !slices.Equal(got, want) {
		t.Fatalf("PropertyNames = %v, want the built-in tail %v", got, want)
	}
	for _, name := range want {
		if _, ok := propsByName(t, c)[name]; !ok {
			t.Errorf("%s is missing from the projection", name)
		}
	}
}
