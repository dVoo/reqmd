package reporter

import (
	"regexp"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/diff"
)

func TestFormatDiff_Submodules(t *testing.T) {
	result := &diff.Result{
		Tag1: "v1.0",
		Tag2: "v2.0",
		Submodules: []diff.SubmoduleChange{
			{Path: "vendor/spec-a", OldSHA: "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0", NewSHA: "e4f5g6h7i8j9k0l1m2n3o4p5q6r7s8t9u0v1w2x3", Status: "updated"},
			{Path: "vendor/spec-b", OldSHA: "f7g8h9i0j1k2l3m4n5o6p7q8r9s0t1u2v3w4x5y6", Status: "removed"},
			{Path: "vendor/spec-c", NewSHA: "j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6a7b8c9", Status: "added"},
		},
	}
	output := FormatDiff(result)
	if !strings.Contains(output, "--- Submodule Changes ---") {
		t.Error("expected submodule section header")
	}
	if !strings.Contains(output, "vendor/spec-a") {
		t.Error("expected vendor/spec-a in output")
	}
	if !strings.Contains(output, "vendor/spec-b") {
		t.Error("expected vendor/spec-b in output")
	}
	if !strings.Contains(output, "vendor/spec-c") {
		t.Error("expected vendor/spec-c in output")
	}
	// Short hashes (7 chars)
	if !strings.Contains(output, "a1b2c3d") {
		t.Error("expected short hash a1b2c3d")
	}
}

func TestFormatDiff_NoSubmodules(t *testing.T) {
	result := &diff.Result{
		Tag1: "v1.0",
		Tag2: "v2.0",
		// No submodules
	}
	output := FormatDiff(result)
	if strings.Contains(output, "--- Submodule Changes ---") {
		t.Error("expected no submodule section when empty")
	}
}

func TestShortHash(t *testing.T) {
	tests := []struct {
		sha  string
		want string
	}{
		{"a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0", "a1b2c3d"},
		{"abc123", "abc123"},
		{"", ""},
		{"1234567", "1234567"},
		{"12345678", "1234567"},
	}
	for _, tt := range tests {
		t.Run(tt.sha, func(t *testing.T) {
			if got := shortHash(tt.sha); got != tt.want {
				t.Errorf("shortHash(%q) = %q, want %q", tt.sha, got, tt.want)
			}
		})
	}
}

// TestFormatValue pins each leaf rendering: a list is comma-space separated (so
// a type list and an enum list read alike), an empty constraint map is `{}`, and
// an absent value is `<nil>`.
func TestFormatValue(t *testing.T) {
	for _, tc := range []struct {
		name string
		val  any
		want string
	}{
		{"absent", nil, "<nil>"},
		{"string", "High", `"High"`},
		{"bool", true, "true"},
		{"any list", []any{"Base", "Premium"}, "[Base, Premium]"},
		{"string list", []string{"string", "integer"}, "[string, integer]"},
		{"empty list", []string{}, "[]"},
		{"empty map", map[string]any{}, "{}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatValue(tc.val); got != tc.want {
				t.Errorf("formatValue(%v) = %q, want %q", tc.val, got, tc.want)
			}
		})
	}
}

// plain strips the ANSI colors FormatDiff emits, so a test can pin the text a
// terminal shows.
func plain(s string) string {
	return ansiSeq.ReplaceAllString(s, "")
}

var ansiSeq = regexp.MustCompile("\x1b\\[[0-9;]*m")

// TestFormatDiff_SchemaShapes pins the `  ~ <path>: <old> → <new>` block the
// command prints for every schema delta shape.
func TestFormatDiff_SchemaShapes(t *testing.T) {
	result := &diff.Result{
		Tag1: "v1",
		Tag2: "v2",
		Schemas: []diff.SchemaDiff{{
			Path: "02-system",
			Changes: []diff.SchemaChange{
				{Path: "properties.asil.enum", OldVal: []any{"A", "B"}, NewVal: []any{"A", "B", "C"}},
				{Path: "properties.notes", OldVal: nil, NewVal: map[string]any{}},
				{Path: "properties.owner.type", OldVal: []string{"string"}, NewVal: []string{"string", "integer"}},
				{Path: "properties.priority.required", OldVal: nil, NewVal: true},
			},
		}},
	}

	want := `--- Schema Changes ---
02-system/
  ~ properties.asil.enum: [A, B] → [A, B, C]
  ~ properties.notes: <nil> → {}
  ~ properties.owner.type: [string] → [string, integer]
  ~ properties.priority.required: <nil> → true
`
	if got := plain(FormatDiff(result)); !strings.Contains(got, want) {
		t.Errorf("schema section =\n%s\nwant it to contain\n%s", got, want)
	}
}

// TestFormatDiff_UnfilteredByteIdentical pins every byte of an unfiltered report:
// the --filter support must not change what `reqmd baseline diff` printed before
// it, in text or in JSON.
func TestFormatDiff_UnfilteredByteIdentical(t *testing.T) {
	result := &diff.Result{
		Tag1: "v1",
		Tag2: "v2",
		Documents: []diff.DocDiff{{
			Path: "sw",
			Reqs: []diff.ReqDiff{{
				ID:          "SW-001",
				Category:    diff.Modified,
				DocPath:     "sw",
				AttrChanges: []diff.AttrChange{{Key: "status", OldVal: "draft", NewVal: "approved"}},
			}},
			Modified: 1,
		}},
		Modified: 1,
	}

	want := "=== Baseline Diff: v1 → v2 ===\n\n--- sw/ ---\n  ~ SW-001  (modified)\n      status: \"draft\" → \"approved\"\n\nSummary: 1 modified, 0 unchanged\n"
	if got := plain(FormatDiff(result)); got != want {
		t.Errorf("text report =\n%q\nwant\n%q", got, want)
	}

	wantJSON := `{
  "tag1": "v1",
  "tag2": "v2",
  "documents": [
    {
      "path": "sw",
      "requirements": [
        {
          "id": "SW-001",
          "category": "modified",
          "docPath": "sw",
          "attrChanges": [
            {
              "oldVal": "draft",
              "newVal": "approved",
              "key": "status"
            }
          ]
        }
      ],
      "added": 0,
      "removed": 0,
      "modified": 1,
      "unchanged": 0
    }
  ],
  "added": 0,
  "removed": 0,
  "modified": 1,
  "unchanged": 0
}`
	gotJSON, err := FormatDiffJSON(result)
	if err != nil {
		t.Fatalf("FormatDiffJSON: %v", err)
	}
	if gotJSON != wantJSON {
		t.Errorf("JSON report =\n%s\nwant\n%s", gotJSON, wantJSON)
	}
}

// TestFormatDiff_FilterHeader pins the filter echo: an active filter is named in
// the text header and carried as a field in the JSON output.
func TestFormatDiff_FilterHeader(t *testing.T) {
	result := &diff.Result{Tag1: "v1", Tag2: "v2", Filter: "id == 5"}

	want := "=== Baseline Diff: v1 → v2 ===\nFilter: id == 5\n\n"
	if got := plain(FormatDiff(result)); !strings.HasPrefix(got, want) {
		t.Errorf("header =\n%q\nwant it to start with\n%q", got, want)
	}

	gotJSON, err := FormatDiffJSON(result)
	if err != nil {
		t.Fatalf("FormatDiffJSON: %v", err)
	}
	if !strings.Contains(gotJSON, `"filter": "id == 5"`) {
		t.Errorf("JSON =\n%s\nwant the active filter", gotJSON)
	}
}
