package exporter

import (
	"bufio"
	"encoding/json"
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
	Level        string
	DocumentID   string
	Requirements int
	Coverage     CoverageSummary
	Verdicts     VerdictSummary
	Links        LinkSummary
	IDs          []string
}

// ProjectIndex is the project-level home page: document discovery,
// project-wide health, actionable queues, and cross-document search.
type ProjectIndex struct {
	graph    graph.QueryGraph
	titleMap map[string]string
	docs     []ProjectDoc
	hooks    RenderHooks
}

// NewProjectIndex builds the project home model from the graph's query surface.
// docs is the caller's catalog, so a filtered export publishes only what it
// exports; hrefFor maps a document directory path to the exported page href.
// Every document is resolved to its graph index by path, never by position.
func NewProjectIndex(g graph.QueryGraph, docs []model.Document, hrefFor func(string) string, hooks RenderHooks) *ProjectIndex {
	p := &ProjectIndex{graph: g, hooks: hooks}
	total := 0
	idxs := make([]uint32, len(docs))
	found := make([]bool, len(docs))
	for i, doc := range docs {
		idxs[i], found[i] = docIndexByPath(g, doc.Path)
		if !found[i] || g.DocSummary(idxs[i]).Synthetic {
			continue
		}
		// Count only what the export writes, so the payload gate below agrees
		// with the requirement counts the catalog rows report.
		start, count := g.DocNodeRange(idxs[i])
		for s := start; s < start+count; s++ {
			if !g.Synthetic(s) && g.InFilter(s) {
				total++
			}
		}
	}
	// The requirement IDs and titles are only needed by the inline search
	// payload, which the home page leaves out above the search threshold.
	collect := !hooks.searchOmitted(total)
	if collect {
		p.titleMap = make(map[string]string, total)
	}

	for i, doc := range docs {
		if !found[i] {
			continue
		}
		summary := g.DocSummary(idxs[i])
		if summary.Synthetic {
			continue
		}
		row := ProjectDoc{
			Path:       doc.Path,
			Href:       hrefFor(doc.Path),
			Title:      docTitle(doc),
			Level:      summary.Level,
			DocumentID: summary.DocumentID,
		}
		if row.Title == "" {
			row.Title = row.Path
		}
		row.Coverage, row.Verdicts, row.Links = docTotals(g, idxs[i], collect, p.titleMap, &row.IDs)
		// The catalog describes the exported view: a filtered-out requirement is
		// neither counted nor linked.
		row.Requirements = row.Coverage.Requirements
		p.docs = append(p.docs, row)
	}
	sort.SliceStable(p.docs, func(i, j int) bool { return p.docs[i].Path < p.docs[j].Path })
	return p
}

// docIndexByPath resolves a document directory to its graph document index.
func docIndexByPath(g graph.QueryGraph, dir string) (uint32, bool) {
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
// no page and no anchor to link to. collect adds every in-view requirement ID
// to *ids (and its title to titleMap), which only the below-threshold inline
// search payload needs.
func docTotals(g graph.QueryGraph, docIdx uint32, collect bool, titleMap map[string]string, ids *[]string) (CoverageSummary, VerdictSummary, LinkSummary) {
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
		if collect {
			id := g.IDString(s)
			*ids = append(*ids, id)
			if title := g.Title(s); title != "" {
				titleMap[id] = title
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
	for _, d := range p.docs {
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
	tile("Requirements", fmt.Sprintf("%d", reqs), fmt.Sprintf("%d documents", len(p.docs)), "", -1)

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

// renderSearch writes the cross-document search input and result list. inline
// is false above the pagination threshold, where the requirement index is not
// embedded: the live server then searches through its endpoint instead.
func (p *ProjectIndex) renderSearch(b *bufio.Writer, inline bool) {
	if !inline && p.hooks.SearchEndpoint == "" {
		_, _ = fmt.Fprintf(b, `<section class="project-search" aria-label="Search requirements">
  <h2>Search requirements</h2>
  <p class="muted">%s</p>
</section>
`, html.EscapeString(searchPlaceholder))
		return
	}
	endpoint := ""
	if p.hooks.SearchEndpoint != "" {
		endpoint = ` data-search-endpoint="` + html.EscapeString(p.hooks.SearchEndpoint) + `"`
	}
	_, _ = fmt.Fprintf(b, `<section class="project-search" aria-label="Search requirements">
  <h2>Search requirements</h2>
  <input type="search" class="search" data-project-search%s placeholder="Search ID or title across every document…" autocomplete="off" spellcheck="false" aria-label="Search requirements">
  <ul class="results" data-project-results></ul>
</section>
`, endpoint)
	if p.hooks.SearchEndpoint != "" {
		// Only a served index above the threshold searches server-side, so its
		// client wiring is inline: the shared bundle carries the inline-payload
		// path and stays byte-identical.
		_, _ = b.WriteString("<script>\n" + searchEndpointScript + "</script>\n")
	}
}

// searchEndpointScript queries the live search endpoint and renders the same
// rows the inline payload renders.
const searchEndpointScript = `(function(){
  var input=document.querySelector('[data-project-search]');
  var list=document.querySelector('[data-project-results]');
  if(!input||!list) return;
  var endpoint=input.getAttribute('data-search-endpoint');
  var timer;
  function row(r){
    var li=document.createElement('li');
    var a=document.createElement('a');
    a.setAttribute('href',r.href||'#');
    var code=document.createElement('code');
    code.textContent=r.id||'';
    var title=document.createElement('span');
    title.className='queue__req-title';
    title.textContent=r.title||'';
    a.appendChild(code);a.appendChild(title);
    var doc=document.createElement('span');
    doc.className='queue__note';
    doc.textContent=r.doc||'';
    li.appendChild(a);li.appendChild(doc);
    return li;
  }
  function show(rows){
    while(list.firstChild) list.removeChild(list.firstChild);
    if(!rows.length){
      var li=document.createElement('li');
      li.className='muted';li.textContent='No matching requirements.';
      list.appendChild(li);return;
    }
    var count=document.createElement('li');
    count.className='results__count';
    count.textContent=rows.length+(rows.length===1?' match.':' matches.');
    list.appendChild(count);
    rows.slice(0,50).forEach(function(r){list.appendChild(row(r));});
  }
  input.addEventListener('input',function(){
    clearTimeout(timer);
    var q=input.value.trim();
    timer=setTimeout(function(){
      if(!q){while(list.firstChild) list.removeChild(list.firstChild);return;}
      fetch(endpoint+'?q='+encodeURIComponent(q)).then(function(r){return r.json();}).then(show).catch(function(){
        while(list.firstChild) list.removeChild(list.firstChild);
      });
    },120);
  });
})();`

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
// each queue so the page stays bounded; the full count is kept so the section
// can say what was cut.
//
// shortcut: the scan also walks each node's trace links, which is the
// whole-subtree cost the home page pays. Cache the queue items per snapshot if
// "/" becomes hot on a 1M tree.
func (p *ProjectIndex) renderQueues(b *bufio.Writer) {
	g := p.graph
	items := make([][]queueItem, len(projectQueueSpecs))
	totals := make([]int, len(projectQueueSpecs))
	for _, doc := range p.docs {
		docIdx, ok := docIndexByPath(g, doc.Path)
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
				totals[i]++
				if len(items[i]) >= queueItemCap {
					continue
				}
				items[i] = append(items[i], queueItem{
					Href:  p.queueHref(doc, id, spec.query),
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
		body:   "Requirements expecting coverage from a document-id or level that does not exist.",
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
// unknown document-id or level.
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

// renderCatalog writes the document catalog table.
func (p *ProjectIndex) renderCatalog(b *bufio.Writer) {
	_, _ = b.WriteString(`<section class="catalog" aria-label="Documents">
  <h2>Documents</h2>
  <div class="table-scroll">
  <table class="grid" id="catalog">
    <thead><tr><th scope="col">Document</th><th scope="col">Level</th><th scope="col" class="num">Requirements</th><th scope="col" class="num" title="Covered of requirements that expect coverage">Coverage</th><th scope="col" class="num" title="Eligible measures with a verdict">Verified</th><th scope="col" class="num" title="Unresolved trace references">Broken</th></tr></thead>
    <tbody>
`)
	for _, d := range p.docs {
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
		level := "—"
		if d.Level != "" {
			level = `<span class="catalog__level">` + html.EscapeString(d.Level) + `</span>`
		}
		_, _ = fmt.Fprintf(b, `<tr data-href="%s"><td class="cell-title"><a href="%s">%s</a><span class="cell-sub">%s</span></td><td>%s</td><td class="num">%d</td><td class="num%s">%s%s</td><td class="num%s">%s</td><td class="num%s">%d</td></tr>`+"\n",
			html.EscapeString(d.Href),
			html.EscapeString(d.Href), html.EscapeString(d.Title), html.EscapeString(filepathBase(d.Path)),
			level, d.Requirements,
			attentionClass(d.Coverage.Missing+d.Coverage.Unresolved > 0), covered, bar,
			attentionClass(d.Verdicts.Fail > 0), verified,
			attentionClass(d.Links.Unresolved > 0), d.Links.Unresolved)
	}
	_, _ = b.WriteString("    </tbody>\n  </table>\n  </div>\n</section>\n")
}

// attentionClass returns a modifier class when a count should stand out.
func attentionClass(bad bool) string {
	if bad {
		return " cell--attention"
	}
	return ""
}

// projectIndexCapacity pre-sizes the cross-document search index.
const projectIndexCapacity = 512

// renderProjectJSON writes the cross-document requirement index used by the
// project search.
func renderProjectJSON(b *bufio.Writer, p *ProjectIndex) {
	type entry struct {
		ID    string `json:"id"`
		Title string `json:"title,omitempty"`
		Href  string `json:"href"`
		Doc   string `json:"doc"`
	}
	entries := make([]entry, 0, projectIndexCapacity)
	for _, d := range p.docs {
		for _, id := range d.IDs {
			entries = append(entries, entry{ID: id, Title: p.titleMap[id], Href: d.Href + "#" + id, Doc: d.Title})
		}
	}
	data, _ := json.Marshal(entries)
	_, _ = fmt.Fprintf(b, "<script type=\"application/json\" id=\"project-reqs\">%s</script>\n", data)
}
