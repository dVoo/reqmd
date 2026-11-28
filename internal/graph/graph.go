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

// Check result severity levels.
const (
	LevelError   = "ERROR"
	LevelWarning = "WARNING"
	LevelInfo    = "INFO"
)

// Machine-readable check codes. Every finding carries one, so callers can key
// on a stable identifier instead of matching message text. The code doubles as
// the `reqmd-suppress` name for the checks that support suppression.
const (
	CodeVersionPin            = "version-pin"
	CodeMissingVerdict        = "missing-verdict"
	CodeFailingVerdict        = "failing-verdict"
	CodeVerdict               = "verdict"
	CodeBrokenRef             = "broken-ref"
	CodeAmbiguousRef          = "ambiguous-ref"
	CodeMissingParent         = "missing-parent"
	CodeDuplicateID           = "duplicate-id"
	CodeDuplicateDocumentID   = "duplicate-document-id"
	CodeDanglingUpstream      = "dangling-upstream"
	CodeCircular              = "circular"
	CodeUnknownCoverageSource = "unknown-coverage-source"
	CodeMissingCoverage       = "missing-coverage"
	CodeUntraced              = "untraced"
	CodeNoDownstream          = "no-downstream"
	CodeDispositionReason     = "disposition-reason"
	CodeMandatoryDisposition  = "mandatory-disposition"
	CodeIDPrefix              = "id-prefix"
	CodeDisjointAttribute     = "disjoint-attribute"
	CodeUnboundResult         = "unbound-result"
)

// Version-pin direction values.
const (
	DirOutdated = "outdated"
	DirPredated = "predated"
)

// CheckResult describes a single Pass 2 trace validation finding.
type CheckResult struct {
	Level     string // one of LevelError, LevelWarning, LevelInfo
	Code      string // machine-readable check identifier (e.g. "version-pin")
	Direction string // "outdated" | "predated" — only set for version-pin findings
	Outcome   string // verification verdict (pass|fail|skipped|inconclusive); only set for CodeVerdict
	ReqID     string
	File      string
	Message   string
}

// RepinDelta describes a single version-pin change that the repin
// command proposes or applies. One delta corresponds to one
// requirement's one trace ref. DeltaKind distinguishes "outdated"
// (pin < upstream.version) from "unpinned" (no pin against a
// versioned upstream) when promoteUnpinned is true. Predated
// findings (pin > upstream.version) are surfaced as DeltaPredated
// and never auto-fixed by repin.
type RepinDelta struct {
	Kind       string `json:"kind"`        // "outdated" | "unpinned" | "predated"
	ReqID      string `json:"req_id"`      // downstream requirement ID
	File       string `json:"file"`        // source file of the downstream requirement
	TargetID   string `json:"target_id"`   // upstream requirement ID being repinned
	SourceRef  string `json:"source_ref"`  // full ref as it appears in the source (e.g. "doc-id/ID~3" or "ID")
	OldPin     int    `json:"old_pin"`     // previous pin (0 for unpinned, also 0 for "~0")
	NewPin     int    `json:"new_pin"`     // new pin (== upstream.version)
	NewVersion int    `json:"new_version"` // upstream version this delta repins to
}

// BuildOptions selects what a Graph retains beyond the adjacency the check
// pass needs. The zero value is the lean build: no parsed documents and no
// source-form trace refs.
type BuildOptions struct {
	// KeepModel retains the parsed documents and their requirement nodes, so
	// Documents(), SetDisjointAttrs and Patch work after the build.
	KeepModel bool
	// KeepSourceRefs retains the source-form text of every resolved trace
	// reference, which repin needs to rewrite the reqmd blocks in place.
	KeepSourceRefs bool
	// DisjointAttrs pre-projects the values of the named attributes onto the
	// nodes. Without KeepModel the parsed attributes are unavailable, so
	// SetDisjointAttrs can then only use attributes projected here.
	DisjointAttrs []string
	// KeepTitles retains each requirement's heading title in the graph's title
	// table. Nothing on the check path reads a title, and every title is a
	// fresh string per requirement, so the default drops them.
	KeepTitles bool
}

// docMeta is the per-document projection every graph keeps, so a node can name
// its document and the document-level checks work without the parsed model.
type docMeta struct {
	dir          string // cleaned document directory
	documentID   string
	level        string
	idPrefix     string
	upstream     []string // raw x-reqmd.upstream.sources entries
	start        int      // first node slot owned by this document
	count        int      // number of node slots owned by this document
	ignoreStatus bool
	external     bool
	synthetic    bool
}

// dupAlias is a declared requirement whose ID was already claimed by an
// earlier one. The earlier node wins every lookup, but the duplicate declares
// its edges, its findings and its inbound links once more — the ID-keyed graph
// wired the winner one time per declaration, and the findings must not change.
type dupAlias struct {
	refs   []model.TraceRefFact
	parent string
	id     string
	file   uint32 // file table index of the duplicate's own source file
	slot   uint32 // the winning node that every lookup resolves to
	doc    uint32 // the document that declares the duplicate
}

// Node flags. A requirement's boolean state packs into one word, because the
// record is a fixed-size, pointer-free value: a million nodes are one dense
// array with no per-node allocation.
const (
	flagExternal uint32 = 1 << iota
	flagIsResult
	flagIsChild
	// flagSynthetic marks nodes that come from a synthetic document (produced
	// by internal/verify), not from authored Markdown on disk. Synthetic nodes
	// have no schema, no ID prefix, and no source file that tooling may rewrite
	// in place (repin skips them). RESULT: pseudo-requirements are synthetic;
	// future synthesized test-case nodes will be too.
	flagSynthetic
	flagMandatoryDisposition
	// flagHasDispositionReason records a disposition reason with non-blank
	// content, which is what the disposition check asks for. The reason text is
	// never reported, so the node does not keep it.
	flagHasDispositionReason
)

// CachedNode is the graph's per-requirement record. Every field is a small
// integer index or an interned value id — no string, slice, map or pointer — so
// the record allocates nothing and stays 40 bytes at 1M requirements. Strings
// live in the graph's arena and tables (ids, files, strs, titles), the
// collections in graph-level tables, and the adjacency in edgeCSR.
//
// Nodes live in the dense Graph.nodes slice; a slot is stable for the lifetime
// of the graph, so a slot never dangles.
type CachedNode struct {
	// rtfIdx indexes Graph.rtfLists (0 = no expectation, 1 = the explicit empty
	// opt-out), supIdx Graph.suppressions (0 = none), disjointIdx
	// Graph.disjoints (0 = no values), titleIdx Graph.titles, docIdx
	// Graph.docMeta and fileIdx Graph.files/Graph.fileDirs.
	docIdx      uint32
	fileIdx     uint32
	titleIdx    uint32
	rtfIdx      uint32
	supIdx      uint32
	disjointIdx uint32
	statusID    uint16
	dispID      uint16
	verifyID    uint16
	outcomeID   uint16
	version     int32
	flags       uint32
}

// Graph wraps a dense node slice with the indexes the Pass 2 checks need. It
// is built once from parsed documents and queried by the check methods.
type Graph struct {
	filter           map[string]struct{}
	ignoreStatusDirs map[string]bool
	docByID          map[string]uint32   // document-id → docMeta index
	docByLevel       map[string][]uint32 // level → docMeta indices
	ids              idIndex             // requirement ID arena + slot index
	// ambiguousIDs lists the documents claiming each requirement ID. It stays
	// nil: a second claim on an ID is a duplicate-id error and its node is
	// dropped, so an ID always belongs to exactly one document.
	ambiguousIDs   map[string][]uint32
	sevCache       map[string]severity
	evidenceCache  map[string]evidenceResult
	cachedLeafDirs map[string]bool
	cachedRootDirs map[string]bool
	query          *queryState      // dense per-node query state, filled on first query
	aliases        []dupAlias       // duplicate declarations; nil in a clean tree
	docs           []model.Document // nil unless BuildOptions.KeepModel
	reqsFlat       []*model.Node    // slot-aligned with nodes; nil unless KeepModel
	nodes          []CachedNode
	edges          edgeCSR // outbound and inbound adjacency
	docMeta        []docMeta
	disjointAttrs  []string
	// Interned strings and per-node collections. Each table is slot- or
	// id-indexed and owned by the graph, so the node record stays pointer-free.
	strs           u16Interner           // status, disposition, verify, outcome
	titles         strTable              // requirement titles (KeepTitles only)
	files          []string              // distinct source files
	fileDirs       []string              // filepath.Dir per entry in files
	rtfLists       [][]string            // requires-trace-from lists
	suppressions   [][]string            // reqmd-suppress lists
	disjoints      []map[string][]string // disjoint-check values per projection
	srcRefs        [][]string            // per-slot source-form refs (KeepSourceRefs)
	bodies         []string              // per-slot prose (model builds only)
	dangling       []CheckResult
	docErrors      []CheckResult // document-level findings (no owning requirement)
	duplicateIDs   []CheckResult
	hasResults     bool
	keepModel      bool
	keepSourceRefs bool
	keepTitles     bool
}

// SetFilter restricts per-requirement checks to the given set of requirement
// IDs. nil means no filter (check everything — the default); an empty
// non-nil set means "the filter matched nothing" — no requirement is
// checked. The distinction matters: a --filter expression that matches no
// requirements must scope the graph to the empty set, not reset to
// check-everything. The graph is always built from the full document tree
// so trace references to filtered-out requirements still resolve; only the
// per-req check/report loop is scoped.
func (g *Graph) SetFilter(ids map[string]struct{}) {
	g.filter = ids
	g.sevCache = nil      // roll-up results depend on the active filter
	g.evidenceCache = nil // evidence sets are filter-scoped too
	g.resetQuery()        // the dense coverage state is filter-scoped too
}

// SetDisjointAttrs enables the check for the named attributes, projecting their
// values from the retained model. It requires a full build (KeepModel): a lean
// graph has no attributes to project from, so the caller MUST pass every
// --disjoint-check attribute through BuildOptions.DisjointAttrs instead — naming
// one here would leave every requirement looking exempt, which is a silent skip
// rather than a finding. `check` does exactly that; the other callers all use
// New.
func (g *Graph) SetDisjointAttrs(attrs []string) {
	g.disjointAttrs = attrs
	g.projectDisjoint()
}

// projectDisjoint copies the configured disjoint attribute values from the
// parsed requirements into the projection table. It is a no-op without the
// model, whose values were projected into the table at build time.
func (g *Graph) projectDisjoint() {
	if g.reqsFlat == nil {
		return
	}
	// The table is rebuilt from scratch, so repeated calls (a resident
	// workspace re-projects after every edit) cannot grow it.
	g.disjoints = []map[string][]string{nil}
	for i := range g.nodes {
		g.nodes[i].disjointIdx = g.disjointIndex(disjointValues(g.reqsFlat[i], g.disjointAttrs))
	}
}

// disjointValues projects the configured disjoint-check attribute values of one
// requirement. Absent attributes are not stored: an absent value means
// "applies to all" and is exempt from the check.
func disjointValues(req *model.Node, attrs []string) map[string][]string {
	var vals map[string][]string
	for _, attr := range attrs {
		if s := model.AttrStrings(req.Attrs, attr); len(s) > 0 {
			if vals == nil {
				vals = make(map[string][]string, len(attrs))
			}
			vals[attr] = s
		}
	}
	return vals
}

// inFilter reports whether a requirement ID is in the active filter set.
// Returns true when no filter is active (nil filter = check everything).
func (g *Graph) inFilter(reqID string) bool {
	if g.filter == nil {
		return true
	}
	_, ok := g.filter[reqID]
	return ok
}

// reqmd:trace SW-GRA-001
// New builds a pure Go in-memory adjacency graph from all parsed documents.
// It creates one compact node per requirement and fills the CSR adjacency from
// the trace attributes plus the heading parent edges. Broken trace references
// (target ID not found in any document) are collected as WARNING results. It
// retains the parsed model and the source-form trace refs, which the export,
// repin and resident-workspace paths need; the check path uses NewFromFacts
// through NewWithOptions' build.
//
// Trace reference resolution:
//   - "doc-id/ID" — prefix is resolved as a document-id first, falling back
//     to a directory path if no matching document-id is found.
//   - "ID" — resolved against the global ID map; emits an ERROR ambiguity
//     warning if the ID exists in multiple documents.
func New(docs []model.Document) (*Graph, error) {
	return NewWithOptions(docs, BuildOptions{KeepModel: true, KeepSourceRefs: true, KeepTitles: true})
}

// NewWithOptions builds the graph and retains only what opts asks for. It
// always produces the same findings as a full build; only Documents(),
// RepinDeltas and Patch need the retained parts.
func NewWithOptions(docs []model.Document, opts BuildOptions) (*Graph, error) {
	// Size every dense array up front. Duplicate IDs are dropped, so the final
	// length never exceeds this capacity and a slot stays stable for the
	// lifetime of the graph (including through Patch).
	totalReqs, idBytes := 0, 0
	for i := range docs {
		for _, req := range docs[i].Requirements() {
			totalReqs++
			idBytes += len(req.ID)
		}
	}

	g := newGraph(opts, totalReqs, idBytes, len(docs))
	b := newBuildState(g, totalReqs)
	if opts.KeepModel {
		g.docs = docs
	}
	// Every requirement is projected onto its fact form first, so the build
	// (node interning, wiring, adjacency) is one code path for parsed
	// documents and for streamed facts.
	factOpts := model.FactOptions{
		DisjointAttrs:  opts.DisjointAttrs,
		KeepTitles:     opts.KeepTitles,
		KeepSourceRefs: opts.KeepSourceRefs,
	}

	// Pass 1: create one node per requirement, in document order, so a node's
	// slot is also its document-order rank (checks that need a deterministic
	// start point rely on that).
	for i := range docs {
		doc := &docs[i]
		b.startDoc(model.Document{Path: doc.Path, XReqmd: doc.XReqmd, Synthetic: doc.Synthetic})
		for _, req := range doc.Requirements() {
			fact := model.FactFromNode(req, doc.XReqmd, factOpts)
			if !b.add(&fact, req.Body) {
				continue
			}
			if opts.KeepModel {
				g.reqsFlat = append(g.reqsFlat, req)
			}
		}
		b.endDoc()
	}

	return b.finish()
}

// newGraph allocates the dense storage a build fills in. Nothing appends to an
// array after the build, so &g.nodes[i] is stable.
func newGraph(opts BuildOptions, totalReqs, idBytes, totalDocs int) *Graph {
	g := &Graph{
		keepModel:        opts.KeepModel,
		keepSourceRefs:   opts.KeepSourceRefs,
		keepTitles:       opts.KeepTitles,
		disjointAttrs:    opts.DisjointAttrs,
		nodes:            make([]CachedNode, 0, totalReqs),
		docMeta:          make([]docMeta, 0, totalDocs),
		ignoreStatusDirs: make(map[string]bool, totalDocs),
		strs:             newU16Interner(),
		titles:           newStrTable(),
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
	meta.level = doc.XReqmd.Level
	meta.idPrefix = doc.XReqmd.IDPrefix
	meta.ignoreStatus = doc.XReqmd.IgnoreStatus
	meta.external = doc.XReqmd.External
	if doc.XReqmd.Upstream != nil {
		meta.upstream = doc.XReqmd.Upstream.Sources
	}
	return meta
}

// buildState is the transient state of one graph build: the file interner, the
// staged edges, the duplicates and the per-document wiring context. None of it
// outlives finish().
type buildState struct {
	g        *Graph
	fileIDs  map[string]uint32
	flat     []*model.ReqFact // slot-aligned wiring input; dropped by finish
	staged   []stagedEdge
	aliases  []dupAlias
	docIdx   uint32
	docRTF   uint32 // the document's requires-trace-from default index
	synthDoc bool
}

func newBuildState(g *Graph, totalReqs int) *buildState {
	return &buildState{
		g:       g,
		fileIDs: make(map[string]uint32),
		flat:    make([]*model.ReqFact, 0, totalReqs),
		staged:  make([]stagedEdge, 0, totalReqs),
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
// duplicate's finding is recorded and its edges are replayed as an alias.
func (b *buildState) add(f *model.ReqFact, body string) bool {
	g := b.g
	file := b.fileIdx(f.File)

	if slot, exists := g.ids.lookup(f.ID); exists {
		g.duplicateIDs = append(g.duplicateIDs, CheckResult{
			Level:   LevelError,
			Code:    CodeDuplicateID,
			ReqID:   f.ID,
			File:    f.File,
			Message: fmt.Sprintf("duplicate requirement ID: already defined in %s", g.fileOf(slot)),
		})
		b.aliases = append(b.aliases, dupAlias{
			refs: f.TraceRefs, parent: f.ParentID, id: f.ID, file: file, slot: slot, doc: b.docIdx,
		})
		return false
	}

	n := CachedNode{
		docIdx:      b.docIdx,
		fileIdx:     file,
		titleIdx:    g.titles.intern(f.Title),
		rtfIdx:      b.docRTF,
		supIdx:      g.supIndex(f.Suppressions),
		disjointIdx: g.disjointIndex(f.Disjoint),
		statusID:    g.strs.intern(f.Status),
		dispID:      g.strs.intern(f.Disposition),
		verifyID:    g.strs.intern(f.Verify),
		outcomeID:   g.strs.intern(f.Outcome),
		version:     int32(f.Version),
	}
	if f.HasRequiresTraceFrom {
		n.rtfIdx = g.rtfIndex(f.RequiresTraceFrom)
	}
	if f.External {
		n.flags |= flagExternal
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
	if g.keepSourceRefs {
		g.srcRefs = append(g.srcRefs, nil)
	}
	if g.keepModel {
		g.bodies = append(g.bodies, body)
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

	// Pass 2: resolve trace refs in parallel. Every node exists now, so a
	// forward reference inside one document (or into a later one) resolves.
	b.wire()
	// A dropped duplicate re-declares its winner's edges, in declaration order
	// and after the winner's own wiring, so its edges land on the winner's node
	// and the reverse direction replays them at the winner's position. This is
	// the slow path for a tree that already carries a duplicate-id error.
	for _, alias := range b.aliases {
		edges, findings := b.wireSlot(alias.slot, alias.id, alias.file, alias.refs, alias.parent)
		b.staged = append(b.staged, edges...)
		g.dangling = append(g.dangling, findings...)
	}

	// Pass 3: the inverse direction, from the finished outbound adjacency.
	g.edges.build(b.staged, len(g.nodes), g.keepSourceRefs)
	g.aliases = b.aliases
	b.release()
	return g, nil
}

// release drops the build-only tables: the file interner, the wiring input and
// the interner maps, none of which a finished graph reads.
func (b *buildState) release() {
	b.g.strs.release()
	b.g.titles.release()
	b.fileIDs, b.flat, b.staged = nil, nil, nil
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

func (g *Graph) fileOf(slot uint32) string {
	return g.files[g.nodes[slot].fileIdx]
}

func (g *Graph) dirOf(slot uint32) string {
	return g.fileDirs[g.nodes[slot].fileIdx]
}

func (g *Graph) status(slot uint32) string {
	return g.strs.str(g.nodes[slot].statusID)
}

func (g *Graph) disposition(slot uint32) string {
	return g.strs.str(g.nodes[slot].dispID)
}

func (g *Graph) verify(slot uint32) string {
	return g.strs.str(g.nodes[slot].verifyID)
}

func (g *Graph) outcome(slot uint32) string {
	return g.strs.str(g.nodes[slot].outcomeID)
}

func (g *Graph) hasFlag(slot, flag uint32) bool {
	return g.nodes[slot].flags&flag != 0
}

// lookup returns the slot of the requirement with the given ID.
func (g *Graph) lookup(reqID string) (uint32, bool) {
	return g.ids.lookup(reqID)
}

// lookupDir resolves a requirement ID that must live in the given directory. A
// path-qualified trace ref names a directory, and the directory comes from the
// requirement's own source file.
func (g *Graph) lookupDir(reqID, dir string) (uint32, bool) {
	slot, ok := g.lookup(reqID)
	if !ok || g.dirOf(slot) != dir {
		return 0, false
	}
	return slot, true
}

// lookupPrefix resolves the `<prefix>/<ID>` form of a trace ref: the prefix is
// resolved as a document-id first, falling back to a directory path.
func (g *Graph) lookupPrefix(prefix, reqID string) (uint32, bool) {
	if dir, ok := g.docByID[prefix]; ok {
		if slot, ok := g.lookupDir(reqID, g.docMeta[dir].dir); ok {
			return slot, true
		}
	}
	return g.lookupDir(reqID, prefix)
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
	findings := make([][]CheckResult, workers)
	var wg sync.WaitGroup
	for w := range workers {
		lo, hi := w*chunk, min((w+1)*chunk, n)
		wg.Go(func() {
			for i := lo; i < hi; i++ {
				f := b.flat[i]
				e, fs := b.wireSlot(uint32(i), f.ID, g.nodes[i].fileIdx, f.TraceRefs, f.ParentID)
				edges[w] = append(edges[w], e...)
				findings[w] = append(findings[w], fs...)
			}
		})
	}
	wg.Wait()
	for w := range workers {
		b.staged = append(b.staged, edges[w]...)
		g.dangling = append(g.dangling, findings[w]...)
	}
}

// wireSlot resolves one requirement's trace refs and parent reference into
// staged outbound edges, returning the findings the wiring produced (broken or
// ambiguous references, a missing parent). id, file and refs are the declaring
// requirement's — the duplicate's, for an alias replay.
//
// Trace reference resolution:
//   - "doc-id/ID" — the prefix is resolved as a document-id first, falling back
//     to a directory path if no matching document-id is found.
//   - "ID" — resolved against the global ID index; emits an ERROR ambiguity
//     warning if the ID exists in multiple documents.
func (b *buildState) wireSlot(slot uint32, id string, file uint32, refs []model.TraceRefFact, parent string) ([]stagedEdge, []CheckResult) {
	g := b.g
	path := g.files[file]
	var edges []stagedEdge
	var findings []CheckResult

	for i := range refs {
		ref := &refs[i]
		// Only repin and the HTML export read the source-form refs; a lean
		// `check` build would pay a string per edge for nothing.
		if g.keepSourceRefs {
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
			// Ambiguous references cannot arise while duplicate IDs are dropped
			// at build (first definition wins); the branch keeps the message
			// alive should that policy change.
			if dirs := g.ambiguousIDs[ref.Ref]; len(dirs) > 1 {
				findings = append(findings, CheckResult{
					Level:   LevelError,
					Code:    CodeAmbiguousRef,
					ReqID:   id,
					File:    path,
					Message: fmt.Sprintf("ambiguous reference: %q exists in %d documents; use the qualified form %q/%s", ref.Ref, len(dirs), g.firstDocID(dirs), ref.Ref),
				})
				continue
			}
		}
		ref.Target = g.ids.str(dst)
		edge := stagedEdge{src: slot, dst: dst, meta: outEdgeMeta{pin: int32(ref.Pin)}}
		if ref.Pinned {
			edge.meta.flags |= edgePinned
		}
		if g.keepSourceRefs {
			// The source-form ref of this edge, which repin rewrites in place.
			edge.ref = ref.SourceRef
		}
		edges = append(edges, edge)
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
	return edges, findings
}

// Patch applies a document edit by rebuilding the graph from the retained
// documents and reports whether it could. Every check still runs over the
// complete graph afterwards: the CSR adjacency is immutable once built, so a
// pure edit is cheaper to replay from scratch than to patch in place, and M1c
// replaces patching with a linear FileFacts rebuild.
//
// It refuses (returning false) when the caller must rebuild instead:
//   - the graph was built without BuildOptions.KeepModel (there is nothing to
//     rebuild from),
//   - a document path that does not exist in the graph (a new document), is
//     synthetic, or is named twice in one batch,
//   - an existing duplicate-id finding the patch would promote,
//   - a different set of requirement IDs (an add, delete or rename).
//
// A refusal never mutates the graph.
func (g *Graph) Patch(changed []model.Document) bool {
	if !g.keepModel || g.docs == nil {
		return false
	}
	indexByPath := make(map[string]uint32, len(g.docMeta))
	for i := range g.docMeta {
		indexByPath[g.docMeta[i].dir] = uint32(i)
	}

	swaps := make(map[uint32]model.Document, len(changed))
	claimed := make(map[string]struct{})
	for _, doc := range changed {
		dir := filepath.Clean(doc.Path)
		idx, known := indexByPath[dir]
		if !known || doc.Synthetic || g.docMeta[idx].synthetic {
			return false
		}
		if _, dup := swaps[idx]; dup {
			return false
		}

		// The ID set must be identical for the patch to be a pure edit.
		meta := g.docMeta[idx]
		oldIDs := make(map[string]struct{}, meta.count)
		for slot := meta.start; slot < meta.start+meta.count; slot++ {
			oldIDs[g.ids.str(uint32(slot))] = struct{}{}
		}
		reqs := doc.Requirements()
		if len(reqs) != len(oldIDs) {
			return false
		}
		for _, req := range reqs {
			if _, ok := oldIDs[req.ID]; !ok {
				return false
			}
			// Two documents in one batch may not claim the same ID: the index
			// update would depend on the batch order.
			if _, taken := claimed[req.ID]; taken {
				return false
			}
			claimed[req.ID] = struct{}{}
		}
		for _, d := range g.duplicateIDs {
			if _, hit := oldIDs[d.ReqID]; hit {
				return false
			}
		}
		swaps[idx] = doc
	}

	docs := slices.Clone(g.docs)
	for idx, doc := range swaps {
		docs[idx] = doc
	}
	fresh, err := NewWithOptions(docs, BuildOptions{
		KeepModel:      true,
		KeepSourceRefs: g.keepSourceRefs,
		KeepTitles:     g.keepTitles,
		DisjointAttrs:  g.disjointAttrs,
	})
	if err != nil {
		return false
	}
	fresh.filter = g.filter
	*g = *fresh
	return true
}

// dropInbound removes one slot's reverse adjacency, keeping the offsets a valid
// prefix sum. The CSR is immutable in production; this is the test seam the
// evidence-roll-up memoization test uses to prove a cached answer survives an
// edge change.
func (g *Graph) dropInbound(reqID string) {
	slot, ok := g.lookup(reqID)
	if !ok {
		return
	}
	lo, hi := g.edges.inOffsets[slot], g.edges.inOffsets[slot+1]
	if lo == hi {
		return
	}
	g.resetQuery()
	g.edges.inSources = slices.Delete(slices.Clone(g.edges.inSources), int(lo), int(hi))
	for i := slot + 1; i < uint32(len(g.edges.inOffsets)); i++ {
		g.edges.inOffsets[i] -= hi - lo
	}
}

// indexDocuments (re)builds every document-level index and the document-level
// findings (a duplicate document-id, an upstream source that resolves to no
// discovered document) from g.docMeta.
func (g *Graph) indexDocuments() {
	g.docByID = make(map[string]uint32, len(g.docMeta))
	g.docByLevel = make(map[string][]uint32, len(g.docMeta))
	g.ignoreStatusDirs = make(map[string]bool, len(g.docMeta))
	g.docErrors = nil
	// Build document-id → document index, level → documents, and the
	// ignoreStatusDirs opt-out set. Directory keys are the cleaned document
	// paths, so boundary inference, `upstream.sources` resolution and directory
	// lookups all agree regardless of how the root argument was spelled.
	knownDocs := make(map[string]struct{}, len(g.docMeta))
	for i := range g.docMeta {
		knownDocs[g.docMeta[i].dir] = struct{}{}
	}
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
		if meta.level != "" {
			g.docByLevel[meta.level] = append(g.docByLevel[meta.level], idx)
		}
		if meta.ignoreStatus {
			g.ignoreStatusDirs[dir] = true
		}

		// An `upstream.sources` entry that resolves to no discovered document
		// is almost always a typo, and it silently changes the inferred
		// V-model boundaries. Report it; it stays a WARNING so submodule
		// setups and partially-present upstreams keep working.
		for _, src := range meta.upstream {
			resolved := model.ResolveUpstreamSource(dir, src)
			if _, ok := knownDocs[resolved]; ok {
				continue
			}
			g.docErrors = append(g.docErrors, CheckResult{
				Level:   LevelWarning,
				Code:    CodeDanglingUpstream,
				File:    filepath.Join(dir, "schema.yaml"),
				Message: fmt.Sprintf("upstream source %q does not resolve to a discovered document (%s)", src, resolved),
			})
		}
	}
}

// firstDocID returns the declared document-id of the first of the given
// documents, or that document's directory path when it declares none.
func (g *Graph) firstDocID(docs []uint32) string {
	for _, idx := range docs {
		if id := g.docMeta[idx].documentID; id != "" {
			return id
		}
	}
	if len(docs) == 0 {
		return ""
	}
	return g.docMeta[docs[0]].dir
}

// inferBoundaries returns two maps describing the V-model topology:
//   - rootDirs: directories that are at the top (have no upstream sources,
//     or are declared external).
//   - leafDirs: directories that are at the bottom (are not referenced as
//     upstream sources by any other document).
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
			Level:        meta.level,
			IDPrefix:     meta.idPrefix,
			IgnoreStatus: meta.ignoreStatus,
			External:     meta.external,
		}
		if meta.upstream != nil {
			xr.Upstream = &model.TraceUpstream{Sources: meta.upstream}
		}
		docs[i] = model.Document{Path: meta.dir, XReqmd: xr}
	}
	return docs
}

// resolveCoverageSource resolves a coverage-expectation token (a document-id or
// a level name) to the set of documents that satisfy it. Returns nil/empty
// when nothing matches.
func (g *Graph) resolveCoverageSource(from string) []uint32 {
	if idx, ok := g.docByID[from]; ok {
		return []uint32{idx}
	}
	if docs, ok := g.docByLevel[from]; ok {
		// Return the map's slice directly. Callers only read it (len/range),
		// and the map is not mutated after build.
		return docs
	}
	return nil
}

// CheckResults runs all Pass 2 validation checks and returns the combined results.
// Checks performed:
//   - Broken reference (WARNING): trace target not found; also includes
//     duplicate ID and ambiguous reference errors collected during edge creation.
//   - Circular dependency (ERROR): cycles detected via DFS.
//   - Requires-trace-from coverage (WARNING): for each requirement that
//     declares `requires-trace-from`, verifies that at least one requirement
//     from each expected source (document-id or level) traces to it.
//   - Generic untraced / no-downstream (WARNING) — fallback for requirements
//     that do NOT declare `requires-trace-from`: the boundary inference
//     still applies so a single requirement stays clean when its document
//     is at the top or bottom of the V-model.
//   - Disposition without reason (WARNING).
//   - Mandatory disposition (ERROR).
//   - Version pin (ERROR): outdated (`V > N`) and predated (`V < N`) version
//     pins on trace references. Suppress per-node with
//     `reqmd-suppress: [version-pin]`. Code: "version-pin", Direction:
//     "outdated" or "predated".
//   - ID prefix (ERROR).
func (g *Graph) CheckResults() []CheckResult {
	// Boundaries are shared by the coverage check and every caller that reads
	// them afterwards; compute them once, before the concurrent fan-out.
	g.ensureBoundaries()

	// The check groups are independent, so they run concurrently into fixed
	// slots: concatenating the slots afterwards keeps the output order exactly
	// as it was when the checks ran serially, while the groups share the time.
	// The verdict group stays on one goroutine because its three checks share
	// the evidence and severity caches.
	const nSlots = 8
	var slots [nSlots][]CheckResult
	var wg sync.WaitGroup

	wg.Go(func() { slots[0] = g.graphBuildFindings() })
	wg.Go(func() { slots[1] = g.checkCircular() })
	wg.Go(func() { slots[2] = g.checkRequiresTraceFromCoverage(g.cachedRootDirs, g.cachedLeafDirs) })
	wg.Go(func() {
		slots[3] = append(g.checkDispositionReason(), g.checkMandatoryDisposition()...)
	})
	wg.Go(func() { slots[4] = g.checkVersionPins() })
	wg.Go(func() { slots[5] = g.checkIDPrefixes() })
	wg.Go(func() {
		res := g.checkMissingVerdict()
		res = append(res, g.checkFailingVerdict()...)
		slots[6] = append(res, g.checkVerdicts()...)
	})
	wg.Go(func() { slots[7] = g.checkDisjointAttribute() })
	wg.Wait()

	var results []CheckResult
	for _, slot := range slots {
		sortCheckResults(slot)
		results = append(results, slot...)
	}
	return results
}

func (g *Graph) graphBuildFindings() []CheckResult {
	results := make([]CheckResult, 0, len(g.docErrors)+len(g.duplicateIDs)+len(g.dangling))
	results = append(results, g.docErrors...)
	results = append(results, g.duplicateIDs...)
	for _, d := range g.dangling {
		if slot, ok := g.lookup(d.ReqID); ok && g.suppressed(slot, CodeBrokenRef) {
			continue
		}
		results = append(results, d)
	}
	return results
}

// sortCheckResults orders findings deterministically. Every check walks Go
// maps, whose iteration order is randomized, so a slot's findings must be
// sorted before they are concatenated.
func sortCheckResults(results []CheckResult) {
	sort.Slice(results, func(i, j int) bool {
		a, b := results[i], results[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.ReqID != b.ReqID {
			return a.ReqID < b.ReqID
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.Message < b.Message
	})
}

func (g *Graph) checkCircular() []CheckResult {
	var results []CheckResult
	visited := make([]bool, len(g.nodes))
	onStack := make([]bool, len(g.nodes))

	var dfs func(slot uint32)
	dfs = func(slot uint32) {
		if g.suppressed(slot, CodeCircular) {
			visited[slot] = true // mark visited so we don't re-process
			return
		}
		visited[slot] = true
		onStack[slot] = true
		targets, _ := g.edges.outs(slot)
		for _, target := range targets {
			if !visited[target] {
				dfs(target)
			} else if onStack[target] {
				results = append(results, CheckResult{
					File:    g.fileOf(slot),
					ReqID:   g.ids.str(slot),
					Level:   LevelError,
					Code:    CodeCircular,
					Message: fmt.Sprintf("circular dependency: chain involves %q", g.ids.str(target)),
				})
			}
		}
		onStack[slot] = false
	}

	// Start the walk in document order (slot order), not map order: the first
	// node that enters a cycle decides which member the finding names, so map
	// iteration order would make the message vary between runs.
	for slot := range g.nodes {
		if !visited[slot] {
			dfs(uint32(slot))
		}
	}
	return results
}

// ensureBoundaries computes the V-model boundaries when CheckResults has not
// run yet, so analysis callers get the same boundary inference.
func (g *Graph) ensureBoundaries() {
	if g.cachedRootDirs != nil && g.cachedLeafDirs != nil {
		return
	}
	g.cachedRootDirs, g.cachedLeafDirs = g.inferBoundaries()
}

func (g *Graph) coverageState(slot uint32) NodeCoverage {
	if g.suppressed(slot, "requires-trace-from-coverage") {
		return NodeCoverage{State: CoverageNotRequired}
	}
	if g.rtfLists[g.nodes[slot].rtfIdx] != nil {
		return g.explicitCoverage(slot)
	}
	return g.genericCoverage(slot)
}

func (g *Graph) explicitCoverage(slot uint32) NodeCoverage {
	rtf := g.rtfLists[g.nodes[slot].rtfIdx]
	// Empty `requires-trace-from: []` is an explicit opt-out.
	if len(rtf) == 0 {
		return NodeCoverage{State: CoverageNotRequired}
	}
	cov := NodeCoverage{State: CoverageCovered}
	for _, from := range rtf {
		dirs := g.resolveCoverageSource(from)
		if len(dirs) == 0 {
			cov.State = CoverageUnresolved
			cov.Misses = append(cov.Misses, CoverageMiss{From: from, Unknown: true})
			continue
		}
		covered, drafts := g.inboundFrom(slot, dirs)
		cov.Drafts += drafts
		if covered {
			continue
		}
		if cov.State != CoverageUnresolved {
			cov.State = CoverageMissing
		}
		cov.Misses = append(cov.Misses, CoverageMiss{From: from})
	}
	return cov
}

func (g *Graph) inboundFrom(slot uint32, docs []uint32) (covered bool, drafts int) {
	for _, src := range g.edges.ins(slot) {
		inboundID := g.ids.str(src)
		// A filtered-out inbound cannot satisfy coverage for a filtered-in
		// requirement.
		if !g.inFilter(inboundID) {
			continue
		}
		// A draft inbound does not satisfy coverage; it is counted so the
		// finding can explain the shortfall.
		if !g.isCoverageProvider(src) {
			drafts++
			continue
		}
		if slices.Contains(docs, g.nodes[src].docIdx) {
			return true, drafts
		}
	}
	return false, drafts
}

func (g *Graph) genericCoverage(slot uint32) NodeCoverage {
	if g.hasFilteredInbound(slot) {
		return NodeCoverage{State: CoverageCovered}
	}
	dir := g.docMeta[g.nodes[slot].docIdx].dir
	g.ensureBoundaries()
	if g.cachedRootDirs[dir] || g.cachedLeafDirs[dir] || g.hasFlag(slot, flagIsChild) ||
		g.suppressed(slot, "untraced") {
		return NodeCoverage{State: CoverageNotRequired}
	}
	return NodeCoverage{State: CoverageMissing}
}

func (g *Graph) checkRequiresTraceFromCoverage(rootDirs, leafDirs map[string]bool) []CheckResult {
	var results []CheckResult

	for slot := range g.nodes {
		s := uint32(slot)
		reqID, file := g.ids.str(s), g.fileOf(s)
		// Filter guard: only check requirements in the active filter set.
		if !g.inFilter(reqID) {
			continue
		}
		// Case 1: explicit `requires-trace-from` declared (nil = not set; non-nil = set)
		if g.rtfLists[g.nodes[s].rtfIdx] != nil {
			cov := g.coverageState(s)
			for _, miss := range cov.Misses {
				if miss.Unknown {
					results = append(results, CheckResult{
						Level:   LevelWarning,
						Code:    CodeUnknownCoverageSource,
						ReqID:   reqID,
						File:    file,
						Message: fmt.Sprintf("unknown coverage source: %q", miss.From),
					})
					continue
				}
				msg := fmt.Sprintf("no upstream trace: no approved requirement from %q traces to this item", miss.From)
				if cov.Drafts > 0 {
					msg += fmt.Sprintf(" (%d draft downstreams ignored)", cov.Drafts)
				}
				results = append(results, CheckResult{
					Level:   LevelWarning,
					Code:    CodeMissingCoverage,
					ReqID:   reqID,
					File:    file,
					Message: msg,
				})
			}
			continue
		}

		// Case 2: `requires-trace-from` not declared — fall back to generic
		// boundary-aware untraced and no-downstream checks.
		dir := g.docMeta[g.nodes[s].docIdx].dir
		isRoot := rootDirs[dir]
		isLeaf := leafDirs[dir]

		// Untraced: no inbound edges from the active view, not at root
		// boundary, not a child req. Filter-aware: when a filter is active,
		// only inbounds that also match the filter count — a filtered-out
		// requirement cannot act as a coverage provider (RFC §3.2), so a
		// node whose only inbounds are filtered out is untraced in view.
		// A leaf document sits at the bottom of the V: nothing traces *to* a test
		// specification, so the missing-inbound check cannot apply there.
		if g.suppressed(s, "untraced") {
			// skip — per-requirement opt-out
		} else if !g.hasFilteredInbound(s) && !isRoot && !isLeaf && !g.hasFlag(s, flagIsChild) {
			results = append(results, CheckResult{
				Level:   LevelWarning,
				Code:    CodeUntraced,
				ReqID:   reqID,
				File:    file,
				Message: "untraced: no downstream reference",
			})
		}

		// No upstream reference: nothing above this requirement. Exempt at a
		// root boundary — a document at the top of the V-model has no upstream
		// to trace to, so demanding an outbound edge there is unactionable noise
		// (an external standard can never acquire one). Filter-aware: only
		// outbound edges to the active view count.
		if !g.suppressed(s, CodeNoDownstream) {
			if !g.hasFilteredOutbound(s) && !isRoot {
				results = append(results, CheckResult{
					Level:   LevelWarning,
					Code:    CodeNoDownstream,
					ReqID:   reqID,
					File:    file,
					Message: "no upstream reference",
				})
			}
		}
	}
	return results
}

func (g *Graph) hasFilteredInbound(slot uint32) bool {
	sources := g.edges.ins(slot)
	if g.filter == nil {
		return len(sources) > 0
	}
	return slices.ContainsFunc(sources, func(src uint32) bool { return g.inFilter(g.ids.str(src)) })
}

func (g *Graph) hasFilteredOutbound(slot uint32) bool {
	targets, _ := g.edges.outs(slot)
	if g.filter == nil {
		return len(targets) > 0
	}
	return slices.ContainsFunc(targets, func(dst uint32) bool { return g.inFilter(g.ids.str(dst)) })
}

func (g *Graph) checkDispositionReason() []CheckResult {
	var results []CheckResult
	for slot := range g.nodes {
		s := uint32(slot)
		reqID := g.ids.str(s)
		if !g.inFilter(reqID) {
			continue
		}
		if g.suppressed(s, model.AttrDispositionReason) {
			continue
		}
		disposition := g.disposition(s)
		if disposition == "" || disposition == "implemented" {
			continue
		}
		if g.hasFlag(s, flagHasDispositionReason) {
			continue
		}
		results = append(results, CheckResult{
			Level:   LevelWarning,
			Code:    CodeDispositionReason,
			ReqID:   reqID,
			File:    g.fileOf(s),
			Message: fmt.Sprintf("disposition without reason for %q", disposition),
		})
	}
	return results
}

func (g *Graph) checkMandatoryDisposition() []CheckResult {
	var results []CheckResult
	for slot := range g.nodes {
		s := uint32(slot)
		reqID := g.ids.str(s)
		if !g.inFilter(reqID) {
			continue
		}
		if g.suppressed(s, "mandatory-disposition") {
			continue
		}
		if !g.hasFlag(s, flagMandatoryDisposition) {
			continue
		}
		if g.disposition(s) == "" {
			results = append(results, CheckResult{
				Level:   LevelError,
				Code:    CodeMandatoryDisposition,
				ReqID:   reqID,
				File:    g.fileOf(s),
				Message: "disposition is required (mandatory-disposition is set)",
			})
		}
	}
	return results
}

func (g *Graph) checkIDPrefixes() []CheckResult {
	var results []CheckResult

	prefixOwner := make(map[string]uint32, len(g.docMeta)) // prefix → first owning document
	for i := range g.docMeta {
		prefix := g.docMeta[i].idPrefix
		if prefix == "" {
			continue
		}
		if _, taken := prefixOwner[prefix]; !taken {
			prefixOwner[prefix] = uint32(i)
		}
	}

	collisionReported := make([]bool, len(g.docMeta))
	// check validates one declaration: the node it resolves to, and the
	// document that declares it (a duplicate is declared by another document
	// whose prefix is what its ID is measured against).
	check := func(slot, declDoc uint32) {
		reqID, file := g.ids.str(slot), g.fileOf(slot)
		if !g.inFilter(reqID) {
			return
		}
		if g.suppressed(slot, CodeIDPrefix) {
			return
		}
		prefix := g.docMeta[declDoc].idPrefix
		if prefix == "" {
			return
		}
		dir := g.docMeta[declDoc].dir

		// Check: the prefix must not be claimed by another document. One
		// finding per document is enough to fix it; repeating it for every
		// requirement in the directory is noise.
		owner := ""
		if idx, ok := prefixOwner[prefix]; ok {
			owner = g.docMeta[idx].dir
		}
		if owner != dir && !collisionReported[declDoc] {
			collisionReported[declDoc] = true
			results = append(results, CheckResult{
				Level:   LevelError,
				Code:    CodeIDPrefix,
				ReqID:   reqID,
				File:    file,
				Message: fmt.Sprintf("prefix %q already used by %s (collision)", prefix, owner),
			})
		}

		// Check: ID must start with the declared prefix
		if !strings.HasPrefix(reqID, prefix) {
			results = append(results, CheckResult{
				Level:   LevelError,
				Code:    CodeIDPrefix,
				ReqID:   reqID,
				File:    file,
				Message: fmt.Sprintf("ID %q does not start with declared prefix %q", reqID, prefix),
			})
		}
	}
	for slot := range g.nodes {
		check(uint32(slot), g.nodes[slot].docIdx)
	}
	// A duplicate declaration is checked once more, against the winning node
	// and its own document's prefix, exactly as the per-declaration walk did.
	for _, alias := range g.aliases {
		check(alias.slot, alias.doc)
	}
	return results
}

// DemoteOutdatedVersionPins turns "outdated" version-pin findings into
// WARNINGs, leaving "predated" findings at ERROR: a predated pin claims a
// version the upstream does not have, which is a data-integrity error rather
// than a re-verification reminder. Shared by the check command and the
// resident workspace so `--relaxed-versions` means one thing.
func DemoteOutdatedVersionPins(checks []CheckResult) {
	for i := range checks {
		c := &checks[i]
		if c.Code == CodeVersionPin && c.Direction == DirOutdated && c.Level == LevelError {
			c.Level = LevelWarning
		}
	}
}

func (g *Graph) pinStatus(slot uint32, targetID string, pin int, pinned bool) (direction string, ok bool) {
	if g.suppressed(slot, CodeVersionPin) {
		return "", false
	}
	target, found := g.lookup(targetID)
	if !found || g.hasFlag(target, flagExternal) {
		return "", false
	}
	if g.nodes[target].version == 0 || !pinned {
		return "", false
	}
	current := int(g.nodes[target].version)
	if pin == current {
		return "", false
	}
	if pin < current {
		return DirOutdated, true
	}
	return DirPredated, true
}

func (g *Graph) checkVersionPins() []CheckResult {
	var results []CheckResult
	// Walk the node slots and their edges directly and sort only what was
	// found: sorting all requirement IDs up front cost O(N log N) on every run,
	// even when no pin is outdated.
	for slot := range g.nodes {
		s := uint32(slot)
		reqID, file := g.ids.str(s), g.fileOf(s)
		if !g.inFilter(reqID) {
			continue
		}
		targets, meta := g.edges.outs(s)
		for j := range meta {
			edge := meta[j]
			// Parent edges carry no pin, and only the last pinned occurrence of
			// a repeated target is compared (see lastPinnedEdgeIndex).
			if !edge.isTrace() || edge.flags&edgePinned == 0 ||
				lastPinnedEdgeIndex(targets, meta, targets[j]) != j {
				continue
			}
			targetID, pin := g.ids.str(targets[j]), int(edge.pin)
			direction, ok := g.pinStatus(s, targetID, pin, true)
			if !ok {
				continue
			}
			current := int(g.nodes[targets[j]].version)
			switch direction {
			case DirOutdated:
				results = append(results, CheckResult{
					Code:      CodeVersionPin,
					Direction: DirOutdated,
					Level:     LevelError,
					ReqID:     reqID,
					File:      file,
					Message:   fmt.Sprintf("outdated version pin: upstream %s is at v%d, this requirement still pins ~%d", targetID, current, pin),
				})
			case DirPredated:
				results = append(results, CheckResult{
					Code:      CodeVersionPin,
					Direction: DirPredated,
					Level:     LevelError,
					ReqID:     reqID,
					File:      file,
					Message:   fmt.Sprintf("predated version pin: upstream %s is at v%d, this requirement pins ~%d", targetID, current, pin),
				})
			}
		}
	}
	return results
}

func (g *Graph) measureGate(slot uint32) bool {
	if g.hasFlag(slot, flagIsResult) || !g.isMeasure(slot) {
		return false
	}
	return g.isCoverageProvider(slot) && g.expectsVerification(slot)
}

func (g *Graph) checkMissingVerdict() []CheckResult {
	// Short-circuit when no result nodes exist: the check is meaningful
	// only when results have been loaded.
	if !g.hasResultNodes() {
		return nil
	}
	var results []CheckResult
	for slot := range g.nodes {
		s := uint32(slot)
		reqID := g.ids.str(s)
		if !g.inFilter(reqID) {
			continue
		}
		if g.suppressed(s, CodeMissingVerdict) {
			continue
		}
		if !g.measureGate(s) {
			continue
		}
		_, all, drafts := g.measureEvidence(reqID)
		if len(all) > 0 {
			continue
		}
		msg := "missing verdict: no verification result or downstream test-case result covers this measure"
		if drafts > 0 {
			msg += fmt.Sprintf(" (%d draft downstreams ignored)", drafts)
		}
		results = append(results, CheckResult{
			Code:    CodeMissingVerdict,
			Level:   LevelWarning,
			ReqID:   reqID,
			File:    g.fileOf(s),
			Message: msg,
		})
	}
	return results
}

func (g *Graph) checkFailingVerdict() []CheckResult {
	// Mirrors checkMissingVerdict/checkVerdicts: without result nodes there
	// is nothing to roll up, so a plain check pass must not walk the tree.
	if !g.hasResultNodes() {
		return nil
	}
	var results []CheckResult
	for slot := range g.nodes {
		s := uint32(slot)
		reqID := g.ids.str(s)
		if !g.inFilter(reqID) {
			continue
		}
		if g.suppressed(s, CodeFailingVerdict) {
			continue
		}
		if !g.measureGate(s) {
			continue
		}
		if g.measureSeverity(reqID) != sevFail {
			continue
		}
		failures := g.failingEvidence(reqID)
		msg := "failing verdict: rolled-up verification result is fail"
		if len(failures) > 0 {
			parts := make([]string, 0, len(failures))
			for _, f := range failures {
				if f.Case != "" {
					parts = append(parts, fmt.Sprintf("%s (%s)", f.Case, f.File))
				} else {
					parts = append(parts, f.File)
				}
			}
			msg += ": " + strings.Join(parts, ", ")
		}
		results = append(results, CheckResult{
			Code:    CodeFailingVerdict,
			Level:   LevelError,
			ReqID:   reqID,
			File:    g.fileOf(s),
			Message: msg,
		})
	}
	return results
}

// hasResultNodes reports whether any synthesized result pseudo-requirement
// is present in the graph.
func (g *Graph) hasResultNodes() bool {
	return g.hasResults
}

func (g *Graph) isMeasure(slot uint32) bool {
	if g.hasFlag(slot, flagIsResult) {
		return false
	}
	return g.verify(slot) != ""
}

func (g *Graph) expectsVerification(slot uint32) bool {
	switch g.disposition(slot) {
	case "deferred", "rejected":
		return false
	}
	return true
}

// ---------------------------------------------------------------------------
// Evidence-set roll-up (strict aggregation)
// ---------------------------------------------------------------------------

// severity ranks verification outcomes for strict roll-up aggregation:
// any fail → fail, else inconclusive → inconclusive, else skipped →
// skipped, else pass; an empty evidence set has severity none.
type severity int

const (
	sevNone severity = iota
	sevPass
	sevSkipped
	sevInconclusive
	sevFail
)

// outcomeSeverity maps an outcome string onto the severity lattice.
func outcomeSeverity(outcome string) severity {
	switch outcome {
	case "pass":
		return sevPass
	case "skipped":
		return sevSkipped
	case "inconclusive":
		return sevInconclusive
	case "fail":
		return sevFail
	default:
		return sevNone
	}
}

// severityOutcome maps a severity back to its outcome string ("" for none).
func severityOutcome(s severity) string {
	switch s {
	case sevPass:
		return "pass"
	case sevSkipped:
		return "skipped"
	case sevInconclusive:
		return "inconclusive"
	case sevFail:
		return "fail"
	case sevNone:
		return ""
	}
	return ""
}

// EvidenceItem is one verification result contributing to a measure's
// evidence set: its case key ("" for direct, uncased results), outcome,
// source report file, and the synthesized test case's Markdown description
// (empty for direct results and authored test cases).
type EvidenceItem struct {
	Case        string
	Outcome     string
	File        string
	Description string
}

func (g *Graph) evidenceItem(slot uint32) EvidenceItem {
	it := EvidenceItem{Case: g.evidenceCase(slot), Outcome: g.outcome(slot), File: g.fileOf(slot)}
	targets, _ := g.edges.outs(slot)
	for _, dst := range targets {
		if strings.HasPrefix(g.ids.str(dst), "TC:") {
			it.Description = g.body(dst)
			break
		}
	}
	return it
}

func (g *Graph) evidenceCase(slot uint32) string {
	reqID := g.ids.str(slot)
	if i := strings.IndexByte(reqID, '#'); i >= 0 {
		return reqID[i+1:]
	}
	targets, _ := g.edges.outs(slot)
	for _, dst := range targets {
		if g.hasFlag(dst, flagSynthetic) && strings.HasPrefix(g.ids.str(dst), "TC:") {
			return strings.TrimPrefix(g.ids.str(dst), "TC:")
		}
	}
	return ""
}

// evidenceResult is the memoized outcome of measureEvidenceRec. draftIDs
// holds the in-filter draft intermediaries in the evidence closure; a draft is
// reachable through several paths in a diamond, so identity (not a counter) is
// what gets deduplicated on merge.
type evidenceResult struct {
	draftIDs []string
	items    []EvidenceItem
}

// measureEvidence gathers the evidence set of a requirement: its own
// attached results plus the results of approved, in-filter nodes in its
// inbound trace closure (downstream authored test cases and synthesized
// cases). Draft in-filter intermediaries are not contributors and are
// reported in the returned draft count. self holds the results attached
// directly to the requirement; items is the deduplicated union (by case
// key, keeping the higher severity).
//
// Subtree results are memoized on the graph (invalidated by SetFilter), so a
// diamond or chain over the same inbound closure is walked once per node
// instead of once per path — the pre-memoization version re-visited the whole
// closure for every requirement and was quadratic on deep chains. The
// returned slices are read-only.
func (g *Graph) measureEvidence(reqID string) (self, items []EvidenceItem, drafts int) {
	res, _ := g.measureEvidenceRec(reqID, make(map[string]bool, 8))
	self = g.ownEvidence(reqID)
	if len(res.items) > 1 {
		sort.Slice(res.items, func(i, j int) bool { return res.items[i].Case < res.items[j].Case })
	}
	return self, res.items, len(res.draftIDs)
}

func (g *Graph) ownEvidence(reqID string) []EvidenceItem {
	slot, ok := g.lookup(reqID)
	if !ok {
		return nil
	}
	var self []EvidenceItem
	for _, src := range g.edges.ins(slot) {
		if g.hasFlag(src, flagIsResult) {
			self = append(self, g.evidenceItem(src))
		}
	}
	return self
}

func (g *Graph) measureEvidenceRec(reqID string, visiting map[string]bool) (res evidenceResult, hitCycle bool) {
	if cached, ok := g.evidenceCache[reqID]; ok {
		return cached, false
	}
	if visiting[reqID] {
		return evidenceResult{}, true
	}
	slot, ok := g.lookup(reqID)
	if !ok {
		return evidenceResult{}, false
	}
	visiting[reqID] = true
	for _, src := range g.edges.ins(slot) {
		if g.hasFlag(src, flagIsResult) {
			res.items = append(res.items, g.evidenceItem(src))
			continue
		}
		inboundID := g.ids.str(src)
		if !g.inFilter(inboundID) {
			continue
		}
		if !g.isCoverageProvider(src) {
			res.draftIDs = append(res.draftIDs, inboundID)
			continue
		}
		child, childCycle := g.measureEvidenceRec(inboundID, visiting)
		hitCycle = hitCycle || childCycle
		res.items = append(res.items, child.items...)
		res.draftIDs = append(res.draftIDs, child.draftIDs...)
	}
	visiting[reqID] = false

	res.items = dedupeEvidence(res.items)
	res.draftIDs = dedupeStrings(res.draftIDs)
	if !hitCycle {
		if g.evidenceCache == nil {
			g.evidenceCache = make(map[string]evidenceResult)
		}
		g.evidenceCache[reqID] = res
	}
	return res, hitCycle
}

// dedupeEvidence keeps one item per case key, keeping the higher severity.
// Results are dominated by the "one item" case, so the map is only built
// when there is something to deduplicate.
func dedupeEvidence(items []EvidenceItem) []EvidenceItem {
	if len(items) < 2 {
		return items
	}
	idx := make(map[string]int, len(items))
	out := items[:0]
	for _, it := range items {
		if j, ok := idx[it.Case]; ok {
			if outcomeSeverity(it.Outcome) > outcomeSeverity(out[j].Outcome) {
				out[j] = it
			}
			continue
		}
		idx[it.Case] = len(out)
		out = append(out, it)
	}
	return out
}

// dedupeStrings returns the input without duplicates, preserving order. The
// returned slice aliases the input; draft lists are empty in the common case.
func dedupeStrings(in []string) []string {
	if len(in) < 2 {
		return in
	}
	seen := make(map[string]struct{}, len(in))
	out := in[:0]
	for _, s := range in {
		if _, dup := seen[s]; dup {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// failingEvidence returns the evidence items whose outcome is fail.
func (g *Graph) failingEvidence(reqID string) []EvidenceItem {
	_, items, _ := g.measureEvidence(reqID)
	var fails []EvidenceItem
	for _, it := range items {
		if it.Outcome == "fail" {
			fails = append(fails, it)
		}
	}
	return fails
}

func (g *Graph) severityOf(reqID string, visiting map[string]bool) severity {
	if g.sevCache == nil {
		g.sevCache = make(map[string]severity)
	}
	if s, ok := g.sevCache[reqID]; ok {
		return s
	}
	if visiting[reqID] {
		return sevNone // cycle guard; circular refs are already errors
	}
	visiting[reqID] = true
	best := sevNone
	if slot, ok := g.lookup(reqID); ok {
		for _, src := range g.edges.ins(slot) {
			if g.hasFlag(src, flagIsResult) {
				if s := outcomeSeverity(g.outcome(src)); s > best {
					best = s
				}
				continue
			}
			inboundID := g.ids.str(src)
			if !g.inFilter(inboundID) {
				continue
			}
			if !g.isCoverageProvider(src) {
				continue
			}
			if s := g.severityOf(inboundID, visiting); s > best {
				best = s
			}
		}
	}
	visiting[reqID] = false
	g.sevCache[reqID] = best
	return best
}

// measureSeverity returns the rolled-up severity of a measure's evidence
// set (sevNone when the set is empty).
func (g *Graph) measureSeverity(reqID string) severity {
	return g.severityOf(reqID, make(map[string]bool))
}

func (g *Graph) latestOutcomeFor(measureID string) (string, string, bool) {
	slot, ok := g.lookup(measureID)
	if !ok {
		return "", "", false
	}
	for _, src := range g.edges.ins(slot) {
		if g.hasFlag(src, flagIsResult) {
			return g.outcome(src), g.fileOf(src), true
		}
	}
	return "", "", false
}

func (g *Graph) checkVerdicts() []CheckResult {
	if !g.hasResultNodes() {
		return nil
	}
	var results []CheckResult
	for slot := range g.nodes {
		s := uint32(slot)
		reqID := g.ids.str(s)
		if !g.inFilter(reqID) {
			continue
		}
		if g.hasFlag(s, flagIsResult) || !g.isMeasure(s) || !g.expectsVerification(s) {
			continue
		}
		nv, ok := g.rollupVerdict(reqID)
		if !ok {
			continue
		}
		results = append(results, CheckResult{
			Code:    CodeVerdict,
			Level:   LevelInfo,
			Outcome: nv.Outcome,
			ReqID:   reqID,
			File:    nv.Source,
			Message: fmt.Sprintf("verified: %s", nv.Outcome),
		})
	}
	return results
}

// MeasureOutcome returns the latest verification outcome for a measure
// (pass, fail, skipped, inconclusive) and whether a result exists. Returns
// ("", false) if the measure has no result or is not a measure.
func (g *Graph) MeasureOutcome(measureID string) (string, string, bool) {
	return g.latestOutcomeFor(measureID)
}

// NodeVerdict is the rolled-up verdict and a representative result source
// file for a single node, resolved by the graph. It feeds exporters and
// reporters; Outcome is the strict roll-up over the node's evidence set
// (own attached results plus approved downstream test cases), and Evidence
// lists the deduplicated items that make up that set (case, outcome, file,
// description).
type NodeVerdict struct {
	Outcome  string
	Source   string // representative result source file ("" when none)
	Evidence []EvidenceItem
}

// rollupVerdict computes the strict verdict roll-up for a node from its
// evidence set: the highest-severity outcome plus a representative source
// file (the node's own attached result when present, else the file of the
// highest-severity downstream item). ok is false when the evidence set is
// empty. Shared by checkVerdicts and MeasureVerdicts so the roll-up rule
// lives in one place.
func (g *Graph) rollupVerdict(reqID string) (NodeVerdict, bool) {
	self, items, _ := g.measureEvidence(reqID)
	if len(items) == 0 {
		return NodeVerdict{}, false
	}
	sev := sevNone
	file := ""
	for _, it := range items {
		if s := outcomeSeverity(it.Outcome); s > sev {
			sev = s
			file = it.File
		}
	}
	if len(self) > 0 {
		file = self[0].File
	}
	return NodeVerdict{Outcome: severityOutcome(sev), Source: file, Evidence: items}, true
}

func (g *Graph) MeasureVerdicts() map[string]NodeVerdict {
	if !g.hasResultNodes() {
		return nil
	}
	out := make(map[string]NodeVerdict)
	for slot := range g.nodes {
		s := uint32(slot)
		if g.hasFlag(s, flagIsResult) || g.hasFlag(s, flagSynthetic) {
			continue
		}
		reqID := g.ids.str(s)
		nv, ok := g.rollupVerdict(reqID)
		if !ok {
			continue
		}
		out[reqID] = nv
	}
	return out
}

// HasResults reports whether the graph contains any synthesized result
// pseudo-requirements (i.e. `--results` was supplied).
func (g *Graph) HasResults() bool {
	return g.hasResultNodes()
}

// RootDirs returns the document directory paths at the top of the V-model
// (no upstream sources declared, or external), sorted. Uses the cached
// boundaries from CheckResults; returns empty if CheckResults has not been
// called.
func (g *Graph) RootDirs() []string {
	return sortedKeys(g.cachedRootDirs)
}

// LeafDirs returns a sorted slice of document directory paths that are at
// the bottom of the V-model (not referenced as upstream sources by any
// other document).
// Uses the cached boundaries from CheckResults; returns empty if CheckResults
// has not been called.
func (g *Graph) LeafDirs() []string {
	return sortedKeys(g.cachedLeafDirs)
}

// sortedKeys returns the keys of a string-keyed map in sorted order.
// Map iteration order is randomized in Go, so any code path that turns a
// map into an ordered result (findings, listings) must sort to stay
// deterministic.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---------------------------------------------------------------------------
// Query / inspection methods on *Graph
// ---------------------------------------------------------------------------

// NodeCount returns the number of requirement nodes in the graph.
func (g *Graph) NodeCount() int {
	return len(g.nodes)
}

func (g *Graph) UpstreamNeighbors(id string) []string {
	if slot, ok := g.lookup(id); ok {
		return g.outIDs(slot)
	}
	return nil
}

func (g *Graph) DownstreamNeighbors(id string) []string {
	if slot, ok := g.lookup(id); ok {
		return g.inIDs(slot)
	}
	return nil
}

func (g *Graph) ResolveTraceRef(ref string) (id string, ok bool) {
	bare, _, _ := model.StripPin(ref)

	if prefix, idPart, found := strings.Cut(bare, "/"); found {
		if _, ok := g.lookupPrefix(prefix, idPart); !ok {
			return "", false
		}
		return idPart, true
	}

	if _, ok := g.lookup(bare); !ok {
		return "", false
	}
	return bare, true
}

// Documents returns the document slice the graph was built from, in the
// order given to New. Exports and reporters use it to look up authored
// metadata (attributes, titles) that the cached node view does not carry.
// It returns nil for a graph built with BuildOptions.KeepModel false.
func (g *Graph) Documents() []model.Document {
	return g.docs
}

// suppressed reports whether the node opts out of the named check. The list is
// the one authored in the reqmd block and holds a handful of names at most, so
// a scan beats the per-node map it replaces.
func (g *Graph) suppressed(slot uint32, check string) bool {
	return slices.Contains(g.suppressions[g.nodes[slot].supIdx], check)
}

// sourceRefs returns slot's source-form trace refs, in declaration order (nil
// unless BuildOptions.KeepSourceRefs). Unlike the per-edge refs they include
// the refs that did not resolve, which link health reporting needs.
func (g *Graph) sourceRefs(slot uint32) []string {
	if int(slot) < len(g.srcRefs) {
		return g.srcRefs[slot]
	}
	return nil
}

// body returns slot's Markdown body (empty unless a model build kept it).
func (g *Graph) body(slot uint32) string {
	if int(slot) < len(g.bodies) {
		return g.bodies[slot]
	}
	return ""
}

// effectiveStatus returns the built-in status value, falling back to
// model.StatusDefault ("approved") when no status attr is declared.
func (g *Graph) effectiveStatus(slot uint32) string {
	if s := g.status(slot); s != "" {
		return s
	}
	return model.StatusDefault
}

func (g *Graph) RepinDeltas(promoteUnpinned bool) []RepinDelta {
	if !g.keepSourceRefs {
		// Without the source-form refs there is no text to rewrite; only New
		// retains them.
		return nil
	}
	var deltas []RepinDelta
	for slot := range g.nodes {
		s := uint32(slot)
		if g.hasFlag(s, flagSynthetic) || g.hasFlag(s, flagIsResult) {
			continue
		}
		reqID, file := g.ids.str(s), g.fileOf(s)
		targets, meta, refs := g.edges.outEdges(s)
		for j := range meta {
			edge := meta[j]
			if !edge.isTrace() {
				continue
			}
			if edge.flags&edgePinned != 0 && lastPinnedEdgeIndex(targets, meta, targets[j]) != j {
				continue
			}
			dst := targets[j]
			targetID, originalRef := g.ids.str(dst), refs[j]
			pin, pinned := int(edge.pin), edge.flags&edgePinned != 0

			// Unpinned promote path: opt-in only, and never for a target the same
			// requirement also pins — that occurrence is handled by the pinned path.
			if !pinned {
				if !promoteUnpinned || hasPinnedEdge(targets, meta, dst) {
					continue
				}
				if g.hasFlag(dst, flagExternal) || g.nodes[dst].version == 0 {
					continue
				}
				if g.suppressed(s, CodeVersionPin) {
					continue
				}
				current := int(g.nodes[dst].version)
				deltas = append(deltas, RepinDelta{
					Kind:       "unpinned",
					ReqID:      reqID,
					File:       file,
					TargetID:   targetID,
					SourceRef:  originalRef,
					NewPin:     current,
					NewVersion: current,
				})
				continue
			}

			// Pinned path: use the shared pinStatus predicate so the
			// skip rules and direction logic stay in sync with
			// checkVersionPins.
			direction, ok := g.pinStatus(s, targetID, pin, true)
			if !ok {
				continue
			}
			current := int(g.nodes[dst].version)
			deltas = append(deltas, RepinDelta{
				Kind:       direction,
				ReqID:      reqID,
				File:       file,
				TargetID:   targetID,
				SourceRef:  originalRef,
				OldPin:     pin,
				NewPin:     current,
				NewVersion: current,
			})
		}
	}
	sort.Slice(deltas, func(i, j int) bool {
		if deltas[i].File != deltas[j].File {
			return deltas[i].File < deltas[j].File
		}
		if deltas[i].ReqID != deltas[j].ReqID {
			return deltas[i].ReqID < deltas[j].ReqID
		}
		return deltas[i].SourceRef < deltas[j].SourceRef
	})
	return deltas
}

func (g *Graph) isCoverageProvider(slot uint32) bool {
	if g.ignoreStatusDirs[g.dirOf(slot)] {
		return true
	}
	return strings.EqualFold(g.effectiveStatus(slot), model.StatusApproved)
}

func (g *Graph) checkDisjointAttribute() []CheckResult {
	if len(g.disjointAttrs) == 0 {
		return nil
	}
	// The attribute values are projected into the disjoint table (see
	// projectDisjoint), so the check needs no per-run lookup. An absent value
	// means "applies to all" (exempt).
	var results []CheckResult
	for slot := range g.nodes {
		s := uint32(slot)
		if g.hasFlag(s, flagIsResult) {
			continue
		}
		reqID := g.ids.str(s)
		if !g.inFilter(reqID) {
			continue
		}
		if g.suppressed(s, CodeDisjointAttribute) {
			continue
		}
		srcVals := g.disjoints[g.nodes[s].disjointIdx]
		targets, _ := g.edges.outs(s)
		for _, dst := range targets {
			if g.hasFlag(dst, flagIsResult) {
				continue
			}
			tgtVals := g.disjoints[g.nodes[dst].disjointIdx]
			for _, attr := range g.disjointAttrs {
				src := srcVals[attr]
				tgt := tgtVals[attr]
				// Empty/absent = "applies to all" → exempt.
				if len(src) == 0 || len(tgt) == 0 {
					continue
				}
				if !intersects(src, tgt) {
					results = append(results, CheckResult{
						Code:    CodeDisjointAttribute,
						Level:   LevelError,
						ReqID:   reqID,
						File:    g.fileOf(s),
						Message: fmt.Sprintf("disjoint-attribute: traces to %s (%s: %v) but %s's %s %v has no overlap — no valid configuration includes both", g.ids.str(dst), attr, tgt, reqID, attr, src),
					})
				}
			}
		}
	}
	return results
}

// intersects reports whether two string slices have at least one element
// in common. Both slices are assumed non-empty.
func intersects(a, b []string) bool {
	set := make(map[string]struct{}, len(a))
	for _, s := range a {
		set[s] = struct{}{}
	}
	for _, s := range b {
		if _, ok := set[s]; ok {
			return true
		}
	}
	return false
}

// CollectDisjointAttrs merges disjoint-check attribute names from CLI flags
// and x-reqmd.disjoint-check schema declarations into a sorted,
// deduplicated slice. Returns nil when nothing is configured.
func CollectDisjointAttrs(docs []model.Document, cliFlags []string) []string {
	seen := make(map[string]struct{})
	for _, attr := range cliFlags {
		if attr != "" {
			seen[attr] = struct{}{}
		}
	}
	for _, doc := range docs {
		if doc.XReqmd != nil {
			for _, attr := range doc.XReqmd.DisjointCheck {
				if attr != "" {
					seen[attr] = struct{}{}
				}
			}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	out := make([]string, 0, len(seen))
	for attr := range seen {
		out = append(out, attr)
	}
	sort.Strings(out)
	return out
}
