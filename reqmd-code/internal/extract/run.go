// Package extract turns a source tree into a reqmd-import/v1 exchange
// bundle: it walks the tree, parses every file a language plugin claims,
// resolves the symbols' `reqmd:trace` directives, and emits one document per
// package. It never prints or writes anything — the caller reports.
package extract

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/dVoo/reqmd/reqmd-code/internal/lang"
	"github.com/dVoo/reqmd/reqmd-code/internal/model"
	"github.com/dVoo/reqmd/reqmd-code/internal/schema"
	"github.com/dVoo/reqmd/reqmd-import/exchange"
)

// EnvError reports a failure that is not a verdict about the data: the source
// tree could not be read, the invocation named a language that does not exist
// or could not be understood, or the bundle could not be written. main maps it
// to exit code 2, so a caller can tell "your source is unreadable" (2) apart
// from "your trace directives are wrong" (1).
type EnvError struct {
	Err error
}

func (e *EnvError) Error() string { return e.Err.Error() }

func (e *EnvError) Unwrap() error { return e.Err }

func (e *EnvError) ExitCode() int { return 2 }

// Options is one extraction run's configuration. It mirrors the CLI flags.
type Options struct {
	Dir             string
	Lang            string
	IDPrefix        string
	HeuristicTraces bool
	LinkTests       bool
}

// Report summarises a run for the caller's summary line. Run prints nothing,
// so every diagnostic that is not fatal is collected here in emission order.
type Report struct {
	Requirements int
	Packages     int
	// NoPlugin counts files no language plugin claims.
	NoPlugin int
	// FilteredByLang counts files a plugin claims but Options.Lang excluded.
	FilteredByLang int
	ParseFailures  int
	Warnings       []string
}

// Run walks Options.Dir and returns the exchange bundle for its symbols. An
// unresolvable or malformed `reqmd:trace` marker is a hard error: the caller
// must not emit a partial bundle from it.
func Run(opt Options) (*exchange.Bundle, Report, error) {
	var rep Report

	// Validate the source directory up front with a clear message —
	// failing later in the walk with a less obvious error is a worse
	// user experience.
	srcInfo, err := os.Stat(opt.Dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, rep, &EnvError{Err: fmt.Errorf("source directory %q does not exist", opt.Dir)}
		}
		return nil, rep, &EnvError{Err: fmt.Errorf("stat source directory %q: %w", opt.Dir, err)}
	}
	if !srcInfo.IsDir() {
		return nil, rep, &EnvError{Err: fmt.Errorf("source path %q is not a directory", opt.Dir)}
	}

	restrictTo := func(*lang.Spec) bool { return true }
	if opt.Lang != "" {
		plug, ok := lang.Get(opt.Lang)
		if !ok {
			names := make([]string, 0)
			for _, l := range lang.All() {
				names = append(names, l.Name())
			}
			sort.Strings(names)
			return nil, rep, &EnvError{Err: fmt.Errorf("unknown --lang %q (registered: %s)", opt.Lang, strings.Join(names, ", "))}
		}
		want := plug.Extensions()
		restrictTo = func(l *lang.Spec) bool {
			if l.Name() == plug.Name() {
				return true
			}
			// Also allow a different plugin if it shares at least one
			// extension with the requested plugin — this keeps a
			// hypothetical future ".go" support in another language
			// usable. In practice, only the Go plugin claims ".go".
			for _, e := range l.Extensions() {
				if slices.Contains(want, e) {
					return true
				}
			}
			return false
		}
	}

	// Walk the source tree. We collect (file, plugin) pairs first, then
	// parse in a second pass; this decouples filesystem I/O from tree-
	// sitter parsing and keeps the loop body small.
	type job struct {
		plug *lang.Spec
		path string
	}
	var jobs []job
	walkErr := filepath.WalkDir(opt.Dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			// Don't abort the whole walk on a single unreadable entry;
			// surface it and continue. Aborting would leave the user
			// with no partial output, which is usually less useful than
			// "everything I could read is in the bundle".
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("skipping %s: %v", path, walkErr))
			return nil
		}
		if d.IsDir() {
			// Skip common noise directories that are never source. `testdata` is
			// reserved by the Go toolchain: fixtures are parsed directly by the
			// language tests, never as part of a package.
			name := d.Name()
			if path != opt.Dir && (name == ".git" || name == "node_modules" || name == "vendor" || name == ".venv" || name == "testdata") {
				return fs.SkipDir
			}
			return nil
		}
		plug, ok := lang.ForExtension(filepath.Ext(path))
		if !ok {
			rep.NoPlugin++
			return nil
		}
		if !restrictTo(plug) {
			rep.FilteredByLang++
			return nil
		}
		jobs = append(jobs, job{path: path, plug: plug})
		return nil
	})
	if walkErr != nil {
		return nil, rep, &EnvError{Err: fmt.Errorf("walk source directory: %w", walkErr)}
	}

	// Stable order over jobs so the output is byte-deterministic across
	// runs (matters for the writer's idempotent write-if-changed path).
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].path < jobs[j].path })

	// Parse every file in parallel, one result slot per job: no channel to
	// drain and no nil sentinel — a failed job just carries its error. Per-file
	// failures are non-fatal so one bad file doesn't lose the rest of the run.
	//
	// Jobs are pre-sorted by path, and symbols are bucketed by package and
	// re-sorted by (file, line) below, so worker completion order never reaches
	// the output.
	type parseResult struct {
		err     error
		symbols []model.Symbol
	}
	parsed := make([]parseResult, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(min(runtime.NumCPU(), len(jobs)), 1))
	for i, j := range jobs {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			src, err := os.ReadFile(j.path)
			if err != nil {
				parsed[i] = parseResult{err: fmt.Errorf("read %s: %w", j.path, err)}
				return
			}
			syms, err := j.plug.Parse(j.path, src)
			if err != nil {
				parsed[i] = parseResult{err: fmt.Errorf("parse %s: %w", j.path, err)}
				return
			}
			parsed[i] = parseResult{symbols: syms}
		})
	}
	wg.Wait()

	allSymbols := make([]model.Symbol, 0, len(jobs))
	for _, r := range parsed {
		if r.err != nil {
			rep.ParseFailures++
			rep.Warnings = append(rep.Warnings, r.err.Error())
			continue
		}
		allSymbols = append(allSymbols, r.symbols...)
	}

	// Bucket by package, then build per-package exchange documents. We bucket
	// first (not per-file) so a method on a struct in the same package
	// can find its parent type's native ID.
	pkgBuckets := make(map[string][]model.Symbol)
	for _, s := range allSymbols {
		pkgBuckets[s.Package] = append(pkgBuckets[s.Package], s)
	}
	pkgNames := make([]string, 0, len(pkgBuckets))
	for pkgName := range pkgBuckets {
		pkgNames = append(pkgNames, pkgName)
	}
	sort.Strings(pkgNames)

	// The standard document template: schema header, attr properties, level
	// and upstream. Every document in the bundle shares it; only the output
	// location, title and ID prefix differ per package.
	base, err := schema.Document()
	if err != nil {
		return nil, rep, &EnvError{Err: fmt.Errorf("load standard schema: %w", err)}
	}
	base.XReqmd.IDPrefix = opt.IDPrefix

	// First pass: sort and deduplicate each package's symbols, keeping the
	// stable native ID of every survivor. Build-tag alternatives
	// (graph.go / graph_stub.go) declare the same symbol twice; the first in
	// source order wins. Resolution runs over this deduplicated set so a
	// legitimate build-tag duplicate can never look like an ambiguity.
	pkgSymbols := make(map[string][]packagedSymbol, len(pkgBuckets))
	nativeIDs := make(map[string]map[string]string, len(pkgBuckets))
	for _, pkgName := range pkgNames {
		syms := pkgBuckets[pkgName]
		sortSymbols(syms)
		byKey := make(map[string]string, len(syms))
		nativeIDs[pkgName] = byKey
		emitted := make(map[string]struct{}, len(syms))
		kept := make([]packagedSymbol, 0, len(syms))
		for _, s := range syms {
			key, id := nativeID(pkgName, s)
			byKey[key] = id
			if _, dup := emitted[id]; dup {
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("skipping duplicate symbol %s (%s) in package %s", s.Name, s.File, pkgName))
				continue
			}
			emitted[id] = struct{}{}
			kept = append(kept, packagedSymbol{sym: s, nativeID: id})
		}
		pkgSymbols[pkgName] = kept
	}

	var pool map[string][]conventionTarget
	if opt.LinkTests {
		pool = buildConventionPool(pkgSymbols)
	}
	em := newEmitter(opt, base, newSymbolIndex(pkgSymbols), pool)
	docs := em.documents(pkgNames, pkgSymbols, nativeIDs)

	// Explicit symbol references are a hard contract: report every bad one
	// before the caller marshals or writes anything, so stdout stays empty and
	// an `-o` file is never created or truncated on failure.
	if len(em.refErrs) > 0 {
		return nil, rep, formatTraceRefErrors(em.refErrs)
	}
	sort.Strings(em.warns)
	for _, w := range em.warns {
		rep.Warnings = append(rep.Warnings, w)
	}

	rep.Requirements = em.requirements
	rep.Packages = len(pkgNames)
	return &exchange.Bundle{Schema: exchange.SchemaURL, Documents: docs}, rep, nil
}
