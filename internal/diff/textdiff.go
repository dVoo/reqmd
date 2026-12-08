package diff

import (
	"fmt"
	"slices"
	"strings"
)

const (
	// textDiffContext is the number of unchanged lines shown around a change.
	textDiffContext = 2
	// textDiffMaxGap is the largest run of unchanged lines two changes may span
	// and still share a hunk: two context blocks that would touch (or overlap)
	// are cheaper to read as one hunk.
	textDiffMaxGap = 2 * textDiffContext
	// textDiffMaxCells bounds the LCS table. Above it the diff degrades to
	// "every old line removed, every new line added" — a whole-paragraph edit
	// reads the same either way, and the report must never allocate a matrix
	// that size.
	textDiffMaxCells = 400_000
	// textDiffMaxLines caps the rendered lines kept in a TextDiff. The counts
	// stay whole; only the rendering is truncated, with Omitted recording how
	// much was dropped.
	textDiffMaxLines = 40
)

// TextDiff is a line-level diff between two prose blobs (a requirement body or
// rationale). Lines are unified-diff-style strings: " text" unchanged,
// "-text" removed, "+text" added, "@@ ... @@" a hunk boundary.
//
// Added and Removed count every added and removed line in the full diff, not
// just the ones that fit in Lines.
type TextDiff struct {
	Lines   []string `json:"lines"`
	Added   int      `json:"added"`
	Removed int      `json:"removed"`
	Omitted int      `json:"omitted,omitempty"`
}

// diffText compares two prose blobs and returns nil when they are equal once
// normalized, so an unchanged requirement stays Unchanged and no empty diff is
// reported.
func diffText(oldText, newText string) *TextDiff {
	oldLines := normalizeLines(oldText)
	newLines := normalizeLines(newText)
	if slices.Equal(oldLines, newLines) {
		return nil
	}

	ops := diffOps(oldLines, newLines)
	d := &TextDiff{}
	for _, op := range ops {
		switch op.kind {
		case opDelete:
			d.Removed++
		case opInsert:
			d.Added++
		}
	}

	lines := renderHunks(ops)
	if len(lines) > textDiffMaxLines {
		// Keep both ends, not just the head: a wholesale rewrite emits every
		// removal before every addition, so a head-only cap would show the old
		// text and hide the new one entirely. The dropped middle is counted in
		// Omitted, which every consumer reports.
		half := textDiffMaxLines / 2
		d.Omitted = len(lines) - textDiffMaxLines
		lines = append(lines[:half:half], lines[len(lines)-half:]...)
	}
	d.Lines = lines
	return d
}

// normalizeLines splits prose into lines, ignoring the formatting an editor may
// have changed: CRLF and lone CR become LF, trailing spaces and tabs are
// dropped, and leading/trailing blank lines are trimmed. Internal blank lines
// and indentation are content and survive.
func normalizeLines(s string) []string {
	if strings.IndexByte(s, '\r') >= 0 {
		s = strings.ReplaceAll(s, "\r\n", "\n")
		s = strings.ReplaceAll(s, "\r", "\n")
	}
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	s = strings.Trim(strings.Join(lines, "\n"), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// opKind is one step of a line diff.
type opKind uint8

const (
	opEqual opKind = iota
	opDelete
	opInsert
)

// diffOp is a single line of the line diff, with no source position attached:
// positions are derived once the ops are grouped into hunks.
type diffOp struct {
	kind opKind
	text string
}

// diffOps produces the full line diff: common prefix and suffix are trimmed
// first (cheap, and they are context the hunks may add back), and only the
// differing middle is aligned.
func diffOps(a, b []string) []diffOp {
	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix &&
		a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}

	ops := make([]diffOp, 0, len(a)+len(b))
	for _, line := range a[:prefix] {
		ops = append(ops, diffOp{kind: opEqual, text: line})
	}
	ops = append(ops, lcsOps(a[prefix:len(a)-suffix], b[prefix:len(b)-suffix])...)
	for _, line := range a[len(a)-suffix:] {
		ops = append(ops, diffOp{kind: opEqual, text: line})
	}
	return ops
}

// lcsOps aligns two differing line runs with a longest-common-subsequence
// table. The table is int32 and guarded by a cell budget: past it the diff
// falls back to "all removed, then all added" rather than allocate a matrix
// that can only produce an unreadable report anyway.
func lcsOps(a, b []string) []diffOp {
	n, m := len(a), len(b)
	if n == 0 || m == 0 || n*m > textDiffMaxCells {
		return replaceAll(a, b)
	}

	width := m + 1
	table := make([]int32, (n+1)*width)
	// Fill bottom-up so table[i][j] is the LCS length of a[i:] and b[j:].
	for i := n - 1; i >= 0; i-- {
		row := i * width
		next := row + width
		for j := m - 1; j >= 0; j-- {
			switch {
			case a[i] == b[j]:
				table[row+j] = table[next+j+1] + 1
			case table[next+j] >= table[row+j+1]:
				table[row+j] = table[next+j]
			default:
				table[row+j] = table[row+j+1]
			}
		}
	}

	ops := make([]diffOp, 0, n+m)
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			ops = append(ops, diffOp{kind: opEqual, text: a[i]})
			i++
			j++
		// Deletion wins a tie so every replacement reads "-old" then "+new".
		case table[(i+1)*width+j] >= table[i*width+j+1]:
			ops = append(ops, diffOp{kind: opDelete, text: a[i]})
			i++
		default:
			ops = append(ops, diffOp{kind: opInsert, text: b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		ops = append(ops, diffOp{kind: opDelete, text: a[i]})
	}
	for ; j < m; j++ {
		ops = append(ops, diffOp{kind: opInsert, text: b[j]})
	}
	return ops
}

// replaceAll is the unaligned fallback: every old line removed before any new
// line is added.
func replaceAll(a, b []string) []diffOp {
	ops := make([]diffOp, 0, len(a)+len(b))
	for _, line := range a {
		ops = append(ops, diffOp{kind: opDelete, text: line})
	}
	for _, line := range b {
		ops = append(ops, diffOp{kind: opInsert, text: line})
	}
	return ops
}

// opSpan is a half-open range of op indexes rendered as one hunk.
type opSpan struct{ start, end int }

// hunkSpans groups the changes into hunks of two context lines, merging changes
// separated by at most textDiffMaxGap unchanged lines.
func hunkSpans(ops []diffOp) []opSpan {
	changes := make([]int, 0, len(ops))
	for i, op := range ops {
		if op.kind != opEqual {
			changes = append(changes, i)
		}
	}
	if len(changes) == 0 {
		return nil
	}

	spans := make([]opSpan, 0, len(changes))
	first, last := changes[0], changes[0]
	for _, idx := range changes[1:] {
		if idx-last-1 <= textDiffMaxGap {
			last = idx
			continue
		}
		spans = append(spans, spanAround(ops, first, last))
		first, last = idx, idx
	}
	return append(spans, spanAround(ops, first, last))
}

// spanAround widens a change range by the context lines it may show.
func spanAround(ops []diffOp, first, last int) opSpan {
	start := first - textDiffContext
	if start < 0 {
		start = 0
	}
	end := last + 1 + textDiffContext
	if end > len(ops) {
		end = len(ops)
	}
	return opSpan{start: start, end: end}
}

// renderHunks turns the op list into unified-diff-style lines. A hunk header
// ("@@ -a,b +c,d @@") is emitted only when lines were elided before the hunk,
// so a diff that starts at line 1 and fits one hunk stays header-free.
func renderHunks(ops []diffOp) []string {
	spans := hunkSpans(ops)
	if len(spans) == 0 {
		return nil
	}

	// oldBefore[i]/newBefore[i] count the old/new lines that precede op i, so a
	// hunk's start line and length come straight from the table.
	oldBefore := make([]int, len(ops)+1)
	newBefore := make([]int, len(ops)+1)
	for i, op := range ops {
		oldBefore[i+1] = oldBefore[i]
		newBefore[i+1] = newBefore[i]
		switch op.kind {
		case opEqual:
			oldBefore[i+1]++
			newBefore[i+1]++
		case opDelete:
			oldBefore[i+1]++
		case opInsert:
			newBefore[i+1]++
		}
	}

	lines := make([]string, 0, len(ops))
	for hunkIndex, sp := range spans {
		oldStart := oldBefore[sp.start]
		newStart := newBefore[sp.start]
		oldCount := oldBefore[sp.end] - oldBefore[sp.start]
		newCount := newBefore[sp.end] - newBefore[sp.start]
		// A zero-length range names the line it starts after, as unified diff
		// does: "@@ -3,0 +4,2 @@" inserts after line 3, not after line 4.
		if oldCount > 0 {
			oldStart++
		}
		if newCount > 0 {
			newStart++
		}
		if hunkIndex > 0 || oldStart > 1 || newStart > 1 {
			lines = append(lines, fmt.Sprintf("@@ -%d,%d +%d,%d @@", oldStart, oldCount, newStart, newCount))
		}
		for _, op := range ops[sp.start:sp.end] {
			switch op.kind {
			case opDelete:
				lines = append(lines, "-"+op.text)
			case opInsert:
				lines = append(lines, "+"+op.text)
			default:
				lines = append(lines, " "+op.text)
			}
		}
	}
	return lines
}
