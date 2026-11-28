// Package cli implements the reqmd cobra command tree.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"time"

	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/reporter"
	"github.com/dVoo/reqmd/internal/schema"
	"github.com/dVoo/reqmd/internal/verify"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func newCheckCmd() *cobra.Command {
	var schemaPath string
	var jsonOutput bool
	var relaxedVersions bool
	var resultsPaths []string
	var filterExpr string
	var relaxedFilter bool
	var disjointChecks []string
	var ignoreUnboundResults bool
	var strict bool
	var watch bool
	var debounce time.Duration

	cmd := &cobra.Command{
		Use:     "check <dir>",
		Aliases: []string{"validate", "v"},
		Short:   "Check (validate) requirements against schema",
		Long: `Check (validate) requirements against their schema.

Given a directory, recursively finds all schema.yaml files and
validates every .md file with requirement reqmd blocks against the
corresponding schema. In single-file mode (-s), validates a single
.md file against an explicit schema.

With --results, loads ephemeral verification results (CTRF reports
and/or manual markdown results from outside the spec root) and runs
outcome-gated checks (missing-verdict, failing-verdict) in addition to
the standard trace checks. Results are not persisted; they live for the
duration of this run.

With --watch, the whole tree stays resident in memory and is re-checked
incrementally: an edit re-parses only the file that changed, but every
check still runs against the complete tree, so trace references across
documents resolve exactly as in a cold run. The process stays in the
foreground until Ctrl-C.`,
		Example: `  reqmd check spec/
  reqmd check path/to/file.md -s path/to/schema.yaml
  reqmd check spec/ --results ./ci-out/ --results ./reviews/
  reqmd check spec/ --watch --strict`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := args[0]
			opts := checkOptions{
				jsonOutput:           jsonOutput,
				relaxedVersions:      relaxedVersions,
				resultsPaths:         resultsPaths,
				filterExpr:           filterExpr,
				relaxedFilter:        relaxedFilter,
				disjointChecks:       disjointChecks,
				ignoreUnboundResults: ignoreUnboundResults,
				strict:               strict,
			}

			if watch {
				if schemaPath != "" {
					return fmt.Errorf("--watch cannot be combined with single-file mode (-s)")
				}
				return runWatch(path, opts, debounce, cmd.OutOrStdout())
			}

			out := cmd.OutOrStdout()
			if schemaPath != "" {
				return validateSingleFile(path, schemaPath, opts, out)
			}
			return validateDir(path, opts, out)
		},
	}

	cmd.Flags().StringVarP(&schemaPath, "schema", "s", "", "Schema file for single-file validation")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&relaxedVersions, "relaxed-versions", false, "Demote outdated version-pin findings from ERROR to WARNING. Predated (pin ahead of upstream) stays ERROR.")
	cmd.Flags().StringArrayVar(&resultsPaths, "results", nil, "Load ephemeral verification results (CTRF .ctrf.json or manual-results dirs with schema.yaml) and run outcome-gated checks. Repeatable. May be a dir (walked, auto-detected) or a single CTRF file.")
	cmd.Flags().StringVar(&filterExpr, "filter", "", "Filter requirements using an expr-lang expression (e.g. '\"Premium\" in variant'). Only matching requirements are checked and reported.")
	addRelaxedFilterFlag(cmd, &relaxedFilter)
	cmd.Flags().StringArrayVar(&disjointChecks, "disjoint-check", nil, "Check that trace-linked requirements have overlapping values for the named array-typed attribute (e.g. variant). Repeatable. Also settable via x-reqmd.disjoint-check in schema.yaml.")
	cmd.Flags().BoolVar(&ignoreUnboundResults, "ignore-unbound-results", false, "Suppress unbound-result warnings for verification entries that declare x-reqmd but bind to nothing.")
	cmd.Flags().BoolVar(&strict, "strict", false, "Exit 1 on any WARNING-level finding (broken references, missing coverage, dangling upstream sources, ...). Use this as the CI gate.")
	cmd.Flags().BoolVarP(&watch, "watch", "w", false, "Stay resident and re-check incrementally on every file change (Ctrl-C to stop).")
	cmd.Flags().DurationVar(&debounce, "debounce", 200*time.Millisecond, "Debounce window for file events in --watch mode.")
	return cmd
}

// checkOptions carries every knob of the validation pipeline. Grouped so the
// pipeline signature stays readable as flags are added.
type checkOptions struct {
	root                 string
	resultsPaths         []string
	filterExpr           string
	disjointChecks       []string
	jsonOutput           bool
	relaxedVersions      bool
	relaxedFilter        bool
	ignoreUnboundResults bool
	strict               bool
}

// runFactsPipeline turns streamed Pass-1 facts into the validation report: the
// document headers and per-requirement validation findings come from the facts,
// and the trace checks run on a graph built from them.
//
// opts.relaxedVersions, when true, demotes "outdated" version-pin findings from
// ERROR to WARNING. Predated findings (pin ahead of upstream) stay ERROR
// because they are a data integrity issue, not a process issue.
//
// opts.strict, when true, makes any WARNING-level finding fail the run.
//
// The report is streamed to w as soon as it is complete, so the whole rendered
// report never sits in memory next to the graph.
func runFactsPipeline(facts *parser.Facts, opts checkOptions, w io.Writer) error {
	report := &reporter.Report{Strict: opts.strict}

	// --filter scoping. The stream evaluated the expression once per
	// requirement, while its attribute map was alive, and recorded the match;
	// the graph is still scoped by ID set exactly as before, so a duplicate ID
	// that matches on any declaration stays in view. Synthesized result
	// pseudo-requirements are never in the set: the filter scopes authored
	// requirements, and the verdict checks read result→measure edges directly.
	var filterSet map[string]struct{}
	if opts.filterExpr != "" {
		filterSet = make(map[string]struct{})
		for i := range facts.Docs {
			for j := range facts.Docs[i].Files {
				file := &facts.Docs[i].Files[j]
				for k := range file.Reqs {
					if file.Reqs[k].FilteredIn {
						filterSet[file.Reqs[k].ID] = struct{}{}
					}
				}
			}
		}
		report.Filter = opts.filterExpr
	}

	// Pass 1 report: document headers and per-requirement validation findings,
	// in document/file/requirement order. A document whose schema failed to
	// compile is still listed, but its requirements are never counted or
	// validated: there is nothing to validate them against.
	for i := range facts.Docs {
		doc := &facts.Docs[i]
		schemaOK := doc.SchemaErr == ""
		if !schemaOK {
			report.ParseErrors = append(report.ParseErrors, reporter.ParseError{
				File:    doc.Path,
				Message: "compiling schema: " + doc.SchemaErr,
			})
		}
		ids := make([]string, 0)
		for j := range doc.Files {
			file := &doc.Files[j]
			for k := range file.Reqs {
				if !filterID(filterSet, file.Reqs[k].ID) {
					continue
				}
				ids = append(ids, file.Reqs[k].ID)
				if schemaOK {
					report.TotalReqs++
				}
			}
			for _, ve := range file.ValErrors {
				if !filterID(filterSet, ve.ReqID) {
					continue
				}
				report.ValErrors = append(report.ValErrors, reporter.ValidationError{
					File:    ve.File,
					ReqID:   ve.ReqID,
					Message: ve.Message,
				})
			}
		}
		report.DocHeaders = append(report.DocHeaders, reporter.DocHeader{
			Path:     doc.Path,
			Title:    doc.SchemaTitle,
			ReqCount: len(ids),
			ReqIDs:   ids,
		})
	}
	// A validation finding is recorded for exactly the requirements counted
	// above, so the remainder validated cleanly.
	report.ValidReqs = report.TotalReqs - len(report.ValErrors)

	// Load ephemeral verification results (CTRF / manual) when --results is
	// supplied. Results are synthesized into a pseudo-document that joins the
	// graph, so the existing trace machinery and the outcome-gated checks
	// (missing-verdict, failing-verdict) apply. It is not a reported document:
	// it has no schema and never appears in DocHeaders.
	graphDocs := facts.Docs
	var resultWarnings []string
	if len(opts.resultsPaths) > 0 {
		merged, _, warnings, err := verify.LoadVerdicts(opts.resultsPaths)
		if err != nil {
			return fmt.Errorf("loading verification results: %w", err)
		}
		resultWarnings = warnings
		synth := model.DocFactsFromDocument(verify.Synthesize(merged), model.FactOptions{})
		graphDocs = append(append(make([]model.DocFacts, 0, len(facts.Docs)+1), facts.Docs...), synth)
	}

	// Pass 2: the trace graph over the whole tree. Findings are consumed after
	// Pass 1 so report entries keep their order (compile errors before graph
	// findings). The disjoint-check attributes were projected by the stream, so
	// the graph must be told the same set.
	g, err := graph.NewFromFacts(graphDocs, graph.BuildOptions{DisjointAttrs: facts.DisjointAttrs})
	if err != nil {
		report.ParseErrors = append(report.ParseErrors, reporter.ParseError{
			File:    opts.root,
			Message: fmt.Sprintf("building trace graph: %v", err),
		})
	} else {
		if filterSet != nil {
			g.SetFilter(filterSet)
		}
		report.GraphChecks = g.CheckResults()
		if opts.relaxedVersions {
			graph.DemoteOutdatedVersionPins(report.GraphChecks)
		}
		// Surface result-loader warnings as WARNING graph checks so they
		// appear in both text and JSON output. Unbound-result warnings are
		// suppressed when --ignore-unbound-results is set.
		for _, warn := range resultWarnings {
			if opts.ignoreUnboundResults && strings.HasPrefix(warn, "unbound-result:") {
				continue
			}
			report.GraphChecks = append(report.GraphChecks, graph.CheckResult{
				Level:   graph.LevelWarning,
				Code:    graph.CodeUnboundResult,
				Message: warn,
			})
		}
	}

	// Every finding above is a value copy (IDs, file paths, messages) and the
	// report holds its own DocHeader/ValError data, so the facts and the graph
	// are finished with here: dropping them releases the per-requirement
	// records before the report is written, and the writer then runs on the
	// small heap instead of next to a whole requirement set.
	facts.Docs = nil
	graphDocs = nil

	report.NewIndex()
	code := report.ExitCode()
	if err := writeReport(report, opts.jsonOutput, w); err != nil {
		return fmt.Errorf("writing report: %w", err)
	}
	if code != 0 {
		return &reporter.ExitCodeError{Code: code}
	}
	return nil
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
	if err != nil {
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
	return runFactsPipeline(facts, opts, w)
}

func validateSingleFile(filePath, schemaPath string, opts checkOptions, w io.Writer) error {
	schemaRaw, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("reading schema %s: %w", schemaPath, err)
	}
	var schemaAny any
	if err = yaml.Unmarshal(schemaRaw, &schemaAny); err != nil {
		return fmt.Errorf("parsing schema: %w", err)
	}

	reqs, err := parser.ParseSingleFile(filePath)
	if err != nil {
		return fmt.Errorf("parsing %s: %w", filePath, err)
	}

	// Single-file mode is one file against one explicit schema: no graph, no
	// results, no filter. It assembles the same report shape as the directory
	// run so both render identically.
	dir := filepath.Dir(filePath)
	report := &reporter.Report{Strict: opts.strict}
	ids := make([]string, 0, len(reqs))
	for _, req := range reqs {
		ids = append(ids, req.ID)
	}
	report.DocHeaders = []reporter.DocHeader{{
		Path:     dir,
		Title:    schema.Title(schemaAny),
		ReqCount: len(ids),
		ReqIDs:   ids,
	}}

	compiled, cerr := schema.Compile(schemaAny, dir)
	if cerr != nil {
		report.ParseErrors = append(report.ParseErrors, reporter.ParseError{
			File:    dir,
			Message: fmt.Sprintf("compiling schema: %v", cerr),
		})
	} else {
		report.TotalReqs = len(ids)
		for _, req := range reqs {
			if verr := compiled.Validate(req.Attrs); verr != nil {
				report.ValErrors = append(report.ValErrors, reporter.ValidationError{
					File:    req.Source,
					ReqID:   req.ID,
					Message: verr.Error(),
				})
			}
		}
		report.ValidReqs = report.TotalReqs - len(report.ValErrors)
	}

	report.NewIndex()
	code := report.ExitCode()
	if err := writeReport(report, opts.jsonOutput, w); err != nil {
		return fmt.Errorf("writing report: %w", err)
	}
	if code != 0 {
		return &reporter.ExitCodeError{Code: code}
	}
	return nil
}

// filterID reports whether reqID passes the active filter set. A nil set
// means no filter is active — every requirement passes.
func filterID(set map[string]struct{}, reqID string) bool {
	if set == nil {
		return true
	}
	_, ok := set[reqID]
	return ok
}

// writeReport streams the report to w in text or JSON form.
func writeReport(r *reporter.Report, jsonOutput bool, w io.Writer) error {
	if jsonOutput {
		return r.FormatJSONTo(w)
	}
	return r.FormatTo(w)
}
