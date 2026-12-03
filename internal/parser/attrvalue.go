package parser

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// parseScalar converts an unquoted YAML plain scalar to the Go type yaml.v3
// would produce: true/false → bool, null/~ → nil, integer → int, anything
// else → string. Scalars yaml.v3 would retype as something this function
// cannot produce (float, timestamp, hex, big integer) report errUnsupported
// so decodeAttrs re-parses the block with yaml.v3 instead of silently
// turning them into strings.
//
// A value carrying a mapping indicator (`a: b`, or a trailing colon) is not a
// scalar at all — yaml.v3 reads it as a nested map — so it reports
// errUnsupported too. This is the one place the scanner decides "that is a
// mapping, not a scalar", which is why both the value and the list-item paths
// get it.
func parseScalar(s string) (any, error) {
	// Strip inline comments: value # comment
	if idx := strings.Index(s, " #"); idx >= 0 {
		s = strings.TrimSpace(s[:idx])
	}
	if isMappingValue(s) {
		return nil, errUnsupported
	}
	// bool
	switch s {
	case "true", "True", "TRUE":
		return true, nil
	case "false", "False", "FALSE":
		return false, nil
	case "null", "Null", "NULL", "~":
		return nil, nil
	}
	// int — only call strconv.Atoi when the string is actually an integer
	// literal. Atoi allocates an error object on non-numeric input, which
	// is the common case for attribute values (IDs, statuses, priorities).
	if isIntegerString(s) {
		if n, err := strconv.Atoi(s); err == nil {
			return n, nil
		}
	}
	// Every scalar yaml.v3 retypes beyond the cases above starts with a
	// digit, sign, or dot (floats, timestamps, 0x/0o prefixes, .inf/.nan).
	// A plain scalar starting the same way cannot be assumed to be a string.
	if s == "" || !isPlainStringStart(s[0]) {
		return nil, errUnsupported
	}
	return s, nil
}

// isMappingValue reports whether a plain value carries a nested mapping, which
// yaml.v3 parses into a map and this scanner would otherwise read as one scalar
// string.
func isMappingValue(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			return i == len(s)-1 || s[i+1] == ' '
		}
	}
	return false
}

// isPlainStringStart reports whether c can begin a plain YAML scalar that
// yaml.v3 resolves as a string.
func isPlainStringStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// isIntegerString reports whether s is a plain integer literal (optional
// sign followed by digits). Used as the gate before strconv.Atoi.
func isIntegerString(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	if s[0] == '-' || s[0] == '+' {
		if len(s) == 1 {
			return false
		}
		i = 1
	}
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// unquoteYAML strips single or double quotes from a YAML scalar.
func unquoteYAML(s string) (string, error) {
	if len(s) < 2 {
		return s, nil
	}
	q := s[0]
	if q != '"' && q != '\'' {
		return s, nil
	}
	if s[len(s)-1] != q {
		return "", fmt.Errorf("unterminated quote: %s", s)
	}
	inner := s[1 : len(s)-1]
	if q == '\'' {
		// YAML single quotes: '' is an escaped literal quote.
		return strings.ReplaceAll(inner, "''", "'"), nil
	}
	// YAML double quotes: handle common escapes.
	return unescapeYAMLDouble(inner)
}

// unescapeYAMLDouble decodes the escapes the scanner reproduces byte-for-byte
// (\n \t \r \" \\) and reports errUnsupported for every other escape
// (\uXXXX, \xNN, \U########, \e, \0, \N, \L, \P, unknown ones) so
// decodeAttrs re-parses the block with yaml.v3 instead of dropping the
// backslash and inventing a value.
func unescapeYAMLDouble(s string) (string, error) {
	if !strings.ContainsRune(s, '\\') {
		return s, nil
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			continue
		}
		if i+1 == len(s) {
			return "", errUnsupported
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case '"':
			b.WriteByte('"')
		case '\\':
			b.WriteByte('\\')
		default:
			return "", errUnsupported
		}
	}
	return b.String(), nil
}

// normalizeYAMLValue rewrites the types yaml.v3 produces that no JSON Schema
// can see into the value the same tree encodes to as JSON: a timestamp becomes
// a time.Time, whose JSON form is an RFC3339Nano string. Recursing through
// mappings and sequences keeps `check` validating exactly what `export json`
// emits for the same block.
func normalizeYAMLValue(v any) any {
	switch t := v.(type) {
	case time.Time:
		return t.Format(time.RFC3339Nano)
	case map[string]any:
		for k, e := range t {
			t[k] = normalizeYAMLValue(e)
		}
		return t
	case map[any]any:
		for k, e := range t {
			t[k] = normalizeYAMLValue(e)
		}
		return t
	case []any:
		for i, e := range t {
			t[i] = normalizeYAMLValue(e)
		}
		return t
	}
	return v
}

func leadingSpaces(s string) int {
	n := 0
	for n < len(s) && s[n] == ' ' {
		n++
	}
	return n
}

// closedAtEOL reports whether a quoted or flow value ends with its closing
// token. A value with anything after it — a trailing `# comment` — is outside
// what the scanner models, so decodeAttrs re-parses the block with yaml.v3.
// Values that are neither quoted nor flow always report true.
func closedAtEOL(v string) bool {
	switch v[0] {
	case '"', '\'':
		return closesAtEOL(v)
	case '[':
		return flowClosesAtEOL(v)
	}
	return true
}

// flowClosesAtEOL reports whether the flow sequence v ends on the byte that
// returns its opening `[` to depth zero. `[a, b]` closes at end-of-line;
// `[a, b] # [c]` (a trailing comment) and `[a] [b]` (a second value) do not,
// and neither may be read as a sequence. Quotes are tracked because a quoted
// item may contain a bracket, and an escape may contain a quote.
func flowClosesAtEOL(v string) bool {
	depth := 0
	inQuote := byte(0)
	for i := 0; i < len(v); i++ {
		c := v[i]
		if inQuote != 0 {
			switch {
			case inQuote == '"' && c == '\\':
				i++ // the escaped byte cannot close the quote
			case c == inQuote:
				inQuote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			inQuote = c
		case '[', '{':
			depth++
		case ']', '}':
			depth--
			if depth == 0 {
				return i == len(v)-1
			}
		}
	}
	return false
}

// closesAtEOL reports whether the quoted scalar v ends at its closing quote,
// scanning escapes (\") and doubled single quotes (”), so a value with
// anything after the closing quote — a trailing comment or a second quoted
// scalar — is outside what the scanner models.
func closesAtEOL(v string) bool {
	q := v[0]
	for i := 1; i < len(v); i++ {
		switch {
		case q == '"' && v[i] == '\\':
			i++ // the escaped byte cannot close the scalar
		case v[i] == q:
			if q == '\'' && i+1 < len(v) && v[i+1] == '\'' {
				i++ // '' is an escaped quote, not the closing one
				continue
			}
			return i == len(v)-1
		}
	}
	return false
}

// parseFlowSeq parses a YAML flow sequence [item1, item2, item3] into []any.
// Items are parsed as scalars (same rules as parseScalar). Quoted items
// are supported.
func parseFlowSeq(s string) ([]any, error) {
	s = strings.TrimSpace(s)
	if len(s) < 2 || s[0] != '[' || s[len(s)-1] != ']' {
		return nil, fmt.Errorf("invalid flow sequence: %s", s)
	}
	inner := strings.TrimSpace(s[1 : len(s)-1])
	if inner == "" {
		return []any{}, nil
	}
	parts := splitFlowItems(inner)
	items := make([]any, 0, len(parts))
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			// Only a trailing comma may leave an empty slot ([a, ]);
			// yaml.v3 rejects every other one ([, a], [a, , b]).
			if i == len(parts)-1 {
				continue
			}
			return nil, errUnsupported
		}
		if part[0] == '"' || part[0] == '\'' {
			if !closesAtEOL(part) {
				// `["a" "b"]` is two scalars where one item belongs: yaml.v3
				// rejects it, so the scanner must not invent a single item.
				return nil, errUnsupported
			}
			s, err := unquoteYAML(part)
			if err != nil {
				return nil, err
			}
			items = append(items, s)
		} else {
			scalar, err := parseScalar(part)
			if err != nil {
				return nil, err
			}
			items = append(items, scalar)
		}
	}
	return items, nil
}

// splitFlowItems splits a flow sequence body on commas, respecting quotes.
func splitFlowItems(s string) []string {
	var parts []string
	depth := 0
	inQuote := byte(0)
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inQuote != 0 {
			switch {
			case inQuote == '"' && c == '\\':
				i++ // the escaped byte cannot close the item
			case c == inQuote:
				inQuote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			inQuote = c
		case '[', '{':
			depth++
		case ']', '}':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, s[start:])
	return parts
}
