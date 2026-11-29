package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/dVoo/reqmd/internal/exporter"
	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/reporter"
	"github.com/dVoo/reqmd/internal/spec"

	"github.com/spf13/cobra"
)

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
func (s session) load(root string, flags specFlags, parse parser.ParseOptions, disjointAttrs []string) (*spec.Result, error) {
	res, err := spec.Load(root, spec.Options{
		Parse:         parse,
		Filter:        flags.filterExpr,
		RelaxedFilter: flags.relaxedFilter,
		ResultsPaths:  flags.resultsPaths,
		DisjointAttrs: disjointAttrs,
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
