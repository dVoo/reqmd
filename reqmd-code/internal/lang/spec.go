// Package lang holds one table-driven source-language extractor: the five
// supported languages are data (`Spec`s) walked by a single Parse, not five
// hand-written plugins.
//
// To add a language, add a file with a `newSpec` call describing its grammar,
// query, capture-to-kind rules and doc-comment shape, and append it to `all`.
package lang

import (
	"embed"
	"fmt"
	"sort"

	"github.com/dVoo/reqmd/reqmd-code/internal/model"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

//go:embed queries/*.scm
var queryFS embed.FS

// maxCaptures bounds the per-match capture scratch. Exceeding it is a
// programming error in a query, caught at init.
const maxCaptures = 16

// Spec is one language: its grammar, its query, and the rules that turn a
// query match into a model.Symbol.
type Spec struct {
	name   string
	exts   []string
	built  *sitter.Language
	query  *sitter.Query
	caps   int // capture count of query
	rules  []kindRule
	pkg    pkgRule
	doc    docSpec
	dedupe bool // skip a second symbol for an already-emitted decl node
	isTest func(n *sitter.Node, src []byte) bool
}

// kindRule maps one `@X.decl` / `@X.name` capture pair to a symbol kind.
// Rules are tried in order, so the first matching decl capture wins; that is
// how method precedence over plain functions is expressed.
type kindRule struct {
	decl, name  string
	declIdx     int
	nameIdx     int
	kind        model.SymbolKind
	reject      []string // ancestor node kinds that make the decl non-top-level
	rejectBlank bool     // also drop the `_` blank identifier
	receiver    func(n *sitter.Node, src []byte) string
	primary     bool // wins over a later rule matching the same decl node
}

// pkgRule says where Symbol.Package comes from: a query capture (Go's package
// clause) or the file's basename (every other language).
type pkgRule struct {
	capture  string
	capIdx   int
	fromFile bool
}

// docSpec says which preceding siblings are doc comments and how to clean
// them.
type docSpec struct {
	start     func(n *sitter.Node) *sitter.Node // optional: start the walk here
	classify  func(n *sitter.Node, src []byte) (docKind, string)
	docstring bool // also append the body docstring (Python)
}

type docKind int

const (
	docBoundary docKind = iota // not a doc sibling: stop walking
	docSkip                    // not doc, but not a boundary either (Rust attributes)
	docPart                    // part of the doc comment
)

// newSpec compiles a language's query and resolves every capture name to its
// index, so Parse never looks a name up. Any mismatch is a programming error
// and panics at init.
func newSpec(name string, exts []string, grammar *sitter.Language, queryFile string, rules []kindRule, pkg pkgRule, doc docSpec) *Spec {
	text, err := queryFS.ReadFile(queryFile)
	if err != nil {
		panic(fmt.Sprintf("lang %s: read query: %v", name, err))
	}
	q, qerr := sitter.NewQuery(grammar, string(text))
	if qerr != nil {
		panic(fmt.Sprintf("lang %s: compile query: %v", name, qerr))
	}
	s := &Spec{
		name:  name,
		exts:  exts,
		built: grammar,
		query: q,
		caps:  len(q.CaptureNames()),
		rules: rules,
		pkg:   pkg,
		doc:   doc,
	}
	if s.caps > maxCaptures {
		panic(fmt.Sprintf("lang %s: %d captures exceeds maxCaptures (%d)", name, s.caps, maxCaptures))
	}
	idx := make(map[string]int, s.caps)
	for i, n := range q.CaptureNames() {
		idx[n] = i
	}
	lookup := func(capture string) int {
		i, ok := idx[capture]
		if !ok {
			panic(fmt.Sprintf("lang %s: query has no capture %q", name, capture))
		}
		return i
	}
	for i := range s.rules {
		s.rules[i].declIdx = lookup(s.rules[i].decl)
		s.rules[i].nameIdx = lookup(s.rules[i].name)
	}
	s.pkg.capIdx = -1
	if s.pkg.capture != "" {
		s.pkg.capIdx = lookup(s.pkg.capture)
	}
	return s
}

// Name returns the canonical language identifier.
func (s *Spec) Name() string { return s.name }

// Extensions returns the file extensions this language claims.
func (s *Spec) Extensions() []string { return s.exts }

// grammar returns the compiled tree-sitter language.
func (s *Spec) grammar() *sitter.Language { return s.built }

// queryText returns the embedded query source. Only tests use it.
func (s *Spec) queryText() string {
	text, err := queryFS.ReadFile("queries/" + s.name + ".scm")
	if err != nil {
		return ""
	}
	return string(text)
}

// bindDoc returns the cleaned doc comment immediately preceding node.
func (s *Spec) bindDoc(node *sitter.Node, src []byte) string {
	return s.doc.bind(node, src)
}

// Parse parses src and returns the file's top-level symbols in source order.
// It is safe to call concurrently: the grammar and query are read-only after
// init, and every call gets its own parser and cursor.
func (s *Spec) Parse(file string, src []byte) ([]model.Symbol, error) {
	parser := sitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(s.built); err != nil {
		return nil, err
	}
	tree := parser.Parse(src, nil)
	if tree == nil {
		return nil, nil
	}
	defer tree.Close()
	root := tree.RootNode()

	pkg := ""
	if s.pkg.fromFile {
		pkg = moduleNameFromFile(file)
	}

	// A primary rule (a method) claims its decl node; a second cursor pass is
	// needed to know which nodes those are before dispatching, because a
	// method's node also matches the bare function pattern.
	var winners map[uintptr]struct{}
	if s.hasPrimary() {
		winners = s.collectPrimary(root, src)
	}

	var seen map[uintptr]struct{}
	if s.dedupe {
		seen = make(map[uintptr]struct{})
	}

	var out []model.Symbol
	qc := sitter.NewQueryCursor()
	defer qc.Close()
	matches := qc.Matches(s.query, root, src)
	for {
		m := matches.Next()
		if m == nil {
			break
		}
		var caps [maxCaptures]*sitter.Node
		for i := range m.Captures {
			caps[m.Captures[i].Index] = &m.Captures[i].Node
		}

		if s.pkg.capIdx >= 0 && caps[s.pkg.capIdx] != nil {
			if pkg == "" {
				pkg = caps[s.pkg.capIdx].Utf8Text(src)
			}
			continue
		}

		rule := s.match(caps)
		if rule == nil {
			continue
		}
		decl := caps[rule.declIdx]
		if winners != nil && !rule.primary {
			if _, won := winners[decl.Id()]; won {
				continue
			}
		}
		if hasAncestorKind(decl, rule.reject...) {
			continue
		}
		name := captureText(caps[rule.nameIdx], src)
		if name == "" || (rule.rejectBlank && name == "_") {
			continue
		}
		if seen != nil {
			if _, dup := seen[decl.Id()]; dup {
				continue
			}
			seen[decl.Id()] = struct{}{}
		}
		recv := ""
		if rule.receiver != nil {
			recv = rule.receiver(decl, src)
		}
		sym := model.Symbol{
			File:      file,
			Package:   pkg,
			Kind:      rule.kind,
			Name:      name,
			Receiver:  recv,
			Doc:       s.bindDoc(decl, src),
			StartLine: int(decl.StartPosition().Row) + 1,
			EndLine:   int(decl.EndPosition().Row) + 1,
		}
		if s.isTest != nil {
			sym.IsTest = s.isTest(decl, src)
		}
		out = append(out, sym)
	}

	// The query visits nodes in pre-order; sort defensively so a reordering
	// binding cannot change the output.
	sort.Slice(out, func(i, j int) bool { return out[i].StartLine < out[j].StartLine })
	return out, nil
}

// match returns the first rule whose decl capture is present in the match.
func (s *Spec) match(caps [maxCaptures]*sitter.Node) *kindRule {
	for i := range s.rules {
		if caps[s.rules[i].declIdx] != nil {
			return &s.rules[i]
		}
	}
	return nil
}

func (s *Spec) hasPrimary() bool {
	for i := range s.rules {
		if s.rules[i].primary {
			return true
		}
	}
	return false
}

// collectPrimary returns the decl node ids claimed by primary rules.
func (s *Spec) collectPrimary(root *sitter.Node, src []byte) map[uintptr]struct{} {
	out := make(map[uintptr]struct{})
	qc := sitter.NewQueryCursor()
	defer qc.Close()
	matches := qc.Matches(s.query, root, src)
	for {
		m := matches.Next()
		if m == nil {
			break
		}
		var caps [maxCaptures]*sitter.Node
		for i := range m.Captures {
			caps[m.Captures[i].Index] = &m.Captures[i].Node
		}
		if rule := s.match(caps); rule != nil && rule.primary {
			out[caps[rule.declIdx].Id()] = struct{}{}
		}
	}
	return out
}
