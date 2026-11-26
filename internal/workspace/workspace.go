// Package workspace keeps a spec tree resident in memory and re-checks it
// incrementally, so editing one file costs one file's parse and validation
// instead of a full tree walk. It backs both `reqmd check --watch` and
// `reqmd serve`.
//
// The resident model is per file, never per requirement: every document
// directory keeps its parsed files, and a document is the ordered
// concatenation of its files. That keeps a single-file edit cheap (re-parse
// one file, splice it back) while the check pass always sees the complete
// tree, so trace references resolve against every document — incremental
// speed never weakens the checks.
package workspace

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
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

	"github.com/fsnotify/fsnotify"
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
	// KeepBodies retains each node's prose body and rationale. Only `serve`
	// needs them (it renders pages); `check --watch` drops them, which cuts
	// resident memory roughly in half on a large tree.
	KeepBodies bool
}

// FileEntry is one parsed .md file of a document directory.
type FileEntry struct {
	Path string
	// Hash is the SHA-256 of the raw bytes. An editor touch, chmod or a
	// duplicate event that leaves content unchanged costs one read and no
	// parse.
	Hash  [32]byte
	Title string
	Meta  map[string]any
	Nodes []*model.Node
	// ValErrors are the Pass 1 findings for this file, recomputed whenever the
	// file or its document's schema changes.
	ValErrors []reporter.ValidationError
	// ReqIDs are the requirement IDs in this file, in document order.
	ReqIDs []string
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
	filterWarnings []string
	resultWarnings []string
	graph          *graph.Graph
	report         *reporter.Report
	dirs           []string
	checks         []graph.CheckResult
	opts           Options
}

// Open loads the whole tree once and runs a full check. The returned Result
// describes that cold run.
func Open(opts Options) (*Workspace, Result, error) {
	start := time.Now()
	w := &Workspace{opts: opts, docs: make(map[string]*DocEntry)}

	if err := w.discover(); err != nil {
		return nil, Result{}, err
	}
	if err := w.compileFilter(); err != nil {
		return nil, Result{}, err
	}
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
// results document is not included.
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

// Graph returns the graph built by the last check.
func (w *Workspace) Graph() *graph.Graph { return w.graph }

// CheckResults returns the findings of the last check.
func (w *Workspace) CheckResults() []graph.CheckResult { return w.checks }

// discover (re)builds the document directory list and loads the documents that
// are new on disk, dropping the ones that vanished.
func (w *Workspace) discover() error {
	dirs, err := parser.DocDirs(w.opts.Root)
	if err != nil {
		return fmt.Errorf("discovering documents: %w", err)
	}
	seen := make(map[string]bool, len(dirs))
	for _, dir := range dirs {
		dir = filepath.Clean(dir)
		seen[dir] = true
		if _, ok := w.docs[dir]; ok {
			continue
		}
		entry, loadErr := w.loadDoc(dir)
		if loadErr != nil {
			return loadErr
		}
		w.docs[dir] = entry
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
	return nil
}

// loadDoc reads one document directory: its schema, its compiled schema and
// all of its .md files.
func (w *Workspace) loadDoc(dir string) (*DocEntry, error) {
	entry := &DocEntry{Dir: dir, Files: make(map[string]*FileEntry)}
	if err := w.loadSchema(entry); err != nil {
		return nil, err
	}
	files, err := parser.MDFiles(dir)
	if err != nil {
		return nil, fmt.Errorf("loading %s: %w", dir, err)
	}
	for _, path := range files {
		fe, err := w.loadFile(path)
		if err != nil {
			return nil, err
		}
		entry.Files[path] = fe
		entry.Ordered = append(entry.Ordered, path)
	}
	w.validateDoc(entry)
	w.assemble(entry)
	return entry, nil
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

// loadFile parses one .md file.
func (w *Workspace) loadFile(path string) (*FileEntry, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	nodes, title, meta, err := parser.ParseSrc(src, path, parser.ParseOptions{
		AllowChunking: true,
		DropBodies:    !w.opts.KeepBodies,
	})
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	fe := &FileEntry{Path: path, Hash: sha256.Sum256(src), Title: title, Meta: meta, Nodes: nodes}
	for _, n := range model.CollectRequirements(nodes) {
		fe.ReqIDs = append(fe.ReqIDs, n.ID)
	}
	return fe, nil
}

// validateDoc re-runs Pass 1 for every requirement of a document. It is
// invalidated by a schema change (or a new document), never by nothing.
func (w *Workspace) validateDoc(entry *DocEntry) {
	if entry.Compiled == nil {
		return
	}
	for _, path := range entry.Ordered {
		fe := entry.Files[path]
		if fe == nil {
			continue
		}
		fe.ValErrors = fe.ValErrors[:0]
		for _, req := range model.CollectRequirements(fe.Nodes) {
			if err := entry.Compiled.Validate(req.Attrs); err != nil {
				fe.ValErrors = append(fe.ValErrors, reporter.ValidationError{
					File:    req.Source,
					ReqID:   req.ID,
					Message: err.Error(),
				})
			}
		}
	}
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
			title = fe.Title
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

// compileFilter compiles the filter expression against the loaded documents,
// so declared-attribute typos are caught exactly as a cold run would catch
// them.
func (w *Workspace) compileFilter() error {
	if w.opts.FilterExpr == "" {
		return nil
	}
	f, warnings, err := filter.CompileForDocs(w.Documents(), w.opts.FilterExpr, w.opts.RelaxedFilter)
	if err != nil {
		return fmt.Errorf("compiling filter %q: %w", w.opts.FilterExpr, err)
	}
	w.compiledFilter = f
	w.filterWarnings = warnings
	return nil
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
				return Result{Duration: time.Since(start)}, err
			}
			w.validateDoc(entry)
			w.assemble(entry)
			changedDocs[dir] = true

		case strings.HasSuffix(base, ".md"):
			if entry == nil {
				rescan = true
				continue
			}
			fe, err := w.loadFile(path)
			if err != nil {
				if os.IsNotExist(err) {
					w.removeFile(entry, path)
					changedDocs[dir] = true
					w.revalidateFile(entry, nil)
					continue
				}
				return Result{Duration: time.Since(start)}, err
			}
			if old := entry.Files[path]; old != nil && old.Hash == fe.Hash {
				continue
			} else if old == nil {
				entry.Ordered = append(entry.Ordered, path)
				sortStrings(entry.Ordered)
			}
			entry.Files[path] = fe
			changedDocs[dir] = true
			w.revalidateFile(entry, fe)
			w.assemble(entry)
		}
	}

	if resultsDirty {
		if err := w.loadResults(); err != nil {
			return Result{Duration: time.Since(start)}, err
		}
	}
	if rescan {
		if err := w.discover(); err != nil {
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
	sortStrings(changed)
	res, err := w.refresh(start, false)
	res.Docs = changed
	res.Changed = len(changed)
	return res, err
}

// removeFile drops a deleted file from its document.
func (w *Workspace) removeFile(entry *DocEntry, path string) {
	delete(entry.Files, path)
	for i, p := range entry.Ordered {
		if p == path {
			entry.Ordered = append(entry.Ordered[:i], entry.Ordered[i+1:]...)
			break
		}
	}
	w.assemble(entry)
}

// revalidateFile re-runs Pass 1 for one file's requirements.
func (w *Workspace) revalidateFile(entry *DocEntry, fe *FileEntry) {
	if entry.Compiled == nil || fe == nil {
		return
	}
	fe.ValErrors = fe.ValErrors[:0]
	for _, req := range model.CollectRequirements(fe.Nodes) {
		if err := entry.Compiled.Validate(req.Attrs); err != nil {
			fe.ValErrors = append(fe.ValErrors, reporter.ValidationError{
				File:    req.Source,
				ReqID:   req.ID,
				Message: err.Error(),
			})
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

// refresh rebuilds the filter matches, the graph and the report. It is the
// only places that knows the order of the passes, so `check --watch` and
// `serve` can never drift from a cold `check` run.
func (w *Workspace) refresh(start time.Time, cold bool) (Result, error) {
	docs := w.Documents()

	if w.compiledFilter != nil {
		ids, err := w.compiledFilter.MatchingIDs(docs)
		if err != nil {
			return Result{}, fmt.Errorf("collecting matching IDs: %w", err)
		}
		w.filterSet = ids
	}

	graphDocs := docs
	if w.resultDoc.Nodes != nil {
		graphDocs = make([]model.Document, 0, len(docs)+1)
		graphDocs = append(graphDocs, docs...)
		graphDocs = append(graphDocs, w.resultDoc)
	}
	g, err := graph.New(graphDocs)
	if err != nil {
		return Result{}, fmt.Errorf("building trace graph: %w", err)
	}
	if attrs := graph.CollectDisjointAttrs(docs, w.opts.DisjointChecks); len(attrs) > 0 {
		g.SetDisjointAttrs(attrs)
	}
	if w.filterSet != nil {
		g.SetFilter(w.filterSet)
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
	for _, dh := range w.report.DocHeaders {
		res.Reqs += dh.ReqCount
	}
	return res, nil
}

// buildReport assembles the same structure a cold `check` run produces, so
// the report formatter is shared verbatim.
func (w *Workspace) buildReport() *reporter.Report {
	report := &reporter.Report{Strict: w.opts.Strict, GraphChecks: w.checks}
	if w.opts.FilterExpr != "" {
		report.Filter = w.opts.FilterExpr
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
			report.DocHeaders = append(report.DocHeaders, header)
			continue
		}
		for _, path := range entry.Ordered {
			fe := entry.Files[path]
			if fe == nil {
				continue
			}
			for _, id := range fe.ReqIDs {
				if !w.inFilter(id) {
					continue
				}
				header.ReqIDs = append(header.ReqIDs, id)
			}
			for _, ve := range fe.ValErrors {
				if !w.inFilter(ve.ReqID) {
					continue
				}
				report.ValErrors = append(report.ValErrors, ve)
			}
		}
		header.ReqCount = len(header.ReqIDs)
		report.TotalReqs += header.ReqCount
		report.ValidReqs += header.ReqCount - countValErrors(report.ValErrors, header.ReqIDs)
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

// countValErrors counts the entries of errs that belong to one of ids.
func countValErrors(errs []reporter.ValidationError, ids []string) int {
	if len(errs) == 0 {
		return 0
	}
	inDoc := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		inDoc[id] = struct{}{}
	}
	n := 0
	for _, ve := range errs {
		if _, ok := inDoc[ve.ReqID]; ok {
			n++
		}
	}
	return n
}

// sortStrings sorts in place (strings are the only thing this package orders).
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// PollInterval is the fallback scan interval used when the platform watcher is
// unavailable (inotify limits, unsupported filesystems).
const PollInterval = 2 * time.Second

// WatchOptions configures a filesystem watch.
type WatchOptions struct {
	Root         string
	ResultsPaths []string
	// Debounce is how long edits are collected before one batch is delivered.
	Debounce time.Duration
	// Logf receives non-fatal diagnostics (watcher errors, fallback notices).
	Logf func(string, ...any)
}

// errWatcherUnavailable reports that fsnotify could not be used.
var errWatcherUnavailable = errors.New("fsnotify unavailable")

// Watch observes the spec tree and the verification-results directories and
// delivers debounced batches of changed paths until ctx is done. The channel
// is closed on return.
//
// The paths are hints, not facts: the consumer stats and hashes each one, so
// an atomic editor save (write temp, rename over the target), a deletion, a
// duplicate event and a plain touch all resolve to the right minimal work.
func Watch(ctx context.Context, opts WatchOptions) (<-chan ChangeSet, error) {
	logf := opts.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}
	out := make(chan ChangeSet, 1)

	deferred := make(chan error, 1)
	go func() {
		if err := watchFsnotify(ctx, opts, out, logf); err != nil {
			deferred <- err
		}
		close(deferred)
	}()

	// The goroutine exits immediately when fsnotify is unavailable; give it a
	// chance to report that before returning a channel nothing will feed.
	select {
	case err, ok := <-deferred:
		if !ok {
			return out, nil
		}
		if errors.Is(err, errWatcherUnavailable) {
			logf("fsnotify unavailable, falling back to polling (every %v)", PollInterval)
			go watchPolling(ctx, opts, out, logf)
			return out, nil
		}
		return nil, err
	case <-time.After(50 * time.Millisecond):
		return out, nil
	}
}

// watchFsnotify is the event-driven implementation.
func watchFsnotify(ctx context.Context, opts WatchOptions, out chan<- ChangeSet, logf func(string, ...any)) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return errWatcherUnavailable
	}
	defer func() { _ = watcher.Close() }()

	for _, dir := range watchDirs(opts) {
		if addErr := watcher.Add(dir); addErr != nil {
			// A single unwatchable directory (permission, inotify limit) would
			// silently lose edits there, so degrade to polling everywhere.
			return errWatcherUnavailable
		}
	}

	dirty := make(map[string]struct{})
	var rescan bool
	var timer *time.Timer
	var timerC <-chan time.Time

	flush := func() bool {
		if len(dirty) == 0 && !rescan {
			return true
		}
		paths := make([]string, 0, len(dirty))
		for p := range dirty {
			paths = append(paths, p)
		}
		cs := ChangeSet{Paths: paths, FullRescan: rescan}
		select {
		case out <- cs:
			dirty = make(map[string]struct{})
			rescan = false
			return true
		case <-ctx.Done():
			return false
		}
	}

	for {
		select {
		case <-ctx.Done():
			return nil

		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if event.Op&fsnotify.Chmod == event.Op && event.Op&^fsnotify.Chmod == 0 {
				continue // metadata-only event
			}
			if event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename) == 0 {
				continue
			}
			name := event.Name
			if isIgnoredName(filepath.Base(name)) {
				continue
			}
			if event.Op&fsnotify.Create != 0 {
				if fi, statErr := os.Stat(name); statErr == nil && fi.IsDir() {
					// A new directory: watch it when it is a document, and force a
					// rescans either way so a directory that just gained a
					// schema.yaml is picked up.
					watchNewDir(watcher, name)
					rescan = true
				} else if filepath.Base(name) == "schema.yaml" {
					_ = watcher.Add(filepath.Dir(name))
					rescan = true
				}
			}
			if !isWatchedExtension(name) {
				continue
			}
			dirty[name] = struct{}{}
			if timer == nil {
				timer = time.NewTimer(opts.Debounce)
			} else {
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(opts.Debounce)
			}
			timerC = timer.C

		case <-timerC:
			timerC = nil
			if !flush() {
				return nil
			}

		case err, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			if errors.Is(err, fsnotify.ErrEventOverflow) {
				// Events were dropped: no edit may be missed, so re-read
				// everything rather than guess which paths changed.
				rescan = true
				dirty[opts.Root] = struct{}{}
				continue
			}
			logf("watcher error: %v", err)
		}
	}
}

// watchNewDir adds a newly created directory tree to the watcher.
func watchNewDir(watcher *fsnotify.Watcher, dir string) {
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fs.SkipDir
		}
		if !d.IsDir() {
			return nil
		}
		_ = watcher.Add(path)
		return nil
	})
}

// watchDirs returns every directory that must be watched: the tree root, every
// document directory, and the results directories (including their manual
// result document dirs).
func watchDirs(opts WatchOptions) []string {
	dirs := []string{opts.Root}
	if docDirs, err := parser.DocDirs(opts.Root); err == nil {
		dirs = append(dirs, docDirs...)
	}
	for _, rp := range opts.ResultsPaths {
		info, err := os.Stat(rp)
		switch {
		case err != nil:
			dirs = append(dirs, filepath.Dir(rp))
		case info.IsDir():
			dirs = append(dirs, rp)
			if sub, err := parser.DocDirs(rp); err == nil {
				dirs = append(dirs, sub...)
			}
		default:
			dirs = append(dirs, filepath.Dir(rp))
		}
	}

	seen := make(map[string]bool, len(dirs))
	out := dirs[:0]
	for _, dir := range dirs {
		if dir == "" || seen[dir] {
			continue
		}
		seen[dir] = true
		out = append(out, dir)
	}
	return out
}

// watchPolling is the fallback implementation: it compares modification times
// and reports the exact paths that changed instead of forcing a full rebuild.
func watchPolling(ctx context.Context, opts WatchOptions, out chan<- ChangeSet, logf func(string, ...any)) {
	state := snapshotMtimes(opts)
	ticker := time.NewTicker(PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			next := snapshotMtimes(opts)
			var changed []string
			gone := false
			for path, mtime := range next {
				if prev, ok := state[path]; !ok || !mtime.Equal(prev) {
					changed = append(changed, path)
				}
			}
			for path := range state {
				if _, ok := next[path]; !ok {
					changed = append(changed, path)
					gone = true
				}
			}
			state = next
			if len(changed) == 0 {
				continue
			}
			cs := ChangeSet{Paths: changed, FullRescan: gone}
			select {
			case out <- cs:
			case <-ctx.Done():
				return
			}
			logf("polling: %d path(s) changed", len(changed))
		}
	}
}

// snapshotMtimes records the modification time of every watched file.
func snapshotMtimes(opts WatchOptions) map[string]time.Time {
	out := make(map[string]time.Time)
	for _, dir := range watchDirs(opts) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !isWatchedExtension(e.Name()) {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			out[filepath.Join(dir, e.Name())] = info.ModTime()
		}
	}
	return out
}

// isWatchedExtension reports whether a file name can affect a check: Markdown
// and schema files in the spec tree, JSON/Markdown in a results tree (CTRF
// reports and manual result documents).
func isWatchedExtension(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".yaml", ".yml", ".json":
		return true
	}
	return false
}

// isIgnoredName reports editor scratch and backup files that must never
// trigger a re-check: atomic saves write a temp file and rename it over the
// target, so the temp name appears in the same event batch as the real file.
func isIgnoredName(name string) bool {
	switch {
	case strings.HasPrefix(name, "."): // .#file.md (emacs lock), .file.md.swp
		return true
	case strings.HasSuffix(name, "~"): // backup
		return true
	case strings.HasSuffix(name, ".swp"), strings.HasSuffix(name, ".swo"):
		return true
	case strings.HasSuffix(name, ".tmp"), strings.HasSuffix(name, ".temp"):
		return true
	case strings.HasSuffix(name, ".goutputstream"): // gio/GNOME atomic save
		return true
	case name == "4913": // vim's write-probe file
		return true
	}
	return false
}
