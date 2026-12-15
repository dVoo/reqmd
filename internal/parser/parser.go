// Package parser discovers reqmd document directories, parses the
// Markdown content tree (requirements, containers, and info items), and
// loads document trees from git tags.
package parser

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/schema"

	meta "github.com/yuin/goldmark-meta/v2"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/text"
	util "github.com/yuin/goldmark/v2/util"

	"gopkg.in/yaml.v3"
)

const attrFenceInfo = "reqmd"

// attrFenceInfoAlt is the opt-in fence variant: the leading `yaml` gives the
// block YAML syntax highlighting in editors and on GitHub. Renderers always
// emit attrFenceInfo, so the bare fence stays the master form.
const attrFenceInfoAlt = "yaml " + attrFenceInfo

// IsAttrFenceInfo reports whether a code block's info string opens a reqmd
// block. It is the rule for callers that already hold a trimmed Go string (the
// goldmark block's info); the per-line scans read the same two constants through
// isAttrFenceInfo, which compares bytes so a heading check never allocates.
func IsAttrFenceInfo(info string) bool {
	return info == attrFenceInfo || info == attrFenceInfoAlt
}

// mdParser is the shared goldmark parser used by parseMD. It only parses: the
// content tree is built by walking the AST, so no renderer is attached.
//
// Structural extensions are the only ones registered here — tables and task
// lists must become real block nodes or their markers would be flattened into
// paragraph text — plus the YAML frontmatter parser, which stores the document's
// metadata on the AST. Purely presentational extensions (emoji, syntax
// highlighting, alerts, diagrams) live on the exporter's renderer instead: the
// body is stored as Markdown, so they apply when that Markdown is rendered.
var mdParser = parser.New(parser.WithExtensions(
	// Only the structural GFM extensions are registered. Tables and task lists
	// must become real block nodes (renderBlock re-emits their source), but the
	// inline ones are pure work here: the content tree stores body Markdown
	// verbatim and reads heading text from ast.Text nodes, so linkifying URLs,
	// scanning e-mail addresses and recognising ~~strikethrough~~ produce AST
	// nodes nothing consumes. Measured on a 100k-requirement tree: ~45 MB of
	// allocation and ~6 % of process CPU for no change in output.
	extension.NewTableParser(),
	extension.NewTaskListItemParser(),
	meta.NewParser(),
))

// blockParser is mdParser for a body-less parse: identical block structure, but
// no CommonMark inline parsers. A validation-only run reads headings, reqmd
// fences and node prose verbatim, so inline nodes were only ever consumed to
// spell a heading's text — and inline parsing is about a third of parse CPU and
// most of its allocations. Marked-up headings are still inline-parsed, one
// fragment at a time, by blockHeadingText.
//
// The block parser list and the one paragraph transformer are parser.NewCommonMark's,
// verbatim; that package exports no default list to copy from, only the
// individual constructors. The transformer is kept although body text is
// discarded: it replaces a pure link-reference-definition paragraph with
// ast.LinkReferenceDefinition nodes, and the sibling shape it leaves is what
// `isNextAttrBlock` walks. Dropping it would let the block parse answer a
// structural question (is this heading a requirement?) differently from the full
// parse if goldmark ever changes how definitions replace their paragraph.
var blockParser = parser.New(
	parser.WithDefaultParsers(false),
	parser.WithBlockParsers(
		util.Prioritized(parser.NewSetextHeadingParser(), 100),
		util.Prioritized(parser.NewThematicBreakParser(), 200),
		util.Prioritized(parser.NewListParser(), 300),
		util.Prioritized(parser.NewListItemParser(), 400),
		util.Prioritized(parser.NewCodeBlockParser(), 500),
		util.Prioritized(parser.NewATXHeadingParser(), 600),
		util.Prioritized(parser.NewFencedCodeBlockParser(), 700),
		util.Prioritized(parser.NewBlockquoteParser(), 800),
		util.Prioritized(parser.NewHTMLBlockParser(), 900),
		util.Prioritized(parser.NewParagraphParser(), 1000),
	),
	parser.WithParagraphTransformers(
		util.Prioritized(parser.LinkReferenceParagraphTransformer, 100),
	),
	parser.WithExtensions(
		extension.NewTableParser(),
		extension.NewTaskListItemParser(),
		meta.NewParser(),
	),
)

// fileResult is the parse output for one .md file. Results are indexed by
// (document, file) so the assembled order never depends on goroutine
// completion order.
type fileResult struct {
	// perr is the file's read or parse failure, in the report's row form. A
	// failed file contributes no nodes; the rest of the tree is unaffected.
	perr  *ParseError
	meta  map[string]any
	title string
	nodes []*model.Node
}

// fileJob is one .md file to read and parse.
type fileJob struct {
	doc  int
	file int
	path string
}

// Discover walks root recursively, locating schema.yaml files, compiles each
// document's schema, and parses every document with the given options. Every
// directory containing schema.yaml is a document directory; one Document is
// returned per document directory. A directory named .reqmd and the registry's
// schema directories are not document directories: a vendored schema is a shared
// definition, never a tree of requirements.
//
// A file that cannot be read or parsed does not abort the walk: the documents it
// returns are usable (every file that parsed contributes its nodes), and the
// failures come back as a ParseErrors error next to them. A schema that does not
// compile is one of those failures, because its properties, its x-reqmd block and
// its validation are all read from the compiled result. A caller that renders a
// report records them as its parse errors and exits 2; a caller that cannot work
// on a partial tree (repin, init, results loading) treats them as fatal, which is
// what the plain error return gives it. The only failures returned as a bare
// error are the ones that make the whole tree unreadable: an unreadable root, or
// a root holding no document at all.
//
// Discovery runs in two phases: a serial metadata walk (one schema read and
// one directory listing per document directory) that builds a flat list of
// file jobs, then a single runtime.NumCPU()-bounded worker pool that reads and
// parses every .md file. One flat pool matters: nesting an errgroup per
// document around a per-document pool around a per-file chunk pool spawned
// thousands of goroutines on large trees, and the resulting scheduler and
// allocator contention dominated the run.
func Discover(root string, opts ParseOptions) ([]model.Document, error) {
	docDirs, err := findDocDirs(root, opts.Registry.Dirs())
	if err != nil {
		return nil, err
	}

	// Phase 1: metadata. One schema read and compile plus one directory listing
	// per document directory. A schema that cannot be read or compiled is a
	// parse error of the run (exit 2), exactly as it is for `check`: every
	// consumer reads its properties from the compiled schema, so an
	// uncompilable one leaves the document without a projection as well as
	// without validation.
	plans, parseErrors, err := planDocs(docDirs, opts.Registry)
	if err != nil {
		return nil, err
	}
	var jobs []fileJob
	fileLists := make([][]string, len(plans))
	// The disjoint-check attributes a schema declares must name array-typed
	// attributes some schema in the tree declares; otherwise the gate would
	// compare nothing and pass. A schema that did not compile is reported as a
	// PARSE ERROR (exit 2) below and declares no properties here, so it must
	// not mask that error with "declared in no schema.yaml".
	disjoint := model.CollectDisjointAttrs(planDocuments(plans), nil)
	if len(disjoint) > 0 && !schemaFailed(plans) {
		if err := schema.ValidateDisjointAttrs(disjoint, planCompiled(plans)); err != nil {
			return nil, err
		}
	}
	for i := range plans {
		if plans[i].schemaErr != "" {
			parseErrors = append(parseErrors, ParseError{
				File:    filepath.Join(plans[i].dir, "schema.yaml"),
				Message: "compiling schema: " + plans[i].schemaErr,
			})
		}
		fileLists[i] = plans[i].files
		for j, f := range plans[i].files {
			jobs = append(jobs, fileJob{doc: i, file: j, path: f})
		}
	}

	// Phase 2: read + parse every file on one pool. Intra-file chunking is a
	// second, nested level of parallelism: only enable it when there are too
	// few files to keep the cores busy (one huge file, a couple of documents).
	results := make([][]fileResult, len(docDirs))
	for i := range results {
		results[i] = make([]fileResult, len(fileLists[i]))
	}
	opts.AllowChunking = len(jobs) < runtime.NumCPU()*2

	workers := min(runtime.NumCPU(), len(jobs))
	jobCh := make(chan fileJob)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for job := range jobCh {
				src, readErr := os.ReadFile(job.path)
				if readErr != nil {
					perr := FileError(job.path, "reading", readErr)
					results[job.doc][job.file] = fileResult{perr: &perr}
					continue
				}
				// Only the first file's h1 is the document title (see mergeFiles).
				fileOpts := opts
				fileOpts.H1AsSection = job.file > 0
				nodes, title, fm, parseErr := parseMDFile(src, job.path, fileOpts)
				if parseErr != nil {
					perr := FileError(job.path, "parsing", parseErr)
					results[job.doc][job.file] = fileResult{perr: &perr}
					continue
				}
				results[job.doc][job.file] = fileResult{nodes: nodes, title: title, meta: fm}
			}
		})
	}
	for _, job := range jobs {
		jobCh <- job
	}
	close(jobCh)
	wg.Wait()

	// Phase 3: assemble in document/file order, so the tree is deterministic.
	docs := make([]model.Document, len(plans))
	for i := range plans {
		nodes, title, frontmatter, fileErrs := mergeFiles(results[i])
		parseErrors = append(parseErrors, fileErrs...)

		var itemRefFields []model.ItemRefField
		if plans[i].compiled != nil {
			itemRefFields = plans[i].compiled.ItemRefFields
		}
		docs[i] = model.Document{
			Path:          plans[i].dir,
			SchemaTitle:   plans[i].compiled.Title(),
			Title:         title,
			Nodes:         nodes,
			XReqmd:        plans[i].xr,
			Properties:    plans[i].compiled.PropertyNames(),
			ItemRefFields: itemRefFields,
			Meta:          frontmatter,
		}
	}
	if len(parseErrors) > 0 {
		return docs, parseErrors.sorted()
	}
	return docs, nil
}

// mergeFiles concatenates per-file parse results into one document in file
// order: nodes in order, the title from the first file's h1 heading, and
// frontmatter merged first-wins per key. A file that failed contributes its
// failure and nothing else.
func mergeFiles(results []fileResult) ([]*model.Node, string, map[string]any, []ParseError) {
	var all []*model.Node
	var errs []ParseError
	mergedMeta := make(map[string]any)
	title := ""
	for i, r := range results {
		if r.perr != nil {
			errs = append(errs, *r.perr)
			continue
		}
		all = append(all, r.nodes...)
		// Document title = the first file's h1 heading (file order).
		if i == 0 && title == "" {
			title = r.title
		}
		// Merge frontmatter in file order; the first file's value wins per key.
		for k, v := range r.meta {
			if _, exists := mergedMeta[k]; !exists {
				mergedMeta[k] = v
			}
		}
	}
	return all, title, mergedMeta, errs
}

// mdFiles returns the .md files of a document directory, sorted by name so
// the assembled tree does not depend on directory iteration order. An entry that
// cannot be a regular file (a dangling link, a FIFO, a vanished entry) is not
// opened at all — a read of it never ends — and comes back as the collected
// ParseErrors error next to the files that are readable.
func mdFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dir, err)
	}
	files := make([]string, 0, len(entries))
	var errs ParseErrors
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		if _, err := RegularMode(path, e); err != nil {
			errs = append(errs, FileError(path, "reading", err))
			continue
		}
		files = append(files, path)
	}
	if len(errs) > 0 {
		return files, errs
	}
	return files, nil
}

// RegularMode returns a directory entry's file mode, following a symbolic link
// when the entry is one. Everything the parser reads is checked against it: a
// FIFO or a device entry named *.md blocks its read forever (a symlink to
// /dev/zero never ends), so a non-regular entry is rejected instead of read.
// The entry's own type bits answer that without a stat per file — the listing is
// tuned for a million requirements — and only a symlink needs one, because its
// type says nothing about its target.
func RegularMode(path string, e os.DirEntry) (os.FileMode, error) {
	mode := e.Type()
	if mode&os.ModeSymlink != 0 {
		info, err := os.Stat(path)
		if err != nil {
			// A link whose target is gone is a broken spec entry, not a broken
			// machine: name the target so the author knows what to restore.
			if errors.Is(err, fs.ErrNotExist) {
				if target, linkErr := os.Readlink(path); linkErr == nil {
					return 0, fmt.Errorf("reading %s: broken symlink -> %s", path, target)
				}
			}
			return 0, fmt.Errorf("reading %s: %w", path, err)
		}
		mode = info.Mode()
	}
	if !mode.IsRegular() {
		return 0, fmt.Errorf("reading %s: not a regular file (%s)", path, mode)
	}
	return mode, nil
}

// findDocDirs walks root and collects all directories containing schema.yaml.
// Directories named .reqmd and the configured schema directories are skipped:
// a vendored schema is a shared definition, never a document, so a schema.yaml
// inside one must not turn its directory into a document.
func findDocDirs(root string, schemaDirs []string) ([]string, error) {
	docDirs, _, err := findDocDirsAndSkipped(root, schemaDirs)
	return docDirs, err
}

// findDocDirsAndSkipped is findDocDirs that also returns the directories holding
// .md files but no schema.yaml. Those are not documents — nothing in them can be
// validated — but a directory the author expected to be validated must not be
// skipped without a word, so `check` names them.
func findDocDirsAndSkipped(root string, schemaDirs []string) (docDirs, skipped []string, err error) {
	err = WalkDirs(root, schemaDirs, func(dir string) error {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		hasSchema := false
		for _, e := range entries {
			if e.IsDir() || e.Name() != "schema.yaml" {
				continue
			}
			if _, err := RegularMode(filepath.Join(dir, e.Name()), e); err != nil {
				return err
			}
			hasSchema = true
			break
		}
		if hasSchema {
			docDirs = append(docDirs, dir)
			return nil
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
				skipped = append(skipped, dir)
				break
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("walking %s: %w", root, err)
	}
	if len(docDirs) == 0 {
		return nil, nil, fmt.Errorf("no schema.yaml found under %s", root)
	}
	return docDirs, skipped, nil
}

// WalkDirs calls fn for root and every directory below it, depth first in
// lexical order, following symbolic links to directories. Every directory is
// visited at most once: the set of canonical paths already walked is the cycle
// guard, so a link loop terminates and two links to one directory do not count
// its requirements twice. fn returning filepath.SkipDir prunes the directory's
// children.
//
// A plain filepath.Walk does not descend into a symlinked directory, and for a
// spec or results tree that silently hides a whole configured directory: the
// tree validates as empty and exits 0. The per-file reads already follow a
// symlinked document, so following the link is the consistent policy.
//
// A directory named .reqmd is tool metadata and is never descended into, and
// neither is any directory in skip (the schema registry's directories, compared
// with symlinks resolved).
//
// Both sets are keyed on canonicalDir: the registry spells its directories
// absolute, so a relative root would otherwise never match the skip set (and a
// relative root plus an in-tree absolute symlink would visit one directory
// twice). The walked path itself stays as spelled, because it is what the caller
// reports.
func WalkDirs(root string, skip []string, fn func(dir string) error) error {
	skipped := make(map[string]bool, len(skip))
	for _, dir := range skip {
		skipped[canonicalDir(dir)] = true
	}
	seen := make(map[string]bool)
	var walk func(dir string) error
	walk = func(dir string) error {
		real := canonicalDir(dir)
		if seen[real] || skipped[real] {
			return nil
		}
		seen[real] = true
		if err := fn(dir); err != nil {
			if errors.Is(err, filepath.SkipDir) {
				return nil
			}
			return err
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range entries {
			child := filepath.Join(dir, e.Name())
			if e.IsDir() && e.Name() == ".reqmd" {
				continue
			}
			isDir := e.IsDir()
			if !isDir && e.Type()&os.ModeSymlink != 0 {
				// A dangling link is no directory; the per-file reads report it.
				info, err := os.Stat(child)
				isDir = err == nil && info.IsDir()
			}
			if !isDir {
				continue
			}
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(root)
}

// canonicalDir is the one spelling every directory comparison uses: absolute
// with symlinks resolved. A path that cannot be resolved falls back to its
// cleaned absolute form, because the walk still has to key on something
// comparable and the read that follows reports the failure.
func canonicalDir(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return filepath.Clean(dir)
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	return abs
}

// DocDirs returns every directory under root that contains a schema.yaml, in
// walk order, skipping the schema directories of the invocation's registry. The
// resident workspace calls it to detect added and removed document directories
// without re-reading file contents.
func DocDirs(root string, schemaDirs []string) ([]string, error) {
	return findDocDirs(root, schemaDirs)
}

// MDFiles returns the .md files of a document directory, sorted by name.
func MDFiles(dir string) ([]string, error) { return mdFiles(dir) }

// ParseSchema decodes a schema.yaml document.
func ParseSchema(raw []byte) (map[string]any, error) {
	var schema map[string]any
	if err := yaml.Unmarshal(raw, &schema); err != nil {
		return nil, fmt.Errorf("parsing schema: %w", err)
	}
	return schema, nil
}

// LoadSchema reads and parses the schema.yaml file from a document directory.
// It returns the raw schema map before any x-reqmd extraction.
func LoadSchema(docDir string) (map[string]any, error) {
	schemaRaw, err := os.ReadFile(filepath.Join(docDir, "schema.yaml"))
	if err != nil {
		return nil, fmt.Errorf("reading schema: %w", err)
	}
	return ParseSchema(schemaRaw)
}

// parseParallelThreshold is the minimum file size (in bytes) for which the
// root-split pre-scan + intra-file chunk parallelism is worth it. Below
// this size the file is parsed serially: the pre-scan is an extra full
// line scan, and a small file parses in
// well under a millisecond so chunking cannot help. Cross-file parallelism
// (the worker pool in Discover) still applies.
const parseParallelThreshold = 256 << 10

// ParseOptions tunes a parse.
type ParseOptions struct {
	// Registry is the invocation's schema $id registry, and its directories are
	// excluded from document discovery. It may be nil, and then only a relative
	// file $ref resolves.
	Registry *schema.SchemaRegistry
	// AllowChunking permits the nested intra-file chunk pool. A caller that
	// fans out over many files itself leaves it false so the two pools never
	// oversubscribe each other. The produced tree is identical either way.
	// Discover derives it from the file count.
	AllowChunking bool
	// DropBodies releases every node's prose body and rationale once the
	// headings, reqmd blocks and suppression comments have been read. Callers
	// that only validate (a resident `reqmd watch`) never render prose, so
	// keeping it would roughly double resident memory on a large tree.
	DropBodies bool
	// EmitHeadinglessRoot keeps the level-0 section node holding the prose that
	// precedes the first heading. A body-less parse drops it because it exists
	// only to carry prose; `ls` and `stats` list it, so they need it back.
	EmitHeadinglessRoot bool
	// H1AsSection keeps a leading h1 as a level-1 section node instead of taking
	// it as the document title. A document is one schema.yaml plus every .md file
	// beside it, so only the first file's h1 is the title; a later file's h1 must
	// stay a section, otherwise its text is dropped and its prose becomes an
	// untitled preamble node.
	H1AsSection bool
}

// ParseSrc parses one in-memory .md file into its content tree with the given
// options. Callers that already hold the bytes (the resident workspace hashes
// them to detect no-op events) avoid a second read.
func ParseSrc(src []byte, path string, opts ParseOptions) ([]*model.Node, string, map[string]any, error) {
	return parseMDFile(src, path, opts)
}

// stampNodeSource sets the file path on every node of an assembled tree; the
// scanner leaves it to the caller, which knows the path.
func stampNodeSource(nodes []*model.Node, source string) {
	for _, n := range nodes {
		n.Source = source
		stampNodeSource(n.Children, source)
	}
}

func parseMDFile(src []byte, sourcePath string, opts ParseOptions) ([]*model.Node, string, map[string]any, error) {
	// A byte order mark is not content: without this the h1 stays prose, the
	// document loses its title and a level-1 heading is never seen. Every offset
	// below (frontmatter, chunk splits) indexes the trimmed bytes.
	src = trimBOM(src)

	// A file that opens a frontmatter block and never closes it would have the
	// rest of its content swallowed by the metadata extension, silently and with
	// no diagnostic. Fail instead: this is the one shape where nothing else in
	// the pipeline can notice the loss.
	if _, _, _, ok := frontmatterEnd(src); !ok {
		return nil, "", nil, fmt.Errorf("%s: frontmatter opened on the first line is never closed; add a closing --- line or remove the leading dashes", sourcePath)
	}

	// A body-less parse has a byte scanner that builds this exact tree: one pass
	// over the file, no goldmark AST, and no chunking (splitting a file only ever
	// paid for parallel goldmark parses). When it declines the file, the block
	// parser below produces the same tree.
	if opts.DropBodies {
		if res, ok := Scan(src, ScanOptions{EmitHeadinglessRoot: opts.EmitHeadinglessRoot, H1AsSection: opts.H1AsSection}); ok {
			if res.Err != nil {
				return nil, "", res.Frontmatter, fmt.Errorf("%s: %w", sourcePath, res.Err)
			}
			stampNodeSource(res.Nodes, sourcePath)
			return res.Nodes, res.Title, res.Frontmatter, nil
		}
	}

	// Small files, and callers whose outer pool already keeps the cores busy:
	// skip the root-split pre-scan entirely. The serial path produces the same
	// tree (assembleTree on one flat stream).
	if len(src) < parseParallelThreshold || !opts.AllowChunking {
		nodes, title, fm, err := parseMDChunk(src, sourcePath, opts, 0)
		if err != nil {
			return nil, "", fm, err
		}
		return assembleTree(nodes), title, fm, nil
	}

	splits := findRootSplits(src)

	// No splits or a single root → parse the whole file serially.
	nRoots := len(splits)
	if nRoots <= 1 {
		nodes, title, fm, err := parseMDChunk(src, sourcePath, opts, 0)
		if err != nil {
			return nil, "", fm, err
		}
		return assembleTree(nodes), title, fm, nil
	}

	// Batch root requirements into ~NumCPU chunks: repeated goldmark
	// parses of smaller chunks run in parallel, which pays off only for
	// files large enough to split (see parseParallelThreshold).
	// Chunks are balanced by root count, not byte size.
	nCPU := runtime.NumCPU()
	nChunks := min(nRoots, nCPU)

	// Compute chunk boundaries: which split indices start/end each chunk.
	// Chunk 0 additionally covers the file preamble [0, splits[0]) so
	// leading containers and prose (including the h1 title) are never
	// dropped.
	type chunkResult struct {
		err   error
		meta  map[string]any
		nodes []*model.Node
	}
	results := make([]chunkResult, nChunks)
	var title string
	var frontmatter map[string]any
	var wg sync.WaitGroup

	for c := range nChunks {
		// Root index range [rootStart, rootEnd) for this chunk.
		rootStart := c * nRoots / nChunks
		rootEnd := min((c+1)*nRoots/nChunks, nRoots)
		// Byte range: from the start of the first root in this chunk
		// to the start of the first root in the next chunk (or EOF).
		byteStart := splits[rootStart]
		if rootStart == 0 {
			byteStart = 0 // include the preamble in chunk 0
		}
		byteEnd := len(src)
		if rootEnd < nRoots {
			byteEnd = splits[rootEnd]
		}
		chunk := src[byteStart:byteEnd]
		// A chunk's node lines must count the whole file, not restart at 1.
		// One count per chunk, never per heading.
		lineBase := bytes.Count(src[:byteStart], []byte{'\n'})
		idx := c
		wg.Go(func() {
			nodes, chunkTitle, chunkMeta, err := parseMDChunk(chunk, sourcePath, opts, lineBase)
			results[idx] = chunkResult{nodes: nodes, err: err, meta: chunkMeta}
			// Frontmatter can only live in chunk 0: it is the file preamble.
			if idx == 0 {
				frontmatter = chunkMeta
				if chunkTitle != "" {
					title = chunkTitle
				}
			}
		})
	}
	wg.Wait()

	var all []*model.Node
	for _, r := range results {
		if r.err != nil {
			return nil, "", frontmatter, r.err
		}
		all = append(all, r.nodes...)
	}
	return assembleTree(all), title, frontmatter, nil
}

// parseMDChunk parses a single chunk of markdown (possibly the whole file)
// using goldmark and returns the flat node stream in source order, the file
// title (first h1 heading), and any YAML frontmatter. Every heading except a
// level-1 document title becomes a node; prose and other blocks attach to the
// most recently opened node's Body. Nodes are NOT assembled into a tree here —
// callers must assemble the concatenated streams so nesting across chunk
// boundaries is preserved. lineBase is the number of lines the chunk starts into
// the file, so the node lines it reports are file lines.
func parseMDChunk(src []byte, sourcePath string, opts ParseOptions, lineBase int) ([]*model.Node, string, map[string]any, error) {
	p := mdParser
	if opts.DropBodies {
		p = blockParser
	}
	pc := parser.NewContext()
	doc := p.Parse(src, parser.WithContext(pc))

	// Frontmatter is parsed by the meta extension into the document node; it is
	// metadata, never content, so it does not open a node of its own.
	var frontmatter map[string]any
	if d, ok := doc.(*ast.Document); ok {
		frontmatter = d.Metadata()
	}

	var nodes []*model.Node
	var cur *model.Node
	var waitingForAttr bool
	var seenHeading bool
	var title string
	var bodyBuf strings.Builder
	lines := lineCounter{src: src, line: lineBase}
	// ensureOpenNode creates a headingless info node (level 0) when prose
	// or other blocks appear before the first heading, so nothing is dropped.
	ensureOpenNode := func() {
		if cur == nil {
			cur = &model.Node{Kind: model.KindSection, Level: 0, Source: sourcePath}
			nodes = append(nodes, cur)
		}
	}
	// dropBodies releases prose once headings, reqmd blocks and suppression
	// comments have been read: a validation-only session never renders it.
	keepBody := !opts.DropBodies
	// keepRoot opens the level-0 headingless node for the blocks that carry
	// prose even when that prose is discarded, because `ls` and `stats` list it.
	keepRoot := keepBody || opts.EmitHeadinglessRoot
	// closeNode flushes the open node's body and resets the cursor so the
	// next content starts a fresh node.
	closeNode := func() {
		if cur != nil {
			cur.Body = bodyBuf.String()
			bodyBuf.Reset()
			cur = nil
			waitingForAttr = false
		}
	}
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		switch v := n.(type) {
		case *ast.Heading:
			level := v.Level
			hasAdjacentAttr := isNextAttrBlock(n, src)
			var heading string
			if opts.DropBodies {
				heading = blockHeadingText(v, src)
			} else {
				heading = collectInlineText(v, src)
			}

			// Level 1 is the document title, never content: it cannot be a
			// requirement, and it does not become a section node. It must also
			// be the first heading in the file — a second h1 would silently
			// lose its text, so it is rejected instead.
			if level == 1 {
				if hasAdjacentAttr {
					return nil, "", frontmatter, fmt.Errorf("%s: heading %q is a level-1 requirement; requirement headings must be level 2 or higher (h1 is the document title)", sourcePath, heading)
				}
				if seenHeading {
					return nil, "", frontmatter, fmt.Errorf("%s: heading %q is a second level-1 heading; the h1 is the document title and must be the first heading in the file", sourcePath, heading)
				}
				if !opts.H1AsSection {
					seenHeading = true
					closeNode()
					if title == "" {
						title = strings.TrimSpace(heading)
					}
					continue
				}
				// A later file of the same document: the h1 is a section so its
				// title survives; the file contributes no document title.
			}

			seenHeading = true
			closeNode()
			kind := model.KindSection
			if hasAdjacentAttr {
				kind = model.KindRequirement
			}
			cur = &model.Node{
				Kind:   kind,
				Level:  level,
				Source: sourcePath,
				Line:   headingLine(&lines, v),
			}
			if hasAdjacentAttr {
				cur.ID, cur.Title = splitHeadingID(heading)
			} else {
				cur.Title = heading
			}
			nodes = append(nodes, cur)
			waitingForAttr = hasAdjacentAttr

		case *ast.CodeBlock:
			// v2 merges fenced and indented code blocks into one node kind.
			// An indented block is never a reqmd fence; store it as a fence so
			// the body keeps its code semantics without its indentation.
			if v.CodeBlockKind != ast.CodeBlockKindFenced {
				if keepRoot {
					ensureOpenNode()
				}
				if keepBody {
					appendBodyBlock(&bodyBuf, renderFence("", v, src))
				}
				continue
			}
			if cur != nil && waitingForAttr && IsAttrFenceInfo(codeInfo(v, src)) {
				// The block's own position, resolved only when the decode fails.
				startLine := func() int {
					segs := v.Value.Segments()
					if len(segs) == 0 {
						// A file over the chunk threshold parses a slice, so the
						// first line of a block is only line 1 of that slice.
						return lineBase + 1
					}
					return lineBase + 1 + bytes.Count(src[:segs[0].Start], []byte{'\n'})
				}
				if err := applyAttrYAML(cur, v.Value.Bytes(src), startLine); err != nil {
					return nil, "", frontmatter, fmt.Errorf("%s: %w", sourcePath, err)
				}
				waitingForAttr = false
			} else if keepRoot {
				ensureOpenNode()
				// Non-attr code block inside a node's body
				if keepBody {
					appendBodyBlock(&bodyBuf, renderFence(codeInfo(v, src), v, src))
				}
			}

		case *ast.Paragraph:
			if !keepRoot {
				continue
			}
			text := paragraphText(v, src)
			if text == "" {
				continue
			}
			ensureOpenNode()
			if !keepBody {
				continue
			}
			if trimmed, ok := strings.CutPrefix(text, "*Rationale:"); ok {
				// Handle both *Rationale: and *Rationale:* (markdown italic)
				trimmed = strings.TrimLeft(trimmed, "* ")
				cur.Rationale = strings.TrimSpace(trimmed)
			} else {
				appendBodyBlock(&bodyBuf, text)
			}

		case *meta.MetaBlock:
			// YAML frontmatter is document metadata, not content: the meta
			// extension already stored it on the AST, so it opens no node.
			continue

		case *ast.ThematicBreak:
			// Thematic breaks are content: keep them in the open node's body.
			if keepRoot {
				ensureOpenNode()
			}
			if keepBody {
				appendBodyBlock(&bodyBuf, "---")
			}

		case *ast.HTMLBlock:
			// The generated-content marker is tool metadata, not content: it
			// would otherwise open a phantom headingless node in every file the
			// renderer writes. Both markers are recognized (the second is the
			// pre-rename one). The renderer lives in another module, so the
			// literals are duplicated here; TestE2E_* proves they still agree.
			if isGeneratedMarker(v.Value.Bytes(src)) || !keepRoot {
				continue
			}
			ensureOpenNode()
			if keepBody {
				appendBodyBlock(&bodyBuf, renderBlock(src, n))
			}

		default:
			// Any other block (blockquote, list, table, raw HTML) → body text if
			// inside a node.
			if !keepRoot {
				continue
			}
			ensureOpenNode()
			if keepBody {
				appendBodyBlock(&bodyBuf, renderBlock(src, n))
			}
		}
	}

	if cur != nil {
		cur.Body = bodyBuf.String()
	}

	return nodes, title, frontmatter, nil
}

// reqmd:trace SW-PAR-002
// assembleTree builds the document content tree from a flat, ordered node
// stream. A node's parent is the nearest preceding heading with a
// shallower level; requirements additionally get ParentID pointing at the
// nearest preceding requirement heading. Sections keep KindSection whether
// they end up with children or not: folder-ness is derived from Children, so
// adding a subsection never changes a node's kind.
func assembleTree(nodes []*model.Node) []*model.Node {
	var roots []*model.Node
	var stack []*model.Node    // open headings by level
	var reqStack []*model.Node // open requirements by level (for ParentID)
	for _, n := range nodes {
		stack = popByLevel(stack, n.Level)
		reqStack = popByLevel(reqStack, n.Level)
		if n.Level == 0 || len(stack) == 0 {
			roots = append(roots, n)
		} else {
			stack[len(stack)-1].Children = append(stack[len(stack)-1].Children, n)
		}
		if n.Kind == model.KindRequirement {
			if len(reqStack) > 0 {
				n.ParentID = reqStack[len(reqStack)-1].ID
			}
			reqStack = append(reqStack, n)
		}
		if n.Level > 0 {
			stack = append(stack, n)
		}
	}
	return roots
}

// lineCounter converts the forward-moving byte offsets goldmark reports into
// 1-based file lines. Headings arrive in source order, so each call scans only
// the bytes since the previous one: one pass over the chunk, never one scan per
// heading.
type lineCounter struct {
	src  []byte
	off  int
	line int // newlines consumed before off, already including the chunk base
}

// at returns the 1-based line of byte offset off, clamped to the source.
func (c *lineCounter) at(off int) int {
	off = min(max(off, c.off), len(c.src))
	c.line += bytes.Count(c.src[c.off:off], []byte{'\n'})
	c.off = off
	return c.line + 1
}

// headingLine returns a heading's 1-based line in the file. A heading that
// declares no text keeps no source segment in the AST, so it reports 0: a signed
// anchor is better absent than pointed at a guessed line.
func headingLine(lines *lineCounter, h *ast.Heading) int {
	segs := h.Source()
	if len(segs) == 0 {
		return 0
	}
	return lines.at(segs[0].Start)
}

// popByLevel removes stack entries whose level is >= target, mirroring
// the heading-nesting rule: a heading at level L closes everything at
// level L or deeper.
func popByLevel(stack []*model.Node, target int) []*model.Node {
	for len(stack) > 0 && stack[len(stack)-1].Level >= target {
		stack = stack[:len(stack)-1]
	}
	return stack
}

// reqStackEntry tracks an open requirement at a heading level during the
// root-split pre-scan.
type reqStackEntry struct {
	level int
}

// popStackToLevel removes entries whose level is >= targetLevel.
// Used by the root-split pre-scan to replicate requirement nesting.
func popStackToLevel(stack []reqStackEntry, targetLevel int) []reqStackEntry {
	for len(stack) > 0 && stack[len(stack)-1].level >= targetLevel {
		stack = stack[:len(stack)-1]
	}
	return stack
}

// findRootSplits scans src line-by-line to find byte offsets where root-level
// requirements begin. A root requirement is one where the requirement stack
// is empty when the requirement heading is encountered. The scan replicates
// the same stack logic as the assembly step but without building a goldmark
// AST.
//
// Only a heading at column 0 is a candidate. A chunk starts at its split, so a
// split inside a fenced code block or an HTML block would make the chunk parser
// read that block's content as Markdown — a `## ID: title` line inside a ```
// fence then becomes a phantom requirement that `check` never sees (it does not
// chunk) but `export csv` does. Both blocks are therefore tracked exactly as the
// byte scanner tracks them, and a line indented by one or more columns is not a
// candidate either: a column-0 heading always ends any list item or blockquote
// it appears in, while an indented one may be inside one.
//
// Returns the byte offsets of root requirement starts (including the heading
// line).
//
// If only 0 or 1 roots are found, the caller parses the whole file serially.
func findRootSplits(src []byte) (splits []int) {
	// Skip a leading frontmatter block so its lines are never scanned for
	// headings; an unterminated block is rejected by parseMDFile before we get
	// here.
	_, _, pos, _ := frontmatterEnd(src)

	var stack []reqStackEntry
	var fenceChar byte
	var fenceLen int
	var htmlKind uint8

	for pos < len(src) {
		lineStart := pos
		line, _ := nextLine(src, pos)
		lineEnd := pos + len(line)
		text := lineText(line)

		switch {
		case fenceLen > 0:
			if closesFence(text, fenceChar, fenceLen) {
				fenceLen = 0
			}
		case htmlKind != htmlNone:
			htmlKind, _ = htmlAdvance(htmlKind, text)
		default:
			// A fence or an HTML block opened at up to three columns indentation is
			// a top-level block, so its content is tracked from the next line on.
			if w, indented := indentWidth(text); w <= 3 && indented < len(text) {
				if _, _, isFence := openFence(line, indented); isFence {
					fenceChar, fenceLen = text[indented], fenceRunLen(text[indented:])
					break
				}
				if kind := htmlOpenKind(text[indented:], false); kind != htmlNone {
					if !htmlClosesOnOpen(kind, text) {
						htmlKind = kind
					}
					break
				}
			}
			// Only an unindented heading is a candidate: an indented one cannot
			// start a top-level block, and a column-0 heading always ends any list
			// item or blockquote it appears in. The rule itself is the one
			// atxHeading the byte scanner uses.
			if len(text) == 0 || text[0] != '#' {
				break
			}
			level, _, ok := atxHeading(text)
			if !ok {
				break
			}
			stack = popStackToLevel(stack, level)
			// Level 1 is the document title: it can never be a requirement.
			if level > 1 && attrFenceAfter(src, lineEnd+1) {
				if len(stack) == 0 {
					splits = append(splits, lineStart)
				}
				stack = append(stack, reqStackEntry{level: level})
			}
		}

		pos = lineEnd + 1 // skip \n
	}

	return splits
}

// fenceRunLen returns the length of the backtick or tilde run that opens p, which
// openFence has already accepted.
func fenceRunLen(p []byte) int {
	i := 0
	for i < len(p) && p[i] == p[0] {
		i++
	}
	return i
}

// nextLine returns the line at byte offset pos (without the trailing \n)
// and whether there was a newline. The returned slice references src —
// no allocation.
func nextLine(src []byte, pos int) (line []byte, hasNL bool) {
	if pos >= len(src) {
		return nil, false
	}
	line, _, hasNL = bytes.Cut(src[pos:], []byte{'\n'})
	return line, hasNL
}

// isNextAttrBlock reports whether n's next sibling opens a reqmd block. Blank
// lines between a heading and its fence produce no AST nodes, so sibling
// adjacency is the same rule attrFenceAfter scans for; the info-string test is
// the one predicate both paths share. The sibling walk stays because a heading's
// byte extent does not include a setext underline, so an offset-based check
// would misread a setext requirement's fence.
func isNextAttrBlock(n ast.Node, src []byte) bool {
	next := n.NextSibling()
	if next == nil {
		return false
	}
	fence, ok := next.(*ast.CodeBlock)
	if !ok || fence.CodeBlockKind != ast.CodeBlockKindFenced {
		return false
	}
	return IsAttrFenceInfo(codeInfo(fence, src))
}

// splitHeadingID splits a heading like "REQ-001: This is a title"
// into ("REQ-001", "This is a title"). If there's no colon+space,
// returns (heading, "").
func splitHeadingID(heading string) (id string, title string) {
	if id, title, found := strings.Cut(heading, ": "); found {
		return strings.TrimSpace(id), strings.TrimSpace(title)
	}
	return strings.TrimSpace(heading), ""
}

// --- text extraction helpers ---

// headingInlineMarkup holds the bytes inline parsing would consume in a heading:
// emphasis, link and code-span markers, raw HTML, escapes and entities. A heading
// carrying any of them cannot be read from its raw source, because inline parsing
// drops the markers, resolves the escapes and decodes the entities.
const headingInlineMarkup = "\\*_`[<&"

// blockHeadingText returns the text collectInlineText returns for h, without
// inline parsing the file: the block-only parser leaves the heading's source
// unparsed, so a plain heading's text is that source, one line at a time.
//
// Heading text is load-bearing (`ls`, `stats`, `export json`, the `title`
// filter variable), so a marked-up heading is inline-parsed as its own fragment
// through mdParser instead of being read raw.
func blockHeadingText(h *ast.Heading, src []byte) string {
	segs := h.Source()
	var b strings.Builder
	for _, seg := range segs {
		line := util.TrimRightSpace(seg.Bytes(src))
		if strings.ContainsAny(util.BytesToReadOnlyString(line), headingInlineMarkup) {
			return inlineHeadingText(segs, src, h)
		}
		_, _ = b.Write(line)
	}
	return strings.TrimSpace(b.String())
}

// inlineHeadingText inline-parses a heading's raw text on its own: re-parsing the
// whole file for a few marked-up headings would give the saving back. The
// fragment is wrapped back into a heading of the same *kind* so no block parser
// can claim it — a fragment starting with `<div>` would be an HTML block, `- ` a
// list item — and collectInlineText then reads the wrapper's text, which is the
// same inline parse the real heading got.
//
// The kind matters: an ATX wrapper would strip a trailing ` #` closing sequence
// that a Setext heading keeps as text, so a Setext heading must be underlined,
// not prefixed with `#`s. A multi-line Setext heading needs a wrapper that no
// other block parser can claim *any* of its lines, which is why it is parsed by
// headingFragmentParser: in mdParser a continuation line starting `- `, `#` or
// `<div>` would start its own block and the heading's text would come out
// different from the full parse's.
func inlineHeadingText(segs []text.Segment, src []byte, h *ast.Heading) string {
	p := mdParser
	var fragment []byte
	if h.HeadingKind != ast.HeadingKindSetext {
		src := util.TrimRightSpace(segs[0].Bytes(src))
		fragment = make([]byte, 0, h.Level+1+len(src))
		fragment = append(fragment, strings.Repeat("#", h.Level)...)
		fragment = append(fragment, ' ')
		fragment = append(fragment, src...)
	} else {
		// Setext: re-emit the lines and underline them. `===` is used for every
		// level because the wrapper only has to yield a heading whose inline text
		// matches — collectInlineText ignores the level — while `---` after a line
		// starting with `-` would parse as a list or a thematic break.
		p = headingFragmentParser
		for i, seg := range segs {
			if i > 0 {
				fragment = append(fragment, '\n')
			}
			fragment = append(fragment, util.TrimRightSpace(seg.Bytes(src))...)
		}
		fragment = append(fragment, '\n', '=', '=', '=')
	}
	doc := p.Parse(fragment)
	n := doc.FirstChild()
	if n == nil {
		return ""
	}
	if _, ok := n.(*ast.Heading); !ok {
		// The wrapper did not hold; read every block of the fragment rather than
		// silently dropping the lines after the first.
		n = doc
	}
	return collectInlineText(n, fragment)
}

// headingFragmentParser reads a setext heading's text from a fragment that
// repeats its lines and underlines them. Only the paragraph and setext parsers
// are installed, so no line of the fragment can start a block of its own (a
// list, a heading, an HTML block) and the inline text is the one the real
// heading got. Inline parsers are CommonMark's, so markup is read identically.
var headingFragmentParser = parser.New(
	parser.WithDefaultParsers(false),
	parser.WithBlockParsers(
		util.Prioritized(parser.NewSetextHeadingParser(), 100),
		util.Prioritized(parser.NewParagraphParser(), 1000),
	),
	parser.WithInlineParsers(
		util.Prioritized(parser.NewCodeSpanParser(), 100),
		util.Prioritized(parser.NewLinkParser(), 200),
		util.Prioritized(parser.NewAutoLinkParser(), 300),
		util.Prioritized(parser.NewRawHTMLParser(), 400),
		util.Prioritized(parser.NewEmphasisParser(), 500),
	),
)

func collectInlineText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.Text:
			b.WriteString(v.Value.Value(src))
		case *ast.CodeSpan:
			// A code span is a leaf: its content is its text, and without this
			// case it disappears from every title, CSV cell and HTML card.
			b.WriteString(v.Value.Value(src))
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

// codeInfo returns the fenced block's full info string ("go title=\"x\""), not
// just its language token: the body keeps its Markdown, so anything after the
// language must survive the round-trip.
func codeInfo(c *ast.CodeBlock, src []byte) string {
	return strings.TrimSpace(c.Info.Value(src))
}

// appendBodyBlock appends a block to the open node's body, separated from any
// preceding prose by a blank line. Without that separator a fenced code block or
// a thematic break glues onto the paragraph above it, and the fence stops being
// a fence once the body Markdown is rendered again.
func appendBodyBlock(b *strings.Builder, block string) {
	if block == "" {
		return
	}
	if b.Len() > 0 {
		b.WriteString("\n\n")
	}
	b.WriteString(block)
}

// renderFence re-emits a code block as a fenced block, so the stored body keeps
// the delimiters the exporter needs to render it again.
func renderFence(info string, c *ast.CodeBlock, src []byte) string {
	body := c.Value.Bytes(src)
	var b strings.Builder
	b.WriteString("```")
	b.WriteString(info)
	b.WriteString("\n")
	b.Write(body)
	if len(body) > 0 && body[len(body)-1] != '\n' {
		b.WriteString("\n")
	}
	b.WriteString("```\n\n")
	return crlfSweep(b.String())
}

func paragraphText(p *ast.Paragraph, src []byte) string {
	var b strings.Builder
	for _, seg := range p.Source() {
		// Write the segment bytes directly instead of converting each line to a
		// string first — the conversion copies. A segment ends at its line
		// break, so the newline is re-added: dropping it glues the last word of
		// one line onto the first word of the next ("list" + "of").
		_, _ = b.Write(bytes.TrimRight(seg.Bytes(src), "\r\n"))
		b.WriteByte('\n')
	}
	return strings.TrimSpace(b.String())
}

// renderBlock returns the source markdown of a block that has no dedicated
// case: lists, tables, blockquotes, and raw HTML. The body of a node is
// markdown, so the block's original source is the faithful representation —
// concatenating the line segments instead would drop the list markers and the
// line breaks between items, turning a list into one run-on paragraph.
func renderBlock(src []byte, n ast.Node) string {
	start, stop := -1, -1
	_ = ast.Walk(n, func(m ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		// Only block nodes carry source segments — inline nodes (e.g. italic
		// text) have none.
		bn, ok := m.(ast.BlockNode)
		if !ok {
			return ast.WalkContinue, nil
		}
		for _, seg := range bn.Source() {
			if start < 0 || seg.Start < start {
				start = seg.Start
			}
			if seg.Stop > stop {
				stop = seg.Stop
			}
		}
		return ast.WalkContinue, nil
	})
	if start < 0 || stop <= start || stop > len(src) {
		return ""
	}
	// Widen to whole lines: a leaf segment starts after the list marker (or the
	// blockquote marker, or the indentation), so slicing at seg.Start would drop
	// the marker and glue the item onto whatever precedes it.
	lineStart := bytes.LastIndexByte(src[:start], '\n') + 1
	lineEnd := len(src)
	if nl := bytes.IndexByte(src[stop:], '\n'); nl >= 0 {
		lineEnd = stop + nl
	}
	return crlfSweep(strings.TrimRight(string(src[lineStart:lineEnd]), " \t"))
}

// crlfSweep removes the carriage returns of a CRLF source file. A body is
// Markdown that is rendered again, and a stray \r inside a fence, list or table
// leaks into the exported CSV cells and HTML text.
func crlfSweep(s string) string {
	if !strings.Contains(s, "\r") {
		return s
	}
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}
