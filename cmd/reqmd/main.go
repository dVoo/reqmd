// Command reqmd validates and exports requirement specifications stored in
// Markdown files with embedded reqmd blocks.
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"strconv"
	"strings"

	"github.com/dVoo/reqmd/internal/cli"
	"github.com/dVoo/reqmd/internal/reporter"
)

// version is overridden at release time via:
//
//	go build -ldflags "-X main.version=v0.1.0"
//
// When empty (dev builds), `reqmd --version` reports "(devel)".
var version string

func main() {
	stop := startProfiles()
	code := run()
	stop()
	os.Exit(code)
}

// run executes the command tree and returns the process exit code. Keeping it
// separate from main is what lets main flush a requested profile before
// exiting: os.Exit skips deferred calls.
// defaultGCPercent is the GC target for a run where the user did not choose
// one. Go's default of 100 costs 14 % of process CPU in the collector on a
// 100k-requirement check (12 cycles, 358 ms of pause, measured), because every
// cycle marks a ~370 MB live tree; at 200 the collector costs 6.9 % and 194 ms
// of pause for ~18 % more RSS at 100k (+123 MB at 200k). 400 buys a further
// 2-3 % of CPU for another 40 % of RSS, which is opt-in territory.
const defaultGCPercent = 200

func run() int {
	// REQMD_GOGC overrides the collector target (an integer percentage, or
	// "off" to disable the collector entirely — which only pays off when the
	// tree already fits comfortably in RAM).
	if v := os.Getenv("REQMD_GOGC"); v != "" {
		applyGCPercent(v)
	} else {
		debug.SetGCPercent(defaultGCPercent)
	}

	root := cli.NewRootCmd(version)

	err := root.Execute()
	if err == nil {
		return 0
	}

	// Matched by concrete type on purpose: *exec.ExitError also has an ExitCode
	// method, so matching on the method alone let a failed git or tar call inside
	// a wrapped error hijack the process exit code (128) and replace the real
	// message with "exit status 128".
	if exitErr, ok := errors.AsType[*reporter.ExitCodeError](err); ok {
		fmt.Fprintln(os.Stderr, exitErr)
		return exitErr.ExitCode()
	}

	fmt.Fprintln(os.Stderr, err)
	return 1
}

// applyGCPercent parses a REQMD_GOGC value. "off" (and Go's own -1 spelling)
// disables the collector; anything unparsable leaves the default in place and
// says so, instead of silently ignoring the request.
func applyGCPercent(v string) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "off", "disable", "disabled":
		debug.SetGCPercent(-1)
		return
	}
	pct, err := strconv.Atoi(v)
	if err != nil {
		fmt.Fprintf(os.Stderr, "REQMD_GOGC=%q: expected a percentage or \"off\"; keeping the default\n", v)
		return
	}
	debug.SetGCPercent(pct)
}

// startProfiles honours REQMD_CPUPROFILE and REQMD_MEMPROFILE (pprof output
// paths) so a maintainer can profile a real run without a separate build. Both
// are unset in normal use, and the returned stop function is a no-op then.
func startProfiles() func() {
	cpuPath := os.Getenv("REQMD_CPUPROFILE")
	memPath := os.Getenv("REQMD_MEMPROFILE")
	if cpuPath == "" && memPath == "" {
		return func() {}
	}

	var cpuFile, memFile *os.File
	if cpuPath != "" {
		f, err := os.Create(cpuPath)
		if err == nil {
			if startErr := pprof.StartCPUProfile(f); startErr == nil {
				cpuFile = f
			} else {
				_ = f.Close()
				fmt.Fprintf(os.Stderr, "starting CPU profile: %v\n", startErr)
			}
		} else {
			fmt.Fprintf(os.Stderr, "creating CPU profile %s: %v\n", cpuPath, err)
		}
	}
	if memPath != "" {
		f, err := os.Create(memPath)
		if err == nil {
			memFile = f
		} else {
			fmt.Fprintf(os.Stderr, "creating heap profile %s: %v\n", memPath, err)
		}
	}

	return func() {
		if cpuFile != nil {
			pprof.StopCPUProfile()
			_ = cpuFile.Close()
		}
		if memFile != nil {
			// Profile the live heap the run actually left behind.
			runtime.GC()
			if err := pprof.WriteHeapProfile(memFile); err != nil {
				fmt.Fprintf(os.Stderr, "writing heap profile: %v\n", err)
			}
			_ = memFile.Close()
		}
	}
}
