package cli

import (
	"strings"
	"testing"
)

// TestVersionFlagAlwaysExists pins that --version is always available. cobra
// omits the flag when the version string is empty, which is exactly what a
// plain `go build` produces, so before this a dev build answered
// "unknown flag: --version".
func TestVersionFlagAlwaysExists(t *testing.T) {
	cases := []struct{ version, want string }{
		{"", "(devel)"},
		{"v0.4-alpha", "v0.4-alpha"},
	}
	for _, tc := range cases {
		out, err := runCmd(t, NewRootCmd(tc.version), "--version")
		if err != nil {
			t.Fatalf("--version with version=%q: %v", tc.version, err)
		}
		if !strings.Contains(out, tc.want) {
			t.Errorf("--version with version=%q printed %q, want it to contain %q", tc.version, out, tc.want)
		}
	}
}
