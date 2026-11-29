package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/reporter"
	"github.com/dVoo/reqmd/internal/workspace"
)

// watchEvent is one NDJSON line of `check --watch --json`: one line per check
// cycle, so an editor or IDE can drive a status bar without parsing the full
// report. The findings themselves are one `check --json` away.
type watchEvent struct {
	Event      string `json:"event"` // "initial" | "update"
	Changed    int    `json:"changed"`
	Reqs       int    `json:"reqs"`
	Errors     int    `json:"errors"`
	Warnings   int    `json:"warnings"`
	ExitCode   int    `json:"exit_code"`
	DurationMS int64  `json:"duration_ms"`
}

// runWatch keeps the tree resident and re-checks incrementally until Ctrl-C.
// It never returns a failure exit code: a watch session reports what is wrong
// and keeps watching, because the developer is about to fix it.
func runWatch(root string, opts checkOptions, debounce time.Duration, out io.Writer) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	ws, res, err := workspace.Open(workspace.Options{
		Root:                 root,
		ResultsPaths:         opts.resultsPaths,
		FilterExpr:           opts.filterExpr,
		DisjointChecks:       opts.disjointChecks,
		RelaxedFilter:        opts.relaxedFilter,
		RelaxedVersions:      opts.relaxedVersions,
		Strict:               opts.strict,
		IgnoreUnboundResults: opts.ignoreUnboundResults,
		KeepBodies:           false,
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

	changes, err := workspace.Watch(ctx, workspace.WatchOptions{
		Root:         root,
		ResultsPaths: opts.resultsPaths,
		Debounce:     debounce,
		Logf: func(format string, args ...any) {
			fmt.Fprintf(os.Stderr, "[%s] %s\n", time.Now().Format("15:04:05"), fmt.Sprintf(format, args...))
		},
	})
	if err != nil {
		return fmt.Errorf("watching %s: %w", root, err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case cs, ok := <-changes:
			if !ok {
				return nil
			}
			res, applyErr := ws.Apply(cs)
			if applyErr != nil {
				fmt.Fprintf(os.Stderr, "[%s] %v\n", time.Now().Format("15:04:05"), applyErr)
				continue
			}
			if opts.jsonOutput {
				if werr := writeWatchEvent(out, "update", res, ws.Report()); werr != nil {
					return werr
				}
				continue
			}
			printWatchUpdate(out, res, ws.Report())
		}
	}
}

// printWatchUpdate prints one incremental cycle: a one-line summary followed by
// the findings that are active now. The full per-requirement report is
// deliberately not reprinted — on a large tree it would drown the terminal.
func printWatchUpdate(out io.Writer, res workspace.Result, report *reporter.Report) {
	if res.Changed == 0 {
		return
	}
	unit := "files"
	if res.Changed == 1 {
		unit = "file"
	}
	fmt.Fprintf(out, "[%s] %d %s changed (%s): %d errors, %d warnings\n",
		time.Now().Format("15:04:05"), res.Changed, unit, formatMS(res.Duration), res.Errors, res.Warnings)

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
	ev := watchEvent{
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
	}
	b, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("encoding watch event: %w", err)
	}
	if _, err := fmt.Fprintf(out, "%s\n", b); err != nil {
		return fmt.Errorf("writing watch event: %w", err)
	}
	return nil
}

// formatMS renders a duration as whole milliseconds.
func formatMS(d time.Duration) string {
	return fmt.Sprintf("%dms", d.Milliseconds())
}
