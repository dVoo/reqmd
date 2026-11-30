package lang

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// bind returns the cleaned doc comment immediately preceding node: the run of
// doc siblings walked backwards, joined top-to-bottom, plus the body docstring
// when the language has one.
func (d docSpec) bind(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	start := node
	if d.start != nil {
		if s := d.start(node); s != nil {
			start = s
		}
	}
	var parts []string
	for prev := start.PrevSibling(); prev != nil; prev = prev.PrevSibling() {
		kind, text := d.classify(prev, src)
		if kind == docBoundary {
			break
		}
		if kind == docPart {
			parts = append(parts, text)
		}
	}
	// Walked backwards; reverse into source order.
	slices.Reverse(parts)
	doc := strings.Join(parts, "\n")
	if !d.docstring {
		return doc
	}
	body := extractDocstring(node, src)
	switch {
	case doc == "":
		return body
	case body == "":
		return doc
	}
	return doc + "\n\n" + body
}

// trimBlankEnds drops blank lines at the start and end of lines.
func trimBlankEnds(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// commentNode classifies a plain `//`-or-block comment sibling.
// goDoc is the Go comment classifier: `//` and `/* */` siblings.
func goDoc(n *sitter.Node, src []byte) (docKind, string) {
	kind := n.Kind()
	if kind != "comment" && kind != "block_comment" {
		return docBoundary, ""
	}
	return docPart, cleanGoComment(n.Utf8Text(src), kind)
}

// cleanGoComment strips Go comment markers and trims per-line trailing
// whitespace. `///` godoc lines are reduced to `//` form so callers don't need
// to know about that distinction.
func cleanGoComment(text, kind string) string {
	lines := strings.Split(text, "\n")
	switch kind {
	case "comment":
		for i, ln := range lines {
			ln = strings.TrimPrefix(ln, "///")
			ln = strings.TrimPrefix(ln, "//")
			// Drop the one conventional space after the marker, but keep a
			// second one: gofmt writes doc code blocks as `//\tcode` or
			// `//    code`, and both must survive as indented Markdown.
			if len(ln) >= 2 && ln[0] == ' ' && ln[1] != ' ' {
				ln = ln[1:]
			}
			lines[i] = strings.TrimRight(ln, " \t\r")
		}
	case "block_comment":
		// /* ... */: drop the delimiters, keep interior lines.
		if len(lines) > 0 {
			lines[0] = strings.TrimPrefix(lines[0], "/*")
		}
		if len(lines) > 0 {
			last := lines[len(lines)-1]
			lines[len(lines)-1] = strings.TrimSuffix(last, "*/")
		}
		for i, ln := range lines {
			lines[i] = strings.TrimRight(ln, " \t\r")
		}
	}
	return strings.Join(trimBlankEnds(lines), "\n")
}

// cDoc is the C/C++ comment classifier: block comments arrive as a single
// `comment` node, indistinguishable by kind from `//` ones.
func cDoc(n *sitter.Node, src []byte) (docKind, string) {
	if n.Kind() != "comment" {
		return docBoundary, ""
	}
	return docPart, cleanCComment(n.Utf8Text(src))
}

// cleanCComment strips a C/C++ comment marker and trims per-line whitespace.
// `//` and `/* */` share one node kind, so the leading delimiter decides. The
// conventional single space after the marker (`// foo` -> `foo`) is dropped,
// as is per-line indentation inside block comments.
func cleanCComment(text string) string {
	lines := strings.Split(text, "\n")
	if strings.HasPrefix(text, "/*") {
		if len(lines) > 0 {
			lines[0] = strings.TrimPrefix(lines[0], "/*")
		}
		if len(lines) > 0 {
			lines[len(lines)-1] = strings.TrimSuffix(lines[len(lines)-1], "*/")
		}
	} else {
		for i, ln := range lines {
			lines[i] = strings.TrimPrefix(ln, "//")
		}
	}
	for i, ln := range lines {
		lines[i] = strings.TrimSpace(ln)
	}
	return strings.Join(trimBlankEnds(lines), "\n")
}

// rustDoc is the Rust comment classifier: attributes sit between the doc
// comment and the item and are stepped over, while inner attributes (`#![...]`)
// and inner docs (`//!`, `/*!`) belong to the enclosing module and are a
// boundary.
func rustDoc(n *sitter.Node, src []byte) (docKind, string) {
	text := strings.TrimSpace(n.Utf8Text(src))
	switch n.Kind() {
	case "attribute_item":
		if strings.HasPrefix(text, "#![") {
			return docBoundary, ""
		}
		return docSkip, ""
	case "line_comment", "block_comment":
		if strings.HasPrefix(text, "//!") || strings.HasPrefix(text, "/*!") {
			return docBoundary, ""
		}
		return docPart, cleanRustComment(n.Utf8Text(src))
	}
	return docBoundary, ""
}

// cleanRustComment strips Rust comment markers. Both `//`-style (including doc
// forms `///` and `//!`) and `/* ... */`-style (including `/**` and `/*!`) are
// accepted; the conventional single space after the marker is dropped.
func cleanRustComment(text string) string {
	lines := strings.Split(text, "\n")
	if strings.HasPrefix(text, "/*") {
		// Doc forms `/**` and `/*!` carry an extra marker character that is
		// stripped alongside the opening `/*`.
		if len(lines) > 0 {
			lines[0] = strings.TrimPrefix(lines[0], "/**")
			lines[0] = strings.TrimPrefix(lines[0], "/*!")
			lines[0] = strings.TrimPrefix(lines[0], "/*")
		}
		if len(lines) > 0 {
			lines[len(lines)-1] = strings.TrimSuffix(lines[len(lines)-1], "*/")
		}
	} else {
		// Try the doc markers first so their longer prefixes win.
		for i, ln := range lines {
			for _, marker := range []string{"///", "//!"} {
				ln = strings.TrimPrefix(ln, marker)
			}
			lines[i] = strings.TrimPrefix(ln, "//")
		}
	}
	for i, ln := range lines {
		lines[i] = strings.TrimSpace(ln)
	}
	return strings.Join(trimBlankEnds(lines), "\n")
}

// pythonDoc is the Python comment classifier: a `#` line comment.
func pythonDoc(n *sitter.Node, src []byte) (docKind, string) {
	if n.Kind() != "comment" {
		return docBoundary, ""
	}
	return docPart, cleanPythonComment(n.Utf8Text(src))
}

// cleanPythonComment strips the leading `#` and trims each line. Python's
// comment grammar produces one node per line, so this is a thin per-line pass.
func cleanPythonComment(text string) string {
	lines := strings.Split(text, "\n")
	for i, ln := range lines {
		ln = strings.TrimPrefix(ln, "#")
		// Drop the conventional single space after `#` (e.g. `# foo` -> `foo`).
		ln = strings.TrimLeft(ln, " \t")
		lines[i] = strings.TrimRight(ln, " \t")
	}
	return strings.Join(trimBlankEnds(lines), "\n")
}

// pythonDecorated returns the decorator wrapper around a decorated definition,
// so BindDoc walks from the wrapper (decorators are its siblings, not the inner
// definition's).
func pythonDecorated(n *sitter.Node) *sitter.Node {
	if parent := n.Parent(); parent != nil && parent.Kind() == "decorated_definition" {
		return parent
	}
	return nil
}

// extractDocstring returns the cleaned docstring of a function_definition or
// class_definition node, or "" when the node has no docstring. The shape is:
//
//	function_definition
//	  body: (block
//	    (expression_statement
//	      (string)))
//
// Any unexpected AST shape returns "" rather than panicking.
func extractDocstring(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	body := node.ChildByFieldName("body")
	if body == nil || body.Kind() != "block" {
		return ""
	}
	first := body.Child(0)
	if first == nil || first.Kind() != "expression_statement" {
		return ""
	}
	var stringNode *sitter.Node
	for i := range first.ChildCount() {
		if c := first.Child(i); c.Kind() == "string" {
			stringNode = c
			break
		}
	}
	if stringNode == nil {
		return ""
	}
	return stripDocstringDelimiters(stringNode.Utf8Text(src))
}

// stripDocstringDelimiters removes the leading prefix letters (r, b, u, f, in
// any case-insensitive combination) and the surrounding triple-quote
// delimiters from a docstring literal, then trims each line. Returns "" if the
// input is too short to contain the delimiters.
func stripDocstringDelimiters(raw string) string {
	i := 0
	for i < len(raw) && raw[i] != '"' && raw[i] != '\'' {
		i++
	}
	body := raw[i:]
	if len(body) < 6 {
		return ""
	}
	quote := body[0]
	if body[0] != body[1] || body[1] != body[2] ||
		body[len(body)-1] != quote || body[len(body)-2] != quote || body[len(body)-3] != quote {
		return ""
	}
	lines := strings.Split(body[3:len(body)-3], "\n")
	for i, ln := range lines {
		lines[i] = strings.TrimSpace(ln)
	}
	return strings.Join(trimBlankEnds(lines), "\n")
}
