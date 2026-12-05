# Package: parser

<!-- reqmd: generated -->

## internal/parser/attrscan.go
### CODE-parser-errUnsupported-5dd0116: errUnsupported
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: var
trace: []
```

errUnsupported is returned by the scanner for input outside the subset it
can parse *exactly*: nested collections, block and multi-line scalars,
duplicate keys, and scalars yaml.v3 would type differently (floats,
timestamps, hex, big integers). decodeAttrs then re-parses the whole block
with yaml.v3, so the result never depends on which path produced it. A shape
yaml.v3 accepts must never be a hard error here: the schema, not this
scanner, decides what a reqmd block may contain.

### CODE-parser-decodeAttrs-639cc16: decodeAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: function
trace: []
```

decodeAttrs parses the contents of an ```reqmd block into a map. It runs the
fast line scanner first and falls back to yaml.v3 for anything the scanner
cannot reproduce byte-for-byte (see errUnsupported).

### CODE-parser-decodeAttrsAt-8208693: decodeAttrsAt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: function
trace: []
```

decodeAttrsAt is decodeAttrs for a block read from a file. startLine resolves
the 1-based line the block's first line sits on, and is called only when an
error has to name a line, so a block that decodes never pays for it. A nil
startLine keeps every line number block-relative, which is what an isolated
block (a test, a rewrite) wants.

### CODE-parser-applyAttrYAML-7e815b8: applyAttrYAML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: function
trace: []
```

applyAttrYAML decodes a reqmd block into n. It is the one place a reqmd block
becomes a requirement's attributes — the block parser and the byte scanner
both call it — so neither the decoding nor the suppression extraction can
drift between the two parse paths. startLine resolves the 1-based file line
of the block's first line; it is called only on the error path, so a block
that decodes costs the byte scanner nothing extra.

### CODE-parser-decodeAttrYAML-b0e14ba: decodeAttrYAML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: function
trace: []
```

decodeAttrYAML is the fast path: it parses a small flat YAML map (the
contents of an ```reqmd block) into map[string]any without building the
intermediate YAML document AST that yaml.v3 allocates.

Supported syntax (covers all real-world reqmd blocks):
   - key: value          (scalar: string, int, bool)
   - key: "quoted value" (quoted string — quotes stripped)
   - key:                (list — following lines are "  - item")
   - item1
   - item2
   - # comment           (ignored)
   - blank lines          (ignored)

A quoted or explicit-key mapping key (`"a": v`, `'a': v`, `? a: v`) is not
modelled here — the key is taken raw from the line — so it reports
errUnsupported and yaml.v3 unquotes it.

Values are typed as yaml.v3 would type them:
   - unquoted → string (unless it's an int or bool literal)
   - "true"/"false" → bool
   - integer → int
   - quoted → string (always, even if contents look like a number)
   - list items → []any of strings

Anything it cannot reproduce exactly — malformed input, nested maps or
lists of maps, flow mappings, block and multi-line scalars, duplicate keys, a
scalar yaml.v3 would retype (float, timestamp, hex, big integer), or a
quoted/flow value followed by a trailing comment — returns errUnsupported so
decodeAttrs re-parses the block with yaml.v3. Callers should use decodeAttrs,
not this function directly.

### CODE-parser-blockLine-8241dab: blockLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan.go
x-reqmd.source-line: 256
x-reqmd.symbol-kind: function
trace: []
```

blockLine returns the line an error in a reqmd block names: the file line of
the block's 0-based line index when the caller knows where the block starts,
the block-relative line otherwise. It is only ever called to build an error.

### CODE-parser-yamlLineRef-f41651a: yamlLineRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan.go
x-reqmd.source-line: 267
x-reqmd.symbol-kind: var
trace: []
```

yamlLineRef matches the line reference yaml.v3 writes into an error: the
`yaml: line N:` of a syntax error and the two-space-indented `  line N:` entry
of a type error. The colon keeps it from matching a key that merely contains
the word "line".

### CODE-parser-shiftYAMLLines-0efab7e: shiftYAMLLines
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan.go
x-reqmd.source-line: 274
x-reqmd.symbol-kind: function
trace: []
```

shiftYAMLLines moves the line numbers of a yaml.v3 error from block-relative
to file lines. yaml.Unmarshal counts from the block's first line, so a broken
block starting at file line 5 otherwise reports `yaml: line 1` — a line in no
file. Both shapes yaml.v3 emits are shifted (see yamlLineRef); startLine is
called only when there is something to shift.

### CODE-parser-withYAMLLine-18b11a5: withYAMLLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan.go
x-reqmd.source-line: 307
x-reqmd.symbol-kind: function
trace: []
```

withYAMLLine names a line for a yaml.v3 error that carries none. yaml.v3
prints the position only when its mark is past line zero, so a syntax error on
the first line — a leading tab, a control character — arrives as a bare
`yaml: <problem>` with no line at all, which is unusable in a report. Such a
failure is always on the first line: the mark is 0-based there.

## internal/parser/attrscan\_test.go
### CODE-parser-TestDecodeAttrYAML\_Scalars-c181e5c: TestDecodeAttrYAML\_Scalars
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

### CODE-parser-TestDecodeAttrYAML\_QuotedStrings-552fc27: TestDecodeAttrYAML\_QuotedStrings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

### CODE-parser-TestDecodeAttrYAML\_BlockList-691e48c: TestDecodeAttrYAML\_BlockList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 51
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

### CODE-parser-TestDecodeAttrYAML\_FlowSeq-e8e0bbe: TestDecodeAttrYAML\_FlowSeq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

### CODE-parser-TestDecodeAttrYAML\_EmptyValue-6e824d9: TestDecodeAttrYAML\_EmptyValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 93
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

### CODE-parser-TestDecodeAttrYAML\_Comments-b820f3d: TestDecodeAttrYAML\_Comments
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 104
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

### CODE-parser-TestDecodeAttrYAML\_BlankLines-e425642: TestDecodeAttrYAML\_BlankLines
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 121
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

### CODE-parser-TestDecodeAttrYAML\_EmptyKey-279d177: TestDecodeAttrYAML\_EmptyKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 132
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

### CODE-parser-TestDecodeAttrYAML\_BadYAML-92dd0bd: TestDecodeAttrYAML\_BadYAML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 139
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

### CODE-parser-TestDecodeAttrYAML\_MixedTypes-54633eb: TestDecodeAttrYAML\_MixedTypes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 146
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

### CODE-parser-TestDecodeAttrYAML\_ParityWithYAMLv3-fe54232: TestDecodeAttrYAML\_ParityWithYAMLv3
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 172
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

TestDecodeAttrYAML_ParityWithYAMLv3 pins the scanner against yaml.v3 on every
shape a reqmd block is allowed to contain: a shape yaml.v3 accepts must reach
it (never a scanner error), and a shape yaml.v3 rejects must fail here too.
The scanner is a fast path, never a judge of what a block may contain — that
is the schema's job.

### CODE-parser-TestDecodeAttrs\_TimestampIsJSONString-c7f82fe: TestDecodeAttrs\_TimestampIsJSONString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 280
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrs-639cc16
```

TestDecodeAttrs_TimestampIsJSONString pins that a timestamp yaml.v3 retypes
to a time.Time reaches the schema as the string its JSON encoding has, which
is exactly what `export json` emits for the same block. A time.Time is not a
JSON value, so it used to fail `type: string` in check while export produced a
string the same schema accepted.

### CODE-parser-TestParseSrc\_TimestampAttributeValidates-012d3af: TestParseSrc\_TimestampAttributeValidates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 312
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-ParseSrc-5f2ab43
```

TestParseSrc_TimestampAttributeValidates pins the bug end-to-end: an unquoted
YAML date in a reqmd block satisfies `type: string` in the directory schema,
because the attribute value is the string export emits.

### CODE-parser-TestDecodeAttrYAML\_UnsupportedEscapeIsReported-e75968a: TestDecodeAttrYAML\_UnsupportedEscapeIsReported
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 340
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

TestDecodeAttrYAML_UnsupportedEscapeIsReported guards the fast path: an escape
it cannot reproduce byte-for-byte must be reported as errUnsupported so
decodeAttrs uses yaml.v3, never a value with the backslash dropped
(`caf\u00e9` used to become `cafu00e9` while the yaml.v3 path gave `café`).

### CODE-parser-TestDecodeAttrYAML\_QuotedKeyIsReported-6cac2a5: TestDecodeAttrYAML\_QuotedKeyIsReported
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 374
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

TestDecodeAttrYAML_QuotedKeyIsReported guards the fast path: a quoted mapping
key keeps its quotes in a raw line split, so the scanner must defer to
yaml.v3 instead of defining an attribute literally named `"a"`.

### CODE-parser-TestDecodeAttrs\_DuplicateKey-ac3785f: TestDecodeAttrs\_DuplicateKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 397
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrs-639cc16
```

TestDecodeAttrs_DuplicateKey rejects a repeated key instead of silently
keeping the last value (yaml.v3 rejects it too, with a line number).

### CODE-parser-TestDecodeAttrYAML\_TrailingCommentIsUnsupported-edf10bf: TestDecodeAttrYAML\_TrailingCommentIsUnsupported
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 407
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

TestDecodeAttrYAML_TrailingCommentIsUnsupported guards the fast path: a
comment after a quoted or flow value is outside what the scanner models, so
it must report errUnsupported (decodeAttrs then parses the block with
yaml.v3) instead of reading the comment as part of the value.

### CODE-parser-TestDecodeAttrs\_FlowSequenceParity-70a30c3: TestDecodeAttrs\_FlowSequenceParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 425
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrs-639cc16
```

TestDecodeAttrs_FlowSequenceParity pins the flow-sequence shapes the scanner
used to answer alone: a sequence followed by a comment or by a second value
closes at the wrong place, and a sequence item holding two quoted scalars is
not one item. Each shape must reach yaml.v3 (which either accepts the value
the scanner could not reproduce, or rejects the YAML) instead of being
silently rewritten.

### CODE-parser-TestDecodeAttrYAML\_UnsupportedScalarIsReported-6da2475: TestDecodeAttrYAML\_UnsupportedScalarIsReported
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 465
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-decodeAttrYAML-b0e14ba
```

TestDecodeAttrYAML_UnsupportedScalarIsReported guards the fast path: a
scalar it cannot type must be reported as errUnsupported so decodeAttrs
falls back, never silently stringified.

### CODE-parser-TestParseScalar-c3f7acf: TestParseScalar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 474
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-parseScalar-0fec6c3
```

TestParseScalar covers the plain-scalar typing the scanner must reproduce
exactly; anything it cannot type is rejected so the block re-parses with
yaml.v3 instead of silently becoming a string.

### CODE-parser-TestIsPlainStringStart-e9d2853: TestIsPlainStringStart
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 514
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-isPlainStringStart-c2e4d67
```

### CODE-parser-TestIsIntegerString-0ff5297: TestIsIntegerString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 534
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-isIntegerString-264690b
```

### CODE-parser-TestUnquoteYAML-6bee43a: TestUnquoteYAML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 557
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-unquoteYAML-4ed7ece
```

TestUnquoteYAML covers both quote styles: doubled single quotes are a
literal quote, double quotes carry YAML escapes, and an unterminated quote
is an error (which send the block to yaml.v3).

### CODE-parser-TestUnescapeYAMLDouble-ba46c0a: TestUnescapeYAMLDouble
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 591
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-unescapeYAMLDouble-9b443ee
```

### CODE-parser-TestLeadingSpaces-662b141: TestLeadingSpaces
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 607
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-leadingSpaces-223b365
```

### CODE-parser-TestParseFlowSeq-ee2b166: TestParseFlowSeq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 622
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-parseFlowSeq-f6009f2
```

TestParseFlowSeq covers flow sequences, including quoted items with commas
(which a naive string split would break) and invalid input.

### CODE-parser-TestSplitFlowItems-f1aac68: TestSplitFlowItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 654
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-splitFlowItems-277c16c
```

TestSplitFlowItems covers the quote- and bracket-aware comma split.

### CODE-parser-TestNestedAttrReachesSchema-c146acc: TestNestedAttrReachesSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 675
x-reqmd.symbol-kind: function
trace: []
```

TestNestedAttrReachesSchema pins the boundary the attribute scanner must not
police: a reqmd block with a nested mapping parses (it reaches yaml.v3 through
errUnsupported), and the JSON Schema — not the scanner — decides whether the
document may declare it.

### CODE-parser-TestApplyAttrYAML\_FileLine-eabc38d: TestApplyAttrYAML\_FileLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrscan_test.go
x-reqmd.source-line: 727
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-applyAttrYAML-7e815b8
```

TestApplyAttrYAML_FileLine pins the diagnostics fix: YAML errors used to name
a line inside the block, so a block starting at file line 5 reported
`line 1`. The start line is threaded in, so both the hand-built scanner error
and yaml.v3's own line land on the file line a user can open.

## internal/parser/attrvalue.go
### CODE-parser-parseScalar-0fec6c3: parseScalar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace: []
```

parseScalar converts an unquoted YAML plain scalar to the Go type yaml.v3
would produce: true/false → bool, null/~ → nil, integer → int, anything
else → string. Scalars yaml.v3 would retype as something this function
cannot produce (float, timestamp, hex, big integer) report errUnsupported
so decodeAttrs re-parses the block with yaml.v3 instead of silently
turning them into strings.

A value carrying a mapping indicator (`a: b`, or a trailing colon) is not a
scalar at all — yaml.v3 reads it as a nested map — so it reports
errUnsupported too. This is the one place the scanner decides "that is a
mapping, not a scalar", which is why both the value and the list-item paths
get it.

### CODE-parser-isMappingValue-5265657: isMappingValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: function
trace: []
```

isMappingValue reports whether a plain value carries a nested mapping, which
yaml.v3 parses into a map and this scanner would otherwise read as one scalar
string.

### CODE-parser-isPlainStringStart-c2e4d67: isPlainStringStart
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace: []
```

isPlainStringStart reports whether c can begin a plain YAML scalar that
yaml.v3 resolves as a string.

### CODE-parser-isIntegerString-264690b: isIntegerString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 76
x-reqmd.symbol-kind: function
trace: []
```

isIntegerString reports whether s is a plain integer literal (optional
sign followed by digits). Used as the gate before strconv.Atoi.

### CODE-parser-unquoteYAML-4ed7ece: unquoteYAML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: function
trace: []
```

unquoteYAML strips single or double quotes from a YAML scalar.

### CODE-parser-unescapeYAMLDouble-9b443ee: unescapeYAMLDouble
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 121
x-reqmd.symbol-kind: function
trace: []
```

unescapeYAMLDouble decodes the escapes the scanner reproduces byte-for-byte
(\n \t \r \" \\) and reports errUnsupported for every other escape
(\uXXXX, \xNN, \U########, \e, \0, \N, \L, \P, unknown ones) so
decodeAttrs re-parses the block with yaml.v3 instead of dropping the
backslash and inventing a value.

### CODE-parser-normalizeYAMLValue-c47f245: normalizeYAMLValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 159
x-reqmd.symbol-kind: function
trace: []
```

normalizeYAMLValue rewrites the types yaml.v3 produces that no JSON Schema
can see into the value the same tree encodes to as JSON: a timestamp becomes
a time.Time, whose JSON form is an RFC3339Nano string. Recursing through
mappings and sequences keeps `check` validating exactly what `export json`
emits for the same block.

### CODE-parser-leadingSpaces-223b365: leadingSpaces
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 182
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-closedAtEOL-304be03: closedAtEOL
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 194
x-reqmd.symbol-kind: function
trace: []
```

closedAtEOL reports whether a quoted or flow value ends with its closing
token. A value with anything after it — a trailing `# comment` — is outside
what the scanner models, so decodeAttrs re-parses the block with yaml.v3.
Values that are neither quoted nor flow always report true.

### CODE-parser-flowClosesAtEOL-f6cd3d4: flowClosesAtEOL
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: function
trace: []
```

flowClosesAtEOL reports whether the flow sequence v ends on the byte that
returns its opening `[` to depth zero. `[a, b]` closes at end-of-line;
`[a, b] # [c]` (a trailing comment) and `[a] [b]` (a second value) do not,
and neither may be read as a sequence. Quotes are tracked because a quoted
item may contain a bracket, and an escape may contain a quote.

### CODE-parser-closesAtEOL-5c397dc: closesAtEOL
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 242
x-reqmd.symbol-kind: function
trace: []
```

closesAtEOL reports whether the quoted scalar v ends at its closing quote,
scanning escapes (\") and doubled single quotes (”), so a value with
anything after the closing quote — a trailing comment or a second quoted
scalar — is outside what the scanner models.

### CODE-parser-parseFlowSeq-f6009f2: parseFlowSeq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 262
x-reqmd.symbol-kind: function
trace: []
```

parseFlowSeq parses a YAML flow sequence [item1, item2, item3] into []any.
Items are parsed as scalars (same rules as parseScalar). Quoted items
are supported.

### CODE-parser-splitFlowItems-277c16c: splitFlowItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/attrvalue.go
x-reqmd.source-line: 306
x-reqmd.symbol-kind: function
trace: []
```

splitFlowItems splits a flow sequence body on commas, respecting quotes.

## internal/parser/bench\_test.go
### CODE-parser-benchAttr-94dfd1d: benchAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/bench_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: const
trace: []
```

benchAttr is a representative minimal reqmd block: two scalars, one int, one
list with pins. Both benchmarks decode it so the scanner's advantage stays
measurable — it is ~15x faster than yaml.v3 (1784 vs 27608 ns/op, 14 vs 140
allocs) and that is why the fast path exists at all. If the gap ever closes,
delete the scanner and keep yaml.v3.

### CODE-parser-BenchmarkDecodeAttrs-26d49bf: BenchmarkDecodeAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/bench_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-BenchmarkDecodeAttrsYAMLv3-a71c0c3: BenchmarkDecodeAttrsYAMLv3
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/bench_test.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-BenchmarkParseMD-2a9f1cb: BenchmarkParseMD
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/bench_test.go
x-reqmd.source-line: 38
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkParseMD measures the whole file→content-tree path, which is what
`reqmd check`/`ls` spend nearly all their time in.

### CODE-parser-BenchmarkParseMDBodyless-ba69326: BenchmarkParseMDBodyless
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/bench_test.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkParseMDBodyless measures the same documents through the block-only
parser `reqmd check` uses, so the inline-parsing saving is visible in-process
next to BenchmarkParseMD rather than only end to end.

### CODE-parser-syntheticDoc-ccb009f: syntheticDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/bench_test.go
x-reqmd.source-line: 87
x-reqmd.symbol-kind: function
trace: []
```

syntheticDoc builds a document of roughly n bytes made of root-level
requirements with reqmd blocks — the shape that exercises both the
root-split pre-scan (above parseParallelThreshold) and the chunked
parallel parse.

## internal/parser/blockparser\_test.go
### CODE-parser-nodeStream-4ca31b4: nodeStream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/blockparser_test.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: function
trace: []
```

nodeStream renders the fields a body-less parse must preserve, one line per
node, indented by depth so nesting is compared too. Body and Rationale are
excluded on purpose: DropBodies discards them by definition.

### CODE-parser-dropProseBlocks-20212ca: dropProseBlocks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/blockparser_test.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: function
trace: []
```

dropProseBlocks removes the headingless level-0 nodes. They exist only to hold
prose that precedes the first heading — a block DropBodies discards by
definition, so it is the one difference the two modes are allowed to have.

### CODE-parser-compareParseModes-37bbe5e: compareParseModes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/blockparser_test.go
x-reqmd.source-line: 48
x-reqmd.symbol-kind: function
trace: []
```

compareParseModes asserts that a body-less parse produces the node stream, the
document title and the frontmatter a full parse produces for the same input.

### CODE-parser-TestListingParseMatchesFullParser-8708832: TestListingParseMatchesFullParser
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/blockparser_test.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: function
trace: []
```

TestListingParseMatchesFullParser pins the `ls`/`stats` parse mode: prose is
dropped but the level-0 node holding it is kept, so the node stream is the
full parse's, byte for byte, and only Body/Rationale are gone. Each fixture
is a shape that decides what those commands print — a prose preamble, a
document with no requirements at all, a prose-only leaf section, an attribute
value spanning lines — or one the scanner hands to the block parser.

### CODE-parser-compareListingParse-008f028: compareListingParse
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/blockparser_test.go
x-reqmd.source-line: 126
x-reqmd.symbol-kind: function
trace: []
```

compareListingParse asserts that ParseOptions{DropBodies, EmitHeadinglessRoot}
produces the tree a full parse produces, minus every body and rationale.

### CODE-parser-assertNoProse-bf2ace0: assertNoProse
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/blockparser_test.go
x-reqmd.source-line: 153
x-reqmd.symbol-kind: function
trace: []
```

assertNoProse proves the listing parse really released the prose.

### CODE-parser-TestBlockParserMatchesFullParser-174cbf9: TestBlockParserMatchesFullParser
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/blockparser_test.go
x-reqmd.source-line: 166
x-reqmd.symbol-kind: function
trace: []
```

TestBlockParserMatchesFullParser is the invariant behind the block-only fast
path, checked against the real spec trees: skipping inline parsing may not
change a single field of the extracted node stream.

### CODE-parser-TestBlockParserAdversarialFixtures-c097bd6: TestBlockParserAdversarialFixtures
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/blockparser_test.go
x-reqmd.source-line: 196
x-reqmd.symbol-kind: function
trace: []
```

TestBlockParserAdversarialFixtures feeds the inputs where block-only and full
parsing could drift: inline markup in headings, heading and fence delimiters,
code that looks like a heading, container blocks and line endings.

### CODE-parser-TestBodiesCarryNoCarriageReturns-917f049: TestBodiesCarryNoCarriageReturns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/blockparser_test.go
x-reqmd.source-line: 254
x-reqmd.symbol-kind: function
trace: []
```

TestBodiesCarryNoCarriageReturns: a CRLF source must not leak \r into the body.
The body is Markdown that is rendered again, and a stray \r inside a list,
fence, blockquote or table cell ended up in exported CSV and HTML text.

### CODE-parser-TestBlockParserMarksUpHeadingsExactly-854ecc6: TestBlockParserMarksUpHeadingsExactly
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/blockparser_test.go
x-reqmd.source-line: 278
x-reqmd.symbol-kind: function
trace: []
```

TestBlockParserMarksUpHeadingsExactly pins the titles the fast path must
reproduce for marked-up headings — the fallback inline parse, not the raw
source.

### CODE-parser-TestDropBodiesParseUsesScanner-b5a813a: TestDropBodiesParseUsesScanner
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/blockparser_test.go
x-reqmd.source-line: 312
x-reqmd.symbol-kind: function
trace: []
```

TestDropBodiesParseUsesScanner pins the body-less parse mode to the byte
scanner: a construct Scan declines must show up as a fallback, so the scan
really runs (the block parser alone would never touch the counter).

## internal/parser/facts.go
### CODE-parser-factsByteBudget-f6282a8: factsByteBudget
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: const
trace: []
```

factsByteBudget bounds the raw source bytes in flight across the streaming
workers. Per-file streaming alone is not enough: without a bound, every
worker could hold a large file's source plus its parsed tree at the same
time, which is the one transient spike that survives dropping bodies.

### CODE-parser-factsByteToken-03dcf52: factsByteToken
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 26
x-reqmd.symbol-kind: const
trace: []
```

factsByteToken is the accounting granularity of the budget: a file holds
ceil(size/factsByteToken) tokens, so a tree of small files never blocks on
rounding and the budget can overshoot by at most one token per worker.

### CODE-parser-factsBudget-bc799aa: factsBudget
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: type
trace: []
```

factsBudget caps the source bytes held in flight, in tokens of
factsByteToken. A file larger than the whole budget takes every token and
runs alone.

Acquisition is all-or-nothing. Taking a share token by token deadlocks the
moment two files' shares together exceed the budget: each worker holds part
of its own share while waiting for the rest, so neither can ever finish and
release. The 1M corpus (82 files of ~6 MB, 16 workers) hangs on that.

#### CODE-parser-acquire-55f1002: acquire
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 57
x-reqmd.symbol-kind: method
trace: []
```

acquire blocks until the file's share of the budget is free and returns its
release function. The share comes from a stat, so a file that grows between
the stat and the read is under-counted.
shortcut: stat-sized share, upgrade if files grow while being checked.

### CODE-parser-newFactsBudget-e72fc98: newFactsBudget
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-newFactsBudgetWithLimit-6638c13: newFactsBudgetWithLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-ParseError-9c9509f: ParseError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: type
trace: []
```

ParseError is one file-level read or parse failure: the file, and the message
that failed on it. It is the parse path's transport form of the report's row
(reporter.ParseError), which the CLI converts it to at the report boundary.
It cannot be that type directly: reporter reads the graph, and the graph's own
tests read the parser.

#### CODE-parser-Error-b239ecb: Error
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 83
x-reqmd.symbol-kind: method
trace: []
```

### CODE-parser-ParseErrors-1148104: ParseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: type
trace: []
```

ParseErrors is a tree walk's collection of file-level read and parse failures,
in walk order. Both parse paths return it next to whatever they could still
read, so a single unreadable or unparsable file is never an aborted run: a
caller that renders a report records the collection as the report's parse
errors (and exits 2), and one that cannot work on a partial tree treats it as
fatal.

#### CODE-parser-Error-ef27708: Error
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 95
x-reqmd.symbol-kind: method
trace: []
```

Error renders the collection as one line, for the callers that treat it as
fatal.

#### CODE-parser-sorted-ce842cf: sorted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 106
x-reqmd.symbol-kind: method
trace: []
```

sorted puts a walk's collected failures in file order, so the report does not
depend on which phase or worker found them: a cold run and a resident session
walk the same tree and print the same rows in the same order.

#### CODE-parser-ExitCode-8b48bfb: ExitCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: method
trace: []
```

ExitCode is the process status a run carrying these failures reports, the same
code a report containing them exits with.

### CODE-parser-FileError-227d9c0: FileError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 123
x-reqmd.symbol-kind: function
trace: []
```

FileError builds the failure of one file: the verb that failed on it
("reading", "parsing") and the detail. The path the inner error may already
carry is dropped, because the row names the file itself.

### CODE-parser-FactsOptions-bf4e143: FactsOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 130
x-reqmd.symbol-kind: type
trace: []
```

FactsOptions tunes the streamed Pass-1 fact extraction.

### CODE-parser-Facts-fab54d7: Facts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 149
x-reqmd.symbol-kind: type
trace: []
```

Facts is the streamed Pass-1 output: per-document facts plus the two
pipeline-level results only the stream can produce.

### CODE-parser-FilterError-382baf4: FilterError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 173
x-reqmd.symbol-kind: type
trace: []
```

FilterError reports a --filter expression that failed inside the stream,
which is where --filter has to run: a requirement's attribute map is only
live there. The CLI can no longer tell the compile and evaluation stages
apart by call site, so the stage travels with the error and the historical
wording is preserved.

#### CODE-parser-Error-5ccc156: Error
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 179
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-parser-Unwrap-a55c113: Unwrap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 180
x-reqmd.symbol-kind: method
trace: []
```

### CODE-parser-factsResult-6cf860e: factsResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 184
x-reqmd.symbol-kind: type
trace: []
```

factsResult is the streamed output of one file: its facts, or the failure
that prevented them.

### CODE-parser-docPlan-87e8215: docPlan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 199
x-reqmd.symbol-kind: type
trace: []
```

docPlan is one document directory's phase-1 metadata: everything needed to
parse and validate its files, with the raw schema map already released.

### CODE-parser-StreamFacts-e843697: StreamFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 218
x-reqmd.symbol-kind: function
trace: []
```

StreamFacts parses every .md file under root and reduces it to per-file
facts, so the caller can build the graph and the report without ever holding
a parsed content tree. Each file is read, parsed, filter-matched, validated
against its document's compiled schema and projected while its attribute maps
are alive; the tree is then dropped.

A file that cannot be read or parsed does not abort the stream: the facts it
returns are usable (every file that parsed contributes its requirements), and
the failures come back as a ParseErrors error next to them, for the
report to carry. Only an unreadable root, a root with no document, or a
--filter failure is returned as a bare error.

### CODE-parser-job-4b933f3: job
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 265
x-reqmd.symbol-kind: type
trace: []
```

One pool for every file, results indexed by (document, file) so assembly
never depends on completion order. Intra-file chunking is a second,
nested level of parallelism, so it is only enabled when there are too few
files to keep the cores busy.

### CODE-parser-planDocs-c62fb8c: planDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 368
x-reqmd.symbol-kind: function
trace: []
```

planDocs loads and compiles every document's schema and lists its .md files.
It is the serial-if-cheap phase of the stream: one schema read, one schema
compile and one directory listing per document directory, before any file
content is read.

A schema or directory entry that cannot be read is not fatal: a schema that
fails to load leaves its document without a schema (and so reported as a
parse error, with every requirement unvalidated), and an entry that cannot be
a regular file is reported and skipped.

### CODE-parser-declaredAttrs-0e94d3a: declaredAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 424
x-reqmd.symbol-kind: function
trace: []
```

declaredAttrs is the schema-declared attribute set across all documents,
which is what the --filter typo check validates against.

### CODE-parser-planDocuments-a814c4f: planDocuments
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 430
x-reqmd.symbol-kind: function
trace: []
```

planDocuments projects the plans onto the document shape the shared
attribute-set helpers read.

### CODE-parser-planCompiled-b7f18fc: planCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 440
x-reqmd.symbol-kind: function
trace: []
```

planCompiled lists the schemas the plans compiled, for the checks that read the
projected property metadata rather than names alone.

### CODE-parser-compileFactsFilter-83fdc86: compileFactsFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 458
x-reqmd.symbol-kind: function
trace: []
```

compileFactsFilter compiles the --filter expression against the
schema-declared attributes and returns it with the set that receives the
attributes found on requirements. The returned set is nil when no filter is
active.

The compile deliberately runs against the declared set alone. Strict mode
needs no more (an undeclared name is an error there anyway), and in relaxed
mode the "present on a requirement" half of the relaxed rule is only knowable
after the stream, so the expression compiles first and the warnings are
re-rendered once the requirements have contributed.

### CODE-parser-schemaFailed-5687296: schemaFailed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 476
x-reqmd.symbol-kind: function
trace: []
```

schemaFailed reports whether any document's schema failed to load or compile.

### CODE-parser-collectDisjointAttrs-6ade886: collectDisjointAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 483
x-reqmd.symbol-kind: function
trace: []
```

collectDisjointAttrs is the stream's view of the shared disjoint-check rule:
the plans still hold the schema metadata and the parsed documents do not
exist yet.

### CODE-parser-fileFacts-c32d3fd: fileFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 489
x-reqmd.symbol-kind: function
trace: []
```

fileFacts streams one file: a bounded read, then the shared file→facts
projection, whose parsed tree is dropped before it returns.

### CODE-parser-fileSize-a460e97: fileSize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts.go
x-reqmd.source-line: 514
x-reqmd.symbol-kind: function
trace: []
```

fileSize returns path's size in bytes, or 0 when it cannot be read — the
read that follows reports the error.

## internal/parser/facts\_test.go
### CODE-parser-writeFactsTree-7872292: writeFactsTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: function
trace: []
```

writeFactsTree lays out a two-document tree: sys is a root document with two
requirements in one file, sw has two files and inherits a document default.

### CODE-parser-writeFactsSpec-93a8709: writeFactsSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 74
x-reqmd.symbol-kind: function
trace: []
```

writeFactsSpec materialises "relative/path: file body" blocks, one per entry,
where an entry's body is the indented (two-space) lines that follow it.

### CODE-parser-factsIDs-6b105cb: factsIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 110
x-reqmd.symbol-kind: function
trace: []
```

factsIDs flattens a fact set back to (document, file, ID) triples so a test
can assert order without depending on pointer identity.

### CODE-parser-factDoc-9223730: factDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 123
x-reqmd.symbol-kind: function
trace: []
```

factDoc returns the document whose directory has the given base name.

### CODE-parser-firstReq-56e7436: firstReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: function
trace: []
```

firstReq returns a document's first requirement fact.

### CODE-parser-valErrorIDs-62280d3: valErrorIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 145
x-reqmd.symbol-kind: function
trace: []
```

valErrorIDs collects the requirement IDs a document's files failed
validation for.

### CODE-parser-TestStreamFacts\_DocumentAndFileOrder-0d271b0: TestStreamFacts\_DocumentAndFileOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 158
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-StreamFacts-e843697
```

TestStreamFacts_DocumentAndFileOrder pins the ordering the report depends on:
documents in discovery order, a document's files in name order, requirements
in document order, with the per-file h1 kept as the file's metadata.

### CODE-parser-TestStreamFacts\_ValidatesWhileAttrsLive-23c525e: TestStreamFacts\_ValidatesWhileAttrsLive
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 194
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-StreamFacts-e843697
```

TestStreamFacts_ValidatesWhileAttrsLive pins that Pass-1 validation runs
inside the stream: a schema violation becomes a per-requirement finding, and
a document whose schema does not compile keeps its requirements but is never
validated.

### CODE-parser-TestStreamFacts\_FilterMarksRequirements-2ee9144: TestStreamFacts\_FilterMarksRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 255
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-StreamFacts-e843697
```

TestStreamFacts_FilterMarksRequirements pins where --filter runs: inside the
stream, per requirement, so the facts carry the match and the caller never
needs the attribute maps again.

### CODE-parser-TestStreamFacts\_RelaxedFilterWarnings-d5d0254: TestStreamFacts\_RelaxedFilterWarnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 296
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-StreamFacts-e843697
```

TestStreamFacts_RelaxedFilterWarnings pins the two relaxed-mode warnings and
that they are decided after the stream: an undeclared attribute that some
requirement carries is "not declared in any schema.yaml", while one nothing
carries is "unknown".

### CODE-parser-isFilterCompileErr-1124066: isFilterCompileErr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 354
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-TestStreamFacts\_ProjectionOptions-7a819d9: TestStreamFacts\_ProjectionOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 362
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-StreamFacts-e843697
```

TestStreamFacts_ProjectionOptions pins what the projection keeps: titles and
source-form refs are opt-in, and a trace ref is stored pin-stripped with the
pin split out.

### CODE-parser-TestStreamFacts\_DisjointAttrs-505a6d4: TestStreamFacts\_DisjointAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 396
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-StreamFacts-e843697
```

TestStreamFacts_DisjointAttrs pins that the disjoint-check set the facts are
projected with merges the caller's flags with the schema declarations, and
that values are only stored where the requirement declares them.

### CODE-parser-TestStreamFacts\_CollectsParseErrors-6135c5d: TestStreamFacts\_CollectsParseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 424
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-StreamFacts-e843697
```

TestStreamFacts_CollectsParseErrors pins that a structural parse failure is a
report row, not an aborted stream: the files that did parse keep their facts
and the failure comes back as a typed collection next to them, so `check` can
print its report and exit 2.

### CODE-parser-TestDiscover\_CollectsParseErrors-f365ac5: TestDiscover\_CollectsParseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 484
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-Discover-cc87d2f
```

TestDiscover_CollectsParseErrors pins the same contract on the content-tree
path every listing and export reads: a file that does not parse is a collected
failure and the documents around it still come back. The parsing file sorts
first, because a document's title comes from its first file.

### CODE-parser-TestFactsBudgetBlocksBeyondCap-3e7688d: TestFactsBudgetBlocksBeyondCap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 527
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-factsBudget-bc799aa
```

TestFactsBudgetBlocksBeyondCap pins the byte bound of the streaming pool: a
file holding the whole budget must block the next one until it releases, and
a share larger than the budget must be clamped instead of deadlocking.

### CODE-parser-TestFactsBudgetNoPartialDeadlock-bf92d4f: TestFactsBudgetNoPartialDeadlock
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/facts_test.go
x-reqmd.source-line: 553
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-factsBudget-bc799aa
```

TestFactsBudgetNoPartialDeadlock is the 1M-corpus regression: two workers
whose shares together exceed the budget must not block each other forever.
The channel-backed budget took its share token by token, so both held part of
their share and neither could proceed - `check` hung instead of finishing.

## internal/parser/fastscan.go
### CODE-parser-ScanOptions-4c6c081: ScanOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: type
trace: []
```

ScanOptions tunes a scan.

### CODE-parser-ScanResult-54468f8: ScanResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 65
x-reqmd.symbol-kind: type
trace: []
```

ScanResult is the content a body-less parse extracts from one file.

Nodes are the document's content tree, exactly as assembleTree builds it: the
same order, nesting and ParentID a block-parser parse produces. Node.Body and
Node.Rationale are empty — prose is never retained — and Node.Source is left
for the caller, which knows the file path.

### CODE-parser-Scan-4964b59: Scan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 80
x-reqmd.symbol-kind: function
trace: []
```

Scan extracts a file's content tree in a single pass.

ok == false means "this input uses a construct Scan does not reproduce
exactly, parse it with the block parser": the result is then empty and
ScanFallbacks has been incremented.

### CODE-parser-ScanStats-95556d8: ScanStats
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 97
x-reqmd.symbol-kind: function
trace: []
```

ScanStats reports how many files Scan parsed itself and how many it handed
back to the block parser since process start. A caller logs the rate when
REQMD_SCAN_STATS is set, so a regression on real prose is visible without a
profile.

### CODE-parser-trimBOM-4223ec6: trimBOM
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: function
trace: []
```

trimBOM removes a leading UTF-8 byte order mark. Both parse entries call it so
a file with a BOM produces the tree the same file without one produces. It is
deliberately not applied inside AttrBlockRanges, whose offsets index the
caller's original bytes.

### CODE-parser-bom-da7d8d2: bom
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 108
x-reqmd.symbol-kind: var
trace: []
```

bom is the UTF-8 byte order mark, exactly as it appears at the start of a file.

### CODE-parser-errUnclosedFrontmatter-9f87dbe: errUnclosedFrontmatter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: var
trace: []
```

errUnclosedFrontmatter mirrors parseMDFile's rejection of a metadata block
that is opened on the first line and never closed: the metadata extension
would swallow the rest of the file without a diagnostic.

### CODE-parser-scanner-9a78bc6: scanner
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 116
x-reqmd.symbol-kind: type
trace: []
```

scanner is one in-flight Scan.

#### CODE-parser-frontmatter-b1a3abc: frontmatter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 182
x-reqmd.symbol-kind: method
trace: []
```

frontmatter consumes a leading YAML metadata block.

It returns false when the frontmatter is valid YAML but not flat scalars: the
metadata extension decodes with go.yaml.in/yaml/v4 while this package depends
on gopkg.in/yaml.v3, and nested or block-scalar metadata is not worth a second
YAML dialect. An unterminated block is an error, not a fallback, because
parseMDFile rejects that file before any parse happens.

#### CODE-parser-blocks-0e160a8: blocks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 304
x-reqmd.symbol-kind: method
trace: []
```

blocks scans every line after the frontmatter.

#### CODE-parser-finish-44fbf79: finish
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 320
x-reqmd.symbol-kind: method
trace: []
```

finish decodes a reqmd block left open by EOF and assembles the tree.

#### CODE-parser-line-9e32404: line
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 333
x-reqmd.symbol-kind: method
trace: []
```

line advances the block state by one source line.

#### CODE-parser-quoteLine-68b5820: quoteLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 381
x-reqmd.symbol-kind: method
trace: []
```

quoteLine advances an open block quote. handled reports whether the line
belongs to the quote; when it does not, the quote has been closed and the line
is scanned at the document level.

#### CODE-parser-itemLine-91720bf: itemLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 407
x-reqmd.symbol-kind: method
trace: []
```

itemLine advances an open list item. handled has the same meaning as in
quoteLine.

#### CODE-parser-containerContent-6f001ba: containerContent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 457
x-reqmd.symbol-kind: method
trace: []
```

containerContent updates the active container's leaf state from one content
line: the line with its marker or content-column indent removed.

Only two facts are needed from it. Whether the innermost open block is a
paragraph decides if a following line is a lazy continuation; whether a nested
container was opened says the leaf is deeper than this scanner tracks, which
makes the caller fall back instead of guessing.

decline reports a construct that decides how far the container reaches and that
this scanner does not reproduce: an item nested with no content of its own keeps
goldmark's list open (or closes it) through its own empty-item bookkeeping.

#### CODE-parser-closeContainer-4f93a09: closeContainer
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 529
x-reqmd.symbol-kind: method
trace: []
```

closeContainer ends the open block quote or list item.

#### CODE-parser-topLevel-f33cef1: topLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 537
x-reqmd.symbol-kind: method
trace: []
```

topLevel scans one line at the document level.

#### CODE-parser-flushPending-1043a2b: flushPending
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 683
x-reqmd.symbol-kind: method
trace: []
```

flushPending opens the headingless node of a paragraph that did not become a
setext heading. It is deferred until the paragraph is known to be content —
the next block (which flushes before opening its own node), a heading, or EOF
— because the full parser removes the paragraph node when an underline
converts it. Flushing earlier opened a phantom level-0 section for a
multi-line setext heading at the start of a file: the heading's second line
looked like a new paragraph until the underline arrived.

#### CODE-parser-ensureNode-f355e14: ensureNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 700
x-reqmd.symbol-kind: method
trace: []
```

ensureNode opens the level-0 headingless node parseMDChunk creates when a
block appears before any heading is open. A pending paragraph is content from
that point on, so it is flushed first.

#### CODE-parser-heading-605b020: heading
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 713
x-reqmd.symbol-kind: method
trace: []
```

heading records a heading node. lines holds the heading's text lines, already
left- and right-trimmed the way the block parser's source segments are; end is
the byte offset just past the heading, where its reqmd block would start;
setext says the underline turned a paragraph into this heading.

#### CODE-parser-paragraphTransformable-26454c0: paragraphTransformable
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 876
x-reqmd.symbol-kind: method
trace: []
```

paragraphTransformable reports whether closing the open paragraph would hand it
to a paragraph transformer: a GFM table delimiter row below its first line, or a
link reference definition on it.

#### CODE-parser-paragraphLines-2a89b37: paragraphLines
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 911
x-reqmd.symbol-kind: method
trace: []
```

paragraphLines returns the open paragraph's lines, trimmed the way the
paragraph parser stores its source segments.

#### CODE-parser-appendFenceLine-6bc1041: appendFenceLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 927
x-reqmd.symbol-kind: method
trace: []
```

appendFenceLine adds one line of a code fence to the pending reqmd block.

A fence indented by N columns strips up to N of them from every content line;
a line indented by a tab in that range would need goldmark's partial-tab
padding, which this scanner does not reproduce.

#### CODE-parser-collectAttr-c08c083: collectAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1010
x-reqmd.symbol-kind: method
trace: []
```

collectAttr decodes the pending reqmd block into its requirement node.

#### CODE-parser-attrLine-b45995f: attrLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1023
x-reqmd.symbol-kind: method
trace: []
```

attrLine is the 1-based file line the pending reqmd block starts on. It is
called only on the error path: the hot path never counts lines.

#### CODE-parser-htmlLine-cef76d9: htmlLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1044
x-reqmd.symbol-kind: method
trace: []
```

htmlLine advances an open HTML block. It reports whether the line belongs to
the block (so nothing else may claim it).

### CODE-parser-frontmatterEnd-c0380eb: frontmatterEnd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 210
x-reqmd.symbol-kind: function
trace: []
```

frontmatterEnd locates a leading YAML metadata block: valueStart and valueEnd
delimit its YAML, and end is the offset just past its closing line. All three
are zero when the file does not open with one. ok is false when a block is
opened on the first line and never closed.

This is the one frontmatter rule: the block parser's entry checks call it for
the unterminated-block error and the scanner consumes the value range from it,
so the two cannot disagree about where metadata starts and ends.

### CODE-parser-isFrontmatterOpen-2dbba16: isFrontmatterOpen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 230
x-reqmd.symbol-kind: function
trace: []
```

isFrontmatterOpen reports whether line opens a YAML metadata block: at most 3
columns of space/tab indentation, then nothing but dashes. Leading whitespace
outside that set cannot open one either — the metadata parser is only reached
through a `-` trigger on the first byte after the indentation, so a line
starting with a carriage return is a paragraph.

### CODE-parser-isFrontmatterClose-71a71d2: isFrontmatterClose
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 240
x-reqmd.symbol-kind: function
trace: []
```

isFrontmatterClose reports whether line closes a metadata block. The closing
line has no indentation restriction: the metadata parser only trims it.

### CODE-parser-isDashRun-a8ff901: isDashRun
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 244
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-scanFrontmatterYAML-bdecad2: scanFrontmatterYAML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 261
x-reqmd.symbol-kind: function
trace: []
```

scanFrontmatterYAML decodes a metadata block whose shape it first checks.
Only `key: plain value` lines of printable text are accepted; a block scalar, a
flow collection, an anchor, an indented continuation line or a control byte
makes the file fall back, so the yaml.v3/yaml.v4 split can never show up as a
different metadata map.

### CODE-parser-attrFenceAfter-e2c94de: attrFenceAfter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 770
x-reqmd.symbol-kind: function
trace: []
```

attrFenceAfter reports whether the next non-blank line after byte offset pos
opens a reqmd block. Adjacency is all that decides requirement-versus-section
(blank lines between a heading and its fence produce no AST siblings), so only
blank lines may intervene, which is why this needs no block state. The fence
is read with the block parser's own rules (openFence, isAttrFenceInfo), so a
fence this accepts is a fence goldmark parses as a reqmd block.

### CODE-parser-infoBytes-1fda19f: infoBytes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 794
x-reqmd.symbol-kind: var
trace: []
```

infoBytes are the info strings that open a reqmd block, in the form the line
scans compare: the per-heading adjacency test runs once per requirement and
must not build a string. They are attrFenceInfo/attrFenceInfoAlt, which the
exported string predicate compares.

### CODE-parser-isAttrFenceInfo-8a5a1c0: isAttrFenceInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 800
x-reqmd.symbol-kind: function
trace: []
```

isAttrFenceInfo reports whether a fence's info string, as openFence returns it,
opens a reqmd block. The block parser trims the stored info string with
strings.TrimSpace before comparing, which eats a form feed or vertical tab the
fence parser itself kept.

### CODE-parser-AttrRange-cf1ab78: AttrRange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 812
x-reqmd.symbol-kind: type
trace: []
```

AttrRange is the byte range of one reqmd block's inner YAML: what lies between
its opening and its closing fence.

### CODE-parser-AttrBlockRanges-32081d6: AttrBlockRanges
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 820
x-reqmd.symbol-kind: function
trace: []
```

AttrBlockRanges returns the inner-YAML byte range of every reqmd block in src.
It applies the fence rules the parse applies (openFence, closesFence,
isAttrFenceInfo), so a block `reqmd check` read as a requirement's attributes
is the same block a source rewrite sees — including a fence indented by up to
three columns or opened with `~~~`, which a plain "```" scan would miss. An
unclosed block extends to EOF, which is where the block parser ends it.

### CODE-parser-isTableDelimLine-38b247d: isTableDelimLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 893
x-reqmd.symbol-kind: function
trace: []
```

isTableDelimLine matches a GFM table delimiter row: only `-`, `:`, `|` and
whitespace, at least one `-`, at most 3 spaces of indentation.

### CODE-parser-closesFence-2818ec6: closesFence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 954
x-reqmd.symbol-kind: function
trace: []
```

closesFence reports whether text closes a code fence opened with char repeated
length times.

### CODE-parser-fenceOpenLine-361a287: fenceOpenLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 967
x-reqmd.symbol-kind: function
trace: []
```

fenceOpenLine reports a fenced code block opening at the start of p.

### CODE-parser-startsInterruptingBlock-e4f8f01: startsInterruptingBlock
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 985
x-reqmd.symbol-kind: function
trace: []
```

startsInterruptingBlock reports whether a top-level line starts a block that may
interrupt an open paragraph. An indented code block may not, and neither may an
HTML block of type 7, which is what the paragraph flag passed to htmlOpenKind
excludes.

### CODE-parser-htmlBlockTag-1f97e9a: htmlBlockTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1031
x-reqmd.symbol-kind: const
trace: []
```

--- HTML blocks ---
The HTML block kinds of the CommonMark spec; the scanner only needs to know
how each one ends.

### CODE-parser-htmlCData-9c92222: htmlCData
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1031
x-reqmd.symbol-kind: const
trace: []
```

--- HTML blocks ---
The HTML block kinds of the CommonMark spec; the scanner only needs to know
how each one ends.

### CODE-parser-htmlComment-875179e: htmlComment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1031
x-reqmd.symbol-kind: const
trace: []
```

--- HTML blocks ---
The HTML block kinds of the CommonMark spec; the scanner only needs to know
how each one ends.

### CODE-parser-htmlDeclaration-5ef3913: htmlDeclaration
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1031
x-reqmd.symbol-kind: const
trace: []
```

--- HTML blocks ---
The HTML block kinds of the CommonMark spec; the scanner only needs to know
how each one ends.

### CODE-parser-htmlInlineTag-31c877c: htmlInlineTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1031
x-reqmd.symbol-kind: const
trace: []
```

--- HTML blocks ---
The HTML block kinds of the CommonMark spec; the scanner only needs to know
how each one ends.

### CODE-parser-htmlNone-805725b: htmlNone
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1031
x-reqmd.symbol-kind: const
trace: []
```

--- HTML blocks ---
The HTML block kinds of the CommonMark spec; the scanner only needs to know
how each one ends.

### CODE-parser-htmlPI-b6671b2: htmlPI
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1031
x-reqmd.symbol-kind: const
trace: []
```

--- HTML blocks ---
The HTML block kinds of the CommonMark spec; the scanner only needs to know
how each one ends.

### CODE-parser-htmlRawText-cd85882: htmlRawText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1031
x-reqmd.symbol-kind: const
trace: []
```

--- HTML blocks ---
The HTML block kinds of the CommonMark spec; the scanner only needs to know
how each one ends.

### CODE-parser-htmlAdvance-768cf5d: htmlAdvance
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1055
x-reqmd.symbol-kind: function
trace: []
```

htmlAdvance advances an open HTML block of the given kind over one line: it
returns the block's kind after the line (htmlNone when the block ends) and
whether the line belongs to the block. It is the transition behind htmlLine,
shared with the root-split pre-scan, which must never split a file inside an
HTML block.

### CODE-parser-htmlClosesOnOpen-d603285: htmlClosesOnOpen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1093
x-reqmd.symbol-kind: function
trace: []
```

htmlClosesOnOpen reports whether the opening line already terminates its block.

### CODE-parser-htmlOpenKind-add37f7: htmlOpenKind
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1112
x-reqmd.symbol-kind: function
trace: []
```

htmlOpenKind classifies a line at up to 3 spaces of indentation as the start of
an HTML block, following the order the HTML block parser tries them in.

### CODE-parser-htmlRawTextOpen-c46b7ca: htmlRawTextOpen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1145
x-reqmd.symbol-kind: function
trace: []
```

htmlRawTextOpen reports a raw-text HTML block start (`<script`, `<style`,
`<pre`, `<textarea`, each followed by whitespace, `>` or the end of the line).

### CODE-parser-scanHTMLOpenTag-78c0a84: scanHTMLOpenTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1162
x-reqmd.symbol-kind: function
trace: []
```

scanHTMLOpenTag scans an open or close tag at the start of p. When complete is
true the whole line must be the tag (HTML block type 7); otherwise only the tag
name and the character following it are checked (type 6).

### CODE-parser-scanTagName-907029c: scanTagName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1211
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-scanHTMLAttributes-6fd978d: scanHTMLAttributes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1224
x-reqmd.symbol-kind: function
trace: []
```

scanHTMLAttributes mirrors goldmark's attribute scanner: it consumes attribute
names with optional values and stops at the first thing that is not one.

### CODE-parser-allowedBlockTags-9c705cc: allowedBlockTags
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1275
x-reqmd.symbol-kind: var
trace: []
```

allowedBlockTags is the block-level tag set of HTML block type 6.

### CODE-parser-atxHeading-69b6bc3: atxHeading
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1297
x-reqmd.symbol-kind: function
trace: []
```

--- headings ---
atxHeading parses an ATX heading line (indentation already removed) into its
level and content, with the closing `#` sequence stripped the way the ATX
heading parser records the heading's source.

### CODE-parser-setextBar-30aaadc: setextBar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1335
x-reqmd.symbol-kind: function
trace: []
```

setextBar reports the heading level a setext underline produces: a non-empty
run of `=` (level 1) or `-` (level 2) with only trailing whitespace after it.

### CODE-parser-headingTitle-da22298: headingTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1361
x-reqmd.symbol-kind: function
trace: []
```

headingTitle returns the text the block parser extracts from a heading, or
false when that text needs the inline parser. Reproduced here: backslash
escapes of ASCII punctuation (generated source proxies escape every `_` in a
symbol name), code spans (which contribute no text at all to a heading's
title) and `&` that does not start an entity. Emphasis, links and inline HTML
change the text in ways three lines of scanning cannot be trusted with, so
those fall back.

### CODE-parser-codeSpanClose-ecc01ff: codeSpanClose
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1449
x-reqmd.symbol-kind: function
trace: []
```

codeSpanClose returns the offset just past the first run of exactly n backticks
at or after pos, which is what closes the code span the scanner is skipping.

### CODE-parser-codeSpanText-0679d62: codeSpanText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1471
x-reqmd.symbol-kind: function
trace: []
```

codeSpanText normalizes a code span's content the way the inline parser's value
does: one leading and one trailing space are removed when both are there and
the content is not all blank (util.IsBlank is isSpaceByte). A span over a line
break is declined, so the content never holds one.

### CODE-parser-entityLen-12eaf9a: entityLen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1489
x-reqmd.symbol-kind: function
trace: []
```

entityLen reports the length of a character reference at the start of b. The
inline parser decodes a valid one, so the heading text would no longer be the
source text; an invalid one stays literal and is safe to copy.

### CODE-parser-fenceHeader-e28f6cc: fenceHeader
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1524
x-reqmd.symbol-kind: type
trace: []
```

--- code fences and lists ---

### CODE-parser-openFence-dd62ea1: openFence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1534
x-reqmd.symbol-kind: function
trace: []
```

openFence parses an opening code fence at byte offset off in raw, returning its
delimiter and info string. raw keeps its line ending: the fence parser only
reads an info string when the fence is followed by at least two bytes, so a
one-character info at EOF is dropped (a quirk worth reproducing exactly).

### CODE-parser-listMarker-300fca2: listMarker
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1567
x-reqmd.symbol-kind: function
trace: []
```

listMarker parses a list item marker at the start of p, returning the byte
offset just past it, and the ordered list's start number.

### CODE-parser-listContentOffset-cbc92c2: listContentOffset
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1596
x-reqmd.symbol-kind: function
trace: []
```

listContentOffset returns the column offset of a list item's content within a
marker line: the width of the whitespace after the marker, or 1 when that
whitespace is an indented code block's.

### CODE-parser-isSpaceByte-8577ce4: isSpaceByte
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1613
x-reqmd.symbol-kind: function
trace: []
```

--- byte helpers ---

goldmark has two whitespace sets and uses them inconsistently, so both are
reproduced: IsSpace (space, tab, CR, LF) drives every syntactic test —
TrimLeftSpaceLength/TrimRightSpaceLength, IsBlank — while util.TrimLeftSpace/
TrimRightSpace (which also eat vertical tab and form feed) only appear where a
value is trimmed for text.
isSpaceByte is goldmark's util.IsSpace.

### CODE-parser-isBlankLine-c48e4d4: isBlankLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1617
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-isTextSpaceByte-40c5e09: isTextSpaceByte
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1627
x-reqmd.symbol-kind: function
trace: []
```

isTextSpaceByte is one of util's `spaces` (util.TrimLeftSpace/TrimRightSpace).

### CODE-parser-trimLeftSpace-198483d: trimLeftSpace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1631
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-trimRightSpace-2cd9420: trimRightSpace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1639
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-spaceLenLeft-5507648: spaceLenLeft
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1649
x-reqmd.symbol-kind: function
trace: []
```

spaceLenLeft and spaceLenRight are util.TrimLeftSpaceLength and
util.TrimRightSpaceLength.

### CODE-parser-spaceLenRight-131cabd: spaceLenRight
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1657
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-indentWidth-d021422: indentWidth
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1667
x-reqmd.symbol-kind: function
trace: []
```

indentWidth returns the column width of b's leading whitespace (a tab advances
to the next multiple of 4) and the byte offset of its first other byte.

### CODE-parser-stripQuoteMarker-3eca220: stripQuoteMarker
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1684
x-reqmd.symbol-kind: function
trace: []
```

stripQuoteMarker consumes a block quote marker at up to 3 spaces of
indentation, plus the single space or tab that may follow it.

### CODE-parser-paragraphHasContent-5c3ce0f: paragraphHasContent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1701
x-reqmd.symbol-kind: function
trace: []
```

paragraphHasContent reports whether the block parser's strings.TrimSpace would
keep anything from this line. A line of nothing but Unicode space — a form
feed, a no-break space — is trimmed away, so it opens no level-0 node. The
first byte answers the ordinary case, so the trim's scan only runs for a line
that starts with space or a non-ASCII byte.

### CODE-parser-isThematicBreak-5b2c7e6: isThematicBreak
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1713
x-reqmd.symbol-kind: function
trace: []
```

isThematicBreakLine reports a thematic break at up to 3 spaces of indentation
(p already excludes the indentation).

### CODE-parser-thematicBreak-48de90e: thematicBreak
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1721
x-reqmd.symbol-kind: function
trace: []
```

thematicBreak is isThematicBreak that also reports the index of the byte that
ruled the break out (len(p) when nothing did), so a caller walking shorter
suffixes of the same line can decide without rescanning.

### CODE-parser-generatedMarker-3ef3883: generatedMarker
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1746
x-reqmd.symbol-kind: const
trace: []
```

generatedMarker is the sentinel the renderer writes into every file it owns.
Its pre-rename spelling is still recognized so trees generated before the
renderer moved to reqmd-import keep parsing cleanly.

### CODE-parser-legacyGeneratedMarker-640e6be: legacyGeneratedMarker
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1746
x-reqmd.symbol-kind: const
trace: []
```

generatedMarker is the sentinel the renderer writes into every file it owns.
Its pre-rename spelling is still recognized so trees generated before the
renderer moved to reqmd-import keep parsing cleanly.

### CODE-parser-isGeneratedMarker-22d244b: isGeneratedMarker
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1755
x-reqmd.symbol-kind: function
trace: []
```

isGeneratedMarker reports whether text — an HTML comment block, or the line
the scanner read — is one of the renderer's generated-content markers. Such a
block is tool metadata: keeping it would open a phantom headingless content
node in every generated document.

### CODE-parser-isAlpha-9e18a4c: isAlpha
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1763
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-isNumeric-63e6e03: isNumeric
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1767
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-isAlphaNumeric-7b0406f: isAlphaNumeric
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1771
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-isHexNumeric-bf831c8: isHexNumeric
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1775
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-isASCIIPunct-39a99a9: isASCIIPunct
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1779
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-isAttrSeparator-7ee6056: isAttrSeparator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1784
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-isAttrNameStart-e79514c: isAttrNameStart
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1788
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-isAttrNameByte-9d253ca: isAttrNameByte
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1790
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-isUnquotedAttrValueByte-57dd287: isUnquotedAttrValueByte
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1794
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-hasPrefixFold-b789663: hasPrefixFold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1798
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-containsFold-645974e: containsFold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1817
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-atoiBytes-9817f74: atoiBytes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1826
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-lineAt-2a60aaf: lineAt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1835
x-reqmd.symbol-kind: function
trace: []
```

lineAt returns the line starting at pos, including its newline.

### CODE-parser-lineText-c7a0511: lineText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan.go
x-reqmd.source-line: 1844
x-reqmd.symbol-kind: function
trace: []
```

lineText returns line without its trailing newline, which is the form the
block parsers see.

## internal/parser/fastscan\_test.go
### CODE-parser-scanTree-1eb2a71: scanTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: function
trace: []
```

scanTree runs Scan and turns a fallback into a skip reason, so a differential
case can only fail on a *wrong* answer, never on a missing one.

### CODE-parser-setNodeSource-ce5d7c9: setNodeSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-compareScan-907ad36: compareScan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 42
x-reqmd.symbol-kind: function
trace: []
```

compareScan parses src both ways and asserts the scanner extracts exactly what
the block parser extracts: same tree, ids, titles, parents, attributes,
suppressions, frontmatter, title and error.

### CODE-parser-scanFixtures-d078e47: scanFixtures
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 77
x-reqmd.symbol-kind: function
trace: []
```

scanFixtures are the inputs where a byte scanner can drift from the block
parser: fences and code that looks structural, containers, line endings,
frontmatter, and the reqmd block itself.

### CODE-parser-TestScanMatchesBlockParser-83ce544: TestScanMatchesBlockParser
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 145
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-Scan-4964b59
```

TestScanMatchesBlockParser is the differential gate: every field a body-less
parse keeps must come out identical, and every construct the scanner cannot
reproduce must come back as a fallback instead of a guess.

### CODE-parser-TestScanHeadinglessRootSkipsUnicodeSpaceParagraph-c822de7: TestScanHeadinglessRootSkipsUnicodeSpaceParagraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 157
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-Scan-4964b59
```

TestScanHeadinglessRootSkipsUnicodeSpaceParagraph pins the level-0 node rule
for a file whose only prose is Unicode whitespace: the block parser trims the
paragraph away, so no headingless node may appear. A line holding only a form
feed is not blank to an ASCII blank-line test, which is how the node appeared.

### CODE-parser-TestScanMatchesFullParserWithHeadinglessRoot-fee3edb: TestScanMatchesFullParserWithHeadinglessRoot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 174
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-Scan-4964b59
```

TestScanMatchesFullParserWithHeadinglessRoot covers the `ls`/`stats` mode
against the full parser: the level-0 headingless node must appear exactly where
the full parse creates it, and Body/Rationale are the only fields allowed to
differ (a body-less scan never retains prose).

### CODE-parser-TestScanMatchesBlockParserWithH1Section-50e02b2: TestScanMatchesBlockParserWithH1Section
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 202
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-Scan-4964b59
```

TestScanMatchesBlockParserWithH1Section covers the multi-file document mode,
where a later file's h1 is a level-1 section instead of the title: the
scanner must produce the same section node, title and error as the block
parser.

### CODE-parser-TestScanHeadinglessRoot-ec6e950: TestScanHeadinglessRoot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 218
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-Scan-4964b59
```

### CODE-parser-TestScanFallbacks-523e788: TestScanFallbacks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 238
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-Scan-4964b59
```

TestScanFallbacks pins the constructs the scanner deliberately declines, so a
future change to any of them is a decision, not an accident.

### CODE-parser-TestScanSpecTrees-735bb33: TestScanSpecTrees
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 256
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-Scan-4964b59
```

TestScanSpecTrees is the differential gate on real prose: every markdown file
under spec/ and quickstart/ is compared, and the fallback rate is reported.

### CODE-parser-compareDirs-f215d87: compareDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 260
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-scanFuzzSeeds-7354b86: scanFuzzSeeds
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 305
x-reqmd.symbol-kind: function
trace: []
```

scanFuzzSeeds is the fuzz seed corpus: the structural edge cases above, in the
shapes a random mutation is most likely to expose.

### CODE-parser-FuzzScanMatchesBlockParser-6dcecc5: FuzzScanMatchesBlockParser
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 361
x-reqmd.symbol-kind: function
trace: []
```

FuzzScanMatchesBlockParser mutates the seed corpus and asserts the scanner
either declines the input or extracts exactly what the block parser does.

### CODE-parser-BenchmarkScanVsBlockParser-f965d09: BenchmarkScanVsBlockParser
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 376
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkScanVsBlockParser measures the whole-file path on prose-rich Markdown:
the scanner should be an order of magnitude cheaper than a goldmark parse of
the same bytes, and it must not allocate a builder per line.

### CODE-parser-proseDocument-d7c9d72: proseDocument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 400
x-reqmd.symbol-kind: function
trace: []
```

proseDocument builds roughly n bytes of the Markdown a real spec tree holds:
requirements with reqmd blocks, prose, lists, tables, fences, block quotes.

### CODE-parser-TestAttrBlockRanges-b2107ca: TestAttrBlockRanges
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/fastscan_test.go
x-reqmd.source-line: 419
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-AttrBlockRanges-32081d6
```

TestAttrBlockRanges pins the fence scanner a source rewrite (repin) uses: it
must return the inner YAML of every block the parse reads as a requirement's
reqmd block — an indented fence, a `~~~` fence and an unclosed fence that runs
to EOF included — and nothing else.

## internal/parser/git.go
### CODE-parser-DiscoverAtTag-3f52562: DiscoverAtTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: function
trace: []
```

DiscoverAtTag extracts the repository at the given git tag and returns the
parsed documents plus each document's compiled schema projection. The schema
registry is built for the snapshot itself: a canonical $id resolves to the
snapshot's own vendored bytes (never the working tree's, which may hold
uncommitted edits), the snapshot's own .reqmd/schemas directories are the ones
indexed, and an explicitly configured schema directory is indexed from its
snapshot copy when it lives inside the compared repository. Its directories are
therefore excluded from the snapshot's document discovery too.

The compared repository is root's git work tree, not root itself: root is
usually the spec tree, which is a subdirectory of the repository whose history
is being compared. The whole repository is extracted, documents are discovered
inside root's snapshot subtree, and the returned document paths are relative to
root — the spelling the diff reports.

### CODE-parser-rewriteNodeSources-3e563ee: rewriteNodeSources
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 150
x-reqmd.symbol-kind: function
trace: []
```

rewriteNodeSources applies fn to the Source of every node in the tree.

### CODE-parser-rebaseErrors-8091543: rebaseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 163
x-reqmd.symbol-kind: function
trace: []
```

rebaseErrors rewrites the extraction paths a snapshot's parse errors embed
into the spelling the caller reports: the file relative to the inspected spec
root, and every temp path inside the message — bare or inside a file:// URL —
relative to the spec root or, for a file outside it, to the repository root.
Neither a row nor its message may name the temp extraction directory: it is
unreadable to the developer and differs on every run.

### CODE-parser-rebaseMessage-607f533: rebaseMessage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 173
x-reqmd.symbol-kind: function
trace: []
```

rebaseMessage strips the extraction roots from a message, in both spellings
the schema library uses: a bare path and a file:// URL.

### CODE-parser-schemaError-4f02aa3: schemaError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 185
x-reqmd.symbol-kind: function
trace: []
```

schemaError is one document schema's snapshot failure, spelled the way the
caller reports it: the row names the document's own schema.yaml, and the
message carries no extraction path.

### CODE-parser-refuseEscapingLinks-8647301: refuseEscapingLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 194
x-reqmd.symbol-kind: function
trace: []
```

refuseEscapingLinks fails when the extracted snapshot holds a symbolic link
whose target lies outside root. A tag can commit `doc/leak.md -> /etc/passwd`
and the document reads follow it, so without this check an untrusted tag
publishes that file's contents as requirements.

### CODE-parser-relToBase-41d3d37: relToBase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 222
x-reqmd.symbol-kind: function
trace: []
```

relToBase returns path relative to base: the spelling a caller reports. It
never fails: a path it cannot relate falls back to its stripped form, and the
caller reports the read that follows.

### CODE-parser-gitToplevel-aa380ab: gitToplevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 236
x-reqmd.symbol-kind: function
trace: []
```

gitToplevel resolves the working-tree root of the repository containing root:
the boundary git archive lists paths from and an in-repo --schema-dir is mapped
against.

### CODE-parser-relWithin-2f9af6c: relWithin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 250
x-reqmd.symbol-kind: function
trace: []
```

relWithin returns p relative to base, both resolved the same way, and fails
when p lies outside base: such a path is in no extraction of base.

### CODE-parser-requireTag-eed3c7d: requireTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 262
x-reqmd.symbol-kind: function
trace: []
```

requireTag validates that tag names a commit in the repository at root.

### CODE-parser-ListSubmodulesAtTag-f8e2142: ListSubmodulesAtTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 275
x-reqmd.symbol-kind: function
trace: []
```

ListSubmodulesAtTag returns a map of submodule path → pinned commit SHA
at the given git tag. Uses `git ls-tree -t <tag>` and filters for
submodule entries (mode 160000, type commit). Returns an empty map
if the tag has no submodules. Returns an error if the tag is invalid
or the git command fails.

### CODE-parser-parseLsTreeOutput-ac82723: parseLsTreeOutput
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git.go
x-reqmd.source-line: 305
x-reqmd.symbol-kind: function
trace: []
```

parseLsTreeOutput parses the output of `git ls-tree -r -t <tag>` and
returns only submodule entries (mode 160000, type commit) as
path → SHA. Exposed as a separate function for unit testability.

git ls-tree -t output format (one entry per line):

	<mode> <type> <object>\t<file>

Example:

	160000 commit abc123def456...\tvendor/spec-a
	100644 blob   789ghi012jkl...\tREADME.md

## internal/parser/git\_test.go
### CODE-parser-TestRefuseEscapingLinks-2fdd175: TestRefuseEscapingLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/git_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-refuseEscapingLinks-8647301
```

TestRefuseEscapingLinks pins the snapshot boundary: a committed link that
stays inside the extraction is allowed, one that leaves it is refused.

## internal/parser/parser.go
### CODE-parser-attrFenceInfo-2495c08: attrFenceInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: const
trace: []
```

### CODE-parser-attrFenceInfoAlt-b7a6d03: attrFenceInfoAlt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: const
trace: []
```

attrFenceInfoAlt is the opt-in fence variant: the leading `yaml` gives the
block YAML syntax highlighting in editors and on GitHub. Renderers always
emit attrFenceInfo, so the bare fence stays the master form.

### CODE-parser-IsAttrFenceInfo-83854e0: IsAttrFenceInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: function
trace: []
```

IsAttrFenceInfo reports whether a code block's info string opens a reqmd
block. It is the rule for callers that already hold a trimmed Go string (the
goldmark block's info); the per-line scans read the same two constants through
isAttrFenceInfo, which compares bytes so a heading check never allocates.

### CODE-parser-mdParser-069e9b6: mdParser
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: var
trace: []
```

mdParser is the shared goldmark parser used by parseMD. It only parses: the
content tree is built by walking the AST, so no renderer is attached.

Structural extensions are the only ones registered here — tables and task
lists must become real block nodes or their markers would be flattened into
paragraph text — plus the YAML frontmatter parser, which stores the document's
metadata on the AST. Purely presentational extensions (emoji, syntax
highlighting, alerts, diagrams) live on the exporter's renderer instead: the
body is stored as Markdown, so they apply when that Markdown is rendered.

### CODE-parser-blockParser-2f70ade: blockParser
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 82
x-reqmd.symbol-kind: var
trace: []
```

blockParser is mdParser for a body-less parse: identical block structure, but
no CommonMark inline parsers. A validation-only run reads headings, reqmd
fences and node prose verbatim, so inline nodes were only ever consumed to
spell a heading's text — and inline parsing is about a third of parse CPU and
most of its allocations. Marked-up headings are still inline-parsed, one
fragment at a time, by blockHeadingText.

The block parser list and the one paragraph transformer are parser.NewCommonMark's,
verbatim; that package exports no default list to copy from, only the
individual constructors. The transformer is kept although body text is
discarded: it replaces a pure link-reference-definition paragraph with
ast.LinkReferenceDefinition nodes, and the sibling shape it leaves is what
`isNextAttrBlock` walks. Dropping it would let the block parse answer a
structural question (is this heading a requirement?) differently from the full
parse if goldmark ever changes how definitions replace their paragraph.

### CODE-parser-fileResult-88ef0df: fileResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 109
x-reqmd.symbol-kind: type
trace: []
```

fileResult is the parse output for one .md file. Results are indexed by
(document, file) so the assembled order never depends on goroutine
completion order.

### CODE-parser-fileJob-48da0d9: fileJob
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 119
x-reqmd.symbol-kind: type
trace: []
```

fileJob is one .md file to read and parse.

### CODE-parser-Discover-cc87d2f: Discover
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 150
x-reqmd.symbol-kind: function
trace: []
```

Discover walks root recursively, locating schema.yaml files, compiles each
document's schema, and parses every document with the given options. Every
directory containing schema.yaml is a document directory; one Document is
returned per document directory. A directory named .reqmd and the registry's
schema directories are not document directories: a vendored schema is a shared
definition, never a tree of requirements.

A file that cannot be read or parsed does not abort the walk: the documents it
returns are usable (every file that parsed contributes its nodes), and the
failures come back as a ParseErrors error next to them. A schema that does not
compile is one of those failures, because its properties, its x-reqmd block and
its validation are all read from the compiled result. A caller that renders a
report records them as its parse errors and exits 2; a caller that cannot work
on a partial tree (repin, init, results loading) treats them as fatal, which is
what the plain error return gives it. The only failures returned as a bare
error are the ones that make the whole tree unreadable: an unreadable root, or
a root holding no document at all.

Discovery runs in two phases: a serial metadata walk (one schema read and
one directory listing per document directory) that builds a flat list of
file jobs, then a single runtime.NumCPU()-bounded worker pool that reads and
parses every .md file. One flat pool matters: nesting an errgroup per
document around a per-document pool around a per-file chunk pool spawned
thousands of goroutines on large trees, and the resulting scheduler and
allocator contention dominated the run.

### CODE-parser-mergeFiles-ae2153b: mergeFiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 258
x-reqmd.symbol-kind: function
trace: []
```

mergeFiles concatenates per-file parse results into one document in file
order: nodes in order, the title from the first file's h1 heading, and
frontmatter merged first-wins per key. A file that failed contributes its
failure and nothing else.

### CODE-parser-mdFiles-563cbb4: mdFiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 288
x-reqmd.symbol-kind: function
trace: []
```

mdFiles returns the .md files of a document directory, sorted by name so
the assembled tree does not depend on directory iteration order. An entry that
cannot be a regular file (a dangling link, a FIFO, a vanished entry) is not
opened at all — a read of it never ends — and comes back as the collected
ParseErrors error next to the files that are readable.

### CODE-parser-RegularMode-1385baf: RegularMode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 319
x-reqmd.symbol-kind: function
trace: []
```

RegularMode returns a directory entry's file mode, following a symbolic link
when the entry is one. Everything the parser reads is checked against it: a
FIFO or a device entry named *.md blocks its read forever (a symlink to
/dev/zero never ends), so a non-regular entry is rejected instead of read.
The entry's own type bits answer that without a stat per file — the listing is
tuned for a million requirements — and only a symlink needs one, because its
type says nothing about its target.

### CODE-parser-findDocDirs-d29d277: findDocDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 345
x-reqmd.symbol-kind: function
trace: []
```

findDocDirs walks root and collects all directories containing schema.yaml.
Directories named .reqmd and the configured schema directories are skipped:
a vendored schema is a shared definition, never a document, so a schema.yaml
inside one must not turn its directory into a document.

### CODE-parser-findDocDirsAndSkipped-64977cc: findDocDirsAndSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 354
x-reqmd.symbol-kind: function
trace: []
```

findDocDirsAndSkipped is findDocDirs that also returns the directories holding
.md files but no schema.yaml. Those are not documents — nothing in them can be
validated — but a directory the author expected to be validated must not be
skipped without a word, so `check` names them.

### CODE-parser-WalkDirs-f5926b9: WalkDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 413
x-reqmd.symbol-kind: function
trace: []
```

WalkDirs calls fn for root and every directory below it, depth first in
lexical order, following symbolic links to directories. Every directory is
visited at most once: the set of canonical paths already walked is the cycle
guard, so a link loop terminates and two links to one directory do not count
its requirements twice. fn returning filepath.SkipDir prunes the directory's
children.

A plain filepath.Walk does not descend into a symlinked directory, and for a
spec or results tree that silently hides a whole configured directory: the
tree validates as empty and exits 0. The per-file reads already follow a
symlinked document, so following the link is the consistent policy.

A directory named .reqmd is tool metadata and is never descended into, and
neither is any directory in skip (the schema registry's directories, compared
with symlinks resolved).

Both sets are keyed on canonicalDir: the registry spells its directories
absolute, so a relative root would otherwise never match the skip set (and a
relative root plus an in-tree absolute symlink would visit one directory
twice). The walked path itself stays as spelled, because it is what the caller
reports.

### CODE-parser-canonicalDir-84b9b29: canonicalDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 463
x-reqmd.symbol-kind: function
trace: []
```

canonicalDir is the one spelling every directory comparison uses: absolute
with symlinks resolved. A path that cannot be resolved falls back to its
cleaned absolute form, because the walk still has to key on something
comparable and the read that follows reports the failure.

### CODE-parser-DocDirs-ddc1502: DocDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 478
x-reqmd.symbol-kind: function
trace: []
```

DocDirs returns every directory under root that contains a schema.yaml, in
walk order, skipping the schema directories of the invocation's registry. The
resident workspace calls it to detect added and removed document directories
without re-reading file contents.

### CODE-parser-MDFiles-56667f4: MDFiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 483
x-reqmd.symbol-kind: function
trace: []
```

MDFiles returns the .md files of a document directory, sorted by name.

### CODE-parser-ParseSchema-bada390: ParseSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 486
x-reqmd.symbol-kind: function
trace: []
```

ParseSchema decodes a schema.yaml document.

### CODE-parser-LoadSchema-cb5dcb7: LoadSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 496
x-reqmd.symbol-kind: function
trace: []
```

LoadSchema reads and parses the schema.yaml file from a document directory.
It returns the raw schema map before any x-reqmd extraction.

### CODE-parser-parseParallelThreshold-93b90ab: parseParallelThreshold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 510
x-reqmd.symbol-kind: const
trace: []
```

parseParallelThreshold is the minimum file size (in bytes) for which the
root-split pre-scan + intra-file chunk parallelism is worth it. Below
this size the file is parsed serially: the pre-scan is an extra full
line scan, and a small file parses in
well under a millisecond so chunking cannot help. Cross-file parallelism
(the worker pool in Discover) still applies.

### CODE-parser-ParseOptions-5919dcb: ParseOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 513
x-reqmd.symbol-kind: type
trace: []
```

ParseOptions tunes a parse.

### CODE-parser-ParseSrc-5f2ab43: ParseSrc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 543
x-reqmd.symbol-kind: function
trace: []
```

ParseSrc parses one in-memory .md file into its content tree with the given
options. Callers that already hold the bytes (the resident workspace hashes
them to detect no-op events) avoid a second read.

### CODE-parser-stampNodeSource-5e7bd12: stampNodeSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 549
x-reqmd.symbol-kind: function
trace: []
```

stampNodeSource sets the file path on every node of an assembled tree; the
scanner leaves it to the caller, which knows the path.

### CODE-parser-parseMDFile-b89d2e0: parseMDFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 556
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-chunkResult-928de6c: chunkResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 618
x-reqmd.symbol-kind: type
trace: []
```

Compute chunk boundaries: which split indices start/end each chunk.
Chunk 0 additionally covers the file preamble [0, splits[0]) so
leading containers and prose (including the h1 title) are never
dropped.

### CODE-parser-parseMDChunk-5dc2f33: parseMDChunk
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 675
x-reqmd.symbol-kind: function
trace: []
```

parseMDChunk parses a single chunk of markdown (possibly the whole file)
using goldmark and returns the flat node stream in source order, the file
title (first h1 heading), and any YAML frontmatter. Every heading except a
level-1 document title becomes a node; prose and other blocks attach to the
most recently opened node's Body. Nodes are NOT assembled into a tree here —
callers must assemble the concatenated streams so nesting across chunk
boundaries is preserved.

### CODE-parser-assembleTree-d304ba8: assembleTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 883
x-reqmd.symbol-kind: function
trace:
  - SW-PAR-002
```

reqmd:trace SW-PAR-002
assembleTree builds the document content tree from a flat, ordered node
stream. A node's parent is the nearest preceding heading with a
shallower level; requirements additionally get ParentID pointing at the
nearest preceding requirement heading. Sections keep KindSection whether
they end up with children or not: folder-ness is derived from Children, so
adding a subsection never changes a node's kind.

### CODE-parser-popByLevel-b6b3780: popByLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 911
x-reqmd.symbol-kind: function
trace: []
```

popByLevel removes stack entries whose level is >= target, mirroring
the heading-nesting rule: a heading at level L closes everything at
level L or deeper.

### CODE-parser-reqStackEntry-c41a8b4: reqStackEntry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 920
x-reqmd.symbol-kind: type
trace: []
```

reqStackEntry tracks an open requirement at a heading level during the
root-split pre-scan.

### CODE-parser-popStackToLevel-0f8087e: popStackToLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 926
x-reqmd.symbol-kind: function
trace: []
```

popStackToLevel removes entries whose level is >= targetLevel.
Used by the root-split pre-scan to replicate requirement nesting.

### CODE-parser-findRootSplits-2059702: findRootSplits
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 952
x-reqmd.symbol-kind: function
trace: []
```

findRootSplits scans src line-by-line to find byte offsets where root-level
requirements begin. A root requirement is one where the requirement stack
is empty when the requirement heading is encountered. The scan replicates
the same stack logic as the assembly step but without building a goldmark
AST.

Only a heading at column 0 is a candidate. A chunk starts at its split, so a
split inside a fenced code block or an HTML block would make the chunk parser
read that block's content as Markdown — a `## ID: title` line inside a ```
fence then becomes a phantom requirement that `check` never sees (it does not
chunk) but `export csv` does. Both blocks are therefore tracked exactly as the
byte scanner tracks them, and a line indented by one or more columns is not a
candidate either: a column-0 heading always ends any list item or blockquote
it appears in, while an indented one may be inside one.

Returns the byte offsets of root requirement starts (including the heading
line).

If only 0 or 1 roots are found, the caller parses the whole file serially.

### CODE-parser-fenceRunLen-56b309d: fenceRunLen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1020
x-reqmd.symbol-kind: function
trace: []
```

fenceRunLen returns the length of the backtick or tilde run that opens p, which
openFence has already accepted.

### CODE-parser-nextLine-3ad066b: nextLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1031
x-reqmd.symbol-kind: function
trace: []
```

nextLine returns the line at byte offset pos (without the trailing \n)
and whether there was a newline. The returned slice references src —
no allocation.

### CODE-parser-isNextAttrBlock-2901c53: isNextAttrBlock
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1045
x-reqmd.symbol-kind: function
trace: []
```

isNextAttrBlock reports whether n's next sibling opens a reqmd block. Blank
lines between a heading and its fence produce no AST nodes, so sibling
adjacency is the same rule attrFenceAfter scans for; the info-string test is
the one predicate both paths share. The sibling walk stays because a heading's
byte extent does not include a setext underline, so an offset-based check
would misread a setext requirement's fence.

### CODE-parser-splitHeadingID-bf6d963: splitHeadingID
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - REQ-001
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1060
x-reqmd.symbol-kind: function
trace: []
```

splitHeadingID splits a heading like "REQ-001: This is a title"
into ("REQ-001", "This is a title"). If there's no colon+space,
returns (heading, "").

### CODE-parser-headingInlineMarkup-5dee943: headingInlineMarkup
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1073
x-reqmd.symbol-kind: const
trace: []
```

--- text extraction helpers ---
headingInlineMarkup holds the bytes inline parsing would consume in a heading:
emphasis, link and code-span markers, raw HTML, escapes and entities. A heading
carrying any of them cannot be read from its raw source, because inline parsing
drops the markers, resolves the escapes and decodes the entities.

### CODE-parser-blockHeadingText-d69cc9a: blockHeadingText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1082
x-reqmd.symbol-kind: function
trace: []
```

blockHeadingText returns the text collectInlineText returns for h, without
inline parsing the file: the block-only parser leaves the heading's source
unparsed, so a plain heading's text is that source, one line at a time.

Heading text is load-bearing (`ls`, `stats`, `export json`, the `title`
filter variable), so a marked-up heading is inline-parsed as its own fragment
through mdParser instead of being read raw.

### CODE-parser-inlineHeadingText-34a2d56: inlineHeadingText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1109
x-reqmd.symbol-kind: function
trace: []
```

inlineHeadingText inline-parses a heading's raw text on its own: re-parsing the
whole file for a few marked-up headings would give the saving back. The
fragment is wrapped back into a heading of the same *kind* so no block parser
can claim it — a fragment starting with `<div>` would be an HTML block, `- ` a
list item — and collectInlineText then reads the wrapper's text, which is the
same inline parse the real heading got.

The kind matters: an ATX wrapper would strip a trailing ` #` closing sequence
that a Setext heading keeps as text, so a Setext heading must be underlined,
not prefixed with `#`s. A multi-line Setext heading needs a wrapper that no
other block parser can claim *any* of its lines, which is why it is parsed by
headingFragmentParser: in mdParser a continuation line starting `- `, `#` or
`<div>` would start its own block and the heading's text would come out
different from the full parse's.

### CODE-parser-headingFragmentParser-bd38ed9: headingFragmentParser
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1150
x-reqmd.symbol-kind: var
trace: []
```

headingFragmentParser reads a setext heading's text from a fragment that
repeats its lines and underlines them. Only the paragraph and setext parsers
are installed, so no line of the fragment can start a block of its own (a
list, a heading, an HTML block) and the inline text is the one the real
heading got. Inline parsers are CommonMark's, so markup is read identically.

### CODE-parser-collectInlineText-88fd5e8: collectInlineText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1165
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-codeInfo-ca47cb5: codeInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1187
x-reqmd.symbol-kind: function
trace: []
```

codeInfo returns the fenced block's full info string ("go title=\"x\""), not
just its language token: the body keeps its Markdown, so anything after the
language must survive the round-trip.

### CODE-parser-appendBodyBlock-1bd723d: appendBodyBlock
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1195
x-reqmd.symbol-kind: function
trace: []
```

appendBodyBlock appends a block to the open node's body, separated from any
preceding prose by a blank line. Without that separator a fenced code block or
a thematic break glues onto the paragraph above it, and the fence stops being
a fence once the body Markdown is rendered again.

### CODE-parser-renderFence-4f29349: renderFence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1207
x-reqmd.symbol-kind: function
trace: []
```

renderFence re-emits a code block as a fenced block, so the stored body keeps
the delimiters the exporter needs to render it again.

### CODE-parser-paragraphText-2c38d4d: paragraphText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1221
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser-renderBlock-1867761: renderBlock
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1239
x-reqmd.symbol-kind: function
trace: []
```

renderBlock returns the source markdown of a block that has no dedicated
case: lists, tables, blockquotes, and raw HTML. The body of a node is
markdown, so the block's original source is the faithful representation —
concatenating the line segments instead would drop the list markers and the
line breaks between items, turning a list into one run-on paragraph.

### CODE-parser-crlfSweep-b81260d: crlfSweep
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser.go
x-reqmd.source-line: 1278
x-reqmd.symbol-kind: function
trace: []
```

crlfSweep removes the carriage returns of a CRLF source file. A body is
Markdown that is rendered again, and a stray \r inside a fence, list or table
leaks into the exported CSV cells and HTML text.

## internal/parser/parser\_test.go
### CODE-parser-parseMD-626e5e6: parseMD
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: function
trace: []
```

parseMD parses one .md file with chunking enabled and returns the assembled
content tree roots, the file title (the first h1 heading, when present), and
any YAML frontmatter as a map. It is the test-facing spelling of parseMDFile,
which Discover calls with the options it derives from the file count.

### CODE-parser-parseReqTree-07a3a65: parseReqTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: function
trace: []
```

parseReqTree is a test helper: parses src and returns the assembled
content tree roots.

### CODE-parser-reqsOf-4fb7484: reqsOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 33
x-reqmd.symbol-kind: function
trace: []
```

reqsOf returns the flat requirement list of an assembled tree.

### CODE-parser-TestParseMD\_Full-9d1bcca: TestParseMD\_Full
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_Full verifies a normal requirement with heading, reqmd block,
prose body, and *Rationale: line.

### CODE-parser-TestParseMD\_NoRationale-a066ea1: TestParseMD\_NoRationale
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 69
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_NoRationale verifies that a requirement without *Rationale:*
has an empty Rational field.

### CODE-parser-TestParseMD\_MultipleRequirements-af22eff: TestParseMD\_MultipleRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 82
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_MultipleRequirements verifies that multiple requirements
in one document are each parsed correctly.

### CODE-parser-TestParseMD\_HeadingWithoutAttrIsInfo-c482966: TestParseMD\_HeadingWithoutAttrIsInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_HeadingWithoutAttrIsInfo verifies that a heading without an
reqmd block produces an info item instead of a requirement.

### CODE-parser-TestParseMD\_YAMLReqmdFence-0e4813a: TestParseMD\_YAMLReqmdFence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 129
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_YAMLReqmdFence verifies that the opt-in ```yaml reqmd variant
opens a reqmd block just like the bare fence, and that a plain ```yaml fence
stays body content.

### CODE-parser-TestParseMD\_BadYAML-b6e68d1: TestParseMD\_BadYAML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 151
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_BadYAML verifies that invalid YAML inside an ```reqmd``` block
returns an error.

### CODE-parser-TestParseMD\_NonAttrCodeBlock-81dc505: TestParseMD\_NonAttrCodeBlock
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 164
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_NonAttrCodeBlock verifies that a fenced code block with a
non-attr info string (e.g. ```json) inside a requirement body is preserved.

### CODE-parser-TestParseMD\_EmptyFile-1ed701a: TestParseMD\_EmptyFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 180
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_EmptyFile verifies that parsing an empty source returns
no nodes and no error.

### CODE-parser-TestParseMD\_ThematicBreak-858144f: TestParseMD\_ThematicBreak
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 192
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_ThematicBreak verifies that thematic breaks (---) inside
a requirement body are preserved and don't disrupt body accumulation.

### CODE-parser-TestParseMD\_ArrayAttr-3b2533f: TestParseMD\_ArrayAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 206
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_ArrayAttr verifies that an attribute with a YAML array value
is parsed into []interface{} with the correct elements.

### CODE-parser-TestParseMD\_SubReqUnderParent-8cbf9e9: TestParseMD\_SubReqUnderParent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 229
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_SubReqUnderParent verifies that a ### heading with a reqmd block
immediately following a ## heading creates a sub-requirement with ParentID set.

### CODE-parser-TestParseMD\_MultipleSubReqs-1879aa2: TestParseMD\_MultipleSubReqs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 260
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_MultipleSubReqs verifies that multiple ### sub-requirements
under the same ## parent all get the correct ParentID.

### CODE-parser-TestParseMD\_SubReqDynamicLevel-0a560b0: TestParseMD\_SubReqDynamicLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 279
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_SubReqDynamicLevel verifies that a ### heading with reqmd block
as the FIRST requirement is a top-level requirement, not an orphan child.

### CODE-parser-TestParseMD\_SubHeadingBecomesInfo-345b983: TestParseMD\_SubHeadingBecomesInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 295
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_SubHeadingBecomesInfo verifies that a ### heading without an
reqmd block under a requirement becomes an info item child, not body text.

### CODE-parser-TestParseMD\_DynamicReqLevel-7f422c2: TestParseMD\_DynamicReqLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 326
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_DynamicReqLevel verifies that requirements chain by heading
level when the content tree starts at level 2 (h1 is reserved for the
document title).

### CODE-parser-TestParseMD\_H1IsDocumentTitle-9cbe059: TestParseMD\_H1IsDocumentTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 350
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_H1IsDocumentTitle verifies that a level-1 heading is treated
as the document title: an h1 with a reqmd block is rejected (requirements
must be level 2+), and a plain h1 is captured as the title and never
becomes a content node.

### CODE-parser-TestParseMD\_SecondH1Rejected-1c7406e: TestParseMD\_SecondH1Rejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 384
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_SecondH1Rejected verifies that a second level-1 heading is a
parse error. Before this rule the heading text was silently dropped: only
the first h1 became the title, and the second one's prose was re-attached
to a fresh headingless node.

### CODE-parser-TestParseMD\_Title-adb89a7: TestParseMD\_Title
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 402
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_Title verifies that a heading with "ID: Title" format
splits the ID and Title correctly.

### CODE-parser-TestParseMD\_NoTitle-57898c2: TestParseMD\_NoTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 417
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_NoTitle verifies that a heading without ": " has empty Title.

### CODE-parser-TestParseMD\_TitleWithColonInTitle-a90e081: TestParseMD\_TitleWithColonInTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 433
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_TitleWithColonInTitle verifies that only the first ": " splits
(IDs can't contain colons per the ID pattern, but titles may).

### CODE-parser-TestParseMD\_ContainerHoldsRequirements-c119338: TestParseMD\_ContainerHoldsRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 450
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_ContainerHoldsRequirements verifies that a container heading
(no reqmd block) becomes a KindSection node that holds the requirements
nested under it, which stay top-level (no requirement parent).

### CODE-parser-TestParseMD\_UserExample1-4fe01b9: TestParseMD\_UserExample1
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 484
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_UserExample1 reproduces the scenario the user described:
a container at the same level breaks the requirement chain; requirements
nest under containers and stay top-level.

### CODE-parser-TestParseMD\_DeepNesting-264a679: TestParseMD\_DeepNesting
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 528
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_DeepNesting verifies requirements at arbitrary depth
(3+ levels) chain correctly when no containers intervene.

### CODE-parser-TestParseMD\_ContainerDoesNotBreakDeeperChain-8ed979f: TestParseMD\_ContainerDoesNotBreakDeeperChain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 548
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_ContainerDoesNotBreakDeeperChain verifies that a container
heading deeper than the current requirement does NOT break the chain:
requirements after it still link to the nearest shallower requirement.

### CODE-parser-TestParseMD\_LevelGapNoContainer-efe3d45: TestParseMD\_LevelGapNoContainer
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 594
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_LevelGapNoContainer verifies that a heading gap without a
container still links children to the nearest shallower requirement.

### CODE-parser-TestParseMD\_SiblingContainersBreakChain-c8e8243: TestParseMD\_SiblingContainersBreakChain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 610
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_SiblingContainersBreakChain verifies that multiple containers
at successive levels produce only top-level requirements.

### CODE-parser-TestParseMD\_Preamble-342cd93: TestParseMD\_Preamble
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 627
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_Preamble verifies that leading prose before the first heading
is captured as an info node and not dropped, and that an h1 title does not
become a wrapping container.

### CODE-parser-TestParseMD\_RequirementlessFile-04022cd: TestParseMD\_RequirementlessFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 664
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_RequirementlessFile verifies that a file with no requirement
headings at all is captured entirely as info nodes, with the h1 title kept
out of the content tree.

### CODE-parser-TestParseMD\_ChunkedPreamble-5ad1399: TestParseMD\_ChunkedPreamble
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 691
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_ChunkedPreamble verifies that the parallel chunked path
(multiple root requirements) still captures the file preamble and title.

### CODE-parser-TestParseMD\_LevelGapUnderContainer-8b98274: TestParseMD\_LevelGapUnderContainer
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 718
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_LevelGapUnderContainer verifies that a requirement inside a
container under another requirement gets the right ParentID (nearest
shallower requirement) and container nesting.

### CODE-parser-TestParseLsTreeOutput\_Empty-77f5401: TestParseLsTreeOutput\_Empty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 732
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-parseLsTreeOutput-ac82723
```

### CODE-parser-TestParseLsTreeOutput\_NoSubmodules-4532e94: TestParseLsTreeOutput\_NoSubmodules
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 739
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-parseLsTreeOutput-ac82723
```

### CODE-parser-TestParseLsTreeOutput\_OneSubmodule-b8eea82: TestParseLsTreeOutput\_OneSubmodule
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 748
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-parseLsTreeOutput-ac82723
```

### CODE-parser-TestParseLsTreeOutput\_MultipleSubmodules-1076783: TestParseLsTreeOutput\_MultipleSubmodules
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 761
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-parseLsTreeOutput-ac82723
```

### CODE-parser-TestParseLsTreeOutput\_Malformed-52b1abd: TestParseLsTreeOutput\_Malformed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 781
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-parseLsTreeOutput-ac82723
```

### CODE-parser-bigDoc-6733460: bigDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 802
x-reqmd.symbol-kind: function
trace: []
```

bigDoc builds a document large enough to take the chunked parse path: a
title, preamble prose, a root container holding requirements, then many root
requirements. Its size matters — parseMD only splits above
parseParallelThreshold.

### CODE-parser-nodeSummary-15b10d4: nodeSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 825
x-reqmd.symbol-kind: function
trace: []
```

nodeSummary renders a tree into a comparable string so the chunked result can
be compared with the serial one without walking structs field by field.

### CODE-parser-TestParseMD\_ChunkedMatchesSerial-40309b2: TestParseMD\_ChunkedMatchesSerial
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 837
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_ChunkedMatchesSerial is the invariant behind the parallel path:
batching roots into chunks must produce exactly the tree the single-pass
parser produces, including the preamble (chunk 0 covers [0, first root)).

### CODE-parser-bigDocWithBlockedHeadings-9731a77: bigDocWithBlockedHeadings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 868
x-reqmd.symbol-kind: function
trace: []
```

bigDocWithBlockedHeadings is bigDoc plus content that looks structural but is
not: a fenced code block and an HTML block each holding a `## ID` line and a
reqmd fence, and a list item holding an indented requirement heading. None of
them is a top-level heading, so none may become a requirement — and, because a
chunk starting at one would parse its block as Markdown, none may become a
chunk boundary either.

### CODE-parser-TestParseStripsBOM-602173a: TestParseStripsBOM
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 899
x-reqmd.symbol-kind: function
trace: []
```

TestParseStripsBOM pins that a leading byte order mark is not content: the h1
stays the document title (a BOM before it made the line prose, so the document
silently lost its title) and every parse mode produces the tree of the same
file without one.

### CODE-parser-TestAttrBlockRanges\_IndexOriginalBytesWithBOM-be11879: TestAttrBlockRanges\_IndexOriginalBytesWithBOM
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 924
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-AttrBlockRanges-32081d6
```

TestAttrBlockRanges_IndexOriginalBytesWithBOM pins that the BOM strip stays
out of AttrBlockRanges: a source rewrite indexes the caller's original bytes,
so a range must still slice the raw file.

### CODE-parser-TestFindRootSplits\_SkipsBlockContent-fea721f: TestFindRootSplits\_SkipsBlockContent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 940
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-findRootSplits-2059702
```

TestFindRootSplits_SkipsBlockContent pins that a chunk boundary is a real
top-level heading line: never a line inside a fence or an HTML block (the
chunk parser would read that block's content as Markdown) and never an
indented one (which may sit inside a list item or a blockquote).

### CODE-parser-TestParseMD\_ChunkedKeepsPreambleAndBoundaries-20ab508: TestParseMD\_ChunkedKeepsPreambleAndBoundaries
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 957
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_ChunkedKeepsPreambleAndBoundaries checks the two properties the
chunking exists for: leading prose and the container it opens must not be
dropped, and no requirement may be lost or duplicated at a chunk boundary.

### CODE-parser-TestParseMD\_WrappedParagraphKeepsLineBreaks-9fdd92a: TestParseMD\_WrappedParagraphKeepsLineBreaks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1002
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_WrappedParagraphKeepsLineBreaks pins that a source-wrapped
paragraph keeps its line breaks in the stored body. Dropping them glued the
last word of one line onto the first word of the next in the HTML export.

### CODE-parser-TestParseMD\_ListBodyPreserved-976e285: TestParseMD\_ListBodyPreserved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1023
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_ListBodyPreserved pins the body-capture contract for blocks that
have no dedicated case: a list in a requirement body must keep its markers and
its line breaks, and must be separated from the prose above it. Concatenating
the AST line segments dropped both, which turned every bullet list into one
run-on paragraph in the HTML export.

### CODE-parser-TestParseMD\_TableBodyPreserved-bad15b3: TestParseMD\_TableBodyPreserved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1042
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_TableBodyPreserved covers the other block that used to be
flattened: a GFM table must survive as markdown, rows intact.

### CODE-parser-TestParseMD\_MermaidFencePreserved-73e98f9: TestParseMD\_MermaidFencePreserved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1061
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_MermaidFencePreserved verifies that a mermaid block survives the
parser with its delimiters intact. Without them the exporter cannot turn it
into a diagram and renders the diagram source as prose.

### CODE-parser-TestParseMD\_FrontmatterParsed-5dd7032: TestParseMD\_FrontmatterParsed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1078
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_FrontmatterParsed verifies that a leading YAML frontmatter block
is parsed into the document's metadata and contributes no content: no node,
no body prose.

### CODE-parser-TestDiscover\_FrontmatterFirstFileWins-0e1b919: TestDiscover\_FrontmatterFirstFileWins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1106
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-Discover-cc87d2f
```

TestDiscover_FrontmatterFirstFileWins pins the merge rule across the files
of one document directory: the pool parses files concurrently, but the
assembly step keeps file order, so the first file's value wins.

### CODE-parser-TestDiscover\_MalformedXReqmdIsAnError-a68fc6f: TestDiscover\_MalformedXReqmdIsAnError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1138
x-reqmd.symbol-kind: function
trace:
  - CODE-parser-Discover-cc87d2f
```

TestDiscover_MalformedXReqmdIsAnError pins the user-visible half of the
single x-reqmd reader: a malformed block used to be dropped silently, so
export/ls/stats exported the tree without the block's metadata. Discovery
must fail instead, naming the schema file and the offending field.

### CODE-parser-TestParseMD\_ChunkedFrontmatter-46e1b7d: TestParseMD\_ChunkedFrontmatter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1161
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_ChunkedFrontmatter covers the same rule on the parallel path:
chunk 0 carries the file preamble, so it is the chunk that yields the
metadata, and the block must not reach any node's body.

### CODE-parser-TestParseMD\_FrontmatterUnterminatedIsError-c4c6945: TestParseMD\_FrontmatterUnterminatedIsError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1187
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_FrontmatterUnterminatedIsError pins the one failure shape where
content would otherwise vanish without a diagnostic: a file whose first line
opens a metadata block that is never closed. The extension accepts any run of
dashes as a separator, so the guard has to as well.

### CODE-parser-TestParseMD\_IndentedCodeBlockBecomesFence-d343855: TestParseMD\_IndentedCodeBlockBecomesFence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1208
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_IndentedCodeBlockBecomesFence verifies the v2 code-block merge:
an indented block is re-emitted as a fence so the body keeps code semantics
instead of losing its indentation markers.

### CODE-parser-TestParseMD\_FenceInfoPreserved-a762138: TestParseMD\_FenceInfoPreserved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1223
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_FenceInfoPreserved verifies that everything after the language in
a fence's info string survives the body round-trip, not just the language.

### CODE-parser-TestParseMD\_ChunkedFrontmatterSeparatorRule-db428aa: TestParseMD\_ChunkedFrontmatterSeparatorRule
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1240
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_ChunkedFrontmatterSeparatorRule keeps the split scan and the
extension in agreement: the extension opens a metadata block on any run of
dashes, so the scan must skip the same block. A heading-looking line inside
the block would otherwise be taken for the document title.

### CODE-parser-TestParseMD\_H1AsSection-801993b: TestParseMD\_H1AsSection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/parser_test.go
x-reqmd.source-line: 1266
x-reqmd.symbol-kind: function
trace: []
```

TestParseMD_H1AsSection covers the multi-file document mode: a later file's
h1 stays a level-1 section so its title survives and its prose attaches to it,
while both level-1 rejections still hold and the file contributes no title.

## internal/parser/project.go
### CODE-parser-FileProjection-09a4703: FileProjection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/project.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: type
trace: []
```

FileProjection is the per-file input of a fact projection: everything the
projection reads that does not come from the file itself.

### CODE-parser-Projection-0feb12d: Projection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/project.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: type
trace: []
```

Projection is one file's projected fact form.

### CODE-parser-ProjectFile-115ed83: ProjectFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/project.go
x-reqmd.source-line: 46
x-reqmd.symbol-kind: function
trace: []
```

ProjectFile parses one file and reduces it to its fact form: each
requirement's schema validation and --filter match happen here, while its
attribute map is still alive, and the tree is released on return.

It is the one file→facts projection in the pipeline. `check` streams it and
the resident workspace projects each file with it, so the two can differ only
in where the bytes come from and where the result is stored.

## internal/parser/rules\_test.go
### CODE-parser-TestStructuralRuleParity-fd7b2f4: TestStructuralRuleParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/rules_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: function
trace: []
```

TestStructuralRuleParity pins the three structural rules the parser reads on
both of its paths — the byte scanner (fastscan.go) and the goldmark parse
(parser.go): ATX headings, reqmd fence adjacency and the frontmatter
delimiters. Each rule has exactly one implementation, and this table is the
pin: a reintroduced second copy shows up here as a disagreement instead of as
a silent change in `check` output.

### CODE-parser-firstNonSpace-589cfb9: firstNonSpace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/rules_test.go
x-reqmd.source-line: 189
x-reqmd.symbol-kind: function
trace: []
```

firstNonSpace returns the offset of s's first byte that is not a space.

