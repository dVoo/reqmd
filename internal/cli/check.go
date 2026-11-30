// Package cli implements the reqmd cobra command tree.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/reporter"
	"github.com/dVoo/reqmd/internal/verify"

	"github.com/spf13/cobra"
)

func newCheckCmd() *cobra.Command {
	var jsonOutput bool
	var resultsPaths []string
	var filterExpr string
	var relaxedFilter bool
	var disjointChecks []string
	var ignoreCodes []string
	var strict bool

	cmd := &cobra.Command{
		Use:     "check <dir>",
		Aliases: []string{"validate", "v"},
		Short:   "Check (validate) requirements against schema",
		Long: `Check (validate) requirements against their schema.

Given a directory, recursively finds all schema.yaml files and
validates every .md file with requirement reqmd blocks against the
corresponding schema.

With --results, loads ephemeral verification results (CTRF reports
and/or manual markdown results from outside the spec root) and runs
outcome-gated checks (missing-verdict, failing-verdict) in addition to
the standard trace checks. Results are not persisted; they live for the
duration of this run.

With --ignore, findings carrying that machine-readable check code (e.g.
version-pin, unbound-result) are dropped before the report and the exit
code are computed. Repeatable.

For a resident session that re-checks on every save, see "reqmd watch".`,
		Example: `  reqmd check spec/
  reqmd check spec/ --results ./ci-out/ --results ./reviews/
  reqmd check spec/ --strict --ignore version-pin`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return validateDir(args[0], checkOptions{
				jsonOutput:     jsonOutput,
				resultsPaths:   resultsPaths,
				filterExpr:     filterExpr,
				relaxedFilter:  relaxedFilter,
				disjointChecks: disjointChecks,
				ignoreCodes:    ignoreCodes,
				strict:         strict,
			}, cmd.OutOrStdout())
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	addResultsFlag(cmd, &resultsPaths, outcomeChecksUsage)
	cmd.Flags().StringVar(&filterExpr, "filter", "", "Filter requirements using an expr-lang expression (e.g. '\"Premium\" in variant'). Only matching requirements are checked and reported.")
	addRelaxedFilterFlag(cmd, &relaxedFilter)
	addDisjointCheckFlag(cmd, &disjointChecks)
	cmd.Flags().StringArrayVar(&ignoreCodes, "ignore", nil, "Drop findings with this graph check code (e.g. version-pin, unbound-result) before the report and the exit code. Repeatable.")
	cmd.Flags().BoolVar(&strict, "strict", false, "Exit 1 on any WARNING-level finding (broken references, missing coverage, dangling upstream sources, ...). Use this as the CI gate.")
	return cmd
}

// checkOptions carries every knob of the validation pipeline. Grouped so the
// pipeline signature stays readable as flags are added.
type checkOptions struct {
	root           string
	resultsPaths   []string
	filterExpr     string
	disjointChecks []string
	ignoreCodes    []string
	jsonOutput     bool
	relaxedFilter  bool
	strict         bool
}

// runFactsPipeline turns streamed Pass-1 facts into the validation report: the
// document headers and per-requirement validation findings come from the facts,
// and the trace checks run on a graph built from them.
//
// fileParseErrors are the tree's file-level read and parse failures. They are
// report rows and the run exits 2, so one unreadable or unparsable file never
// swallows the whole report.
//
// opts.ignoreCodes drops findings by their graph check code before the report
// and the exit code are computed.
//
// opts.strict, when true, makes any WARNING-level finding fail the run.
//
// The report is streamed to w as soon as it is complete, so the whole rendered
// report never sits in memory next to the graph.
func runFactsPipeline(facts *parser.Facts, fileParseErrors parser.ParseErrors, opts checkOptions, w io.Writer) error {
	// --filter scoping. The stream evaluated the expression once per
	// requirement, while its attribute map was alive, and recorded the match.
	// Two ID sets come out of that record, because the report lists declarations
	// while the graph analyses survivors:
	//
	//   - matched: every ID with at least one matching declaration. With the
	//     facts pruned to the matched declarations (below) this is exactly the
	//     view ls, stats and the exports select, one row per (document, ID).
	//   - filterSet (the graph's view): the IDs whose *surviving* declaration
	//     matched. The graph keeps the first declaration of a duplicated ID and
	//     drops the rest, so an ID whose only match is a dropped declaration has
	//     to leave the graph's view: analysing the surviving declaration would
	//     report findings from a declaration the filter excluded. The graph is
	//     scoped by ID set; it resolves every trace ref against the whole tree.
	//
	// Synthesized result pseudo-requirements are in neither set: the filter
	// scopes authored requirements, and the verdict checks read result→measure
	// edges directly.
	var filterSet, matched map[string]struct{}
	if opts.filterExpr != "" {
		filterSet = make(map[string]struct{})
		matched = make(map[string]struct{})
		seen := make(map[string]struct{})
		for i := range facts.Docs {
			doc := &facts.Docs[i]
			if doc.Synthetic {
				continue
			}
			for j := range doc.Files {
				for k := range doc.Files[j].Reqs {
					req := &doc.Files[j].Reqs[k]
					_, decided := seen[req.ID]
					seen[req.ID] = struct{}{}
					if !req.FilteredIn {
						continue
					}
					matched[req.ID] = struct{}{}
					if !decided {
						filterSet[req.ID] = struct{}{}
					}
				}
			}
		}
	}

	// Load ephemeral verification results (CTRF / manual) when --results is
	// supplied. Results are synthesized into a pseudo-document that joins the
	// graph, so the existing trace machinery and the outcome-gated checks
	// (missing-verdict, failing-verdict) apply. It is not a reported document:
	// it has no schema and never appears in DocHeaders.
	graphDocs := facts.Docs
	var resultWarnings []graph.CheckResult
	if len(opts.resultsPaths) > 0 {
		merged, warnings, err := verify.LoadMerged(opts.resultsPaths)
		if err != nil {
			return fmt.Errorf("loading verification results: %w", err)
		}
		resultWarnings = warnings
		synth := model.DocFactsFromDocument(verify.Synthesize(merged), model.FactOptions{})
		graphDocs = append(append(make([]model.DocFacts, 0, len(facts.Docs)+1), facts.Docs...), synth)
	}

	// Pass 2: the trace graph over the whole tree. The disjoint-check attributes
	// were projected by the stream, so the graph must be told the same set.
	g, err := graph.NewFromFacts(graphDocs, facts.DisjointAttrs)
	// File-level failures come first: they explain which requirements are
	// missing, and a graph failure can follow them.
	parseErrors := make([]reporter.ParseError, 0, len(fileParseErrors)+1)
	for _, pe := range fileParseErrors {
		parseErrors = append(parseErrors, reporter.ParseError{File: pe.File, Message: pe.Message})
	}
	var checks []graph.CheckResult
	if err != nil {
		parseErrors = append(parseErrors, reporter.ParseError{
			File:    opts.root,
			Message: fmt.Sprintf("building trace graph: %v", err),
		})
	} else {
		if filterSet != nil {
			g.SetFilter(filterSet)
		}
		// Surface result-loader findings as WARNING graph checks so they
		// appear in both text and JSON output. --ignore drops findings of any
		// code, result-loader ones included, before the report counts them.
		checks = graph.FilterCodes(append(g.CheckResults(), resultWarnings...), opts.ignoreCodes)
	}

	if matched != nil {
		// The report renders one requirement row per (document, ID), so the
		// facts keep exactly the declarations the filter matched — the same view
		// ls, stats and the exports select from the pruned tree. The graph is
		// finished with the facts by now.
		for i := range facts.Docs {
			doc := &facts.Docs[i]
			if doc.Synthetic {
				continue
			}
			for j := range doc.Files {
				file := &doc.Files[j]
				file.Reqs = slices.DeleteFunc(file.Reqs, func(r model.ReqFact) bool { return !r.FilteredIn })
			}
		}
	}

	report := reporter.Build(facts.Docs, parseErrors, opts.filterExpr, matched, checks, opts.strict)
	// Every report entry is a value copy (IDs, file paths, messages), so the
	// facts are finished with once the report exists: dropping the
	// per-requirement records here keeps a second requirement set from staying
	// live beside the graph through the report writer.
	facts.Docs = nil

	code := report.ExitCode()
	if err := writeReport(report, opts.jsonOutput, w); err != nil {
		return fmt.Errorf("writing report: %w", err)
	}
	return exitOnFindings(code)
}

func validateDir(root string, opts checkOptions, w io.Writer) error {
	// A check never renders prose, so the stream parses without retaining it:
	// the bodies are the largest thing a Markdown parse builds, and dropping
	// them removes both the builder churn and the retained bytes. It also
	// releases each parsed tree as soon as that file's requirements are
	// validated and projected, so what is held per requirement is the fact
	// record and nothing else. check reads IDs, not headings, and never
	// rewrites a source ref, so facts keep neither titles nor source refs.
	facts, err := parser.StreamFacts(root, parser.FactsOptions{
		Fact:          model.FactOptions{DisjointAttrs: opts.disjointChecks},
		FilterExpr:    opts.filterExpr,
		RelaxedFilter: opts.relaxedFilter,
	})
	// A file that cannot be read or parsed is a parse error of the run, not an
	// abort: its row joins the report and the run exits 2. Everything the stream
	// could still read is checked and reported.
	var fileErrors parser.ParseErrors
	if err != nil && !errors.As(err, &fileErrors) {
		// --filter runs inside the stream (the attribute maps are only alive
		// there), so its two failure stages come back wrapped and are reported
		// with the wording they always had.
		var fe *parser.FilterError
		switch {
		case errors.As(err, &fe) && fe.Eval:
			return fmt.Errorf("collecting matching IDs for filter %q: %w", fe.Expr, fe.Err)
		case errors.As(err, &fe):
			return fmt.Errorf("compiling filter %q: %w", fe.Expr, fe.Err)
		}
		return fmt.Errorf("discovering documents: %w", err)
	}
	filter.WriteWarnings(os.Stderr, facts.FilterWarnings)
	if os.Getenv("REQMD_SCAN_STATS") != "" {
		claimed, fallbacks := parser.ScanStats()
		if total := claimed + fallbacks; total > 0 {
			fmt.Fprintf(os.Stderr, "scan: %d files, %d fallback (%.1f%%)\n",
				total, fallbacks, 100*float64(fallbacks)/float64(total))
		}
	}
	opts.root = root
	return runFactsPipeline(facts, fileErrors, opts, w)
}

// writeReport streams the report to w in text or JSON form.
func writeReport(r *reporter.Report, jsonOutput bool, w io.Writer) error {
	if jsonOutput {
		return r.FormatJSONTo(w)
	}
	return r.FormatTo(w)
}
