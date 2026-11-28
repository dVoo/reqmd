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

// TestExportHTML_SingleFileOptOut covers the archival opt-out: --single-file
// keeps one page per document and the inline search payload.
func TestExportHTML_SingleFileOptOut(t *testing.T) {
	root := writeBigSpec(t, 25_001)
	outDir := t.TempDir()

	if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", outDir, "--single-file"); err != nil {
		t.Fatalf("export html --single-file failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "big-requirements.html")); err != nil {
		t.Fatalf("single page: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "big-requirements-p2.html")); err == nil {
		t.Error("--single-file must not paginate")
	}
	index, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil {
		t.Fatalf("reading index: %v", err)
	}
	if !strings.Contains(string(index), `id="project-reqs"`) {
		t.Error("--single-file keeps the inline search payload")
	}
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
