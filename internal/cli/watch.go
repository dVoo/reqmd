package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/reporter"
	"github.com/dVoo/reqmd/internal/workspace"

	"github.com/spf13/cobra"
)

// watchEvent is one NDJSON line of `watch --json`: one line per check cycle, so
// an editor or IDE can drive a status bar without parsing the full report. The
// findings themselves are one `check --json` away.
type watchEvent struct {
	Event   string `json:"event"` // "initial" | "update" | "error"
	Changed int    `json:"changed"`
	// Reqs, Errors and Warnings describe the report the cycle published. An
	// error event publishes none (the cycle could not be applied and the last
	// good report is still the current one), so they are 0 by construction
	// there rather than a measurement of the tree.
	Reqs     int `json:"reqs"`
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
	// ExitCode is the code the same tree would fail with in a cold run. An error
	// event carries 1: the cycle could not be applied at all, which is a
	// command-level failure, not a verdict on the requirements.
	ExitCode   int   `json:"exit_code"`
	DurationMS int64 `json:"duration_ms"`
	// Error carries the failure of a cycle that could not be applied
	// (event "error"), so a consumer never mistakes a broken tree for an idle
	// one.
	Error string `json:"error,omitempty"`
}

func newWatchCmd() *cobra.Command {
	var (
		flags          specFlags
		disjointChecks []string
		ignoreCodes    []string
		jsonOutput     bool
		strict         bool
		debounce       time.Duration
	)

	cmd := &cobra.Command{
		Use:   "watch <root>",
		Short: "Re-check the tree incrementally on every file change",
		Long: `Keep the whole tree resident and re-check it on every file change.

An edit re-parses only the file that changed, but every check still runs
against the complete tree, so trace references across documents resolve
exactly as in a cold check. Once it has started, the process stays in the
foreground until Ctrl-C and never exits non-zero: a watch session reports what
is wrong and keeps watching, because the developer is about to fix it. A
session that cannot start at all (an unreadable root, an unusable --schema-dir, a
--filter that does not compile against the schemas on disk) exits 1 like any
other command, because nothing was checked.

The policy flags are exactly those of ` + "`reqmd check`" + `. With --json, one
NDJSON event is written per cycle (initial, then one per change batch), plus one
error event for a cycle that could not be applied (a --filter that stopped
compiling against the schemas, say); that event carries exit_code 1. Such a
cycle leaves the previous report and exit code untouched rather than reporting a
tree it could not check, the session stays alive, and the next cycle that can be
applied re-reads the tree and converges on what a cold check reports.`,
		Example: `  reqmd watch spec/
  reqmd watch spec/ --json --strict --ignore version-pin
  reqmd watch spec/ --json --debounce 500ms`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runWatch(args[0], checkOptions{
				resultsPaths:   flags.resultsPaths,
				filterExpr:     flags.filterExpr,
				relaxedFilter:  flags.relaxedFilter,
				disjointChecks: disjointChecks,
				ignoreCodes:    ignoreCodes,
				jsonOutput:     jsonOutput,
				strict:         strict,
				schemaDirs:     schemaDirectories(cmd),
			}, debounce, cmd.OutOrStdout())
		},
	}

	flags.register(cmd,
		"Filter requirements using an expr-lang expression. Only matching requirements are checked and reported.",
		outcomeChecksUsage)
	addDisjointCheckFlag(cmd, &disjointChecks)
	cmd.Flags().StringArrayVar(&ignoreCodes, "ignore", nil, "Drop findings with this graph check code (e.g. version-pin, unbound-result) before the report and the exit code. Repeatable.")
	cmd.Flags().BoolVar(&strict, "strict", false, "Mark warnings as failures in the --json exit_code.")
	cmd.Flags().DurationVar(&debounce, "debounce", defaultDebounce, debounceUsage)
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Emit one NDJSON event per check cycle")
	return cmd
}

// runWatch keeps the tree resident and re-checks incrementally until Ctrl-C.
// Once the session has started it never returns a failure exit code: a watch
// session reports what is wrong and keeps watching, because the developer is
// about to fix it. A session that cannot start returns the failure, because
// nothing was checked.
func runWatch(root string, opts checkOptions, debounce time.Duration, out io.Writer) error {
	ctx, cancel := signalContext()
	defer cancel()
	return runWatchContext(ctx, root, opts, debounce, out)
}

// runWatchContext is runWatch with a caller-owned context, so the resident loop
// can be driven (and stopped) without a process signal.
func runWatchContext(ctx context.Context, root string, opts checkOptions, debounce time.Duration, out io.Writer) error {
	ws, res, err := workspace.Open(workspace.Options{
		Root:           root,
		ResultsPaths:   opts.resultsPaths,
		FilterExpr:     opts.filterExpr,
		DisjointChecks: opts.disjointChecks,
		RelaxedFilter:  opts.relaxedFilter,
		Strict:         opts.strict,
		IgnoreCodes:    opts.ignoreCodes,
		SchemaDirs:     opts.schemaDirs,
	})
	if err != nil {
		return err
	}
	filter.WriteWarnings(os.Stderr, ws.FilterWarnings())

	if opts.jsonOutput {
		if err := writeWatchEvent(out, "initial", res, ws.Report()); err != nil {
			return err
		}
	} else {
		if err := ws.Report().FormatTo(out); err != nil {
			return fmt.Errorf("writing report: %w", err)
		}
		fmt.Fprintf(out, "[%s] initial check: %d reqs, %d errors, %d warnings (%s) — watching...\n",
			time.Now().Format("15:04:05"), res.Reqs, res.Errors, res.Warnings, formatMS(res.Duration))
	}

	return watchChanges(ctx, workspace.WatchOptions{
		Root:         root,
		ResultsPaths: opts.resultsPaths,
		ExtraDirs:    ws.WatchDirs,
		Debounce:     debounce,
	}, func(cs workspace.ChangeSet) error {
		res, err := ws.Apply(cs)
		if err != nil {
			if opts.jsonOutput {
				// The NDJSON channel is the machine-readable one: a cycle that
				// could not be applied must reach the consumer, or it keeps the
				// last good counts forever while the tree stopped being checkable.
				if writeErr := writeWatchError(out, err); writeErr != nil {
					return writeErr
				}
			}
			return err
		}
		if opts.jsonOutput {
			return writeWatchEvent(out, "update", res, ws.Report())
		}
		printWatchUpdate(out, res, ws.Report())
		return nil
	})
}

// printWatchUpdate prints one incremental cycle: a one-line summary followed by
// the findings that are active now. The full per-requirement report is
// deliberately not reprinted — on a large tree it would drown the terminal.
func printWatchUpdate(out io.Writer, res workspace.Result, report *reporter.Report) {
	if res.Changed == 0 && !res.Results {
		return
	}
	fmt.Fprintf(out, "[%s] %s changed (%s): %d errors, %d warnings\n",
		time.Now().Format("15:04:05"), changeLabel(res), formatMS(res.Duration), res.Errors, res.Warnings)

	for _, ve := range report.ValErrors {
		fmt.Fprintf(out, "  ❌  %s  %s\n", ve.ReqID, ve.Message)
	}
	for _, pe := range report.ParseErrors {
		fmt.Fprintf(out, "  ❌  %s  %s\n", pe.File, pe.Message)
	}
	for _, gc := range report.GraphChecks {
		if gc.Level == graph.LevelInfo {
			continue
		}
		prefix := "⚠"
		if gc.Level == graph.LevelError {
			prefix = "❌"
		}
		label := gc.ReqID
		if label == "" {
			label = gc.File
		}
		fmt.Fprintf(out, "  %s  %s  %s\n", prefix, label, gc.Message)
	}
}

// writeWatchEvent emits one compact NDJSON line for the cycle.
func writeWatchEvent(out io.Writer, event string, res workspace.Result, report *reporter.Report) error {
	return writeWatchLine(out, watchEvent{
		Event:   event,
		Changed: res.Changed,
		Reqs:    report.TotalReqs,
		// res.Errors already includes the Pass 1 and parse errors (workspace
		// Result counts them for every cycle), so adding them here would
		// double-count them in every NDJSON event.
		Errors:     res.Errors,
		Warnings:   res.Warnings,
		ExitCode:   report.ExitCode(),
		DurationMS: res.Duration.Milliseconds(),
	})
}

// writeWatchError emits the event for a cycle that could not be applied. Its
// exit_code is the one a cold run over the same tree fails with: a cycle that
// cannot be applied is a command-level failure (most often a --filter that no
// longer compiles against the schemas), which is exit 1, never a verdict on the
// requirements and never 0 — a consumer must not read "0 errors, exit 0" while
// the tree stopped being checkable.
func writeWatchError(out io.Writer, err error) error {
	return writeWatchLine(out, watchEvent{Event: "error", ExitCode: 1, Error: err.Error()})
}

// writeWatchLine writes one marshalled NDJSON line.
func writeWatchLine(out io.Writer, ev watchEvent) error {
	b, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("encoding watch event: %w", err)
	}
	if _, err := fmt.Fprintf(out, "%s\n", b); err != nil {
		return fmt.Errorf("writing watch event: %w", err)
	}
	return nil
}
