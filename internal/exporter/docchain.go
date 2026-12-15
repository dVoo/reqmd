package exporter

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// RenderContext holds precomputed document chain and link resolution data
// for cross-document HTML traceability. It is shared by the export and serve commands.
type RenderContext struct {
	root       string
	docs       []model.Document
	pathIndex  map[string]int
	titles     []string
	dirNames   []string
	paths      []string
	tokenIndex *model.TokenIndex
	traces     map[tracePair]int
	// tracesLoaded records whether traces came from LoadTraceGraph or from the
	// lazy document-attribute fallback; production callers load the graph.
	tracesLoaded bool
	// filtered marks a --filter view: planned (declared, zero-trace) edges are
	// not part of the chain at all, so tier BFS and rendering agree.
	filtered bool
}

type tracePair struct{ src, dst int }

type chainRel struct {
	other     int
	declared  bool
	explicit  bool
	count     int
	violation bool
	planned   bool
}

// NewRenderContext precomputes the cross-document chain data. Page names come
// from OutputPaths, so the chain and the written files always agree about
// collision-triggered disambiguation. Upstream relations resolve through the
// document-id/type token index; real cross-document trace pairs come from
// LoadTraceGraph in production, with a lazy document-attribute fallback for
// model-only callers.
func NewRenderContext(docs []model.Document, root string) (*RenderContext, error) {
	outPaths := OutputPaths(docs)
	rctx := &RenderContext{
		root:       root,
		docs:       docs,
		pathIndex:  make(map[string]int, len(docs)),
		titles:     make([]string, len(docs)),
		dirNames:   make([]string, len(docs)),
		paths:      make([]string, len(docs)),
		tokenIndex: model.NewTokenIndex(docs),
	}
	for i := range docs {
		doc := &docs[i]
		rctx.pathIndex[filepath.Clean(doc.Path)] = i
		rctx.titles[i] = docTitle(*doc)
		rctx.dirNames[i] = filepath.Base(doc.Path)
		rctx.paths[i] = outPaths[doc.Path]
	}
	return rctx, nil
}

// SetFiltered scopes the chain to a --filter view. Planned cards (an explicit
// document-id upstream target with no real traces) describe documents outside
// the filter's real evidence, so a filtered chain omits them from the tiers and
// from the BFS that builds them. serve never filters, so it never calls this.
func (r *RenderContext) SetFiltered(filtered bool) {
	if r != nil {
		r.filtered = filtered
	}
}

// LoadTraceGraph replaces the document-attribute fallback with the graph's
// resolved trace edges. It lets serve (whose documents carry no content tree)
// and filtered exports show the same trace counts the graph checks see.
func (r *RenderContext) LoadTraceGraph(g graph.QueryGraph) {
	if r == nil || g == nil {
		return
	}
	docCount := g.DocCount()
	graphToDoc := make([]int, docCount)
	for i := range graphToDoc {
		graphToDoc[i] = -1
	}
	for i := 0; i < docCount; i++ {
		summary := g.DocSummary(uint32(i))
		if idx, ok := r.pathIndex[filepath.Clean(summary.Dir)]; ok {
			graphToDoc[i] = idx
		}
	}
	traces := make(map[tracePair]int)
	for i := 0; i < docCount; i++ {
		src := graphToDoc[i]
		if src < 0 || r.docs[src].Synthetic {
			continue
		}
		start, count := g.DocNodeRange(uint32(i))
		for slot := start; slot < start+count; slot++ {
			if g.Synthetic(slot) || !g.InFilter(slot) {
				continue
			}
			for _, edge := range g.Outbound(slot) {
				if edge.Parent || g.Synthetic(edge.Node) || !g.InFilter(edge.Node) {
					continue
				}
				dstGraph := g.DocIndex(edge.Node)
				if int(dstGraph) >= docCount {
					continue
				}
				dst := graphToDoc[dstGraph]
				if dst < 0 || dst == src || r.docs[dst].Synthetic {
					continue
				}
				traces[tracePair{src: src, dst: dst}]++
			}
		}
	}
	r.traces = traces
	r.tracesLoaded = true
}

// ensureTraces computes the document-attribute fallback lazily for callers
// that never call LoadTraceGraph (for example model-only tests). Production
// export and serve load the graph first, so this fallback pass never runs
// there.
func (r *RenderContext) ensureTraces() {
	if r.tracesLoaded {
		return
	}
	r.traces = r.computeDocTraces()
	r.tracesLoaded = true
}

// computeDocTraces counts real cross-document trace pairs directly from the
// parsed documents: for every requirement's trace attribute, resolve the target
// requirement and increment the (source document, target document) pair when
// the two differ. Duplicate IDs and qualified refs follow the graph's rules:
// the first surviving declaration owns the ID tree-wide, and a qualified ref
// resolves only when that owner is the document its prefix names.
func (r *RenderContext) computeDocTraces() map[tracePair]int {
	traces := make(map[tracePair]int)
	byDocID := make(map[string]int)
	owner := make(map[string]int)
	for i := range r.docs {
		doc := &r.docs[i]
		if doc.Synthetic {
			continue
		}
		if doc.XReqmd != nil && doc.XReqmd.DocumentID != "" {
			if _, exists := byDocID[doc.XReqmd.DocumentID]; !exists {
				byDocID[doc.XReqmd.DocumentID] = i
			}
		}
		for _, req := range doc.Requirements() {
			if _, exists := owner[req.ID]; !exists {
				owner[req.ID] = i
			}
		}
	}
	for i := range r.docs {
		doc := &r.docs[i]
		if doc.Synthetic {
			continue
		}
		for _, req := range doc.Requirements() {
			for _, ref := range model.AttrStrings(req.Attrs, model.AttrTrace) {
				bare, _, _ := model.StripPin(ref)
				target := -1
				if prefix, id, found := strings.Cut(bare, "/"); found {
					if di, ok := byDocID[prefix]; ok && owner[id] == di {
						target = di
					}
				} else if di, ok := owner[bare]; ok {
					target = di
				}
				if target >= 0 && target != i {
					traces[tracePair{src: i, dst: target}]++
				}
			}
		}
	}
	return traces
}

// matchesUpstream reports whether dst is matched by at least one upstream token
// of src.
func (r *RenderContext) matchesUpstream(src, dst int) bool {
	xr := r.docs[src].XReqmd
	if xr == nil {
		return false
	}
	for _, token := range xr.Upstream {
		for _, idx := range r.tokenIndex.Resolve(token) {
			if idx == dst {
				return true
			}
		}
	}
	return false
}

// relations builds the declared-token and real-trace relations between the
// frontier document and its neighbours, filtered by the hybrid card rules:
// real trace pairs are kept with their count; explicit document-id upstream
// targets with zero real traces are kept as planned; type tokens with zero real
// traces are omitted. upstream=true returns docs that are upstream of src;
// upstream=false returns docs downstream of dst (whose upstream tokens point at
// dst, or that trace to dst).
func (r *RenderContext) relations(src int, upstream bool) []chainRel {
	r.ensureTraces()
	byOther := make(map[int]*chainRel)
	var order []int
	add := func(other int, declared, explicit bool) *chainRel {
		rel := byOther[other]
		if rel == nil {
			rel = &chainRel{other: other}
			byOther[other] = rel
			order = append(order, other)
		}
		rel.declared = rel.declared || declared
		rel.explicit = rel.explicit || explicit
		return rel
	}

	if upstream {
		if xr := r.docs[src].XReqmd; xr != nil {
			for _, token := range xr.Upstream {
				explicit := r.tokenIndex.IsDocumentID(token)
				for _, other := range r.tokenIndex.Resolve(token) {
					if other == src {
						continue
					}
					add(other, true, explicit)
				}
			}
		}
		for other := range r.docs {
			if other == src {
				continue
			}
			if r.traces[tracePair{src: src, dst: other}] > 0 {
				add(other, false, false)
			}
		}
	} else {
		for other := range r.docs {
			if other == src {
				continue
			}
			xr := r.docs[other].XReqmd
			if xr != nil {
				for _, token := range xr.Upstream {
					explicit := r.tokenIndex.IsDocumentID(token)
					for _, target := range r.tokenIndex.Resolve(token) {
						if target == src {
							add(other, true, explicit)
						}
					}
				}
			}
			if r.traces[tracePair{src: other, dst: src}] > 0 {
				add(other, false, false)
			}
		}
	}

	out := make([]chainRel, 0, len(order))
	for _, other := range order {
		rel := *byOther[other]
		if upstream {
			rel.count = r.traces[tracePair{src: src, dst: other}]
		} else {
			rel.count = r.traces[tracePair{src: other, dst: src}]
		}
		if rel.count > 0 {
			if upstream {
				rel.violation = !r.matchesUpstream(src, other)
			} else {
				rel.violation = !r.matchesUpstream(other, src)
			}
			out = append(out, rel)
			continue
		}
		// Zero real traces: a document-id token is planned (still part of the
		// unfiltered chain), a type token is omitted entirely. A filtered view
		// drops planned edges before BFS, so tiers never route through a card
		// the filtered page refuses to render.
		if !rel.declared || !rel.explicit || r.filtered {
			continue
		}
		rel.planned = true
		out = append(out, rel)
	}
	return out
}

// ChainCard represents a single document in the chain graph visualization.
type ChainCard struct {
	Title      string // document title (parsed h1, or schema title, or dirName if empty)
	Path       string // output HTML path (empty for current doc, or unknown)
	DirName    string // directory basename, shown on the card
	DocDir     string // full document directory path, the identity used to resolve Path
	IsCurrent  bool   // true for the doc this graph was built for
	IsExternal bool   // true for docs marked x-reqmd.external: true
	// TraceCount is the number of real cross-document trace pairs along the
	// relation that placed this card in the chain.
	TraceCount int
	// Violating marks real traces that violate the source document's upstream
	// declaration.
	Violating bool
	// Planned marks an explicit document-id upstream target with zero real
	// traces: shown muted, and hidden while a filter is active.
	Planned bool
}

// ChainTier is a horizontal row of docs at the same trace distance.
type ChainTier struct {
	Label string
	Cards []ChainCard
	Level int
}

// DocChainGraph is the full tiered document graph for a single current doc.
// It is the source of truth for the Confluence-Flow visualization.
type DocChainGraph struct {
	Upstream   []ChainTier // tiers with negative levels, ordered from farthest (lowest) to nearest (highest)
	Current    ChainCard   // the doc the graph was built for
	Downstream []ChainTier // tiers with positive levels, ordered from nearest (level 1) to farthest
}

// HasContent reports whether the graph has any tier that should be rendered.
func (g DocChainGraph) HasContent() bool {
	return len(g.Upstream) > 0 || len(g.Downstream) > 0
}

// withoutPlanned returns a copy with planned cards removed and tiers emptied by
// that removal dropped. A filtered view hides planned cards because they
// describe documents outside the filter's real trace evidence.
func (g DocChainGraph) withoutPlanned() DocChainGraph {
	filter := func(tiers []ChainTier) []ChainTier {
		var out []ChainTier
		for _, tier := range tiers {
			cards := make([]ChainCard, 0, len(tier.Cards))
			for _, card := range tier.Cards {
				if card.Planned {
					continue
				}
				cards = append(cards, card)
			}
			if len(cards) == 0 {
				continue
			}
			tier.Cards = cards
			out = append(out, tier)
		}
		return out
	}
	g.Upstream = filter(g.Upstream)
	g.Downstream = filter(g.Downstream)
	return g
}

// BuildChainGraph constructs the tiered document trace graph for the given doc.
//
// Upstream tiers (negative levels) are computed by BFS outward from the current
// doc following resolved upstream tokens and real cross-document traces. Docs at
// the same shortest distance are grouped into a single horizontal tier so
// parallel branches at the same level render side-by-side. External docs are
// flagged so the renderer can mark them.
//
// Downstream tiers are computed symmetrically by BFS following inverted
// relations (docs whose upstream tokens resolve to the current doc, or any
// other already-reached downstream doc, plus real traces toward it).
//
// Self-references and visited nodes are tracked globally to terminate cycles.
func (r *RenderContext) BuildChainGraph(doc model.Document) DocChainGraph {
	idx, ok := r.pathIndex[filepath.Clean(doc.Path)]
	if !ok {
		return DocChainGraph{}
	}
	current := ChainCard{
		Title:     r.titles[idx],
		Path:      "",
		DirName:   r.dirNames[idx],
		DocDir:    r.docs[idx].Path,
		IsCurrent: true,
	}

	g := DocChainGraph{Current: current}

	// ── Upstream BFS ──
	visited := make([]bool, len(r.docs))
	visited[idx] = true
	frontier := []int{idx}
	distance := 0
	for len(frontier) > 0 {
		distance--
		nextFrontier := []int{}
		tier := ChainTier{
			Level: distance,
			Label: upstreamTierLabel(distance),
		}
		for _, cur := range frontier {
			for _, rel := range r.relations(cur, true) {
				if visited[rel.other] {
					continue
				}
				visited[rel.other] = true
				nextFrontier = append(nextFrontier, rel.other)
				tier.Cards = append(tier.Cards, r.chainCard(rel))
			}
		}
		if len(tier.Cards) > 0 {
			g.Upstream = append(g.Upstream, tier)
		}
		frontier = nextFrontier
	}

	// Upstream tiers read closest-first; render farthest at top, closest just
	// above the current document.
	for i, j := 0, len(g.Upstream)-1; i < j; i, j = i+1, j-1 {
		g.Upstream[i], g.Upstream[j] = g.Upstream[j], g.Upstream[i]
	}

	// ── Downstream BFS ──
	visited = make([]bool, len(r.docs))
	visited[idx] = true
	frontier = []int{idx}
	distance = 0
	for len(frontier) > 0 {
		distance++
		nextFrontier := []int{}
		tier := ChainTier{
			Level: distance,
			Label: downstreamTierLabel(distance),
		}
		for _, cur := range frontier {
			for _, rel := range r.relations(cur, false) {
				if visited[rel.other] {
					continue
				}
				visited[rel.other] = true
				nextFrontier = append(nextFrontier, rel.other)
				tier.Cards = append(tier.Cards, r.chainCard(rel))
			}
		}
		if len(tier.Cards) > 0 {
			g.Downstream = append(g.Downstream, tier)
		}
		frontier = nextFrontier
	}

	return g
}

func (r *RenderContext) chainCard(rel chainRel) ChainCard {
	doc := &r.docs[rel.other]
	return ChainCard{
		Title:      r.titles[rel.other],
		Path:       r.paths[rel.other],
		DirName:    r.dirNames[rel.other],
		DocDir:     doc.Path,
		IsCurrent:  false,
		IsExternal: doc.XReqmd != nil && doc.XReqmd.External,
		TraceCount: rel.count,
		Violating:  rel.violation,
		Planned:    rel.planned,
	}
}

func upstreamTierLabel(level int) string {
	return tierLabel("Upstream", -level, "above")
}

func downstreamTierLabel(level int) string {
	return tierLabel("Downstream", level, "below")
}

// tierLabel formats a chain tier header: the bare noun at one level of
// distance, otherwise "<noun> · N levels <direction>".
func tierLabel(noun string, levels int, direction string) string {
	if levels == 1 {
		return noun
	}
	return fmt.Sprintf("%s · %d levels %s", noun, levels, direction)
}

// eachChainCard calls fn for every card in the graph's upstream and
// downstream tiers (never the current card). Shared by the three card
// path-rewriting functions below.
func eachChainCard(g *DocChainGraph, fn func(*ChainCard)) {
	if g == nil {
		return
	}
	for _, tiers := range [][]ChainTier{g.Upstream, g.Downstream} {
		for i := range tiers {
			for j := range tiers[i].Cards {
				fn(&tiers[i].Cards[j])
			}
		}
	}
}

// ResolveChainOutputs replaces every non-current card's Path — which the
// render context seeds with the flat output file name (e.g.
// "01-stakeholder-requirements.html") — with the real output path for that
// document, as reported by outPath(docDir). Callers know where each page
// is actually written (flat into an output dir, or into each document's own
// dir), so they supply the mapping. The map is keyed on the card's full
// document directory (model.Document.Path), never its leaf name: two documents
// may share a leaf name and still resolve to different pages. The current doc
// keeps its empty Path so it renders as a same-page card, not a self link.
// Relative card paths are then produced by RelativizeChainGraph.
func ResolveChainOutputs(g *DocChainGraph, outPath func(docDir string) string) {
	if outPath == nil {
		return
	}
	eachChainCard(g, func(c *ChainCard) {
		if c.IsCurrent || c.DocDir == "" {
			return
		}
		c.Path = outPath(c.DocDir)
	})
}

// RelativizeChainGraph rewrites every non-current card's Path to be
// relative to baseDir. This is a free function (not a method) so callers
// in other packages can use it without exposing the unexported fields
// of DocChainGraph. The result feeds an href, so it is slash-separated on
// every platform.
func RelativizeChainGraph(g *DocChainGraph, baseDir string) {
	eachChainCard(g, func(c *ChainCard) {
		if c.IsCurrent || c.Path == "" {
			return
		}
		if rel, err := filepath.Rel(baseDir, c.Path); err == nil {
			c.Path = filepath.ToSlash(rel)
		}
	})
}

// BasenameChainGraph collapses every non-current card's Path to its
// basename. Useful when all HTML files are served at a single URL root
// (the dev server).
func BasenameChainGraph(g *DocChainGraph) {
	eachChainCard(g, func(c *ChainCard) {
		if c.IsCurrent || c.Path == "" {
			return
		}
		c.Path = filepath.Base(c.Path)
	})
}
