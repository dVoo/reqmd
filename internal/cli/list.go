package cli

import (
	"io"

	"github.com/dVoo/reqmd/internal/reporter"

	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	var jsonOutput bool
	var flags specFlags

	cmd := &cobra.Command{
		Use:     "ls <dir>",
		Aliases: []string{"list", "l"},
		Short:   "List all requirements and sections as a table",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s := newSession(cmd, jsonOutput)
			res, err := s.load(args[0], flags, listingParseOptions(flags.filterExpr))
			if err != nil {
				return err
			}
			summaries := buildDocSummaries(res.ExportDocs)
			return s.writeOutput(
				func(w io.Writer) error { return reporter.FormatListJSONTo(w, summaries) },
				func(w io.Writer) error { return reporter.FormatListTo(w, summaries) },
			)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	flags.register(cmd, "Filter requirements using an expr-lang expression. Only matching requirements are listed.", "")
	return cmd
}
