package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/dVoo/reqmd/reqmd-code/internal/extract"
)

// exitCodeErr is a stand-in for any error that carries its own process code.
type exitCodeErr struct{}

func (exitCodeErr) Error() string { return "boom" }

func (exitCodeErr) ExitCode() int { return 2 }

// TestExitCode pins the contract both tool binaries share: an error carrying an
// ExitCode decides it, a wrapped one is unwrapped, and everything else is a
// verdict about the data (1) — never a silent 0.
func TestExitCode(t *testing.T) {
	cases := map[string]struct {
		err  error
		want int
	}{
		"nil-free data error": {errors.New("invalid reqmd:trace references"), 1},
		"environment error":   {&extract.EnvError{Err: errors.New("does not exist")}, 2},
		"wrapped env error":   {fmt.Errorf("run: %w", &extract.EnvError{Err: errors.New("walk")}), 2},
		"foreign exit coder":  {exitCodeErr{}, 2},
	}
	for name, tc := range cases {
		if got := exitCode(tc.err); got != tc.want {
			t.Errorf("%s: exitCode = %d, want %d", name, got, tc.want)
		}
	}
}
