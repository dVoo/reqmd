package exporter

import (
	"bufio"
	"fmt"
	"html"
	"io"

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
)

// RenderHooks parameterizes the shared page renderer so `export html` and
// `reqmd serve` render from the same code with different URL and data sources.
type RenderHooks struct {
	// PageURL formats the link to page p (1-based) of a document page.
	// export html -> "<slug>-requirements.html" / "<slug>-requirements-p2.html";
	// serve -> "?page=2" (the page's own URL, since every page lives at the root).
	PageURL func(docSlug string, page int) string

	// LoadDocBodies supplies a document's bodies on demand for the given
	// graph document index, so a snapshot that kept only facts can still
	// render the reading view. Nil means the caller already passed the bodies.
	LoadDocBodies func(docIdx uint32) (model.Document, error)

	// SearchEndpoint is the single mode switch: `serve` always sets it to its
	// live endpoint, `export html` never does. Set, the page carries the
	// endpoint for the client; unset, every exported page references the
	// search-index.js written beside index.html.
	SearchEndpoint string

	// LiveReloadScript injects the live-reload snippet (serve only).
	LiveReloadScript bool

	// PaginationThreshold and PageSize default to
	// DefaultPaginationThreshold and DefaultPageSize when not positive.
	PaginationThreshold int
	PageSize            int

	// PageByRank slices a paginated document into fixed requirement-count pages
	// by document rank instead of packing whole top-level subtrees. `serve` uses
	// it because a requirement's page must be one graph read (PageOf), never a
	// tree walk; `export html` packs subtrees so a section is never split.
	PageByRank bool

	// QueueHref, when set, is the deep link a project-home queue item points at
	// (serve adds the page and keeps the queue's URL state).
	QueueHref func(docPath, reqID, query string) string

	// Filtered marks a view rendered under an active --filter expression.
	// Planned chain cards (explicit document-id upstream targets with no real
	// traces) are hidden in a filtered view; serve always leaves this false.
	Filtered bool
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

// paginate is the page count above the threshold, independent of their size.
func (h RenderHooks) paginate(reqCount int) bool {
	return reqCount > h.threshold()
}

// Paginates reports whether a tree with reqCount requirements renders as multiple
// pages under these hooks.
func (h RenderHooks) Paginates(reqCount int) bool { return h.paginate(reqCount) }

// DocPageSpec is everything one document page render needs. Page is 1-based;
// a document below the pagination threshold renders as exactly one page.
type DocPageSpec struct {
	Graph       graph.QueryGraph
	Doc         model.Document
	DocIdx      uint32
	Properties  []string
	Boundary    model.DocBoundary
	Chain       DocChainGraph
	ResolveLink func(string) string
	Slug        string
	Page        int
	Hooks       RenderHooks
	// IndexHref is the page's link to the project home, relative to the page's
	// own output directory. Empty means "index.html", the layouts where the
	// project home is a sibling: serve, and export -o <dir>.
	IndexHref string
	// SearchDocID is the document's identity in the search index (x-reqmd
	// document-id, else the path relative to the served/exported root). The
	// palette uses it for the "This doc" scope.
	SearchDocID string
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

// PageCountFor reports how many pages a document with count requirements
// paginates into under these hooks, so a caller that keys anything on a page
// number asks the renderer's own pagination rule instead of trusting the
// requested value. Exact for PageByRank pagination, the mode serve renders in.
func PageCountFor(count int, h RenderHooks) int {
	if !h.paginate(count) {
		return 1
	}
	size := h.pageSize()
	return (count + size - 1) / size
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
		title = filepathBase(doc.Path)
	}

	rd := buildRenderData(view)
	pageData := buildPageModel(view, rd, spec.Graph, spec.ResolveLink, spec.Properties)
	pageData.Doc.SearchDocID = spec.SearchDocID
	// Encode the model before the first byte reaches w: a value JSON cannot
	// encode fails the render, and encoding last would hand the caller a page
	// head it may keep as a file.
	modelJSON, err := encodeModelJSON(pageData)
	if err != nil {
		return err
	}

	indexHref := spec.IndexHref
	if indexHref == "" {
		indexHref = "index.html"
	}

	b := bufio.NewWriterSize(w, pageBufferSize)

	// diagram is set by the markdown helpers when this page emits a real Mermaid
	// fenced block, so the runtime is loaded for a diagram that is on the page
	// and never for one the body text only talks about.
	var diagram bool

	renderDocHead(b, title)
	renderBodyOpen(b, title, indexHref, spec.Hooks)
	renderTOC(b, view, rd)
	_, _ = b.WriteString(`<div class="shell__main">` + "\n")
	renderDocHeader(b, view, title, spec.Boundary.IsRoot, spec.Boundary.IsLeaf, rd, &diagram)
	if paged {
		first := 1
		for i := range page - 1 {
			first += pages[i].Requirements
		}
		renderPager(b, spec.Hooks, spec.Slug, page, len(pages), first, pages[page-1].Requirements, len(doc.Requirements()))
	}
	renderToolbar(b, view, rd)
	_, _ = b.WriteString("<main class=\"views\" id=\"main\">\n")
	chain := spec.Chain
	if spec.Hooks.Filtered {
		chain = chain.withoutPlanned()
	}
	renderDocumentView(b, view, rd, spec.Properties, spec.Graph, spec.ResolveLink, chain, &diagram)
	// Analytical views are empty shells filled on demand by the client.
	_, _ = b.WriteString(`<section class="view" data-view-panel="table" hidden></section>` + "\n")
	_, _ = b.WriteString(`<section class="view" data-view-panel="trace" hidden></section>` + "\n")
	_, _ = b.WriteString(`<section class="view" data-view-panel="coverage" hidden></section>` + "\n")
	_, _ = b.WriteString("</main>\n")
	_, _ = b.WriteString("</div>\n</div>\n")

	renderPalette(b)
	renderShortcuts(b)

	renderModelJSON(b, modelJSON)
	if diagram {
		_, _ = b.WriteString(mermaidRuntimeOnce)
	}
	renderSearchIndexScript(b, indexHref, spec.Hooks)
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

// renderSearchIndexScript references the export's cross-document index. The
// index is written once at the export root, so each page derives the path from
// its own link to index.html. serve carries a live endpoint instead and never
// emits or references the file.
func renderSearchIndexScript(b *bufio.Writer, indexHref string, h RenderHooks) {
	if h.SearchEndpoint != "" {
		return
	}
	_, _ = fmt.Fprintf(b, "<script src=\"%ssearch-index.js\" defer></script>\n", html.EscapeString(rootPrefix(indexHref)))
}

// DocDisplayTitle is a document's display title: the parsed h1, else the title
// its schema declares. It is the title a page and the search index show, so the
// document's identity has one spelling.
func DocDisplayTitle(doc model.Document) string { return docTitle(doc) }

// renderLiveReload writes the serve-mode reload snippet.
func renderLiveReload(b *bufio.Writer) {
	_, _ = b.WriteString("<script>\n" + liveReloadScript + "</script>\n")
}

// liveReloadScript reloads the page when the serve process republishes a
// snapshot; the export never emits it.
const liveReloadScript = `(function(){var src=new EventSource('/events');src.addEventListener('reload',function(){if(document.dispatchEvent(new CustomEvent('reqmd:reload',{cancelable:true})))location.reload();});})();`

// RenderIndex writes the project home page. It is the single project-home
// renderer used by `export html` and `serve`.
func RenderIndex(w io.Writer, p *ProjectIndex) error {
	b := bufio.NewWriterSize(w, pageBufferSize)

	renderDocHead(b, "Requirements project")
	// The project home always sits at the export root: its own link to itself is
	// plain index.html, so its root prefix is empty. Document pages carry the
	// same attribute, derived from their own relative link to it.
	const homeHref = "index.html"
	renderBodyTag(b, "project", p.hooks, rootPrefix(homeHref))
	_, _ = b.WriteString(`<a class="skip-link" href="#main">Skip to content</a>` + "\n")
	_, _ = b.WriteString(`<header class="app-bar">
  <a class="app-bar__brand" href="` + homeHref + `">` + brandMark + `reqmd</a>
  <span class="app-bar__sep" aria-hidden="true">/</span>
  <span class="app-bar__title">Project</span>
  <div class="app-bar__tools">
    <button type="button" class="icon-btn" data-action="palette" aria-label="Command palette" title="Command palette (Ctrl+K)" data-mod-hint="palette">Ctrl K</button>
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
	p.renderTiles(b)
	p.renderCatalog(b)
	p.renderQueues(b)

	_, _ = b.WriteString("</main>\n</div>\n")

	// The palette and its shortcut dialog are the same chrome a document page
	// has, so the project home is searchable without leaving it.
	renderPalette(b)
	renderShortcuts(b)
	renderSearchIndexScript(b, homeHref, p.hooks)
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
