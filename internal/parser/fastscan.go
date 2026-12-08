package parser

// fastscan.go is the body-less fast path for the Markdown structure `reqmd
// check` needs: one pass over the bytes that produces the same content tree
// parseMDChunk builds from the block-only parser — headings, reqmd blocks,
// suppression lists, the document title and the frontmatter — without a
// goldmark AST. `ls` and `stats` use it too (ScanOptions.EmitHeadinglessRoot)
// so there is a single scanner, never a third parser mode.
//
// It is deliberately not a Markdown parser. Scan answers exactly one question
// per line — is this line a top-level heading, and if so what does the block
// parser extract from it — and refuses (ok == false, see ScanFallbacks) any
// input where the answer depends on a construct it does not reproduce exactly.
// The caller then parses that file with the block parser, so a wrong answer is
// impossible and only speed is lost.
//
// The structural rules below were read off goldmark v2's block parsers
// (parser/{atx_heading,setext_headings,thematic_break,fcode_block,code_block,
// html_block,blockquote,list,list_item,paragraph}.go) because parity is the
// whole point: a rule that drifts from them silently changes `check` output.
// Where a rule is a goldmark quirk rather than CommonMark, the comment says so.

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/dVoo/reqmd/internal/model"

	"github.com/yuin/goldmark/v2/util"

	"gopkg.in/yaml.v3"
)

// ScanFallbacks counts the files Scan handed back to the block parser
// (ok == false) and ScanClaimed counts the files it parsed itself. A rising
// fallback rate on real prose means a construct the scanner should learn, not
// merely slower runs; `reqmd check` reports both when REQMD_SCAN_STATS is set.
var (
	ScanFallbacks atomic.Uint64
	ScanClaimed   atomic.Uint64
)

// ScanOptions tunes a scan.
type ScanOptions struct {
	// EmitHeadinglessRoot also emits the level-0 section node that holds the
	// prose preceding the first heading (and the prose between the document
	// title and the first content heading), which a body-less parse drops
	// because it only carries prose. `ls` and `stats` list it, so they keep it.
	EmitHeadinglessRoot bool
	// H1AsSection keeps a leading h1 as a level-1 section node instead of
	// taking it as the document title, for a multi-file document's second and
	// later files. Mirrors ParseOptions.H1AsSection.
	H1AsSection bool
}

// ScanResult is the content a body-less parse extracts from one file.
//
// Nodes are the document's content tree, exactly as assembleTree builds it: the
// same order, nesting and ParentID a block-parser parse produces. Node.Body and
// Node.Rationale are empty — prose is never retained — and Node.Source is left
// for the caller, which knows the file path.
type ScanResult struct {
	Title       string
	Frontmatter map[string]any
	Nodes       []*model.Node
	// Err is the first structural error in document order, without the file
	// path prefix the parser adds: a caller reports it as
	// fmt.Errorf("%s: %w", path, Err) to match parseMDChunk's messages.
	Err error
}

// Scan extracts a file's content tree in a single pass.
//
// ok == false means "this input uses a construct Scan does not reproduce
// exactly, parse it with the block parser": the result is then empty and
// ScanFallbacks has been incremented.
func Scan(src []byte, opts ScanOptions) (ScanResult, bool) {
	s := &scanner{src: trimBOM(src), opts: opts}
	// The metadata extension returns an empty map (not nil) for a file without
	// frontmatter, and every caller treats the two alike only by accident.
	s.res.Frontmatter = map[string]any{}
	if !s.frontmatter() || !s.blocks() {
		ScanFallbacks.Add(1)
		return ScanResult{}, false
	}
	ScanClaimed.Add(1)
	return s.res, true
}

// ScanStats reports how many files Scan parsed itself and how many it handed
// back to the block parser since process start. A caller logs the rate when
// REQMD_SCAN_STATS is set, so a regression on real prose is visible without a
// profile.
func ScanStats() (claimed, fallbacks uint64) {
	return ScanClaimed.Load(), ScanFallbacks.Load()
}

// trimBOM removes a leading UTF-8 byte order mark. Both parse entries call it so
// a file with a BOM produces the tree the same file without one produces. It is
// deliberately not applied inside AttrBlockRanges, whose offsets index the
// caller's original bytes.
func trimBOM(src []byte) []byte { return bytes.TrimPrefix(src, bom) }

// bom is the UTF-8 byte order mark, exactly as it appears at the start of a file.
var bom = []byte{0xef, 0xbb, 0xbf}

// errUnclosedFrontmatter mirrors parseMDFile's rejection of a metadata block
// that is opened on the first line and never closed: the metadata extension
// would swallow the rest of the file without a diagnostic.
var errUnclosedFrontmatter = errors.New("frontmatter opened on the first line is never closed; add a closing --- line or remove the leading dashes")

// scanner is one in-flight Scan.
type scanner struct {
	src  []byte
	opts ScanOptions
	res  ScanResult
	pos  int

	flat []*model.Node

	// Pending reqmd block: the fence carrying the attributes of the requirement
	// emitted just above it.
	wantAttr  bool
	attrNode  *model.Node
	attrBuf   []byte
	attrStart int // byte offset in src of the pending block's first line

	fenceChar   byte
	fenceLen    int
	fenceIndent int
	fenceAttr   bool

	htmlKind uint8

	// para is set while a top-level paragraph is the last open block: it is what
	// makes a `---`/`===` line a setext underline instead of a thematic break,
	// and what keeps a 4-space-indented line a paragraph continuation.
	para      bool
	paraStart int
	// paraLine is the 1-based line paraStart sits on: a setext heading is located
	// at its paragraph's first line, not at the underline that makes it one.
	paraLine int
	// lineNo is the 1-based line currently being scanned. It advances once per
	// line, so a node's line number costs nothing to record.
	lineNo int

	// listFloor is the content column of the innermost open list item (0 when no
	// list is open). Anything indented at or beyond it belongs to an item and is
	// therefore not a top-level block. Nested items only raise the column, so one
	// floor is enough: they are all inside the item it belongs to.
	//
	// A quote and a list item are never open at the same time here — content
	// inside a container is not scanned for further containers — so the two share
	// one leaf state: cPara (the innermost block below the container is a
	// paragraph, which makes a following line a lazy continuation), cNested (a
	// container below it, so the leaf is deeper than this scanner tracks) and the
	// container's own code fence.
	listFloor  int
	inQuote    bool
	cPara      bool
	cNested    bool
	cFenceChar byte
	cFenceLen  int
	// pending marks a paragraph whose level-0 content node may still be replaced
	// by a setext heading.
	pending bool
	// pendingEmpty marks a pending paragraph with nothing but Unicode space in
	// it: the block parser trims that and drops the paragraph, so it opens no
	// node. A line holding only form feeds or no-break spaces is the case.
	pendingEmpty bool
	// openNode tracks parseMDChunk's `cur != nil`: a heading (or the level-0
	// headingless node) is open, so the next block attaches to it instead of
	// starting another level-0 node.
	openNode    bool
	seenHeading bool
}

// frontmatter consumes a leading YAML metadata block.
//
// It returns false when the frontmatter is valid YAML but not flat scalars: the
// metadata extension decodes with go.yaml.in/yaml/v4 while this package depends
// on gopkg.in/yaml.v3, and nested or block-scalar metadata is not worth a second
// YAML dialect. An unterminated block is an error, not a fallback, because
// parseMDFile rejects that file before any parse happens.
func (s *scanner) frontmatter() bool {
	// parseMDFile also rejects an unterminated metadata block, with this same
	// check: the error must survive into the scanner's result.
	valueStart, valueEnd, end, ok := frontmatterEnd(s.src)
	if !ok {
		s.res.Err = errUnclosedFrontmatter
		return true
	}
	if valueStart == 0 {
		return true
	}
	meta, ok := scanFrontmatterYAML(s.src[valueStart:valueEnd])
	if !ok {
		return false
	}
	s.res.Frontmatter = meta
	s.pos = end
	return true
}

// frontmatterEnd locates a leading YAML metadata block: valueStart and valueEnd
// delimit its YAML, and end is the offset just past its closing line. All three
// are zero when the file does not open with one. ok is false when a block is
// opened on the first line and never closed.
//
// This is the one frontmatter rule: the block parser's entry checks call it for
// the unterminated-block error and the scanner consumes the value range from it,
// so the two cannot disagree about where metadata starts and ends.
func frontmatterEnd(src []byte) (valueStart, valueEnd, end int, ok bool) {
	first, _ := nextLine(src, 0)
	if !isFrontmatterOpen(first) {
		return 0, 0, 0, true
	}
	for pos := len(first) + 1; pos < len(src); {
		line, _ := nextLine(src, pos)
		if isFrontmatterClose(line) {
			return len(first) + 1, pos, min(pos+len(line)+1, len(src)), true
		}
		pos += len(line) + 1
	}
	return 0, 0, 0, false
}

// isFrontmatterOpen reports whether line opens a YAML metadata block: at most 3
// columns of space/tab indentation, then nothing but dashes. Leading whitespace
// outside that set cannot open one either — the metadata parser is only reached
// through a `-` trigger on the first byte after the indentation, so a line
// starting with a carriage return is a paragraph.
func isFrontmatterOpen(line []byte) bool {
	w, pos := indentWidth(line)
	if w > 3 || pos >= len(line) {
		return false
	}
	return isDashRun(trimRightSpace(line[pos:]))
}

// isFrontmatterClose reports whether line closes a metadata block. The closing
// line has no indentation restriction: the metadata parser only trims it.
func isFrontmatterClose(line []byte) bool {
	return !isBlankLine(line) && isDashRun(trimRightSpace(trimLeftSpace(line)))
}

func isDashRun(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	for _, c := range b {
		if c != '-' {
			return false
		}
	}
	return true
}

// scanFrontmatterYAML decodes a metadata block whose shape it first checks.
// Only `key: plain value` lines of printable text are accepted; a block scalar, a
// flow collection, an anchor, an indented continuation line or a control byte
// makes the file fall back, so the yaml.v3/yaml.v4 split can never show up as a
// different metadata map.
func scanFrontmatterYAML(value []byte) (map[string]any, bool) {
	for _, c := range value {
		if c < 0x20 && c != '\t' && c != '\n' && c != '\r' || c == 0x7f {
			return nil, false
		}
	}
	for _, line := range bytes.Split(value, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		if line[0] == ' ' || line[0] == '\t' {
			return nil, false
		}
		trimmed := bytes.TrimSpace(line)
		if trimmed[0] == '#' {
			continue
		}
		name, rest, found := bytes.Cut(trimmed, []byte{':'})
		if !found || len(name) == 0 {
			return nil, false
		}
		for _, c := range name {
			if !isAlpha(c) && !isNumeric(c) && c != '_' && c != '-' && c != '.' {
				return nil, false
			}
		}
		if rest = bytes.TrimSpace(rest); len(rest) > 0 {
			switch rest[0] {
			case '[', '{', '|', '>', '&', '*', '!', '%', '@', '`', '"', '\'':
				return nil, false
			}
		}
	}
	meta := map[string]any{}
	if err := yaml.Unmarshal(value, &meta); err != nil {
		// The metadata extension keeps no metadata when the YAML is invalid and
		// reports nothing, so this is not an error.
		return map[string]any{}, true
	}
	return meta, true
}

// blocks scans every line after the frontmatter.
func (s *scanner) blocks() bool {
	// The frontmatter was consumed before the walk begins, so the first content
	// line's number is the lines it spans plus one.
	s.lineNo = 1 + bytes.Count(s.src[:s.pos], []byte{'\n'})
	for s.pos < len(s.src) {
		start := s.pos
		raw := lineAt(s.src, start)
		if !s.line(start, raw) {
			return false
		}
		if s.res.Err != nil {
			return true
		}
		s.pos = start + len(raw)
		s.lineNo++
	}
	return s.finish()
}

// finish decodes a reqmd block left open by EOF and assembles the tree.
func (s *scanner) finish() bool {
	s.flushPending()
	if s.fenceAttr {
		// A reqmd block left open at EOF reaches goldmark's forced-newline and
		// empty-segment handling, which decides whether its last line contributes a
		// newline at all: that changes the YAML error text, so decline it.
		return false
	}
	s.res.Nodes = assembleTree(s.flat)
	return true
}

// line advances the block state by one source line.
func (s *scanner) line(start int, raw []byte) bool {
	text := lineText(raw)

	// An open code fence owns every following line: `## x` inside it is code.
	if s.fenceLen > 0 {
		if closesFence(text, s.fenceChar, s.fenceLen) {
			s.fenceLen = 0
			if s.fenceAttr {
				s.fenceAttr = false
				return s.collectAttr()
			}
			return true
		}
		if s.fenceAttr {
			return s.appendFenceLine(text, raw)
		}
		return true
	}

	// An open HTML block owns every following line up to its own terminator.
	if s.htmlKind != htmlNone && s.htmlLine(text) {
		return true
	}

	// A block quote or a list item owns the lines inside it. Only its extent
	// matters, except that goldmark continues the last paragraph of a container
	// lazily: a line that carries no marker (or is indented less than the item's
	// content) still belongs to the container when it cannot start a new block.
	if s.inQuote {
		if handled, ok := s.quoteLine(text); !ok {
			return false
		} else if handled {
			return true
		}
	} else if s.listFloor > 0 {
		if handled, ok := s.itemLine(text); !ok {
			return false
		} else if handled {
			return true
		}
	}

	return s.topLevel(start, text, raw)
}

// quoteLine advances an open block quote. handled reports whether the line
// belongs to the quote; when it does not, the quote has been closed and the line
// is scanned at the document level.
func (s *scanner) quoteLine(text []byte) (handled, ok bool) {
	if c, marked := stripQuoteMarker(text); marked {
		if s.containerContent(c) {
			return false, false
		}
		return true, true
	}
	if isBlankLine(text) {
		// A blank line ends the quoted paragraph but not the quote itself.
		s.cPara = false
		return true, true
	}
	if !startsInterruptingBlock(text) {
		if s.cPara {
			// A quoted paragraph continues lazily, and goldmark decides what the
			// continuation does to a following setext underline in ways this scanner
			// does not model: decline rather than guess.
			return false, false
		}
	}
	s.closeContainer()
	return false, true
}

// itemLine advances an open list item. handled has the same meaning as in
// quoteLine.
func (s *scanner) itemLine(text []byte) (handled, ok bool) {
	if isBlankLine(text) {
		s.cPara = false
		return true, true
	}
	w, indented := indentWidth(text)
	if w >= 4 || w >= s.listFloor {
		// Inside the item, at or past its content column (an indent of 4 or more
		// never closes an item either: goldmark only ends one at a marker-level
		// indent).
		if s.containerContent(text[min(indented, s.listFloor):]) {
			return false, false
		}
		return true, true
	}
	p := text[indented:]
	// A setext underline under a paragraph inside the item never becomes a
	// top-level node. A `-` run is also a list marker, so the list parser's
	// setext check keeps the item open and the heading lands inside it; an `=`
	// run is not a marker, so the item ends and the underline continues the
	// paragraph as a lazy line instead.
	if s.cPara {
		if level, isBar := setextBar(p); isBar {
			if s.cNested {
				return false, false
			}
			s.cPara = level == 1
			return true, true
		}
	}
	if !startsInterruptingBlock(text) {
		if s.cPara {
			return true, true
		}
	}
	s.closeContainer()
	return false, true
}

// containerContent updates the active container's leaf state from one content
// line: the line with its marker or content-column indent removed.
//
// Only two facts are needed from it. Whether the innermost open block is a
// paragraph decides if a following line is a lazy continuation; whether a nested
// container was opened says the leaf is deeper than this scanner tracks, which
// makes the caller fall back instead of guessing.
//
// decline reports a construct that decides how far the container reaches and that
// this scanner does not reproduce: an item nested with no content of its own keeps
// goldmark's list open (or closes it) through its own empty-item bookkeeping.
func (s *scanner) containerContent(c []byte) (decline bool) {
	if s.cFenceLen > 0 {
		if closesFence(c, s.cFenceChar, s.cFenceLen) {
			s.cFenceLen = 0
		}
		s.cPara = false
		return false
	}
	if ch, n, isFence := fenceOpenLine(c); isFence {
		s.cFenceChar, s.cFenceLen = ch, n
		s.cPara = false
		return false
	}
	if isBlankLine(c) {
		s.cPara = false
		return false
	}
	w, indented := indentWidth(c)
	if w > 3 {
		// Indented code inside the container.
		s.cPara = false
		return false
	}
	p := c[indented:]
	// The nesting chain is walked iteratively, and the thematic-break check is
	// memoised on the byte that ruled a break out: one line of nested list
	// markers ("- - - ..." 200k times) would otherwise rescan to the line end at
	// every level, which is quadratic — 25s for a 400KB line the full parser
	// reads in 0.2s.
	breakFailFromEnd := 0
	for {
		if len(p) == 0 {
			s.cPara = false
			return false
		}
		if p[0] == '>' {
			s.cPara, s.cNested = false, true
			return false
		}
		if breakFailFromEnd == 0 || len(p) < breakFailFromEnd {
			isBreak, failAt := thematicBreak(p)
			if isBreak {
				s.cPara = false
				return false
			}
			breakFailFromEnd = len(p) - failAt
		}
		markerLen, _, _, isList := listMarker(p)
		if !isList {
			break
		}
		if isBlankLine(p[markerLen:]) {
			return true
		}
		// Classify the nested item's own content, which is what the lazy
		// continuation above this container would actually continue.
		p = trimLeftSpace(p[markerLen:])
		s.cNested = true
	}
	if _, _, isHeading := atxHeading(p); isHeading {
		s.cPara = false
		return false
	}
	if p[0] == '<' && htmlOpenKind(p, false) != htmlNone {
		s.cPara = false
		return false
	}
	s.cPara = true
	return false
}

// closeContainer ends the open block quote or list item.
func (s *scanner) closeContainer() {
	s.inQuote = false
	s.listFloor = 0
	s.cPara, s.cNested = false, false
	s.cFenceChar, s.cFenceLen = 0, 0
}

// topLevel scans one line at the document level.
func (s *scanner) topLevel(start int, text, raw []byte) bool {
	blank := isBlankLine(text)
	w, indented := indentWidth(text)
	// A setext underline turns the open paragraph into a heading, so its text is
	// a heading, never the level-0 content node the paragraph would otherwise
	// open.
	setextLevel, setextOK := 0, false
	if s.para && !blank && w <= 3 {
		setextLevel, setextOK = setextBar(text[indented:])
	}
	if blank {
		s.para = false
		return true
	}
	if w > 3 {
		// Indented code, or a continuation of the open paragraph. Neither can be
		// a heading; only the first one is a block that needs a node.
		if !s.para {
			s.ensureNode()
		}
		return true
	}
	// Blank lines between a heading and its reqmd block are consumed by the
	// parser, so the pending attribute fence survives them and nothing else.
	wantAttr := s.wantAttr
	s.wantAttr = false
	inParagraph := s.para
	// From here on every block start closes the paragraph; only the paragraph
	// fallthrough at the end reopens it.
	s.para = false
	p := text[indented:]

	if setextOK {
		// goldmark closes the paragraph to build the heading, which hands it to the
		// paragraph transformers first. A GFM table or a link reference definition
		// consumes it, and the underline then makes no heading at all.
		if s.paragraphTransformable(start) {
			return false
		}
		// A setext heading sits on the paragraph it underlines, not on the bar.
		return s.heading(setextLevel, s.paragraphLines(start), start+len(raw), s.paraLine, true)
	}
	if level, content, ok := atxHeading(p); ok {
		// An ATX heading that states nothing (`##`, `## `, `## ###`) keeps no
		// source segment in the block parser, so it has no line to point at
		// either: report 0 rather than the line of the heading marker.
		line := 0
		if content != nil {
			line = s.lineNo
		}
		return s.heading(level, [][]byte{content}, start+len(raw), line, false)
	}
	if f, _, ok := openFence(raw, indented); ok {
		s.para = false
		s.fenceChar, s.fenceLen, s.fenceIndent = f.char, f.len, f.indent
		if wantAttr {
			// This is the reqmd block of the requirement emitted just above: its
			// content is attribute YAML, not prose.
			s.fenceAttr = true
			s.attrStart = start + len(raw)
			s.attrBuf = s.attrBuf[:0]
		} else {
			s.ensureNode()
		}
		return true
	}
	if isThematicBreak(p) {
		s.para = false
		s.ensureNode()
		return true
	}
	if p[0] == '>' {
		s.para = false
		s.inQuote = true
		s.ensureNode()
		if c, marked := stripQuoteMarker(text); marked {
			if s.containerContent(c) {
				return false
			}
		}
		return true
	}
	if p[0] == '<' {
		if kind := htmlOpenKind(p, inParagraph); kind != htmlNone {
			s.para = false
			// The renderer's generated-content marker is tool metadata: keeping it
			// would open a phantom headingless node in every generated document.
			if !isGeneratedMarker(text) {
				s.ensureNode()
			}
			if !htmlClosesOnOpen(kind, text) {
				s.htmlKind = kind
			}
			return true
		}
	}
	if markerLen, ordered, number, ok := listMarker(p); ok {
		rest := p[markerLen:]
		// The list parser measures the gap after the marker in columns, so a tab in
		// it needs column arithmetic this scanner does not do: decline.
		for _, c := range rest {
			if c == '\t' {
				return false
			}
			if c != ' ' {
				break
			}
		}
		empty := isBlankLine(rest)
		// An empty item cannot interrupt a paragraph, and only a list starting at
		// 1 can: while a paragraph is open such a marker is text.
		if !(inParagraph && (empty || ordered && number != 1)) {
			if empty {
				// An empty item keeps the list open across lines indented less than
				// its content column, which the one-floor model does not reproduce.
				return false
			}
			s.para = false
			offset := listContentOffset(rest)
			s.listFloor = w + markerLen + offset
			s.ensureNode()
			if s.containerContent(rest[min(offset, len(rest)):]) {
				return false
			}
			return true
		}
	}

	// Paragraph. It is the one block that may continue onto the next line, so it
	// stays open for the setext check above — and only becomes content once no
	// setext underline follows it.
	hasContent := paragraphHasContent(text)
	if hasContent {
		s.pendingEmpty = false
	}
	if !inParagraph {
		// A new paragraph starts: the previous one ended as content, so its
		// level-0 node is due even though no block has opened one yet.
		s.flushPending()
		s.paraStart = start
		s.paraLine = s.lineNo
		s.pending = !s.openNode
		s.pendingEmpty = !hasContent
	}
	s.para = true
	return true
}

// flushPending opens the headingless node of a paragraph that did not become a
// setext heading. It is deferred until the paragraph is known to be content —
// the next block (which flushes before opening its own node), a heading, or EOF
// — because the full parser removes the paragraph node when an underline
// converts it. Flushing earlier opened a phantom level-0 section for a
// multi-line setext heading at the start of a file: the heading's second line
// looked like a new paragraph until the underline arrived.
func (s *scanner) flushPending() {
	if !s.pending {
		return
	}
	s.pending = false
	// A paragraph of nothing but Unicode space is trimmed away by the block
	// parser, so it opens no node here either.
	if s.pendingEmpty {
		s.pendingEmpty = false
		return
	}
	s.ensureNode()
}

// ensureNode opens the level-0 headingless node parseMDChunk creates when a
// block appears before any heading is open. A pending paragraph is content from
// that point on, so it is flushed first.
func (s *scanner) ensureNode() {
	s.flushPending()
	if !s.opts.EmitHeadinglessRoot || s.openNode {
		return
	}
	s.flat = append(s.flat, &model.Node{Kind: model.KindSection})
	s.openNode = true
}

// heading records a heading node. lines holds the heading's text lines, already
// left- and right-trimmed the way the block parser's source segments are; end is
// the byte offset just past the heading, where its reqmd block would start; line
// is the 1-based file line the heading starts on (0 when it declares no text);
// setext says the underline turned a paragraph into this heading.
func (s *scanner) heading(level int, lines [][]byte, end, line int, setext bool) bool {
	title, ok := headingTitle(lines, setext)
	if !ok {
		return false
	}
	// A setext heading replaced the paragraph it was underlined on, so that
	// paragraph never becomes a content node; an ATX heading ends the paragraph as
	// content, so its level-0 node opens first.
	if setext {
		s.pending = false
	} else {
		s.flushPending()
	}
	hasAttr := attrFenceAfter(s.src, end)

	// Level 1 is the document title, never content: it cannot be a requirement,
	// and it must be the first heading in the file.
	if level == 1 {
		if hasAttr {
			s.res.Err = fmt.Errorf("heading %q is a level-1 requirement; requirement headings must be level 2 or higher (h1 is the document title)", title)
			return true
		}
		if s.seenHeading {
			s.res.Err = fmt.Errorf("heading %q is a second level-1 heading; the h1 is the document title and must be the first heading in the file", title)
			return true
		}
		if !s.opts.H1AsSection {
			s.seenHeading = true
			s.openNode = false
			if s.res.Title == "" {
				s.res.Title = title
			}
			return true
		}
		// A later file of the same document: the h1 is a section so its title
		// survives; the file contributes no document title.
	}

	s.seenHeading = true
	s.openNode = true
	n := &model.Node{Kind: model.KindSection, Level: level, Title: title, Line: line}
	if hasAttr {
		n.Kind = model.KindRequirement
		n.ID, n.Title = splitHeadingID(title)
		s.wantAttr = true
		s.attrNode = n
	}
	s.flat = append(s.flat, n)
	return true
}

// attrFenceAfter reports whether the next non-blank line after byte offset pos
// opens a reqmd block. Adjacency is all that decides requirement-versus-section
// (blank lines between a heading and its fence produce no AST siblings), so only
// blank lines may intervene, which is why this needs no block state. The fence
// is read with the block parser's own rules (openFence, isAttrFenceInfo), so a
// fence this accepts is a fence goldmark parses as a reqmd block.
func attrFenceAfter(src []byte, pos int) bool {
	for pos < len(src) {
		line := lineAt(src, pos)
		text := lineText(line)
		if isBlankLine(text) {
			pos += len(line)
			continue
		}
		w, indented := indentWidth(text)
		// A fence opens with a run of backticks or tildes; this rejects a
		// heading's prose successor before building any fence state.
		if w > 3 || indented >= len(text) || (text[indented] != '`' && text[indented] != '~') {
			return false
		}
		_, info, ok := openFence(line, indented)
		return ok && isAttrFenceInfo(info)
	}
	return false
}

// infoBytes are the info strings that open a reqmd block, in the form the line
// scans compare: the per-heading adjacency test runs once per requirement and
// must not build a string. They are attrFenceInfo/attrFenceInfoAlt, which the
// exported string predicate compares.
var infoBytes = [][]byte{[]byte(attrFenceInfo), []byte(attrFenceInfoAlt)}

// isAttrFenceInfo reports whether a fence's info string, as openFence returns it,
// opens a reqmd block. The block parser trims the stored info string with
// strings.TrimSpace before comparing, which eats a form feed or vertical tab the
// fence parser itself kept.
func isAttrFenceInfo(info []byte) bool {
	info = trimRightSpace(trimLeftSpace(info))
	for _, want := range infoBytes {
		if bytes.Equal(info, want) {
			return true
		}
	}
	return false
}

// AttrRange is the byte range of one reqmd block's inner YAML: what lies between
// its opening and its closing fence.
type AttrRange struct{ Start, End int }

// AttrBlockRanges returns the inner-YAML byte range of every reqmd block in src.
// It applies the fence rules the parse applies (openFence, closesFence,
// isAttrFenceInfo), so a block `reqmd check` read as a requirement's attributes
// is the same block a source rewrite sees — including a fence indented by up to
// three columns or opened with `~~~`, which a plain "```" scan would miss. An
// unclosed block extends to EOF, which is where the block parser ends it.
func AttrBlockRanges(src []byte) []AttrRange {
	var ranges []AttrRange
	// An open fence owns its following lines whether or not it is a reqmd
	// block: a reqmd fence quoted inside another fence is an example, not a
	// requirement's attributes.
	var char byte
	length := 0
	for pos := 0; pos < len(src); {
		line := lineAt(src, pos)
		text := lineText(line)
		if length > 0 {
			if closesFence(text, char, length) {
				length = 0
			}
			pos += len(line)
			continue
		}
		w, indented := indentWidth(text)
		header, info, isFence := openFence(line, indented)
		if w > 3 || !isFence {
			pos += len(line)
			continue
		}
		if !isAttrFenceInfo(info) {
			char, length = header.char, header.len
			pos += len(line)
			continue
		}
		start := pos + len(line)
		end := -1
		for inner := start; inner < len(src); {
			innerLine := lineAt(src, inner)
			if closesFence(lineText(innerLine), header.char, header.len) {
				end = inner
				pos = inner + len(innerLine)
				break
			}
			inner += len(innerLine)
		}
		if end < 0 {
			// An unclosed reqmd fence runs to EOF: the block parser closes it at
			// the end of the file and reads everything after the opening fence as
			// the block's attributes, so a source rewrite must see that same
			// range. Yielding none left such a block's stale pin unrewritable —
			// check kept proposing it and repin never wrote it.
			end = len(src)
			pos = end
		}
		ranges = append(ranges, AttrRange{Start: start, End: end})
	}
	return ranges
}

// paragraphTransformable reports whether closing the open paragraph would hand it
// to a paragraph transformer: a GFM table delimiter row below its first line, or a
// link reference definition on it.
func (s *scanner) paragraphTransformable(end int) bool {
	for pos, first := s.paraStart, true; pos < end; first = false {
		line, _ := nextLine(s.src, pos)
		trimmed := line[spaceLenLeft(line):]
		if first && len(trimmed) > 0 && trimmed[0] == '[' {
			return true
		}
		if !first && isTableDelimLine(line) {
			return true
		}
		pos += len(line) + 1
	}
	return false
}

// isTableDelimLine matches a GFM table delimiter row: only `-`, `:`, `|` and
// whitespace, at least one `-`, at most 3 spaces of indentation.
func isTableDelimLine(b []byte) bool {
	if w, _ := indentWidth(b); w > 3 {
		return false
	}
	allSep := true
	for _, c := range b {
		if c != '-' {
			allSep = false
		}
		if !isSpaceByte(c) && c != '-' && c != '|' && c != ':' {
			return false
		}
	}
	return !allSep
}

// paragraphLines returns the open paragraph's lines, trimmed the way the
// paragraph parser stores its source segments.
func (s *scanner) paragraphLines(end int) [][]byte {
	var lines [][]byte
	for pos := s.paraStart; pos < end; {
		line, _ := nextLine(s.src, pos)
		segment := line[spaceLenLeft(line):]
		lines = append(lines, trimRightSpace(segment))
		pos += len(line) + 1
	}
	return lines
}

// appendFenceLine adds one line of a code fence to the pending reqmd block.
//
// A fence indented by N columns strips up to N of them from every content line;
// a line indented by a tab in that range would need goldmark's partial-tab
// padding, which this scanner does not reproduce.
func (s *scanner) appendFenceLine(text, raw []byte) bool {
	line := raw
	if s.fenceIndent > 0 {
		lead := 0
		for lead < len(text) && text[lead] == ' ' {
			lead++
		}
		if lead < len(text) && text[lead] == '\t' && lead < s.fenceIndent {
			return false
		}
		line = raw[min(lead, s.fenceIndent):]
	}
	if len(line) == 0 {
		// A line that strips down to nothing contributes no segment at all, not
		// even the newline goldmark forces on an unterminated last line.
		return true
	}
	s.attrBuf = append(s.attrBuf, line...)
	if line[len(line)-1] != '\n' {
		// goldmark forces a newline on a code block's last line at EOF.
		s.attrBuf = append(s.attrBuf, '\n')
	}
	return true
}

// closesFence reports whether text closes a code fence opened with char repeated
// length times.
func closesFence(text []byte, char byte, length int) bool {
	w, pos := indentWidth(text)
	if w > 3 {
		return false
	}
	i := pos
	for i < len(text) && text[i] == char {
		i++
	}
	return i-pos >= length && isBlankLine(text[i:])
}

// fenceOpenLine reports a fenced code block opening at the start of p.
func fenceOpenLine(p []byte) (char byte, length int, ok bool) {
	if len(p) == 0 || (p[0] != '`' && p[0] != '~') {
		return 0, 0, false
	}
	i := 0
	for i < len(p) && p[i] == p[0] {
		i++
	}
	if i < 3 {
		return 0, 0, false
	}
	return p[0], i, true
}

// startsInterruptingBlock reports whether a top-level line starts a block that may
// interrupt an open paragraph. An indented code block may not, and neither may an
// HTML block of type 7, which is what the paragraph flag passed to htmlOpenKind
// excludes.
func startsInterruptingBlock(text []byte) bool {
	w, indented := indentWidth(text)
	if w > 3 || indented >= len(text) {
		return false
	}
	p := text[indented:]
	if _, _, isHeading := atxHeading(p); isHeading {
		return true
	}
	if _, _, isFence := fenceOpenLine(p); isFence {
		return true
	}
	if isThematicBreak(p) {
		return true
	}
	if p[0] == '>' {
		return true
	}
	if _, _, _, isList := listMarker(p); isList {
		return true
	}
	return p[0] == '<' && htmlOpenKind(p, true) != htmlNone
}

// collectAttr decodes the pending reqmd block into its requirement node.
func (s *scanner) collectAttr() bool {
	// attrLine walks the bytes already scanned, so it is passed as a resolver:
	// only a block that fails to decode pays for the line it starts on.
	if err := applyAttrYAML(s.attrNode, s.attrBuf, s.attrLine); err != nil {
		s.res.Err = err
		return true
	}
	s.attrBuf = s.attrBuf[:0]
	return true
}

// attrLine is the 1-based file line the pending reqmd block starts on. It is
// called only on the error path: the hot path never counts lines.
func (s *scanner) attrLine() int {
	return 1 + bytes.Count(s.src[:s.attrStart], []byte{'\n'})
}

// --- HTML blocks ---

// The HTML block kinds of the CommonMark spec; the scanner only needs to know
// how each one ends.
const (
	htmlNone uint8 = iota
	htmlRawText
	htmlComment
	htmlPI
	htmlDeclaration
	htmlCData
	htmlBlockTag
	htmlInlineTag
)

// htmlLine advances an open HTML block. It reports whether the line belongs to
// the block (so nothing else may claim it).
func (s *scanner) htmlLine(text []byte) bool {
	kind, handled := htmlAdvance(s.htmlKind, text)
	s.htmlKind = kind
	return handled
}

// htmlAdvance advances an open HTML block of the given kind over one line: it
// returns the block's kind after the line (htmlNone when the block ends) and
// whether the line belongs to the block. It is the transition behind htmlLine,
// shared with the root-split pre-scan, which must never split a file inside an
// HTML block.
func htmlAdvance(kind uint8, text []byte) (next uint8, handled bool) {
	switch kind {
	case htmlRawText:
		if containsFold(text, "</script>") || containsFold(text, "</pre>") ||
			containsFold(text, "</style>") || containsFold(text, "</textarea>") {
			return htmlNone, true
		}
		return kind, true
	case htmlComment:
		if bytes.Contains(text, []byte("-->")) {
			return htmlNone, true
		}
		return kind, true
	case htmlPI:
		if bytes.Contains(text, []byte("?>")) {
			return htmlNone, true
		}
		return kind, true
	case htmlDeclaration:
		if bytes.Contains(text, []byte{'>'}) {
			return htmlNone, true
		}
		return kind, true
	case htmlCData:
		if bytes.Contains(text, []byte("]]>")) {
			return htmlNone, true
		}
		return kind, true
	default: // htmlBlockTag, htmlInlineTag: both end at a blank line, which is
		// then scanned as a normal (blank) line.
		if isBlankLine(text) {
			return htmlNone, false
		}
		return kind, true
	}
}

// htmlClosesOnOpen reports whether the opening line already terminates its block.
func htmlClosesOnOpen(kind uint8, text []byte) bool {
	switch kind {
	case htmlRawText:
		return containsFold(text, "</script>") || containsFold(text, "</pre>") ||
			containsFold(text, "</style>") || containsFold(text, "</textarea>")
	case htmlComment:
		return bytes.Contains(text, []byte("-->"))
	case htmlPI:
		return bytes.Contains(text, []byte("?>"))
	case htmlDeclaration:
		return bytes.Contains(text, []byte{'>'})
	case htmlCData:
		return bytes.Contains(text, []byte("]]>"))
	}
	return false
}

// htmlOpenKind classifies a line at up to 3 spaces of indentation as the start of
// an HTML block, following the order the HTML block parser tries them in.
func htmlOpenKind(p []byte, inParagraph bool) uint8 {
	switch {
	case htmlRawTextOpen(p):
		return htmlRawText
	case bytes.HasPrefix(p, []byte("<!--")):
		return htmlComment
	case bytes.HasPrefix(p, []byte("<?")):
		return htmlPI
	case bytes.HasPrefix(p, []byte("<![CDATA[")):
		return htmlCData
	case len(p) > 2 && p[0] == '<' && p[1] == '!' && isAlpha(p[2]):
		return htmlDeclaration
	}
	name, isCloseTag, hasAttr, complete := scanHTMLOpenTag(p, true)
	lower := bytes.ToLower(name)
	if complete && allowedBlockTags[string(lower)] {
		return htmlBlockTag
	}
	// Type 7 cannot interrupt a paragraph, and the raw-text tag names never
	// start one.
	if complete && string(lower) != "script" && string(lower) != "style" &&
		string(lower) != "pre" && string(lower) != "textarea" &&
		!inParagraph && !(isCloseTag && hasAttr) {
		return htmlInlineTag
	}
	if name, _, _, ok := scanHTMLOpenTag(p, false); ok && allowedBlockTags[string(bytes.ToLower(name))] {
		return htmlBlockTag
	}
	return htmlNone
}

// htmlRawTextOpen reports a raw-text HTML block start (`<script`, `<style`,
// `<pre`, `<textarea`, each followed by whitespace, `>` or the end of the line).
func htmlRawTextOpen(p []byte) bool {
	for _, name := range []string{"<textarea", "<script", "<style", "<pre"} {
		if !hasPrefixFold(p, name) {
			continue
		}
		if len(p) == len(name) {
			return true
		}
		c := p[len(name)]
		return isSpaceByte(c) || c == '>'
	}
	return false
}

// scanHTMLOpenTag scans an open or close tag at the start of p. When complete is
// true the whole line must be the tag (HTML block type 7); otherwise only the tag
// name and the character following it are checked (type 6).
func scanHTMLOpenTag(p []byte, complete bool) (name []byte, isCloseTag, hasAttr, ok bool) {
	i := 1
	if i < len(p) && p[i] == '/' {
		isCloseTag = true
		i++
		for i < len(p) && p[i] == ' ' {
			i++
		}
	}
	start := i
	end, found := scanTagName(p, i)
	if !found {
		return nil, false, false, false
	}
	name = p[start:end]
	if !complete {
		if end < len(p) {
			c := p[end]
			if c != ' ' && c != '>' && (c != '/' || end+1 >= len(p) || p[end+1] != '>') {
				return nil, false, false, false
			}
		}
		return name, isCloseTag, hasAttr, true
	}
	end, hasAttr = scanHTMLAttributes(p, end)
	for end < len(p) && p[end] == ' ' {
		end++
	}
	if end >= len(p) {
		return name, isCloseTag, hasAttr, false
	}
	switch p[end] {
	case '/':
		if end+1 >= len(p) || p[end+1] != '>' {
			return name, isCloseTag, hasAttr, false
		}
		end += 2
	case '>':
		end++
	default:
		return name, isCloseTag, hasAttr, false
	}
	for end < len(p) && p[end] == ' ' {
		end++
	}
	// The source line has no trailing newline here, so the tag must end the line.
	return name, isCloseTag, hasAttr, end == len(p)
}

func scanTagName(b []byte, pos int) (end int, ok bool) {
	if pos >= len(b) || !isAlpha(b[pos]) {
		return pos, false
	}
	end = pos + 1
	for end < len(b) && (isAlphaNumeric(b[end]) || b[end] == '-') {
		end++
	}
	return end, true
}

// scanHTMLAttributes mirrors goldmark's attribute scanner: it consumes attribute
// names with optional values and stops at the first thing that is not one.
func scanHTMLAttributes(b []byte, pos int) (end int, hasAttr bool) {
	for {
		i := pos
		for i < len(b) && isAttrSeparator(b[i]) {
			i++
		}
		if i == pos || i >= len(b) || !isAttrNameStart(b[i]) {
			return pos, hasAttr
		}
		i++
		for i < len(b) && isAttrNameByte(b[i]) {
			i++
		}
		j := i
		for j < len(b) && isAttrSeparator(b[j]) {
			j++
		}
		if j >= len(b) || b[j] != '=' {
			pos, hasAttr = i, true
			continue
		}
		j++
		for j < len(b) && isAttrSeparator(b[j]) {
			j++
		}
		if j >= len(b) {
			return i, true
		}
		switch q := b[j]; {
		case q == '\'' || q == '"':
			k := j + 1
			for k < len(b) && b[k] != q {
				k++
			}
			if k >= len(b) {
				return i, true
			}
			pos, hasAttr = k+1, true
		case isUnquotedAttrValueByte(q):
			k := j + 1
			for k < len(b) && isUnquotedAttrValueByte(b[k]) {
				k++
			}
			pos, hasAttr = k, true
		default:
			return i, true
		}
	}
}

// allowedBlockTags is the block-level tag set of HTML block type 6.
var allowedBlockTags = map[string]bool{
	"address": true, "article": true, "aside": true, "base": true,
	"basefont": true, "blockquote": true, "body": true, "caption": true,
	"center": true, "col": true, "colgroup": true, "dd": true, "details": true,
	"dialog": true, "dir": true, "div": true, "dl": true, "dt": true,
	"fieldset": true, "figcaption": true, "figure": true, "footer": true,
	"form": true, "frame": true, "frameset": true, "h1": true, "h2": true,
	"h3": true, "h4": true, "h5": true, "h6": true, "head": true,
	"header": true, "hr": true, "html": true, "iframe": true, "legend": true,
	"li": true, "link": true, "main": true, "menu": true, "menuitem": true,
	"meta": true, "nav": true, "noframes": true, "ol": true, "optgroup": true,
	"option": true, "p": true, "param": true, "search": true, "section": true,
	"summary": true, "table": true, "tbody": true, "td": true, "tfoot": true,
	"th": true, "thead": true, "title": true, "tr": true, "track": true,
	"ul": true,
}

// --- headings ---

// atxHeading parses an ATX heading line (indentation already removed) into its
// level and content, with the closing `#` sequence stripped the way the ATX
// heading parser records the heading's source.
func atxHeading(p []byte) (level int, content []byte, ok bool) {
	for level < len(p) && p[level] == '#' {
		level++
	}
	if level == 0 || level > 6 {
		return 0, nil, false
	}
	if level == len(p) {
		return level, nil, true
	}
	// A heading marker must be followed by whitespace (`##foo` is a paragraph).
	lead := spaceLenLeft(p[level:])
	if lead == 0 {
		return 0, nil, false
	}
	// The heading's source segment is trimmed with IsSpace; util.TrimRightSpace
	// (which also eats a vertical tab or form feed) only applies to the text read
	// back from it, in headingTitle.
	content = p[level+lead:]
	content = content[:len(content)-spaceLenRight(content)]
	if len(content) == 0 {
		return level, nil, true
	}
	i := len(content) - 1
	for content[i] == '#' && i > 0 {
		i--
	}
	if i == 0 && content[0] == '#' { // a heading of only `#`s
		return level, nil, true
	}
	if i != len(content)-1 && isSpaceByte(content[i]) {
		content = content[:i-spaceLenRight(content[:i])]
	}
	return level, content, true
}

// setextBar reports the heading level a setext underline produces: a non-empty
// run of `=` (level 1) or `-` (level 2) with only trailing whitespace after it.
func setextBar(p []byte) (int, bool) {
	p = p[:len(p)-spaceLenRight(p)]
	if len(p) == 0 {
		return 0, false
	}
	if p[0] != '=' && p[0] != '-' {
		return 0, false
	}
	for _, c := range p[1:] {
		if c != p[0] {
			return 0, false
		}
	}
	if p[0] == '=' {
		return 1, true
	}
	return 2, true
}

// headingTitle returns the text the block parser extracts from a heading, or
// false when that text needs the inline parser. Reproduced here: backslash
// escapes of ASCII punctuation (generated source proxies escape every `_` in a
// symbol name), code spans (which contribute no text at all to a heading's
// title) and `&` that does not start an entity. Emphasis, links and inline HTML
// change the text in ways three lines of scanning cannot be trusted with, so
// those fall back.
func headingTitle(lines [][]byte, setext bool) (string, bool) {
	// blockHeadingText right-trims every source segment with util.TrimRightSpace
	// before it reads the text or re-wraps a marked-up heading.
	trimmed := make([][]byte, len(lines))
	var plain strings.Builder
	trailingBackslash := false
	for i, line := range lines {
		trimmed[i] = trimRightSpace(line)
		if i < len(trimmed)-1 && len(trimmed[i]) > 0 && trimmed[i][len(trimmed[i])-1] == '\\' {
			// The inline parser reads that backslash as a hard line break.
			trailingBackslash = true
		}
		plain.Write(trimmed[i])
	}
	text := plain.String()
	if !strings.ContainsAny(text, headingInlineMarkup) {
		return strings.TrimSpace(text), true
	}
	// A setext heading's inline parse runs on a fragment built by re-emitting its
	// lines over an `===` underline (see inlineHeadingText), so a line that starts
	// its own block is parsed as that block and its text is read from the wrapper
	// instead of the heading. That is not reproducible line by line: decline.
	if setext || trailingBackslash {
		return "", false
	}
	// The ATX wrapper re-applies the closing-`#` rule to content that already had
	// it applied, so a content ending in a closing sequence (`# & #`) would lose it
	// in the wrapper and not in the real heading.
	if _, wrapped, ok := atxHeading([]byte("# " + text)); !ok || string(wrapped) != text {
		return "", false
	}
	// The inline source keeps the line breaks (a run of delimiters cannot span
	// one), while the extracted text does not.
	var joined strings.Builder
	for i, line := range trimmed {
		if i > 0 {
			joined.WriteByte('\n')
		}
		joined.Write(line)
	}
	raw := joined.String()
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		switch c := raw[i]; c {
		case '\n':
			// A soft line break contributes no text.
		case '\\':
			if i+1 < len(raw) && isASCIIPunct(raw[i+1]) {
				i++
				b.WriteByte(raw[i])
				continue
			}
			b.WriteByte(c)
		case '`':
			run := 0
			for i+run < len(raw) && raw[i+run] == '`' {
				run++
			}
			if end, ok := codeSpanClose(raw, i+run, run); ok {
				// A code span contributes its content, normalized by the inline
				// parser; a span over a line break is declined below.
				content := raw[i+run : end-run]
				if strings.ContainsRune(content, '\n') {
					return "", false
				}
				b.WriteString(codeSpanText(content))
				i = end - 1
				continue
			}
			// No closer: the run is literal text.
			b.WriteString(raw[i : i+run])
			i += run - 1
		case '&':
			if _, ok := entityLen(raw[i:]); ok {
				return "", false
			}
			b.WriteByte(c)
		case '*', '_', '[', '<':
			return "", false
		default:
			b.WriteByte(c)
		}
	}
	return strings.TrimSpace(b.String()), true
}

// codeSpanClose returns the offset just past the first run of exactly n backticks
// at or after pos, which is what closes the code span the scanner is skipping.
func codeSpanClose(b string, pos, n int) (int, bool) {
	for i := pos; i < len(b); {
		if b[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(b) && b[j] == '`' {
			j++
		}
		if j-i == n {
			return j, true
		}
		i = j
	}
	return 0, false
}

// codeSpanText normalizes a code span's content the way the inline parser's value
// does: one leading and one trailing space are removed when both are there and
// the content is not all blank (util.IsBlank is isSpaceByte). A span over a line
// break is declined, so the content never holds one.
func codeSpanText(content string) string {
	if len(content) < 2 {
		return content
	}
	blank := true
	for i := 0; i < len(content) && blank; i++ {
		blank = isSpaceByte(content[i])
	}
	first, last := content[0], content[len(content)-1]
	if blank || !(first == ' ' || first == '\n') || !(last == ' ' || last == '\n') {
		return content
	}
	return content[1 : len(content)-1]
}

// entityLen reports the length of a character reference at the start of b. The
// inline parser decodes a valid one, so the heading text would no longer be the
// source text; an invalid one stays literal and is safe to copy.
func entityLen(b string) (int, bool) {
	i := 1
	if len(b) > 2 && b[1] == '#' {
		hex := b[2] == 'x' || b[2] == 'X'
		i = 2
		if hex {
			i++
		}
		start := i
		for i < len(b) && (hex && isHexNumeric(b[i]) || !hex && isNumeric(b[i])) {
			i++
		}
		digits, limit := i-start, 7
		if hex {
			limit = 6
		}
		if digits > 0 && digits <= limit && i < len(b) && b[i] == ';' {
			return i + 1, true
		}
		return 0, false
	}
	for i < len(b) && isAlphaNumeric(b[i]) {
		i++
	}
	if i == 1 || i >= len(b) || b[i] != ';' {
		return 0, false
	}
	if _, ok := util.LookUpHTML5EntityByName(b[1:i]); !ok {
		return 0, false
	}
	return i + 1, true
}

// --- code fences and lists ---

type fenceHeader struct {
	char   byte
	len    int
	indent int
}

// openFence parses an opening code fence at byte offset off in raw, returning its
// delimiter and info string. raw keeps its line ending: the fence parser only
// reads an info string when the fence is followed by at least two bytes, so a
// one-character info at EOF is dropped (a quirk worth reproducing exactly).
func openFence(raw []byte, off int) (fenceHeader, []byte, bool) {
	if off >= len(raw) || (raw[off] != '`' && raw[off] != '~') {
		return fenceHeader{}, nil, false
	}
	ch := raw[off]
	i := off
	for i < len(raw) && raw[i] == ch {
		i++
	}
	n := i - off
	if n < 3 {
		return fenceHeader{}, nil, false
	}
	h := fenceHeader{char: ch, len: n, indent: off}
	if i >= len(raw)-1 {
		return h, nil, true
	}
	rest := raw[i:]
	left := spaceLenLeft(rest)
	right := spaceLenRight(rest)
	if left >= len(rest)-right {
		return h, nil, true
	}
	info := rest[left : len(rest)-right]
	if ch == '`' && bytes.IndexByte(info, '`') >= 0 {
		// A backtick fence whose info string holds a backtick is not a fence.
		return fenceHeader{}, nil, false
	}
	return h, info, true
}

// listMarker parses a list item marker at the start of p, returning the byte
// offset just past it, and the ordered list's start number.
func listMarker(p []byte) (markerLen int, ordered bool, number int, ok bool) {
	i := 0
	switch p[0] {
	case '-', '+', '*':
		i = 1
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		for i < len(p) && i < 10 && isNumeric(p[i]) {
			i++
		}
		if i > 9 || i >= len(p) || (p[i] != '.' && p[i] != ')') {
			return 0, false, 0, false
		}
		number = atoiBytes(p[:i])
		i++
		ordered = true
	default:
		return 0, false, 0, false
	}
	// The marker must be followed by a space, a tab or the end of the line: the
	// list parser measures the gap with IndentWidth, which counts only those.
	if i < len(p) && p[i] != ' ' && p[i] != '\t' {
		return 0, false, 0, false
	}
	return i, ordered, number, true
}

// listContentOffset returns the column offset of a list item's content within a
// marker line: the width of the whitespace after the marker, or 1 when that
// whitespace is an indented code block's.
func listContentOffset(rest []byte) int {
	w, _ := indentWidth(rest)
	if w > 4 {
		return 1
	}
	return w
}

// --- byte helpers ---
//
// goldmark has two whitespace sets and uses them inconsistently, so both are
// reproduced: IsSpace (space, tab, CR, LF) drives every syntactic test —
// TrimLeftSpaceLength/TrimRightSpaceLength, IsBlank — while util.TrimLeftSpace/
// TrimRightSpace (which also eat vertical tab and form feed) only appear where a
// value is trimmed for text.

// isSpaceByte is goldmark's util.IsSpace.
func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}

func isBlankLine(b []byte) bool {
	for _, c := range b {
		if !isSpaceByte(c) {
			return false
		}
	}
	return true
}

// isTextSpaceByte is one of util's `spaces` (util.TrimLeftSpace/TrimRightSpace).
func isTextSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

func trimLeftSpace(b []byte) []byte {
	i := 0
	for i < len(b) && isTextSpaceByte(b[i]) {
		i++
	}
	return b[i:]
}

func trimRightSpace(b []byte) []byte {
	i := len(b)
	for i > 0 && isTextSpaceByte(b[i-1]) {
		i--
	}
	return b[:i]
}

// spaceLenLeft and spaceLenRight are util.TrimLeftSpaceLength and
// util.TrimRightSpaceLength.
func spaceLenLeft(b []byte) int {
	i := 0
	for i < len(b) && isSpaceByte(b[i]) {
		i++
	}
	return i
}

func spaceLenRight(b []byte) int {
	i := len(b)
	for i > 0 && isSpaceByte(b[i-1]) {
		i--
	}
	return len(b) - i
}

// indentWidth returns the column width of b's leading whitespace (a tab advances
// to the next multiple of 4) and the byte offset of its first other byte.
func indentWidth(b []byte) (width, pos int) {
	for i := 0; i < len(b); i++ {
		switch b[i] {
		case ' ':
			width++
		case '\t':
			width += 4 - width%4
		default:
			return width, i
		}
		pos = i + 1
	}
	return width, pos
}

// stripQuoteMarker consumes a block quote marker at up to 3 spaces of
// indentation, plus the single space or tab that may follow it.
func stripQuoteMarker(b []byte) ([]byte, bool) {
	w, pos := indentWidth(b)
	if w > 3 || pos >= len(b) || b[pos] != '>' {
		return nil, false
	}
	pos++
	if pos < len(b) && (b[pos] == ' ' || b[pos] == '\t') {
		pos++
	}
	return b[pos:], true
}

// paragraphHasContent reports whether the block parser's strings.TrimSpace would
// keep anything from this line. A line of nothing but Unicode space — a form
// feed, a no-break space — is trimmed away, so it opens no level-0 node. The
// first byte answers the ordinary case, so the trim's scan only runs for a line
// that starts with space or a non-ASCII byte.
func paragraphHasContent(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	if c := b[0]; c > ' ' && c < 0x7f {
		return true
	}
	return len(bytes.TrimSpace(b)) > 0
}

// isThematicBreakLine reports a thematic break at up to 3 spaces of indentation
// (p already excludes the indentation).
func isThematicBreak(p []byte) bool {
	ok, _ := thematicBreak(p)
	return ok
}

// thematicBreak is isThematicBreak that also reports the index of the byte that
// ruled the break out (len(p) when nothing did), so a caller walking shorter
// suffixes of the same line can decide without rescanning.
func thematicBreak(p []byte) (bool, int) {
	var mark byte
	count := 0
	for i, c := range p {
		if isSpaceByte(c) {
			continue
		}
		if mark == 0 {
			if c != '*' && c != '-' && c != '_' {
				return false, i
			}
			mark, count = c, 1
			continue
		}
		if c != mark {
			return false, i
		}
		count++
	}
	return count > 2, len(p)
}

// generatedMarker is the sentinel the renderer writes into every file it owns.
// Its pre-rename spelling is still recognized so trees generated before the
// renderer moved to reqmd-import keep parsing cleanly.
const (
	generatedMarker       = "<!-- reqmd: generated -->"
	legacyGeneratedMarker = "<!-- reqmd-code: generated -->"
)

// isGeneratedMarker reports whether text — an HTML comment block, or the line
// the scanner read — is one of the renderer's generated-content markers. Such a
// block is tool metadata: keeping it would open a phantom headingless content
// node in every generated document.
func isGeneratedMarker(text []byte) bool {
	switch strings.TrimSpace(string(text)) {
	case generatedMarker, legacyGeneratedMarker:
		return true
	}
	return false
}

func isAlpha(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isNumeric(c byte) bool {
	return c >= '0' && c <= '9'
}

func isAlphaNumeric(c byte) bool {
	return isAlpha(c) || isNumeric(c)
}

func isHexNumeric(c byte) bool {
	return isNumeric(c) || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func isASCIIPunct(c byte) bool {
	return c >= '!' && c <= '/' || c >= ':' && c <= '@' ||
		c >= '[' && c <= '`' || c >= '{' && c <= '~'
}

func isAttrSeparator(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}

func isAttrNameStart(c byte) bool { return isAlpha(c) || c == '_' || c == ':' }

func isAttrNameByte(c byte) bool {
	return isAlphaNumeric(c) || c == ':' || c == '.' || c == '_' || c == '-'
}

func isUnquotedAttrValueByte(c byte) bool {
	return c > 0x20 && c < 0xff && c != '"' && c != '\'' && c != '=' && c != '<' && c != '>' && c != '`'
}

func hasPrefixFold(b []byte, s string) bool {
	if len(b) < len(s) {
		return false
	}
	for i := 0; i < len(s); i++ {
		c, d := b[i], s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if d >= 'A' && d <= 'Z' {
			d += 'a' - 'A'
		}
		if c != d {
			return false
		}
	}
	return true
}

func containsFold(b []byte, s string) bool {
	for i := 0; i+len(s) <= len(b); i++ {
		if hasPrefixFold(b[i:], s) {
			return true
		}
	}
	return false
}

func atoiBytes(b []byte) int {
	n := 0
	for _, c := range b {
		n = n*10 + int(c-'0')
	}
	return n
}

// lineAt returns the line starting at pos, including its newline.
func lineAt(src []byte, pos int) []byte {
	if i := bytes.IndexByte(src[pos:], '\n'); i >= 0 {
		return src[pos : pos+i+1]
	}
	return src[pos:]
}

// lineText returns line without its trailing newline, which is the form the
// block parsers see.
func lineText(line []byte) []byte {
	if n := len(line); n > 0 && line[n-1] == '\n' {
		return line[:n-1]
	}
	return line
}
