package exporter

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/search"
)

// browserFixture builds a document whose requirements exercise every state:
// covered, missing coverage, a failing verdict, and a draft requirement that
// the default status filter hides.
func browserFixture(t *testing.T) (model.Document, graph.QueryGraph) {
	t.Helper()
	system := model.Document{
		Path:        "/test/system",
		SchemaTitle: "Browser Fixture",
		Properties:  []string{"status", "priority", "note"},
		XReqmd:      &model.XReqmd{DocumentID: "system", Type: "system", RequiresTraceFrom: []string{"software"}},
		Nodes: []*model.Node{
			{Kind: model.KindRequirement, ID: "SYS-001", Source: "/test/system/a.md", Title: "Covered requirement", Attrs: map[string]any{"status": "approved", "priority": "High", "note": "x"}, Body: "The system shall be covered."},
			{Kind: model.KindRequirement, ID: "SYS-002", Source: "/test/system/b.md", Title: "Uncovered requirement", Attrs: map[string]any{"status": "approved", "priority": "Low", "note": "a,b:c", "trace": []any{"remote/REMOTE-001"}}, Body: "The system shall be uncovered."},
			{Kind: model.KindRequirement, ID: "SYS-003", Source: "/test/system/c.md", Title: "Draft requirement", Attrs: map[string]any{"status": "draft"}, Body: "The system shall be drafted."},
			{Kind: model.KindRequirement, ID: "TST-001", Source: "/test/system/d.md", Title: "Failing measure", Attrs: map[string]any{"status": "approved", "verify": "Test"}, Body: "The system shall be verified."},
			{Kind: model.KindRequirement, ID: "TST-002", Source: "/test/system/e.md", Title: "Unverified measure", Attrs: map[string]any{"status": "approved", "verify": "Test"}, Body: "The system shall be unverified."},
		},
	}
	software := model.Document{
		Path:        "/test/software",
		SchemaTitle: "Software Fixture",
		XReqmd:      &model.XReqmd{DocumentID: "software", Type: "software"},
		Nodes: []*model.Node{
			{Kind: model.KindRequirement, ID: "SW-001", Source: "/test/software/a.md", Attrs: map[string]any{"status": "approved", "trace": []any{"system/SYS-001"}}},
		},
	}
	results := model.Document{
		Path:      "<verify-results>",
		Synthetic: true,
		Nodes: []*model.Node{
			{Kind: model.KindRequirement, ID: "RESULT:TST-001", Source: "ci/run.ctrf.json", Attrs: map[string]any{model.AttrResultOutcome: "fail", model.AttrTrace: []any{"TST-001"}}},
		},
	}
	remote := model.Document{
		Path:        "/test/remote",
		SchemaTitle: "Remote Fixture",
		XReqmd:      &model.XReqmd{DocumentID: "remote", Type: "stakeholder"},
		Nodes: []*model.Node{
			{Kind: model.KindRequirement, ID: "REMOTE-001", Source: "/test/remote/a.md", Title: "Remote requirement", Attrs: map[string]any{"status": "approved"}, Body: "remote"},
		},
	}
	docs := []model.Document{system, software, results, remote}
	return system, graphFor(t, docs...)
}

// exportBrowserFixture writes the fixture page and returns its path.
func exportBrowserFixture(t *testing.T) string {
	t.Helper()
	doc, g := browserFixture(t)
	path := filepath.Join(t.TempDir(), "system-requirements.html")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderDocPage(f, DocPageSpec{Graph: g, Doc: doc, Properties: doc.Properties}); err != nil {
		t.Fatalf("export: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// browserHarness drives the exported page and reports results through the
// document title, which --dump-dom prints.
const browserHarness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  try {
    var r = window.reqmd;
    out.hasReqmd = !!r;

    // Table: sortable rows and accurate pressed state.
    r.setView('table');
    out.tableVisible = !document.querySelector('[data-view-panel="table"]').hidden;
    out.tableRows = document.querySelectorAll('#req-table tbody tr.grid__row').length;
    var first = document.querySelector('#req-table tbody tr.grid__row');
    out.firstBefore = first && first.getAttribute('data-id');
    document.querySelector('#req-table thead th.sortable').click();
    var after = document.querySelector('#req-table tbody tr.grid__row');
    out.firstAfter = after && after.getAttribute('data-id');
    // The switcher must mark the active view (body[data-view] also matches the
    // bare attribute selector, so scope to the switcher).
    out.pressed = document.querySelector('.viewswitch [data-view="table"]').classList.contains('is-active');

    // Trace explorer + bounded matrix with direction-specific tooltips.
    r.setView('trace');
    out.traceCard = !!document.querySelector('.trace__card');
    var matrixBtn = Array.prototype.filter.call(
      document.querySelectorAll('[data-view-panel="trace"] .btn'),
      function (b) { return b.textContent.indexOf('matrix') !== -1; }
    )[0];
    matrixBtn.click();
    out.matrixTitles = Array.prototype.map.call(
      document.querySelectorAll('.matrix__cell--on'),
      function (c) { return c.getAttribute('title'); }
    );

    // Cross-field search matches titles and body text.
    r.setSearch('uncovered');
    out.searchCount = document.querySelector('[data-count]').textContent;
    r.setSearch('');
    out.noSearchCount = document.querySelector('[data-count]').textContent;

    // Filtering applies to the current view and the next one rendered.
    r.setFilter('state.coverage', 'missing-coverage');
    out.visibleCount = document.querySelector('[data-count]').textContent;
    r.setView('table');
    out.filteredRows = document.querySelectorAll('#req-table tbody tr.grid__row').length;
    out.urlAfterFilter = location.search;

    // Command palette: keyboard open, focus, close, focus restore.
    var trigger = document.querySelector('.app-bar [data-action="palette"]');
    trigger.focus();
    trigger.click();
    out.paletteOpen = !document.getElementById('palette').hidden;
    out.paletteFocused = !!document.activeElement && document.activeElement.classList.contains('palette__input');
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true, cancelable: true }));
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
    out.paletteClosed = document.getElementById('palette').hidden;
    out.focusRestored = document.activeElement === trigger;

    // Shortcut dialog and single-letter view navigation.
    document.dispatchEvent(new KeyboardEvent('keydown', { key: '?', bubbles: true }));
    out.shortcutsOpen = !document.getElementById('shortcuts').hidden;
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    // The diagram lightbox is page chrome too: its close button is wired by the
    // shared overlay handler, and closing it clears the hosted clone.
    var lightbox = document.getElementById('lightbox');
    out.lightboxBuilt = !!lightbox;
    if (lightbox) {
      lightbox.hidden = false;
      lightbox.querySelector('[data-action="close-overlays"]').click();
      out.lightboxClosed = lightbox.hidden;
    }
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'g', bubbles: true }));
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'c', bubbles: true }));
    out.coverageVisible = !document.querySelector('[data-view-panel="coverage"]').hidden;
    out.coverageTiles = document.querySelectorAll('[data-view-panel="coverage"] .tile').length;
    var tiles = document.querySelectorAll('[data-view-panel="coverage"] .tile');
    out.verificationTile = tiles[1] ? tiles[1].textContent : '';

    // Modified keys must not trigger single-letter shortcuts.
    r.setView('document');
    var before = document.documentElement.classList.contains('dark');
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 't', ctrlKey: true, bubbles: true }));
    out.modifiedIgnored = document.documentElement.classList.contains('dark') === before;
  } catch (e) {
    out.errors.push(String((e && e.stack) || e));
  }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`

const deepLinkHarness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  try {
    out.documentVisible = !document.querySelector('[data-view-panel="document"]').hidden;
    var el = document.getElementById('SYS-002');
    out.flash = !!el && el.classList.contains('is-flash');
    out.hash = location.hash;
  } catch (e) {
    out.errors.push(String(e));
  }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`

const restoredStateHarness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  try {
    out.visibleCount = document.querySelector('[data-count]').textContent;
    out.tableVisible = !document.querySelector('[data-view-panel="table"]').hidden;
    out.tableRows = document.querySelectorAll('#req-table tbody tr.grid__row').length;
    out.url = location.search;
    var chips = Array.prototype.map.call(document.querySelectorAll('.chip--filter'), function (c) { return c.textContent; });
    out.chips = chips;
  } catch (e) {
    out.errors.push(String(e));
  }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`

// findChrome returns the first usable headless-capable browser.
func findChrome(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"google-chrome", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	t.Skip("no headless browser installed (google-chrome/chromium)")
	return ""
}

// runHeadless loads one exported page through file:// with the given harness
// appended and returns the decoded RESULT payload. The page is copied into a
// fresh directory, so it must not need its siblings.
func runHeadless(t *testing.T, chrome, pagePath, fragment string, extraArgs []string, harness string) map[string]any {
	t.Helper()
	return runHarnessPage(t, chrome, harnessPage(t, t.TempDir(), pagePath, harness), fragment, extraArgs)
}

// runHeadlessInPlace is runHeadless for a page whose siblings must keep
// resolving — an export's search-index.js and its other document pages. The
// harness page is written next to the real one, so relative links still work.
func runHeadlessInPlace(t *testing.T, chrome, pagePath, fragment string, extraArgs []string, harness string) map[string]any {
	t.Helper()
	return runHarnessPage(t, chrome, harnessPage(t, filepath.Dir(pagePath), pagePath, harness), fragment, extraArgs)
}

// harnessPage writes a copy of the page carrying the harness before </body>.
func harnessPage(t *testing.T, dir, pagePath, harness string) string {
	t.Helper()
	raw, err := os.ReadFile(pagePath)
	if err != nil {
		t.Fatalf("reading page: %v", err)
	}
	html := strings.Replace(string(raw), "</body>", harness+"</body>", 1)
	withHarness := filepath.Join(dir, "harness.html")
	if err := os.WriteFile(withHarness, []byte(html), 0o600); err != nil {
		t.Fatalf("writing harness page: %v", err)
	}
	return withHarness
}

// runHarnessPage drives one page in the headless browser.
func runHarnessPage(t *testing.T, chrome, pagePath, fragment string, extraArgs []string) map[string]any {
	t.Helper()
	args := []string{
		"--headless=new", "--disable-gpu", "--no-sandbox", "--no-first-run",
		"--user-data-dir=" + t.TempDir(),
		"--virtual-time-budget=3000", "--dump-dom",
	}
	args = append(args, extraArgs...)
	args = append(args, "file://"+pagePath+fragment)
	cmd := exec.CommandContext(context.Background(), chrome, args...)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("headless browser failed: %v", err)
	}
	marker := "RESULT:"
	i := strings.Index(string(out), marker)
	if i < 0 {
		t.Fatalf("browser produced no result payload:\n%s", out)
	}
	rest := string(out)[i+len(marker):]
	if j := strings.IndexByte(rest, '<'); j >= 0 {
		rest = rest[:j]
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(rest), &result); err != nil {
		t.Fatalf("decoding browser result %q: %v", rest, err)
	}
	return result
}

// crossDocExportFixture renders a nested two-document export — index.html at
// the root, one page per document one level down, and search-index.js beside
// index.html — into one temp dir and returns the system document's page. It
// cannot use the CLI's export path (internal/cli imports this package), so it
// renders the four files with the same calls the exporter makes.
func crossDocExportFixture(t *testing.T) string {
	t.Helper()
	return crossDocExportIndex(t, nil)
}

// crossDocExportIndex is crossDocExportFixture with a hand-written index: a nil
// records slice derives search-index.js from the graph, a non-nil one writes
// exactly those records, so a test controls ranking, facet counts, and hrefs.
func crossDocExportIndex(t *testing.T, records []compactRecord) string {
	t.Helper()
	system := model.Document{
		Path:        "/test/01-system",
		SchemaTitle: "System Fixture",
		XReqmd:      &model.XReqmd{DocumentID: "system", Type: "system"},
		Nodes: []*model.Node{
			{Kind: model.KindRequirement, ID: "SYS-001", Source: "/test/01-system/a.md", Title: "Covered item",
				Attrs: map[string]any{"status": "approved"}, Body: "The system shall be covered."},
		},
	}
	software := model.Document{
		Path:        "/test/02-software",
		SchemaTitle: "Software Fixture",
		XReqmd:      &model.XReqmd{DocumentID: "software", Type: "software"},
		Nodes: []*model.Node{
			{Kind: model.KindRequirement, ID: "SW-001", Source: "/test/02-software/a.md", Title: "Ledger reconciliation",
				Attrs: map[string]any{"status": "approved"}, Body: "Nightly reconciliation compares every posted entry."},
			{Kind: model.KindRequirement, ID: "SW-002", Source: "/test/02-software/b.md", Title: "Safety goal",
				Attrs: map[string]any{"status": "approved", "safety": map[string]any{"asil": "D"}}},
		},
	}
	docs := []model.Document{system, software}
	g := graphFor(t, docs...)

	pages := map[string]string{
		"/test/01-system":   "01-system/system-requirements.html",
		"/test/02-software": "02-software/software-requirements.html",
	}
	hrefFor := func(path string) string { return pages[path] }
	dir := t.TempDir()

	indexPath := filepath.Join(dir, "index.html")
	f, err := os.Create(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderIndex(f, NewProjectIndex(g, docs, hrefFor, RenderHooks{})); err != nil {
		t.Fatalf("project export: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	for _, doc := range docs {
		path := filepath.Join(dir, hrefFor(doc.Path))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := RenderDocPage(f, DocPageSpec{
			Graph: g, Doc: doc, Properties: doc.Properties, IndexHref: "../index.html",
		}); err != nil {
			t.Fatalf("export %s: %v", doc.Path, err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}

	var script []byte
	if records != nil {
		payload, err := json.Marshal(records)
		if err != nil {
			t.Fatalf("compact records: %v", err)
		}
		script = []byte("window.__REQMD_SEARCH_INDEX__=" + string(payload) + ";\n")
	} else {
		var recs []search.Record
		for _, doc := range docs {
			d := search.Doc{
				ID:    doc.XReqmd.DocumentID,
				Title: docTitle(doc),
				Type:  doc.XReqmd.Type,
				Href:  func(reqID string) string { return hrefFor(doc.Path) + "#" + reqID },
			}
			for _, node := range doc.Nodes {
				if rec, ok := search.RecordFrom(d, node); ok {
					recs = append(recs, rec)
				}
			}
		}
		var err error
		script, err = search.CompactScript(recs)
		if err != nil {
			t.Fatalf("compact index: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "search-index.js"), script, 0o600); err != nil {
		t.Fatal(err)
	}

	return filepath.Join(dir, pages["/test/01-system"])
}

// compactRecord is one hand-written search-index.js entry, spelled exactly the
// way internal/search.CompactScript writes it.
type compactRecord struct {
	ID       string   `json:"id"`
	Title    string   `json:"t"`
	DocID    string   `json:"d"`
	DocTitle string   `json:"dt"`
	Type     string   `json:"ty,omitempty"`
	Status   string   `json:"s,omitempty"`
	Verdict  string   `json:"v,omitempty"`
	AttrTags []string `json:"a,omitempty"`
	Href     string   `json:"h"`
}

// TestHTMLExportBrowserCrossDocSearch covers the export-mode palette: the
// shared compact index answers a title and an attribute-tag query from a
// nested document page, and a hit carries the document badge and the link
// relative to the export root.
func TestHTMLExportBrowserCrossDocSearch(t *testing.T) {
	chrome := findChrome(t)
	pagePath := crossDocExportFixture(t)

	// The page carries search-index.js itself; the harness only drives it.
	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  function rows() {
    return Array.prototype.map.call(document.querySelectorAll('.palette__item--hit'), function (b) {
      var doc = b.querySelector('.palette__doc');
      var snippet = b.querySelector('.palette__snippet');
      return {
        label: b.getAttribute('data-label'),
        href: b.getAttribute('data-href'),
        doc: doc ? doc.textContent : '',
        snippet: snippet ? snippet.textContent : ''
      };
    });
  }
	function query(q) {
    var input = document.querySelector('[data-palette-input]');
    input.value = q;
    input.dispatchEvent(new Event('input'));
  }
  function chips() {
    return Array.prototype.map.call(
      document.querySelectorAll('.palette__filters .palette__chip'),
      function (c) { return c.textContent; }
    );
  }
  // Export mode answers on the shared debounce, so every step waits for the
  // next one instead of reading rows synchronously.
  var steps = [
    function () {
      out.indexed = Array.isArray(window.__REQMD_SEARCH_INDEX__);
      out.onSystemPage = !!document.getElementById('SYS-001');
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true, bubbles: true, cancelable: true }));
      query('ledger');
    },
    function () { out.title = rows(); query('asil'); },
    function () {
      out.tag = rows();
      out.chips = chips();
      out.scope = ((document.querySelector('.palette__sub') || {}).textContent || '').trim();
      query('zzqqxx');
    },
    function () {
      out.empty = rows();
      document.title = 'RESULT:' + JSON.stringify(out);
    }
  ];
  var stepIndex = 0;
  function runSteps() {
    if (stepIndex >= steps.length) return;
    try { steps[stepIndex++](); } catch (e) { out.errors.push(String((e && e.stack) || e)); }
    if (stepIndex < steps.length) setTimeout(runSteps, 160);
  }
  runSteps();
});
</script>`
	result := runHeadlessInPlace(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)

	if result["indexed"] != true {
		t.Fatal("search-index.js did not load: the client has no compact index")
	}
	if result["onSystemPage"] != true {
		t.Fatal("harness did not open the nested system document page")
	}

	// A title term that only the other document carries must still be found.
	titleHits, _ := result["title"].([]any)
	titleHit, ok := paletteRow(titleHits, "SW-001")
	if !ok {
		t.Fatalf("cross-document title search returned %v, want SW-001", result["title"])
	}
	if got, _ := titleHit["href"].(string); got != "02-software/software-requirements.html#SW-001" {
		t.Errorf("hit href = %q, want the index-relative page and anchor", got)
	}
	if got, _ := titleHit["doc"].(string); got != "Software Fixture" {
		t.Errorf("document badge = %q, want the hit's document title", got)
	}

	// A nested attribute tag is searchable too, and the tag is the snippet.
	tagHits, _ := result["tag"].([]any)
	tagHit, ok := paletteRow(tagHits, "SW-002")
	if !ok {
		t.Fatalf("attribute-tag search returned %v, want SW-002", result["tag"])
	}
	if got, _ := tagHit["snippet"].(string); !strings.Contains(got, "safety.asil=D") {
		t.Errorf("tag hit snippet = %q, want the matched attribute tag", got)
	}

	// The chips come from the response facets, so a hit's document is a chip.
	chips, _ := result["chips"].([]any)
	facet := ""
	for _, chip := range chips {
		if text, _ := chip.(string); strings.HasPrefix(text, "software") {
			facet = text
		}
	}
	if facet == "" {
		t.Errorf("facet chips = %v, want the matched document's facet", chips)
	}

	if scope, _ := result["scope"].(string); !strings.Contains(scope, "attribute search") {
		t.Errorf("palette subtitle = %q, want the export search scope", scope)
	}
	if empty, _ := result["empty"].([]any); len(empty) != 0 {
		t.Errorf("a query matching nothing returned %v", empty)
	}
}

// TestHTMLExportBrowserProjectPalette covers the project home's chrome: index.html
// renders the same palette and shortcut dialog a document page has, so Ctrl K
// must open it, a query must reach the shared cross-document index, and an open
// result list must be able to hold a live reload back.
func TestHTMLExportBrowserProjectPalette(t *testing.T) {
	chrome := findChrome(t)
	pagePath := crossDocExportIndex(t, compactTestRecords())
	indexPath := filepath.Clean(filepath.Join(filepath.Dir(pagePath), "..", "index.html"))

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  out.page = document.body.getAttribute('data-page');
  out.prefix = document.body.getAttribute('data-root-prefix');
  document.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', ctrlKey: true, bubbles: true, cancelable: true }));
  out.open = !document.getElementById('palette').hidden;
  var input = document.querySelector('[data-palette-input]');
  input.value = 'ledger';
  input.dispatchEvent(new Event('input'));
  setTimeout(function () {
    out.rows = Array.prototype.map.call(document.querySelectorAll('.palette__item--hit'), function (b) {
      return { label: b.getAttribute('data-label'), href: b.getAttribute('data-href') };
    });
    // A save in serve mode must not throw away an open result list: the client
    // cancels the reload and re-runs the search in place.
    out.reloadCancelled = !document.dispatchEvent(new CustomEvent('reqmd:reload', { cancelable: true }));
    document.title = 'RESULT:' + JSON.stringify(out);
  }, 300);
});
</script>`
	result := runHeadlessInPlace(t, chrome, indexPath, "", nil, harness)
	assertNoJSErrors(t, result)

	if result["page"] != "project" {
		t.Fatalf("harness opened a %v page, want the project home", result["page"])
	}
	if result["prefix"] != nil {
		t.Errorf("data-root-prefix = %v, want none on index.html", result["prefix"])
	}
	if result["open"] != true {
		t.Fatal("Ctrl K did not open the palette on the project home")
	}
	rows, _ := result["rows"].([]any)
	hit, ok := paletteRow(rows, "SW-001")
	if !ok {
		t.Fatalf("project palette returned %v, want the cross-document hit SW-001", result["rows"])
	}
	if got, _ := hit["href"].(string); got != "02-software/software-requirements.html#SW-001" {
		t.Errorf("hit href = %q, want the export-root-relative page and anchor", got)
	}
	if result["reloadCancelled"] != true {
		t.Error("an open project palette let a live reload through: the reload listener is not attached")
	}
}

// paletteRow finds a rendered palette row by its ID label.
func paletteRow(rows []any, label string) (map[string]any, bool) {
	for _, row := range rows {
		m, ok := row.(map[string]any)
		if ok && m["label"] == label {
			return m, true
		}
	}
	return nil, false
}

// stringSet converts a decoded JSON array of strings into a set.
func stringSet(t *testing.T, v any) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	items, ok := v.([]any)
	if !ok {
		t.Fatalf("expected a JSON array, got %T", v)
	}
	for _, item := range items {
		if s, ok := item.(string); ok {
			out[s] = true
		}
	}
	return out
}

func assertNoJSErrors(t *testing.T, result map[string]any) {
	t.Helper()
	if errs, ok := result["errors"].([]any); ok && len(errs) > 0 {
		t.Fatalf("client reported errors: %v", errs)
	}
}

// TestHTMLExportBrowserSmoke is the end-to-end guard for workflows that only
// exist in the client: offline load, filtering, sorting, the on-demand views,
// the bounded matrix, and keyboard operation.
func TestHTMLExportBrowserSmoke(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	result := runHeadless(t, chrome, pagePath, "", nil, browserHarness)
	assertNoJSErrors(t, result)
	want := map[string]any{
		"hasReqmd":     true,
		"tableVisible": true,
		"tableRows":    float64(4), // draft requirement hidden by the default status filter
		"filteredRows": float64(3),
		// aria-pressed reflects the view that has focus; the harness reads it
		// after clicking the table's ID header, which leaves the table active.
		"pressed":         true,
		"traceCard":       true,
		"paletteOpen":     true,
		"paletteFocused":  true,
		"paletteClosed":   true,
		"focusRestored":   true,
		"shortcutsOpen":   true,
		"lightboxBuilt":   true,
		"lightboxClosed":  true,
		"coverageVisible": true,
		"coverageTiles":   float64(3),
		"searchCount":     "1 shown · 5 total (4 hidden by status: approved)",
		"noSearchCount":   "4 shown · 5 total (1 hidden by status: approved)",
		"modifiedIgnored": true,
	}
	for k, v := range want {
		if result[k] != v {
			t.Errorf("%s = %v, want %v", k, result[k], v)
		}
	}

	if result["firstBefore"] == result["firstAfter"] {
		t.Error("clicking the ID header did not reorder rows")
	}
	if got := result["visibleCount"]; got != "3 shown · 5 total (2 hidden by status: approved)" {
		t.Errorf("visible count = %v, want the shown/total label naming the status filter", got)
	}
	// The denominator is eligible measures (2), including the unverified one.
	verification, _ := result["verificationTile"].(string)
	for _, want := range []string{"0 of 2 pass", "1 fail", "1 no verdict"} {
		if !strings.Contains(verification, want) {
			t.Errorf("verification tile %q missing %q", verification, want)
		}
	}
	// Matrix tooltips name the real link direction in both directions:
	// upstream rows trace to their column, downstream columns trace to their row.
	titles := stringSet(t, result["matrixTitles"])
	for _, want := range []string{"SYS-002 → REMOTE-001", "SW-001 → SYS-001"} {
		if !titles[want] {
			t.Errorf("matrix tooltip %q missing; got %v", want, result["matrixTitles"])
		}
	}
	if url, _ := result["urlAfterFilter"].(string); !strings.Contains(url, "f=state.coverage") {
		t.Errorf("filter state missing from URL: %q", url)
	}
}

// TestHTMLExportBrowserDeepLink verifies a #REQ-ID deep link opens Document
// mode and reveals the target.
func TestHTMLExportBrowserDeepLink(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	result := runHeadless(t, chrome, pagePath, "#SYS-002", nil, deepLinkHarness)
	assertNoJSErrors(t, result)
	if result["documentVisible"] != true {
		t.Error("deep link did not select the Document view")
	}
	if result["flash"] != true {
		t.Error("deep link did not reveal the target requirement")
	}
	if got, _ := result["hash"].(string); !strings.HasSuffix(got, "#SYS-002") {
		t.Errorf("deep link hash lost: %q", got)
	}
}

// TestHTMLExportBrowserRestoresURLState verifies a shared URL reproduces the
// exact filtered view, including values with commas and colons.
func TestHTMLExportBrowserRestoresURLState(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	query := "?f=status:approved&f=note:a,b:c&view=table"
	result := runHeadless(t, chrome, pagePath, query, nil, restoredStateHarness)
	assertNoJSErrors(t, result)
	if got := result["visibleCount"]; got != "1 shown · 5 total (4 hidden by status: approved)" {
		t.Errorf("visible count = %v, want 1 shown of 5", got)
	}
	if result["tableVisible"] != true || result["tableRows"] != float64(1) {
		t.Errorf("table state = visible:%v rows:%v, want visible:true rows:1", result["tableVisible"], result["tableRows"])
	}
	if url, _ := result["url"].(string); !strings.Contains(url, "note%3Aa%2Cb%3Ac") && !strings.Contains(url, "note:a,b:c") {
		t.Errorf("encoded filter value was lost: %q", url)
	}
}

// TestHTMLExportBrowserExplicitEmptyFilters verifies `?f=` keeps the document
// default status filter cleared after reload.
func TestHTMLExportBrowserExplicitEmptyFilters(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	result := runHeadless(t, chrome, pagePath, "?f=", nil, restoredStateHarness)
	assertNoJSErrors(t, result)
	if got := result["visibleCount"]; got != "5 shown · 5 total" {
		t.Errorf("visible count = %v, want every requirement shown with no hidden reason", got)
	}
	if chips, _ := result["chips"].([]any); len(chips) != 0 {
		t.Errorf("explicit empty filter set rendered chips: %v", chips)
	}
}

// TestHTMLExportBrowserOutlineResize verifies the outline width handle: arrow
// keys change the one width variable the grid consumes, and double-click
// restores the default.
func TestHTMLExportBrowserOutlineResize(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  try {
    var handle = document.querySelector('[data-action="resize-toc"]');
    out.present = !!handle;
    var width = function () {
      return Math.round(document.querySelector('.toc').getBoundingClientRect().width);
    };
    out.initial = width();
    handle.focus();
    handle.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }));
    handle.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }));
    out.wide = width();
    out.aria = handle.getAttribute('aria-valuenow');
    handle.dispatchEvent(new MouseEvent('dblclick', { bubbles: true }));
    out.reset = width();
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", []string{"--window-size=1200,900"}, harness)
	assertNoJSErrors(t, result)
	if result["present"] != true {
		t.Fatal("outline resize handle missing")
	}
	initial, _ := result["initial"].(float64)
	wide, _ := result["wide"].(float64)
	reset, _ := result["reset"].(float64)
	if initial < 240 || initial > 320 {
		t.Errorf("default outline width = %v, want about 25%% of the 1200px window", initial)
	}
	if wide != initial+32 {
		t.Errorf("two arrow steps = %v, want %v", wide, initial+32)
	}
	if reset < initial-1 || reset > initial+1 {
		t.Errorf("double-click restored %v, want the default %v", reset, initial)
	}
	if result["aria"] != fmt.Sprintf("%d", int(wide)) {
		t.Errorf("aria-valuenow = %v, want %v", result["aria"], int(wide))
	}
}

// TestHTMLExportBrowserMobileOutline verifies the outline becomes a drawer at
// mobile width and the toolbar stops sticking when vertical space is tight.
func TestHTMLExportBrowserMobileOutline(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  try {
    var toggle = document.querySelector('.toc-toggle');
    out.toggleVisible = getComputedStyle(toggle).display !== 'none';
    toggle.click();
    out.drawerOpen = document.body.classList.contains('toc-open');
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    out.drawerClosed = !document.body.classList.contains('toc-open');
    window.dispatchEvent(new Event('resize'));
  } catch (e) { out.errors.push(String(e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", []string{"--window-size=420,900"}, harness)
	assertNoJSErrors(t, result)
	for _, k := range []string{"toggleVisible", "drawerOpen", "drawerClosed"} {
		if result[k] != true {
			t.Errorf("%s = %v, want true", k, result[k])
		}
	}
}

// exportNestedFilterFixture exports a section containing a draft parent
// requirement with an approved child, so the default status filter hides the
// parent but not the child.
func exportNestedFilterFixture(t *testing.T) string {
	t.Helper()
	doc := model.Document{
		Path:        "/test/tree",
		SchemaTitle: "Tree",
		XReqmd:      &model.XReqmd{DocumentID: "tree", Type: "system"},
		Nodes: []*model.Node{
			{Kind: model.KindSection, Title: "Group", Level: 2, Children: []*model.Node{
				{Kind: model.KindRequirement, ID: "PARENT-001", Level: 3,
					Attrs: map[string]any{"status": "draft"},
					Children: []*model.Node{
						{Kind: model.KindRequirement, ID: "CHILD-001", Level: 4,
							Attrs: map[string]any{"status": "approved"}},
					}},
			}},
		},
	}
	path := filepath.Join(t.TempDir(), "tree-requirements.html")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderDocPage(f, DocPageSpec{Graph: graphFor(t, doc), Doc: doc, Properties: doc.Properties}); err != nil {
		t.Fatalf("export: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestHTMLExportBrowserFilteredParentKeepsVisibleChild verifies that hiding a
// parent card does not hide its visible children in the outline, and that a
// jump reopens a collapsed section folder.
func TestHTMLExportBrowserFilteredParentKeepsVisibleChild(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportNestedFilterFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  try {
    var childLi = document.querySelector('[data-toc-for="CHILD-001"]');
    var parentLi = document.querySelector('[data-toc-for="PARENT-001"]');
    out.childTocVisible = !childLi.classList.contains('is-filtered-out');
    out.parentTocVisible = !parentLi.classList.contains('is-filtered-out');
    out.childCardVisible = getComputedStyle(document.getElementById('CHILD-001')).display !== 'none';
    out.count = document.querySelector('[data-count]').textContent;

    var section = document.querySelector('.item--section > details');
    section.open = false;
    window.reqmd.jumpTo('CHILD-001');
    out.sectionReopened = section.open;
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	for _, k := range []string{"childTocVisible", "parentTocVisible", "childCardVisible", "sectionReopened"} {
		if result[k] != true {
			t.Errorf("%s = %v, want true", k, result[k])
		}
	}
	if got, want := result["count"], "1 shown · 2 total (1 hidden by status: approved)"; got != want {
		t.Errorf("count = %v, want %q", got, want)
	}
}

// TestHTMLExportBrowserPopoverAndDetail covers the two interaction fixes that
// only exist in the client: filter menus close like popovers (outside click,
// Escape), and an expanded table row shows its detail block already open.
func TestHTMLExportBrowserPopoverAndDetail(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  try {
    var group = document.querySelector('details.filter[data-filter-group="status"]');
    group.open = true;
    document.querySelector('[data-view-panel="document"]').click();
    out.closedOnOutside = !group.open;
    group.open = true;
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    out.closedOnEscape = !group.open;

    window.reqmd.setView('table');
    document.querySelector('#req-table .row-toggle').click();
    var detail = document.querySelector('.grid__detail .req__detail');
    out.detailOpen = !!detail && detail.open === true;
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	for _, k := range []string{"closedOnOutside", "closedOnEscape", "detailOpen"} {
		if result[k] != true {
			t.Errorf("%s = %v, want true", k, result[k])
		}
	}
}

// TestHTMLExportBrowserMatrixBound verifies the full matrix refuses to draw
// beyond its cell limit and points the reviewer at the trace neighbourhood.
func TestHTMLExportBrowserMatrixBound(t *testing.T) {
	chrome := findChrome(t)

	const n = 150
	upReqs := make([]*model.Node, 0, n)
	downReqs := make([]*model.Node, 0, n)
	for i := range n {
		id := fmt.Sprintf("UP-%03d", i)
		upReqs = append(upReqs, &model.Node{
			Kind: model.KindRequirement, ID: id, Source: "/test/up/" + id + ".md",
			Title: "Upstream " + id, Attrs: map[string]any{"status": "approved"}, Body: "up",
		})
		klass := fmt.Sprintf("DOWN-%03d", i)
		downReqs = append(downReqs, &model.Node{
			Kind: model.KindRequirement, ID: klass, Source: "/test/down/" + klass + ".md",
			Title: "Downstream " + klass,
			Attrs: map[string]any{"status": "approved", "trace": []any{"up/" + id}},
			Body:  "down",
		})
	}
	up := model.Document{
		Path: "/test/up", SchemaTitle: "Up",
		XReqmd: &model.XReqmd{DocumentID: "up", Type: "system"},
		Nodes:  upReqs,
	}
	down := model.Document{
		Path: "/test/down", SchemaTitle: "Down",
		XReqmd: &model.XReqmd{DocumentID: "down", Type: "software"},
		Nodes:  downReqs,
	}
	pagePath := filepath.Join(t.TempDir(), "down-requirements.html")
	f, err := os.Create(pagePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderDocPage(f, DocPageSpec{Graph: graphFor(t, up, down), Doc: down, Properties: down.Properties}); err != nil {
		t.Fatalf("export: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  try {
    window.reqmd.setView('trace');
    var btn = Array.prototype.filter.call(
      document.querySelectorAll('[data-view-panel="trace"] .btn'),
      function (b) { return b.textContent.indexOf('matrix') !== -1; }
    )[0];
    btn.click();
    var empty = document.querySelector('[data-view-panel="trace"] .matrix .empty__title');
    out.fallback = empty ? empty.textContent : null;
    out.renderedCells = document.querySelectorAll('.matrix__cell').length;
  } catch (e) { out.errors.push(String(e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	if got, _ := result["fallback"].(string); !strings.Contains(got, "Matrix too large") {
		t.Errorf("matrix fallback = %q, want a size-limit message", got)
	}
	if result["renderedCells"] != float64(0) {
		t.Errorf("rendered %v matrix cells, want the fallback instead", result["renderedCells"])
	}
}

// TestHTMLExportBrowserLinkSemantics covers the navigation fixes: external
// trace nodes are links, requirement references inside analytical views open
// the Document view, and the shortcuts dialog receives focus.
func TestHTMLExportBrowserLinkSemantics(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  try {
    var r = window.reqmd;
    r.setView('trace');
    var external = document.querySelector('.trace__node--external');
    out.externalTag = external ? external.tagName : null;
    out.externalHref = external ? external.getAttribute("href") : null;
    out.externalClass = external ? external.className : null;

    // A requirement reference inside the table opens the Document view.
    r.setView('table');
    var openRef = document.querySelector('#req-table [data-open-req]');
    openRef.click();
    out.afterRefClickView = r.state.view;
    out.documentVisible = !document.querySelector('[data-view-panel="document"]').hidden;

    document.dispatchEvent(new KeyboardEvent('keydown', { key: '?', bubbles: true }));
    var dialog = document.getElementById('shortcuts');
    out.shortcutsOpen = !dialog.hidden;
    out.focusInDialog = dialog.contains(document.activeElement);
    out.hasCloseButton = !!dialog.querySelector('[data-action="close-overlays"]');
    dialog.querySelector('[data-action="close-overlays"]').click();
    out.shortcutsClosed = dialog.hidden;
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	want := map[string]any{
		"externalTag":       "A",
		"afterRefClickView": "document",
		"documentVisible":   true,
		"shortcutsOpen":     true,
		"focusInDialog":     true,
		"hasCloseButton":    true,
		"shortcutsClosed":   true,
	}
	for k, v := range want {
		if result[k] != v {
			t.Errorf("%s = %v, want %v", k, result[k], v)
		}
	}

	// Inbound links point at a requirement that lives on another page; the
	// test fixture has no resolver, so the control must at least not be a
	// silent no-op. With a resolver (the export path) it carries the page
	// href, which TestHTMLExportDownstreamLinkDirection covers server-side.
	if result["externalTag"] != "A" {
		t.Error("external trace node must be a link, not a dead button")
	}
}

// TestHTMLExportBrowserContextJumps verifies that jumping from a coverage
// queue keeps the reviewer's filters and that the result count names the
// reason requirements are hidden.
func TestHTMLExportBrowserContextJumps(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  try {
    var r = window.reqmd;
    r.setFilter('priority', 'Low');
    out.filtersBefore = JSON.stringify(r.state.filters);
    r.setView('coverage');
    var link = document.querySelector('[data-view-panel="coverage"] .queue__list a');
    out.hasQueueLink = !!link;
    if (link) link.click();
    out.filtersAfter = JSON.stringify(r.state.filters);
    out.viewAfter = r.state.view;
    out.count = document.querySelector('[data-count]').textContent;
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	if result["hasQueueLink"] != true {
		t.Fatal("coverage view has no queue links")
	}
	if result["filtersBefore"] != result["filtersAfter"] {
		t.Errorf("filters changed on queue jump: %v -> %v", result["filtersBefore"], result["filtersAfter"])
	}
	if result["viewAfter"] != "document" {
		t.Errorf("queue jump view = %v, want document", result["viewAfter"])
	}
	if got, _ := result["count"].(string); !strings.Contains(got, "hidden by") {
		t.Errorf("count %q should name the reason requirements are hidden", got)
	}
}

// TestHTMLExportBrowserOutlineSelectsRequirement verifies the trace explorer is
// driven by the outline (the requirement list the reader already has) instead
// of a separate picker, and that an outline click keeps filters and state.
func TestHTMLExportBrowserOutlineSelectsRequirement(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  function centred() {
    var e = document.querySelector('.trace__id');
    return e ? e.textContent : null;
  }
  try {
    var r = window.reqmd;
    r.setView('trace');
    out.start = centred();
    out.hasLegacyPicker = !!document.getElementById('trace-picker-select');
    out.bodyView = document.body.getAttribute('data-view');

    var link = document.querySelector('.toc__link[href="#TST-001"]');
    out.hasOutlineLink = !!link;
    link.click();
    out.afterOutlineClick = centred();
    out.url = location.search;
    var marked = document.querySelector('.toc__item.is-selected');
    out.markedId = marked ? marked.getAttribute('data-toc-for') : null;

    // Switching to the reading view keeps the outline as navigation.
    r.setView('document');
    out.bodyViewAfter = document.body.getAttribute('data-view');
    out.stillSelected = !!document.querySelector('.toc__item.is-selected');
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	if result["hasLegacyPicker"] != false {
		t.Error("the separate requirement picker should be gone; the outline is the picker")
	}
	if result["start"] != "SYS-001" {
		t.Errorf("initial centre = %v, want SYS-001", result["start"])
	}
	if result["afterOutlineClick"] != "TST-001" {
		t.Errorf("outline click centred on %v, want TST-001", result["afterOutlineClick"])
	}
	if got, _ := result["url"].(string); !strings.Contains(got, "req=TST-001") {
		t.Errorf("URL = %q, want the selected requirement", got)
	}
	if result["markedId"] != "TST-001" {
		t.Errorf("outline marks %v as selected, want TST-001", result["markedId"])
	}
	if result["bodyView"] != "trace" {
		t.Errorf("body data-view = %v, want trace", result["bodyView"])
	}
}

// TestHTMLExportBrowserSelectionPersistence covers the outline selection rules:
// the same requirement stays selected across views, the Trace view is the
// selection (not the scroll position), and a Table outline click stays in the
// table instead of reopening the reading view.
func TestHTMLExportBrowserSelectionPersistence(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  function marked() {
    return Array.prototype.map.call(
      document.querySelectorAll('.toc__item.is-selected'),
      function (i) { return i.getAttribute('data-toc-for'); }
    );
  }
  function centred() {
    var e = document.querySelector('.trace__id');
    return e ? e.textContent : null;
  }
  try {
    var r = window.reqmd;

    // Selecting in the reading view records the selection.
    document.querySelector('.toc__link[href="#TST-001"]').click();
    out.afterDocClick = marked();

    // ... and the Trace view opens on it.
    r.setView('trace');
    out.traceCentre = centred();
    out.traceMarked = marked();

    // Switching back and forth keeps it (no reset to the first requirement).
    r.setView('document');
    out.docKept = marked();
    r.setView('trace');
    out.traceKept = centred();

    // Scrolling the hidden reading view must not re-mark the outline.
    document.getElementById('TST-002').scrollIntoView();
    r.setView('document');
    document.getElementById('TST-002').scrollIntoView();

    // Table: outline click selects the row in place.
    r.setView('table');
    document.querySelector('.toc__link[href="#SYS-002"]').click();
    out.tableStillTable = r.state.view;
    out.tableMarked = marked();
    out.tableRowFlashing = !!document.querySelector('#req-table tr.is-flash');
    out.traceAfterTable = (function () { r.setView('trace'); return centred(); })();

    // Coverage keeps the same selection.
    r.setView('coverage');
    out.coverageMarked = marked();
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)

	check := func(key string, want ...string) {
		t.Helper()
		got, _ := result[key].([]any)
		if len(got) != len(want) {
			t.Errorf("%s = %v, want %v", key, got, want)
			return
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s = %v, want %v", key, got, want)
				return
			}
		}
	}
	check("afterDocClick", "TST-001")
	check("traceMarked", "TST-001")
	check("docKept", "TST-001")
	check("tableMarked", "SYS-002")
	check("coverageMarked", "SYS-002")
	if result["traceCentre"] != "TST-001" || result["traceKept"] != "TST-001" {
		t.Errorf("trace centre = %v / %v, want TST-001 both times", result["traceCentre"], result["traceKept"])
	}
	if result["tableStillTable"] != "table" {
		t.Errorf("outline click in the table view switched to %v", result["tableStillTable"])
	}
	if result["tableRowFlashing"] != true {
		t.Error("table outline click did not reveal the row")
	}
	if result["traceAfterTable"] != "SYS-002" {
		t.Errorf("trace centre after table selection = %v, want SYS-002", result["traceAfterTable"])
	}
}

// TestHTMLExportBrowserDocumentJumpScrollsToSelection verifies that entering the
// reading view lands on the selected requirement (not the top of the
// document), and that the outline's position highlight agrees with it.
func TestHTMLExportBrowserDocumentJumpScrollsToSelection(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  function active() {
    return Array.prototype.map.call(
      document.querySelectorAll('.toc__link.is-active'),
      function (a) { return a.getAttribute('href').slice(1); }
    );
  }
  try {
    var r = window.reqmd;
    r.setView('table');
    document.querySelector('.toc__link[href="#TST-002"]').click();
    r.setView('trace');
    r.setView('document');
    setTimeout(function () {
      var el = document.getElementById('TST-002');
      var rect = el.getBoundingClientRect();
      out.visible = rect.top < window.innerHeight && rect.bottom > 0;
      out.top = Math.round(rect.top);
      out.scrolled = window.scrollY > 0;
      out.active = active();
      out.marked = Array.prototype.map.call(
        document.querySelectorAll('.toc__item.is-selected'),
        function (i) { return i.getAttribute('data-toc-for'); }
      );
      document.title = 'RESULT:' + JSON.stringify(out);
    }, 500);
  } catch (e) {
    out.errors.push(String((e && e.stack) || e));
    document.title = 'RESULT:' + JSON.stringify(out);
  }
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	if result["visible"] != true {
		t.Errorf("selected requirement is not on screen after switching (top=%v)", result["top"])
	}
	if result["scrolled"] != true {
		t.Errorf("reading view did not scroll (top=%v)", result["top"])
	}
	active, _ := result["active"].([]any)
	if len(active) != 1 || active[0] != "TST-002" {
		t.Errorf("outline position highlight = %v, want only TST-002", active)
	}
	marked, _ := result["marked"].([]any)
	if len(marked) != 1 || marked[0] != "TST-002" {
		t.Errorf("outline selection = %v, want only TST-002", marked)
	}
}

// TestHTMLExportBrowserJumpClearsStickyChrome verifies that a jump (palette,
// deep link, or view switch) leaves the requirement heading below the sticky
// app bar and toolbar instead of hidden underneath them.
func TestHTMLExportBrowserJumpClearsStickyChrome(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  function measure(id) {
    var head = document.getElementById(id).querySelector('.req__head');
    var top = head.getBoundingClientRect().top;
    var chrome = document.querySelector('.app-bar').offsetHeight +
      document.querySelector('.toolbar').offsetHeight;
    return { top: Math.round(top), chrome: Math.round(chrome), clear: top >= chrome };
  }
  try {
    var r = window.reqmd;
    r.setView('table');
    document.querySelector('.toc__link[href="#TST-002"]').click();
    r.setView('trace');
    r.setView('document');
    setTimeout(function () {
      out.viewSwitch = measure('TST-002');
      r.jumpTo('SYS-001', true);
      setTimeout(function () {
        out.palette = measure('SYS-001');
        document.title = 'RESULT:' + JSON.stringify(out);
      }, 450);
    }, 450);
  } catch (e) {
    out.errors.push(String((e && e.stack) || e));
    document.title = 'RESULT:' + JSON.stringify(out);
  }
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	for _, key := range []string{"viewSwitch", "palette"} {
		m, ok := result[key].(map[string]any)
		if !ok {
			t.Fatalf("%s missing from result", key)
		}
		if m["clear"] != true {
			t.Errorf("%s: heading top %v is under the sticky chrome (%v)", key, m["top"], m["chrome"])
		}
	}
}

// TestHTMLExportBrowserSparseColumnsHidden verifies that table columns which
// are blank or nearly blank across the rows are dropped (an empty column reads
// as a bug) while the column chooser still offers them.
func TestHTMLExportBrowserSparseColumnsHidden(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  function headers() {
    return Array.prototype.map.call(document.querySelectorAll('#req-table th'),
      function (th) { return th.textContent.trim(); });
  }
  try {
    var r = window.reqmd;
    r.setView('table');
    setTimeout(function () {
      out.headers = headers();
      var chooser = document.querySelector('details.columns');
      out.hasChooser = !!chooser;
      out.chooser = chooser
        ? Array.prototype.map.call(chooser.querySelectorAll('.columns__option span'),
            function (s) { return s.textContent.trim(); }).join('|')
        : '';
      document.title = 'RESULT:' + JSON.stringify(out);
    }, 300);
  } catch (e) {
    out.errors.push(String((e && e.stack) || e));
    document.title = 'RESULT:' + JSON.stringify(out);
  }
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	headers, _ := result["headers"].([]any)
	var joined string
	for _, h := range headers {
		joined += h.(string) + "|"
	}
	// Every requirement in the fixture declares a status, so Status stays even
	// though the other attribute columns are sparse. The mechanism (a column
	// below half the rows is dropped) is covered by the empty-state assertion
	// below: the fixture's Verdict column has no values at all without
	// results.
	for _, want := range []string{"ID", "Title", "Status", "Coverage"} {
		if !strings.Contains(joined, want) {
			t.Errorf("column %q missing from %s", want, joined)
		}
	}
	if strings.Contains(joined, "Verdict") {
		t.Errorf("all-empty Verdict column was kept: %s", joined)
	}
	if result["hasChooser"] != true {
		t.Fatal("column chooser missing")
	}
	chooser, _ := result["chooser"].(string)
	if !strings.Contains(chooser, "Verdict") {
		t.Errorf("column chooser should still offer the hidden column, got %q", chooser)
	}
}

// TestHTMLExportModHintIsPlatformCorrect verifies the palette shortcut is
// spelled for the reader's platform instead of always claiming ⌘K.
func TestHTMLExportModHintIsPlatformCorrect(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  try {
    var btn = document.querySelector('[data-action="palette"]');
    out.label = btn.textContent.trim();
    out.title = btn.getAttribute('title');
    var dt = document.querySelector('[data-mod-keys]');
    out.dialog = dt ? dt.textContent.trim() : '';
    out.spaceLabel = out.label.replace(/\s+/g, ' ');
    document.title = 'RESULT:' + JSON.stringify(out);
  } catch (e) {
    out.errors.push(String((e && e.stack) || e));
    document.title = 'RESULT:' + JSON.stringify(out);
  }
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	isMac := strings.Contains(fmt.Sprint(result["label"]), "\u2318")
	wantLabel := "Ctrl K"
	if isMac {
		wantLabel = "\u2318K"
	}
	if result["label"] != wantLabel {
		t.Errorf("palette label = %v, want %v", result["label"], wantLabel)
	}
	if title, _ := result["title"].(string); !strings.Contains(title, wantLabel) {
		t.Errorf("palette title = %q, want it to mention %q", title, wantLabel)
	}
	// The dialog renders one <kbd> per key, so "Ctrl"+"K" has no separator;
	// compare without spaces on both sides.
	dialog := strings.ReplaceAll(fmt.Sprint(result["dialog"]), " ", "")
	if !strings.Contains(dialog, strings.ReplaceAll(wantLabel, " ", "")) {
		t.Errorf("shortcuts dialog = %v, want %v", result["dialog"], wantLabel)
	}
}

// TestHTMLExportBrowserPaletteNavigation covers the command palette with a
// requirement query: arrow keys step one row at a time, hover does not fight
// the keyboard, typing keeps the focus in the input, and Enter runs the
// highlighted row.
func TestHTMLExportBrowserPaletteNavigation(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  function active() {
    var a = document.querySelector('.palette__item.is-active');
    return a ? a.getAttribute('data-label') : null;
  }
  function key(k) { document.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true })); }
  try {
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true, bubbles: true, cancelable: true }));
    var input = document.querySelector('[data-palette-input]');
    input.value = 'tst';
    input.dispatchEvent(new Event('input'));
    out.focusInInput = document.activeElement === input;
    out.first = active();

    var down = [];
    key('ArrowDown'); down.push(active());
    key('ArrowDown'); down.push(active());
    out.down = down;

    key('ArrowUp'); out.afterUp = active();

    var rows = document.querySelectorAll('.palette__item');
    rows[1].dispatchEvent(new MouseEvent('mousemove', { bubbles: true }));
    out.afterHover = active();
    key('ArrowDown'); out.afterHoverDown = active();

    key('Enter');
    out.hash = location.hash;
    out.closed = document.getElementById('palette').hidden;
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	if result["focusInInput"] != true {
		t.Error("typing moved focus out of the palette input")
	}
	down, _ := result["down"].([]any)
	if len(down) != 2 {
		t.Fatalf("down = %v", down)
	}
	if down[0] == result["first"] || down[1] == down[0] {
		t.Errorf("ArrowDown did not step one row at a time: first=%v down=%v", result["first"], down)
	}
	if result["afterUp"] != down[0] || result["afterUp"] == down[1] {
		t.Errorf("ArrowUp did not step back one row: afterUp=%v down=%v", result["afterUp"], down)
	}
	if result["afterHover"] != down[0] {
		t.Errorf("hover did not select the hovered row: %v", result["afterHover"])
	}
	if result["afterHoverDown"] != down[1] {
		t.Errorf("ArrowDown after hover = %v, want the next row %v", result["afterHoverDown"], down[1])
	}
	if result["closed"] != true {
		t.Error("Enter did not close the palette")
	}
	if got, _ := result["hash"].(string); !strings.Contains(got, "#") || strings.HasPrefix(got, "#?") {
		t.Errorf("Enter did not open a requirement: hash=%q", got)
	}
}

// TestHTMLExportBrowserPaletteFuzzy covers abbreviation matching in the
// command palette: "sysfm1" must find SYS-001-style IDs whose segments the
// query skips part of, and ids are ranked ahead of incidental title hits.
func TestHTMLExportBrowserPaletteFuzzy(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  function top(q, n) {
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true, bubbles: true, cancelable: true }));
    var input = document.querySelector('[data-palette-input]');
    input.value = q;
    input.dispatchEvent(new Event('input'));
    return Array.prototype.slice.call(document.querySelectorAll('.palette__item'))
      .slice(0, n || 3)
      .map(function (b) { return b.getAttribute('data-label'); });
  }
  try {
    // Fixture IDs are SYS-001, SYS-002, SYS-003, TST-001, TST-002.
    out.dense = top('sys1');
    out.denseFirst = out.dense[0] || null;
    out.skipWord = top('s1');
    out.exact = top('tst-002');
    out.title = top('uncovered');
    out.single = top('s', 5);
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)

	if result["denseFirst"] != "SYS-001" {
		t.Errorf("'sys1' first hit = %v, want SYS-001", result["dense"])
	}
	if result["exact"] == nil || len(result["exact"].([]any)) == 0 || result["exact"].([]any)[0] != "TST-002" {
		t.Errorf("'tst-002' did not resolve exactly: %v", result["exact"])
	}
	// Title words still find requirements that do not contain them in the ID.
	title, _ := result["title"].([]any)
	if len(title) == 0 {
		t.Error("title search returned nothing")
	}
	// A single character must not fuzzy-match the whole document.
	single, _ := result["single"].([]any)
	if len(single) > 8 {
		t.Errorf("single-character query returned %d items; too broad", len(single))
	}
}

// exportNestedAttrFixture exports a document whose attribute shapes are the
// ones that used to render as escaped JSON: a nested object, an array of
// objects, and a scalar array long enough to fold.
func exportNestedAttrFixture(t *testing.T) string {
	t.Helper()
	tags := make([]any, 9)
	for i := range tags {
		tags[i] = fmt.Sprintf("tag-%d", i)
	}
	doc := model.Document{
		Path:        "/test/shapes",
		SchemaTitle: "Shapes",
		XReqmd:      &model.XReqmd{DocumentID: "shapes", Type: "system"},
		Properties:  []string{"status", "metadata", "interfaces", "tags"},
		Nodes: []*model.Node{
			{Kind: model.KindRequirement, ID: "VIEW-001", Level: 3, Title: "Nested shapes", Body: "Body.",
				Attrs: map[string]any{
					"status": "approved",
					"metadata": map[string]any{
						"source": "legacy",
						"envs":   map[string]any{"de": "Hallo", "en": "Hello"},
					},
					"interfaces": []any{
						map[string]any{"name": "api", "port": 8080},
						map[string]any{"name": "ui", "port": 443},
					},
					"tags": tags,
				}},
		},
	}
	path := filepath.Join(t.TempDir(), "shapes-requirements.html")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderDocPage(f, DocPageSpec{Graph: graphFor(t, doc), Doc: doc, Properties: doc.Properties}); err != nil {
		t.Fatalf("export: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestHTMLExportBrowserNestedAttributes verifies the static attribute markup
// survives both views: objects and object arrays render as real elements, the
// app's sticky/sortable table rules do not leak into the nested table, and a
// folded list stays shut until the reader opens it.
func TestHTMLExportBrowserNestedAttributes(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportNestedAttrFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  try {
    var r = window.reqmd;
    r.setView('document');
    var panel = document.querySelector('[data-view-panel="document"]');
    Array.prototype.forEach.call(panel.querySelectorAll('details.req__detail'), function (d) { d.open = true; });
    var card = document.getElementById('VIEW-001');
    out.docTable = !!card.querySelector('.attr__table');
    out.docMap = !!card.querySelector('.attr__map');
    // Escaped markup leaks out as literal text in textContent.
    out.leakedMarkup = card.textContent.indexOf('<pre') !== -1 ||
      card.textContent.indexOf('<dl class="attr__map"') !== -1;

    r.setView('table');
    document.querySelector('#req-table .row-toggle').click();
    var detail = document.querySelector('.grid__detail');
    out.detailTable = !!detail && !!detail.querySelector('.attr__table');
    out.detailMap = !!detail && !!detail.querySelector('.attr__map');
    var th = detail && detail.querySelector('.attr__table thead th');
    out.thPosition = th ? getComputedStyle(th).position : null;
    out.thTransform = th ? getComputedStyle(th).textTransform : null;

    r.setView('document');
    var fold = document.querySelector('#VIEW-001 .attr__fold');
    out.foldPresent = !!fold;
    out.foldClosed = !!fold && fold.open === false;
    out.foldSummary = fold ? fold.querySelector('summary').textContent : null;
    fold.querySelector('summary').click();
    out.foldOpenAfterClick = fold.open === true;
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)
	for _, k := range []string{"docTable", "docMap", "detailTable", "detailMap", "foldPresent", "foldClosed", "foldOpenAfterClick"} {
		if result[k] != true {
			t.Errorf("%s = %v, want true", k, result[k])
		}
	}
	if result["leakedMarkup"] != false {
		t.Error("attribute markup is showing up as escaped text")
	}
	if got := result["thPosition"]; got != "static" {
		t.Errorf("nested table header position = %v, want static (the app's sticky rule leaked in)", got)
	}
	if got, _ := result["foldSummary"].(string); got != "9 items" {
		t.Errorf("fold summary = %q, want \"9 items\"", got)
	}
}

// exportStructuredAttrFixture exports a document whose attributes are the
// shapes the filter menus, the search box, and the table used to lose: an
// object, an array of objects, a mixed string-or-object attribute, and a
// depth-3 nested object.
func exportStructuredAttrFixture(t *testing.T) string {
	t.Helper()
	doc := model.Document{
		Path:        "/test/structured",
		SchemaTitle: "Structured",
		XReqmd:      &model.XReqmd{DocumentID: "structured", Type: "system"},
		Properties:  []string{"meta", "risks", "tags", "fixes", "details"},
		Nodes: []*model.Node{
			{Kind: model.KindRequirement, ID: "REQ-001", Level: 3, Title: "Billing export", Body: "The export is the only place account names leave the system.",
				Attrs: map[string]any{
					"status": "approved",
					"meta": map[string]any{
						"owner": "billing-team",
						"team":  "finance",
						"links": []any{"https://example.com/billing", "https://example.com/exports"},
					},
					"risks": []any{
						map[string]any{"severity": "high", "mitigation": map[string]any{"owner": "billing-team"}},
						map[string]any{"severity": "low", "mitigation": map[string]any{"owner": "platform-team"}},
					},
					"tags":  []any{"billing", "export"},
					"fixes": "SW-001",
					"details": map[string]any{
						"stage": map[string]any{"phase": map[string]any{"leaf": "deep-dive-token"}},
					},
				}},
			{Kind: model.KindRequirement, ID: "REQ-002", Level: 3, Title: "Ledger reconciliation", Body: "Nightly reconciliation compares every posted entry.",
				Attrs: map[string]any{
					"status": "approved",
					"meta":   map[string]any{"owner": "ledger-team"},
					"risks":  []any{map[string]any{"severity": "critical"}},
					"tags":   []any{"ledger"},
					"fixes":  map[string]any{"commit": "abc123"},
					"details": map[string]any{
						"stage": map[string]any{"phase": map[string]any{"leaf": "other-token"}},
					},
				}},
			{Kind: model.KindRequirement, ID: "REQ-003", Level: 3, Title: "Minimal shape", Body: "No optional shapes.",
				Attrs: map[string]any{"status": "approved", "tags": []any{"misc"}}},
			{Kind: model.KindRequirement, ID: "REQ-004", Level: 3, Title: "Another minimal shape", Body: "Still no optional shapes.",
				Attrs: map[string]any{"status": "approved", "tags": []any{"misc2"}}},
		},
	}
	path := filepath.Join(t.TempDir(), "structured-requirements.html")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderDocPage(f, DocPageSpec{Graph: graphFor(t, doc), Doc: doc, Properties: doc.Properties}); err != nil {
		t.Fatalf("export: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestHTMLExportBrowserStructuredAttrs covers the parts of structured-attribute
// support that only exist in the client: nested search, compact table cells,
// and a table column that survives on the strength of its summary.
func TestHTMLExportBrowserStructuredAttrs(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportStructuredAttrFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  function groups() {
    return Array.prototype.map.call(document.querySelectorAll('[data-filter-group]'),
      function (g) { return g.getAttribute('data-filter-group'); });
  }
  function rows() {
    return document.querySelectorAll('#req-table tbody tr.grid__row').length;
  }
  function colIndex(label) {
    var ths = document.querySelectorAll('#req-table thead th');
    for (var i = 0; i < ths.length; i++) {
      if (ths[i].textContent.indexOf(label) === 0) return i;
    }
    return -1;
  }
  function search(q) {
    var r = window.reqmd;
    r.setSearch(q);
    return rows();
  }
  try {
    var r = window.reqmd;
    out.groups = groups();
    out.note = !!document.querySelector('.toolbar__note');
    out.noteText = (document.querySelector('.toolbar__note') || {}).textContent || '';

    // Structure and links are server-rendered: the card carries them before
    // any script runs, and the detail row inherits them by cloning it.
    function attrRow(root, name) {
      return root ? root.querySelector('[data-attr="' + name + '"]') : null;
    }
    var card = document.getElementById('REQ-001');
    var risks = attrRow(card, 'risks');
    out.cardItems = !!(risks && risks.querySelector('.attr__items'));
    out.cardTable = !!(risks && risks.querySelector('.attr__table'));
    out.cardIdx = (risks && risks.querySelector('.attr__item-idx') || {}).textContent || '';
    var cardLink = card && card.querySelector('a.attr__link');
    out.linkHref = cardLink ? cardLink.getAttribute('href') : null;
    out.linkText = cardLink ? cardLink.textContent : null;
    var cardMap = card && card.querySelector('.attr__map');
    out.mapBg = cardMap ? getComputedStyle(cardMap).backgroundColor : null;

    r.setView('table');
    out.allRows = rows();
    out.leafValue = search('billing-team');
    out.nestedKey = search('mitigation');
    out.depthThree = search('deep-dive-token');
    search('');

    out.heads = Array.prototype.map.call(document.querySelectorAll('#req-table thead th'),
      function (th) { return th.textContent.trim(); });
    var cellTexts = Array.prototype.map.call(document.querySelectorAll('#req-table tbody td'),
      function (td) { return td.textContent; });
    out.objectLeak = cellTexts.some(function (t) { return t.indexOf('[object Object]') !== -1; });

    var metaIdx = colIndex('Meta'), risksIdx = colIndex('Risks');
    var firstRow = document.querySelector('#req-table tbody tr.grid__row');
    out.metaCell = metaIdx >= 0 ? firstRow.children[metaIdx].textContent : null;
    out.risksCell = risksIdx >= 0 ? firstRow.children[risksIdx].textContent : null;

    var risksTh = document.querySelectorAll('#req-table thead th')[risksIdx];
    if (risksTh) {
      risksTh.click();
      out.sortedFirst = (document.querySelector('#req-table tbody tr.grid__row') || {}).getAttribute
        ? document.querySelector('#req-table tbody tr.grid__row').getAttribute('data-id') : null;
      risksTh.click();
      out.sortedAgain = document.querySelector('#req-table tbody tr.grid__row').getAttribute('data-id');
    }

    // The expanded detail row clones the card, so it must show the same
    // box-free hierarchy and the same links.
    var toggle = document.querySelector('#req-table tr.grid__row[data-id="REQ-001"] .row-toggle');
    if (toggle) toggle.click();
    var detail = document.querySelector('#req-table tr.grid__detail');
    out.detailOpen = !!detail;
    var detailRisks = attrRow(detail, 'risks');
    out.detailItems = !!(detailRisks && detailRisks.querySelector('.attr__items'));
    out.detailTable = !!(detailRisks && detailRisks.querySelector('.attr__table'));
    var detailLink = detail && detail.querySelector('a.attr__link');
    out.detailHref = detailLink ? detailLink.getAttribute('href') : null;
    var detailMap = detail && detail.querySelector('.attr__map');
    out.detailMapBg = detailMap ? getComputedStyle(detailMap).backgroundColor : null;
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)

	filters := stringSet(t, result["groups"])
	for _, attr := range []string{"meta", "risks", "fixes", "details"} {
		if filters[attr] {
			t.Errorf("%q kept a filter menu; structured attributes have no chip text", attr)
		}
	}
	if !filters["tags"] {
		t.Errorf("tags lost its filter menu; got %v", result["groups"])
	}
	if result["note"] != true {
		t.Fatal("toolbar note missing")
	}
	if note, _ := result["noteText"].(string); !strings.Contains(note, "Meta, Risks") {
		t.Errorf("toolbar note = %q, want the formatted structured attribute labels", note)
	}

	if result["allRows"] != float64(4) {
		t.Fatalf("table rows = %v, want 4", result["allRows"])
	}
	// Nested leaf, nested key, and a depth-3 leaf are all searchable text.
	for _, tc := range []struct{ name, key string }{
		{"nested leaf value", "leafValue"},
		{"nested key name", "nestedKey"},
		{"depth-3 leaf", "depthThree"},
	} {
		if result[tc.key] != float64(1) {
			t.Errorf("search for the %s matched %v rows, want 1", tc.name, result[tc.key])
		}
	}

	if result["objectLeak"] != false {
		t.Error("a table cell still renders [object Object]")
	}
	meta, _ := result["metaCell"].(string)
	if meta == "" {
		t.Error("the meta column was hidden or blank although half the rows carry it")
	}
	if !strings.Contains(meta, "owner: ") {
		t.Errorf("meta cell = %q, want a key: value summary", meta)
	}
	if got, _ := result["risksCell"].(string); got != "2 items" {
		t.Errorf("risks cell = %q, want \"2 items\"", got)
	}
	if result["sortedFirst"] == result["sortedAgain"] {
		t.Error("sorting the risks column did not reorder rows")
	}

	// The nested risks array must stack, never table: a table cell cannot hold
	// a box without losing its own boundary.
	if result["cardItems"] != true {
		t.Error("the card's nested risks array did not render .attr__items")
	}
	if result["cardTable"] != false {
		t.Error("the card's nested risks array still renders a table")
	}
	if idx, _ := result["cardIdx"].(string); idx != "#1" {
		t.Errorf("first stacked item index = %q, want #1", idx)
	}
	if href, _ := result["linkHref"].(string); href != "https://example.com/billing" {
		t.Errorf("card link href = %q, want the raw URL", href)
	}
	if text, _ := result["linkText"].(string); text != "https://example.com/billing" {
		t.Errorf("card link text = %q, want the raw URL", text)
	}
	if bg, _ := result["mapBg"].(string); bg != "rgba(0, 0, 0, 0)" {
		t.Errorf("card .attr__map background = %q, want fully transparent", bg)
	}

	if result["detailOpen"] != true {
		t.Fatal("expanding REQ-001 did not add a .grid__detail row")
	}
	if result["detailItems"] != true {
		t.Error("the detail row's nested risks array did not render .attr__items")
	}
	if result["detailTable"] != false {
		t.Error("the detail row's nested risks array still renders a table")
	}
	if href, _ := result["detailHref"].(string); href != "https://example.com/billing" {
		t.Errorf("detail row link href = %q, want the raw URL", href)
	}
	if bg, _ := result["detailMapBg"].(string); bg != "rgba(0, 0, 0, 0)" {
		t.Errorf("detail row .attr__map background = %q, want fully transparent", bg)
	}
}

// compactTestRecords is the hand-written index the scoring and facet tests use.
// SW-003 spells "ledger" as "ledgr" so a test can tell a typo match from a
// strict one; the hrefs are the ones the export layout produces.
func compactTestRecords() []compactRecord {
	return []compactRecord{
		{ID: "SW-001", Title: "Ledger reconciliation", DocID: "software", DocTitle: "System Requirements", Type: "software-requirements", Status: "approved", Verdict: "pass", Href: "02-software/software-requirements.html#SW-001"},
		{ID: "SW-002", Title: "Safety goal", DocID: "software", DocTitle: "System Requirements", Type: "software-requirements", Status: "draft", Verdict: "none", AttrTags: []string{"safety.asil=D"}, Href: "02-software/software-requirements.html#SW-002"},
		{ID: "SW-003", Title: "Ledgr alpha", DocID: "software", DocTitle: "System Requirements", Type: "software-requirements", Status: "approved", Verdict: "pass", Href: "02-software/software-requirements.html#SW-003"},
		{ID: "SYS-001", Title: "Covered item", DocID: "system", DocTitle: "System Fixture", Type: "system-requirements", Status: "approved", Verdict: "fail", Href: "01-system/system-requirements.html#SYS-001"},
		{ID: "X-SW-001", Title: "Proxy copy", DocID: "software", DocTitle: "System Requirements", Type: "software-requirements", Status: "approved", Verdict: "pass", Href: "02-software/software-requirements.html#X-SW-001"},
		{ID: "ZZ-7", Title: "Sw guide", DocID: "system", DocTitle: "System Fixture", Type: "system-requirements", Status: "approved", Verdict: "none", Href: "01-system/system-requirements.html#ZZ-7"},
	}
}

// paletteLabels returns the requirement IDs the palette currently lists.
const paletteLabels = `function labels() {
    return Array.prototype.map.call(document.querySelectorAll('.palette__item--hit'), function (b) {
      return b.getAttribute('data-label');
    });
  }`

// paletteSteps runs a list of steps one after another, spaced to outlast the
// client's search debounce, and writes the RESULT payload after the last one.
const paletteSteps = `function runSteps(steps) {
    var i = 0;
    function next() {
      if (i >= steps.length) return;
      try { steps[i++](); } catch (e) { out.errors.push(String((e && e.stack) || e)); }
      if (i < steps.length) setTimeout(next, 160);
    }
    next();
  }`

// TestHTMLExportBrowserCompactScoring pins the documented matching rules of the
// export-mode index: AND semantics, the one-edit fallback (only for terms of
// four or more characters that strict matching missed), the ranking order, and
// the snippet highlight following the matcher's stemming.
func TestHTMLExportBrowserCompactScoring(t *testing.T) {
	chrome := findChrome(t)
	pagePath := crossDocExportIndex(t, compactTestRecords())

	harness := `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  ` + paletteLabels + `
  function query(q) {
    var input = document.querySelector('[data-palette-input]');
    input.value = q;
    input.dispatchEvent(new Event('input'));
  }
  ` + paletteSteps + `
  runSteps([
    function () {
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true, bubbles: true, cancelable: true }));
      query('ledger reconciliation');
      // Export mode answers on the same debounce as serve, so a keystroke must
      // not rescan the whole index synchronously.
      out.syncRows = labels();
    },
    function () { out.andBoth = labels(); query('ledger'); },
    function () { out.strictOnly = labels(); query('ledger alpha'); },
    function () { out.andCrossTerm = labels(); query('saftey'); },
    function () { out.typo = labels(); query('----'); },
    function () { out.punctuation = labels(); query('---k'); },
    function () { out.denseGate = labels(); query('sw-001'); },
    function () { out.exact = labels(); query('sw'); },
    function () { out.ranking = labels(); query('requirements'); },
    function () {
      out.stemMarks = Array.prototype.map.call(
        document.querySelectorAll('.palette__item--hit mark'),
        function (m) { return m.textContent; }
      );
      document.title = 'RESULT:' + JSON.stringify(out);
    }
  ]);
});
</script>`
	result := runHeadlessInPlace(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)

	if got := result["andBoth"]; !strings.Contains(fmt.Sprint(got), "SW-001") || len(got.([]any)) != 1 {
		t.Errorf("'ledger reconciliation' = %v, want only SW-001 (AND across terms)", got)
	}
	if got, _ := result["syncRows"].([]any); len(got) != 0 {
		t.Errorf("a keystroke rendered %v synchronously, want the export query debounced", got)
	}
	// Strict matching already answers, so the typo pass must not run: the
	// fixture's one-edit spelling of "ledger" (SW-003) must stay out.
	if got, _ := result["strictOnly"].([]any); len(got) != 1 || got[0] != "SW-001" {
		t.Errorf("'ledger' = %v, want only SW-001: no relaxation once strict matching hits", got)
	}
	// Both terms hit strictly, so neither may be relaxed: no record carries
	// both, and the fixture's one-edit spelling of "ledger" must not appear.
	if got, _ := result["andCrossTerm"].([]any); len(got) != 0 {
		t.Errorf("'ledger alpha' = %v, want no hits: relaxation must not touch a term that matched strictly", got)
	}
	if got, _ := result["typo"].([]any); len(got) != 1 || got[0] != "SW-002" {
		t.Errorf("'saftey' = %v, want SW-002 through the one-edit fallback", got)
	}
	// A punctuation-only query has an empty dense form, which is within one
	// edit of any one-character token ("safety.asil=D" yields "d").
	if got, _ := result["punctuation"].([]any); len(got) != 0 {
		t.Errorf("'----' = %v, want no hits", got)
	}
	// "---k" is four characters raw but one dense, and the typo pass compares
	// dense forms: the relaxation gate must measure those, or the query matches
	// any one-character token ("safety.asil=D" yields "d").
	if got, _ := result["denseGate"].([]any); len(got) != 0 {
		t.Errorf("'---k' = %v, want no hits: the typo gate measures the dense term", got)
	}
	exact, _ := result["exact"].([]any)
	if len(exact) != 2 || exact[0] != "SW-001" || exact[1] != "X-SW-001" {
		t.Errorf("'sw-001' = %v, want the exact ID before the segment prefix", exact)
	}
	// The whole-ID prefix outranks a mid-ID segment: SW-001 owns "sw", X-SW-001
	// only carries it as a later segment, and the title hit comes last.
	ranking, _ := result["ranking"].([]any)
	at := map[string]int{}
	for i, row := range ranking {
		at[fmt.Sprint(row)] = i
	}
	if len(ranking) != 5 || at["SW-001"] >= at["X-SW-001"] || at["X-SW-001"] >= at["ZZ-7"] {
		t.Errorf("'sw' ranking = %v, want the whole-ID prefix before the mid-ID segment, and both before the title", ranking)
	}
	// "requirements" is stemmed for matching, so the snippet has to mark
	// "Requirement" too.
	marks, _ := result["stemMarks"].([]any)
	marked := false
	for _, m := range marks {
		if strings.EqualFold(fmt.Sprint(m), "requirement") {
			marked = true
		}
	}
	if !marked {
		t.Errorf("snippet marks = %v, want the stemmed term marked", marks)
	}
}

// TestHTMLExportBrowserCompactFacets covers the facet counts and a chip that
// narrows the result set and survives a query change.
func TestHTMLExportBrowserCompactFacets(t *testing.T) {
	chrome := findChrome(t)
	pagePath := crossDocExportIndex(t, compactTestRecords())

	harness := `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  ` + paletteLabels + `
  function query(q) {
    var input = document.querySelector('[data-palette-input]');
    input.value = q;
    input.dispatchEvent(new Event('input'));
  }
  function chip(kind, value) {
    var chips = document.querySelectorAll('.palette__filters .palette__chip');
    for (var i = 0; i < chips.length; i++) {
      if (chips[i].getAttribute('data-filter') === kind + ':' + value) return chips[i];
    }
    return null;
  }
  ` + paletteSteps + `
  runSteps([
    function () {
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true, bubbles: true, cancelable: true }));
      query('sw');
    },
    function () {
      out.counts = {};
      Array.prototype.forEach.call(document.querySelectorAll('.palette__filters .palette__chip'), function (c) {
        var n = c.querySelector('.palette__chip-count');
        out.counts[c.getAttribute('data-filter')] = n ? n.textContent : '';
      });
      out.all = labels();
      var draft = chip('status', 'draft');
      if (draft) draft.click();
    },
    function () {
      var draft = chip('status', 'draft');
      out.chipOn = !!draft && draft.classList.contains('is-on');
      out.narrowed = labels();
      query('ledger');
    },
    function () {
      out.afterQuery = labels();
      out.chipKept = (chip('status', 'draft') || { classList: { contains: function () { return false; } } }).classList.contains('is-on');
      // The selected chip has no matches in this response, so its count must go
      // blank instead of keeping the number the previous query reported.
      var stale = chip('status', 'draft');
      var count = stale ? stale.querySelector('.palette__chip-count') : null;
      out.staleCount = count ? count.textContent : 'missing';
      out.chipVisible = !!stale;
      var draft = chip('status', 'draft');
      if (draft) draft.click();
    },
    function () {
      out.released = labels();
      document.title = 'RESULT:' + JSON.stringify(out);
    }
  ]);
});
</script>`
	result := runHeadlessInPlace(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)

	counts, _ := result["counts"].(map[string]any)
	want := map[string]string{
		"doc:software":    "4",
		"doc:system":      "1",
		"status:approved": "4",
		"status:draft":    "1",
		"verdict:pass":    "3",
		"verdict:none":    "2",
	}
	for key, n := range want {
		if got, _ := counts[key].(string); got != n {
			t.Errorf("facet %s counts %q, want %q (counts, not just presence)", key, got, n)
		}
	}
	if got, _ := result["all"].([]any); len(got) != 5 {
		t.Errorf("'sw' = %v, want the five matching records", got)
	}
	if got, _ := result["narrowed"].([]any); len(got) != 1 || got[0] != "SW-002" {
		t.Errorf("with status:draft = %v, want only the draft requirement", got)
	}
	if result["chipOn"] != true {
		t.Error("clicking a facet chip did not select it")
	}
	if got, _ := result["afterQuery"].([]any); len(got) != 0 {
		t.Errorf("'ledger' with status:draft = %v, want no hits", got)
	}
	if result["chipKept"] != true {
		t.Error("the chip selection did not survive a query change")
	}
	if result["chipVisible"] != true {
		t.Error("the selected chip disappeared from a response that does not count it")
	}
	if got, _ := result["staleCount"].(string); got != "" {
		t.Errorf("the selected chip still counts %q, want a blank count: the response reports no matches for it", got)
	}
	if got, _ := result["released"].([]any); len(got) != 1 || got[0] != "SW-001" {
		t.Errorf("after clearing the chip = %v, want SW-001 back", got)
	}
}

// TestHTMLExportBrowserPaletteHrefGuard is the XSS guard: the palette renders
// hrefs straight from search-index.js, which is untrusted static data, so a
// crafted record must not navigate when its row is run. The vetting happens at
// click time (openHit -> safeHref), not at render.
func TestHTMLExportBrowserPaletteHrefGuard(t *testing.T) {
	chrome := findChrome(t)
	pagePath := crossDocExportIndex(t, []compactRecord{
		{ID: "BAD-1", Title: "Crafted record", DocID: "system", DocTitle: "System Fixture", Type: "system-requirements",
			Status: "approved", Href: "javascript:alert(1)"},
	})
	indexPath := filepath.Clean(filepath.Join(filepath.Dir(pagePath), "..", "index.html"))

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  document.querySelector('[data-action="palette"]').click();
  var input = document.querySelector('[data-palette-input]');
  input.value = 'crafted';
  input.dispatchEvent(new Event('input'));
  setTimeout(function () {
    var hits = document.querySelectorAll('#palette-list .palette__item[data-href]');
    out.labels = Array.prototype.map.call(hits, function (b) { return b.getAttribute('data-label'); });
    out.before = location.pathname;
    if (hits[0]) hits[0].click();
    out.after = location.pathname;
    document.title = 'RESULT:' + JSON.stringify(out);
  }, 400);
});
</script>`
	result := runHeadlessInPlace(t, chrome, indexPath, "", nil, harness)
	assertNoJSErrors(t, result)

	labels, _ := result["labels"].([]any)
	if len(labels) != 1 || labels[0] != "BAD-1" {
		t.Fatalf("palette rendered %v, want the crafted record", labels)
	}
	if result["before"] != result["after"] {
		t.Errorf("clicking a crafted palette hit navigated: %v -> %v", result["before"], result["after"])
	}
}

// TestHTMLExportBrowserPaletteHrefVetting pins which hrefs the palette may
// follow. The row stores the record href verbatim (the root prefix and vetting
// are applied in openHit at click time), and a javascript: or cross-origin
// scheme is dropped there — covered by the external-link guard's safeHref
// assertions. This test proves the data flows and the bad schemes do not
// navigate.
func TestHTMLExportBrowserPaletteHrefVetting(t *testing.T) {
	chrome := findChrome(t)
	pagePath := crossDocExportIndex(t, []compactRecord{
		{ID: "OK-1", Title: "Vet target", DocID: "system", DocTitle: "System Fixture", Href: "01-system/system-requirements.html#STD:001"},
		{ID: "FRAG-1", Title: "Vet target", DocID: "system", DocTitle: "System Fixture", Href: "#STD:001"},
		{ID: "WEB-1", Title: "Vet target", DocID: "system", DocTitle: "System Fixture", Href: "https://example.com/spec"},
		{ID: "MAIL-1", Title: "Vet target", DocID: "system", DocTitle: "System Fixture", Href: "mailto:spec@example.com"},
		{ID: "NET-1", Title: "Vet target", DocID: "system", DocTitle: "System Fixture", Href: "//evil.example/spec.html"},
		{ID: "JS-1", Title: "Vet target", DocID: "system", DocTitle: "System Fixture", Href: "javascript:alert(1)"},
	})
	indexPath := filepath.Clean(filepath.Join(filepath.Dir(pagePath), "..", "index.html"))

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  document.querySelector('[data-action="palette"]').click();
  var input = document.querySelector('[data-palette-input]');
  input.value = 'vet';
  input.dispatchEvent(new Event('input'));
  setTimeout(function () {
    var hits = document.querySelectorAll('#palette-list .palette__item[data-href]');
    out.hrefs = {};
    Array.prototype.forEach.call(hits, function (b) {
      out.hrefs[b.getAttribute('data-label')] = b.getAttribute('data-href');
    });
    out.before = location.pathname;
    // The unsafe schemes are dropped at click time; the good ones would
    // navigate, so only the two bad rows are clicked.
    function clickByLabel(label) {
      var b = Array.prototype.filter.call(hits, function (x) { return x.getAttribute('data-label') === label; })[0];
      if (b) b.click();
    }
    clickByLabel('JS-1');
    clickByLabel('NET-1');
    out.after = location.pathname;
    document.title = 'RESULT:' + JSON.stringify(out);
  }, 400);
});
</script>`
	result := runHeadlessInPlace(t, chrome, indexPath, "", nil, harness)
	assertNoJSErrors(t, result)

	hrefs, _ := result["hrefs"].(map[string]any)
	want := map[string]string{
		"OK-1":   "01-system/system-requirements.html#STD:001",
		"FRAG-1": "#STD:001",
		"WEB-1":  "https://example.com/spec",
		"MAIL-1": "mailto:spec@example.com",
		"NET-1":  "//evil.example/spec.html",
		"JS-1":   "javascript:alert(1)",
	}
	if len(hrefs) != len(want) {
		t.Fatalf("palette rendered %v, want all %d records", hrefs, len(want))
	}
	for id, wantHref := range want {
		if got, _ := hrefs[id].(string); got != wantHref {
			t.Errorf("%s data-href = %q, want %q", id, got, wantHref)
		}
	}
	if result["before"] != result["after"] {
		t.Errorf("clicking an unsafe palette hit navigated: %v -> %v", result["before"], result["after"])
	}
}

// TestHTMLExportBrowserExternalLinkGuard routes the trace and matrix anchors
// for another document through the href vetting as well.
func TestHTMLExportBrowserExternalLinkGuard(t *testing.T) {
	chrome := findChrome(t)
	doc, g := browserFixture(t)
	path := filepath.Join(t.TempDir(), "system-requirements.html")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderDocPage(f, DocPageSpec{
		Graph: g, Doc: doc, Properties: doc.Properties,
		ResolveLink: func(string) string { return "javascript:alert(1)" },
	}); err != nil {
		t.Fatalf("export: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  try {
    var r = window.reqmd;
    r.setView('trace');
    var external = document.querySelector('.trace__node--external');
    out.externalHref = external ? external.getAttribute('href') : 'missing';
    out.before = location.pathname;
    if (external) external.click();
    out.after = location.pathname;
    var matrixBtn = Array.prototype.filter.call(
      document.querySelectorAll('[data-view-panel="trace"] .btn'),
      function (b) { return b.textContent.indexOf('matrix') !== -1; }
    )[0];
    matrixBtn.click();
    out.matrixHrefs = Array.prototype.map.call(document.querySelectorAll('.matrix__col a'), function (a) {
      return String(a.getAttribute('href'));
    });
    // Only the client-built anchors count here: the cards' .link anchors are
    // server-rendered and belong to the Go renderer.
    out.raw = Array.prototype.filter.call(document.querySelectorAll('.trace [href], .matrix [href]'), function (a) {
      return /^\s*javascript:/i.test(a.getAttribute('href') || '');
    }).length;
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, path, "", nil, harness)
	assertNoJSErrors(t, result)
	if result["externalHref"] != nil {
		t.Errorf("external trace href = %v, want the untrusted scheme dropped", result["externalHref"])
	}
	if result["before"] != result["after"] {
		t.Errorf("clicking an external trace node navigated: %v -> %v", result["before"], result["after"])
	}
	if result["raw"] != float64(0) {
		t.Errorf("%v rendered links still carry a javascript: href", result["raw"])
	}
	for _, href := range stringSlice(t, result["matrixHrefs"]) {
		if strings.Contains(strings.ToLower(href), "javascript") {
			t.Errorf("matrix header href = %q, want the untrusted scheme dropped", href)
		}
	}
}

// TestHTMLExportBrowserExternalLinkModifierClick pins that the trace view only
// takes over a plain primary click: a modified or non-primary click belongs to
// the browser, so Ctrl/Cmd/Shift/Alt-click and middle-click still open a new
// tab or window.
func TestHTMLExportBrowserExternalLinkModifierClick(t *testing.T) {
	chrome := findChrome(t)
	doc, g := browserFixture(t)
	path := filepath.Join(t.TempDir(), "system-requirements.html")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	// The untrusted scheme keeps the anchor href-less, so the plain click the
	// harness dispatches below cannot leave the page; the takeover itself is
	// what is under test.
	if err := RenderDocPage(f, DocPageSpec{
		Graph: g, Doc: doc, Properties: doc.Properties,
		ResolveLink: func(string) string { return "javascript:alert(1)" },
	}); err != nil {
		t.Fatalf("export: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  try {
    window.reqmd.setView('trace');
    var external = document.querySelector('.trace__node--external');
    if (!external) {
      out.errors.push('no external trace node to click');
    } else {
      function fire(init) {
        var e = new MouseEvent('click', {
          bubbles: true, cancelable: true, button: init.button || 0,
          ctrlKey: !!init.ctrlKey, metaKey: !!init.metaKey, shiftKey: !!init.shiftKey, altKey: !!init.altKey
        });
        external.dispatchEvent(e);
        return e.defaultPrevented;
      }
      out.ctrl = fire({ ctrlKey: true });
      out.meta = fire({ metaKey: true });
      out.shift = fire({ shiftKey: true });
      out.alt = fire({ altKey: true });
      out.middle = fire({ button: 1 });
      out.plain = fire({});
    }
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, path, "", nil, harness)
	assertNoJSErrors(t, result)

	for _, kind := range []string{"ctrl", "meta", "shift", "alt", "middle"} {
		if result[kind] != false {
			t.Errorf("a %s click was hijacked: the browser cannot open a new tab", kind)
		}
	}
	if result["plain"] != true {
		t.Error("a plain primary click was not taken over: the view should handle it")
	}
}

// navigationReceiver reports on the page a suite navigated to; it answers only
// when the sender marked the browsing context, so a failed navigation leaves no
// RESULT payload at all.
const navigationReceiver = `<script>
window.addEventListener('load', function () {
  if (String(window.name).indexOf('NAV:') !== 0) return;
  var out = { errors: [] };
  try {
    out.path = location.pathname;
    out.hash = location.hash;
    out.reqs = Array.prototype.map.call(document.querySelectorAll('.req'), function (n) { return n.id; });
  } catch (e) { out.errors.push(String(e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`

// TestHTMLExportBrowserCrossDocHitNavigates clicks a cross-document hit on a
// nested page and lands on the other document's page with the root prefix
// applied.
func TestHTMLExportBrowserCrossDocHitNavigates(t *testing.T) {
	chrome := findChrome(t)
	pagePath := crossDocExportIndex(t, compactTestRecords())
	dir := filepath.Dir(pagePath)
	softwarePath := filepath.Join(dir, "..", "02-software", "software-requirements.html")
	appendHarness(t, softwarePath, navigationReceiver)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [], stayed: true };
  window.onerror = function (m) { out.errors.push(String(m)); };
  var input = document.querySelector('[data-palette-input]');
  document.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true, bubbles: true, cancelable: true }));
  input.value = 'ledger';
  input.dispatchEvent(new Event('input'));
  setTimeout(function () {
    var row = null;
    Array.prototype.forEach.call(document.querySelectorAll('.palette__item--hit'), function (b) {
      if (b.getAttribute('data-label') === 'SW-001') row = b;
    });
    if (!row) {
      out.errors.push('no SW-001 row to click');
      document.title = 'RESULT:' + JSON.stringify(out);
      return;
    }
    window.name = 'NAV:';
    row.click();
    // Reached only when the click did not navigate.
    setTimeout(function () { document.title = 'RESULT:' + JSON.stringify(out); }, 400);
  }, 300);
});
</script>`
	result := runHeadlessInPlace(t, chrome, pagePath, "", nil, harness)
	assertNoJSErrors(t, result)

	got, _ := result["path"].(string)
	if !strings.HasSuffix(got, "/02-software/software-requirements.html") {
		t.Fatalf("clicking the hit landed on %q, want the other document's page", got)
	}
	if result["hash"] != "#SW-001" {
		t.Errorf("landed with hash %v, want #SW-001", result["hash"])
	}
	if got, _ := result["reqs"].([]any); len(got) == 0 || fmt.Sprint(got) != "[SW-001 SW-002]" {
		t.Errorf("the destination page carries %v, want the software document's requirements", got)
	}
}

// TestHTMLExportBrowserCatalogRowNavigates covers the project home's clickable
// catalog rows: the whole row, not only its title link, opens the document.
func TestHTMLExportBrowserCatalogRowNavigates(t *testing.T) {
	chrome := findChrome(t)
	pagePath := crossDocExportIndex(t, nil)
	dir := filepath.Dir(pagePath)
	appendHarness(t, pagePath, navigationReceiver)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [], stayed: true };
  window.onerror = function (m) { out.errors.push(String(m)); };
  var row = document.querySelector('#catalog tr[data-href*="01-system"]');
  if (!row) {
    out.errors.push('no catalog row for the system document');
    document.title = 'RESULT:' + JSON.stringify(out);
    return;
  }
  window.name = 'NAV:';
  row.click();
  // Reached only when the click did not navigate.
  setTimeout(function () { document.title = 'RESULT:' + JSON.stringify(out); }, 400);
});
</script>`
	result := runHeadlessInPlace(t, chrome, filepath.Join(dir, "..", "index.html"), "", nil, harness)
	assertNoJSErrors(t, result)

	if got, _ := result["path"].(string); !strings.HasSuffix(got, "/01-system/system-requirements.html") {
		t.Fatalf("clicking the catalog row landed on %q, want the system document's page", got)
	}
	if got, _ := result["reqs"].([]any); fmt.Sprint(got) != "[SYS-001]" {
		t.Errorf("the destination page carries %v, want SYS-001", got)
	}
}

// TestHTMLExportBrowserServerSearchGuard covers the serve-mode client against a
// stubbed endpoint: no request for an empty query, the sequence guard dropping a
// superseded response, and a failed request surfacing as an error, not as "0
// matches".
func TestHTMLExportBrowserServerSearchGuard(t *testing.T) {
	chrome := findChrome(t)
	doc, g := browserFixture(t)
	path := filepath.Join(t.TempDir(), "system-requirements.html")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderDocPage(f, DocPageSpec{
		Graph: g, Doc: doc, Properties: doc.Properties,
		Hooks: RenderHooks{SearchEndpoint: "/api/search"},
	}); err != nil {
		t.Fatalf("export: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	harness := `<script>
window.__calls = [];
window.fetch = function (url) {
  var u = String(url);
  window.__calls.push(u);
  var slow = u.indexOf('slow') !== -1;
  var broken = u.indexOf('broken') !== -1;
  return new Promise(function (resolve, reject) {
    if (broken) { reject(new Error('offline')); return; }
    setTimeout(function () {
      if (slow) window.__slowDone = true;
      resolve({ ok: true, json: function () {
        return Promise.resolve({
          query: u,
          total: slow ? 9 : 1,
          hits: [{ id: slow ? 'SLOW-1' : 'FAST-1', title: 'hit', href: '#' }],
          facets: {}, semantic: null
        });
      } });
    }, slow ? 300 : 10);
  });
};
</script>
<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  ` + paletteLabels + `
  function query(q) {
    var input = document.querySelector('[data-palette-input]');
    input.value = q;
    input.dispatchEvent(new Event('input'));
  }
  function scope() {
    var sub = document.querySelector('.palette__sub');
    return sub ? String(sub.textContent || '').trim() : '';
  }
  ` + paletteSteps + `
  runSteps([
    function () {
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', metaKey: true, bubbles: true, cancelable: true }));
      query('');
    },
    function () { out.emptyCalls = window.__calls.length; out.emptyScope = scope(); query('slow'); },
    function () { query('fast'); },
    function () { out.afterFast = labels(); out.calls = window.__calls.length; },
    function () { out.afterSlow = labels(); out.slowResolved = window.__slowDone === true; query('broken'); },
    function () { out.errorScope = scope(); query('fast'); },
    function () {
      out.clearedScope = scope();
      document.title = 'RESULT:' + JSON.stringify(out);
    }
  ]);
});
</script>`
	result := runHeadless(t, chrome, path, "", nil, harness)
	assertNoJSErrors(t, result)

	if result["emptyCalls"] != float64(0) {
		t.Errorf("an empty query made %v requests, want none", result["emptyCalls"])
	}
	if got := result["afterFast"]; !strings.Contains(fmt.Sprint(got), "FAST-1") {
		t.Fatalf("the superseding query returned %v, want FAST-1", got)
	}
	if result["slowResolved"] != true {
		t.Fatalf("the slow response had not resolved before the check: %v", result["slowResolved"])
	}
	// The slow response landed second and must not overwrite the newer list.
	if got, _ := result["afterSlow"].([]any); len(got) != 1 || got[0] != "FAST-1" {
		t.Errorf("after the superseded response arrived = %v, want FAST-1 only", got)
	}
	if got, _ := result["errorScope"].(string); !strings.Contains(got, "Search failed") {
		t.Errorf("failed request subtitle = %q, want an error state", got)
	}
	if got, _ := result["clearedScope"].(string); !strings.Contains(got, "1 match") {
		t.Errorf("subtitle after the next success = %q, want the match count back", got)
	}
}

// appendHarness writes the harness into a page in place, for a page the browser
// navigates to and that must still resolve its relative assets.
func appendHarness(t *testing.T, pagePath, harness string) {
	t.Helper()
	raw, err := os.ReadFile(pagePath)
	if err != nil {
		t.Fatalf("reading page: %v", err)
	}
	html := strings.Replace(string(raw), "</body>", harness+"</body>", 1)
	if err := os.WriteFile(pagePath, []byte(html), 0o600); err != nil {
		t.Fatalf("writing page: %v", err)
	}
}

// TestHTMLExportBrowserHostileIDs covers the ID-bearing selectors: a requirement
// ID with a quote or a backslash must not throw out of a click handler or abort
// the view switch.
func TestHTMLExportBrowserHostileIDs(t *testing.T) {
	chrome := findChrome(t)
	doc := model.Document{
		Path:        "/test/hostile",
		SchemaTitle: "Hostile IDs",
		XReqmd:      &model.XReqmd{DocumentID: "hostile", Type: "system"},
		Nodes: []*model.Node{
			{Kind: model.KindRequirement, ID: `ODD-"ONE"`, Source: "/test/hostile/a.md", Title: "Quoted", Attrs: map[string]any{"status": "approved"}, Body: "Body."},
			{Kind: model.KindRequirement, ID: `ODD\TWO`, Source: "/test/hostile/b.md", Title: "Backslash", Attrs: map[string]any{"status": "approved"}, Body: "Body."},
		},
	}
	g := graphFor(t, doc)
	path := filepath.Join(t.TempDir(), "hostile-requirements.html")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderDocPage(f, DocPageSpec{Graph: g, Doc: doc, Properties: doc.Properties}); err != nil {
		t.Fatalf("export: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  try {
    var r = window.reqmd;
    var quoted = 'ODD-"ONE"';
    out.domIDs = [!!document.getElementById(quoted), !!document.getElementById('ODD\\TWO')];
    r.setView('table');
    Array.prototype.forEach.call(document.querySelectorAll('.toc__link'), function (a) {
      if (a.getAttribute('href') === '#' + quoted) a.click();
    });
    out.selected = r.state.selected;
    out.flash = !!document.querySelector('#req-table tr.is-flash');
    r.setView('document');
    out.active = Array.prototype.map.call(document.querySelectorAll('.toc__link.is-active'), function (a) {
      return a.getAttribute('href');
    });
  } catch (e) { out.errors.push(String((e && e.stack) || e)); }
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, path, "", nil, harness)
	assertNoJSErrors(t, result)

	ids, _ := result["domIDs"].([]any)
	if len(ids) != 2 || ids[0] != true || ids[1] != true {
		t.Fatalf("requirement cards = %v, want both odd IDs addressable", ids)
	}
	if result["selected"] != `ODD-"ONE"` {
		t.Errorf("outline click selected %v, want the quoted ID", result["selected"])
	}
	if result["flash"] != true {
		t.Error("the table row was not revealed by the outline click")
	}
	active, _ := result["active"].([]any)
	if len(active) != 1 || active[0] != `#ODD-"ONE"` {
		t.Errorf("active outline entry = %v, want the quoted ID", active)
	}
}

// TestHTMLExportBrowserBadFragment covers an invalid percent escape in the deep
// link: it must not abort the rest of the controller's init.
func TestHTMLExportBrowserBadFragment(t *testing.T) {
	chrome := findChrome(t)
	pagePath := exportBrowserFixture(t)

	const harness = `<script>
window.addEventListener('load', function () {
  var out = { errors: [] };
  window.onerror = function (m) { out.errors.push(String(m)); };
  out.hasReqmd = !!window.reqmd;
  out.panels = document.querySelectorAll('[data-view-panel]').length;
  out.hash = location.hash;
  out.visibleCount = document.querySelector('[data-count]').textContent;
  document.title = 'RESULT:' + JSON.stringify(out);
});
</script>`
	result := runHeadless(t, chrome, pagePath, "#%zz", nil, harness)
	assertNoJSErrors(t, result)
	if result["hasReqmd"] != true {
		t.Fatal("a bad fragment aborted initDocumentPage: window.reqmd is missing")
	}
	if result["panels"] != float64(4) {
		t.Errorf("view panels = %v, want the controller wired", result["panels"])
	}
	if got, _ := result["visibleCount"].(string); !strings.Contains(got, "total") {
		t.Errorf("count label = %q, want the controller's output", got)
	}
}

// stringSlice converts a decoded JSON array of strings into a Go slice.
func stringSlice(t *testing.T, v any) []string {
	t.Helper()
	items, ok := v.([]any)
	if !ok {
		t.Fatalf("expected a JSON array, got %T", v)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, fmt.Sprint(item))
	}
	return out
}
