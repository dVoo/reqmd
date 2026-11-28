package exporter

import (
	"bufio"
	"fmt"
	"html"
	"io"

	"github.com/dVoo/reqmd/internal/model"
)

// Pagination contract (spec §3.4): above the threshold a document renders as
// pages of PageSize requirements, each page holding whole top-level subtrees so
// a section is never split across two pages.
const (
	DefaultPaginationThreshold = 25_000
	DefaultPageSize            = 1_000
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

	// NoPagination forces one page per document regardless of size, which is
	// what `export html --single-file` keeps for archival output.
	NoPagination bool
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
	return !h.NoPagination && reqCount > h.threshold()
}

// DocPageSpec is everything one document page render needs. Page is 1-based;
// a document below the pagination threshold renders as exactly one page.
type DocPageSpec struct {
	Analysis    *Analysis
	Doc         model.Document
	DocIdx      uint32
	Properties  []string
	Boundary    DocBoundary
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
	inlineSearch := !p.hooks.paginate(total)
	p.renderSearch(b, inlineSearch)
	p.renderTiles(b)
	p.renderCatalog(b)
	p.renderQueues(b)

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
const searchPlaceholder = "Cross-document search is not embedded in this export (more than 25,000 requirements). Use the live preview (reqmd serve) to search the whole tree."

// SetHooks configures pagination and endpoint behavior on the project home.
func (p *ProjectIndex) SetHooks(h RenderHooks) { p.hooks = h }
