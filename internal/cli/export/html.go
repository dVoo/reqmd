package export

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/dVoo/reqmd/internal/exporter"
	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/verify"

	"github.com/spf13/cobra"
)

// outputDirPerm keeps output directories readable by the exporting user's
// group, following the CLI's 0750 convention.
const outputDirPerm = 0o750

func newHTMLCmd() *cobra.Command {
	var (
		outputDir     string
		resultsPaths  []string
		filterExpr    string
		relaxedFilter bool
		singleFile    bool
	)

	cmd := &cobra.Command{
		Use:   "html <dir>",
		Short: "Export requirements to HTML format with trace links",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runExportHTML(args[0], outputDir, resultsPaths, filterExpr, relaxedFilter, singleFile)
		},
	}

	cmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory for HTML files")
	cmd.Flags().StringArrayVar(&resultsPaths, "results", nil, "Load ephemeral verification results (CTRF .ctrf.json or manual-results dirs) to render verdict badges on measure cards. Repeatable.")
	cmd.Flags().StringVar(&filterExpr, "filter", "", "Filter requirements using an expr-lang expression. Only matching requirements are exported.")
	cmd.Flags().BoolVar(&relaxedFilter, "relaxed-filter", false, "Allow the filter to reference attributes not declared in any schema.yaml (warn instead of error).")
	cmd.Flags().BoolVar(&singleFile, "single-file", false, "Always write one page per document, even above the pagination threshold (archival output).")
	return cmd
}

// runExportHTML writes one page per document plus the project home.
func runExportHTML(root, outputDir string, resultsPaths []string, filterExpr string, relaxedFilter, singleFile bool) error {
	docs, exportDocs, matchedIDs, err := discoverHTMLDocs(root, filterExpr, relaxedFilter)
	if err != nil {
		return err
	}
	analysis, err := analyzeHTMLGraph(docs, resultsPaths, matchedIDs)
	if err != nil {
		return err
	}
	rctx, err := exporter.NewRenderContext(docs, root)
	if err != nil {
		return fmt.Errorf("building render context: %w", err)
	}
	if outputDir != "" {
		if err := os.MkdirAll(outputDir, outputDirPerm); err != nil {
			return fmt.Errorf("creating output directory: %w", err)
		}
	}

	out := newHTMLOutput(root, docs, exportDocs, outputDir, singleFile)
	if err := out.writeDocumentPages(analysis, rctx); err != nil {
		return err
	}
	return out.writeProjectIndex(analysis)
}

// discoverHTMLDocs parses the tree and, when a filter is active, returns the
// matching requirement IDs for graph scoping plus the pruned export set. The
// graph is still built from the full docs so trace links resolve.
func discoverHTMLDocs(root, filterExpr string, relaxedFilter bool) (docs, exportDocs []model.Document, matchedIDs map[string]struct{}, err error) {
	docs, err = parser.Discover(root, parser.ParseOptions{})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("discovering documents: %w", err)
	}
	exportDocs = docs
	if filterExpr == "" {
		return docs, exportDocs, nil, nil
	}

	f, warnings, ferr := filter.CompileForDocs(docs, filterExpr, relaxedFilter)
	if ferr != nil {
		return nil, nil, nil, fmt.Errorf("compiling filter %q: %w", filterExpr, ferr)
	}
	filter.WriteWarnings(os.Stderr, warnings)
	exportDocs, matchedIDs, err = f.FilterDocsAndIDs(docs)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("applying filter %q: %w", filterExpr, err)
	}
	return docs, exportDocs, matchedIDs, nil
}

// analyzeHTMLGraph builds the trace graph and adapts it into the presentation
// analysis every HTML view renders from. Ephemeral verification results are
// synthesized into pseudo-requirements before the graph is built.
func analyzeHTMLGraph(docs []model.Document, resultsPaths []string, matchedIDs map[string]struct{}) (*exporter.Analysis, error) {
	graphDocs := docs
	if len(resultsPaths) > 0 {
		merged, _, err := verify.LoadMerged(resultsPaths)
		if err != nil {
			return nil, fmt.Errorf("loading results: %w", err)
		}
		graphDocs = append(graphDocs, verify.Synthesize(merged))
	}
	g, err := graph.New(graphDocs, nil)
	if err != nil {
		return nil, fmt.Errorf("building trace graph: %w", err)
	}
	if matchedIDs != nil {
		g.SetFilter(matchedIDs)
	}
	// Fill the graph's dense query state once, serially, before the page
	// workers start: every later query is then a read.
	g.Prewarm()
	return exporter.NewAnalysis(g, exporter.BuildTitleMap(docs)), nil
}

// htmlOutput resolves output paths once for a document set and writes the
// document pages and the project home.
type htmlOutput struct {
	outPathFor   func(string) string
	outPathByDir map[string]string
	reqOut       map[string]string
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
// page file that holds it.
func newHTMLOutput(root string, docs, exportDocs []model.Document, outputDir string, singleFile bool) *htmlOutput {
	hooks := exporter.RenderHooks{
		PageURL:      exporter.PageOutputPath,
		NoPagination: singleFile,
	}
	if singleFile {
		// Archival output is one self-contained file tree with no live
		// endpoint, so it must embed the search payload whatever the project
		// size: a single file whose search box is a note is not archival.
		hooks.SearchThreshold = int(^uint(0) >> 1)
	}
	names := exporter.OutputPaths(docs)
	outPathFor := func(docPath string) string {
		if outputDir != "" {
			return filepath.Join(outputDir, names[docPath])
		}
		return filepath.Join(docPath, names[docPath])
	}
	o := &htmlOutput{
		docs:         docs,
		exportDocs:   exportDocs,
		root:         root,
		outputDir:    outputDir,
		hooks:        hooks,
		outPathFor:   outPathFor,
		outPathByDir: make(map[string]string, len(docs)),
		reqOut:       make(map[string]string),
	}
	for _, d := range docs {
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
// while the analysis, render context, boundaries and output maps are read-only
// after construction, so they are shared. Each worker keeps its own
// exporter.HTML, which carries the per-page state (boundary, document chain,
// link resolver).
func (o *htmlOutput) writeDocumentPages(analysis *exporter.Analysis, rctx *exporter.RenderContext) error {
	boundaries := model.ComputeDocBoundaries(o.docs)
	n := len(o.exportDocs)
	paths := make([][]string, n)
	errs := make([]error, n)

	render := func(from, step int) {
		var exp exporter.HTML
		exp.SetAnalysis(analysis)
		exp.SetHooks(o.hooks)
		for i := from; i < n; i += step {
			doc := o.exportDocs[i]
			paths[i], errs[i] = o.writeDocumentPage(&exp, doc, boundaries[doc.Path], rctx)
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
func (o *htmlOutput) writeDocumentPage(exp *exporter.HTML, doc model.Document, boundary model.DocBoundary, rctx *exporter.RenderContext) ([]string, error) {
	page1 := o.outPathFor(doc.Path)
	slug := exporter.DocSlug(page1)
	pages := exporter.DocPageCount(doc, o.hooks)
	outPaths := make([]string, pages)

	exp.SetBoundary(boundary)
	chain := rctx.BuildChainGraph(doc)
	exporter.ResolveChainOutputs(&chain, func(dirName string) string {
		return o.outPathByDir[dirName]
	})
	exporter.RelativizeChainGraph(&chain, filepath.Dir(page1))
	exp.SetDocChainGraph(chain)

	for p := 1; p <= pages; p++ {
		outPath := pagePath(page1, p)
		exp.SetResolveLink(o.resolveFor(outPath))
		err := writeHTMLFile(outPath, func(w io.Writer) error {
			return exp.ExportPage(w, doc, doc.Properties, slug, p)
		})
		if err != nil {
			return outPaths[:p-1], err
		}
		outPaths[p-1] = outPath
	}
	return outPaths, nil
}

// writeProjectIndex writes the project home page.
func (o *htmlOutput) writeProjectIndex(analysis *exporter.Analysis) error {
	indexPath := filepath.Join(o.root, "index.html")
	if o.outputDir != "" {
		indexPath = filepath.Join(o.outputDir, "index.html")
	}
	hrefFor := func(docPath string) string {
		rel, err := filepath.Rel(filepath.Dir(indexPath), o.outPathFor(docPath))
		if err != nil {
			return o.outPathFor(docPath)
		}
		return filepath.ToSlash(rel)
	}
	project := exporter.NewProjectIndex(o.exportDocs, analysis, exporter.BuildTitleMap(o.docs), hrefFor)
	project.SetHooks(o.hooks)
	if err := writeHTMLFile(indexPath, project.Export); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Wrote %s\n", indexPath)
	return nil
}

// writeHTMLFile creates path, runs write, and reports both the write and close
// error so a truncated export is never reported as written.
func writeHTMLFile(path string, write func(io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating %s: %w", path, err)
	}
	writeErr := write(f)
	closeErr := f.Close()
	if writeErr != nil {
		return fmt.Errorf("exporting %s: %w", path, writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("closing %s: %w", path, closeErr)
	}
	return nil
}
