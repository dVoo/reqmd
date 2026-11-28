package graph

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/dVoo/reqmd/internal/model"
)

// factAlias is a declared requirement whose ID was already claimed by an
// earlier one, in fact form: the winner keeps every lookup, but the duplicate
// re-declares its edges and findings once more (see dupAlias).
type factAlias struct {
	fact *model.ReqFact
	slot uint32
}

// NewFromFacts builds the same graph NewWithOptions builds, from streamed
// requirement facts instead of parsed documents. It is what `check` uses: the
// parsed content tree and every attribute map are already released by the time
// the graph is built, so the node set must be projected from facts.
//
// The semantics are NewWithOptions': document/file/requirement order defines
// the node slots, duplicate IDs are dropped with first-definition-wins and
// replayed as edges and findings, trace refs resolve in parallel with the
// reverse adjacency rebuilt in document order, and the same findings are
// produced. BuildOptions.KeepModel cannot be honoured — facts carry no model —
// so a graph built here never retains documents and refuses Patch. Facts carry
// no prose either, so CachedNode.Body stays empty; no check reads it.
func NewFromFacts(docs []model.DocFacts, opts BuildOptions) (*Graph, error) {
	// Size the node slice for every declared requirement up front: duplicates
	// are dropped by addNode, so the final length never exceeds this capacity
	// and &g.nodes[i] stays valid for the graph's lifetime.
	totalReqs := 0
	for i := range docs {
		for j := range docs[i].Files {
			totalReqs += len(docs[i].Files[j].Reqs)
		}
	}

	g := &Graph{
		keepSourceRefs:   opts.KeepSourceRefs,
		disjointAttrs:    opts.DisjointAttrs,
		nodes:            make([]CachedNode, 0, totalReqs),
		idToIdx:          make(map[string]uint32, totalReqs),
		docMeta:          make([]docMeta, 0, len(docs)),
		ignoreStatusDirs: make(map[string]bool, len(docs)),
	}
	// Wiring needs every fact pointer, aligned with the node slots. A dropped
	// duplicate leaves a hole the alias list fills, exactly as reqsFlat does
	// for a model build.
	flat := make([]*model.ReqFact, 0, totalReqs)
	var aliases []factAlias

	// Pass 1: create one node per requirement, in document order, so a node's
	// slot is also its document-order rank.
	for i := range docs {
		doc := &docs[i]
		meta := newDocMeta(model.Document{Path: doc.Path, XReqmd: doc.XReqmd, Synthetic: doc.Synthetic})
		meta.start = len(g.nodes)
		for j := range doc.Files {
			for k := range doc.Files[j].Reqs {
				fact := &doc.Files[j].Reqs[k]
				node := newCachedNodeFromFact(fact, doc.XReqmd, doc.Synthetic)
				node.docIdx = uint32(len(g.docMeta))
				if dup, created := g.addNode(node); !created {
					// Duplicate ID across documents — a data integrity error.
					// First definition wins; two requirements claiming one ID
					// makes every reference to it undefined.
					g.duplicateIDs = append(g.duplicateIDs, dup)
					aliases = append(aliases, factAlias{fact: fact, slot: g.idToIdx[fact.ID]})
					continue
				}
				flat = append(flat, fact)
			}
		}
		meta.count = len(g.nodes) - meta.start
		g.docMeta = append(g.docMeta, meta)
	}

	// Document indexes come before wiring: a qualified `doc-id/ID` reference
	// resolves through them.
	g.indexDocuments()

	// Pass 2: resolve trace refs and parent edges in parallel over disjoint
	// slot ranges.
	g.wireFacts(flat, 0, len(flat))
	// A dropped duplicate re-declares its winner's edges, in declaration order
	// and after the winner's own wiring, so its edges land on the winner's node
	// and the reverse direction replays them at the winner's position.
	for _, alias := range aliases {
		g.dangling = append(g.dangling, g.wireFact(int(alias.slot), alias.fact)...)
	}

	// Pass 3: the reverse direction, appended in document order.
	g.rebuildInbound()
	return g, nil
}

// newCachedNodeFromFact builds the typed cache entry for one requirement fact.
// The document's x-reqmd block supplies the declarations that are not per
// requirement (ID prefix); the rest is projected in the facts.
func newCachedNodeFromFact(f *model.ReqFact, xr *model.XReqmd, synthetic bool) CachedNode {
	// Effective coverage expectation: the requirement's own
	// `requires-trace-from` when declared (an empty list is the explicit
	// opt-out), otherwise the document's default when set. nil means neither
	// declared anything, so the boundary fallback still applies.
	rtf := f.RequiresTraceFrom
	if !f.HasRequiresTraceFrom && xr != nil {
		rtf = xr.RequiresTraceFrom
	}
	node := CachedNode{
		ReqID:                f.ID,
		File:                 f.File,
		Dir:                  filepath.Dir(f.File),
		IsChild:              f.IsChild,
		Disposition:          f.Disposition,
		DispositionReason:    f.DispositionReason,
		Version:              f.Version,
		RequiresTraceFrom:    rtf,
		Suppressions:         f.Suppressions,
		Status:               f.Status,
		Outcome:              f.Outcome,
		Verify:               f.Verify,
		disjoint:             f.Disjoint,
		IsResult:             f.IsResult,
		Synthetic:            synthetic,
		External:             f.External,
		MandatoryDisposition: f.MandatoryDisposition,
	}
	if xr != nil {
		node.IDPrefix = xr.IDPrefix
	}
	return node
}

// wireFacts resolves and wires the fact slots in [start, end), in parallel.
// Each worker owns a disjoint slot range and writes only that range's nodes;
// the ID index is read-only here. Findings are merged in slot order.
func (g *Graph) wireFacts(flat []*model.ReqFact, start, end int) {
	workers := min(runtime.NumCPU(), end-start)
	if workers < 1 {
		return
	}
	chunk := (end - start + workers - 1) / workers
	findings := make([][]CheckResult, workers)
	var wg sync.WaitGroup
	for w := range workers {
		lo := start + w*chunk
		hi := min(lo+chunk, end)
		wg.Go(func() {
			var out []CheckResult
			for i := lo; i < hi; i++ {
				out = append(out, g.wireFact(i, flat[i])...)
			}
			findings[w] = out
		})
	}
	wg.Wait()
	for _, slot := range findings {
		g.dangling = append(g.dangling, slot...)
	}
}

// wireFact resolves one requirement fact's `trace` refs and parent reference
// into Outbound edges, returning the findings the wiring produced. It is the
// fact form of wireNode and must produce exactly the same edges, findings and
// messages.
func (g *Graph) wireFact(slot int, f *model.ReqFact) []CheckResult {
	var findings []CheckResult
	node := &g.nodes[slot]

	if n := len(f.TraceRefs); n > 0 {
		// A duplicate declaration replays its edges onto the winner, so only a
		// nil list is allocated — never one an earlier declaration grew.
		if node.Outbound == nil {
			node.Outbound = make([]string, 0, n)
		}
		if node.edges == nil {
			node.edges = make([]outEdge, 0, n)
		}
		if g.keepSourceRefs && node.Refs == nil {
			node.Refs = make([]string, 0, n)
		}
	}
	for i := range f.TraceRefs {
		ref := &f.TraceRefs[i]
		if g.keepSourceRefs {
			node.Refs = append(node.Refs, ref.SourceRef)
		}

		var targetID string
		if strings.Contains(ref.Ref, "/") {
			// Qualified reference: "<prefix>/<ID>". The prefix is resolved as a
			// document-id first, falling back to a directory path lookup.
			prefix, idPart, _ := strings.Cut(ref.Ref, "/")
			var target *CachedNode
			if dir, ok := g.docByID[prefix]; ok {
				target = g.nodeInDir(idPart, g.docMeta[dir].dir)
			}
			if target == nil {
				target = g.nodeInDir(idPart, prefix)
			}
			if target == nil {
				findings = append(findings, CheckResult{
					Level:   LevelWarning,
					Code:    CodeBrokenRef,
					ReqID:   f.ID,
					File:    f.File,
					Message: fmt.Sprintf("broken reference: target %q not found in %q", idPart, prefix),
				})
				continue
			}
			targetID = idPart
		} else {
			// Unqualified reference: "ID".
			if g.lookupNode(ref.Ref) == nil {
				findings = append(findings, CheckResult{
					Level:   LevelWarning,
					Code:    CodeBrokenRef,
					ReqID:   f.ID,
					File:    f.File,
					Message: fmt.Sprintf("broken reference: target %q not found", ref.Ref),
				})
				continue
			}
			// Ambiguous references cannot arise while duplicate IDs are
			// dropped at build (first definition wins); the branch is kept in
			// step with wireNode so the message stays identical if that
			// policy ever changes.
			if dirs := g.ambiguousIDs[ref.Ref]; len(dirs) > 1 {
				findings = append(findings, CheckResult{
					Level:   LevelError,
					Code:    CodeAmbiguousRef,
					ReqID:   f.ID,
					File:    f.File,
					Message: fmt.Sprintf("ambiguous reference: %q exists in %d documents; use the qualified form %q/%s", ref.Ref, len(dirs), g.firstDocID(dirs), ref.Ref),
				})
				continue
			}
			targetID = ref.Ref
		}
		ref.Target = targetID
		node.Outbound = append(node.Outbound, targetID)
		edge := outEdge{Pin: ref.Pin, Pinned: ref.Pinned}
		if g.keepSourceRefs {
			edge.Ref = ref.SourceRef
		}
		node.edges = append(node.edges, edge)
	}

	// Parent-child edge from the heading hierarchy.
	if f.ParentID != "" {
		if g.lookupNode(f.ParentID) != nil {
			node.Outbound = append(node.Outbound, f.ParentID)
		} else {
			findings = append(findings, CheckResult{
				Level:   LevelError,
				Code:    CodeMissingParent,
				ReqID:   f.ID,
				File:    f.File,
				Message: fmt.Sprintf("parent requirement %q not found", f.ParentID),
			})
		}
	}
	return findings
}
