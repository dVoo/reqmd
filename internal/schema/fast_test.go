package schema

import (
	"encoding/json"
	"math"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

// fastTestSchema exercises every keyword the fast path models: required,
// additionalProperties: false, scalar types, enum, const, pattern, string and
// array bounds, numeric bounds and items.
func fastTestSchema() map[string]any {
	return map[string]any{
		"$schema": Draft2020Schema,
		"$id":     "fast-parity",
		"title":   "Fast parity",
		"type":    "object",
		"required": []any{
			"req",
		},
		"properties": map[string]any{
			"req":  map[string]any{"type": "string", "enum": []any{"Critical", "High"}},
			"s":    map[string]any{"type": "string", "minLength": 2, "maxLength": 4, "pattern": "^[a-z]+$"},
			"rune": map[string]any{"type": "string", "minLength": 2, "maxLength": 3},
			"i":    map[string]any{"type": "integer", "minimum": 1, "maximum": 10},
			"prec": map[string]any{"type": "integer", "minimum": 9007199254740994},
			"cap":  map[string]any{"type": "integer", "maximum": 9007199254740992},
			"n":    map[string]any{"type": "number", "exclusiveMinimum": 0, "exclusiveMaximum": 2.5},
			"wide": map[string]any{"type": "number", "minimum": -1, "maximum": 1},
			"ni":   map[string]any{"enum": []any{1, 2.5, -3}},
			"b":    map[string]any{"type": "boolean", "const": true},
			"a":    map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": []any{"x", "y"}}, "minItems": 1, "maxItems": 3},
			"z":    map[string]any{"type": "null"},
			"u":    map[string]any{},
		},
		"additionalProperties": false,
		"x-reqmd":              map[string]any{"document-id": "fast", "level": "fast", "id-prefix": "FAST-"},
	}
}

// compileFast compiles a schema and fails when it is not fast-path eligible,
// so a parity test can never pass vacuously on the library's behalf.
func compileFast(t *testing.T, raw map[string]any) *Compiled {
	t.Helper()
	c, err := Compile(raw, ".", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	if c.fast == nil {
		t.Fatal("schema is not fast-path eligible; the parity test would prove nothing")
	}
	return c
}

// verdicts runs both engines on the instance Validate would hand them. A value
// Normalize rejects never reaches either, so both reject it.
func verdicts(c *Compiled, attrs map[string]any) (fast, lib bool) {
	norm, err := normalizeAttrs(attrs)
	if err != nil {
		return false, false
	}
	return c.fast.accept(norm), c.sch.Validate(norm) == nil
}

// assertParity asserts the fast path agrees with the library, and optionally
// that both reach want (so a case cannot pass because both sides said no).
func assertParity(t *testing.T, c *Compiled, attrs map[string]any, want *bool) {
	t.Helper()
	fast, lib := verdicts(c, attrs)
	if fast != lib {
		t.Errorf("parity violation: attrs=%#v fast.accept=%v library=%v", attrs, fast, lib)
	}
	if want != nil && lib != *want {
		t.Errorf("case is not meaningful: attrs=%#v library=%v want=%v", attrs, lib, *want)
	}
}

// TestFastValidatorParityCases is the single-case rule matrix: every rule the
// fast path implements, with a valid twin and an invalid twin.
func TestFastValidatorParityCases(t *testing.T) {
	c := compileFast(t, fastTestSchema())

	cases := []struct {
		name  string
		attrs map[string]any
		want  bool
	}{
		{"required present", map[string]any{"req": "High"}, true},
		{"required missing", map[string]any{}, false},
		{"required null", map[string]any{"req": nil}, false},
		{"required unknown key", map[string]any{"req": "High", "nope": 1}, false},
		{"enum hit", map[string]any{"req": "High"}, true},
		{"enum miss", map[string]any{"req": "Low"}, false},
		{"enum wrong type", map[string]any{"req": 1}, false},

		{"integer int", map[string]any{"req": "High", "i": 5}, true},
		{"integer int64", map[string]any{"req": "High", "i": int64(5)}, true},
		{"integer uint64", map[string]any{"req": "High", "i": uint64(5)}, true},
		{"integer whole float", map[string]any{"req": "High", "i": 2.0}, true},
		{"integer fractional float", map[string]any{"req": "High", "i": 1.5}, false},
		{"integer string", map[string]any{"req": "High", "i": "5"}, false},
		{"integer null", map[string]any{"req": "High", "i": nil}, false},
		{"integer below minimum", map[string]any{"req": "High", "i": 0}, false},
		{"integer above maximum", map[string]any{"req": "High", "i": 11}, false},
		{"integer at bounds", map[string]any{"req": "High", "i": 10}, true},

		{"precision exact int", map[string]any{"req": "High", "prec": int64(9007199254740994)}, true},
		{"precision float twin", map[string]any{"req": "High", "prec": 9007199254740994.0}, true},
		{"precision just below", map[string]any{"req": "High", "prec": int64(9007199254740993)}, false},
		{"precision below by one", map[string]any{"req": "High", "prec": int64(9007199254740992)}, false},
		{"precision cap", map[string]any{"req": "High", "cap": int64(9007199254740992)}, true},
		{"precision cap over", map[string]any{"req": "High", "cap": int64(9007199254740993)}, false},
		{"precision uint64", map[string]any{"req": "High", "cap": uint64(math.MaxUint64)}, false},

		{"exclusive minimum", map[string]any{"req": "High", "n": 0}, false},
		{"exclusive minimum inside", map[string]any{"req": "High", "n": 0.0001}, true},
		{"exclusive maximum", map[string]any{"req": "High", "n": 2.5}, false},
		{"exclusive maximum inside", map[string]any{"req": "High", "n": 2.49}, true},
		{"number as integer type", map[string]any{"req": "High", "n": 1}, true},

		{"string keywords ok", map[string]any{"req": "High", "s": "abc"}, true},
		{"string pattern miss", map[string]any{"req": "High", "s": "ab1"}, false},
		{"string too short", map[string]any{"req": "High", "s": "a"}, false},
		{"string too long", map[string]any{"req": "High", "s": "abcdef"}, false},
		{"string runes accepted", map[string]any{"req": "High", "rune": "日本語"}, true},
		{"string runes two", map[string]any{"req": "High", "rune": "日本"}, true},
		{"string runes too long", map[string]any{"req": "High", "rune": "日本語x"}, false},
		{"string runes too short", map[string]any{"req": "High", "rune": "日"}, false},

		{"numeric enum int", map[string]any{"req": "High", "ni": 1}, true},
		{"numeric enum float twin", map[string]any{"req": "High", "ni": 1.0}, true},
		{"numeric enum int64", map[string]any{"req": "High", "ni": int64(1)}, true},
		{"numeric enum uint64", map[string]any{"req": "High", "ni": uint64(1)}, true},
		{"numeric enum fractional", map[string]any{"req": "High", "ni": 2.5}, true},
		{"numeric enum negative float", map[string]any{"req": "High", "ni": -3.0}, true},
		{"numeric enum string twin", map[string]any{"req": "High", "ni": "1"}, false},
		{"numeric enum miss", map[string]any{"req": "High", "ni": 3}, false},
		{"numeric enum bool", map[string]any{"req": "High", "ni": true}, false},

		{"const hit", map[string]any{"req": "High", "b": true}, true},
		{"const miss", map[string]any{"req": "High", "b": false}, false},
		{"const wrong type", map[string]any{"req": "High", "b": "true"}, false},

		{"array ok", map[string]any{"req": "High", "a": []any{"x"}}, true},
		{"array two", map[string]any{"req": "High", "a": []any{"x", "y", "x"}}, true},
		{"array empty", map[string]any{"req": "High", "a": []any{}}, false},
		{"array too long", map[string]any{"req": "High", "a": []any{"x", "y", "x", "y"}}, false},
		{"array bad item type", map[string]any{"req": "High", "a": []any{1}}, false},
		{"array bad item enum", map[string]any{"req": "High", "a": []any{"x", "q"}}, false},
		{"array nil item", map[string]any{"req": "High", "a": []any{nil}}, false},
		{"array []string", map[string]any{"req": "High", "a": []string{"x", "y"}}, true},
		{"array nil []string", map[string]any{"req": "High", "a": []string(nil)}, false},

		{"null ok", map[string]any{"req": "High", "z": nil}, true},
		{"null wrong", map[string]any{"req": "High", "z": "x"}, false},
		{"empty subschema anything", map[string]any{"req": "High", "u": map[string]any{"k": 1}}, true},
		{"empty subschema array", map[string]any{"req": "High", "u": []any{1, nil}}, true},

		{"builtin status ok", map[string]any{"req": "High", "status": "approved"}, true},
		{"builtin status bad", map[string]any{"req": "High", "status": "Approved"}, false},
		{"builtin trace ok", map[string]any{"req": "High", "trace": []any{"UP-001", "up/UP-002~3"}}, true},
		{"builtin trace bad", map[string]any{"req": "High", "trace": []any{"nope"}}, false},
		{"builtin version ok", map[string]any{"req": "High", "version": 2}, true},
		{"builtin version bad", map[string]any{"req": "High", "version": "2"}, false},
		{"builtin disposition bad", map[string]any{"req": "High", "disposition": "maybe"}, false},

		// A non-finite number is not JSON: the library rejects it as an invalid
		// value (its rational comparison would panic), and Normalize rejects it
		// before either engine runs.
		{"nan in number range", map[string]any{"req": "High", "wide": math.NaN()}, false},
		{"nan fails integer type", map[string]any{"req": "High", "i": math.NaN()}, false},
		{"inf in number range", map[string]any{"req": "High", "wide": math.Inf(1)}, false},
		{"-inf in number range", map[string]any{"req": "High", "wide": math.Inf(-1)}, false},

		// Kinds outside the JSON value set are rejected, not silently dropped.
		{"struct value", map[string]any{"req": "High", "u": struct{}{}}, false},
		{"json.Number value", map[string]any{"req": "High", "u": json.Number("1")}, false},
		{"map with non-string keys", map[string]any{"req": "High", "u": map[int]any{1: 2}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertParity(t, c, tc.attrs, &tc.want)
		})
	}
}

// TestFastValidatorErrorCorpus is the rule matrix of the *rejected* requirement
// shapes a spec tree produces: one case per rule the fast path must also reject
// (missing required, bad enum, wrong type, bounds, pattern, undeclared
// attribute, array bounds and item type, bad status, float-for-integer) plus the
// twins that must still pass.
func TestFastValidatorErrorCorpus(t *testing.T) {
	raw := map[string]any{
		"$schema": Draft2020Schema,
		"$id":     "err-corpus",
		"title":   "Error Corpus",
		"type":    "object",
		"required": []any{
			"priority",
		},
		"properties": map[string]any{
			"priority": map[string]any{"type": "string", "enum": []any{"Critical", "High", "Medium"}},
			"weight":   map[string]any{"type": "integer", "minimum": 1, "maximum": 10},
			"code":     map[string]any{"type": "string", "pattern": "^[A-Z]{2}[0-9]+$"},
			"tags":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "minItems": 1},
		},
		"additionalProperties": false,
		"x-reqmd": map[string]any{
			"level": "error-corpus", "document-id": "err", "id-prefix": "ERR-",
			"additional-status-values": []any{"review"},
		},
	}
	c := compileFast(t, raw)

	cases := []struct {
		name  string // ERR-0NN: the case ids of the reject matrix below
		attrs map[string]any
		want  bool
	}{
		{"ERR-001 valid", map[string]any{"priority": "Critical", "weight": 5, "code": "AB12", "tags": []any{"x", "y"}, "status": "review"}, true},
		{"ERR-002 missing required", map[string]any{"weight": 3}, false},
		{"ERR-003 bad enum", map[string]any{"priority": "Urgent"}, false},
		{"ERR-004 wrong type", map[string]any{"priority": "High", "weight": "heavy"}, false},
		{"ERR-005 below minimum", map[string]any{"priority": "High", "weight": 0}, false},
		{"ERR-006 above maximum", map[string]any{"priority": "High", "weight": 11}, false},
		{"ERR-007 pattern mismatch", map[string]any{"priority": "High", "code": "ab12"}, false},
		{"ERR-008 additional property", map[string]any{"priority": "High", "unknown_attr": 1}, false},
		{"ERR-009 empty array", map[string]any{"priority": "High", "tags": []any{}}, false},
		{"ERR-010 bad status", map[string]any{"priority": "High", "status": "Bogus"}, false},
		{"ERR-011 float for integer", map[string]any{"priority": "High", "weight": 1.5}, false},
		{"ERR-012 whole float", map[string]any{"priority": "High", "weight": 2.0}, true},
		{"ERR-013 null required", map[string]any{"priority": nil}, false},
		{"ERR-014 array item type", map[string]any{"priority": "High", "tags": []any{1, 2}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertParity(t, c, tc.attrs, &tc.want)
		})
	}

	// The hint path stays: a rejected status still gets it.
	err := c.Validate(map[string]any{"priority": "High", "status": "Bogus"})
	if err == nil || !strings.Contains(err.Error(), "hint: did you mean") {
		t.Fatalf("Validate should keep the status hint, got %v", err)
	}
}

// randomAttrs builds one attribute map from the schema's property names plus
// unknown keys, with values spanning the Go types YAML and callers produce.
func randomAttrs(r *rand.Rand, keys []string) map[string]any {
	values := []any{
		nil, true, false,
		"", "x", "y", "abc", "ab1", "Critical", "High", "Low", "日本語", "a",
		0, 1, 2, 5, 10, 11, -7,
		int64(0), int64(1), int64(9007199254740993), int64(math.MaxInt64), int64(math.MinInt64),
		uint64(1), uint64(9223372036854775809), uint64(math.MaxUint64),
		0.0, 1.0, 1.5, 2.0, 2.5, -3.0, 9007199254740992.0, 1e300, -1e300,
		math.NaN(), math.Inf(1), math.Inf(-1),
		[]any{}, []any{"x"}, []any{"x", "y"}, []any{"x", "y", "x", "y"}, []any{1}, []any{nil},
		[]string{}, []string{"x"}, []string(nil),
		map[string]any{}, map[string]any{"k": 1},
		json.Number("1"), struct{ A int }{1},
	}
	attrs := make(map[string]any, 3)
	for range 1 + r.Intn(3) {
		key := keys[r.Intn(len(keys))]
		attrs[key] = values[r.Intn(len(values))]
	}
	return attrs
}

// TestFastValidatorRandomParity is the differential test: 20k random attribute
// maps must agree with the library on every one.
func TestFastValidatorRandomParity(t *testing.T) {
	c := compileFast(t, fastTestSchema())
	keys := make([]string, 0, len(c.fast.props)+3)
	for k := range fastTestSchema()["properties"].(map[string]any) {
		keys = append(keys, k)
	}
	keys = append(keys, "req", "nope", "also_nope")
	// Map iteration order is random, and the sample sequence is keyed by this
	// slice: without sorting, a fixed seed still produced a different workload
	// every run and the test failed roughly one run in eight.
	slices.Sort(keys)

	r := rand.New(rand.NewSource(20260101))
	for i := range 20000 {
		attrs := randomAttrs(r, keys)
		got, lib := verdicts(c, attrs)
		if got != lib {
			t.Fatalf("parity violation #%d: attrs=%#v fast=%v library=%v", i, attrs, got, lib)
		}
	}
}

// TestFastValidatorRandomParityNumericFuzz hunts the exact-comparison edge
// cases: bounds and integer values clustered around 2^53 and 2^63, where a
// float64 round-trip would disagree with the library's rationals.
func TestFastValidatorRandomParityNumericFuzz(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	bounds := []float64{0, 1, -1, 2, 9007199254740992, 9007199254740994, math.Pow(2, 63), -math.Pow(2, 63), math.Pow(2, 64) / 2, 1e300, -1e300, 2.5, 0.5}
	for range 2000 {
		bound := bounds[r.Intn(len(bounds))]
		c, err := Compile(map[string]any{
			"$schema": Draft2020Schema, "type": "object",
			"properties": map[string]any{
				"v": map[string]any{"type": "integer", "minimum": bound, "maximum": bound},
			},
		}, ".", nil)
		if err != nil {
			t.Fatalf("Compile failed: %v", err)
		}
		if c.fast == nil {
			t.Fatalf("bound %v disqualified the schema", bound)
		}
		var attrs map[string]any
		switch r.Intn(4) {
		case 0:
			attrs = map[string]any{"v": r.Int63()}
		case 1:
			attrs = map[string]any{"v": r.Uint64()}
		case 2:
			attrs = map[string]any{"v": (r.Float64() - 0.5) * bound * 2}
		default:
			attrs = map[string]any{"v": bound}
		}
		got, want := verdicts(c, attrs)
		if got != want {
			t.Fatalf("parity violation: bound=%v value=%#v fast=%v library=%v", bound, attrs["v"], got, want)
		}
	}
}

// TestFastValidatorEligibility asserts the disqualification rules: a schema
// using a keyword outside the whitelist must fall back to the library
// entirely.
func TestFastValidatorEligibility(t *testing.T) {
	base := func() map[string]any {
		return map[string]any{
			"$schema": Draft2020Schema,
			"type":    "object",
			"properties": map[string]any{
				"v": map[string]any{"type": "string"},
			},
		}
	}
	cases := []struct {
		name       string
		mutate     func(map[string]any)
		fast       bool
		compileErr bool // the shape cannot even be compiled
	}{
		{"plain", func(map[string]any) {}, true, false},
		{"additionalProperties true", func(m map[string]any) { m["additionalProperties"] = true }, true, false},
		{"additionalProperties false", func(m map[string]any) { m["additionalProperties"] = false }, true, false},
		{"root without type", func(m map[string]any) { delete(m, "type") }, false, false},
		{"default", func(m map[string]any) {
			m["default"] = map[string]any{"v": "x"}
			m["properties"] = map[string]any{"v": map[string]any{"type": "string", "default": "x"}}
		}, true, false},
		{"property named format", func(m map[string]any) {
			m["properties"] = map[string]any{"format": map[string]any{"type": "string"}}
		}, true, false},
		{"additionalProperties empty schema", func(m map[string]any) {
			m["additionalProperties"] = map[string]any{}
		}, true, false},
		{"allOf", func(m map[string]any) { m["allOf"] = []any{map[string]any{"type": "object"}} }, false, false},
		{"anyOf", func(m map[string]any) { m["anyOf"] = []any{map[string]any{"type": "object"}} }, false, false},
		{"oneOf", func(m map[string]any) { m["oneOf"] = []any{map[string]any{"type": "object"}} }, false, false},
		{"not", func(m map[string]any) { m["not"] = map[string]any{"required": []any{"v"}} }, false, false},
		{"if", func(m map[string]any) { m["if"] = map[string]any{"required": []any{"v"}} }, false, false},
		{"if/then/else", func(m map[string]any) {
			m["if"] = map[string]any{"required": []any{"v"}}
			m["then"] = map[string]any{"required": []any{"v"}}
			m["else"] = map[string]any{"required": []any{"v"}}
		}, false, false},
		{"minProperties", func(m map[string]any) { m["minProperties"] = 1 }, false, false},
		{"propertyNames", func(m map[string]any) { m["propertyNames"] = map[string]any{"pattern": "^v$"} }, false, false},
		{"patternProperties", func(m map[string]any) { m["patternProperties"] = map[string]any{"^v$": map[string]any{}} }, false, false},
		{"unevaluatedProperties", func(m map[string]any) { m["unevaluatedProperties"] = false }, false, false},
		{"additionalProperties subschema", func(m map[string]any) {
			m["additionalProperties"] = map[string]any{"type": "string"}
		}, false, false},
		{"type array", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"type": []any{"string", "null"}}}
		}, false, false},
		{"property type object", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"type": "object"}}
		}, false, false},
		{"format", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"type": "string", "format": "date"}}
		}, false, false},
		{"format with a name the library does not know", func(m map[string]any) {
			// The compiler leaves Format nil for an unknown name, so only the
			// `format` key scan can keep this out of the fast path.
			m["properties"] = map[string]any{"v": map[string]any{"type": "string", "format": "reqmd-no-such-format"}}
		}, false, false},
		{"uniqueItems", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"type": "array", "uniqueItems": true}}
		}, false, false},
		{"contains", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"type": "array", "contains": map[string]any{"type": "string"}}}
		}, false, false},
		{"prefixItems", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"type": "array", "prefixItems": []any{map[string]any{"type": "string"}}}}
		}, false, false},
		{"array of arrays", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"type": "array", "items": map[string]any{"type": "array"}}}
		}, true, false},
		{"items tuple", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"type": "array", "items": []any{map[string]any{"type": "string"}}}}
		}, false, true},
		{"array of arrays with items", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"type": "array", "items": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}}
		}, false, false},
		{"non-scalar enum", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"enum": []any{[]any{1}}}}
		}, false, false},
		{"non-scalar const", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"const": map[string]any{"a": 1}}}
		}, false, false},
		{"multipleOf", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"type": "integer", "multipleOf": 2}}
		}, false, false},
		{"$ref", func(m map[string]any) {
			m["$defs"] = map[string]any{"x": map[string]any{"type": "string"}}
			m["properties"] = map[string]any{"v": map[string]any{"$ref": "#/$defs/x"}}
		}, false, false},
		{"$dynamicRef", func(m map[string]any) {
			m["$defs"] = map[string]any{"x": map[string]any{"$dynamicAnchor": "x", "type": "string"}}
			m["properties"] = map[string]any{"v": map[string]any{"$dynamicRef": "#x"}}
		}, false, false},
		{"non-finite bound", func(m map[string]any) {
			m["properties"] = map[string]any{"v": map[string]any{"type": "number", "maximum": math.Inf(1)}}
		}, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := base()
			tc.mutate(raw)
			c, err := Compile(raw, ".", nil)
			if tc.compileErr {
				if err == nil {
					t.Fatal("Compile should have failed")
				}
				return
			}
			if err != nil {
				t.Fatalf("Compile failed: %v", err)
			}
			if got := c.fast != nil; got != tc.fast {
				t.Errorf("fast-path eligibility = %v, want %v", got, tc.fast)
			}
		})
	}
}

// TestFastSchemaRejectsNestedDialect: a subschema may switch dialects, so the
// 2020-12 guard is repeated for property subschemas and a nested resource can
// never be fast-pathed.
func TestFastSchemaRejectsNestedDialect(t *testing.T) {
	// A draft-07 resource at the root stands in for a nested dialect switch: the
	// property subschema inherits draft 7 and sets nothing the whitelist
	// rejects, so only the draft guard can disqualify it.
	compiler := newCompiler(nil)
	const uri = "file:///schema.yaml"
	if err := compiler.AddResource(uri, map[string]any{
		"$schema":    "http://json-schema.org/draft-07/schema#",
		"type":       "object",
		"properties": map[string]any{"v": map[string]any{"type": "string"}},
	}); err != nil {
		t.Fatalf("AddResource: %v", err)
	}
	root, err := compiler.Compile(uri)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	sub := root.Properties["v"]
	if sub.DraftVersion == draft2020 {
		t.Fatalf("the subschema kept draft %d; the case proves nothing", sub.DraftVersion)
	}
	if _, ok := buildFastSchema(sub, true); ok {
		t.Error("a non-2020 subschema was fast-pathed")
	}
	// The same subschema projects on draft 2020, so the guard is the only
	// reason it was refused.
	sub.DraftVersion = draft2020
	if _, ok := buildFastSchema(sub, true); !ok {
		t.Error("the draft guard is not what disqualified the subschema")
	}
}

// fuzzSchema is a small eligible schema whose keywords the fuzzer exercises.
func fuzzSchema() map[string]any {
	return map[string]any{
		"$schema":  Draft2020Schema,
		"type":     "object",
		"required": []any{"s"},
		"properties": map[string]any{
			"s": map[string]any{"type": "string", "minLength": 1, "maxLength": 3, "pattern": "^[a-c]+$", "enum": []any{"a", "ab", "abc"}},
			"i": map[string]any{"type": "integer", "minimum": -2, "maximum": 4},
			"n": map[string]any{"type": "number", "minimum": 0.5},
			"b": map[string]any{"type": "boolean", "const": true},
			"a": map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": []any{"a", "c"}}, "maxItems": 2},
			"z": map[string]any{"type": "null"},
		},
		"additionalProperties": false,
	}
}

// fuzzValues decodes one attribute value out of fuzz bytes.
func fuzzValue(r *rand.Rand) any {
	values := []any{
		nil, true, false, "", "a", "ab", "abc", "d", "日本語",
		0, 1, 2, 4, 5, -2, -3, int64(1), int64(1) << 62, uint64(1), uint64(math.MaxUint64),
		0.5, 1.5, 2.0, -0.5, 1e300, math.NaN(), math.Inf(1),
		[]any{}, []any{"a"}, []any{"a", "c"}, []any{"d"}, []any{1}, []string{"a"}, []string(nil),
		map[string]any{"k": 1}, json.Number("1"),
	}
	return values[r.Intn(len(values))]
}

// FuzzFastValidatorParity asserts the fast path never disagrees with the
// library. The fuzz corpus is a seed list of attribute maps; each input is
// decoded into up to four (key, value) pairs drawn from the schema's own
// keywords plus unknown keys.
func FuzzFastValidatorParity(f *testing.F) {
	f.Add("s=a,i=1")
	f.Add("s=d,i=5")
	f.Add("s=ab,a=1")
	f.Add("nope=1,b=false")
	f.Add("i=2.0,n=nan,a=[]")
	f.Add("s=日本語,z=null")

	c, err := Compile(fuzzSchema(), ".", nil)
	if err != nil {
		f.Fatalf("Compile failed: %v", err)
	}
	if c.fast == nil {
		f.Fatal("fuzz schema is not fast-path eligible")
	}

	f.Fuzz(func(t *testing.T, input string) {
		r := rand.New(rand.NewSource(int64(len(input))))
		keys := []string{"s", "i", "n", "b", "a", "z", "status", "trace", "nope"}
		attrs := make(map[string]any)
		for _, pair := range strings.Split(input, ",") {
			key, _, ok := strings.Cut(pair, "=")
			if !ok || len(attrs) >= 4 {
				continue
			}
			if key == "" {
				key = keys[r.Intn(len(keys))]
			}
			attrs[key] = fuzzValue(r)
		}
		got, want := verdicts(c, attrs)
		if got != want {
			t.Fatalf("parity violation: attrs=%#v fast=%v library=%v", attrs, got, want)
		}
	})
}

// TestCompileDedupesWithinOneDirectory: a tree repeats the same schema.yaml
// across directories, so identical schemas in one directory share one
// compilation; the same bytes in another directory must not, because a relative
// $ref resolves against the schema's own directory.
func TestCompileDedupesWithinOneDirectory(t *testing.T) {
	raw := func() map[string]any {
		m := fastTestSchema()
		m["title"] = "Deduped schema"
		return m
	}
	first, err := Compile(raw(), "one", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	second, err := Compile(raw(), "one", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	if first != second {
		t.Error("identical schemas in one directory should share one *Compiled")
	}
	other, err := Compile(raw(), "two", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	if first == other {
		t.Error("a schema in another directory must never share a compilation: its relative $refs resolve there")
	}
}

// TestCompile_LocalDefsRef: a fragment-only $ref resolves inside the schema
// itself, with no external file involved.
func TestCompile_LocalDefsRef(t *testing.T) {
	raw := func() map[string]any {
		return map[string]any{
			"$schema": Draft2020Schema,
			"type":    "object",
			"$defs":   map[string]any{"p": map[string]any{"type": "string", "enum": []any{"a"}}},
			"properties": map[string]any{
				"v": map[string]any{"$ref": "#/$defs/p"},
			},
		}
	}
	first, err := Compile(raw(), "one", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	if err := first.Validate(map[string]any{"v": "a"}); err != nil {
		t.Errorf("ref schema should accept: %v", err)
	}
	if err := first.Validate(map[string]any{"v": "b"}); err == nil {
		t.Error("ref schema should reject")
	}
}

// TestCompileDoesNotMutateInputOrSharedState: injecting built-ins and appending
// x-reqmd.additional-status-values must not reach into the caller's map or the
// package-level builtin definitions.
func TestCompileDoesNotMutateInputOrSharedState(t *testing.T) {
	statusEnum := func() []any {
		for _, a := range builtinDefs {
			if a.Name == "status" {
				enum, _ := a.Definition["enum"].([]any)
				return enum
			}
		}
		t.Fatal("status built-in definition not found")
		return nil
	}
	before := append([]any(nil), statusEnum()...)

	withAdditions := func() map[string]any {
		return map[string]any{
			"$schema":    Draft2020Schema,
			"type":       "object",
			"properties": map[string]any{"v": map[string]any{"type": "string"}},
			"x-reqmd": map[string]any{
				"additional-status-values": []any{"review", "obsolete"},
			},
		}
	}
	with, err := Compile(withAdditions(), "with", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	if err := with.Validate(map[string]any{"v": "x", "status": "review"}); err != nil {
		t.Errorf("status addition should be accepted: %v", err)
	}

	plainRaw := map[string]any{
		"$schema":    Draft2020Schema,
		"type":       "object",
		"properties": map[string]any{"v": map[string]any{"type": "string"}},
	}
	plain, err := Compile(plainRaw, "without", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	if err := plain.Validate(map[string]any{"v": "x", "status": "review"}); err == nil {
		t.Error("status additions leaked into a schema that declares none")
	}
	if err := plain.Validate(map[string]any{"v": "x", "status": "approved"}); err != nil {
		t.Errorf("built-in status must stay valid: %v", err)
	}

	if got := statusEnum(); !reflect.DeepEqual(got, before) || !reflect.DeepEqual(got, []any{"draft", "approved"}) {
		t.Errorf("builtinDefs status enum mutated: got %v, want [draft approved]", got)
	}

	// The caller's map is untouched: no injected built-ins, no additions.
	if props := plainRaw["properties"].(map[string]any); len(props) != 1 {
		t.Errorf("Compile mutated the caller's properties map: %v", props)
	}
	if xr, ok := withAdditions()["properties"].(map[string]any); ok {
		if _, injected := xr["status"]; injected {
			t.Error("Compile injected built-ins into the caller's schema")
		}
	}
}

// TestValidateConsultsFastPath proves Validate really routes through the
// compiled fast validator: Validate skips the library only when the fast path
// has proven acceptance, so a corrupted fast validator that accepts everything
// must make an invalid instance pass. Nothing else can explain a nil here.
func TestValidateConsultsFastPath(t *testing.T) {
	raw := fastTestSchema()
	raw["$id"] = "fast-wiring" // unique, so the compiled schema is not shared
	c := compileFast(t, raw)
	invalid := map[string]any{"req": "Low"}
	if err := c.Validate(invalid); err == nil {
		t.Fatal("invalid attrs accepted before the fast path was touched")
	}
	// The compiled schema is cached, so the swap is undone for the next run.
	original := c.fast
	t.Cleanup(func() { c.fast = original })
	c.fast = &fastValidator{} // accepts everything
	if err := c.Validate(invalid); err != nil {
		t.Fatalf("Validate ignored c.fast: %v", err)
	}
}

// TestValidateFastPathIsUsed pins the message a rejected attribute produces
// through Validate (the fast path proves acceptance only, so the library renders
// every rejection).
func TestValidateFastPathIsUsed(t *testing.T) {
	c := compileFast(t, fastTestSchema())
	if err := c.Validate(map[string]any{"req": "High", "i": 5}); err != nil {
		t.Fatalf("valid attrs rejected: %v", err)
	}
	err := c.Validate(map[string]any{"req": "High", "i": 1.5})
	if err == nil {
		t.Fatal("invalid attrs accepted")
	}
	const want = "validating attributes: i: got number, want integer"
	if err.Error() != want {
		t.Errorf("validation message drifted:\n got: %s\nwant: %s", err, want)
	}
}

// TestValidateViolationPaths pins the attribute path of every leaf violation
// shape reqmd relies on: a missing required property at the root, a property,
// an array item, a nested object property and an undeclared attribute.
func TestValidateViolationPaths(t *testing.T) {
	raw := map[string]any{
		"$schema":  Draft2020Schema,
		"type":     "object",
		"required": []any{"prio"},
		"properties": map[string]any{
			"prio":  map[string]any{"type": "string", "enum": []any{"draft", "approved"}},
			"items": map[string]any{"type": "array", "items": map[string]any{"type": "string", "minLength": 3}},
			"meta": map[string]any{
				"type":       "object",
				"properties": map[string]any{"owner": map[string]any{"type": "string", "minLength": 2}},
			},
		},
		"additionalProperties": false,
	}
	c, err := Compile(raw, ".", nil)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}

	cases := []struct {
		name  string
		attrs map[string]any
		want  string
	}{
		{"root property", map[string]any{"prio": "Draft"}, "prio: value must be one of 'draft', 'approved'"},
		{"required at root", map[string]any{}, "missing property 'prio'"},
		{"array item", map[string]any{"prio": "draft", "items": []any{"AB-1", "x"}}, "items[1]: minLength: got 1, want 3"},
		{"nested property", map[string]any{"prio": "draft", "meta": map[string]any{"owner": "a"}}, "meta.owner: minLength: got 1, want 2"},
		{"undeclared attribute", map[string]any{"prio": "draft", "nope": 1}, "additional properties 'nope' not allowed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := c.Validate(tc.attrs)
			if err == nil {
				t.Fatalf("Validate accepted %#v", tc.attrs)
			}
			if got, want := err.Error(), "validating attributes: "+tc.want; got != want {
				t.Errorf("Validate message:\n got: %s\nwant: %s", got, want)
			}
		})
	}
}

// TestValidateConcurrentUnderRace proves one compiled schema serves the parallel
// per-directory validation of `reqmd check`: the library keeps no state between
// calls, so a shared *Compiled is safe.
func TestValidateConcurrentUnderRace(t *testing.T) {
	c := compileFast(t, fastTestSchema())
	valid := map[string]any{"req": "High", "i": 5, "a": []any{"x"}}
	invalid := map[string]any{"req": "Low"}

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				if err := c.Validate(valid); err != nil {
					t.Errorf("concurrent valid attrs rejected: %v", err)
					return
				}
				if err := c.Validate(invalid); err == nil {
					t.Error("concurrent invalid attrs accepted")
					return
				}
			}
		}()
	}
	wg.Wait()
}

// benchSchema mirrors the shape `reqmd check` validates in bulk: required
// priority enum, additionalProperties: false, and the injected built-ins
// (trace's ID pattern is the expensive one).
func benchSchema() map[string]any {
	return map[string]any{
		"$schema":              Draft2020Schema,
		"$id":                  "bench-system-requirements",
		"title":                "Bench System Requirements",
		"type":                 "object",
		"required":             []any{"priority"},
		"properties":           map[string]any{"priority": map[string]any{"type": "string", "enum": []any{"Critical", "High", "Medium"}}},
		"additionalProperties": false,
	}
}

func benchAttrs() map[string]any {
	return map[string]any{
		"trace":    []any{"stakeholder/STK-0001", "stakeholder/STK-0002~1"},
		"priority": "Critical",
		"version":  2,
		"status":   "approved",
	}
}

// BenchmarkValidateLibrary is the reference: the library alone.
func BenchmarkValidateLibrary(b *testing.B) {
	c, err := Compile(benchSchema(), ".", nil)
	if err != nil {
		b.Fatal(err)
	}
	attrs, err := normalizeAttrs(benchAttrs())
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		_ = c.sch.Validate(attrs)
	}
}

// BenchmarkValidateFast is the fast path alone, on the instance Validate hands
// it.
func BenchmarkValidateFast(b *testing.B) {
	c, err := Compile(benchSchema(), ".", nil)
	if err != nil {
		b.Fatal(err)
	}
	if c.fast == nil {
		b.Fatal("schema is not fast-path eligible")
	}
	attrs, err := normalizeAttrs(benchAttrs())
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		c.fast.accept(attrs)
	}
}

// BenchmarkValidateCompiled is what Pass 1 actually calls.
func BenchmarkValidateCompiled(b *testing.B) {
	c, err := Compile(benchSchema(), ".", nil)
	if err != nil {
		b.Fatal(err)
	}
	attrs := benchAttrs()
	for b.Loop() {
		_ = c.Validate(attrs)
	}
}

// TestFastValidatorAdditionalProperties parities the three additionalProperties
// forms the fast path accepts.
func TestFastValidatorAdditionalProperties(t *testing.T) {
	build := func(addl any, with bool) map[string]any {
		m := map[string]any{
			"$schema":    Draft2020Schema,
			"type":       "object",
			"properties": map[string]any{"v": map[string]any{"type": "string"}},
		}
		if with {
			m["additionalProperties"] = addl
		}
		return m
	}
	cases := []struct {
		name string
		raw  map[string]any
	}{
		{"absent", build(nil, false)},
		{"true", build(true, true)},
		{"false", build(false, true)},
	}
	attrs := []map[string]any{
		{"v": "x"},
		{"v": "x", "extra": 1},
		{"v": "x", "status": "draft"},
		{"v": 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := Compile(tc.raw, ".", nil)
			if err != nil {
				t.Fatalf("Compile failed: %v", err)
			}
			if c.fast == nil {
				t.Fatal("schema is not fast-path eligible")
			}
			for _, a := range attrs {
				assertParity(t, c, a, nil)
			}
		})
	}
}

// TestValidate_FalseSubschema pins the message for a schema that holds a false
// subschema: the library reports only "false schema", so reqmd names the
// keyword the author has to look at.
func TestValidate_FalseSubschema(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema":               Draft2020Schema,
		"type":                  "object",
		"properties":            map[string]any{"prio": map[string]any{"type": "string"}},
		"unevaluatedProperties": false,
	}, ".", nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	err = c.Validate(map[string]any{"prio": "draft", "nope": 1})
	if err == nil {
		t.Fatal("an unevaluated attribute validated clean")
	}
	const want = "validating attributes: nope: unevaluatedProperties: not allowed"
	if err.Error() != want {
		t.Errorf("validation message:\n got: %s\nwant: %s", err, want)
	}
}
