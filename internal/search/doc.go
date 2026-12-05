// Package search provides the cross-document projection of requirements into
// flat search records, a pure-Go BM25 text index over them, and the query and
// response contracts shared by `reqmd serve`'s /api/search and the static HTML
// export.
//
// It imports internal/model only: schema knowledge never reaches the search
// layer, and the verification verdict arrives through Doc.Verdict.
package search

import (
	"sort"
	"strings"
	"unicode"

	"github.com/dVoo/reqmd/internal/model"
)

// Record is one requirement's flattened, searchable form.
type Record struct {
	Key       string
	ID        string
	DocID     string
	DocTitle  string
	Level     string
	Status    string
	Verdict   string
	Title     string
	Body      string
	Rationale string
	AttrsText string
	AttrTags  []string
	Href      string
}

// Doc is the document context a requirement is projected into. Href and
// Verdict may be nil (then Href is "" and Verdict is "none").
type Doc struct {
	ID      string
	Title   string
	Level   string
	Href    func(reqID string) string
	Verdict func(reqID string) string
}

// VerdictOf reports a requirement's verification state in record spelling: the
// graph spells "no verdict" empty, the record and the client spell it "none".
func (d Doc) VerdictOf(reqID string) string {
	if d.Verdict == nil {
		return verdictNone
	}
	if v := d.Verdict(reqID); v != "" {
		return v
	}
	return verdictNone
}

// Limits on the retained prose: the index is resident, so the body is capped at
// a couple of pages of plain text and the rationale at a paragraph.
const (
	recordBodyLimit      = 2000
	recordRationaleLimit = 500
)

// verdictNone is the record spelling of "no verification state" (the graph
// reports that case as an empty string).
const verdictNone = "none"

// attrImported marks a requirement imported from source code; imported proxies
// are never indexed.
const attrImported = "x-reqmd.imported"

// Synthetic-ID prefixes: verification results and test cases are tool output,
// not authored requirements.
const (
	resultPrefix   = "RESULT:"
	testCasePrefix = "TC:"
)

// RecordFrom projects one content node. ok is false for sections, synthetic
// RESULT:/TC: nodes, and requirements with x-reqmd.imported == true.
func RecordFrom(d Doc, n *model.Node) (Record, bool) {
	if n == nil || n.Kind != model.KindRequirement {
		return Record{}, false
	}
	if strings.HasPrefix(n.ID, resultPrefix) || strings.HasPrefix(n.ID, testCasePrefix) {
		return Record{}, false
	}
	if isImported(n.Attrs) {
		return Record{}, false
	}

	attrsText, attrTags := projectAttrs(n.Attrs)
	rec := Record{
		Key:       recordKey(d, n.ID),
		ID:        n.ID,
		DocID:     d.ID,
		DocTitle:  d.Title,
		Level:     d.Level,
		Status:    recordStatus(n.Attrs),
		Verdict:   d.VerdictOf(n.ID),
		Title:     n.Title,
		Body:      truncateRunes(StripMarkdown(n.Body), recordBodyLimit),
		Rationale: truncateRunes(StripMarkdown(n.Rationale), recordRationaleLimit),
		AttrsText: attrsText,
		AttrTags:  attrTags,
	}
	if d.Href != nil {
		rec.Href = d.Href(n.ID)
	}
	return rec, true
}

// recordKey names a requirement globally: two documents may share IDs.
func recordKey(d Doc, id string) string {
	if d.ID == "" {
		return id
	}
	return d.ID + "/" + id
}

// recordStatus reads the status attribute, which defaults to approved.
func recordStatus(attrs map[string]any) string {
	if s := model.AttrString(attrs, model.AttrStatus); s != "" {
		return s
	}
	return model.StatusDefault
}

// isImported reports whether the requirement is a proxy imported from source
// code. The attribute is schema-declared, so it arrives as a bool from YAML or
// as a string from other producers.
func isImported(attrs map[string]any) bool {
	v, ok := attrs[attrImported]
	if !ok {
		return false
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true"
	}
	return false
}

// SortRecords sorts in place by (DocID, Href, ID) then Key: the canonical
// order that makes every emitted index byte-reproducible.
func SortRecords(recs []Record) {
	sort.Slice(recs, func(i, j int) bool {
		a, b := &recs[i], &recs[j]
		if a.DocID != b.DocID {
			return a.DocID < b.DocID
		}
		if a.Href != b.Href {
			return a.Href < b.Href
		}
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		return a.Key < b.Key
	})
}

// Built-in attributes already carried by a dedicated Record field. Indexing them
// as text would make `status approved` match nearly every requirement.
var attrsPromoted = map[string]bool{
	model.AttrStatus:            true,
	model.AttrTrace:             true,
	model.AttrRequiresTraceFrom: true,
	model.AttrDispositionReason: true,
	model.AttrVersion:           true,
	model.AttrSuppress:          true,
	attrImported:                true,
}

// Attribute projection limits: the depth cap keeps a pathological schema from
// exploding one record, and the tag value cap keeps high-cardinality prose out
// of the facet vocabulary.
const (
	maxAttrDepth   = 8
	maxTagValueLen = 48
)

// projectAttrs flattens a requirement's custom attributes into searchable text
// and low-cardinality "path=value" tags. Output order is deterministic: maps are
// walked in sorted key order and the tags are sorted and deduplicated.
func projectAttrs(attrs map[string]any) (attrsText string, attrTags []string) {
	var text, tags []string
	walkAttrs(attrs, "", 0, &text, &tags)
	sort.Strings(tags)
	tags = dedupeStrings(tags)
	return strings.Join(text, " "), tags
}

// walkAttrs projects one attribute value. Array indices are dropped from the
// path so interfaces[0].protocol and interfaces[1].protocol share a path.
func walkAttrs(v any, path string, depth int, text, tags *[]string) {
	if depth > maxAttrDepth {
		return
	}
	switch val := v.(type) {
	case map[string]any:
		for _, k := range sortedKeys(val) {
			if path == "" && attrsPromoted[k] {
				continue
			}
			walkAttrs(val[k], joinPath(path, k), depth+1, text, tags)
		}
	case map[string]string:
		for _, k := range sortedStringKeys(val) {
			if path == "" && attrsPromoted[k] {
				continue
			}
			walkAttrs(val[k], joinPath(path, k), depth+1, text, tags)
		}
	case []any:
		for _, item := range val {
			walkAttrs(item, path, depth+1, text, tags)
		}
	case []string:
		for _, item := range val {
			walkAttrs(item, path, depth+1, text, tags)
		}
	default:
		walkScalar(path, v, text, tags)
	}
}

// walkScalar appends one scalar leaf: always to AttrsText, and to AttrTags only
// when the value is low-cardinality (a bool or a short non-URL string).
func walkScalar(path string, v any, text, tags *[]string) {
	if v == nil || path == "" {
		return
	}
	s := model.FormatScalar(v)
	if s == "" {
		return
	}
	*text = append(*text, path+" "+strings.Join(strings.Fields(s), " "))
	if _, ok := v.(bool); ok {
		*tags = append(*tags, path+"="+s)
		return
	}
	if _, ok := v.(string); ok && tagValueAllowed(s) {
		*tags = append(*tags, path+"="+s)
	}
}

// tagValueAllowed reports whether a string value is a facet-worthy tag rather
// than prose or a link.
func tagValueAllowed(s string) bool {
	if len(s) == 0 || len(s) > maxTagValueLen {
		return false
	}
	if strings.ContainsAny(s, "\r\n") {
		return false
	}
	low := strings.ToLower(s)
	return !strings.HasPrefix(low, "http://") && !strings.HasPrefix(low, "https://")
}

// joinPath appends one key to a dotted attribute path.
func joinPath(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

// sortedKeys returns the map's keys in sorted order (deterministic projection).
func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// sortedStringKeys returns the map's keys in sorted order.
func sortedStringKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// dedupeStrings drops consecutive duplicates from a sorted slice.
func dedupeStrings(in []string) []string {
	if len(in) < 2 {
		return in
	}
	out := in[:1]
	for _, s := range in[1:] {
		if s != out[len(out)-1] {
			out = append(out, s)
		}
	}
	return out
}

// truncateRunes cuts s to at most max characters on a rune boundary.
func truncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if len(s) <= max {
		return s
	}
	n := 0
	for i := range s {
		if n == max {
			return s[:i]
		}
		n++
	}
	return s
}

// StripMarkdown converts requirement prose to plain text: fenced mermaid blocks
// are dropped entirely, then formatting syntax is removed (link text is kept,
// URLs dropped), whitespace collapsed.
func StripMarkdown(src string) string {
	var kept strings.Builder
	inFence := false
	mermaid := false
	var fence []rune
	// Pass 1: drop the fence delimiters and every line of a mermaid block, so no
	// diagram keyword (flowchart, classDef) ever pollutes the index. Other code
	// blocks lose their markers but keep their text, which is still content.
	for _, line := range strings.Split(src, "\n") {
		trimmed := strings.TrimSpace(line)
		if inFence {
			if isFenceClose(trimmed, fence) {
				inFence, mermaid, fence = false, false, nil
				continue
			}
			if !mermaid {
				kept.WriteString(line)
				kept.WriteByte('\n')
			}
			continue
		}
		if f, info, ok := fenceOpen(trimmed); ok {
			inFence, mermaid, fence = true, strings.EqualFold(firstWord(info), "mermaid"), f
			continue
		}
		kept.WriteString(stripInlineSyntax(line))
		kept.WriteByte('\n')
	}
	return collapseSpaces(kept.String())
}

// stripInlineSyntax removes one line's inline Markdown, keeping the text.
func stripInlineSyntax(line string) string {
	line = strings.TrimRight(line, " \t\r")
	if isTableSeparator(line) {
		return ""
	}
	line = stripBlockquote(line)
	line = stripHeading(line)
	line = stripListMarker(line)
	line = stripLinks(line)
	line = strings.ReplaceAll(line, "`", "")
	line = strings.ReplaceAll(line, "**", "")
	line = strings.ReplaceAll(line, "__", "")
	line = stripEmphasis(line)
	line = strings.ReplaceAll(line, "|", " ")
	return line
}

// fenceOpen reports whether a trimmed line opens a code fence, returning its
// fence character run and the info string.
func fenceOpen(trimmed string) (fence []rune, info string, ok bool) {
	for _, marker := range []rune{'`', '~'} {
		n := 0
		for n < len(trimmed) && rune(trimmed[n]) == marker {
			n++
		}
		if n >= 3 {
			f := make([]rune, n)
			for i := range f {
				f[i] = marker
			}
			return f, strings.TrimSpace(trimmed[n:]), true
		}
	}
	return nil, "", false
}

// isFenceClose reports whether a trimmed line closes the open fence run.
func isFenceClose(trimmed string, fence []rune) bool {
	if len(fence) == 0 || len(trimmed) < len(fence) {
		return false
	}
	for i, r := range fence {
		if rune(trimmed[i]) != r {
			return false
		}
	}
	for _, r := range trimmed[len(fence):] {
		if r != ' ' && r != '\t' {
			return false
		}
	}
	return true
}

// firstWord returns the first whitespace-separated word of s.
func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

// stripBlockquote removes leading ">" markers.
func stripBlockquote(line string) string {
	for strings.HasPrefix(line, ">") {
		line = strings.TrimPrefix(line[1:], " ")
	}
	return line
}

// stripHeading removes leading "#" markers.
func stripHeading(line string) string {
	if !strings.HasPrefix(line, "#") {
		return line
	}
	n := 0
	for n < len(line) && line[n] == '#' {
		n++
	}
	if n > 6 {
		return line
	}
	return strings.TrimLeft(line[n:], " ")
}

// stripListMarker removes a leading bullet or ordered-list marker.
func stripListMarker(line string) string {
	indented := strings.TrimLeft(line, " ")
	lead := line[:len(line)-len(indented)]
	for _, marker := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(indented, marker) {
			return lead + strings.TrimLeft(indented[len(marker):], " ")
		}
	}
	digits := 0
	for digits < len(indented) && indented[digits] >= '0' && indented[digits] <= '9' {
		digits++
	}
	if digits > 0 && digits+1 < len(indented) &&
		(indented[digits] == '.' || indented[digits] == ')') && indented[digits+1] == ' ' {
		return lead + strings.TrimLeft(indented[digits+2:], " ")
	}
	return line
}

// stripLinks rewrites markdown links and images to their text, dropping URLs.
func stripLinks(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); {
		if s[i] == '[' {
			if close := strings.IndexByte(s[i:], ']'); close >= 0 {
				end := i + close
				if end+1 < len(s) && s[end+1] == '(' {
					if paren := strings.IndexByte(s[end+1:], ')'); paren >= 0 {
						// Drop the "!" of an image, keep the alt text.
						if n := len(out); n > 0 && out[n-1] == '!' {
							out = out[:n-1]
						}
						out = append(out, s[i+1:end]...)
						i = end + 1 + paren + 1
						continue
					}
				}
			}
		}
		out = append(out, s[i])
		i++
	}
	return string(out)
}

// stripEmphasis drops "*" markers and "_" markers that delimit emphasis, while
// leaving intra-word underscores (snake_case, CAN_FRAME) intact.
func stripEmphasis(s string) string {
	runes := []rune(s)
	out := make([]rune, 0, len(runes))
	for i, r := range runes {
		switch r {
		case '*':
			continue
		case '_':
			if i > 0 && i+1 < len(runes) && isWordRune(runes[i-1]) && isWordRune(runes[i+1]) {
				out = append(out, r)
			}
			continue
		}
		out = append(out, r)
	}
	return string(out)
}

// isWordRune reports whether r belongs to an identifier rather than emphasis
// syntax.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-'
}

// isTableSeparator reports whether a line is a table's |---|---| rule row.
func isTableSeparator(line string) bool {
	hasDash, hasPipe := false, false
	for _, r := range line {
		switch r {
		case '-':
			hasDash = true
		case '|':
			hasPipe = true
		case ':', ' ', '\t':
		default:
			return false
		}
	}
	return hasDash && hasPipe
}

// collapseSpaces rewrites every whitespace run as one space and trims.
func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
