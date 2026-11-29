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
			res, err := s.load(args[0], flags, parser.ParseOptions{})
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

			// A flat output directory needs one unique file name per document:
			// two documents whose directories share a leaf name would otherwise
			// resolve to the same path and one document's rows would vanish.
			var names map[string]string
			if outputDir != "" {
				names = exporter.CSVOutputPaths(res.Docs)
			}

			for _, doc := range res.ExportDocs {
				props := doc.Properties
				outPath := filepath.Base(doc.Path) + exporter.CSVSuffix

				if outputDir != "" {
					name, ok := names[doc.Path]
					if !ok {
						return fmt.Errorf("resolving output name for %s: no unique file name", doc.Path)
					}
					outPath = filepath.Join(outputDir, name)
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
		"Adds Verdict, Verdict Source, and Verdict Cases columns.")
	return cmd
}
