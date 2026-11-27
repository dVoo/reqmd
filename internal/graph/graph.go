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
}

// outEdge is one resolved trace reference of a CachedNode, aligned with that
// node's Outbound entries: edges[i] belongs to Outbound[i].
type outEdge struct {
	Ref    string // source-form ref; retained only with BuildOptions.KeepSourceRefs
	Pin    int
	Pinned bool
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
	req  *model.Node
	slot uint32 // the winning node that every lookup resolves to
	doc  uint32 // the document that declares the duplicate
}

// CachedNode is an in-memory typed representation of a requirement node,
// populated once at graph creation. All check methods iterate this cache.
// Nodes live in the dense Graph.nodes slice; a slot is stable for the
// lifetime of the graph, so a *CachedNode never dangles.
type CachedNode struct {
	edges                []outEdge
	disjoint             map[string][]string
	Refs                 []string
	Outbound             []string
	Inbound              []string
	Suppressions         []string
	RequiresTraceFrom    []string
	File                 string
	Dir                  string
	Disposition          string
	DispositionReason    string
	Verify               string
	Outcome              string
	Body                 string
	IDPrefix             string
	Status               string
	ReqID                string
	docIdx               uint32
	Version              int
	MandatoryDisposition bool
	External             bool
	IsResult             bool
	IsChild              bool
	// Synthetic marks nodes that come from a synthetic document (produced
	// by internal/verify), not from authored Markdown on disk. Synthetic
	// nodes have no schema, no ID prefix, and no source file that tooling
	// may rewrite in place (repin skips them). RESULT: pseudo-requirements
	// are synthetic; future synthesized test-case nodes will be too.
	Synthetic bool
}

// Graph wraps a dense node slice with the indexes the Pass 2 checks need. It
// is built once from parsed documents and queried by the check methods.
type Graph struct {
	filter           map[string]struct{}
	ignoreStatusDirs map[string]bool
	docByID          map[string]uint32   // document-id → docMeta index
	docByLevel       map[string][]uint32 // level → docMeta indices
	idToIdx          map[string]uint32   // requirement ID → node slot
	// ambiguousIDs lists the documents claiming each requirement ID. It stays
	// nil: a second claim on an ID is a duplicate-id error and its node is
	// dropped, so an ID always belongs to exactly one document.
	ambiguousIDs   map[string][]uint32
	sevCache       map[string]severity
	evidenceCache  map[string]evidenceResult
	cachedLeafDirs map[string]bool
	cachedRootDirs map[string]bool
	aliases        []dupAlias       // duplicate declarations; nil in a clean tree
	docs           []model.Document // nil unless BuildOptions.KeepModel
	reqsFlat       []*model.Node    // slot-aligned with nodes; nil unless KeepModel
	nodes          []CachedNode
	docMeta        []docMeta
	disjointAttrs  []string
	dangling       []CheckResult
	docErrors      []CheckResult // document-level findings (no owning requirement)
	duplicateIDs   []CheckResult
	hasResults     bool
	keepModel      bool
	keepSourceRefs bool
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
}

// SetDisjointAttrs enables the disjoint-attribute check for the named
// array-typed attributes. Empty or nil disables it.
//
// On a graph built without BuildOptions.KeepModel the parsed attributes are
// gone, so only the attributes passed as BuildOptions.DisjointAttrs have
// values: any other name compares as absent, which the check treats as
// "applies to all" (exempt).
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
// parsed requirements onto the nodes. It is a no-op without the model, whose
// values were projected at build time.
func (g *Graph) projectDisjoint() {
	if g.reqsFlat == nil {
		return
	}
	for i := range g.nodes {
		g.nodes[i].disjoint = disjointValues(g.reqsFlat[i], g.disjointAttrs)
	}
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
// It creates one CachedNode per requirement and populates Inbound/Outbound
// adjacency from trace attributes. Broken trace references (target ID not
// found in any document) are collected as WARNING results. It retains the
// parsed model and the source-form trace refs, which the export, repin and
// resident-workspace paths need; the check path uses NewWithOptions.
//
// Trace reference resolution:
//   - "doc-id/ID" — prefix is resolved as a document-id first, falling back
//     to a directory path if no matching document-id is found.
//   - "ID" — resolved against the global ID map; emits an ERROR ambiguity
//     warning if the ID exists in multiple documents.
func New(docs []model.Document) (*Graph, error) {
	return NewWithOptions(docs, BuildOptions{KeepModel: true, KeepSourceRefs: true})
}

// NewWithOptions builds the graph and retains only what opts asks for. It
// always produces the same findings as a full build; only Documents(),
// RepinDeltas and Patch need the retained parts.
func NewWithOptions(docs []model.Document, opts BuildOptions) (*Graph, error) {
	// Size the node slice for every declared requirement up front. Duplicate
	// IDs are dropped (see addNode), so the final length never exceeds this
	// capacity: the backing array is allocated once and &g.nodes[i] stays valid
	// for the lifetime of the graph, including through Patch.
	totalReqs := 0
	for i := range docs {
		totalReqs += len(docs[i].Requirements())
	}

	g := &Graph{
		keepModel:        opts.KeepModel,
		keepSourceRefs:   opts.KeepSourceRefs,
		disjointAttrs:    opts.DisjointAttrs,
		nodes:            make([]CachedNode, 0, totalReqs),
		idToIdx:          make(map[string]uint32, totalReqs),
		docMeta:          make([]docMeta, 0, len(docs)),
		ignoreStatusDirs: make(map[string]bool, len(docs)),
		// Wiring needs the parsed requirements even when they are not retained.
		reqsFlat: make([]*model.Node, 0, totalReqs),
	}
	if opts.KeepModel {
		g.docs = docs
	}

	// Pass 1: create one node per requirement, in document order, so a node's
	// slot is also its document-order rank (checks that need a deterministic
	// start point rely on that).
	for i := range docs {
		doc := &docs[i]
		meta := newDocMeta(*doc)
		meta.start = len(g.nodes)
		for _, req := range doc.Requirements() {
			node := newCachedNode(req, doc.XReqmd, doc.Synthetic, opts.DisjointAttrs)
			node.docIdx = uint32(len(g.docMeta))
			if dup, created := g.addNode(node); !created {
				// Duplicate ID across documents — a data integrity error. First
				// definition wins; two requirements claiming one ID makes every
				// reference to it undefined.
				g.duplicateIDs = append(g.duplicateIDs, dup)
				g.aliases = append(g.aliases, dupAlias{req: req, slot: g.idToIdx[req.ID], doc: node.docIdx})
				continue
			}
			g.reqsFlat = append(g.reqsFlat, req)
		}
		meta.count = len(g.nodes) - meta.start
		g.docMeta = append(g.docMeta, meta)
	}

	// Document indexes come before wiring: a qualified `doc-id/ID` reference
	// resolves through them.
	g.indexDocuments()

	// Pass 2: resolve trace refs in parallel. Every node exists now, so a
	// forward reference inside one document (or into a later one) resolves.
	// Each worker owns a disjoint slot range and only touches that range's
	// nodes, so no two workers share a node.
	g.wireNodes(0, len(g.nodes))
	// A dropped duplicate re-declares its winner's edges, in declaration order
	// and after the winner's own wiring, so its edges land on the winner's node
	// and the reverse direction replays them at the winner's position. This is
	// the slow path for a tree that already carries a duplicate-id error.
	for _, alias := range g.aliases {
		g.dangling = append(g.dangling, g.wireNode(int(alias.slot), alias.req)...)
	}

	// Pass 3: the reverse direction. Inbound lists are appended in document
	// order, which is exactly the order a serial wiring produced.
	g.rebuildInbound()

	if !opts.KeepModel {
		g.reqsFlat = nil
	}
	return g, nil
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

// newCachedNode builds the typed cache entry for one requirement. The
// document's x-reqmd block supplies the per-document declarations (prefix,
// external, mandatory disposition) and the coverage default.
func newCachedNode(req *model.Node, xr *model.XReqmd, synthetic bool, disjointAttrs []string) CachedNode {
	// Effective coverage expectation: the requirement's own
	// `requires-trace-from` attribute when declared; otherwise inherit the
	// document's x-reqmd.requires-trace-from default when set. A nil result
	// means neither declared anything, so the generic boundary-inference
	// fallback still applies.
	rtf := model.AttrStrings(req.Attrs, model.AttrRequiresTraceFrom)
	if rtf == nil && xr != nil && xr.RequiresTraceFrom != nil {
		// Share the document-level default slice. RequiresTraceFrom is treated
		// as read-only after build (only iterated by the coverage check), so
		// many requirements in one document can reference one backing array.
		rtf = xr.RequiresTraceFrom
	}
	node := CachedNode{
		ReqID:             req.ID,
		File:              req.Source,
		Dir:               filepath.Dir(req.Source),
		IsChild:           req.ParentID != "",
		Disposition:       model.AttrString(req.Attrs, model.AttrDisposition),
		DispositionReason: model.AttrString(req.Attrs, model.AttrDispositionReason),
		Version:           model.AttrInt(req.Attrs, model.AttrVersion),
		RequiresTraceFrom: rtf,
		Suppressions:      req.Suppressions,
		Status:            model.AttrString(req.Attrs, model.AttrStatus),
		Outcome:           model.AttrString(req.Attrs, model.AttrResultOutcome),
		Verify:            model.AttrString(req.Attrs, model.AttrVerify),
		Body:              req.Body,
		disjoint:          disjointValues(req, disjointAttrs),
		IsResult:          strings.HasPrefix(req.ID, "RESULT:"),
		Synthetic:         synthetic,
	}
	if xr != nil {
		node.External = xr.External
		node.MandatoryDisposition = xr.MandatoryDisposition
		node.IDPrefix = xr.IDPrefix
	}
	return node
}

// disjointValues projects the configured disjoint-check attribute values of
// one requirement. Absent attributes are not stored: an absent value means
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

// addNode appends a node to the dense slice and indexes it under its
// requirement ID. It returns the duplicate finding and false when the ID is
// already taken (first definition wins).
func (g *Graph) addNode(node CachedNode) (CheckResult, bool) {
	if idx, exists := g.idToIdx[node.ReqID]; exists {
		return CheckResult{
			Level:   LevelError,
			Code:    CodeDuplicateID,
			ReqID:   node.ReqID,
			File:    node.File,
			Message: fmt.Sprintf("duplicate requirement ID: already defined in %s", g.nodes[idx].File),
		}, false
	}
	if node.IsResult {
		g.hasResults = true
	}
	g.nodes = append(g.nodes, node)
	g.idToIdx[node.ReqID] = uint32(len(g.nodes) - 1)
	return CheckResult{}, true
}

// lookupNode returns the node with the given requirement ID, or nil. Slots are
// stable, so the returned pointer stays valid for the graph's lifetime.
func (g *Graph) lookupNode(reqID string) *CachedNode {
	if idx, ok := g.idToIdx[reqID]; ok {
		return &g.nodes[idx]
	}
	return nil
}

// nodeInDir returns the node with the given requirement ID when it lives in
// the given directory, or nil. A path-qualified trace ref names a directory,
// and the directory comes from the requirement's own source file.
func (g *Graph) nodeInDir(reqID, dir string) *CachedNode {
	node := g.lookupNode(reqID)
	if node == nil || node.Dir != dir {
		return nil
	}
	return node
}

// wireNodes resolves and wires the node slots in [start, end), in parallel.
// Each worker owns a disjoint slot range and writes only that range's nodes;
// the id index is read-only here. Findings are merged in slot order, so the
// result is the order a serial wiring produced.
func (g *Graph) wireNodes(start, end int) {
	workers := runtime.NumCPU()
	if n := end - start; n < workers {
		workers = n
	}
	if workers < 1 {
		return
	}
	chunk := (end - start + workers - 1) / workers
	findings := make([][]CheckResult, workers)
	var wg sync.WaitGroup
	for w := range workers {
		lo := start + w*chunk
		hi := min(lo+chunk, end)
		wg.Go(func() { findings[w] = g.wireRange(lo, hi) })
	}
	wg.Wait()
	for _, slot := range findings {
		g.dangling = append(g.dangling, slot...)
	}
}

// wireRange wires one contiguous slot range, in slot order.
func (g *Graph) wireRange(start, end int) []CheckResult {
	var findings []CheckResult
	for i := start; i < end; i++ {
		findings = append(findings, g.wireNode(i, g.reqsFlat[i])...)
	}
	return findings
}

// wireNode resolves one requirement's `trace` list and parent reference into
// Outbound edges, returning the findings the wiring produced (broken or
// ambiguous references, a missing parent). The targets' Inbound lists are
// appended separately (rebuildInbound), in document order.
func (g *Graph) wireNode(slot int, req *model.Node) []CheckResult {
	var findings []CheckResult
	node := &g.nodes[slot]

	if traceList, ok := req.Attrs[model.AttrTrace].([]any); ok {
		// Pre-size the per-node edge storage from the declared ref count. A
		// node is wired fresh on every build, but a duplicate declaration
		// replays its edges onto the winner, so only allocate when the lists
		// are still nil — never shrink what an earlier declaration added.
		if n := len(traceList); n > 0 {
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
		for _, ref := range traceList {
			refStr, ok := ref.(string)
			if !ok {
				continue
			}
			// originalRef is the source-form ref exactly as written in the
			// reqmd block (e.g. "doc-id/ID~3" or "ID~3" or "ID"). We strip the
			// pin below; the repin command needs the unmutated form to drive
			// text edits.
			originalRef := refStr
			// Only repin and the HTML export read the source-form refs; a
			// lean `check` build would pay a string per edge for nothing.
			if g.keepSourceRefs {
				node.Refs = append(node.Refs, originalRef)
			}

			// Strip the optional version pin via the shared helper.
			var pin int
			var pinned bool
			refStr, pin, pinned = model.StripPin(refStr)

			var targetID string

			if strings.Contains(refStr, "/") {
				// Qualified reference: "<prefix>/<ID>". The prefix is resolved as
				// a document-id first, falling back to a directory path lookup.
				prefix, idPart, _ := strings.Cut(refStr, "/")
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
						ReqID:   req.ID,
						File:    req.Source,
						Message: fmt.Sprintf("broken reference: target %q not found in %q", idPart, prefix),
					})
					continue
				}
				targetID = idPart
			} else {
				// Unqualified reference: "ID".
				if g.lookupNode(refStr) == nil {
					findings = append(findings, CheckResult{
						Level:   LevelWarning,
						Code:    CodeBrokenRef,
						ReqID:   req.ID,
						File:    req.Source,
						Message: fmt.Sprintf("broken reference: target %q not found", refStr),
					})
					continue
				}
				// Ambiguous reference: the ID exists in several documents. Duplicate
				// IDs are dropped at build (first definition wins), so this stays
				// empty unless that policy changes; the branch keeps the message
				// and its document-id lookup alive.
				if dirs := g.ambiguousIDs[refStr]; len(dirs) > 1 {
					findings = append(findings, CheckResult{
						Level:   LevelError,
						Code:    CodeAmbiguousRef,
						ReqID:   req.ID,
						File:    req.Source,
						Message: fmt.Sprintf("ambiguous reference: %q exists in %d documents; use the qualified form %q/%s", refStr, len(dirs), g.firstDocID(dirs), refStr),
					})
					continue
				}
				targetID = refStr
			}
			node.Outbound = append(node.Outbound, targetID)
			edge := outEdge{Pin: pin, Pinned: pinned}
			if g.keepSourceRefs {
				edge.Ref = originalRef
			}
			node.edges = append(node.edges, edge)
		}
	}

	// Parent-child edge from the heading hierarchy.
	if req.ParentID != "" {
		if g.lookupNode(req.ParentID) != nil {
			node.Outbound = append(node.Outbound, req.ParentID)
		} else {
			findings = append(findings, CheckResult{
				Level:   LevelError,
				Code:    CodeMissingParent,
				ReqID:   req.ID,
				File:    req.Source,
				Message: fmt.Sprintf("parent requirement %q not found", req.ParentID),
			})
		}
	}
	return findings
}

// Patch replaces the requirements of the given document directories in place
// and reports whether it could. Every check still runs over the complete
// graph afterwards: the patch only avoids re-creating the nodes and edges of
// documents that did not change.
//
// It refuses (returning false) when the change is not a pure edit, because
// those cases re-index everything and the caller must rebuild:
//   - the graph was built without BuildOptions.KeepModel (nothing to re-wire
//     from; the resident workspace and every re-patching caller use New),
//   - a document path that does not exist in the graph (a new document),
//   - a synthetic document,
//   - an internal duplicate ID, or an existing duplicate-id finding,
//   - a different set of requirement IDs (an add, delete or rename).
//
// A refusal never leaves the graph half-patched: all validation happens
// before the first mutation. A replacement keeps the document's node slots, so
// slots stay in document order and no node pointer is invalidated.
func (g *Graph) Patch(changed []model.Document) bool {
	type docSwap struct {
		doc    model.Document
		reqs   []*model.Node
		oldIDs []string
		meta   docMeta
		idx    uint32
	}

	if !g.keepModel {
		return false
	}

	indexByPath := make(map[string]uint32, len(g.docMeta))
	for i := range g.docMeta {
		indexByPath[g.docMeta[i].dir] = uint32(i)
	}

	swaps := make([]docSwap, 0, len(changed))
	claimed := make(map[string]struct{})
	seenDocs := make(map[string]struct{}, len(changed))
	for _, doc := range changed {
		dir := filepath.Clean(doc.Path)
		if _, dup := seenDocs[dir]; dup {
			return false
		}
		seenDocs[dir] = struct{}{}

		idx, known := indexByPath[dir]
		if !known || doc.Synthetic || g.docMeta[idx].synthetic {
			return false
		}
		meta := g.docMeta[idx]

		oldIDs := make([]string, 0, meta.count)
		for _, node := range g.nodes[meta.start : meta.start+meta.count] {
			oldIDs = append(oldIDs, node.ReqID)
		}

		newReqs := doc.Requirements()
		newIDs := make([]string, 0, len(newReqs))
		seenIDs := make(map[string]struct{}, len(newReqs))
		for _, req := range newReqs {
			if _, dup := seenIDs[req.ID]; dup {
				return false
			}
			seenIDs[req.ID] = struct{}{}
			newIDs = append(newIDs, req.ID)
		}

		// The ID multiset must be identical for the patch to be local.
		if len(oldIDs) != len(newIDs) {
			return false
		}
		oldSet := make(map[string]struct{}, len(oldIDs))
		for _, id := range oldIDs {
			oldSet[id] = struct{}{}
		}
		for _, id := range newIDs {
			if _, ok := oldSet[id]; !ok {
				return false
			}
		}

		// Two documents in one batch may not claim the same ID: the index
		// update would depend on the batch order.
		for _, id := range newIDs {
			if _, taken := claimed[id]; taken {
				return false
			}
			claimed[id] = struct{}{}
		}

		swaps = append(swaps, docSwap{doc: doc, reqs: newReqs, oldIDs: oldIDs, meta: meta, idx: idx})
	}

	// A document that currently has a duplicate-id finding needs the promotion
	// logic a full rebuild provides.
	for _, sw := range swaps {
		oldSet := make(map[string]struct{}, len(sw.oldIDs))
		for _, id := range sw.oldIDs {
			oldSet[id] = struct{}{}
		}
		for _, d := range g.duplicateIDs {
			if _, hit := oldSet[d.ReqID]; hit {
				return false
			}
		}
	}

	// From here on the change is known to be a pure edit. Each document keeps
	// its node slots: the replacement requirements are written into the same
	// range in their new order, so the slice stays in document order.
	affected := make(map[string]struct{})
	for _, sw := range swaps {
		for _, id := range sw.oldIDs {
			affected[id] = struct{}{}
		}
	}
	for i := range swaps {
		sw := &swaps[i]
		for j, req := range sw.reqs {
			slot := sw.meta.start + j
			node := newCachedNode(req, sw.doc.XReqmd, sw.doc.Synthetic, g.disjointAttrs)
			node.docIdx = sw.idx
			g.nodes[slot] = node
			g.idToIdx[req.ID] = uint32(slot)
			g.reqsFlat[slot] = req
		}
		meta := newDocMeta(sw.doc)
		meta.start, meta.count = sw.meta.start, sw.meta.count
		g.docMeta[sw.idx] = meta
		g.docs[sw.idx] = sw.doc
	}

	// A schema edit can change the document-id, so the document indexes must be
	// current before the replaced nodes resolve their qualified refs.
	g.indexDocuments()

	// Wiring findings of the replaced nodes are stale; keep everyone else's.
	kept := g.dangling[:0]
	for _, d := range g.dangling {
		if _, stale := affected[d.ReqID]; stale {
			continue
		}
		kept = append(kept, d)
	}
	g.dangling = kept

	for i := range swaps {
		sw := &swaps[i]
		g.wireNodes(sw.meta.start, sw.meta.start+sw.meta.count)
	}

	// Replaced targets start with empty Inbound lists, while the edges from
	// documents that were not re-wired still point at them by ID. Rebuilding
	// the reverse direction from the Outbound adjacency restores those edges
	// in document order, which is exactly the order a full build produces.
	g.rebuildInbound()

	// Boundaries and the derived caches can all have changed.
	g.cachedRootDirs, g.cachedLeafDirs = nil, nil
	g.sevCache = nil
	g.evidenceCache = nil
	return true
}

// rebuildInbound recomputes every node's Inbound list from the Outbound
// adjacency, in document order so the result matches a full build.
func (g *Graph) rebuildInbound() {
	for i := range g.nodes {
		g.nodes[i].Inbound = g.nodes[i].Inbound[:0]
	}
	for i := range g.nodes {
		node := &g.nodes[i]
		for _, out := range node.Outbound {
			if idx, ok := g.idToIdx[out]; ok {
				g.nodes[idx].Inbound = append(g.nodes[idx].Inbound, node.ReqID)
			}
		}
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

// graphBuildFindings returns the findings collected while wiring the graph:
// document-level errors, duplicate requirement IDs, and trace references that
// did not resolve. Entries are sorted so the report does not depend on the
// order documents happened to be indexed in.
func (g *Graph) graphBuildFindings() []CheckResult {
	results := make([]CheckResult, 0, len(g.docErrors)+len(g.duplicateIDs)+len(g.dangling))
	results = append(results, g.docErrors...)
	results = append(results, g.duplicateIDs...)
	for _, d := range g.dangling {
		if node := g.lookupNode(d.ReqID); node != nil && node.isSuppressed(CodeBrokenRef) {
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

// checkCircular detects cycles using DFS on the in-memory cached nodes.
// Returns ERROR results when a cycle is detected.
func (g *Graph) checkCircular() []CheckResult {
	var results []CheckResult
	visited := make([]bool, len(g.nodes))
	onStack := make([]bool, len(g.nodes))

	var dfs func(slot uint32)
	dfs = func(slot uint32) {
		node := &g.nodes[slot]
		if node.isSuppressed(CodeCircular) {
			visited[slot] = true // mark visited so we don't re-process
			return
		}
		visited[slot] = true
		onStack[slot] = true
		for _, out := range node.Outbound {
			target, ok := g.idToIdx[out]
			if !ok {
				continue // a wired edge always resolves
			}
			if !visited[target] {
				dfs(target)
			} else if onStack[target] {
				results = append(results, CheckResult{
					File:    node.File,
					ReqID:   node.ReqID,
					Level:   LevelError,
					Code:    CodeCircular,
					Message: fmt.Sprintf("circular dependency: chain involves %q", out),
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

// coverageState classifies one node using the coverage rules of
// checkRequiresTraceFromCoverage. It is the single implementation both the
// check and CoverageStates read.
func (g *Graph) coverageState(node *CachedNode) NodeCoverage {
	if node.isSuppressed("requires-trace-from-coverage") {
		return NodeCoverage{State: CoverageNotRequired}
	}
	if node.RequiresTraceFrom != nil {
		return g.explicitCoverage(node)
	}
	return g.genericCoverage(node)
}

// explicitCoverage classifies a requirement that declares (or inherits) a
// requires-trace-from expectation.
func (g *Graph) explicitCoverage(node *CachedNode) NodeCoverage {
	// Empty `requires-trace-from: []` is an explicit opt-out.
	if len(node.RequiresTraceFrom) == 0 {
		return NodeCoverage{State: CoverageNotRequired}
	}
	cov := NodeCoverage{State: CoverageCovered}
	for _, from := range node.RequiresTraceFrom {
		dirs := g.resolveCoverageSource(from)
		if len(dirs) == 0 {
			cov.State = CoverageUnresolved
			cov.Misses = append(cov.Misses, CoverageMiss{From: from, Unknown: true})
			continue
		}
		covered, drafts := g.inboundFrom(node, dirs)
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

// inboundFrom reports whether an in-filter, approved inbound requirement comes
// from one of the expected documents. drafts counts in-filter inbound
// requirements ignored by the status gate.
func (g *Graph) inboundFrom(node *CachedNode, docs []uint32) (covered bool, drafts int) {
	for _, inboundID := range node.Inbound {
		inbound := g.lookupNode(inboundID)
		if inbound == nil {
			continue
		}
		// A filtered-out inbound cannot satisfy coverage for a filtered-in
		// requirement.
		if !g.inFilter(inboundID) {
			continue
		}
		// A draft inbound does not satisfy coverage; it is counted so the
		// finding can explain the shortfall.
		if !g.isCoverageProvider(inboundID) {
			drafts++
			continue
		}
		if slices.Contains(docs, inbound.docIdx) {
			return true, drafts
		}
	}
	return false, drafts
}

// genericCoverage applies the boundary-aware untraced rule for requirements
// without a requires-trace-from expectation: an inbound link, the root or leaf
// boundary, or a nested sub-requirement needs no coverage. The boundary halves
// mirror checkRequiresTraceFromCoverage exactly — a leaf document sits at the
// bottom of the V, so nothing can trace *to* it and its requirements are not
// missing coverage.
func (g *Graph) genericCoverage(node *CachedNode) NodeCoverage {
	if g.hasFilteredInbound(node) {
		return NodeCoverage{State: CoverageCovered}
	}
	dir := g.docMeta[node.docIdx].dir
	g.ensureBoundaries()
	if g.cachedRootDirs[dir] || g.cachedLeafDirs[dir] || node.IsChild || node.isSuppressed("untraced") {
		return NodeCoverage{State: CoverageNotRequired}
	}
	return NodeCoverage{State: CoverageMissing}
}

// checkRequiresTraceFromCoverage runs two related checks:
//  1. For each requirement that explicitly declares `requires-trace-from`
//     (even `requires-trace-from: []`), verify that at least one inbound
//     edge originates from each expected document-id or level. Unknown
//     expectations produce a WARNING.
//  2. For requirements that do NOT declare `requires-trace-from`, fall back
//     to the generic untraced / no-downstream checks using the V-model
//     boundary inference so a top-level or bottom-level document stays
//     clean.
func (g *Graph) checkRequiresTraceFromCoverage(rootDirs, leafDirs map[string]bool) []CheckResult {
	var results []CheckResult

	for i := range g.nodes {
		node := &g.nodes[i]
		// Filter guard: only check requirements in the active filter set.
		if !g.inFilter(node.ReqID) {
			continue
		}
		// Case 1: explicit `requires-trace-from` declared (nil = not set; non-nil = set)
		if node.RequiresTraceFrom != nil {
			cov := g.coverageState(node)
			for _, miss := range cov.Misses {
				if miss.Unknown {
					results = append(results, CheckResult{
						Level:   LevelWarning,
						Code:    CodeUnknownCoverageSource,
						ReqID:   node.ReqID,
						File:    node.File,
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
					ReqID:   node.ReqID,
					File:    node.File,
					Message: msg,
				})
			}
			continue
		}

		// Case 2: `requires-trace-from` not declared — fall back to generic
		// boundary-aware untraced and no-downstream checks.
		dir := g.docMeta[node.docIdx].dir
		isRoot := rootDirs[dir]
		isLeaf := leafDirs[dir]

		// Untraced: no inbound edges from the active view, not at root
		// boundary, not a child req. Filter-aware: when a filter is active,
		// only inbounds that also match the filter count — a filtered-out
		// requirement cannot act as a coverage provider (RFC §3.2), so a
		// node whose only inbounds are filtered out is untraced in view.
		// A leaf document sits at the bottom of the V: nothing traces *to* a test
		// specification, so the missing-inbound check cannot apply there.
		if node.isSuppressed("untraced") {
			// skip — per-requirement opt-out
		} else if !g.hasFilteredInbound(node) && !isRoot && !isLeaf && !node.IsChild {
			results = append(results, CheckResult{
				Level:   LevelWarning,
				Code:    CodeUntraced,
				ReqID:   node.ReqID,
				File:    node.File,
				Message: "untraced: no downstream reference",
			})
		}

		// No upstream reference: nothing above this requirement. Exempt at a
		// root boundary — a document at the top of the V-model has no upstream
		// to trace to, so demanding an outbound edge there is unactionable noise
		// (an external standard can never acquire one). Filter-aware: only
		// outbound edges to the active view count.
		if !node.isSuppressed(CodeNoDownstream) {
			if !g.hasFilteredOutbound(node) && !isRoot {
				results = append(results, CheckResult{
					Level:   LevelWarning,
					Code:    CodeNoDownstream,
					ReqID:   node.ReqID,
					File:    node.File,
					Message: "no upstream reference",
				})
			}
		}
	}
	return results
}

// hasFilteredInbound reports whether any inbound edge originates from a
// requirement in the active filter set. With no filter active (nil), it
// degenerates to "has any inbound" — preserving the pre-filter behavior
// exactly without iterating the inbound list.
func (g *Graph) hasFilteredInbound(node *CachedNode) bool {
	if g.filter == nil {
		return len(node.Inbound) > 0
	}
	return slices.ContainsFunc(node.Inbound, g.inFilter)
}

// hasFilteredOutbound reports whether any outbound edge targets a
// requirement in the active filter set. With no filter active (nil), it
// degenerates to "has any outbound" — preserving the pre-filter behavior.
func (g *Graph) hasFilteredOutbound(node *CachedNode) bool {
	if g.filter == nil {
		return len(node.Outbound) > 0
	}
	return slices.ContainsFunc(node.Outbound, g.inFilter)
}

// checkDispositionReason detects nodes where disposition is set to a value
// other than "implemented" but disposition-reason is missing or empty.
// Returns WARNING for each.
func (g *Graph) checkDispositionReason() []CheckResult {
	var results []CheckResult
	for i := range g.nodes {
		node := &g.nodes[i]
		if !g.inFilter(node.ReqID) {
			continue
		}
		if node.isSuppressed(model.AttrDispositionReason) {
			continue
		}
		if node.Disposition == "" || node.Disposition == "implemented" {
			continue
		}
		if strings.TrimSpace(node.DispositionReason) == "" {
			results = append(results, CheckResult{
				Level:   LevelWarning,
				Code:    CodeDispositionReason,
				ReqID:   node.ReqID,
				File:    node.File,
				Message: fmt.Sprintf("disposition without reason for %q", node.Disposition),
			})
		}
	}
	return results
}

// checkMandatoryDisposition detects nodes in directories where
// mandatory-disposition is set and the requirement has no disposition value.
// Returns ERROR for each violation.
func (g *Graph) checkMandatoryDisposition() []CheckResult {
	var results []CheckResult
	for i := range g.nodes {
		node := &g.nodes[i]
		if !g.inFilter(node.ReqID) {
			continue
		}
		if node.isSuppressed("mandatory-disposition") {
			continue
		}
		if !node.MandatoryDisposition {
			continue
		}
		if node.Disposition == "" {
			results = append(results, CheckResult{
				Level:   LevelError,
				Code:    CodeMandatoryDisposition,
				ReqID:   node.ReqID,
				File:    node.File,
				Message: "disposition is required (mandatory-disposition is set)",
			})
		}
	}
	return results
}

// checkIDPrefixes validates that every requirement ID matches the declared
// prefix for its document directory and that no two directories share a prefix.
// Prefix collision is an ERROR: two document directories must not declare the
// same ID prefix, since that would make requirement IDs ambiguous across docs.
//
// Prefix ownership is a property of the document directory, not of a file:
// several .md files inside one document legitimately share the doc's prefix.
// Walking the nodes in document order keeps the "already used by" winner and
// the finding order deterministic, which is why the walk is over node slots.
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
		node := &g.nodes[slot]
		if !g.inFilter(node.ReqID) {
			return
		}
		if node.isSuppressed(CodeIDPrefix) {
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
				ReqID:   node.ReqID,
				File:    node.File,
				Message: fmt.Sprintf("prefix %q already used by %s (collision)", prefix, owner),
			})
		}

		// Check: ID must start with the declared prefix
		if !strings.HasPrefix(node.ReqID, prefix) {
			results = append(results, CheckResult{
				Level:   LevelError,
				Code:    CodeIDPrefix,
				ReqID:   node.ReqID,
				File:    node.File,
				Message: fmt.Sprintf("ID %q does not start with declared prefix %q", node.ReqID, prefix),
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

// pinStatus classifies a single version pin against its target's
// current version. Shared by checkVersionPins (which emits findings)
// and RepinDeltas (which proposes edits). Returns the direction
// ("outdated", "predated", or "" for current) and ok=true when the
// pin is comparable to the target. Returns ok=false when the pin
// should be skipped (target missing, external, unversioned, or
// the node suppresses the version-pin check).
func (g *Graph) pinStatus(node *CachedNode, targetID string, pin int, pinned bool) (direction string, ok bool) {
	if node.isSuppressed(CodeVersionPin) {
		return "", false
	}
	target := g.lookupNode(targetID)
	if target == nil || target.External || target.Version == 0 {
		return "", false
	}
	if !pinned {
		return "", false
	}
	current := target.Version
	if pin == current {
		return "", false
	}
	if pin < current {
		return DirOutdated, true
	}
	return DirPredated, true
}

// checkVersionPins compares each downstream requirement's `~N` version pin
// on a trace reference against the upstream requirement's `version`.
// Findings:
//   - outdated — upstream version V > pinned N. Downstream must be re-verified.
//   - predated — upstream version V < pinned N. Downstream claims a version
//     that does not exist on the upstream; data integrity issue.
//
// Both emit ERROR by default. Outdated findings carry
// Code="version-pin" + Direction="outdated" and can be demoted to WARNING
// by the cmd layer when --relaxed-versions is set. Predated stays ERROR.
//
// Skip rules are shared with RepinDeltas via pinStatus.
func (g *Graph) checkVersionPins() []CheckResult {
	var results []CheckResult
	// Walk the node slots and their edges directly and sort only what was
	// found: sorting all requirement IDs up front cost O(N log N) on every run,
	// even when no pin is outdated.
	for i := range g.nodes {
		node := &g.nodes[i]
		if !g.inFilter(node.ReqID) {
			continue
		}
		for j, edge := range node.edges {
			if !edge.Pinned || node.repeatedPinnedEdge(j) {
				continue
			}
			targetID, pin := node.Outbound[j], edge.Pin
			direction, ok := g.pinStatus(node, targetID, pin, true)
			if !ok {
				continue
			}
			current := g.lookupNode(targetID).Version
			switch direction {
			case DirOutdated:
				results = append(results, CheckResult{
					Code:      CodeVersionPin,
					Direction: DirOutdated,
					Level:     LevelError,
					ReqID:     node.ReqID,
					File:      node.File,
					Message:   fmt.Sprintf("outdated version pin: upstream %s is at v%d, this requirement still pins ~%d", targetID, current, pin),
				})
			case DirPredated:
				results = append(results, CheckResult{
					Code:      CodeVersionPin,
					Direction: DirPredated,
					Level:     LevelError,
					ReqID:     node.ReqID,
					File:      node.File,
					Message:   fmt.Sprintf("predated version pin: upstream %s is at v%d, this requirement pins ~%d", targetID, current, pin),
				})
			}
		}
	}
	return results
}

// measureGate applies the shared eligibility gate for the outcome-gated
// checks: a node must be a measure (not a result), an approved coverage
// provider (draft measures are not expected to have results), and not
// deferred/rejected (those are exempt from verification).
func (g *Graph) measureGate(node *CachedNode) bool {
	if node.IsResult || !g.isMeasure(node) {
		return false
	}
	return g.isCoverageProvider(node.ReqID) && expectsVerification(node)
}

// checkMissingVerdict flags approved verification measures whose rolled-up
// evidence set is empty. A measure is any approved, non-result node carrying
// a `verify` attribute (see isMeasure). Evidence is the union of the
// measure's own attached results and the results of approved, in-filter
// nodes in its inbound trace closure (downstream test cases). Draft measures
// are skipped (a draft measure is not expected to have results yet).
//
// The check runs only when result pseudo-requirements are present in the
// graph (loaded via `check --results`). With no results loaded, no node
// has IsResult=true and the check is a no-op.
//
// Severity: WARNING. Suppress per-node with
// `reqmd-suppress: [missing-verdict]`. Code: "missing-verdict".
func (g *Graph) checkMissingVerdict() []CheckResult {
	var results []CheckResult
	// Short-circuit when no result nodes exist: the check is meaningful
	// only when results have been loaded.
	if !g.hasResultNodes() {
		return nil
	}
	for i := range g.nodes {
		node := &g.nodes[i]
		if !g.inFilter(node.ReqID) {
			continue
		}
		if node.isSuppressed(CodeMissingVerdict) {
			continue
		}
		if !g.measureGate(node) {
			continue
		}
		_, all, drafts := g.measureEvidence(node.ReqID)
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
			ReqID:   node.ReqID,
			File:    node.File,
			Message: msg,
		})
	}
	return results
}

// checkFailingVerdict flags approved measures whose rolled-up verdict is
// fail. Like checkMissingVerdict it is a no-op when no result nodes are
// present. Draft measures are skipped (a draft measure is not expected to
// gate on results), mirroring the missing-verdict draft gate.
//
// The message names the failing case(s) and their source file(s).
//
// Severity: ERROR. Suppress per-node with
// `reqmd-suppress: [failing-verdict]`. Code: "failing-verdict".
func (g *Graph) checkFailingVerdict() []CheckResult {
	// Mirrors checkMissingVerdict/checkVerdicts: without result nodes there
	// is nothing to roll up, so a plain check pass must not walk the tree.
	if !g.hasResultNodes() {
		return nil
	}
	var results []CheckResult
	for i := range g.nodes {
		node := &g.nodes[i]
		if !g.inFilter(node.ReqID) {
			continue
		}
		if node.isSuppressed(CodeFailingVerdict) {
			continue
		}
		if !g.measureGate(node) {
			continue
		}
		if g.measureSeverity(node.ReqID) != sevFail {
			continue
		}
		failures := g.failingEvidence(node.ReqID)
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
			ReqID:   node.ReqID,
			File:    node.File,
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

// isMeasure reports whether a node is a verification measure — a
// requirement authored with a `verify` attribute (e.g. verify: Test,
// verify: Review). Whether a result currently traces to it is irrelevant to
// the definition (see checkMissingVerdict). Result nodes are not measures.
func (g *Graph) isMeasure(node *CachedNode) bool {
	if node.IsResult {
		return false
	}
	return node.Verify != ""
}

// expectsVerification reports whether a measure's disposition still expects
// verification results. A deferred or rejected measure is not expected to be
// verified, so it is exempt from the outcome-gated checks (mirroring how
// such dispositions suppress the generic trace warnings).
func expectsVerification(node *CachedNode) bool {
	switch node.Disposition {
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

// evidenceItem derives an EvidenceItem from a synthesized result node.
func (g *Graph) evidenceItem(in *CachedNode) EvidenceItem {
	it := EvidenceItem{Case: g.evidenceCase(in), Outcome: in.Outcome, File: in.File}
	for _, outID := range in.Outbound {
		if out := g.lookupNode(outID); out != nil && strings.HasPrefix(outID, "TC:") {
			it.Description = out.Body
			break
		}
	}
	return it
}

// evidenceCase resolves the case key of a result node: the `#case` suffix on
// a case-keyed result, or the case key of the synthesized test case the
// result traces to, or "" for a direct (uncased) result.
func (g *Graph) evidenceCase(in *CachedNode) string {
	if i := strings.IndexByte(in.ReqID, '#'); i >= 0 {
		return in.ReqID[i+1:]
	}
	for _, outID := range in.Outbound {
		if out := g.lookupNode(outID); out != nil && out.Synthetic && strings.HasPrefix(outID, "TC:") {
			return strings.TrimPrefix(outID, "TC:")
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

// ownEvidence returns the evidence attached directly to a requirement (the
// result pseudo-requirements that trace to it), in inbound order.
func (g *Graph) ownEvidence(reqID string) []EvidenceItem {
	node := g.lookupNode(reqID)
	if node == nil {
		return nil
	}
	var self []EvidenceItem
	for _, inID := range node.Inbound {
		if in := g.lookupNode(inID); in != nil && in.IsResult {
			self = append(self, g.evidenceItem(in))
		}
	}
	return self
}

// measureEvidenceRec computes the evidence closure of reqID. hitCycle reports
// that the walk hit a node already on the stack, in which case the result is
// truncated and must not be cached (a cached truncated set would leak into
// sibling callers).
func (g *Graph) measureEvidenceRec(reqID string, visiting map[string]bool) (res evidenceResult, hitCycle bool) {
	if cached, ok := g.evidenceCache[reqID]; ok {
		return cached, false
	}
	if visiting[reqID] {
		return evidenceResult{}, true
	}
	node := g.lookupNode(reqID)
	if node == nil {
		return evidenceResult{}, false
	}
	visiting[reqID] = true
	for _, inID := range node.Inbound {
		in := g.lookupNode(inID)
		if in == nil {
			continue
		}
		if in.IsResult {
			res.items = append(res.items, g.evidenceItem(in))
			continue
		}
		if !g.inFilter(inID) {
			continue
		}
		if !g.isCoverageProvider(inID) {
			res.draftIDs = append(res.draftIDs, inID)
			continue
		}
		child, childCycle := g.measureEvidenceRec(inID, visiting)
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

// severityOf computes the rolled-up severity of a node's evidence set,
// recursing through approved, in-filter intermediaries. Results are cached
// on the graph (invalidated by SetFilter) so a whole check pass stays cheap.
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
	node := g.lookupNode(reqID)
	if node != nil {
		for _, inID := range node.Inbound {
			in := g.lookupNode(inID)
			if in == nil {
				continue
			}
			if in.IsResult {
				if s := outcomeSeverity(in.Outcome); s > best {
					best = s
				}
				continue
			}
			if !g.inFilter(inID) {
				continue
			}
			if !g.isCoverageProvider(inID) {
				continue
			}
			if s := g.severityOf(inID, visiting); s > best {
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

// latestOutcomeFor returns the outcome and source file of the result node
// tracing to the given measure. Since the result layer
// (internal/verify.MergeLatest) already collapses to one result per
// measure, there is at most one result node per measure. Returns
// ("", "", false) if no result traces to the measure.
func (g *Graph) latestOutcomeFor(measureID string) (string, string, bool) {
	node := g.lookupNode(measureID)
	if node == nil {
		return "", "", false
	}
	for _, inID := range node.Inbound {
		if in := g.lookupNode(inID); in != nil && in.IsResult {
			return in.Outcome, in.File, true
		}
	}
	return "", "", false
}

// checkVerdicts emits an INFO-level result for each measure that has a
// non-empty rolled-up evidence set, showing the rolled-up outcome. This
// makes passing verdicts visible in the output — without it, a clean run
// with --results looks identical to a run without --results. Measures
// without evidence are covered by checkMissingVerdict and emit no verdict
// line here.
//
// Severity: INFO (never affects exit code). Code: "verdict".
func (g *Graph) checkVerdicts() []CheckResult {
	var results []CheckResult
	if !g.hasResultNodes() {
		return nil
	}
	for i := range g.nodes {
		node := &g.nodes[i]
		if !g.inFilter(node.ReqID) {
			continue
		}
		if node.IsResult {
			continue
		}
		if !g.isMeasure(node) {
			continue
		}
		if !expectsVerification(node) {
			continue
		}
		nv, ok := g.rollupVerdict(node.ReqID)
		if !ok {
			continue
		}
		results = append(results, CheckResult{
			Code:    CodeVerdict,
			Level:   LevelInfo,
			Outcome: nv.Outcome,
			ReqID:   node.ReqID,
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

// MeasureVerdicts returns, for every non-synthetic node with a non-empty
// rolled-up evidence set, the rolled-up outcome, a representative source
// file, and the deduplicated evidence items. The set is keyed by requirement
// ID and computed from graph adjacency, so a single source of truth feeds
// all outputs. Returns nil when no results are loaded.
func (g *Graph) MeasureVerdicts() map[string]NodeVerdict {
	if !g.hasResultNodes() {
		return nil
	}
	out := make(map[string]NodeVerdict)
	for i := range g.nodes {
		node := &g.nodes[i]
		if node.IsResult || node.Synthetic {
			continue
		}
		nv, ok := g.rollupVerdict(node.ReqID)
		if !ok {
			continue
		}
		out[node.ReqID] = nv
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

// UpstreamNeighbors returns the requirement IDs that the given requirement
// traces TO — its parents/upstream requirements. Returns nil if not found.
func (g *Graph) UpstreamNeighbors(id string) []string {
	if node := g.lookupNode(id); node != nil {
		return node.Outbound
	}
	return nil
}

// DownstreamNeighbors returns the requirement IDs that trace TO the given
// requirement — its children/downstream requirements. Returns nil if not found.
func (g *Graph) DownstreamNeighbors(id string) []string {
	if node := g.lookupNode(id); node != nil {
		return node.Inbound
	}
	return nil
}

// ResolveTraceRef resolves a raw trace reference (as written in the
// `trace` attribute, before pin stripping) to the bare requirement ID it
// points at, using the same rules New uses: a `doc-id/ID` prefix resolves
// through document-ids, falling back to a directory path; a bare ID
// resolves globally. ok is false for a dangling or ambiguous-everywhere
// reference. Callers that need dangling refs keep the raw string.
func (g *Graph) ResolveTraceRef(ref string) (id string, ok bool) {
	bare, _, _ := model.StripPin(ref)

	if prefix, idPart, found := strings.Cut(bare, "/"); found {
		dir, dirOK := g.docByID[prefix]
		if dirOK {
			if g.nodeInDir(idPart, g.docMeta[dir].dir) != nil {
				return idPart, true
			}
		}
		if g.nodeInDir(idPart, prefix) == nil {
			return "", false
		}
		return idPart, true
	}

	if g.lookupNode(bare) == nil {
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

// repeatedPinnedEdge reports whether the edge at index j names a target that a
// later *pinned* edge also names. The per-target pin map this replaces kept the
// last pinned entry per target (an unpinned repeat never erased it), so the pin
// checks and repin must look at the last pinned occurrence only. Trace lists
// repeat a target only in hand-written specs, so the scan runs over a handful of
// entries.
func (n *CachedNode) repeatedPinnedEdge(j int) bool {
	target := n.Outbound[j]
	for k := j + 1; k < len(n.edges); k++ {
		if n.edges[k].Pinned && n.Outbound[k] == target {
			return true
		}
	}
	return false
}

// hasPinnedEdge reports whether any pinned edge of this node names target. An
// unpinned repeat of an already-pinned target is not an "unpinned pin" to
// promote, so the promote path must skip it.
func (n *CachedNode) hasPinnedEdge(target string) bool {
	for k, edge := range n.edges {
		if edge.Pinned && n.Outbound[k] == target {
			return true
		}
	}
	return false
}

// isSuppressed reports whether the node opts out of the named check. The list
// is the one authored in the reqmd block and holds a handful of names at most,
// so a scan beats the per-node map it replaces.
func (n *CachedNode) isSuppressed(check string) bool {
	return slices.Contains(n.Suppressions, check)
}

// effectiveStatus returns the built-in status value, falling back to
// model.StatusDefault ("approved") when no status attr is declared.
func (n *CachedNode) effectiveStatus() string {
	if s := n.Status; s != "" {
		return s
	}
	return model.StatusDefault
}

// RepinDeltas computes the list of version-pin changes the repin
// command would propose (or apply) against this graph.
//
// Without promoteUnpinned, only outdated findings are returned —
// refs whose pin is strictly below the upstream's current version.
// Predated findings (pin strictly above upstream version) are
// surfaced separately so the user can see them; repin never
// auto-fixes a predated pin because it is a data integrity error,
// not a process error.
//
// With promoteUnpinned=true, refs that have no pin at all
// (`~N` not present in the source) against a versioned upstream
// also produce a delta. This converts "no claim" into "claimed at
// current version" — the caller is expected to opt in deliberately.
//
// Rules shared with checkVersionPins:
//   - Skip synthetic nodes (result pseudo-requirements and future
//     synthesized test cases — they exist in memory only, so there is no
//     source file to rewrite). IsResult is kept for nodes built directly
//     in tests that predate the Synthetic document marker.
//   - Skip nodes that suppress the version-pin check.
//   - Skip refs whose target is external (versions out of our control).
//   - Skip refs whose target has no version (no ground truth).
//
// Returns deltas sorted for stable output: by source file, then
// requirement ID, then source ref.
func (g *Graph) RepinDeltas(promoteUnpinned bool) []RepinDelta {
	var deltas []RepinDelta
	if !g.keepSourceRefs {
		// Without the source-form refs there is no text to rewrite; only New
		// retains them.
		return nil
	}
	for i := range g.nodes {
		node := &g.nodes[i]
		if node.Synthetic || node.IsResult {
			continue
		}
		for j, edge := range node.edges {
			if edge.Pinned && node.repeatedPinnedEdge(j) {
				continue
			}
			targetID, originalRef := node.Outbound[j], edge.Ref
			pin, pinned := edge.Pin, edge.Pinned

			// Unpinned promote path: opt-in only, and never for a target the same
			// requirement also pins — that occurrence is handled by the pinned path.
			if !pinned {
				if !promoteUnpinned || node.hasPinnedEdge(targetID) {
					continue
				}
				target := g.lookupNode(targetID)
				if target == nil || target.External || target.Version == 0 {
					continue
				}
				if node.isSuppressed(CodeVersionPin) {
					continue
				}
				deltas = append(deltas, RepinDelta{
					Kind:       "unpinned",
					ReqID:      node.ReqID,
					File:       node.File,
					TargetID:   targetID,
					SourceRef:  originalRef,
					NewPin:     target.Version,
					NewVersion: target.Version,
				})
				continue
			}

			// Pinned path: use the shared pinStatus predicate so the
			// skip rules and direction logic stay in sync with
			// checkVersionPins.
			direction, ok := g.pinStatus(node, targetID, pin, true)
			if !ok {
				continue
			}
			current := g.lookupNode(targetID).Version
			deltas = append(deltas, RepinDelta{
				Kind:       direction,
				ReqID:      node.ReqID,
				File:       node.File,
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

// isCoverageProvider reports whether a node counts as a valid upstream
// coverage source for downstream requirements. A node is a coverage
// provider when its document has opted out of the status lifecycle
// (x-reqmd.ignore-status) or its effective status is "approved".
func (g *Graph) isCoverageProvider(reqID string) bool {
	node := g.lookupNode(reqID)
	if node == nil {
		return false
	}
	if g.ignoreStatusDirs[node.Dir] {
		return true
	}
	return strings.EqualFold(node.effectiveStatus(), model.StatusApproved)
}

// checkDisjointAttribute verifies that for every trace link, the source and
// target requirements have at least one overlapping value for each declared
// disjoint-check attribute. Requirements with an empty/absent value for the
// attribute are exempt ("applies to all"). Both non-empty with zero
// intersection → ERROR. Filter-aware: only checks source reqs in the active
// filter set.
func (g *Graph) checkDisjointAttribute() []CheckResult {
	if len(g.disjointAttrs) == 0 {
		return nil
	}
	// The attribute values are projected onto the nodes (see
	// projectDisjoint), so the check needs no per-run lookup table. The map is
	// allocated only for requirements that declare a value: absent means
	// "applies to all" (exempt).
	var results []CheckResult
	for i := range g.nodes {
		node := &g.nodes[i]
		if node.IsResult {
			continue
		}
		if !g.inFilter(node.ReqID) {
			continue
		}
		if node.isSuppressed(CodeDisjointAttribute) {
			continue
		}
		srcVals := node.disjoint
		for _, targetID := range node.Outbound {
			target := g.lookupNode(targetID)
			if target == nil || target.IsResult {
				continue
			}
			tgtVals := target.disjoint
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
						ReqID:   node.ReqID,
						File:    node.File,
						Message: fmt.Sprintf("disjoint-attribute: traces to %s (%s: %v) but %s's %s %v has no overlap — no valid configuration includes both", targetID, attr, tgt, node.ReqID, attr, src),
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
