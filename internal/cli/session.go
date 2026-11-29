package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/dVoo/reqmd/internal/exporter"
	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/reporter"
	"github.com/dVoo/reqmd/internal/spec"
	"github.com/dVoo/reqmd/internal/workspace"

	"github.com/spf13/cobra"
)

// defaultDebounce is the file-event debounce both resident commands use.
const defaultDebounce = 200 * time.Millisecond

// session is the load-then-run step every tree-reading command shares. It owns
// the output stream the command writes to, so report formatting and its error
// wording are not re-implemented per command.
type session struct {
	out        io.Writer
	jsonOutput bool
}

// newSession binds a command's output stream and report format.
func newSession(cmd *cobra.Command, jsonOutput bool) session {
	return session{out: cmd.OutOrStdout(), jsonOutput: jsonOutput}
}

// load runs spec.Load with the flags the user set and reports filter warnings.
func (s session) load(root string, flags specFlags, parse parser.ParseOptions) (*spec.Result, error) {
	res, err := spec.Load(root, spec.Options{
		Parse:         parse,
		Filter:        flags.filterExpr,
		RelaxedFilter: flags.relaxedFilter,
		ResultsPaths:  flags.resultsPaths,
	})
	if err != nil {
		return nil, err
	}
	filter.WriteWarnings(os.Stderr, res.FilterWarnings)
	return res, nil
}

// writeOutput writes the report in the format the flags selected, so a command
// only says what to write, not how a write failure is worded.
func (s session) writeOutput(writeJSON, writeText func(io.Writer) error) error {
	write := writeText
	if s.jsonOutput {
		write = writeJSON
	}
	if err := write(s.out); err != nil {
		return fmt.Errorf("writing output: %w", err)
	}
	return nil
}

// watchChanges runs the resident loop every watch-mode command shares: it opens
// the file watch and hands each change batch to apply until ctx is canceled. A
// failed apply is reported and the loop keeps watching, because the developer is
// about to fix it.
func watchChanges(ctx context.Context, opts workspace.WatchOptions, apply func(workspace.ChangeSet) error) error {
	opts.Logf = logStamp
	changes, err := workspace.Watch(ctx, opts)
	if err != nil {
		return fmt.Errorf("watching %s: %w", opts.Root, err)
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case cs, ok := <-changes:
			if !ok {
				return nil
			}
			if err := apply(cs); err != nil {
				logStamp("%v", err)
			}
		}
	}
}

// logStamp writes one timestamped progress line to stderr.
func logStamp(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[%s] %s\n", time.Now().Format("15:04:05"), fmt.Sprintf(format, args...))
}

// signalContext returns a context cancelled on Ctrl-C or a termination request,
// so a resident command stops on `kill` as well as on ^C.
func signalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

// formatMS renders a duration as whole milliseconds.
func formatMS(d time.Duration) string {
	return fmt.Sprintf("%dms", d.Milliseconds())
}

// changeLabel names what one cycle moved. A results-only cycle re-reads no
// document file but does change verdicts and counts, so it must not be
// reported as "0 files changed".
func changeLabel(res workspace.Result) string {
	var parts []string
	if res.Changed > 0 {
		unit := "files"
		if res.Changed == 1 {
			unit = "file"
		}
		parts = append(parts, fmt.Sprintf("%d %s", res.Changed, unit))
	}
	if res.Results {
		parts = append(parts, "results")
	}
	return strings.Join(parts, " + ")
}

// exitOnFindings maps a report exit code to the process status: a clean run is
// no error, findings are carried by reporter.ExitCodeError which main translates.
func exitOnFindings(code int) error {
	if code == 0 {
		return nil
	}
	return &reporter.ExitCodeError{Code: code}
}

// verdictsFromGraph adapts the graph's measure verdicts for the exporters.
func verdictsFromGraph(g *graph.Graph) map[string]exporter.VerdictInfo {
	verdicts := make(map[string]exporter.VerdictInfo)
	for id, v := range g.MeasureVerdicts() {
		verdicts[id] = exporter.VerdictInfoFromGraph(v)
	}
	return verdicts
}
