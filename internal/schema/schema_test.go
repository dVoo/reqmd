package schema

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// validSchema is a valid JSON Schema 2020-12 in YAML map form.
func validSchema() map[string]any {
	return map[string]any{
		"$schema":  "https://json-schema.org/draft/2020-12/schema",
		"$id":      "test-requirements",
		"title":    "Test Requirement Attributes",
		"type":     "object",
		"required": []any{"asil", "maturity", "verify"},
		"properties": map[string]any{
			"asil":            map[string]any{"type": "string", "enum": []any{"QM", "A", "B", "C", "D"}},
			"maturity":        map[string]any{"type": "string", "enum": []any{"Concept", "Prototype", "Production"}},
			"verify":          map[string]any{"type": "string", "enum": []any{"Test", "Analysis", "Inspection"}},
			"owner":           map[string]any{"type": "string"},
			"priority":        map[string]any{"type": "string", "enum": []any{"Low", "Medium", "High"}},
			"safety_relevant": map[string]any{"type": "boolean"},
		},
		"additionalProperties": false,
	}
}

func TestCompile_HappyPath(t *testing.T) {
	schemaRaw := validSchema()
	c, err := Compile(schemaRaw, ".", nil)
	if err != nil {
		t.Fatalf("Compile returned unexpected error: %v", err)
	}
	if c == nil {
		t.Fatal("Compile returned nil Compiled")
	}
}

func TestCompile_BadSchema(t *testing.T) {
	// Passing a scalar string instead of a schema map should fail unmarshaling.
	_, err := Compile("not a schema", ".", nil)
	if err == nil {
		t.Fatal("Compile should have returned an error for a bad schema")
	}
}

func TestValidate_ValidAttrs(t *testing.T) {
	schemaRaw := validSchema()
	c, err := Compile(schemaRaw, ".", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}

	attrs := map[string]any{
		"status":   "approved",
		"asil":     "QM",
		"maturity": "Concept",
		"verify":   "Test",
	}
	if err := c.Validate(attrs); err != nil {
		t.Fatalf("Validate returned unexpected error: %v", err)
	}
}

func TestValidate_MissingRequired(t *testing.T) {
	schemaRaw := validSchema()
	c, err := Compile(schemaRaw, ".", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}

	attrs := map[string]any{
		"status":   "approved",
		"maturity": "Concept",
		"verify":   "Test",
		// "asil" is missing — required by schema
	}
	err = c.Validate(attrs)
	if err == nil {
		t.Fatal("Validate should have returned an error for missing required field")
	}
	if !strings.Contains(err.Error(), "missing property 'asil'") {
		t.Errorf("Validate error should name the missing property; got: %v", err)
	}
}

func TestValidate_WrongEnum(t *testing.T) {
	schemaRaw := validSchema()
	c, err := Compile(schemaRaw, ".", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}

	attrs := map[string]any{
		"status":   "approved",
		"asil":     "ZZZ", // not in the enum
		"maturity": "Concept",
		"verify":   "Test",
	}
	err = c.Validate(attrs)
	if err == nil {
		t.Fatal("Validate should have returned an error for invalid enum value")
	}
}

func TestValidate_NilAttrs(t *testing.T) {
	schemaRaw := validSchema()
	c, err := Compile(schemaRaw, ".", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}

	// Validate(nil) should not panic; the method converts nil to empty map.
	// With required fields missing, it should return a non-nil error.
	err = c.Validate(nil)
	if err == nil {
		t.Fatal("Validate(nil) should return an error (missing required fields)")
	}
}

// The property projection is tested in introspect_test.go: it is read from the
// compiled schema, not from the raw map.

// ---------------------------------------------------------------------------
// Status built-in: extension mechanism (additional-status-values)
// ---------------------------------------------------------------------------

// T8 / T17: additional-status-values accepted and applied to the built-in
// `status` enum. Empty array is a no-op (T17), values extend the enum
// (T8) so the validator accepts them.
func TestCompile_StatusAdditionsAccepted(t *testing.T) {
	schemaRaw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"x-reqmd": map[string]any{
			"additional-status-values": []any{"review"},
		},
	}
	c, err := Compile(schemaRaw, ".", nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if err := c.Validate(map[string]any{"status": "review"}); err != nil {
		t.Errorf("Validate with extension value: %v", err)
	}
	if err := c.Validate(map[string]any{"status": "approved"}); err != nil {
		t.Errorf("Validate with built-in value: %v", err)
	}
	if err := c.Validate(map[string]any{"status": "nope"}); err == nil {
		t.Error("Validate with unknown value: want error, got nil")
	}
}

func TestCompile_StatusAdditionsEmptyIsNoop(t *testing.T) {
	// T17: empty array must not produce a config-error.
	schemaRaw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"x-reqmd": map[string]any{
			"additional-status-values": []any{},
		},
	}
	if _, err := Compile(schemaRaw, ".", nil); err != nil {
		t.Fatalf("empty additions should be a no-op, got: %v", err)
	}
}

// T9: built-in collision rejected as config-error.
func TestCompile_StatusAdditionsRejectsBuiltins(t *testing.T) {
	for _, val := range []string{"draft", "approved", "Draft", "APPROVED"} {
		schemaRaw := map[string]any{
			"$schema": "https://json-schema.org/draft/2020-12/schema",
			"type":    "object",
			"x-reqmd": map[string]any{
				"additional-status-values": []any{val},
			},
		}
		_, err := Compile(schemaRaw, ".", nil)
		if err == nil {
			t.Errorf("addition %q should be rejected as built-in collision", val)
		}
	}
}

// T10: capitalized additions rejected (lowercase-only is config-error).
func TestCompile_StatusAdditionsRejectsCapitalized(t *testing.T) {
	schemaRaw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"x-reqmd": map[string]any{
			"additional-status-values": []any{"Review"},
		},
	}
	_, err := Compile(schemaRaw, ".", nil)
	if err == nil {
		t.Fatal("capitalized addition must be rejected")
	}
	if !strings.Contains(err.Error(), "lowercase") {
		t.Errorf("error must mention 'lowercase', got: %v", err)
	}
	if !strings.Contains(err.Error(), "Review") {
		t.Errorf("error must mention offending value %q, got: %v", "Review", err)
	}
}

// T18: duplicate additions rejected.
func TestCompile_StatusAdditionsRejectsDuplicates(t *testing.T) {
	schemaRaw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"x-reqmd": map[string]any{
			"additional-status-values": []any{"review", "review"},
		},
	}
	_, err := Compile(schemaRaw, ".", nil)
	if err == nil {
		t.Fatal("duplicate additions must be rejected")
	}
	if !strings.Contains(err.Error(), "duplicate") {
		t.Errorf("error must mention 'duplicate', got: %v", err)
	}
}

// T12: user schema with `properties: {status: ...}` triggers the
// built-in redefinition check.
func TestCompile_StatusBuiltInIsInjectedAndRedefinitionRejected(t *testing.T) {
	raw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"status": map[string]any{"type": "string", "enum": []any{"X"}},
		},
	}
	_, err := Compile(raw, ".", nil)
	if err == nil {
		t.Fatal("Compile must reject user-defined properties.status")
	}
	if !strings.Contains(err.Error(), "status") {
		t.Errorf("error must mention 'status', got: %v", err)
	}
}

// T15: schemas with `additionalProperties: false` (e.g. 00-aspice,
// 01-stakeholder) must still accept the new built-in `status` attribute.
// The built-in is injected before the additionalProperties check runs,
// so it's not flagged as an "additional" property.
func TestCompile_AdditionalPropertiesFalseAcceptsBuiltInStatus(t *testing.T) {
	raw := map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"asil": map[string]any{"type": "string", "enum": []any{"QM", "A", "B"}},
		},
		"required": []any{"asil"},
	}
	c, err := Compile(raw, ".", nil)
	if err != nil {
		t.Fatalf("Compile with additionalProperties: false: %v", err)
	}
	// Built-in status must validate.
	attrs := map[string]any{
		"asil":   "QM",
		"status": "approved",
	}
	if err := c.Validate(attrs); err != nil {
		t.Errorf("Validate with built-in status: %v", err)
	}
	// Capitalized status (old-style) must be rejected by the enum.
	bad := map[string]any{
		"asil":   "QM",
		"status": "Draft",
	}
	if err := c.Validate(bad); err == nil {
		t.Error("Validate with capitalized status: want error, got nil")
	}
}

// ---------------------------------------------------------------------------
// x-reqmd.requires-trace-from document default
// ---------------------------------------------------------------------------

func compileWithRTF(t *testing.T, rtf any) error {
	t.Helper()
	raw := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"x-reqmd": map[string]any{"requires-trace-from": rtf},
	}
	_, err := Compile(raw, ".", nil)
	return err
}

func TestCompile_RequiresTraceFromDefaultAccepted(t *testing.T) {
	for name, rtf := range map[string]any{
		"array":  []any{"software", "tests"},
		"scalar": "software",
		"empty":  []any{},
	} {
		if err := compileWithRTF(t, rtf); err != nil {
			t.Errorf("%s: Compile should accept %v as a document default: %v", name, rtf, err)
		}
	}
}

func TestCompile_RequiresTraceFromDefaultRejected(t *testing.T) {
	cases := map[string]struct {
		rtf     any
		wantErr string
	}{
		"not-a-list-or-string": {42, "must be an array of strings"},
		"non-string-entry":     {[]any{"software", 7}, "every entry must be a string"},
		"uppercase-token":      {[]any{"System"}, "invalid token \"System\""},
		"invalid-char-token":   {[]any{"software req"}, "invalid token"},
		"path-token":           {[]any{"../software"}, "path-based links are not supported; use a document-id or document type token"},
		"slash-token":          {[]any{"software/tests"}, "path-based links are not supported"},
		"dot-prefix-token":     {[]any{".hidden"}, "path-based links are not supported"},
		"backslash-token":      {[]any{"software\\tests"}, "path-based links are not supported"},
		"dotdot-token":         {[]any{"soft..ware"}, "path-based links are not supported"},
		"empty-token":          {[]any{""}, "empty/whitespace-only token"},
		"duplicate-token":      {[]any{"software", "software"}, "duplicate token \"software\""},
	}
	for name, tc := range cases {
		err := compileWithRTF(t, tc.rtf)
		if err == nil {
			t.Errorf("%s: Compile should reject %v, got nil", name, tc.rtf)
			continue
		}
		if !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%s: error should contain %q, got: %v", name, tc.wantErr, err)
		}
	}
}

func TestParseXReqmd_RequiresTraceFromScalarNormalized(t *testing.T) {
	raw := map[string]any{"x-reqmd": map[string]any{"requires-trace-from": "system"}}
	xr, _, err := ParseXReqmd(raw, "test")
	if err != nil {
		t.Fatalf("ParseXReqmd: %v", err)
	}
	if len(xr.RequiresTraceFrom) != 1 || xr.RequiresTraceFrom[0] != "system" {
		t.Errorf("scalar default should be normalized to [system], got %v", xr.RequiresTraceFrom)
	}
}

func TestParseXReqmd_RequiresTraceFromEmptyStaysDistinct(t *testing.T) {
	raw := map[string]any{"x-reqmd": map[string]any{"requires-trace-from": []any{}}}
	xr, _, err := ParseXReqmd(raw, "test")
	if err != nil {
		t.Fatalf("ParseXReqmd: %v", err)
	}
	if xr.RequiresTraceFrom == nil {
		t.Error("explicit empty default must round-trip as a non-nil empty slice (opt-out), got nil")
	}
	if len(xr.RequiresTraceFrom) != 0 {
		t.Errorf("empty default should have no tokens, got %v", xr.RequiresTraceFrom)
	}
}

func TestParseXReqmd_RequiresTraceFromAbsentIsNil(t *testing.T) {
	raw := map[string]any{"x-reqmd": map[string]any{"type": "system-requirements"}}
	xr, _, err := ParseXReqmd(raw, "test")
	if err != nil {
		t.Fatalf("ParseXReqmd: %v", err)
	}
	if xr.RequiresTraceFrom != nil {
		t.Errorf("absent default must stay nil, got %v", xr.RequiresTraceFrom)
	}
}

func TestParseXReqmd_MalformedBlockIsAnError(t *testing.T) {
	// A malformed x-reqmd block must be reported, never silently dropped: a
	// dropped block loses document-id, type, id-prefix and every other
	// declaration with it.
	raw := map[string]any{
		"x-reqmd": map[string]any{
			"requires-trace-from": 42,
			"type":                "system-requirements",
			"document-id":         "system",
		},
	}
	if _, _, err := ParseXReqmd(raw, "test"); err == nil {
		t.Fatal("ParseXReqmd must reject a malformed x-reqmd block")
	}
}

func TestParseXReqmd_AbsentBlockIsNil(t *testing.T) {
	xr, additions, err := ParseXReqmd(map[string]any{"$id": "x"}, "test")
	if err != nil {
		t.Fatalf("ParseXReqmd: %v", err)
	}
	if xr != nil || additions != nil {
		t.Errorf("absent block should decode to nil, got %+v %v", xr, additions)
	}
}

// ---------------------------------------------------------------------------
// CS-01: an invalid JSON Schema must fail compilation, never validate nothing
// ---------------------------------------------------------------------------

// TestCompile_RejectsMalformedKeywordShapes pins that a keyword whose value
// has the wrong JSON type stops the schema from compiling. Each case used to
// compile: Normalize type-asserted the keyword, dropped it, and InjectBuiltins
// replaced a malformed `properties` with a built-ins-only map, so attributes
// nothing declared validated clean (a typo silently disabled validation).
func TestCompile_RejectsMalformedKeywordShapes(t *testing.T) {
	cases := map[string]struct {
		schema  map[string]any
		wantErr string
	}{
		"properties-as-list": {
			map[string]any{"properties": []any{map[string]any{"name": "priority", "type": "string"}}},
			"properties must be an object, got an array",
		},
		"properties-as-string": {
			map[string]any{"properties": "priority"},
			"properties must be an object, got a string",
		},
		"properties-as-null": {
			map[string]any{"properties": nil},
			"properties must be an object, got null",
		},
		"patternProperties-as-list": {
			map[string]any{"patternProperties": []any{}},
			"patternProperties must be an object, got an array",
		},
		"required-as-string": {
			map[string]any{"required": "asil"},
			"required must be an array of strings, got a string",
		},
		"required-with-number": {
			map[string]any{"required": []any{"asil", 7}},
			"required must be an array of strings, got an array containing a number",
		},
		"enum-as-string": {
			map[string]any{"enum": "QM"},
			"enum must be an array, got a string",
		},
		"type-as-number": {
			map[string]any{"type": 42},
			"type must be a string or an array of strings, got a number",
		},
		"type-array-with-number": {
			map[string]any{"type": []any{"object", 42}},
			"type must be a string or an array of strings, got an array containing a number",
		},
		"items-as-string": {
			map[string]any{"items": "string"},
			"items must be a boolean or an object, got a string",
		},
		"additionalProperties-as-string": {
			map[string]any{"additionalProperties": "false"},
			"additionalProperties must be a boolean or an object, got a string",
		},
		"schema-as-number": {
			map[string]any{"$schema": 2020},
			"$schema must be a string, got a number",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			raw := map[string]any{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object"}
			for k, v := range tc.schema {
				raw[k] = v
			}
			_, err := Normalize(raw)
			if err == nil {
				t.Fatalf("Normalize accepted a malformed keyword: %v", tc.schema)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Normalize error = %q, want it to contain %q", err, tc.wantErr)
			}
			// The compile path must reject it too: a Compiled that validates
			// nothing is worse than no schema at all.
			if _, err := Compile(raw, ".", nil); err == nil {
				t.Fatal("Compile accepted a malformed keyword")
			}
		})
	}
}

// TestCompile_MalformedPropertiesStillValidatesNothing is the behaviour the
// shape check exists to prevent: with a list-valued `properties`, the tree
// used to report every attribute - including undeclared ones - as valid.
func TestCompile_MalformedPropertiesStillValidatesNothing(t *testing.T) {
	raw := map[string]any{
		"$schema":    "https://json-schema.org/draft/2020-12/schema",
		"type":       "object",
		"properties": []any{map[string]any{"name": "priority", "type": "string"}},
	}
	c, err := Compile(raw, ".", nil)
	if err == nil {
		t.Fatalf("Compile returned a schema that validates nothing: %+v", c)
	}
}

// TestCompile_UnsupportedSchemaVersionRejected pins that a $schema outside
// Draft 2020-12 fails compilation. Validating against the wrong dialect would
// accept schemas whose keywords mean something else, so it is a schema error
// (exit 2), never a per-requirement finding.
func TestCompile_UnsupportedSchemaVersionRejected(t *testing.T) {
	for _, version := range []string{
		"urn:not-json-schema",
		"https://example.com/my-meta-schema",
		"https://json-schema.org/draft-04/schema",
		"https://json-schema.org/draft-06/schema",
		"https://json-schema.org/draft-07/schema",
		"https://json-schema.org/draft-07/schema#",
		"http://json-schema.org/draft-07/schema",
		"https://json-schema.org/draft/2019-09/schema",
		"http://json-schema.org/draft/2020-12/schema",
	} {
		raw := map[string]any{"$schema": version, "type": "object"}
		_, err := Compile(raw, ".", nil)
		if err == nil {
			t.Errorf("Compile accepted unsupported $schema %q", version)
			continue
		}
		if !strings.Contains(err.Error(), "unsupported $schema") ||
			!strings.Contains(err.Error(), "reqmd requires JSON Schema Draft 2020-12") {
			t.Errorf("$schema %q: error = %q, want an 'unsupported $schema' error naming Draft 2020-12", version, err)
		}
	}
}

// TestCompile_SchemaVersionAcceptance pins the accepted spellings: the exact
// 2020-12 URI with an optional trailing '#', and an absent or empty $schema,
// which means 2020-12 as well. Each compiles with validation live, so a
// canonicalisation regression cannot pass silently.
func TestCompile_SchemaVersionAcceptance(t *testing.T) {
	cases := map[string]func(map[string]any){
		"exact":        func(m map[string]any) { m["$schema"] = Draft2020Schema },
		"exact with #": func(m map[string]any) { m["$schema"] = Draft2020Schema + "#" },
		"empty":        func(m map[string]any) { m["$schema"] = "" },
		"omitted":      func(m map[string]any) { delete(m, "$schema") },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			raw := map[string]any{
				"type": "object",
				"properties": map[string]any{
					"asil": map[string]any{"type": "string", "enum": []any{"QM", "A"}},
				},
				"additionalProperties": false,
			}
			mutate(raw)
			c, err := Compile(raw, ".", nil)
			if err != nil {
				t.Fatalf("Compile: %v", err)
			}
			if err := c.Validate(map[string]any{"asil": "QM"}); err != nil {
				t.Errorf("Validate(valid attrs): %v", err)
			}
			if err := c.Validate(map[string]any{"asil": "QM", "whoKnows": 42}); err == nil {
				t.Error("undeclared attribute validated clean, schema is not in force")
			}
		})
	}
}

// TestCompile_UnresolvedRelativeRef pins that a $ref to a file that is not
// there fails compilation and names the missing target. A document is validated
// against its own schema.yaml plus the files it references, so a typo in a
// neighbour must not compile to a silently unvalidated attribute.
func TestCompile_UnresolvedRelativeRef(t *testing.T) {
	raw := map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"properties": map[string]any{
			"v": map[string]any{"$ref": "neighbour.yaml#/$defs/x"},
		},
	}
	_, err := Compile(raw, t.TempDir(), nil)
	if err == nil || !strings.Contains(err.Error(), "neighbour.yaml") {
		t.Fatalf("Compile error = %v, want it to name the unresolved neighbour.yaml", err)
	}
}

func TestValidate_FormatAssertions(t *testing.T) {
	raw := map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"properties": map[string]any{
			"when":  map[string]any{"type": "string", "format": "date"},
			"site":  map[string]any{"type": "string", "format": "uri"},
			"owner": map[string]any{"type": "string", "format": "email"},
		},
	}
	c, err := Compile(raw, ".", nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	// A 2020-12 schema asserts formats only because reqmd turns assertions on;
	// without it "format" would be an inert annotation and a typo like
	// 2021-02-30 would validate clean.
	good := map[string]any{"when": "2021-02-01", "site": "https://reqmd.dev", "owner": "dev@reqmd.dev"}
	if err := c.Validate(good); err != nil {
		t.Errorf("valid formats rejected: %v", err)
	}
	bad := []struct {
		name  string
		attrs map[string]any
		want  string
	}{
		{"date", map[string]any{"when": "2021-02-30"}, "when: "},
		{"uri", map[string]any{"site": "not a uri"}, "site: "},
		{"email", map[string]any{"owner": "nope"}, "owner: "},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			err := c.Validate(tc.attrs)
			if err == nil {
				t.Fatalf("Validate accepted %#v", tc.attrs)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to name the attribute (%q)", err, tc.want)
			}
		})
	}
}

// TestCompile_YAMLOnlyValues pins the schema side of Normalize: an unquoted
// date becomes the same RFC 3339 string the parser gives the same literal in a
// reqmd block, and a non-finite number is a schema error (it cannot be encoded
// as JSON).
func TestCompile_YAMLOnlyValues(t *testing.T) {
	date := time.Date(2021, 2, 1, 0, 0, 0, 0, time.UTC)
	raw := map[string]any{
		"$schema":    Draft2020Schema,
		"type":       "object",
		"properties": map[string]any{"when": map[string]any{"enum": []any{date}}},
	}
	c, err := Compile(raw, ".", nil)
	if err != nil {
		t.Fatalf("Compile with an unquoted YAML date: %v", err)
	}
	if err := c.Validate(map[string]any{"when": date.Format(time.RFC3339Nano)}); err != nil {
		t.Errorf("the same date as a string should match: %v", err)
	}

	for name, value := range map[string]float64{"NaN": math.NaN(), "+Inf": math.Inf(1), "-Inf": math.Inf(-1)} {
		t.Run(name, func(t *testing.T) {
			raw := map[string]any{
				"$schema":    Draft2020Schema,
				"type":       "object",
				"properties": map[string]any{"v": map[string]any{"type": "number", "maximum": value}},
			}
			if _, err := Compile(raw, ".", nil); err == nil || !strings.Contains(err.Error(), "not a JSON number") {
				t.Fatalf("Compile error = %v, want a 'not a JSON number' error", err)
			}
		})
	}
}

// TestValidate_YAMLOnlyValues pins the attribute side: a NaN attribute is
// reported, never a panic from the validator's rational comparison, and a map
// with non-string keys is named instead of silently dropped.
func TestValidate_YAMLOnlyValues(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema":    Draft2020Schema,
		"type":       "object",
		"properties": map[string]any{"v": map[string]any{"type": "number"}},
	}, ".", nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	for name, attrs := range map[string]map[string]any{
		"NaN":                 {"v": math.NaN()},
		"+Inf":                {"v": math.Inf(1)},
		"nested NaN":          {"v": []any{1, math.NaN()}},
		"non-string map keys": {"v": map[int]any{1: 2}},
		"non-JSON Go value":   {"v": struct{ A int }{1}},
	} {
		t.Run(name, func(t *testing.T) {
			if err := c.Validate(attrs); err == nil {
				t.Fatalf("Validate accepted %#v", attrs)
			}
		})
	}
}

// TestCompile_SpecialCharactersInDirectoryName pins the file:// base URI: a
// directory name is user data, so '#', '%', '?' or a newline in it must stay a
// path segment. Building the URI by string concatenation made every tree in
// such a directory uncheckable ("must not have a fragment" / invalid escape).
func TestCompile_SpecialCharactersInDirectoryName(t *testing.T) {
	for _, name := range []string{"a#b", "a%b", "a?b", "a b", "a&b", "a\nb"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), name)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatalf("MkdirAll: %v", err)
			}
			raw := map[string]any{
				"$schema":              "https://json-schema.org/draft/2020-12/schema",
				"$id":                  "special",
				"type":                 "object",
				"properties":           map[string]any{"owner": map[string]any{"type": "string"}},
				"additionalProperties": false,
			}
			c, err := Compile(raw, dir, nil)
			if err != nil {
				t.Fatalf("Compile in directory %q: %v", name, err)
			}
			if err := c.Validate(map[string]any{"owner": "team"}); err != nil {
				t.Errorf("Validate: %v", err)
			}
		})
	}
}

// TestCompile_PropertyLimit pins the guard in front of the compiler's quadratic
// queue: an absurd property count fails fast with a message naming both numbers
// instead of compiling for minutes, while a large-but-sane schema still compiles.
func TestCompile_PropertyLimit(t *testing.T) {
	withProps := func(n int) any {
		props := make(map[string]any, n)
		for i := range n {
			props[fmt.Sprintf("p%d", i)] = map[string]any{"type": "string"}
		}
		return map[string]any{"type": "object", "properties": props}
	}

	_, err := Compile(withProps(maxSchemaProperties+1), ".", nil)
	if err == nil {
		t.Fatal("Compile accepted a schema past the property limit")
	}
	for _, want := range []string{fmt.Sprintf("%d", maxSchemaProperties+1), fmt.Sprintf("%d", maxSchemaProperties)} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}

	if _, err := Compile(withProps(2_000), ".", nil); err != nil {
		t.Errorf("a 2000-property schema must still compile: %v", err)
	}
}
