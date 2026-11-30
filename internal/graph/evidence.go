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
	"sort"
	"strings"
)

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

func (g *Graph) checkVerdicts() []CheckResult {
	if !g.hasResultNodes() {
		return nil
	}
	var results []CheckResult
	g.eachInFilter(func(s uint32, reqID, _ string) {
		if g.hasFlag(s, flagIsResult) || !g.isMeasure(s) || !g.expectsVerification(s) {
			return
		}
		nv, ok := g.rollupVerdict(reqID)
		if !ok {
			return
		}
		results = append(results, CheckResult{
			Code:    CodeVerdict,
			Level:   LevelInfo,
			Outcome: nv.Outcome,
			ReqID:   reqID,
			File:    nv.Source,
			Message: fmt.Sprintf("verified: %s", nv.Outcome),
		})
	})
	return results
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
		// A verdict is a row of the results table, which is scoped like the
		// requirement table it joins: a measure outside the --filter view has
		// no requirement row, so it must not produce an orphan verdict row.
		if !g.inFilter(reqID) {
			continue
		}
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
