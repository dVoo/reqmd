package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/repin"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

func newRepinCmd() *cobra.Command {
	var (
		yes             bool
		jsonOutput      bool
		promoteUnpinned bool
	)

	cmd := &cobra.Command{
		Use:   "repin <root>",
		Short: "Update version-pin (~N) references (trace and top-level item-ref) to the upstream's current version",
		Long: `Update version-pin (~N) trace and top-level item-ref references to the upstream's current version.

For every requirement whose trace ref has a version pin (e.g. UP-001~1)
and whose upstream's version attribute is higher (e.g. version: 3),
repin proposes changing the pin to the upstream's current version
(UP-001~3).

repin has three modes:

  Interactive (stdin is a TTY): the change list is printed, then repin
  asks "Apply N changes across M files? [y/N]" and writes the files
  only on "y". Any other answer writes nothing.

  Dry run (stdin is not a TTY, no --yes): the change list is printed
  and no file is written.

  --yes: apply every proposed change without prompting.

--json never prompts: it implies the dry-run mode unless --yes is also
given, and it always emits the same envelope, whose "apply" object is
null when nothing was written.

Predated findings (pin > upstream.version) are surfaced in the
output but never auto-fixed — they indicate a data integrity error
that requires manual review. The count in the confirmation prompt
and the "applied" count in the summary cover pins that are actually
written, so a predated finding never appears in either.

Pass --promote-unpinned to also propose pins for trace refs that
have no ~N suffix against a versioned upstream. This converts
"no claim" into "claimed at current version" and is opt-in.

Top-level scalar and array format: item-ref attributes are rewritten with the
same rules; nested-object item-ref fields are not rewritten (a documented
shortcut).`,
		Example: `  # Interactive: review, then confirm
  reqmd repin spec/

  # Apply without prompting
  reqmd repin spec/ --yes

  # Also pin refs that have no ~N
  reqmd repin spec/ --yes --promote-unpinned

  # Machine-readable output (never prompts; writes only with --yes)
  reqmd repin spec/ --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRepin(cmd, args[0], repinOptions{
				yes:             yes,
				jsonOutput:      jsonOutput,
				promoteUnpinned: promoteUnpinned,
			})
		},
	}

	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Apply changes without prompting")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&promoteUnpinned, "promote-unpinned", false, "Also pin trace refs that have no ~N against a versioned upstream")
	return cmd
}

type repinOptions struct {
	yes             bool
	jsonOutput      bool
	promoteUnpinned bool
}

func runRepin(cmd *cobra.Command, root string, opt repinOptions) error {
	reg, err := newSchemaRegistry(cmd, root)
	if err != nil {
		return err
	}
	res, err := repin.Build(root, opt.promoteUnpinned, reg)
	if err != nil {
		// A file that cannot be read or parsed is a parse error of the run (exit
		// 2), and the documented output still has to exist for a machine caller:
		// the envelope of a tree that cannot be repinned is the empty one.
		var parseErrors parser.ParseErrors
		if !errors.As(err, &parseErrors) {
			return fmt.Errorf("repin: %w", err)
		}
		writeParseErrors(os.Stderr, parseErrors)
		if opt.jsonOutput {
			empty := repin.Result{Deltas: []graph.RepinDelta{}, ByFile: map[string]int{}}
			if werr := writeRepinJSON(cmd, empty, nil); werr != nil {
				return werr
			}
		}
		return exitOnFindings(parseErrors.ExitCode())
	}
	// No changes: short-circuit.
	if len(res.Deltas) == 0 {
		if opt.jsonOutput {
			return writeRepinJSON(cmd, res, nil)
		}
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), "no version-pin changes needed"); err != nil {
			return fmt.Errorf("writing output: %w", err)
		}
		return nil
	}

	// Decide whether to apply. --yes applies unconditionally. --json never
	// prompts, because a machine caller cannot answer one, so it stays a dry
	// run unless --yes is also given. Otherwise stdin decides: a TTY prompts,
	// and a non-TTY leaves the run a dry run.
	//
	// The prompt counts the pins that will actually be written: predated findings
	// are listed but never auto-fixed, so asking to apply them would promise work
	// the run cannot do.
	nChanges, nFiles := repin.Applicable(res.Deltas)
	apply := opt.yes && nChanges > 0
	dryRun := false
	if !apply && !opt.jsonOutput {
		if !isTerminal(os.Stdin) || nChanges == 0 {
			dryRun = true
		} else {
			ok, err := promptYes(cmd.ErrOrStderr(), os.Stdin, nChanges, nFiles)
			if err != nil {
				return err
			}
			if !ok {
				// User rejected the prompt: don't dump the change list.
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "aborted; no files written.")
				return nil
			}
			apply = true
		}
	}

	if !apply {
		if opt.jsonOutput {
			return writeRepinJSON(cmd, res, nil)
		}
		if _, err := fmt.Fprint(cmd.OutOrStdout(), repin.FormatText(res)); err != nil {
			return fmt.Errorf("writing output: %w", err)
		}
		if nChanges == 0 {
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "no pins to rewrite: %d predated findings need manual review.\n", res.Predated)
		} else if dryRun {
			_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "hint: pass --yes to apply (stdin is not a TTY).")
		}
		return nil
	}
	return applyRepin(cmd, root, res, opt)
}

// repinJSON is the envelope `repin --json` always emits. Apply is null when
// nothing was written, so a dry run and an apply differ in one field's value
// and never in the document's shape.
type repinJSON struct {
	Apply *repin.ApplyReport `json:"apply"`
	repin.Result
}

// writeRepinJSON emits the shared envelope; applied is nil unless files were
// written.
func writeRepinJSON(cmd *cobra.Command, res repin.Result, applied *repin.ApplyReport) error {
	return writeJSON(cmd, repinJSON{Apply: applied, Result: res})
}

func applyRepin(cmd *cobra.Command, root string, res repin.Result, opt repinOptions) error {
	rep, err := repin.Apply(root, res.Deltas)
	if err != nil {
		return fmt.Errorf("apply: %w", err)
	}
	if opt.jsonOutput {
		return writeRepinJSON(cmd, res, &rep)
	}
	_, _ = fmt.Fprint(cmd.OutOrStdout(), repin.FormatTextApplied(rep))
	if len(rep.Skipped) > 0 {
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "skipped %d predated findings (data-integrity errors, fix manually):\n", len(rep.Skipped))
		for _, d := range rep.Skipped {
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "  %s  %s  %s (pin %d > upstream v%d)\n",
				d.File, d.ReqID, d.SourceRef, d.OldPin, d.NewVersion)
		}
	}
	return nil
}

func writeJSON(cmd *cobra.Command, v any) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("encoding JSON: %w", err)
	}
	return nil
}

func isTerminal(f *os.File) bool { return isatty.IsTerminal(f.Fd()) }

func promptYes(w io.Writer, r io.Reader, nDeltas, nFiles int) (bool, error) {
	_, _ = fmt.Fprintf(w, "Apply %d changes across %d files? [y/N] ", nDeltas, nFiles)
	rdr := bufio.NewReader(r)
	line, err := rdr.ReadString('\n')
	if err != nil && err != io.EOF {
		return false, fmt.Errorf("reading confirmation: %w", err)
	}
	ans := strings.TrimSpace(line)
	return strings.EqualFold(ans, "y") || strings.EqualFold(ans, "yes"), nil
}
