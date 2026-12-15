// Package workspace keeps a spec tree resident in memory and re-checks it
// incrementally, so editing one file costs one file's parse and validation
// instead of a full tree walk. It backs both `reqmd watch` and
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
	"github.com/dVoo/reqmd/internal/spec"
	"github.com/dVoo/reqmd/internal/verify"
)

// Options configures a workspace. Every field mirrors a `reqmd check` flag, so
// the resident session behaves exactly like a cold run with the same flags.
type Options struct {
	Root           string
	ResultsPaths   []string
	FilterExpr     string
	DisjointChecks []string
	RelaxedFilter  bool
	Strict         bool
	// SchemaDirs are the invocation's explicit schema directories
	// (--schema-dir merged with REQMD_SCHEMA_DIR). They are indexed into the
	// session's schema registry and excluded from document discovery.
	SchemaDirs []string
	// IgnoreCodes drops findings of these graph check codes before the report
	// and the cycle's error counts, exactly as `check --ignore` does.
	IgnoreCodes []string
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
	// FullRescan re-reads the tree from disk: the document directory list, the
	// schemas and every file. Set when a directory or schema.yaml appeared or
	// disappeared, and on watcher event overflow, so no edit can ever be missed.
	FullRescan bool
}

// Result summarises one update.
type Result struct {
	Docs     []string // document directories whose content changed
	Duration time.Duration
	Reqs     int
	Errors   int
	Warnings int
	// Changed counts the documents that changed: a cycle that re-reads several
	// files of one document counts it once.
	Changed int
	// Results reports that verification results were re-read. A results-only
	// cycle changes verdicts and counts while no document file moved, so a
	// consumer that gates on Changed would keep serving the old verdicts.
	Results bool
	Cold    bool
}

// Workspace is a resident spec tree plus its last check result.
type Workspace struct {
	docs        map[string]*DocEntry
	filterView  spec.FilterView
	treeFilter  *filter.TreeFilter
	resultDoc   model.Document
	parseErrors map[string]string
	// parseErrorsMu guards parseErrors: the per-directory workers record their
	// failures in parallel, so every access goes through the helpers below.
	parseErrorsMu  sync.Mutex
	filterWarnings []string
	resultWarnings []graph.CheckResult
	graph          *graph.Graph
	report         *reporter.Report
	dirs           []string
	checks         []graph.CheckResult
	// disjoint is the disjoint-check attribute set every resident fact was
	// projected with. It is derived from the schemas, so it can change when a
	// schema does, which invalidates the projection and forces a re-parse.
	disjoint []string
	// schemaStamp is the schema directory set of the last registry rebuild. It
	// is re-stated on every applied batch, so a .reqmd/schemas directory that
	// appeared where no watch could announce it still rebuilds the registry.
	schemaStamp []string
	// registry resolves a schema $id to a vendored file. Its directories are
	// never document directories, and a change to one of them (or to a compiled
	// schema's dependency) rebuilds it.
	registry       *schema.SchemaRegistry
	filterCompiled bool
	// dirty records that the last cycle failed, so it cannot be trusted to have
	// converged. A document directory it staged in docs has no facts yet, and the
	// schemas, the filter or the file list may be half-applied, so the next cycle
	// re-reads the tree instead of trusting an incremental patch of it.
	dirty bool
	opts  Options
}

// Open loads the whole tree once and runs a full check. The returned Result
// describes that cold run.
func Open(opts Options) (*Workspace, Result, error) {
	start := time.Now()
	// One spelling for the whole resident session: every resident path (a
	// document directory, a schema dependency, a results file) is absolute, so a
	// watcher event and the resident state can never disagree about the same
	// file because one was spelled relative. canonicalPath is still used for the
	// comparisons themselves, because a symlinked root must match too.
	opts.Root = absPath(opts.Root)
	opts.SchemaDirs = absolutePaths(opts.SchemaDirs)
	opts.ResultsPaths = absolutePaths(opts.ResultsPaths)
	w := &Workspace{
		opts:        opts,
		docs:        make(map[string]*DocEntry),
		parseErrors: make(map[string]string),
	}
	if err := w.rebuildRegistry(); err != nil {
		return nil, Result{}, err
	}
	w.schemaStamp = w.schemaDirStamp()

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
// results document is not included. The documents carry no content tree: the
// check reads the per-file facts and `serve` re-reads a document's own files on
// demand.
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
	dirs, err := parser.DocDirs(w.opts.Root, w.registry.Dirs())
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
			// A directory that is no longer a document keeps no rows either: its
			// file parse errors described files a cold run does not read, so
			// leaving them behind kept PARSE ERROR rows and exit 2 alive forever.
			w.dropParseErrors(dir)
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
	changed, err := w.syncDisjoint()
	if err != nil {
		return err
	}
	if changed || staleAll {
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

// loadSchema reads and compiles a document's schema.yaml. A schema that cannot
// be read or parsed is recorded as the document's compile failure instead of
// killing the session: there is nothing to validate its requirements against, so
// they are reported unvalidated and stay out of the counts, exactly as for a
// schema that does not compile.
func (w *Workspace) loadSchema(entry *DocEntry) error {
	path := filepath.Join(entry.Dir, "schema.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		w.schemaLoadFailed(entry, fmt.Errorf("reading schema: %w", err))
		return nil
	}
	entry.SchemaHash = sha256.Sum256(raw)
	entry.Schema, err = parser.ParseSchema(raw)
	if err != nil {
		w.schemaLoadFailed(entry, err)
		return nil
	}
	// The compiled schema is the only source of properties: the raw map has not
	// resolved a single $ref, so it cannot see a composed attribute.
	entry.Compiled, entry.CompileErr = schema.Compile(entry.Schema, entry.Dir, w.registry)
	if entry.CompileErr != nil {
		// A failed compile leaves nothing the previous one produced. A stale
		// x-reqmd block would keep the document's identity, its type and its
		// upstream tokens alive, so the resident report would carry findings a
		// cold run over the same tree does not have.
		entry.Compiled, entry.XReqmd, entry.Properties = nil, nil, nil
		return nil // the schema error already covers a malformed x-reqmd block
	}
	entry.XReqmd = entry.Compiled.XReqmd
	entry.Properties = entry.Compiled.PropertyNames()
	return nil
}

// schemaLoadFailed records a schema that could not be read or parsed. The
// document keeps listing its requirement rows, all unvalidated.
func (w *Workspace) schemaLoadFailed(entry *DocEntry, err error) {
	entry.Schema, entry.Properties, entry.XReqmd = nil, nil, nil
	entry.Compiled = nil
	entry.CompileErr = fmt.Errorf("loading %s: %w", entry.Dir, err)
	// A failed read must not leave the last successful hash behind: a later event
	// carrying the same bytes would short-circuit the hash check in Apply and the
	// stale CompileErr would never be cleared.
	entry.SchemaHash = [32]byte{}
}

// schemaBroken reports whether any resident document's schema failed to load or
// compile. Such a document has no dependency list — a compile that never got as
// far as resolving a ref records none — so a file an event names cannot be
// attributed to it by path; only the failure itself says a recompile is needed.
func (w *Workspace) schemaBroken() bool {
	return slices.ContainsFunc(w.allDocs(), func(entry *DocEntry) bool { return entry.CompileErr != nil })
}

// rebuildRegistry re-indexes the invocation's schema directories. Watch and
// serve call it when a vendored schema or a schema directory changed, so a new
// or edited $id resolves before the affected schemas are recompiled.
func (w *Workspace) rebuildRegistry() error {
	reg, err := schema.NewSchemaRegistry(w.opts.SchemaDirs, w.opts.Root)
	if err != nil {
		return fmt.Errorf("indexing schema directories: %w", err)
	}
	w.registry = reg
	return nil
}

// reloadSchemas recompiles every resident document's schema after the registry
// or a dependency changed, and forgets the compiled --filter: the declared
// attribute set it was checked against may have moved with the schema.
// schema.Compile re-hashes every dependency, so a cached compilation is only
// reused when the bytes it loaded are still the same.
func (w *Workspace) reloadSchemas() error {
	if err := w.rebuildRegistry(); err != nil {
		return err
	}
	w.schemaStamp = w.schemaDirStamp()
	w.filterCompiled = false
	w.treeFilter = nil
	return parallelEntries(w.allDocs(), w.loadSchema)
}

// schemaDirStamp lists the directories a registry rebuild would index: the
// configured ones and every .reqmd/schemas directory the upward walk passes that
// exists. It is stat-only, which is what makes it cheap enough for every applied
// batch — and that is what indexes a schema directory appearing where no watch
// can announce it, without a tree walk per batch.
func (w *Workspace) schemaDirStamp() []string {
	dirs := slices.Clone(w.opts.SchemaDirs)
	for _, dir := range schema.CandidateSchemaDirs(w.opts.Root, "") {
		if isDir(dir) {
			dirs = append(dirs, dir)
		}
	}
	slices.Sort(dirs)
	return dirs
}

// WatchDirs lists the directories a resident session must also watch: the
// schema registry's directories and the directory of every compiled schema
// dependency. They may live outside Root, inside .reqmd, or in another project.
func (w *Workspace) WatchDirs() []string {
	dirs := w.registry.Dirs()
	seen := make(map[string]bool, len(dirs))
	for _, dir := range dirs {
		seen[dir] = true
	}
	for _, entry := range w.allDocs() {
		if entry.Compiled == nil {
			continue
		}
		for _, dep := range entry.Compiled.Deps {
			dir := filepath.Dir(dep)
			if !seen[dir] {
				seen[dir] = true
				dirs = append(dirs, dir)
			}
		}
	}
	return dirs
}

// absPath renders p absolute, unchanged when it cannot be resolved. It is what
// Open applies once to Root, SchemaDirs and ResultsPaths.
func absPath(p string) string {
	if p == "" {
		return p
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}

// absolutePaths renders every path of a copy of paths absolute, so the caller's
// slice is never written through.
func absolutePaths(paths []string) []string {
	if len(paths) == 0 {
		return paths
	}
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = absPath(p)
	}
	return out
}

// canonicalPath is the spelling a path comparison uses: absolute with symlinks
// resolved. A path that cannot be resolved falls back to its cleaned absolute
// form, because a comparison still has to answer and the read that follows
// reports the real failure.
func canonicalPath(p string) string {
	abs := absPath(p)
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	return filepath.Clean(abs)
}

// isSchemaPath reports whether path can only affect schema compilation: a
// dependency of a compiled schema (in the broken-schema case the file a relative
// $ref names), or a file inside a schema registry directory.
func (w *Workspace) isSchemaPath(path string) bool {
	canonical := canonicalPath(path)
	for _, entry := range w.allDocs() {
		if entry.Compiled == nil {
			continue
		}
		for dep := range entry.Compiled.DepHashes {
			if canonicalPath(dep) == canonical {
				return true
			}
		}
	}
	for _, dir := range w.registry.Dirs() {
		if withinPath(dir, canonical) {
			return true
		}
	}
	return false
}

// withinPath reports whether p is dir itself or below it, comparing canonical
// forms so `./schemas/x.yaml` and `/abs/schemas/x.yaml` agree.
func withinPath(dir, p string) bool {
	dir, p = canonicalPath(dir), canonicalPath(p)
	return p == dir || strings.HasPrefix(p, dir+string(os.PathSeparator))
}

// isReqmdPath reports whether path lies inside a .reqmd metadata directory,
// which is where an auto-discovered schema registry lives. Such a path settles
// no document, but it can add the schema directory a leaf's ref needs, so the
// registry has to be rebuilt before the next recompile.
func isReqmdPath(path string) bool {
	return slices.Contains(strings.Split(filepath.Clean(path), string(os.PathSeparator)), ".reqmd")
}

// loadFiles parses every .md file of a document, in name order. A file that
// cannot be read or parsed is recorded as a parse error and left out of the
// document; the rest of the tree is unaffected, so a cold start survives exactly
// the failures an edit already survives.
func (w *Workspace) loadFiles(entry *DocEntry) error {
	files, err := parser.MDFiles(entry.Dir)
	var fileErrs parser.ParseErrors
	if err != nil && !errors.As(err, &fileErrs) {
		return fmt.Errorf("loading %s: %w", entry.Dir, err)
	}
	// Every recorded failure of this directory is re-derived below, so the stale
	// ones are dropped first and an entry that cannot be a file at all is
	// recorded after the drop.
	entry.drop()
	w.dropParseErrors(entry.Dir)
	for _, pe := range fileErrs {
		w.setParseError(pe.File, pe.Message)
	}
	entry.Files = make(map[string]*FileEntry, len(files))
	for _, path := range files {
		fe, err := w.loadFile(entry, path)
		if err != nil {
			continue // loadFile already recorded the failure as a parse error
		}
		entry.Files[path] = fe
		entry.Ordered = append(entry.Ordered, path)
	}
	w.assemble(entry)
	return nil
}

// loadFile reads, parses and projects one .md file. A failure is recorded as the
// file's parse error and returned.
func (w *Workspace) loadFile(entry *DocEntry, path string) (*FileEntry, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		w.setParseError(path, parser.FileError(path, "reading", err).Message)
		return nil, err
	}
	fe := &FileEntry{Path: path, Hash: sha256.Sum256(src)}
	if err := w.project(entry, fe, src); err != nil {
		w.setParseError(path, parser.FileError(path, "parsing", err).Message)
		return nil, err
	}
	return fe, nil
}

// setParseError records one file's failure. loadFiles runs on the parallel
// per-directory workers, so every access to parseErrors takes its mutex.
func (w *Workspace) setParseError(path, msg string) {
	w.parseErrorsMu.Lock()
	defer w.parseErrorsMu.Unlock()
	w.parseErrors[path] = msg
}

// dropParseError forgets one file's failure.
func (w *Workspace) dropParseError(path string) {
	w.parseErrorsMu.Lock()
	defer w.parseErrorsMu.Unlock()
	delete(w.parseErrors, path)
}

// dropParseErrors clears the recorded failures of one document directory, which
// re-reading all of its files replaces.
func (w *Workspace) dropParseErrors(dir string) {
	w.parseErrorsMu.Lock()
	defer w.parseErrorsMu.Unlock()
	for path := range w.parseErrors {
		if filepath.Dir(path) == dir {
			delete(w.parseErrors, path)
		}
	}
}

// project reduces one file to its fact form with the pipeline's one file→facts
// projection (parser.ProjectFile). Only the bytes and the place the result is
// stored differ from what `check` streams.
func (w *Workspace) project(entry *DocEntry, fe *FileEntry, src []byte) error {
	// Only a relaxed filter can reference an attribute no schema declares, and
	// only the names on this file's requirements can settle it, so presence is
	// recorded while the attribute map is still here.
	var refs []string
	if w.treeFilter != nil && w.treeFilter.Filter != nil && w.opts.RelaxedFilter {
		refs = w.treeFilter.Filter.Refs()
	}

	out, err := parser.ProjectFile(fe.Path, src, parser.FileProjection{
		XReqmd:        entry.XReqmd,
		Compiled:      entry.Compiled,
		Filter:        w.compiledFilter(),
		Refs:          refs,
		Fact:          model.FactOptions{DisjointAttrs: w.disjoint, KeepTitles: w.opts.KeepTitles, KeepSourceRefs: w.opts.KeepSourceRefs},
		AllowChunking: true,
	})
	if err != nil {
		// The expression runs per requirement in a cold run too, so its failure
		// is reported with the wording that run uses.
		var filterErr *parser.FilterError
		if errors.As(err, &filterErr) && filterErr.Eval {
			return fmt.Errorf("collecting matching IDs: %w", filterErr.Err)
		}
		return err
	}
	fe.Facts = out.Facts
	fe.FoundRefs = out.FoundRefs
	return nil
}

// assemble fills a document's header fields from its resident metadata: the
// path and x-reqmd block, its schema's title and declared properties, and the
// title of its first file. The requirements are not merged in — they stay in the
// per-file facts.
func (w *Workspace) assemble(entry *DocEntry) {
	title := ""
	if len(entry.Ordered) > 0 {
		if fe := entry.Files[entry.Ordered[0]]; fe != nil {
			title = fe.Facts.Meta.Title
		}
	}
	var itemRefFields []model.ItemRefField
	if entry.Compiled != nil {
		itemRefFields = entry.Compiled.ItemRefFields
	}
	entry.Document = model.Document{
		Path:          entry.Dir,
		SchemaTitle:   entry.Compiled.Title(),
		Title:         title,
		XReqmd:        entry.XReqmd,
		Properties:    entry.Properties,
		ItemRefFields: itemRefFields,
	}
}

// FilterWarnings returns the --relaxed-filter warnings produced when the
// filter was compiled. The caller prints them once, as a cold check does.
func (w *Workspace) FilterWarnings() []string { return w.filterWarnings }

// compiledFilter is the resident --filter expression, nil when no filter is
// active. It is read on every projection, so it has one accessor.
func (w *Workspace) compiledFilter() *filter.Filter {
	if w.treeFilter == nil {
		return nil
	}
	return w.treeFilter.Filter
}

// compileFilter compiles the --filter expression once, against the attributes
// the schemas declare. The expression then runs per requirement in project,
// while that requirement's attribute map is alive, so no later pass needs it.
//
// filterCompiled is only set by a compile that succeeded: a session that cannot
// evaluate its filter must not evaluate unfiltered, so every cycle retries this
// (see Apply) until it succeeds. A failed compile also drops the previous
// filter, which was checked against a schema picture that has since moved.
func (w *Workspace) compileFilter() error {
	if w.filterCompiled {
		return nil
	}
	w.treeFilter = nil
	if w.opts.FilterExpr == "" {
		w.filterCompiled = true
		return nil
	}
	declared := filter.BuildValidAttrs(w.schemaDocs())
	// filter.CompileTree is the shared rule a cold check and a resident session
	// both apply: a schema that did not compile relaxes the compile (the schema
	// error already sets exit 2), and only an explicit --relaxed-filter warns.
	// The warnings are rendered afterwards by relaxedWarnings, from the refs this
	// compile collected.
	tf, err := filter.CompileTree(w.opts.FilterExpr, declared, w.opts.RelaxedFilter, w.schemaBroken())
	if err != nil {
		return fmt.Errorf("compiling filter %q: %w", w.opts.FilterExpr, err)
	}
	w.treeFilter = tf
	w.filterCompiled = true
	return nil
}

// relaxedWarnings renders the --relaxed-filter warnings a cold run prints: one
// per referenced name that is not declared in any schema.yaml, with the
// requirements' own attributes settling whether it is undeclared-but-present
// or unknown.
func (w *Workspace) relaxedWarnings() []string {
	if w.compiledFilter() == nil {
		return nil
	}
	declared := filter.BuildValidAttrs(w.schemaDocs())
	found := make(map[string]struct{})
	for _, entry := range w.allDocs() {
		for _, path := range entry.Ordered {
			if fe := entry.Files[path]; fe != nil {
				for _, ref := range fe.FoundRefs {
					found[ref] = struct{}{}
				}
			}
		}
	}
	// The refs were captured when the expression compiled; this only renders
	// them, exactly as a cold whole-tree run does. The shared rule returns
	// nothing unless --relaxed-filter was given explicitly.
	return w.treeFilter.Warnings(declared, found)
}

// syncDisjoint recomputes the disjoint-check attribute set from the resident
// schemas, rejects a set the schemas cannot support, and reports whether it
// changed. A change invalidates every projected fact, whose values were copied
// while the attribute map was alive.
func (w *Workspace) syncDisjoint() (bool, error) {
	attrs := model.CollectDisjointAttrs(w.schemaDocs(), w.opts.DisjointChecks)
	// Validate before the equality short-circuit: an edit to schema.yaml can
	// leave a set the session already carried unsupportable — the declaring
	// schema dropped the attribute, or retyped it from array to string —
	// without changing the set itself, and a cold check fails on that tree.
	// A schema that did not compile is reported as a PARSE ERROR instead, so
	// it must not mask that error (see compileFilter).
	if len(attrs) > 0 && !w.schemaBroken() {
		entries := w.allDocs()
		compiled := make([]*schema.Compiled, 0, len(entries))
		for _, entry := range entries {
			if entry.Compiled != nil {
				compiled = append(compiled, entry.Compiled)
			}
		}
		if err := schema.ValidateDisjointAttrs(attrs, compiled); err != nil {
			return false, err
		}
	}
	if slices.Equal(attrs, w.disjoint) {
		return false, nil
	}
	w.disjoint = attrs
	return true, nil
}

// loadResults (re)loads ephemeral verification results.
func (w *Workspace) loadResults() error {
	if len(w.opts.ResultsPaths) == 0 {
		return nil
	}
	merged, warnings, err := verify.LoadMerged(w.opts.ResultsPaths, w.registry)
	if err != nil {
		return fmt.Errorf("loading verification results: %w", err)
	}
	w.resultWarnings = warnings
	w.resultDoc = verify.Synthesize(merged)
	return nil
}

// Apply folds a debounced change set into the resident tree and re-checks.
//
// A cycle that fails leaves the report and the snapshot exactly as the last
// successful cycle produced them and reports the error to the caller, which is
// what keeps a resident session honest: it never reports a tree it could not
// check, and it stays alive for the next edit. It also marks the session dirty,
// so the next cycle re-reads the tree (discover with staleAll) instead of
// patching a half-applied state: that is what loads a document directory a
// failed cycle had already staged, and what makes the next successful cycle
// produce the report a cold run over the same tree produces.
func (w *Workspace) Apply(cs ChangeSet) (Result, error) {
	res, err := w.apply(cs)
	w.dirty = err != nil
	return res, err
}

// apply is Apply's body: one cycle, with no promise about the state it leaves
// behind when it fails (Apply owns that promise).
func (w *Workspace) apply(cs ChangeSet) (Result, error) {
	start := time.Now()
	// Nothing may be projected without a compiled filter: a session that cannot
	// compile it must not evaluate unfiltered. So every cycle retries the compile,
	// whatever the batch names, and a cycle that still has no filter re-reads the
	// tree — that is the one pass that recompiles it against the schemas on disk
	// and then reloads every fact with it.
	filterBroken := w.compileFilter() != nil
	changedDocs := make(map[string]bool)
	rescan := cs.FullRescan || w.dirty || filterBroken
	schemaStale := false
	resultsDirty := false

	// A schema directory can appear where no watch announces it: a .reqmd above
	// the watched root, or a .reqmd/schemas under a .reqmd the tree walk treats as
	// hidden. One stat per candidate path is cheap enough for every batch, and it
	// is what keeps the registry from staying stale until a restart.
	if stamp := w.schemaDirStamp(); !slices.Equal(stamp, w.schemaStamp) {
		schemaStale = true
	}

	for _, path := range cs.Paths {
		path = filepath.Clean(path)
		if w.isResultPath(path) {
			resultsDirty = true
			continue
		}
		if filterBroken {
			// No path in this batch can be applied incrementally while the filter
			// is uncompiled, and the rescan re-reads every schema, document and
			// file from disk anyway, so no edit is lost by skipping it here.
			continue
		}
		base := filepath.Base(path)
		dir := filepath.Clean(filepath.Dir(path))
		entry := w.docs[dir]

		switch {
		case w.isSchemaPath(path) || isReqmdPath(path):
			// A schema dependency, a vendored schema directory or anything inside
			// a .reqmd metadata directory changed: the registry and every compiled
			// schema have to be rebuilt before any document can claim to be up to
			// date. isSchemaPath alone cannot see a schema directory that just
			// appeared, because it asks the registry, which does not know it yet.
			schemaStale = true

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
				w.setParseError(path, err.Error())
				changedDocs[dir] = true
				continue
			}
			w.dropParseError(path)
			// A document's own schema moved the attribute picture the --filter was
			// compiled (and possibly relaxed) against, so the cycle takes the same
			// path as a vendored schema edit: recompile every schema, forget the
			// compiled filter and re-read the tree. Reloading the schema and
			// re-parsing this one document was not enough — a filter that no longer
			// compiles kept its stale compilation and reported a filtered view a
			// cold run rejects.
			schemaStale = true

		case strings.HasSuffix(base, ".md"):
			if entry == nil {
				rescan = true
				continue
			}
			if w.reloadFile(entry, path) {
				w.assemble(entry)
				changedDocs[dir] = true
			}

		case schema.IsSchemaFile(base):
			// A plain schema file that no successful compilation lists as a
			// dependency: it is exactly the file a broken relative $ref names
			// (../base.yaml), which is why editing it has to recompile. Once a
			// schema compiles, isSchemaPath knows the file and answers above.
			if w.schemaBroken() {
				schemaStale = true
			}
		}
	}

	if resultsDirty {
		if err := w.loadResults(); err != nil {
			return Result{Duration: time.Since(start)}, err
		}
	}
	if schemaStale {
		// A rescan re-reads the directory list, which is exactly when a schema
		// directory may have appeared or vanished.
		rescan = true
	}
	if rescan {
		// Rebuild the registry and recompile every schema first: a template may
		// now resolve a ref the old registry could not, and schema.Compile reuses
		// a cached compilation whenever its bytes, its directory, the registry
		// picture and its authored order still agree.
		if err := w.reloadSchemas(); err != nil {
			return Result{Duration: time.Since(start)}, err
		}
		// A rescan means the document directory list moved, and no path in this
		// batch can be trusted to name the file it points at: a renamed
		// document directory keeps its pre-rename paths in the watcher, so the
		// edit that arrived after the rename is spelled with a path that no
		// longer exists. The tree is re-read from disk instead, which is the
		// only answer that cannot disagree with a cold run. It is also the one
		// pass that recompiles the --filter, so a cycle whose filter does not
		// compile against the schemas on disk fails here instead of reporting an
		// unfiltered or stale-filtered tree.
		if err := w.discover(true); err != nil {
			return Result{Duration: time.Since(start)}, err
		}
		// A rebuilt filter is what makes an inherited attribute reachable from
		// --filter without --relaxed-filter in a resident session too.
		w.filterWarnings = w.relaxedWarnings()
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
	res.Results = resultsDirty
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
			w.dropParseError(path)
		default:
			w.removeFile(entry, path)
			w.setParseError(path, parser.FileError(path, "reading", err).Message)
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
		w.setParseError(path, parser.FileError(path, "parsing", err).Message)
		return true
	}
	w.dropParseError(path)
	if _, known := entry.Files[path]; !known {
		entry.Ordered = append(entry.Ordered, path)
		slices.Sort(entry.Ordered)
	}
	entry.Files[path] = fe
	return true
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
// rather than to the spec tree: a results file itself, or any file under a
// results directory. A single results file lives in one of the spec tree's own
// directories, so containment is the only test that can be used here — matching
// the whole parent directory would swallow every edit beside the file.
func (w *Workspace) isResultPath(path string) bool {
	canonical := canonicalPath(path)
	for _, rp := range w.opts.ResultsPaths {
		if withinPath(rp, canonical) {
			return true
		}
	}
	return false
}

// refresh rebuilds the filter set, the graph and the report. It is the only
// place that knows the order of the passes, so `reqmd watch` and `serve` can
// never drift from a cold `check` run.
func (w *Workspace) refresh(start time.Time, cold bool) (Result, error) {
	// --filter scoping: the expression already ran per requirement while its
	// attribute map was alive, so the view is one walk over resident facts. It
	// is the same fold a cold `check` runs, so a resident session can never
	// report a different filtered view than the CLI.
	var view spec.FilterView
	if w.opts.FilterExpr != "" {
		view = spec.ViewFromFacts(w.docFacts())
	}
	w.filterView = view

	g, err := w.buildGraph()
	if err != nil {
		return Result{}, fmt.Errorf("building trace graph: %w", err)
	}
	if view.Graph != nil {
		g.SetFilter(view.Graph)
	}
	checks := g.CheckResults()
	for _, finding := range w.resultWarnings {
		checks = append(checks, finding)
	}
	checks = graph.FilterCodes(checks, w.opts.IgnoreCodes)
	w.graph = g
	w.checks = checks
	w.report = reporter.Build(w.reportFacts(), w.parseErrorList(), w.opts.FilterExpr, w.filterView.Matched, checks, w.opts.Strict)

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
// The resident facts are the input, and Options.KeepTitles/KeepSourceRefs decide
// what those facts carry for the graph to read.
func (w *Workspace) buildGraph() (*graph.Graph, error) {
	facts := w.docFacts()
	if w.resultDoc.Synthetic {
		// Results are synthesized requirement facts, so they join the same
		// build. They carry no disjoint values, exactly as in a cold run.
		facts = append(facts, model.DocFactsFromDocument(w.resultDoc, model.FactOptions{}))
	}
	return graph.NewFromFacts(facts, w.disjoint)
}

// docFacts assembles the resident facts one document at a time. The slices are
// fresh, so a caller may rewrite a file's requirement list without touching the
// resident facts the graph is built from.
func (w *Workspace) docFacts() []model.DocFacts {
	facts := make([]model.DocFacts, 0, len(w.dirs))
	for _, entry := range w.allDocs() {
		files := make([]model.FileFacts, 0, len(entry.Ordered))
		for _, path := range entry.Ordered {
			if fe := entry.Files[path]; fe != nil {
				files = append(files, fe.Facts)
			}
		}
		var itemRefFields []model.ItemRefField
		if entry.Compiled != nil {
			itemRefFields = entry.Compiled.ItemRefFields
		}
		doc := model.DocFacts{
			Path:          entry.Dir,
			XReqmd:        entry.XReqmd,
			SchemaTitle:   entry.Compiled.Title(),
			ItemRefFields: itemRefFields,
			Files:         files,
		}
		if entry.CompileErr != nil {
			doc.SchemaErr = entry.CompileErr.Error()
		}
		facts = append(facts, doc)
	}
	return facts
}

// reportFacts returns the facts the report is built from: the resident facts
// with every declaration the --filter expression excluded dropped. That is the
// view `check` reports from — it prunes the streamed facts the same way — so a
// resident session renders the same rows as a cold run: a requirement row needs
// a matching declaration in that document, not merely a matching ID somewhere.
// The resident facts keep every declaration, because the graph resolves trace
// references against the whole tree and detects duplicate IDs from it, so the
// prune runs on a cloned requirement list and never edits the resident one.
func (w *Workspace) reportFacts() []model.DocFacts {
	facts := w.docFacts()
	if w.filterView.Matched == nil {
		return facts
	}
	for i := range facts {
		for j := range facts[i].Files {
			reqs := facts[i].Files[j].Reqs
			if !slices.ContainsFunc(reqs, func(r model.ReqFact) bool { return !r.FilteredIn }) {
				continue
			}
			facts[i].Files[j].Reqs = slices.DeleteFunc(slices.Clone(reqs), func(r model.ReqFact) bool { return !r.FilteredIn })
		}
	}
	return facts
}

// parseErrorList lists the session's file-level parse errors in path order, so
// the report is identical whatever order the edits arrived in.
func (w *Workspace) parseErrorList() []reporter.ParseError {
	w.parseErrorsMu.Lock()
	defer w.parseErrorsMu.Unlock()
	errs := make([]reporter.ParseError, 0, len(w.parseErrors))
	for _, path := range slices.Sorted(maps.Keys(w.parseErrors)) {
		errs = append(errs, reporter.ParseError{File: path, Message: w.parseErrors[path]})
	}
	return errs
}
