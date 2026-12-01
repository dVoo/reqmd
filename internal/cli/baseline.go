package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"

	"github.com/dVoo/reqmd/internal/diff"
	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/reporter"

	"github.com/spf13/cobra"
)

func newBaselineCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "baseline",
		Short: "Baseline management",
	}
	cmd.AddCommand(newBaselineDiffCmd())
	return cmd
}

func newBaselineDiffCmd() *cobra.Command {
	var (
		jsonOutput    bool
		filterExpr    string
		relaxedFilter bool
	)

	cmd := &cobra.Command{
		Use:   "diff <root> <refA> [<refB>]",
		Short: "Compare requirements between two git refs",
		Long: `Compare requirement specifications between two git refs.

Extracts the spec tree at each ref from the repository at <root>, parses all
requirements, and produces a semantic diff showing added, removed, and
modified requirements with attribute-level detail. <refB> defaults to HEAD.

With --filter, both snapshots are scoped to matching requirements before
diffing.`,
		Example: `  reqmd baseline diff . v1.0 v2.0
  reqmd baseline diff . v1.0 v2.0 --json
  reqmd baseline diff . v1.0 v2.0 --filter '"Base" in variant'`,
		Args: cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBaselineDiff(cmd, args, baselineDiffOptions{
				jsonOutput:    jsonOutput,
				filterExpr:    filterExpr,
				relaxedFilter: relaxedFilter,
			})
		},
	}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	cmd.Flags().StringVar(&filterExpr, "filter", "", "Filter both snapshots using an expr-lang expression before diffing.")
	addRelaxedFilterFlag(cmd, &relaxedFilter)
	return cmd
}

// baselineDiffOptions are the flags of `baseline diff`.
type baselineDiffOptions struct {
	jsonOutput    bool
	filterExpr    string
	relaxedFilter bool
}

func runBaselineDiff(cmd *cobra.Command, args []string, opts baselineDiffOptions) error {
	root := args[0]
	tag1, tag2 := args[1], "HEAD"
	if len(args) > 2 {
		tag2 = args[2]
	}

	// Validate we're in a git repo.
	if err := exec.CommandContext(context.Background(), "git", "-C", root, "rev-parse", "--is-inside-work-tree").Run(); err != nil {
		return fmt.Errorf("baseline diff requires a git repository")
	}

	// Each snapshot builds its own registry from the invocation's explicit schema
	// directories, so a tag tree reads its own vendored bytes.
	schemaDirs := schemaDirectories(cmd)
	docs1, schemas1, err := parser.DiscoverAtTag(root, tag1, schemaDirs)
	if err != nil {
		return snapshotFailure(cmd, tag1, err)
	}

	docs2, schemas2, err := parser.DiscoverAtTag(root, tag2, schemaDirs)
	if err != nil {
		return snapshotFailure(cmd, tag2, err)
	}

	// Apply --filter to both snapshots if active. The expression is compiled
	// once against the union of both snapshots so an attribute introduced by
	// the newer ref is declared, and relaxed-mode warnings are printed once.
	// Filtering stays before diffing: an attribute transition still shows as
	// added on the newer side of the view.
	if opts.filterExpr != "" {
		union := make([]model.Document, 0, len(docs1)+len(docs2))
		union = append(append(union, docs1...), docs2...)
		f, warnings, ferr := filter.CompileForDocs(union, opts.filterExpr, opts.relaxedFilter)
		if ferr != nil {
			return fmt.Errorf("compiling filter %q: %w", opts.filterExpr, ferr)
		}
		filter.WriteWarnings(cmd.ErrOrStderr(), warnings)
		if docs1, err = f.FilterDocs(docs1); err != nil {
			return fmt.Errorf("applying filter %q: %w", opts.filterExpr, err)
		}
		if docs2, err = f.FilterDocs(docs2); err != nil {
			return fmt.Errorf("applying filter %q: %w", opts.filterExpr, err)
		}
	}

	// Diff.
	result := diff.Diff(docs1, docs2, schemas1, schemas2, tag1, tag2)

	// Detect submodule changes (Option B: call separately, don't grow Diff signature)
	subs1, err := parser.ListSubmodulesAtTag(root, tag1)
	if err != nil {
		return fmt.Errorf("listing submodules at %s: %w", tag1, err)
	}

	subs2, err := parser.ListSubmodulesAtTag(root, tag2)
	if err != nil {
		return fmt.Errorf("listing submodules at %s: %w", tag2, err)
	}

	result.Submodules = diff.Submodules(subs1, subs2)

	return writeDiff(cmd.OutOrStdout(), opts.jsonOutput, result)
}

// snapshotFailure reports a snapshot that could not be read. A snapshot whose
// content cannot be parsed is a parse error of the run (exit 2), exactly as a
// check of the same tree reports it; a failure of the command itself — a missing
// tag, an unreadable root, an unusable --schema-dir — stays a plain error (exit
// 1), so the two classes remain distinguishable.
func snapshotFailure(cmd *cobra.Command, ref string, err error) error {
	var parseErrors parser.ParseErrors
	if !errors.As(err, &parseErrors) {
		return fmt.Errorf("loading %s: %w", ref, err)
	}
	writeParseErrors(cmd.ErrOrStderr(), parseErrors)
	return exitOnFindings(parseErrors.ExitCode())
}

// writeDiff renders the diff in the requested format to w.
func writeDiff(w io.Writer, jsonOutput bool, result *diff.Result) error {
	if jsonOutput {
		output, err := reporter.FormatDiffJSON(result)
		if err != nil {
			return fmt.Errorf("formatting JSON: %w", err)
		}
		if _, err := io.WriteString(w, output); err != nil {
			return fmt.Errorf("writing output: %w", err)
		}
		return nil
	}
	if _, err := io.WriteString(w, reporter.FormatDiff(result)); err != nil {
		return fmt.Errorf("writing output: %w", err)
	}
	return nil
}
