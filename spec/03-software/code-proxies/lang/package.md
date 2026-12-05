# Package: lang

<!-- reqmd: generated -->

## reqmd-code/internal/lang/bench\_parse\_test.go
### CODE-lang-benchSource-8b917de: benchSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/bench_parse_test.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: function
trace: []
```

benchSource builds a Python file of n plain module-level functions: the
generic per-symbol path, with no classes, decorators or methods.

### CODE-lang-BenchmarkParsePython-18a447b: BenchmarkParsePython
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/bench_parse_test.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: function
trace: []
```

## reqmd-code/internal/lang/c.go
### CODE-lang-specC-8cec861: specC
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/c.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: var
trace: []
```

specC is C. A typedef `typedef struct Foo { ... } Foo;` matches both the
inner specifier and the outer type_definition, so the type rule rejects any
specifier nested in a typedef; function-local types and variables are
rejected through their enclosing function.

## reqmd-code/internal/lang/c\_test.go
### CODE-lang-TestCSpecRegistered-1acfd97: TestCSpecRegistered
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/c_test.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace: []
```

TestCSpecRegistered verifies that the C spec is in the language table and
reaches its spec by name.

### CODE-lang-TestCParseSample-970fef5: TestCParseSample
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/c_test.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: function
trace: []
```

TestCParseSample verifies that Parse correctly identifies and classifies
all top-level symbols in a representative C file: a macro, a typedef'd
struct, a standalone struct, an enum, a global variable, and two
functions. Doc comments must be attached to the right symbol.

### CODE-lang-TestCParseTypedefDedup-c253dda: TestCParseTypedefDedup
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/c_test.go
x-reqmd.source-line: 98
x-reqmd.symbol-kind: function
trace: []
```

TestCParseTypedefDedup verifies that a `typedef struct Foo { ... } Foo;`
emits exactly one type symbol (the typedef alias), not two: both the
inner struct_specifier and the outer type_definition match the query.

### CODE-lang-TestParseMultiDeclarator-9459e48: TestParseMultiDeclarator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/c_test.go
x-reqmd.source-line: 118
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseMultiDeclarator verifies that `int a, b;` emits one symbol per
declarator, not one per declaration.

### CODE-lang-TestParsePrototypeSkipped-b1be220: TestParsePrototypeSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/c_test.go
x-reqmd.source-line: 136
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParsePrototypeSkipped verifies that a function prototype without a
body (`int foo(int);`) is not emitted as a symbol. The definition
(with a body) is emitted exactly once.

### CODE-lang-TestCParseLocalDeclarationsSkipped-0c6bdd5: TestCParseLocalDeclarationsSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/c_test.go
x-reqmd.source-line: 159
x-reqmd.symbol-kind: function
trace: []
```

TestCParseLocalDeclarationsSkipped verifies that declarations inside
function bodies (local structs, local variables) are not emitted as
top-level symbols. Two same-named locals in different functions would
otherwise collide on the same requirement ID.

### CODE-lang-TestCParseEmpty-d786af4: TestCParseEmpty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/c_test.go
x-reqmd.source-line: 198
x-reqmd.symbol-kind: function
trace: []
```

TestCParseEmpty handles zero-byte input gracefully.

### CODE-lang-TestCCleanComment-6cd92b2: TestCCleanComment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/c_test.go
x-reqmd.source-line: 211
x-reqmd.symbol-kind: function
trace: []
```

TestCCleanComment covers both `//` line comments and `/* ... */` block
comments, including multi-line blocks.

### CODE-lang-TestCBindDocIncludesDoc-968f510: TestCBindDocIncludesDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/c_test.go
x-reqmd.source-line: 230
x-reqmd.symbol-kind: function
trace: []
```

TestCBindDocIncludesDoc verifies that BindDoc attaches the full comment
block (including a reqmd:trace marker) to the following declaration.

### CODE-lang-TestCParseFromDisk-01543f2: TestCParseFromDisk
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/c_test.go
x-reqmd.source-line: 252
x-reqmd.symbol-kind: function
trace: []
```

TestCParseFromDisk reads a real .c file from disk and verifies the
embed + filesystem round-trip.

## reqmd-code/internal/lang/cpp.go
### CODE-lang-specCpp-4a695c9: specCpp
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/cpp.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: var
trace: []
```

specCpp is C++. The .h extension stays with C: C++ headers use .hpp/.hh/.hxx,
so extension dispatch is unambiguous. A member function's owner is its
enclosing class/struct, which is also the method's Receiver.

## reqmd-code/internal/lang/cpp\_test.go
### CODE-lang-TestCppSpecRegistered-73ed0d7: TestCppSpecRegistered
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/cpp_test.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: function
trace: []
```

TestCppSpecRegistered verifies that the C++ spec is in the language table and
reaches its spec by name.

### CODE-lang-TestCppParseSample-d118a35: TestCppParseSample
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/cpp_test.go
x-reqmd.source-line: 26
x-reqmd.symbol-kind: function
trace: []
```

TestCppParseSample verifies that Parse correctly identifies and classifies
symbols in a representative C++ file: a class with an inline method and
a declared method, a struct with a method, and a free function. The
inline method must not be double-counted as a free function, and the
method Receiver must carry the enclosing class name.

### CODE-lang-TestCppParseTypedefDedup-82dc21a: TestCppParseTypedefDedup
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/cpp_test.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: function
trace: []
```

TestCppParseTypedefDedup verifies that a `typedef struct Foo { ... } Foo;`
emits exactly one type symbol (the typedef alias), not two.

### CODE-lang-TestParseAliasAndMacro-f138f71: TestParseAliasAndMacro
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/cpp_test.go
x-reqmd.source-line: 116
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseAliasAndMacro verifies `using` aliases, enums, and macros are
classified as type/const symbols.

### CODE-lang-TestCppParseLocalDeclarationsSkipped-2466615: TestCppParseLocalDeclarationsSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/cpp_test.go
x-reqmd.source-line: 143
x-reqmd.symbol-kind: function
trace: []
```

TestCppParseLocalDeclarationsSkipped verifies that declarations inside
function bodies (local structs, local variables) are not emitted as
top-level symbols.

### CODE-lang-TestCppParseEmpty-f0c6e34: TestCppParseEmpty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/cpp_test.go
x-reqmd.source-line: 178
x-reqmd.symbol-kind: function
trace: []
```

TestCppParseEmpty handles zero-byte input gracefully.

### CODE-lang-TestCppCleanComment-096d0f2: TestCppCleanComment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/cpp_test.go
x-reqmd.source-line: 191
x-reqmd.symbol-kind: function
trace: []
```

TestCppCleanComment covers both `//` line comments and `/* ... */` block
comments, including multi-line blocks.

### CODE-lang-TestCppBindDocIncludesDoc-2666b50: TestCppBindDocIncludesDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/cpp_test.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: function
trace: []
```

TestCppBindDocIncludesDoc verifies that BindDoc attaches the full comment
block (including a reqmd:trace marker) to the following declaration.

## reqmd-code/internal/lang/doc.go
### CODE-lang-bind-4b84c45: bind
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: method
trace: []
```

bind returns the cleaned doc comment immediately preceding node: the run of
doc siblings walked backwards, joined top-to-bottom, plus the body docstring
when the language has one.

### CODE-lang-trimBlankEnds-a01ffc1: trimBlankEnds
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: function
trace: []
```

trimBlankEnds drops blank lines at the start and end of lines.

### CODE-lang-goDoc-dfb4fa5: goDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 61
x-reqmd.symbol-kind: function
trace: []
```

goDoc is the Go comment classifier: `//` and `/* */` siblings.

### CODE-lang-cleanGoComment-b73b90f: cleanGoComment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: function
trace: []
```

cleanGoComment strips Go comment markers and trims per-line trailing
whitespace. `///` godoc lines are reduced to `//` form so callers don't need
to know about that distinction.

### CODE-lang-cDoc-85ab91a: cDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: function
trace: []
```

cDoc is the C/C++ comment classifier: block comments arrive as a single
`comment` node, indistinguishable by kind from `//` ones.

### CODE-lang-cleanCComment-3991d2e: cleanCComment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 116
x-reqmd.symbol-kind: function
trace: []
```

cleanCComment strips a C/C++ comment marker and trims per-line whitespace.
`//` and `/* */` share one node kind, so the leading delimiter decides. The
conventional single space after the marker (`// foo` -> `foo`) is dropped,
as is per-line indentation inside block comments.

### CODE-lang-rustDoc-f13f439: rustDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 140
x-reqmd.symbol-kind: function
trace: []
```

rustDoc is the Rust comment classifier: attributes sit between the doc
comment and the item and are stepped over, while inner attributes (`#![...]`)
and inner docs (`//!`, `/*!`) belong to the enclosing module and are a
boundary.

### CODE-lang-cleanRustComment-342521f: cleanRustComment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 160
x-reqmd.symbol-kind: function
trace: []
```

cleanRustComment strips Rust comment markers. Both `//`-style (including doc
forms `///` and `//!`) and `/* ... */`-style (including `/**` and `/*!`) are
accepted; the conventional single space after the marker is dropped.

### CODE-lang-pythonDoc-3f38161: pythonDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 189
x-reqmd.symbol-kind: function
trace: []
```

pythonDoc is the Python comment classifier: a `#` line comment.

### CODE-lang-cleanPythonComment-1b56d4b: cleanPythonComment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 198
x-reqmd.symbol-kind: function
trace: []
```

cleanPythonComment strips the leading `#` and trims each line. Python's
comment grammar produces one node per line, so this is a thin per-line pass.

### CODE-lang-pythonDecorated-e09bec2: pythonDecorated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 212
x-reqmd.symbol-kind: function
trace: []
```

pythonDecorated returns the decorator wrapper around a decorated definition,
so BindDoc walks from the wrapper (decorators are its siblings, not the inner
definition's).

### CODE-lang-extractDocstring-76d17db: extractDocstring
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 228
x-reqmd.symbol-kind: function
trace: []
```

extractDocstring returns the cleaned docstring of a function_definition or
class_definition node, or "" when the node has no docstring. The shape is:

	function_definition
	  body: (block
	    (expression_statement
	      (string)))

Any unexpected AST shape returns "" rather than panicking.

### CODE-lang-stripDocstringDelimiters-1419174: stripDocstringDelimiters
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/doc.go
x-reqmd.source-line: 257
x-reqmd.symbol-kind: function
trace: []
```

stripDocstringDelimiters removes the leading prefix letters (r, b, u, f, in
any case-insensitive combination) and the surrounding triple-quote
delimiters from a docstring literal, then trims each line. Returns "" if the
input is too short to contain the delimiters.

## reqmd-code/internal/lang/go.go
### CODE-lang-specGo-76a2d26: specGo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/go.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: var
trace: []
```

specGo is Go. Unlike the other languages it takes Symbol.Package from the
package clause rather than the file name; an empty capture would silently
rename every requirement ID, so the package pattern lives in the golden
fixture. Only package-level consts/vars are symbols, and the blank
identifier (`var _ T = ...` compile-time assertions) is dropped.

### CODE-lang-goReceiver-7e9d940: goReceiver
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/go.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: function
trace: []
```

goReceiver returns a Go method's receiver type text (e.g. `*Foo`) from the
`receiver` field, a parameter_list whose first parameter_declaration holds
`<name> <type>`.

## reqmd-code/internal/lang/go\_test.go
### CODE-lang-TestCleanCommentMarkerSpacing-6e63684: TestCleanCommentMarkerSpacing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/go_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace: []
```

TestCleanCommentMarkerSpacing pins the space handling that makes
`// reqmd:trace ...` markers extractable while keeping gofmt's indented
doc code blocks intact.

### CODE-lang-TestGoParseSample-4f45fea: TestGoParseSample
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/go_test.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: function
trace: []
```

TestGoParseSample verifies that Parse correctly identifies and classifies
all top-level symbols in a representative Go file: a function, two
types (struct + interface), two methods (pointer + value receiver),
a constant, and two variables. Doc comments must be attached to the
right symbol. The test runs entirely in-memory; no external fixture.

### CODE-lang-TestParseLocalConstVarSkipped-851a787: TestParseLocalConstVarSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/go_test.go
x-reqmd.source-line: 126
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseLocalConstVarSkipped verifies that const and var declarations
nested inside function bodies are not emitted as top-level symbols.
Two test helpers that each declare `const src = ...` would otherwise
collide on the same requirement ID (the ID hashes package + name only).
The package-level blank identifier `var _ T = ...` is also skipped.

### CODE-lang-TestGoParseEmpty-ef14609: TestGoParseEmpty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/go_test.go
x-reqmd.source-line: 170
x-reqmd.symbol-kind: function
trace: []
```

TestGoParseEmpty handles zero-byte and unparseable input gracefully.

### CODE-lang-TestParseNoSymbols-c1f61fe: TestParseNoSymbols
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/go_test.go
x-reqmd.source-line: 184
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseNoSymbols handles a file with no top-level declarations
(e.g. comments only). The package_clause still matches but emits no
symbols.

### CODE-lang-TestGoParseFromDisk-3ce9815: TestGoParseFromDisk
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/go_test.go
x-reqmd.source-line: 199
x-reqmd.symbol-kind: function
trace: []
```

TestGoParseFromDisk reads a real .go file from disk and prints the
results. Smoke test for the embed + filesystem round-trip.

## reqmd-code/internal/lang/golden\_test.go
### CODE-lang-updateSymbolGolden-1ae3c17: updateSymbolGolden
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/golden_test.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: var
trace: []
```

updateSymbolGolden rewrites every testdata/golden/<lang>/*.golden.json from
the current parser.

### CODE-lang-goldenRoot-2802076: goldenRoot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/golden_test.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: const
trace: []
```

goldenRoot holds exactly one representative source file per language under
testdata/golden/<lang>/, plus the .golden.json that pins its symbols.

The fixture's path is part of the contract, not an implementation detail: it
is passed to Spec.Parse verbatim, so it becomes model.Symbol.File and — for
every language but Go, which reads its package clause — the package name that
every generated requirement ID hashes over. Renaming a fixture therefore
renames requirements, which is why the files are committed rather than
generated.

### CODE-lang-TestSymbolGolden-fdba78e: TestSymbolGolden
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/golden_test.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: function
trace: []
```

TestSymbolGolden pins each language's classification of one multi-construct
fixture: kind, name, receiver, package, doc, line span and test marker, for
every symbol, in Parse order. It is the extractor's regression gate — a
difference here means a requirement ID, a doc-derived trace or a method's
parent moved. Regenerate with `go test ./reqmd-code/internal/lang -update`
only for an intended classification change.

A fixture pins what the extractor does today, not what it should do: a
construct that is currently misclassified (or dropped) stays in the fixture
and is absent from, or marked as such in, its golden, so a later fix shows up
here as an intended diff.

The test drives Spec.Parse directly (not the CLI), so a failure points at the
language table rather than at flag handling or output formatting.

### CODE-lang-fixture-9d36db8: fixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/golden_test.go
x-reqmd.source-line: 68
x-reqmd.symbol-kind: type
trace: []
```

fixture is one language's representative source file and its golden.

### CODE-lang-goldenFile-2c26d84: goldenFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/golden_test.go
x-reqmd.source-line: 76
x-reqmd.symbol-kind: type
trace: []
```

goldenFile is a .golden.json found in the tree, tagged with its language.

### CODE-lang-scanGoldenTree-bda2e3b: scanGoldenTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/golden_test.go
x-reqmd.source-line: 84
x-reqmd.symbol-kind: function
trace: []
```

scanGoldenTree maps each language directory to its single fixture and lists
every golden file, so a stale golden or a second fixture is reported instead
of silently skipped by the walk.

### CODE-lang-checkGoldenFixture-20d65b1: checkGoldenFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/golden_test.go
x-reqmd.source-line: 131
x-reqmd.symbol-kind: function
trace: []
```

checkGoldenFixture parses one fixture and compares its symbols with the
golden, rewriting the golden instead when -update is set.

### CODE-lang-marshalSymbols-ad31000: marshalSymbols
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/golden_test.go
x-reqmd.source-line: 170
x-reqmd.symbol-kind: function
trace: []
```

marshalSymbols renders symbols the way the goldens are committed: two-space
indent, one array entry per line block, trailing newline.

### CODE-lang-diffSymbols-2704a29: diffSymbols
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/golden_test.go
x-reqmd.source-line: 184
x-reqmd.symbol-kind: function
trace: []
```

diffSymbols reports the first difference between the golden and the parsed
symbols, so a failure names one symbol instead of dumping the whole slice.

### CODE-lang-symbolSummary-cc60b21: symbolSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/golden_test.go
x-reqmd.source-line: 200
x-reqmd.symbol-kind: function
trace: []
```

symbolSummary lists the symbols as `line:kind name(receiver)`, one per line.

### CODE-lang-describeSymbol-e712852: describeSymbol
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/golden_test.go
x-reqmd.source-line: 215
x-reqmd.symbol-kind: function
trace: []
```

describeSymbol renders one symbol as indented JSON.

## reqmd-code/internal/lang/helpers.go
### CODE-lang-IsTestFile-68ae539: IsTestFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/helpers.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: function
trace: []
```

IsTestFile reports whether path follows one of the supported languages'
test-file conventions. It is language-agnostic on purpose: a resolver that
sees only a symbol should not need to know which language produced it.

	Go         *_test.go
	Python     test_*.py, *_test.py
	Rust       tests/*.rs, *_test.rs
	C/C++      test_*.c/.cc/.cpp/.cxx, *_test.c/.cc/.cpp/.cxx

A new language adds its convention here, and can still mark inline tests
through model.Symbol.IsTest.

### CODE-lang-hasAncestorKind-c2bf5fa: hasAncestorKind
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/helpers.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: function
trace: []
```

hasAncestorKind reports whether any ancestor of node has one of the given
tree-sitter node kinds. Every language uses it to reject declarations local
to a function/class body rather than top-level symbols; variadic because some
languages spell the same scope several ways (Go's function, method and
func-literal).

### CODE-lang-captureText-4da5ba0: captureText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/helpers.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: function
trace: []
```

captureText returns a captured node's text, or "" when absent.

### CODE-lang-moduleNameFromFile-615a026: moduleNameFromFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/helpers.go
x-reqmd.source-line: 68
x-reqmd.symbol-kind: function
trace: []
```

moduleNameFromFile returns the file's basename without its extension, the
default package/module name for languages whose package is the file.

## reqmd-code/internal/lang/helpers\_test.go
### CODE-lang-TestModuleNameFromFile-b30e9ca: TestModuleNameFromFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/helpers_test.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-moduleNameFromFile-615a026
```

TestModuleNameFromFile covers the helper every plugin uses to derive a
default package name from the source path (one shared table instead of one
per language).

### CODE-lang-TestHasAncestorKind-5099f9e: TestHasAncestorKind
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/helpers_test.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-hasAncestorKind-c2bf5fa
```

TestHasAncestorKind covers the shared ancestor walk: the nil guard, a
matching ancestor, and one of several candidate kinds.

### CODE-lang-walk-2303aea: walk
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/helpers_test.go
x-reqmd.source-line: 75
x-reqmd.symbol-kind: function
trace: []
```

walk visits every node depth-first.

### CODE-lang-TestIsTestFile-105f045: TestIsTestFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/helpers_test.go
x-reqmd.source-line: 83
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-IsTestFile-68ae539
```

TestIsTestFile pins the file-name conventions used by convention linking.

## reqmd-code/internal/lang/python.go
### CODE-lang-specPython-4837892: specPython
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: var
trace: []
```

specPython is Python. One query pattern captures each function and class
once, so Parse never deduplicates: a function_definition sitting in a class
body (behind any decorated_definition wrappers) is promoted to a method by
its member rule, while one nested in a function body keeps kind=function and
an empty receiver. Only module-level bindings are symbols, so class
attributes and function locals are rejected.

## reqmd-code/internal/lang/python\_test.go
### CODE-lang-TestPythonSpecRegistered-c905c8e: TestPythonSpecRegistered
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace: []
```

TestPythonSpecRegistered verifies that the Python spec is in the language
table and that its Name/Extensions surface the expected values.

### CODE-lang-TestPythonGrammarLoads-3ce5e7f: TestPythonGrammarLoads
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: function
trace: []
```

TestPythonGrammarLoads verifies the tree-sitter-python binding is
reachable and returns a non-nil grammar. This is a smoke test —
the binding is cgo and a nil return would indicate a broken FFI
link or a missing grammar dynamic library.

### CODE-lang-TestPythonQuery-e3a3eab: TestPythonQuery
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: function
trace: []
```

TestPythonQuery verifies the embedded .scm query file is present and
readable. Returns true if the query text is non-empty (Fixer B's
contribution); the skeleton ships a placeholder so this may pass
with a one-line comment.

### CODE-lang-TestCleanPythonComment-eaa83b7: TestCleanPythonComment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-cleanPythonComment-1b56d4b
```

TestCleanPythonComment verifies the per-line # prefix stripping
used by BindDoc for module-level # comments.

### CODE-lang-TestBindDocNilNode-d0d94a1: TestBindDocNilNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-bindDoc-0419d79
```

TestBindDocNilNode is a defensive guard: passing a nil node must
return the empty string rather than panicking.

### CODE-lang-TestParseSimple-2800f64: TestParseSimple
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 83
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseSimple exercises the full Parse pipeline against a small
Python snippet with one top-level function, one class, and one
method. Verifies symbol count, kinds, and the method's Receiver
(populated from the enclosing class_definition's name).

### CODE-lang-TestParseClassLevelConstRejected-ce2fb6d: TestParseClassLevelConstRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 142
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseClassLevelConstRejected verifies that a class-level
identifier assignment (`Cls.CONST = 99`) does NOT emit a
module-level constant symbol. The query's @const.decl pattern
matches the expression_statement regardless of lexical context; the
Go-side parent-chain walk must drop class-body matches.

### CODE-lang-TestBindDocAboveDecorator-369fadc: TestBindDocAboveDecorator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 178
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-bindDoc-0419d79
```

TestBindDocAboveDecorator verifies that a `#` comment above a decorator
binds to the decorated function (the query captures the inner node, so
the walk must start at the decorated_definition wrapper).

### CODE-lang-TestParseDecoratedClassOneSymbol-047449b: TestParseDecoratedClassOneSymbol
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseDecoratedClassOneSymbol verifies that a decorated class
(`@decorator\nclass Foo: ...`) produces exactly one type symbol: the class
pattern matches the inner `class_definition` itself, so the
`decorated_definition` wrapper adds nothing to count.

### CODE-lang-TestParsePromotesClassBodyFunctions-06d802e: TestParsePromotesClassBodyFunctions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 227
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParsePromotesClassBodyFunctions pins the method promotion chain: a
function_definition whose body's `block` belongs to a `class_definition` is a
method, including behind a decorator wrapper, while a def nested in a method
body has a `block` belonging to that `function_definition` and stays a plain
function with no receiver.

### CODE-lang-parseFirstFuncDef-5b139f5: parseFirstFuncDef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 273
x-reqmd.symbol-kind: function
trace: []
```

parseFirstFuncDef is a test helper that parses src and returns
the first top-level function_definition node plus a cleanup func
that must be called to release the underlying tree-sitter tree.
Tests need direct AST access to call extractDocstring/BindDoc on
a specific node; the public Parse path is exercised elsewhere.

### CODE-lang-TestExtractDocstringTripleQuote-ee6c5ad: TestExtractDocstringTripleQuote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 305
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-extractDocstring-76d17db
```

TestExtractDocstringTripleQuote verifies that a single-line
`"""..."""` docstring is captured with delimiters stripped and
per-line whitespace trimmed.

### CODE-lang-TestExtractDocstringMultiLine-c9f0f2a: TestExtractDocstringMultiLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 322
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-extractDocstring-76d17db
```

TestExtractDocstringMultiLine verifies that a multi-line
`"""..."""` docstring is captured with delimiters stripped, the
leading newline trimmed, and per-line whitespace trimmed.

### CODE-lang-TestExtractDocstringSingleTripleQuote-d717275: TestExtractDocstringSingleTripleQuote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 341
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-extractDocstring-76d17db
```

TestExtractDocstringSingleTripleQuote verifies that `”'...”'`
(single-quote triple) docstrings are also captured.

### CODE-lang-TestExtractDocstringNoDocstring-421186b: TestExtractDocstringNoDocstring
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 357
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-extractDocstring-76d17db
```

TestExtractDocstringNoDocstring verifies that a function with no
docstring returns the empty string.

### CODE-lang-TestExtractDocstringRawPrefix-ae7b20b: TestExtractDocstringRawPrefix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 372
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-extractDocstring-76d17db
```

TestExtractDocstringRawPrefix verifies that raw-string (`r"""..."""`)
docstrings have the `r` prefix handled gracefully. Tree-sitter's
source buffer includes the prefix, and our scanner must skip it
before locating the triple-quote delimiters.

### CODE-lang-TestBindDocIncludesDocstring-feb045a: TestBindDocIncludesDocstring
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 391
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-bindDoc-0419d79
```

TestBindDocIncludesDocstring verifies that BindDoc returns BOTH
the leading `#` comments AND the docstring, joined with a blank
line. The trace extractor regex is line-based, so explicit
`reqmd:trace` markers in the leading comments and bare-ID
references in the docstring are both picked up.

### CODE-lang-TestBindDocDocstringOnly-e32f5f7: TestBindDocDocstringOnly
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 412
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-bindDoc-0419d79
```

TestBindDocDocstringOnly verifies that BindDoc returns the
docstring when there are no leading `#` comments. This is the
case that previously returned "" and caused the `multiply`
heuristic-trace test to fail.

### CODE-lang-TestParseFunctionLocalConstRejected-d954caa: TestParseFunctionLocalConstRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/python_test.go
x-reqmd.source-line: 429
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseFunctionLocalConstRejected pins that only module-level bindings are
constants: an assignment inside a function body is a local, not a symbol.

## reqmd-code/internal/lang/registry.go
### CODE-lang-all-132f27a: all
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/registry.go
x-reqmd.source-line: 4
x-reqmd.symbol-kind: var
trace: []
```

all is every supported language, sorted by name so `All` needs no work.

### CODE-lang-byName-34b1c71: byName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/registry.go
x-reqmd.source-line: 6
x-reqmd.symbol-kind: var
trace: []
```

### CODE-lang-All-37b991a: All
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/registry.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace: []
```

All returns every supported language, sorted by name.

### CODE-lang-Get-795ebc9: Get
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/registry.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: function
trace: []
```

Get fetches a language by name. Returns (nil, false) when unsupported.

### CODE-lang-ForExtension-6733a2b: ForExtension
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/registry.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: function
trace: []
```

ForExtension returns the language claiming the given file extension, matched
exactly (no normalization).

## reqmd-code/internal/lang/rust.go
### CODE-lang-specRust-2df8ad6: specRust
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: var
trace: []
```

specRust is Rust. A function_item is captured once whether it is a free
function, an impl method or a trait's default method; its member rule
promotes the last two to methods from the exact declaration_list parent
chain. Trait method signatures are function_signature_items, which only the
trait-anchored pattern sees. Items nested in a function body are
function-scoped and rejected, and isTest marks inline `#[test]` items, whose
attribute no query captures.

### CODE-lang-rustReceiver-fb3b7ec: rustReceiver
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: function
trace: []
```

rustReceiver returns a method's owner: the trait name for a trait item, or
the base type of an impl block (`impl crate::Foo<T>` -> Foo).

### CODE-lang-testAttrRe-875ccf5: testAttrRe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust.go
x-reqmd.source-line: 75
x-reqmd.symbol-kind: var
trace: []
```

testAttrRe matches a test attribute, including common paths such as
`#[tokio::test]`; it deliberately does not match `#[cfg(test)]`.

### CODE-lang-rustIsTest-e11a439: rustIsTest
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: function
trace: []
```

rustIsTest reports whether the item carries a `#[test]` attribute, walking
the same sibling run the doc binder walks.

### CODE-lang-enclosingNamedType-8c246e8: enclosingNamedType
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: function
trace: []
```

enclosingNamedType returns a receiver resolver: walk up to the nearest
ancestor of one of the given kinds and return its `name` field.

## reqmd-code/internal/lang/rust\_test.go
### CODE-lang-TestRustSpecRegistered-cb28f2e: TestRustSpecRegistered
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace: []
```

TestRustSpecRegistered verifies that the Rust spec is in the language table
and reaches its spec by name.

### CODE-lang-TestBindDocAboveTestAttribute-6a2f665: TestBindDocAboveTestAttribute
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-bindDoc-0419d79
```

TestBindDocAboveTestAttribute verifies that a doc comment above a
`#[test]` attribute still binds to the function: the attribute sits
between the comment and the item.

### CODE-lang-TestBindDocStopsAtInnerAttribute-cb38712: TestBindDocStopsAtInnerAttribute
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-bindDoc-0419d79
```

TestBindDocStopsAtInnerAttribute verifies that a module-level inner
attribute does not let the crate doc bind to the first item.

### CODE-lang-TestBindDocStopsAtModuleDoc-497a2ec: TestBindDocStopsAtModuleDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 73
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-bindDoc-0419d79
```

TestBindDocStopsAtModuleDoc verifies that an inner doc comment (`//!`)
does not bind to the first item: module docs are not item docs.

### CODE-lang-TestRustParseSample-852d6ce: TestRustParseSample
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 98
x-reqmd.symbol-kind: function
trace: []
```

TestRustParseSample verifies that Parse correctly identifies and classifies
all top-level symbols in a representative Rust file: a const, a struct,
an enum, a free function, a trait with a method signature, a static,
and an impl block method. The impl method must not be double-counted as
a free function, and its Receiver must be the impl'd type.

### CODE-lang-TestParseTraitDefaultMethod-4592d06: TestParseTraitDefaultMethod
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 188
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseTraitDefaultMethod verifies that a trait method with a default
body (a `function_item`, not a `function_signature_item`) is still a method:
its declaration_list belongs to the trait_item, so promotion applies.

### CODE-lang-TestParseNestedFnStaysFunction-6d985b9: TestParseNestedFnStaysFunction
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 214
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseNestedFnStaysFunction pins the two-step promotion chain: only a
function_item whose declaration_list belongs to an impl_item or trait_item is
a method, so a `fn` inside a method body stays a function with no receiver.

### CODE-lang-TestParseExternPrototypeSkipped-8b9c9a6: TestParseExternPrototypeSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 256
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseExternPrototypeSkipped pins why the trait-signature pattern stays
anchored on trait_item: `fn` prototypes inside an `extern "C" { ... }` block
are function_signature_items too, and emitting them would invent free
functions that do not exist.

### CODE-lang-TestParseGenericImpl-c785421: TestParseGenericImpl
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 274
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseGenericImpl verifies that the receiver of a method on a generic
impl (`impl Point<T>`) resolves to the base type identifier.

### CODE-lang-TestParseLocalItemsSkipped-393b21d: TestParseLocalItemsSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 299
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseLocalItemsSkipped verifies that items declared inside
function bodies (local consts, local structs) are not emitted as
top-level symbols.

### CODE-lang-TestRustParseEmpty-7604ec5: TestRustParseEmpty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 333
x-reqmd.symbol-kind: function
trace: []
```

TestRustParseEmpty handles zero-byte input gracefully.

### CODE-lang-TestRustCleanComment-506869b: TestRustCleanComment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 346
x-reqmd.symbol-kind: function
trace: []
```

TestRustCleanComment covers `//`, `///`, `//!`, `/* */`, `/** */` and
`/*! */` comment forms.

### CODE-lang-TestRustBindDocIncludesDoc-7413e8d: TestRustBindDocIncludesDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 367
x-reqmd.symbol-kind: function
trace: []
```

TestRustBindDocIncludesDoc verifies that BindDoc attaches the full doc
comment block (including a reqmd:trace marker) to the following item.

### CODE-lang-TestParseMarksTestAttributes-064b3b9: TestParseMarksTestAttributes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/rust_test.go
x-reqmd.source-line: 389
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseMarksTestAttributes pins IsTest detection, including path-qualified
test attributes and inline test modules.

## reqmd-code/internal/lang/spec.go
### CODE-lang-queryFS-44d80ee: queryFS
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: var
trace: []
```

go:embed queries/*.scm

### CODE-lang-maxCaptures-e1ab8b4: maxCaptures
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 26
x-reqmd.symbol-kind: const
trace: []
```

maxCaptures bounds the per-match capture scratch. Exceeding it is a
programming error in a query, caught at init.

### CODE-lang-Spec-8bef2f8: Spec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: type
trace: []
```

Spec is one language: its grammar, its query, and the rules that turn a
query match into a model.Symbol.

#### CODE-lang-prepare-f9b03b9: prepare
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 175
x-reqmd.symbol-kind: method
trace: []
```

prepare compiles the query and resolves every capture name to its index, once
per process. Parse calls it; nothing else needs to.

#### CODE-lang-Name-b012eb9: Name
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: method
trace: []
```

Name returns the canonical language identifier.

#### CODE-lang-Extensions-4aff6f0: Extensions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 212
x-reqmd.symbol-kind: method
trace: []
```

Extensions returns the file extensions this language claims.

#### CODE-lang-grammar-9d71553: grammar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 215
x-reqmd.symbol-kind: method
trace: []
```

grammar returns the compiled tree-sitter language.

#### CODE-lang-queryText-5b1a41d: queryText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 218
x-reqmd.symbol-kind: method
trace: []
```

queryText returns the embedded query source. Only tests use it.

#### CODE-lang-bindDoc-0419d79: bindDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 223
x-reqmd.symbol-kind: method
trace: []
```

bindDoc returns the cleaned doc comment immediately preceding node.

#### CODE-lang-Parse-2e557b5: Parse
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 230
x-reqmd.symbol-kind: method
trace: []
```

Parse parses src and returns the file's top-level symbols in source order.
It is safe to call concurrently: the grammar and query are read-only after
init, and every call gets its own parser and cursor.

#### CODE-lang-match-f2ba233: match
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 306
x-reqmd.symbol-kind: method
trace: []
```

match returns the first rule whose decl capture is present in the match.

### CODE-lang-kindRule-2603913: kindRule
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: type
trace: []
```

kindRule maps one `@X.decl` / `@X.name` capture pair to a symbol kind. Rules
are tried in order; the first rule whose decl capture is present in a match
claims it. Every query captures each declaration node once, so no match ever
competes with another for the same node.

#### CODE-lang-classify-097e9a1: classify
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 101
x-reqmd.symbol-kind: method
trace: []
```

classify returns the kind and receiver of a decl this rule captured. A rule
without a member rule claims members outright, so the resolver (when there is
one) always supplies the receiver. A rule with a member rule claims a member
only when the decl sits inside one of that rule's containers; otherwise the
decl keeps the plain kind and has no receiver, because the resolver describes
the container and not the nested declaration.

### CODE-lang-memberRule-93be8ab: memberRule
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: type
trace: []
```

memberRule promotes a decl that its rule captures as a plain declaration to a
member symbol when the decl sits at the bottom of a container body:

	container -> body -> (skip*)-> decl

The chain is exact, never an ancestor walk, so a function nested in a method
body — or in any other nested body — keeps its plain kind.

#### CODE-lang-container-3bef76a: container
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 80
x-reqmd.symbol-kind: method
trace: []
```

container returns the container node when decl sits exactly inside one of the
member rule's container bodies, or nil.

### CODE-lang-pkgRule-6aa35b1: pkgRule
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 123
x-reqmd.symbol-kind: type
trace: []
```

pkgRule says where Symbol.Package comes from: a query capture (Go's package
clause) or the file's basename (every other language).

### CODE-lang-docSpec-4a5fc2c: docSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 131
x-reqmd.symbol-kind: type
trace: []
```

docSpec says which preceding siblings are doc comments and how to clean
them.

### CODE-lang-docKind-6dcbcf1: docKind
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 137
x-reqmd.symbol-kind: type
trace: []
```

### CODE-lang-docBoundary-b920c5d: docBoundary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 139
x-reqmd.symbol-kind: const
trace: []
```

### CODE-lang-docPart-81ab1d6: docPart
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 139
x-reqmd.symbol-kind: const
trace: []
```

### CODE-lang-docSkip-be73610: docSkip
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 139
x-reqmd.symbol-kind: const
trace: []
```

### CODE-lang-newSpec-0e3d6f8: newSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec.go
x-reqmd.source-line: 153
x-reqmd.symbol-kind: function
trace: []
```

newSpec compiles a language's query and resolves every capture name to its
index, so Parse never looks a name up. Any mismatch is a programming error
and panics at init. isTest, when non-nil, marks symbols whose test status the
query cannot capture (Rust's `#[test]` attribute).
newSpec describes a language. It reads the embedded query and checks the
parts that are cheap to check; the query itself is compiled on first use, so
a run that touches one language does not pay for the other four. A bad query
or an unknown capture is a programming error and panics on first use.

## reqmd-code/internal/lang/spec\_test.go
### CODE-lang-getSpec-ce2e0ea: getSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec_test.go
x-reqmd.source-line: 10
x-reqmd.symbol-kind: function
trace: []
```

getSpec returns a language's Spec, failing the test when it is unsupported.

### CODE-lang-TestRegistry-fcd257c: TestRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec_test.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: function
trace: []
```

TestRegistry pins the table: every language is reachable by name and by
extension, All is sorted, and every query compiles against its grammar.

### CODE-lang-TestNewSpecRejectsMissingClassify-d85eb9e: TestNewSpecRejectsMissingClassify
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec_test.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-newSpec-0e3d6f8
```

TestNewSpecRejectsMissingClassify pins the init-time guard: a docSpec with no
classifier would panic later, on a nil call, so newSpec must reject it up
front, the way it rejects an unknown capture.

### CODE-lang-TestParseConcurrent-dd8f4e3: TestParseConcurrent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/lang/spec_test.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: function
trace:
  - CODE-lang-Parse-2e557b5
```

TestParseConcurrent proves the shared compiled query is safe to use from
several goroutines (the extractor parses files in parallel).

