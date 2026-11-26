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

// CachedNode is an in-memory typed representation of a requirement node,
// populated once at graph creation. All check methods iterate this cache.
type CachedNode struct {
	OutboundPins    map[string]int
	suppressionsSet map[string]struct{}
	OutboundRefs    map[string]string
	// Refs holds every declared trace reference in source order, including
	// dangling and ambiguous ones, so exports can surface link health.
	Refs                 []string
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
	Inbound              []string
	Outbound             []string
	Suppressions         []string
	RequiresTraceFrom    []string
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

// Graph wraps an in-memory adjacency map with a typed node cache. It is
// built once from parsed documents and queried by Pass 2 check methods.
type Graph struct {
	filter           map[string]struct{}
	ignoreStatusDirs map[string]bool
	nodesByIDDir     map[[2]string]*CachedNode
	idDirs           map[string][]string
	docByID          map[string]string
	docByDir         map[string]string
	docOfReqFile     map[string]string
	nodes            map[string]*CachedNode
	docByLevel       map[string][]string
	sevCache         map[string]severity
	evidenceCache    map[string]evidenceResult
	cachedLeafDirs   map[string]bool
	cachedRootDirs   map[string]bool
	dangling         []CheckResult
	docErrors        []CheckResult // document-level findings (no owning requirement)
	docs             []model.Document
	reqsByDoc        [][]*model.Node
	disjointAttrs    []string
	duplicateIDs     []CheckResult
	hasResults       bool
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
func (g *Graph) SetDisjointAttrs(attrs []string) {
	g.disjointAttrs = attrs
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
// found in any document) are collected as WARNING results.
//
// Trace reference resolution:
//   - "doc-id/ID" — prefix is resolved as a document-id first, falling back
//     to a directory path if no matching document-id is found.
//   - "ID" — resolved against the global ID map; emits an ERROR ambiguity
//     warning if the ID exists in multiple documents.
func New(docs []model.Document) (*Graph, error) {
	// Flatten each document's requirement list once; every pass below (and
	// later check methods) reuses these slices instead of re-walking the
	// content tree. The slices reference the tree, so they stay current as
	// long as the tree is not mutated (graph callers never mutate it).
	reqsByDoc := make([][]*model.Node, len(docs))
	totalReqs := 0
	for i := range docs {
		reqsByDoc[i] = docs[i].Requirements()
		totalReqs += len(reqsByDoc[i])
	}

	g := &Graph{
		docs:             docs,
		reqsByDoc:        reqsByDoc,
		nodes:            make(map[string]*CachedNode, totalReqs),
		nodesByIDDir:     make(map[[2]string]*CachedNode, totalReqs),
		idDirs:           make(map[string][]string, totalReqs),
		docByID:          make(map[string]string, len(docs)),
		docByDir:         make(map[string]string, len(docs)),
		docOfReqFile:     make(map[string]string, totalReqs),
		docByLevel:       make(map[string][]string, len(docs)),
		ignoreStatusDirs: make(map[string]bool, len(docs)),
	}

	g.indexDocuments()

	// requirement source file → owning document directory, for resolving
	// inbound-edge origins against coverage-source directories.
	for i, doc := range docs {
		dir := filepath.Clean(doc.Path)
		for _, req := range reqsByDoc[i] {
			g.docOfReqFile[req.Source] = dir
		}
	}

	// Pass 1: create one CachedNode per requirement.
	for i := range docs {
		for _, req := range reqsByDoc[i] {
			node := newCachedNode(req, docs[i].XReqmd, docs[i].Synthetic)
			dup, created := g.addNode(node, filepath.Clean(docs[i].Path))
			if !created {
				// Duplicate ID across documents — a data integrity error. First
				// definition wins; two requirements claiming one ID makes every
				// reference to it undefined.
				g.duplicateIDs = append(g.duplicateIDs, dup)
			}
		}
	}

	// Passes 2 and 3: adjacency from trace attributes and from the heading
	// hierarchy. They run after every node exists, so a forward reference
	// inside one document (or into a later one) resolves.
	for i := range docs {
		for _, req := range reqsByDoc[i] {
			node := g.nodes[req.ID]
			if node == nil {
				continue // lost duplicate
			}
			g.dangling = append(g.dangling, g.wireNode(node, req)...)
		}
	}

	return g, nil
}

// newCachedNode builds the typed cache entry for one requirement. The
// document's x-reqmd block supplies the per-document declarations (prefix,
// external, mandatory disposition) and the coverage default.
func newCachedNode(req *model.Node, xr *model.XReqmd, synthetic bool) *CachedNode {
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
	node := &CachedNode{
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
		IsResult:          strings.HasPrefix(req.ID, "RESULT:"),
		Synthetic:         synthetic,
	}
	if len(req.Suppressions) > 0 {
		node.suppressionsSet = make(map[string]struct{}, len(req.Suppressions))
		for _, s := range req.Suppressions {
			node.suppressionsSet[s] = struct{}{}
		}
	}
	if xr != nil {
		node.External = xr.External
		node.MandatoryDisposition = xr.MandatoryDisposition
		node.IDPrefix = xr.IDPrefix
	}
	return node
}

// addNode indexes a node under its requirement ID. It returns the duplicate
// finding and false when the ID is already taken (first definition wins).
func (g *Graph) addNode(node *CachedNode, docPath string) (CheckResult, bool) {
	if existing, exists := g.nodes[node.ReqID]; exists {
		return CheckResult{
			Level:   LevelError,
			Code:    CodeDuplicateID,
			ReqID:   node.ReqID,
			File:    node.File,
			Message: fmt.Sprintf("duplicate requirement ID: already defined in %s", existing.File),
		}, false
	}
	if node.IsResult {
		g.hasResults = true
	}
	g.nodes[node.ReqID] = node
	g.nodesByIDDir[[2]string{node.Dir, node.ReqID}] = node
	g.idDirs[node.ReqID] = append(g.idDirs[node.ReqID], node.Dir)
	g.docOfReqFile[node.File] = docPath
	return CheckResult{}, true
}

// removeNode drops a node and the inbound edges it contributed to its trace
// targets and parent, so a patch cannot leave an edge pointing at gone content.
func (g *Graph) removeNode(reqID string) {
	node := g.nodes[reqID]
	if node == nil {
		return
	}
	for _, out := range node.Outbound {
		if target := g.nodes[out]; target != nil {
			target.Inbound = removeString(target.Inbound, reqID)
		}
	}
	delete(g.nodes, reqID)
	delete(g.nodesByIDDir, [2]string{node.Dir, reqID})
	if dirs := removeString(g.idDirs[reqID], node.Dir); len(dirs) == 0 {
		delete(g.idDirs, reqID)
	} else {
		g.idDirs[reqID] = dirs
	}
	delete(g.docOfReqFile, node.File)
}

// removeString returns s without the first occurrence of v.
func removeString(s []string, v string) []string {
	for i, item := range s {
		if item == v {
			return append(s[:i:i], s[i+1:]...)
		}
	}
	return s
}

// wireNode resolves one requirement's `trace` list and parent reference into
// Outbound edges, returning the findings the wiring produced (broken or
// ambiguous references, a missing parent). The targets' Inbound lists are the
// reverse direction of the same edges.
func (g *Graph) wireNode(node *CachedNode, req *model.Node) []CheckResult {
	var findings []CheckResult

	if traceList, ok := req.Attrs[model.AttrTrace].([]any); ok {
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
			node.Refs = append(node.Refs, originalRef)

			// Strip the optional version pin via the shared helper.
			var pin int
			var pinned bool
			refStr, pin, pinned = model.StripPin(refStr)

			var target *CachedNode
			var targetID string

			if strings.Contains(refStr, "/") {
				// Qualified reference: "<prefix>/<ID>". The prefix is resolved as
				// a document-id first, falling back to a directory path lookup.
				prefix, idPart, _ := strings.Cut(refStr, "/")
				if dir, ok := g.docByID[prefix]; ok {
					target = g.nodesByIDDir[[2]string{dir, idPart}]
				}
				if target == nil {
					target = g.nodesByIDDir[[2]string{prefix, idPart}]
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
				target = g.nodes[refStr]
				if target == nil {
					findings = append(findings, CheckResult{
						Level:   LevelWarning,
						Code:    CodeBrokenRef,
						ReqID:   req.ID,
						File:    req.Source,
						Message: fmt.Sprintf("broken reference: target %q not found", refStr),
					})
					continue
				}
				// Ambiguous reference: the ID exists in several documents.
				if dirs := g.idDirs[refStr]; len(dirs) > 1 {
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
			target.Inbound = append(target.Inbound, req.ID)
			if pinned {
				if node.OutboundPins == nil {
					node.OutboundPins = make(map[string]int)
				}
				node.OutboundPins[targetID] = pin
			}
			// Record the original ref string for the repin command. Only stored
			// when the ref resolved to a real target (so dangling/ambiguous refs
			// do not pollute the map). First-wins: duplicate targetIDs in one
			// trace list keep the first form.
			if node.OutboundRefs == nil {
				node.OutboundRefs = make(map[string]string)
			}
			node.OutboundRefs[targetID] = originalRef
		}
	}

	// Parent-child edge from the heading hierarchy.
	if req.ParentID != "" {
		if target, exists := g.nodes[req.ParentID]; exists {
			node.Outbound = append(node.Outbound, req.ParentID)
			target.Inbound = append(target.Inbound, req.ID)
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
// those cases re-index everything and the caller must rebuild with New:
//   - a document path that does not exist in the graph (a new document),
//   - an internal duplicate ID, or an existing duplicate-id finding,
//   - a different set of requirement IDs (an add, delete or rename).
//
// A refusal never leaves the graph half-patched: all validation happens
// before the first mutation.
func (g *Graph) Patch(changed []model.Document) bool {
	type docSwap struct {
		doc    model.Document
		idx    int
		oldIDs []string
		newIDs []string
	}

	indexByPath := make(map[string]int, len(g.docs))
	for i := range g.docs {
		indexByPath[filepath.Clean(g.docs[i].Path)] = i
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
		if !known || doc.Synthetic {
			return false
		}

		oldIDs := make([]string, 0, len(g.reqsByDoc[idx]))
		for _, req := range g.reqsByDoc[idx] {
			oldIDs = append(oldIDs, req.ID)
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
		for _, id := range newIDs {
			if _, ok := seenIDs[id]; !ok {
				return false
			}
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

		// Two documents in one batch may not claim the same ID: that would make
		// addNode fail after the first mutation.
		for _, id := range newIDs {
			if _, taken := claimed[id]; taken {
				return false
			}
			claimed[id] = struct{}{}
		}

		swaps = append(swaps, docSwap{doc: doc, idx: idx, oldIDs: oldIDs, newIDs: newIDs})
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

	// From here on the change is known to be a pure edit. Drop the old nodes
	// (and the inbound edges they contributed), swap in the new documents, then
	// create and wire the replacement nodes.
	affected := make(map[string]struct{})
	for _, sw := range swaps {
		for _, id := range sw.oldIDs {
			g.removeNode(id)
			affected[id] = struct{}{}
		}
	}

	for _, sw := range swaps {
		g.docs[sw.idx] = sw.doc
		g.reqsByDoc[sw.idx] = sw.doc.Requirements()
	}

	for _, sw := range swaps {
		dir := filepath.Clean(sw.doc.Path)
		for _, req := range g.reqsByDoc[sw.idx] {
			node := newCachedNode(req, sw.doc.XReqmd, sw.doc.Synthetic)
			if _, created := g.addNode(node, dir); !created {
				return false
			}
			affected[req.ID] = struct{}{}
		}
	}

	// Wiring findings of the replaced nodes are stale; keep everyone else's.
	kept := g.dangling[:0]
	for _, d := range g.dangling {
		if _, stale := affected[d.ReqID]; stale {
			continue
		}
		kept = append(kept, d)
	}
	g.dangling = kept

	for _, sw := range swaps {
		for _, req := range g.reqsByDoc[sw.idx] {
			node := g.nodes[req.ID]
			if node == nil {
				continue
			}
			g.dangling = append(g.dangling, g.wireNode(node, req)...)
		}
	}

	// Replaced targets start with empty Inbound lists, while the edges from
	// documents that were not re-wired still point at them by ID. Rebuilding
	// the reverse direction from the Outbound adjacency restores those edges
	// in document order, which is exactly the order a full build produces.
	g.rebuildInbound()

	// Document-level indexes and findings depend on the whole set, and are
	// cheap to recompute (one pass over the documents).
	g.indexDocuments()

	// Boundaries and the derived caches can all have changed.
	g.cachedRootDirs, g.cachedLeafDirs = nil, nil
	g.sevCache = nil
	g.evidenceCache = nil
	return true
}

// rebuildInbound recomputes every node's Inbound list from the Outbound
// adjacency, in document order so the result matches a full build.
func (g *Graph) rebuildInbound() {
	for _, node := range g.nodes {
		node.Inbound = node.Inbound[:0]
	}
	for i := range g.docs {
		for _, req := range g.reqsByDoc[i] {
			node := g.nodes[req.ID]
			if node == nil {
				continue
			}
			for _, out := range node.Outbound {
				if target := g.nodes[out]; target != nil {
					target.Inbound = append(target.Inbound, node.ReqID)
				}
			}
		}
	}
}

// indexDocuments (re)builds every document-level index and the document-level
// findings (a duplicate document-id, an upstream source that resolves to no
// discovered document) from g.docs.
func (g *Graph) indexDocuments() {
	g.docByID = make(map[string]string, len(g.docs))
	g.docByDir = make(map[string]string, len(g.docs))
	g.docByLevel = make(map[string][]string, len(g.docs))
	g.ignoreStatusDirs = make(map[string]bool, len(g.docs))
	g.docErrors = nil
	// Build document-id → directory path map, level → directories map,
	// and the ignoreStatusDirs opt-out set. Directory keys are cleaned paths
	// so boundary inference, `upstream.sources` resolution and directory
	// lookups all agree regardless of how the root argument was spelled.
	knownDocs := make(map[string]struct{}, len(g.docs))
	for _, doc := range g.docs {
		knownDocs[filepath.Clean(doc.Path)] = struct{}{}
	}
	for _, doc := range g.docs {
		dir := filepath.Clean(doc.Path)
		if doc.XReqmd == nil {
			continue
		}
		if doc.XReqmd.DocumentID != "" {
			id := doc.XReqmd.DocumentID
			if prevDir, exists := g.docByID[id]; exists && prevDir != dir {
				// Two documents claiming one document-id would silently
				// misroute every `id/REQ` reference. First definition wins and
				// the collision is reported.
				g.docErrors = append(g.docErrors, CheckResult{
					Level:   LevelError,
					Code:    CodeDuplicateDocumentID,
					File:    filepath.Join(dir, "schema.yaml"),
					Message: fmt.Sprintf("duplicate document-id %q: already declared by %s", id, prevDir),
				})
			} else {
				g.docByID[id] = dir
				g.docByDir[dir] = id
			}
		}
		if doc.XReqmd.Level != "" {
			g.docByLevel[doc.XReqmd.Level] = append(g.docByLevel[doc.XReqmd.Level], dir)
		}
		if doc.XReqmd.IgnoreStatus {
			g.ignoreStatusDirs[dir] = true
		}

		// An `upstream.sources` entry that resolves to no discovered document
		// is almost always a typo, and it silently changes the inferred
		// V-model boundaries. Report it; it stays a WARNING so submodule
		// setups and partially-present upstreams keep working.
		if doc.XReqmd.Upstream == nil {
			continue
		}
		for _, src := range doc.XReqmd.Upstream.Sources {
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

// firstDocID returns the first document-id associated with any of the given
// directory paths, or the first directory path itself if no document-id
// is declared.
func (g *Graph) firstDocID(dirs []string) string {
	for _, d := range dirs {
		if id, ok := g.docByDir[d]; ok {
			return id
		}
	}
	if len(dirs) == 0 {
		return ""
	}
	return dirs[0]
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
func (g *Graph) inferBoundaries(docs []model.Document) (rootDirs, leafDirs map[string]bool) {
	bounds := model.ComputeDocBoundaries(docs)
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

// resolveCoverageSource resolves a coverage-expectation token (a document-id or a
// level name) to the set of directory paths that satisfy it. Returns
// nil/empty when nothing matches.
func (g *Graph) resolveCoverageSource(from string) []string {
	if dir, ok := g.docByID[from]; ok {
		return []string{dir}
	}
	if dirs, ok := g.docByLevel[from]; ok {
		// Return the map's slice directly. Callers only read it (len/range),
		// and the map is not mutated after New.
		return dirs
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
		if node := g.nodes[d.ReqID]; node != nil && node.isSuppressed(CodeBrokenRef) {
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
	visited := make(map[string]bool, len(g.nodes))
	onStack := make(map[string]bool, len(g.nodes))

	var dfs func(reqID string)
	dfs = func(reqID string) {
		if node := g.nodes[reqID]; node != nil && node.isSuppressed("circular") {
			visited[reqID] = true // mark visited so we don't re-process
			return
		}
		visited[reqID] = true
		onStack[reqID] = true
		node := g.nodes[reqID]
		if node != nil {
			for _, out := range node.Outbound {
				if !visited[out] {
					dfs(out)
				} else if onStack[out] {
					results = append(results, CheckResult{
						File:    node.File,
						ReqID:   reqID,
						Level:   LevelError,
						Code:    CodeCircular,
						Message: fmt.Sprintf("circular dependency: chain involves %q", out),
					})
				}
			}
		}
		onStack[reqID] = false
	}

	// Start the walk in document order, not map order: the first node that
	// enters a cycle decides which member the finding names, so map iteration
	// order would make the message vary between runs.
	for i := range g.reqsByDoc {
		for _, req := range g.reqsByDoc[i] {
			if !visited[req.ID] {
				dfs(req.ID)
			}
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
	g.cachedRootDirs, g.cachedLeafDirs = g.inferBoundaries(g.docs)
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
// from one of the expected document directories. drafts counts in-filter
// inbound requirements ignored by the status gate.
func (g *Graph) inboundFrom(node *CachedNode, dirs []string) (covered bool, drafts int) {
	for _, inboundID := range node.Inbound {
		inbound := g.nodes[inboundID]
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
		if dir, ok := g.docOfReqFile[inbound.File]; ok && slices.Contains(dirs, dir) {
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
	dir := g.docOfReqFile[node.File]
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

	for _, node := range g.nodes {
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
		dir := g.docOfReqFile[node.File]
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
	for _, node := range g.nodes {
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
	for _, node := range g.nodes {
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
// Walking the documents (then their requirements) in order keeps the "already
// used by" winner and the finding order deterministic, which iterating the
// node map would not.
func (g *Graph) checkIDPrefixes() []CheckResult {
	var results []CheckResult

	prefixDir := make(map[string]string, len(g.docs)) // prefix → first owning dir
	for _, doc := range g.docs {
		if doc.XReqmd == nil || doc.XReqmd.IDPrefix == "" {
			continue
		}
		dir := filepath.Clean(doc.Path)
		if _, taken := prefixDir[doc.XReqmd.IDPrefix]; !taken {
			prefixDir[doc.XReqmd.IDPrefix] = dir
		}
	}

	for i, doc := range g.docs {
		dir := filepath.Clean(doc.Path)
		prefix := ""
		if doc.XReqmd != nil {
			prefix = doc.XReqmd.IDPrefix
		}
		collisionReported := false
		for _, req := range g.reqsByDoc[i] {
			node := g.nodes[req.ID]
			if node == nil || !g.inFilter(node.ReqID) {
				continue
			}
			if node.isSuppressed(CodeIDPrefix) {
				continue
			}
			if prefix == "" {
				continue
			}

			// Check: the prefix must not be claimed by another document. One
			// finding per document is enough to fix it; repeating it for every
			// requirement in the directory is noise.
			if owner := prefixDir[prefix]; owner != dir && !collisionReported {
				collisionReported = true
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
	target := g.nodes[targetID]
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
	// Iterate the node map directly and sort only what was found: sorting all
	// requirement IDs up front cost O(N log N) on every run, even when no pin
	// is outdated.
	for _, node := range g.nodes {
		if !g.inFilter(node.ReqID) {
			continue
		}
		for targetID, pin := range node.OutboundPins {
			direction, ok := g.pinStatus(node, targetID, pin, true)
			if !ok {
				continue
			}
			current := g.nodes[targetID].Version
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
	for _, node := range g.nodes {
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
	var results []CheckResult
	for _, node := range g.nodes {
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
		if out := g.nodes[outID]; out != nil && strings.HasPrefix(outID, "TC:") {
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
		if out := g.nodes[outID]; out != nil && out.Synthetic && strings.HasPrefix(outID, "TC:") {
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
	node := g.nodes[reqID]
	if node == nil {
		return nil
	}
	var self []EvidenceItem
	for _, inID := range node.Inbound {
		if in := g.nodes[inID]; in != nil && in.IsResult {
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
	node := g.nodes[reqID]
	if node == nil {
		return evidenceResult{}, false
	}
	visiting[reqID] = true
	for _, inID := range node.Inbound {
		in := g.nodes[inID]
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
	node := g.nodes[reqID]
	if node != nil {
		for _, inID := range node.Inbound {
			in := g.nodes[inID]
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
	node := g.nodes[measureID]
	if node == nil {
		return "", "", false
	}
	for _, inID := range node.Inbound {
		if in, ok := g.nodes[inID]; ok && in.IsResult {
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
	for _, node := range g.nodes {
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
	for id, node := range g.nodes {
		if node.IsResult || node.Synthetic {
			continue
		}
		nv, ok := g.rollupVerdict(id)
		if !ok {
			continue
		}
		out[id] = nv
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
	if node, ok := g.nodes[id]; ok {
		return node.Outbound
	}
	return nil
}

// DownstreamNeighbors returns the requirement IDs that trace TO the given
// requirement — its children/downstream requirements. Returns nil if not found.
func (g *Graph) DownstreamNeighbors(id string) []string {
	if node, ok := g.nodes[id]; ok {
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
		if !dirOK {
			dir = prefix
		}
		target, tOK := g.nodesByIDDir[[2]string{dir, idPart}]
		if !tOK || target == nil {
			return "", false
		}
		return idPart, true
	}

	if _, exists := g.nodes[bare]; !exists {
		return "", false
	}
	return bare, true
}

// Documents returns the document slice the graph was built from, in the
// order given to New. Exports and reporters use it to look up authored
// metadata (attributes, titles) that the cached node view does not carry.
func (g *Graph) Documents() []model.Document {
	return g.docs
}

// isSuppressed returns true if the given check name is in this node's
// suppression set. O(1) via the precomputed map; falls back to the
// linear scan only if the set was not built (defensive).
func (n *CachedNode) isSuppressed(check string) bool {
	if n.suppressionsSet != nil {
		_, ok := n.suppressionsSet[check]
		return ok
	}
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
	for _, node := range g.nodes {
		if node.Synthetic || node.IsResult {
			continue
		}
		for targetID, originalRef := range node.OutboundRefs {
			pin, pinned := node.OutboundPins[targetID]

			// Unpinned promote path: opt-in only.
			if !pinned {
				if !promoteUnpinned {
					continue
				}
				target := g.nodes[targetID]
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
			current := g.nodes[targetID].Version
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
	node, ok := g.nodes[reqID]
	if !ok {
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
	// Build reqID → attr → []string lookup once from g.reqsByDoc. The map is
	// allocated lazily per requirement: most requirements do not declare
	// the disjoint attribute, and an absent value means "applies to all"
	// (exempt) — an empty map entry is indistinguishable from a miss.
	type attrVals = map[string][]string
	lookup := make(map[string]attrVals, len(g.nodes))
	for i := range g.docs {
		for _, req := range g.reqsByDoc[i] {
			var vals attrVals
			for _, attr := range g.disjointAttrs {
				if s := model.AttrStrings(req.Attrs, attr); len(s) > 0 {
					if vals == nil {
						vals = make(attrVals, len(g.disjointAttrs))
					}
					vals[attr] = s
				}
			}
			if vals != nil {
				lookup[req.ID] = vals
			}
		}
	}

	var results []CheckResult
	for _, node := range g.nodes {
		if node.IsResult {
			continue
		}
		if !g.inFilter(node.ReqID) {
			continue
		}
		if node.isSuppressed(CodeDisjointAttribute) {
			continue
		}
		srcVals := lookup[node.ReqID]
		for _, targetID := range node.Outbound {
			target, ok := g.nodes[targetID]
			if !ok || target.IsResult {
				continue
			}
			tgtVals := lookup[targetID]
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
