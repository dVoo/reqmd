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
)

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
