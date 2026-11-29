package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/dVoo/reqmd/internal/exporter"
	"github.com/dVoo/reqmd/internal/parser"

	"github.com/spf13/cobra"
)

func newCsvCmd() *cobra.Command {
	var outputDir string
	var flags specFlags

	cmd := &cobra.Command{
		Use:   "csv <dir>",
		Short: "Export requirements to CSV format",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s := newSession(cmd, false)
			// Only matching requirements are exported; the graph the verdicts
			// come from is built over the full tree, so trace links resolve.
			res, err := s.load(args[0], flags, parser.ParseOptions{}, nil)
			if err != nil {
				return err
			}

			var exp exporter.CSV
			if res.HasResults {
				exp.SetVerdicts(verdictsFromGraph(res.Graph))
			}

			if outputDir != "" {
				if err := os.MkdirAll(outputDir, outputDirPerm); err != nil {
					return fmt.Errorf("creating output directory: %w", err)
				}
			}

			for _, doc := range res.ExportDocs {
				props := doc.Properties
				dirName := filepath.Base(doc.Path)
				outPath := dirName + "-requirements.csv"

				if outputDir != "" {
					outPath = filepath.Join(outputDir, outPath)
				} else {
					outPath = filepath.Join(doc.Path, outPath)
				}

				f, err := os.Create(outPath)
				if err != nil {
					return fmt.Errorf("creating %s: %w", outPath, err)
				}

				// Close reports the last write error, so both are collected before
				// deciding what to report: a truncated file must not look exported.
				writeErr := exp.Export(f, doc, props)
				closeErr := f.Close()
				if writeErr != nil {
					return fmt.Errorf("exporting %s: %w", doc.Path, writeErr)
				}
				if closeErr != nil {
					return fmt.Errorf("closing %s: %w", outPath, closeErr)
				}
				fmt.Fprintf(os.Stderr, "Wrote %s\n", outPath)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory for CSV files")
	flags.register(cmd,
		"Filter requirements using an expr-lang expression. Only matching requirements are exported.",
		"Load ephemeral verification results (CTRF or manual) to add Verdict, Verdict Source, and Verdict Cases columns. Repeatable.")
	return cmd
}
