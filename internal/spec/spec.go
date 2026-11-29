// Package spec loads a requirement tree the way every command needs it: parse
// the documents, apply --filter, load ephemeral verification results, and build
// the trace graph. Every CLI command that reads a tree goes through Load so the
// sequence and its error wording live in one place.
package spec

import (
	"errors"
	"fmt"

	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/verify"
)

// Options are the knobs a command passes to Load.
type Options struct {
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
	// MatchedIDs is the set of requirement IDs the filter matched; nil when no
	// filter ran. It scopes graph queries the way the pruned tree scopes output.
	MatchedIDs map[string]struct{}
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

// Load parses root and returns the tree, the filtered view, and the graph.
//
// A file that cannot be read or parsed is collected into Result.ParseErrors
// instead of failing the load, so every tree-reading command reports the same
// failures and exits 2. Only an unreadable root, an invalid --filter expression,
// unreadable --results input, or a graph that cannot be built is an error here.
func Load(root string, opts Options) (*Result, error) {
	docs, err := parser.Discover(root, opts.Parse)
	var parseErrors parser.ParseErrors
	if err != nil && !errors.As(err, &parseErrors) {
		return nil, fmt.Errorf("discovering documents: %w", err)
	}

	res := &Result{Docs: docs, ExportDocs: docs, ParseErrors: parseErrors}
	if opts.Filter != "" {
		f, warnings, ferr := filter.CompileForDocs(docs, opts.Filter, opts.RelaxedFilter)
		if ferr != nil {
			return nil, fmt.Errorf("compiling filter %q: %w", opts.Filter, ferr)
		}
		res.FilterWarnings = warnings
		res.ExportDocs, res.MatchedIDs, err = f.FilterDocsAndIDs(docs)
		if err != nil {
			return nil, fmt.Errorf("applying filter %q: %w", opts.Filter, err)
		}
	}

	// Ephemeral results join the graph as a synthetic document. It is not an
	// exported document: it carries no schema and no authored prose. Copy the
	// slice so the append never writes past Docs.
	graphDocs := docs
	if len(opts.ResultsPaths) > 0 {
		merged, _, lerr := verify.LoadMerged(opts.ResultsPaths)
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
	if res.MatchedIDs != nil {
		g.SetFilter(res.MatchedIDs)
	}
	res.Graph = g
	return res, nil
}
