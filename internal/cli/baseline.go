package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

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
modified requirements with attribute-level detail and a line diff of a changed
body or rationale. <refB> defaults to HEAD.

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
	if err := checkSchemaDirsAtRefs(root, schemaDirs, tag1, tag2); err != nil {
		return err
	}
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
	filtered := false
	if opts.filterExpr != "" {
		unfiltered := countRequirements(docs1) + countRequirements(docs2)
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
		// A filter that matches nothing anywhere would otherwise read as a clean
		// "the spec did not change" report, so say it matched nothing.
		if unfiltered > 0 && countRequirements(docs1)+countRequirements(docs2) == 0 {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: filter %q matched 0 requirements in %s and %s\n", opts.filterExpr, tag1, tag2)
		}
		filtered = true
	}

	// Diff.
	result := diff.Diff(docs1, docs2, schemas1, schemas2, tag1, tag2)
	if filtered {
		result.Filter = opts.filterExpr
	}
	for _, dup := range result.Duplicates {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: duplicate requirement ID %q in %s\n", dup.ID, dup.DocPath)
	}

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

// checkSchemaDirsAtRefs rejects an explicit --schema-dir that exists nowhere:
// not in the working tree and not in either snapshot. A directory that only an
// older or newer tag has is ordinary history and stays a silent skip inside the
// snapshot registry, but a typo must fail like every other command fails instead
// of silently reporting no schema changes.
func checkSchemaDirsAtRefs(root string, dirs []string, refs ...string) error {
	for _, dir := range dirs {
		st, err := os.Stat(dir)
		if err == nil {
			if !st.IsDir() {
				return fmt.Errorf("schema directory %s: not a directory", dir)
			}
			continue
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("schema directory %s: %w", dir, err)
		}
		rel, ok := repoRelative(root, dir)
		if !ok || !slices.ContainsFunc(refs, func(ref string) bool { return gitPathExists(root, ref, rel) }) {
			return fmt.Errorf("schema directory %s: %w", dir, err)
		}
	}
	return nil
}

// repoRelative renders dir relative to the repository root of root, reporting
// false when it lies outside it (such a directory can exist in no snapshot).
func repoRelative(root, dir string) (string, bool) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	real, err := filepath.EvalSymlinks(abs)
	if err == nil {
		abs = real
	}
	top := new(bytes.Buffer)
	out := exec.CommandContext(context.Background(), "git", "-C", root, "rev-parse", "--show-toplevel")
	out.Stdout = top
	if err := out.Run(); err != nil {
		return "", false
	}
	repo := strings.TrimSpace(top.String())
	if real, err := filepath.EvalSymlinks(repo); err == nil {
		repo = real
	}
	rel, err := filepath.Rel(repo, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// gitPathExists reports whether rel exists in ref's tree. git resolves
// <ref>:<path> from the repository root, which is why repoRelative names it.
func gitPathExists(root, ref, rel string) bool {
	return exec.CommandContext(context.Background(), "git", "-C", root, "cat-file", "-e", ref+":"+rel).Run() == nil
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
