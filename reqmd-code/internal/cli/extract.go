package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/dVoo/reqmd/reqmd-code/internal/extract"

	"github.com/spf13/cobra"
)

// extractFlags carries the CLI flags for extraction. Using a struct
// (rather than free-floating variables) keeps the flag state
// self-contained and easy to pass to runExtract.
type extractFlags struct {
	lang            string
	output          string
	idPrefix        string
	upstream        []string
	heuristicTraces bool
	linkTests       bool
}

// NewRootCmd builds the reqmd-code command tree. Extraction is the tool's
// only job, so it is the root command itself: users run
// `reqmd-code <source-dir>` and get a reqmd-import/v1 exchange bundle.
// version is injected at build time via -ldflags "-X main.version=...".
func NewRootCmd(version string) *cobra.Command {
	f := &extractFlags{}

	if version == "" {
		// A dev build sets no -ldflags, and cobra omits --version entirely
		// when Version is empty.
		version = "(devel)"
	}

	cmd := &cobra.Command{
		Use:     "reqmd-code <source-dir>",
		Short:   "Extract source-code symbols into a reqmd-import/v1 exchange bundle",
		Version: version,
		// runExtract prints one batched diagnostic; Cobra must not repeat it
		// or dump usage for a data error.
		SilenceErrors: true,
		SilenceUsage:  true,
		Long: `Walks <source-dir> for files matching any registered language, parses
each file via tree-sitter, groups symbols by package, and emits a
reqmd-import/v1 JSON bundle on stdout (or to -o <file>).

The format is documented at https://reqmd.dev/exchange/v1/ and its JSON
Schema lives at https://reqmd.dev/exchange/v1/schema.json.

The bundle is rendered into reqmd documents by reqmd-import:

  reqmd-code ./internal | reqmd-import -o spec/03-software/code-proxies
  reqmd check spec/

Exit status: 0 the bundle was written, 1 the source's trace directives are
wrong, 2 the source tree could not be read, the bundle could not be written, or
the command line itself was wrong.

Examples:
  reqmd-code ./internal
  reqmd-code --lang go --heuristic-traces ./pkg -o imported.json
  reqmd-code --id-prefix MY- ./src | reqmd-import -o spec/mine
  reqmd-code --upstream system-requirements --id-prefix MY- ./src | reqmd-import -o spec/mine

--upstream tokens are applied to every package document but never to the
umbrella root, which stays a strict top boundary. A package that emits a
cross-package symbol or test trace automatically gets the imported-requirements
type token in its upstream.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runExtract(cmd, args, f)
		},
	}
	usageOnArgError(cmd)
	cmd.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		return usageError(c, err)
	})

	cmd.Flags().StringVar(&f.lang, "lang", "", "restrict to one language (e.g. 'c', 'cpp', 'go', 'python', 'rust'); default: all registered")
	cmd.Flags().BoolVar(&f.heuristicTraces, "heuristic-traces", false, "also extract bare requirement IDs from prose (not just explicit reqmd:trace markers)")
	cmd.Flags().BoolVar(&f.linkTests, "link-tests", false, "link unit tests to the symbols their names refer to (TestParse/test_parse); explicit reqmd:trace markers win")
	cmd.Flags().StringVar(&f.idPrefix, "id-prefix", "IMP-", "prefix of every generated requirement ID: the effective ID is <prefix><package>-<key>")
	cmd.Flags().StringArrayVar(&f.upstream, "upstream", nil, "upstream document-id or type token applied to every package document (repeatable; the umbrella root stays strict top)")
	cmd.Flags().StringVarP(&f.output, "output", "o", "", "write the bundle to this file instead of stdout: one JSON document, \"-\" means stdout")

	return cmd
}

// usageOnArgError makes an argument-count failure print the command's usage
// line and exit 2. Root sets SilenceUsage, so cobra's bare "accepts 1 arg(s)"
// would otherwise leave the caller without the command's syntax.
func usageOnArgError(cmd *cobra.Command) {
	if inner := cmd.Args; inner != nil {
		cmd.Args = func(c *cobra.Command, args []string) error {
			if err := inner(c, args); err != nil {
				return usageError(c, err)
			}
			return nil
		}
	}
}

// usageError marks an invocation the command cannot act on — a wrong argument
// count, an unparsable flag — as exit code 2 and appends the usage line
// SilenceUsage suppressed. A data error never takes this path: its message stays
// one line.
func usageError(c *cobra.Command, err error) error {
	return &extract.EnvError{Err: fmt.Errorf("%w\n\nUsage:\n  %s", err, c.UseLine())}
}

// reqmd:trace SW-IMP-001
// runExtract is the cobra RunE body: run the pipeline, encode the bundle,
// write it, and report the summary on stderr.
func runExtract(cmd *cobra.Command, args []string, f *extractFlags) error {
	bundle, rep, err := extract.Run(extract.Options{
		Dir:             args[0],
		Lang:            f.lang,
		IDPrefix:        f.idPrefix,
		Upstream:        f.upstream,
		HeuristicTraces: f.heuristicTraces,
		LinkTests:       f.linkTests,
	})
	for _, w := range rep.Warnings {
		fmt.Fprintf(cmd.ErrOrStderr(), "warn: %s\n", w)
	}
	if err != nil {
		return err
	}

	out, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return fmt.Errorf("encode exchange bundle: %w", err)
	}
	out = append(out, '\n')

	if f.output == "" || f.output == "-" {
		if _, err := cmd.OutOrStdout().Write(out); err != nil {
			return &extract.EnvError{Err: fmt.Errorf("write bundle: %w", err)}
		}
	} else if err := os.WriteFile(f.output, out, 0o644); err != nil {
		return &extract.EnvError{Err: fmt.Errorf("write bundle to %s: %w", f.output, err)}
	}

	// Summary goes to stderr so stdout stays a clean JSON stream.
	dest := "stdout"
	if f.output != "" && f.output != "-" {
		dest = f.output
	}
	_, _ = fmt.Fprintf(cmd.ErrOrStderr(),
		"reqmd-code: extracted %d requirement(s) across %d package(s) to %s (skipped %d file(s) with no language, %d file(s) filtered by --lang",
		rep.Requirements, rep.Packages, dest, rep.NoPlugin, rep.FilteredByLang)
	if rep.ParseFailures > 0 {
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), ", %d parse failure(s)", rep.ParseFailures)
	}
	_, _ = fmt.Fprintln(cmd.ErrOrStderr(), ")")
	return nil
}
