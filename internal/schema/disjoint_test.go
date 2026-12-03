package schema

import (
	"strings"
	"testing"
)

// TestValidateDisjointAttrs pins the rule that keeps the disjoint-attribute gate
// honest: a configured name must be declared by some schema in the tree, and at
// least one declaring schema must type it as an array (or say nothing about its
// type). Anything else compares nothing and passes.
func TestValidateDisjointAttrs(t *testing.T) {
	compile := func(t *testing.T, raw map[string]any) *Compiled {
		t.Helper()
		c, err := Compile(raw, t.TempDir(), nil)
		if err != nil {
			t.Fatalf("Compile: %v", err)
		}
		return c
	}
	arrayDoc := compile(t, map[string]any{
		"$schema":    Draft2020Schema,
		"type":       "object",
		"properties": map[string]any{"variant": map[string]any{"type": "array"}},
	})
	scalarDoc := compile(t, map[string]any{
		"$schema":    Draft2020Schema,
		"type":       "object",
		"properties": map[string]any{"variant": map[string]any{"type": "string"}},
	})
	untypedDoc := compile(t, map[string]any{
		"$schema":    Draft2020Schema,
		"type":       "object",
		"properties": map[string]any{"variant": map[string]any{}},
	})

	cases := []struct {
		name     string
		attrs    []string
		compiled []*Compiled
		want     string
	}{
		{name: "no attributes", compiled: []*Compiled{arrayDoc}},
		{name: "array attribute", attrs: []string{"variant"}, compiled: []*Compiled{arrayDoc}},
		{name: "array in one of two schemas", attrs: []string{"variant"}, compiled: []*Compiled{scalarDoc, arrayDoc}},
		{name: "untyped attribute", attrs: []string{"variant"}, compiled: []*Compiled{untypedDoc}},
		{name: "undeclared attribute", attrs: []string{"variants"}, compiled: []*Compiled{arrayDoc},
			want: `disjoint-check attribute "variants" is declared in no schema.yaml`},
		{name: "non-array everywhere", attrs: []string{"variant"}, compiled: []*Compiled{scalarDoc, scalarDoc},
			want: `disjoint-check attribute "variant" is not an array in any schema.yaml`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateDisjointAttrs(tc.attrs, tc.compiled)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("ValidateDisjointAttrs = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("ValidateDisjointAttrs = %v, want one containing %q", err, tc.want)
			}
		})
	}
}
