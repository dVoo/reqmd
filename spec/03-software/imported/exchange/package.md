# Package: exchange

<!-- reqmd: generated -->

## reqmd-import/exchange/build.go
### IMP-exchange-maxProblems-7f31d48: maxProblems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: const
trace: []
```

maxProblems caps how many violations one run reports, so a large broken
bundle produces a readable list instead of thousands of lines.

### IMP-exchange-maxRenderDepth-376c8d1: maxRenderDepth
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: const
trace: []
```

maxRenderDepth is the deepest nesting the renderer accepts: depth 0 renders
"##", so depth 4 is "######" and depth 5 would be seven hashes, which
CommonMark does not treat as a heading.

### IMP-exchange-Options-676fff4: Options
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: type
trace: []
```

Options carries the renderer's non-format configuration.

### IMP-exchange-provenanceAttr-1d1806a: provenanceAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: const
trace: []
```

provenanceAttr carries a source status that had no reqmd equivalent. The
renderer writes it, so it is reserved for producers and declared in the
generated schema when it appears.

### IMP-exchange-writtenAttr-59c81ce: writtenAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 42
x-reqmd.symbol-kind: type
trace: []
```

writtenAttr says when the renderer emits a reserved attribute.

### IMP-exchange-notWritten-f58d4a2: notWritten
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: const
trace: []
```

### IMP-exchange-writtenAlways-31021b0: writtenAlways
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: const
trace: []
```

### IMP-exchange-writtenOnFallback-4425f8a: writtenOnFallback
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: const
trace: []
```

### IMP-exchange-attrSpec-8fdcd2a: attrSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 56
x-reqmd.symbol-kind: type
trace: []
```

attrSpec is everything the renderer knows about one reqmd-block name that is
not a producer's to set.

### IMP-exchange-attrSpecs-743ee3b: attrSpecs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: var
trace: []
```

attrSpecs is the one table of reqmd-block entries a producer may not set
through fields: the renderer owns the three it writes, and reqmd reserves the
rest as built-ins that a schema.yaml cannot redeclare (so a generated block
could never declare them either).

### IMP-exchange-writerOwned-ffaecee: writerOwned
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 82
x-reqmd.symbol-kind: function
trace: []
```

writerOwned reports whether the renderer always emits the attribute, so a
document may require it without any producer field backing it.

### IMP-exchange-reqmdBuiltin-7a50442: reqmdBuiltin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 89
x-reqmd.symbol-kind: function
trace: []
```

reqmdBuiltin reports whether reqmd reserves the attribute in every schema it
compiles. x-reqmd.source-status is renderer-owned but not a reqmd built-in, so
it is the one reserved name a document may declare.

### IMP-exchange-ValidationError-1f2139d: ValidationError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 95
x-reqmd.symbol-kind: type
trace: []
```

ValidationError reports every violation found in one pass. Producers fix a
batch, not one error at a time.

#### IMP-exchange-Error-422078f: Error
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: method
trace: []
```

### IMP-exchange-statusAdditionPattern-5a9cfce: statusAdditionPattern
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 110
x-reqmd.symbol-kind: var
trace: []
```

statusAdditionPattern matches x-reqmd.additional-status-values entries.

### IMP-exchange-builtinStatuses-fd9c7cf: builtinStatuses
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: var
trace: []
```

builtinStatuses are reqmd's built-in status values, in the order the rendered
schema enumerates them.

### IMP-exchange-Build-c781f0a: Build
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 120
x-reqmd.symbol-kind: method
trace: []
```

Build validates the bundle and renders every document to output files. A
document without items produces only its schema.yaml; one with items also
produces its .md file. Items keep the order they were given in, at every
level — the renderer never reorders, normalizes or drops anything.

### IMP-exchange-BuildWith-bce6596: BuildWith
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 125
x-reqmd.symbol-kind: method
trace: []
```

BuildWith is Build with renderer options (status mapping).

### IMP-exchange-validator-a99a8b0: validator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 141
x-reqmd.symbol-kind: type
trace: []
```

validator accumulates one run's violations and warnings. Everything a rule
needs to know about another document comes from index, so the validator keeps
no second copy of the bundle and no per-document render state.

#### IMP-exchange-addf-8b7cd0f: addf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 164
x-reqmd.symbol-kind: method
trace: []
```

#### IMP-exchange-warnf-94af22e: warnf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 173
x-reqmd.symbol-kind: method
trace: []
```

warnf records one advisory once, however many items trigger it.

#### IMP-exchange-emitWarnings-892b49a: emitWarnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 183
x-reqmd.symbol-kind: method
trace: []
```

emitWarnings hands the collected advisories to the caller.

#### IMP-exchange-noteRenderErr-0d4dbdb: noteRenderErr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 194
x-reqmd.symbol-kind: method
trace: []
```

noteRenderErr keeps the first render failure. The writer and the rules must
not drift apart silently: an item the rules accepted has to render.

#### IMP-exchange-checkDocuments-e3527d6: checkDocuments
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 202
x-reqmd.symbol-kind: method
trace: []
```

itemRef is one indexed item: what a link resolves to, and how an error message
names it.

#### IMP-exchange-checkDocument-55db1a1: checkDocument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 213
x-reqmd.symbol-kind: method
trace: []
```

checkDocument applies the document-level rules, then checks and renders the
items in one walk. The files come back even when the document has problems: a
run with problems discards them.

#### IMP-exchange-checkItems-d762ccc: checkItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 268
x-reqmd.symbol-kind: method
trace: []
```

checkItems applies the content rules to an item tree and writes each item's
rendered block into the document as it goes: a block is exactly what the rules
just accepted, so the rules and the writer cannot drift apart. The `required`
rule is folded in here — it is a per-item rule, not a second walk over the tree.

#### IMP-exchange-checkKeyUnique-51147f4: checkKeyUnique
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 361
x-reqmd.symbol-kind: method
trace: []
```

checkKeyUnique records where a key was claimed and reports a second item
claiming it. Keys are optional, so an empty key is skipped instead of being
treated as a repeated claim.

#### IMP-exchange-checkRequired-8e23721: checkRequired
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 375
x-reqmd.symbol-kind: method
trace: []
```

checkRequired reports every attribute the document declares as required that
this requirement does not carry. status and trace are exempt: the renderer
always writes them.

#### IMP-exchange-checkFields-2b08e15: checkFields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 387
x-reqmd.symbol-kind: method
trace: []
```

#### IMP-exchange-checkLinks-0c348b1: checkLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 420
x-reqmd.symbol-kind: method
trace: []
```

checkLinks validates a requirement's links and returns the trace refs they
render to, in link order: a link is resolved once, here, and the rendered block
carries exactly what these rules accepted.

#### IMP-exchange-checkRefs-5f878d2: checkRefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 458
x-reqmd.symbol-kind: method
trace: []
```

checkRefs rejects an external ref the rendered trace list cannot carry.
The ref is passed through verbatim, so a wording outside reqmd's grammar makes
the document fail `reqmd check` after a successful import.

#### IMP-exchange-checkStatus-e049b6a: checkStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 470
x-reqmd.symbol-kind: method
trace: []
```

checkStatus validates a requirement's status and returns the value to render
plus, when the source vocabulary could not be mapped, the original to keep as
provenance. It also records what the rendered schema has to declare.

### IMP-exchange-docState-ade6959: docState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 251
x-reqmd.symbol-kind: type
trace: []
```

docState is one document's content pass: the Markdown being rendered and what
the rules accumulate on the way. It is created per document and dropped, so the
validator keeps no per-document render state.

### IMP-exchange-recordAddition-8e3c1d3: recordAddition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 500
x-reqmd.symbol-kind: function
trace: []
```

recordAddition extends a document's status enum for a non-built-in status.

### IMP-exchange-renderFields-44065ab: renderFields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 511
x-reqmd.symbol-kind: function
trace: []
```

renderFields returns the reqmd-block entries to write, with the source status
appended when the status had no mapping. The copy keeps the injection out of
the caller's bundle: the name is reserved for producers, so a second Build of
the same value would otherwise report it.

### IMP-exchange-isBuiltinStatus-7d51a2b: isBuiltinStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 522
x-reqmd.symbol-kind: function
trace: []
```

isBuiltinStatus reports whether a status is one of reqmd's built-ins.

### IMP-exchange-isReqmdStatus-de40e09: isReqmdStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 526
x-reqmd.symbol-kind: function
trace: []
```

isReqmdStatus reports whether a value is a status reqmd can carry: a built-in
or a valid x-reqmd.additional-status-values token.

### IMP-exchange-renderSchema-e751009: renderSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 534
x-reqmd.symbol-kind: function
trace: []
```

renderSchema renders one document's schema.yaml. It reads the content pass's
accumulators: a fallback status leaves x-reqmd.source-status on requirements and
a mapped status extends the enum, and the schema is closed-world, so it has to
declare both.

### IMP-exchange-docName-cb3f89f: docName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 608
x-reqmd.symbol-kind: function
trace: []
```

docName is how a document is named in a report: its key, or a placeholder when
it has none.

### IMP-exchange-Dir-d3c2de4: Dir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 617
x-reqmd.symbol-kind: method
trace: []
```

Dir is the output directory, from x-reqmd.file's sibling config. It defaults
to the document key so a neutral producer needs no layout knowledge.

### IMP-exchange-fileName-16b3eb8: fileName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 625
x-reqmd.symbol-kind: method
trace: []
```

fileName is the .md filename, defaulting to requirements.md.

### IMP-exchange-itemLabel-09da739: itemLabel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 635
x-reqmd.symbol-kind: function
trace: []
```

itemLabel is how an item is addressed in an error message: its title when it
has one (that is what a producer or reviewer recognises), else its key, else
a placeholder for a headingless block.

### IMP-exchange-cutDocRef-77c5799: cutDocRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 646
x-reqmd.symbol-kind: function
trace: []
```

cutDocRef splits a "doc-key/key" link. A bare key is document-local.

### IMP-exchange-checkSingleLine-fa0f9c0: checkSingleLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 657
x-reqmd.symbol-kind: function
trace: []
```

checkSingleLine rejects a producer string that would break the one-line
structure of a heading or document title: a line break injects extra Markdown
lines and can steal the reqmd block of the next item.

### IMP-exchange-checkKeyChars-babad1e: checkKeyChars
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 668
x-reqmd.symbol-kind: function
trace: []
```

checkKeyChars rejects a key that cannot be written into a heading and read
back as an ID: whitespace ends the heading, "/" is the cross-document
qualifier separator (a key containing it would be indistinguishable from
"doc/key"), and "~" starts a version pin.

### IMP-exchange-checkRenderedID-2dc41d2: checkRenderedID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 684
x-reqmd.symbol-kind: function
trace: []
```

checkRenderedID rejects a rendered requirement ID that a heading cannot
carry unchanged. reqmd reads an ID by cutting the heading text at the first
": " and trimming the result, so an ID containing that sequence — or one
with a line break or surrounding whitespace — is read back as a different
ID (the remainder silently becomes part of the title). The import would
report success and reqmd check would then fail on a prefix or trace
mismatch, so the renderer rejects it here instead. This is the heading
grammar's rule, not a second ID grammar: an ID that does round-trip — a
non-ASCII one included — is accepted.

### IMP-exchange-checkBody-37504ae: checkBody
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 699
x-reqmd.symbol-kind: function
trace: []
```

checkBody rejects prose that would change the structure the bundle declares.
A heading line in a body becomes a node of its own (stealing the following
reqmd block), so both ATX and setext forms are refused; fenced blocks are
skipped so a Markdown example is legal — including a nested one, since a
fence only closes on a run at least as long as the one that opened it.

### IMP-exchange-fenceState-a40679c: fenceState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 734
x-reqmd.symbol-kind: type
trace: []
```

fenceState is the open code fence: its character and run length.

### IMP-exchange-fenceMarker-32aab39: fenceMarker
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 741
x-reqmd.symbol-kind: function
trace: []
```

fenceMarker reports the fence character and run length when the line is a
fence delimiter.

### IMP-exchange-isATXHeading-5b383b1: isATXHeading
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 756
x-reqmd.symbol-kind: function
trace: []
```

isATXHeading reports whether a line is an ATX heading ("## Title").

### IMP-exchange-isSetextUnderline-bd2db4f: isSetextUnderline
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 765
x-reqmd.symbol-kind: function
trace: []
```

isSetextUnderline reports whether a line underlines the line above it.

### IMP-exchange-continuesParagraph-a9338de: continuesParagraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 785
x-reqmd.symbol-kind: function
trace: []
```

continuesParagraph reports whether a line can be underlined by a setext
heading. A list item, a blockquote, or an indented code block cannot: there
the underline is a thematic break, which is legal prose.

### IMP-exchange-sortedKeys-8857d43: sortedKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 810
x-reqmd.symbol-kind: function
trace: []
```

sortedKeys returns a map's keys in sorted order, so a report never depends on
map iteration order.

### IMP-exchange-checkAttrKey-f4ed8b0: checkAttrKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 823
x-reqmd.symbol-kind: function
trace: []
```

checkAttrKey rejects an attribute name that cannot be written as "key: value".
reqmd's attr scanner splits each line at the first colon and never unquotes
keys, so a key containing a colon would silently arrive under a different
name ("a:b: v" is read as attribute "a").

### IMP-exchange-checkScalarValue-ef036e3: checkScalarValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 844
x-reqmd.symbol-kind: function
trace: []
```

checkScalarValue rejects an attribute value the renderer cannot write: reqmd
reqmd blocks hold scalars and flat lists of scalars, never nested structures
and never null (which the writer cannot emit, so it would drop the attribute
silently).

### IMP-exchange-cleanRelDir-6f2bf1d: cleanRelDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 862
x-reqmd.symbol-kind: function
trace: []
```

cleanRelDir normalizes a document directory and rejects paths that escape the
output root.

### IMP-exchange-cleanFileName-82ff162: cleanFileName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build.go
x-reqmd.source-line: 878
x-reqmd.symbol-kind: function
trace: []
```

cleanFileName rejects a .md name that is not a plain file name in the
document directory.

## reqmd-import/exchange/build\_test.go
### IMP-exchange-bundle-0de44b2: bundle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace: []
```

bundle wraps documents in a valid envelope.

### IMP-exchange-render-fbe40ce: render
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: function
trace: []
```

render builds the bundle and returns rendered files keyed by path.

### IMP-exchange-renderErr-1bfb191: renderErr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: function
trace: []
```

renderErr builds and returns the validation error text.

### IMP-exchange-wantProblems-571ea1c: wantProblems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: function
trace: []
```

wantProblems asserts that every fragment appears in the error report, i.e.
that violations are batched rather than reported one at a time.

### IMP-exchange-TestBuild\_RendersDocument-7fc2521: TestBuild\_RendersDocument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestBuild\_NestedSectionsAndDepth-c5a4b4e: TestBuild\_NestedSectionsAndDepth
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_NestedSectionsAndDepth covers the tree: a section renders a heading
with children one level deeper, and no reqmd block.

### IMP-exchange-TestBuild\_LinksResolve-10292b4: TestBuild\_LinksResolve
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 160
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_LinksResolve covers document-local and cross-document links: a link
becomes a trace ref, qualified by the target document's id when it has one.

### IMP-exchange-TestBuild\_CrossDocumentLinkFallsBackToDir-aa509d7: TestBuild\_CrossDocumentLinkFallsBackToDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 190
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_CrossDocumentLinkFallsBackToDir covers a target document without a
document-id: reqmd resolves "<dir>/<id>", so the ref must use the dir.

### IMP-exchange-TestBuild\_StatusMapping-48d7331: TestBuild\_StatusMapping
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 221
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_StatusMapping covers the renderer-side status map: a mapped value is
used and extends the document enum; an unmapped one falls back to the default
and keeps the original as provenance.

### IMP-exchange-TestBuild\_BodyFencesAreAllowed-45faf1f: TestBuild\_BodyFencesAreAllowed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 270
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_BodyFencesAreAllowed covers the other side of the heading rule: a
fenced Markdown example in a body is prose, not structure, including a fence
nested inside a longer one.

### IMP-exchange-TestBuild\_BodyProseWithBreaks-ae8dc46: TestBuild\_BodyProseWithBreaks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 286
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_BodyProseWithBreaks covers prose the heading rule must not touch: a
thematic break after a list item, after a blockquote, and after an indented
code block is not a setext underline.

### IMP-exchange-TestBuild\_IsRepeatable-e931654: TestBuild\_IsRepeatable
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 310
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_IsRepeatable pins that rendering does not mutate the bundle: the
provenance attribute it injects must not leak into the caller's fields, which
are reserved for producers.

### IMP-exchange-TestBuild\_RequiredAcceptsWriterOwnedAttributes-1c57d4c: TestBuild\_RequiredAcceptsWriterOwnedAttributes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 325
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_RequiredAcceptsWriterOwnedAttributes covers required: the renderer
always writes status and trace, so requiring them can never fail.

### IMP-exchange-TestBuild\_RequiredRejectsConditionallyWrittenAttribute-9011cb0: TestBuild\_RequiredRejectsConditionallyWrittenAttribute
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 340
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_RequiredRejectsConditionallyWrittenAttribute pins the attribute
table's `written` column: x-reqmd.source-status is written only for a
requirement whose status fell back to a mapped value, so requiring it still
fails for the rest of the document.

### IMP-exchange-TestBuild\_RejectsNullValues-761680a: TestBuild\_RejectsNullValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 352
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_RejectsNullValues pins the null rule: the writer cannot emit a null,
so a null value or list item is a problem instead of a silently dropped one.

### IMP-exchange-TestBuild\_ReportsTruncation-2f56ea9: TestBuild\_ReportsTruncation
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 377
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_ReportsTruncation pins the cap's notice: a producer must learn that
the list it got is incomplete.

### IMP-exchange-TestBuild\_ProblemOrderIsStable-619213d: TestBuild\_ProblemOrderIsStable
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 390
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_ProblemOrderIsStable pins determinism: the same bundle must report
the same violations in the same order, or the cap hides a random subset.

### IMP-exchange-TestBuild\_SchemaOnlyDocument-3ae4b47: TestBuild\_SchemaOnlyDocument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 406
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_SchemaOnlyDocument covers a document without items.

### IMP-exchange-TestBuild\_DecodeRejectsUnknownFields-42e71c2: TestBuild\_DecodeRejectsUnknownFields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 416
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestBuild\_ItemTreeKeepsInputOrder-82fb12a: TestBuild\_ItemTreeKeepsInputOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 424
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestBuild\_BatchesViolations-6858d71: TestBuild\_BatchesViolations
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 441
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_BatchesViolations is the core producer-facing guarantee: every
violation is reported in one run instead of one at a time.

### IMP-exchange-TestBuild\_ValidationRules-5c56e6f: TestBuild\_ValidationRules
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 463
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-nestItems-5ea8ad8: nestItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 745
x-reqmd.symbol-kind: function
trace: []
```

nestItems builds a chain of sections deep enough to exceed the render budget.

### IMP-exchange-TestDecodeRejectsDeepNesting-4e1659c: TestDecodeRejectsDeepNesting
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 752
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestDecodeRejectsTrailingData-e75bfe0: TestDecodeRejectsTrailingData
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 770
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestBuild\_IsIdempotent-929e54c: TestBuild\_IsIdempotent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 780
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_IsIdempotent verifies byte-determinism: the same bundle renders the
same bytes, so re-running an import is a no-op.

### IMP-exchange-TestBuild\_RenderedIDMustRoundTripThroughHeading-673af54: TestBuild\_RenderedIDMustRoundTripThroughHeading
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 820
x-reqmd.symbol-kind: function
trace: []
```

TestBuild_RenderedIDMustRoundTripThroughHeading pins the renderer's half of
the heading grammar: reqmd reads a requirement ID by cutting the heading text
at the first ": ", so an ID that contains one, or that starts with
whitespace, is read back as a different ID. Accepting such a bundle would
make `reqmd-import` report success on a tree `reqmd check` then rejects.

### IMP-exchange-TestValidationError\_ListsEveryProblem-fbe4c3d: TestValidationError\_ListsEveryProblem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/build_test.go
x-reqmd.source-line: 862
x-reqmd.symbol-kind: function
trace: []
```

TestValidationError_ListsEveryProblem pins the report shape producers rely on.

## reqmd-import/exchange/exchange.go
### IMP-exchange-SchemaURL-f088c9e: SchemaURL
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: const
trace: []
```

SchemaURL is the value a bundle must declare in its "$schema" field. It is
also the identity of the format: a breaking change moves to a new URL
instead of growing an in-place version.

### IMP-exchange-TraceRefPattern-9560282: TraceRefPattern
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: var
trace: []
```

TraceRefPattern is the grammar reqmd requires of every trace ref, including
the ones this renderer derives from a link. It is duplicated from
github.com/dVoo/reqmd/internal/schema (builtin.go) because reqmd-import is a
separate module that must not link reqmd core; internal/schema's test asserts
both patterns are the same string, so a change there fails loudly there.

### IMP-exchange-IsTraceRef-10cd84c: IsTraceRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: function
trace: []
```

IsTraceRef reports whether s is a trace ref reqmd accepts. Refs and resolved
links are checked against it before anything is written: a ref outside the
grammar makes the rendered tree invalid, and reqmd would only say so after
the import had already "succeeded".

### IMP-exchange-KindRequirement-90a4237: KindRequirement
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: const
trace: []
```

Item kinds. A requirement renders a heading plus a reqmd block and takes part
in validation, tracing and coverage; a section renders structure only.

### IMP-exchange-KindSection-131ac5b: KindSection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: const
trace: []
```

Item kinds. A requirement renders a heading plus a reqmd block and takes part
in validation, tracing and coverage; a section renders structure only.

### IMP-exchange-GeneratedMarker-9ae37a9: GeneratedMarker
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 48
x-reqmd.symbol-kind: const
trace: []
```

GeneratedMarker is the HTML-comment sentinel embedded in the header of every
generated file. The write path uses it to distinguish generated content from
hand-authored content in the same tree, so a hand-authored file is never
clobbered.

### IMP-exchange-File-5295fbc: File
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 51
x-reqmd.symbol-kind: type
trace: []
```

File is one rendered output file, relative to the output root.

### IMP-exchange-maxDepth-8eb5541: maxDepth
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: const
trace: []
```

maxDepth bounds bundle nesting at decode time. The renderer separately
rejects anything deeper than six heading levels; this guard only keeps a
hostile bundle from exhausting the stack.

### IMP-exchange-Bundle-18665d2: Bundle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 63
x-reqmd.symbol-kind: type
trace: []
```

Bundle is the top-level exchange document: the documents to render, in
output order.

### IMP-exchange-Document-dfafec7: Document
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: type
trace: []
```

Document describes one reqmd document directory: one schema.yaml plus, when
it has items, one .md file.

### IMP-exchange-XReqmd-eb3fed7: XReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: type
trace: []
```

XReqmd is every reqmd-specific decision for one document. A producer that
only knows the neutral part of the format omits it.

### IMP-exchange-Upstream-39ed6e7: Upstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 117
x-reqmd.symbol-kind: type
trace: []
```

Upstream is a document's x-reqmd.upstream block.

### IMP-exchange-Item-095f5f1: Item
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 124
x-reqmd.symbol-kind: type
trace: []
```

Item is one content item. Nesting replaces a parent pointer entirely: a child
cannot reference a missing parent, cannot be listed before it, and cannot
form a cycle.

### IMP-exchange-Decode-a1934ec: Decode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 155
x-reqmd.symbol-kind: function
trace: []
```

Decode reads one exchange bundle. Unknown fields are rejected so a producer
typo fails loudly instead of silently dropping data, and nesting deeper than
maxDepth is refused before it can exhaust the stack.

### IMP-exchange-checkNesting-2671524: checkNesting
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/exchange.go
x-reqmd.source-line: 177
x-reqmd.symbol-kind: function
trace: []
```

checkNesting rejects a bundle nested deeper than maxDepth.

## reqmd-import/exchange/fixtures\_test.go
### IMP-exchange-schemaPath-fbc19b6: schemaPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/fixtures_test.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

schemaPath is the published contract this format claims to implement. The
fixtures below are the shared corpus a third-party producer can copy: every
valid bundle must satisfy both the schema (shape) and Build (semantics), and
every invalid bundle names the rule it breaks.

### IMP-exchange-validFixtures-200e162: validFixtures
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/fixtures_test.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: var
trace: []
```

validFixtures must pass the schema and Build.

### IMP-exchange-invalidFixtures-ed4f6df: invalidFixtures
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/fixtures_test.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: var
trace: []
```

invalidFixtures must be rejected, at decode time (unknown or reserved field,
nesting guard) or at build time (missing required field, bad grammar,
duplicate key). TestFixtures_InvalidBundlesAreRejected asserts only that: which
rule each one breaks, and the wording of its message, is the fixture's own
business — the corpus's job is that the published schema and the renderer
agree about what is legal, not to restate every error here.

### IMP-exchange-TestFixtures\_SchemaAcceptsValidBundles-86a7784: TestFixtures\_SchemaAcceptsValidBundles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/fixtures_test.go
x-reqmd.source-line: 71
x-reqmd.symbol-kind: function
trace: []
```

TestFixtures_SchemaAcceptsValidBundles is the neutrality check: the published
schema alone accepts every well-formed bundle, with no Go-specific knowledge.

### IMP-exchange-TestFixtures\_ValidBundlesBuild-54be37a: TestFixtures\_ValidBundlesBuild
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/fixtures_test.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: function
trace: []
```

TestFixtures_ValidBundlesBuild verifies every valid fixture renders.

### IMP-exchange-TestFixtures\_InvalidBundlesAreRejected-a84c3e7: TestFixtures\_InvalidBundlesAreRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/fixtures_test.go
x-reqmd.source-line: 122
x-reqmd.symbol-kind: function
trace: []
```

TestFixtures_InvalidBundlesAreRejected verifies the corpus's negative half:
nothing in it renders. A rejection at decode time (unknown field, nesting
guard) counts the same as one at build time — both are loud.

### IMP-exchange-TestFixtures\_PublishedSchemaPinsTheTraceGrammar-45e7bbb: TestFixtures\_PublishedSchemaPinsTheTraceGrammar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/fixtures_test.go
x-reqmd.source-line: 141
x-reqmd.symbol-kind: function
trace: []
```

TestFixtures_PublishedSchemaPinsTheTraceGrammar keeps the third copy of the
trace-ref grammar honest: the renderer's copy is bound to reqmd's built-in by
internal/schema's test, and the published schema is bound to the renderer's
copy here. Otherwise a producer validating against schema.json could be told
the opposite of what the renderer accepts.

### IMP-exchange-readFixture-e1b130f: readFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/fixtures_test.go
x-reqmd.source-line: 168
x-reqmd.symbol-kind: function
trace: []
```

readFixture loads one fixture from the corpus.

## reqmd-import/exchange/golden\_test.go
### IMP-exchange-updateGolden-5c0b746: updateGolden
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/golden_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: var
trace: []
```

updateGolden rewrites testdata/golden from the current renderer.

### IMP-exchange-goldenRoot-eecc577: goldenRoot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/golden_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: const
trace: []
```

### IMP-exchange-TestRenderGolden-58effdf: TestRenderGolden
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/golden_test.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace: []
```

TestRenderGolden pins the rendered Markdown/YAML for every valid bundle: the
file set, the bytes, and therefore the heading levels, attribute order,
quoting and generated marker. It is the writer's byte gate; regenerate with
`go test ./reqmd-import/exchange -update` only for an intended output change.

### IMP-exchange-TestRenderGoldenStatusMap-5cefbe5: TestRenderGoldenStatusMap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/golden_test.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: function
trace: []
```

TestRenderGoldenStatusMap pins the renderer's status-mapping option, which the
default render above cannot exercise: a mapped status replaces the value and
leaves no provenance attribute, and the mapping extends the document's status
enum. Its golden is the same fixture rendered through the map.

### IMP-exchange-renderGoldenBundle-dfccb87: renderGoldenBundle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/golden_test.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: function
trace: []
```

renderGoldenBundle renders one valid fixture with the given options into
testdata/golden/<dir>/ and pins the sorted file set and every file's bytes.

### IMP-exchange-goldenFiles-578f752: goldenFiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/golden_test.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: function
trace: []
```

goldenFiles lists the committed rendered files of one bundle, relative to its
golden directory.

## reqmd-import/exchange/index.go
### IMP-exchange-itemRef-94b8056: itemRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/index.go
x-reqmd.source-line: 9
x-reqmd.symbol-kind: type
trace: []
```

### IMP-exchange-docIndex-3cf0fc0: docIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/index.go
x-reqmd.source-line: 24
x-reqmd.symbol-kind: type
trace: []
```

docIndex is what the rest of the run knows about one document before any
content rule runs: where it writes, how its IDs are formed, what qualifies a
ref to it, and every key it defines.

#### IMP-exchange-item-636949b: item
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/index.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: method
trace: []
```

item returns the indexed ref of a key.

### IMP-exchange-known-1a2cec7: known
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/index.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: method
trace: []
```

known reports whether document i owns its key, so the rules that depend on it
should run: a document without a key cannot be linked to or named, and the
duplicate-key rule already reported the second holder of a repeated key.

### IMP-exchange-validate-3741726: validate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/index.go
x-reqmd.source-line: 66
x-reqmd.symbol-kind: method
trace: []
```

validate reports every violation and returns the files the bundle renders to.

### IMP-exchange-indexDocuments-d5d9f0a: indexDocuments
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/index.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: method
trace: []
```

indexDocuments is the identity pass: it decides every document's key, output
path and ref qualifier, and indexes every item key, before a content rule runs.
A content rule may reference another document (a link, a bundle-wide ID
collision), so the index has to be complete first — that is the second walk
this pipeline cannot avoid.

### IMP-exchange-indexDocKeys-3f0580e: indexDocKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/index.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: method
trace: []
```

indexDocKeys checks document key identity and records each document's x-reqmd
identity fields.

### IMP-exchange-indexOutputPaths-0de33ab: indexOutputPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/index.go
x-reqmd.source-line: 129
x-reqmd.symbol-kind: method
trace: []
```

indexOutputPaths resolves where each document writes. A document claims one
directory: schema.yaml is a fixed name, so a shared directory is always a
collision, and distinct directories always give distinct .md paths. Only a
document that owns its key takes part in the claim, so a duplicate document key
is not also reported as a second writer of the first one's files.

### IMP-exchange-indexDocIdentities-dfa63ec: indexDocIdentities
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/index.go
x-reqmd.source-line: 162
x-reqmd.symbol-kind: method
trace: []
```

indexDocIdentities resolves what qualifies a ref to each document and rejects
the identity reqmd resolves refs through tree-wide: two documents may not share
an id-prefix or a document-id.

### IMP-exchange-indexItems-6ed7ad0: indexItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/index.go
x-reqmd.source-line: 201
x-reqmd.symbol-kind: method
trace: []
```

indexItems is the item walk of the identity pass: it records each key's kind,
rendered ID and path, so a link resolves to the exact ref it renders as and a
duplicate rendered ID is caught before anything is written. A requirement ID is
the document prefix joined with the key, here and nowhere else.

## reqmd-import/exchange/outline\_test.go
### IMP-exchange-outlineHeading-a41963a: outlineHeading
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/outline_test.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: type
trace: []
```

This file holds the structural assertions the rendering tests use instead of
substring matching. A rendered document is asserted through its outline —
heading level, heading text, and the parsed reqmd block — so a change in
formatting (spacing, quoting style, key order) does not break a test that is
really about structure, while a change in nesting or identity does.
outlineHeading is one rendered heading.

### IMP-exchange-outline-e94c7e4: outline
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/outline_test.go
x-reqmd.source-line: 26
x-reqmd.symbol-kind: function
trace: []
```

outline parses a rendered document into its headings. It only understands the
shape the renderer produces (ATX headings, opaque ```yaml reqmd blocks), which is
exactly what the assertions need.

### IMP-exchange-atxLevel-450428d: atxLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/outline_test.go
x-reqmd.source-line: 63
x-reqmd.symbol-kind: function
trace: []
```

atxLevel parses "### Text" into its level and text.

### IMP-exchange-heading-c8a7344: heading
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/outline_test.go
x-reqmd.source-line: 76
x-reqmd.symbol-kind: function
trace: []
```

heading returns the outline entry whose text contains want, failing when it
is absent or ambiguous.

### IMP-exchange-attrString-c97aca4: attrString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/outline_test.go
x-reqmd.source-line: 95
x-reqmd.symbol-kind: function
trace: []
```

attrString reads a string attribute from a parsed heading.

### IMP-exchange-attrList-6998c75: attrList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/outline_test.go
x-reqmd.source-line: 109
x-reqmd.symbol-kind: function
trace: []
```

attrList reads a list attribute from a parsed heading.

## reqmd-import/exchange/render.go
### IMP-exchange-renderedItem-6283f68: renderedItem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: type
trace: []
```

renderedItem is one resolved item, ready to render: its heading depth, its
final reqmd ID (requirements only), the trace refs, and the remaining
reqmd-block entries.

#### IMP-exchange-isRequirement-94c4749: isRequirement
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 28
x-reqmd.symbol-kind: method
trace: []
```

isRequirement reports whether the item renders a reqmd block. Only an
explicit KindSection makes a section: the zero value is a requirement, so an
item built without a kind can never silently lose its reqmd block.

### IMP-exchange-writeDocumentHead-98ba726: writeDocumentHead
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: function
trace:
  - SW-IMP-005
```

reqmd:trace SW-IMP-005
writeDocumentHead writes the document header: the title, the generated marker,
then the optional preamble prose. The items follow, each rendered by renderItem
as the rules accept it.

### IMP-exchange-renderItem-aece6ed: renderItem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: function
trace: []
```

renderItem renders one item: heading, then (for a requirement) the reqmd
block, then the body. Depth is the nesting level: 0 renders "##", 1 renders
"###", and so on (reqmd accepts any heading level from h2 down). An item
without a title renders as a plain prose block, which is how the headingless
document preamble and untitled sections are represented.

The block opens with ```yaml reqmd so editors and GitHub highlight the YAML;
the parser accepts that variant and the bare ```reqmd alike.

### IMP-exchange-writeAttr-1f64372: writeAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 85
x-reqmd.symbol-kind: function
trace: []
```

writeAttr writes the reqmd-block body: status first, then the remaining
attributes in sorted key order (deterministic output), then the trace list.

### IMP-exchange-valueKind-ea79109: valueKind
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: type
trace: []
```

valueKind is the shape of an attribute value: reqmd blocks hold one scalar or
a flat list of scalars, and nothing else.

### IMP-exchange-kindBadListItem-aff6c20: kindBadListItem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 107
x-reqmd.symbol-kind: const
trace: []
```

### IMP-exchange-kindBadValue-f62bad4: kindBadValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 107
x-reqmd.symbol-kind: const
trace: []
```

### IMP-exchange-kindList-a1c3104: kindList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 107
x-reqmd.symbol-kind: const
trace: []
```

### IMP-exchange-kindScalar-1bc5010: kindScalar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 107
x-reqmd.symbol-kind: const
trace: []
```

### IMP-exchange-kindOf-2ac4c1d: kindOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 122
x-reqmd.symbol-kind: function
trace: []
```

kindOf classifies an attribute value for both the rules and the writer, so
validation cannot accept a value the writer cannot write. Scalars come back
formatted as YAML text. A null is never a scalar: the writer cannot emit it,
so accepting one would drop the attribute silently.

### IMP-exchange-scalarText-896c5e1: scalarText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 149
x-reqmd.symbol-kind: function
trace: []
```

scalarText formats one scalar value as a YAML scalar. ok is false for anything
that is not a scalar a reqmd block can carry, null included.

### IMP-exchange-writeAttrValue-98c8e5b: writeAttrValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 163
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-writeList-93326e1: writeList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 177
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-writeRefList-89cc21e: writeRefList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 189
x-reqmd.symbol-kind: function
trace: []
```

writeRefList writes a YAML block list, or `key: []` when empty.

### IMP-exchange-quoteIfNeeded-0287f10: quoteIfNeeded
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 207
x-reqmd.symbol-kind: function
trace: []
```

quoteIfNeeded formats a value as a YAML scalar that reqmd reads back
unchanged. A plain scalar is unsafe when it contains YAML punctuation, when
it has leading or trailing whitespace, or when reqmd's attr scanner
(internal/parser/attrscan.go, parseScalar) would retype it as null, a bool,
or an integer — so all of those are double-quoted with the escapes that
scanner understands. Over-quoting is harmless; under-quoting silently
changes the value's type.

### IMP-exchange-plainScalarSafe-f276fe3: plainScalarSafe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 227
x-reqmd.symbol-kind: function
trace: []
```

plainScalarSafe reports whether s can be written as a plain (unquoted) YAML
scalar without changing its meaning for reqmd's attr scanner. The retype
list must stay a superset of that scanner's parseScalar: if the scanner
starts resolving something new to a non-string, a value that this function
calls safe becomes corrupt.

### IMP-exchange-headingEscaper-27059df: headingEscaper
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 263
x-reqmd.symbol-kind: var
trace: []
```

headingEscaper escapes the characters that would start inline Markdown
inside a generated heading. A symbol or package named `__init__` would
otherwise parse as emphasis and vanish from the ID (`IMP-init-…`), breaking
the document's id-prefix. A backslash before an ASCII punctuation character
is a CommonMark escape, so the parsed heading text is identical to the
authored one.

### IMP-exchange-escapeHeading-331027d: escapeHeading
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render.go
x-reqmd.source-line: 277
x-reqmd.symbol-kind: function
trace: []
```

## reqmd-import/exchange/render\_test.go
### IMP-exchange-firstLine-9c0081a: firstLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestRenderDocument-9c0f493: TestRenderDocument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestRenderItemHeadingDepth-0ed75e2: TestRenderItemHeadingDepth
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 74
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestRenderItemFieldsDeterministic-4c1abc6: TestRenderItemFieldsDeterministic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestKindOfAgreesWithValidation-98b9e53: TestKindOfAgreesWithValidation
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 123
x-reqmd.symbol-kind: function
trace: []
```

TestKindOfAgreesWithValidation pins the shared classifier: every value the
rules accept, the writer renders, and every value they reject, it rejects too.

### IMP-exchange-TestRenderItemUnsupportedFieldType-bd7d8ec: TestRenderItemUnsupportedFieldType
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 138
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestRenderSection-7339471: TestRenderSection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 153
x-reqmd.symbol-kind: function
trace: []
```

TestRenderSection covers the two section shapes: a titled section renders a
heading with no reqmd block, and an untitled section renders as a plain prose
block (the document preamble and untitled sections use the same form).

### IMP-exchange-TestQuoteIfNeeded-b415a50: TestQuoteIfNeeded
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 175
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestQuoteIfNeededRoundTrip-ec3a163: TestQuoteIfNeededRoundTrip
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 226
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exchange-TestRenderItemEscapesHeadingMarkdown-357b7fe: TestRenderItemEscapesHeadingMarkdown
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 252
x-reqmd.symbol-kind: function
trace: []
```

TestRenderItemEscapesHeadingMarkdown pins that heading text carrying inline
Markdown metacharacters stays literal, so a package or symbol named
`__init__` keeps its underscores in the parsed ID and title.

### IMP-exchange-TestRenderItemHeadingSplitsOnTheFirstColonSpace-6faed85: TestRenderItemHeadingSplitsOnTheFirstColonSpace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 279
x-reqmd.symbol-kind: function
trace: []
```

TestRenderItemHeadingSplitsOnTheFirstColonSpace pins the heading grammar the
exchange validator relies on: reqmd reads a requirement ID as the heading
text before the first ": ", so the writer must emit exactly that separator
and must leave a bare colon inside the ID alone (escaping it, or cutting at
the first ':', would silently change the ID reqmd reads back).

### IMP-exchange-TestWriteDocumentHeadEscapesTitle-5eebfd8: TestWriteDocumentHeadEscapesTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/exchange/render_test.go
x-reqmd.source-line: 295
x-reqmd.symbol-kind: function
trace: []
```

TestWriteDocumentHeadEscapesTitle pins the document h1 escaping: an
emphasis-like title must not lose its underscores.

