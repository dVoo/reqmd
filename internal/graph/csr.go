package graph

// Per-edge flags. An outbound edge either comes from a `trace` reference or
// from the heading hierarchy (ParentID, appended after the trace refs). The
// adjacency keeps both, because the export shows the heading nesting, but every
// check that reasons about references — circular, coverage, disjoint-attribute
// and version-pin — must walk trace edges only: a parent edge is not a
// reference to anything.
const (
	edgePinned uint8 = 1 << iota
	edgeParent
)

// outEdgeMeta is one outbound edge's state, aligned with edgeCSR.outTargets.
type outEdgeMeta struct {
	// pin is the authored ~N pin; meaningful only when edgePinned is set. It is
	// 64-bit for the same reason CachedNode.version is.
	pin   int64
	flags uint8
}

// isTrace reports whether the edge comes from a `trace` reference.
func (m outEdgeMeta) isTrace() bool { return m.flags&edgeParent == 0 }

// stagedEdge is one resolved outbound edge before it is sorted into CSR order.
// The wiring pass appends edges in (slot, declaration) order, so the CSR build
// is a counting sort that keeps that order within each node — the order a
// serial build has always produced.
type stagedEdge struct {
	// ref is the source-form reference, retained when the build kept the
	// authored text (repin rewrites it in place).
	ref  string
	meta outEdgeMeta
	src  uint32
	dst  uint32
}

// edgeCSR is the graph's adjacency in compressed-sparse-row form: outbound
// edges grouped per source slot and inbound edges grouped per target slot, each
// direction two dense arrays plus an offsets array of length nodes+1. A lookup
// is one bounds pair and a subslice, so a node carries no slice of its own.
type edgeCSR struct {
	outOffsets []uint32
	outTargets []uint32
	outMeta    []outEdgeMeta
	outRefs    []string // per-edge source-form refs; nil when the build kept none
	inOffsets  []uint32
	inSources  []uint32
}

// build assembles both directions from the staged edge list in nodes slots,
// keeping the source-form ref of every edge when withRefs is set.
func (c *edgeCSR) build(staged []stagedEdge, nodes int, withRefs bool) {
	c.outOffsets = make([]uint32, nodes+1)
	for i := range staged {
		c.outOffsets[staged[i].src+1]++
	}
	for i := 1; i <= nodes; i++ {
		c.outOffsets[i] += c.outOffsets[i-1]
	}
	c.outTargets = make([]uint32, len(staged))
	c.outMeta = make([]outEdgeMeta, len(staged))
	if withRefs {
		c.outRefs = make([]string, len(staged))
	}
	cursor := make([]uint32, nodes)
	copy(cursor, c.outOffsets[:nodes])
	for i := range staged {
		e := &staged[i]
		j := cursor[e.src]
		cursor[e.src] = j + 1
		c.outTargets[j] = e.dst
		c.outMeta[j] = e.meta
		if withRefs {
			c.outRefs[j] = e.ref
		}
	}

	// The reverse direction is built from the finished outbound adjacency, in
	// source slot order and then that source's own edge order: the order the
	// serial build appended inbound entries in.
	c.inOffsets = make([]uint32, nodes+1)
	for src := range nodes {
		for k := c.outOffsets[src]; k < c.outOffsets[src+1]; k++ {
			c.inOffsets[c.outTargets[k]+1]++
		}
	}
	for i := 1; i <= nodes; i++ {
		c.inOffsets[i] += c.inOffsets[i-1]
	}
	c.inSources = make([]uint32, len(staged))
	for i := range cursor {
		cursor[i] = c.inOffsets[i]
	}
	for src := range nodes {
		for k := c.outOffsets[src]; k < c.outOffsets[src+1]; k++ {
			dst := c.outTargets[k]
			c.inSources[cursor[dst]] = uint32(src)
			cursor[dst]++
		}
	}
}

// outs returns slot's outbound targets and their edge state, in declaration
// order.
func (c *edgeCSR) outs(slot uint32) ([]uint32, []outEdgeMeta) {
	lo, hi := c.outOffsets[slot], c.outOffsets[slot+1]
	return c.outTargets[lo:hi], c.outMeta[lo:hi]
}

// tracesTo reports whether src has a declared trace edge to dst, as opposed to
// only the heading-hierarchy parent edge. The reverse adjacency carries no edge
// state, so an inbound-walking check asks the source's own outbound edges.
func (g *Graph) tracesTo(src, dst uint32) bool {
	targets, meta := g.edges.outs(src)
	for i := range targets {
		if targets[i] == dst && meta[i].isTrace() {
			return true
		}
	}
	return false
}

// ins returns the slots that trace to slot, in document order.
func (c *edgeCSR) ins(slot uint32) []uint32 {
	return c.inSources[c.inOffsets[slot]:c.inOffsets[slot+1]]
}

// outEdges returns slot's outbound targets, their edge state and their
// source-form refs (nil when the build kept none), in declaration order.
func (c *edgeCSR) outEdges(slot uint32) ([]uint32, []outEdgeMeta, []string) {
	lo, hi := c.outOffsets[slot], c.outOffsets[slot+1]
	if len(c.outRefs) == 0 {
		return c.outTargets[lo:hi], c.outMeta[lo:hi], nil
	}
	return c.outTargets[lo:hi], c.outMeta[lo:hi], c.outRefs[lo:hi]
}

// outIDs returns slot's outbound targets as requirement IDs.
func (g *Graph) outIDs(slot uint32) []string {
	targets, _ := g.edges.outs(slot)
	if len(targets) == 0 {
		return nil
	}
	ids := make([]string, len(targets))
	for i, dst := range targets {
		ids[i] = g.ids.str(dst)
	}
	return ids
}

// inIDs returns the requirement IDs that trace to slot.
func (g *Graph) inIDs(slot uint32) []string {
	sources := g.edges.ins(slot)
	if len(sources) == 0 {
		return nil
	}
	ids := make([]string, len(sources))
	for i, src := range sources {
		ids[i] = g.ids.str(src)
	}
	return ids
}

// firstPinOccurrence reports whether edge j is the first pinned edge naming its
// target with its pin. A trace list may repeat a target, and each distinct pin
// is its own claim, so every one of them is checked and repinned; an exact
// repeat of the same (target, pin) is the same claim and counts once. Trace
// lists repeat a target only in hand-written specs, so the scan runs over a
// handful of entries.
func firstPinOccurrence(targets []uint32, meta []outEdgeMeta, j int) bool {
	for k := range j {
		if targets[k] == targets[j] && meta[k].flags&edgePinned != 0 && meta[k].pin == meta[j].pin {
			return false
		}
	}
	return true
}

// hasPinnedEdge reports whether any pinned edge of targets names dst. An
// unpinned repeat of an already-pinned target is not an "unpinned pin" to
// promote, so the promote path must skip it.
func hasPinnedEdge(targets []uint32, meta []outEdgeMeta, dst uint32) bool {
	for k := range meta {
		if targets[k] == dst && meta[k].flags&edgePinned != 0 {
			return true
		}
	}
	return false
}
