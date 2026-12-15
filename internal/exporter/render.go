package exporter

import (
	"bufio"
	"fmt"
	"html"
	"sort"
	"strconv"
	"strings"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// The HTML export has one server-rendered reading view and three analytical
// views rendered on demand from the embedded page model:
//
//	document — quiet card-per-requirement reading view (works without JS)
//	table    — dense sortable grid with a column chooser and row expansion
//	trace    — selected-requirement trace explorer with a bounded matrix
//	coverage — actionable coverage, verification, and link-health lists
//
// Every view, count, aggregate, and outline reads the same filtered
// requirement set, so the toolbar means one thing.

// normalizeAttrValue collapses []any / []string / scalar attribute
// values into a uniform []string, dropping nil entries and nested compounds.
func normalizeAttrValue(v any) []string {
	switch val := v.(type) {
	case []any:
		if val == nil {
			return nil
		}
		out := make([]string, 0, len(val))
		for _, item := range val {
			if item == nil {
				continue
			}
			switch item.(type) {
			case map[string]any, []any, []string:
				continue
			}
			out = append(out, fmt.Sprintf("%v", item))
		}
		return out
	case []string:
		if val == nil {
			return nil
		}
		out := make([]string, len(val))
		copy(out, val)
		return out
	default:
		if val == nil {
			return nil
		}
		if _, isMap := val.(map[string]any); isMap {
			return nil
		}
		return []string{fmt.Sprintf("%v", val)}
	}
}

// isStructuredAttrValue reports whether an attribute value carries compounds,
// which have no chip text a filter menu or the URL could ever match.
func isStructuredAttrValue(v any) bool {
	switch val := v.(type) {
	case map[string]any:
		return true
	case []any:
		for _, item := range val {
			switch item.(type) {
			case map[string]any, []any, []string:
				return true
			}
		}
	}
	return false
}

// buildFilters collects per-attribute unique values across all requirements
// into a filterSet. Attributes with fewer than two distinct values are omitted
// (single-value filters are not useful); structured attributes are omitted too
// and returned by name so the toolbar can say where they went.
func buildFilters(reqs []*model.Node, doc model.Document) (filterSet, []string) {
	raw, structured := collectFilterValues(reqs, doc)
	filters := make(filterSet, len(raw))
	for attr, set := range raw {
		if _, skip := structured[attr]; skip {
			continue
		}
		if len(set) < 2 {
			continue
		}
		filters[attr] = orderFilterValues(attr, set, doc)
	}
	return filters, sortedKeys(structured)
}

// collectFilterValues gathers the distinct values of every filterable
// attribute. The trace attribute never becomes a filter; status values are
// skipped when the document opts out of the status lifecycle. One structured
// value disqualifies the whole attribute, so a mixed string-or-object attribute
// cannot keep a menu for its scalar half.
func collectFilterValues(reqs []*model.Node, doc model.Document) (map[string]map[string]struct{}, map[string]struct{}) {
	ignoreStatus := doc.XReqmd != nil && doc.XReqmd.IgnoreStatus
	raw := make(map[string]map[string]struct{})
	structured := make(map[string]struct{})
	for _, req := range reqs {
		for attr, v := range req.Attrs {
			if attr == model.AttrTrace {
				continue
			}
			if attr == model.AttrStatus && ignoreStatus {
				continue
			}
			if isStructuredAttrValue(v) {
				structured[attr] = struct{}{}
				continue
			}
			if raw[attr] == nil {
				raw[attr] = make(map[string]struct{})
			}
			for _, value := range normalizeAttrValue(v) {
				raw[attr][value] = struct{}{}
			}
		}
	}
	return raw, structured
}

// orderFilterValues returns one attribute's values in display order: status is
// canonical (draft, approved, declared additions, then A→Z); everything else
// is sorted A→Z.
func orderFilterValues(attr string, set map[string]struct{}, doc model.Document) []string {
	vals := make([]string, 0, len(set))
	for v := range set {
		vals = append(vals, v)
	}
	if attr == model.AttrStatus {
		var additions []string
		if doc.XReqmd != nil {
			additions = doc.XReqmd.AdditionalStatusValues
		}
		return sortedStatusValues(vals, additions)
	}
	sort.Strings(vals)
	return vals
}

// sortedStatusValues returns the given status values in canonical order:
// built-ins [draft, approved] first, then declared additions A→Z, then any
// unrecognized values A→Z.
func sortedStatusValues(values []string, additions []string) []string {
	priority := []string{model.StatusDraft, model.StatusApproved}
	set := make(map[string]struct{}, len(values))
	for _, v := range values {
		set[v] = struct{}{}
	}
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, v := range priority {
		if _, ok := set[v]; ok {
			out = append(out, v)
			seen[v] = true
		}
	}
	for _, v := range additions {
		if _, ok := set[v]; ok && !seen[v] {
			out = append(out, v)
			seen[v] = true
		}
	}
	var rest []string
	for _, v := range values {
		if !seen[v] {
			rest = append(rest, v)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// statusBreakdownItem describes one status value and its count.
type statusBreakdownItem struct {
	Value string
	Count int
}

// countStatusBreakdown tallies status values across all requirements in a
// document, in display order: built-in (draft, approved) first, then
// additions A→Z. Values not declared are treated as StatusDefault.
func countStatusBreakdown(reqs []*model.Node, additions []string) []statusBreakdownItem {
	counts := make(map[string]int)
	for _, req := range reqs {
		v, ok := req.Attrs[model.AttrStatus].(string)
		if !ok || v == "" {
			v = model.StatusDefault
		}
		counts[v]++
	}
	if len(counts) == 0 {
		return nil
	}
	present := make([]string, 0, len(counts))
	for v := range counts {
		present = append(present, v)
	}
	items := make([]statusBreakdownItem, 0, len(present))
	for _, v := range sortedStatusValues(present, additions) {
		items = append(items, statusBreakdownItem{Value: v, Count: counts[v]})
	}
	return items
}

// statusColor returns the CSS color expression for a status value. Built-ins
// return a CSS variable so the active theme selects the right value.
func statusColor(value string) string {
	switch strings.ToLower(value) {
	case model.StatusDraft:
		return "var(--status-draft)"
	case model.StatusApproved:
		return "var(--status-approved)"
	}
	var h uint32 = 5381
	for i := range len(value) {
		h = (h*33 + uint32(value[i])) & 0xFFFFFFFF
	}
	region := h % 4
	offset := (h >> 8) % 30
	var hue int
	switch region {
	case 0:
		hue = 0 + int(offset)
	case 1:
		hue = 80 + int(offset)
	case 2:
		hue = 160 + int(offset)
	case 3:
		hue = 280 + int(offset)
	}
	return fmt.Sprintf("hsl(%d, 28%%, 55%%)", hue)
}

// effectiveStatus returns the requirement's status, defaulting to approved.
func effectiveStatus(req *model.Node) string {
	if s, ok := req.Attrs[model.AttrStatus].(string); ok && s != "" {
		return s
	}
	return model.StatusDefault
}

// countItems tallies non-requirement nodes (containers + info items).
func countItems(nodes []*model.Node) int {
	n := 0
	for _, node := range nodes {
		if node.Kind != model.KindRequirement {
			n++
		}
		n += countItems(node.Children)
	}
	return n
}

// Content headings start at h2 (h1 is the document title) and stop at h6.
const (
	minHeadingLevel = 2
	maxHeadingLevel = 6
)

// itemHeadingTag returns the HTML heading tag for an item's native markdown
// level. Top-level items start at h2 (h1 is the document title); nested items
// keep their native depth, floored one level below their parent.
func itemHeadingTag(level int, isChild bool) string {
	floor := minHeadingLevel
	if isChild {
		floor = level
		if level <= minHeadingLevel {
			// A nested section at the document's own heading depth belongs to its
			// parent, so it renders one level below it.
			// shortcut: deeper child levels flatten too (a ### under an h2 also
			// renders h3), upgrade by threading a depth offset through here.
			floor = minHeadingLevel + 1
		}
	}
	return "h" + strconv.Itoa(min(max(level, floor), maxHeadingLevel))
}

// renderDocHead writes the <!DOCTYPE> + <html> + <head> block. The
// stylesheet and client script are inlined: there is no runtime CDN request,
// so an exported page is fully offline. The theme is applied by a small head
// script before first paint to avoid a light/dark flash. The one exception is
// a diagram-bearing body, which the Mermaid extender annotates with its own
// pinned runtime script (see SW-EXP-004).
func renderDocHead(b *bufio.Writer, title string) {
	_, _ = b.WriteString("<!DOCTYPE html>\n")
	_, _ = b.WriteString("<html lang=\"en\">\n")
	_, _ = b.WriteString("<head>\n")
	_, _ = b.WriteString("<meta charset=\"UTF-8\">\n")
	_, _ = b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n")
	_, _ = fmt.Fprintf(b, "<title>%s</title>\n", html.EscapeString(title))
	_, _ = fmt.Fprintf(b, "<link rel=\"icon\" type=\"image/svg+xml\" href=\"%s\">\n", favicon)
	_, _ = b.WriteString(`<script>(function(){try{var t=localStorage.getItem('reqmd-theme');var d=t?t==='dark':window.matchMedia&&window.matchMedia('(prefers-color-scheme: dark)').matches;if(d)document.documentElement.classList.add('dark');}catch(e){}})();</script>` + "\n")
	_, _ = b.WriteString("<style>\n")
	_, _ = b.WriteString(css)
	_, _ = b.WriteString("</style>\n")
	_, _ = b.WriteString("</head>\n")
}

// brandMark is the same inline mark the documentation site uses: four blocks
// joined by traces. currentColor lets it inherit the export accent in both
// themes, so no second brand colour is introduced.
const brandMark = `<svg class="app-bar__mark" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 4h6v6H4z"/><path d="M14 4h6v6h-6z"/><path d="M4 14h6v6H4z"/><path d="M14 14h6v6h-6z"/><path d="M10 7h4"/><path d="M7 10v4"/><path d="M14 17h4"/><path d="M17 14v4"/></svg>`

// rootPrefix is the prefix that turns an export-root-relative href into a
// page-relative one, derived from the page's own relative link to the project
// home: "" when the page sits beside index.html, "../" per directory level
// below it. Document pages and the project home derive it the same way, so a
// cross-document link resolves from either.
func rootPrefix(indexHref string) string {
	if i := strings.LastIndexByte(indexHref, '/'); i >= 0 {
		return indexHref[:i+1]
	}
	return ""
}

// renderBodyTag writes the open <body> tag with the page chrome the client
// reads: the page kind, the live search endpoint (serve only) and the prefix
// that reaches the export root (only for a page below it).
func renderBodyTag(b *bufio.Writer, page string, h RenderHooks, rootPrefix string) {
	_, _ = fmt.Fprintf(b, "<body data-page=\"%s\"", html.EscapeString(page))
	if h.SearchEndpoint != "" {
		_, _ = fmt.Fprintf(b, ` data-search-endpoint="%s"`, html.EscapeString(h.SearchEndpoint))
	}
	if rootPrefix != "" {
		_, _ = fmt.Fprintf(b, ` data-root-prefix="%s"`, html.EscapeString(rootPrefix))
	}
	_, _ = b.WriteString(">\n")
}

// renderBodyOpen writes the <body>, the app bar, the shell open, and the
// server-rendered outline. The view switcher lives in the app bar so the
// sticky toolbar is exactly one search-and-filter row. indexHref is the page's
// relative link to the project home: in the per-document-directory layout the
// page sits one level below it, which also sets the page's root prefix.
func renderBodyOpen(b *bufio.Writer, pageTitle, indexHref string, h RenderHooks) {
	renderBodyTag(b, "document", h, rootPrefix(indexHref))
	_, _ = b.WriteString(`<a class="skip-link" href="#main">Skip to content</a>` + "\n")
	_, _ = fmt.Fprintf(b, `<header class="app-bar">
  <button type="button" class="icon-btn toc-toggle" data-action="toggle-toc" aria-label="Toggle outline" aria-controls="toc" aria-expanded="false">&#9776;</button>
  <a class="app-bar__brand" href="%s">%sreqmd</a>
  <span class="app-bar__sep" aria-hidden="true">/</span>
  <span class="app-bar__title">%s</span>
  <div class="app-bar__views">
    <div class="viewswitch" role="group" aria-label="View">
      <button type="button" class="viewswitch__btn is-active" data-view="document" aria-pressed="true" title="Document view (g d)">Document</button>
      <button type="button" class="viewswitch__btn" data-view="table" aria-pressed="false" title="Table view (g t)">Table</button>
      <button type="button" class="viewswitch__btn" data-view="trace" aria-pressed="false" title="Trace explorer (g r)">Trace</button>
      <button type="button" class="viewswitch__btn" data-view="coverage" aria-pressed="false" title="Coverage view (g c)">Coverage</button>
    </div>
  </div>
  <div class="app-bar__tools">
    <button type="button" class="icon-btn" data-action="palette" aria-label="Command palette" title="Command palette (Ctrl+K)" data-mod-hint="palette">Ctrl K</button>
    <button type="button" class="icon-btn" data-action="theme" aria-label="Toggle theme" title="Toggle light/dark">◐</button>
  </div>
</header>
<div class="shell">
`, html.EscapeString(indexHref), brandMark, html.EscapeString(pageTitle))
}

// renderTOC writes the server-rendered outline. It works without JavaScript;
// the client hides items that fall outside the filtered requirement set.
func renderTOC(b *bufio.Writer, doc model.Document, rd *renderData) {
	_, _ = b.WriteString(`<nav class="toc" id="toc" aria-label="Outline">
  <div class="toc__head"><span>Outline</span><span class="toc__count" data-toc-count></span></div>
  <div class="toc__scroll">
  <ul class="toc__list">
`)
	var walk func(nodes []*model.Node, child bool)
	walk = func(nodes []*model.Node, child bool) {
		for _, n := range nodes {
			// An untitled preamble renders in the body but has nothing to label an
			// outline entry with.
			if n.Kind != model.KindRequirement && n.Title == "" {
				walk(n.Children, child)
				continue
			}
			anchor := html.EscapeString(rd.Anchors[n])
			class := "toc__item"
			if child {
				class += " toc__item--child"
			}
			_, _ = fmt.Fprintf(b, `<li class="%s" data-toc-for="%s">`, class, anchor)
			linkClass := "toc__link"
			if n.Kind != model.KindRequirement {
				linkClass += " toc__link--section"
			}
			_, _ = fmt.Fprintf(b, `<a class="%s" href="#%s">`, linkClass, anchor)
			if n.Kind == model.KindRequirement {
				_, _ = fmt.Fprintf(b, `<code>%s</code>`, html.EscapeString(n.ID))
				if n.Title != "" {
					_, _ = fmt.Fprintf(b, `<span class="toc__title">%s</span>`, html.EscapeString(n.Title))
				}
			} else {
				_, _ = fmt.Fprintf(b, `<span class="toc__title">%s</span>`, html.EscapeString(n.Title))
			}
			_, _ = b.WriteString("</a>")
			if len(n.Children) > 0 {
				_, _ = b.WriteString("<ul class=\"toc__list\">")
				walk(n.Children, true)
				_, _ = b.WriteString("</ul>")
			}
			_, _ = b.WriteString("</li>\n")
		}
	}
	walk(doc.Nodes, false)
	_, _ = b.WriteString("  </ul>\n  </div>\n")
	_, _ = b.WriteString(`  <div class="toc__resizer" data-action="resize-toc" role="separator" aria-orientation="vertical" aria-label="Resize outline" aria-valuemin="200" aria-valuemax="520" aria-valuenow="300" tabindex="0" title="Drag to resize · double-click to reset"></div>` + "\n")
	_, _ = b.WriteString("</nav>\n")
}

// renderDocHeader writes the document eyebrow, title, count line, status
// distribution, boundary badges, and the frontmatter description. The trace
// chain lives at the top of the reading view, below the toolbar.
func renderDocHeader(b *bufio.Writer, doc model.Document, title string, isRoot, isLeaf bool, rd *renderData, diagram *bool) {
	_, _ = b.WriteString("<header class=\"doc-head\">\n")
	if eyebrow := docEyebrow(doc); eyebrow != "" {
		_, _ = fmt.Fprintf(b, "<p class=\"doc-head__eyebrow\">%s</p>\n", eyebrow)
	}
	_, _ = fmt.Fprintf(b, "<h1>%s</h1>\n", html.EscapeString(title))

	reqs := doc.Requirements()
	count := len(reqs)
	var childCount int
	for _, req := range reqs {
		if req.ParentID != "" {
			childCount++
		}
	}
	label := fmt.Sprintf("%d requirements", count)
	if count == 1 {
		label = "1 requirement"
	}
	if childCount > 0 {
		label += fmt.Sprintf(" · %d nested", childCount)
	}
	if items := countItems(doc.Nodes); items > 0 {
		label += fmt.Sprintf(" · %d items", items)
	}

	_, _ = fmt.Fprintf(b, "<p class=\"doc-head__facts\">%s", label)
	if isRoot || isLeaf {
		_, _ = b.WriteString(`<span class="doc-head__badges">`)
		if isRoot {
			_, _ = b.WriteString(`<span class="badge" title="Root boundary — this document declares no upstream tokens">Root</span>`)
		}
		if isLeaf {
			_, _ = b.WriteString(`<span class="badge" title="Leaf boundary — this document is not referenced as upstream by any other document">Leaf</span>`)
		}
		_, _ = b.WriteString(`</span>`)
	}
	_, _ = b.WriteString("</p>\n")

	if len(rd.StatusBreakdown) > 0 {
		renderStatusBar(b, rd.StatusBreakdown)
	}

	if desc, ok := doc.Meta["description"]; ok {
		if s, ok := desc.(string); ok && s != "" {
			_, _ = fmt.Fprintf(b, "<div class=\"doc-head__desc prose\">\n%s\n</div>\n", renderMarkdown(s, diagram))
		}
	}
	_, _ = b.WriteString("</header>\n")
}

// renderStatusBar writes the proportional status distribution and its legend,
// so the mix is readable at a glance without a chart library.
func renderStatusBar(b *bufio.Writer, breakdown []statusBreakdownItem) {
	total := 0
	for _, item := range breakdown {
		total += item.Count
	}
	_, _ = b.WriteString(`<div class="doc-head__status">`)
	_, _ = fmt.Fprintf(b, `<div class="statusbar" role="img" aria-label="Status distribution across %d requirements">`, total)
	for _, item := range breakdown {
		_, _ = fmt.Fprintf(b, `<span class="statusbar__seg" style="flex:%d;background:%s" title="%s %d"></span>`,
			item.Count, html.EscapeString(statusColor(item.Value)), html.EscapeString(item.Value), item.Count)
	}
	_, _ = b.WriteString(`</div><ul class="statusbar__legend">`)
	for _, item := range breakdown {
		_, _ = fmt.Fprintf(b, `<li><span class="dot" style="background:%s" aria-hidden="true"></span>%s <strong>%d</strong></li>`,
			html.EscapeString(statusColor(item.Value)), html.EscapeString(item.Value), item.Count)
	}
	_, _ = b.WriteString(`</ul></div>` + "\n")
}

// docEyebrow identifies the document's position in the spec tree above the
// title: the declared type and document-id when present.
func docEyebrow(doc model.Document) string {
	if doc.XReqmd == nil {
		return ""
	}
	var parts []string
	if doc.XReqmd.Type != "" {
		parts = append(parts, `<span>`+html.EscapeString(doc.XReqmd.Type)+`</span>`)
	}
	if doc.XReqmd.DocumentID != "" {
		parts = append(parts, `<code>`+html.EscapeString(doc.XReqmd.DocumentID)+`</code>`)
	}
	return strings.Join(parts, "<span aria-hidden=\"true\">·</span>")
}

// renderDocChain writes the optional document chain navigation block.
func renderDocChain(b *bufio.Writer, g DocChainGraph) {
	if !g.HasContent() {
		return
	}
	totalUp, totalDown := 0, 0
	for _, t := range g.Upstream {
		totalUp += len(t.Cards)
	}
	for _, t := range g.Downstream {
		totalDown += len(t.Cards)
	}
	// Orientation first: the block opens at the top of the reading view so the
	// reader sees where the current document sits before scanning requirements.
	_, _ = b.WriteString("<nav class=\"doc-chain doc-chain--deep\" aria-label=\"Document traceability chain\">\n")
	_, _ = b.WriteString("  <details class=\"chain-details\" open>\n")

	_, _ = b.WriteString("    <summary class=\"chain-summary\">\n")
	_, _ = b.WriteString("      <span class=\"chain-summary__label\">Traceability chain</span>\n")
	_, _ = b.WriteString("      <span class=\"chain-summary__count\">")
	_, _ = fmt.Fprintf(b, "%d upstream", totalUp)
	if totalDown > 0 {
		_, _ = fmt.Fprintf(b, " · %d downstream", totalDown)
	}
	_, _ = b.WriteString("</span>\n")
	_, _ = b.WriteString("    </summary>\n")

	renderChainGraph(b, g)

	_, _ = b.WriteString("  </details>\n")
	_, _ = b.WriteString("</nav>\n")
}

// renderToolbar writes the search field, the live count, the active-filter
// chips placeholder, and the per-attribute filter menus. The view switcher
// lives in the app bar, so this is a single sticky row.
func renderToolbar(b *bufio.Writer, doc model.Document, rd *renderData) {
	statusEnabled := doc.XReqmd == nil || !doc.XReqmd.IgnoreStatus
	defaultStatus := ""
	if statusEnabled {
		defaultStatus = model.StatusApproved
	}

	_, _ = fmt.Fprintf(b, `<div class="toolbar">
  <div class="toolbar__row">
    <input type="search" class="search" data-search placeholder="Filter this document…" autocomplete="off" spellcheck="false" aria-label="Filter requirements">
    <span class="count" data-count role="status" aria-live="polite"></span>
    <div class="filters" data-filters data-default-status=%q>
`, defaultStatus)

	// Status is the lifecycle filter; keep it first for stable ordering.
	attrs := sortedKeys(rd.Filters)
	sort.SliceStable(attrs, func(i, j int) bool {
		if attrs[i] == model.AttrStatus {
			return true
		}
		if attrs[j] == model.AttrStatus {
			return false
		}
		return attrs[i] < attrs[j]
	})
	for _, attr := range attrs {
		escAttr := escapeAttributeValue(attr)
		_, _ = fmt.Fprintf(b, `      <details class="filter" data-filter-group="%s">
        <summary class="filter__toggle">%s<span class="filter__count" data-filter-count="%s"></span></summary>
        <div class="filter__menu">
`, escAttr, html.EscapeString(formatAttrLabel(attr)), escAttr)
		for _, value := range rd.Filters[attr] {
			checked := ""
			if attr == model.AttrStatus && statusEnabled && value == model.StatusApproved {
				checked = " checked"
			}
			_, _ = fmt.Fprintf(b, `          <label class="filter__option"><input type="checkbox" value="%s" data-filter-attr="%s"%s><span>%s</span></label>`+"\n",
				escapeAttributeValue(value), escAttr, checked, html.EscapeString(value))
		}
		_, _ = b.WriteString("        </div>\n      </details>\n")
	}
	_, _ = b.WriteString(`    </div>` + "\n")
	_, _ = b.WriteString(`  </div>` + "\n")
	_, _ = b.WriteString(`  <div class="toolbar__chips" data-active-filters hidden></div>` + "\n")
	renderOmittedFiltersNote(b, rd.OmittedFilters)
	_, _ = b.WriteString(`<noscript><p class="filter-note">The Table, Trace, and Coverage views and the search filters need JavaScript. The Document view is complete without it.</p></noscript>` + "\n")
	_, _ = b.WriteString("</div>\n")
}

// escapeAttributeValue escapes a filter value for an attribute context and keeps
// the carriage returns and line feeds an HTML parser would normalize away. The
// checkbox's DOM value is compared with the value carried by #req-model, which is
// JSON and preserves them, so a raw CR would match nothing.
func escapeAttributeValue(v string) string {
	s := html.EscapeString(v)
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	return strings.NewReplacer("\r", "&#13;", "\n", "&#10;").Replace(s)
}

// maxOmittedInline is how many structured attribute labels the toolbar note
// spells out before folding the rest into "+N more".
const maxOmittedInline = 6

// renderOmittedFiltersNote names the attributes that have no filter menu
// because their values are structured, so their absence reads as a decision.
func renderOmittedFiltersNote(b *bufio.Writer, omitted []string) {
	if len(omitted) == 0 {
		return
	}
	labels := make([]string, len(omitted))
	for i, attr := range omitted {
		labels[i] = formatAttrLabel(attr)
	}
	listed := labels
	if len(labels) > maxOmittedInline {
		shown := maxOmittedInline - 1
		listed = append(append([]string{}, labels[:shown]...), fmt.Sprintf("+%d more", len(labels)-shown))
	}
	_, _ = fmt.Fprintf(b, `<p class="toolbar__note">Structured attributes (<span class="toolbar__note-list" title="%s">%s</span>) are searchable above, or via CLI <code>--filter</code>.</p>`+"\n",
		html.EscapeString(strings.Join(labels, ", ")), html.EscapeString(strings.Join(listed, ", ")))
}

// reqmd:trace SW-EXP-002
// renderDocumentView writes the server-rendered reading view: one card per
// requirement, containers as collapsible sections, and info items as plain
// blocks. Contents are visible by default (no x-cloak), so the reading view
// survives a JavaScript failure or an offline file:// open.
func renderDocumentView(b *bufio.Writer, doc model.Document, rd *renderData, propOrder []string, g graph.QueryGraph, resolveLink func(string) string, chain DocChainGraph, diagram *bool) {
	_, _ = b.WriteString("<section class=\"view view--document\" data-view-panel=\"document\">\n")
	_, _ = b.WriteString("<div class=\"doc\">\n")
	renderDocChain(b, chain)
	if len(doc.Nodes) == 0 {
		renderEmptyState(b, "No requirements", "This document contains no requirement nodes.")
	}
	var walk func(nodes []*model.Node, depth int)
	walk = func(nodes []*model.Node, depth int) {
		for _, n := range nodes {
			anchor := rd.Anchors[n]
			switch n.Kind {
			case model.KindRequirement:
				renderCard(b, n, propOrder, g, resolveLink, depth > 0, diagram)
				if len(n.Children) > 0 {
					// A requirement's children (methods, sub-requirements, and the
					// doc sections extracted from its comment) sit in one rail so
					// the content frame shows the same nesting as the outline.
					_, _ = b.WriteString("<div class=\"req__children\">\n")
					walk(n.Children, depth+1)
					_, _ = b.WriteString("</div>\n")
				}
			case model.KindSection:
				renderSectionOpen(b, n, anchor, depth > 0, diagram)
				// Children belong inside the folder, so the summary folds them.
				walk(n.Children, depth+1)
				renderSectionClose(b, n)
			}
		}
	}
	walk(doc.Nodes, 0)
	_, _ = b.WriteString("</div>\n</section>\n")
}

// renderEmptyState writes a consistent empty-state block.
func renderEmptyState(b *bufio.Writer, title, body string) {
	_, _ = fmt.Fprintf(b, "<div class=\"empty\"><p class=\"empty__title\">%s</p><p>%s</p></div>\n",
		html.EscapeString(title), html.EscapeString(body))
}

// renderSectionOpen writes a non-requirement node and, when it is a titled
// section with children, opens the collapsible folder that must wrap those
// children. The caller renders the children and then calls renderSectionClose;
// a section without children is a plain prose block, heading optional — an
// untitled section is the document preamble.
func renderSectionOpen(b *bufio.Writer, node *model.Node, anchor string, isChild bool, diagram *bool) {
	class := "item item--section"
	if isChild {
		class += " item--child"
	}
	escAnchor := html.EscapeString(anchor)
	_, _ = fmt.Fprintf(b, "<section class=\"%s\" id=\"%s\" data-anchor=\"%s\">\n", class, escAnchor, escAnchor)
	folder := sectionIsFolder(node)
	if node.Title != "" {
		tag := itemHeadingTag(node.Level, isChild)
		if folder {
			_, _ = fmt.Fprintf(b, "<details open>\n<summary class=\"item__head\"><%s class=\"item__title\">%s</%s><a class=\"anchor\" href=\"#%s\" aria-label=\"Link to this section\">#</a></summary>\n",
				tag, html.EscapeString(node.Title), tag, escAnchor)
		} else {
			_, _ = fmt.Fprintf(b, "<%s class=\"item__title\">%s</%s>\n", tag, html.EscapeString(node.Title), tag)
		}
	}
	if node.Body != "" {
		_, _ = fmt.Fprintf(b, "<div class=\"item__body prose\">\n%s\n</div>\n", renderMarkdown(node.Body, diagram))
	}
}

// renderSectionClose closes what renderSectionOpen started.
func renderSectionClose(b *bufio.Writer, node *model.Node) {
	if sectionIsFolder(node) {
		_, _ = b.WriteString("</details>\n")
	}
	_, _ = b.WriteString("</section>\n")
}

// sectionIsFolder reports whether a section is rendered as a collapsible
// folder. An untitled section has no summary to click, so its children render
// directly instead of inside a details element nobody can open.
func sectionIsFolder(node *model.Node) bool {
	return len(node.Children) > 0 && node.Title != ""
}

// renderCard writes one requirement card. Semantic state is carried on data
// attributes (used by CSS and the client) plus at most a few state chips, so
// the reading view stays quiet.
func renderCard(b *bufio.Writer, req *model.Node, propOrder []string, g graph.QueryGraph, resolveLink func(string) string, isChild bool, diagram *bool) {
	escID := html.EscapeString(req.ID)
	var renderedBody string
	if req.Body != "" {
		renderedBody = renderMarkdown(req.Body, diagram)
	}

	href := modelHref(resolveLink)
	var facts nodeFacts
	hasState := false
	var itemRefs *attrRenderCtx
	var itemRefIn map[string][]traceLink
	if idx, ok := lookupNode(g, req.ID); ok {
		facts, hasState = factsAt(g, idx, href, true)
		itemRefs, itemRefIn = itemRefContext(g, idx, href)
	}

	class := "req"
	if isChild {
		class += " req--child"
	}
	_, _ = fmt.Fprintf(b, "<article class=\"%s\" id=\"%s\" data-id=\"%s\" data-status=\"%s\"",
		class, escID, escID, html.EscapeString(effectiveStatus(req)))
	if hasState {
		if cov := facts.Cov.State.String(); cov != "" {
			_, _ = fmt.Fprintf(b, " data-coverage=\"%s\"", html.EscapeString(cov))
		}
		if verdict := facts.Ver.Outcome; verdict != "" {
			_, _ = fmt.Fprintf(b, " data-verdict=\"%s\"", html.EscapeString(verdict))
		}
	}
	_, _ = b.WriteString(">\n")

	renderCardHeader(b, req, isChild)
	renderCardFlags(b, req, facts, hasState, g != nil && g.HasResults())

	if req.Body != "" {
		_, _ = fmt.Fprintf(b, "<div class=\"req__body prose\">\n%s\n</div>\n", renderedBody)
	}

	rows := attrRows(req, propOrder)
	hasTraces := len(facts.Up)+len(facts.Down) > 0
	hasItemRefBacklinks := len(itemRefIn) > 0
	if len(rows) > 0 || req.Rationale != "" || len(facts.Ver.Evidence) > 0 || hasTraces || hasItemRefBacklinks {
		_, _ = fmt.Fprintf(b, "<details class=\"req__detail\"><summary class=\"req__detail-toggle\">Details%s</summary>\n<div class=\"req__detail-body\">\n",
			detailMeta(len(rows), hasTraces || hasItemRefBacklinks, len(facts.Ver.Evidence)))
		renderAttrGrid(b, rows, itemRefs)
		renderRationale(b, req, diagram)
		renderEvidenceList(b, facts.Ver.Evidence, diagram)
		renderTraceLinks(b, facts.Up, facts.Down)
		renderItemRefBacklinks(b, itemRefIn)
		_, _ = b.WriteString("</div>\n</details>\n")
	}

	_, _ = b.WriteString("</article>\n")
}

// detailMeta summarises what the collapsed detail block holds, so a reader
// can tell whether opening it is worth the click.
func detailMeta(attrs int, hasTraces bool, evidence int) string {
	var parts []string
	if attrs > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", attrs, plural(attrs, "attribute")))
	}
	if hasTraces {
		parts = append(parts, "traces")
	}
	if evidence > 0 {
		parts = append(parts, fmt.Sprintf("%d evidence", evidence))
	}
	if len(parts) == 0 {
		return ""
	}
	return `<span class="req__detail-meta">` + html.EscapeString(strings.Join(parts, " · ")) + `</span>`
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// renderCardHeader writes the ID/title heading and the anchor link.
func renderCardHeader(b *bufio.Writer, req *model.Node, isChild bool) {
	escID := html.EscapeString(req.ID)
	escTitle := html.EscapeString(req.Title)
	tag := itemHeadingTag(req.Level, isChild)
	_, _ = b.WriteString("<header class=\"req__head\">\n")
	if escTitle != "" {
		_, _ = fmt.Fprintf(b, "<%s class=\"req__title\"><code class=\"req__id\">%s</code> <span class=\"req__name\">%s</span></%s>\n", tag, escID, escTitle, tag)
	} else {
		_, _ = fmt.Fprintf(b, "<%s class=\"req__title\"><code class=\"req__id\">%s</code></%s>\n", tag, escID, tag)
	}
	_, _ = fmt.Fprintf(b, "<a class=\"anchor\" href=\"#%s\" aria-label=\"Link to %s\">#</a>\n", escID, escID)
	_, _ = b.WriteString("</header>\n")
}

// renderCardFlags writes the state chips. Only exceptional or decision-
// relevant states are shown: draft/custom status, coverage problems, and any
// verdict. A covered requirement with an approved status adds no chrome.
func renderCardFlags(b *bufio.Writer, req *model.Node, facts nodeFacts, hasState, hasResults bool) {
	var chips []string
	if chip := statusChip(req); chip != "" {
		chips = append(chips, chip)
	}
	if hasState {
		if chip := coverageChip(facts.Cov); chip != "" {
			chips = append(chips, chip)
		}
		if chip := verdictChip(facts.Ver, hasResults); chip != "" {
			chips = append(chips, chip)
		}
	}
	if len(chips) == 0 {
		return
	}
	_, _ = b.WriteString("<p class=\"req__flags\">")
	_, _ = b.WriteString(strings.Join(chips, " "))
	_, _ = b.WriteString("</p>\n")
}

// statusChip renders a chip only for non-approved statuses: an approved
// requirement adds no chrome.
func statusChip(req *model.Node) string {
	status := effectiveStatus(req)
	if strings.EqualFold(status, model.StatusApproved) {
		return ""
	}
	return fmt.Sprintf(`<span class="chip chip--status" style="--chip:%s">%s</span>`,
		html.EscapeString(statusColor(status)), html.EscapeString(status))
}

// coverageChip renders coverage problems only (missing or unresolved); a
// covered or not-required requirement adds no chrome.
func coverageChip(cov graph.CoverageDetail) string {
	misses, unknown := missFroms(cov)
	switch cov.State.String() {
	case graph.CoverageMissing:
		label := "missing coverage"
		if len(misses) > 0 {
			label += " from " + strings.Join(misses, ", ")
		}
		if len(unknown) > 0 {
			label += " (unknown source: " + strings.Join(unknown, ", ") + ")"
		}
		if cov.Drafts > 0 {
			label += fmt.Sprintf(" (%d draft downstreams ignored)", cov.Drafts)
		}
		return fmt.Sprintf(`<span class="chip chip--coverage chip--coverage-missing">%s</span>`, html.EscapeString(label))
	case graph.CoverageUnresolved:
		if len(unknown) == 0 {
			return ""
		}
		return fmt.Sprintf(`<span class="chip chip--coverage chip--coverage-unresolved">unknown coverage source: %s</span>`,
			html.EscapeString(strings.Join(unknown, ", ")))
	default:
		return ""
	}
}

// verdictChip renders the rolled-up verdict, or an explicit no-verdict chip
// for an eligible measure when results were loaded.
func verdictChip(ver graph.VerificationDetail, hasResults bool) string {
	if ver.Outcome == "" {
		if hasResults && ver.Eligible {
			return `<span class="chip chip--no-verdict">no verdict</span>`
		}
		return ""
	}
	title := "verified: " + ver.Outcome
	if ver.Source != "" {
		title += " — " + ver.Source
	}
	return fmt.Sprintf(`<span class="chip chip--%s" title="%s">%s</span>`,
		html.EscapeString(ver.Outcome), html.EscapeString(title), html.EscapeString(ver.Outcome))
}

// attrRow is one rendered attribute cell in a requirement card.
type attrRow struct {
	Name       string
	Value      any
	Undeclared bool
}

// attrRows returns the attribute cells to render, in display order: the
// schema property order first, then any remaining attributes actually present
// on the requirement sorted A→Z. The trace attribute is skipped.
func attrRows(req *model.Node, propOrder []string) []attrRow {
	rows := make([]attrRow, 0, len(req.Attrs))
	seen := make(map[string]struct{}, len(propOrder))
	for _, prop := range propOrder {
		seen[prop] = struct{}{}
		if prop == model.AttrTrace {
			continue
		}
		if val, ok := req.Attrs[prop]; ok {
			rows = append(rows, attrRow{Name: prop, Value: val})
		}
	}
	var extra []string
	for name := range req.Attrs {
		if name == model.AttrTrace {
			continue
		}
		if _, declared := seen[name]; !declared {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	for _, name := range extra {
		rows = append(rows, attrRow{Name: name, Value: req.Attrs[name], Undeclared: true})
	}
	return rows
}

// renderAttrGrid writes the attribute definition list. When item-ref fields are
// present their scalar/array values render as clickable requirement links.
func renderAttrGrid(b *bufio.Writer, rows []attrRow, itemRefs *attrRenderCtx) {
	if len(rows) == 0 {
		return
	}
	_, _ = b.WriteString("<dl class=\"attrs\">\n")
	for _, row := range rows {
		class := "attrs__row"
		if row.Undeclared {
			class += " attrs__row--undeclared"
		}
		if isBlockAttrValue(row.Value) {
			class += " attrs__row--block"
		}
		valueHTML := formatAttrHTML(row.Value)
		if itemRefs != nil {
			valueHTML = formatAttrValueCtx(row.Value, 0, row.Name, itemRefs)
		}
		_, _ = fmt.Fprintf(b, "<div class=\"%s\" data-attr=\"%s\"><dt>%s</dt><dd>%s</dd></div>\n",
			class, html.EscapeString(row.Name), html.EscapeString(formatAttrLabel(row.Name)), valueHTML)
	}
	_, _ = b.WriteString("</dl>\n")
}

// renderRationale writes the rationale block when present.
func renderRationale(b *bufio.Writer, req *model.Node, diagram *bool) {
	if req.Rationale == "" {
		return
	}
	_, _ = fmt.Fprintf(b, "<div class=\"rationale\"><strong>Rationale:</strong> %s</div>\n", renderMarkdown(req.Rationale, diagram))
}

// renderEvidenceList writes the rolled-up verification evidence.
func renderEvidenceList(b *bufio.Writer, evidence []graph.EvidenceItem, diagram *bool) {
	if len(evidence) == 0 {
		return
	}
	_, _ = fmt.Fprintf(b, "<details class=\"evidence\"><summary class=\"evidence__toggle\">Evidence (%d)</summary>\n", len(evidence))
	for _, it := range evidence {
		_, _ = b.WriteString("<div class=\"evidence__item\">\n")
		if it.Outcome != "" {
			_, _ = fmt.Fprintf(b, "<span class=\"chip chip--%s\">%s</span>\n", html.EscapeString(it.Outcome), html.EscapeString(it.Outcome))
		}
		if it.Case != "" {
			_, _ = fmt.Fprintf(b, "<code class=\"evidence__case\">%s</code>\n", html.EscapeString(it.Case))
		}
		if it.File != "" {
			_, _ = fmt.Fprintf(b, "<span class=\"evidence__file\">%s</span>\n", html.EscapeString(it.File))
		}
		if it.Description != "" {
			_, _ = fmt.Fprintf(b, "<div class=\"evidence__desc prose\">\n%s\n</div>\n", renderMarkdown(it.Description, diagram))
		}
		_, _ = b.WriteString("</div>\n")
	}
	_, _ = b.WriteString("</details>\n")
}

// renderTraceLinks writes the upstream/downstream trace columns with the
// authored reference, title, pin, and resolution state.
func renderTraceLinks(b *bufio.Writer, up, down []traceLink) {
	if len(up) == 0 && len(down) == 0 {
		return
	}
	_, _ = b.WriteString("<div class=\"traces\">\n")
	renderTraceColumn(b, "Traces to", up)
	renderTraceColumn(b, "Traced from", down)
	_, _ = b.WriteString("</div>\n")
}

// renderTraceColumn writes one direction column.
func renderTraceColumn(b *bufio.Writer, header string, links []traceLink) {
	if len(links) == 0 {
		return
	}
	_, _ = fmt.Fprintf(b, "<div class=\"traces__col\"><div class=\"traces__head\">%s (%d)</div>\n", header, len(links))
	for _, link := range links {
		renderTraceLink(b, link)
	}
	_, _ = b.WriteString("</div>\n")
}

// renderTraceLink writes one link with its pin/version state.
func renderTraceLink(b *bufio.Writer, link traceLink) {
	_, _ = b.WriteString(traceLinkHTML(link, ""))
	_, _ = b.WriteString("\n")
}

// traceLinkHTML renders one link as HTML. extraClass adds a context class (for
// example link--item-ref); the trace-link markup is otherwise identical.
func traceLinkHTML(link traceLink, extraClass string) string {
	classes := func(base string) string {
		if extraClass != "" {
			return base + " " + extraClass
		}
		return base
	}
	if !link.Resolved {
		return fmt.Sprintf("<span class=\"%s\" title=\"unresolved reference\"><code>%s</code><span class=\"link__title\">unresolved</span></span>",
			classes("link link--broken"), html.EscapeString(link.Ref))
	}
	if link.FilteredOut {
		return fmt.Sprintf("<span class=\"%s\" title=\"excluded by filter\"><code>%s</code><span class=\"link__title\">excluded by filter</span></span>",
			classes("link link--filtered"), html.EscapeString(link.ID))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<a class=\"%s\" href=\"%s\"><code>%s</code>", classes("link"), html.EscapeString(link.href()), html.EscapeString(link.ID))
	if link.Title != "" {
		fmt.Fprintf(&b, "<span class=\"link__title\">%s</span>", html.EscapeString(link.Title))
	}
	if link.Pinned {
		pin := fmt.Sprintf("~%d", link.Pin)
		if link.Version > 0 {
			pin += fmt.Sprintf(" → v%d", link.Version)
		}
		class := "link__pin"
		switch link.Direction {
		case graph.DirOutdated:
			class += " link__pin--outdated"
		case graph.DirPredated:
			class += " link__pin--predated"
		}
		fmt.Fprintf(&b, "<span class=\"%s\">%s</span>", class, html.EscapeString(pin))
	}
	b.WriteString("</a>")
	return b.String()
}

// itemRefContext converts graph item-ref views into the forward link lookup
// and reverse backlink groups the card renders.
func itemRefContext(g graph.QueryGraph, idx uint32, href func(string) string) (*attrRenderCtx, map[string][]traceLink) {
	ctx := &attrRenderCtx{
		fields: make(map[string]bool),
		links:  make(map[string]map[string]traceLink),
	}
	for _, view := range g.OutboundItemRefs(idx) {
		ctx.fields[view.Field] = true
		link := traceLink{
			Ref:       view.Ref,
			Direction: view.Direction,
			Pin:       view.Pin,
			Version:   view.Version,
			Pinned:    view.Pinned,
			Resolved:  view.Resolved,
		}
		if view.Resolved {
			link.ID = view.TargetID
			link.Title = g.Title(view.Target)
			link.FilteredOut = !g.InFilter(view.Target)
			if !link.FilteredOut {
				link.Href = pageHref(href, link.ID)
			}
		}
		if ctx.links[view.Field] == nil {
			ctx.links[view.Field] = make(map[string]traceLink)
		}
		ctx.links[view.Field][view.Ref] = link
	}
	inbound := g.InboundItemRefs(idx)
	if len(inbound) == 0 {
		return ctx, nil
	}
	groups := make(map[string][]traceLink)
	for _, view := range inbound {
		link := traceLink{
			ID:        view.SourceID,
			Ref:       view.Ref,
			Title:     g.Title(view.Source),
			Direction: view.Direction,
			Pin:       view.Pin,
			Version:   view.Version,
			Pinned:    view.Pinned,
			Resolved:  true,
		}
		link.FilteredOut = !g.InFilter(view.Source)
		if !link.FilteredOut {
			link.Href = pageHref(href, link.ID)
		}
		groups[view.Field] = append(groups[view.Field], link)
	}
	return ctx, groups
}

// renderItemRefBacklinks writes the reverse horizontal links on a target card,
// grouped by the attribute field that references it.
func renderItemRefBacklinks(b *bufio.Writer, groups map[string][]traceLink) {
	if len(groups) == 0 {
		return
	}
	_, _ = b.WriteString("<div class=\"item-refs-in\">\n")
	for _, field := range sortedKeys(groups) {
		_, _ = fmt.Fprintf(b, "<div class=\"item-refs-in__group\"><span class=\"item-refs-in__label\">Referenced by (%s):</span> ", html.EscapeString(field))
		for i, link := range groups[field] {
			if i > 0 {
				_, _ = b.WriteString(" ")
			}
			_, _ = b.WriteString(traceLinkHTML(link, "link--item-ref"))
		}
		_, _ = b.WriteString("</div>\n")
	}
	_, _ = b.WriteString("</div>\n")
}

// renderPalette writes the command-palette overlay. Overlays are the only
// content hidden until the client boots.
func renderPalette(b *bufio.Writer) {
	_, _ = b.WriteString(`<div class="overlay" id="palette" role="dialog" aria-modal="true" aria-label="Command palette" hidden>
  <div class="overlay__backdrop" data-action="close-overlays"></div>
  <div class="overlay__panel">
    <div class="palette">
      <input class="palette__input" data-palette-input type="text" placeholder="Jump to a requirement or run a command…" autocomplete="off" spellcheck="false" aria-label="Palette search" aria-controls="palette-list">
      <div class="palette__scope" data-palette-scope role="group" aria-label="Search scope" hidden>
        <button type="button" data-scope="all" class="is-on">All docs</button>
        <button type="button" data-scope="doc">This doc</button>
      </div>
      <ul class="palette__list" id="palette-list" data-palette-list role="listbox" aria-label="Results"></ul>
      <p class="palette__empty" data-palette-empty hidden>No matching requirements or commands.</p>
      <div class="palette__foot"><span><kbd>↑</kbd><kbd>↓</kbd> navigate</span><span><kbd>↵</kbd> open</span><span><kbd>esc</kbd> close</span><span><kbd>?</kbd> shortcuts</span></div>
    </div>
  </div>
</div>
`)
}

// renderShortcuts writes the keyboard-shortcut dialog.
func renderShortcuts(b *bufio.Writer) {
	_, _ = b.WriteString(`<div class="overlay" id="shortcuts" role="dialog" aria-modal="true" aria-label="Keyboard shortcuts" hidden>
  <div class="overlay__backdrop" data-action="close-overlays"></div>
  <div class="overlay__panel overlay__panel--narrow" tabindex="-1" data-shortcuts-panel>
    <div class="shortcuts">
      <div class="shortcuts__head">
        <h2 class="shortcuts__title">Keyboard shortcuts</h2>
        <button type="button" class="icon-btn" data-action="close-overlays" aria-label="Close shortcuts">×</button>
      </div>
      <dl class="shortcuts__grid">
        <div><dt data-mod-keys="palette"><kbd>Ctrl</kbd><kbd>K</kbd></dt><dd>Command palette</dd></div>
        <div><dt><kbd>/</kbd></dt><dd>Focus search</dd></div>
        <div><dt><kbd>g</kbd><kbd>d</kbd></dt><dd>Document view</dd></div>
        <div><dt><kbd>g</kbd><kbd>t</kbd></dt><dd>Table view</dd></div>
        <div><dt><kbd>g</kbd><kbd>r</kbd></dt><dd>Trace explorer</dd></div>
        <div><dt><kbd>g</kbd><kbd>c</kbd></dt><dd>Coverage view</dd></div>
        <div><dt><kbd>t</kbd></dt><dd>Toggle theme</dd></div>
        <div><dt><kbd>?</kbd></dt><dd>This help</dd></div>
        <div><dt><kbd>esc</kbd></dt><dd>Close overlays</dd></div>
      </dl>
      <p class="shortcuts__note">Shortcuts are ignored while typing in a field.</p>
    </div>
  </div>
</div>
`)
}

// renderBodyClose writes the end of the shell and document.
func renderBodyClose(b *bufio.Writer) {
	_, _ = b.WriteString("</body>\n")
	_, _ = b.WriteString("</html>\n")
}
