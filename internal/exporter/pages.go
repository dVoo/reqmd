package exporter

import (
	"bufio"
	"fmt"
	"html"
	"io"
	"sort"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// Pagination contract (spec §3.4): above the threshold a document renders as
// pages of PageSize requirements, each page holding whole top-level subtrees so
// a section is never split across two pages.
const (
	// DefaultPaginationThreshold is where a document starts paginating. At
	// roughly 2 KB per requirement a 2,000-requirement document stays under
	// 5 MB per page; the previous 25,000 threshold rendered a 62 MB page for a
	// document that sat just under it.
	DefaultPaginationThreshold = 2_000
	DefaultPageSize            = 1_000
	// DefaultSearchThreshold is where the project home stops embedding the
	// inline cross-document search payload. It is deliberately separate from
	// pagination: a 10k-requirement project keeps its offline search while its
	// documents paginate.
	DefaultSearchThreshold = 25_000
)

// RenderHooks parameterizes the shared page renderer so `export html` and
// `reqmd serve` render from the same code with different URL and data sources.
type RenderHooks struct {
	// PageURL formats the link to page p (1-based) of a document page.
	// export html -> "<slug>-requirements.html" / "<slug>-requirements-p2.html";
	// serve -> "/<slug>-requirements.html?page=2".
	PageURL func(docSlug string, page int) string

	// LoadDocBodies supplies a document's bodies on demand for the given
	// graph document index, so a snapshot that dropped `KeepBodies` can still
	// render the reading view. Nil means the caller already passed the bodies.
	LoadDocBodies func(docIdx uint32) (model.Document, error)

	// SearchEndpoint, when set, wires the project search input to
	// fetch(SearchEndpoint + "?q=...") instead of an inline JS payload.
	SearchEndpoint string

	// LiveReloadScript injects the live-reload snippet (serve only).
	LiveReloadScript bool

	// PaginationThreshold and PageSize default to
	// DefaultPaginationThreshold and DefaultPageSize when not positive.
	PaginationThreshold int
	PageSize            int
	// SearchThreshold defaults to DefaultSearchThreshold and decides whether
	// the project home embeds its search payload.
	SearchThreshold int

	// NoPagination forces one page per document regardless of size, which is
	// what `export html --single-file` keeps for archival output.
	NoPagination bool

	// PageByRank slices a paginated document into fixed requirement-count pages
	// by document rank instead of packing whole top-level subtrees. `serve` uses
	// it because a requirement's page must be one graph read (PageOf), never a
	// tree walk; `export html` packs subtrees so a section is never split.
	PageByRank bool

	// Graph, when set, makes the project home derive its queues from the graph's
	// query surface instead of a whole-tree Analysis (serve).
	Graph graph.QueryGraph

	// QueueHref, when set, is the deep link a project-home queue item points at
	// (serve adds the page and keeps the queue's URL state).
	QueueHref func(docPath, reqID, query string) string
}

// threshold is the requirement count above which a document paginates.
func (h RenderHooks) threshold() int {
	if h.PaginationThreshold > 0 {
		return h.PaginationThreshold
	}
	return DefaultPaginationThreshold
}

// pageSize is the requirement count one paginated page holds.
func (h RenderHooks) pageSize() int {
	if h.PageSize > 0 {
		return h.PageSize
	}
	return DefaultPageSize
}

// searchOmitted reports whether the project home must leave the inline search
// payload out and rely on the live endpoint instead.
func (h RenderHooks) searchOmitted(total int) bool {
	limit := h.SearchThreshold
	if limit <= 0 {
		limit = DefaultSearchThreshold
	}
	return total > limit
}

// paginate is the page count above the threshold, independent of their size.
func (h RenderHooks) paginate(reqCount int) bool {
	return !h.NoPagination && reqCount > h.threshold()
}

// Paginates reports whether a tree with reqCount requirements renders as multiple
// pages under these hooks.
func (h RenderHooks) Paginates(reqCount int) bool { return h.paginate(reqCount) }

// SearchOmitted reports whether the project home must leave the inline search
// payload out. Callers that wire an endpoint ask this, not Paginates.
func (h RenderHooks) SearchOmitted(total int) bool { return h.searchOmitted(total) }

// DocPageSpec is everything one document page render needs. Page is 1-based;
// a document below the pagination threshold renders as exactly one page.
type DocPageSpec struct {
	Analysis    *Analysis
	Doc         model.Document
	DocIdx      uint32
	Properties  []string
	Boundary    model.DocBoundary
	Chain       DocChainGraph
	ResolveLink func(string) string
	Slug        string
	Page        int
	Hooks       RenderHooks
}

// docPage is one page's slice of a document: whole top-level subtrees, in
// document order.
type docPage struct {
	Nodes        []*model.Node
	Requirements int
}

// documentPages slices a document into render pages. Below the threshold — and
// for a document that is empty — it returns the document's own node slice in a
// single page, so the render path stays byte-identical.
func documentPages(doc model.Document, h RenderHooks) []docPage {
	if !h.paginate(len(doc.Requirements())) {
		return []docPage{{Nodes: doc.Nodes, Requirements: len(doc.Requirements())}}
	}
	size := h.pageSize()
	if h.PageByRank {
		return rankPages(doc, size)
	}
	pages := []docPage{}
	cur := docPage{}
	for _, n := range doc.Nodes {
		count := len(treeRequirements(n))
		if cur.Requirements > 0 && cur.Requirements+count > size {
			pages = append(pages, cur)
			cur = docPage{}
		}
		cur.Nodes = append(cur.Nodes, n)
		cur.Requirements += count
	}
	if len(cur.Nodes) > 0 || len(pages) == 0 {
		pages = append(pages, cur)
	}
	return pages
}

// rankPages slices a document into pages of exactly `size` requirements in
// document rank order. A section that spans a page boundary keeps its heading on
// both pages, pruned to that page's requirements.
func rankPages(doc model.Document, size int) []docPage {
	total := len(doc.Requirements())
	pages := make([]docPage, 0, (total+size-1)/size)
	for lo := 0; lo < total; lo += size {
		hi := min(lo+size, total)
		pages = append(pages, docPage{Nodes: clampPage(doc.Nodes, 0, lo, hi), Requirements: hi - lo})
	}
	return pages
}

// clampPage keeps the nodes whose requirement rank falls in [lo, hi). A
// requirement node is kept whole, a section keeps a shallow copy pruned to the
// page, and a node without requirements belongs to the page its position falls
// on. base is the rank of the first node in nodes.
func clampPage(nodes []*model.Node, base, lo, hi int) []*model.Node {
	var out []*model.Node
	rank := base
	for _, n := range nodes {
		count := len(treeRequirements(n))
		if n.Kind == model.KindRequirement || count == 0 {
			if rank >= lo && rank < hi {
				out = append(out, n)
			}
			rank += count
			continue
		}
		if rank < hi && rank+count > lo {
			pruned := *n
			pruned.Children = clampPage(n.Children, rank, lo, hi)
			out = append(out, &pruned)
		}
		rank += count
	}
	return out
}

// PageOf is the 1-based page a node renders on under the hooks' pagination.
// Below the threshold every node is on page 1; a paginated serve document is
// sliced by requirement rank, so the answer is one division.
func PageOf(g graph.QueryGraph, idx uint32, h RenderHooks) int {
	docIdx := g.DocIndex(idx)
	if !h.paginate(int(g.DocSummary(docIdx).Count)) {
		return 1
	}
	start, _ := g.DocNodeRange(docIdx)
	return int(idx-start)/h.pageSize() + 1
}

// treeRequirements counts the requirement nodes rooted at n.
func treeRequirements(n *model.Node) []*model.Node {
	var out []*model.Node
	var walk func(n *model.Node)
	walk = func(n *model.Node) {
		if n.Kind == model.KindRequirement {
			out = append(out, n)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(n)
	return out
}

// DocPageCount returns how many pages a document renders as under hooks.
func DocPageCount(doc model.Document, h RenderHooks) int {
	return len(documentPages(doc, h))
}

// DocumentPages returns the requirement IDs of every page of a document, in
// page order, so a caller can map an ID to the page file that holds it without
// re-deriving the slicing.
func DocumentPages(doc model.Document, h RenderHooks) [][]string {
	pages := documentPages(doc, h)
	out := make([][]string, len(pages))
	for i, p := range pages {
		for _, n := range p.Nodes {
			for _, req := range treeRequirements(n) {
				out[i] = append(out[i], req.ID)
			}
		}
	}
	return out
}

// RenderDocPage writes page spec.Page of a document. It is the single document
// renderer: `export html` writes each page to its own file and `serve` renders
// the requested page on demand.
func RenderDocPage(w io.Writer, spec DocPageSpec) error {
	doc := spec.Doc
	if spec.Hooks.LoadDocBodies != nil {
		loaded, err := spec.Hooks.LoadDocBodies(spec.DocIdx)
		if err != nil {
			return err
		}
		doc = loaded
	}
	pages := documentPages(doc, spec.Hooks)
	page := spec.Page
	if page < 1 {
		page = 1
	}
	paged := len(pages) > 1
	if page > len(pages) {
		page = len(pages)
	}
	view := doc
	if paged {
		view = doc
		view.Nodes = pages[page-1].Nodes
	}

	title := docTitle(doc)
	if title == "" {
		title = doc.Path
	}

	rd := buildRenderData(view)
	pageData := buildPageModel(view, rd, spec.Analysis, spec.ResolveLink, spec.Properties)

	b := bufio.NewWriterSize(w, pageBufferSize)

	renderDocHead(b, title)
	renderBodyOpen(b, title)
	renderTOC(b, view, rd)
	_, _ = b.WriteString(`<div class="shell__main">` + "\n")
	renderDocHeader(b, view, title, spec.Boundary.IsRoot, spec.Boundary.IsLeaf, rd)
	if paged {
		first := 1
		for i := range page - 1 {
			first += pages[i].Requirements
		}
		renderPager(b, spec.Hooks, spec.Slug, page, len(pages), first, pages[page-1].Requirements, len(doc.Requirements()))
	}
	renderToolbar(b, view, rd)
	_, _ = b.WriteString("<main class=\"views\" id=\"main\">\n")
	renderDocumentView(b, view, rd, spec.Properties, spec.Analysis, spec.ResolveLink, spec.Chain)
	// Analytical views are empty shells filled on demand by the client.
	_, _ = b.WriteString(`<section class="view" data-view-panel="table" hidden></section>` + "\n")
	_, _ = b.WriteString(`<section class="view" data-view-panel="trace" hidden></section>` + "\n")
	_, _ = b.WriteString(`<section class="view" data-view-panel="coverage" hidden></section>` + "\n")
	_, _ = b.WriteString("</main>\n")
	_, _ = b.WriteString("</div>\n</div>\n")

	renderPalette(b)
	renderShortcuts(b)

	renderModelJSON(b, pageData)
	if hasDiagram(view) {
		_, _ = b.WriteString(mermaidRuntimeOnce)
	}
	renderScript(b)
	if spec.Hooks.LiveReloadScript {
		renderLiveReload(b)
	}
	renderBodyClose(b)

	if err := b.Flush(); err != nil {
		return fmt.Errorf("flushing HTML output: %w", err)
	}
	return nil
}

// renderPager writes the document-level page navigation of a paginated
// document: where this page sits and links to its neighbours.
// renderPager writes the page row. first is the 1-based index of this page's
// first requirement; pages are split on subtree boundaries, so it cannot be
// derived from the page number. A nil PageURL means the caller cannot address
// other pages (serve before it wires page routes), so no link is emitted rather
// than an empty href.
func renderPager(b *bufio.Writer, h RenderHooks, slug string, page, pages, first, count, total int) {
	url := func(p int) string {
		if h.PageURL == nil {
			return ""
		}
		return html.EscapeString(h.PageURL(slug, p))
	}
	last := first + count - 1
	// The style is inline rather than in the shared stylesheet: it is needed by
	// paginated pages only, and the exported assets must stay byte-identical.
	_, _ = b.WriteString("<style>\n" + pagerCSS + "</style>\n")
	_, _ = fmt.Fprintf(b, `<nav class="pager" aria-label="Document pages">
  <span class="pager__label">Page %d of %d · requirements %d–%d of %d</span>
`, page, pages, first, last, total)
	if page > 1 && h.PageURL != nil {
		_, _ = fmt.Fprintf(b, `  <a class="pager__step" rel="prev" href="%s">← Previous</a>`+"\n", url(page-1))
	}
	if page < pages && h.PageURL != nil {
		_, _ = fmt.Fprintf(b, `  <a class="pager__step" rel="next" href="%s">Next →</a>`+"\n", url(page+1))
	}
	_, _ = b.WriteString("</nav>\n")
}

// pagerCSS styles the pagination row of a paginated document page.
const pagerCSS = `.pager{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem;margin:0 0 1rem;padding:.5rem .75rem;border:1px solid var(--border);border-radius:var(--radius);background:var(--surface-2);font-size:.875rem;color:var(--fg-muted)}
.pager__label{flex:1 1 auto}
.pager__step{color:var(--accent);text-decoration:none;font-weight:600}
.pager__step:hover{color:var(--accent-hover);text-decoration:underline}
`

// renderLiveReload writes the serve-mode reload snippet.
func renderLiveReload(b *bufio.Writer) {
	_, _ = b.WriteString("<script>\n" + liveReloadScript + "</script>\n")
}

// liveReloadScript reloads the page when the serve process republishes a
// snapshot; the export never emits it.
const liveReloadScript = `(function(){var src=new EventSource('/events');src.addEventListener('reload',function(){location.reload();});})();`

// RenderIndex writes the project home page. It is the single project-home
// renderer used by `export html` and `serve`.
func RenderIndex(w io.Writer, p *ProjectIndex) error {
	b := bufio.NewWriterSize(w, pageBufferSize)
	total := 0
	for _, d := range p.docs {
		total += d.Requirements
	}

	renderDocHead(b, "Requirements project")
	_, _ = b.WriteString("<body data-page=\"project\">\n")
	_, _ = b.WriteString(`<a class="skip-link" href="#main">Skip to content</a>` + "\n")
	_, _ = b.WriteString(`<header class="app-bar">
  <a class="app-bar__brand" href="index.html">` + brandMark + `reqmd</a>
  <span class="app-bar__sep" aria-hidden="true">/</span>
  <span class="app-bar__title">Project</span>
  <div class="app-bar__tools">
    <button type="button" class="icon-btn" data-action="theme" aria-label="Toggle theme" title="Toggle light/dark">◐</button>
  </div>
</header>
<div class="shell shell--project">
<main class="project" id="main">
`)
	_, _ = b.WriteString("<header class=\"doc-head\"><h1>Requirements</h1>\n")
	_, _ = b.WriteString(`<p class="doc-head__facts">Document catalog, project-wide health, and every requirement that needs attention.</p></header>` + "\n")

	// Discovery first: the catalog is how a reader gets into a document, so it
	// sits above the (potentially long) exception queues.
	inlineSearch := !p.hooks.searchOmitted(total)
	p.renderSearch(b, inlineSearch)
	p.renderTiles(b)
	p.renderCatalog(b)
	if p.hooks.Graph != nil {
		p.renderGraphQueues(b)
	} else {
		p.renderQueues(b)
	}

	_, _ = b.WriteString("</main>\n</div>\n")
	if inlineSearch {
		renderProjectJSON(b, p)
	}
	renderScript(b)
	if p.hooks.LiveReloadScript {
		renderLiveReload(b)
	}
	renderBodyClose(b)

	if err := b.Flush(); err != nil {
		return fmt.Errorf("flushing HTML output: %w", err)
	}
	return nil
}

// searchPlaceholder is the note a project home shows when the requirement tree
// is too large to embed its search index and no search endpoint is available.
const searchPlaceholder = "Cross-document search is not embedded in this export (the project has more requirements than the search threshold). Use the live preview (reqmd serve) to search the whole tree."

// SetHooks configures pagination and endpoint behavior on the project home.
func (p *ProjectIndex) SetHooks(h RenderHooks) { p.hooks = h }

// DocAnalysis builds the presentation state of one document's requirements from
// the graph, so one page renders without materializing a whole-tree Analysis.
// The result equals the matching slice of NewAnalysis: the graph's dense arrays
// answer coverage and verification, and the CSR adjacency answers both the
// authored links and their reverse.
func DocAnalysis(g graph.QueryGraph, docIdx uint32) *Analysis {
	start, count := g.DocNodeRange(docIdx)
	a := &Analysis{Nodes: make(map[string]NodeState, count), HasResults: g.HasResults()}
	for s := start; s < start+count; s++ {
		if g.Synthetic(s) {
			continue
		}
		a.Nodes[g.IDString(s)] = graphNodeState(g, s, true)
	}
	return a
}

// graphNodeState is one requirement's presentation state, the graph-side twin
// of analysis.go's nodeState. withDown adds the reverse links (below the heading
// edge) the document views render; the project home does not read them, so its
// scan skips that work.
func graphNodeState(g graph.QueryGraph, idx uint32, withDown bool) NodeState {
	cov := g.CoverageDetail(idx)
	ver := g.VerificationDetail(idx)
	st := NodeState{
		Coverage:        cov.State.String(),
		Drafts:          cov.Drafts,
		Verdict:         ver.Outcome,
		VerdictEligible: ver.Eligible,
		VerdictSource:   ver.Source,
		Evidence:        evidenceItems(ver.Evidence),
	}
	for _, miss := range cov.Misses {
		if miss.Kind == graph.CoverageMissUnknown {
			st.Unknown = append(st.Unknown, miss.From)
		} else {
			st.Misses = append(st.Misses, miss.From)
		}
	}
	id := g.IDString(idx)
	links := g.TraceLinks(idx)
	// upLinks in analysis.go always yields a slice, even empty, and the view
	// model distinguishes only by content: keep the same shape.
	st.Up = make([]LinkState, 0, len(links))
	for _, link := range links {
		state := LinkState{
			ID:        link.ID,
			Ref:       link.Ref,
			Direction: link.Direction,
			Pin:       link.Pin,
			Version:   link.Version,
			Pinned:    link.Pinned,
			Resolved:  link.Resolved,
		}
		if link.Resolved {
			target, ok := g.LookupID(link.ID)
			if !ok || g.Synthetic(target) {
				continue
			}
			state.Title = g.Title(target)
		}
		st.Up = append(st.Up, state)
	}
	if withDown {
		st.Down = graphDownLinks(g, idx, id)
	}
	return st
}

// graphDownLinks mirrors every inbound link into its target's Down list, the
// way analysis.go's mirrorDownstream does, sorted by source ID.
func graphDownLinks(g graph.QueryGraph, idx uint32, id string) []LinkState {
	inbound := g.Inbound(idx)
	if len(inbound) == 0 {
		return nil
	}
	var down []LinkState
	for _, in := range inbound {
		if g.Synthetic(in.Node) {
			continue
		}
		for _, link := range g.TraceLinks(in.Node) {
			if !link.Resolved || link.ID != id {
				continue
			}
			down = append(down, LinkState{
				ID:        in.ID,
				Ref:       link.Ref,
				Title:     g.Title(in.Node),
				Direction: link.Direction,
				Pin:       link.Pin,
				Version:   link.Version,
				Pinned:    link.Pinned,
				Resolved:  true,
			})
		}
	}
	sort.SliceStable(down, func(i, j int) bool { return down[i].ID < down[j].ID })
	return down
}

// NewGraphProjectIndex builds the project home from the graph's query surface,
// so `serve` renders "/" without parsing a single body. docs supplies the
// document metadata the body-less workspace still holds (path, title, schema,
// x-reqmd); hrefFor maps a document directory to its page-1 URL.
func NewGraphProjectIndex(g graph.QueryGraph, docs []model.Document, hrefFor func(string) string, hooks RenderHooks) *ProjectIndex {
	p := &ProjectIndex{hooks: hooks}
	paginated := hooks.paginate(graphRequirementCount(g, docs))
	if !paginated {
		// Below the threshold the home page still embeds the search payload, so
		// every ID and title is published.
		p.titleMap = make(map[string]string, g.NodeCount32())
	}

	type row struct {
		doc ProjectDoc
		idx uint32
	}
	rows := make([]row, 0, len(docs))
	for docIdx := range docs {
		doc := docs[docIdx]
		summary := g.DocSummary(uint32(docIdx))
		if summary.Synthetic {
			continue
		}
		r := ProjectDoc{
			Path:         doc.Path,
			Href:         hrefFor(doc.Path),
			Title:        docTitle(doc),
			Requirements: int(summary.Count),
		}
		if r.Title == "" {
			r.Title = r.Path
		}
		if doc.XReqmd != nil {
			r.Level = doc.XReqmd.Level
			r.DocumentID = doc.XReqmd.DocumentID
		}
		r.Coverage, r.Verdicts, r.Links = graphDocSummaries(g, uint32(docIdx), !paginated, p.titleMap, &r.IDs)
		rows = append(rows, row{doc: r, idx: uint32(docIdx)})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].doc.Path < rows[j].doc.Path })

	p.docs = make([]ProjectDoc, len(rows))
	for i := range rows {
		p.docs[i] = rows[i].doc
	}
	return p
}

// graphRequirementCount is the authored requirement total the pagination
// threshold compares against.
func graphRequirementCount(g graph.QueryGraph, docs []model.Document) int {
	total := 0
	for docIdx := range docs {
		summary := g.DocSummary(uint32(docIdx))
		if !summary.Synthetic {
			total += int(summary.Count)
		}
	}
	return total
}

// graphDocSummaries aggregates one document's coverage, verification and link
// health straight from the graph. collectIDs adds every requirement ID to *ids
// (and its title to titleMap), which only the below-threshold inline search
// payload needs.
func graphDocSummaries(g graph.QueryGraph, docIdx uint32, collectIDs bool, titleMap map[string]string, ids *[]string) (CoverageSummary, VerdictSummary, LinkSummary) {
	var cov CoverageSummary
	var ver VerdictSummary
	var links LinkSummary
	start, count := g.DocNodeRange(docIdx)
	for s := start; s < start+count; s++ {
		if g.Synthetic(s) {
			continue
		}
		st := graphNodeState(g, s, false)
		cov.Requirements++
		cov.Drafts += st.Drafts
		switch st.Coverage {
		case graph.CoverageCovered:
			cov.Covered++
			cov.Expected++
		case graph.CoverageMissing:
			cov.Missing++
			cov.Expected++
		case graph.CoverageUnresolved:
			cov.Unresolved++
			cov.Expected++
		default:
			cov.NotRequired++
		}
		if st.VerdictEligible {
			ver.Eligible++
			switch st.Verdict {
			case "pass":
				ver.Pass++
			case "fail":
				ver.Fail++
			case "skipped":
				ver.Skipped++
			case "inconclusive":
				ver.Inconclusive++
			default:
				ver.NoVerdict++
			}
		}
		for _, l := range st.Up {
			links.Links++
			if !l.Resolved {
				links.Unresolved++
			}
			switch l.Direction {
			case graph.DirOutdated:
				links.Outdated++
			case graph.DirPredated:
				links.Predated++
			}
		}
		if collectIDs {
			id := g.IDString(s)
			*ids = append(*ids, id)
			if title := g.Title(s); title != "" {
				titleMap[id] = title
			}
		}
	}
	return cov, ver, links
}

// renderGraphQueues writes the project-home queues from the graph. It scans
// every requirement once, keeping the same section order, cap and note wording
// project.go's renderQueues uses, so a served home equals the exported one below
// the pagination threshold.
//
// shortcut: the scan also walks each node's trace links, which is the whole-
// subtree cost the home page pays. Cache the queue items per snapshot if "/"
// becomes hot on a 1M tree.
func (p *ProjectIndex) renderGraphQueues(b *bufio.Writer) {
	g := p.hooks.Graph
	items := make([][]queueItem, len(projectQueueSpecs))
	totals := make([]int, len(projectQueueSpecs))
	for _, doc := range p.docs {
		docIdx, ok := p.docIndex(g, doc.Path)
		if !ok {
			continue
		}
		start, count := g.DocNodeRange(docIdx)
		for s := start; s < start+count; s++ {
			if g.Synthetic(s) {
				continue
			}
			st := graphNodeState(g, s, false)
			for i, spec := range projectQueueSpecs {
				note, matched := spec.match(st)
				if !matched {
					continue
				}
				totals[i]++
				if len(items[i]) >= queueItemCap {
					continue
				}
				id := g.IDString(s)
				items[i] = append(items[i], queueItem{
					Href:  p.hooks.QueueHref(doc.Path, id, spec.query),
					ID:    id,
					Title: g.Title(s),
					Note:  note,
				})
			}
		}
	}

	_, _ = b.WriteString("<section aria-label=\"Actionable findings\">\n")
	_, _ = b.WriteString("<h2>Needs attention</h2>\n")
	_, _ = b.WriteString(`<div class="queues">` + "\n")
	for i, spec := range projectQueueSpecs {
		if totals[i] == 0 {
			continue
		}
		_, _ = fmt.Fprintf(b, `<div class="queue"><h3 class="queue__title">%s <span class="queue__count">%d</span></h3><p class="queue__body">%s</p>`+"\n",
			html.EscapeString(spec.title), totals[i], html.EscapeString(spec.body))
		_, _ = b.WriteString("<ul class=\"queue__list\">\n")
		for _, it := range items[i] {
			_, _ = fmt.Fprintf(b, `<li><a href="%s"><code>%s</code> <span class="queue__req-title">%s</span></a><span class="queue__note">%s</span></li>`+"\n",
				html.EscapeString(it.Href), html.EscapeString(it.ID), html.EscapeString(it.Title), html.EscapeString(it.Note))
		}
		_, _ = b.WriteString("</ul>\n")
		if totals[i] > len(items[i]) {
			_, _ = fmt.Fprintf(b, `<p class="queue__more">Showing the first %d of %d.</p>`+"\n", len(items[i]), totals[i])
		}
		_, _ = b.WriteString("</div>\n")
	}
	_, _ = b.WriteString("</div>\n</section>\n")
}

// queueItemCap is the number of rows one project-home queue shows.
const queueItemCap = 50

// docIndex resolves a document directory to its graph document index.
func (p *ProjectIndex) docIndex(g graph.QueryGraph, dir string) (uint32, bool) {
	for i := 0; i < g.DocCount(); i++ {
		if g.DocSummary(uint32(i)).Dir == dir {
			return uint32(i), true
		}
	}
	return 0, false
}
