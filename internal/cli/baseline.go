package cli

import (
	"context"
	"fmt"
	"os"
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
		filterA       string
		filterB       string
		relaxedFilter bool
		subdir        string
	)

	cmd := &cobra.Command{
		Use:   "diff <tag1> <tag2>",
		Short: "Compare requirements between two git tags",
		Long: `Compare requirement specifications between two git tags.

Extracts the spec tree at each tag, parses all requirements,
and produces a semantic diff showing added, removed, and
modified requirements with attribute-level detail.

With --filter, both snapshots are scoped to matching requirements
before diffing. With --filter-a and --filter-b, a single snapshot
(at the given ref or HEAD) is compared two ways — useful for
"what does Premium add over Base" reports from a single commit.

With --dir, only that subtree is extracted and diffed. Use it when the
repository holds more than one requirement tree (tutorial fixtures,
stale generated copies): without it, every directory containing a
schema.yaml at either ref is treated as a document directory.`,
		Example: `  reqmd baseline diff v1.0 v2.0
  reqmd baseline diff v1.0 v2.0 --json
  reqmd baseline diff v1.0 v2.0 --dir spec
  reqmd baseline diff v1.0 v2.0 --filter '"Base" in variant'
  reqmd baseline diff --filter-a 'variant == nil' --filter-b '"Premium" in variant' HEAD`,
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBaselineDiff(cmd, args, baselineDiffOptions{
				jsonOutput:    jsonOutput,
				filterExpr:    filterExpr,
				filterA:       filterA,
				filterB:       filterB,
				relaxedFilter: relaxedFilter,
				subdir:        subdir,
			})
		},
	}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	cmd.Flags().StringVar(&filterExpr, "filter", "", "Filter both snapshots using an expr-lang expression before diffing.")
	cmd.Flags().StringVar(&filterA, "filter-a", "", "First view filter for same-commit comparison (requires --filter-b).")
	cmd.Flags().StringVar(&filterB, "filter-b", "", "Second view filter for same-commit comparison (requires --filter-a).")
	cmd.Flags().StringVar(&subdir, "dir", "", "Only diff this subtree of the repository (e.g. spec). Default: the whole repository.")
	addRelaxedFilterFlag(cmd, &relaxedFilter)
	// Same-commit comparison requires both view filters; --filter (both
	// snapshots) and --filter-a/--filter-b (one snapshot, two views) are
	// mutually exclusive modes.
	// --filter (whole-tree filter) is mutually exclusive with the view pair;
	// each is registered as its own group so --filter-a --filter-b together
	// remain valid. These are programming errors if the flag names drift, so
	// panic rather than silently mis-behave.
	cmd.MarkFlagsRequiredTogether("filter-a", "filter-b")
	cmd.MarkFlagsMutuallyExclusive("filter", "filter-a")
	cmd.MarkFlagsMutuallyExclusive("filter", "filter-b")
	return cmd
}

// baselineDiffOptions are the flags of `baseline diff`, grouped so the command
// and its two comparison modes stay readable.
type baselineDiffOptions struct {
	jsonOutput    bool
	filterExpr    string
	filterA       string
	filterB       string
	relaxedFilter bool
	subdir        string
}

func runBaselineDiff(cmd *cobra.Command, args []string, opts baselineDiffOptions) error {
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}

	// Validate we're in a git repo.
	if err = exec.CommandContext(context.Background(), "git", "-C", root, "rev-parse", "--is-inside-work-tree").Run(); err != nil {
		return fmt.Errorf("baseline diff requires a git repository")
	}

	// Same-commit comparison mode: --filter-a and --filter-b both supplied.
	if opts.filterA != "" && opts.filterB != "" {
		return runBaselineDiffFilteredViews(cmd, root, args, opts)
	}

	// Normal two-tag mode.
	if len(args) < 2 {
		return fmt.Errorf("baseline diff requires two git tags (or use --filter-a/--filter-b for same-commit comparison)")
	}
	tag1, tag2 := args[0], args[1]

	docs1, schemas1, err := parser.DiscoverAtTagWithSchemas(root, tag1, opts.subdir)
	if err != nil {
		return fmt.Errorf("loading %s: %w", tag1, err)
	}

	docs2, schemas2, err := parser.DiscoverAtTagWithSchemas(root, tag2, opts.subdir)
	if err != nil {
		return fmt.Errorf("loading %s: %w", tag2, err)
	}

	// Apply --filter to both snapshots if active.
	if opts.filterExpr != "" {
		docs1, err = applyFilter(docs1, opts.filterExpr, opts.relaxedFilter)
		if err != nil {
			return err
		}
		docs2, err = applyFilter(docs2, opts.filterExpr, opts.relaxedFilter)
		if err != nil {
			return err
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

	// Format output.
	var output string
	if opts.jsonOutput {
		output, err = reporter.FormatDiffJSON(result)
		if err != nil {
			return fmt.Errorf("formatting JSON: %w", err)
		}
	} else {
		output = reporter.FormatDiff(result)
	}

	if _, err := fmt.Fprint(cmd.OutOrStdout(), output); err != nil {
		return fmt.Errorf("writing output: %w", err)
	}
	return nil
}

// runBaselineDiffFilteredViews loads a single snapshot and compares two
// filtered views of it (RFC §3.4 — "what does Premium add over Base" from
// a single commit).
func runBaselineDiffFilteredViews(cmd *cobra.Command, root string, args []string, opts baselineDiffOptions) error {
	ref := "HEAD"
	if len(args) > 0 {
		ref = args[0]
	}

	docs, schemas, err := parser.DiscoverAtTagWithSchemas(root, ref, opts.subdir)
	if err != nil {
		return fmt.Errorf("loading %s: %w", ref, err)
	}

	docsA, err := applyFilter(docs, opts.filterA, opts.relaxedFilter)
	if err != nil {
		return err
	}
	docsB, err := applyFilter(docs, opts.filterB, opts.relaxedFilter)
	if err != nil {
		return err
	}

	result := diff.Diff(docsA, docsB, schemas, schemas, opts.filterA, opts.filterB)

	var output string
	if opts.jsonOutput {
		output, err = reporter.FormatDiffJSON(result)
		if err != nil {
			return fmt.Errorf("formatting JSON: %w", err)
		}
	} else {
		output = reporter.FormatDiff(result)
	}

	if _, err := fmt.Fprint(cmd.OutOrStdout(), output); err != nil {
		return fmt.Errorf("writing output: %w", err)
	}
	return nil
}

// applyFilter compiles and applies a filter expression to a doc slice,
// returning the filtered docs. Shared by both baseline diff modes.
func applyFilter(docs []model.Document, expr string, relaxedFilter bool) ([]model.Document, error) {
	f, warnings, err := filter.CompileForDocs(docs, expr, relaxedFilter)
	if err != nil {
		return nil, fmt.Errorf("compiling filter %q: %w", expr, err)
	}
	filter.WriteWarnings(os.Stderr, warnings)
	filtered, err := f.FilterDocs(docs)
	if err != nil {
		return nil, fmt.Errorf("applying filter %q: %w", expr, err)
	}
	return filtered, nil
}
