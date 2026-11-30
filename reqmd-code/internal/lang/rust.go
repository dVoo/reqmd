package lang

import (
	"regexp"
	"strings"

	"github.com/dVoo/reqmd/reqmd-code/internal/model"

	sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_rust "github.com/tree-sitter/tree-sitter-rust/bindings/go"
)

// specRust is Rust. A function_item is captured once whether it is a free
// function, an impl method or a trait's default method; its member rule
// promotes the last two to methods from the exact declaration_list parent
// chain. Trait method signatures are function_signature_items, which only the
// trait-anchored pattern sees. Items nested in a function body are
// function-scoped and rejected, and isTest marks inline `#[test]` items, whose
// attribute no query captures.
var specRust = newSpec("rust", []string{".rs"},
	sitter.NewLanguage(tree_sitter_rust.Language()), "queries/rust.scm",
	[]kindRule{
		{decl: "method.decl", name: "method.name", kind: model.SymbolMethod,
			receiver: rustReceiver},
		{decl: "func.decl", name: "func.name", kind: model.SymbolFunction,
			receiver: rustReceiver,
			member: &memberRule{
				kind:       model.SymbolMethod,
				body:       "declaration_list",
				containers: []string{"impl_item", "trait_item"},
			}},
		{decl: "type.decl", name: "type.name", kind: model.SymbolType, reject: []string{"function_item"}},
		{decl: "const.decl", name: "const.name", kind: model.SymbolConst, reject: []string{"function_item"}},
		{decl: "var.decl", name: "var.name", kind: model.SymbolVar, reject: []string{"function_item"}},
	},
	pkgRule{fromFile: true},
	docSpec{classify: rustDoc},
	rustIsTest,
)

// rustReceiver returns a method's owner: the trait name for a trait item, or
// the base type of an impl block (`impl crate::Foo<T>` -> Foo).
func rustReceiver(methodNode *sitter.Node, src []byte) string {
	for p := methodNode.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "trait_item":
			return captureText(p.ChildByFieldName("name"), src)
		case "impl_item":
			typ := p.ChildByFieldName("type")
			for n := typ; n != nil; {
				switch n.Kind() {
				case "type_identifier":
					return n.Utf8Text(src)
				case "scoped_type_identifier":
					n = n.ChildByFieldName("name")
				default:
					var next *sitter.Node
					for i := uint(0); i < n.ChildCount(); i++ {
						if c := n.Child(i); c.IsNamed() {
							next = c
							break
						}
					}
					n = next
				}
			}
			return captureText(typ, src)
		}
	}
	return ""
}

// testAttrRe matches a test attribute, including common paths such as
// `#[tokio::test]`; it deliberately does not match `#[cfg(test)]`.
var testAttrRe = regexp.MustCompile(`^#\[\s*(?:[A-Za-z0-9_]+::)*test(?:\s*\([\s\S]*\))?\s*\]$`)

// rustIsTest reports whether the item carries a `#[test]` attribute, walking
// the same sibling run the doc binder walks.
func rustIsTest(node *sitter.Node, src []byte) bool {
	for prev := node.PrevSibling(); prev != nil; prev = prev.PrevSibling() {
		text := strings.TrimSpace(prev.Utf8Text(src))
		switch prev.Kind() {
		case "attribute_item":
			if strings.HasPrefix(text, "#![") {
				return false
			}
			if testAttrRe.MatchString(text) {
				return true
			}
		case "line_comment", "block_comment":
			if strings.HasPrefix(text, "//!") || strings.HasPrefix(text, "/*!") {
				return false
			}
		default:
			return false
		}
	}
	return false
}

// enclosingNamedType returns a receiver resolver: walk up to the nearest
// ancestor of one of the given kinds and return its `name` field.
func enclosingNamedType(kinds ...string) func(n *sitter.Node, src []byte) string {
	return func(n *sitter.Node, src []byte) string {
		for p := n.Parent(); p != nil; p = p.Parent() {
			for _, k := range kinds {
				if p.Kind() == k {
					return captureText(p.ChildByFieldName("name"), src)
				}
			}
		}
		return ""
	}
}
