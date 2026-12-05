# Package: extract

<!-- reqmd: generated -->

## reqmd-code/internal/extract/emit.go
### CODE-extract-emitter-5c3d6a2: emitter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/emit.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: type
trace: []
```

emitter carries the per-package state document emission needs. It collects
the failures and warnings of the run instead of printing them: Run decides
what a hard error is, the CLI prints.

#### CODE-extract-documents-d071914: documents
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/emit.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: method
trace: []
```

documents returns the root document followed by one document per package,
in the given order.

#### CODE-extract-packageDoc-a6126b4: packageDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/emit.go
x-reqmd.source-line: 55
x-reqmd.symbol-kind: method
trace: []
```

packageDoc builds one package's document, one section per source file.

#### CODE-extract-item-bfce0e9: item
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/emit.go
x-reqmd.source-line: 119
x-reqmd.symbol-kind: method
trace: []
```

item builds one requirement item for a symbol: provenance attributes, the
trace directives it resolves to (linking failures are collected), its doc
comment as child sections.

#### CODE-extract-relPath-24d3232: relPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/emit.go
x-reqmd.source-line: 247
x-reqmd.symbol-kind: method
trace: []
```

relPath renders a source file relative to the scanned root, so a per-file
section title is "parser.go" rather than an absolute build path. A file
outside the root keeps its full path.

### CODE-extract-newEmitter-ee442b0: newEmitter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/emit.go
x-reqmd.source-line: 28
x-reqmd.symbol-kind: function
trace: []
```

newEmitter prepares emission over the deduplicated per-package symbols.

### CODE-extract-withXReqmd-7759d0d: withXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/emit.go
x-reqmd.source-line: 193
x-reqmd.symbol-kind: function
trace: []
```

withXReqmd returns a copy of doc whose x-reqmd block can be mutated without
affecting the other documents built from the same template.

### CODE-extract-nestMethods-7f832e8: nestMethods
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/emit.go
x-reqmd.source-line: 210
x-reqmd.symbol-kind: function
trace: []
```

nestMethods attaches collected methods to their type, preserving source order.
A method whose type lives in another file stays at its own file's level: the
file section is the authoritative grouping.

### CODE-extract-docSections-11cfb92: docSections
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/emit.go
x-reqmd.source-line: 262
x-reqmd.symbol-kind: function
trace: []
```

docSections turns a doc comment into section items: the prose before the
first heading becomes an untitled section (rendered as a plain prose block),
and every heading becomes a child section carrying the prose beneath it.
Headings are consumed here so no body ever contains one — the renderer's
contract is that structure lives in items, never in prose. Fenced code
blocks are skipped so a commented-out "#include" or a Markdown example is not
mistaken for a heading.

### CODE-extract-atxHeading-bce706f: atxHeading
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/emit.go
x-reqmd.source-line: 321
x-reqmd.symbol-kind: function
trace: []
```

atxHeading parses "## Title" into its level and text.

### CODE-extract-isRuleLine-bac6b00: isRuleLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/emit.go
x-reqmd.source-line: 334
x-reqmd.symbol-kind: function
trace: []
```

isRuleLine reports whether a line is a decorative rule: three or more of the
same Markdown rule character, nothing else.

## reqmd-code/internal/extract/resolve.go
### CODE-extract-packagedSymbol-748d71c: packagedSymbol
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: type
trace: []
```

packagedSymbol is a symbol that survived per-package deduplication, with
its stable native ID.

### CODE-extract-traceRefError-d076634: traceRefError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: type
trace: []
```

traceRefError is one explicit `reqmd:trace` failure, addressed to the
declaring symbol.

### CODE-extract-formatTraceRefErrors-8318a8a: formatTraceRefErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: function
trace: []
```

formatTraceRefErrors renders the batched failures deterministically.

### CODE-extract-sortSymbols-276b525: sortSymbols
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 56
x-reqmd.symbol-kind: function
trace: []
```

sortSymbols orders a package's symbols deterministically: by file, then
start line, then name. Methods therefore follow their parent type.

### CODE-extract-nativeID-d3afa92: nativeID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: function
trace: []
```

nativeID returns a symbol's native key inside its package and its stable
item key. The item key is `<refSegment(Name)>-<hash(pkg, key)>`: line-free,
so edits above the symbol do not churn IDs, and ASCII-only, so every ref
derived from it matches reqmd's trace-ref grammar.

### CODE-extract-nativeKey-0f65fe6: nativeKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 80
x-reqmd.symbol-kind: function
trace: []
```

nativeKey is a symbol's disambiguation key inside its package. Methods are
keyed "Receiver.Name" so a method and a same-named top-level function don't
collapse into one requirement ID; everything else is keyed by name.

### CODE-extract-symbolTarget-35a5b09: symbolTarget
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: type
trace: []
```

symbolTarget is a resolved explicit reference.

### CODE-extract-symbolIndex-5383b5c: symbolIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: type
trace: []
```

symbolIndex indexes deduplicated symbols by package and by the exact name
a `reqmd:trace` target can use: the bare name for non-methods, and
"Type.Name" for methods.

#### CODE-extract-resolve-3de5c4c: resolve
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 121
x-reqmd.symbol-kind: method
trace: []
```

resolve matches an explicit symbol trace exactly: case-sensitive, no prefix
matching. `pkg/Name` and `pkg/Type.Name` search only that package; an
unqualified reference tries the same package, the base package of a test
package (`foo_test` -> `foo`, `test_foo` -> `foo`), then a globally unique
match. On ambiguity it returns the candidate names.

### CODE-extract-newSymbolIndex-c3fd7c6: newSymbolIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 100
x-reqmd.symbol-kind: function
trace: []
```

### CODE-extract-basePackage-4a4beef: basePackage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 181
x-reqmd.symbol-kind: function
trace: []
```

basePackage returns the non-test package a test package belongs to, or ""
when the name is not a test package.

### CODE-extract-conventionTarget-d1f124e: conventionTarget
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 192
x-reqmd.symbol-kind: type
trace: []
```

conventionTarget is a symbol a test name may refer to by convention.

### CODE-extract-buildConventionPool-65d7699: buildConventionPool
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: function
trace: []
```

buildConventionPool collects the symbols convention matching may link to:
production functions, methods, and types. Constants, variables, and tests
(including symbols in test files and inline `#[test]` items) are excluded so
a test can never link to another test or to a constant.

### CODE-extract-hasExplicitDirective-9446865: hasExplicitDirective
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 238
x-reqmd.symbol-kind: function
trace: []
```

hasExplicitDirective reports whether an item already carries an explicit
trace directive. Convention linking only fills the gap when nothing was
written by hand.

### CODE-extract-conventionLink-c7108cf: conventionLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 245
x-reqmd.symbol-kind: function
trace: []
```

conventionLink resolves a test symbol to the production symbol its name
refers to. Lookup is scoped to the same package, then the base package of a
test package — never globally, so unrelated packages cannot produce a link.

### CODE-extract-testStem-9bdb731: testStem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 276
x-reqmd.symbol-kind: function
trace: []
```

testStem returns the part of a test name that names its target, and whether
the language uses CamelCase (`TestParse`) or snake_case (`test_parse`).
Symbol kinds other than functions/methods never yield a stem.

### CODE-extract-matchConvention-ea331ca: matchConvention
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 300
x-reqmd.symbol-kind: function
trace: []
```

matchConvention finds the longest candidate key that the test stem starts
with at a valid boundary. A tie across distinct targets is ambiguous and
returns the candidate names.

### CODE-extract-boundaryOK-e27f37c: boundaryOK
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 356
x-reqmd.symbol-kind: function
trace: []
```

boundaryOK reports whether the text after a matched candidate is a valid
word boundary: end of name or an underscore for both styles, and a
CamelCase boundary for CamelCase names.

### CODE-extract-isUpperByte-1c7616a: isUpperByte
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 376
x-reqmd.symbol-kind: function
trace: []
```

### CODE-extract-isLowerByte-c6faaf3: isLowerByte
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve.go
x-reqmd.source-line: 377
x-reqmd.symbol-kind: function
trace: []
```

## reqmd-code/internal/extract/resolve\_test.go
### CODE-extract-TestDocSections-df7e0a6: TestDocSections
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve_test.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace:
  - CODE-extract-docSections-11cfb92
```

TestDocSections covers moving doc comments out of requirement bodies: the
intro becomes an untitled section, every heading becomes a section, and a
heading inside a fenced block is left alone as prose.

### CODE-extract-TestDocSections\_GodocSeparator-644c890: TestDocSections\_GodocSeparator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve_test.go
x-reqmd.source-line: 51
x-reqmd.symbol-kind: function
trace:
  - CODE-extract-docSections-11cfb92
```

TestDocSections_GodocSeparator guards against a decorative rule becoming a
setext heading: "-----" under a text line renders as an h2, which would turn
a Godoc separator into a section that swallows the symbols after it.

### CODE-extract-TestFormatTraceRefErrors-815e356: TestFormatTraceRefErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/resolve_test.go
x-reqmd.source-line: 76
x-reqmd.symbol-kind: function
trace:
  - CODE-extract-formatTraceRefErrors-8318a8a
```

TestFormatTraceRefErrors pins deterministic sort order and the cap.

## reqmd-code/internal/extract/run.go
### CODE-extract-EnvError-f2fa08b: EnvError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/run.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: type
trace: []
```

EnvError reports a failure that is not a verdict about the data: the source
tree could not be read, the invocation named a language that does not exist
or could not be understood, or the bundle could not be written. main maps it
to exit code 2, so a caller can tell "your source is unreadable" (2) apart
from "your trace directives are wrong" (1).

#### CODE-extract-Error-f0ac621: Error
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/run.go
x-reqmd.source-line: 33
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-extract-Unwrap-949924e: Unwrap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/run.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-extract-ExitCode-018c7a4: ExitCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/run.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: method
trace: []
```

### CODE-extract-Options-75e137a: Options
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/run.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: type
trace: []
```

Options is one extraction run's configuration. It mirrors the CLI flags.

### CODE-extract-Report-8bef766: Report
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/run.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: type
trace: []
```

Report summarises a run for the caller's summary line. Run prints nothing,
so every diagnostic that is not fatal is collected here in emission order.

### CODE-extract-Run-2d0e201: Run
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/run.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: function
trace: []
```

Run walks Options.Dir and returns the exchange bundle for its symbols. An
unresolvable or malformed `reqmd:trace` marker is a hard error: the caller
must not emit a partial bundle from it.

### CODE-extract-job-9b6ca07: job
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/run.go
x-reqmd.source-line: 98
x-reqmd.symbol-kind: type
trace: []
```

Walk the source tree. We collect (file, plugin) pairs first, then
parse in a second pass; this decouples filesystem I/O from tree-
sitter parsing and keeps the loop body small.

### CODE-extract-parseResult-875254a: parseResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/run.go
x-reqmd.source-line: 149
x-reqmd.symbol-kind: type
trace: []
```

Parse every file in parallel, one result slot per job: no channel to
drain and no nil sentinel — a failed job just carries its error. Per-file
failures are non-fatal so one bad file doesn't lose the rest of the run.

Jobs are pre-sorted by path, and symbols are bucketed by package and
re-sorted by (file, line) below, so worker completion order never reaches
the output.

## reqmd-code/internal/extract/trace.go
### CODE-extract-idShapeRe-3269de7: idShapeRe
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-PAR-001
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/trace.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: var
trace: []
```

idShapeRe separates requirement IDs from symbol references. It is
deliberately looser than the schema's trace pattern, because an
ID-shaped token must reach `reqmd check` as a ref (where the canonical
pattern is enforced) instead of being mistaken for a missing symbol:

   - authored IDs: an uppercase first segment, at least one hyphen, and
     uppercase/digit segments (SW-PAR-001, REQ-MATH-ADD, REQ-1,
     system/REQ-1~2). The numeric-tail check lives in the schema, not here.
   - generated source-proxy IDs: prefix, package, symbol, and a lowercase
     7-hex hash (IMP-clang-Parse-479c6b0). At least two middle segments are
     required so a typo such as SW-imp-0000001 does not pass as generated.

A token matching either branch is passed through as an Item.Ref and
validated by `reqmd check`; everything else is a symbol reference resolved
by reqmd-code.

### CODE-extract-traceRe-dbdc760: traceRe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/trace.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: var
trace: []
```

traceRe matches an explicit `reqmd:trace` directive line. One target per
line is canonical; a comma-separated list on one line is also accepted.

At most one leading space is tolerated: doc-comment code examples are
indented by a tab or four spaces, and must not become real traces.

### CODE-extract-heuristicRe-7aede6d: heuristicRe
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - REQ-AUTH-001
  - SYS-LOG-002
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/trace.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: var
trace: []
```

heuristicRe matches bare requirement IDs in free-form text. Used only
when the CLI flag --heuristic-traces is set. Requires at least 3 digits
in the trailing number to avoid false positives like UTF-8, HTTP-2.

Pattern: one uppercase-letter run, then 1+ "-<uppercase/digits>" segments,
then a "-<digits>" segment with 3+ digits, optionally followed by a
"~<digits>" version pin. This matches the multi-segment shape of real
requirement IDs (e.g. REQ-AUTH-001, SYS-LOG-002) without swallowing
short-numbered prose tokens like UTF-8 or HTTP-2.

### CODE-extract-traceRefs-8eb4b73: traceRefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/trace.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: type
trace: []
```

traceRefs is the classified result of scanning one item's doc text.

### CODE-extract-extractTraces-723c7a7: extractTraces
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/trace.go
x-reqmd.source-line: 73
x-reqmd.symbol-kind: function
trace: []
```

extractTraces classifies the `reqmd:trace` directives in the given source
text. The text is expected to be the BindDoc-cleaned comment/docstring of
a symbol, but the function is language-agnostic.

Returned slices are stable, deduplicated, and preserve first-seen order.
A token found as a requirement ID never appears in symbolRefs, and a
heuristic match never repeats an explicit requirement ID.

useHeuristic enables the broader bare-ID scan (driven by the CLI flag
`--heuristic-traces`).

## reqmd-code/internal/extract/trace\_test.go
### CODE-extract-TestExtractTraces-51a8f43: TestExtractTraces
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/extract/trace_test.go
x-reqmd.source-line: 8
x-reqmd.symbol-kind: function
trace:
  - CODE-extract-extractTraces-723c7a7
```

