package parser

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/schema"

	"gopkg.in/yaml.v3"
)

func TestDecodeAttrYAML_Scalars(t *testing.T) {
	src := "status: approved\npriority: Critical\nversion: 3\nactive: true\n"
	m, err := decodeAttrYAML(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m["status"] != "approved" {
		t.Errorf("status = %v (%T), want \"approved\"", m["status"], m["status"])
	}
	if m["priority"] != "Critical" {
		t.Errorf("priority = %v, want \"Critical\"", m["priority"])
	}
	if m["version"] != 3 {
		t.Errorf("version = %v (%T), want 3 (int)", m["version"], m["version"])
	}
	if m["active"] != true {
		t.Errorf("active = %v (%T), want true (bool)", m["active"], m["active"])
	}
}

func TestDecodeAttrYAML_QuotedStrings(t *testing.T) {
	src := `process-name: "Software Verification"
category: 'Engineering'
`
	m, err := decodeAttrYAML(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m["process-name"] != "Software Verification" {
		t.Errorf("process-name = %v, want \"Software Verification\"", m["process-name"])
	}
	if m["category"] != "Engineering" {
		t.Errorf("category = %v, want \"Engineering\"", m["category"])
	}
}

func TestDecodeAttrYAML_BlockList(t *testing.T) {
	src := "trace:\n  - STK-001\n  - STK-002\n  - STK-003\n"
	m, err := decodeAttrYAML(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	trace, ok := m["trace"].([]any)
	if !ok {
		t.Fatalf("trace is %T, want []any", m["trace"])
	}
	if len(trace) != 3 {
		t.Fatalf("trace len = %d, want 3", len(trace))
	}
	want := []string{"STK-001", "STK-002", "STK-003"}
	for i, w := range want {
		if trace[i] != w {
			t.Errorf("trace[%d] = %v, want %q", i, trace[i], w)
		}
	}
}

func TestDecodeAttrYAML_FlowSeq(t *testing.T) {
	src := "trace: [SYS-001, SAFE-003]\n"
	m, err := decodeAttrYAML(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	trace, ok := m["trace"].([]any)
	if !ok {
		t.Fatalf("trace is %T, want []any", m["trace"])
	}
	if len(trace) != 2 {
		t.Fatalf("trace len = %d, want 2", len(trace))
	}
	if trace[0] != "SYS-001" {
		t.Errorf("trace[0] = %v, want SYS-001", trace[0])
	}
	if trace[1] != "SAFE-003" {
		t.Errorf("trace[1] = %v, want SAFE-003", trace[1])
	}
}

func TestDecodeAttrYAML_EmptyValue(t *testing.T) {
	src := "status:\n"
	m, err := decodeAttrYAML(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m["status"] != nil {
		t.Errorf("status = %v, want nil", m["status"])
	}
}

func TestDecodeAttrYAML_Comments(t *testing.T) {
	src := "status: approved # this is a comment\n# full line comment\npriority: High\n"
	m, err := decodeAttrYAML(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m["status"] != "approved" {
		t.Errorf("status = %v, want \"approved\"", m["status"])
	}
	if m["priority"] != "High" {
		t.Errorf("priority = %v, want \"High\"", m["priority"])
	}
	if _, ok := m["# full line comment"]; ok {
		t.Error("comment line should be ignored")
	}
}

func TestDecodeAttrYAML_BlankLines(t *testing.T) {
	src := "status: approved\n\n\npriority: High\n"
	m, err := decodeAttrYAML(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(m))
	}
}

func TestDecodeAttrYAML_EmptyKey(t *testing.T) {
	_, err := decodeAttrYAML(": value\n", nil)
	if err == nil {
		t.Fatal("expected error for empty key")
	}
}

func TestDecodeAttrYAML_BadYAML(t *testing.T) {
	_, err := decodeAttrYAML(": : invalid yaml\n", nil)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestDecodeAttrYAML_MixedTypes(t *testing.T) {
	src := "status: approved\ntrace:\n  - STK-001\n  - STK-002\nversion: 5\nname: \"Test\"\n"
	m, err := decodeAttrYAML(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m["status"] != "approved" {
		t.Errorf("status = %v", m["status"])
	}
	if m["version"] != 5 {
		t.Errorf("version = %v (%T)", m["version"], m["version"])
	}
	if m["name"] != "Test" {
		t.Errorf("name = %v", m["name"])
	}
	trace := m["trace"].([]any)
	if len(trace) != 2 {
		t.Fatalf("trace len = %d", len(trace))
	}
}

// TestDecodeAttrYAML_ParityWithYAMLv3 pins the scanner against yaml.v3 on every
// shape a reqmd block is allowed to contain: a shape yaml.v3 accepts must reach
// it (never a scanner error), and a shape yaml.v3 rejects must fail here too.
// The scanner is a fast path, never a judge of what a block may contain — that
// is the schema's job.
func TestDecodeAttrYAML_ParityWithYAMLv3(t *testing.T) {
	cases := []string{
		"status: approved\npriority: Critical\n",
		"trace:\n  - STK-001\n  - STK-002\n",
		"trace: [A, B, C]\n",
		"version: 3\nactive: true\n",
		`name: "Software Verification"`,
		"empty: null\n",
		// Scalars yaml.v3 types as non-string: the scanner must not turn
		// them into strings (it reports errUnsupported and decodeAttrs
		// re-parses with yaml.v3).
		"weight: 1.5\n",
		"weight: -1.5\n",
		"date: 2024-01-05\n",
		"stamp: 2024-01-05T10:00:00Z\n",
		"big: 9223372036854775808\n",
		"hex: 0x1f\n",
		"inf: .inf\n",
		// Not retyped by yaml.v3, must stay strings (fast path).
		"label: v1.2\nhexish: 0xZZ\n",
		// Trailing comments after a quoted or flow value (yaml.v3 fallback).
		"title: \"Quoted title\" # why this title\n",
		"trace: [A, B] # inline comment\n",
		"trace:\n  - \"A\" # inline comment\n",
		// A `#` inside quotes is a literal, not a comment.
		"title: \"a # b\" # trailing\n",
		// Anything after the closing quote is not this scanner's business: a
		// trailing comment (the value is "foo"), a second quoted scalar
		// (invalid YAML), and escaped or adjacent quotes in flow items.
		"title: \"foo\" # \"bar\"\n",
		"title: 'a' 'b'\n",
		`trace: ["a\"x", "b"]` + "\n",
		`trace: ["a\"x", "b"] # c` + "\n",
		// Empty flow items: a trailing comma is allowed, the rest is not.
		"trace: [a, ]\n",
		"trace: [a, , b]\n",
		// `-` alone starts a block entry; `-foo` is a plain scalar.
		"tags:\n  - foo\n",
		"tags:\n  - foo # trailing\n",
		"tags:\n  -\n",
		"tags:\n  -foo\n",
		// Comments inside the block, indented or not.
		"status: approved # trailing\n  # indented comment\n\npriority: High\n",
		// Quoted scalars that look like other types stay strings.
		"a: \"null\"\nb: \"true\"\nc: \"123\"\n",
		// The same scalars unquoted are retyped exactly as yaml.v3 retypes them.
		"a: null\nb: true\nc: 123\n",
		// Nested maps and nested lists of maps reach the schema, not an error.
		"meta:\n  owner: someone\n",
		"meta:\n  owner: someone\n  reviewer: other\n",
		"meta:\n  - owner: someone\n  - owner: other\n",
		// A multi-line plain scalar.
		"title: some long\n  continued text\n",
		// Flow mappings and block scalars.
		"flow: {a: 1}\n",
		"body: |\n  text\n",
		"body: |\n  trailing   \n",
		"body: >\n  folded text\n",
		// A root-level mapping indented as a whole is valid YAML.
		"  indented: x\n",
		// Quoted and explicit mapping keys (yaml.v3 unquotes them).
		"\"a\": x\n",
		"'a': x\n",
		"\"größe\": 3\n",
		// Escapes the scanner does not reproduce: yaml.v3 decodes them.
		`a: "caf\u00e9"` + "\n",
		`a: "x\tY\x41\e"` + "\n",
		`a: "x\q"` + "\n",
		`trace: ["caf\u00e9"]` + "\n",
		// Input yaml.v3 rejects: the scanner must reject it too.
		"dup: a\ndup: b\n",
		": value\n",
		": : invalid yaml\n",
		"just text\n",
		"a: 1\n b: 2\n",
		"\tkey: v\n",
	}
	for i, src := range cases {
		var want map[string]any
		yamlErr := yaml.Unmarshal([]byte(src), &want)
		got, err := decodeAttrs(src)
		if yamlErr != nil {
			if err == nil {
				t.Errorf("case %d %q: scanner accepted what yaml.v3 rejects: %#v", i, src, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("case %d %q: scanner rejected valid YAML: %v", i, src, err)
			continue
		}
		// decodeAttrs rewrites yaml.v3's non-JSON values (a timestamp becomes a
		// time.Time) to their JSON form, so the reference gets the same treatment;
		// the exact strings are pinned by TestDecodeAttrs_TimestampIsJSONString.
		for k, v := range want {
			want[k] = normalizeYAMLValue(v)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("case %d %q:\n  got  = %#v\n  want = %#v", i, src, got, want)
		}
	}
}

// TestDecodeAttrs_TimestampIsJSONString pins that a timestamp yaml.v3 retypes
// to a time.Time reaches the schema as the string its JSON encoding has, which
// is exactly what `export json` emits for the same block. A time.Time is not a
// JSON value, so it used to fail `type: string` in check while export produced a
// string the same schema accepted.
func TestDecodeAttrs_TimestampIsJSONString(t *testing.T) {
	for _, c := range []struct{ src, key, want string }{
		{"when: 2024-01-01\n", "when", "2024-01-01T00:00:00Z"},
		{"when: 2024-01-01T10:30:00+02:00\n", "when", "2024-01-01T10:30:00+02:00"},
	} {
		m, err := decodeAttrs(c.src)
		if err != nil {
			t.Fatalf("decodeAttrs(%q): %v", c.src, err)
		}
		if m[c.key] != c.want {
			t.Errorf("decodeAttrs(%q)[%q] = %#v (%T), want %q", c.src, c.key, m[c.key], m[c.key], c.want)
		}
	}

	// Nested mappings and sequences are normalized too: yaml.v3 keeps the
	// timestamps in the nested values.
	m, err := decodeAttrs("meta:\n  when: 2024-01-01\n  stamps:\n    - 2024-01-02\n")
	if err != nil {
		t.Fatal(err)
	}
	meta := m["meta"].(map[string]any)
	if meta["when"] != "2024-01-01T00:00:00Z" {
		t.Errorf("meta.when = %#v, want the RFC3339 string", meta["when"])
	}
	if stamp := meta["stamps"].([]any)[0]; stamp != "2024-01-02T00:00:00Z" {
		t.Errorf("meta.stamps[0] = %#v, want the RFC3339 string", stamp)
	}
}

// TestParseSrc_TimestampAttributeValidates pins the bug end-to-end: an unquoted
// YAML date in a reqmd block satisfies `type: string` in the directory schema,
// because the attribute value is the string export emits.
func TestParseSrc_TimestampAttributeValidates(t *testing.T) {
	src := []byte("## D-001: dated\n\n```reqmd\nid: D-001\nwhen: 2024-01-01\n```\n")
	nodes, _, _, err := ParseSrc(src, "n.md", ParseOptions{DropBodies: true})
	if err != nil {
		t.Fatalf("parsing: %v", err)
	}
	reqs := model.CollectRequirements(nodes)
	if len(reqs) != 1 {
		t.Fatalf("requirements = %d, want 1", len(reqs))
	}
	s, err := schema.Compile(map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"type":                 "object",
		"properties":           map[string]any{"id": map[string]any{"type": "string"}, "when": map[string]any{"type": "string"}},
		"additionalProperties": false,
	}, ".", nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if verr := s.Validate(reqs[0].Attrs); verr != nil {
		t.Errorf("validating {when: 2024-01-01}: %v", verr)
	}
}

// TestDecodeAttrYAML_UnsupportedEscapeIsReported guards the fast path: an escape
// it cannot reproduce byte-for-byte must be reported as errUnsupported so
// decodeAttrs uses yaml.v3, never a value with the backslash dropped
// (`caf\u00e9` used to become `cafu00e9` while the yaml.v3 path gave `café`).
func TestDecodeAttrYAML_UnsupportedEscapeIsReported(t *testing.T) {
	for _, src := range []string{
		`a: "caf\u00e9"` + "\n",
		`a: "x\x41"` + "\n",
		`a: "x\U0001F600"` + "\n",
		`a: "x\e"` + "\n",
		`a: "x\0"` + "\n",
		`a: "x\N"` + "\n",
		`a: "x\L"` + "\n",
		`a: "x\P"` + "\n",
		`a: "x\/"` + "\n",
		"trace:\n  - \"caf\\u00e9\"\n",
		`trace: ["caf\u00e9"]` + "\n",
	} {
		if _, err := decodeAttrYAML(src, nil); !errors.Is(err, errUnsupported) {
			t.Errorf("%q: err = %v, want errUnsupported", src, err)
		}
	}

	// The fallback decodes the escape instead of dropping its backslash.
	m, err := decodeAttrs("a: \"caf\\u00e9\"\nb: \"caf\\u00e9\" # comment\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"a", "b"} {
		if m[k] != "café" {
			t.Errorf("%s = %#v, want \"café\"", k, m[k])
		}
	}
}

// TestDecodeAttrYAML_QuotedKeyIsReported guards the fast path: a quoted mapping
// key keeps its quotes in a raw line split, so the scanner must defer to
// yaml.v3 instead of defining an attribute literally named `"a"`.
func TestDecodeAttrYAML_QuotedKeyIsReported(t *testing.T) {
	for _, src := range []string{
		"\"a\": x\n",
		"'a': x\n",
		"\"größe\": 3\n",
		"? \"\": v\n",
	} {
		if _, err := decodeAttrYAML(src, nil); !errors.Is(err, errUnsupported) {
			t.Errorf("%q: err = %v, want errUnsupported", src, err)
		}
	}

	m, err := decodeAttrs("\"a\": x\n'b': y\n")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m, map[string]any{"a": "x", "b": "y"}) {
		t.Errorf("attrs = %#v, want the unquoted keys yaml.v3 produces", m)
	}
}

// TestDecodeAttrs_DuplicateKey rejects a repeated key instead of silently
// keeping the last value (yaml.v3 rejects it too, with a line number).
func TestDecodeAttrs_DuplicateKey(t *testing.T) {
	if _, err := decodeAttrs("status: draft\nstatus: approved\n"); err == nil {
		t.Fatal("expected error for duplicate key")
	}
}

// TestDecodeAttrYAML_TrailingCommentIsUnsupported guards the fast path: a
// comment after a quoted or flow value is outside what the scanner models, so
// it must report errUnsupported (decodeAttrs then parses the block with
// yaml.v3) instead of reading the comment as part of the value.
func TestDecodeAttrYAML_TrailingCommentIsUnsupported(t *testing.T) {
	for _, src := range []string{
		"title: \"Quoted\" # why\n",
		"trace: [A] # why\n",
		"trace:\n  - \"A\" # why\n",
	} {
		if _, err := decodeAttrYAML(src, nil); !errors.Is(err, errUnsupported) {
			t.Errorf("%q: err = %v, want errUnsupported", src, err)
		}
	}
}

// TestDecodeAttrs_FlowSequenceParity pins the flow-sequence shapes the scanner
// used to answer alone: a sequence followed by a comment or by a second value
// closes at the wrong place, and a sequence item holding two quoted scalars is
// not one item. Each shape must reach yaml.v3 (which either accepts the value
// the scanner could not reproduce, or rejects the YAML) instead of being
// silently rewritten.
func TestDecodeAttrs_FlowSequenceParity(t *testing.T) {
	// yaml.v3 accepts these; the scanner must defer to it and agree on the
	// result. `[a, b] # [c]` used to come back as ["a", "b]"].
	for _, tc := range []struct {
		src  string
		want []any
	}{
		{src: "trace: [A, B] # [C]\n", want: []any{"A", "B"}},
		{src: "trace: [A, B] # comment\n", want: []any{"A", "B"}},
	} {
		if _, err := decodeAttrYAML(tc.src, nil); !errors.Is(err, errUnsupported) {
			t.Errorf("%q: err = %v, want errUnsupported", tc.src, err)
		}
		m, err := decodeAttrs(tc.src)
		if err != nil {
			t.Fatalf("decodeAttrs(%q): %v", tc.src, err)
		}
		if !reflect.DeepEqual(m["trace"], tc.want) {
			t.Errorf("decodeAttrs(%q)[trace] = %#v, want %#v", tc.src, m["trace"], tc.want)
		}
	}

	// yaml.v3 rejects these; the scanner must not accept them as one item.
	for _, src := range []string{
		"trace: [A] [B]\n",
		`trace: ["A" "B"]` + "\n",
		"trace: ['A' 'B']\n",
	} {
		if _, err := decodeAttrYAML(src, nil); !errors.Is(err, errUnsupported) {
			t.Errorf("%q: err = %v, want errUnsupported", src, err)
		}
		if _, err := decodeAttrs(src); err == nil {
			t.Errorf("decodeAttrs(%q) = nil error, want a parse error", src)
		}
	}
}

// TestDecodeAttrYAML_UnsupportedScalarIsReported guards the fast path: a
// scalar it cannot type must be reported as errUnsupported so decodeAttrs
// falls back, never silently stringified.
func TestDecodeAttrYAML_UnsupportedScalarIsReported(t *testing.T) {
	if _, err := decodeAttrYAML("weight: 1.5\n", nil); !errors.Is(err, errUnsupported) {
		t.Fatalf("err = %v, want errUnsupported", err)
	}
}

// TestParseScalar covers the plain-scalar typing the scanner must reproduce
// exactly; anything it cannot type is rejected so the block re-parses with
// yaml.v3 instead of silently becoming a string.
func TestParseScalar(t *testing.T) {
	cases := []struct {
		in   string
		want any
		err  bool
	}{
		{in: "approved", want: "approved"},
		{in: "_underscore", want: "_underscore"},
		{in: "v1.2", want: "v1.2"},
		{in: "STK-001", want: "STK-001"},
		{in: "3", want: 3},
		{in: "-3", want: -3},
		{in: "true", want: true},
		{in: "False", want: false},
		{in: "null", want: nil},
		{in: "~", want: nil},
		{in: "1.5", err: true},
		{in: "2024-01-05", err: true},
		{in: "0x1f", err: true},
		{in: ".inf", err: true},
		{in: "", err: true},
	}
	for _, c := range cases {
		got, err := parseScalar(c.in)
		if c.err {
			if !errors.Is(err, errUnsupported) {
				t.Errorf("parseScalar(%q) err = %v, want errUnsupported", c.in, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseScalar(%q) unexpected error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("parseScalar(%q) = %#v, want %#v", c.in, got, c.want)
		}
	}
}

func TestIsPlainStringStart(t *testing.T) {
	for _, c := range []struct {
		in   byte
		want bool
	}{
		{'a', true},
		{'Z', true},
		{'_', true},
		{'0', false},
		{'-', false},
		{'+', false},
		{'.', false},
		{'~', false},
	} {
		if got := isPlainStringStart(c.in); got != c.want {
			t.Errorf("isPlainStringStart(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestIsIntegerString(t *testing.T) {
	for _, c := range []struct {
		in   string
		want bool
	}{
		{"0", true},
		{"42", true},
		{"-7", true},
		{"+7", true},
		{"", false},
		{"-", false},
		{"1.5", false},
		{"12a", false},
	} {
		if got := isIntegerString(c.in); got != c.want {
			t.Errorf("isIntegerString(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// TestUnquoteYAML covers both quote styles: doubled single quotes are a
// literal quote, double quotes carry YAML escapes, and an unterminated quote
// is an error (which send the block to yaml.v3).
func TestUnquoteYAML(t *testing.T) {
	cases := []struct {
		in, want string
		err      bool
	}{
		{in: `"plain"`, want: "plain"},
		{in: `'it''s'`, want: "it's"},
		{in: `"tab\there"`, want: "tab\there"},
		// Flipped: `\q` is not a YAML escape (yaml.v3 rejects it), so the
		// scanner must not invent a mapping for it.
		{in: `"unknown\q"`, err: true},
		{in: `"caf\u00e9"`, err: true},
		{in: `"1.5"`, want: "1.5"},
		{in: `unquoted`, want: "unquoted"},
		{in: `"unterminated`, err: true},
	}
	for _, c := range cases {
		got, err := unquoteYAML(c.in)
		if c.err {
			if err == nil {
				t.Errorf("unquoteYAML(%q) expected error", c.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("unquoteYAML(%q) unexpected error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("unquoteYAML(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestUnescapeYAMLDouble(t *testing.T) {
	if got, err := unescapeYAMLDouble(`no escapes`); err != nil || got != "no escapes" {
		t.Errorf("got %q, %v", got, err)
	}
	if got, err := unescapeYAMLDouble(`a\\b\"c\r\n`); err != nil || got != "a\\b\"c\r\n" {
		t.Errorf("got %q, %v", got, err)
	}
	// Escapes outside the reproduced set defer to yaml.v3 instead of dropping
	// the backslash.
	for _, in := range []string{`\u00e9`, `\x41`, `\U0001F600`, `\e`, `\0`, `\N`, `\L`, `\P`, `\q`, `\`} {
		if got, err := unescapeYAMLDouble(in); !errors.Is(err, errUnsupported) {
			t.Errorf("unescapeYAMLDouble(%q) = %q, %v; want errUnsupported", in, got, err)
		}
	}
}

func TestLeadingSpaces(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
	}{
		{"", 0}, {"- item", 0}, {"  - item", 2}, {"    - item", 4}, {"\t- item", 0},
	} {
		if got := leadingSpaces(c.in); got != c.want {
			t.Errorf("leadingSpaces(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// TestParseFlowSeq covers flow sequences, including quoted items with commas
// (which a naive string split would break) and invalid input.
func TestParseFlowSeq(t *testing.T) {
	cases := []struct {
		in   string
		want []any
		err  bool
	}{
		{in: "[]", want: []any{}},
		{in: "[a, b, c]", want: []any{"a", "b", "c"}},
		{in: `["x, y", z]`, want: []any{"x, y", "z"}},
		{in: "[1, true]", want: []any{1, true}},
		{in: "not a sequence", err: true},
		{in: "[1.5]", err: true},
	}
	for _, c := range cases {
		got, err := parseFlowSeq(c.in)
		if c.err {
			if err == nil {
				t.Errorf("parseFlowSeq(%q) expected error", c.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseFlowSeq(%q) unexpected error: %v", c.in, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("parseFlowSeq(%q) = %#v, want %#v", c.in, got, c.want)
		}
	}
}

// TestSplitFlowItems covers the quote- and bracket-aware comma split.
func TestSplitFlowItems(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{in: "a, b", want: []string{"a", " b"}},
		{in: `"a, b", c`, want: []string{`"a, b"`, " c"}},
		{in: "[a, b], c", want: []string{"[a, b]", " c"}},
		{in: "single", want: []string{"single"}},
	}
	for _, c := range cases {
		if got := splitFlowItems(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("splitFlowItems(%q) = %#v, want %#v", c.in, got, c.want)
		}
	}
}

// TestNestedAttrReachesSchema pins the boundary the attribute scanner must not
// police: a reqmd block with a nested mapping parses (it reaches yaml.v3 through
// errUnsupported), and the JSON Schema — not the scanner — decides whether the
// document may declare it.
func TestNestedAttrReachesSchema(t *testing.T) {
	src := []byte("## REQ-001: nested\n\n```reqmd\nstatus: approved\nmeta:\n  owner: someone\n```\n")
	nodes, _, _, err := ParseSrc(src, "n.md", ParseOptions{DropBodies: true})
	if err != nil {
		t.Fatalf("parsing a nested-map reqmd block: %v", err)
	}
	reqs := model.CollectRequirements(nodes)
	if len(reqs) != 1 {
		t.Fatalf("requirements = %d, want 1", len(reqs))
	}
	meta, ok := reqs[0].Attrs["meta"].(map[string]any)
	if !ok || meta["owner"] != "someone" {
		t.Fatalf("meta = %#v, want the nested mapping yaml.v3 produces", reqs[0].Attrs["meta"])
	}

	// A schema that does not declare the attribute rejects it.
	strict, err := schema.Compile(map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"type":                 "object",
		"properties":           map[string]any{"kind": map[string]any{"type": "string"}},
		"additionalProperties": false,
	}, ".", nil)
	if err != nil {
		t.Fatalf("Compile strict: %v", err)
	}
	if verr := strict.Validate(reqs[0].Attrs); verr == nil || !strings.Contains(verr.Error(), "meta") {
		t.Errorf("strict schema error = %v, want one naming the undeclared meta attribute", verr)
	}

	// A schema that declares it as an object accepts it.
	loose, err := schema.Compile(map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"meta": map[string]any{
				"type":       "object",
				"properties": map[string]any{"owner": map[string]any{"type": "string"}},
			},
		},
	}, ".", nil)
	if err != nil {
		t.Fatalf("Compile loose: %v", err)
	}
	if verr := loose.Validate(reqs[0].Attrs); verr != nil {
		t.Errorf("a schema declaring meta rejected it: %v", verr)
	}
}

// TestApplyAttrYAML_FileLine pins the diagnostics fix: YAML errors used to name
// a line inside the block, so a block starting at file line 5 reported
// `line 1`. The start line is threaded in, so both the hand-built scanner error
// and yaml.v3's own line land on the file line a user can open.
func TestApplyAttrYAML_FileLine(t *testing.T) {
	n := &model.Node{Kind: model.KindRequirement, ID: "REQ-1"}
	err := applyAttrYAML(n, []byte("status: [unclosed\n"), func() int { return 5 })
	if err == nil {
		t.Fatal("expected an error for broken attr YAML")
	}
	if !strings.Contains(err.Error(), "line 5") {
		t.Errorf("error %q does not name file line 5", err)
	}
	// yaml.v3's own line reference is shifted too: this input fails on the
	// synthetic block line 2, which is file line 6.
	err = applyAttrYAML(n, []byte("a: [1,\nb: c\n"), func() int { return 5 })
	if err == nil || !strings.Contains(err.Error(), "line 6") {
		t.Errorf("yaml.v3 error = %v, want file line 6", err)
	}
}
