// Package model defines the content tree for a parsed reqmd document
// (requirements and sections), the built-in attribute keys, and the shared
// helpers that graph checks and exporters operate on.

package model

import (
	"path/filepath"
	"strings"
)

// Kind discriminates the node types in a document's content tree.
type Kind int

const (
	// KindRequirement is a requirement: a heading followed by an attr
	// block. It is the zero value so existing Node literals that omit
	// Kind remain requirements.
	KindRequirement Kind = iota
	// KindSection is every non-requirement node: a heading without an attr
	// block, or the headingless prose block that precedes the first
	// heading. Whether a section behaves like a folder (children) or a
	// leaf prose block is derived from Children, never stored, so the kind
	// cannot flip when a subsection is added.
	KindSection
)

// String returns the lowercase display name used in text and JSON output.
func (k Kind) String() string {
	switch k {
	case KindRequirement:
		return "req"
	case KindSection:
		return "section"
	default:
		return ""
	}
}

// Node is a single content node in a parsed Markdown document. Every
// heading becomes a node; a node is a requirement iff it has an adjacent
// reqmd block. Prose and other blocks attach to the nearest open heading's
// Body. Nodes form a tree via Children, preserving document order.
type Node struct {
	Attrs        map[string]any
	ID           string
	Title        string
	ParentID     string
	Body         string
	Rationale    string
	Source       string
	Suppressions []string
	Children     []*Node
	// Line is the 1-based line of the heading in Source: the line a `#L<n>`
	// anchor needs. It is 0 when the node has no heading text to locate (a
	// headingless prose node, or a heading that declares nothing), so a report
	// never points a reader at a guessed line.
	Line  int
	Kind  Kind
	Level int
}

// ApplyAttrs installs a requirement's decoded reqmd block: the map becomes
// n.Attrs and the tool-owned suppression list moves out of it into
// n.Suppressions, so schema validation never sees it. Both parse paths (the
// goldmark block parser and the byte scanner) call this, so they cannot
// disagree about which keys are attributes.
func ApplyAttrs(n *Node, attrs map[string]any) {
	n.Attrs = attrs
	raw, ok := attrs[AttrSuppress]
	if !ok {
		return
	}
	if list, ok := raw.([]any); ok {
		for _, item := range list {
			if s, ok := item.(string); ok {
				n.Suppressions = append(n.Suppressions, s)
			}
		}
	}
	delete(attrs, AttrSuppress)
}

// XReqmd holds reqmd-specific directory metadata from schema.yaml.
// All fields map directly to the x-reqmd extension block.
type XReqmd struct {
	Upstream               []string `yaml:"upstream,omitempty" json:"upstream,omitempty"`
	Type                   string   `yaml:"type,omitempty" json:"type,omitempty"`
	DocumentID             string   `yaml:"document-id,omitempty" json:"document-id,omitempty"`
	IDPrefix               string   `yaml:"id-prefix,omitempty" json:"id-prefix,omitempty"`
	AdditionalStatusValues []string `yaml:"additional-status-values,omitempty" json:"additional-status-values,omitempty"`
	DisjointCheck          []string `yaml:"disjoint-check,omitempty" json:"disjoint-check,omitempty"`
	RequiresTraceFrom      []string `yaml:"requires-trace-from,omitempty" json:"requires-trace-from,omitempty"`
	MandatoryDisposition   bool     `yaml:"mandatory-disposition,omitempty" json:"mandatory-disposition,omitempty"`
	External               bool     `yaml:"external,omitempty" json:"external,omitempty"`
	IgnoreStatus           bool     `yaml:"ignore-status,omitempty" json:"ignore-status,omitempty"`
	ImportedFrom           string   `yaml:"imported-from,omitempty" json:"imported-from,omitempty"`
}

// CollectSectionPaths returns, for every requirement in the tree, the titles of
// its ancestor sections joined by " / " (empty when it has none). It is the one
// implementation of "where does this requirement sit in the document?" shared by
// the NDJSON export (the section_path column) and the baseline diff (a parent
// delta), so the two can never disagree.
func CollectSectionPaths(nodes []*Node) map[string]string {
	out := make(map[string]string)
	var walk func(nodes []*Node, path []string)
	walk = func(nodes []*Node, path []string) {
		for _, n := range nodes {
			if n.Kind == KindRequirement {
				out[n.ID] = strings.Join(path, sectionPathSeparator)
				walk(n.Children, path)
				continue
			}
			if n.Title == "" {
				walk(n.Children, path)
				continue
			}
			walk(n.Children, append(path, n.Title))
		}
	}
	walk(nodes, nil)
	return out
}

// sectionPathSeparator joins ancestor section titles in a section path.
const sectionPathSeparator = " / "

// Document groups all content sharing a single schema.yaml. Nodes holds
// the ordered content tree; every heading in every .md file is a node
// except the first file's level-1 document title (see parser). Title is the
// first file's h1 heading, when present, and SchemaTitle is the compiled
// schema's `$id`/`title` spelling used when the file carries no h1.
//
// Synthetic marks documents that do not originate from authored Markdown
// on disk — currently the pseudo-document of verification results
// synthesized by internal/verify, later also synthesized test cases. Nodes
// of a synthetic document carry no schema, no ID prefix, and no source file
// that tooling may rewrite (e.g. repin must skip them).
type Document struct {
	XReqmd        *XReqmd
	ItemRefFields []ItemRefField
	Meta          map[string]any
	Path          string
	Title         string
	SchemaTitle   string
	Nodes         []*Node
	Properties    []string
	Synthetic     bool
}

// Requirements returns all requirement-kind nodes in document order
// (depth-first). The returned pointers reference the tree itself, so
// in-place mutation updates the document.
func (d *Document) Requirements() []*Node {
	return CollectRequirements(d.Nodes)
}

// CollectRequirements walks a node tree depth-first and returns all
// requirement-kind nodes in document order.
func CollectRequirements(nodes []*Node) []*Node {
	var out []*Node
	var walk func(n *Node)
	walk = func(n *Node) {
		if n.Kind == KindRequirement {
			out = append(out, n)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return out
}

// DocBoundary describes a document directory's position in the V-model chain.
// IsRoot is true when the document declares no upstream tokens (or is declared
// external). IsLeaf is true when no other distinct document resolves one of
// its upstream tokens to this document.
type DocBoundary struct {
	IsRoot bool
	IsLeaf bool
}

// TokenIndex resolves document-id and type tokens to document indices. Only
// declared document-id values participate in token-id resolution; a type token
// resolves to every document declaring that type. The first declaration of a
// document-id wins, matching the graph's reference resolution.
type TokenIndex struct {
	byID   map[string]int
	byType map[string][]int
}

// NewTokenIndex builds a token resolver over docs.
func NewTokenIndex(docs []Document) *TokenIndex {
	ti := &TokenIndex{
		byID:   make(map[string]int, len(docs)),
		byType: make(map[string][]int, len(docs)),
	}
	for i := range docs {
		xr := docs[i].XReqmd
		if xr == nil {
			continue
		}
		if id := xr.DocumentID; id != "" {
			if _, exists := ti.byID[id]; !exists {
				ti.byID[id] = i
			}
		}
		if typ := xr.Type; typ != "" {
			ti.byType[typ] = append(ti.byType[typ], i)
		}
	}
	return ti
}

// IsDocumentID reports whether token names a declared document-id (as opposed
// to a type token).
func (ti *TokenIndex) IsDocumentID(token string) bool {
	if ti == nil {
		return false
	}
	_, ok := ti.byID[token]
	return ok
}

// Resolve returns the document indices matched by one token: the exact
// document-id first, otherwise every document declaring that type. Nil means
// the token is unresolved.
func (ti *TokenIndex) Resolve(token string) []int {
	if ti == nil {
		return nil
	}
	if idx, ok := ti.byID[token]; ok {
		return []int{idx}
	}
	if docs := ti.byType[token]; len(docs) > 0 {
		return docs
	}
	return nil
}

// ComputeDocBoundaries returns the boundary for each document directory path.
// A document is a root boundary when it declares no upstream tokens, or is
// declared external; unresolved tokens do not turn a document into a root. A
// document is a leaf boundary when no other distinct document resolves one of
// its upstream tokens to it (self-edges are excluded).
//
// This is the single implementation of boundary inference: the Pass 2 trace
// checks and the HTML export both read it, so they can never disagree. Keys
// are cleaned directory paths, matching Document.Path.
func ComputeDocBoundaries(docs []Document) map[string]DocBoundary {
	index := NewTokenIndex(docs)
	referenced := make(map[string]bool)
	for i := range docs {
		d := &docs[i]
		if d.XReqmd == nil {
			continue
		}
		selfDir := filepath.Clean(d.Path)
		for _, token := range d.XReqmd.Upstream {
			for _, target := range index.Resolve(token) {
				dir := filepath.Clean(docs[target].Path)
				if dir == selfDir {
					continue
				}
				referenced[dir] = true
			}
		}
	}
	out := make(map[string]DocBoundary, len(docs))
	for i := range docs {
		d := &docs[i]
		dir := filepath.Clean(d.Path)
		b := DocBoundary{IsRoot: true, IsLeaf: !referenced[dir]}
		if d.XReqmd != nil {
			if len(d.XReqmd.Upstream) > 0 {
				b.IsRoot = false
			}
			if d.XReqmd.External {
				b.IsRoot = true
			}
		}
		out[dir] = b
	}
	return out
}
