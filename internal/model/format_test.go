package model

import "testing"

// TestFormatScalarAndAttr_Uint64: an attribute that YAML decodes as an unsigned
// integer (a value above math.MaxInt64 for a number, or any uint) used to render
// as the empty string in CSV, the `ls` table and the HTML card — a silently
// blanked value, while `export json` printed the number.
func TestFormatScalarAndAttr_Uint64(t *testing.T) {
	cases := []struct {
		value any
		want  string
	}{
		{uint64(18446744073709551615), "18446744073709551615"},
		{uint64(7), "7"},
		{uint(42), "42"},
		{int64(7), "7"},
		{int(7), "7"},
		{float64(1.5), "1.5"},
	}
	for _, tc := range cases {
		if got := FormatScalar(tc.value); got != tc.want {
			t.Errorf("FormatScalar(%#v) = %q, want %q", tc.value, got, tc.want)
		}
		if got := FormatAttr(tc.value); got != tc.want {
			t.Errorf("FormatAttr(%#v) = %q, want %q", tc.value, got, tc.want)
		}
	}
}
