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
	"slices"
	"sort"
	"sync"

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
	text   string // embedded query source
	rules  []kindRule
	pkg    pkgRule
	doc    docSpec
	isTest func(n *sitter.Node, src []byte) bool // marks inline tests no query captures

	// The query is compiled on first use, not at init: compiling one costs
	// milliseconds, and a run that extracts only Go should not pay for C,
	// C++, Python and Rust. It is still compiled once per process.
	once  sync.Once
	query *sitter.Query
	caps  int // capture count of query
}

// kindRule maps one `@X.decl` / `@X.name` capture pair to a symbol kind. Rules
// are tried in order; the first rule whose decl capture is present in a match
// claims it. Every query captures each declaration node once, so no match ever
// competes with another for the same node.
type kindRule struct {
	decl, name  string
	declIdx     int
	nameIdx     int
	kind        model.SymbolKind
	reject      []string // ancestor node kinds that make the decl non-top-level
	rejectBlank bool     // also drop the `_` blank identifier
	receiver    func(n *sitter.Node, src []byte) string
	member      *memberRule // promote the decl to a member of an enclosing container
}

// memberRule promotes a decl that its rule captures as a plain declaration to a
// member symbol when the decl sits at the bottom of a container body:
//
//	container -> body -> (skip*)-> decl
//
// The chain is exact, never an ancestor walk, so a function nested in a method
// body — or in any other nested body — keeps its plain kind.
type memberRule struct {
	kind          model.SymbolKind // kind to promote to, e.g. model.SymbolMethod
	skip          []string         // wrapper kinds between the body node and the decl
	body          string           // body node kind the decl must be a direct child of
	containers    []string         // container kinds that must own that body node
	receiverField string           // container field holding the receiver; "" = rule.receiver
}

// container returns the container node when decl sits exactly inside one of the
// member rule's container bodies, or nil.
func (m *memberRule) container(decl *sitter.Node) *sitter.Node {
	body := decl.Parent()
	for body != nil && slices.Contains(m.skip, body.Kind()) {
		body = body.Parent()
	}
	if body == nil || body.Kind() != m.body {
		return nil
	}
	container := body.Parent()
	if container == nil || !slices.Contains(m.containers, container.Kind()) {
		return nil
	}
	return container
}

// classify returns the kind and receiver of a decl this rule captured. A rule
// without a member rule claims members outright, so the resolver (when there is
// one) always supplies the receiver. A rule with a member rule claims a member
// only when the decl sits inside one of that rule's containers; otherwise the
// decl keeps the plain kind and has no receiver, because the resolver describes
// the container and not the nested declaration.
func (r *kindRule) classify(decl *sitter.Node, src []byte) (model.SymbolKind, string) {
	if r.member == nil {
		if r.receiver == nil {
			return r.kind, ""
		}
		return r.kind, r.receiver(decl, src)
	}
	container := r.member.container(decl)
	if container == nil {
		return r.kind, ""
	}
	if r.member.receiverField != "" {
		return r.member.kind, captureText(container.ChildByFieldName(r.member.receiverField), src)
	}
	if r.receiver != nil {
		return r.member.kind, r.receiver(decl, src)
	}
	return r.member.kind, ""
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
// and panics at init. isTest, when non-nil, marks symbols whose test status the
// query cannot capture (Rust's `#[test]` attribute).
// newSpec describes a language. It reads the embedded query and checks the
// parts that are cheap to check; the query itself is compiled on first use, so
// a run that touches one language does not pay for the other four. A bad query
// or an unknown capture is a programming error and panics on first use.
func newSpec(name string, exts []string, grammar *sitter.Language, queryFile string, rules []kindRule, pkg pkgRule, doc docSpec, isTest func(n *sitter.Node, src []byte) bool) *Spec {
	raw, err := queryFS.ReadFile(queryFile)
	if err != nil {
		panic(fmt.Sprintf("lang %s: read query: %v", name, err))
	}
	if len(raw) == 0 || doc.classify == nil {
		panic(fmt.Sprintf("lang %s: query is empty or docSpec has no classify", name))
	}
	return &Spec{
		name:   name,
		exts:   exts,
		built:  grammar,
		text:   string(raw),
		rules:  rules,
		pkg:    pkg,
		doc:    doc,
		isTest: isTest,
	}
}

// prepare compiles the query and resolves every capture name to its index, once
// per process. Parse calls it; nothing else needs to.
func (s *Spec) prepare() {
	s.once.Do(func() {
		q, qerr := sitter.NewQuery(s.built, s.text)
		if qerr != nil {
			panic(fmt.Sprintf("lang %s: compile query: %v", s.name, qerr))
		}
		s.query = q
		s.caps = len(q.CaptureNames())
		if s.caps > maxCaptures {
			panic(fmt.Sprintf("lang %s: %d captures exceeds maxCaptures (%d)", s.name, s.caps, maxCaptures))
		}
		idx := make(map[string]int, s.caps)
		for i, n := range q.CaptureNames() {
			idx[n] = i
		}
		lookup := func(capture string) int {
			i, ok := idx[capture]
			if !ok {
				panic(fmt.Sprintf("lang %s: query has no capture %q", s.name, capture))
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
	})
}

// Name returns the canonical language identifier.
func (s *Spec) Name() string { return s.name }

// Extensions returns the file extensions this language claims.
func (s *Spec) Extensions() []string { return s.exts }

// grammar returns the compiled tree-sitter language.
func (s *Spec) grammar() *sitter.Language { return s.built }

// queryText returns the embedded query source. Only tests use it.
func (s *Spec) queryText() string {
	return s.text
}

// bindDoc returns the cleaned doc comment immediately preceding node.
func (s *Spec) bindDoc(node *sitter.Node, src []byte) string {
	return s.doc.bind(node, src)
}

// Parse parses src and returns the file's top-level symbols in source order.
// It is safe to call concurrently: the grammar and query are read-only after
// init, and every call gets its own parser and cursor.
func (s *Spec) Parse(file string, src []byte) ([]model.Symbol, error) {
	s.prepare()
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
		if hasAncestorKind(decl, rule.reject...) {
			continue
		}
		name := captureText(caps[rule.nameIdx], src)
		if name == "" || (rule.rejectBlank && name == "_") {
			continue
		}
		kind, recv := rule.classify(decl, src)
		sym := model.Symbol{
			File:      file,
			Package:   pkg,
			Kind:      kind,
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
