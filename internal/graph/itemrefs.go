package graph

// Horizontal item-ref storage and queries.
//
// A JSON Schema property declared `format: item-ref` links two requirements
// horizontally (for example a software requirement depending on a peer in
// another subsystem). These links are deliberately not trace edges: they live
// in a separate side table so every vertical check (undeclared-upstream,
// requires-trace-from coverage, circular, disjoint, verdict rollup) never sees
// them. The side table keeps parallel slices and an out/in offset pair, so the
// node record stays pointer-free and no per-node slice is allocated.

import (
	"fmt"
	"slices"
	"strings"
)

const (
	itemRefPinned uint8 = 1 << iota
	itemRefResolved
)

// itemRefFieldMeta is one item-ref field's display path and schema segments.
type itemRefFieldMeta struct {
	path     string
	segments []string
}

// stagedItemRef is one item-ref value resolved during wiring, before it is
// placed in the side table.
type stagedItemRef struct {
	raw   string
	src   uint32
	dst   uint32
	field uint32
	pin   int64
	flags uint8
}

// ItemRefView is one horizontal item-ref link as a query reports it. Ref is
// the authored reference (including a `~N` pin), Field is the attribute path,
// and Target is the resolved target slot (valid when Resolved is true).
type ItemRefView struct {
	Field     string
	Ref       string
	SourceID  string
	TargetID  string
	Source    uint32
	Target    uint32
	Version   int
	Pin       int
	Pinned    bool
	Resolved  bool
	Direction string
}

func itemRefSegmentsKey(segments []string) string {
	return strings.Join(segments, "\x00")
}

// indexItemRefFields registers every item-ref field named by the projected
// requirement facts, in first-seen slot order. It runs serially before the
// parallel wiring pass so the workers only read the table.
func (b *buildState) indexItemRefFields() {
	g := b.g
	for _, f := range b.flat {
		for _, ir := range f.ItemRefs {
			segments := ir.Segments
			path := ir.Field
			if path == "" {
				path = ir.Path
			}
			if len(segments) == 0 {
				if path == "" {
					continue
				}
				segments = []string{path}
			}
			if path == "" {
				path = strings.Join(segments, ".")
			}
			key := itemRefSegmentsKey(segments)
			if _, ok := b.itemFieldIDs[key]; ok {
				continue
			}
			id := uint32(len(g.itemRefFields))
			b.itemFieldIDs[key] = id
			g.itemRefFields = append(g.itemRefFields, itemRefFieldMeta{
				path:     path,
				segments: slices.Clone(segments),
			})
		}
	}
}

// assembleItemRefs moves the staged horizontal refs into the graph's side
// table and builds the reverse (inbound) index. Records arrive in slot then
// declaration order, so the outbound offsets are a direct prefix sum.
func (b *buildState) assembleItemRefs() {
	g := b.g
	n := len(g.nodes)
	staged := b.itemStaged

	g.itemRefSrc = make([]uint32, len(staged))
	g.itemRefDst = make([]uint32, len(staged))
	g.itemRefField = make([]uint32, len(staged))
	g.itemRefPin = make([]int64, len(staged))
	g.itemRefFlags = make([]uint8, len(staged))
	g.itemRefRaw = make([]string, len(staged))
	g.itemRefOutOffsets = make([]uint32, n+1)
	for i := range staged {
		s := &staged[i]
		g.itemRefSrc[i] = s.src
		g.itemRefDst[i] = s.dst
		g.itemRefField[i] = s.field
		g.itemRefPin[i] = s.pin
		g.itemRefFlags[i] = s.flags
		g.itemRefRaw[i] = s.raw
		if int(s.src) < n {
			g.itemRefOutOffsets[s.src+1]++
		}
	}
	for i := 1; i <= n; i++ {
		g.itemRefOutOffsets[i] += g.itemRefOutOffsets[i-1]
	}

	g.itemRefInOffsets = make([]uint32, n+1)
	resolvedCount := 0
	for i := range staged {
		s := &staged[i]
		if s.flags&itemRefResolved == 0 {
			continue
		}
		resolvedCount++
		if int(s.dst) < n {
			g.itemRefInOffsets[s.dst+1]++
		}
	}
	for i := 1; i <= n; i++ {
		g.itemRefInOffsets[i] += g.itemRefInOffsets[i-1]
	}
	g.itemRefInIdx = make([]uint32, resolvedCount)
	cursor := make([]uint32, n)
	copy(cursor, g.itemRefInOffsets[:n])
	for i := range staged {
		s := &staged[i]
		if s.flags&itemRefResolved == 0 || int(s.dst) >= n {
			continue
		}
		j := cursor[s.dst]
		g.itemRefInIdx[j] = uint32(i)
		cursor[s.dst]++
	}
}

func (g *Graph) itemRefFieldPath(fieldIdx uint32) string {
	if int(fieldIdx) < len(g.itemRefFields) {
		return g.itemRefFields[fieldIdx].path
	}
	return ""
}

func (g *Graph) itemRefFieldSegments(fieldIdx uint32) []string {
	if int(fieldIdx) < len(g.itemRefFields) {
		return g.itemRefFields[fieldIdx].segments
	}
	return nil
}

// OutboundItemRefs returns a requirement's horizontal item-ref values in
// declaration order. Unresolved targets are included with Resolved false so
// the renderer can show their broken state; they never enter the trace graph.
func (g *Graph) OutboundItemRefs(idx uint32) []ItemRefView {
	if !g.validNode(idx) || int(idx)+1 >= len(g.itemRefOutOffsets) {
		return nil
	}
	lo, hi := g.itemRefOutOffsets[idx], g.itemRefOutOffsets[idx+1]
	if lo == hi {
		return nil
	}
	sourceID := g.ids.str(idx)
	out := make([]ItemRefView, 0, hi-lo)
	for j := lo; j < hi; j++ {
		pin := int(g.itemRefPin[j])
		pinned := g.itemRefFlags[j]&itemRefPinned != 0
		resolved := g.itemRefFlags[j]&itemRefResolved != 0
		view := ItemRefView{
			Field:    g.itemRefFieldPath(g.itemRefField[j]),
			Ref:      g.itemRefRaw[j],
			SourceID: sourceID,
			Source:   idx,
			Pin:      pin,
			Pinned:   pinned,
			Resolved: resolved,
		}
		if resolved {
			dst := g.itemRefDst[j]
			view.Target = dst
			view.TargetID = g.ids.str(dst)
			view.Version = int(g.nodes[dst].version)
			if dir, ok := g.pinStatus(idx, view.TargetID, pin, pinned); ok {
				view.Direction = dir
			}
		}
		out = append(out, view)
	}
	return out
}

// InboundItemRefs returns every resolved horizontal item-ref pointing at idx,
// in source slot order and declaration order within a source.
func (g *Graph) InboundItemRefs(idx uint32) []ItemRefView {
	if !g.validNode(idx) || int(idx)+1 >= len(g.itemRefInOffsets) {
		return nil
	}
	lo, hi := g.itemRefInOffsets[idx], g.itemRefInOffsets[idx+1]
	if lo == hi {
		return nil
	}
	targetID := g.ids.str(idx)
	targetVersion := int(g.nodes[idx].version)
	out := make([]ItemRefView, 0, hi-lo)
	for k := lo; k < hi; k++ {
		j := g.itemRefInIdx[k]
		src := g.itemRefSrc[j]
		pin := int(g.itemRefPin[j])
		pinned := g.itemRefFlags[j]&itemRefPinned != 0
		view := ItemRefView{
			Field:    g.itemRefFieldPath(g.itemRefField[j]),
			Ref:      g.itemRefRaw[j],
			SourceID: g.ids.str(src),
			TargetID: targetID,
			Source:   src,
			Target:   idx,
			Version:  targetVersion,
			Pin:      pin,
			Pinned:   pinned,
			Resolved: true,
		}
		if dir, ok := g.pinStatus(src, targetID, pin, pinned); ok {
			view.Direction = dir
		}
		out = append(out, view)
	}
	return out
}

// itemRefBrokenFinding is the broken-ref finding for an unresolved horizontal
// item-ref value. The message names the attribute field and the missing target,
// keeping the doc-id/bare distinction in the wording.
func itemRefBrokenFinding(slot uint32, id, file string, fieldPath, bareRef string, qualified bool, prefix string) CheckResult {
	msg := fmt.Sprintf("attribute %q: target %q not found", fieldPath, bareRef)
	if qualified {
		msg += fmt.Sprintf(" in document-id %q", prefix)
	}
	return CheckResult{
		Level:   LevelError,
		Code:    CodeBrokenRef,
		ReqID:   id,
		File:    file,
		Message: msg,
	}
}

// itemRefOutRange returns the side-table range of one slot's outbound item refs.
func (g *Graph) itemRefOutRange(slot uint32) (lo, hi uint32) {
	if int(slot)+1 >= len(g.itemRefOutOffsets) {
		return 0, 0
	}
	return g.itemRefOutOffsets[slot], g.itemRefOutOffsets[slot+1]
}
