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
	"github.com/dVoo/reqmd/internal/search"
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
			return runExportHTML(args[0], res, outputDir, flags.filterExpr != "")
		},
	}

	cmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory for HTML files")
	flags.register(cmd,
		"Filter requirements using an expr-lang expression. Only matching requirements are exported.",
		"Renders verdict badges on measure cards.")
	return cmd
}

// runExportHTML writes one page per document plus the project home.
func runExportHTML(root string, res *spec.Result, outputDir string, filtered bool) error {
	// Fill the graph's dense query state once, serially, before the page
	// workers start: every later query is then a read.
	res.Graph.Prewarm()
	rctx, err := exporter.NewRenderContext(res.Docs, root)
	if err != nil {
		return fmt.Errorf("building render context: %w", err)
	}
	rctx.LoadTraceGraph(res.Graph)
	rctx.SetFiltered(filtered)
	if outputDir != "" {
		if err := os.MkdirAll(outputDir, outputDirPerm); err != nil {
			return fmt.Errorf("creating output directory: %w", err)
		}
	}

	out := newHTMLOutput(root, res.Docs, res.ExportDocs, outputDir, filtered)
	if err := out.preflightOutputs(); err != nil {
		return err
	}
	if err := out.writeDocumentPages(res.Graph, rctx); err != nil {
		return err
	}
	if err := out.writeSearchIndex(res.Graph); err != nil {
		return err
	}
	return out.writeProjectIndex(res.Graph)
}

// htmlOutput resolves output paths once for a document set and writes the
// document pages and the project home.
type htmlOutput struct {
	outPathFor      func(string) string
	outPathByDocDir map[string]string
	reqOut          map[string]string
	indexPath       string
	docs            []model.Document
	exportDocs      []model.Document
	root            string
	outputDir       string
	hooks           exporter.RenderHooks
}

// newHTMLOutput computes the output layout: flat files in outputDir when set,
// otherwise one page inside each document directory. Page names come from
// exporter.OutputPaths, which keeps the plain leaf-based name unless leaf names
// collide, and from exporter.DocumentPages, which maps each requirement to the
// page file that holds it. Both the names and the requirement map are built from
// the exported document set, so a page that is not written never gets an href.
func newHTMLOutput(root string, docs, exportDocs []model.Document, outputDir string, filtered bool) *htmlOutput {
	hooks := exporter.RenderHooks{
		// The page's own href, from the file name the export writes.
		PageURL: func(slug string, page int) string {
			return exporter.PageHref(exporter.PageOutputPath(slug, page))
		},
		Filtered: filtered,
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
		docs:            docs,
		exportDocs:      exportDocs,
		root:            root,
		outputDir:       outputDir,
		indexPath:       indexPath,
		hooks:           hooks,
		outPathFor:      outPathFor,
		outPathByDocDir: make(map[string]string, len(exportDocs)),
		reqOut:          make(map[string]string),
	}
	for _, d := range exportDocs {
		page1 := outPathFor(d.Path)
		// Chain cards resolve on the document's full directory path: a leaf name
		// is not unique (a/sys and b/sys), so it would send every card for a
		// colliding leaf to the last document written under that name.
		o.outPathByDocDir[d.Path] = page1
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
		return exporter.PageHref(filepath.ToSlash(rel)) + "#" + id
	}
}

// preflightOutputs rejects a layout that cannot be written whole: two pages
// claiming one path, or a planned file whose path is already a directory (a
// document directory named "index.html" or "search-index.js" taken for the
// file the export writes beside it). It runs before the first byte, so a
// conflicting layout fails without leaving a partial export behind.
func (o *htmlOutput) preflightOutputs() error {
	owner := make(map[string]string, len(o.exportDocs)+2)
	claim := func(path, writer string) error {
		if prev, ok := owner[path]; ok {
			return fmt.Errorf("cannot write %s: both %s and %s resolve to it", path, prev, writer)
		}
		owner[path] = writer
		if fi, err := os.Stat(path); err != nil || !fi.IsDir() {
			return nil
		}
		for _, d := range o.exportDocs {
			if d.Path == path {
				return fmt.Errorf("cannot write %s for %s: it is the document directory %s", path, writer, d.Path)
			}
		}
		return fmt.Errorf("cannot write %s for %s: it is a directory", path, writer)
	}
	for _, d := range o.exportDocs {
		page1 := o.outPathFor(d.Path)
		for p := 1; p <= exporter.DocPageCount(d, o.hooks); p++ {
			if err := claim(pagePath(page1, p), "document "+d.Path); err != nil {
				return err
			}
		}
	}
	if err := claim(o.indexPath, "the project home"); err != nil {
		return err
	}
	return claim(filepath.Join(filepath.Dir(o.indexPath), searchIndexFile), "the search index")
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
	exporter.ResolveChainOutputs(&chain, func(docDir string) string {
		return o.outPathByDocDir[docDir]
	})
	exporter.RelativizeChainGraph(&chain, filepath.Dir(page1))

	for p := 1; p <= pages; p++ {
		outPath := pagePath(page1, p)
		docIdx, ok := exporter.DocIndexByPath(g, doc.Path)
		searchDocID := ""
		if ok {
			searchDocID = o.docID(g.DocSummary(docIdx), doc)
		}
		err := writeOutputFile(outPath, outputFilePerm, func(w io.Writer) error {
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
				SearchDocID: searchDocID,
			})
		})
		if err != nil {
			return outPaths[:p-1], err
		}
		outPaths[p-1] = outPath
	}
	return outPaths, nil
}

// searchIndexFile is the one file an export writes for cross-document search.
// It sits beside index.html, so a page reaches it through its root prefix.
const searchIndexFile = "search-index.js"

// outputFilePerm is the mode of every file an export writes.
const outputFilePerm = 0o644

// writeSearchIndex writes the compact cross-document index once per export.
// The records carry metadata only, so the index stays a fraction of the pages
// and the whole tree is searchable from file:// with no server.
func (o *htmlOutput) writeSearchIndex(g graph.QueryGraph) error {
	path := filepath.Join(filepath.Dir(o.indexPath), searchIndexFile)
	err := writeOutputFile(path, outputFilePerm, func(w io.Writer) error {
		script, err := search.CompactScript(o.searchRecords(g))
		if err != nil {
			return err
		}
		_, err = w.Write(script)
		return err
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Wrote %s\n", path)
	return nil
}

// searchRecords projects the exported requirements into the flat records the
// offline index carries. Hrefs are relative to index.html — the export root —
// because the client prepends the current page's root prefix; an ID without an
// output page is not indexed, so no hit can link to a page the export never
// wrote.
func (o *htmlOutput) searchRecords(g graph.QueryGraph) []search.Record {
	var recs []search.Record
	for _, doc := range o.exportDocs {
		docIdx, ok := exporter.DocIndexByPath(g, doc.Path)
		if !ok {
			continue
		}
		d := o.searchDoc(g, docIdx, doc)
		var walk func(nodes []*model.Node)
		walk = func(nodes []*model.Node) {
			for _, n := range nodes {
				if _, ok := o.reqOut[n.ID]; ok {
					if rec, ok := metadataRecord(d, n); ok {
						recs = append(recs, rec)
					}
				}
				walk(n.Children)
			}
		}
		walk(doc.Nodes)
	}
	return recs
}

// metadataRecord projects n for the offline index. The compact script keeps
// only identity, document, status, verdict, attribute tags and href, so the
// Markdown stripping RecordFrom does for Body and Rationale is work the export
// throws away — tens of MB of it on a large tree. A shallow copy with both
// prose fields cleared yields the same record at none of that cost (every
// other field is read from n, which the copy shares).
func metadataRecord(d search.Doc, n *model.Node) (search.Record, bool) {
	metadata := *n
	metadata.Body, metadata.Rationale = "", ""
	return search.RecordFrom(d, &metadata)
}

// searchDoc is the document context the requirements of one document project
// into: its identity comes from the graph summary, its title from the renderer,
// its verdict from the graph, and its href from the requirement-output map.
func (o *htmlOutput) searchDoc(g graph.QueryGraph, docIdx uint32, doc model.Document) search.Doc {
	summary := g.DocSummary(docIdx)
	title := exporter.DocDisplayTitle(doc)
	if title == "" {
		title = filepath.Base(doc.Path)
	}
	return search.Doc{
		ID:    o.docID(summary, doc),
		Title: title,
		Type:  summary.Type,
		Href:  o.hrefForIndex,
		// The graph spells "no verdict" empty; the record spells it "none".
		Verdict: func(reqID string) string {
			idx, ok := g.LookupID(reqID)
			if !ok {
				return ""
			}
			return g.VerificationState(idx).String()
		},
	}
}

// docID names a document in the index: its x-reqmd document-id, else its path
// relative to the exported root.
func (o *htmlOutput) docID(summary graph.DocSummary, doc model.Document) string {
	if summary.DocumentID != "" {
		return summary.DocumentID
	}
	rel, err := filepath.Rel(o.root, doc.Path)
	if err != nil || rel == "." {
		return filepath.Base(doc.Path)
	}
	return filepath.ToSlash(rel)
}

// hrefForIndex is a requirement's href relative to index.html, anchored at its
// ID. An ID outside the requirement-output map has no page and no href.
func (o *htmlOutput) hrefForIndex(id string) string {
	target, ok := o.reqOut[id]
	if !ok {
		return ""
	}
	rel, err := filepath.Rel(filepath.Dir(o.indexPath), target)
	if err != nil {
		return ""
	}
	return exporter.PageHref(filepath.ToSlash(rel)) + "#" + id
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
	if err := writeOutputFile(o.indexPath, outputFilePerm, project.Export); err != nil {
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
	return exporter.PageHref(filepath.ToSlash(rel))
}

// writeOutputFile creates path with perm, runs write, and removes the file
// again when the write or the close fails, so a failed export ships no
// truncated page or half-written index.
func writeOutputFile(path string, perm os.FileMode, write func(io.Writer) error) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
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
