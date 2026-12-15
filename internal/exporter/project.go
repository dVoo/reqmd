package exporter

import (
	"bufio"
	"fmt"
	"html"
	"io"
	"sort"
	"strings"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// CoverageSummary counts the coverage states of the given requirements.
type CoverageSummary struct {
	Requirements int
	Expected     int // requirements whose coverage is expected (not not-required)
	Covered      int
	Missing      int
	Unresolved   int
	NotRequired  int
	Drafts       int
}

// VerdictSummary counts verification states over the eligible measures of the
// given requirements. Unverified eligible measures are counted as NoVerdict,
// so percentages always divide by the eligible total.
type VerdictSummary struct {
	Eligible     int
	Pass         int
	Fail         int
	Skipped      int
	Inconclusive int
	NoVerdict    int
}

// LinkSummary counts trace link health across the given requirements.
type LinkSummary struct {
	Links      int
	Unresolved int
	Outdated   int
	Predated   int
}

// ProjectDoc is one document row on the project home page.
type ProjectDoc struct {
	Path         string
	Href         string
	Title        string
	Type         string
	DocumentID   string
	ImportedFrom string // import origin; empty for authored documents
	Requirements int
	Coverage     CoverageSummary
	Verdicts     VerdictSummary
	Links        LinkSummary
}

// ProjectIndex is the project-level home page: document discovery,
// project-wide health, actionable queues, and cross-document search.
type ProjectIndex struct {
	graph    graph.QueryGraph
	docs     []ProjectDoc // authored documents
	imported []ProjectDoc // imported documents, grouped by ImportedFrom at render
	hooks    RenderHooks
}

// NewProjectIndex builds the project home model from the graph's query surface.
// docs is the caller's catalog, so a filtered export publishes only what it
// exports; hrefFor maps a document directory path to the exported page href.
// Every document is resolved to its graph index by path, never by position.
func NewProjectIndex(g graph.QueryGraph, docs []model.Document, hrefFor func(string) string, hooks RenderHooks) *ProjectIndex {
	p := &ProjectIndex{graph: g, hooks: hooks}
	for _, doc := range docs {
		docIdx, ok := DocIndexByPath(g, doc.Path)
		if !ok {
			continue
		}
		summary := g.DocSummary(docIdx)
		if summary.Synthetic {
			continue
		}
		row := ProjectDoc{
			Path:         doc.Path,
			Href:         PageHref(hrefFor(doc.Path)),
			Title:        docTitle(doc),
			Type:         summary.Type,
			DocumentID:   summary.DocumentID,
			ImportedFrom: docImportedFrom(doc),
		}
		if row.Title == "" {
			row.Title = filepathBase(row.Path)
		}
		row.Coverage, row.Verdicts, row.Links = docTotals(g, docIdx)
		// The catalog describes the exported view: a filtered-out requirement is
		// neither counted nor linked.
		row.Requirements = row.Coverage.Requirements
		if row.ImportedFrom == "" {
			p.docs = append(p.docs, row)
		} else {
			p.imported = append(p.imported, row)
		}
	}
	sort.SliceStable(p.docs, func(i, j int) bool { return p.docs[i].Path < p.docs[j].Path })
	sort.SliceStable(p.imported, func(i, j int) bool { return p.imported[i].Path < p.imported[j].Path })
	return p
}

// docImportedFrom reads a document's import origin, trimmed so a blank string
// never becomes an unnamed group.
func docImportedFrom(doc model.Document) string {
	if doc.XReqmd == nil {
		return ""
	}
	return strings.TrimSpace(doc.XReqmd.ImportedFrom)
}

// DocIndexByPath resolves a document directory to its graph document index.
func DocIndexByPath(g graph.QueryGraph, dir string) (uint32, bool) {
	if g == nil {
		return 0, false
	}
	for i := 0; i < g.DocCount(); i++ {
		if g.DocSummary(uint32(i)).Dir == dir {
			return uint32(i), true
		}
	}
	return 0, false
}

// docTotals aggregates one document's coverage, verification and link health
// straight from the graph, scoped to the active --filter view so it describes
// the requirements the export actually writes: a filtered-out requirement has
// no page and no anchor to link to.
func docTotals(g graph.QueryGraph, docIdx uint32) (CoverageSummary, VerdictSummary, LinkSummary) {
	var cov CoverageSummary
	var ver VerdictSummary
	var links LinkSummary
	start, count := g.DocNodeRange(docIdx)
	for s := start; s < start+count; s++ {
		facts, ok := factsAt(g, s, nil, false)
		if !ok || !g.InFilter(s) {
			continue
		}
		cov.Requirements++
		cov.Drafts += facts.Cov.Drafts
		switch facts.Cov.State.String() {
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
		if facts.Ver.Eligible {
			ver.Eligible++
			switch facts.Ver.Outcome {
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
		for _, l := range facts.Up {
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
	}
	return cov, ver, links
}

// Export writes the project home page.
func (p *ProjectIndex) Export(w io.Writer) error { return RenderIndex(w, p) }

// renderTiles writes the project-wide summary tiles.
func (p *ProjectIndex) renderTiles(b *bufio.Writer) {
	var cov CoverageSummary
	var ver VerdictSummary
	var links LinkSummary
	var reqs int
	accumulate := func(d ProjectDoc) {
		reqs += d.Requirements
		cov.Covered += d.Coverage.Covered
		cov.Expected += d.Coverage.Expected
		cov.Missing += d.Coverage.Missing
		cov.Unresolved += d.Coverage.Unresolved
		cov.Drafts += d.Coverage.Drafts
		ver.Eligible += d.Verdicts.Eligible
		ver.Pass += d.Verdicts.Pass
		ver.Fail += d.Verdicts.Fail
		ver.Skipped += d.Verdicts.Skipped
		ver.Inconclusive += d.Verdicts.Inconclusive
		ver.NoVerdict += d.Verdicts.NoVerdict
		links.Links += d.Links.Links
		links.Unresolved += d.Links.Unresolved
		links.Outdated += d.Links.Outdated
		links.Predated += d.Links.Predated
	}
	for _, d := range p.docs {
		accumulate(d)
	}
	for _, d := range p.imported {
		accumulate(d)
	}

	_, _ = b.WriteString("<section class=\"tiles\" aria-label=\"Project health\">\n")
	tile := func(label, value, detail, state string, ratio float64) {
		cls := "tile"
		if state != "" {
			cls += " tile--" + state
		}
		_, _ = fmt.Fprintf(b, `<div class="%s"><span class="tile__label">%s</span><span class="tile__value">%s</span>`, cls, html.EscapeString(label), html.EscapeString(value))
		if ratio >= 0 {
			_, _ = fmt.Fprintf(b, `<span class="tile__bar" aria-hidden="true"><span class="tile__bar-fill" style="width:%.1f%%"></span></span>`, min(ratio, 1)*100)
		}
		_, _ = fmt.Fprintf(b, `<span class="tile__detail">%s</span></div>`+"\n", html.EscapeString(detail))
	}
	docDetail := fmt.Sprintf("%d documents", len(p.docs)+len(p.imported))
	if len(p.imported) > 0 {
		docDetail += fmt.Sprintf(" · %d imported", len(p.imported))
	}
	tile("Requirements", fmt.Sprintf("%d", reqs), docDetail, "", -1)

	coverageValue := "not required"
	coverageRatio := -1.0
	if cov.Expected > 0 {
		coverageValue = fmt.Sprintf("%d of %d", cov.Covered, cov.Expected)
		coverageRatio = float64(cov.Covered) / float64(cov.Expected)
	}
	state := ""
	if cov.Missing > 0 || cov.Unresolved > 0 {
		state = "attention"
	}
	tile("Coverage", coverageValue,
		fmt.Sprintf("%d missing · %d unresolved · %d draft downstreams ignored", cov.Missing, cov.Unresolved, cov.Drafts), state, coverageRatio)

	verValue := "no results"
	verRatio := -1.0
	if ver.Eligible > 0 {
		verValue = fmt.Sprintf("%d of %d pass", ver.Pass, ver.Eligible)
		verRatio = float64(ver.Pass) / float64(ver.Eligible)
	}
	// An approval waiting on a recorded verdict is attention, not failure;
	// only an actual failing verdict is a hard problem.
	state = ""
	if ver.Fail > 0 {
		state = "attention"
	} else if ver.NoVerdict > 0 {
		state = "pending"
	}
	tile("Verification", verValue,
		fmt.Sprintf("%d fail · %d no verdict · %d inconclusive · %d skipped", ver.Fail, ver.NoVerdict, ver.Inconclusive, ver.Skipped), state, verRatio)

	linkDetail := fmt.Sprintf("%d links · %d unresolved · %d stale", links.Links, links.Unresolved, links.Outdated+links.Predated)
	state = ""
	if links.Unresolved > 0 || links.Outdated+links.Predated > 0 {
		state = "attention"
	}
	tile("Trace links", fmt.Sprintf("%d", links.Links), linkDetail, state, -1)
	_, _ = b.WriteString("</section>\n")
}

// queueItem is one actionable finding on the project page.
type queueItem struct {
	Href  string
	ID    string
	Title string
	Note  string
}

// queueItemCap is the number of rows one project-home queue shows.
const queueItemCap = 50

// renderQueues writes the actionable exception lists. It scans every
// requirement of every catalogued document once, in catalog order, and caps
// each queue per bucket (authored and imported, 50 each) so hiding imported
// documents later cannot have let imported rows crowd out authored exceptions.
//
// shortcut: the scan also walks each node's trace links, which is the
// whole-subtree cost the home page pays. Cache the queue items per snapshot if
// "/" becomes hot on a 1M tree.
func (p *ProjectIndex) renderQueues(b *bufio.Writer) {
	g := p.graph
	authored := make([][]queueItem, len(projectQueueSpecs))
	imported := make([][]queueItem, len(projectQueueSpecs))
	authoredTotal := make([]int, len(projectQueueSpecs))
	importedTotal := make([]int, len(projectQueueSpecs))

	scan := func(docs []ProjectDoc, isImported bool) {
		for _, doc := range docs {
			docIdx, ok := DocIndexByPath(g, doc.Path)
			if !ok {
				continue
			}
			start, count := g.DocNodeRange(docIdx)
			for s := start; s < start+count; s++ {
				facts, ok := factsAt(g, s, nil, false)
				if !ok || !g.InFilter(s) {
					continue
				}
				id := g.IDString(s)
				for i, spec := range projectQueueSpecs {
					note, matched := spec.match(facts)
					if !matched {
						continue
					}
					it := queueItem{
						Href:  p.queueHref(doc, id, spec.query),
						ID:    id,
						Title: g.Title(s),
						Note:  note,
					}
					if isImported {
						importedTotal[i]++
						if len(imported[i]) < queueItemCap {
							imported[i] = append(imported[i], it)
						}
					} else {
						authoredTotal[i]++
						if len(authored[i]) < queueItemCap {
							authored[i] = append(authored[i], it)
						}
					}
				}
			}
		}
	}
	scan(p.docs, false)
	scan(p.imported, true)

	_, _ = b.WriteString("<section aria-label=\"Actionable findings\">\n")
	_, _ = b.WriteString("<h2>Needs attention</h2>\n")
	_, _ = b.WriteString(`<div class="queues">` + "\n")
	for i, spec := range projectQueueSpecs {
		total := authoredTotal[i] + importedTotal[i]
		if total == 0 {
			continue
		}
		shown := len(authored[i]) + len(imported[i])
		_, _ = fmt.Fprintf(b, `<div class="queue" data-authored-total="%d" data-imported-total="%d" data-authored-shown="%d" data-imported-shown="%d"><h3 class="queue__title">%s <span class="queue__count">%d</span></h3><p class="queue__body">%s</p>`+"\n",
			authoredTotal[i], importedTotal[i], len(authored[i]), len(imported[i]),
			html.EscapeString(spec.title), total, html.EscapeString(spec.body))
		_, _ = b.WriteString("<ul class=\"queue__list\">\n")
		for _, it := range authored[i] {
			p.renderQueueItem(b, it, false)
		}
		for _, it := range imported[i] {
			p.renderQueueItem(b, it, true)
		}
		_, _ = b.WriteString("</ul>\n")
		if shown < total {
			_, _ = fmt.Fprintf(b, `<p class="queue__more">Showing %d of %d.</p>`+"\n", shown, total)
		}
		_, _ = b.WriteString("</div>\n")
	}
	_, _ = b.WriteString("</div>\n</section>\n")
}

// renderQueueItem writes one queue row, tagging imported rows so the
// hide-imported toggle can drop them without disturbing authored findings.
func (p *ProjectIndex) renderQueueItem(b *bufio.Writer, it queueItem, imported bool) {
	attr := ""
	if imported {
		attr = " data-imported"
	}
	_, _ = fmt.Fprintf(b, `<li%s><a href="%s"><code>%s</code> <span class="queue__req-title">%s</span></a><span class="queue__note">%s</span></li>`+"\n",
		attr, html.EscapeString(it.Href), html.EscapeString(it.ID), html.EscapeString(it.Title), html.EscapeString(it.Note))
}

// queueHref is the deep link one queue item points at: the hook's URL when the
// caller can address pages (serve), else the document's own page carrying the
// queue's view state (export).
func (p *ProjectIndex) queueHref(doc ProjectDoc, id, query string) string {
	if p.hooks.QueueHref != nil {
		return p.hooks.QueueHref(doc.Path, id, query)
	}
	if query != "" {
		return doc.Href + "?" + query + "#" + id
	}
	return doc.Href + "#" + id
}

// filepathBase returns the last path element, tolerating URL separators.
func filepathBase(p string) string {
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		return p[i+1:]
	}
	return p
}

// queueSpec is one actionable queue: a title, an explanation, and the matcher
// that decides which requirement states belong to it. The same set drives the
// project home (server-rendered) and the document page's client-side queues,
// so titles, explanations and note wording exist once.
type queueSpec struct {
	id    string
	title string
	body  string
	match func(facts nodeFacts) (note string, ok bool)
	// filter is the client filter that isolates this queue's requirements, and
	// query the project-link URL state that opens with the same context.
	filter *stateFilter
	query  string
}

// stateFilter is one client filter selection: state.coverage or state.verdict.
type stateFilter struct {
	attr  string
	value string
}

// projectQueueSpecs is the fixed set of exception queues on the project home.
var projectQueueSpecs = []queueSpec{
	{
		id:     "missing-coverage",
		title:  "Missing coverage",
		body:   "Requirements whose expected downstream trace is missing or comes only from draft requirements.",
		match:  missingCoverageNote,
		filter: &stateFilter{attr: "state.coverage", value: graph.CoverageMissing},
		query:  "view=document&f=state.coverage%3Amissing-coverage",
	},
	{
		id:     "unresolved-coverage",
		title:  "Unresolved coverage sources",
		body:   "Requirements expecting coverage from a document-id or type that does not exist.",
		match:  unresolvedCoverageNote,
		filter: &stateFilter{attr: "state.coverage", value: graph.CoverageUnresolved},
		query:  "view=document&f=state.coverage%3Aunresolved",
	},
	{
		id:     "missing-verdict",
		title:  "Missing verdicts",
		body:   "Approved verification measures with no verification result.",
		match:  missingVerdictNote,
		filter: &stateFilter{attr: "state.verdict", value: "none"},
		query:  "view=coverage",
	},
	{
		id:     "failing-verification",
		title:  "Failing verification",
		body:   "Approved measures whose rolled-up verdict is fail.",
		match:  failingVerdictNote,
		filter: &stateFilter{attr: "state.verdict", value: "fail"},
		query:  "view=coverage",
	},
	{
		id:    "broken-traces",
		title: "Broken and stale traces",
		body:  "Unresolved trace references, outdated version pins, and predated pins.",
		match: brokenTraceNote,
		query: "view=coverage",
	},
}

// missingCoverageNote matches requirements whose coverage expectation is not
// met by an approved downstream requirement.
func missingCoverageNote(facts nodeFacts) (string, bool) {
	if facts.Cov.State.String() != graph.CoverageMissing {
		return "", false
	}
	misses, unknown := missFroms(facts.Cov)
	if len(unknown) > 0 {
		return strings.Join(append(misses, unknown...), ", "), true
	}
	return strings.Join(misses, ", "), true
}

// unresolvedCoverageNote matches requirements expecting coverage from an
// unknown document-id or type.
func unresolvedCoverageNote(facts nodeFacts) (string, bool) {
	if facts.Cov.State.String() != graph.CoverageUnresolved {
		return "", false
	}
	_, unknown := missFroms(facts.Cov)
	return strings.Join(unknown, ", "), true
}

// missingVerdictNote matches eligible measures with no result.
func missingVerdictNote(facts nodeFacts) (string, bool) {
	if !facts.Ver.Eligible || facts.Ver.Outcome != "" {
		return "", false
	}
	return "no verdict", true
}

// failingVerdictNote matches measures whose rolled-up verdict is fail.
func failingVerdictNote(facts nodeFacts) (string, bool) {
	if facts.Ver.Outcome != "fail" {
		return "", false
	}
	return facts.Ver.Source, true
}

// brokenTraceNote matches requirements with unresolved, outdated, or predated
// outbound trace links.
func brokenTraceNote(facts nodeFacts) (string, bool) {
	var notes []string
	for _, l := range facts.Up {
		switch {
		case !l.Resolved:
			notes = append(notes, "unresolved: "+l.Ref)
		case l.Direction == graph.DirOutdated:
			notes = append(notes, fmt.Sprintf("outdated pin %s~%d (upstream v%d)", l.ID, l.Pin, l.Version))
		case l.Direction == graph.DirPredated:
			notes = append(notes, fmt.Sprintf("predated pin %s~%d (upstream v%d)", l.ID, l.Pin, l.Version))
		}
	}
	return strings.Join(notes, "; "), len(notes) > 0
}

// renderCatalog writes the document catalog: authored documents as the main
// table, imported documents grouped into folded details sections by import
// origin. The two lists are kept apart so a reader can hide every imported
// proxy tree at once.
func (p *ProjectIndex) renderCatalog(b *bufio.Writer) {
	_, _ = b.WriteString(`<section class="catalog" aria-label="Documents">` + "\n")
	_, _ = b.WriteString(`  <div class="catalog__head"><h2>Documents</h2>` + "\n")
	if len(p.imported) > 0 {
		_, _ = b.WriteString(`    <label class="catalog__toggle"><input type="checkbox" data-hide-imported> Hide imported</label>` + "\n")
	}
	_, _ = b.WriteString(`  </div>` + "\n")
	if len(p.docs) > 0 {
		// Authored zero-requirement documents keep their rows: they are authored
		// content a reader must still be able to open. Only imported umbrella docs
		// (generated schema-only directories) fold into their group summary.
		p.renderDocTable(b, "catalog", p.docs, false)
	}
	p.renderImportedGroups(b)
	_, _ = b.WriteString("</section>\n")
}

// renderDocTable writes one document grid. skipEmpty drops zero-requirement
// documents from the rows (the imported umbrella schema-only docs fold into the
// group summary instead of reading as an empty row).
func (p *ProjectIndex) renderDocTable(b *bufio.Writer, id string, docs []ProjectDoc, skipEmpty bool) {
	_, _ = b.WriteString(`  <div class="table-scroll">` + "\n")
	if id != "" {
		_, _ = fmt.Fprintf(b, `  <table class="grid" id="%s">`+"\n", id)
	} else {
		_, _ = b.WriteString(`  <table class="grid">` + "\n")
	}
	_, _ = b.WriteString(`    <thead><tr><th scope="col">Document</th><th scope="col">Type</th><th scope="col" class="num">Requirements</th><th scope="col" class="num" title="Covered of requirements that expect coverage">Coverage</th><th scope="col" class="num" title="Eligible measures with a verdict">Verified</th><th scope="col" class="num" title="Unresolved trace references">Broken</th></tr></thead>` + "\n")
	_, _ = b.WriteString(`    <tbody>` + "\n")
	for _, d := range docs {
		if skipEmpty && d.Requirements == 0 {
			continue
		}
		p.renderDocRow(b, d)
	}
	_, _ = b.WriteString("    </tbody>\n  </table>\n  </div>\n")
}

// renderDocRow writes one catalog row.
func (p *ProjectIndex) renderDocRow(b *bufio.Writer, d ProjectDoc) {
	covered := "—"
	bar := ""
	if d.Coverage.Expected > 0 {
		covered = fmt.Sprintf("%d/%d", d.Coverage.Covered, d.Coverage.Expected)
		tone := ""
		if d.Coverage.Missing+d.Coverage.Unresolved > 0 {
			tone = " cell-bar__fill--attention"
		}
		bar = fmt.Sprintf(`<span class="cell-bar" aria-hidden="true"><span class="cell-bar__fill%s" style="width:%.1f%%"></span></span>`,
			tone, float64(d.Coverage.Covered)/float64(d.Coverage.Expected)*100)
	}
	verified := "—"
	if d.Verdicts.Eligible > 0 {
		verified = fmt.Sprintf("%d/%d", d.Verdicts.Pass, d.Verdicts.Eligible)
		if d.Verdicts.Fail > 0 {
			verified += fmt.Sprintf(" · %d fail", d.Verdicts.Fail)
		}
	}
	typeCell := "—"
	if d.Type != "" {
		typeCell = `<span class="catalog__type">` + html.EscapeString(d.Type) + `</span>`
	}
	_, _ = fmt.Fprintf(b, `<tr data-href="%s"><td class="cell-title"><a href="%s">%s</a><span class="cell-sub">%s</span></td><td>%s</td><td class="num">%d</td><td class="num%s">%s%s</td><td class="num%s">%s</td><td class="num%s">%d</td></tr>`+"\n",
		html.EscapeString(d.Href),
		html.EscapeString(d.Href), html.EscapeString(d.Title), html.EscapeString(filepathBase(d.Path)),
		typeCell, d.Requirements,
		attentionClass(d.Coverage.Missing+d.Coverage.Unresolved > 0), covered, bar,
		attentionClass(d.Verdicts.Fail > 0), verified,
		attentionClass(d.Links.Unresolved > 0), d.Links.Unresolved)
}

// importedGroup is one import origin's folded set of documents.
type importedGroup struct {
	name   string
	docs   []ProjectDoc
	reqs   int
	broken int
}

// renderImportedGroups writes one folded <details> per import origin, in the
// order the origins first appear in the (path-sorted) imported list. The
// zero-requirement umbrella document of a group contributes to the summary but
// not to the table rows.
func (p *ProjectIndex) renderImportedGroups(b *bufio.Writer) {
	for _, g := range groupImported(p.imported) {
		summary := g.name
		summary += fmt.Sprintf(" · %d %s", len(g.docs), plural(len(g.docs), "document"))
		if g.reqs > 0 {
			summary += fmt.Sprintf(" · %d %s", g.reqs, plural(g.reqs, "requirement"))
		}
		if g.broken > 0 {
			summary += fmt.Sprintf(" · %d broken", g.broken)
		}
		_, _ = fmt.Fprintf(b, `<details class="catalog-group" data-imported-group="%s">`+"\n", html.EscapeString(g.name))
		_, _ = fmt.Fprintf(b, "  <summary>%s</summary>\n", html.EscapeString(summary))
		if rowCount := len(g.docs); rowCount == 0 {
			_, _ = b.WriteString(`  <p class="muted">No documents.</p>` + "\n")
		} else {
			p.renderDocTable(b, "", g.docs, true)
		}
		_, _ = b.WriteString("</details>\n")
	}
}

// groupImported folds the imported document list into per-origin groups.
func groupImported(docs []ProjectDoc) []importedGroup {
	var order []string
	byName := make(map[string]*importedGroup)
	for _, d := range docs {
		g := byName[d.ImportedFrom]
		if g == nil {
			g = &importedGroup{name: d.ImportedFrom}
			byName[d.ImportedFrom] = g
			order = append(order, d.ImportedFrom)
		}
		g.docs = append(g.docs, d)
		g.reqs += d.Requirements
		g.broken += d.Links.Unresolved
	}
	out := make([]importedGroup, 0, len(order))
	for _, name := range order {
		out = append(out, *byName[name])
	}
	return out
}

// attentionClass returns a modifier class when a count should stand out.
func attentionClass(bad bool) string {
	if bad {
		return " cell--attention"
	}
	return ""
}
