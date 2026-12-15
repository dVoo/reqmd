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
	"sort"

	"github.com/dVoo/reqmd/internal/model"
)

// RepinDelta describes a single version-pin change that the repin
// command proposes or applies. One delta corresponds to one
// requirement's one trace or item-ref value. DeltaKind distinguishes
// "outdated" (pin < upstream.version) from "unpinned" (no pin against a
// versioned upstream) when promoteUnpinned is true. Predated findings
// (pin > upstream.version) are surfaced as DeltaPredated and never
// auto-fixed by repin.
type RepinDelta struct {
	Kind       string   `json:"kind"`               // "outdated" | "unpinned" | "predated"
	Attr       string   `json:"attr,omitempty"`     // attribute holding the ref ("trace" or an item-ref field)
	Segments   []string `json:"segments,omitempty"` // field schema path; a literal dotted key is top-level YAML
	ReqID      string   `json:"req_id"`             // downstream requirement ID
	File       string   `json:"file"`               // source file of the downstream requirement
	TargetID   string   `json:"target_id"`          // upstream requirement ID being repinned
	SourceRef  string   `json:"source_ref"`         // full ref as it appears in the source (e.g. "doc-id/ID~3" or "ID")
	OldPin     int      `json:"old_pin"`            // previous pin (0 for unpinned, also 0 for "~0")
	NewPin     int      `json:"new_pin"`            // new pin (== upstream.version)
	NewVersion int      `json:"new_version"`        // upstream version this delta repins to
}

func (g *Graph) RepinDeltas(promoteUnpinned bool) []RepinDelta {
	if !g.withRefs {
		// Without the source-form refs there is no text to rewrite; only New
		// keeps them.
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
		// A trace list may repeat a ref. The same text is one claim and one
		// rewrite, so it yields one delta; distinct pins on the same target is
		// each their own delta.
		seen := make(map[string]struct{}, len(meta))
		traceSegments := []string{model.AttrTrace}
		for j := range meta {
			edge := meta[j]
			if !edge.isTrace() {
				continue
			}
			dst := targets[j]
			targetID, originalRef := g.ids.str(dst), refs[j]
			if _, dup := seen[originalRef]; dup {
				continue
			}
			seen[originalRef] = struct{}{}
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
					Attr:       model.AttrTrace,
					Segments:   traceSegments,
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
				Attr:       model.AttrTrace,
				Segments:   traceSegments,
				ReqID:      reqID,
				File:       file,
				TargetID:   targetID,
				SourceRef:  originalRef,
				OldPin:     pin,
				NewPin:     current,
				NewVersion: current,
			})
		}

		// Horizontal item-ref pins are repinned with the same direction and
		// suppression rules. Literal dotted keys are top-level YAML and are
		// rewritten; only an actual nested YAML map is deferred.
		itemSeen := make(map[string]struct{})
		lo, hi := g.itemRefOutRange(s)
		for j := lo; j < hi; j++ {
			if g.itemRefFlags[j]&itemRefResolved == 0 {
				continue
			}
			fieldIdx := g.itemRefField[j]
			segments := g.itemRefFieldSegments(fieldIdx)
			attr := g.itemRefFieldPath(fieldIdx)
			// shortcut: an actual nested YAML map is not repinned yet;
			// rewriting an indented YAML map without a YAML-node editor risks
			// corrupting the block, so skip it while rewriting a top-level
			// literal dotted key (e.g. "links.peer:").
			if !g.itemRefIsTopLevelKey(s, segments, attr) {
				continue
			}
			originalRef := g.itemRefRaw[j]
			key := attr + "\x00" + originalRef
			if _, dup := itemSeen[key]; dup {
				continue
			}
			itemSeen[key] = struct{}{}
			dst := g.itemRefDst[j]
			targetID := g.ids.str(dst)
			pin, pinned := int(g.itemRefPin[j]), g.itemRefFlags[j]&itemRefPinned != 0

			if !pinned {
				if !promoteUnpinned || g.itemRefHasPinnedTarget(lo, hi, fieldIdx, dst) {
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
					Attr:       attr,
					Segments:   segments,
					ReqID:      reqID,
					File:       file,
					TargetID:   targetID,
					SourceRef:  originalRef,
					NewPin:     current,
					NewVersion: current,
				})
				continue
			}

			direction, ok := g.pinStatus(s, targetID, pin, true)
			if !ok {
				continue
			}
			current := int(g.nodes[dst].version)
			deltas = append(deltas, RepinDelta{
				Kind:       direction,
				Attr:       attr,
				Segments:   segments,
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
		if deltas[i].SourceRef != deltas[j].SourceRef {
			return deltas[i].SourceRef < deltas[j].SourceRef
		}
		return deltas[i].Attr < deltas[j].Attr
	})
	return deltas
}

// itemRefIsTopLevelKey reports whether an item-ref field is authored as a
// top-level YAML key in the requirement block. A one-segment schema path is
// always top-level; a multi-segment path is top-level only when the block holds
// the literal dotted key (e.g. `links.peer: ...`) rather than a nested map.
// A model build retains the parsed attributes this check reads; a facts build
// has no attributes, so only single-segment fields qualify there.
func (g *Graph) itemRefIsTopLevelKey(slot uint32, segments []string, attr string) bool {
	if len(segments) <= 1 {
		return true
	}
	if !g.hasModel() || int(slot) >= len(g.reqsFlat) {
		return false
	}
	_, ok := g.reqsFlat[slot].Attrs[attr]
	return ok
}

// itemRefHasPinnedTarget reports whether the same field already pins dst, so an
// unpinned repeat is not promoted on top of a pinned claim.
func (g *Graph) itemRefHasPinnedTarget(lo, hi uint32, fieldIdx, dst uint32) bool {
	for j := lo; j < hi; j++ {
		if g.itemRefFlags[j]&itemRefResolved == 0 || g.itemRefFlags[j]&itemRefPinned == 0 {
			continue
		}
		if g.itemRefField[j] == fieldIdx && g.itemRefDst[j] == dst {
			return true
		}
	}
	return false
}
