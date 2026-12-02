// Package spec loads a requirement tree the way every command needs it: parse
// the documents, apply --filter, load ephemeral verification results, and build
// the trace graph. Every CLI command that reads a tree goes through Load so the
// sequence and its error wording live in one place.
package spec

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/schema"
	"github.com/dVoo/reqmd/internal/verify"
)

// Options are the knobs a command passes to Load.
type Options struct {
	// Registry resolves a schema $id to a vendored file, and its directories are
	// excluded from document discovery. One registry per invocation.
	Registry *schema.SchemaRegistry
	// Parse selects the parse behaviour (bodies, headingless roots).
	Parse parser.ParseOptions
	// Filter is the --filter expression; empty means no filtering.
	Filter string
	// RelaxedFilter allows the filter to name attributes no schema declares.
	RelaxedFilter bool
	// ResultsPaths are --results inputs, loaded and synthesized into the graph.
	ResultsPaths []string
}

// Result is the loaded tree plus everything derived from it.
type Result struct {
	// Docs is the full, unfiltered tree. The graph is built from it, so trace
	// links and verdict roll-ups see the whole tree even under --filter.
	Docs []model.Document
	// ExportDocs is the tree pruned to the filter matches; Docs when unfiltered.
	ExportDocs []model.Document
	// View is what the filter put in view; zero when no filter ran. It scopes
	// graph queries the way the pruned tree scopes output.
	View FilterView
	// Graph is the trace graph over Docs plus any synthesized result document.
	Graph *graph.Graph
	// HasResults reports whether any --results input was loaded.
	HasResults bool
	// FilterWarnings are the compile-time warnings to show the user.
	FilterWarnings []string
	// ParseErrors are the tree's file-level read and parse failures. They are a
	// report row and an exit code 2, never an aborted load: Docs holds every file
	// that did parse, so a caller prints what it can and then fails the run.
	ParseErrors parser.ParseErrors
}

// FilterView is what a --filter expression puts in view, in the two forms every
// command reports from: one requirement row per (document, ID), and the ID set
// the graph may analyse.
type FilterView struct {
	// Matched holds every requirement ID with at least one matching
	// declaration: the view's rows.
	Matched map[string]struct{}
	// Graph holds the IDs whose surviving declaration matched. The graph keeps
	// only the first declaration of a duplicated ID and analyses a whole ID, so
	// an ID whose only match is a dropped declaration must leave the graph's
	// view: analysing the surviving declaration would report findings the
	// filter excluded. nil means no filter ran; an empty non-nil set means the
	// filter matched nothing.
	Graph map[string]struct{}
}

// viewFold derives a FilterView from per-declaration filter decisions taken in
// document order. It is the single implementation of the rule, so the stream
// path (check, watch, serve — the decision is recorded per requirement while
// its attribute map is alive) and the content-tree path (ls, stats, export —
// the decision comes from evaluating the same Filter) cannot disagree about
// the filtered view.
type viewFold struct {
	seen map[string]struct{}
	FilterView
}

func newViewFold() *viewFold {
	return &viewFold{
		seen: make(map[string]struct{}),
		FilterView: FilterView{
			Matched: make(map[string]struct{}),
			Graph:   make(map[string]struct{}),
		},
	}
}

// add records one declaration in document order. The first declaration of an ID
// decides its graph membership, because that is the one the graph keeps.
func (v *viewFold) add(id string, matched bool) {
	_, seen := v.seen[id]
	v.seen[id] = struct{}{}
	if !matched {
		return
	}
	v.Matched[id] = struct{}{}
	if !seen {
		v.Graph[id] = struct{}{}
	}
}

// ViewFromFacts derives the view from a stream's facts, whose declarations
// carry their own filter decision. Call it only when a filter is active: with no
// filter no requirement is marked FilteredIn.
func ViewFromFacts(docs []model.DocFacts) FilterView {
	v := newViewFold()
	for i := range docs {
		doc := &docs[i]
		if doc.Synthetic {
			continue
		}
		for j := range doc.Files {
			for k := range doc.Files[j].Reqs {
				req := &doc.Files[j].Reqs[k]
				v.add(req.ID, req.FilteredIn)
			}
		}
	}
	return v.FilterView
}

// ViewFromDocs derives the same view from the content tree by evaluating f
// once per declaration, in document order. The exports also prune that same
// tree, so a filtered tree is walked twice; the graph set cannot be had from
// the pruned tree alone, and re-deriving it per command was how ls, stats,
// export and the resident workspace came to disagree with check.
func ViewFromDocs(docs []model.Document, f *filter.Filter) (FilterView, error) {
	v := newViewFold()
	for i := range docs {
		for _, req := range docs[i].Requirements() {
			matched, err := f.Match(req)
			if err != nil {
				return FilterView{}, err
			}
			v.add(req.ID, matched)
		}
	}
	return v.FilterView, nil
}

// schemaFailed reports whether a schema that did not compile left the tree's
// property projection unknowable.
func schemaFailed(errs parser.ParseErrors) bool {
	return slices.ContainsFunc(errs, func(pe parser.ParseError) bool {
		return filepath.Base(pe.File) == "schema.yaml"
	})
}

// Load parses root and returns the tree, the filtered view, and the graph.
//
// A file that cannot be read or parsed is collected into Result.ParseErrors
// instead of failing the load, so every tree-reading command reports the same
// failures and exits 2. Only an unreadable root, an invalid --filter expression,
// unreadable --results input, or a graph that cannot be built is an error here.
func Load(root string, opts Options) (*Result, error) {
	opts.Parse.Registry = opts.Registry
	docs, err := parser.Discover(root, opts.Parse)
	var parseErrors parser.ParseErrors
	if err != nil && !errors.As(err, &parseErrors) {
		return nil, fmt.Errorf("discovering documents: %w", err)
	}

	res := &Result{Docs: docs, ExportDocs: docs, ParseErrors: parseErrors}
	if opts.Filter != "" {
		// filter.CompileTree is the one --filter rule: a schema that did not
		// compile leaves the declared set incomplete, so the expression compiles
		// permissively (the schema error already sets exit 2) and warnings are
		// rendered only for an explicit --relaxed-filter.
		declared := filter.BuildValidAttrs(docs)
		tf, ferr := filter.CompileTree(opts.Filter, declared, opts.RelaxedFilter, schemaFailed(parseErrors))
		if ferr != nil {
			return nil, fmt.Errorf("compiling filter %q: %w", opts.Filter, ferr)
		}
		f := tf.Filter
		res.FilterWarnings = tf.Warnings(declared, filter.BuildFoundAttrs(docs))
		res.ExportDocs, _, err = f.FilterDocsAndIDs(docs)
		if err != nil {
			return nil, fmt.Errorf("applying filter %q: %w", opts.Filter, err)
		}
		res.View, err = ViewFromDocs(docs, f)
		if err != nil {
			return nil, fmt.Errorf("applying filter %q: %w", opts.Filter, err)
		}
	}

	// Ephemeral results join the graph as a synthetic document. It is not an
	// exported document: it carries no schema and no authored prose. Copy the
	// slice so the append never writes past Docs.
	graphDocs := docs
	if len(opts.ResultsPaths) > 0 {
		merged, _, lerr := verify.LoadMerged(opts.ResultsPaths, opts.Registry)
		if lerr != nil {
			return nil, fmt.Errorf("loading verification results: %w", lerr)
		}
		graphDocs = append(append(make([]model.Document, 0, len(docs)+1), docs...), verify.Synthesize(merged))
		res.HasResults = true
	}

	// Disjoint attributes come from the schemas (x-reqmd.disjoint-check) alone:
	// the commands that load a tree expose no attribute list of their own.
	g, err := graph.New(graphDocs, model.CollectDisjointAttrs(docs, nil))
	if err != nil {
		return nil, fmt.Errorf("building trace graph: %w", err)
	}
	if res.View.Graph != nil {
		g.SetFilter(res.View.Graph)
	}
	res.Graph = g
	return res, nil
}
