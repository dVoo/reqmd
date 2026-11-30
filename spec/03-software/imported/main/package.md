# Package: main

<!-- reqmd: generated -->

## cmd/reqmd-bench-gen/connected.go
### IMP-main-componentCount-beda948: componentCount
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

### IMP-main-ctrfBaseMS-48fc308: ctrfBaseMS
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

### IMP-main-minConnectedReqs-3cea080: minConnectedReqs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

### IMP-main-softwareFilesPerDoc-c549ad9: softwareFilesPerDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

### IMP-main-topologyClones-4a28115: topologyClones
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

### IMP-main-topologyConnected-7737caa: topologyConnected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

### IMP-main-versionEvery-72be00d: versionEvery
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

### IMP-main-softwareShare-6d68ff2: softwareShare
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: const
trace: []
```

Layer shares of -totalreqs. The test layer takes the remainder (~32%), so
the shared upper layers stay at ~18% of the corpus.

### IMP-main-stakeholderShare-310d245: stakeholderShare
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: const
trace: []
```

Layer shares of -totalreqs. The test layer takes the remainder (~32%), so
the shared upper layers stay at ~18% of the corpus.

### IMP-main-systemShare-06b73d2: systemShare
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: const
trace: []
```

Layer shares of -totalreqs. The test layer takes the remainder (~32%), so
the shared upper layers stay at ~18% of the corpus.

### IMP-main-connectedPlan-3ee511e: connectedPlan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: type
trace: []
```

connectedPlan is the requirement budget of a connected corpus.

#### IMP-main-softwareCount-1715c54: softwareCount
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 57
x-reqmd.symbol-kind: method
trace: []
```

#### IMP-main-testCount-94b0b2b: testCount
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 58
x-reqmd.symbol-kind: method
trace: []
```

#### IMP-main-reqCount-b001fd7: reqCount
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: method
trace: []
```

### IMP-main-sum-0a1a42d: sum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-planConnected-c39f674: planConnected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 74
x-reqmd.symbol-kind: function
trace: []
```

planConnected splits total into the V-model layers over `components`
software/test pairs.

### IMP-main-splitEven-f0f854e: splitEven
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 86
x-reqmd.symbol-kind: function
trace: []
```

splitEven divides n over k buckets, giving the first n%k buckets one extra.

### IMP-main-generatedReq-0da32f9: generatedReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 100
x-reqmd.symbol-kind: type
trace: []
```

generatedReq is one requirement of a layer. Version is recorded here (as
well as being written to the block) because a downstream trace ref needs it
to decide whether it carries a ~1 pin.

### IMP-main-connectedOptions-cd9c1e9: connectedOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 111
x-reqmd.symbol-kind: type
trace: []
```

connectedOptions shapes a connected corpus. Every zero value reproduces the
default layout byte for byte, so the defaults stay the benchmark baseline the
other bench results were captured against.

#### IMP-main-components-05ece09: components
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 123
x-reqmd.symbol-kind: method
trace: []
```

components is the software/test pair count the option implies: the two shared
upper documents plus one pair per component is the document-dir count.

#### IMP-main-softwareDir-ee77707: softwareDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 134
x-reqmd.symbol-kind: method
trace: []
```

softwareDir and testDir are the document directories of the c-th (0-based)
component. With CollideLeaf each document sits one level deeper under a leaf
name its whole layer shares (…/comp-001/spec, …/comp-001/tests), which is the
a/tests-versus-b/tests shape that breaks filepath.Base-based export paths.

#### IMP-main-testDir-391d9b4: testDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 142
x-reqmd.symbol-kind: method
trace: []
```

#### IMP-main-fileNames-3282281: fileNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 163
x-reqmd.symbol-kind: method
trace: []
```

fileNames returns a document's .md file names: the given defaults, or N
numbered parts when -files-per-doc is set (zero padded, so file order is
lexical order).

#### IMP-main-renderReqs-c6b9dc8: renderReqs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 382
x-reqmd.symbol-kind: method
trace: []
```

renderReqs splits reqs over len(fileNames) Markdown files; the document title
goes into the first file.

#### IMP-main-renderReq-0ba376b: renderReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 409
x-reqmd.symbol-kind: method
trace: []
```

renderReq renders the i-th requirement in the layout reqmd expects: the reqmd
block directly after the heading (a prose gap would make it a section), then a
body with a rationale line. With Prose, a prose chunk precedes the heading, so
it lands in the previous requirement's body (or in the document preamble).

#### IMP-main-softwareSchema-2e33b6b: softwareSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 602
x-reqmd.symbol-kind: method
trace: []
```

softwareSchema and testSchema render the c-th (0-based) component's schema;
{comp} is the zero-padded component number and {upstream} the upstream source
entry that points at the document this schema belongs to.

#### IMP-main-testSchema-dbb9496: testSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 609
x-reqmd.symbol-kind: method
trace: []
```

### IMP-main-relSource-68d1af4: relSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 152
x-reqmd.symbol-kind: function
trace: []
```

relSource renders an x-reqmd upstream source entry pointing from doc `from`
to doc `to`, relative to the declaring document and directory-terminated.

### IMP-main-generatedDoc-fd0f7e7: generatedDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 175
x-reqmd.symbol-kind: type
trace: []
```

generatedDoc is one document directory: schema.yaml plus its Markdown files.

### IMP-main-generatedFile-f1ec57d: generatedFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 181
x-reqmd.symbol-kind: type
trace: []
```

### IMP-main-writeConnected-b677248: writeConnected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 189
x-reqmd.symbol-kind: function
trace: []
```

writeConnected generates a connected corpus under dst and, when
opts.Results is set, a CTRF report covering the test layer there. It returns
the requirement budget it generated.

### IMP-main-softwareDocID-eef37d2: softwareDocID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 332
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-componentOf-1fd5bb4: componentOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 338
x-reqmd.symbol-kind: function
trace: []
```

componentOf maps a flat requirement index back to (component, index within
component) for a per-component split.

### IMP-main-coverUpstream-2d39e1c: coverUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 353
x-reqmd.symbol-kind: function
trace: []
```

coverUpstream returns the upstream indexes the i-th of `downstream`
requirements traces to: its contiguous share of the `upstream` range.
Every downstream requirement therefore has at least one outbound trace and
every upstream requirement has at least one inbound trace, in both
directions of fan-out — which is what keeps the corpus coverage-clean.

### IMP-main-priorities-0112f6e: priorities
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 365
x-reqmd.symbol-kind: var
trace: []
```

### IMP-main-isVersioned-b39d82b: isVersioned
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 369
x-reqmd.symbol-kind: function
trace: []
```

isVersioned reports whether the n-th (1-based) requirement of a layer
declares `version: 1`.

### IMP-main-ref-ca78e9b: ref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 373
x-reqmd.symbol-kind: function
trace: []
```

ref renders the qualified trace reference to an upstream requirement, with a
~1 pin when that requirement is versioned so the pin is current.

### IMP-main-proseChunk-95c4e66: proseChunk
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 437
x-reqmd.symbol-kind: function
trace: []
```

proseChunk is one realistic Markdown prose chunk: the constructs a
hand-written document mixes into its body, all of them legal CommonMark and
none of them a requirement heading. It is deterministic in i so a generated
corpus is reproducible byte for byte.

### IMP-main-writeDoc-49f308d: writeDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 467
x-reqmd.symbol-kind: function
trace: []
```

writeDoc writes one document directory. Generated corpora are private to the
exporting user.

### IMP-main-ctrfReport-bf9b8d7: ctrfReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 485
x-reqmd.symbol-kind: type
trace: []
```

CTRF report subset. Only the fields reqmd's loader reads are meaningful;
`extra.x-reqmd.id` binds a test to the measure it verifies
(internal/verify/ctrf.go).

### IMP-main-ctrfResults-4eb8651: ctrfResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 489
x-reqmd.symbol-kind: type
trace: []
```

### IMP-main-ctrfTool-69c6ceb: ctrfTool
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 495
x-reqmd.symbol-kind: type
trace: []
```

### IMP-main-ctrfSummary-d36af77: ctrfSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 499
x-reqmd.symbol-kind: type
trace: []
```

### IMP-main-ctrfTest-78bab91: ctrfTest
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 510
x-reqmd.symbol-kind: type
trace: []
```

### IMP-main-writeCTRFResults-c0ad640: writeCTRFResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 522
x-reqmd.symbol-kind: function
trace: []
```

writeCTRFResults writes one passing test per measure ID, with deterministic
millisecond timings.

### IMP-main-stakeholderSchema-0dea4b9: stakeholderSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 559
x-reqmd.symbol-kind: const
trace: []
```

### IMP-main-systemSchema-990f1ec: systemSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 577
x-reqmd.symbol-kind: const
trace: []
```

### IMP-main-softwareSchemaTemplate-9245356: softwareSchemaTemplate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 616
x-reqmd.symbol-kind: const
trace: []
```

### IMP-main-testSchemaTemplate-e788f23: testSchemaTemplate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected.go
x-reqmd.source-line: 640
x-reqmd.symbol-kind: const
trace: []
```

## cmd/reqmd-bench-gen/connected\_test.go
### IMP-main-TestPlanConnectedSplitsTotalExactly-d9632a3: TestPlanConnectedSplitsTotalExactly
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: function
trace: []
```

TestPlanConnectedSplitsTotalExactly guards the layer budget: the corpus must
hit -totalreqs exactly, with the shared upper layers at ~15-20% of it.

### IMP-main-TestWriteConnectedRejectsTinyTotal-983ab78: TestWriteConnectedRejectsTinyTotal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestWriteConnectedCorpus-2c3bd0c: TestWriteConnectedCorpus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: function
trace: []
```

TestWriteConnectedCorpus asserts the structural soundness the connected
topology promises: the layout, unique IDs, resolvable qualified traces,
current version pins, required attributes, in/out connectivity above the
leaf layer, and a CTRF report covering the test layer one-to-one.

### IMP-main-TestRunClonesRewritesCopy-805ab5d: TestRunClonesRewritesCopy
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: function
trace: []
```

TestRunClonesRewritesCopy pins the clones topology, which now runs behind the
-topology dispatch: each copy still gets its own tag on IDs and id-prefix.

### IMP-main-assertSchemaDoc-69fd417: assertSchemaDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 130
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-corpusReq-db5b2c6: corpusReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 138
x-reqmd.symbol-kind: type
trace: []
```

corpusReq is one requirement as reqmd would read it from the generated tree.

### IMP-main-generatedCorpus-35dfb8f: generatedCorpus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 148
x-reqmd.symbol-kind: type
trace: []
```

generatedCorpus is a structural view of a generated tree.

### IMP-main-readCorpus-8ced7f6: readCorpus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 155
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-parseReqFile-2ca44bd: parseReqFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 199
x-reqmd.symbol-kind: function
trace: []
```

parseReqFile reads requirement headings and their reqmd block. It is
deliberately strict: a generated file that does not follow the layout reqmd
expects (block directly after the heading) fails here.

### IMP-main-checkConnectedCorpus-288c6fd: checkConnectedCorpus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 240
x-reqmd.symbol-kind: function
trace: []
```

checkConnectedCorpus asserts trace resolution, connectivity, required
attributes and current version pins for a whole generated corpus.

### IMP-main-requiredAttrs-82b8b35: requiredAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 304
x-reqmd.symbol-kind: function
trace: []
```

requiredAttrs returns the schema-required attributes of a layer.

### IMP-main-checkTraceRef-b732680: checkTraceRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 318
x-reqmd.symbol-kind: function
trace: []
```

checkTraceRef asserts a trace ref resolves to a requirement in the document
its qualified prefix names, and that its pin is current.

### IMP-main-assertCTRFResults-896a98b: assertCTRFResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 341
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-splitRef-f6a56db: splitRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 384
x-reqmd.symbol-kind: function
trace: []
```

splitRef splits "doc-id/ID~N" into its document-id (empty for an unqualified
ref), its bare ID and its pin (0 when unpinned).

### IMP-main-bareID-d27617f: bareID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 396
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-flowList-20f507a: flowList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 402
x-reqmd.symbol-kind: function
trace: []
```

flowList parses a YAML flow sequence value like "[A, B]".

### IMP-main-yamlScalar-86aa991: yamlScalar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 411
x-reqmd.symbol-kind: function
trace: []
```

yamlScalar returns the value of a top-level-or-nested `key: value` line.

### IMP-main-readFile-8d5d17c: readFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 420
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-writeFile-acd3d7b: writeFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 429
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestWriteConnectedIsDeterministic-6c5e802: TestWriteConnectedIsDeterministic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 438
x-reqmd.symbol-kind: function
trace: []
```

TestWriteConnectedIsDeterministic guards reproducible corpora: two runs must
produce byte-identical trees and CTRF reports.

### IMP-main-listFiles-5faaee1: listFiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 463
x-reqmd.symbol-kind: function
trace: []
```

listFiles returns every file under root as a slash path relative to root.

### IMP-main-TestConnectedOptionsDefaults-99c1c2b: TestConnectedOptionsDefaults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 487
x-reqmd.symbol-kind: function
trace: []
```

TestConnectedOptionsDefaults pins the zero options to the historical layout:
every new option must be inert unless it is set, or the corpora the earlier
bench results were captured against silently change.

### IMP-main-TestWriteConnectedFilesPerDoc-f6c5328: TestWriteConnectedFilesPerDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 508
x-reqmd.symbol-kind: function
trace: []
```

TestWriteConnectedFilesPerDoc asserts -files-per-doc splits every document's
requirements over that many .md files without changing the requirement budget.

### IMP-main-TestWriteConnectedCollidingLeaves-4eec2f5: TestWriteConnectedCollidingLeaves
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 553
x-reqmd.symbol-kind: function
trace: []
```

TestWriteConnectedCollidingLeaves asserts -collide-leaf nests every document
under a layer-shared leaf name while its upstream sources still resolve — the
failure mode is a relative source depth that no longer reaches the parent
document, which silently disables the boundary and coverage checks.

### IMP-main-TestWriteConnectedProse-fc0d81f: TestWriteConnectedProse
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/connected_test.go
x-reqmd.source-line: 600
x-reqmd.symbol-kind: function
trace: []
```

TestWriteConnectedProse asserts -prose emits the Markdown constructs the
corpus exists to exercise, and that reqmd still reads exactly the planned
requirements from it: prose must never turn a requirement into a section.

## cmd/reqmd-bench-gen/main.go
### IMP-main-attrFence-16ccbea: attrFence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: const
trace: []
```

attrFence and attrFenceAlt mark a requirement heading in the generated
Markdown; the bare form is what the generator itself writes.

### IMP-main-attrFenceAlt-a43fbc9: attrFenceAlt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: const
trace: []
```

attrFence and attrFenceAlt mark a requirement heading in the generated
Markdown; the bare form is what the generator itself writes.

### IMP-main-placeholderFmt-37c3dfa: placeholderFmt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 57
x-reqmd.symbol-kind: const
trace: []
```

### IMP-main-outputDirPerm-cfba3d4: outputDirPerm
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: const
trace: []
```

Generated corpora are private to the exporting user.

### IMP-main-outputFilePerm-baa63e3: outputFilePerm
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: const
trace: []
```

Generated corpora are private to the exporting user.

### IMP-main-main-93bd65b: main
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 65
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-usage-c5fdbcd: usage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 129
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-runClones-fd41be1: runClones
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 137
x-reqmd.symbol-kind: function
trace: []
```

runClones emits `copies` renamed copies of the source tree under dst.

### IMP-main-hasAttrBlock-dfc2c6e: hasAttrBlock
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 231
x-reqmd.symbol-kind: function
trace: []
```

hasAttrBlock reports whether the heading on line i is followed by an
`reqmd` fence, which is what makes it a requirement heading.

### IMP-main-rewriteTree-0a497be: rewriteTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 242
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-replicatePerDoc-aa9b58a: replicatePerDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 289
x-reqmd.symbol-kind: function
trace: []
```

replicatePerDoc walks each top-level doc dir in `root` and, for every
.md file, repeats the requirement blocks `multiplier - 1` more times.
Each repeated block has its IDs and trace references rewritten to keep
the trace graph connected.

### IMP-main-expandContent-2e9ff07: expandContent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 343
x-reqmd.symbol-kind: function
trace: []
```

expandContent extracts the frontmatter, the preamble, and the heading
blocks from `body`, then concatenates `multiplier` copies of the heading
blocks. The first copy uses the original IDs; subsequent copies have
their IDs and references rewritten.

### IMP-main-splitOnH2-aacd271: splitOnH2
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 374
x-reqmd.symbol-kind: function
trace: []
```

splitOnH2 splits body on lines starting with "## ". The first chunk
includes the preamble (possibly empty); subsequent chunks start with
"## " (preserved as their first line).

### IMP-main-rewriteBlockForCopy-d34487f: rewriteBlockForCopy
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 396
x-reqmd.symbol-kind: function
trace: []
```

rewriteBlockForCopy returns a copy of `block` with the heading ID
rewritten to have a "_c<copyIdx>" suffix, and the `trace:` and
`requires-trace-from:` lines rewritten to point at the renamed IDs.
Other fields are left untouched (we don't want to corrupt enum values
like `process: SYS` or `status: approved`).

### IMP-main-rewriteIDListInPlace-239c077: rewriteIDListInPlace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 448
x-reqmd.symbol-kind: function
trace: []
```

rewriteIDListInPlace rewrites each ID token in a comma-separated list
like "SYS-001, stakeholder/SYS-001~3" by appending `suffix` to the ID
portion.

### IMP-main-applyRewrite-bf0dc4a: applyRewrite
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main.go
x-reqmd.source-line: 475
x-reqmd.symbol-kind: function
trace: []
```

applyRewrite is the per-copy rename pass. Same as rewriteBlockForCopy
in spirit but operates on the whole file body and uses the per-copy
rename map (e.g. "SYS-001" -> "T00-SYS-001").

## cmd/reqmd-bench-gen/main\_test.go
### IMP-main-TestHeadingIDReMatchesRequirementHeadingLevels-e509041: TestHeadingIDReMatchesRequirementHeadingLevels
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main_test.go
x-reqmd.source-line: 7
x-reqmd.symbol-kind: function
trace: []
```

The source spec keeps most requirement IDs on h3/h4 headings, so every
heading level the parser accepts as a requirement must be discovered.

### IMP-main-TestApplyRewritePreservesHeadingLevel-545c287: TestApplyRewritePreservesHeadingLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main_test.go
x-reqmd.source-line: 45
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestApplyRewriteTagsSchemaPrefixOnce-37b9fa1: TestApplyRewriteTagsSchemaPrefixOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main_test.go
x-reqmd.source-line: 56
x-reqmd.symbol-kind: function
trace: []
```

A document's declared prefix must receive the copy tag exactly once. Tagging
it twice makes every requirement in that document fail validation.

### IMP-main-TestRewriteBlockForCopyPreservesHeadingLevel-9cd553c: TestRewriteBlockForCopyPreservesHeadingLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main_test.go
x-reqmd.source-line: 65
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestRewriteBlockForCopySkipsProseHeading-6186a62: TestRewriteBlockForCopySkipsProseHeading
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-gen/main_test.go
x-reqmd.source-line: 77
x-reqmd.symbol-kind: function
trace: []
```

A prose heading that happens to contain a dash is not a requirement and must
be repeated verbatim.

## cmd/reqmd-bench-run/ab.go
### IMP-main-comparison-0d748d3: comparison
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: type
trace: []
```

comparison is the per-command A/B summary row. Deltas are new relative to
old in percent, so negative means the new binary is faster or smaller.

### IMP-main-parityResult-6d5f192: parityResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: type
trace: []
```

parityResult is one command's untimed old-vs-new comparison. FilesEqual is
nil for commands that write no files.

#### IMP-main-ok-663737e: ok
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 58
x-reqmd.symbol-kind: method
trace: []
```

ok reports whether the two binaries agreed on this command.

### IMP-main-deltaPct-598b47b: deltaPct
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 68
x-reqmd.symbol-kind: function
trace: []
```

deltaPct is new relative to old, in percent, rounded to two decimals. A zero
baseline yields 0: a percentage against nothing would read as a huge
regression rather than as missing data.

### IMP-main-reqsPerSec-568245b: reqsPerSec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 76
x-reqmd.symbol-kind: function
trace: []
```

reqsPerSec is the throughput of one measurement, rounded to one decimal.

### IMP-main-newComparison-a45006d: newComparison
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 83
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-parseEnv-ce0ac04: parseEnv
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 102
x-reqmd.symbol-kind: function
trace: []
```

parseEnv parses "K=V,K=V" into the process environment to pass to every run.
It fails on anything that is not a K=V pair, because a typo would otherwise
silently measure the unconfigured binary.

### IMP-main-envFor-841d140: envFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 127
x-reqmd.symbol-kind: function
trace: []
```

envFor returns the child environment: nil keeps the harness environment when
no -env was given.

### IMP-main-measurePair-fc1fd1e: measurePair
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 138
x-reqmd.symbol-kind: function
trace: []
```

measurePair times both binaries on one command, alternating the order every
round so that neither side systematically runs on a colder page cache. Each
side writes to its own output directory, cleared before its timed run, so a
write-if-changed exporter cannot make the second side look faster.

### IMP-main-side-4981fe1: side
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 145
x-reqmd.symbol-kind: type
trace: []
```

### IMP-main-runParity-13f0c2e: runParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 167
x-reqmd.symbol-kind: function
trace: []
```

runParity runs both binaries once per parity command, outside the timed runs,
and compares exit codes, stdout bytes and produced files.

### IMP-main-checkParity-37a52fb: checkParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 175
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-capture-80f6b20: capture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 201
x-reqmd.symbol-kind: function
trace: []
```

capture runs one binary with stdout redirected to a temp file and returns its
exit code and the captured bytes. The file lives in the work dir and is
deleted before returning.

### IMP-main-compareStreams-a9e08a6: compareStreams
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 232
x-reqmd.symbol-kind: function
trace: []
```

compareStreams is the stdout/exit-code half of a parity check.

### IMP-main-stdoutHint-b17b938: stdoutHint
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 250
x-reqmd.symbol-kind: function
trace: []
```

stdoutHint locates the first differing byte and quotes a short excerpt of each
side, so a report says where the outputs split rather than only that they did.

### IMP-main-excerpt-29791cf: excerpt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 259
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-joinHint-11ebc7b: joinHint
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 267
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-compareTrees-0d62296: compareTrees
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 279
x-reqmd.symbol-kind: function
trace: []
```

compareTrees compares two produced output directories file by file over sorted
relative paths.

### IMP-main-dirDigest-3a72031: dirDigest
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/ab.go
x-reqmd.source-line: 309
x-reqmd.symbol-kind: function
trace: []
```

dirDigest maps every file under dir to its sha256, keyed by slash-relative
path. A missing directory digests to an empty map, so a command that writes
nothing is a visible mismatch instead of an error.

## cmd/reqmd-bench-run/main.go
### IMP-main-scale-9176ac8: scale
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: type
trace: []
```

### IMP-main-measurement-ac5778e: measurement
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: type
trace: []
```

### IMP-main-hardware-b0842f6: hardware
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 58
x-reqmd.symbol-kind: type
trace: []
```

### IMP-main-report-05e6068: report
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: type
trace: []
```

### IMP-main-peakRSS-242622f: peakRSS
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 84
x-reqmd.symbol-kind: var
trace: []
```

### IMP-main-runEnv-ee2be56: runEnv
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: var
trace: []
```

runEnv is the environment every measured and parity run inherits; nil keeps
the harness process environment (no -env given).

### IMP-main-measMeta-396b9cd: measMeta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 311
x-reqmd.symbol-kind: type
trace: []
```

measMeta is the corpus context every measurement of one command set shares.

### IMP-main-cmd-df5a3aa: cmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 321
x-reqmd.symbol-kind: type
trace: []
```

#### IMP-main-withOut-bca8fc8: withOut
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 331
x-reqmd.symbol-kind: method
trace: []
```

withOut returns the command with its output directory replaced.

### IMP-main-benchCommands-42e1ab6: benchCommands
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 341
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-parityCommands-c718051: parityCommands
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 360
x-reqmd.symbol-kind: function
trace: []
```

parityCommands are the commands whose output must not change between the two
binaries. They are JSON/CSV/markdown-stable so a byte comparison is meaningful.

### IMP-main-runParityFor-59dad45: runParityFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 372
x-reqmd.symbol-kind: function
trace: []
```

runParityFor checks both binaries once per parity command on the given corpus
and stamps the scale label into each result.

### IMP-main-measureSet-31b00f6: measureSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 383
x-reqmd.symbol-kind: function
trace: []
```

measureSet measures one command set in A/B mode when oldBin is set, logging
each command as it goes, and returns the per-binary measurements plus the A/B
comparison rows.

### IMP-main-logMeasurement-c58173c: logMeasurement
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 404
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-acc-8618327: acc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 419
x-reqmd.symbol-kind: type
trace: []
```

acc collects the per-run samples of one binary for one command.

#### IMP-main-add-675df3c: add
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 425
x-reqmd.symbol-kind: method
trace: []
```

#### IMP-main-measurement-a85d05b: measurement
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 434
x-reqmd.symbol-kind: method
trace: []
```

measurement reports the median wall time and the peak RSS across the samples.

### IMP-main-measureN-b937a80: measureN
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 461
x-reqmd.symbol-kind: function
trace: []
```

measureN runs the command `runs` times and returns a measurement with the
median wall time and the peak RSS across all runs.

### IMP-main-flagVerbose-964213a: flagVerbose
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 471
x-reqmd.symbol-kind: var
trace: []
```

### IMP-main-measureOnce-ddf35cb: measureOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 473
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-maxRSSKiB-92d61fe: maxRSSKiB
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 510
x-reqmd.symbol-kind: function
trace: []
```

maxRSSKiB converts a Rusage Maxrss value to KiB. Linux reports KiB; Darwin
and the BSDs report bytes, so an unscaled value would read 1024x too large.

### IMP-main-dirHasFiles-620e216: dirHasFiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 518
x-reqmd.symbol-kind: function
trace: []
```

dirHasFiles reports whether dir holds at least one regular file.

### IMP-main-reqHeadingRe-6de9915: reqHeadingRe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 535
x-reqmd.symbol-kind: var
trace: []
```

reqHeadingRe matches a heading that can carry a requirement ID. The dash is
required so a prose heading like "Notes" is not mistaken for an ID.

### IMP-main-scaleTargets-648bf86: scaleTargets
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 541
x-reqmd.symbol-kind: function
trace: []
```

scaleTargets turns total requirement targets into the generator's two knobs.
A copy multiplies the document tree; per-doc replication multiplies each
document's content. The corpus therefore ends up with roughly
copies x reqsPerDoc x srcDocDirs requirements, which is what is solved for.

### IMP-main-countTree-f3291b1: countTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 562
x-reqmd.symbol-kind: function
trace: []
```

countTree reports how many requirements and document directories a tree
holds, using the same rules as the parser: a document directory holds a
schema.yaml, and a requirement is a heading followed by a `reqmd` fence.

### IMP-main-hasAttrFence-27ce782: hasAttrFence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 598
x-reqmd.symbol-kind: function
trace: []
```

hasAttrFence reports whether the heading on line i opens a requirement.

### IMP-main-sampleRSS-c8fc27c: sampleRSS
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 609
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-readRSSKB-b69e42f: readRSSKB
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 625
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-collectHardware-587ae74: collectHardware
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main.go
x-reqmd.source-line: 645
x-reqmd.symbol-kind: function
trace: []
```

collectHardware gathers CPU, OS, and runtime metadata for reproducibility.

## cmd/reqmd-bench-run/main\_test.go
### IMP-main-TestDeltaPct-93836db: TestDeltaPct
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 10
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestReqsPerSec-2313a7b: TestReqsPerSec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestNewComparison-a03cf4d: TestNewComparison
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 42
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestIdenticalBinariesAreZeroDelta-f89e4ca: TestIdenticalBinariesAreZeroDelta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestParseEnv-19aa7e4: TestParseEnv
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 68
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestEnvFor-c74f020: TestEnvFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestCompareStreams-c8e7886: TestCompareStreams
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 104
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestStdoutHintPointsAtFirstDifference-c6028eb: TestStdoutHintPointsAtFirstDifference
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 132
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestCompareTrees-1cb2176: TestCompareTrees
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 142
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestParityResultOK-92c3384: TestParityResultOK
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 184
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestWithOut-3a310a2: TestWithOut
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 204
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestBenchCommandsResults-e637664: TestBenchCommandsResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 220
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestParityCommands-40f89b1: TestParityCommands
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 245
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestDirHasFiles-80dfe36: TestDirHasFiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 261
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-writeTree-8e44e6d: writeTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 278
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-TestAccMeasurement-26ac77d: TestAccMeasurement
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd-bench-run/main_test.go
x-reqmd.source-line: 291
x-reqmd.symbol-kind: function
trace: []
```

## cmd/reqmd/main.go
### IMP-main-version-610805e: version
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd/main.go
x-reqmd.source-line: 24
x-reqmd.symbol-kind: var
trace: []
```

version is overridden at release time via:

	go build -ldflags "-X main.version=v0.1.0"

When empty (dev builds), `reqmd --version` reports "(devel)".

### IMP-main-defaultGCPercent-614cbbe: defaultGCPercent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd/main.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: const
trace: []
```

run executes the command tree and returns the process exit code. Keeping it
separate from main is what lets main flush a requested profile before
exiting: os.Exit skips deferred calls.
defaultGCPercent is the GC target for a run where the user did not choose
one. Peak RSS lands near 2x the live heap at 100, which is what the 1M
requirement budget depends on: at 200 the same tree needs ~3x live heap and
blows the <=1 GB target (measured 3.03 GB at 1M). The collector is paid for
in CPU instead (~7 % of a 1M check at 100); REQMD_GOGC still overrides.

### IMP-main-run-cd4da13: run
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd/main.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: function
trace: []
```

### IMP-main-applyGCPercent-ba443b5: applyGCPercent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd/main.go
x-reqmd.source-line: 76
x-reqmd.symbol-kind: function
trace: []
```

applyGCPercent parses a REQMD_GOGC value. "off" (and Go's own -1 spelling)
disables the collector; anything unparsable leaves the default in place and
says so, instead of silently ignoring the request.

### IMP-main-startProfiles-f6501bc: startProfiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: cmd/reqmd/main.go
x-reqmd.source-line: 93
x-reqmd.symbol-kind: function
trace: []
```

startProfiles honours REQMD_CPUPROFILE and REQMD_MEMPROFILE (pprof output
paths) so a maintainer can profile a real run without a separate build. Both
are unset in normal use, and the returned stop function is a no-op then.

## reqmd-code/cmd/reqmd-code/main.go
### IMP-main-exitCode-835fae7: exitCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/cmd/reqmd-code/main.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: function
trace: []
```

exitCode maps an error to the process exit code: an error that carries one
decides (2 for an EnvError: the bytes could not be read or written), and
every other failure is a verdict about the data the run produced.

## reqmd-code/cmd/reqmd-code/main\_test.go
### IMP-main-exitCodeErr-ab4df2a: exitCodeErr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/cmd/reqmd-code/main_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: type
trace: []
```

exitCodeErr is a stand-in for any error that carries its own process code.

#### IMP-main-Error-cefd91a: Error
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/cmd/reqmd-code/main_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: method
trace: []
```

#### IMP-main-ExitCode-7310bd9: ExitCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/cmd/reqmd-code/main_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: method
trace: []
```

### IMP-main-TestExitCode-5aada47: TestExitCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/cmd/reqmd-code/main_test.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: function
trace: []
```

TestExitCode pins the contract both tool binaries share: an error carrying an
ExitCode decides it, a wrapped one is unwrapped, and everything else is a
verdict about the data (1) — never a silent 0.

