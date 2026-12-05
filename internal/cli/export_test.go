package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/search"
)

func TestExportCSV_Filter(t *testing.T) {
	root := writeVariantSpec(t)
	outDir := t.TempDir()

	if _, err := runCmd(t, NewRootCmd(""), "export", "csv", root, "-o", outDir, "--filter", `"Base" in variant`); err != nil {
		t.Fatalf("export csv --filter failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(outDir, "sw-requirements.csv"))
	if err != nil {
		t.Fatalf("reading csv: %v", err)
	}
	csv := string(data)
	if !strings.Contains(csv, "SW-001") {
		t.Fatalf("csv should contain SW-001:\n%s", csv)
	}
	if strings.Contains(csv, "SW-002") {
		t.Fatalf("csv should not contain SW-002:\n%s", csv)
	}
}

func TestExportHTML_Filter(t *testing.T) {
	root := writeVariantSpec(t)
	outDir := t.TempDir()

	if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", outDir, "--filter", `"Premium" in variant`); err != nil {
		t.Fatalf("export html --filter failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(outDir, "sw-requirements.html"))
	if err != nil {
		t.Fatalf("reading html: %v", err)
	}
	html := string(data)
	if !strings.Contains(html, "SW-002") {
		t.Fatalf("html should contain SW-002:\n%s", html)
	}
	if strings.Contains(html, "SW-001") {
		t.Fatalf("html should not contain SW-001:\n%s", html)
	}
}

// TestExportHTML_ProjectIndex verifies that an export writes the project home
// alongside the document pages.
func TestExportHTML_ProjectIndex(t *testing.T) {
	root := writeCoverageSpec(t)
	outDir := t.TempDir()

	if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", outDir); err != nil {
		t.Fatalf("export html failed: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil {
		t.Fatalf("reading project index: %v", err)
	}
	index := string(data)
	for _, want := range []string{`data-page="project"`, "sys-requirements.html", "sw-requirements.html", "Needs attention"} {
		if !strings.Contains(index, want) {
			t.Errorf("project index missing %q", want)
		}
	}
}

// TestExportHTML_NestedTraceLinks verifies that, without -o, cross-document
// trace links are relative to each document's own directory.
func TestExportHTML_NestedTraceLinks(t *testing.T) {
	root := writeCoverageSpec(t)

	if _, err := runCmd(t, NewRootCmd(""), "export", "html", root); err != nil {
		t.Fatalf("export html failed: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "sys", "sys-requirements.html"))
	if err != nil {
		t.Fatalf("reading sys page: %v", err)
	}
	if !strings.Contains(string(data), `href="../sw/sw-requirements.html#SW-001"`) {
		t.Error("cross-document trace link is not relative to the page directory")
	}
	index, err := os.ReadFile(filepath.Join(root, "index.html"))
	if err != nil {
		t.Fatalf("reading project index: %v", err)
	}
	if !strings.Contains(string(index), `href="sys/sys-requirements.html"`) {
		t.Error("project catalog link is not relative to the project root")
	}
}

// writeBigSpec writes a single-document spec with n requirements.
func writeBigSpec(t *testing.T, n int) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "big/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: big\n")
	var b strings.Builder
	b.WriteString("# Big\n\n")
	for i := range n {
		b.WriteString(mdReq(fmt.Sprintf("BIG-%05d", i), "Requirement", "status: approved\n"))
	}
	writeFile(t, root, "big/big.md", b.String())
	return root
}

// TestExportHTML_PaginatesAboveThreshold covers pagination at scale: above the
// threshold a document exports as 1,000-requirement pages with document
// navigation, independently of search.
func TestExportHTML_PaginatesAboveThreshold(t *testing.T) {
	root := writeBigSpec(t, 25_001)
	outDir := t.TempDir()

	if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", outDir); err != nil {
		t.Fatalf("export html failed: %v", err)
	}

	// 25,001 requirements -> 26 pages of at most 1,000.
	first := filepath.Join(outDir, "big-requirements.html")
	if _, err := os.Stat(first); err != nil {
		t.Fatalf("first page: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "big-requirements-p26.html")); err != nil {
		t.Fatalf("last page: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "big-requirements-p27.html")); err == nil {
		t.Error("an extra page was written")
	}

	page2, err := os.ReadFile(filepath.Join(outDir, "big-requirements-p2.html"))
	if err != nil {
		t.Fatalf("reading page 2: %v", err)
	}
	for _, want := range []string{
		"Page 2 of 26",
		`rel="prev" href="big-requirements.html"`,
		`rel="next" href="big-requirements-p3.html"`,
		`id="BIG-01000"`,
		`id="BIG-01999"`,
	} {
		if !strings.Contains(string(page2), want) {
			t.Errorf("page 2 missing %q", want)
		}
	}
	if strings.Contains(string(page2), `id="BIG-00000"`) || strings.Contains(string(page2), `id="BIG-02000"`) {
		t.Error("page 2 contains requirements from another page")
	}
	if n := strings.Count(string(page2), `<article class="req"`); n > 1000 {
		t.Errorf("page 2 holds %d requirement cards, want at most 1000", n)
	}

	index, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil {
		t.Fatalf("reading index: %v", err)
	}
	if !strings.Contains(string(index), `src="search-index.js"`) {
		t.Error("an export references the offline search index at every size")
	}
	// The index names the page file that actually holds a requirement, so a
	// paginated document is searchable per page.
	searchIndex, err := os.ReadFile(filepath.Join(outDir, "search-index.js"))
	if err != nil {
		t.Fatalf("reading search index: %v", err)
	}
	if !strings.Contains(string(searchIndex), `"h":"big-requirements-p2.html#BIG-01000"`) {
		t.Error("a requirement on page 2 must link to its own page file")
	}
	if strings.Contains(string(index), `data-search-endpoint`) {
		t.Error("an export must not carry a search endpoint")
	}
	t.Logf("index.html %d bytes, doc page %d bytes", len(index), len(page2))
}

// writeCollidingLeafSpec writes two documents whose leaf directory name is the
// same (a/sys and b/sys), b/sys tracing upstream to a/sys. Returns the root.
func writeCollidingLeafSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "a/sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: a-sys\n")
	writeFile(t, root, "a/sys/sys.md", "# A System\n\n"+mdReq("A-SYS-001", "Platform", "status: approved\nvariant: [Base]\n"))
	writeFile(t, root, "b/sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: b-sys\n  upstream:\n    sources:\n      - ../../a/sys/\n")
	writeFile(t, root, "b/sys/sys.md", "# B System\n\n"+mdReq("B-SYS-001", "Client", "status: approved\nvariant: [Base]\ntrace: [a-sys/A-SYS-001]\n"))
	return root
}

// TestExportHTML_CollidingLeafNames covers collision-triggered output paths:
// documents sharing a leaf directory name disambiguate with parent segments,
// while unique leaf names keep the plain name.
func TestExportHTML_CollidingLeafNames(t *testing.T) {
	root := writeCollidingLeafSpec(t)
	writeFile(t, root, "sw/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sw\n")
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Unique", "status: approved\nvariant: [Base]\n"))

	outDir := t.TempDir()
	if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", outDir); err != nil {
		t.Fatalf("export html failed: %v", err)
	}

	for _, name := range []string{"a-sys-requirements.html", "b-sys-requirements.html", "sw-requirements.html"} {
		if _, err := os.Stat(filepath.Join(outDir, name)); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
	page, err := os.ReadFile(filepath.Join(outDir, "b-sys-requirements.html"))
	if err != nil {
		t.Fatalf("reading b/sys page: %v", err)
	}
	if !strings.Contains(string(page), `href="a-sys-requirements.html#A-SYS-001"`) {
		t.Error("cross-document trace link must use the disambiguated page name")
	}
	index, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil {
		t.Fatalf("reading index: %v", err)
	}
	for _, want := range []string{`href="a-sys-requirements.html"`, `href="b-sys-requirements.html"`, `href="sw-requirements.html"`} {
		if !strings.Contains(string(index), want) {
			t.Errorf("index missing %q", want)
		}
	}
}

// TestExportHTML_ChainCardCollidingLeafNames pins that a document chain card
// resolves on the card's full document directory, not its leaf name: with a/sys
// and b/sys, the card on b/sys's page must link to a/sys's own page in both the
// flat -o layout and the per-document-directory layout, and the current
// document's card must stay a same-page card rather than become a self link.
func TestExportHTML_ChainCardCollidingLeafNames(t *testing.T) {
	root := writeCollidingLeafSpec(t)

	t.Run("flat", func(t *testing.T) {
		outDir := t.TempDir()
		if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", outDir); err != nil {
			t.Fatalf("export html failed: %v", err)
		}
		assertChainCards(t, filepath.Join(outDir, "a-sys-requirements.html"), "A System", "B System", "b-sys-requirements.html")
		assertChainCards(t, filepath.Join(outDir, "b-sys-requirements.html"), "B System", "A System", "a-sys-requirements.html")
	})

	t.Run("nested", func(t *testing.T) {
		if _, err := runCmd(t, NewRootCmd(""), "export", "html", root); err != nil {
			t.Fatalf("export html failed: %v", err)
		}
		assertChainCards(t, filepath.Join(root, "a", "sys", "a-sys-requirements.html"),
			"A System", "B System", "../../b/sys/b-sys-requirements.html")
		assertChainCards(t, filepath.Join(root, "b", "sys", "b-sys-requirements.html"),
			"B System", "A System", "../../a/sys/a-sys-requirements.html")
	})
}

// assertChainCards pins that page links its other document's chain card at href
// and renders its own card as the same-page card, with no href of its own. Both
// directions are checked on purpose: a leaf-name lookup sends one of the two
// cards to the wrong page wherever the colliding documents land in the export
// order.
func assertChainCards(t *testing.T, pagePath, own, other, href string) {
	t.Helper()
	data, err := os.ReadFile(pagePath)
	if err != nil {
		t.Fatalf("reading %s: %v", pagePath, err)
	}
	page := string(data)
	if got, want := chainCardOpening(page, other), `<a class="chain-card" href="`+href+`">`; got != want {
		t.Errorf("card for %q = %q, want %q", other, got, want)
	}
	if got, want := chainCardOpening(page, own), `<span class="chain-card chain-card--current" aria-current="page">`; got != want {
		t.Errorf("card for the page's own document %q = %q, want %q", own, got, want)
	}
}

// chainCardOpening returns the opening tag of the chain card whose title is
// title, or "" when the page carries no such card. A card is an <a> for a link
// and a <span> for the current document; the title span is the anchor that
// locates either.
func chainCardOpening(page, title string) string {
	marker := `<span class="chain-card-title">` + title + `</span>`
	i := strings.Index(page, marker)
	if i < 0 {
		return ""
	}
	head := page[:i]
	class := strings.LastIndex(head, `class="chain-card`)
	if class < 0 {
		return ""
	}
	start := strings.LastIndex(head[:class], "<")
	end := class + strings.IndexByte(head[class:], '>')
	if start < 0 || end < class {
		return ""
	}
	return head[start : end+1]
}

// TestExportCSV_OutputDirCollidingLeafNames pins that a flat output directory
// writes one CSV per document. Two documents whose directory leaf names match
// used to resolve to the same file, so one document's rows were lost at exit 0.
func TestExportCSV_OutputDirCollidingLeafNames(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "x/api/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: x-api\n")
	writeFile(t, root, "x/api/api.md", "# API X\n\n"+mdReq("API-X-001", "X only", "status: approved\nvariant: [Base]\n"))
	writeFile(t, root, "y/api/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: y-api\n")
	writeFile(t, root, "y/api/api.md", "# API Y\n\n"+mdReq("API-Y-001", "Y only", "status: approved\nvariant: [Base]\n"))
	outDir := t.TempDir()

	if _, err := runCmd(t, NewRootCmd(""), "export", "csv", root, "-o", outDir); err != nil {
		t.Fatalf("export csv failed: %v", err)
	}

	written, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("reading output directory: %v", err)
	}
	if len(written) != 2 {
		names := make([]string, 0, len(written))
		for _, e := range written {
			names = append(names, e.Name())
		}
		t.Fatalf("wrote %v, want one CSV per document", names)
	}
	all := ""
	for _, e := range written {
		data, err := os.ReadFile(filepath.Join(outDir, e.Name()))
		if err != nil {
			t.Fatalf("reading %s: %v", e.Name(), err)
		}
		all += string(data)
	}
	for _, id := range []string{"API-X-001", "API-Y-001"} {
		if !strings.Contains(all, id) {
			t.Errorf("%s is missing from the exported rows", id)
		}
	}
}

// TestExportHTML_BrandHref pins that every document page links back to the
// project home the export actually wrote. Without -o the pages live in
// per-document directories, so the brand href has to climb one level.
func TestExportHTML_BrandHref(t *testing.T) {
	root := writeCoverageSpec(t)

	if _, err := runCmd(t, NewRootCmd(""), "export", "html", root); err != nil {
		t.Fatalf("export html failed: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "sys", "sys-requirements.html"))
	if err != nil {
		t.Fatalf("reading sys page: %v", err)
	}
	if !strings.Contains(string(data), `<a class="app-bar__brand" href="../index.html">`) {
		t.Error("brand link does not reach the project home from a document directory")
	}

	outDir := t.TempDir()
	if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", outDir); err != nil {
		t.Fatalf("export html -o failed: %v", err)
	}
	data, err = os.ReadFile(filepath.Join(outDir, "sys-requirements.html"))
	if err != nil {
		t.Fatalf("reading flat sys page: %v", err)
	}
	if !strings.Contains(string(data), `<a class="app-bar__brand" href="index.html">`) {
		t.Error("brand link is not a sibling index.html in the flat layout")
	}
}

// TestExportHTML_FilterHasNoDeadAnchors pins L5-03: a filtered export must not
// emit a fragment link into a requirement the filter excluded. The page exists
// but the anchor does not, so the target is shown as excluded, not linked, and
// a genuinely unresolved ref stays broken.
func TestExportHTML_FilterHasNoDeadAnchors(t *testing.T) {
	root := writeCoverageSpec(t) // SYS-001 [Base] <- SW-001 [Premium]
	outDir := t.TempDir()

	if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", outDir, "--filter", `"Base" in variant`); err != nil {
		t.Fatalf("export html --filter failed: %v", err)
	}

	if dead := deadAnchors(t, outDir); len(dead) > 0 {
		t.Errorf("filtered export has dead fragment links:\n%s", strings.Join(dead, "\n"))
	}

	sys, err := os.ReadFile(filepath.Join(outDir, "sys-requirements.html"))
	if err != nil {
		t.Fatalf("reading sys page: %v", err)
	}
	page := string(sys)
	if strings.Contains(page, "sw-requirements.html#SW-001") {
		t.Error("a filtered-out trace target must not be linked")
	}
	if !strings.Contains(page, `class="link link--filtered" title="excluded by filter"`) {
		t.Error("a filtered-out trace target must render as an excluded span")
	}
	if strings.Contains(page, `class="link link--broken"`) {
		t.Error("a filtered-out trace target is not an unresolved reference")
	}
}

// deadAnchors returns every internal fragment link in the HTML files below dir
// whose target page or anchor does not exist.
func deadAnchors(t *testing.T, dir string) []string {
	t.Helper()
	var (
		hrefRe = regexp.MustCompile(`href="([^"]+)"`)
		idRe   = regexp.MustCompile(`id="([^"]+)"`)
	)
	pages := make(map[string]string)
	ids := make(map[string]map[string]bool)
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		pages[path] = string(data)
		ids[path] = make(map[string]bool)
		for _, m := range idRe.FindAllStringSubmatch(string(data), -1) {
			ids[path][m[1]] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", dir, err)
	}

	names := make([]string, 0, len(pages))
	for path := range pages {
		names = append(names, path)
	}
	sort.Strings(names)

	var dead []string
	for _, path := range names {
		for _, m := range hrefRe.FindAllStringSubmatch(pages[path], -1) {
			href := html.UnescapeString(m[1])
			if strings.Contains(href, "://") || strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "javascript:") {
				continue
			}
			i := strings.IndexByte(href, '#')
			if i < 0 {
				continue
			}
			target, frag := href[:i], href[i+1:]
			if j := strings.IndexByte(target, '?'); j >= 0 {
				target = target[:j]
			}
			if target == "" {
				if !ids[path][frag] {
					dead = append(dead, path+" -> "+href)
				}
				continue
			}
			page := filepath.Join(filepath.Dir(path), filepath.FromSlash(target))
			if _, ok := pages[page]; !ok {
				dead = append(dead, path+" -> "+href+" (no such page)")
				continue
			}
			if !ids[page][frag] {
				dead = append(dead, path+" -> "+href+" (no such anchor)")
			}
		}
	}
	return dead
}

// TestExportHTML_FilterPaginatedLinksTargetWrittenPages pins the pagination half
// of L5-03: page files are sliced from the pruned document, so the
// requirement-to-page map must be built from the exported set too. Built from
// the full tree it sends a filtered export to "-p3.html" pages the filtered
// tree never writes.
func TestExportHTML_FilterPaginatedLinksTargetWrittenPages(t *testing.T) {
	root := writeChainedSpec(t, 2500)
	outDir := t.TempDir()

	if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", outDir, "--filter", `id startsWith "BIG-02"`); err != nil {
		t.Fatalf("export html --filter failed: %v", err)
	}

	// The 500 matching requirements fit one page, so no later page exists.
	if _, err := os.Stat(filepath.Join(outDir, "big-requirements-p3.html")); err == nil {
		t.Error("page 3 must not be written for the filtered document")
	}
	if dead := deadAnchors(t, outDir); len(dead) > 0 {
		t.Errorf("filtered export links into pages it never wrote:\n%s", strings.Join(dead, "\n"))
	}
}

// writeChainedSpec writes one document of n requirements, each of the last 499
// tracing its predecessor, so a filtered slice still renders cross-page links.
func writeChainedSpec(t *testing.T, n int) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "big/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: big\n")
	var b strings.Builder
	b.WriteString("# Big\n\n")
	for i := range n {
		trace := ""
		if i > 2000 {
			trace = fmt.Sprintf("trace: [big/BIG-%05d]\n", i-1)
		}
		b.WriteString(mdReq(fmt.Sprintf("BIG-%05d", i), "Requirement", "status: approved\n"+trace))
	}
	writeFile(t, root, "big/big.md", b.String())
	return root
}

// nonJSONSchema declares a float attribute a YAML document can set to a
// non-finite value (.nan/.inf), which the page model JSON cannot encode.
const nonJSONSchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
type: object
properties:
  ratio:
    type: number
x-reqmd:
  document-id: a
`

// TestExportHTML_NonJSONAttrLeavesNoFile: a page whose model cannot encode fails
// the export and leaves no truncated page behind.
func TestExportHTML_NonJSONAttrLeavesNoFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a/schema.yaml", nonJSONSchema)
	writeFile(t, root, "a/doc.md", "# A\n\n"+mdReq("R-1", "Ratio", "ratio: .nan\n"))
	outDir := filepath.Join(t.TempDir(), "out")

	_, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", outDir)
	if err == nil {
		t.Fatal("export html accepted a non-JSON attribute value")
	}
	if !strings.Contains(err.Error(), "encoding the page model") {
		t.Errorf("error = %v, want the page-model encoding failure", err)
	}
	if _, statErr := os.Stat(filepath.Join(outDir, "a-requirements.html")); !os.IsNotExist(statErr) {
		t.Fatalf("failed export left a page on disk (stat err = %v)", statErr)
	}
}

// searchIndexSchema declares the nested attribute and the imported-proxy flag
// the search-index tests project.
const searchIndexSchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Search Index Requirements"
type: object
properties:
  safety:
    type: object
    properties:
      asil:
        type: string
  verify:
    type: string
    enum: [Test, Review]
  x-reqmd.imported:
    type: boolean
additionalProperties: false
`

// writeSearchIndexSpec writes two documents under their own directories: a
// nested attribute, a draft, a title containing a closing script sequence, a
// measure with a verdict, and an imported proxy that must never be indexed.
func writeSearchIndexSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sys/schema.yaml", searchIndexSchema+"x-reqmd:\n  document-id: sys\n  level: system\n")
	writeFile(t, root, "sys/sys.md", "# System Requirements\n\n"+
		mdReq("SYS-001", "Platform temperature </script> probe", "status: approved\nsafety:\n  asil: D\n")+
		mdReq("SYS-002", "Draft telemetry", "status: draft\n"))
	writeFile(t, root, "sw/schema.yaml", searchIndexSchema+"x-reqmd:\n  document-id: sw\n  level: software\n  upstream:\n    sources:\n      - ../sys/\n")
	writeFile(t, root, "sw/sw.md", "# Software Requirements\n\n"+
		mdReq("SW-001", "Temperature client", "status: approved\ntrace: [sys/SYS-001]\n")+
		mdReq("SW-002", "Sensor measure", "status: approved\nverify: Test\ntrace: [sys/SYS-001]\n")+
		mdReq("IMP-001", "Imported proxy", "x-reqmd.imported: true\ntrace: [sys/SYS-001]\n"))
	return root
}

// snapshotOutput reads every page and index file an export wrote, keyed by its
// slash-separated path below dir.
func snapshotOutput(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	files := make(map[string][]byte)
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".html") && !strings.HasSuffix(name, ".js") {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	if err != nil {
		t.Fatalf("snapshotting %s: %v", dir, err)
	}
	return files
}

// assertSameTree fails on the first page or index file that differs between two
// runs of the same export.
func assertSameTree(t *testing.T, first, second map[string][]byte) {
	t.Helper()
	for name, want := range first {
		got, ok := second[name]
		if !ok {
			t.Errorf("%s: missing from the second run", name)
			continue
		}
		if !bytes.Equal(want, got) {
			t.Errorf("%s: %d bytes in the first run, %d in the second", name, len(want), len(got))
		}
	}
	for name := range second {
		if _, ok := first[name]; !ok {
			t.Errorf("%s: written by the second run only", name)
		}
	}
}

// TestSearchRecordsSkipProse pins the export path's prose skip: the compact
// index carries metadata only, so projecting a node whose Body and Rationale
// were cleared must yield the same record fields — and a byte-identical
// search-index.js — as the full projection.
func TestSearchRecordsSkipProse(t *testing.T) {
	node := &model.Node{
		ID:        "SW-001",
		Kind:      model.KindRequirement,
		Title:     "Client `parser`",
		Body:      "The **client** shall [parse](https://example.com) `sys` input.\n\n- one\n- two",
		Rationale: "## Why\n\nBecause *parsing* is \\*hard\\*.",
		Attrs: map[string]any{
			"status":  "approved",
			"variant": []any{"Base", "Premium"},
		},
	}
	d := search.Doc{
		ID:    "sw",
		Title: "Software",
		Level: "software",
		Href:  func(id string) string { return "sw-requirements.html#" + id },
		Verdict: func(string) string {
			return "pass"
		},
	}

	full, ok := search.RecordFrom(d, node)
	if !ok {
		t.Fatal("RecordFrom rejected a plain requirement")
	}
	if full.Body == "" || full.Rationale == "" || full.AttrsText == "" {
		t.Fatalf("full projection lost a prose field: %+v", full)
	}
	got, ok := metadataRecord(d, node)
	if !ok {
		t.Fatal("metadataRecord rejected a plain requirement")
	}

	want := full
	want.Body, want.Rationale = "", ""
	if !reflect.DeepEqual(got, want) {
		t.Errorf("metadata record = %+v, want the full projection minus prose %+v", got, want)
	}
	if !reflect.DeepEqual(node.Attrs["status"], "approved") {
		t.Error("the shallow copy mutated the source node's attrs")
	}

	fullScript, err := search.CompactScript([]search.Record{full})
	if err != nil {
		t.Fatalf("CompactScript(full): %v", err)
	}
	gotScript, err := search.CompactScript([]search.Record{got})
	if err != nil {
		t.Fatalf("CompactScript(metadata): %v", err)
	}
	if !bytes.Equal(fullScript, gotScript) {
		t.Errorf("skipping prose changed the index payload:\nfull %s\nskipped %s", fullScript, gotScript)
	}
	for _, want := range []string{
		`"id":"SW-001"`,
		`"t":"Client ` + "`parser`" + `"`,
		`"d":"sw"`,
		`"dt":"Software"`,
		`"l":"software"`,
		`"s":"approved"`,
		`"v":"pass"`,
		`"a":["variant=Base","variant=Premium"]`,
		`"h":"sw-requirements.html#SW-001"`,
	} {
		if !strings.Contains(string(gotScript), want) {
			t.Errorf("search-index.js missing %q: %s", want, gotScript)
		}
	}
	for _, unwanted := range []string{`"body"`, `"rationale"`, `"attstext"`, "example.com", "shall"} {
		if strings.Contains(string(gotScript), unwanted) {
			t.Errorf("search-index.js carries %q", unwanted)
		}
	}
}

// TestExportHTMLSearchIndexDeterminism pins the emitted cross-document index:
// one file at the export root, byte identical across runs in both layouts,
// carrying metadata only, and referenced page-relative by every page.
func TestExportHTMLSearchIndexDeterminism(t *testing.T) {
	root := writeSearchIndexSpec(t)
	results := writeManualResult(t, "SW-002", "pass")
	export := func(dir string) {
		t.Helper()
		if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", dir, "--results", results); err != nil {
			t.Fatalf("export html failed: %v", err)
		}
	}

	t.Run("flat", func(t *testing.T) {
		outA, outB := t.TempDir(), t.TempDir()
		export(outA)
		export(outB)
		first, second := snapshotOutput(t, outA), snapshotOutput(t, outB)
		assertSameTree(t, first, second)

		script, ok := first["search-index.js"]
		if !ok {
			t.Fatalf("no search-index.js at the export root, wrote %v", keysOf(first))
		}
		info, err := os.Stat(filepath.Join(outA, "search-index.js"))
		if err != nil {
			t.Fatalf("stat search index: %v", err)
		}
		if perm := info.Mode().Perm(); perm&0o111 != 0 || perm&0o400 == 0 {
			t.Errorf("search-index.js mode = %o, want a readable, non-executable file", perm)
		}
		assertSearchIndexScript(t, string(script))
		for _, want := range []string{
			`"id":"SYS-001"`,
			`"d":"sys"`,
			`"dt":"System Requirements"`,
			`"l":"system"`,
			`"s":"approved"`,
			`"a":["safety.asil=D"]`,
			`"h":"sys-requirements.html#SYS-001"`,
			`"v":"pass"`,
			`"v":"none"`,
			`"s":"draft"`,
		} {
			if !strings.Contains(string(script), want) {
				t.Errorf("search-index.js missing %q", want)
			}
		}
		assertIndexOmissions(t, first, string(script))

		for name, data := range first {
			if strings.HasSuffix(name, ".html") && !strings.Contains(string(data), `src="search-index.js"`) {
				t.Errorf("%s does not load the search index", name)
			}
		}
	})

	t.Run("nested", func(t *testing.T) {
		// Without -o each document page lives inside its own directory, so the
		// same root is exported twice and the written tree is compared.
		exported := func() map[string][]byte {
			if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "--results", results); err != nil {
				t.Fatalf("export html failed: %v", err)
			}
			return snapshotOutput(t, root)
		}
		first := exported()
		assertSameTree(t, first, exported())

		script, ok := first["search-index.js"]
		if !ok {
			t.Fatalf("search-index.js is not at the export root, wrote %v", keysOf(first))
		}
		if _, nested := first["sys/search-index.js"]; nested {
			t.Error("a per-document search index must not be written")
		}
		if !strings.Contains(string(script), `"h":"sys/sys-requirements.html#SYS-001"`) {
			t.Error("an index href must be relative to index.html")
		}
		page, ok := first["sys/sys-requirements.html"]
		if !ok {
			t.Fatalf("no nested document page, wrote %v", keysOf(first))
		}
		if !strings.Contains(string(page), `<script src="../search-index.js" defer></script>`) {
			t.Error("a nested page must load the index one level up")
		}
		if !strings.Contains(string(first["index.html"]), `<script src="search-index.js" defer></script>`) {
			t.Error("the project home must load the index beside it")
		}
		assertIndexOmissions(t, first, string(script))
	})
}

// assertSearchIndexScript pins the framing CompactScript guarantees: a window
// assignment, a trailing semicolon and newline, and no HTML break-out.
func assertSearchIndexScript(t *testing.T, script string) {
	t.Helper()
	if !strings.HasPrefix(script, "window.__REQMD_SEARCH_INDEX__=") {
		t.Errorf("script does not start with the window assignment: %.60q", script)
	}
	if !strings.HasSuffix(script, ";\n") {
		t.Errorf("script does not end with a semicolon and newline: %.60q", script[max(0, len(script)-60):])
	}
	// A requirement title may contain a closing script sequence; encoding it as
	// JSON escapes every angle bracket, so no title can terminate a script tag.
	if strings.ContainsAny(script, "<>") {
		t.Error("an angle bracket survived into the payload unescaped")
	}
}

// assertIndexOmissions pins what the compact index leaves out: prose fields,
// imported proxies, and inline payload markup on any page.
func assertIndexOmissions(t *testing.T, files map[string][]byte, script string) {
	t.Helper()
	for _, key := range []string{`"body"`, `"rationale"`, `"attstext"`} {
		if strings.Contains(script, key) {
			t.Errorf("search-index.js carries the %s key", key)
		}
	}
	if strings.Contains(script, "IMP-001") {
		t.Error("an imported proxy must not be indexed")
	}
	for name, data := range files {
		if strings.HasSuffix(name, ".html") {
			if strings.Contains(string(data), `type="module"`) {
				t.Errorf("%s uses an ES module, which file:// blocks", name)
			}
			if strings.Contains(string(data), `id="project-reqs"`) {
				t.Errorf("%s still embeds the inline search payload", name)
			}
		}
	}
}

// writeURLSyntaxSpec writes a tree whose document directory leaf names carry
// URL syntax ("a#b", "a?x=1", "a%b", "a&b"), each tracing upstream to a clean
// sys/ document so the export has cross-document links, chain cards and queue
// items.
func writeURLSyntaxSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sys\n")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-001", "Platform", "status: approved\nvariant: [Base]\n"))
	for i, dir := range []string{"a#b", "a?x=1", "a%b", "a&b"} {
		writeFile(t, root, filepath.Join(dir, "schema.yaml"),
			variantSchema+fmt.Sprintf("\nx-reqmd:\n  document-id: doc%d\n  upstream:\n    sources:\n      - ../sys/\n", i))
		writeFile(t, root, filepath.Join(dir, "doc.md"), "# Doc\n\n"+
			mdReq(fmt.Sprintf("D%d-001", i), "Traced client", "status: approved\nvariant: [Base]\ntrace: [sys/SYS-001]\n"))
	}
	return root
}

// hrefAttrRe matches the href and data-href attributes an export emits.
var hrefAttrRe = regexp.MustCompile(`(?:href|data-href)="([^"]*)"`)

// TestExportHTMLHrefsResolve walks every href an export emitted — in the
// project home, in each document page (chain cards, pager, trace links) and in
// search-index.js — decodes it and stats the file it resolves to. A page name
// the browser would split on its own URL syntax is caught here as the 404 it
// causes, in both output layouts.
func TestExportHTMLHrefsResolve(t *testing.T) {
	for _, layout := range []string{"flat", "in-place"} {
		t.Run(layout, func(t *testing.T) {
			root := writeURLSyntaxSpec(t)
			args := []string{"export", "html", root}
			outDir := root
			if layout == "flat" {
				outDir = t.TempDir()
				args = append(args, "-o", outDir)
			}
			if _, err := runCmd(t, NewRootCmd(""), args...); err != nil {
				t.Fatalf("export html: %v", err)
			}
			assertExportHrefsResolve(t, outDir)
		})
	}
}

// assertExportHrefsResolve stats the target of every href in every page of an
// exported tree, and of every record in its offline search index.
func assertExportHrefsResolve(t *testing.T, dir string) {
	t.Helper()
	pages := 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return err
		}
		pages++
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range hrefAttrRe.FindAllStringSubmatch(string(src), -1) {
			assertHrefTarget(t, path, m[1])
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking the export: %v", err)
	}
	if pages == 0 {
		t.Fatalf("no pages under %s", dir)
	}

	// The offline index carries one href per requirement, relative to index.html.
	script, err := os.ReadFile(filepath.Join(dir, "search-index.js"))
	if err != nil {
		t.Fatalf("reading search-index.js: %v", err)
	}
	payload := strings.TrimSuffix(strings.TrimPrefix(string(script), "window.__REQMD_SEARCH_INDEX__="), ";\n")
	var records []struct {
		Href string `json:"h"`
	}
	if err := json.Unmarshal([]byte(payload), &records); err != nil {
		t.Fatalf("decoding search-index.js: %v", err)
	}
	if len(records) == 0 {
		t.Error("search-index.js carries no href to check")
	}
	for _, rec := range records {
		assertHrefTarget(t, filepath.Join(dir, "index.html"), rec.Href)
	}
}

// assertHrefTarget decodes one href relative to the page that emitted it and
// stats the file it names. Links to another origin, mail links, data URIs and
// same-page fragments are not this export's files.
func assertHrefTarget(t *testing.T, page, href string) {
	t.Helper()
	href = html.UnescapeString(href) // the attribute value the browser reads
	switch {
	case href == "", strings.HasPrefix(href, "#"), strings.HasPrefix(href, "data:"),
		strings.HasPrefix(href, "mailto:"), strings.Contains(href, "://"):
		return
	}
	path, _, _ := strings.Cut(href, "#") // drop the anchor
	path, _, _ = strings.Cut(path, "?")  // drop the page query
	if path == "" {
		return
	}
	decoded, err := url.PathUnescape(path)
	if err != nil {
		t.Errorf("%s: href %q is not a decodable path: %v", page, href, err)
		return
	}
	target := filepath.Join(filepath.Dir(page), filepath.FromSlash(decoded))
	if _, err := os.Stat(target); err != nil {
		t.Errorf("%s: href %q resolves to %s: %v", page, href, target, err)
	}
}

// TestExportHTMLRejectsDirectoryConflict pins the pre-flight: a document
// directory named index.html/ (or search-index.js/) cannot also be the file the
// export writes beside it, so the export fails before writing anything instead
// of leaving pages without an index behind.
func TestExportHTMLRejectsDirectoryConflict(t *testing.T) {
	for _, dir := range []string{"index.html", "search-index.js"} {
		t.Run(dir, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, filepath.Join(dir, "schema.yaml"), variantSchema+"\nx-reqmd:\n  document-id: doc\n")
			writeFile(t, root, filepath.Join(dir, "doc.md"), "# Doc\n\n"+mdReq("DOC-001", "Requirement", "status: approved\nvariant: [Base]\n"))

			_, err := runCmd(t, NewRootCmd(""), "export", "html", root)
			if err == nil {
				t.Fatalf("a document directory named %s/ must fail the export", dir)
			}
			if !strings.Contains(err.Error(), filepath.Join(root, dir)) {
				t.Errorf("error %q must name the conflicting path", err)
			}
			if _, err := os.Stat(filepath.Join(root, dir, dir+"-requirements.html")); err == nil {
				t.Error("a page was written before the conflict was reported")
			}
			for _, name := range []string{"index.html", "search-index.js"} {
				if fi, err := os.Stat(filepath.Join(root, name)); err == nil && !fi.IsDir() {
					t.Errorf("%s was written before the conflict was reported", name)
				}
			}
		})
	}
}
