package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewRootCmd builds the root cobra command. version is injected at build time
// via -ldflags "-X main.version=..."; a dev build reports "(devel)" so
// --version always exists.
func NewRootCmd(version string) *cobra.Command {
	if version == "" {
		version = "(devel)"
	}
	cmd := &cobra.Command{
		Use:   "reqmd",
		Short: "Requirement specification tool — check, watch, ls, stats, export, serve, baseline, repin, init, skill",
		Long: `reqmd — requirement specification tool

reqmd is a CLI tool for authoring, validating, and exporting
requirement specifications stored in Markdown files with embedded
reqmd blocks validated against JSON Schema (YAML-serialized).

Run "reqmd serve <dir>" for a live-reloading HTML preview, or
"reqmd export html <dir>" to write standalone HTML pages.`,
		Example: `  reqmd check spec/
  reqmd ls spec/
  reqmd export csv spec/`,
		Version:       version,
		SilenceErrors: true,
		SilenceUsage:  true,
	}

	cmd.AddCommand(newCheckCmd())
	cmd.AddCommand(newWatchCmd())
	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newStatsCmd())
	cmd.AddCommand(newInitCmd())
	cmd.AddCommand(newSkillCmd())
	cmd.AddCommand(newServeCmd())
	cmd.AddCommand(newBaselineCmd())
	cmd.AddCommand(newExportCmd())
	cmd.AddCommand(newRepinCmd())

	usageOnArgError(cmd)
	addSchemaDirFlag(cmd)

	return cmd
}

// usageOnArgError makes every command's argument-count failure print its usage
// line. Root sets SilenceUsage, so cobra's bare "accepts 1 arg(s), received 0"
// would otherwise leave the caller without the command's syntax.
func usageOnArgError(cmd *cobra.Command) {
	if inner := cmd.Args; inner != nil {
		cmd.Args = func(c *cobra.Command, args []string) error {
			if err := inner(c, args); err != nil {
				return fmt.Errorf("%w\n\nUsage:\n  %s", err, c.UseLine())
			}
			return nil
		}
	}
	for _, sub := range cmd.Commands() {
		usageOnArgError(sub)
	}
}
