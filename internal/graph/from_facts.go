package graph

import (
	"github.com/dVoo/reqmd/internal/model"
)

// NewFromFacts builds the same graph NewWithOptions builds, from streamed
// requirement facts instead of parsed documents. It is what `check` uses: the
// parsed content tree and every attribute map are already released by the time
// the graph is built, so the node set must be projected from facts.
//
// The semantics are NewWithOptions': document/file/requirement order defines
// the node slots, duplicate IDs are dropped with first-definition-wins and
// replayed as edges and findings, trace refs resolve in parallel and the
// reverse adjacency is assembled in document order, so the same findings come
// out. BuildOptions.KeepModel cannot be honoured — facts carry no model — so a
// graph built here never retains documents and refuses Patch. Facts carry no
// prose either, so a node has no body; no check reads one.
func NewFromFacts(docs []model.DocFacts, opts BuildOptions) (*Graph, error) {
	// Size the dense arrays for every declared requirement up front: duplicates
	// are dropped by add, so the final length never exceeds this capacity.
	totalReqs, idBytes := 0, 0
	for i := range docs {
		for j := range docs[i].Files {
			for k := range docs[i].Files[j].Reqs {
				totalReqs++
				idBytes += len(docs[i].Files[j].Reqs[k].ID)
			}
		}
	}

	g := newGraph(opts, totalReqs, idBytes, len(docs))
	b := newBuildState(g, totalReqs)

	// Pass 1: create one node per requirement, in document order, so a node's
	// slot is also its document-order rank.
	for i := range docs {
		doc := &docs[i]
		b.startDoc(model.Document{Path: doc.Path, XReqmd: doc.XReqmd, Synthetic: doc.Synthetic})
		for j := range doc.Files {
			file := &doc.Files[j]
			for k := range file.Reqs {
				b.add(&file.Reqs[k], "")
			}
		}
		b.endDoc()
	}

	return b.finish()
}
