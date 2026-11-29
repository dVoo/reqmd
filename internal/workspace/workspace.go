// Package workspace keeps a spec tree resident in memory and re-checks it
// incrementally, so editing one file costs one file's parse and validation
// instead of a full tree walk. It backs both `reqmd check --watch` and
// `reqmd serve`.
//
// The resident model is per file, never per requirement, and it is the fact
// form `check` itself streams (model.FileFacts): a file's requirements, already
// schema-validated and filter-matched while their attribute maps were alive,
// with every attribute map and every prose body released. An edit re-parses the
// changed file(s), swaps their facts and then rebuilds the whole graph linearly
// — the check pass always sees the complete tree, so trace references resolve
// against every document and incremental speed never weakens the checks.
package workspace

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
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
)

// Options configures a workspace. Every field mirrors a `reqmd check` flag, so
// the resident session behaves exactly like a cold run with the same flags.
type Options struct {
	Root                 string
	ResultsPaths         []string
	FilterExpr           string
	DisjointChecks       []string
	RelaxedFilter        bool
	RelaxedVersions      bool
	Strict               bool
	IgnoreUnboundResults bool
	// KeepBodies retains each file's parsed content tree. Nothing needs it: the
	// resident report reads the facts and `serve` re-reads a document's files on
	// demand. It stays for callers that want the whole parsed tree resident.
	KeepBodies bool
	// KeepTitles retains each requirement's heading title in the graph's title
	// table. Only `serve` reads a title (search, trace-link labels, queues).
	KeepTitles bool
	// KeepSourceRefs retains every trace ref exactly as authored, which `serve`
	// renders as link health. It is also what `repin` rewrites.
	KeepSourceRefs bool
}

// FileEntry is one .md file of a document directory.
type FileEntry struct {
	Path string
	// Hash is the SHA-256 of the raw bytes. An editor touch, chmod or a
	// duplicate event that leaves content unchanged costs one read and no
	// parse.
	Hash [32]byte
	// Facts is the file's streamed Pass-1 output: its requirements in document
	// order, each schema-validated and filter-matched while its attribute map
	// was alive, plus the resulting validation findings. The report and the
	// graph read this, so nothing resident holds a map[string]any.
	Facts model.FileFacts
	// Nodes and Meta are the parsed content tree and frontmatter, kept only
	// when Options.KeepBodies is set. No check reads them.
	Nodes []*model.Node
	Meta  map[string]any
	// FoundRefs lists the --filter variables this file's requirements declare,
	// which is what --relaxed-filter needs to tell "unknown attribute" apart
	// from "not declared in any schema.yaml".
	FoundRefs []string
}

// DocEntry is one document directory: its schema and its files.
type DocEntry struct {
	Dir        string
	SchemaHash [32]byte
	Schema     map[string]any
	Compiled   *schema.Compiled
	CompileErr error
	XReqmd     *model.XReqmd
	Properties []string
	Files      map[string]*FileEntry
	// Ordered lists the document's .md file paths in name order, so the merged
	// tree does not depend on map or directory iteration order.
	Ordered []string
	// Document is the assembled view over Files.
	Document model.Document
}

// drop releases a document's file facts: the files are re-parsed on the next
// load pass.
func (e *DocEntry) drop() {
	e.Files = make(map[string]*FileEntry)
	e.Ordered = nil
	e.Document = model.Document{}
}

// ChangeSet is a debounced batch of paths that changed on disk. Apply treats
// the paths as hints: each one is stat'ed and hashed, so a vanished file, a
// schema edit and a touch all resolve to the right minimal work.
type ChangeSet struct {
	Paths []string
	// FullRescan re-reads the document directory list. Set when a directory or
	// schema.yaml appeared or disappeared, and on watcher event overflow, so
	// no edit can ever be missed.
	FullRescan bool
}

// Result summarises one update.
type Result struct {
	Docs     []string // document directories whose content changed
	Duration time.Duration
	Reqs     int
	Errors   int
	Warnings int
	Changed  int // files actually re-read
	Cold     bool
}

// Workspace is a resident spec tree plus its last check result.
type Workspace struct {
	docs           map[string]*DocEntry
	filterSet      map[string]struct{}
	compiledFilter *filter.Filter
	resultDoc      model.Document
	parseErrors    map[string]string
	filterWarnings []string
	resultWarnings []string
	graph          *graph.Graph
	report         *reporter.Report
	dirs           []string
	checks         []graph.CheckResult
	// disjoint is the disjoint-check attribute set every resident fact was
	// projected with. It is derived from the schemas, so it can change when a
	// schema does, which invalidates the projection and forces a re-parse.
	disjoint       []string
	filterCompiled bool
	opts           Options
}

// Open loads the whole tree once and runs a full check. The returned Result
// describes that cold run.
func Open(opts Options) (*Workspace, Result, error) {
	start := time.Now()
	w := &Workspace{
		opts:        opts,
		docs:        make(map[string]*DocEntry),
		parseErrors: make(map[string]string),
	}

	if err := w.discover(false); err != nil {
		return nil, Result{}, err
	}
	w.filterWarnings = w.relaxedWarnings()
	if err := w.loadResults(); err != nil {
		return nil, Result{}, err
	}
	res, err := w.refresh(start, true)
	if err != nil {
		return nil, Result{}, err
	}
	res.Cold = true
	return w, res, nil
}

// Report returns the latest check report. It is rebuilt by every Apply.
func (w *Workspace) Report() *reporter.Report { return w.report }

// Documents returns the authored documents in directory order. The synthetic
// results document is not included. Full content is retained only when
// Options.KeepBodies is set; the check pipeline reads the per-file facts.
func (w *Workspace) Documents() []model.Document {
	docs := make([]model.Document, 0, len(w.dirs))
	for _, dir := range w.dirs {
		if e := w.docs[dir]; e != nil {
			docs = append(docs, e.Document)
		}
	}
	return docs
}

// DocEntry returns the resident document for a directory, or nil.
func (w *Workspace) DocEntry(dir string) *DocEntry { return w.docs[filepath.Clean(dir)] }

// FileHash is one .md file and the hash of the bytes it had when the resident
// state was built.
type FileHash struct {
	Path string
	Hash [32]byte
}

// FileHashes returns every document's .md files and content hashes in document
// order, as a copy. A caller that renders prose on demand compares what it reads
// against these, so it never serves text newer than the graph it renders with.
func (w *Workspace) FileHashes() map[string][]FileHash {
	out := make(map[string][]FileHash, len(w.dirs))
	for _, dir := range w.dirs {
		entry := w.docs[dir]
		if entry == nil {
			continue
		}
		files := make([]FileHash, 0, len(entry.Ordered))
		for _, path := range entry.Ordered {
			if fe := entry.Files[path]; fe != nil {
				files = append(files, FileHash{Path: fe.Path, Hash: fe.Hash})
			}
		}
		out[dir] = files
	}
	return out
}

// Graph returns the graph built by the last check.
func (w *Workspace) Graph() *graph.Graph { return w.graph }

// CheckResults returns the findings of the last check.
func (w *Workspace) CheckResults() []graph.CheckResult { return w.checks }

// allDocs lists the resident documents in directory order.
func (w *Workspace) allDocs() []*DocEntry {
	entries := make([]*DocEntry, 0, len(w.dirs))
	for _, dir := range w.dirs {
		if e := w.docs[dir]; e != nil {
			entries = append(entries, e)
		}
	}
	return entries
}

// schemaDocs projects the resident schemas onto the document shape the shared
// attribute-set helpers expect. It is what keeps the filter's declared
// attributes and the disjoint-check set identical to a cold run's.
func (w *Workspace) schemaDocs() []model.Document {
	docs := make([]model.Document, 0, len(w.dirs))
	for _, entry := range w.allDocs() {
		docs = append(docs, model.Document{
			Path:       entry.Dir,
			XReqmd:     entry.XReqmd,
			Properties: entry.Properties,
		})
	}
	return docs
}

// discover (re)builds the document directory list, loads the schemas of the
// documents that are new on disk, drops the ones that vanished and then parses
// the files that have no facts yet. staleAll re-parses every resident document,
// which is what a changed projection set requires.
func (w *Workspace) discover(staleAll bool) error {
	dirs, err := parser.DocDirs(w.opts.Root)
	if err != nil {
		return fmt.Errorf("discovering documents: %w", err)
	}
	seen := make(map[string]bool, len(dirs))
	var pending []*DocEntry
	for _, dir := range dirs {
		dir = filepath.Clean(dir)
		seen[dir] = true
		if _, ok := w.docs[dir]; ok {
			continue
		}
		entry := &DocEntry{Dir: dir, Files: make(map[string]*FileEntry)}
		w.docs[dir] = entry
		pending = append(pending, entry)
	}
	for dir := range w.docs {
		if !seen[dir] {
			delete(w.docs, dir)
		}
	}
	w.dirs = w.dirs[:0]
	for _, dir := range dirs {
		w.dirs = append(w.dirs, filepath.Clean(dir))
	}

	// Schemas come first: the --filter typo check and the disjoint-check
	// projection set both need every document's schema before one requirement
	// is projected.
	if err := parallelEntries(pending, w.loadSchema); err != nil {
		return err
	}
	if err := w.compileFilter(); err != nil {
		return err
	}
	if w.syncDisjoint() || staleAll {
		// Every resident fact was projected with the old set, and the attribute
		// maps it read are gone, so the whole tree is re-parsed.
		pending = w.allDocs()
		for _, entry := range pending {
			entry.drop()
		}
	}
	return parallelEntries(pending, w.loadFiles)
}

// parallelEntries runs fn over entries on one worker pool, the same way
// parser.Discover does, so a cold watch/serve start costs what a cold check
// costs. The error reported is the first entry in walk order regardless of
// completion order.
func parallelEntries(entries []*DocEntry, fn func(*DocEntry) error) error {
	errs := make([]error, len(entries))
	workers := min(runtime.NumCPU(), len(entries))
	work := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range work {
				errs[i] = fn(entries[i])
			}
		})
	}
	for i := range entries {
		work <- i
	}
	close(work)
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// loadSchema reads and compiles a document's schema.yaml.
func (w *Workspace) loadSchema(entry *DocEntry) error {
	path := filepath.Join(entry.Dir, "schema.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading schema %s: %w", path, err)
	}
	entry.SchemaHash = sha256.Sum256(raw)
	entry.Schema, err = parser.ParseSchema(raw)
	if err != nil {
		return fmt.Errorf("loading %s: %w", entry.Dir, err)
	}
	entry.XReqmd = schema.ExtractXReqmd(entry.Schema)
	entry.Properties = schema.ExtractProperties(entry.Schema)
	entry.Compiled, entry.CompileErr = schema.Compile(entry.Schema, entry.Dir)
	return nil
}

// loadFiles parses every .md file of a document, in name order.
func (w *Workspace) loadFiles(entry *DocEntry) error {
	files, err := parser.MDFiles(entry.Dir)
	if err != nil {
		return fmt.Errorf("loading %s: %w", entry.Dir, err)
	}
	entry.drop()
	entry.Files = make(map[string]*FileEntry, len(files))
	for _, path := range files {
		fe, err := w.loadFile(entry, path)
		if err != nil {
			return err
		}
		entry.Files[path] = fe
		entry.Ordered = append(entry.Ordered, path)
	}
	w.assemble(entry)
	return nil
}

// loadFile reads, parses and projects one .md file.
func (w *Workspace) loadFile(entry *DocEntry, path string) (*FileEntry, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	fe := &FileEntry{Path: path, Hash: sha256.Sum256(src)}
	if err := w.project(entry, fe, src); err != nil {
		return nil, err
	}
	return fe, nil
}

// project parses one file and reduces it to its fact form: every requirement's
// schema validation and --filter match happen here, while its attribute map is
// alive, and the map is gone on return.
func (w *Workspace) project(entry *DocEntry, fe *FileEntry, src []byte) error {
	nodes, title, meta, err := parser.ParseSrc(src, fe.Path, parser.ParseOptions{
		AllowChunking: true,
		DropBodies:    !w.opts.KeepBodies,
	})
	if err != nil {
		return fmt.Errorf("parsing %s: %w", fe.Path, err)
	}

	reqs := model.CollectRequirements(nodes)
	facts := model.FileFacts{
		Kind: model.FileKindReq,
		Meta: model.DocFileMeta{Title: title},
		Reqs: make([]model.ReqFact, 0, len(reqs)),
	}
	factOpts := model.FactOptions{
		DisjointAttrs:  w.disjoint,
		KeepTitles:     w.opts.KeepTitles,
		KeepSourceRefs: w.opts.KeepSourceRefs,
	}
	// Only a relaxed filter can reference an attribute no schema declares, and
	// only the names on this file's requirements can settle it, so presence is
	// recorded while the attribute map is still here.
	var refs []string
	if w.compiledFilter != nil && w.opts.RelaxedFilter {
		refs = w.compiledFilter.Refs()
	}
	found := make(map[string]struct{}, len(refs))

	for _, req := range reqs {
		fact := model.FactFromNode(req, entry.XReqmd, factOpts)
		fact.FilteredIn = true
		if w.compiledFilter != nil {
			match, merr := w.compiledFilter.Match(req)
			if merr != nil {
				// The expression runs per requirement in a cold run too, so its
				// failure is reported with the wording that run uses.
				return fmt.Errorf("collecting matching IDs: %w", merr)
			}
			fact.FilteredIn = match
		}
		// Only a requirement inside the filter view is validated, and only when
		// its document's schema compiled.
		if entry.Compiled != nil && fact.FilteredIn {
			if verr := entry.Compiled.Validate(req.Attrs); verr != nil {
				facts.ValErrors = append(facts.ValErrors, model.FactFinding{
					File:    req.Source,
					ReqID:   req.ID,
					Message: verr.Error(),
				})
			}
		}
		for _, ref := range refs {
			if _, ok := req.Attrs[ref]; ok {
				found[ref] = struct{}{}
			}
		}
		facts.Reqs = append(facts.Reqs, fact)
	}

	fe.Facts = facts
	if len(found) > 0 {
		fe.FoundRefs = slices.Sorted(maps.Keys(found))
	}
	if w.opts.KeepBodies {
		fe.Nodes, fe.Meta = nodes, meta
	}
	return nil
}

// assemble rebuilds a document's merged content tree from its files.
func (w *Workspace) assemble(entry *DocEntry) {
	var nodes []*model.Node
	title := ""
	meta := make(map[string]any)
	for i, path := range entry.Ordered {
		fe := entry.Files[path]
		if fe == nil {
			continue
		}
		nodes = append(nodes, fe.Nodes...)
		if i == 0 {
			title = fe.Facts.Meta.Title
		}
		for k, v := range fe.Meta {
			if _, exists := meta[k]; !exists {
				meta[k] = v
			}
		}
	}
	entry.Document = model.Document{
		Path:       entry.Dir,
		Schema:     entry.Schema,
		Title:      title,
		Nodes:      nodes,
		XReqmd:     entry.XReqmd,
		Properties: entry.Properties,
		Meta:       meta,
	}
}

// FilterWarnings returns the --relaxed-filter warnings produced when the
// filter was compiled. The caller prints them once, as a cold check does.
func (w *Workspace) FilterWarnings() []string { return w.filterWarnings }

// compileFilter compiles the --filter expression once, against the attributes
// the schemas declare. The expression then runs per requirement in project,
// while that requirement's attribute map is alive, so no later pass needs it.
func (w *Workspace) compileFilter() error {
	if w.filterCompiled {
		return nil
	}
	w.filterCompiled = true
	if w.opts.FilterExpr == "" {
		return nil
	}
	declared := filter.BuildValidAttrs(w.schemaDocs())
	// Relaxed mode compiles against the declared set alone: the compile only
	// decides which warnings to print, and whether an undeclared name is
	// "unknown" depends on the requirements, which are not loaded yet. The
	// warnings are rendered afterwards by relaxedWarnings, from the same
	// expression.
	if w.opts.RelaxedFilter {
		f, _, err := filter.CompileRelaxed(w.opts.FilterExpr, declared, declared)
		if err != nil {
			return fmt.Errorf("compiling filter %q: %w", w.opts.FilterExpr, err)
		}
		w.compiledFilter = f
		return nil
	}
	f, err := filter.Compile(w.opts.FilterExpr, declared)
	if err != nil {
		return fmt.Errorf("compiling filter %q: %w", w.opts.FilterExpr, err)
	}
	w.compiledFilter = f
	return nil
}

// relaxedWarnings renders the --relaxed-filter warnings a cold run prints: one
// per referenced name that is not declared in any schema.yaml, with the
// requirements' own attributes settling whether it is undeclared-but-present
// or unknown.
func (w *Workspace) relaxedWarnings() []string {
	if w.compiledFilter == nil || !w.opts.RelaxedFilter {
		return nil
	}
	declared := filter.BuildValidAttrs(w.schemaDocs())
	valid := maps.Clone(declared)
	for _, entry := range w.allDocs() {
		for _, path := range entry.Ordered {
			if fe := entry.Files[path]; fe != nil {
				for _, ref := range fe.FoundRefs {
					valid[ref] = struct{}{}
				}
			}
		}
	}
	// The expression is already compiled and validated; this second compile
	// only renders the warnings, exactly as a cold whole-tree run does.
	_, warnings, _ := filter.CompileRelaxed(w.opts.FilterExpr, valid, declared)
	return warnings
}

// syncDisjoint recomputes the disjoint-check attribute set from the resident
// schemas and reports whether it changed. A change invalidates every projected
// fact, whose values were copied while the attribute map was alive.
func (w *Workspace) syncDisjoint() bool {
	attrs := graph.CollectDisjointAttrs(w.schemaDocs(), w.opts.DisjointChecks)
	if slices.Equal(attrs, w.disjoint) {
		return false
	}
	w.disjoint = attrs
	return true
}

// loadResults (re)loads ephemeral verification results.
func (w *Workspace) loadResults() error {
	if len(w.opts.ResultsPaths) == 0 {
		return nil
	}
	merged, _, warnings, err := verify.LoadVerdicts(w.opts.ResultsPaths)
	if err != nil {
		return fmt.Errorf("loading verification results: %w", err)
	}
	w.resultWarnings = warnings
	w.resultDoc = verify.Synthesize(merged)
	return nil
}

// Apply folds a debounced change set into the resident tree and re-checks.
func (w *Workspace) Apply(cs ChangeSet) (Result, error) {
	start := time.Now()
	changedDocs := make(map[string]bool)
	rescan := cs.FullRescan
	staleAll := false
	resultsDirty := false

	for _, path := range cs.Paths {
		path = filepath.Clean(path)
		if w.isResultPath(path) {
			resultsDirty = true
			continue
		}
		base := filepath.Base(path)
		dir := filepath.Clean(filepath.Dir(path))
		entry := w.docs[dir]

		switch {
		case base == "schema.yaml":
			if entry == nil {
				rescan = true // a new document directory
				continue
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				rescan = true // deleted: the directory is no longer a document
				continue
			}
			if sha256.Sum256(raw) == entry.SchemaHash {
				continue // touched, content unchanged
			}
			if err := w.loadSchema(entry); err != nil {
				w.parseErrors[path] = err.Error()
				changedDocs[dir] = true
				continue
			}
			delete(w.parseErrors, path)
			changedDocs[dir] = true
			if w.syncDisjoint() {
				// The projection set moved, so no resident fact is trustworthy.
				staleAll = true
				continue
			}
			if err := w.reparseDoc(entry); err != nil {
				return Result{Duration: time.Since(start)}, err
			}

		case strings.HasSuffix(base, ".md"):
			if entry == nil {
				rescan = true
				continue
			}
			if w.reloadFile(entry, path) {
				w.assemble(entry)
				changedDocs[dir] = true
			}
		}
	}

	if resultsDirty {
		if err := w.loadResults(); err != nil {
			return Result{Duration: time.Since(start)}, err
		}
	}
	if rescan || staleAll {
		if err := w.discover(staleAll); err != nil {
			return Result{Duration: time.Since(start)}, err
		}
		for dir := range w.docs {
			changedDocs[dir] = true
		}
	}

	changed := make([]string, 0, len(changedDocs))
	for dir := range changedDocs {
		changed = append(changed, dir)
	}
	slices.Sort(changed)

	res, err := w.refresh(start, false)
	res.Docs = changed
	res.Changed = len(changed)
	return res, err
}

// reloadFile re-reads one file, records a parse failure as a parse error (a
// broken file must not kill the session) and splices it back into its document.
// It reports whether the document's content changed. The hash is compared
// before the file is parsed, so a duplicate watcher event or a content-identical
// touch costs one read and nothing else.
func (w *Workspace) reloadFile(entry *DocEntry, path string) bool {
	src, err := os.ReadFile(path)
	if err != nil {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			w.removeFile(entry, path)
			delete(w.parseErrors, path)
		default:
			w.removeFile(entry, path)
			w.parseErrors[path] = fmt.Errorf("reading %s: %w", path, err).Error()
		}
		return true
	}
	hash := sha256.Sum256(src)
	if old := entry.Files[path]; old != nil && old.Hash == hash {
		return false
	}
	fe := &FileEntry{Path: path, Hash: hash}
	if err := w.project(entry, fe, src); err != nil {
		// A file that does not parse must not kill the session: drop its (now
		// unrepresentable) requirements and report the problem as a parse
		// error, exactly as a cold run does.
		w.removeFile(entry, path)
		w.parseErrors[path] = err.Error()
		return true
	}
	delete(w.parseErrors, path)
	if _, known := entry.Files[path]; !known {
		entry.Ordered = append(entry.Ordered, path)
		slices.Sort(entry.Ordered)
	}
	entry.Files[path] = fe
	return true
}

// reparseDoc re-reads and re-projects every file of a document. A schema change
// invalidates each requirement's validation and every projected disjoint value,
// and the attribute maps those came from are gone, so the document is re-parsed
// rather than re-validated.
func (w *Workspace) reparseDoc(entry *DocEntry) error {
	files, err := parser.MDFiles(entry.Dir)
	if err != nil {
		return fmt.Errorf("loading %s: %w", entry.Dir, err)
	}
	entry.drop()
	for _, path := range files {
		w.reloadFile(entry, path)
	}
	w.assemble(entry)
	return nil
}

// removeFile drops a deleted file from its document. The caller reassembles.
func (w *Workspace) removeFile(entry *DocEntry, path string) {
	delete(entry.Files, path)
	for i, p := range entry.Ordered {
		if p == path {
			entry.Ordered = append(entry.Ordered[:i], entry.Ordered[i+1:]...)
			break
		}
	}
}

// isResultPath reports whether a path belongs to the ephemeral results layer
// rather than to the spec tree.
func (w *Workspace) isResultPath(path string) bool {
	for _, rp := range w.opts.ResultsPaths {
		rp = filepath.Clean(rp)
		if path == rp || strings.HasPrefix(path, rp+string(os.PathSeparator)) {
			return true
		}
		if filepath.Dir(path) == filepath.Dir(rp) {
			return true
		}
	}
	return false
}

// refresh rebuilds the filter set, the graph and the report. It is the only
// place that knows the order of the passes, so `check --watch` and `serve` can
// never drift from a cold `check` run.
func (w *Workspace) refresh(start time.Time, cold bool) (Result, error) {
	// --filter scoping: the expression already ran per requirement while its
	// attribute map was alive, so the ID set is one walk over resident facts. A
	// nil set means no filter is active; an empty non-nil set means the filter
	// matched nothing.
	var filterSet map[string]struct{}
	if w.opts.FilterExpr != "" {
		filterSet = make(map[string]struct{})
		for _, entry := range w.allDocs() {
			for _, path := range entry.Ordered {
				fe := entry.Files[path]
				if fe == nil {
					continue
				}
				for i := range fe.Facts.Reqs {
					if fe.Facts.Reqs[i].FilteredIn {
						filterSet[fe.Facts.Reqs[i].ID] = struct{}{}
					}
				}
			}
		}
	}
	w.filterSet = filterSet

	g, err := w.buildGraph()
	if err != nil {
		return Result{}, fmt.Errorf("building trace graph: %w", err)
	}
	if filterSet != nil {
		g.SetFilter(filterSet)
	}
	checks := g.CheckResults()
	if w.opts.RelaxedVersions {
		graph.DemoteOutdatedVersionPins(checks)
	}
	for _, msg := range w.resultWarnings {
		if w.opts.IgnoreUnboundResults && strings.HasPrefix(msg, graph.CodeUnboundResult+":") {
			continue
		}
		checks = append(checks, graph.CheckResult{
			Level:   graph.LevelWarning,
			Code:    graph.CodeUnboundResult,
			Message: msg,
		})
	}
	w.graph = g
	w.checks = checks
	w.report = w.buildReport()

	res := Result{Duration: time.Since(start), Cold: cold}
	for _, gc := range checks {
		switch gc.Level {
		case graph.LevelError:
			res.Errors++
		case graph.LevelWarning:
			res.Warnings++
		}
	}
	// The summary counts a run's failures, so Pass 1 findings and parse errors
	// belong in it: a session that only counted graph errors printed
	// "0 errors" while listing schema violations underneath.
	res.Errors += len(w.report.ValErrors) + len(w.report.ParseErrors)
	for _, dh := range w.report.DocHeaders {
		res.Reqs += dh.ReqCount
	}
	return res, nil
}

// buildGraph rebuilds the whole graph from the resident facts. There is no
// in-place patch: a linear rebuild cannot disagree with a cold run, and it is
// the reason an edit may add, delete or rename a requirement freely.
//
// `serve` still renders from the graph's retained model, so its build is the
// model build; the facts path is what `check --watch` uses and what `serve`
// moves to with its own renderer.
func (w *Workspace) buildGraph() (*graph.Graph, error) {
	if w.opts.KeepBodies {
		docs := w.Documents()
		if w.resultDoc.Nodes != nil {
			docs = append(docs, w.resultDoc)
		}
		g, err := graph.New(docs)
		if err != nil {
			return nil, err
		}
		if len(w.disjoint) > 0 {
			g.SetDisjointAttrs(w.disjoint)
		}
		return g, nil
	}

	facts := w.docFacts()
	if w.resultDoc.Nodes != nil {
		// Results are synthesized requirement facts, so they join the same
		// build. They carry no disjoint values, exactly as in a cold run.
		facts = append(facts, model.DocFactsFromDocument(w.resultDoc, model.FactOptions{}))
	}
	return graph.NewFromFacts(facts, graph.BuildOptions{
		DisjointAttrs:  w.disjoint,
		KeepTitles:     w.opts.KeepTitles,
		KeepSourceRefs: w.opts.KeepSourceRefs,
	})
}

// docFacts projects the resident entries onto the graph's input form. The
// per-file fact slices are shared, never copied: only the small document
// records are assembled per refresh.
func (w *Workspace) docFacts() []model.DocFacts {
	facts := make([]model.DocFacts, 0, len(w.dirs))
	for _, entry := range w.allDocs() {
		files := make([]model.FileFacts, 0, len(entry.Ordered))
		for _, path := range entry.Ordered {
			if fe := entry.Files[path]; fe != nil {
				files = append(files, fe.Facts)
			}
		}
		doc := model.DocFacts{
			Path:        entry.Dir,
			XReqmd:      entry.XReqmd,
			SchemaTitle: schema.Title(entry.Schema),
			Files:       files,
		}
		if entry.CompileErr != nil {
			doc.SchemaErr = entry.CompileErr.Error()
		}
		facts = append(facts, doc)
	}
	return facts
}

// buildReport assembles the same structure a cold `check` run produces, so
// the report formatter is shared verbatim.
func (w *Workspace) buildReport() *reporter.Report {
	report := &reporter.Report{Strict: w.opts.Strict, GraphChecks: w.checks}
	if w.opts.FilterExpr != "" {
		report.Filter = w.opts.FilterExpr
	}
	for _, path := range slices.Sorted(maps.Keys(w.parseErrors)) {
		report.ParseErrors = append(report.ParseErrors, reporter.ParseError{
			File:    path,
			Message: w.parseErrors[path],
		})
	}

	for _, dir := range w.dirs {
		entry := w.docs[dir]
		if entry == nil {
			continue
		}
		header := reporter.DocHeader{Path: entry.Dir, Title: schema.Title(entry.Schema)}
		if entry.CompileErr != nil {
			report.ParseErrors = append(report.ParseErrors, reporter.ParseError{
				File:    entry.Dir,
				Message: fmt.Sprintf("compiling schema: %v", entry.CompileErr),
			})
			// A cold check still lists a schema-error document's requirements
			// in its header (it just never counts or validates them), so the
			// resident report must list them too.
			ids := make([]string, 0)
			for _, path := range entry.Ordered {
				fe := entry.Files[path]
				if fe == nil {
					continue
				}
				for i := range fe.Facts.Reqs {
					if id := fe.Facts.Reqs[i].ID; w.inFilter(id) {
						ids = append(ids, id)
					}
				}
			}
			header.ReqCount = len(ids)
			header.ReqIDs = ids
			report.DocHeaders = append(report.DocHeaders, header)
			continue
		}
		for _, path := range entry.Ordered {
			fe := entry.Files[path]
			if fe == nil {
				continue
			}
			for i := range fe.Facts.Reqs {
				id := fe.Facts.Reqs[i].ID
				if !w.inFilter(id) {
					continue
				}
				header.ReqIDs = append(header.ReqIDs, id)
			}
			for _, ve := range fe.Facts.ValErrors {
				if !w.inFilter(ve.ReqID) {
					continue
				}
				report.ValErrors = append(report.ValErrors, reporter.ValidationError{
					File:    ve.File,
					ReqID:   ve.ReqID,
					Message: ve.Message,
				})
			}
		}
		header.ReqCount = len(header.ReqIDs)
		report.TotalReqs += header.ReqCount
		report.ValidReqs += header.ReqCount - countInvalidReqs(report.ValErrors, header.ReqIDs)
		report.DocHeaders = append(report.DocHeaders, header)
	}

	report.NewIndex()
	return report
}

// inFilter reports whether a requirement ID is in the active filter set. A nil
// set means no filter is active.
func (w *Workspace) inFilter(reqID string) bool {
	if w.filterSet == nil {
		return true
	}
	_, ok := w.filterSet[reqID]
	return ok
}

// countInvalidReqs counts the distinct requirements among ids that have at
// least one Pass 1 finding, so a requirement with several findings is not
// subtracted from the valid count more than once.
func countInvalidReqs(errs []reporter.ValidationError, ids []string) int {
	if len(errs) == 0 {
		return 0
	}
	inDoc := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		inDoc[id] = struct{}{}
	}
	invalid := make(map[string]struct{})
	for _, ve := range errs {
		if _, ok := inDoc[ve.ReqID]; ok {
			invalid[ve.ReqID] = struct{}{}
		}
	}
	return len(invalid)
}
