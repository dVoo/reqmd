package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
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

// TestExportHTML_PaginatesAboveThreshold covers the frozen carve-out: above
// 25,000 requirements a document exports as 1,000-requirement pages with
// document navigation, and the project home stops embedding the global search
// index.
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
	if strings.Contains(string(index), `id="project-reqs"`) {
		t.Error("the search index must not be embedded above 25,000 requirements")
	}
	if !strings.Contains(string(index), "not embedded in this export") {
		t.Error("the project home must explain the missing search index")
	}
	t.Logf("index.html %d bytes, doc page %d bytes", len(index), len(page2))
}

// TestExportHTML_CollidingLeafNames covers collision-triggered output paths:
// documents sharing a leaf directory name disambiguate with parent segments,
// while unique leaf names keep the plain name.
func TestExportHTML_CollidingLeafNames(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a/sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: a-sys\n")
	writeFile(t, root, "a/sys/sys.md", "# A System\n\n"+mdReq("A-SYS-001", "Platform", "status: approved\nvariant: [Base]\n"))
	writeFile(t, root, "b/sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: b-sys\n  upstream:\n    sources:\n      - ../../a/sys/\n")
	writeFile(t, root, "b/sys/sys.md", "# B System\n\n"+mdReq("B-SYS-001", "Client", "status: approved\nvariant: [Base]\ntrace: [a-sys/A-SYS-001]\n"))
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
