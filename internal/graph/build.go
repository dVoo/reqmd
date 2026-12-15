// Package graph builds a pure Go in-memory adjacency graph from parsed
// requirement documents and runs Pass 2 trace validation checks: broken
// references, circular dependencies, requires-trace-from coverage,
// disposition, ID prefix, version-pin staleness, and outcome-gated
// checks (missing-verdict, failing-verdict) per the reqmd validation
// pipeline.
//
// The graph lives only for the duration of a single CLI invocation — no
// persistent database or temp files are used.
//
// Trace references resolve by document-id (preferred) or by bare
// requirement ID (when globally unique). Path-qualified references
// (e.g. "03-software/SW-001") are no longer supported — use document-id
// prefixed references (e.g. "software/SW-001") instead.
package graph

import (
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/dVoo/reqmd/internal/model"
)

// reqmd:trace SW-GRA-001
// New builds a pure Go in-memory adjacency graph from all parsed documents.
// It creates one compact node per requirement and fills the CSR adjacency from
// the trace attributes plus the heading parent edges. Broken trace references
// (target ID not found in any document) are collected as WARNING results.
//
// It retains the parsed model, which is also where a node's title and prose
// come from, and every trace ref's authored text, which repin rewrites in
// place: the export, repin and resident-workspace paths need all of it. The
// check path streams facts instead (NewFromFacts).
//
// Trace reference resolution:
//   - "doc-id/ID" — the prefix is a document-id; nothing else qualifies a ref.
//   - "ID" — resolved against the global ID map, which holds the surviving
//     declaration of a duplicated ID.
func New(docs []model.Document, disjointAttrs []string) (*Graph, error) {
	// Size every dense array up front. Duplicate IDs are dropped, so the final
	// length never exceeds this capacity and a slot stays stable for the
	// lifetime of the graph.
	totalReqs, idBytes := 0, 0
	for i := range docs {
		for _, req := range docs[i].Requirements() {
			totalReqs++
			idBytes += len(req.ID)
		}
	}

	g := newGraph(totalReqs, idBytes, len(docs))
	g.docs, g.disjointAttrs, g.withRefs = docs, disjointAttrs, true
	b := newBuildState(g, totalReqs)

	// Every requirement is projected onto its fact form first, so the build
	// (node interning, wiring, adjacency) is one code path for parsed
	// documents and for streamed facts. Titles stay out of the projection: the
	// model keeps them.
	factOpts := model.FactOptions{DisjointAttrs: disjointAttrs, KeepSourceRefs: true}

	// Pass 1: create one node per requirement, in document order, so a node's
	// slot is also its document-order rank (checks that need a deterministic
	// start point rely on that).
	for i := range docs {
		doc := &docs[i]
		b.startDoc(model.Document{Path: doc.Path, XReqmd: doc.XReqmd, Synthetic: doc.Synthetic})
		docOpts := factOpts
		docOpts.ItemRefFields = doc.ItemRefFields
		for _, req := range doc.Requirements() {
			fact := model.FactFromNode(req, doc.XReqmd, docOpts)
			if !b.add(&fact) {
				continue
			}
			g.reqsFlat = append(g.reqsFlat, req)
		}
		b.endDoc()
	}

	return b.finish()
}

// NewFromFacts builds the same graph New builds, from streamed requirement facts
// instead of parsed documents. It is what `check` uses: the parsed content tree
// and every attribute map are already released by the time the graph is built.
//
// The facts carry what the checks read and nothing else — no prose, and a title
// or a source-form trace ref only when the caller projected one
// (model.FactOptions). A graph built here therefore has no Documents() and
// refuses SetDisjointAttrs; its caller must pass the disjoint attribute set
// instead.
func NewFromFacts(facts []model.DocFacts, disjointAttrs []string) (*Graph, error) {
	// Size the dense arrays for every declared requirement up front: duplicates
	// are dropped by add, so the final length never exceeds this capacity.
	totalReqs, idBytes := 0, 0
	for i := range facts {
		for j := range facts[i].Files {
			for k := range facts[i].Files[j].Reqs {
				totalReqs++
				idBytes += len(facts[i].Files[j].Reqs[k].ID)
			}
		}
	}

	g := newGraph(totalReqs, idBytes, len(facts))
	g.disjointAttrs, g.withRefs = disjointAttrs, factsCarrySourceRefs(facts)
	b := newBuildState(g, totalReqs)

	// Pass 1: create one node per requirement, in document order, so a node's
	// slot is also its document-order rank.
	for i := range facts {
		doc := &facts[i]
		b.startDoc(model.Document{Path: doc.Path, XReqmd: doc.XReqmd, Synthetic: doc.Synthetic})
		for j := range doc.Files {
			file := &doc.Files[j]
			for k := range file.Reqs {
				b.add(&file.Reqs[k])
			}
		}
		b.endDoc()
	}

	return b.finish()
}

// factsCarrySourceRefs reports whether the caller projected trace refs'
// authored text onto the facts (model.FactOptions.KeepSourceRefs). It is one
// projection-wide decision, so the first authored ref answers for the build.
func factsCarrySourceRefs(facts []model.DocFacts) bool {
	for i := range facts {
		for j := range facts[i].Files {
			for k := range facts[i].Files[j].Reqs {
				req := &facts[i].Files[j].Reqs[k]
				for _, ref := range req.TraceRefs {
					if ref.SourceRef != "" {
						return true
					}
				}
				for _, ref := range req.ItemRefs {
					if ref.SourceRef != "" {
						return true
					}
				}
			}
		}
	}
	return false
}

// newGraph allocates the dense storage a build fills in. Nothing appends to an
// array after the build, so &g.nodes[i] is stable.
func newGraph(totalReqs, idBytes, totalDocs int) *Graph {
	g := &Graph{
		nodes:            make([]CachedNode, 0, totalReqs),
		docMeta:          make([]docMeta, 0, totalDocs),
		ignoreStatusDirs: make(map[string]bool, totalDocs),
		strs:             newInterner[uint16](),
		titles:           newInterner[uint32](),
		query:            newQueryState(),
		rtfLists:         [][]string{nil, {}},
		suppressions:     [][]string{nil},
		disjoints:        []map[string][]string{nil},
	}
	g.ids.reserve(totalReqs, idBytes)
	return g
}

// newDocMeta projects a document onto the metadata the checks need.
func newDocMeta(doc model.Document) docMeta {
	meta := docMeta{dir: filepath.Clean(doc.Path), synthetic: doc.Synthetic}
	if doc.XReqmd == nil {
		return meta
	}
	meta.documentID = doc.XReqmd.DocumentID
	meta.typeName = doc.XReqmd.Type
	meta.idPrefix = doc.XReqmd.IDPrefix
	meta.ignoreStatus = doc.XReqmd.IgnoreStatus
	meta.external = doc.XReqmd.External
	meta.upstream = doc.XReqmd.Upstream
	return meta
}

// buildState is the transient state of one graph build: the file interner, the
// staged edges and the per-document wiring context. None of it outlives
// finish().
type buildState struct {
	g            *Graph
	fileIDs      map[string]uint32
	itemFieldIDs map[string]uint32
	flat         []*model.ReqFact // slot-aligned wiring input; dropped by finish
	staged       []stagedEdge
	itemStaged   []stagedItemRef
	docIdx       uint32
	docRTF       uint32 // the document's requires-trace-from default index
	synthDoc     bool
}

func newBuildState(g *Graph, totalReqs int) *buildState {
	return &buildState{
		g:            g,
		fileIDs:      make(map[string]uint32),
		itemFieldIDs: make(map[string]uint32),
		flat:         make([]*model.ReqFact, 0, totalReqs),
		staged:       make([]stagedEdge, 0, totalReqs),
	}
}

// startDoc opens a document: its metadata gets the next doc index, and its
// requires-trace-from default is interned once instead of once per requirement.
func (b *buildState) startDoc(doc model.Document) {
	meta := newDocMeta(doc)
	meta.start = len(b.g.nodes)
	b.g.docMeta = append(b.g.docMeta, meta)
	b.docIdx = uint32(len(b.g.docMeta) - 1)
	b.synthDoc = doc.Synthetic
	b.docRTF = 0
	if doc.XReqmd != nil && doc.XReqmd.RequiresTraceFrom != nil {
		b.docRTF = b.g.rtfIndex(doc.XReqmd.RequiresTraceFrom)
	}
}

// endDoc closes the current document's slot range.
func (b *buildState) endDoc() {
	meta := &b.g.docMeta[b.docIdx]
	meta.count = len(b.g.nodes) - meta.start
}

// add interns one requirement into the next node slot and indexes its ID. It
// returns false when the ID is already claimed: first definition wins, the
// duplicate is reported and the declaration is dropped — its trace refs, parent
// and file never reach the graph.
func (b *buildState) add(f *model.ReqFact) bool {
	g := b.g
	file := b.fileIdx(f.File)

	if slot, exists := g.ids.lookup(f.ID); exists {
		g.duplicateIDs = append(g.duplicateIDs, CheckResult{
			Level: LevelError,
			Code:  CodeDuplicateID,
			ReqID: f.ID,
			File:  f.File,
			// The dropped declaration's own line: the post-pass must not stamp
			// this finding with the first definition's line, which sits in a
			// different file.
			Line:    f.Line,
			Message: fmt.Sprintf("duplicate requirement ID: already defined in %s", g.fileOf(slot)),
		})
		return false
	}

	n := CachedNode{
		docIdx:      b.docIdx,
		fileIdx:     file,
		rtfIdx:      b.docRTF,
		supIdx:      g.supIndex(f.Suppressions),
		disjointIdx: g.disjointIndex(f.Disjoint),
		statusID:    g.strs.intern(f.Status),
		dispID:      g.strs.intern(f.Disposition),
		verifyID:    g.strs.intern(f.Verify),
		outcomeID:   g.strs.intern(f.Outcome),
		line:        uint32(f.Line),
		version:     int64(f.Version),
	}
	if !g.hasModel() {
		// A facts build has no model to read a title from, so it stores its
		// own; a model build reads the node's title instead.
		n.titleIdx = g.titles.intern(f.Title)
	}
	if f.HasRequiresTraceFrom {
		n.rtfIdx = g.rtfIndex(f.RequiresTraceFrom)
	}
	if f.External {
		n.flags |= flagExternal
	}
	if f.Kind == model.KindSection {
		n.flags |= flagSection
	}
	if f.IsResult {
		n.flags |= flagIsResult
		g.hasResults = true
	}
	if f.IsChild {
		n.flags |= flagIsChild
	}
	if b.synthDoc {
		n.flags |= flagSynthetic
	}
	if f.MandatoryDisposition {
		n.flags |= flagMandatoryDisposition
	}
	if strings.TrimSpace(f.DispositionReason) != "" {
		n.flags |= flagHasDispositionReason
	}

	g.nodes = append(g.nodes, n)
	g.ids.insert(f.ID)
	if g.withRefs {
		g.srcRefs = append(g.srcRefs, nil)
	}
	b.flat = append(b.flat, f)
	return true
}

// finish wires the staged requirements, assembles the CSR adjacency and
// releases the build-only tables.
func (b *buildState) finish() (*Graph, error) {
	g := b.g
	if g.strs.overflow {
		return nil, fmt.Errorf("too many distinct status/disposition/verify/outcome values (more than %d)", math.MaxUint16+1)
	}

	// Document indexes come before wiring: a qualified `doc-id/ID` reference
	// resolves through them.
	g.indexDocuments()

	// Item-ref fields are interned before the parallel wiring pass so workers
	// only read the field table.
	b.indexItemRefFields()

	// Pass 2: resolve trace refs and horizontal item refs in parallel. Every
	// node exists now, so a forward reference inside one document (or into a
	// later one) resolves.
	b.wire()

	// Pass 3: the inverse direction, from the finished outbound adjacency.
	g.edges.build(b.staged, len(g.nodes), g.withRefs)
	b.assembleItemRefs()
	b.release()
	return g, nil
}

// release drops the build-only tables: the file interner, the wiring input and
// the interner maps, none of which a finished graph reads.
func (b *buildState) release() {
	b.g.strs.release()
	b.g.titles.release()
	b.fileIDs, b.itemFieldIDs = nil, nil
	b.flat, b.staged, b.itemStaged = nil, nil, nil
}

// fileIdx interns one source file, computing its directory once per file.
func (b *buildState) fileIdx(path string) uint32 {
	if idx, ok := b.fileIDs[path]; ok {
		return idx
	}
	idx := uint32(len(b.g.files))
	b.g.files = append(b.g.files, path)
	b.g.fileDirs = append(b.g.fileDirs, filepath.Dir(path))
	b.fileIDs[path] = idx
	return idx
}

// rtfIndex interns one requires-trace-from list. 0 means "not declared" and 1
// the explicit empty opt-out, so a nil expectation is never confused with it.
func (g *Graph) rtfIndex(list []string) uint32 {
	if list == nil {
		return 0
	}
	g.rtfLists = append(g.rtfLists, list)
	return uint32(len(g.rtfLists) - 1)
}

// supIndex interns one suppression list (0 = none).
func (g *Graph) supIndex(list []string) uint32 {
	if list == nil {
		return 0
	}
	g.suppressions = append(g.suppressions, list)
	return uint32(len(g.suppressions) - 1)
}

// disjointIndex interns one requirement's disjoint-check values (0 = none).
func (g *Graph) disjointIndex(vals map[string][]string) uint32 {
	if vals == nil {
		return 0
	}
	g.disjoints = append(g.disjoints, vals)
	return uint32(len(g.disjoints) - 1)
}

// lookup returns the slot of the requirement with the given ID.
func (g *Graph) lookup(reqID string) (uint32, bool) {
	return g.ids.lookup(reqID)
}

// lookupPrefix resolves the `<prefix>/<ID>` form of a trace ref. The prefix is a
// document-id and nothing else: a directory path would resolve against paths
// that carry the root argument, so the same tree would reach different verdicts
// depending on how that argument was spelled.
func (g *Graph) lookupPrefix(prefix, reqID string) (uint32, bool) {
	doc, ok := g.docByID[prefix]
	if !ok {
		return 0, false
	}
	slot, ok := g.lookup(reqID)
	if !ok || g.nodes[slot].docIdx != doc {
		return 0, false
	}
	return slot, true
}

// wire resolves the trace refs and parent edges of every requirement slot in
// parallel. Each worker owns a disjoint slot range, so no two workers touch the
// same node; edges and findings are merged in slot order afterwards, which is
// the order a serial wiring produced.
func (b *buildState) wire() {
	g := b.g
	n := len(g.nodes)
	workers := min(runtime.NumCPU(), n)
	if workers < 1 {
		return
	}
	chunk := (n + workers - 1) / workers
	edges := make([][]stagedEdge, workers)
	itemRefs := make([][]stagedItemRef, workers)
	findings := make([][]CheckResult, workers)
	var wg sync.WaitGroup
	for w := range workers {
		lo, hi := w*chunk, min((w+1)*chunk, n)
		wg.Go(func() {
			for i := lo; i < hi; i++ {
				f := b.flat[i]
				e, ir, fs := b.wireSlot(uint32(i), f.ID, g.nodes[i].fileIdx, f.TraceRefs, f.ItemRefs, f.ParentID)
				edges[w] = append(edges[w], e...)
				itemRefs[w] = append(itemRefs[w], ir...)
				findings[w] = append(findings[w], fs...)
			}
		})
	}
	wg.Wait()
	for w := range workers {
		b.staged = append(b.staged, edges[w]...)
		b.itemStaged = append(b.itemStaged, itemRefs[w]...)
		g.dangling = append(g.dangling, findings[w]...)
	}
}

// wireSlot resolves one requirement's trace refs and parent reference into
// staged outbound edges, returning the findings the wiring produced (broken
// references, a missing parent). id, file and refs are the declaring
// requirement's.
//
// Trace reference resolution:
//   - "doc-id/ID" — the prefix is a document-id; nothing else qualifies a ref.
//   - "ID" — resolved against the global ID index. Duplicate IDs are dropped at
//     build (first definition wins), so a bare ID resolves to one requirement.
func (b *buildState) wireSlot(slot uint32, id string, file uint32, refs []model.TraceRefFact, itemRefs []model.ItemRefFact, parent string) ([]stagedEdge, []stagedItemRef, []CheckResult) {
	g := b.g
	path := g.files[file]
	var edges []stagedEdge
	var stagedItems []stagedItemRef
	var findings []CheckResult

	for i := range refs {
		ref := &refs[i]
		// Only repin and the HTML export read the source-form refs; a `check`
		// build projects none onto its facts, so it pays nothing here.
		if g.withRefs {
			g.srcRefs[slot] = append(g.srcRefs[slot], ref.SourceRef)
		}

		var dst uint32
		var found bool
		if prefix, idPart, qualified := strings.Cut(ref.Ref, "/"); qualified {
			// Qualified reference: "<prefix>/<ID>".
			dst, found = g.lookupPrefix(prefix, idPart)
			if !found {
				findings = append(findings, CheckResult{
					Level:   LevelWarning,
					Code:    CodeBrokenRef,
					ReqID:   id,
					File:    path,
					Message: fmt.Sprintf("broken reference: target %q not found in %q", idPart, prefix),
				})
				continue
			}
		} else {
			// Unqualified reference: "ID".
			dst, found = g.lookup(ref.Ref)
			if !found {
				findings = append(findings, CheckResult{
					Level:   LevelWarning,
					Code:    CodeBrokenRef,
					ReqID:   id,
					File:    path,
					Message: fmt.Sprintf("broken reference: target %q not found", ref.Ref),
				})
				continue
			}
		}
		ref.Target = g.ids.str(dst)
		edge := stagedEdge{src: slot, dst: dst, meta: outEdgeMeta{pin: int64(ref.Pin)}}
		if ref.Pinned {
			edge.meta.flags |= edgePinned
		}
		if g.withRefs {
			// The source-form ref of this edge, which repin rewrites in place.
			edge.ref = ref.SourceRef
		}
		edges = append(edges, edge)
	}

	// Horizontal item-ref values resolve with the same doc-id/ID and bare ID
	// rules as trace refs, but are staged in the side table, never in edges.
	for i := range itemRefs {
		ir := &itemRefs[i]
		raw := ir.SourceRef
		if raw == "" {
			raw = ir.Raw
		}
		key := itemRefSegmentsKey(ir.Segments)
		fieldID, ok := b.itemFieldIDs[key]
		if !ok && len(ir.Segments) == 0 {
			path := ir.Field
			if path == "" {
				path = ir.Path
			}
			if path != "" {
				fieldID, ok = b.itemFieldIDs[itemRefSegmentsKey([]string{path})]
			}
		}
		if !ok {
			continue
		}
		fieldPath := g.itemRefFieldPath(fieldID)
		rec := stagedItemRef{src: slot, field: fieldID, raw: raw, pin: int64(ir.Pin)}
		if ir.Pinned {
			rec.flags |= itemRefPinned
		}
		var dst uint32
		var found bool
		if prefix, idPart, qualified := strings.Cut(ir.Ref, "/"); qualified {
			dst, found = g.lookupPrefix(prefix, idPart)
			if !found {
				findings = append(findings, itemRefBrokenFinding(slot, id, path, fieldPath, ir.Ref, true, prefix))
			}
		} else {
			dst, found = g.lookup(ir.Ref)
			if !found {
				findings = append(findings, itemRefBrokenFinding(slot, id, path, fieldPath, ir.Ref, false, ""))
			}
		}
		if found {
			rec.dst = dst
			rec.flags |= itemRefResolved
		}
		stagedItems = append(stagedItems, rec)
	}

	// Parent-child edge from the heading hierarchy.
	if parent != "" {
		if dst, ok := g.lookup(parent); ok {
			edges = append(edges, stagedEdge{src: slot, dst: dst, meta: outEdgeMeta{flags: edgeParent}})
		} else {
			findings = append(findings, CheckResult{
				Level:   LevelError,
				Code:    CodeMissingParent,
				ReqID:   id,
				File:    path,
				Message: fmt.Sprintf("parent requirement %q not found", parent),
			})
		}
	}
	return edges, stagedItems, findings
}

// cacheDocTokenKeys stores the sorted declaration keys once so fuzzy
// suggestions do not reallocate and re-sort the candidate lists for every
// unresolved token.
func (g *Graph) cacheDocTokenKeys() {
	g.docIDKeys = g.docIDKeys[:0]
	for id := range g.docByID {
		g.docIDKeys = append(g.docIDKeys, id)
	}
	sort.Strings(g.docIDKeys)
	g.docTypeKeys = g.docTypeKeys[:0]
	for typ := range g.docByType {
		g.docTypeKeys = append(g.docTypeKeys, typ)
	}
	sort.Strings(g.docTypeKeys)
}

// indexDocuments (re)builds every document-level index and the document-level
// findings: a duplicate document-id, a document-id colliding with a document
// type, and an upstream token that resolves to no discovered document.
func (g *Graph) indexDocuments() {
	g.docByID = make(map[string]uint32, len(g.docMeta))
	g.docByType = make(map[string][]uint32, len(g.docMeta))
	g.ignoreStatusDirs = make(map[string]bool, len(g.docMeta))
	g.docErrors = nil

	// First pass: the declaration namespaces. A type token resolves to every
	// document sharing that type; document-id is exact.
	for i := range g.docMeta {
		meta := &g.docMeta[i]
		idx := uint32(i)
		dir := meta.dir
		if id := meta.documentID; id != "" {
			if prev, exists := g.docByID[id]; exists && g.docMeta[prev].dir != dir {
				// Two documents claiming one document-id would silently
				// misroute every `id/REQ` reference. First definition wins and
				// the collision is reported.
				g.docErrors = append(g.docErrors, CheckResult{
					Level:   LevelError,
					Code:    CodeDuplicateDocumentID,
					File:    filepath.Join(dir, "schema.yaml"),
					Message: fmt.Sprintf("duplicate document-id %q: already declared by %s", id, g.docMeta[prev].dir),
				})
			} else {
				g.docByID[id] = idx
			}
		}
		if meta.typeName != "" {
			g.docByType[meta.typeName] = append(g.docByType[meta.typeName], idx)
		}
		if meta.ignoreStatus {
			g.ignoreStatusDirs[dir] = true
		}
	}

	g.cacheDocTokenKeys()

	// Second pass: the document-id and type namespaces must be strictly
	// disjoint globally. A collision would make a token mean two different
	// things depending on the resolver, so it is an ERROR on each colliding
	// declaration's schema.yaml.
	typeNames := make(map[string]struct{}, len(g.docByType))
	for typ := range g.docByType {
		typeNames[typ] = struct{}{}
	}
	for i := range g.docMeta {
		meta := &g.docMeta[i]
		if id := meta.documentID; id != "" {
			if _, collides := typeNames[id]; collides {
				g.docErrors = append(g.docErrors, CheckResult{
					Level:   LevelError,
					Code:    CodeDocTokenCollision,
					File:    filepath.Join(meta.dir, "schema.yaml"),
					Message: fmt.Sprintf("document-id %q collides with document type %q (document-id and type namespaces must be disjoint)", id, id),
				})
			}
		}
	}

	// Third pass: an upstream token that resolves to no declared document-id or
	// type is almost always a typo, so the finding carries a fuzzy hint when a
	// close declaration exists. It stays a WARNING so partially-present trees
	// keep working; unresolved tokens still prevent a root boundary.
	for i := range g.docMeta {
		meta := &g.docMeta[i]
		for _, token := range meta.upstream {
			if _, _, ok := g.resolveDocToken(token); ok {
				continue
			}
			g.docErrors = append(g.docErrors, CheckResult{
				Level:   LevelWarning,
				Code:    CodeUnknownUpstream,
				File:    filepath.Join(meta.dir, "schema.yaml"),
				Message: fmt.Sprintf("unknown upstream token %q%s", token, g.suggestDocTokenHint(token)),
			})
		}
	}

	// Fourth pass: precompute each document's allowed upstream document set.
	// Declared tokens resolve through the same document-id/type resolver the
	// coverage check uses; omitted or empty upstream yields an empty set (the
	// strict top boundary). Unknown tokens contribute no target, so they never
	// suppress undeclared-upstream.
	g.upstreamAllowed = make([][]uint32, len(g.docMeta))
	for i := range g.docMeta {
		var allowed []uint32
		for _, token := range g.docMeta[i].upstream {
			docs, _, ok := g.resolveDocToken(token)
			if !ok {
				continue
			}
			for _, idx := range docs {
				if !slices.Contains(allowed, idx) {
					allowed = append(allowed, idx)
				}
			}
		}
		g.upstreamAllowed[i] = allowed
	}
}

// inferBoundaries returns two maps describing the V-model topology:
//   - rootDirs: directories that are at the top (declare no upstream tokens,
//     or are declared external).
//   - leafDirs: directories that are at the bottom (no other document resolves
//     an upstream token to them).
//
// It is a projection of model.ComputeDocBoundaries, the same computation the
// HTML export uses, so the two can never disagree. The returned maps are pure
// functions of the documents; callers should treat them as read-only.
func (g *Graph) inferBoundaries() (rootDirs, leafDirs map[string]bool) {
	bounds := model.ComputeDocBoundaries(g.boundaryDocs())
	rootDirs = make(map[string]bool, len(bounds))
	leafDirs = make(map[string]bool, len(bounds))
	for dir, b := range bounds {
		if b.IsRoot {
			rootDirs[dir] = true
		}
		if b.IsLeaf {
			leafDirs[dir] = true
		}
	}
	return rootDirs, leafDirs
}

// boundaryDocs projects the document metadata back onto the shape
// model.ComputeDocBoundaries consumes, so boundary inference stays the one
// implementation shared with the HTML export even when the parsed documents
// are not retained.
func (g *Graph) boundaryDocs() []model.Document {
	docs := make([]model.Document, len(g.docMeta))
	for i := range g.docMeta {
		meta := &g.docMeta[i]
		xr := &model.XReqmd{
			DocumentID:   meta.documentID,
			Type:         meta.typeName,
			IDPrefix:     meta.idPrefix,
			IgnoreStatus: meta.ignoreStatus,
			External:     meta.external,
			Upstream:     meta.upstream,
		}
		docs[i] = model.Document{Path: meta.dir, XReqmd: xr}
	}
	return docs
}
