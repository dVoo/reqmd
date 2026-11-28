package parser

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"runtime"
	"sort"
	"sync"

	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/schema"
)

// factsByteBudget bounds the raw source bytes in flight across the streaming
// workers. Per-file streaming alone is not enough: without a bound, every
// worker could hold a large file's source plus its parsed tree at the same
// time, which is the one transient spike that survives dropping bodies.
const factsByteBudget = 64 << 20

// factsByteToken is the accounting granularity of the budget: a file holds
// ceil(size/factsByteToken) tokens, so a tree of small files never blocks on
// rounding and the budget can overshoot by at most one token per worker.
const factsByteToken = 1 << 20

// factsBudget caps the source bytes held in flight, in tokens of
// factsByteToken. A file larger than the whole budget takes every token and
// runs alone.
//
// Acquisition is all-or-nothing. Taking a share token by token deadlocks the
// moment two files' shares together exceed the budget: each worker holds part
// of its own share while waiting for the rest, so neither can ever finish and
// release. The 1M corpus (82 files of ~6 MB, 16 workers) hangs on that.
type factsBudget struct {
	mu    sync.Mutex
	cond  *sync.Cond
	limit int
	used  int
}

func newFactsBudget() *factsBudget {
	return newFactsBudgetWithLimit(factsByteBudget / factsByteToken)
}

func newFactsBudgetWithLimit(limit int) *factsBudget {
	b := &factsBudget{limit: limit}
	b.cond = sync.NewCond(&b.mu)
	return b
}

// acquire blocks until the file's share of the budget is free and returns its
// release function. The share comes from a stat, so a file that grows between
// the stat and the read is under-counted.
// shortcut: stat-sized share, upgrade if files grow while being checked.
func (b *factsBudget) acquire(size int) (release func()) {
	n := min((size+factsByteToken-1)/factsByteToken, b.limit)
	b.mu.Lock()
	for b.used+n > b.limit {
		b.cond.Wait()
	}
	b.used += n
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		b.used -= n
		b.cond.Broadcast()
		b.mu.Unlock()
	}
}

// FactsOptions tunes the streamed Pass-1 fact extraction.
type FactsOptions struct {
	// Fact holds the per-requirement projection knobs.
	Fact model.FactOptions
	// FilterExpr is the --filter expression to compile and evaluate while each
	// requirement's attribute map is still live.
	FilterExpr string
	// RelaxedFilter allows the expression to reference attributes no schema
	// declares (they are accepted when present on a requirement, and warned
	// about otherwise).
	RelaxedFilter bool
}

// Facts is the streamed Pass-1 output: per-document facts plus the two
// pipeline-level results only the stream can produce.
type Facts struct {
	// Docs holds one record per document directory, in discovery order.
	Docs []model.DocFacts
	// DisjointAttrs is the attribute set the facts were projected with: the
	// caller's disjoint-check flags merged with every x-reqmd.disjoint-check
	// declaration, sorted and deduplicated. A graph built from these facts must
	// be given the same set — the facts carry the projected values, not the
	// attribute maps they came from.
	DisjointAttrs []string
	// FilterWarnings holds the --relaxed-filter warnings. They can only be
	// computed once every file has contributed, because a relaxed filter may
	// reference an attribute that only some requirements declare.
	FilterWarnings []string
}

// FilterError reports a --filter expression that failed inside the stream,
// which is where --filter has to run: a requirement's attribute map is only
// live there. The CLI can no longer tell the compile and evaluation stages
// apart by call site, so the stage travels with the error and the historical
// wording is preserved.
type FilterError struct {
	Err  error
	Expr string
	Eval bool // true: evaluation failure on one requirement; false: compile failure
}

func (e *FilterError) Error() string { return e.Err.Error() }
func (e *FilterError) Unwrap() error { return e.Err }

// factsResult is the streamed output of one file: its facts, or the failure
// that prevented them.
type factsResult struct {
	err  error
	file model.FileFacts
	// foundRefs lists the --filter variable names present on this file's
	// requirements (relaxed mode only), so the worker needs no shared map.
	foundRefs []string
}

// docPlan is one document directory's phase-1 metadata: everything needed to
// parse and validate its files, with the raw schema map already released.
type docPlan struct {
	compiled  *schema.Compiled
	xr        *model.XReqmd
	dir       string
	schemaErr string
	title     string
	props     []string
	files     []string
}

// StreamFacts parses every .md file under root and reduces it to per-file
// facts, so the caller can build the graph and the report without ever holding
// a parsed content tree. Each file is read, parsed, filter-matched, validated
// against its document's compiled schema and projected while its attribute maps
// are alive; the tree is then dropped. Errors are the ones Discover reports,
// with the same wording.
func StreamFacts(root string, opts FactsOptions) (*Facts, error) {
	docDirs, err := findDocDirs(root)
	if err != nil {
		return nil, err
	}

	plans, err := planDocs(docDirs)
	if err != nil {
		return nil, err
	}

	// The disjoint-check set must be known before the first file is parsed,
	// because the values are projected while the attribute map exists.
	disjoint := collectDisjointAttrs(opts.Fact.DisjointAttrs, plans)
	factOpts := opts.Fact
	factOpts.DisjointAttrs = disjoint

	f, found, err := compileFactsFilter(plans, opts)
	if err != nil {
		return nil, err
	}
	// Only a relaxed filter can reference an attribute no schema declares, so
	// only then is the presence of a referenced name worth recording.
	var refs []string
	if f != nil && opts.RelaxedFilter {
		refs = f.Refs()
	}

	// One pool for every file, results indexed by (document, file) so assembly
	// never depends on completion order. Intra-file chunking is a second,
	// nested level of parallelism, so it is only enabled when there are too few
	// files to keep the cores busy.
	type job struct {
		path      string
		doc, file int
	}
	var jobs []job
	for i := range plans {
		for j, path := range plans[i].files {
			jobs = append(jobs, job{doc: i, file: j, path: path})
		}
	}
	results := make([][]factsResult, len(plans))
	for i := range results {
		results[i] = make([]factsResult, len(plans[i].files))
	}

	parseOpts := ParseOptions{
		DropBodies:    true,
		AllowChunking: len(jobs) < runtime.NumCPU()*2,
	}
	budget := newFactsBudget()

	workers := min(runtime.NumCPU(), len(jobs))
	jobCh := make(chan job)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for jb := range jobCh {
				results[jb.doc][jb.file] = fileFacts(jb.path, parseOpts, plans[jb.doc].compiled, plans[jb.doc].xr, f, refs, factOpts, budget)
			}
		})
	}
	for _, jb := range jobs {
		jobCh <- jb
	}
	close(jobCh)
	wg.Wait()

	facts := &Facts{DisjointAttrs: disjoint, Docs: make([]model.DocFacts, len(plans))}
	var filterErr error
	for i := range plans {
		var errs []error
		files := make([]model.FileFacts, len(plans[i].files))
		for j := range files {
			res := results[i][j]
			if res.err != nil {
				// A --filter failure aborts the run the way it always did, but
				// a read or parse failure is reported first: the parse happened
				// before the filter ever ran in the pre-stream pipeline.
				var fe *FilterError
				if errors.As(res.err, &fe) {
					if filterErr == nil {
						filterErr = fe
					}
					continue
				}
				errs = append(errs, res.err)
				continue
			}
			files[j] = res.file
			for _, ref := range res.foundRefs {
				found[ref] = struct{}{}
			}
		}
		if len(errs) > 0 {
			return nil, fmt.Errorf("loading %s: parse errors: %v", plans[i].dir, errs)
		}
		facts.Docs[i] = model.DocFacts{
			Path:        plans[i].dir,
			SchemaTitle: plans[i].title,
			XReqmd:      plans[i].xr,
			SchemaErr:   plans[i].schemaErr,
			Files:       files,
		}
	}
	if filterErr != nil {
		return nil, filterErr
	}

	if f != nil && opts.RelaxedFilter {
		// The relaxed warnings depend on which referenced attributes some
		// requirement actually declares, which is only known now. Compiling
		// again (the expression is already validated) is what reproduces the
		// warnings a whole-tree pass emits: one "not declared in any
		// schema.yaml" per undeclared-but-present name.
		declared := declaredAttrs(plans)
		valid := maps.Clone(declared)
		for name := range found {
			valid[name] = struct{}{}
		}
		_, warnings, cerr := filter.CompileRelaxed(opts.FilterExpr, valid, declared)
		if cerr != nil {
			return nil, &FilterError{Expr: opts.FilterExpr, Err: cerr}
		}
		facts.FilterWarnings = warnings
	}
	return facts, nil
}

// planDocs loads and compiles every document's schema and lists its .md files.
// It is the serial-if-cheap phase of the stream: one schema read, one schema
// compile and one directory listing per document directory, before any file
// content is read.
func planDocs(docDirs []string) ([]docPlan, error) {
	plans := make([]docPlan, len(docDirs))
	schemas := make([]map[string]any, len(docDirs))
	for i, dir := range docDirs {
		schemaData, err := LoadSchema(dir)
		if err != nil {
			return nil, fmt.Errorf("loading %s: %w", dir, err)
		}
		schemas[i] = schemaData
		files, err := mdFiles(dir)
		if err != nil {
			return nil, fmt.Errorf("loading %s: %w", dir, err)
		}
		plans[i] = docPlan{
			dir:   dir,
			xr:    schema.ExtractXReqmd(schemaData),
			title: schema.Title(schemaData),
			props: schema.ExtractProperties(schemaData),
			files: files,
		}
	}

	// Schemas are independent, so compile them in parallel; the compiled
	// schemas are read-only afterwards and shared by every worker.
	workers := min(runtime.NumCPU(), len(docDirs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, workers)
	for i := range plans {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			compiled, err := schema.Compile(schemas[i], plans[i].dir)
			if err != nil {
				plans[i].schemaErr = err.Error()
				return
			}
			plans[i].compiled = compiled
		})
	}
	wg.Wait()
	return plans, nil
}

// declaredAttrs is the schema-declared attribute set across all documents,
// which is what the --filter typo check validates against.
func declaredAttrs(plans []docPlan) map[string]struct{} {
	docs := make([]model.Document, len(plans))
	for i := range plans {
		docs[i] = model.Document{Path: plans[i].dir, Properties: plans[i].props}
	}
	return filter.BuildValidAttrs(docs)
}

// compileFactsFilter compiles the --filter expression against the
// schema-declared attributes and returns it with the set that receives the
// attributes found on requirements. The returned set is nil when no filter is
// active.
//
// The compile deliberately runs against the declared set alone. Strict mode
// needs no more (an undeclared name is an error there anyway), and in relaxed
// mode the expression compiles with AllowUndefinedVariables, so a name that no
// schema declares but some requirement carries is decided after the stream,
// when the "present on a requirement" half of the relaxed rule is knowable.
func compileFactsFilter(plans []docPlan, opts FactsOptions) (*filter.Filter, map[string]struct{}, error) {
	if opts.FilterExpr == "" {
		return nil, nil, nil
	}
	declared := declaredAttrs(plans)
	if opts.RelaxedFilter {
		f, _, err := filter.CompileRelaxed(opts.FilterExpr, declared, declared)
		if err != nil {
			return nil, nil, &FilterError{Expr: opts.FilterExpr, Err: err}
		}
		return f, make(map[string]struct{}, 8), nil
	}
	f, err := filter.Compile(opts.FilterExpr, declared)
	if err != nil {
		return nil, nil, &FilterError{Expr: opts.FilterExpr, Err: err}
	}
	return f, nil, nil
}

// collectDisjointAttrs merges the --disjoint-check flags with every document's
// x-reqmd.disjoint-check declaration, sorted and deduplicated. It mirrors
// graph.CollectDisjointAttrs, which takes parsed documents the stream does not
// have yet.
func collectDisjointAttrs(flags []string, plans []docPlan) []string {
	seen := make(map[string]struct{}, len(flags))
	for _, attr := range flags {
		if attr != "" {
			seen[attr] = struct{}{}
		}
	}
	for i := range plans {
		if plans[i].xr == nil {
			continue
		}
		for _, attr := range plans[i].xr.DisjointCheck {
			if attr != "" {
				seen[attr] = struct{}{}
			}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	out := make([]string, 0, len(seen))
	for attr := range seen {
		out = append(out, attr)
	}
	sort.Strings(out)
	return out
}

// fileFacts streams one file: bounded read, parse, then per-requirement filter
// matching, schema validation and projection while the attribute maps are
// still alive. The parsed tree is dropped on return.
func fileFacts(path string, parseOpts ParseOptions, compiled *schema.Compiled, xr *model.XReqmd,
	f *filter.Filter, refs []string, factOpts model.FactOptions, budget *factsBudget) factsResult {

	release := budget.acquire(fileSize(path))
	defer release()

	src, err := os.ReadFile(path)
	if err != nil {
		return factsResult{err: fmt.Errorf("reading %s: %w", path, err)}
	}
	nodes, title, _, parseErr := ParseSrc(src, path, parseOpts)
	if parseErr != nil {
		return factsResult{err: fmt.Errorf("parsing %s: %w", path, parseErr)}
	}
	reqs := model.CollectRequirements(nodes)

	file := model.FileFacts{
		Kind: model.FileKindReq,
		Meta: model.DocFileMeta{Title: title},
		Reqs: make([]model.ReqFact, 0, len(reqs)),
	}
	for _, req := range reqs {
		fact := model.FactFromNode(req, xr, factOpts)
		if f != nil {
			match, matchErr := f.Match(req)
			if matchErr != nil {
				return factsResult{err: &FilterError{Expr: f.Expr(), Err: matchErr, Eval: true}}
			}
			fact.FilteredIn = match
		} else {
			fact.FilteredIn = true
		}
		// Only a requirement inside the filter view is validated, and only
		// when its document's schema compiled.
		if compiled != nil && fact.FilteredIn {
			if verr := compiled.Validate(req.Attrs); verr != nil {
				file.ValErrors = append(file.ValErrors, model.FactFinding{
					File:    req.Source,
					ReqID:   req.ID,
					Message: verr.Error(),
				})
			}
		}
		file.Reqs = append(file.Reqs, fact)
	}

	var foundRefs []string
	for _, ref := range refs {
		for _, req := range reqs {
			if _, ok := req.Attrs[ref]; ok {
				foundRefs = append(foundRefs, ref)
				break
			}
		}
	}
	return factsResult{file: file, foundRefs: foundRefs}
}

// fileSize returns path's size in bytes, or 0 when it cannot be read — the
// read that follows reports the error.
func fileSize(path string) int {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return int(info.Size())
}
