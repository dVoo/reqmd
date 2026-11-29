package cli

import (
	"github.com/spf13/cobra"
)

// outputDirPerm keeps output directories readable by the exporting user's
// group, following the CLI's 0750 convention.
const outputDirPerm = 0o750

// newExportCmd builds the `reqmd export` command with its subcommands.
func newExportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export requirements to CSV, HTML, JSON, or graph",
	}
	cmd.AddCommand(newCsvCmd())
	cmd.AddCommand(newHTMLCmd())
	cmd.AddCommand(newJSONCmd())
	cmd.AddCommand(newGraphCmd())
	return cmd
}
