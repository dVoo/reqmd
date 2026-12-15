package exporter

import (
	"bufio"
	"bytes"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"regexp"
	"strings"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"

	alert "github.com/yuin/goldmark-alert"
	diagram "github.com/yuin/goldmark-diagram"
	emoji "github.com/yuin/goldmark-emoji/v2"
	highlighting "github.com/yuin/goldmark-highlighting/v3"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	ghtml "github.com/yuin/goldmark/v2/renderer/html"
)

//go:embed static
var staticFS embed.FS

// css and js are the embedded stylesheet and client script for the
// exported HTML. Each is read once at init and reused for every page.
// A leading "\n" is prepended so the inlined block sits on its own
// line after the <style> / <script> open tag.
var (
	css = mustReadStatic("static/style.css")
	js  = mustReadStatic("static/app.js")
)

func mustReadStatic(name string) string {
	b, err := fs.ReadFile(staticFS, name)
	if err != nil {
		panic(err)
	}
	return "\n" + string(b)
}

// VerdictInfo carries the rolled-up verification verdict for a single
// measure: the outcome, a representative source file, the case keys that
// contributed (for CSV), and the full evidence list (for HTML).
type VerdictInfo struct {
	Outcome  string // pass | fail | skipped | inconclusive
	Source   string // CTRF file path or manual-results markdown path
	Cases    []string
	Evidence []graph.EvidenceItem
}

// docTitle returns the title used for rendering a document page or card:
// the parsed file h1 (document title), falling back to the compiled schema's
// `$id`/`title` spelling.
func docTitle(doc model.Document) string {
	if doc.Title != "" {
		return doc.Title
	}
	return doc.SchemaTitle
}

// faviconSVG is the site's brand mark inlined as a data URI, so an exported
// page carries an icon without a second file or a network request. The CSS
// media query keeps it legible on dark tab bars.
const faviconSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#2563eb" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><style>@media (prefers-color-scheme:dark){path{stroke:#60a5fa}}</style><path d="M4 4h6v6H4z"/><path d="M14 4h6v6h-6z"/><path d="M4 14h6v6H4z"/><path d="M14 14h6v6h-6z"/><path d="M10 7h4"/><path d="M7 10v4"/><path d="M14 17h4"/><path d="M17 14v4"/></svg>`

// favicon is the data URI written into every exported page's <head>.
var favicon = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(faviconSVG))

// mermaidCDN is the pinned Mermaid UMD runtime that a page containing a diagram
// loads, and the only external request an exported page ever makes (SW-EXP-004).
// The UMD build is used, not the ESM module: ES modules are blocked by CORS on
// file://, and an exported tree must open offline. Keep the version in step
// with the documentation site's pin.
const mermaidCDN = "https://cdn.jsdelivr.net/npm/mermaid@11.17.2/dist/mermaid.min.js"

// bodyParser and bodyRenderer convert stored body Markdown to HTML. goldmark v2
// separates parsing from rendering, so each document body is parsed once and
// rendered with the presentation extensions: GitHub alerts, emoji shortcodes,
// chroma highlighting, and client-side Mermaid diagrams.
var bodyParser = parser.New(parser.WithExtensions(
	extension.NewGFMParser(),
	alert.NewParser(),
	emoji.NewParser(),
	highlighting.NewParser(),
))

var bodyRenderer = ghtml.New(ghtml.WithExtensions(
	extension.NewGFMHTMLRenderer(),
	alert.NewHTMLRenderer(),
	emoji.NewHTMLRenderer(),
	highlighting.NewHTMLRenderer(),
	// Client-side rendering only: goldmark-diagram's mermaid renderer writes a
	// .mermaid container and appends the runtime script to the document. The
	// server renderer (mmdc) is never used — it needs a browser on the
	// exporting machine and takes seconds per diagram.
	diagram.NewHTMLRenderer(diagram.WithRenderer(
		diagram.LanguageMermaid,
		diagram.NewMermaidClientRenderer(diagram.WithMermaidUMDURL(mermaidCDN)),
	)),
))

// goldmark-diagram emits a fixed mermaid.initialize call with no theme, so a
// diagram would always render in Mermaid's light palette. It also appends the
// runtime script to every rendered body that holds a diagram, so a page with
// several diagrams would load the pinned runtime once per diagram.
//
// renderMarkdown therefore strips the emitted runtime block and the page
// emits it once, themed, when the document contains a diagram. The coupling to
// the upstream strings is deliberate: if they stop matching, every diagram
// loads its own runtime again in the light palette, which is what
// TestHTMLExportMermaidDiagram guards against.
const (
	mermaidInitUpstream = "mermaid.initialize({ startOnLoad: true });"
	mermaidInitThemed   = "if (window.mermaid) mermaid.initialize({ startOnLoad: true, theme: document.documentElement.classList.contains('dark') ? 'dark' : 'default' });"

	mermaidRuntimeUpstream = `<script src="` + mermaidCDN + `"></script>` + "\n\n<script>\n  " + mermaidInitUpstream + "\n</script>"
	mermaidRuntimeOnce     = `<script src="` + mermaidCDN + `"></script>` + "\n<script>\n  " + mermaidInitThemed + "\n</script>\n"
)

// renderMarkdown renders markdown content to safe HTML and reports through
// diagram whether it emitted a real Mermaid diagram: the only thing that makes
// a page load the pinned runtime (SW-EXP-004). The test is the node the client
// renderer draws, a fenced code block whose language is mermaid, so a
// ```mermaid fence quoted in inline code or nested inside another example is no
// diagram and pulls in no external request.
func renderMarkdown(content string, diagram *bool) string {
	src := []byte(content)
	doc := bodyParser.Parse(src)
	if hasMermaidFence(doc, src) {
		*diagram = true
	}
	var buf bytes.Buffer
	if err := bodyRenderer.Render(&buf, src, doc); err != nil {
		return html.EscapeString(content)
	}
	// The page emits the runtime once; any surviving initialise call (upstream
	// shape changed) is still made theme-aware rather than left light-only.
	out := strings.ReplaceAll(buf.String(), mermaidRuntimeUpstream, "")
	return strings.ReplaceAll(out, mermaidInitUpstream, mermaidInitThemed)
}

// hasMermaidFence reports whether the parse tree holds a fenced code block the
// Mermaid client renderer draws. It reads the parsed nodes, never the raw body
// text: the same language lookup the renderer does, on the same node kind.
func hasMermaidFence(doc ast.Node, src []byte) bool {
	found := false
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if cb, ok := n.(*ast.CodeBlock); ok && entering && cb.CodeBlockKind == ast.CodeBlockKindFenced {
			if lang, ok := cb.Language(src); ok && lang == string(diagram.LanguageMermaid) {
				found = true
				return ast.WalkStop, nil
			}
		}
		return ast.WalkContinue, nil
	})
	return found
}

// pageBufferSize is the buffered-writer size for one exported page.
const pageBufferSize = 32 * 1024

// encodeModelJSON encodes the shared view model the client renders from. A value
// JSON cannot encode (a non-finite YAML float such as `.nan` or `.inf`) fails the
// page instead of emitting an empty model: the client would render a page whose
// table, trace and coverage views are silently blank. It runs before any page
// byte is written, so a failure leaves the caller's writer untouched.
func encodeModelJSON(m pageModel) ([]byte, error) {
	data, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("encoding the page model: %w", err)
	}
	return data, nil
}

// renderModelJSON writes the pre-encoded view model.
func renderModelJSON(b *bufio.Writer, data []byte) {
	_, _ = fmt.Fprintf(b, "<script type=\"application/json\" id=\"req-model\">%s</script>\n", data)
}

func renderScript(b *bufio.Writer) {
	_, _ = b.WriteString("<script>\n")
	_, _ = b.WriteString(js)
	_, _ = b.WriteString("</script>\n")
}

// formatAttrLabel converts a snake_case or kebab-case attribute name to
// a human-readable title-case label (e.g. "disposition-reason" → "Disposition Reason").
func formatAttrLabel(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '_' || r == '-' })
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

// attrLinkRe matches the linkable spans of an attribute value, in order:
// http(s) URLs, mailto: links, then bare emails. The body classes are ASCII and
// exclude the markup delimiters, so a hostile value cannot extend a match into
// an attribute; the boundary guards live in linkifyAttrText.
var attrLinkRe = regexp.MustCompile(
	`https?://[^\s<>"'\x60]+` +
		`|mailto:[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}` +
		`|[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)

// linkifyAttrText escapes s and links its URL and email spans. Matching runs on
// the raw string and each span is escaped exactly once, so a query `&` becomes
// one `&amp;` and a quote in the value closes the attribute instead of opening
// a second one.
func linkifyAttrText(s string) string {
	locs := attrLinkRe.FindAllStringIndex(s, -1)
	if len(locs) == 0 {
		return html.EscapeString(s)
	}
	var sb strings.Builder
	prev := 0
	for _, loc := range locs {
		start, end := loc[0], loc[1]
		link := trimAttrLinkTrail(s[start:end])
		if link == "" || !attrLinkAllowed(s, start, end, link) {
			continue // boundary rejected it: it stays plain text
		}
		sb.WriteString(html.EscapeString(s[prev:start]))
		if isHTTPAttrLink(link) {
			fmt.Fprintf(&sb, `<a class="attr__link" href="%s" target="_blank" rel="noopener noreferrer">%s</a>`,
				html.EscapeString(link), html.EscapeString(link))
		} else {
			href, text := link, link
			if strings.HasPrefix(href, "mailto:") {
				text = strings.TrimPrefix(href, "mailto:")
			} else {
				href = "mailto:" + href
			}
			fmt.Fprintf(&sb, `<a class="attr__link" href="%s">%s</a>`, html.EscapeString(href), html.EscapeString(text))
		}
		prev = start + len(link)
	}
	sb.WriteString(html.EscapeString(s[prev:]))
	return sb.String()
}

// trimAttrLinkTrail drops the sentence punctuation and unmatched closing
// brackets a URL picks up from surrounding prose, keeping balanced pairs such
// as a Wikipedia-style Foo_(bar).
func trimAttrLinkTrail(link string) string {
	openers := map[byte]byte{')': '(', ']': '[', '}': '{'}
	for len(link) > 0 {
		last := link[len(link)-1]
		switch last {
		case '.', ',', ';', ':', '!', '?':
			link = link[:len(link)-1]
		case ')', ']', '}':
			if strings.Count(link, string(openers[last])) >= strings.Count(link, string(last)) {
				return link
			}
			link = link[:len(link)-1]
		default:
			return link
		}
	}
	return link
}

// attrLinkAllowed applies the boundaries a regexp without lookaround cannot: no
// link inside a word, and no bare email inside a path or an SSH remote
// (git@host:org/repo), where it is an address no reader can click.
func attrLinkAllowed(s string, start, end int, link string) bool {
	if start > 0 && isASCIIAlnum(s[start-1]) {
		return false
	}
	if strings.HasPrefix(link, "mailto:") || isHTTPAttrLink(link) {
		return true
	}
	if start > 0 && strings.ContainsRune("._%+-/:", rune(s[start-1])) {
		return false
	}
	rest := s[end:]
	if strings.HasPrefix(rest, "/") || (len(rest) > 1 && rest[0] == ':') {
		return false
	}
	return true
}

func isHTTPAttrLink(link string) bool {
	return strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://")
}

func isASCIIAlnum(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}

// Attribute value rendering limits: long arrays and deeply nested compounds
// fold into <details> so one attribute cannot own the card.
const (
	maxAttrInlineItems = 8
	maxAttrFoldDepth   = 3
	maxAttrDepth       = 8
	// maxAttrTableCols is where a wide table stops beating stacked blocks: past
	// six columns every cell wraps and the row stops reading as one record.
	maxAttrTableCols = 6
)

// attrRenderCtx carries the horizontal item-ref fields and the resolved link
// for each (field, raw ref), so attribute rendering can turn item-ref values
// into clickable requirement links without re-querying the graph.
type attrRenderCtx struct {
	fields map[string]bool
	links  map[string]map[string]traceLink
}

// formatAttrHTML renders an attribute value as static HTML for the card grid.
// No JavaScript is involved, so it also prints and works from file://.
func formatAttrHTML(v any) string {
	return formatAttrValueCtx(v, 0, "", nil)
}

// formatAttrValue renders one attribute value at nesting depth depth.
func formatAttrValue(v any, depth int) string {
	return formatAttrValueCtx(v, depth, "", nil)
}

func joinAttrPath(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

// itemRefStringValues extracts a scalar string or a flat string array as the
// list an item-ref field renders; any other shape reports false.
func itemRefStringValues(v any) ([]string, bool) {
	switch val := v.(type) {
	case string:
		return []string{val}, true
	case []string:
		return val, true
	case []any:
		out := make([]string, 0, len(val))
		for _, item := range val {
			s, ok := item.(string)
			if !ok {
				return nil, false
			}
			out = append(out, s)
		}
		return out, true
	default:
		return nil, false
	}
}

func (c *attrRenderCtx) itemRefLink(field, raw string) string {
	if c != nil {
		if byRaw := c.links[field]; byRaw != nil {
			if link, ok := byRaw[raw]; ok {
				return traceLinkHTML(link, "link--item-ref")
			}
		}
	}
	return html.EscapeString(raw)
}

func renderItemRefValuesHTML(values []string, field string, ctx *attrRenderCtx) string {
	if len(values) == 0 {
		return "—"
	}
	if len(values) == 1 {
		return ctx.itemRefLink(field, values[0])
	}
	var sb strings.Builder
	sb.WriteString(`<span class="attr__pills attr__pills--item-ref">`)
	for i, raw := range values {
		if i > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(`<span class="attr__pill attr__pill--item-ref">`)
		sb.WriteString(ctx.itemRefLink(field, raw))
		sb.WriteString(`</span>`)
	}
	sb.WriteString(`</span>`)
	return sb.String()
}

// formatAttrValueCtx renders one attribute value at nesting depth depth. path
// is the dotted attribute path (for item-ref field recognition) and ctx holds
// the graph item-ref links.
func formatAttrValueCtx(v any, depth int, path string, ctx *attrRenderCtx) string {
	if ctx != nil && path != "" && ctx.fields[path] {
		if values, ok := itemRefStringValues(v); ok {
			return renderItemRefValuesHTML(values, path, ctx)
		}
	}
	switch val := v.(type) {
	case nil:
		return `<em>null</em>`
	case string:
		return linkifyAttrText(val)
	case bool, int, int64, uint, uint64, float64:
		return model.FormatScalar(v)
	case []string:
		items := make([]any, len(val))
		for i, s := range val {
			items[i] = s
		}
		return formatAttrValueCtx(items, depth, path, ctx)
	case []any:
		if len(val) == 0 {
			return "—"
		}
		if depth >= maxAttrDepth {
			return attrJSONFallbackHTML(v)
		}
		var body string
		switch classifySlice(val) {
		case sliceAllScalar:
			body = attrPillsHTML(val)
		case sliceAllObject:
			// An empty key union (e.g. [{}]) leaves a table with no columns.
			cols := attrColumns(val)
			switch {
			case len(cols) == 0:
				body = attrListHTML(val, depth, path, ctx)
			case len(cols) <= maxAttrTableCols && isFlatObjectSlice(val):
				body = attrTableHTML(val, depth, path, ctx)
			default:
				body = attrItemsHTML(val, depth, path, ctx)
			}
		default:
			body = attrListHTML(val, depth, path, ctx)
		}
		if len(val) > maxAttrInlineItems || depth >= maxAttrFoldDepth {
			return attrFoldHTML(fmt.Sprintf("%d %s", len(val), plural(len(val), "item")), body)
		}
		return body
	case map[string]any:
		if len(val) == 0 {
			return "—"
		}
		if depth >= maxAttrDepth {
			return attrJSONFallbackHTML(v)
		}
		body := attrMapHTML(val, depth, path, ctx)
		if depth >= maxAttrFoldDepth {
			return attrFoldHTML(fmt.Sprintf("%d %s", len(val), plural(len(val), "field")), body)
		}
		return body
	default:
		return ""
	}
}

// attrSliceKind classifies an array so the renderer picks one shape for it.
type attrSliceKind uint8

const (
	sliceAllScalar attrSliceKind = iota
	sliceAllObject
	sliceMixed
)

// classifySlice reports whether every item is a scalar, every item is a map, or
// the array mixes shapes (nested arrays count as neither).
func classifySlice(items []any) attrSliceKind {
	var scalars, objects bool
	for _, item := range items {
		switch item.(type) {
		case map[string]any:
			objects = true
		case []any, []string:
			return sliceMixed
		default: // nil renders as a scalar and is a valid pill
			scalars = true
		}
	}
	switch {
	case scalars && objects:
		return sliceMixed
	case objects:
		return sliceAllObject
	default:
		return sliceAllScalar
	}
}

// attrColumns returns the sorted union of keys across a slice of maps.
func attrColumns(items []any) []string {
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		if m, ok := item.(map[string]any); ok {
			for k := range m {
				seen[k] = struct{}{}
			}
		}
	}
	return sortedKeys(seen)
}

// attrPillsHTML renders a slice of scalars as inline pills.
func attrPillsHTML(items []any) string {
	var sb strings.Builder
	sb.WriteString(`<span class="attr__pills">`)
	for i, item := range items {
		if i > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(`<span class="attr__pill">`)
		if item == nil {
			sb.WriteString(`<em>null</em>`)
		} else if s, ok := item.(string); ok {
			sb.WriteString(linkifyAttrText(s))
		} else {
			sb.WriteString(html.EscapeString(model.FormatScalar(item)))
		}
		sb.WriteString(`</span>`)
	}
	sb.WriteString(`</span>`)
	return sb.String()
}

// attrMapHTML renders one object as a nested definition list. Keys stay raw:
// patternProperties keys (de, en) and CLI filter paths must match literally.
func attrMapHTML(m map[string]any, depth int, path string, ctx *attrRenderCtx) string {
	var sb strings.Builder
	sb.WriteString(`<dl class="attr__map">`)
	for _, k := range sortedKeys(m) {
		v := m[k]
		class := "attr__map-row"
		if isBlockAttrValue(v) {
			class += " attr__map-row--block"
		}
		// The newline keeps key and value apart in textContent search text.
		fmt.Fprintf(&sb, "\n<div class=\"%s\"><dt class=\"attr__map-key\">%s</dt><dd class=\"attr__map-val\">%s</dd></div>",
			class, html.EscapeString(k), formatAttrValueCtx(v, depth+1, joinAttrPath(path, k), ctx))
	}
	sb.WriteString(`
</dl>`)
	return sb.String()
}

// attrTableHTML renders a slice of objects as a table over the union of keys.
// The wrapper scrolls horizontally on screen and keeps the print rule for a
// closed <details> from forcing display:block onto the table.
func attrTableHTML(items []any, depth int, path string, ctx *attrRenderCtx) string {
	cols := attrColumns(items)
	var sb strings.Builder
	sb.WriteString(`<div class="attr__table-wrap"><table class="attr__table"><thead><tr>`)
	for _, col := range cols {
		fmt.Fprintf(&sb, `<th scope="col">%s</th>`, html.EscapeString(col))
	}
	sb.WriteString(`</tr></thead><tbody>`)
	for _, item := range items {
		m, _ := item.(map[string]any)
		sb.WriteString(`<tr>`)
		for _, col := range cols {
			v, ok := m[col]
			if !ok {
				sb.WriteString(`<td class="attr__empty">—</td>`)
				continue
			}
			fmt.Fprintf(&sb, `<td>%s</td>`, formatAttrValueCtx(v, depth+1, joinAttrPath(path, col), ctx))
		}
		sb.WriteString(`</tr>`)
	}
	sb.WriteString(`</tbody></table></div>`)
	return sb.String()
}

// isFlatObjectSlice reports whether every item is an object and every value
// renders inline, the only shape a table cell can hold without floating a box
// of its own inside a borderless cell.
func isFlatObjectSlice(items []any) bool {
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			return false
		}
		for _, v := range m {
			if isBlockAttrValue(v) {
				return false
			}
		}
	}
	return true
}

// attrItemsHTML renders a slice of objects as stacked blocks: the shape for
// items too wide or too nested for a table. It keeps the caller's depth, so
// swapping a table for blocks costs no nesting level and hides nothing.
func attrItemsHTML(items []any, depth int, path string, ctx *attrRenderCtx) string {
	var sb strings.Builder
	sb.WriteString(`<ol class="attr__items">`)
	for i, item := range items {
		m, _ := item.(map[string]any)
		fmt.Fprintf(&sb, `<li class="attr__item"><span class="attr__item-idx" aria-hidden="true">#%d</span>`, i+1)
		if len(m) == 0 {
			sb.WriteString(`<span class="attr__empty">—</span>`)
		} else {
			sb.WriteString(attrMapHTML(m, depth, path, ctx))
		}
		sb.WriteString(`</li>`)
	}
	sb.WriteString(`</ol>`)
	return sb.String()
}

// attrListHTML renders a slice of mixed shapes as a bullet list.
func attrListHTML(items []any, depth int, path string, ctx *attrRenderCtx) string {
	var sb strings.Builder
	sb.WriteString(`<ul class="attr__list">`)
	for _, item := range items {
		fmt.Fprintf(&sb, `<li>%s</li>`, formatAttrValueCtx(item, depth+1, path, ctx))
	}
	sb.WriteString(`</ul>`)
	return sb.String()
}

// attrFoldHTML wraps a compound value in a native disclosure.
func attrFoldHTML(summary, innerHTML string) string {
	return fmt.Sprintf(`<details class="attr__fold"><summary class="attr__fold-toggle">%s</summary>%s</details>`, summary, innerHTML)
}

// attrJSONFallbackHTML is the terminal rendering for values too deep to expand.
func attrJSONFallbackHTML(v any) string {
	b, err := json.Marshal(v)
	if err != nil { // cyclic synthetic data has no compact form
		return ""
	}
	return fmt.Sprintf(`<code class="attr__json">%s</code>`, html.EscapeString(string(b)))
}

// isBlockAttrValue reports whether a value renders as a block element, so the
// grid row spans both columns instead of squeezing it beside its label.
func isBlockAttrValue(v any) bool {
	switch val := v.(type) {
	case map[string]any:
		return len(val) > 0
	case []string:
		return len(val) > maxAttrInlineItems
	case []any:
		return len(val) > maxAttrInlineItems || (len(val) > 0 && classifySlice(val) != sliceAllScalar)
	default:
		return false
	}
}

// renderChainGraph writes the Document Stack chain as HTML to b.
// The output is pure HTML/CSS — no JavaScript.
func renderChainGraph(b *bufio.Writer, g DocChainGraph) {
	_, _ = b.WriteString("  <div class=\"chain-stack\">\n")

	if len(g.Upstream) > 0 {
		renderChainZone(b, "chain-zone--upstream", "Upstream Sources", g.Upstream)
		renderChainSeparator(b)
	}

	_, _ = b.WriteString("    <div class=\"chain-zone chain-zone--current\">\n")
	renderChainCard(b, g.Current)
	_, _ = b.WriteString("    </div>\n")

	if len(g.Downstream) > 0 {
		renderChainSeparator(b)
		renderChainZone(b, "chain-zone--downstream", "Downstream Consumers", g.Downstream)
	}

	_, _ = b.WriteString("  </div>\n")
}

// renderChainZone writes one horizontal zone (upstream or downstream)
// with its header and stacked tiers.
func renderChainZone(b *bufio.Writer, zoneClass, header string, tiers []ChainTier) {
	_, _ = fmt.Fprintf(b, "    <div class=\"chain-zone %s\">\n"+
		"      <div class=\"chain-zone-header\">%s</div>\n",
		zoneClass, header)
	for _, tier := range tiers {
		_, _ = fmt.Fprintf(b, "      <div class=\"chain-tier\">\n"+
			"        <div class=\"chain-tier-label\">%s</div>\n"+
			"        <div class=\"chain-tier-cards\">\n",
			html.EscapeString(tier.Label))
		for _, card := range tier.Cards {
			renderChainCard(b, card)
		}
		_, _ = b.WriteString("        </div>\n      </div>\n")
	}
	_, _ = b.WriteString("    </div>\n")
}

// renderChainSeparator writes the chevron rule between chain zones.
func renderChainSeparator(b *bufio.Writer) {
	_, _ = b.WriteString("    <div class=\"chain-separator\" aria-hidden=\"true\">\n" +
		"      <div class=\"chain-separator-line\"></div>\n" +
		"      <div class=\"chain-separator-chevron\">&#9662;</div>\n" +
		"      <div class=\"chain-separator-line\"></div>\n" +
		"    </div>\n")
}

// chainCardDataAttrs writes the relation data attributes used by the client
// and tests. The current doc is not a relation, so it carries none.
func chainCardDataAttrs(card ChainCard) string {
	if card.IsCurrent {
		return ""
	}
	attrs := fmt.Sprintf(` data-traces="%d"`, card.TraceCount)
	if card.Planned {
		attrs += ` data-planned="true"`
	}
	if card.Violating {
		attrs += ` data-violation="true"`
	}
	return attrs
}

// renderChainCard writes one <a> (or <span> for the current doc) card.
func renderChainCard(b *bufio.Writer, card ChainCard) {
	classes := []string{"chain-card"}
	if card.IsCurrent {
		classes = append(classes, "chain-card--current")
	}
	if card.IsExternal {
		classes = append(classes, "chain-card--external")
	}
	if card.Planned {
		classes = append(classes, "chain-card--planned")
	}
	if card.Violating {
		classes = append(classes, "chain-card--violation")
	}
	display := card.Title
	if display == "" {
		display = card.DirName
	}
	escapedDisplay := html.EscapeString(display)
	escapedDir := html.EscapeString(card.DirName)
	escapedHref := html.EscapeString(PageHref(card.Path))

	// state spans carry the hybrid card state (planned / violation) and the
	// real cross-document trace count, so a reader sees why a card is present.
	var state strings.Builder
	if card.TraceCount > 0 {
		fmt.Fprintf(&state, `<span class="chain-card-trace-count">%d %s</span>`, card.TraceCount, plural(card.TraceCount, "trace"))
	}
	if card.Planned {
		state.WriteString(`<span class="chain-card-state">0 traces · planned</span>`)
	}
	if card.Violating {
		state.WriteString(`<span class="chain-card-state chain-card-state--violation">upstream violation</span>`)
	}
	stateHTML := state.String()

	dataAttrs := chainCardDataAttrs(card)

	if card.IsCurrent || card.Path == "" {
		_, _ = b.WriteString("      <span class=\"")
		_, _ = b.WriteString(strings.Join(classes, " "))
		_, _ = b.WriteString("\" aria-current=\"page\"")
		_, _ = b.WriteString(dataAttrs)
		_, _ = b.WriteString(">\n")
		if card.IsExternal {
			_, _ = b.WriteString("        <span class=\"chain-card-glyph\" aria-hidden=\"true\">&#8599;</span>\n")
		}
		_, _ = b.WriteString("        <span class=\"chain-card-title\">")
		_, _ = b.WriteString(escapedDisplay)
		_, _ = b.WriteString("</span>\n")
		_, _ = b.WriteString("        <span class=\"chain-card-meta\">")
		_, _ = b.WriteString(escapedDir)
		if stateHTML != "" {
			_, _ = b.WriteString(" · ")
			_, _ = b.WriteString(stateHTML)
		}
		_, _ = b.WriteString("</span>\n")
		_, _ = b.WriteString("      </span>\n")
		return
	}

	_, _ = b.WriteString("      <a class=\"")
	_, _ = b.WriteString(strings.Join(classes, " "))
	_, _ = b.WriteString("\" href=\"")
	_, _ = b.WriteString(escapedHref)
	_, _ = b.WriteString("\"")
	_, _ = b.WriteString(dataAttrs)
	_, _ = b.WriteString(">\n")
	if card.IsExternal {
		_, _ = b.WriteString("        <span class=\"chain-card-glyph\" aria-hidden=\"true\">&#8599;</span>\n")
	}
	_, _ = b.WriteString("        <span class=\"chain-card-title\">")
	_, _ = b.WriteString(escapedDisplay)
	_, _ = b.WriteString("</span>\n")
	_, _ = b.WriteString("        <span class=\"chain-card-meta\">")
	_, _ = b.WriteString(escapedDir)
	if stateHTML != "" {
		_, _ = b.WriteString(" · ")
		_, _ = b.WriteString(stateHTML)
	}
	_, _ = b.WriteString("</span>\n")
	_, _ = b.WriteString("      </a>\n")
}
