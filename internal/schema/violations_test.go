package schema

import (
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
			"items":  map[string]any{"type": "array", "items": map[string]any{"type": "string", "minLength": 3}},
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
			want:  "flat: got number, want integer; flat: minimum: got 1.5, want 10",
		},
		{
			name:  "allOf keeps a single failing subschema",
			attrs: map[string]any{"prio": "draft", "weight": 3, "flat": 3},
			want:  "flat: minimum: got 3, want 10; weight: minimum: got 3, want 10",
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
			name:  "two flat leaves, sorted by path",
			attrs: map[string]any{"prio": "Draft", "weight": 3},
			want:  "prio: value must be one of 'draft', 'approved'; weight: minimum: got 3, want 10",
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
