package main

import (
	"errors"
	"fmt"
	"testing"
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
		"data error":         {errors.New(`kind "bogus" is not one of requirement, section`), 1},
		"wrapped data error": {fmt.Errorf("decode bundle: %w", errors.New("unknown field")), 1},
		"exit coder":         {exitCodeErr{}, 2},
		"wrapped exit coder": {fmt.Errorf("render: %w", exitCodeErr{}), 2},
	}
	for name, tc := range cases {
		if got := exitCode(tc.err); got != tc.want {
			t.Errorf("%s: exitCode = %d, want %d", name, got, tc.want)
		}
	}
}
