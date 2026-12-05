package parser

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/dVoo/reqmd/internal/model"

	"gopkg.in/yaml.v3"
)

// errUnsupported is returned by the scanner for input outside the subset it
// can parse *exactly*: nested collections, block and multi-line scalars,
// duplicate keys, and scalars yaml.v3 would type differently (floats,
// timestamps, hex, big integers). decodeAttrs then re-parses the whole block
// with yaml.v3, so the result never depends on which path produced it. A shape
// yaml.v3 accepts must never be a hard error here: the schema, not this
// scanner, decides what a reqmd block may contain.
var errUnsupported = errors.New("attr scanner: unsupported syntax")

// decodeAttrs parses the contents of an ```reqmd block into a map. It runs the
// fast line scanner first and falls back to yaml.v3 for anything the scanner
// cannot reproduce byte-for-byte (see errUnsupported).
func decodeAttrs(src string) (map[string]any, error) {
	return decodeAttrsAt(src, nil)
}

// decodeAttrsAt is decodeAttrs for a block read from a file. startLine resolves
// the 1-based line the block's first line sits on, and is called only when an
// error has to name a line, so a block that decodes never pays for it. A nil
// startLine keeps every line number block-relative, which is what an isolated
// block (a test, a rewrite) wants.
func decodeAttrsAt(src string, startLine func() int) (map[string]any, error) {
	attrs, err := decodeAttrYAML(src, startLine)
	if err == nil {
		return attrs, nil
	}
	if !errors.Is(err, errUnsupported) {
		return nil, err
	}
	// yaml.v3 merges into an existing map, so starting from an empty one
	// keeps the result identical to a fresh nil map and allocates once.
	m := make(map[string]any, 8)
	if yamlErr := yaml.Unmarshal([]byte(src), &m); yamlErr != nil {
		return nil, fmt.Errorf("parsing reqmd block as YAML: %w", shiftYAMLLines(yamlErr, startLine))
	}
	// yaml.v3 retypes some scalars to non-JSON Go values (a timestamp becomes
	// a time.Time); normalize them so the schema sees what JSON encoding sees.
	for k, v := range m {
		m[k] = normalizeYAMLValue(v)
	}
	return m, nil
}

// applyAttrYAML decodes a reqmd block into n. It is the one place a reqmd block
// becomes a requirement's attributes — the block parser and the byte scanner
// both call it — so neither the decoding nor the suppression extraction can
// drift between the two parse paths. startLine resolves the 1-based file line
// of the block's first line; it is called only on the error path, so a block
// that decodes costs the byte scanner nothing extra.
func applyAttrYAML(n *model.Node, block []byte, startLine func() int) error {
	attrs, err := decodeAttrsAt(string(block), startLine)
	if err != nil {
		return fmt.Errorf("req %s: invalid attr YAML: %w", n.ID, err)
	}
	model.ApplyAttrs(n, attrs)
	return nil
}

// decodeAttrYAML is the fast path: it parses a small flat YAML map (the
// contents of an ```reqmd block) into map[string]any without building the
// intermediate YAML document AST that yaml.v3 allocates.
//
// Supported syntax (covers all real-world reqmd blocks):
//   - key: value          (scalar: string, int, bool)
//   - key: "quoted value" (quoted string — quotes stripped)
//   - key:                (list — following lines are "  - item")
//   - item1
//   - item2
//   - # comment           (ignored)
//   - blank lines          (ignored)
//
// A quoted or explicit-key mapping key (`"a": v`, `'a': v`, `? a: v`) is not
// modelled here — the key is taken raw from the line — so it reports
// errUnsupported and yaml.v3 unquotes it.
//
// Values are typed as yaml.v3 would type them:
//   - unquoted → string (unless it's an int or bool literal)
//   - "true"/"false" → bool
//   - integer → int
//   - quoted → string (always, even if contents look like a number)
//   - list items → []any of strings
//
// Anything it cannot reproduce exactly — malformed input, nested maps or
// lists of maps, flow mappings, block and multi-line scalars, duplicate keys, a
// scalar yaml.v3 would retype (float, timestamp, hex, big integer), or a
// quoted/flow value followed by a trailing comment — returns errUnsupported so
// decodeAttrs re-parses the block with yaml.v3. Callers should use decodeAttrs,
// not this function directly.
func decodeAttrYAML(src string, startLine func() int) (map[string]any, error) {
	m := make(map[string]any, 8)
	lines := strings.Split(src, "\n")

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		// Skip blank lines and comments.
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Top-level keys start at column 0. An indented line is a continuation
		// of the previous value, a nested block or invalid YAML, none of which
		// this scanner models: let yaml.v3 decide.
		if line[0] == ' ' || line[0] == '\t' {
			return nil, errUnsupported
		}

		// A quoted or explicit-key (`?`) mapping key keeps its quotes in a raw
		// line split: yaml.v3 unquotes it, so let it parse the block.
		switch trimmed[0] {
		case '"', '\'', '?':
			return nil, errUnsupported
		}

		// Split key: value.
		keyRaw, valueRaw, found := strings.Cut(trimmed, ":")
		if !found {
			// A line that is not `key: value` is a document marker, a bare
			// scalar or invalid YAML: yaml.v3 decides.
			return nil, errUnsupported
		}
		key := strings.TrimSpace(keyRaw)
		valuePart := strings.TrimSpace(valueRaw)

		if key == "" {
			// yaml.v3 rejects an empty mapping key too, in every shape this
			// scanner can see it.
			return nil, fmt.Errorf("empty key on line: %q", trimmed)
		}
		if _, dup := m[key]; dup {
			// yaml.v3 rejects a duplicate mapping key as well.
			return nil, fmt.Errorf("line %d: duplicate key %q", blockLine(startLine, i), key)
		}

		if valuePart != "" {
			// A quoted or flow value must close at end-of-line; anything after
			// the closing token is a trailing comment, which yaml.v3 handles.
			if !closedAtEOL(valuePart) {
				return nil, errUnsupported
			}
			// Scalar value on the same line.
			switch valuePart[0] {
			case '"', '\'':
				s, err := unquoteYAML(valuePart)
				if err != nil {
					return nil, fmt.Errorf("line %d: %w", blockLine(startLine, i), err)
				}
				m[key] = s
			case '[':
				// Flow sequence: [item1, item2]
				items, err := parseFlowSeq(valuePart)
				if err != nil {
					return nil, fmt.Errorf("line %d: %w", blockLine(startLine, i), err)
				}
				m[key] = items
			default:
				if strings.HasPrefix(valuePart, "#") {
					// key: #comment → empty value (treat as null/nil)
					m[key] = nil
				} else {
					scalar, err := parseScalar(valuePart)
					if err != nil {
						return nil, err
					}
					m[key] = scalar
				}
			}
			continue
		}

		// Empty value after colon — expect a list (  - item lines).
		var items []any
		listIndent := -1
		for i+1 < len(lines) {
			next := lines[i+1]
			nextTrim := strings.TrimSpace(next)
			if nextTrim == "" || strings.HasPrefix(nextTrim, "#") {
				i++
				continue
			}
			indent := leadingSpaces(next)
			// Non-indented line → end of list (next top-level key).
			if indent == 0 {
				break
			}
			// Indented but not a list item → a nested block or a multi-line
			// scalar, which yaml.v3 handles.
			if nextTrim[0] != '-' {
				return nil, errUnsupported
			}
			if listIndent < 0 {
				listIndent = indent
			} else if indent != listIndent {
				// yaml.v3 reads an uneven item as a continuation of the previous
				// scalar, which this scanner cannot reproduce.
				return nil, errUnsupported
			}
			itemText := nextTrim[1:]
			// A block sequence entry is `-` or `- <value>`; `-foo` is a plain
			// scalar, which yaml.v3 reads as the string "-foo".
			if itemText != "" && itemText[0] != ' ' {
				return nil, errUnsupported
			}
			itemText = strings.TrimSpace(itemText)
			if itemText == "" {
				items = append(items, nil)
			} else {
				if !closedAtEOL(itemText) {
					return nil, errUnsupported
				}
				switch itemText[0] {
				case '"', '\'':
					s, err := unquoteYAML(itemText)
					if err != nil {
						return nil, fmt.Errorf("line %d: %w", blockLine(startLine, i+1), err)
					}
					items = append(items, s)
				default:
					scalar, err := parseScalar(itemText)
					if err != nil {
						return nil, err
					}
					items = append(items, scalar)
				}
			}
			i++
		}
		if items != nil {
			m[key] = items
		} else {
			m[key] = nil
		}
	}

	return m, nil
}

// blockLine returns the line an error in a reqmd block names: the file line of
// the block's 0-based line index when the caller knows where the block starts,
// the block-relative line otherwise. It is only ever called to build an error.
func blockLine(startLine func() int, index int) int {
	if startLine == nil {
		return index + 1
	}
	return startLine() + index
}

// yamlLineRef matches the line reference yaml.v3 writes into an error: the
// `yaml: line N:` of a syntax error and the two-space-indented `  line N:` entry
// of a type error. The colon keeps it from matching a key that merely contains
// the word "line".
var yamlLineRef = regexp.MustCompile(`\bline (\d+):`)

// shiftYAMLLines moves the line numbers of a yaml.v3 error from block-relative
// to file lines. yaml.Unmarshal counts from the block's first line, so a broken
// block starting at file line 5 otherwise reports `yaml: line 1` — a line in no
// file. Both shapes yaml.v3 emits are shifted (see yamlLineRef); startLine is
// called only when there is something to shift.
func shiftYAMLLines(err error, startLine func() int) error {
	if startLine == nil {
		return err
	}
	delta := startLine() - 1
	if delta == 0 {
		return err
	}
	shift := func(msg string) string {
		return yamlLineRef.ReplaceAllStringFunc(msg, func(ref string) string {
			n, convErr := strconv.Atoi(ref[len("line ") : len(ref)-1])
			if convErr != nil {
				return ref
			}
			return "line " + strconv.Itoa(n+delta) + ":"
		})
	}
	var typeErr *yaml.TypeError
	if errors.As(err, &typeErr) {
		shifted := make([]string, len(typeErr.Errors))
		for i, msg := range typeErr.Errors {
			shifted[i] = shift(msg)
		}
		return &yaml.TypeError{Errors: shifted}
	}
	return errors.New(shift(err.Error()))
}

// withYAMLLine names a line for a yaml.v3 error that carries none. yaml.v3
// prints the position only when its mark is past line zero, so a syntax error on
// the first line — a leading tab, a control character — arrives as a bare
// `yaml: <problem>` with no line at all, which is unusable in a report. Such a
// failure is always on the first line: the mark is 0-based there.
func withYAMLLine(err error) error {
	if yamlLineRef.MatchString(err.Error()) {
		return err
	}
	return fmt.Errorf("line 1: %w", err)
}
