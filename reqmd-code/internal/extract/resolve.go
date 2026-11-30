package extract

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dVoo/reqmd/reqmd-code/internal/lang"
	"github.com/dVoo/reqmd/reqmd-code/internal/model"
	"github.com/dVoo/reqmd/reqmd-import/exchange"
)

// packagedSymbol is a symbol that survived per-package deduplication, with
// its stable native ID.
type packagedSymbol struct {
	sym      model.Symbol
	nativeID string
}

// traceRefError is one explicit `reqmd:trace` failure, addressed to the
// declaring symbol.
type traceRefError struct {
	file    string
	line    int
	symbol  string
	message string
}

// formatTraceRefErrors renders the batched failures deterministically.
func formatTraceRefErrors(errs []traceRefError) error {
	sort.Slice(errs, func(i, j int) bool {
		if errs[i].file != errs[j].file {
			return errs[i].file < errs[j].file
		}
		if errs[i].line != errs[j].line {
			return errs[i].line < errs[j].line
		}
		return errs[i].message < errs[j].message
	})
	const limit = 20
	var b strings.Builder
	b.WriteString("invalid reqmd:trace references:")
	for i, e := range errs {
		if i == limit {
			fmt.Fprintf(&b, "\n  ... and %d more", len(errs)-limit)
			break
		}
		fmt.Fprintf(&b, "\n  - %s:%d (%s): %s", e.file, e.line, e.symbol, e.message)
	}
	return errors.New(b.String())
}

// sortSymbols orders a package's symbols deterministically: by file, then
// start line, then name. Methods therefore follow their parent type.
func sortSymbols(syms []model.Symbol) {
	sort.SliceStable(syms, func(i, j int) bool {
		if syms[i].File != syms[j].File {
			return syms[i].File < syms[j].File
		}
		if syms[i].StartLine != syms[j].StartLine {
			return syms[i].StartLine < syms[j].StartLine
		}
		return syms[i].Name < syms[j].Name
	})
}

// nativeID returns a symbol's native key inside its package and its stable
// item key. The item key is `<refSegment(Name)>-<hash(pkg, key)>`: line-free,
// so edits above the symbol do not churn IDs, and ASCII-only, so every ref
// derived from it matches reqmd's trace-ref grammar.
func nativeID(pkg string, s model.Symbol) (key, id string) {
	key = nativeKey(s)
	return key, model.RefSegment(s.Name) + "-" + model.ShortHash(pkg, key)
}

// nativeKey is a symbol's disambiguation key inside its package. Methods are
// keyed "Receiver.Name" so a method and a same-named top-level function don't
// collapse into one requirement ID; everything else is keyed by name.
func nativeKey(s model.Symbol) string {
	if s.Receiver != "" {
		return s.Receiver + "." + s.Name
	}
	return s.Name
}

// symbolTarget is a resolved explicit reference.
type symbolTarget struct {
	pkg      string
	nativeID string
}

// symbolIndex indexes deduplicated symbols by package and by the exact name
// a `reqmd:trace` target can use: the bare name for non-methods, and
// "Type.Name" for methods.
type symbolIndex struct {
	byPkg map[string]map[string][]symbolTarget
}

func newSymbolIndex(pkgs map[string][]packagedSymbol) *symbolIndex {
	ix := &symbolIndex{byPkg: make(map[string]map[string][]symbolTarget, len(pkgs))}
	for pkg, kept := range pkgs {
		entries := make(map[string][]symbolTarget, len(kept))
		for _, ps := range kept {
			key := ps.sym.Name
			if ps.sym.Receiver != "" {
				key = model.StripReceiverName(ps.sym.Receiver) + "." + ps.sym.Name
			}
			entries[key] = append(entries[key], symbolTarget{pkg: pkg, nativeID: ps.nativeID})
		}
		ix.byPkg[pkg] = entries
	}
	return ix
}

// resolve matches an explicit symbol trace exactly: case-sensitive, no prefix
// matching. `pkg/Name` and `pkg/Type.Name` search only that package; an
// unqualified reference tries the same package, the base package of a test
// package (`foo_test` -> `foo`, `test_foo` -> `foo`), then a globally unique
// match. On ambiguity it returns the candidate names.
func (ix *symbolIndex) resolve(fromPkg, ref string) (target symbolTarget, candidates []string, ok bool) {
	ref = strings.ReplaceAll(ref, "::", ".")
	qualPkg, key := "", ref
	if i := strings.IndexByte(ref, '/'); i >= 0 {
		qualPkg, key = ref[:i], ref[i+1:]
		if qualPkg == "" || key == "" {
			return symbolTarget{}, nil, false
		}
	}
	if strings.Count(key, ".") > 1 {
		return symbolTarget{}, nil, false
	}

	lookup := func(pkg string) []symbolTarget {
		if entries := ix.byPkg[pkg]; entries != nil {
			return entries[key]
		}
		return nil
	}
	decide := func(matches []symbolTarget) (symbolTarget, []string, bool) {
		switch len(matches) {
		case 0:
			return symbolTarget{}, nil, false
		case 1:
			return matches[0], nil, true
		default:
			names := make([]string, len(matches))
			for i, m := range matches {
				names[i] = m.pkg + "/" + key
			}
			sort.Strings(names)
			return symbolTarget{}, names, false
		}
	}

	if qualPkg != "" {
		return decide(lookup(qualPkg))
	}
	if matches := lookup(fromPkg); len(matches) > 0 {
		return decide(matches)
	}
	searched := map[string]bool{fromPkg: true}
	if base := basePackage(fromPkg); base != "" {
		searched[base] = true
		if matches := lookup(base); len(matches) > 0 {
			return decide(matches)
		}
	}
	var all []symbolTarget
	for pkg := range ix.byPkg {
		if searched[pkg] {
			continue
		}
		all = append(all, ix.byPkg[pkg][key]...)
	}
	return decide(all)
}

// basePackage returns the non-test package a test package belongs to, or ""
// when the name is not a test package.
func basePackage(pkg string) string {
	if before, ok := strings.CutSuffix(pkg, "_test"); ok {
		return before
	}
	if after, ok := strings.CutPrefix(pkg, "test_"); ok {
		return after
	}
	return ""
}

// conventionTarget is a symbol a test name may refer to by convention.
type conventionTarget struct {
	pkg      string
	nativeID string
	key      string
	// display is the unambiguous name used in ambiguity warnings
	// (pkg/Type.Method for a method, pkg/Name otherwise).
	display string
	// bareMethod marks the fallback key for a method (its bare name). A real
	// function/type of the same name outranks it, so `Parse` never links to a
	// method when the package also defines `func Parse`.
	bareMethod bool
}

// buildConventionPool collects the symbols convention matching may link to:
// production functions, methods, and types. Constants, variables, and tests
// (including symbols in test files and inline `#[test]` items) are excluded so
// a test can never link to another test or to a constant.
func buildConventionPool(pkgs map[string][]packagedSymbol) map[string][]conventionTarget {
	pool := make(map[string][]conventionTarget, len(pkgs))
	for pkg, kept := range pkgs {
		targets := make([]conventionTarget, 0, len(kept))
		for _, ps := range kept {
			s := ps.sym
			if s.Kind == model.SymbolConst || s.Kind == model.SymbolVar || s.IsTest || lang.IsTestFile(s.File) {
				continue
			}
			if s.Receiver != "" {
				// Primary key: Type_Method. Fallback: the bare method name, for
				// tests that name the method without its receiver.
				display := pkg + "/" + model.StripReceiverName(s.Receiver) + "." + s.Name
				targets = append(targets,
					conventionTarget{pkg: pkg, nativeID: ps.nativeID, key: model.StripReceiverName(s.Receiver) + "_" + s.Name, display: display},
					conventionTarget{pkg: pkg, nativeID: ps.nativeID, key: s.Name, display: display, bareMethod: true},
				)
				continue
			}
			targets = append(targets, conventionTarget{pkg: pkg, nativeID: ps.nativeID, key: s.Name, display: pkg + "/" + s.Name})
		}
		pool[pkg] = targets
	}
	return pool
}

// hasExplicitDirective reports whether an item already carries an explicit
// trace directive. Convention linking only fills the gap when nothing was
// written by hand.
func hasExplicitDirective(traces traceRefs) bool {
	return len(traces.reqIDs) > 0 || len(traces.symbolRefs) > 0 || len(traces.malformed) > 0 || traces.optOut
}

// conventionLink resolves a test symbol to the production symbol its name
// refers to. Lookup is scoped to the same package, then the base package of a
// test package — never globally, so unrelated packages cannot produce a link.
func conventionLink(fromPkg string, sym model.Symbol, pool map[string][]conventionTarget) (link string, candidates []string, ok bool) {
	if !sym.IsTest && !lang.IsTestFile(sym.File) {
		return "", nil, false
	}
	stem, camel, ok := testStem(sym)
	if !ok {
		return "", nil, false
	}
	tiers := []string{fromPkg}
	if base := basePackage(fromPkg); base != "" && base != fromPkg {
		tiers = append(tiers, base)
	}
	for _, pkg := range tiers {
		target, cands, found := matchConvention(stem, camel, pool[pkg])
		if found {
			link := target.nativeID
			if target.pkg != fromPkg {
				link = target.pkg + "/" + target.nativeID
			}
			return link, nil, true
		}
		if len(cands) > 0 {
			return "", cands, false
		}
	}
	return "", nil, false
}

// testStem returns the part of a test name that names its target, and whether
// the language uses CamelCase (`TestParse`) or snake_case (`test_parse`).
// Symbol kinds other than functions/methods never yield a stem.
func testStem(sym model.Symbol) (stem string, camel bool, ok bool) {
	if sym.Kind != model.SymbolFunction && sym.Kind != model.SymbolMethod {
		return "", false, false
	}
	name := sym.Name
	if filepath.Ext(sym.File) == ".go" {
		if name == "TestMain" || len(name) <= len("Test") || !strings.HasPrefix(name, "Test") {
			return "", false, false
		}
		rest := name[len("Test"):]
		if !isUpperByte(rest[0]) {
			return "", false, false
		}
		return rest, true, true
	}
	if len(name) <= len("test_") || !strings.HasPrefix(name, "test_") {
		return "", false, false
	}
	return name[len("test_"):], false, true
}

// matchConvention finds the longest candidate key that the test stem starts
// with at a valid boundary. A tie across distinct targets is ambiguous and
// returns the candidate names.
func matchConvention(stem string, camel bool, targets []conventionTarget) (conventionTarget, []string, bool) {
	var best []conventionTarget
	bestLen := -1
	bestExact := false
	bestBare := false
	consider := func(t conventionTarget, text string, exact bool) {
		if !strings.HasPrefix(stem, text) || !boundaryOK(stem[len(text):], text, camel) {
			return
		}
		better := bestLen < 0 ||
			len(text) > bestLen ||
			(len(text) == bestLen && exact && !bestExact) ||
			(len(text) == bestLen && exact == bestExact && !t.bareMethod && bestBare)
		if better {
			best = []conventionTarget{t}
			bestLen = len(text)
			bestExact = exact
			bestBare = t.bareMethod
			return
		}
		if len(text) == bestLen && exact == bestExact && t.bareMethod == bestBare {
			for _, b := range best {
				if b.pkg == t.pkg && b.nativeID == t.nativeID {
					return
				}
			}
			best = append(best, t)
		}
	}
	for _, t := range targets {
		consider(t, t.key, true)
		// Go convention often names an unexported function: TestCleanComment
		// refers to cleanComment. Compare a title-cased variant of a lowercase
		// candidate, and let an exact case match outrank it.
		if camel && len(t.key) > 0 && isLowerByte(t.key[0]) {
			folded := string(t.key[0]-'a'+'A') + t.key[1:]
			consider(t, folded, false)
		}
	}
	if bestLen < 0 {
		return conventionTarget{}, nil, false
	}
	if len(best) > 1 {
		names := make([]string, len(best))
		for i, b := range best {
			names[i] = b.display
		}
		sort.Strings(names)
		return conventionTarget{}, names, false
	}
	return best[0], nil, true
}

// boundaryOK reports whether the text after a matched candidate is a valid
// word boundary: end of name or an underscore for both styles, and a
// CamelCase boundary for CamelCase names.
func boundaryOK(rest, cand string, camel bool) bool {
	if rest == "" {
		return true
	}
	if !camel {
		return rest[0] == '_'
	}
	if rest[0] == '_' {
		return true
	}
	if !isUpperByte(rest[0]) {
		return false
	}
	last := cand[len(cand)-1]
	if !isUpperByte(last) {
		return true
	}
	return len(rest) > 1 && isLowerByte(rest[1])
}

func isUpperByte(c byte) bool { return c >= 'A' && c <= 'Z' }
func isLowerByte(c byte) bool { return c >= 'a' && c <= 'z' }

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
