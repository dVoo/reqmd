// Package cli hosts the cobra command tree for the reqmd-import binary.
package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dVoo/reqmd/reqmd-import/exchange"

	"github.com/spf13/cobra"
)

// NewRootCmd builds the reqmd-import command tree. Rendering an exchange
// bundle is the tool's only job, so it is the root command itself.
func NewRootCmd(version string) *cobra.Command {
	var outDir string
	var validateOnly bool
	var statusMapFlags []string
	var upstreamFlags []string

	if version == "" {
		// A dev build sets no -ldflags, and cobra omits --version entirely
		// when Version is empty.
		version = "(devel)"
	}

	cmd := &cobra.Command{
		Use:     "reqmd-import [bundle.json|-]",
		Short:   "Render an exchange-format bundle into reqmd documents",
		Version: version,
		Long: `Reads an exchange-format JSON bundle and writes the reqmd documents it
describes (one schema.yaml per document, one .md for documents with items)
into -o <dir>.

The bundle is read from a file, or from stdin when the argument is "-" or
omitted, so a producer pipes straight in. -o is required to render, because a
stray schema.yaml in the working directory must never become the spec root.

The format is documented at https://reqmd.dev/exchange/v1/ and its JSON
Schema lives at https://reqmd.dev/exchange/v1/schema.json.

This is the single renderer for every importer: reqmd-code and third-party
scripts only emit the exchange format, they never write markdown or YAML.

Exit status: 0 the documents were written (or the bundle validated), 1 the
bundle is wrong, 2 the bundle could not be read, the documents could not be
written, or the command line itself was wrong.

Examples:
  reqmd-code ./internal | reqmd-import -o spec/03-software/code-proxies
  reqmd-import doors-foo.json -o spec/00-doors --upstream stakeholder-needs
  reqmd-import bundle.json --validate-only
  reqmd-import bundle.json -o spec/00-door --status-map "In Review=review"`,
		// A data error is one batched message; cobra must not repeat it or
		// dump usage, which would bury it.
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if outDir == "-" {
				return envError{errors.New(`output must be a directory, not "-"`)}
			}
			// -o is required, but --validate-only never touches the output
			// directory, so it must not demand one.
			if outDir == "" && !validateOnly {
				return usageError(cmd, errors.New(`required flag "output" not set (or use --validate-only)`))
			}
			src := "-"
			if len(args) == 1 {
				src = args[0]
			}
			return run(cmd, src, outDir, statusMapFlags, upstreamFlags, validateOnly)
		},
	}
	usageOnArgError(cmd)
	cmd.SetFlagErrorFunc(usageError)

	cmd.Flags().StringVarP(&outDir, "output", "o", "", "directory to write the generated reqmd documents into (required unless --validate-only)")
	cmd.Flags().BoolVar(&validateOnly, "validate-only", false, "validate the bundle and report every violation on stderr, without reading or writing the output directory")
	cmd.Flags().StringArrayVar(&statusMapFlags, "status-map", nil, `map a source status onto a reqmd status ("In Review=review", repeatable)`)
	cmd.Flags().StringArrayVar(&upstreamFlags, "upstream", nil, `append a document-id or type token to every rendered document's x-reqmd.upstream (repeatable)`)

	return cmd
}

// usageOnArgError makes an argument-count failure print the command's usage
// line and exit 2. Root sets SilenceUsage, so cobra's bare "accepts at most 1
// arg(s)" would otherwise leave the caller without the command's syntax.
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
// count, an unparsable flag, a missing required flag — and appends the usage
// line SilenceUsage suppressed. A data error never takes this path: its message
// stays one line.
func usageError(c *cobra.Command, err error) error {
	return envError{fmt.Errorf("%w\n\nUsage:\n  %s", err, c.UseLine())}
}

// envError marks a failure that is not a verdict about the bundle: we could not
// get or put the bytes, or the invocation itself was wrong. main exits 2 for
// it, keeping "your bundle is wrong" (1) apart from "this run could not
// happen" (2).
type envError struct{ error }

func (envError) ExitCode() int { return 2 }

// parseStatusMap turns repeated "Source=reqmd" flags into a lookup table.
func parseStatusMap(pairs []string) (map[string]string, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		from, to, ok := strings.Cut(pair, "=")
		if !ok || from == "" || to == "" {
			return nil, envError{fmt.Errorf("invalid --status-map %q, want \"Source=reqmd\"", pair)}
		}
		out[from] = to
	}
	return out, nil
}

func run(cmd *cobra.Command, src, outDir string, statusMapPairs, upstreamTokens []string, validateOnly bool) error {
	statusMap, err := parseStatusMap(statusMapPairs)
	if err != nil {
		return err
	}
	in := cmd.InOrStdin()
	if src != "-" {
		f, err := os.Open(src)
		if err != nil {
			return envError{fmt.Errorf("open bundle %q: %w", src, err)}
		}
		defer func() { _ = f.Close() }()
		in = f
	}

	bundle, err := exchange.Decode(in)
	if err != nil {
		return err
	}
	defaultImportedFrom(bundle, outDir, validateOnly)
	files, err := bundle.BuildWith(exchange.Options{
		StatusMap: statusMap,
		Upstream:  upstreamTokens,
		Warn: func(msg string) {
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "reqmd-import: warning: %s\n", msg)
		},
	})
	if err != nil {
		return err
	}
	if validateOnly {
		// The conformance report is a report like any other: stderr, so a
		// caller can still pipe stdout.
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "reqmd-import: bundle is valid (%d document(s), %d file(s) would be written)\n",
			len(bundle.Documents), len(files))
		return nil
	}
	return write(outDir, files, cmd)
}

// defaultImportedFrom fills each document's imported-from origin from the
// output directory when the producer did not set one, so separate import runs
// into differently-named directories stay distinct groups in the HTML overview.
// A producer's explicit value always wins. --validate-only must not default
// anything: it may pass -o yet never writes, and an empty origin is the honest
// spelling of "no grouping asked for".
func defaultImportedFrom(bundle *exchange.Bundle, outDir string, validateOnly bool) {
	if validateOnly || outDir == "" {
		return
	}
	abs, err := filepath.Abs(outDir)
	if err != nil {
		return
	}
	name := filepath.Base(filepath.Clean(abs))
	// filepath.Abs never returns ".", so only a filesystem root collapses to a
	// single separator here; that is not a useful group name.
	if name == string(filepath.Separator) {
		return
	}
	for i := range bundle.Documents {
		d := &bundle.Documents[i]
		if d.XReqmd == nil {
			d.XReqmd = &exchange.XReqmd{}
		}
		if d.XReqmd.ImportedFrom == "" {
			d.XReqmd.ImportedFrom = name
		}
	}
}

// write applies the rendered files and reports what changed. The count is the
// files this run actually wrote: an unchanged rerun or a skipped hand-authored
// file is not a write.
func write(outDir string, files []exchange.File, cmd *cobra.Command) error {
	outcomes, err := Write(outDir, files)
	if err != nil {
		// An unwritable or uncreatable output directory: the bytes never
		// reached the tree, which is not a verdict about the bundle.
		return envError{err}
	}
	wrote := 0
	for _, o := range outcomes {
		if o.Wrote() {
			wrote++
		}
	}
	_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "reqmd-import: wrote %d file(s) to %s\n", wrote, outDir)
	return nil
}
