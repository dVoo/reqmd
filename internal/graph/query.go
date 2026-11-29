package graph

// This file is the graph's read-only query surface. Every answer comes from the
// compact storage — the ID arena, the CSR adjacency or a dense per-node state
// array — so an export or a serve page never walks the content tree, an
// attribute map or a Go map, and never pays a tree walk per requirement.
//
// The dense state arrays are filled once per graph revision, on the first query
// (builds that never query, like `check`, pay nothing), and are invalidated by
// every mutation the graph still supports (SetFilter, dropInbound, SetDisjointAttrs).

import (
	"math"
	"strings"
	"sync"

	"github.com/dVoo/reqmd/internal/model"
)

// CoverageState is the dense one-byte form of a requirement's coverage
// conclusion, i.e. the Coverage* string of NodeCoverage.State.
type CoverageState uint8

const (
	CovNotRequired CoverageState = iota
	CovCovered
	CovMissing
	CovUnresolved
)

// String returns the Coverage* spelling the rest of the code speaks.
func (s CoverageState) String() string {
	switch s {
	case CovCovered:
		return CoverageCovered
	case CovMissing:
		return CoverageMissing
	case CovUnresolved:
		return CoverageUnresolved
	}
	return CoverageNotRequired
}

// coverageCode maps a NodeCoverage.State onto its dense form.
func coverageCode(state string) CoverageState {
	switch state {
	case CoverageCovered:
		return CovCovered
	case CoverageMissing:
		return CovMissing
	case CoverageUnresolved:
		return CovUnresolved
	}
	return CovNotRequired
}

// VerificationState is the dense one-byte form of a requirement's rolled-up
// verification outcome. VerdictNone means "no verdict", which is also the
// answer for every node when the graph holds no result nodes.
type VerificationState uint8

const (
	VerdictNone VerificationState = iota
	VerdictPass
	VerdictFail
	VerdictSkipped
	VerdictInconclusive
)

// String returns the outcome spelling the report and the HTML export use ("" for
// no verdict).
func (s VerificationState) String() string {
	switch s {
	case VerdictPass:
		return "pass"
	case VerdictFail:
		return "fail"
	case VerdictSkipped:
		return "skipped"
	case VerdictInconclusive:
		return "inconclusive"
	}
	return ""
}

func verificationCode(outcome string) VerificationState {
	switch outcome {
	case "pass":
		return VerdictPass
	case "fail":
		return VerdictFail
	case "skipped":
		return VerdictSkipped
	case "inconclusive":
		return VerdictInconclusive
	}
	return VerdictNone
}

// DocSummary is one document's graph-side identity and position: what the
// project home and the document pages need without the parsed model.
//
// IgnoreStatus, AdditionalStatusValues, UpstreamSources and SchemaTitle are the
// authored document metadata the HTML export renders. They need the retained
// model (BuildOptions.KeepModel), which the export path always builds; a lean
// `check` build reports the zero value.
type DocSummary struct {
	Dir                    string
	DocumentID             string
	Level                  string
	IDPrefix               string
	Title                  string
	SchemaTitle            string // fallback title when the file has no h1
	Count                  uint32 // requirement nodes owned by the document
	IsRoot                 bool   // V-model top (no upstream sources, or declared external)
	IsLeaf                 bool   // V-model bottom (no document names it as upstream)
	External               bool
	Synthetic              bool
	IgnoreStatus           bool
	AdditionalStatusValues []string // x-reqmd.additional-status-values
	UpstreamSources        []string // raw x-reqmd.upstream.sources entries
}

// CoverageDetail is a requirement's coverage conclusion together with the
// draft-inbound count the HTML shows as an explanation of a shortfall, and the
// unmet expectations behind a missing or unresolved conclusion.
type CoverageDetail struct {
	State  CoverageState
	Drafts int
	Misses []CoverageMiss
}

// VerificationDetail is a requirement's verification state plus the rolled-up
// outcome, its representative source and the evidence items the HTML lists.
type VerificationDetail struct {
	Outcome  string
	Source   string
	State    VerificationState
	Evidence []EvidenceItem
	Eligible bool
}

// EdgeView is one resolved trace link of the CSR adjacency. Ref and the pin
// state are the authored ones, so a caller can show link health without
// re-parsing; Ref is empty unless the graph kept source-form refs.
type EdgeView struct {
	ID     string
	Ref    string
	Node   uint32 // the other end: target for Outbound, source for Inbound
	Pin    int
	Pinned bool
	Parent bool // heading-hierarchy edge, not a declared trace ref
}

// SearchHit is one Search result.
type SearchHit struct {
	ID     string
	Title  string
	DocIdx uint32
}

// QueryGraph is the read-only surface the HTML exporter and serve consume.
// NodeCount is deliberately NodeCount32: the int accessor every existing
// caller uses stays untouched.
type QueryGraph interface {
	NodeCount32() uint32
	DocCount() int
	LookupID(id string) (uint32, bool)
	IDString(idx uint32) string
	Title(idx uint32) string
	DocIndex(idx uint32) uint32
	DocSummary(docIdx uint32) DocSummary
	DocNodeRange(docIdx uint32) (start, count uint32)
	// Synthetic reports whether a node is evidence rather than an authored
	// requirement: a RESULT: pseudo-requirement or a synthesized test case.
	Synthetic(idx uint32) bool
	// Prewarm fills every dense array and memo the queries read, serially and
	// once per graph revision, so concurrent queries afterwards only read.
	Prewarm()
	CoverageState(idx uint32) CoverageState
	CoverageDetail(idx uint32) CoverageDetail
	VerificationState(idx uint32) VerificationState
	VerificationDetail(idx uint32) VerificationDetail
	TraceLinks(idx uint32) []TraceLink
	Outbound(idx uint32) []EdgeView
	Inbound(idx uint32) []EdgeView
	DocUpstream(docIdx uint32) []uint32
	Search(query string, limit int) []SearchHit
	HasResults() bool
	InFilter(idx uint32) bool
}

var _ QueryGraph = (*Graph)(nil)

// queryState is the graph's dense query cache. It hangs off a pointer so a
// rebuilt graph and a plain struct copy stay cheap, and so the lazy
// fill needs no lock field on Graph itself.
type queryState struct {
	once      sync.Once
	docsOnce  sync.Once
	coverage  []uint8  // CoverageState per node
	drafts    []uint16 // draft-inbound count per node (saturated)
	verify    []uint8  // VerificationState per node
	docs      []DocSummary
	upOffsets []uint32 // document-level upstream CSR, len(docs)+1
	upTargets []uint32
}

func newQueryState() *queryState { return &queryState{} }

// resetQuery drops the dense state after a mutation that can change it.
func (g *Graph) resetQuery() { g.query = newQueryState() }

// ensureQuery fills the dense per-node state on first use and returns it.
func (g *Graph) ensureQuery() *queryState {
	q := g.query
	q.once.Do(func() { g.fillQuery(q) })
	return q
}

// ensureDocs fills the per-document summaries on first use. It is separate from
// the node arrays so a project-home query does not pay a node-wide coverage
// pass.
func (g *Graph) ensureDocs() *queryState {
	q := g.query
	q.docsOnce.Do(func() {
		q.docs = g.docSummaries()
		g.buildUpstream(q)
	})
	return q
}

// fillQuery populates the dense arrays from the one implementation of each
// check, so a query and a check can never disagree. It also runs every verdict
// roll-up, because those memoize into the graph's unsynchronized caches: doing
// them inside the once means a later concurrent query only reads.
func (g *Graph) fillQuery(q *queryState) {
	q.coverage = make([]uint8, len(g.nodes))
	q.drafts = make([]uint16, len(g.nodes))
	q.verify = make([]uint8, len(g.nodes))
	hasResults := g.hasResultNodes()
	for slot := range g.nodes {
		s := uint32(slot)
		cov := g.coverageState(s)
		q.coverage[s] = uint8(coverageCode(cov.State))
		q.drafts[s] = uint16(min(cov.Drafts, math.MaxUint16))
		if hasResults {
			q.verify[s] = uint8(g.verificationCode(s))
			if !g.hasFlag(s, flagIsResult) && !g.hasFlag(s, flagSynthetic) {
				g.rollupVerdict(g.ids.str(s)) // fills the evidence/severity memos
			}
		}
	}
}

// Prewarm fills the dense query state (and with it the verdict memos) and the
// document summaries before any concurrent reader starts. The lazy fills are
// internally synchronized; calling this first additionally keeps the fill off
// the critical path and makes the intent explicit at the render worker pool.
func (g *Graph) Prewarm() {
	g.ensureQuery()
	g.ensureDocs()
}

// verificationCode is the dense roll-up state of one node: the outcome
// VerificationStates reports for it, without the map.
func (g *Graph) verificationCode(slot uint32) VerificationState {
	if g.hasFlag(slot, flagIsResult) || g.hasFlag(slot, flagSynthetic) {
		return VerdictNone
	}
	nv, ok := g.rollupVerdict(g.ids.str(slot))
	if !ok {
		return VerdictNone
	}
	return verificationCode(nv.Outcome)
}

// docSummaries projects docMeta plus the shared boundary inference into the
// per-document summary table.
func (g *Graph) docSummaries() []DocSummary {
	g.ensureBoundaries()
	out := make([]DocSummary, len(g.docMeta))
	for i := range g.docMeta {
		m := &g.docMeta[i]
		out[i] = DocSummary{
			Dir:             m.dir,
			DocumentID:      m.documentID,
			Level:           m.level,
			IDPrefix:        m.idPrefix,
			Title:           g.docTitle(i),
			SchemaTitle:     g.docSchemaTitle(i),
			Count:           uint32(m.count),
			IsRoot:          g.cachedRootDirs[m.dir],
			IsLeaf:          g.cachedLeafDirs[m.dir],
			External:        m.external,
			Synthetic:       m.synthetic,
			IgnoreStatus:    m.ignoreStatus,
			UpstreamSources: m.upstream,
			// A synthetic document has no schema, hence no status additions.
			AdditionalStatusValues: g.docStatusAdditions(i),
		}
	}
	return out
}

// docSchemaTitle is a document's schema `title`, the fallback page title when
// the file carries no h1.
func (g *Graph) docSchemaTitle(docIdx int) string {
	if docIdx >= len(g.docs) || g.docs[docIdx].Schema == nil {
		return ""
	}
	m, ok := g.docs[docIdx].Schema.(map[string]any)
	if !ok {
		return ""
	}
	s, _ := m["title"].(string)
	return s
}

// docStatusAdditions is a document's declared extra status values, or nil.
func (g *Graph) docStatusAdditions(docIdx int) []string {
	if docIdx >= len(g.docs) || g.docs[docIdx].XReqmd == nil {
		return nil
	}
	return g.docs[docIdx].XReqmd.AdditionalStatusValues
}

// docTitle returns a document's h1 title. It lives in the retained model, which
// the export path always keeps; a facts build (check) has no title and reports
// none.
func (g *Graph) docTitle(docIdx int) string {
	if docIdx < len(g.docs) {
		return g.docs[docIdx].Title
	}
	return ""
}

// buildUpstream resolves every document's `x-reqmd.upstream.sources` onto
// document indices, once, in declaration order.
func (g *Graph) buildUpstream(q *queryState) {
	docByDir := make(map[string]uint32, len(g.docMeta))
	for i := range g.docMeta {
		docByDir[g.docMeta[i].dir] = uint32(i)
	}
	targets := make([]uint32, 0, len(g.docMeta))
	offsets := make([]uint32, len(g.docMeta)+1)
	for i := range g.docMeta {
		offsets[i] = uint32(len(targets))
		for _, src := range g.docMeta[i].upstream {
			if idx, ok := docByDir[model.ResolveUpstreamSource(g.docMeta[i].dir, src)]; ok {
				targets = append(targets, idx)
			}
		}
	}
	offsets[len(g.docMeta)] = uint32(len(targets))
	q.upTargets = targets
	q.upOffsets = offsets
}

// validNode reports whether idx names a node.
func (g *Graph) validNode(idx uint32) bool { return idx < uint32(len(g.nodes)) }

// NodeCount32 is the dense-space node count (the u32 view of NodeCount).
func (g *Graph) NodeCount32() uint32 { return uint32(len(g.nodes)) }

// DocCount returns the number of discovered documents.
func (g *Graph) DocCount() int { return len(g.docMeta) }

// LookupID resolves a requirement ID to its node index.
func (g *Graph) LookupID(id string) (uint32, bool) { return g.lookup(id) }

// IDString returns a node's requirement ID.
func (g *Graph) IDString(idx uint32) string {
	if !g.validNode(idx) {
		return ""
	}
	return g.ids.str(idx)
}

// Title returns a node's heading title, or "" when the build dropped titles
// (BuildOptions.KeepTitles unset), which is the `check` path.
func (g *Graph) Title(idx uint32) string {
	if !g.keepTitles || !g.validNode(idx) {
		return ""
	}
	return g.titles.str(g.nodes[idx].titleIdx)
}

// DocIndex returns the document a node belongs to.
func (g *Graph) DocIndex(idx uint32) uint32 {
	if !g.validNode(idx) {
		return 0
	}
	return g.nodes[idx].docIdx
}

// DocSummary returns one document's summary.
func (g *Graph) DocSummary(docIdx uint32) DocSummary {
	q := g.ensureDocs()
	if int(docIdx) >= len(q.docs) {
		return DocSummary{}
	}
	return q.docs[docIdx]
}

// DocNodeRange returns the document's node slots: they are contiguous and in
// document order, because the build appends per document.
func (g *Graph) DocNodeRange(docIdx uint32) (start, count uint32) {
	if int(docIdx) >= len(g.docMeta) {
		return 0, 0
	}
	return uint32(g.docMeta[docIdx].start), uint32(g.docMeta[docIdx].count)
}

// CoverageState is one dense array read.
func (g *Graph) CoverageState(idx uint32) CoverageState {
	if !g.validNode(idx) {
		return CovNotRequired
	}
	return CoverageState(g.ensureQuery().coverage[idx])
}

// CoverageDetail adds the draft-inbound count and the unmet expectations to the
// coverage state. Only a missing or unresolved conclusion has misses, so the
// explanation is recomputed for exactly those nodes instead of being held in a
// per-node slice for the whole graph.
func (g *Graph) CoverageDetail(idx uint32) CoverageDetail {
	if !g.validNode(idx) {
		return CoverageDetail{}
	}
	q := g.ensureQuery()
	d := CoverageDetail{State: CoverageState(q.coverage[idx]), Drafts: int(q.drafts[idx])}
	if d.State == CovMissing || d.State == CovUnresolved {
		d.Misses = g.coverageState(idx).Misses
	}
	return d
}

// Synthetic reports whether a node is evidence (a RESULT: pseudo-requirement
// or a synthesized test case) rather than an authored requirement.
func (g *Graph) Synthetic(idx uint32) bool {
	if !g.validNode(idx) {
		return false
	}
	if g.hasFlag(idx, flagIsResult) || g.hasFlag(idx, flagSynthetic) {
		return true
	}
	id := g.ids.str(idx)
	return strings.HasPrefix(id, "RESULT:") || strings.HasPrefix(id, "TC:")
}

// VerificationState is one dense array read; it is VerdictNone unless the graph
// holds result nodes.
func (g *Graph) VerificationState(idx uint32) VerificationState {
	if !g.validNode(idx) {
		return VerdictNone
	}
	return VerificationState(g.ensureQuery().verify[idx])
}

// VerificationDetail adds the rolled-up outcome, its representative source, the
// evidence items and the eligibility gate to the verification state. The
// roll-up is the memoized one the verdict checks use, so repeated calls reuse
// it.
func (g *Graph) VerificationDetail(idx uint32) VerificationDetail {
	if !g.validNode(idx) {
		return VerificationDetail{}
	}
	d := VerificationDetail{State: g.VerificationState(idx)}
	if g.hasFlag(idx, flagIsResult) || g.hasFlag(idx, flagSynthetic) {
		return d
	}
	d.Eligible = g.measureGate(idx)
	if g.hasResultNodes() {
		if nv, ok := g.rollupVerdict(g.ids.str(idx)); ok {
			d.Outcome, d.Source, d.Evidence = nv.Outcome, nv.Source, nv.Evidence
		}
	}
	return d
}

// TraceLinks returns a requirement's declared trace refs in source order, each
// resolved to its target and annotated with the resolved version and the
// authored pin. Ref/Resolved answer link health for refs that do not resolve.
func (g *Graph) TraceLinks(idx uint32) []TraceLink {
	if !g.validNode(idx) {
		return nil
	}
	refs := g.sourceRefs(idx)
	if len(refs) == 0 {
		return nil
	}
	links := make([]TraceLink, 0, len(refs))
	for _, ref := range refs {
		_, pin, pinned := model.StripPin(ref)
		link := TraceLink{Ref: ref, Pin: pin, Pinned: pinned}
		if targetID, ok := g.ResolveTraceRef(ref); ok {
			link.ID = targetID
			link.Resolved = true
			if target, found := g.lookup(targetID); found {
				link.Version = int(g.nodes[target].version)
			}
			if direction, comparable := g.pinStatus(idx, targetID, pin, pinned); comparable {
				link.Direction = direction
			}
		}
		links = append(links, link)
	}
	return links
}

// Outbound returns a node's outbound edges (declared trace refs first, then the
// heading parent edge) in declaration order.
func (g *Graph) Outbound(idx uint32) []EdgeView {
	if !g.validNode(idx) {
		return nil
	}
	targets, meta, refs := g.edges.outEdges(idx)
	if len(targets) == 0 {
		return nil
	}
	views := make([]EdgeView, len(targets))
	for i, dst := range targets {
		views[i] = EdgeView{
			Node:   dst,
			ID:     g.ids.str(dst),
			Pin:    int(meta[i].pin),
			Pinned: meta[i].flags&edgePinned != 0,
			Parent: meta[i].flags&edgeParent != 0,
		}
		if len(refs) > 0 {
			views[i].Ref = refs[i]
		}
	}
	return views
}

// Inbound returns the nodes that trace to this one, in document order. The
// reverse adjacency carries no edge state; the authored pin and ref belong to
// the source's own outbound edge.
func (g *Graph) Inbound(idx uint32) []EdgeView {
	if !g.validNode(idx) {
		return nil
	}
	sources := g.edges.ins(idx)
	if len(sources) == 0 {
		return nil
	}
	views := make([]EdgeView, len(sources))
	for i, src := range sources {
		views[i] = EdgeView{Node: src, ID: g.ids.str(src)}
	}
	return views
}

// DocUpstream returns the document indices this document names as upstream
// sources, resolved and in declaration order. Unresolvable sources are omitted
// (they are already a dangling-upstream finding).
func (g *Graph) DocUpstream(docIdx uint32) []uint32 {
	q := g.ensureDocs()
	if int(docIdx)+1 >= len(q.upOffsets) {
		return nil
	}
	lo, hi := q.upOffsets[docIdx], q.upOffsets[docIdx+1]
	if lo == hi {
		return nil
	}
	return q.upTargets[lo:hi]
}

// InFilter reports whether a node is inside the active --filter view.
func (g *Graph) InFilter(idx uint32) bool {
	if !g.validNode(idx) {
		return false
	}
	return g.inFilter(g.ids.str(idx))
}

// Search scans the compact ID/title arena for a case-insensitive substring of
// the ID or title and returns the hits in document order. limit <= 0 means no
// cap.
func (g *Graph) Search(query string, limit int) []SearchHit {
	if query == "" {
		return nil
	}
	needle := strings.ToLower(query)
	var hits []SearchHit
	for slot := range g.nodes {
		s := uint32(slot)
		id := g.ids.str(s)
		title := g.Title(s)
		if !strings.Contains(strings.ToLower(id), needle) && !strings.Contains(strings.ToLower(title), needle) {
			continue
		}
		hits = append(hits, SearchHit{ID: id, Title: title, DocIdx: g.nodes[s].docIdx})
		if limit > 0 && len(hits) >= limit {
			break
		}
	}
	return hits
}
