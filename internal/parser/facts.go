package parser

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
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

// ParseError is one file-level read or parse failure: the file, and the message
// that failed on it. It is the parse path's transport form of the report's row
// (reporter.ParseError), which the CLI converts it to at the report boundary.
// It cannot be that type directly: reporter reads the graph, and the graph's own
// tests read the parser.
type ParseError struct {
	File    string
	Message string
}

func (e ParseError) Error() string { return e.File + ": " + e.Message }

// ParseErrors is a tree walk's collection of file-level read and parse failures,
// in walk order. Both parse paths return it next to whatever they could still
// read, so a single unreadable or unparsable file is never an aborted run: a
// caller that renders a report records the collection as the report's parse
// errors (and exits 2), and one that cannot work on a partial tree treats it as
// fatal.
type ParseErrors []ParseError

// Error renders the collection as one line, for the callers that treat it as
// fatal.
func (e ParseErrors) Error() string {
	msgs := make([]string, len(e))
	for i, pe := range e {
		msgs[i] = pe.Error()
	}
	return "parse errors: [" + strings.Join(msgs, "; ") + "]"
}

// sorted puts a walk's collected failures in file order, so the report does not
// depend on which phase or worker found them: a cold run and a resident session
// walk the same tree and print the same rows in the same order.
func (e ParseErrors) sorted() ParseErrors {
	slices.SortStableFunc(e, func(a, b ParseError) int { return strings.Compare(a.File, b.File) })
	return e
}

// ExitCode is the process status a run carrying these failures reports, the same
// code a report containing them exits with.
func (e ParseErrors) ExitCode() int {
	if len(e) > 0 {
		return 2
	}
	return 0
}

// FileError builds the failure of one file: the verb that failed on it
// ("reading", "parsing") and the detail. The path the inner error may already
// carry is dropped, because the row names the file itself.
func FileError(file, verb string, err error) ParseError {
	msg := strings.TrimPrefix(err.Error(), verb+" "+file+": ")
	msg = strings.TrimPrefix(msg, file+": ")
	return ParseError{File: file, Message: verb + ": " + msg}
}

// FactsOptions tunes the streamed Pass-1 fact extraction.
type FactsOptions struct {
	// Registry is the invocation's schema $id registry, and its directories are
	// excluded from document discovery: a vendored schema is a shared
	// definition, never a document directory. It may be nil, and then only a
	// relative file $ref resolves.
	Registry *schema.SchemaRegistry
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
	// SkippedNoSchema lists the directories that hold .md files but no
	// schema.yaml, so nothing in them was validated. They are not documents;
	// the caller reports them so a whole directory cannot vanish silently.
	SkippedNoSchema []string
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
	// err is a --filter failure. The expression runs per requirement inside the
	// stream, so its failure aborts the run the way it always did.
	err error
	// perr is a read or parse failure, in the report's row form: it is a parse
	// error of the run, never a reason to abort it.
	perr *ParseError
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
	files     []string
}

// StreamFacts parses every .md file under root and reduces it to per-file
// facts, so the caller can build the graph and the report without ever holding
// a parsed content tree. Each file is read, parsed, filter-matched, validated
// against its document's compiled schema and projected while its attribute maps
// are alive; the tree is then dropped.
//
// A file that cannot be read or parsed does not abort the stream: the facts it
// returns are usable (every file that parsed contributes its requirements), and
// the failures come back as a ParseErrors error next to them, for the
// report to carry. Only an unreadable root, a root with no document, or a
// --filter failure is returned as a bare error.
func StreamFacts(root string, opts FactsOptions) (*Facts, error) {
	docDirs, skipped, err := findDocDirsAndSkipped(root, opts.Registry.Dirs())
	if err != nil {
		return nil, err
	}

	plans, parseErrors, err := planDocs(docDirs, opts.Registry)
	if err != nil {
		return nil, err
	}

	// The disjoint-check set must be known before the first file is parsed,
	// because the values are projected while the attribute map exists. A name
	// the schemas cannot support would silently project nothing, so it is
	// rejected here, before any requirement is read. A schema that did not
	// compile declares no properties here and is reported as a PARSE ERROR
	// (exit 2) instead, so it must not mask that error with "declared in no
	// schema.yaml" — the same relaxation filter.CompileTree applies.
	disjoint := collectDisjointAttrs(opts.Fact.DisjointAttrs, plans)
	if len(disjoint) > 0 && !schemaFailed(plans) {
		if err := schema.ValidateDisjointAttrs(disjoint, planCompiled(plans)); err != nil {
			return nil, err
		}
	}
	factOpts := opts.Fact
	factOpts.DisjointAttrs = disjoint

	tf, found, err := compileFactsFilter(plans, opts)
	if err != nil {
		return nil, err
	}
	var f *filter.Filter
	if tf != nil {
		f = tf.Filter
	}
	// Only an explicitly relaxed filter can reference an attribute no schema
	// declares, so only then is the presence of a referenced name worth
	// recording.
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

	// The projection knobs every file shares; the document-level half
	// (compiled schema, x-reqmd block) is filled in per job.
	projection := FileProjection{
		Filter:        f,
		Refs:          refs,
		Fact:          factOpts,
		AllowChunking: len(jobs) < runtime.NumCPU()*2,
	}
	budget := newFactsBudget()

	workers := min(runtime.NumCPU(), len(jobs))
	jobCh := make(chan job)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for jb := range jobCh {
				proj := projection
				proj.Compiled, proj.XReqmd = plans[jb.doc].compiled, plans[jb.doc].xr
				results[jb.doc][jb.file] = fileFacts(jb.path, proj, budget)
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
		files := make([]model.FileFacts, len(plans[i].files))
		for j := range files {
			res := results[i][j]
			switch {
			case res.err != nil:
				// A --filter failure aborts the run the way it always did, but
				// the first one wins: the parse happened before the filter ever
				// ran in the pre-stream pipeline.
				if filterErr == nil {
					filterErr = res.err
				}
				continue
			case res.perr != nil:
				// A file-level read or parse failure is a report row; the
				// collection is put in file order before it is returned, so the
				// report never depends on the order the workers finished in.
				parseErrors = append(parseErrors, *res.perr)
				continue
			}
			files[j] = res.file
			for _, ref := range res.foundRefs {
				found[ref] = struct{}{}
			}
		}
		var itemRefFields []model.ItemRefField
		if plans[i].compiled != nil {
			itemRefFields = plans[i].compiled.ItemRefFields
		}
		facts.Docs[i] = model.DocFacts{
			Path:          plans[i].dir,
			SchemaTitle:   plans[i].compiled.Title(),
			XReqmd:        plans[i].xr,
			ItemRefFields: itemRefFields,
			SchemaErr:     plans[i].schemaErr,
			Files:         files,
		}
	}
	if filterErr != nil {
		return nil, filterErr
	}

	// The relaxed warnings depend on which referenced attributes some
	// requirement actually declares, which is only known now. The refs were
	// collected when the expression compiled, and the shared tree rule renders
	// them only for an explicit --relaxed-filter.
	facts.FilterWarnings = tf.Warnings(declaredAttrs(plans), found)
	facts.SkippedNoSchema = skipped
	if len(parseErrors) > 0 {
		return facts, parseErrors.sorted()
	}
	return facts, nil
}

// planDocs loads and compiles every document's schema and lists its .md files.
// It is the serial-if-cheap phase of the stream: one schema read, one schema
// compile and one directory listing per document directory, before any file
// content is read.
//
// A schema or directory entry that cannot be read is not fatal: a schema that
// fails to load leaves its document without a schema (and so reported as a
// parse error, with every requirement unvalidated), and an entry that cannot be
// a regular file is reported and skipped.
func planDocs(docDirs []string, reg *schema.SchemaRegistry) ([]docPlan, ParseErrors, error) {
	plans := make([]docPlan, len(docDirs))
	schemas := make([]map[string]any, len(docDirs))
	var parseErrors ParseErrors
	for i, dir := range docDirs {
		plans[i] = docPlan{dir: dir}
		schemaData, err := LoadSchema(dir)
		if err != nil {
			// The document keeps its files (and so its requirement rows) but has
			// nothing to validate them against, exactly as when its schema fails
			// to compile.
			plans[i].schemaErr = fmt.Sprintf("loading %s: %v", dir, err)
		} else {
			schemas[i] = schemaData
		}
		files, err := mdFiles(dir)
		var fileErrs ParseErrors
		switch {
		case err == nil:
		case errors.As(err, &fileErrs):
			parseErrors = append(parseErrors, fileErrs...)
		default:
			return nil, nil, fmt.Errorf("loading %s: %w", dir, err)
		}
		plans[i].files = files
	}

	// Schemas are independent, so compile them in parallel; the compiled
	// schemas are read-only afterwards and shared by every worker. The compiled
	// schema is the only source of property introspection: a schema that does
	// not compile contributes no property projection, because a tree whose
	// schema is broken is a parse error of the run (exit 2) anyway.
	workers := min(runtime.NumCPU(), len(docDirs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, workers)
	for i := range plans {
		if plans[i].schemaErr != "" {
			continue // nothing to compile: the schema itself did not load
		}
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			compiled, err := schema.Compile(schemas[i], plans[i].dir, reg)
			if err != nil {
				plans[i].schemaErr = err.Error()
				return
			}
			plans[i].compiled, plans[i].xr = compiled, compiled.XReqmd
		})
	}
	wg.Wait()
	return plans, parseErrors, nil
}

// declaredAttrs is the schema-declared attribute set across all documents,
// which is what the --filter typo check validates against.
func declaredAttrs(plans []docPlan) map[string]struct{} {
	return filter.BuildValidAttrs(planDocuments(plans))
}

// planDocuments projects the plans onto the document shape the shared
// attribute-set helpers read.
func planDocuments(plans []docPlan) []model.Document {
	docs := make([]model.Document, len(plans))
	for i := range plans {
		docs[i] = model.Document{Path: plans[i].dir, XReqmd: plans[i].xr, Properties: plans[i].compiled.PropertyNames()}
	}
	return docs
}

// planCompiled lists the schemas the plans compiled, for the checks that read the
// projected property metadata rather than names alone.
func planCompiled(plans []docPlan) []*schema.Compiled {
	out := make([]*schema.Compiled, len(plans))
	for i := range plans {
		out[i] = plans[i].compiled
	}
	return out
}

// compileFactsFilter compiles the --filter expression against the
// schema-declared attributes and returns it with the set that receives the
// attributes found on requirements. The returned set is nil when no filter is
// active.
//
// The compile deliberately runs against the declared set alone. Strict mode
// needs no more (an undeclared name is an error there anyway), and in relaxed
// mode the "present on a requirement" half of the relaxed rule is only knowable
// after the stream, so the expression compiles first and the warnings are
// re-rendered once the requirements have contributed.
func compileFactsFilter(plans []docPlan, opts FactsOptions) (*filter.TreeFilter, map[string]struct{}, error) {
	if opts.FilterExpr == "" {
		return nil, nil, nil
	}
	// filter.CompileTree is the shared rule: a schema that did not compile
	// relaxes the compile, and only an explicit --relaxed-filter warns.
	failed := schemaFailed(plans)
	tf, err := filter.CompileTree(opts.FilterExpr, declaredAttrs(plans), opts.RelaxedFilter, failed)
	if err != nil {
		return nil, nil, &FilterError{Expr: opts.FilterExpr, Err: err}
	}
	if opts.RelaxedFilter || failed {
		return tf, make(map[string]struct{}, 8), nil
	}
	return tf, nil, nil
}

// schemaFailed reports whether any document's schema failed to load or compile.
func schemaFailed(plans []docPlan) bool {
	return slices.ContainsFunc(plans, func(p docPlan) bool { return p.schemaErr != "" })
}

// collectDisjointAttrs is the stream's view of the shared disjoint-check rule:
// the plans still hold the schema metadata and the parsed documents do not
// exist yet.
func collectDisjointAttrs(flags []string, plans []docPlan) []string {
	return model.CollectDisjointAttrs(planDocuments(plans), flags)
}

// fileFacts streams one file: a bounded read, then the shared file→facts
// projection, whose parsed tree is dropped before it returns.
func fileFacts(path string, projection FileProjection, budget *factsBudget) factsResult {
	release := budget.acquire(fileSize(path))
	defer release()

	src, err := os.ReadFile(path)
	if err != nil {
		perr := FileError(path, "reading", err)
		return factsResult{perr: &perr}
	}
	out, err := ProjectFile(path, src, projection)
	if err != nil {
		// Only the filter can fail inside the projection and it must still abort
		// the run, so it is told apart from a file that does not parse.
		var fe *FilterError
		if errors.As(err, &fe) {
			return factsResult{err: err}
		}
		perr := FileError(path, "parsing", err)
		return factsResult{perr: &perr}
	}
	return factsResult{file: out.Facts, foundRefs: out.FoundRefs}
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
