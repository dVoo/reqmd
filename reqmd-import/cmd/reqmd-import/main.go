// Command reqmd-import renders a reqmd-import/v1 exchange bundle into reqmd
// documents (schema.yaml + .md) that the reqmd CLI can validate.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/dVoo/reqmd/reqmd-import/internal/cli"
)

// version is overridden at release time via:
//
//	go build -ldflags "-X main.version=v0.1.0"
//
// When empty (dev builds), `reqmd-import --version` reports "(devel)".
var version string

func main() {
	root := cli.NewRootCmd(version)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitCode(err))
	}
}

// exitCode maps an error to the process exit code: an error that carries one
// decides (2 for a failure to read the bundle or write the tree, and for a
// wrong invocation), and every other failure is a verdict about the bundle.
func exitCode(err error) int {
	var coder interface{ ExitCode() int }
	if errors.As(err, &coder) {
		return coder.ExitCode()
	}
	return 1
}
