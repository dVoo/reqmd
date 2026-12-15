package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/dVoo/reqmd/internal/exporter"
	"github.com/dVoo/reqmd/internal/parser"

	"github.com/spf13/cobra"
)

// jsonTable names the four NDJSON files written by `export json`.
const (
	tableRequirements = "requirements.ndjson"
	tableTraces       = "traces.ndjson"
	tableResults      = "results.ndjson"
	tableFindings     = "findings.ndjson"
)

func newJSONCmd() *cobra.Command {
	var outputDir string
	var flags specFlags

	cmd := &cobra.Command{
		Use:   "json <dir>",
		Short: "Export requirements, traces, verdicts, and findings as NDJSON tables",
		Long: `Export the whole spec tree as flat NDJSON tables for reporting platforms
(Databricks, Snowflake, BigQuery, and similar) to ingest directly.

Four files are written, one JSON object per line:

  requirements.ndjson  one row per authored requirement (sections and
                       synthetic verification-result nodes are not emitted);
                       'type' is the document type token, not a node kind
  traces.ndjson        one row per declared trace reference of an exported
                       requirement
  results.ndjson       one row per measure verdict; always written, empty
                       without --results
  findings.ndjson      one row per check finding

The output is a pure function of the tree plus any --results, so repeated
exports of the same tree are byte-identical.

With --filter, requirements.ndjson and traces.ndjson are both limited to the
matching requirements. Trace refs still resolve against the full tree, and
findings.ndjson reports filter-aware results (same semantics as the CSV and
HTML exports).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := args[0]
			s := newSession(cmd, false)
			res, err := s.load(root, flags, parser.ParseOptions{DropBodies: true})
			if err != nil {
				return err
			}
			// A failed export ships no truncated tables: the tree's parse errors are
			// already reported and the run exits 2, so nothing is written at all
			// rather than a partial set next to stale siblings.
			if len(res.ParseErrors) > 0 {
				return nil
			}

			// ordinals is keyed off the unfiltered docs so a --filtered export
			// keeps the authored numbering instead of compressing it.
			ordinals := make(map[string]int)
			for i := range res.Docs {
				for pos, req := range res.Docs[i].Requirements() {
					ordinals[req.ID] = pos + 1
				}
			}

			// One graph build feeds all three derived tables: traces, verdicts,
			// and findings.
			var exp exporter.JSON
			if res.HasResults {
				exp.SetVerdicts(verdictsFromGraph(res.Graph))
			}

			outDir := outputDir
			if outDir == "" {
				outDir = root
			}
			if err := os.MkdirAll(outDir, outputDirPerm); err != nil {
				return fmt.Errorf("creating output directory: %w", err)
			}

			tables := []struct {
				write func(w *bufio.Writer) error
				name  string
			}{
				{name: tableRequirements, write: func(w *bufio.Writer) error {
					return exp.ExportRequirements(w, res.ExportDocs, ordinals)
				}},
				{name: tableTraces, write: func(w *bufio.Writer) error {
					return exp.ExportTraces(w, res.ExportDocs, res.Graph)
				}},
				{name: tableResults, write: func(w *bufio.Writer) error {
					return exp.ExportResults(w, res.Graph)
				}},
				{name: tableFindings, write: func(w *bufio.Writer) error {
					return exp.ExportFindings(w, res.Graph)
				}},
			}

			for _, t := range tables {
				outPath := filepath.Join(outDir, t.name)
				err := writeOutputFile(outPath, outputFilePerm, func(w io.Writer) error {
					bw := bufio.NewWriter(w)
					if err := t.write(bw); err != nil {
						return err
					}
					return bw.Flush()
				})
				if err != nil {
					return err
				}
				fmt.Fprintf(os.Stderr, "Wrote %s\n", outPath)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory for the NDJSON tables (default: the exported tree root)")
	flags.register(cmd,
		"Filter requirements using an expr-lang expression. Only matching requirements are written to requirements.ndjson.",
		"Emits results.ndjson.")
	return cmd
}
