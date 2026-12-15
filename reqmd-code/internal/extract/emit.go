package extract

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dVoo/reqmd/reqmd-code/internal/model"
	"github.com/dVoo/reqmd/reqmd-import/exchange"
)

// emitter carries the per-package state document emission needs. It collects
// the failures and warnings of the run instead of printing them: Run decides
// what a hard error is, the CLI prints.
type emitter struct {
	opt     Options
	base    exchange.Document
	index   *symbolIndex
	pool    map[string][]conventionTarget
	refErrs []traceRefError
	warns   []string
	// requirements counts emitted requirement items, so the summary needs no
	// second walk of the built tree.
	requirements int
}

// newEmitter prepares emission over the deduplicated per-package symbols.
func newEmitter(opt Options, base exchange.Document, index *symbolIndex, pool map[string][]conventionTarget) *emitter {
	return &emitter{opt: opt, base: base, index: index, pool: pool}
}

// documents returns the root document followed by one document per package,
// in the given order.
func (e *emitter) documents(pkgNames []string, pkgSymbols map[string][]packagedSymbol, nativeIDs map[string]map[string]string) []exchange.Document {
	// The root document carries only the umbrella schema.yaml (no .md): it
	// declares the tree's type and the shared id-prefix. Its document-id is
	// explicit and distinct from the type token; it never receives package
	// upstream tokens, so it stays a strict top boundary.
	root := withXReqmd(e.base)
	root.Key = "root"
	root.Title = "Imported proxies"
	root.XReqmd.Dir = "."
	root.XReqmd.DocumentID = "imported-root"
	root.XReqmd.Upstream = nil
	docs := []exchange.Document{root}
	for _, pkgName := range pkgNames {
		docs = append(docs, e.packageDoc(pkgName, pkgSymbols[pkgName], nativeIDs[pkgName]))
	}
	return docs
}

// packageDoc builds one package's document, one section per source file.
func (e *emitter) packageDoc(pkgName string, kept []packagedSymbol, nativeIDs map[string]string) exchange.Document {
	// childOf collects methods per type key so they can be nested once the
	// parent's position in source order is known.
	childOf := make(map[string][]exchange.Item, len(kept))
	// Symbols are emitted into one section per source file, in source
	// order: the file list is contiguous because syms is sorted by file.
	var sections []exchange.Item
	var fileItems []exchange.Item
	curFile := ""
	flushFile := func() {
		if curFile == "" {
			return
		}
		sections = append(sections, exchange.Item{
			Kind:     exchange.KindSection,
			Title:    e.relPath(curFile),
			Children: nestMethods(fileItems, childOf),
		})
		fileItems = nil
		childOf = make(map[string][]exchange.Item, len(kept))
	}
	for _, ps := range kept {
		s := ps.sym
		if s.File != curFile {
			flushFile()
			curFile = s.File
		}
		item := e.item(pkgName, ps)
		// Methods nest under their type as a child item, which is how the
		// renderer expresses heading depth now that items are a tree.
		// Every item enters its file's list. nestMethods later pulls a method
		// under its type when that type is emitted in the same file; otherwise
		// the method stays at this file's level, where it still counts.
		if s.Kind == model.SymbolMethod && s.Receiver != "" {
			// The parent (a type/struct/class) is a top-level symbol, so its
			// key in nativeIDs is its bare name. Methods themselves are keyed
			// by "Receiver.Name".
			if pid, ok := nativeIDs[model.StripReceiverName(s.Receiver)]; ok {
				childOf[pid] = append(childOf[pid], item)
			}
		}
		fileItems = append(fileItems, item)
		e.requirements++
	}
	flushFile()

	doc := withXReqmd(e.base)
	doc.Key = pkgName
	doc.Title = "Package: " + pkgName
	doc.XReqmd.Dir = pkgName
	doc.XReqmd.File = "package.md"
	doc.XReqmd.DocumentID = pkgName
	// Per-package prefix so reqmd's graph checker sees distinct ID
	// prefixes for every package and does not flag a collision. The
	// keys above carry the package name, so the final ID is
	// <idPrefix><pkg>-<name>-<hash>.
	doc.XReqmd.IDPrefix = e.opt.IDPrefix + pkgName + "-"
	doc.Items = sections
	// Upstream tokens: the repeated --upstream tokens, plus the shared
	// imported-requirements type token when the package emits any cross-package
	// trace link (a link containing '/'). Duplicates are kept once.
	tokens := slices.Clone(e.opt.Upstream)
	if !slices.Contains(tokens, "imported-requirements") && hasCrossPackageLinks(sections) {
		tokens = append(tokens, "imported-requirements")
	}
	doc.XReqmd.Upstream = tokens
	return doc
}

// item builds one requirement item for a symbol: provenance attributes, the
// trace directives it resolves to (linking failures are collected), its doc
// comment as child sections.
func (e *emitter) item(pkgName string, ps packagedSymbol) exchange.Item {
	s := ps.sym
	traces := extractTraces(s.Doc, e.opt.HeuristicTraces)
	attrs := map[string]any{
		"x-reqmd.imported":    true,
		"x-reqmd.source-file": s.File,
		"x-reqmd.symbol-kind": string(s.Kind),
	}
	if s.StartLine > 0 {
		attrs["x-reqmd.source-line"] = s.StartLine
	}
	if len(traces.heuristic) > 0 {
		attrs["x-reqmd.heuristic-trace"] = traces.heuristic
	}
	item := exchange.Item{
		Kind:   exchange.KindRequirement,
		Key:    ps.nativeID,
		Title:  s.Name,
		Status: "approved",
		Fields: attrs,
		Refs:   traces.reqIDs,
	}
	for _, bad := range traces.malformed {
		e.refErrs = append(e.refErrs, traceRefError{
			file: e.relPath(s.File), line: s.StartLine, symbol: s.Name,
			message: fmt.Sprintf("invalid reqmd:trace marker %q (expected a symbol or a requirement ID)", bad),
		})
	}
	seenLinks := make(map[string]bool, len(traces.symbolRefs))
	for _, ref := range traces.symbolRefs {
		target, candidates, ok := e.index.resolve(pkgName, ref)
		if !ok {
			msg := fmt.Sprintf("unresolved symbol trace %q", ref)
			if len(candidates) > 0 {
				msg = fmt.Sprintf("ambiguous symbol trace %q (matches: %s)", ref, strings.Join(candidates, ", "))
			}
			e.refErrs = append(e.refErrs, traceRefError{
				file: e.relPath(s.File), line: s.StartLine, symbol: s.Name, message: msg,
			})
			continue
		}
		link := target.nativeID
		if target.pkg != pkgName {
			link = target.pkg + "/" + target.nativeID
		}
		if !seenLinks[link] {
			seenLinks[link] = true
			item.Links = append(item.Links, link)
		}
	}
	// Convention linking is opt-in and never overrides an explicit
	// directive: any marker content (IDs, symbols, none, malformed)
	// suppresses it for that item.
	if e.opt.LinkTests && !hasExplicitDirective(traces) {
		if link, candidates, ok := conventionLink(pkgName, s, e.pool); ok {
			if !seenLinks[link] {
				seenLinks[link] = true
				item.Links = append(item.Links, link)
			}
		} else if len(candidates) > 0 {
			e.warns = append(e.warns, fmt.Sprintf(
				"%s:%d (%s): ambiguous convention match (candidates: %s)",
				e.relPath(s.File), s.StartLine, s.Name, strings.Join(candidates, ", ")))
		}
	}
	// The doc comment becomes content nodes under the symbol rather
	// than its body: a section body may not contain headings, and a
	// doc comment often does.
	item.Children = append(item.Children, docSections(s.Doc)...)
	return item
}

// withXReqmd returns a copy of doc whose x-reqmd block can be mutated without
// affecting the other documents built from the same template.
func withXReqmd(doc exchange.Document) exchange.Document {
	if doc.XReqmd == nil {
		doc.XReqmd = &exchange.XReqmd{}
		return doc
	}
	xr := *doc.XReqmd
	if doc.XReqmd.Upstream != nil {
		xr.Upstream = slices.Clone(doc.XReqmd.Upstream)
	}
	doc.XReqmd = &xr
	return doc
}

// hasCrossPackageLinks reports whether any item (at any depth) carries a link
// containing '/', the form a cross-document link takes.
func hasCrossPackageLinks(items []exchange.Item) bool {
	for i := range items {
		for _, link := range items[i].Links {
			if strings.Contains(link, "/") {
				return true
			}
		}
		if hasCrossPackageLinks(items[i].Children) {
			return true
		}
	}
	return false
}

// nestMethods attaches collected methods to their type, preserving source order.
// A method whose type lives in another file stays at its own file's level: the
// file section is the authoritative grouping.
func nestMethods(items []exchange.Item, childOf map[string][]exchange.Item) []exchange.Item {
	if len(childOf) == 0 {
		return items
	}
	// Attach a method to its type only when that type is emitted in this file
	// section. A method whose type lives in another file stays at its own file's
	// level, where it still counts (and can be linked to).
	present := make(map[string]int, len(items))
	for i := range items {
		present[items[i].Key] = i
	}
	drop := make(map[string]bool)
	for pid, kids := range childOf {
		i, ok := present[pid]
		if !ok {
			continue
		}
		items[i].Children = append(items[i].Children, kids...)
		for _, kid := range kids {
			drop[kid.Key] = true
		}
	}
	if len(drop) == 0 {
		return items
	}
	out := make([]exchange.Item, 0, len(items))
	for _, it := range items {
		if !drop[it.Key] {
			out = append(out, it)
		}
	}
	return out
}

// relPath renders a source file relative to the scanned root, so a per-file
// section title is "parser.go" rather than an absolute build path. A file
// outside the root keeps its full path.
func (e *emitter) relPath(file string) string {
	rel, err := filepath.Rel(e.opt.Dir, file)
	if err != nil || rel == "" || strings.HasPrefix(rel, "..") {
		return file
	}
	return filepath.ToSlash(rel)
}

// docSections turns a doc comment into section items: the prose before the
// first heading becomes an untitled section (rendered as a plain prose block),
// and every heading becomes a child section carrying the prose beneath it.
// Headings are consumed here so no body ever contains one — the renderer's
// contract is that structure lives in items, never in prose. Fenced code
// blocks are skipped so a commented-out "#include" or a Markdown example is not
// mistaken for a heading.
func docSections(doc string) []exchange.Item {
	if strings.TrimSpace(doc) == "" {
		return nil
	}
	var out []exchange.Item
	var intro []string
	var cur *exchange.Item
	var body []string
	inFence := false

	flushBody := func() {
		if cur == nil {
			return
		}
		cur.Body = strings.TrimSpace(strings.Join(body, "\n"))
		body = nil
	}

	for line := range strings.SplitSeq(doc, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
		}
		// Godoc separators (a rule of dashes, equals signs, stars or
		// underscores) are decoration. Worse, a rule directly under a text line
		// is a *setext heading* once rendered, so it would silently become a
		// section that swallows the symbols that follow.
		if !inFence && isRuleLine(trimmed) {
			continue
		}
		if !inFence {
			if level, title, ok := atxHeading(trimmed); ok && level >= 1 {
				flushBody()
				if cur != nil {
					out = append(out, *cur)
				}
				cur = &exchange.Item{Kind: exchange.KindSection, Title: title}
				continue
			}
		}
		if cur == nil {
			intro = append(intro, line)
			continue
		}
		body = append(body, line)
	}
	flushBody()
	if cur != nil {
		out = append(out, *cur)
	}
	if text := strings.TrimSpace(strings.Join(intro, "\n")); text != "" {
		// The intro is content, so it is an untitled section rather than a
		// heading: an outline entry per symbol would flood the sidebar.
		out = append([]exchange.Item{{Kind: exchange.KindSection, Body: text}}, out...)
	}
	return out
}

// atxHeading parses "## Title" into its level and text.
func atxHeading(line string) (int, string, bool) {
	n := 0
	for n < len(line) && line[n] == '#' {
		n++
	}
	if n == 0 || n > 6 || n == len(line) || line[n] != ' ' {
		return 0, "", false
	}
	return n, strings.TrimSpace(line[n+1:]), true
}

// isRuleLine reports whether a line is a decorative rule: three or more of the
// same Markdown rule character, nothing else.
func isRuleLine(line string) bool {
	if len(line) < 3 {
		return false
	}
	c := line[0]
	if c != '-' && c != '=' && c != '*' && c != '_' {
		return false
	}
	for i := range len(line) {
		if line[i] != c {
			return false
		}
	}
	return true
}
