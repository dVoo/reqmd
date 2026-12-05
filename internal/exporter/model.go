package exporter

import (
	"fmt"
	"sort"
	"strings"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// filterSet is the per-attribute sorted unique values collected across
// all requirements, used to populate the search toolbar filter menus.
type filterSet map[string][]string

// traceLink is one trace link as the views present it: the graph's authored
// ref and pin health, the target's title, and its cross-document href. Href is
// empty for a same-page target, which the client and the card address by
// fragment; an unresolved link carries the authored Ref only. FilteredOut marks
// a link whose target resolved in the full tree but is outside the exported
// view: it is not broken, so Resolved stays true, but it has no href because no
// exported page carries its anchor.
type traceLink struct {
	ID          string `json:"id,omitempty"`
	Ref         string `json:"ref"`
	Title       string `json:"title,omitempty"`
	Href        string `json:"href,omitempty"`
	Direction   string `json:"direction,omitempty"`
	Pin         int    `json:"pin,omitempty"`
	Version     int    `json:"version,omitempty"`
	Pinned      bool   `json:"pinned,omitempty"`
	Resolved    bool   `json:"resolved"`
	FilteredOut bool   `json:"filteredOut,omitempty"`
}

// href is the href the link renders with: the cross-document target, or the
// same-page fragment when the target sits on this page.
func (l traceLink) href() string {
	if l.Href != "" {
		return l.Href
	}
	if l.ID == "" {
		return ""
	}
	return "#" + l.ID
}

// pageNode is one content node in the shared view model. Body and rationale
// are deliberately absent: the server-rendered Document view is their single
// representation and analytical views read them from the DOM.
type pageNode struct {
	ID       string         `json:"id"`
	Type     string         `json:"type,omitempty"` // omitted for requirements
	Title    string         `json:"title,omitempty"`
	Attrs    map[string]any `json:"attrs,omitempty"`
	Coverage string         `json:"coverage,omitempty"`
	Verdict  string         `json:"verdict,omitempty"`
	Eligible bool           `json:"eligible,omitempty"`
	Drafts   int            `json:"drafts,omitempty"`
	Up       []traceLink    `json:"up,omitempty"`
	Down     []traceLink    `json:"down,omitempty"`
	// Queues maps the exception queue IDs this requirement belongs to onto the
	// note the queue shows for it. The sets exist once, in projectQueueSpecs.
	Queues map[string]string `json:"queues,omitempty"`
}

// pageDocMeta carries the document facts the client toolbar and views show.
type pageDocMeta struct {
	Title      string `json:"title"`
	Dir        string `json:"dir"`
	DocumentID string `json:"documentId,omitempty"`
	Level      string `json:"level,omitempty"`
	// SearchDocID is the document's identity in the search index, so the palette
	// can scope "This doc" without reconstructing the rel-path rule in JS.
	SearchDocID string `json:"searchDocId,omitempty"`
}

// pageQueue is one actionable exception queue the document view renders. The
// client groups the filtered requirements by membership; the membership, the
// note wording, and the explanation all come from projectQueueSpecs.
type pageQueue struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	FilterAttr  string `json:"filterAttr,omitempty"`
	FilterValue string `json:"filterValue,omitempty"`
}

// pageModel is the single view model for one exported document page. Every
// analytical view, count, aggregate, and outline is derived from it, and the
// filters are the only filtering input.
type pageModel struct {
	Doc            pageDocMeta       `json:"doc"`
	Filters        filterSet         `json:"filters"`
	DefaultStatus  string            `json:"defaultStatus,omitempty"`
	StatusEnabled  bool              `json:"statusEnabled"`
	HasResults     bool              `json:"hasResults"`
	TableCols      []string          `json:"attributeColumns,omitempty"`
	Nodes          []pageNode        `json:"nodes"`
	Queues         []pageQueue       `json:"queues"`
	CoverageLabels map[string]string `json:"coverageLabels"`
}

// coverageLabels is the chip text for every coverage state, so the client does
// not keep its own copy of the vocabulary.
var coverageLabels = map[string]string{
	graph.CoverageCovered:     "covered",
	graph.CoverageMissing:     "missing coverage",
	graph.CoverageUnresolved:  "unresolved source",
	graph.CoverageNotRequired: "not required",
}

// renderData is the single O(n) intermediate produced by buildRenderData: it
// powers the server-rendered TOC, the filter menus, and the view model.
type renderData struct {
	Filters         filterSet
	OmittedFilters  []string
	StatusBreakdown []statusBreakdownItem
	Anchors         map[*model.Node]string
	Nodes           []*model.Node
}

// buildRenderData runs a single O(n) pass over the document content tree to
// produce the per-document data the rendering helpers need: the filter set,
// the per-status breakdown, and the stable DOM anchors.
//
// Every node gets a stable anchor: requirements anchor on their ID,
// containers and info items on a generated "info-N" anchor (N = document
// order sequence). The same anchors are used by the TOC and by the rendered
// DOM so scroll-spy stays consistent.
func buildRenderData(doc model.Document) *renderData {
	reqs := doc.Requirements()
	filters, omitted := buildFilters(reqs, doc)
	rd := &renderData{
		Filters:        filters,
		OmittedFilters: omitted,
		Anchors:        make(map[*model.Node]string, len(reqs)),
		Nodes:          doc.Nodes,
	}

	// Stable DOM anchor for every node. Requirements use their ID; sections get a
	// title-derived slug so a bookmark to a chapter survives unrelated edits
	// (a positional counter would renumber on every insertion and give a
	// filtered export a different anchor than the unfiltered one). Collisions,
	// including a clash with a requirement ID, take a deterministic numeric
	// suffix in traversal order.
	used := make(map[string]int, len(reqs))
	for _, n := range reqs {
		used[n.ID]++
	}
	var assign func(nodes []*model.Node)
	assign = func(nodes []*model.Node) {
		for _, n := range nodes {
			if n.Kind == model.KindRequirement {
				rd.Anchors[n] = n.ID
			} else {
				base := sectionSlug(n.Title)
				anchor := base
				if used[anchor] > 0 {
					for i := 2; ; i++ {
						candidate := fmt.Sprintf("%s-%d", base, i)
						if used[candidate] == 0 {
							anchor = candidate
							break
						}
					}
				}
				used[anchor]++
				rd.Anchors[n] = anchor
			}
			assign(n.Children)
		}
	}
	assign(doc.Nodes)

	if doc.XReqmd == nil || !doc.XReqmd.IgnoreStatus {
		var additions []string
		if doc.XReqmd != nil {
			additions = doc.XReqmd.AdditionalStatusValues
		}
		rd.StatusBreakdown = countStatusBreakdown(reqs, additions)
	}
	return rd
}

// buildPageModel turns the document tree and the graph's query surface into the
// shared view model. resolveLink maps a requirement ID to a cross-document
// href; a nil resolver yields same-page fragments. propOrder is the schema
// property order used to order the table's attribute columns.
func buildPageModel(doc model.Document, rd *renderData, g graph.QueryGraph, resolveLink func(string) string, propOrder []string) pageModel {
	p := pageMeta(doc, rd, g, propOrder)
	href := modelHref(resolveLink)
	var walk func(nodes []*model.Node)
	walk = func(nodes []*model.Node) {
		for _, n := range nodes {
			p.Nodes = append(p.Nodes, pageNodeFor(n, rd.Anchors[n], g, href))
			walk(n.Children)
		}
	}
	walk(rd.Nodes)
	return p
}

// sectionSlug turns a section title into a stable DOM anchor: lowercase ASCII
// letters and digits, runs of anything else collapsed to a single hyphen. An
// untitled section (the document preamble) becomes "sec-preamble".
func sectionSlug(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return "sec-preamble"
	}
	var b strings.Builder
	b.Grow(len(title) + 4)
	b.WriteString("sec-")
	dash := false
	for _, r := range strings.ToLower(title) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		default:
			if !dash {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	slug := strings.TrimRight(b.String(), "-")
	if slug == "sec-" {
		return "sec"
	}
	return slug
}

// pageMeta fills the document-level model fields.
func pageMeta(doc model.Document, rd *renderData, g graph.QueryGraph, propOrder []string) pageModel {
	p := pageModel{
		Doc: pageDocMeta{
			Title: docTitle(doc),
			Dir:   doc.Path,
		},
		Filters:        rd.Filters,
		StatusEnabled:  doc.XReqmd == nil || !doc.XReqmd.IgnoreStatus,
		HasResults:     g != nil && g.HasResults(),
		TableCols:      attributeColumns(doc, propOrder),
		Nodes:          make([]pageNode, 0, len(rd.Nodes)),
		Queues:         pageQueues(),
		CoverageLabels: coverageLabels,
	}
	if p.StatusEnabled {
		p.DefaultStatus = model.StatusApproved
	}
	if doc.XReqmd != nil {
		p.Doc.DocumentID = doc.XReqmd.DocumentID
		p.Doc.Level = doc.XReqmd.Level
	}
	return p
}

// modelHref resolves cross-document links for the model, falling back to an
// empty href (the client uses the same-page anchor).
func modelHref(resolveLink func(string) string) func(string) string {
	return func(id string) string {
		if resolveLink == nil {
			return ""
		}
		return resolveLink(id)
	}
}

// pageNodeFor converts one content node, attaching graph-derived state for
// requirement nodes.
func pageNodeFor(n *model.Node, anchor string, g graph.QueryGraph, href func(string) string) pageNode {
	pn := pageNode{ID: anchor, Title: n.Title}
	if n.Kind != model.KindRequirement {
		pn.Type = n.Kind.String()
		return pn
	}
	pn.ID = n.ID
	pn.Attrs = attrsForModel(n.Attrs)
	idx, ok := lookupNode(g, n.ID)
	if !ok {
		return pn
	}
	facts, ok := factsAt(g, idx, href, true)
	if !ok {
		return pn
	}
	pn.Coverage = facts.Cov.State.String()
	pn.Verdict = facts.Ver.Outcome
	pn.Eligible = facts.Ver.Eligible
	pn.Drafts = facts.Cov.Drafts
	pn.Up = facts.Up
	pn.Down = facts.Down
	for _, spec := range projectQueueSpecs {
		if note, ok := spec.match(facts); ok {
			if pn.Queues == nil {
				pn.Queues = make(map[string]string, len(projectQueueSpecs))
			}
			pn.Queues[spec.id] = note
		}
	}
	return pn
}

// pageQueues projects the project-home queue specs into the document view
// model, so the client renders the same titles, explanations, and filters.
func pageQueues() []pageQueue {
	out := make([]pageQueue, 0, len(projectQueueSpecs))
	for _, spec := range projectQueueSpecs {
		q := pageQueue{ID: spec.id, Title: spec.title, Body: spec.body}
		if spec.filter != nil {
			q.FilterAttr = spec.filter.attr
			q.FilterValue = spec.filter.value
		}
		out = append(out, q)
	}
	return out
}

// attributeColumns returns every attribute present on at least one
// requirement, in schema property order followed by undeclared extras A→Z.
// `trace` and `status` are excluded: both have dedicated presentation
// (trace link columns and the status chip/column).
func attributeColumns(doc model.Document, propOrder []string) []string {
	reqs := doc.Requirements()
	seen := make(map[string]struct{}, len(propOrder))
	cols := make([]string, 0, len(propOrder))
	for _, prop := range propOrder {
		if prop == model.AttrTrace || prop == model.AttrStatus {
			continue
		}
		seen[prop] = struct{}{}
		for _, req := range reqs {
			if _, ok := req.Attrs[prop]; ok {
				cols = append(cols, prop)
				break
			}
		}
	}
	var extra []string
	for _, req := range reqs {
		for k := range req.Attrs {
			if k == model.AttrTrace || k == model.AttrStatus {
				continue
			}
			if _, declared := seen[k]; !declared {
				seen[k] = struct{}{}
				extra = append(extra, k)
			}
		}
	}
	sort.Strings(extra)
	return append(cols, extra...)
}

// attrsForModel copies a requirement's attributes for the client model,
// dropping `trace` (represented by the Up links).
func attrsForModel(attrs map[string]any) map[string]any {
	if len(attrs) == 0 {
		return nil
	}
	out := make(map[string]any, len(attrs))
	for k, v := range attrs {
		if k == model.AttrTrace {
			continue
		}
		out[k] = v
	}
	return out
}

// nodeFacts is what one requirement reads from the graph for its card and its
// model row: the coverage conclusion, the verification roll-up, and the trace
// links. It is a read of the query surface, not a cached analysis.
type nodeFacts struct {
	Cov  graph.CoverageDetail
	Ver  graph.VerificationDetail
	Up   []traceLink
	Down []traceLink
}

// factsAt reads one requirement's facts from the graph. withDown adds the
// reverse links, which only the document views render.
func factsAt(g graph.QueryGraph, idx uint32, href func(string) string, withDown bool) (nodeFacts, bool) {
	if g == nil || g.Synthetic(idx) {
		return nodeFacts{}, false
	}
	facts := nodeFacts{
		Cov: g.CoverageDetail(idx),
		Ver: g.VerificationDetail(idx),
		Up:  upstreamLinks(g, idx, href),
	}
	if withDown {
		facts.Down = downLinks(g, idx, href)
	}
	return facts, true
}

// lookupNode resolves a requirement ID to its graph node, reporting false when
// there is no graph or the ID is unknown.
func lookupNode(g graph.QueryGraph, id string) (uint32, bool) {
	if g == nil {
		return 0, false
	}
	return g.LookupID(id)
}

// upstreamLinks reads a requirement's declared trace refs as the views present them:
// a link to an authored requirement keeps its target's title and href, an
// unresolved one stays visible as a broken ref, and a link that points at
// evidence (a synthetic node) is dropped. The slice is always non-nil.
func upstreamLinks(g graph.QueryGraph, idx uint32, href func(string) string) []traceLink {
	links := g.TraceLinks(idx)
	out := make([]traceLink, 0, len(links))
	for _, link := range links {
		l := traceLink{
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
			l.ID = link.ID
			l.Title = g.Title(target)
			// A target outside the filtered view is on no exported page, so it
			// gets no href: the renderer shows it as excluded, not as broken.
			l.FilteredOut = !g.InFilter(target)
			if !l.FilteredOut {
				l.Href = pageHref(href, link.ID)
			}
		}
		out = append(out, l)
	}
	return out
}

// downLinks mirrors every inbound trace link into its target's downstream list,
// keeping the authored pin and its health, sorted by source ID so the output is
// deterministic.
func downLinks(g graph.QueryGraph, idx uint32, href func(string) string) []traceLink {
	inbound := g.Inbound(idx)
	if len(inbound) == 0 {
		return nil
	}
	id := g.IDString(idx)
	var down []traceLink
	for _, in := range inbound {
		if g.Synthetic(in.Node) {
			continue
		}
		for _, link := range g.TraceLinks(in.Node) {
			if !link.Resolved || link.ID != id {
				continue
			}
			l := traceLink{
				ID:          in.ID,
				Ref:         link.Ref,
				Title:       g.Title(in.Node),
				Direction:   link.Direction,
				Pin:         link.Pin,
				Version:     link.Version,
				Pinned:      link.Pinned,
				Resolved:    true,
				FilteredOut: !g.InFilter(in.Node),
			}
			if !l.FilteredOut {
				l.Href = pageHref(href, in.ID)
			}
			down = append(down, l)
		}
	}
	sort.SliceStable(down, func(i, j int) bool { return down[i].ID < down[j].ID })
	return down
}

// pageHref resolves a target's cross-document href for the model. A same-page
// fragment needs no href: the client and the card fall back to it.
func pageHref(href func(string) string, id string) string {
	if href == nil {
		return ""
	}
	if target := href(id); !strings.HasPrefix(target, "#") {
		return target
	}
	return ""
}

// missFroms splits the unmet expectations behind a missing or unresolved
// conclusion into the known sources and the unknown ones.
func missFroms(cov graph.CoverageDetail) (misses, unknown []string) {
	for _, miss := range cov.Misses {
		if miss.Kind == graph.CoverageMissUnknown {
			unknown = append(unknown, miss.From)
		} else {
			misses = append(misses, miss.From)
		}
	}
	return misses, unknown
}

// sortedKeys returns the keys of a string-keyed map in sorted order.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
