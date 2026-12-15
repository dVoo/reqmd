// Package repin implements the `reqmd repin` command: it computes
// version-pin changes (proposed or applied) for a reqmd spec tree.
//
// The package separates computation from application: Build parses
// the tree and produces a sorted list of RepinDelta values; Apply
// takes those deltas and rewrites the source files in place, scoped
// to ```reqmd blocks only so surrounding Markdown prose is left
// untouched.
package repin

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/schema"
)

// Result is the value Build returns: a sorted list of deltas plus a
// per-file summary derived from the same list. The caller passes
// Deltas to Apply or to one of the Format* functions.
//
// The JSON field names form the stable contract for the
// `reqmd repin --json` interface.
type Result struct {
	ByFile   map[string]int     `json:"by_file"`
	Deltas   []graph.RepinDelta `json:"deltas"`
	Outdated int                `json:"outdated"`
	Unpinned int                `json:"unpinned"`
	Predated int                `json:"predated"`
}

// ApplyReport describes the outcome of a repin apply step. Applied is
// the number of pins actually rewritten on disk: one per delta that
// found its ref inside a trace attribute, so prose that repeats the
// same ref string — a disposition-reason, a custom note attribute — and
// a block that suppresses version-pin never inflate it. A delta whose
// SourceRef isn't found in a trace attribute is a no-op and not
// counted. Skipped holds the predated deltas, which repin never
// auto-fixes. Files is the number of distinct spec files actually
// rewritten.
type ApplyReport struct {
	Skipped []graph.RepinDelta `json:"skipped"`
	Applied int                `json:"applied"`
	Files   int                `json:"files"`
}

// Applicable counts the deltas Apply will write and the distinct files
// they touch. Predated findings are surfaced in the change list but
// never auto-fixed, so this — not len(Deltas) — is the count the
// confirmation prompt and any "will be applied" statement must show.
func Applicable(deltas []graph.RepinDelta) (changes, files int) {
	seen := make(map[string]struct{}, 8)
	for _, d := range deltas {
		if d.Kind == "predated" {
			continue
		}
		changes++
		seen[d.File] = struct{}{}
	}
	return changes, len(seen)
}

// Build parses the spec tree at root and returns the list of
// version-pin changes that repin would propose (or apply, when
// followed by Apply). When promoteUnpinned is true, refs without
// a pin against a versioned upstream are also proposed for pinning
// — converting "no claim" into "claimed at current version". reg is the
// invocation's schema registry, and a schema that does not compile is a parse
// error of the run.
//
// The returned Result is sorted (delegated to graph.RepinDeltas).
func Build(root string, promoteUnpinned bool, reg *schema.SchemaRegistry) (Result, error) {
	// Apply rewrites the reqmd blocks from the source file, never from a node's
	// Body, so the prose can be released at parse time.
	docs, err := parser.Discover(root, parser.ParseOptions{Registry: reg, DropBodies: true})
	if err != nil {
		return Result{}, fmt.Errorf("discovering docs: %w", err)
	}
	g, err := graph.New(docs, nil)
	if err != nil {
		return Result{}, fmt.Errorf("building graph: %w", err)
	}
	deltas := g.RepinDeltas(promoteUnpinned)
	if deltas == nil {
		deltas = []graph.RepinDelta{}
	}
	res := Result{Deltas: deltas, ByFile: make(map[string]int)}
	for _, d := range deltas {
		res.ByFile[d.File]++
		switch d.Kind {
		case "outdated":
			res.Outdated++
		case "unpinned":
			res.Unpinned++
		case "predated":
			res.Predated++
		}
	}
	return res, nil
}

// reqmd:trace SW-REPIN-001
// Apply rewrites each file containing at least one outdated or
// unpinned delta. Predated deltas are reported back in the Skipped
// slice and never applied — they are data-integrity errors that
// require manual review.
//
// The rewrite is scoped twice over. It only reads ```reqmd blocks
// (parser.AttrBlockRanges), and inside a block it only touches the
// value of the trace attribute: that is the only place a ref is a pin
// claim. The same ref string spelled out in disposition-reason, in a
// custom attribute, or in a comment is authored prose and stays
// byte-identical. A block whose reqmd-suppress list names version-pin
// is skipped entirely, because the graph drops that requirement's
// finding and rewriting its pin would erase the suppression's reason
// without a trace.
//
// Files are read and rewritten relative to root through an os.Root, so a
// delta path can never escape the requirements tree. If a write fails the
// function returns the error; the apply report lists every delta that was
// successfully applied.
func Apply(root string, deltas []graph.RepinDelta) (ApplyReport, error) {
	report := ApplyReport{}

	// Predated deltas are never auto-fixed. skip is pre-allocated so
	// the JSON marshal emits [] (not null) when there are none.
	apply := make([]graph.RepinDelta, 0, len(deltas))
	skip := make([]graph.RepinDelta, 0)
	for _, d := range deltas {
		if d.Kind == "predated" {
			skip = append(skip, d)
			continue
		}
		apply = append(apply, d)
	}

	rootDir, err := os.OpenRoot(root)
	if err != nil {
		return report, fmt.Errorf("opening %s: %w", root, err)
	}
	defer func() { _ = rootDir.Close() }()

	// Group by file to minimise reads.
	byFile := make(map[string][]graph.RepinDelta)
	for _, d := range apply {
		byFile[d.File] = append(byFile[d.File], d)
	}

	// Read and rewrite every file before writing any: a failure partway through
	// (an escaping link, an unreadable file) must not leave a half-applied tree
	// behind an exit status that says nothing was written.
	type rewrite struct {
		path    string
		rel     string
		content []byte
		mode    os.FileMode
		matches int
	}
	rewrites := make([]rewrite, 0, len(byFile))
	for path, fileDeltas := range byFile {
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return report, fmt.Errorf("resolving %s under %s: %w", path, root, relErr)
		}
		rel = filepath.ToSlash(rel)
		src, readErr := rootDir.ReadFile(rel)
		if readErr != nil {
			return report, fmt.Errorf("reading %s: %w", path, readErr)
		}
		updated, matches := applyToFile(src, fileDeltas)
		if matches == 0 {
			// No ref was actually replaced; leave the file untouched
			// and don't count it toward Files.
			continue
		}
		mode := os.FileMode(0o644)
		if info, statErr := rootDir.Stat(rel); statErr == nil {
			mode = info.Mode().Perm()
		}
		rewrites = append(rewrites, rewrite{path: path, rel: rel, content: updated, mode: mode, matches: matches})
	}

	sort.Slice(rewrites, func(i, j int) bool { return rewrites[i].path < rewrites[j].path })
	for _, r := range rewrites {
		if writeErr := rootDir.WriteFile(r.rel, r.content, r.mode); writeErr != nil {
			return report, fmt.Errorf("writing %s: %w", r.path, writeErr)
		}
		report.Applied += r.matches
		report.Files++
	}
	report.Skipped = skip
	return report, nil
}

// applyToFile rewrites the trace and top-level item-ref attributes of src so
// that each delta's SourceRef is replaced with the new ref form. The blocks come
// from the parser's own fence scanner (parser.AttrBlockRanges), so a block
// `reqmd check` read as a requirement's attributes is a block repin rewrites —
// an indented fence, a `~~~` fence or a fence left unclosed at EOF included. A
// block that suppresses version-pin is left alone: the graph proposes no change
// there.
//
// Returns the (possibly rewritten) bytes and the number of pins actually
// rewritten: one per delta whose ref was found and replaced, so repeating the
// same ref string three times in one attribute counts once.
func applyToFile(src []byte, deltas []graph.RepinDelta) ([]byte, int) {
	ranges := parser.AttrBlockRanges(src)
	if len(ranges) == 0 {
		return src, 0
	}
	// Group deltas by the attribute field that holds the ref. An empty Attr
	// means the historical trace attribute. A literal dotted key such as
	// "links.peer" is a top-level YAML key and rewrites like any other field;
	// an actual nested YAML map is not found by keyValueRange below and is
	// therefore left untouched instead of corrupting the block.
	// shortcut: nested object YAML maps are deferred until a YAML-node writer
	// exists; rewriting indented YAML with byte ranges would risk corruption.
	byAttr := make(map[string][]graph.RepinDelta)
	for _, d := range deltas {
		attr := d.Attr
		if attr == "" {
			attr = model.AttrTrace
		}
		byAttr[attr] = append(byAttr[attr], d)
	}
	attrs := make([]string, 0, len(byAttr))
	pairsByAttr := make(map[string][]refPair, len(byAttr))
	for attr, ds := range byAttr {
		pairs := buildPairs(attr, ds)
		if len(pairs) == 0 {
			continue
		}
		pairsByAttr[attr] = pairs
		attrs = append(attrs, attr)
	}
	if len(attrs) == 0 {
		return src, 0
	}
	sort.Strings(attrs)

	// Process ranges in reverse so byte offsets remain valid as we
	// mutate the buffer.
	out := src
	written := make(map[string]struct{}, len(deltas))
	type replacement struct {
		start, end int
		value      []byte
	}
	for _, r := range slices.Backward(ranges) {
		block := out[r.Start:r.End]
		if blockSuppresses(block, graph.CodeVersionPin) {
			continue
		}
		var reps []replacement
		for _, attr := range attrs {
			start, end, ok := keyValueRange(block, attr)
			if !ok {
				continue
			}
			value, keys := applyPairsToValue(block[start:end], pairsByAttr[attr])
			if len(keys) == 0 {
				continue
			}
			for _, k := range keys {
				written[k] = struct{}{}
			}
			reps = append(reps, replacement{start: start, end: end, value: value})
		}
		if len(reps) == 0 {
			continue
		}
		// Apply replacements from the end of the block so earlier offsets stay
		// valid when several item-ref fields share one reqmd block.
		sort.Slice(reps, func(i, j int) bool { return reps[i].start > reps[j].start })
		newBlock := append([]byte(nil), block...)
		for _, rep := range reps {
			next := make([]byte, 0, len(newBlock)-rep.end+rep.start+len(rep.value))
			next = append(next, newBlock[:rep.start]...)
			next = append(next, rep.value...)
			next = append(next, newBlock[rep.end:]...)
			newBlock = next
		}
		out = append(append(append([]byte{}, out[:r.Start]...), newBlock...), out[r.End:]...)
	}

	applied := 0
	for _, attr := range attrs {
		for _, p := range pairsByAttr[attr] {
			if _, ok := written[p.key]; ok {
				applied++
			}
		}
	}
	return out, applied
}

// keyValueRange returns the byte range of the value of a top-level key in a
// reqmd block's inner YAML. Top-level means the key line sits at the block's base
// indentation, so an indented fence (whose inner lines all carry the fence's
// indent) still resolves. The range starts just past the colon and ends where
// the key's node ends: a deeper-indented block collection below the key line
// belongs to it, the next line back at base indentation does not. Comments and
// blank lines outside the node are never part of it.
//
// Only this range is a pin claim: everything else in the block is authored prose.
func keyValueRange(block []byte, key string) (start, end int, ok bool) {
	prefix := key + ":"
	base := -1
	found := false
	for pos := 0; pos < len(block); {
		stop := lineStop(block, pos)
		text := bytes.TrimLeft(block[pos:stop], " ")
		if len(bytes.TrimSpace(text)) == 0 {
			pos = stop
			continue
		}
		indent := stop - pos - len(text)
		if base < 0 {
			base = indent
		}
		switch {
		case indent > base:
			// A block collection's item: part of the key's node.
			if found {
				end = stop
			}
		case found:
			return start, end, true
		case bytes.HasPrefix(text, []byte(prefix)):
			start, end, found = pos+indent+len(prefix), stop, true
		}
		pos = stop
	}
	return start, end, found
}

// lineStop returns the offset just past the line starting at pos, including its
// terminator, or len(buf) for a last line without one.
func lineStop(buf []byte, pos int) int {
	if i := bytes.IndexByte(buf[pos:], '\n'); i >= 0 {
		return pos + i + 1
	}
	return len(buf)
}

// blockSuppresses reports whether a block's reqmd-suppress list names code. The
// graph drops that requirement's finding, so a rewrite must drop the pin too.
func blockSuppresses(block []byte, code string) bool {
	start, end, ok := keyValueRange(block, model.AttrSuppress)
	if !ok {
		return false
	}
	val, want := block[start:end], []byte(code)
	for i := 0; ; {
		j := bytes.Index(val[i:], want)
		if j < 0 {
			return false
		}
		j += i
		k := j + len(want)
		if (j == 0 || !isCodeByte(val[j-1])) && (k == len(val) || !isCodeByte(val[k])) {
			return true
		}
		i = k
	}
}

// isCodeByte reports whether c can continue a finding code, so a suppression
// entry matches a whole code and not a prefix of a longer one.
func isCodeByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_'
}

// refPair is a pre-computed (oldRef, newRef) pair ready for byte
// matching. old and new are []byte (not strings) to avoid
// repeated []byte() conversions inside the hot scan loop. key is the
// identity of the written pin, so one replacement counts once even
// when a delta is duplicated.
type refPair struct {
	old, new []byte
	key      string
}

// buildPairs projects one attribute's slice of RepinDelta into refPairs,
// dropping any delta whose old ref already equals the new ref (no-op). The key
// includes the attribute name so one source ref in two fields is two claims.
func buildPairs(attr string, deltas []graph.RepinDelta) []refPair {
	pairs := make([]refPair, 0, len(deltas))
	for _, d := range deltas {
		oldRef := d.SourceRef
		newRef := newRefFrom(d)
		if oldRef == newRef {
			continue
		}
		pairs = append(pairs, refPair{old: []byte(oldRef), new: []byte(newRef), key: attr + "\x00" + oldRef + "\x00" + newRef})
	}
	return pairs
}

// applyPairsToValue scans a trace attribute's value and emits a new []byte with
// every whole-ref match replaced, plus the keys of the pins it rewrote. At each
// position it takes the earliest next match across all pairs, copies the
// unmatched run verbatim, then emits the replacement.
//
// Cost note: this is N sub-scans into one output buffer, where N is
// len(pairs) — not a true single pass. For the typical repin
// workload (a handful of deltas, small reqmd blocks) this is fine;
// an Aho-Corasick automaton would be the single-pass alternative but
// is overkill here.
func applyPairsToValue(value []byte, pairs []refPair) ([]byte, []string) {
	out := make([]byte, 0, len(value))
	var written []string
	pos := 0
	for pos < len(value) {
		best, bestEnd, bestPair := -1, 0, -1
		for i := range pairs {
			at, ok := nextRef(value, pos, pairs[i].old)
			if !ok || (best >= 0 && at >= best) {
				continue
			}
			best, bestEnd, bestPair = at, at+len(pairs[i].old), i
		}
		if best < 0 {
			out = append(out, value[pos:]...)
			break
		}
		out = append(out, value[pos:best]...)
		out = append(out, pairs[bestPair].new...)
		pos = bestEnd
		written = append(written, pairs[bestPair].key)
	}
	return out, written
}

// nextRef returns the offset of the first whole-ref occurrence of old at or after
// pos. A hit that is only part of a longer token is not a match, and the scan
// advances one byte past it rather than giving up: an earlier mention of the
// same ref inside a longer identifier must not hide a real one later in the
// value.
func nextRef(buf []byte, pos int, old []byte) (int, bool) {
	for pos < len(buf) {
		rel := bytes.Index(buf[pos:], old)
		if rel < 0 {
			return 0, false
		}
		at := pos + rel
		if isRefBoundary(buf, at, at+len(old)) {
			return at, true
		}
		pos = at + 1
	}
	return 0, false
}

// isRefBoundary reports whether the match at [start, end) inside buf
// is a whole ref (not a substring of a longer token). Both edges are
// checked:
//   - The byte before the match must be a list-element starter (`[`,
//     `,`, whitespace, a quote, or start-of-value) so we don't match
//     "UP-001" inside "XUP-001".
//   - The byte after the match must be a list-element terminator (` `,
//     `\t`, `\n`, `\r`, `,`, `]`, a quote, or end-of-value) so we don't
//     match "UP-001" inside "UP-001X".
//   - The byte after must NOT be `~` — that would mean we matched the
//     prefix of a longer ref (e.g. "UP-001" inside "UP-001~3"), which
//     must never be rewritten.
//
// A quote is a boundary on both sides because YAML lets a list item or a whole
// flow sequence be quoted: `trace: ["UP-001~3"]` is the same pin as
// `trace: [UP-001~3]`.
func isRefBoundary(buf []byte, start, end int) bool {
	// Start boundary: the byte before must be a list starter or the start of
	// the value.
	if start > 0 {
		switch buf[start-1] {
		case ' ', '\t', '\n', '\r', ',', '[', '"', '\'':
			// ok
		default:
			return false
		}
	}
	// End boundary.
	if end >= len(buf) {
		return true
	}
	if buf[end] == '~' {
		return false
	}
	switch buf[end] {
	case ' ', '\t', '\n', '\r', ',', ']', '"', '\'':
		return true
	}
	return false
}

// newRefFrom computes the new source-form ref string for a delta.
// The transform is:
//   - "doc-id/ID~1" + newPin=3 → "doc-id/ID~3"
//   - "ID~1"       + newPin=3 → "ID~3"
//   - "doc-id/ID"  + newPin=3 → "doc-id/ID~3"  (unpinned promote)
//   - "ID"         + newPin=3 → "ID~3"          (unpinned promote)
func newRefFrom(d graph.RepinDelta) string {
	bare, _, _ := model.StripPin(d.SourceRef)
	return bare + "~" + strconv.Itoa(d.NewPin)
}

// FormatText renders the Result as the human-readable change list
// shown by `reqmd repin` in dry-run mode. The format is:
//
//	spec/path/to/file.md  REQ-ID  REF → REF~newPin
//	...
//	N outdated + M unpinned + P predated refs across K files.
func FormatText(res Result) string {
	if len(res.Deltas) == 0 {
		return "no version-pin changes needed\n"
	}
	var b strings.Builder
	for _, d := range res.Deltas {
		oldRef, _, _ := model.StripPin(d.SourceRef)
		fmt.Fprintf(&b, "%s  %s  %s → %s\n",
			filepath.ToSlash(d.File),
			d.ReqID,
			oldRef,
			newRefFrom(d),
		)
	}
	fmt.Fprintf(&b, "%d outdated, %d unpinned, %d predated across %d files.\n",
		res.Outdated, res.Unpinned, res.Predated, len(res.ByFile))
	return b.String()
}

// FormatTextApplied renders an ApplyReport as a one-line summary.
// Used after a successful --yes run. One "change" is one rewritten
// pin, not one byte replacement, so the number matches what the
// confirmation prompt offered.
func FormatTextApplied(rep ApplyReport) string {
	if rep.Applied == 0 {
		return "no changes applied\n"
	}
	return fmt.Sprintf("applied %d changes across %d files\n", rep.Applied, rep.Files)
}
