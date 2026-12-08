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
	Upstream               *TraceUpstream `yaml:"upstream,omitempty" json:"upstream,omitempty"`
	Level                  string         `yaml:"level,omitempty" json:"level,omitempty"`
	DocumentID             string         `yaml:"document-id,omitempty" json:"document-id,omitempty"`
	IDPrefix               string         `yaml:"id-prefix,omitempty" json:"id-prefix,omitempty"`
	AdditionalStatusValues []string       `yaml:"additional-status-values,omitempty" json:"additional-status-values,omitempty"`
	DisjointCheck          []string       `yaml:"disjoint-check,omitempty" json:"disjoint-check,omitempty"`
	RequiresTraceFrom      []string       `yaml:"requires-trace-from,omitempty" json:"requires-trace-from,omitempty"`
	MandatoryDisposition   bool           `yaml:"mandatory-disposition,omitempty" json:"mandatory-disposition,omitempty"`
	External               bool           `yaml:"external,omitempty" json:"external,omitempty"`
	IgnoreStatus           bool           `yaml:"ignore-status,omitempty" json:"ignore-status,omitempty"`
	ImportedFrom           string         `yaml:"imported-from,omitempty" json:"imported-from,omitempty"`
}

// TraceUpstream declares the upstream source directories.
type TraceUpstream struct {
	Sources []string `yaml:"sources,omitempty" json:"sources,omitempty"`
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
	XReqmd      *XReqmd
	Meta        map[string]any
	Path        string
	Title       string
	SchemaTitle string
	Nodes       []*Node
	Properties  []string
	Synthetic   bool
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
// IsRoot is true when the document has no upstream sources (or is declared
// external). IsLeaf is true when no other document references it as an
// upstream source.
type DocBoundary struct {
	IsRoot bool
	IsLeaf bool
}

// ResolveUpstreamSource resolves one `x-reqmd.upstream.sources` entry declared
// by the document in docDir to the directory path it names. Relative sources
// are resolved against docDir ("../00-aspice/"); absolute sources name a
// directory directly. The result is cleaned so it compares equal to
// Document.Path.
func ResolveUpstreamSource(docDir, src string) string {
	if filepath.IsAbs(src) {
		return filepath.Clean(src)
	}
	return filepath.Clean(filepath.Join(filepath.Clean(docDir), src))
}

// ComputeDocBoundaries returns the boundary for each document directory path.
// A document is a root boundary when it has no upstream sources, or is
// declared external. A document is a leaf boundary when it is not referenced
// as an upstream source by any other document.
//
// This is the single implementation of boundary inference: the Pass 2 trace
// checks and the HTML export both read it, so they can never disagree. Keys
// are cleaned directory paths, matching Document.Path.
func ComputeDocBoundaries(docs []Document) map[string]DocBoundary {
	referenced := make(map[string]bool)
	for _, d := range docs {
		if d.XReqmd == nil || d.XReqmd.Upstream == nil {
			continue
		}
		for _, src := range d.XReqmd.Upstream.Sources {
			referenced[ResolveUpstreamSource(d.Path, src)] = true
		}
	}
	out := make(map[string]DocBoundary, len(docs))
	for _, d := range docs {
		dir := filepath.Clean(d.Path)
		b := DocBoundary{IsRoot: true, IsLeaf: true}
		if d.XReqmd != nil {
			if d.XReqmd.Upstream != nil && len(d.XReqmd.Upstream.Sources) > 0 {
				b.IsRoot = false
			}
			if d.XReqmd.External {
				b.IsRoot = true
			}
		}
		if referenced[dir] {
			b.IsLeaf = false
		}
		out[dir] = b
	}
	return out
}
