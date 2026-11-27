// Package cli implements the reqmd cobra command tree.
package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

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

// runValidationPipeline runs the common validation pipeline for a set of documents.
// It builds doc headers, runs Pass 1 JSON Schema validation, and (when docs are from
// a discovery walk) runs Pass 2 graph trace checks.
//
// opts.relaxedVersions, when true, demotes "outdated" version-pin findings from
// ERROR to WARNING. Predated findings (pin ahead of upstream) stay ERROR
// because they are a data integrity issue, not a process issue.
//
// opts.relaxedFilter, when true, lets the --filter expression reference
// attributes that no schema.yaml declares. Attributes actually present on a
// requirement are always allowed; anything else outside the declared set is
// reported as a warning instead of aborting the run.
//
// opts.strict, when true, makes any WARNING-level finding fail the run.
//
// The report is streamed to w as soon as it is complete, so the whole rendered
// report never sits in memory next to the parsed tree.
func runValidationPipeline(docs []model.Document, opts checkOptions, w io.Writer) error {
	report := &reporter.Report{Strict: opts.strict}
	root := opts.root
	jsonOutput := opts.jsonOutput
	resultsPaths := opts.resultsPaths
	filterExpr := opts.filterExpr
	relaxedFilter := opts.relaxedFilter
	disjointChecks := opts.disjointChecks
	ignoreUnboundResults := opts.ignoreUnboundResults
	relaxedVersions := opts.relaxedVersions

	// Compile the filter expression (if any) once at startup.
	// Fail fast on syntax errors; references to unknown attributes are
	// errors unless --relaxed-filter is set, in which case they are
	// warnings (attributes present on requirements are always allowed).
	// The filter scopes authored requirements only: synthesized result
	// pseudo-requirements (from --results) carry no schema attributes and
	// are intentionally excluded from the matching set. Verdict checks
	// read result→measure edges directly, so excluding result nodes here
	// does not affect outcome-gated reporting.
	var filterSet map[string]struct{}
	if filterExpr != "" {
		f, warnings, err := filter.CompileForDocs(docs, filterExpr, relaxedFilter)
		if err != nil {
			return fmt.Errorf("compiling filter %q: %w", filterExpr, err)
		}
		filter.WriteWarnings(os.Stderr, warnings)
		filterSet, err = f.MatchingIDs(docs)
		if err != nil {
			return fmt.Errorf("collecting matching IDs for filter %q: %w", filterExpr, err)
		}
		report.Filter = filterExpr
	}

	// Load ephemeral verification results (CTRF / manual) when --results
	// is supplied. Results are synthesized into a pseudo-document and
	// appended before graph build so the existing trace machinery and
	// the outcome-gated checks (missing-verdict, failing-verdict) apply.
	var resultDoc model.Document
	var resultWarnings []string
	if len(resultsPaths) > 0 {
		merged, _, warnings, err := verify.LoadVerdicts(resultsPaths)
		if err != nil {
			return fmt.Errorf("loading verification results: %w", err)
		}
		resultWarnings = warnings
		resultDoc = verify.Synthesize(merged)
	}

	// Precompute the flat requirement list per doc (derived from the
	// content tree; collected once for all passes below).
	reqsByDoc := make([][]*model.Node, len(docs))
	for i := range docs {
		reqsByDoc[i] = docs[i].Requirements()
	}

	// Build doc headers (skip the synthetic results doc — it has no
	// schema and is not a user-facing document).
	for i, doc := range docs {
		title := schema.Title(doc.Schema)
		ids := make([]string, 0, len(reqsByDoc[i]))
		for _, req := range reqsByDoc[i] {
			if !filterID(filterSet, req.ID) {
				continue
			}
			ids = append(ids, req.ID)
		}
		report.DocHeaders = append(report.DocHeaders, reporter.DocHeader{
			Path:     doc.Path,
			Title:    title,
			ReqCount: len(ids),
			ReqIDs:   ids,
		})
	}

	// Pass 2: the trace graph only reads docs, so it is built concurrently
	// with Pass 1 below — its cost hides behind schema validation. The result
	// is consumed after Pass 1 so report entries keep their order (compile
	// errors before graph errors). root is non-empty only for dir mode;
	// single-file mode has no graph.
	type graphResult struct {
		g   *graph.Graph
		err error
	}
	var graphCh chan graphResult
	var graphDocs []model.Document
	if root != "" {
		graphDocs = docs
		if len(resultsPaths) > 0 {
			graphDocs = append(graphDocs, resultDoc)
		}
		// The disjoint-check attributes come from the CLI flags and the schema
		// declarations, both of which are only on the parsed documents, so they
		// must be collected before the build: a graph that keeps no model can
		// only know attributes projected into it at build time.
		allDisjointAttrs := graph.CollectDisjointAttrs(docs, disjointChecks)
		graphCh = make(chan graphResult, 1)
		go func() {
			// check never exports, repins or patches, so the graph drops both the
			// parsed model and the source-form trace refs it would otherwise keep
			// alive for the whole report.
			g, err := graph.NewWithOptions(graphDocs, graph.BuildOptions{DisjointAttrs: allDisjointAttrs})
			graphCh <- graphResult{g: g, err: err}
		}()
	}

	// Pass 1: JSON Schema validation (spec docs only; result doc has no schema)
	// Schema compilation and per-requirement validation are both parallelized.
	// Compile is per-doc-dir (independent schemas), validate is per-requirement
	// (the compiled schema is read-only after construction).

	// Phase A: compile all schemas in parallel.
	type compileResult struct {
		compiled *schema.Compiled
		err      error
	}
	compiles := make([]compileResult, len(docs))
	var compileWG sync.WaitGroup
	compileSem := make(chan struct{}, runtime.NumCPU())
	for i, doc := range docs {
		compileSem <- struct{}{}
		compileWG.Go(func() {
			defer func() { <-compileSem }()
			c, err := schema.Compile(doc.Schema, doc.Path)
			compiles[i] = compileResult{compiled: c, err: err}
		})
	}
	compileWG.Wait()

	// Collect compile errors and count total reqs serially (cheap).
	for i, doc := range docs {
		if cr := compiles[i]; cr.err != nil {
			report.ParseErrors = append(report.ParseErrors, reporter.ParseError{
				File:    doc.Path,
				Message: fmt.Sprintf("compiling schema: %v", cr.err),
			})
			continue
		}
		for _, req := range reqsByDoc[i] {
			if !filterID(filterSet, req.ID) {
				continue
			}
			report.TotalReqs++
		}
	}

	// Phase B: validate all requirements in parallel across all docs
	// that compiled successfully. Each Validate call is independent —
	// the Compiled struct is read-only and each req's attrs map is separate.
	type valResult struct {
		err error
		ok  bool
	}

	// Flatten the work list: (jobIdx, docIdx, reqIdx) triples for docs
	// with valid schemas.
	type valJob struct {
		jobIdx int
		docIdx int
		reqIdx int
	}
	var jobs []valJob
	for i, cr := range compiles {
		if cr.err != nil || cr.compiled == nil {
			continue
		}
		for j := range reqsByDoc[i] {
			if !filterID(filterSet, reqsByDoc[i][j].ID) {
				continue
			}
			jobs = append(jobs, valJob{jobIdx: len(jobs), docIdx: i, reqIdx: j})
		}
	}

	// Worker pool sized to NumCPU: one goroutine per requirement would
	// spawn thousands of short-lived goroutines on large trees. Workers
	// pull jobs from a channel and write results by index, so the
	// collected order matches the job order deterministically.
	valResults := make([]valResult, len(jobs))
	workers := min(runtime.NumCPU(), len(jobs))
	var valWG sync.WaitGroup
	jobCh := make(chan valJob)
	for range workers {
		valWG.Go(func() {
			for job := range jobCh {
				req := reqsByDoc[job.docIdx][job.reqIdx]
				err := compiles[job.docIdx].compiled.Validate(req.Attrs)
				valResults[job.jobIdx] = valResult{err: err, ok: err == nil}
			}
		})
	}
	for _, job := range jobs {
		jobCh <- job
	}
	close(jobCh)
	valWG.Wait()

	// Collect validation results in order.
	for k, job := range jobs {
		req := reqsByDoc[job.docIdx][job.reqIdx]
		if valResults[k].ok {
			report.ValidReqs++
		} else {
			report.ValErrors = append(report.ValErrors, reporter.ValidationError{
				File:    req.Source,
				ReqID:   req.ID,
				Message: valResults[k].err.Error(),
			})
		}
	}

	// Pass 2: collect the graph built concurrently above and run trace
	// validation on it (root is non-empty only for dir mode).
	if root != "" {
		res := <-graphCh
		if res.err != nil {
			report.ParseErrors = append(report.ParseErrors, reporter.ParseError{
				File:    root,
				Message: fmt.Sprintf("building trace graph: %v", res.err),
			})
		} else {
			g := res.g
			if filterSet != nil {
				g.SetFilter(filterSet)
			}
			report.GraphChecks = g.CheckResults()
			if relaxedVersions {
				graph.DemoteOutdatedVersionPins(report.GraphChecks)
			}
			// Surface result-loader warnings as WARNING graph checks so
			// they appear in both text and JSON output. Unbound-result
			// warnings are suppressed when --ignore-unbound-results is set.
			for _, w := range resultWarnings {
				if ignoreUnboundResults && strings.HasPrefix(w, "unbound-result:") {
					continue
				}
				report.GraphChecks = append(report.GraphChecks, graph.CheckResult{
					Level:   graph.LevelWarning,
					Code:    graph.CodeUnboundResult,
					Message: w,
				})
			}
		}
	}

	// Every finding above is a value copy (IDs, file paths, messages), and the
	// report holds its own DocHeader/ValError data, so the parsed tree is
	// finished with here. Dropping the nodes releases the requirement structs
	// and their attribute maps; clearing reqsByDoc releases the last pointers
	// into them, which the old `clear(graphDocs)` alone did not (the docs slice
	// itself stayed live through report writing). The lean graph keeps no model
	// of its own, so the report writer now runs on a smaller live heap.
	for i := range docs {
		docs[i].Nodes = nil
	}
	clear(reqsByDoc)
	clear(graphDocs)

	report.NewIndex()
	code := report.ExitCode()
	if err := writeReport(report, jsonOutput, w); err != nil {
		return fmt.Errorf("writing report: %w", err)
	}
	if code != 0 {
		return &reporter.ExitCodeError{Code: code}
	}
	return nil
}

func validateDir(root string, opts checkOptions, w io.Writer) error {
	// A check never renders prose, so parse without retaining it: the bodies are
	// the largest thing a Markdown parse builds, and dropping them removes both
	// the builder churn and the retained bytes (measured: -108MB of allocation
	// and -25..50MB RSS on a 100k-requirement tree).
	docs, err := parser.DiscoverWithoutBodies(root)
	if err != nil {
		return fmt.Errorf("discovering documents: %w", err)
	}
	if os.Getenv("REQMD_SCAN_STATS") != "" {
		claimed, fallbacks := parser.ScanStats()
		if total := claimed + fallbacks; total > 0 {
			fmt.Fprintf(os.Stderr, "scan: %d files, %d fallback (%.1f%%)\n",
				total, fallbacks, 100*float64(fallbacks)/float64(total))
		}
	}
	opts.root = root
	return runValidationPipeline(docs, opts, w)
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

	// Wrap as a single Document for the shared pipeline
	doc := model.Document{
		Path:   filepath.Dir(filePath),
		Schema: schemaAny,
		Nodes:  reqs,
	}

	// Single-file mode has no graph (root empty).
	opts.root = ""
	opts.resultsPaths = nil
	opts.filterExpr = ""
	opts.relaxedFilter = false
	opts.disjointChecks = nil
	opts.ignoreUnboundResults = false
	return runValidationPipeline([]model.Document{doc}, opts, w)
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
