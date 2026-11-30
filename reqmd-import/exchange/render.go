package exchange

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// renderedItem is one resolved item, ready to render: its heading depth, its
// final reqmd ID (requirements only), the trace refs, and the remaining
// reqmd-block entries.
type renderedItem struct {
	Fields map[string]any
	Kind   string
	ID     string
	Title  string
	Status string
	Body   string
	Trace  []string
	Depth  int
}

// isRequirement reports whether the item renders a reqmd block. Only an
// explicit KindSection makes a section: the zero value is a requirement, so an
// item built without a kind can never silently lose its reqmd block.
func (i renderedItem) isRequirement() bool { return i.Kind != KindSection }

// reqmd:trace SW-IMP-005
// renderDocument renders a document: title, generated marker, optional
// preamble prose, then the items in the order given. Depth is carried per item,
// so a section's children must follow it in the slice.
func renderDocument(title, preamble string, items []renderedItem) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", escapeHeading(title))
	b.WriteString(GeneratedMarker)
	b.WriteString("\n\n")
	if preamble != "" {
		b.WriteString(preamble)
		b.WriteString("\n\n")
	}
	for _, it := range items {
		s, err := renderItem(it)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

// renderItem renders one item: heading, then (for a requirement) the reqmd
// block, then the body. Depth is the nesting level: 0 renders "##", 1 renders
// "###", and so on (reqmd accepts any heading level from h2 down). An item
// without a title renders as a plain prose block, which is how the headingless
// document preamble and untitled sections are represented.
//
// The block opens with ```yaml reqmd so editors and GitHub highlight the YAML;
// the parser accepts that variant and the bare ```reqmd alike.
func renderItem(it renderedItem) (string, error) {
	var b strings.Builder
	heading := strings.Repeat("#", 2+it.Depth)
	if it.Title != "" {
		if it.isRequirement() && it.ID != "" {
			fmt.Fprintf(&b, "%s %s: %s\n", heading, escapeHeading(it.ID), escapeHeading(it.Title))
		} else {
			fmt.Fprintf(&b, "%s %s\n", heading, escapeHeading(it.Title))
		}
	}
	if it.isRequirement() {
		b.WriteString("```yaml reqmd\n")
		if err := writeAttr(&b, it); err != nil {
			return "", fmt.Errorf("requirement %s: %w", it.ID, err)
		}
		b.WriteString("```\n")
		if it.Body != "" {
			b.WriteString("\n")
			b.WriteString(it.Body)
			b.WriteString("\n")
		}
		b.WriteString("\n")
		return b.String(), nil
	}
	if it.Body != "" {
		b.WriteString(it.Body)
		b.WriteString("\n\n")
	}
	return b.String(), nil
}

// writeAttr writes the reqmd-block body: status first, then the remaining
// attributes in sorted key order (deterministic output), then the trace list.
func writeAttr(b *strings.Builder, it renderedItem) error {
	if it.Status != "" {
		fmt.Fprintf(b, "status: %s\n", quoteIfNeeded(it.Status))
	}
	keys := make([]string, 0, len(it.Fields))
	for k := range it.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := writeAttrValue(b, k, it.Fields[k]); err != nil {
			return err
		}
	}
	writeRefList(b, "trace", it.Trace)
	return nil
}

func writeAttrValue(b *strings.Builder, key string, v any) error {
	switch val := v.(type) {
	case nil:
		return nil
	case string:
		fmt.Fprintf(b, "%s: %s\n", key, quoteIfNeeded(val))
		return nil
	case bool:
		fmt.Fprintf(b, "%s: %t\n", key, val)
		return nil
	case json.Number:
		fmt.Fprintf(b, "%s: %s\n", key, val.String())
		return nil
	case int, int64, float64:
		fmt.Fprintf(b, "%s: %v\n", key, val)
		return nil
	case []any:
		return writeList(b, key, val)
	case []string:
		items := make([]any, len(val))
		for i, s := range val {
			items[i] = s
		}
		return writeList(b, key, items)
	default:
		return fmt.Errorf("attribute %q: unsupported value type %T", key, v)
	}
}

func writeList(b *strings.Builder, key string, items []any) error {
	if len(items) == 0 {
		fmt.Fprintf(b, "%s: []\n", key)
		return nil
	}
	fmt.Fprintf(b, "%s:\n", key)
	for _, it := range items {
		s, err := scalar(it)
		if err != nil {
			return fmt.Errorf("attribute %q: %w", key, err)
		}
		fmt.Fprintf(b, "  - %s\n", s)
	}
	return nil
}

func scalar(v any) (string, error) {
	switch val := v.(type) {
	case string:
		return quoteIfNeeded(val), nil
	case bool:
		return strconv.FormatBool(val), nil
	case json.Number:
		return val.String(), nil
	case int, int64, float64:
		return fmt.Sprintf("%v", val), nil
	default:
		return "", fmt.Errorf("unsupported list item type %T", v)
	}
}

// writeRefList writes a YAML block list, or `key: []` when empty.
func writeRefList(b *strings.Builder, key string, refs []string) {
	if len(refs) == 0 {
		fmt.Fprintf(b, "%s: []\n", key)
		return
	}
	fmt.Fprintf(b, "%s:\n", key)
	for _, r := range refs {
		fmt.Fprintf(b, "  - %s\n", quoteIfNeeded(r))
	}
}

// quoteIfNeeded formats a value as a YAML scalar that reqmd reads back
// unchanged. A plain scalar is unsafe when it contains YAML punctuation, when
// it has leading or trailing whitespace, or when reqmd's attr scanner
// (internal/parser/attrscan.go, parseScalar) would retype it as null, a bool,
// or an integer — so all of those are double-quoted with the escapes that
// scanner understands. Over-quoting is harmless; under-quoting silently
// changes the value's type.
func quoteIfNeeded(s string) string {
	if plainScalarSafe(s) {
		return s
	}
	// Escape backslash first, then double-quote, then the control characters.
	// Backslash must be first so the backslashes introduced by the later passes
	// are not themselves re-escaped.
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	escaped = strings.ReplaceAll(escaped, "\n", `\n`)
	escaped = strings.ReplaceAll(escaped, "\t", `\t`)
	escaped = strings.ReplaceAll(escaped, "\r", `\r`)
	return `"` + escaped + `"`
}

// plainScalarSafe reports whether s can be written as a plain (unquoted) YAML
// scalar without changing its meaning for reqmd's attr scanner. The retype
// list must stay a superset of that scanner's parseScalar: if the scanner
// starts resolving something new to a non-string, a value that this function
// calls safe becomes corrupt.
func plainScalarSafe(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		switch r {
		case ':', '#', '"', '\'', '\n', '\t', '\r',
			'[', ']', '{', '}', ',', '&', '!', '%', '@', '`', '>', '|', '?':
			return false
		}
	}
	if s[0] == ' ' || s[0] == '\t' || s[0] == '-' || s[0] == '*' {
		return false
	}
	if s[len(s)-1] == ' ' || s[len(s)-1] == '\t' {
		return false
	}
	// Plain scalars the scanner resolves to a non-string type. Anything else
	// (including floats, which the scanner leaves as strings) stays plain.
	switch s {
	case "null", "Null", "NULL", "~",
		"true", "True", "TRUE", "false", "False", "FALSE":
		return false
	}
	if _, err := strconv.Atoi(s); err != nil {
		return true
	}
	return false
}

// headingEscaper escapes the characters that would start inline Markdown
// inside a generated heading. A symbol or package named `__init__` would
// otherwise parse as emphasis and vanish from the ID (`IMP-init-…`), breaking
// the document's id-prefix. A backslash before an ASCII punctuation character
// is a CommonMark escape, so the parsed heading text is identical to the
// authored one.
var headingEscaper = strings.NewReplacer(
	`\`, `\\`,
	"`", "\\`",
	"*", "\\*",
	"_", "\\_",
	"[", "\\[",
	"]", "\\]",
	"<", "\\<",
	">", "\\>",
	"&", "\\&",
	"!", "\\!",
	"~", "\\~",
)

func escapeHeading(s string) string { return headingEscaper.Replace(s) }
