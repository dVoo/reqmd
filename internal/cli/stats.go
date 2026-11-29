package cli

import (
	"io"

	"github.com/dVoo/reqmd/internal/reporter"

	"github.com/spf13/cobra"
)

func newStatsCmd() *cobra.Command {
	var jsonOutput bool
	var flags specFlags

	cmd := &cobra.Command{
		Use:   "stats <dir>",
		Short: "Show attribute-value statistics per document",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s := newSession(cmd, jsonOutput)
			res, err := s.load(args[0], flags, listingParseOptions(flags.filterExpr), nil)
			if err != nil {
				return err
			}
			summaries := buildDocSummaries(res.ExportDocs)
			totalReqs := 0
			for _, sum := range summaries {
				totalReqs += sum.ReqCount
			}
			return s.writeOutput(
				func(w io.Writer) error { return reporter.FormatStatsJSONTo(w, summaries, totalReqs) },
				func(w io.Writer) error { return reporter.FormatStatsTo(w, summaries, totalReqs) },
			)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	flags.register(cmd, "Filter requirements using an expr-lang expression. Only matching requirements are counted in stats.", "")
	return cmd
}
