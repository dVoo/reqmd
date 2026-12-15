package schema

import (
	"strings"
	"testing"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"

	"github.com/dVoo/reqmd/internal/model"
)

// violationsSchema is one schema covering the leaf shapes the renderer has to
// name: a flat property, an array item, a nested object, the three combinators
// and an undeclared attribute.
func violationsSchema() map[string]any {
	return map[string]any{
		"$schema":  Draft2020Schema,
		"type":     "object",
		"required": []any{"prio"},
		"properties": map[string]any{
			"prio":   map[string]any{"type": "string", "enum": []any{"draft", "approved"}},
			"weight": map[string]any{"type": "integer", "minimum": 10},
			"big":    map[string]any{"type": "integer", "maximum": 9007199254740992},
			"cap":    map[string]any{"type": "integer", "maximum": 1000000},
			"excl":   map[string]any{"type": "integer", "exclusiveMinimum": 0},
			"pat":    map[string]any{"type": "string", "pattern": `^[a-z0-9-]+@example\.com$`},
			"slos": map[string]any{
				"type":       "object",
				"properties": map[string]any{"slo.checkout": map[string]any{"type": "string", "maxLength": 3}},
			},
			"items": map[string]any{"type": "array", "items": map[string]any{"type": "string", "minLength": 3}},
			"meta": map[string]any{
				"type":       "object",
				"properties": map[string]any{"owner": map[string]any{"type": "string", "minLength": 2}},
			},
			"flat": map[string]any{"allOf": []any{
				map[string]any{"type": "integer"},
				map[string]any{"minimum": 10},
			}},
			"mode": map[string]any{"anyOf": []any{
				map[string]any{"type": "string", "enum": []any{"a", "b"}},
				map[string]any{"type": "integer", "minimum": 10},
			}},
			"pick": map[string]any{"oneOf": []any{
				map[string]any{"type": "integer"},
				map[string]any{"type": "number"},
			}},
		},
		"additionalProperties": false,
	}
}

// renderMessage renders the failure Compile+Validate reports for attrs.
func renderMessage(t *testing.T, attrs map[string]any) string {
	t.Helper()
	c, err := Compile(violationsSchema(), ".", nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	err = c.Validate(attrs)
	if err == nil {
		t.Fatalf("Validate accepted %#v", attrs)
	}
	return err.Error()
}

// TestViolationMessage pins the rendered text of every leaf shape, and proves
// the line order does not depend on the library's map iteration order: each case
// is rendered many times and must always produce the same string.
func TestViolationMessage(t *testing.T) {
	cases := []struct {
		name  string
		attrs map[string]any
		want  string
	}{
		{
			name:  "allOf flattens to one line per failed subschema",
			attrs: map[string]any{"prio": "draft", "flat": 1.5},
			want:  "flat: got number, want integer; flat: minimum: must be >= 10, got 1.5",
		},
		{
			name:  "allOf keeps a single failing subschema",
			attrs: map[string]any{"prio": "draft", "weight": 3, "flat": 3},
			want:  "flat: minimum: must be >= 10, got 3; weight: minimum: must be >= 10, got 3",
		},
		{
			name:  "anyOf is one violation, not a conjunction of alternatives",
			attrs: map[string]any{"prio": "draft", "mode": 3},
			want:  "mode: 'anyOf' failed",
		},
		{
			name:  "oneOf is one violation and names the matched subschemas",
			attrs: map[string]any{"prio": "draft", "pick": 3},
			want:  "pick: 'oneOf' failed, subschemas 0, 1 matched",
		},
		{
			name:  "property path",
			attrs: map[string]any{"prio": "Draft"},
			want:  "prio: value must be one of 'draft', 'approved'",
		},
		{
			name:  "array index path",
			attrs: map[string]any{"prio": "Draft", "items": []any{"AB-1", "x"}},
			want:  "items[1]: minLength: got 1, want 3; prio: value must be one of 'draft', 'approved'",
		},
		{
			name:  "nested object path",
			attrs: map[string]any{"prio": "Draft", "meta": map[string]any{"owner": "a"}},
			want:  "meta.owner: minLength: got 1, want 2; prio: value must be one of 'draft', 'approved'",
		},
		{
			name:  "a numeric bound keeps its exact value past 2^53",
			attrs: map[string]any{"prio": "draft", "big": 9007199254740993},
			want:  "big: maximum: must be <= 9007199254740992, got 9007199254740993",
		},
		{
			name:  "a large bound is not printed in scientific notation",
			attrs: map[string]any{"prio": "draft", "cap": 1000001},
			want:  "cap: maximum: must be <= 1000000, got 1000001",
		},
		{
			name:  "an exclusive bound states its direction",
			attrs: map[string]any{"prio": "draft", "excl": 0},
			want:  "excl: exclusiveMinimum: must be > 0, got 0",
		},
		{
			name:  "a schema regex keeps its backslashes",
			attrs: map[string]any{"prio": "draft", "pat": "checkout-oncall"},
			want:  "pat: 'checkout-oncall' does not match pattern '^[a-z0-9-]+@example\\.com$'",
		},
		{
			name:  "a key containing a dot is bracketed",
			attrs: map[string]any{"prio": "draft", "slos": map[string]any{"slo.checkout": "abcdef"}},
			want:  `slos["slo.checkout"]: maxLength: got 6, want 3`,
		},
		{
			name:  "two flat leaves, sorted by path",
			attrs: map[string]any{"prio": "Draft", "weight": 3},
			want:  "prio: value must be one of 'draft', 'approved'; weight: minimum: must be >= 10, got 3",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := "validating attributes: " + tc.want
			for range 20 {
				if got := renderMessage(t, tc.attrs); got != want {
					t.Fatalf("message is not stable:\n got: %s\nwant: %s", got, want)
				}
			}
		})
	}
}

// TestViolationWrappersAreNotLeaves: a wrapper only groups the violations
// beneath it, and a wrapper with nothing beneath it renders nothing at all —
// "allOf failed" names a keyword instead of what the author got wrong.
func TestViolationWrappersAreNotLeaves(t *testing.T) {
	wrappers := []jsonschema.ErrorKind{
		&kind.Schema{Location: "mem:///schema.yaml"},
		&kind.Group{},
		&kind.Reference{Keyword: "$ref"},
		&kind.AllOf{},
	}
	for _, wrapper := range wrappers {
		err := &jsonschema.ValidationError{
			ErrorKind: wrapper,
			Causes: []*jsonschema.ValidationError{{
				InstanceLocation: []string{"prio"},
				ErrorKind:        &kind.MinLength{Got: 1, Want: 3},
				Causes:           nil,
			}},
		}
		if got, want := violationMessage(err), "prio: minLength: got 1, want 3"; got != want {
			t.Errorf("%T wrapper leaked into the message:\n got: %s\nwant: %s", wrapper, got, want)
		}
	}

	// No causes: nothing to report, so the wrapper is skipped rather than
	// rendered as its own line.
	bare := &jsonschema.ValidationError{ErrorKind: &kind.AllOf{}}
	if leaves := collectLeaves(bare, nil); len(leaves) != 0 {
		t.Errorf("an empty allOf wrapper reported %v", leaves)
	}
}

// TestViolationFalseSchema: the library's bare "false schema" names no keyword,
// so reqmd reads it from the subschema location and falls back when the location
// carries no keyword pointer.
func TestViolationFalseSchema(t *testing.T) {
	cases := []struct {
		name, schemaURL, want string
	}{
		{"keyword suffix", "mem:///schema.yaml#/unevaluatedProperties", "nope: unevaluatedProperties: not allowed"},
		{"no keyword", "mem:///schema.yaml", "nope: not allowed by the schema"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := &jsonschema.ValidationError{
				SchemaURL:        tc.schemaURL,
				InstanceLocation: []string{"nope"},
				ErrorKind:        &kind.FalseSchema{},
			}
			if got := violationMessage(err); got != tc.want {
				t.Errorf("false schema message:\n got: %s\nwant: %s", got, tc.want)
			}
		})
	}
}

// TestViolationStatusHint: the hint is gated on both the status attribute and a
// violation line about it, so it never pollutes an unrelated failure — not even
// one of a sibling whose name starts with "status".
func TestViolationStatusHint(t *testing.T) {
	const hint = "\n  → hint: did you mean \"draft\" or \"approved\"?"
	withHint := wrapValidationError(
		map[string]any{model.AttrStatus: "Bogus"},
		&jsonschema.ValidationError{
			InstanceLocation: []string{model.AttrStatus},
			ErrorKind:        &kind.Enum{Got: "Bogus", Want: []any{"draft", "approved"}},
		},
	)
	if got, want := withHint.Error(), "validating attributes: status: value must be one of 'draft', 'approved'"+hint; got != want {
		t.Errorf("hinted message:\n got: %s\nwant: %s", got, want)
	}

	// No status attribute, so the hint stays away even from a status message.
	unhinted := wrapValidationError(
		map[string]any{},
		&jsonschema.ValidationError{
			InstanceLocation: []string{model.AttrStatus},
			ErrorKind:        &kind.Enum{Got: "Bogus", Want: []any{"draft", "approved"}},
		},
	)
	if got, want := unhinted.Error(), "validating attributes: status: value must be one of 'draft', 'approved'"; got != want {
		t.Errorf("unhinted message:\n got: %s\nwant: %s", got, want)
	}

	// A status attribute with an unrelated failure keeps the hint away too.
	unrelated := wrapValidationError(
		map[string]any{model.AttrStatus: "draft"},
		&jsonschema.ValidationError{
			InstanceLocation: []string{"prio"},
			ErrorKind:        &kind.Type{Got: "number", Want: []string{"string"}},
		},
	)
	if got, want := unrelated.Error(), "validating attributes: prio: got number, want string"; got != want {
		t.Errorf("unrelated message:\n got: %s\nwant: %s", got, want)
	}

	// A sibling attribute that merely starts with "status" is not the built-in
	// status: the hint would point at a value the author never wrote.
	sibling := wrapValidationError(
		map[string]any{model.AttrStatus: "approved", "status_note": 1},
		&jsonschema.ValidationError{
			InstanceLocation: []string{"status_note"},
			ErrorKind:        &kind.FalseSchema{},
			SchemaURL:        "mem:///schema.yaml#/additionalProperties",
		},
	)
	if got, want := sibling.Error(), "validating attributes: status_note: additionalProperties: not allowed"; got != want {
		t.Errorf("sibling message:\n got: %s\nwant: %s", got, want)
	}
}

// TestViolationPropertyNamesNamesThePattern: the library replaces the nested
// failure's kind with PropertyNames and keeps its cause, so a bare "invalid
// propertyName" used to hide which pattern the key violated.
func TestViolationPropertyNamesNamesThePattern(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema":       Draft2020Schema,
		"type":          "object",
		"propertyNames": map[string]any{"pattern": "^[a-z][a-z0-9-]*$"},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	err = c.Validate(map[string]any{"RetentionOwner": "x"})
	if err == nil {
		t.Fatal("Validate accepted an ill-named attribute")
	}
	want := `validating attributes: invalid propertyName 'RetentionOwner': 'RetentionOwner' does not match pattern '^[a-z][a-z0-9-]*$'`
	if got := err.Error(); got != want {
		t.Errorf("propertyNames message:\n got: %s\nwant: %s", got, want)
	}
}

// TestViolationUnevaluatedCascadeIsSuppressed: a value that violates the branch
// that declares it also fails `unevaluatedProperties` (the property stays
// unevaluated because the branch did not validate), and reporting both accuses a
// declared attribute of being unknown. The concrete fault is the one to report.
func TestViolationUnevaluatedCascadeIsSuppressed(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema":               Draft2020Schema,
		"type":                  "object",
		"unevaluatedProperties": false,
		"if":                    map[string]any{"properties": map[string]any{"class": map[string]any{"const": "electrical"}}},
		"then": map[string]any{
			"required":   []any{"lockout-tag"},
			"properties": map[string]any{"lockout-tag": map[string]any{"type": "string", "pattern": "^LOTO-[0-9]{3}$"}},
		},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	err = c.Validate(map[string]any{"class": "electrical", "lockout-tag": "LOTO-7"})
	if err == nil {
		t.Fatal("Validate accepted a lockout tag that does not match")
	}
	want := "validating attributes: lockout-tag: 'LOTO-7' does not match pattern '^LOTO-[0-9]{3}$'"
	if got := err.Error(); got != want {
		t.Errorf("cascade message:\n got: %s\nwant: %s", got, want)
	}

	// An attribute the schema never declares is exactly what the cascade is
	// about, so it is still reported.
	c, err = Compile(map[string]any{
		"$schema":               Draft2020Schema,
		"type":                  "object",
		"properties":            map[string]any{"class": map[string]any{"type": "string"}},
		"unevaluatedProperties": false,
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	err = c.Validate(map[string]any{"class": "mechanical", "nope": 1})
	if err == nil {
		t.Fatal("Validate accepted an undeclared attribute")
	}
	if want := "validating attributes: nope: unevaluatedProperties: not allowed"; err.Error() != want {
		t.Errorf("unknown attribute message:\n got: %s\nwant: %s", err, want)
	}
}

// TestViolationNestedUnevaluatedCascadeIsSuppressed: `unevaluatedProperties` in a
// subschema is the same after-the-fact complaint as at the root, and the library
// names it by its full subschema pointer
// ("…/properties/nested/unevaluatedProperties"), so the cascade has to be
// recognised by the last pointer segment. Both halves matter: the leaf that only
// repeats a concrete fault is dropped, and the leaf that is the only explanation
// of an undeclared key is kept.
func TestViolationNestedUnevaluatedCascadeIsSuppressed(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema": Draft2020Schema,
		"type":    "object",
		"properties": map[string]any{
			"mode": map[string]any{"type": "string", "enum": []any{"a", "b"}},
			"nested": map[string]any{
				"type":                  "object",
				"properties":            map[string]any{"val": map[string]any{"type": "string"}},
				"unevaluatedProperties": false,
			},
		},
		"if":   map[string]any{"properties": map[string]any{"mode": map[string]any{"const": "a"}}},
		"then": map[string]any{"properties": map[string]any{"nested": map[string]any{"properties": map[string]any{"a-val": map[string]any{"type": "string"}}}}},
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	err = c.Validate(map[string]any{"mode": "a", "nested": map[string]any{"val": "ok", "a-val": 1, "junk": true}})
	if err == nil {
		t.Fatal("Validate accepted attributes the nested schema rejects")
	}
	want := "validating attributes: nested.a-val: got number, want string; nested.junk: properties/nested/unevaluatedProperties: not allowed"
	if got := err.Error(); got != want {
		t.Errorf("nested cascade message:\n got: %s\nwant: %s", got, want)
	}
}

// TestViolationRequiresTraceFromPathHint: a path-like requires-trace-from
// attribute value gets the explicit path hint, gated on the attribute being
// present and the violation being about it.
func TestViolationRequiresTraceFromPathHint(t *testing.T) {
	const hint = "\n  → hint: path-based links are not supported; use a document-id or document type token"
	withHint := wrapValidationError(
		map[string]any{model.AttrRequiresTraceFrom: []any{"../software"}},
		&jsonschema.ValidationError{
			InstanceLocation: []string{model.AttrRequiresTraceFrom, "0"},
			ErrorKind:        &kind.Pattern{Want: TokenPattern, Got: "../software"},
		},
	)
	if got, want := withHint.Error(),
		"validating attributes: "+model.AttrRequiresTraceFrom+"[0]: '../software' does not match pattern '^[a-z0-9_-]+$'"+hint; got != want {
		t.Errorf("path-hinted message:\n got: %s\nwant: %s", got, want)
	}
	// A token-shaped value fails its enum/shape for another reason, so the path
	// hint stays away.
	unhinted := wrapValidationError(
		map[string]any{model.AttrRequiresTraceFrom: []any{"System"}},
		&jsonschema.ValidationError{
			InstanceLocation: []string{model.AttrRequiresTraceFrom, "0"},
			ErrorKind:        &kind.Pattern{Want: TokenPattern, Got: "System"},
		},
	)
	if got := unhinted.Error(); strings.Contains(got, "path-based links") {
		t.Errorf("non-path value got the path hint: %s", got)
	}
}
