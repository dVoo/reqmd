package schema

import (
	"strings"
	"testing"
)

func TestIsBuiltin(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"trace", true},
		{"version", true},
		{"disposition", true},
		{"disposition-reason", true},
		{"requires-trace-from", true},
		{"status", true},
		{"asil", false},
		{"owner", false},
		{"unknown", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsBuiltin(tt.name); got != tt.want {
				t.Errorf("IsBuiltin(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func TestRejectBuiltinRedefinition_Empty(t *testing.T) {
	if err := RejectBuiltinRedefinition(nil); err != nil {
		t.Errorf("RejectBuiltinRedefinition(nil) = %v, want nil", err)
	}
	if err := RejectBuiltinRedefinition(map[string]any{}); err != nil {
		t.Errorf("RejectBuiltinRedefinition({}) = %v, want nil", err)
	}
}

func TestRejectBuiltinRedefinition_Clean(t *testing.T) {
	attrs := map[string]any{
		"asil":  map[string]any{"type": "string"},
		"owner": map[string]any{"type": "string"},
	}
	if err := RejectBuiltinRedefinition(attrs); err != nil {
		t.Errorf("RejectBuiltinRedefinition(clean) = %v, want nil", err)
	}
}

func TestRejectBuiltinRedefinition_RejectsBuiltins(t *testing.T) {
	attrs := map[string]any{
		"status":      map[string]any{"type": "string"},
		"trace":       map[string]any{"type": "array"},
		"disposition": map[string]any{"type": "string"},
	}
	err := RejectBuiltinRedefinition(attrs)
	if err == nil {
		t.Fatal("RejectBuiltinRedefinition should return error for built-in redefinition")
	}
	for _, name := range []string{"trace", "disposition"} {
		if !contains(err.Error(), name) {
			t.Errorf("error should mention %q: %v", name, err)
		}
	}
}

func TestInjectBuiltins_EmptySchema(t *testing.T) {
	schema := map[string]any{}
	InjectBuiltins(schema)

	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatal("InjectBuiltins should create properties map")
	}
	for _, a := range builtinDefs {
		if _, ok := props[a.Name]; !ok {
			t.Errorf("InjectBuiltins missing %q in properties", a.Name)
		}
	}
}

func TestInjectBuiltins_ExistingProps(t *testing.T) {
	schema := map[string]any{
		"properties": map[string]any{
			"asil": map[string]any{"type": "string"},
		},
	}
	InjectBuiltins(schema)

	props := schema["properties"].(map[string]any)
	// User props preserved
	if _, ok := props["asil"]; !ok {
		t.Error("InjectBuiltins removed user-defined 'asil'")
	}
	// Built-in props injected
	for _, a := range builtinDefs {
		if _, ok := props[a.Name]; !ok {
			t.Errorf("InjectBuiltins missing %q in properties", a.Name)
		}
	}
}

func TestRejectBuiltinRedefinition_JSONSchema(t *testing.T) {
	// Simulate what happens when a user puts built-in attrs in JSON Schema properties
	raw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"trace": map[string]any{"type": "array"},
		},
	}
	_, err := Compile(raw, ".", nil)
	if err == nil {
		t.Fatal("Compile should return error when properties contains built-in 'trace'")
	}
	if !contains(err.Error(), "trace") {
		t.Errorf("error should mention 'trace': %v", err)
	}
}

// TestCompile_RejectsBuiltinInAllOfAndDefs: a built-in declared inside a
// root-composed branch — a composition keyword or a $defs entry the root
// $refs — used to slip past the properties-only check and narrow the injected
// built-in (status: enum [custom], say) instead of being rejected.
func TestCompile_RejectsBuiltinInAllOfAndDefs(t *testing.T) {
	for _, tc := range []struct {
		name   string
		schema map[string]any
	}{
		{
			name: "allOf branch",
			schema: map[string]any{
				"type": "object",
				"allOf": []any{map[string]any{
					"properties": map[string]any{"status": map[string]any{"type": "string", "enum": []any{"custom"}}},
				}},
			},
		},
		{
			name: "root $ref to $defs",
			schema: map[string]any{
				"$ref": "#/$defs/base",
				"$defs": map[string]any{"base": map[string]any{
					"type":       "object",
					"properties": map[string]any{"version": map[string]any{"type": "integer"}},
				}},
			},
		},
		{
			name: "then branch",
			schema: map[string]any{
				"type": "object",
				"if":   map[string]any{"type": "object"},
				"then": map[string]any{"properties": map[string]any{"trace": map[string]any{"type": "array"}}},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Compile(tc.schema, ".", nil)
			if err == nil || !strings.Contains(err.Error(), "reserved built-in attribute") {
				t.Fatalf("Compile() error = %v, want a reserved built-in rejection", err)
			}
		})
	}
}

// TestCompile_RejectsBuiltinBehindInPlaceApplicators: `dependentSchemas` and
// `$dynamicRef` apply to the same object instance as the root, so a reserved
// name declared there narrows the injected built-in exactly like an allOf
// branch does. Both used to compile.
func TestCompile_RejectsBuiltinBehindInPlaceApplicators(t *testing.T) {
	for _, tc := range []struct {
		name, attr string
		schema     map[string]any
	}{
		{
			name: "dependentSchemas",
			attr: "status",
			schema: map[string]any{
				"type": "object",
				"dependentSchemas": map[string]any{
					"mode": map[string]any{
						"properties": map[string]any{"status": map[string]any{"const": "review"}},
					},
				},
			},
		},
		{
			name: "$dynamicRef",
			attr: "version",
			schema: map[string]any{
				"type":        "object",
				"$dynamicRef": "#node",
				"$defs": map[string]any{"base": map[string]any{
					"$dynamicAnchor": "node",
					"type":           "object",
					"properties":     map[string]any{"version": map[string]any{"type": "string"}},
				}},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Compile(tc.schema, ".", nil)
			if err == nil || !strings.Contains(err.Error(), "reserved built-in attribute") {
				t.Fatalf("Compile() error = %v, want a reserved built-in rejection", err)
			}
			if !strings.Contains(err.Error(), tc.attr) {
				t.Errorf("error %q does not name %q", err, tc.attr)
			}
		})
	}
}

// TestCompile_RejectsBuiltinReachedThroughIfFirst: the walk memo must key on
// whether the node is reached as an assertion, not on the node alone. A node
// first seen through the non-binding `if` is still a redefinition when a
// binding path reaches the same schema later.
func TestCompile_RejectsBuiltinReachedThroughIfFirst(t *testing.T) {
	schema := map[string]any{
		"type": "object",
		"if":   map[string]any{"$ref": "#/$defs/base"},
		"then": map[string]any{"$ref": "#/$defs/base"},
		"$defs": map[string]any{"base": map[string]any{
			"type":       "object",
			"properties": map[string]any{"status": map[string]any{"const": "review"}},
		}},
	}
	_, err := Compile(schema, ".", nil)
	if err == nil || !strings.Contains(err.Error(), "reserved built-in attribute") {
		t.Fatalf("Compile() error = %v, want a reserved built-in rejection", err)
	}
	if !strings.Contains(err.Error(), "status") {
		t.Errorf("error %q does not name %q", err, "status")
	}
}

// TestCompile_AllowsBuiltinInIfCondition: an `if` subschema is a condition,
// never an assertion, so conditioning on a built-in attribute is legal. Only
// walking it for property redefinitions rejected
// `if: {properties: {status: {const: review}}}, then: {required: [...]}`,
// the most plausible conditional in a tree that extends the status enum.
func TestCompile_AllowsBuiltinInIfCondition(t *testing.T) {
	schemaRaw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"x-reqmd": map[string]any{"additional-status-values": []any{"review"}},
		"if":      map[string]any{"properties": map[string]any{"status": map[string]any{"const": "review"}}},
		"then":    map[string]any{"required": []any{"review-notes"}},
	}
	c, err := Compile(schemaRaw, ".", nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if err := c.Validate(map[string]any{"status": "review", "review-notes": "checked"}); err != nil {
		t.Errorf("Validate(review with notes): %v", err)
	}
	if err := c.Validate(map[string]any{"status": "review"}); err == nil {
		t.Error("Validate(review without notes): want error, got nil")
	}
}

// TestCompile_AllowsBuiltinReachedOnlyThroughIf: the non-binding status of an
// `if` propagates into the $ref it names, so a shared definition that declares
// `status` is a condition when only an `if` reaches it. The same definition
// reached from `then` is rejected (TestCompile_RejectsBuiltinReachedThroughIfFirst).
func TestCompile_AllowsBuiltinReachedOnlyThroughIf(t *testing.T) {
	schema := map[string]any{
		"type": "object",
		"if":   map[string]any{"$ref": "#/$defs/review"},
		"then": map[string]any{"required": []any{"review-notes"}},
		"$defs": map[string]any{"review": map[string]any{
			"properties": map[string]any{"status": map[string]any{"const": "review"}},
		}},
	}
	if _, err := Compile(schema, ".", nil); err != nil {
		t.Fatalf("Compile: %v", err)
	}
}

// TestCompile_AllowsBuiltinInCompoundIfCondition: everything an `if` composes
// inherits its non-binding status, so a compound condition (allOf/anyOf/oneOf,
// dependentSchemas, then/else below it, or a $ref to any of those) may test a
// built-in. Propagating `binding` back to true inside the condition rejected an
// `if: {allOf: …}` that names `status`, the ordinary way to condition on two
// attributes at once.
func TestCompile_AllowsBuiltinInCompoundIfCondition(t *testing.T) {
	condOn := func(attr, value string) map[string]any {
		return map[string]any{"properties": map[string]any{attr: map[string]any{"const": value}}}
	}
	tests := []struct {
		name string
		cond map[string]any
		defs map[string]any
	}{{
		name: "allOf",
		cond: map[string]any{"allOf": []any{condOn("status", "approved"), condOn("safety", "high")}},
	}, {
		name: "anyOf",
		cond: map[string]any{"anyOf": []any{condOn("status", "draft"), condOn("status", "review")}},
	}, {
		name: "oneOf",
		cond: map[string]any{"oneOf": []any{condOn("status", "draft"), condOn("status", "approved")}},
	}, {
		name: "dependentSchemas",
		cond: map[string]any{"dependentSchemas": map[string]any{"status": condOn("status", "draft")}},
	}, {
		name: "then below the condition",
		cond: map[string]any{
			"if":   condOn("status", "draft"),
			"then": condOn("status", "draft"),
		},
	}, {
		name: "$ref to a compound condition",
		cond: map[string]any{"$ref": "#/$defs/review"},
		defs: map[string]any{"review": map[string]any{"allOf": []any{condOn("status", "draft"), condOn("status", "review")}}},
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema := map[string]any{
				"type": "object",
				"if":   tt.cond,
				"then": map[string]any{"required": []any{"safety-rationale"}},
			}
			if tt.defs != nil {
				schema["$defs"] = tt.defs
			}
			c, err := Compile(schema, ".", nil)
			if err != nil {
				t.Fatalf("Compile: %v", err)
			}
			if err := c.Validate(map[string]any{"status": "approved", "safety": "high", "safety-rationale": "checked"}); err != nil {
				t.Errorf("Validate: %v", err)
			}
		})
	}
}

// T2: Compile injects the built-in `status` attribute with the canonical
// enum [draft, approved] into an empty schema. A subsequent validate
// accepts both values and rejects everything else.
func TestStatus_BuiltInInjectedWithEnum(t *testing.T) {
	raw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
	}
	c, err := Compile(raw, ".", nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if err := c.Validate(map[string]any{"status": "draft"}); err != nil {
		t.Errorf("Validate(draft): %v", err)
	}
	if err := c.Validate(map[string]any{"status": "approved"}); err != nil {
		t.Errorf("Validate(approved): %v", err)
	}
	if err := c.Validate(map[string]any{"status": "Draft"}); err == nil {
		t.Error("Validate(Draft): want error, got nil")
	}
	if err := c.Validate(map[string]any{"status": "Verified"}); err == nil {
		t.Error("Validate(Verified): want error, got nil")
	}
}

// TestTrace_BuiltInPattern pins the trace item shape: authored IDs stay
// strict (a lowercase typo is a validation error), while source-proxy IDs
// (`<id-prefix><pkg>-<Symbol>-<7hex>`) are accepted so a test can trace to one.
func TestTrace_BuiltInPattern(t *testing.T) {
	raw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
	}
	c, err := Compile(raw, ".", nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	valid := []string{
		"SW-PAR-001",
		"SW-PAR-001~2",
		"system/REQ-FEAT-007",
		"IMP-clang-Parse-479c6b0",
		"IMP-python-PythonLanguage-78bcb41",
		"graph/IMP-graph-New-1234567",
	}
	for _, id := range valid {
		if err := c.Validate(map[string]any{"trace": []any{id}}); err != nil {
			t.Errorf("Validate(trace: [%q]) = %v, want nil", id, err)
		}
	}

	invalid := []string{
		"SW-imp-001",              // authored typo: must stay a Pass-1 error
		"REQ-foo-bar",             // lowercase segment, no numeric suffix
		"IMP-clang-Parse-479C6B0", // generated hash is lowercase hex
		"SW-imp-0000001",          // 7 hex chars but not a generated shape
		"Parse",                   // symbol name, not a requirement ID
		"Parser.Parse",            // symbol reference, not an ID
	}
	for _, id := range invalid {
		if err := c.Validate(map[string]any{"trace": []any{id}}); err == nil {
			t.Errorf("Validate(trace: [%q]) = nil, want error", id)
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && containsStr(s, substr)
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestInjectBuiltins_KeepsMalformedProperties pins that a non-map `properties`
// value is left alone. Replacing it with a built-ins-only map would drop every
// user property and silently disable all attribute validation; Normalize
// reports the malformed shape instead.
func TestInjectBuiltins_KeepsMalformedProperties(t *testing.T) {
	schema := map[string]any{"properties": []any{map[string]any{"name": "priority"}}}
	InjectBuiltins(schema)
	if _, isList := schema["properties"].([]any); !isList {
		t.Fatalf("InjectBuiltins replaced a malformed properties value with %T", schema["properties"])
	}
}
