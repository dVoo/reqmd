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
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/dVoo/reqmd/internal/model"
)

// CheckResults runs all Pass 2 validation checks and returns the combined results.
// Checks performed:
//   - Broken reference (WARNING): trace target not found; also includes
//     duplicate ID errors collected during edge creation.
//   - Undeclared upstream (ERROR): a cross-document trace target whose
//     document is not matched by any upstream token of the source document.
//   - Circular dependency (ERROR): cycles detected via DFS.
//   - Requires-trace-from coverage (WARNING): for each requirement that
//     declares `requires-trace-from`, verifies that at least one requirement
//     from each expected source (document-id or type) traces to it.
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
	const nSlots = 9
	var slots [nSlots][]CheckResult
	var wg sync.WaitGroup

	wg.Go(func() { slots[0] = g.graphBuildFindings() })
	wg.Go(func() { slots[1] = g.checkCircular() })
	wg.Go(func() { slots[2] = g.checkRequiresTraceFromCoverage() })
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
	wg.Go(func() { slots[8] = g.checkUndeclaredUpstream() })
	wg.Wait()

	var results []CheckResult
	for _, slot := range slots {
		sortCheckResults(slot)
		results = append(results, slot...)
	}
	// One pass, after the concurrent groups have joined: a finding that names a
	// requirement points at its heading, so a comment or an editor can deep-link
	// to the line the problem is on. Findings that belong to no requirement keep
	// line 0.
	for i := range results {
		// A finding that already names its line keeps it: a duplicate-ID finding
		// belongs to the dropped declaration, whose line is in another file than
		// the requirement the ID resolves to.
		if results[i].ReqID == "" || results[i].Line != 0 {
			continue
		}
		if slot, ok := g.lookup(results[i].ReqID); ok {
			results[i].Line = int(g.nodes[slot].line)
		}
	}
	return results
}

// graphBuildFindings replays the findings the build collected: document-level
// errors, duplicate IDs, and broken references. A finding that belongs to a
// requirement is only the filtered view's business when that requirement is in
// it — the reporter counts every finding it is handed, so an unscoped one would
// make the summary and the exit code report a problem no line of the report
// shows. Document-level findings (duplicate document-id, dangling upstream)
// belong to no requirement and stay ungated.
func (g *Graph) graphBuildFindings() []CheckResult {
	results := make([]CheckResult, 0, len(g.docErrors)+len(g.duplicateIDs)+len(g.dangling))
	results = append(results, g.docErrors...)
	for _, d := range g.duplicateIDs {
		if g.inFilter(d.ReqID) {
			results = append(results, d)
		}
	}
	for _, d := range g.dangling {
		if !g.inFilter(d.ReqID) {
			continue
		}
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

// checkCircular reports every requirement that closes a cycle. Only a
// requirement inside the active filter view is reported; a cycle made up
// entirely of filtered-out requirements is none of the filtered view's
// business, so the walk starts there and nowhere else.
func (g *Graph) checkCircular() []CheckResult {
	var results []CheckResult
	visited := make([]bool, len(g.nodes))
	onStack := make([]bool, len(g.nodes))

	var dfs func(slot uint32)
	dfs = func(slot uint32) {
		visited[slot] = true
		if g.suppressed(slot, CodeCircular) {
			return
		}
		onStack[slot] = true
		targets, meta := g.edges.outs(slot)
		for i, target := range targets {
			// A cycle follows declared trace references only. A heading parent
			// edge is structure, not a reference, so nesting plus one trace does
			// not make a cycle.
			if !meta[i].isTrace() {
				continue
			}
			if !visited[target] {
				dfs(target)
			} else if onStack[target] && g.inFilter(g.ids.str(slot)) {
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
	g.eachInFilter(func(slot uint32, _, _ string) {
		if !visited[slot] {
			dfs(slot)
		}
	})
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

// coverageState is the one coverage conclusion for a requirement: what it
// expects to be traced from, and which of those expectations nothing satisfies.
// The coverage check and the dense HTML coverage view both read it.
func (g *Graph) coverageState(slot uint32) NodeCoverage {
	// A requirement may opt out of the whole expectation, whatever kind of miss
	// it would otherwise report.
	if g.suppressed(slot, CodeCoverageSource) {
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
	var drafts []uint32 // distinct draft inbounds, from any named document
	seen := make(map[string]struct{}, len(rtf))
	for _, from := range rtf {
		// A token spelled twice is one expectation, not two identical misses.
		if _, dup := seen[from]; dup {
			continue
		}
		seen[from] = struct{}{}
		dirs := g.resolveCoverageSource(from)
		if len(dirs) == 0 {
			cov.State = CoverageUnresolved
			cov.Misses = append(cov.Misses, CoverageMiss{From: from, Kind: CoverageMissUnknown})
			continue
		}
		covered, tokenDrafts := g.inboundFrom(slot, dirs)
		for _, src := range tokenDrafts {
			if !slices.Contains(drafts, src) {
				drafts = append(drafts, src)
			}
		}
		if covered {
			continue
		}
		if cov.State != CoverageUnresolved {
			cov.State = CoverageMissing
		}
		cov.Misses = append(cov.Misses, CoverageMiss{From: from, Kind: CoverageMissMissing})
	}
	// A draft downstream is counted once, however many expectations name its
	// document.
	cov.Drafts = len(drafts)
	return cov
}

// inboundFrom reports whether an approved, in-filter inbound trace from one of
// docs covers slot, and returns the distinct draft inbounds that name those same
// documents: a draft does not satisfy coverage, it only explains the shortfall.
func (g *Graph) inboundFrom(slot uint32, docs []uint32) (covered bool, drafts []uint32) {
	for _, src := range g.edges.ins(slot) {
		inboundID := g.ids.str(src)
		// A filtered-out inbound cannot satisfy coverage for a filtered-in
		// requirement.
		if !g.inFilter(inboundID) {
			continue
		}
		// Only a trace edge is an inbound reference; the heading parent edge
		// means the two are nested, not traced. And a draft downstream is only
		// this expectation's shortfall if it lives in one of its documents.
		if !g.tracesTo(src, slot) || !slices.Contains(docs, g.nodes[src].docIdx) {
			continue
		}
		// A draft inbound does not satisfy coverage; it is counted so the
		// finding can explain the shortfall. A ref repeated in one trace list
		// is one downstream.
		if !g.isCoverageProvider(src) {
			if !slices.Contains(drafts, src) {
				drafts = append(drafts, src)
			}
			continue
		}
		return true, drafts
	}
	return false, drafts
}

// genericCoverage concludes coverage for a requirement that declares no
// requires-trace-from of its own. An inbound trace from the active view
// satisfies the expectation; a document at either end of the V-model, a heading
// child and an `untraced` opt-out waive it. Independently of that, a
// requirement with no outbound reference to the active view has no upstream
// reference at all (no-downstream).
func (g *Graph) genericCoverage(slot uint32) NodeCoverage {
	dir := g.docMeta[g.nodes[slot].docIdx].dir
	g.ensureBoundaries()
	// A leaf document sits at the bottom of the V — nothing traces *to* a test
	// specification — and a root one needs no upstream, so the inbound
	// expectation cannot apply in either.
	isRoot := g.cachedRootDirs[dir]
	waived := isRoot || g.cachedLeafDirs[dir] || g.hasFlag(slot, flagIsChild) ||
		g.suppressed(slot, CodeUntraced)

	cov := NodeCoverage{State: CoverageNotRequired}
	switch {
	case g.hasFilteredInbound(slot):
		cov.State = CoverageCovered
	case !waived:
		// Filter-aware: only inbounds that also match the filter count, so a
		// node whose only inbounds are filtered out is untraced in view
		// (RFC §3.2).
		cov.State = CoverageMissing
		cov.Misses = append(cov.Misses, CoverageMiss{Kind: CoverageMissUntraced})
	}
	// A root document has no upstream to trace to, so demanding an outbound
	// edge there is unactionable noise: an external standard can never acquire
	// one.
	if !isRoot && !g.hasFilteredOutbound(slot) {
		cov.Misses = append(cov.Misses, CoverageMiss{Kind: CoverageMissNoDownstream})
	}
	return cov
}

// checkRequiresTraceFromCoverage projects the coverage conclusion onto
// findings: one WARNING per unmet expectation, in the conclusion's own terms,
// so the check and the coverage state cannot disagree about what is missing.
func (g *Graph) checkRequiresTraceFromCoverage() []CheckResult {
	var results []CheckResult
	g.eachInFilter(func(s uint32, reqID, file string) {
		cov := g.coverageState(s)
		for _, miss := range cov.Misses {
			res := CheckResult{Level: LevelWarning, ReqID: reqID, File: file}
			switch miss.Kind {
			case CoverageMissUnknown:
				res.Code = CodeUnknownCoverageSource
				res.Message = fmt.Sprintf("unknown coverage source %q%s", miss.From, g.suggestDocTokenHint(miss.From))
			case CoverageMissUntraced:
				res.Code = CodeUntraced
				res.Message = "untraced: no downstream reference"
			case CoverageMissNoDownstream:
				res.Code = CodeNoDownstream
				res.Message = "no upstream reference"
			default:
				res.Code = CodeMissingCoverage
				res.Message = fmt.Sprintf("no upstream trace: no approved requirement from %q traces to this item", miss.From)
				// Count only the drafts the named source owns, so a second
				// expectation cannot inflate this one's shortfall.
				if _, drafts := g.inboundFrom(s, g.resolveCoverageSource(miss.From)); len(drafts) > 0 {
					res.Message += fmt.Sprintf(" (%d draft downstreams ignored)", len(drafts))
				}
			}
			// The finding's own code is its suppression name, so one gate
			// covers every kind.
			if g.suppressed(s, res.Code) {
				continue
			}
			results = append(results, res)
		}
	})
	return results
}

// matchesUpstream reports whether dstDoc is in srcDoc's precomputed allowed
// upstream set. A document-id token matches exactly; a type token matches every
// document declaring that type. Omitted/empty upstream matches nothing.
func (g *Graph) matchesUpstream(srcDoc, dstDoc uint32) bool {
	if int(srcDoc) >= len(g.upstreamAllowed) {
		return false
	}
	return slices.Contains(g.upstreamAllowed[srcDoc], dstDoc)
}

// checkUndeclaredUpstream enforces the outbound upstream declaration: every
// cross-document trace edge must target a document matched by at least one token
// in the source document's upstream. Same-document traces are always allowed.
// Section nodes, synthetic documents and synthetic/result nodes are skipped;
// each violation is blamed on the source requirement and is suppressible via
// reqmd-suppress (and --ignore by code).
func (g *Graph) checkUndeclaredUpstream() []CheckResult {
	var results []CheckResult
	g.eachInFilter(func(s uint32, reqID, file string) {
		if g.suppressed(s, CodeUndeclaredUpstream) {
			return
		}
		if g.hasFlag(s, flagSynthetic) || g.hasFlag(s, flagIsResult) || g.hasFlag(s, flagSection) {
			return
		}
		srcDoc := g.nodes[s].docIdx
		srcMeta := &g.docMeta[srcDoc]
		if srcMeta.synthetic {
			return
		}
		targets, meta := g.edges.outs(s)
		for i, dst := range targets {
			if !meta[i].isTrace() {
				continue
			}
			if g.hasFlag(dst, flagSynthetic) || g.hasFlag(dst, flagIsResult) || g.hasFlag(dst, flagSection) {
				continue
			}
			dstDoc := g.nodes[dst].docIdx
			if dstDoc == srcDoc || g.docMeta[dstDoc].synthetic {
				continue
			}
			if g.matchesUpstream(srcDoc, dstDoc) {
				continue
			}
			dstMeta := &g.docMeta[dstDoc]
			targetID := g.ids.str(dst)
			if len(srcMeta.upstream) == 0 {
				srcID := srcMeta.documentID
				if srcID == "" {
					srcID = srcMeta.dir
				}
				results = append(results, CheckResult{
					Level:   LevelError,
					Code:    CodeUndeclaredUpstream,
					ReqID:   reqID,
					File:    file,
					Message: fmt.Sprintf("traces to %s (document-id %q, type %q), but document %q declares no upstream targets (top boundary)", targetID, dstMeta.documentID, dstMeta.typeName, srcID),
				})
				continue
			}
			results = append(results, CheckResult{
				Level:   LevelError,
				Code:    CodeUndeclaredUpstream,
				ReqID:   reqID,
				File:    file,
				Message: fmt.Sprintf("traces to %s (document-id %q, type %q), which is not permitted by upstream: [%s]", targetID, dstMeta.documentID, dstMeta.typeName, strings.Join(srcMeta.upstream, ", ")),
			})
		}
	})
	return results
}

func (g *Graph) hasFilteredInbound(slot uint32) bool {
	for _, src := range g.edges.ins(slot) {
		// Only a trace edge counts: a heading parent edge means the two are
		// nested, so nesting a requirement under another would otherwise
		// satisfy its coverage expectation.
		if g.inFilter(g.ids.str(src)) && g.tracesTo(src, slot) {
			return true
		}
	}
	return false
}

func (g *Graph) hasFilteredOutbound(slot uint32) bool {
	targets, meta := g.edges.outs(slot)
	for i := range meta {
		if meta[i].isTrace() && g.inFilter(g.ids.str(targets[i])) {
			return true
		}
	}
	return false
}

func (g *Graph) checkDispositionReason() []CheckResult {
	var results []CheckResult
	g.eachInFilter(func(s uint32, reqID, file string) {
		if g.suppressed(s, CodeDispositionReason) {
			return
		}
		disposition := g.disposition(s)
		if disposition == "" || disposition == "implemented" {
			return
		}
		if g.hasFlag(s, flagHasDispositionReason) {
			return
		}
		results = append(results, CheckResult{
			Level:   LevelWarning,
			Code:    CodeDispositionReason,
			ReqID:   reqID,
			File:    file,
			Message: fmt.Sprintf("disposition without reason for %q", disposition),
		})
	})
	return results
}

func (g *Graph) checkMandatoryDisposition() []CheckResult {
	var results []CheckResult
	g.eachInFilter(func(s uint32, reqID, file string) {
		if g.suppressed(s, CodeMandatoryDisposition) {
			return
		}
		if !g.hasFlag(s, flagMandatoryDisposition) {
			return
		}
		if g.disposition(s) == "" {
			results = append(results, CheckResult{
				Level:   LevelError,
				Code:    CodeMandatoryDisposition,
				ReqID:   reqID,
				File:    file,
				Message: "disposition is required (mandatory-disposition is set)",
			})
		}
	})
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
	g.eachInFilter(func(slot uint32, reqID, file string) {
		if g.suppressed(slot, CodeIDPrefix) {
			return
		}
		declDoc := g.nodes[slot].docIdx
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
	})
	return results
}

// FilterCodes drops every finding whose code is in ignore, so `--ignore <code>`
// scopes the report and the exit code together. It accepts every Code* value.
// Shared by the check command and the resident workspace so the flag means one
// thing in both paths.
func FilterCodes(checks []CheckResult, ignore []string) []CheckResult {
	if len(ignore) == 0 {
		return checks
	}
	kept := checks[:0]
	for _, c := range checks {
		if !slices.Contains(ignore, c.Code) {
			kept = append(kept, c)
		}
	}
	return kept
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
	g.eachInFilter(func(s uint32, reqID, file string) {
		targets, meta := g.edges.outs(s)
		for j := range meta {
			edge := meta[j]
			// Parent edges carry no pin, and each distinct pin on a repeated
			// target is its own claim: an exact repeat is checked once (see
			// firstPinOccurrence).
			if !edge.isTrace() || edge.flags&edgePinned == 0 ||
				!firstPinOccurrence(targets, meta, j) {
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

		// Horizontal item-ref pins are checked with the same predicate and
		// finding code; their message names the attribute field so the reader
		// knows which link to repin.
		lo, hi := g.itemRefOutRange(s)
		seenItem := make(map[string]struct{}, hi-lo)
		for j := lo; j < hi; j++ {
			if g.itemRefFlags[j]&itemRefResolved == 0 || g.itemRefFlags[j]&itemRefPinned == 0 {
				continue
			}
			targetID := g.ids.str(g.itemRefDst[j])
			pin := int(g.itemRefPin[j])
			field := g.itemRefFieldPath(g.itemRefField[j])
			key := fmt.Sprintf("%s\x00%s\x00%d", field, targetID, pin)
			if _, dup := seenItem[key]; dup {
				continue
			}
			seenItem[key] = struct{}{}
			direction, ok := g.pinStatus(s, targetID, pin, true)
			if !ok {
				continue
			}
			current := int(g.nodes[g.itemRefDst[j]].version)
			switch direction {
			case DirOutdated:
				results = append(results, CheckResult{
					Code:      CodeVersionPin,
					Direction: DirOutdated,
					Level:     LevelWarning,
					ReqID:     reqID,
					File:      file,
					Message:   fmt.Sprintf("outdated version pin on attribute %q: upstream %s is at v%d, this requirement still pins ~%d", field, targetID, current, pin),
				})
			case DirPredated:
				results = append(results, CheckResult{
					Code:      CodeVersionPin,
					Direction: DirPredated,
					Level:     LevelWarning,
					ReqID:     reqID,
					File:      file,
					Message:   fmt.Sprintf("predated version pin on attribute %q: upstream %s is at v%d, this requirement pins ~%d", field, targetID, current, pin),
				})
			}
		}
	})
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
	g.eachInFilter(func(s uint32, reqID, file string) {
		if g.suppressed(s, CodeMissingVerdict) {
			return
		}
		if !g.measureGate(s) {
			return
		}
		_, all, drafts := g.measureEvidence(reqID)
		if len(all) > 0 {
			return
		}
		msg := "missing verdict: no verification result or downstream test-case result covers this measure"
		if drafts > 0 {
			msg += fmt.Sprintf(" (%d draft downstreams ignored)", drafts)
		}
		results = append(results, CheckResult{
			Code:    CodeMissingVerdict,
			Level:   LevelWarning,
			ReqID:   reqID,
			File:    file,
			Message: msg,
		})
	})
	return results
}

func (g *Graph) checkFailingVerdict() []CheckResult {
	// Mirrors checkMissingVerdict/checkVerdicts: without result nodes there
	// is nothing to roll up, so a plain check pass must not walk the tree.
	if !g.hasResultNodes() {
		return nil
	}
	var results []CheckResult
	g.eachInFilter(func(s uint32, reqID, file string) {
		if g.suppressed(s, CodeFailingVerdict) {
			return
		}
		if !g.measureGate(s) {
			return
		}
		if g.measureSeverity(reqID) != sevFail {
			return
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
			File:    file,
			Message: msg,
		})
	})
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
	g.eachInFilter(func(s uint32, reqID, file string) {
		if g.hasFlag(s, flagIsResult) {
			return
		}
		if g.suppressed(s, CodeDisjointAttribute) {
			return
		}
		srcVals := g.disjoints[g.nodes[s].disjointIdx]
		targets, meta := g.edges.outs(s)
		for i, dst := range targets {
			// A heading parent edge is not a declared reference, so the two
			// requirements are not in a trace relationship to check.
			if !meta[i].isTrace() {
				continue
			}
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
						File:    file,
						Message: fmt.Sprintf("disjoint-attribute: traces to %s (%s: %v) but %s's %s %v has no overlap — no valid configuration includes both", g.ids.str(dst), attr, tgt, reqID, attr, src),
					})
				}
			}
		}
	})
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
