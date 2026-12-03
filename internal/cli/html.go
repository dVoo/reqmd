package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/dVoo/reqmd/internal/exporter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/spec"

	"github.com/spf13/cobra"
)

func newHTMLCmd() *cobra.Command {
	var (
		outputDir string
		flags     specFlags
	)

	cmd := &cobra.Command{
		Use:   "html <dir>",
		Short: "Export requirements to HTML format with trace links",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s := newSession(cmd, false)
			res, err := s.load(args[0], flags, parser.ParseOptions{})
			if err != nil {
				return err
			}
			return runExportHTML(args[0], res, outputDir)
		},
	}

	cmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory for HTML files")
	flags.register(cmd,
		"Filter requirements using an expr-lang expression. Only matching requirements are exported.",
		"Renders verdict badges on measure cards.")
	return cmd
}

// runExportHTML writes one page per document plus the project home.
func runExportHTML(root string, res *spec.Result, outputDir string) error {
	// Fill the graph's dense query state once, serially, before the page
	// workers start: every later query is then a read.
	res.Graph.Prewarm()
	rctx, err := exporter.NewRenderContext(res.Docs, root)
	if err != nil {
		return fmt.Errorf("building render context: %w", err)
	}
	if outputDir != "" {
		if err := os.MkdirAll(outputDir, outputDirPerm); err != nil {
			return fmt.Errorf("creating output directory: %w", err)
		}
	}

	out := newHTMLOutput(root, res.Docs, res.ExportDocs, outputDir)
	if err := out.writeDocumentPages(res.Graph, rctx); err != nil {
		return err
	}
	return out.writeProjectIndex(res.Graph)
}

// htmlOutput resolves output paths once for a document set and writes the
// document pages and the project home.
type htmlOutput struct {
	outPathFor   func(string) string
	outPathByDir map[string]string
	reqOut       map[string]string
	indexPath    string
	docs         []model.Document
	exportDocs   []model.Document
	root         string
	outputDir    string
	hooks        exporter.RenderHooks
}

// newHTMLOutput computes the output layout: flat files in outputDir when set,
// otherwise one page inside each document directory. Page names come from
// exporter.OutputPaths, which keeps the plain leaf-based name unless leaf names
// collide, and from exporter.DocumentPages, which maps each requirement to the
// page file that holds it. Both the names and the requirement map are built from
// the exported document set, so a page that is not written never gets an href.
func newHTMLOutput(root string, docs, exportDocs []model.Document, outputDir string) *htmlOutput {
	hooks := exporter.RenderHooks{
		PageURL: exporter.PageOutputPath,
	}
	names := exporter.OutputPaths(exportDocs)
	outPathFor := func(docPath string) string {
		if outputDir != "" {
			return filepath.Join(outputDir, names[docPath])
		}
		return filepath.Join(docPath, names[docPath])
	}
	indexPath := filepath.Join(root, "index.html")
	if outputDir != "" {
		indexPath = filepath.Join(outputDir, "index.html")
	}
	o := &htmlOutput{
		docs:         docs,
		exportDocs:   exportDocs,
		root:         root,
		outputDir:    outputDir,
		indexPath:    indexPath,
		hooks:        hooks,
		outPathFor:   outPathFor,
		outPathByDir: make(map[string]string, len(exportDocs)),
		reqOut:       make(map[string]string),
	}
	for _, d := range exportDocs {
		page1 := outPathFor(d.Path)
		// Chain links resolve by directory name; keep it as a fallback for the
		// flat layout and let the full path win in the per-directory layout.
		o.outPathByDir[filepath.Base(d.Path)] = page1
		o.outPathByDir[d.Path] = page1
		pages := exporter.DocumentPages(d, hooks)
		for p, ids := range pages {
			outPath := pagePath(page1, p+1)
			for _, id := range ids {
				o.reqOut[id] = outPath
			}
		}
	}
	return o
}

// pagePath is the output path of page p (1-based) of a document whose first
// page is page1. Page 1 keeps the document's own file name, so a document
// below the pagination threshold is written to exactly the path it always was.
func pagePath(page1 string, p int) string {
	if p <= 1 {
		return page1
	}
	return filepath.Join(filepath.Dir(page1), exporter.PageOutputPath(exporter.DocSlug(page1), p))
}

// resolveFor maps a requirement ID to an href relative to current's
// directory, so trace links work in both output layouts.
func (o *htmlOutput) resolveFor(current string) func(string) string {
	return func(id string) string {
		target, ok := o.reqOut[id]
		if !ok || target == current {
			return "#" + id
		}
		rel, err := filepath.Rel(filepath.Dir(current), target)
		if err != nil {
			return "#" + id
		}
		return filepath.ToSlash(rel) + "#" + id
	}
}

// writeDocumentPages renders every exported document page, one worker per CPU
// when there is more than one document. All of the expensive work (render data,
// page model, body Markdown, the embedded view model JSON) is per document,
// while the graph, render context, boundaries and output maps are read-only
// after construction, so they are shared.
func (o *htmlOutput) writeDocumentPages(g graph.QueryGraph, rctx *exporter.RenderContext) error {
	boundaries := model.ComputeDocBoundaries(o.docs)
	n := len(o.exportDocs)
	paths := make([][]string, n)
	errs := make([]error, n)

	render := func(from, step int) {
		for i := from; i < n; i += step {
			doc := o.exportDocs[i]
			paths[i], errs[i] = o.writeDocumentPage(g, doc, boundaries[doc.Path], rctx)
		}
	}

	workers := 1
	if n > 1 {
		workers = min(runtime.NumCPU(), n)
	}
	if workers == 1 {
		render(0, 1)
	} else {
		var wg sync.WaitGroup
		wg.Add(workers)
		for w := range workers {
			go func(worker int) {
				defer wg.Done()
				render(worker, workers)
			}(w)
		}
		wg.Wait()
	}

	// Errors and "Wrote" lines stay in document order regardless of the order
	// the workers finished in. A failed page is reported last, so every page
	// that did get written is still accounted for.
	var firstErr error
	for i := range n {
		if errs[i] != nil {
			if firstErr == nil {
				firstErr = errs[i]
			}
			continue
		}
		for _, p := range paths[i] {
			fmt.Fprintf(os.Stderr, "Wrote %s\n", p)
		}
	}
	return firstErr
}

// writeDocumentPage renders one document, one file per page, wiring its
// boundary badge, document chain, and per-page trace link resolver. It returns
// the output paths in page order so the caller can report them in document
// order.
func (o *htmlOutput) writeDocumentPage(g graph.QueryGraph, doc model.Document, boundary model.DocBoundary, rctx *exporter.RenderContext) ([]string, error) {
	page1 := o.outPathFor(doc.Path)
	slug := exporter.DocSlug(page1)
	pages := exporter.DocPageCount(doc, o.hooks)
	outPaths := make([]string, pages)

	chain := rctx.BuildChainGraph(doc)
	exporter.ResolveChainOutputs(&chain, func(dirName string) string {
		return o.outPathByDir[dirName]
	})
	exporter.RelativizeChainGraph(&chain, filepath.Dir(page1))

	for p := 1; p <= pages; p++ {
		outPath := pagePath(page1, p)
		err := writeHTMLFile(outPath, func(w io.Writer) error {
			return exporter.RenderDocPage(w, exporter.DocPageSpec{
				Graph:       g,
				Doc:         doc,
				Properties:  doc.Properties,
				Boundary:    boundary,
				Chain:       chain,
				ResolveLink: o.resolveFor(outPath),
				IndexHref:   indexHrefFor(outPath, o.indexPath),
				Slug:        slug,
				Page:        p,
				Hooks:       o.hooks,
			})
		})
		if err != nil {
			return outPaths[:p-1], err
		}
		outPaths[p-1] = outPath
	}
	return outPaths, nil
}

// writeProjectIndex writes the project home page.
func (o *htmlOutput) writeProjectIndex(g graph.QueryGraph) error {
	hrefFor := func(docPath string) string {
		rel, err := filepath.Rel(filepath.Dir(o.indexPath), o.outPathFor(docPath))
		if err != nil {
			return o.outPathFor(docPath)
		}
		return filepath.ToSlash(rel)
	}
	project := exporter.NewProjectIndex(g, o.exportDocs, hrefFor, o.hooks)
	if err := writeHTMLFile(o.indexPath, project.Export); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Wrote %s\n", o.indexPath)
	return nil
}

// indexHrefFor is a page's relative link to the project home. The default
// per-document-directory layout writes the page into a subdirectory, where the
// literal "index.html" names a file the export never writes.
func indexHrefFor(pagePath, indexPath string) string {
	rel, err := filepath.Rel(filepath.Dir(pagePath), indexPath)
	if err != nil {
		return "index.html"
	}
	return filepath.ToSlash(rel)
}

// writeHTMLFile creates path, runs write, and removes the file again when the
// write or the close fails, so a failed export ships no truncated page.
func writeHTMLFile(path string, write func(io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating %s: %w", path, err)
	}
	if err := write(f); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return fmt.Errorf("exporting %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("closing %s: %w", path, err)
	}
	return nil
}
