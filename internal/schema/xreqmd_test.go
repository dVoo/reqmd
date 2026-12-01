package schema

import (
	"strings"
	"testing"
)

// TestCompile_XReqmdStrict checks that a malformed x-reqmd block fails schema
// compilation instead of being silently dropped: dropping it took document-id,
// level, id-prefix, ignore-status and every other declaration with it, so the
// document quietly behaved as a different document.
func TestCompile_XReqmdStrict(t *testing.T) {
	cases := []struct {
		name    string
		xreqmd  map[string]any
		wantSub string
	}{
		{
			name:    "external is not a bool",
			xreqmd:  map[string]any{"external": "maybe"},
			wantSub: "x-reqmd.external: must be a boolean",
		},
		{
			name:    "mandatory-disposition is not a bool",
			xreqmd:  map[string]any{"mandatory-disposition": "yes"},
			wantSub: "x-reqmd.mandatory-disposition: must be a boolean",
		},
		{
			name:    "ignore-status is not a bool",
			xreqmd:  map[string]any{"ignore-status": 1},
			wantSub: "x-reqmd.ignore-status: must be a boolean",
		},
		{
			name:    "level is not a string",
			xreqmd:  map[string]any{"level": 3},
			wantSub: "x-reqmd.level: must be a string",
		},
		{
			name:    "document-id has an invalid shape",
			xreqmd:  map[string]any{"document-id": "Not A Token"},
			wantSub: "x-reqmd.document-id: invalid value",
		},
		{
			name:    "unknown key is a typo",
			xreqmd:  map[string]any{"document_id": "typo"},
			wantSub: `x-reqmd: unknown key "document_id"`,
		},
		{
			name:    "upstream is not a map",
			xreqmd:  map[string]any{"upstream": "../sys"},
			wantSub: "x-reqmd.upstream: must be a map",
		},
		{
			name:    "upstream declares an unknown key",
			xreqmd:  map[string]any{"upstream": map[string]any{"source": []any{"../sys"}}},
			wantSub: `x-reqmd.upstream: unknown key "source"`,
		},
		{
			name:    "upstream sources is not a list",
			xreqmd:  map[string]any{"upstream": map[string]any{"sources": "../sys"}},
			wantSub: "sources must be a list of directory paths",
		},
		{
			name:    "upstream sources is empty",
			xreqmd:  map[string]any{"upstream": map[string]any{"sources": []any{}}},
			wantSub: "sources must not be empty",
		},
		{
			name:    "disjoint-check has the wrong type",
			xreqmd:  map[string]any{"disjoint-check": 42},
			wantSub: "x-reqmd.disjoint-check: must be a string or an array",
		},
		{
			name:    "x-reqmd itself is not a map",
			xreqmd:  nil, // replaced below
			wantSub: "x-reqmd: must be a map",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			raw := validSchema()
			if tt.xreqmd == nil {
				raw["x-reqmd"] = "not-a-map"
			} else {
				raw["x-reqmd"] = tt.xreqmd
			}
			_, err := Compile(raw, "spec/02-system", nil)
			if err == nil {
				t.Fatalf("Compile accepted a malformed x-reqmd block (%s)", tt.name)
			}
			if !strings.Contains(err.Error(), tt.wantSub) {
				t.Errorf("error = %q, want it to contain %q", err, tt.wantSub)
			}
		})
	}
}

// TestCompile_XReqmdAcceptsValidShapes covers the shapes that must keep
// compiling: the full field set, both disjoint-check forms, and the
// document-wide empty coverage opt-out.
func TestCompile_XReqmdAcceptsValidShapes(t *testing.T) {
	// Compile mutates the map it is given (built-in injection), so every case
	// needs a fresh schema.
	compileWith := func(xreqmd map[string]any) error {
		raw := validSchema()
		raw["x-reqmd"] = xreqmd
		_, err := Compile(raw, "spec/02-system", nil)
		return err
	}

	err := compileWith(map[string]any{
		"document-id":              "system",
		"level":                    "system-requirements",
		"id-prefix":                "SYS-",
		"external":                 true,
		"mandatory-disposition":    true,
		"ignore-status":            true,
		"disjoint-check":           []any{"variant", "platform"},
		"requires-trace-from":      []any{},
		"additional-status-values": []any{"review"},
		"upstream": map[string]any{
			"sources": []any{"../stakeholder", "../aspice"},
		},
	})
	if err != nil {
		t.Fatalf("Compile rejected a valid x-reqmd block: %v", err)
	}

	if err := compileWith(map[string]any{"requires-trace-from": "software-requirements"}); err != nil {
		t.Fatalf("Compile rejected a scalar requires-trace-from: %v", err)
	}

	if err := compileWith(map[string]any{"disjoint-check": "variant"}); err != nil {
		t.Fatalf("Compile rejected a scalar disjoint-check: %v", err)
	}
}
