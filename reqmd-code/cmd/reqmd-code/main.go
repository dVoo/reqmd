// Command reqmd-code extracts source-code symbols into a reqmd-import/v1
// exchange bundle, which reqmd-import renders into reqmd requirement files.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/dVoo/reqmd/reqmd-code/internal/cli"
)

// version is overridden at release time via:
//
//	go build -ldflags "-X main.version=v0.1.0"
//
// When empty (dev builds), `reqmd-code --version` reports "(devel)".
var version string

func main() {
	root := cli.NewRootCmd(version)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitCode(err))
	}
}

// exitCode maps an error to the process exit code: an error that carries one
// decides (2 for an EnvError: the bytes could not be read or written), and
// every other failure is a verdict about the data the run produced.
func exitCode(err error) int {
	var coder interface{ ExitCode() int }
	if errors.As(err, &coder) {
		return coder.ExitCode()
	}
	return 1
}
