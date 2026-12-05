# Package: cli

<!-- reqmd: generated -->

## internal/cli/baseline.go
### CODE-cli-newBaselineCmd-9148414: newBaselineCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-newBaselineDiffCmd-65bc3e9: newBaselineDiffCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-baselineDiffOptions-4a003c7: baselineDiffOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline.go
x-reqmd.source-line: 71
x-reqmd.symbol-kind: type
trace: []
```

baselineDiffOptions are the flags of `baseline diff`.

### CODE-cli-runBaselineDiff-79607c8: runBaselineDiff
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline.go
x-reqmd.source-line: 77
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-checkSchemaDirsAtRefs-5aca599: checkSchemaDirsAtRefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline.go
x-reqmd.source-line: 164
x-reqmd.symbol-kind: function
trace: []
```

checkSchemaDirsAtRefs rejects an explicit --schema-dir that exists nowhere:
not in the working tree and not in either snapshot. A directory that only an
older or newer tag has is ordinary history and stays a silent skip inside the
snapshot registry, but a typo must fail like every other command fails instead
of silently reporting no schema changes.

### CODE-cli-repoRelative-18609a3: repoRelative
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline.go
x-reqmd.source-line: 186
x-reqmd.symbol-kind: function
trace: []
```

repoRelative renders dir relative to the repository root of root, reporting
false when it lies outside it (such a directory can exist in no snapshot).

### CODE-cli-gitPathExists-d381f02: gitPathExists
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline.go
x-reqmd.source-line: 214
x-reqmd.symbol-kind: function
trace: []
```

gitPathExists reports whether rel exists in ref's tree. git resolves
<ref>:<path> from the repository root, which is why repoRelative names it.

### CODE-cli-snapshotFailure-b190d03: snapshotFailure
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline.go
x-reqmd.source-line: 223
x-reqmd.symbol-kind: function
trace: []
```

snapshotFailure reports a snapshot that could not be read. A snapshot whose
content cannot be parsed is a parse error of the run (exit 2), exactly as a
check of the same tree reports it; a failure of the command itself — a missing
tag, an unreadable root, an unusable --schema-dir — stays a plain error (exit
1), so the two classes remain distinguishable.

### CODE-cli-writeDiff-ad8aba5: writeDiff
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline.go
x-reqmd.source-line: 233
x-reqmd.symbol-kind: function
trace: []
```

writeDiff renders the diff in the requested format to w.

## internal/cli/baseline\_test.go
### CODE-cli-TestBaselineDiff\_TwoTagFilter-333109c: TestBaselineDiff\_TwoTagFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_TwoTagFilter compares two tags of the repository named on
the command line and verifies --filter scopes both snapshots (RFC §3.3). A
missing second ref diffs against HEAD.

### CODE-cli-TestBaselineDiff\_FilterMatchingNothingWarns-ca2575b: TestBaselineDiff\_FilterMatchingNothingWarns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 69
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_FilterMatchingNothingWarns pins the honest report of a filter
that matches no requirement in either snapshot: the run still succeeds, but it
says so instead of reading as "the spec did not change", and the report names
the filter it ran with.

### CODE-cli-TestBaselineDiff\_DuplicateIDWarns-738b0e9: TestBaselineDiff\_DuplicateIDWarns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 112
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_DuplicateIDWarns pins the duplicate-ID warning: the diff keeps
the first declaration (the one the graph's identity uses) and reports the
duplicate once instead of dropping it silently.

### CODE-cli-baseSchema-148db59: baseSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 150
x-reqmd.symbol-kind: const
trace: []
```

baseSchema is the v1 schema of the tests below: it declares no `variant`
attribute, so a filter on `variant` is undeclared for that snapshot.

### CODE-cli-TestBaselineDiff\_FilterAttributeIntroducedInSecondTag-d014ade: TestBaselineDiff\_FilterAttributeIntroducedInSecondTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 161
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_FilterAttributeIntroducedInSecondTag pins that the filter
is compiled against the union of both snapshots: filtering on an attribute
that only the newer tag declares is the canonical use of the flag and must
diff instead of aborting. Filtering stays before diffing, so the requirement
carrying the new attribute appears as added, and the reversed diff mirrors it.

### CODE-cli-TestBaselineDiff\_RelaxedFilterWarnsOnce-9f1d4cf: TestBaselineDiff\_RelaxedFilterWarnsOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_RelaxedFilterWarnsOnce pins that --relaxed-filter renders
the compile-time warning a single time: the expression is compiled once, not
once per snapshot.

### CODE-cli-baselineBaseID-2159214: baselineBaseID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 234
x-reqmd.symbol-kind: const
trace: []
```

baselineBaseID is the canonical $id of the vendored base the tests below
compose, and composedBase is that vendored file.

### CODE-cli-baselineBase-4408081: baselineBase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 236
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-baselineLeaf-c486ecc: baselineLeaf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 250
x-reqmd.symbol-kind: const
trace: []
```

baselineLeaf composes two shared schemas: one by relative ref, one by its
canonical $id.

### CODE-cli-TestBaselineDiff\_ComposedSchemaProjection-60ed936: TestBaselineDiff\_ComposedSchemaProjection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 263
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_ComposedSchemaProjection: each snapshot compiles against its
own vendored bytes, and the schema diff compares the compiled projection, so an
edit confined to a composed base is reported. The working tree is left with a
broken base: a snapshot that read it instead of the tag's copy would fail the
whole run.

### CODE-cli-deltaSchema-0a6d9a4: deltaSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 325
x-reqmd.symbol-kind: function
trace: []
```

deltaSchema renders a schema whose projection exercises every leaf shape the
baseline diff prints: a type set that gains a branch, a required flag and an
array's items enum.

### CODE-cli-TestBaselineDiff\_SchemaDeltaShapes-1a437b5: TestBaselineDiff\_SchemaDeltaShapes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 346
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_SchemaDeltaShapes drives the shapes the docs promise through
the command: a type set that gains a member, a required flag that flips, and an
array's items enum that widens. Each is one line naming the whole set, so a
reviewer reads the change rather than an index that shifted.

### CODE-cli-TestBaselineDiff\_InRepoSchemaDirIsNotADocument-d110b9a: TestBaselineDiff\_InRepoSchemaDirIsNotADocument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 397
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_InRepoSchemaDirIsNotADocument: a --schema-dir that lives
inside the repository is a shared definition, never a document directory, and
that has to hold for the extracted snapshots too — the exclusion list is made
of snapshot paths, not working-tree ones.

### CODE-cli-brokenFilterSchema-bc4e327: brokenFilterSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 435
x-reqmd.symbol-kind: const
trace: []
```

brokenFilterSchema composes a $ref that does not resolve, so the document's
schema fails to compile.

### CODE-cli-writeBrokenSchemaSpec-f6bfe1b: writeBrokenSchemaSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 447
x-reqmd.symbol-kind: function
trace: []
```

writeBrokenSchemaSpec creates a single-document tree whose schema cannot
compile.

### CODE-cli-TestCheckCmd\_BrokenSchemaFilterExitsTwo-cfba415: TestCheckCmd\_BrokenSchemaFilterExitsTwo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 459
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_BrokenSchemaFilterExitsTwo pins the tree rule on the streamed
pipeline: a filter naming an attribute no schema declares is not an error while
a schema is broken (that error already sets exit 2), and it must not warn
either — relaxation came from the failure, not from --relaxed-filter.

### CODE-cli-TestListCmd\_BrokenSchemaFilterIsPermissive-6225b75: TestListCmd\_BrokenSchemaFilterIsPermissive
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 476
x-reqmd.symbol-kind: function
trace: []
```

TestListCmd_BrokenSchemaFilterIsPermissive is the same rule on the content-tree
pipeline: the filter compiles permissively and prints no spurious warning.

### CODE-cli-TestBaselineDiff\_UnknownSchemaDirIsAnError-f3a59b3: TestBaselineDiff\_UnknownSchemaDirIsAnError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 494
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_UnknownSchemaDirIsAnError: a --schema-dir that exists in the
working tree and in neither snapshot is a typo. Every other command exits 1 for
it, so baseline diff must too instead of silently reporting no schema changes.

### CODE-cli-TestBaselineDiff\_HistoricalSchemaDirIsSkipped-6d217ba: TestBaselineDiff\_HistoricalSchemaDirIsSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 522
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_HistoricalSchemaDirIsSkipped: a --schema-dir that a snapshot
predates (or lost) is history, not a typo, so the diff stays quiet about it.

### CODE-cli-nestedBase-02ec55d: nestedBase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 548
x-reqmd.symbol-kind: function
trace: []
```

nestedBase is the vendored base of the subdirectory tests: an $id-addressed
schema directory inside the repository, below the repository root and beside
the spec tree.

### CODE-cli-nestedLeaf-ce53618: nestedLeaf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 562
x-reqmd.symbol-kind: const
trace: []
```

nestedLeaf composes it by canonical $id, which only a registry that indexed the
schema directory resolves.

### CODE-cli-writeNestedRepo-944c0f1: writeNestedRepo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 572
x-reqmd.symbol-kind: function
trace: []
```

writeNestedRepo commits a spec tree in a repository subdirectory whose schema
composes an in-repo vendored base, and tags v1 and v2 with an enum-only change
between them. It returns the repository root; the spec root is "spec".

### CODE-cli-TestBaselineDiff\_SpecSubdirectoryInRepoSchemaDir-2e773c9: TestBaselineDiff\_SpecSubdirectoryInRepoSchemaDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 600
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_SpecSubdirectoryInRepoSchemaDir: <root> is the spec tree, a
repository subdirectory, and --schema-dir ./vendored points at a sibling of it.
The compared repository is the git work tree, so that directory is in the
repository: it is read from each snapshot, and the spec root's own subtree is
what is discovered. Reading it from the working tree instead would either miss
the enum change or abort on the broken working-tree copy below.

### CODE-cli-TestBaselineDiff\_InRepoSchemaDirOnlyAtTag-a218094: TestBaselineDiff\_InRepoSchemaDirOnlyAtTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 631
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_InRepoSchemaDirOnlyAtTag: the same layout, but the vendored
directory is gone from the working tree. It is still part of both snapshots, so
the diff reads it there; a registry that treated it as outside the repository
would keep the working-tree path and fail on a directory that exists only at the
tags.

### CODE-cli-TestBaselineDiff\_SpecRootMissingAtTag-c2dc788: TestBaselineDiff\_SpecRootMissingAtTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 654
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_SpecRootMissingAtTag: a ref that predates the spec tree has
nothing to compare, and the failure names that repository path and the ref —
never the temp directory the snapshot was extracted into — so the message
stays a snapshot discovery error a caller can act on.

### CODE-cli-TestBaselineDiff\_ParseErrorNamesNoTempPath-d1f2d1f: TestBaselineDiff\_ParseErrorNamesNoTempPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/baseline_test.go
x-reqmd.source-line: 691
x-reqmd.symbol-kind: function
trace: []
```

TestBaselineDiff_ParseErrorNamesNoTempPath: a tag whose document schema does
not compile is an ordinary parse error (exit 2) that the diff reports row by
row. Both the file and the message must be spelled the way the caller knows
the tree — the spec root, never the temp extraction directory a snapshot is
read from — or a developer cannot act on the row and the same failure looks
different on every run.

## internal/cli/check.go
### CODE-cli-newCheckCmd-22608ab: newCheckCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-checkOptions-8155555: checkOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check.go
x-reqmd.source-line: 83
x-reqmd.symbol-kind: type
trace: []
```

checkOptions carries every knob of the validation pipeline. Grouped so the
pipeline signature stays readable as flags are added.

### CODE-cli-runFactsPipeline-0f355ed: runFactsPipeline
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: function
trace: []
```

runFactsPipeline turns streamed Pass-1 facts into the validation report: the
document headers and per-requirement validation findings come from the facts,
and the trace checks run on a graph built from them.

fileParseErrors are the tree's file-level read and parse failures. They are
report rows and the run exits 2, so one unreadable or unparsable file never
swallows the whole report.

opts.ignoreCodes drops findings by their graph check code before the report
and the exit code are computed.

opts.strict, when true, makes any WARNING-level finding fail the run.

reg is the invocation's schema registry: a manual-results schema composes a
vendored $id through the same registry the tree's schemas use.

The report is streamed to w as soon as it is complete, so the whole rendered
report never sits in memory next to the graph.

### CODE-cli-validateDir-140fe1c: validateDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check.go
x-reqmd.source-line: 201
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-writeReport-5977784: writeReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check.go
x-reqmd.source-line: 256
x-reqmd.symbol-kind: function
trace: []
```

writeReport streams the report to w in text or JSON form.

## internal/cli/check\_diag\_test.go
### CODE-cli-TestCheckWarnsOnDirWithoutSchema-c59f5f5: TestCheckWarnsOnDirWithoutSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_diag_test.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace: []
```

TestCheckWarnsOnDirWithoutSchema pins the silent-skip guard: a directory that
holds .md files but no schema.yaml validates nothing, so `check` names it
instead of letting a whole document directory disappear from the report. It
stays a warning — exit code and stdout are unchanged.

### CODE-cli-TestCheckNoSchemaWarningOnCleanTree-2681f9f: TestCheckNoSchemaWarningOnCleanTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_diag_test.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: function
trace: []
```

TestCheckNoSchemaWarningOnCleanTree pins that a tree where every .md file
belongs to a document prints no such warning.

## internal/cli/check\_test.go
### CODE-cli-jsonCheckSummary-95c047d: jsonCheckSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: type
trace: []
```

jsonCheckSummary captures the parts of `check --json` output that the
filter/disjoint tests assert on.

### CODE-cli-TestCheckCmd\_FilterScopesValidation-01cdba8: TestCheckCmd\_FilterScopesValidation
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestCheckCmd\_FilterUnknownAttributeFails-fb8a60d: TestCheckCmd\_FilterUnknownAttributeFails
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 69
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestCheckCmd\_FilterSyntaxErrorFails-2976cfe: TestCheckCmd\_FilterSyntaxErrorFails
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 80
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestCheckCmd\_FilterBuiltinTraceVar-b98cd83: TestCheckCmd\_FilterBuiltinTraceVar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_FilterBuiltinTraceVar verifies the RFC §2.3 built-in
attribute `trace` is accepted by the typo check even though it is not
declared in the fixture schema.

### CODE-cli-TestCheckCmd\_DisjointCheckFlag-e752672: TestCheckCmd\_DisjointCheckFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 106
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestCheckCmd\_DisjointCheckClean-b020839: TestCheckCmd\_DisjointCheckClean
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 121
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_DisjointCheckClean verifies the disjoint check is off by
default and passes when variants overlap.

### CODE-cli-TestCheckCmd\_DisjointCheckSchemaDecl-3074657: TestCheckCmd\_DisjointCheckSchemaDecl
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_DisjointCheckSchemaDecl verifies the check is enabled via
x-reqmd.disjoint-check in schema.yaml (RFC §3.5).

### CODE-cli-TestCheckCmd\_FilterWithResults-44c63c4: TestCheckCmd\_FilterWithResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 156
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_FilterWithResults verifies the --filter + --results
interplay: a measure in the filter set reports its failing verdict even
though the synthesized RESULT node is not itself in the filter set; a
measure excluded by the filter is not reported.

### CODE-cli-TestCheckCmd\_RequiresTraceFromDocumentDefault-6e84959: TestCheckCmd\_RequiresTraceFromDocumentDefault
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 187
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_RequiresTraceFromDocumentDefault verifies the
x-reqmd.requires-trace-from document default end-to-end through schema.yaml:
a requirement without its own attribute inherits the default.

### CODE-cli-writeUnboundResultsDir-2cc8702: writeUnboundResultsDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 225
x-reqmd.symbol-kind: function
trace: []
```

writeUnboundResultsDir creates a results dir containing one CTRF report
whose test declares x-reqmd but binds to nothing (case only). Returns the
results dir path.

### CODE-cli-TestCheckCmd\_IgnoreCode-7fb5e17: TestCheckCmd\_IgnoreCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 243
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_IgnoreCode verifies unbound-result warnings surface by default
and are dropped by --ignore unbound-result.

### CODE-cli-TestCheckCmd\_RelaxedFilterAllowsUndeclared-b2dc1a6: TestCheckCmd\_RelaxedFilterAllowsUndeclared
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 281
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_RelaxedFilterAllowsUndeclared pins the --relaxed-filter
contract: an attribute present on requirements but declared in no
schema.yaml is rejected by the default typo check and accepted — with a
warning instead of an error — when the flag is set.

### CODE-cli-writeWarningOnlySpec-0800fef: writeWarningOnlySpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 320
x-reqmd.symbol-kind: function
trace: []
```

writeWarningOnlySpec creates a two-document tree whose only finding is a
WARNING: a mid-layer requirement with a broken reference. Without --strict
this is a false green in CI.

### CODE-cli-TestCheckCmd\_ReportStreamsBeforeExitError-5a344d2: TestCheckCmd\_ReportStreamsBeforeExitError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 335
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_ReportStreamsBeforeExitError pins the streaming contract of the
check pipeline: the report is written to the command's writer during the run,
and the exit-code error is returned afterwards, so no caller ever buffers a
report string just to print it. The finding must be on the writer even though
the run reports failure.

### CODE-cli-TestCheckCmd\_StrictGate-d516c6a: TestCheckCmd\_StrictGate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 365
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_StrictGate verifies --strict turns WARNING-only findings into a
failing exit code while the default run stays green, and that the JSON
summary advertises the gate.

### CODE-cli-TestCheckCmd\_MultiFileDocumentOrder-cd58846: TestCheckCmd\_MultiFileDocumentOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 409
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_MultiFileDocumentOrder pins the order a streamed Pass 1 has to
preserve for the report: a document's files contribute their requirements in
file order, and --filter narrows the view without reordering it.

### CODE-cli-writeBrokenSpecTree-3661470: writeBrokenSpecTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 462
x-reqmd.symbol-kind: function
trace: []
```

writeBrokenSpecTree writes one document with a file that parses and a file
whose reqmd block is not valid YAML: the tree every tree-reading command must
report on rather than abort.

### CODE-cli-requireExitCode-94d4f7b: requireExitCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 474
x-reqmd.symbol-kind: function
trace: []
```

requireExitCode asserts the process status a command returned.

### CODE-cli-TestCheckCmd\_ParseErrorReportsInsteadOfAborting-2884617: TestCheckCmd\_ParseErrorReportsInsteadOfAborting
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 489
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_ParseErrorReportsInsteadOfAborting pins the documented contract on
check: a file that cannot be read or parsed is a parse error (exit 2), the
report still exists, and --json still emits one object — the same path a
schema that fails to compile already took.

### CODE-cli-TestListStatsExportCmd\_ParseErrorExitsTwo-3c4c2eb: TestListStatsExportCmd\_ParseErrorExitsTwo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 541
x-reqmd.symbol-kind: function
trace: []
```

TestListStatsExportCmd_ParseErrorExitsTwo pins that the commands that print
their own output format collect the same failure: they still write their
documented output, and the run reports exit 2. `export json` is the exception:
like `export html` it ships nothing rather than a partial set of tables.

### CODE-cli-TestRepinCmd\_ParseErrorEmitsEnvelope-643f969: TestRepinCmd\_ParseErrorEmitsEnvelope
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 604
x-reqmd.symbol-kind: function
trace: []
```

TestRepinCmd_ParseErrorEmitsEnvelope pins that repin reports the same failure
the same way: its documented envelope is written (every list empty, --json
still one object) and the run exits 2.

### CODE-cli-writeDuplicateUnderFilterSpec-b69e576: writeDuplicateUnderFilterSpec
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - DUP-001
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 633
x-reqmd.symbol-kind: function
trace: []
```

writeDuplicateUnderFilterSpec creates three documents in which DUP-001 is
declared twice: doc a holds the first (low priority) declaration with a trace
to a missing requirement, doc b the second (high priority) one, and doc sys
the trace target the second declaration resolves against.

### CODE-cli-dupPrioritySchema-3cf8a63: dupPrioritySchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 650
x-reqmd.symbol-kind: const
trace: []
```

dupPrioritySchema is the schema shared by the duplicate-ID fixture's two
documents; the caller appends the document's own x-reqmd tail.

### CODE-cli-TestCheckCmd\_FilterScopesDuplicateIDDeclarations-344c450: TestCheckCmd\_FilterScopesDuplicateIDDeclarations
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 669
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_FilterScopesDuplicateIDDeclarations pins the check/ls agreement
for a duplicated ID under --filter. The graph keeps the first declaration and
drops the rest, so a filter that only matches the *dropped* declaration must
not make the checks analyse the surviving declaration it excluded: doc a's
declaration is low priority (filtered out) and carries a broken reference,
doc b's is the high-priority declaration the filter selects. The view is
therefore doc b's single requirement, exactly what ls lists, and the run is
clean. Analysing doc a instead used to report its broken reference under the
filtered ID and count it in summary.invalid.

### CODE-cli-TestCheckCmd\_DisjointCheckUnknownOrNonArrayErrors-aaa7124: TestCheckCmd\_DisjointCheckUnknownOrNonArrayErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 748
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_DisjointCheckUnknownOrNonArrayErrors: a disjoint-check name no
schema declares (a typo, or a rename that missed the schema) used to make the
gate compare nothing and pass silently. A name declared as something other than
an array is just as unusable. Both are startup errors naming the attribute.

### CODE-cli-TestCheckCmd\_DisjointCheckDoesNotMaskSchemaError-5eae629: TestCheckCmd\_DisjointCheckDoesNotMaskSchemaError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/check_test.go
x-reqmd.source-line: 801
x-reqmd.symbol-kind: function
trace: []
```

TestCheckCmd_DisjointCheckDoesNotMaskSchemaError: a schema that does not
compile is a PARSE ERROR (exit 2), and it declares none of its properties. The
disjoint-check set was validated against the remaining schemas first, so a
broken schema.yaml aborted the run with exit 1 and "declared in no
schema.yaml" instead of the schema error that caused it. The set is validated
only when every schema compiled — the rule --filter already follows.

## internal/cli/csv.go
### CODE-cli-newCsvCmd-b987cb3: newCsvCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/csv.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace: []
```

## internal/cli/e2e\_test.go
### CODE-cli-bundleFixture-721d374: bundleFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

bundleFixture is a real exchange bundle: sections grouping requirements, an
internal link, an external ref, a declared schema and x-reqmd metadata.

### CODE-cli-bundleFixtureDir-4a1616b: bundleFixtureDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: const
trace: []
```

bundleFixtures are every bundle the shared corpus calls valid, plus the one
the structural test below uses.

### CODE-cli-renderBundle-16e747f: renderBundle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 26
x-reqmd.symbol-kind: function
trace: []
```

renderBundle runs a bundle through the renderer and writes the files it
produces into dir, exactly as `reqmd-import` does.

### CODE-cli-TestE2E\_ValidBundlesRenderAValidTree-b65ed18: TestE2E\_ValidBundlesRenderAValidTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: function
trace: []
```

TestE2E_ValidBundlesRenderAValidTree is the invariant the format promises and
the reason the renderer validates in the first place: a bundle the renderer
accepts must produce a tree `reqmd check` accepts. It runs the whole shared
corpus, so a fixture that only satisfies the JSON Schema cannot slip through.

### CODE-cli-TestE2E\_ExchangeBundleToCheckAndExports-f638a3c: TestE2E\_ExchangeBundleToCheckAndExports
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: function
trace: []
```

TestE2E_ExchangeBundleToCheckAndExports is the whole chain in one test: an
exchange bundle becomes reqmd documents, those documents validate, and the
exports carry the structure the bundle declared. It asserts behaviour across
module boundaries (exchange → parser → graph → exporter) instead of inside a
single package, which is where the pipeline actually breaks.

### CODE-cli-TestE2E\_SectionsSurviveParseAndFilter-ad82110: TestE2E\_SectionsSurviveParseAndFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 172
x-reqmd.symbol-kind: function
trace: []
```

TestE2E_SectionsSurviveParseAndFilter covers the section model end to end in
reqmd core: a real document is parsed into a tree, and a filtered view drops
a folder whose requirements were all pruned while keeping leaf sections.

### CODE-cli-TestE2E\_CSVImporterToCheckChain-e38dc5a: TestE2E\_CSVImporterToCheckChain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 272
x-reqmd.symbol-kind: function
trace: []
```

TestE2E_CSVImporterToCheckChain runs the documented flagship flow when a
Python interpreter is available: DOORS CSV → reqmd_io bundle → renderer →
check. It is skipped rather than failed when python3 is missing, the same way
the client-side JS tests skip without node.

### CODE-cli-TestE2E\_ExportJSONTables-000a151: TestE2E\_ExportJSONTables
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 326
x-reqmd.symbol-kind: function
trace: []
```

TestE2E_ExportJSONTables pins what a plain `export json` guarantees at the
CLI boundary: the four tables always exist, results stay empty without
--results, authored text survives the JSON encoding, and a second export is
byte-identical.

### CODE-cli-TestE2E\_ExportJSONFilter-3b5f786: TestE2E\_ExportJSONFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 392
x-reqmd.symbol-kind: function
trace: []
```

TestE2E_ExportJSONFilter covers --filter at the CLI boundary: it scopes the
requirements table and, because the command hands the filtered docs to the
trace writer, traces.ndjson follows it too. Findings still cover the whole
graph, so that table is written regardless.

### CODE-cli-TestE2E\_ExportJSONResults-de998aa: TestE2E\_ExportJSONResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 442
x-reqmd.symbol-kind: function
trace: []
```

TestE2E_ExportJSONResults covers --results: a manual result bound to an
authored measure becomes a verdict row while the requirement and trace
tables keep the authored tree only.

### CODE-cli-TestE2E\_ExportJSONDisjointFinding-e09b821: TestE2E\_ExportJSONDisjointFinding
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 481
x-reqmd.symbol-kind: function
trace: []
```

TestE2E_ExportJSONDisjointFinding covers x-reqmd.disjoint-check: a trace pair
with no overlapping attribute value surfaces as an ERROR in findings.ndjson.

### CODE-cli-ndjsonRows-818dc52: ndjsonRows
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 511
x-reqmd.symbol-kind: function
trace: []
```

ndjsonRows reads a JSON-lines table.

### CODE-cli-keysOf-6e4a82e: keysOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 532
x-reqmd.symbol-kind: function
trace: []
```

keysOf lists map keys for failure messages.

### CODE-cli-TestE2E\_ExportHTMLConcurrentPagesDeterministic-ba5414c: TestE2E\_ExportHTMLConcurrentPagesDeterministic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/e2e_test.go
x-reqmd.source-line: 543
x-reqmd.symbol-kind: function
trace: []
```

TestE2E_ExportHTMLConcurrentPagesDeterministic pins the concurrent page
render: a multi-document export runs on a worker pool, so the bytes must not
depend on which worker finished first.

## internal/cli/export.go
### CODE-cli-outputDirPerm-c7f598b: outputDirPerm
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export.go
x-reqmd.source-line: 9
x-reqmd.symbol-kind: const
trace: []
```

outputDirPerm keeps output directories readable by the exporting user's
group, following the CLI's 0750 convention.

### CODE-cli-newExportCmd-a4267a7: newExportCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace: []
```

newExportCmd builds the `reqmd export` command with its subcommands.

## internal/cli/export\_test.go
### CODE-cli-TestExportCSV\_Filter-7a4ad02: TestExportCSV\_Filter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestExportHTML\_Filter-1df7a3f: TestExportHTML\_Filter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestExportHTML\_ProjectIndex-83dbdfa: TestExportHTML\_ProjectIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 66
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTML_ProjectIndex verifies that an export writes the project home
alongside the document pages.

### CODE-cli-TestExportHTML\_NestedTraceLinks-484a380: TestExportHTML\_NestedTraceLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 87
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTML_NestedTraceLinks verifies that, without -o, cross-document
trace links are relative to each document's own directory.

### CODE-cli-writeBigSpec-ef68a83: writeBigSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 110
x-reqmd.symbol-kind: function
trace: []
```

writeBigSpec writes a single-document spec with n requirements.

### CODE-cli-TestExportHTML\_PaginatesAboveThreshold-b47649d: TestExportHTML\_PaginatesAboveThreshold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 126
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTML_PaginatesAboveThreshold covers pagination at scale: above the
threshold a document exports as 1,000-requirement pages with document
navigation, independently of search.

### CODE-cli-writeCollidingLeafSpec-09c4cf8: writeCollidingLeafSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 192
x-reqmd.symbol-kind: function
trace: []
```

writeCollidingLeafSpec writes two documents whose leaf directory name is the
same (a/sys and b/sys), b/sys tracing upstream to a/sys. Returns the root.

### CODE-cli-TestExportHTML\_CollidingLeafNames-3dd5706: TestExportHTML\_CollidingLeafNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 205
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTML_CollidingLeafNames covers collision-triggered output paths:
documents sharing a leaf directory name disambiguate with parent segments,
while unique leaf names keep the plain name.

### CODE-cli-TestExportHTML\_ChainCardCollidingLeafNames-d027797: TestExportHTML\_ChainCardCollidingLeafNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 243
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTML_ChainCardCollidingLeafNames pins that a document chain card
resolves on the card's full document directory, not its leaf name: with a/sys
and b/sys, the card on b/sys's page must link to a/sys's own page in both the
flat -o layout and the per-document-directory layout, and the current
document's card must stay a same-page card rather than become a self link.

### CODE-cli-assertChainCards-712f095: assertChainCards
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 271
x-reqmd.symbol-kind: function
trace: []
```

assertChainCards pins that page links its other document's chain card at href
and renders its own card as the same-page card, with no href of its own. Both
directions are checked on purpose: a leaf-name lookup sends one of the two
cards to the wrong page wherever the colliding documents land in the export
order.

### CODE-cli-chainCardOpening-3601f7a: chainCardOpening
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 290
x-reqmd.symbol-kind: function
trace: []
```

chainCardOpening returns the opening tag of the chain card whose title is
title, or "" when the page carries no such card. A card is an <a> for a link
and a <span> for the current document; the title span is the anchor that
locates either.

### CODE-cli-TestExportCSV\_OutputDirCollidingLeafNames-adf36d7: TestExportCSV\_OutputDirCollidingLeafNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 312
x-reqmd.symbol-kind: function
trace: []
```

TestExportCSV_OutputDirCollidingLeafNames pins that a flat output directory
writes one CSV per document. Two documents whose directory leaf names match
used to resolve to the same file, so one document's rows were lost at exit 0.

### CODE-cli-TestExportHTML\_BrandHref-2dd5b8b: TestExportHTML\_BrandHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 353
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTML_BrandHref pins that every document page links back to the
project home the export actually wrote. Without -o the pages live in
per-document directories, so the brand href has to climb one level.

### CODE-cli-TestExportHTML\_FilterHasNoDeadAnchors-d410e5e: TestExportHTML\_FilterHasNoDeadAnchors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 384
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTML_FilterHasNoDeadAnchors pins L5-03: a filtered export must not
emit a fragment link into a requirement the filter excluded. The page exists
but the anchor does not, so the target is shown as excluded, not linked, and
a genuinely unresolved ref stays broken.

### CODE-cli-deadAnchors-0cfb1c5: deadAnchors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 414
x-reqmd.symbol-kind: function
trace: []
```

deadAnchors returns every internal fragment link in the HTML files below dir
whose target page or anchor does not exist.

### CODE-cli-TestExportHTML\_FilterPaginatedLinksTargetWrittenPages-83d94fb: TestExportHTML\_FilterPaginatedLinksTargetWrittenPages
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 486
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTML_FilterPaginatedLinksTargetWrittenPages pins the pagination half
of L5-03: page files are sliced from the pruned document, so the
requirement-to-page map must be built from the exported set too. Built from
the full tree it sends a filtered export to "-p3.html" pages the filtered
tree never writes.

### CODE-cli-writeChainedSpec-d7a8fd5: writeChainedSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 505
x-reqmd.symbol-kind: function
trace: []
```

writeChainedSpec writes one document of n requirements, each of the last 499
tracing its predecessor, so a filtered slice still renders cross-page links.

### CODE-cli-nonJSONSchema-6a00937: nonJSONSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 524
x-reqmd.symbol-kind: const
trace: []
```

nonJSONSchema declares a float attribute a YAML document can set to a
non-finite value (.nan/.inf), which the page model JSON cannot encode.

### CODE-cli-TestExportHTML\_NonJSONAttrLeavesNoFile-40ac1a8: TestExportHTML\_NonJSONAttrLeavesNoFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 535
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTML_NonJSONAttrLeavesNoFile: a page whose model cannot encode fails
the export and leaves no truncated page behind.

### CODE-cli-searchIndexSchema-1d1bc62: searchIndexSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 555
x-reqmd.symbol-kind: const
trace: []
```

searchIndexSchema declares the nested attribute and the imported-proxy flag
the search-index tests project.

### CODE-cli-writeSearchIndexSpec-ae4ddcd: writeSearchIndexSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 575
x-reqmd.symbol-kind: function
trace: []
```

writeSearchIndexSpec writes two documents under their own directories: a
nested attribute, a draft, a title containing a closing script sequence, a
measure with a verdict, and an imported proxy that must never be indexed.

### CODE-cli-snapshotOutput-898804e: snapshotOutput
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 592
x-reqmd.symbol-kind: function
trace: []
```

snapshotOutput reads every page and index file an export wrote, keyed by its
slash-separated path below dir.

### CODE-cli-assertSameTree-cee91f7: assertSameTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 622
x-reqmd.symbol-kind: function
trace: []
```

assertSameTree fails on the first page or index file that differs between two
runs of the same export.

### CODE-cli-TestSearchRecordsSkipProse-c6abd5b: TestSearchRecordsSkipProse
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 645
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-searchRecords-b20068b
```

TestSearchRecordsSkipProse pins the export path's prose skip: the compact
index carries metadata only, so projecting a node whose Body and Rationale
were cleared must yield the same record fields — and a byte-identical
search-index.js — as the full projection.

### CODE-cli-TestExportHTMLSearchIndexDeterminism-6ff88c1: TestExportHTMLSearchIndexDeterminism
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 724
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTMLSearchIndexDeterminism pins the emitted cross-document index:
one file at the export root, byte identical across runs in both layouts,
carrying metadata only, and referenced page-relative by every page.

### CODE-cli-assertSearchIndexScript-5c70108: assertSearchIndexScript
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 816
x-reqmd.symbol-kind: function
trace: []
```

assertSearchIndexScript pins the framing CompactScript guarantees: a window
assignment, a trailing semicolon and newline, and no HTML break-out.

### CODE-cli-assertIndexOmissions-6300dbb: assertIndexOmissions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 833
x-reqmd.symbol-kind: function
trace: []
```

assertIndexOmissions pins what the compact index leaves out: prose fields,
imported proxies, and inline payload markup on any page.

### CODE-cli-writeURLSyntaxSpec-7432cef: writeURLSyntaxSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 859
x-reqmd.symbol-kind: function
trace: []
```

writeURLSyntaxSpec writes a tree whose document directory leaf names carry
URL syntax ("a#b", "a?x=1", "a%b", "a&b"), each tracing upstream to a clean
sys/ document so the export has cross-document links, chain cards and queue
items.

### CODE-cli-hrefAttrRe-cc38b90: hrefAttrRe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 874
x-reqmd.symbol-kind: var
trace: []
```

hrefAttrRe matches the href and data-href attributes an export emits.

### CODE-cli-TestExportHTMLHrefsResolve-b217b42: TestExportHTMLHrefsResolve
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 881
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTMLHrefsResolve walks every href an export emitted — in the
project home, in each document page (chain cards, pager, trace links) and in
search-index.js — decodes it and stats the file it resolves to. A page name
the browser would split on its own URL syntax is caught here as the 404 it
causes, in both output layouts.

### CODE-cli-assertExportHrefsResolve-acf6a09: assertExportHrefsResolve
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 901
x-reqmd.symbol-kind: function
trace: []
```

assertExportHrefsResolve stats the target of every href in every page of an
exported tree, and of every record in its offline search index.

### CODE-cli-assertHrefTarget-bb69fa1: assertHrefTarget
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 948
x-reqmd.symbol-kind: function
trace: []
```

assertHrefTarget decodes one href relative to the page that emitted it and
stats the file it names. Links to another origin, mail links, data URIs and
same-page fragments are not this export's files.

### CODE-cli-TestExportHTMLRejectsDirectoryConflict-7105f29: TestExportHTMLRejectsDirectoryConflict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/export_test.go
x-reqmd.source-line: 976
x-reqmd.symbol-kind: function
trace: []
```

TestExportHTMLRejectsDirectoryConflict pins the pre-flight: a document
directory named index.html/ (or search-index.js/) cannot also be the file the
export writes beside it, so the export fails before writing anything instead
of leaving pages without an index behind.

## internal/cli/filters.go
### CODE-cli-relaxedFilterUsage-25ec00b: relaxedFilterUsage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/filters.go
x-reqmd.source-line: 7
x-reqmd.symbol-kind: const
trace: []
```

relaxedFilterUsage is the shared help text for --relaxed-filter, kept in
one place so every command that accepts --filter documents it identically.

### CODE-cli-disjointCheckUsage-4e8f84c: disjointCheckUsage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/filters.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: const
trace: []
```

disjointCheckUsage is the shared help text for --disjoint-check, which
`check` and `watch` both accept with the same effect.

### CODE-cli-resultsUsage-c119d3a: resultsUsage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/filters.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: const
trace: []
```

resultsUsage is the shared help text for --results. Every command that
accepts it loads the same ephemeral verification results; each appends its
own sentence for what those results change in its output.

### CODE-cli-outcomeChecksUsage-50ae1d7: outcomeChecksUsage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/filters.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

outcomeChecksUsage is what --results adds on the checking commands.

### CODE-cli-debounceUsage-23f8a1f: debounceUsage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/filters.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: const
trace: []
```

debounceUsage is the shared help text for --debounce, which `watch` and
`serve` both accept with the same meaning.

### CODE-cli-withConsequence-0e5cc7c: withConsequence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/filters.go
x-reqmd.source-line: 26
x-reqmd.symbol-kind: function
trace: []
```

withConsequence appends one command's own sentence to a shared flag text.

### CODE-cli-addRelaxedFilterFlag-119dae1: addRelaxedFilterFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/filters.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: function
trace: []
```

addRelaxedFilterFlag registers --relaxed-filter on cmd, storing the value in
target. Commands pair it with their --filter flag; see filter.CompileForDocs.

### CODE-cli-addDisjointCheckFlag-41e3d78: addDisjointCheckFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/filters.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: function
trace: []
```

addDisjointCheckFlag registers --disjoint-check on cmd, storing the values
in target.

### CODE-cli-addResultsFlag-f83255e: addResultsFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/filters.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: function
trace: []
```

addResultsFlag registers --results on cmd, storing the paths in target.
consequence is the command's own sentence, appended to the shared text.

### CODE-cli-specFlags-c1bc897: specFlags
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/filters.go
x-reqmd.source-line: 53
x-reqmd.symbol-kind: type
trace: []
```

specFlags are the flags every command that loads a tree through spec.Load
accepts.

#### CODE-cli-register-d833af6: register
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/filters.go
x-reqmd.source-line: 63
x-reqmd.symbol-kind: method
trace: []
```

register adds --filter, --relaxed-filter, and (when resultsConsequence is not
empty) --results. The per-command filter text stays where it is written; the
relaxed-filter, disjoint-check and results texts are shared, because
hand-written copies of each had drifted.

## internal/cli/golden\_test.go
### CODE-cli-updateGolden-52747c3: updateGolden
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/golden_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: var
trace: []
```

updateGolden regenerates testdata/golden.txt instead of comparing.

### CODE-cli-goldenFile-d1cff20: goldenFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/golden_test.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

### CODE-cli-goldenResults-32e5434: goldenResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/golden_test.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

### CODE-cli-goldenSpec-7da80a1: goldenSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/golden_test.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

### CODE-cli-goldenCase-4f2a44a: goldenCase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/golden_test.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: type
trace: []
```

goldenCase is one command invocation whose stdout and exit code are pinned.
When outFiles is true the command writes into a temp directory and the
written tree is pinned instead of stdout.

### CODE-cli-goldenCases-84d0cdb: goldenCases
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/golden_test.go
x-reqmd.source-line: 33
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestGolden-77d6a2a: TestGolden
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/golden_test.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: function
trace: []
```

TestGolden pins the observable output of every read-only command. It is the
regression gate for refactors: a byte difference here is a behaviour change
that has to be intended. Regenerate with `go test ./internal/cli -update`.

### CODE-cli-runGoldenCase-6605f3d: runGoldenCase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/golden_test.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-writtenTree-a0cfa82: writtenTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/golden_test.go
x-reqmd.source-line: 106
x-reqmd.symbol-kind: function
trace: []
```

writtenTree renders every file a command wrote, so a size or content change
shows up as a readable diff. Pages and scripts are pinned by digest: they are
large, generated, and their exact bytes are covered by the exporter tests.

### CODE-cli-firstDiff-a8aaaac: firstDiff
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/golden_test.go
x-reqmd.source-line: 139
x-reqmd.symbol-kind: function
trace: []
```

firstDiff reports the first differing line so a failure is readable.

## internal/cli/html.go
### CODE-cli-newHTMLCmd-d9453fe: newHTMLCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-runExportHTML-4be5b5f: runExportHTML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: function
trace: []
```

runExportHTML writes one page per document plus the project home.

### CODE-cli-htmlOutput-bdefcf7: htmlOutput
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: type
trace: []
```

htmlOutput resolves output paths once for a document set and writes the
document pages and the project home.

#### CODE-cli-resolveFor-b4fdc58: resolveFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 154
x-reqmd.symbol-kind: method
trace: []
```

resolveFor maps a requirement ID to an href relative to current's
directory, so trace links work in both output layouts.

#### CODE-cli-preflightOutputs-5483ad0: preflightOutputs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 173
x-reqmd.symbol-kind: method
trace: []
```

preflightOutputs rejects a layout that cannot be written whole: two pages
claiming one path, or a planned file whose path is already a directory (a
document directory named "index.html" or "search-index.js" taken for the
file the export writes beside it). It runs before the first byte, so a
conflicting layout fails without leaving a partial export behind.

#### CODE-cli-writeDocumentPages-ee67a29: writeDocumentPages
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: method
trace: []
```

writeDocumentPages renders every exported document page, one worker per CPU
when there is more than one document. All of the expensive work (render data,
page model, body Markdown, the embedded view model JSON) is per document,
while the graph, render context, boundaries and output maps are read-only
after construction, so they are shared.

#### CODE-cli-writeDocumentPage-83c8ec0: writeDocumentPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 262
x-reqmd.symbol-kind: method
trace: []
```

writeDocumentPage renders one document, one file per page, wiring its
boundary badge, document chain, and per-page trace link resolver. It returns
the output paths in page order so the caller can report them in document
order.

#### CODE-cli-writeSearchIndex-3faabba: writeSearchIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 314
x-reqmd.symbol-kind: method
trace: []
```

writeSearchIndex writes the compact cross-document index once per export.
The records carry metadata only, so the index stays a fraction of the pages
and the whole tree is searchable from file:// with no server.

#### CODE-cli-searchRecords-b20068b: searchRecords
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 336
x-reqmd.symbol-kind: method
trace: []
```

searchRecords projects the exported requirements into the flat records the
offline index carries. Hrefs are relative to index.html — the export root —
because the client prepends the current page's root prefix; an ID without an
output page is not indexed, so no hit can link to a page the export never
wrote.

#### CODE-cli-searchDoc-5ddf97f: searchDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 375
x-reqmd.symbol-kind: method
trace: []
```

searchDoc is the document context the requirements of one document project
into: its identity comes from the graph summary, its title from the renderer,
its verdict from the graph, and its href from the requirement-output map.

#### CODE-cli-docID-05cc16a: docID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 399
x-reqmd.symbol-kind: method
trace: []
```

docID names a document in the index: its x-reqmd document-id, else its path
relative to the exported root.

#### CODE-cli-hrefForIndex-aa7c6b3: hrefForIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 412
x-reqmd.symbol-kind: method
trace: []
```

hrefForIndex is a requirement's href relative to index.html, anchored at its
ID. An ID outside the requirement-output map has no page and no href.

#### CODE-cli-writeProjectIndex-a0d5fcd: writeProjectIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 425
x-reqmd.symbol-kind: method
trace: []
```

writeProjectIndex writes the project home page.

### CODE-cli-newHTMLOutput-a5ed987: newHTMLOutput
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: function
trace: []
```

newHTMLOutput computes the output layout: flat files in outputDir when set,
otherwise one page inside each document directory. Page names come from
exporter.OutputPaths, which keeps the plain leaf-based name unless leaf names
collide, and from exporter.DocumentPages, which maps each requirement to the
page file that holds it. Both the names and the requirement map are built from
the exported document set, so a page that is not written never gets an href.

### CODE-cli-pagePath-e9ba77f: pagePath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 145
x-reqmd.symbol-kind: function
trace: []
```

pagePath is the output path of page p (1-based) of a document whose first
page is page1. Page 1 keeps the document's own file name, so a document
below the pagination threshold is written to exactly the path it always was.

### CODE-cli-searchIndexFile-05fd447: searchIndexFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 306
x-reqmd.symbol-kind: const
trace: []
```

searchIndexFile is the one file an export writes for cross-document search.
It sits beside index.html, so a page reaches it through its root prefix.

### CODE-cli-outputFilePerm-4f914b6: outputFilePerm
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 309
x-reqmd.symbol-kind: const
trace: []
```

outputFilePerm is the mode of every file an export writes.

### CODE-cli-metadataRecord-9cda09b: metadataRecord
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 366
x-reqmd.symbol-kind: function
trace: []
```

metadataRecord projects n for the offline index. The compact script keeps
only identity, document, status, verdict, attribute tags and href, so the
Markdown stripping RecordFrom does for Body and Rationale is work the export
throws away — tens of MB of it on a large tree. A shallow copy with both
prose fields cleared yields the same record at none of that cost (every
other field is read from n, which the copy shares).

### CODE-cli-indexHrefFor-6ddff83: indexHrefFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 444
x-reqmd.symbol-kind: function
trace: []
```

indexHrefFor is a page's relative link to the project home. The default
per-document-directory layout writes the page into a subdirectory, where the
literal "index.html" names a file the export never writes.

### CODE-cli-writeOutputFile-f574221: writeOutputFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/html.go
x-reqmd.source-line: 455
x-reqmd.symbol-kind: function
trace: []
```

writeOutputFile creates path with perm, runs write, and removes the file
again when the write or the close fails, so a failed export ships no
truncated page or half-written index.

## internal/cli/init.go
### CODE-cli-genericSchemaTmpl-1ab7498: genericSchemaTmpl
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: var
trace: []
```

go:embed init_templates/generic_schema.yaml

### CODE-cli-genericExampleTmpl-33c3cb1: genericExampleTmpl
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: var
trace: []
```

go:embed init_templates/generic_example.md

### CODE-cli-aspiceSchemaTmpl-663a33c: aspiceSchemaTmpl
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: var
trace: []
```

go:embed init_templates/aspice_schema.yaml

### CODE-cli-aspiceExampleTmpl-5c7966d: aspiceExampleTmpl
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 28
x-reqmd.symbol-kind: var
trace: []
```

go:embed init_templates/aspice_example.md

### CODE-cli-resultsSchemaTmpl-5f3dd93: resultsSchemaTmpl
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: var
trace: []
```

go:embed init_templates/results_schema.yaml

### CODE-cli-resultsExampleTmpl-143d494: resultsExampleTmpl
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: var
trace: []
```

go:embed init_templates/results_example.md

### CODE-cli-initConfig-35500bf: initConfig
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: type
trace: []
```

### CODE-cli-newInitCmd-eea24a3: newInitCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-initPreset-df6cfa6: initPreset
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: type
trace: []
```

initPreset is a resolved preset: its template sources, the example's
output filename, and whether each source is template text or verbatim.

### CODE-cli-runInit-6cefd16: runInit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 87
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-resolveInitPreset-dfa657c: resolveInitPreset
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 191
x-reqmd.symbol-kind: function
trace: []
```

resolveInitPreset maps a preset name to its templates. Built-in names win
over same-named directories in the working directory, because the flag's
default value names a built-in.

### CODE-cli-countRequirements-fa7b952: countRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 211
x-reqmd.symbol-kind: function
trace: []
```

countRequirements counts the requirement nodes in a parsed tree.

### CODE-cli-isDirPath-b958bad: isDirPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 231
x-reqmd.symbol-kind: function
trace: []
```

isDirPath reports whether the preset string looks like a filesystem path
(contains a path separator or ends in a known extension), as opposed to a
named preset like "generic", "aspice", or "results".

### CODE-cli-loadCustomPreset-d21d1af: loadCustomPreset
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 248
x-reqmd.symbol-kind: function
trace: []
```

loadCustomPreset reads a schema and an example from a directory. Only the
*.tmpl variants are Go templates; plain schema.yaml and *.md files are used
verbatim, so a preset may contain arbitrary prose without template syntax.

The example is chosen by preference (see exampleRank): example.md, then the
file named after the preset, then any other .md, with README.md last — a
README in a shared preset directory is not the requirements document.

### CODE-cli-exampleRank-00bffd9: exampleRank
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 294
x-reqmd.symbol-kind: function
trace: []
```

exampleRank orders a preset directory's Markdown files; lower is preferred.

### CODE-cli-initTemplateFuncs-cd0635e: initTemplateFuncs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 308
x-reqmd.symbol-kind: var
trace: []
```

### CODE-cli-prefixID-daccbea: prefixID
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - REQ-001
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 313
x-reqmd.symbol-kind: function
trace: []
```

prefixID joins an id-prefix and a number, adding the separator hyphen only
when the prefix does not already end with one: REQ -> REQ-001, REQ- -> REQ-001.
The number is zero-padded to three digits, matching the scaffolded examples.

### CODE-cli-render-d8a04f7: render
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 325
x-reqmd.symbol-kind: function
trace: []
```

render returns the bytes of a preset source, treating it as a Go template
only when the source came from a .tmpl file. Template values are user data,
so the built-in templates quote them with `q`; a raw value breaks the YAML
around it.

### CODE-cli-validateScaffold-76943c7: validateScaffold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init.go
x-reqmd.source-line: 343
x-reqmd.symbol-kind: function
trace: []
```

validateScaffold parses the rendered pair in a throwaway directory, so a
preset whose example yields no requirement fails loudly instead of silently
scaffolding an empty document. Error paths name the target, not the copy.

## internal/cli/init\_test.go
### CODE-cli-TestInit\_GenericPreset-0811774: TestInit\_GenericPreset
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace: []
```

TestInit_GenericPreset checks the default preset renders a schema and an
example document with the requested prefix.

### CODE-cli-TestInit\_ResultsPreset-644594f: TestInit\_ResultsPreset
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: function
trace: []
```

TestInit_ResultsPreset checks the results preset overrides level and prefix
so the scaffolded directory is a valid manual-results document.

### CODE-cli-TestInit\_CustomPresetDir-75d28d9: TestInit\_CustomPresetDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: function
trace: []
```

TestInit_CustomPresetDir checks a preset directory renders both templates
with the schema variables. The preset owns the level, so a custom preset
renders the default level rather than one supplied on the command line.

### CODE-cli-TestInit\_ExistingFilesNeedForce-cd66359: TestInit\_ExistingFilesNeedForce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 77
x-reqmd.symbol-kind: function
trace: []
```

TestInit_ExistingFilesNeedForce checks an existing document aborts the run
unless --force is given.

### CODE-cli-readFileString-e4dc1d4: readFileString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 92
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-minimalPresetSchema-b4ad236: minimalPresetSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 102
x-reqmd.symbol-kind: const
trace: []
```

minimalPresetSchema is a valid schema for custom-preset fixtures.

### CODE-cli-TestInit\_EveryPresetPassesCheck-dd82bdd: TestInit\_EveryPresetPassesCheck
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: function
trace: []
```

TestInit_EveryPresetPassesCheck is the init contract: a fresh scaffold from
any built-in preset, with or without an --id-prefix override, checks clean.

### CODE-cli-TestInit\_HostileIDPrefixNeverWritesBrokenTree-a1076cc: TestInit\_HostileIDPrefixNeverWritesBrokenTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 139
x-reqmd.symbol-kind: function
trace: []
```

TestInit_HostileIDPrefixNeverWritesBrokenTree pins the invariant behind
L9-03: a prefix is user data, so init either rejects it loudly or writes a
tree that passes check — never a tree that fails its own scaffold.

### CODE-cli-TestInit\_QuotesInterpolatedSchemaValues-0b54803: TestInit\_QuotesInterpolatedSchemaValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 156
x-reqmd.symbol-kind: function
trace: []
```

TestInit_QuotesInterpolatedSchemaValues checks user data is YAML-quoted, so
a target directory containing a double quote still yields a loadable schema.

### CODE-cli-TestInit\_CustomPresetPrefersExampleOverReadme-84e8769: TestInit\_CustomPresetPrefersExampleOverReadme
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 175
x-reqmd.symbol-kind: function
trace: []
```

TestInit_CustomPresetPrefersExampleOverReadme checks a README.md in a shared
preset directory is not scaffolded as the requirements document.

### CODE-cli-TestInit\_CustomPresetWithoutRequirementsFails-130cbc3: TestInit\_CustomPresetWithoutRequirementsFails
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 198
x-reqmd.symbol-kind: function
trace: []
```

TestInit_CustomPresetWithoutRequirementsFails checks a preset whose example
carries no requirement block fails loudly instead of scaffolding an empty doc.

### CODE-cli-TestInit\_FailedTemplateWritesNothing-d9ce80e: TestInit\_FailedTemplateWritesNothing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 211
x-reqmd.symbol-kind: function
trace: []
```

TestInit_FailedTemplateWritesNothing checks a render failure is atomic: no
partial schema.yaml is left behind, so a retry works without --force.

### CODE-cli-TestInit\_CustomPresetPlainFilesVerbatim-733a7af: TestInit\_CustomPresetPlainFilesVerbatim
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 236
x-reqmd.symbol-kind: function
trace: []
```

TestInit_CustomPresetPlainFilesVerbatim checks plain preset files are not
parsed as Go templates, so prose containing {{ }} scaffolds unchanged.

### CODE-cli-TestInit\_BuiltinPresetBeatsLocalDirectory-17d77dd: TestInit\_BuiltinPresetBeatsLocalDirectory
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/init_test.go
x-reqmd.source-line: 252
x-reqmd.symbol-kind: function
trace: []
```

TestInit_BuiltinPresetBeatsLocalDirectory checks a directory named like a
built-in preset in the working directory cannot shadow it.

## internal/cli/json.go
### CODE-cli-tableFindings-34ad75f: tableFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/json.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: const
trace: []
```

jsonTable names the four NDJSON files written by `export json`.

### CODE-cli-tableRequirements-861deb1: tableRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/json.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: const
trace: []
```

jsonTable names the four NDJSON files written by `export json`.

### CODE-cli-tableResults-de8ab45: tableResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/json.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: const
trace: []
```

jsonTable names the four NDJSON files written by `export json`.

### CODE-cli-tableTraces-7d3d437: tableTraces
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/json.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: const
trace: []
```

jsonTable names the four NDJSON files written by `export json`.

### CODE-cli-newJSONCmd-b32a55f: newJSONCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/json.go
x-reqmd.source-line: 24
x-reqmd.symbol-kind: function
trace: []
```

## internal/cli/list.go
### CODE-cli-newListCmd-d11e211: newListCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: function
trace: []
```

## internal/cli/list\_stats\_test.go
### CODE-cli-listText-9d4a0ec: listText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: function
trace: []
```

listText, listJSON, statsText and statsJSON render through the streaming
writers the ls and stats commands use.

### CODE-cli-listJSON-cb83079: listJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-statsText-790d64d: statsText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-statsJSON-ac2a818: statsJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestListCmd\_Filter-56e0080: TestListCmd\_Filter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestListCmd\_FilterJSON-907c912: TestListCmd\_FilterJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 73
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestStatsCmd\_Filter-d509761: TestStatsCmd\_Filter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestListCmd\_ShowsItems-69d106c: TestListCmd\_ShowsItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 108
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestListCmd\_ItemsJSON-971a01c: TestListCmd\_ItemsJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 146
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestStatsCmd\_ShowsItems-59e04ad: TestStatsCmd\_ShowsItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 163
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-listingSchema-6234eae: listingSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 181
x-reqmd.symbol-kind: const
trace: []
```

listingSchema declares the `note` attribute used for multi-line values.

### CODE-cli-writeListingSpec-458efc9: writeListingSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 195
x-reqmd.symbol-kind: function
trace: []
```

writeListingSpec writes a document whose listing exercises every shape the
body-less parse has to reproduce: a prose preamble (the level-0 node), a
folder section, a save prose-only leaf section, a multi-line attribute value,
and a file the fast scanner declines (inline markup in a heading) so the
block-parser fallback is on the path too.

### CODE-cli-TestListStats\_ListingParseParity-04dcec5: TestListStats\_ListingParseParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/list_stats_test.go
x-reqmd.source-line: 226
x-reqmd.symbol-kind: function
trace: []
```

TestListStats_ListingParseParity pins that the prose-dropping parse renders
exactly what a full parse renders: ls (text and JSON) and stats must stay
byte-identical, including the level-0 preamble row, section rows, multi-line
attribute values and document order.

## internal/cli/repin.go
### CODE-cli-newRepinCmd-9e593b7: newRepinCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-repinOptions-15f9721: repinOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: type
trace: []
```

### CODE-cli-runRepin-77ec084: runRepin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-repinJSON-f807da7: repinJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin.go
x-reqmd.source-line: 176
x-reqmd.symbol-kind: type
trace: []
```

repinJSON is the envelope `repin --json` always emits. Apply is null when
nothing was written, so a dry run and an apply differ in one field's value
and never in the document's shape.

### CODE-cli-writeRepinJSON-32984ac: writeRepinJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin.go
x-reqmd.source-line: 183
x-reqmd.symbol-kind: function
trace: []
```

writeRepinJSON emits the shared envelope; applied is nil unless files were
written.

### CODE-cli-applyRepin-8795bdf: applyRepin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin.go
x-reqmd.source-line: 187
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-writeJSON-771a780: writeJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin.go
x-reqmd.source-line: 206
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-isTerminal-ca2655b: isTerminal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin.go
x-reqmd.source-line: 215
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-promptYes-935399c: promptYes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin.go
x-reqmd.source-line: 217
x-reqmd.symbol-kind: function
trace: []
```

## internal/cli/repin\_test.go
### CODE-cli-repinJSONReport-7bebdf9: repinJSONReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: type
trace: []
```

repinJSONReport mirrors the `repin --json` envelope for the assertions below.

### CODE-cli-writePinnedSpec-79293cb: writePinnedSpec
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - UP-001~1
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin_test.go
x-reqmd.source-line: 26
x-reqmd.symbol-kind: function
trace: []
```

writePinnedSpec builds a two-doc tree whose downstream pins an upstream at a
stale version (UP-001~1 against version 3), so repin proposes one change.

### CODE-cli-TestRepinJSON\_DryRunEmitsEnvelope-b55b1d2: TestRepinJSON\_DryRunEmitsEnvelope
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin_test.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-repinJSON-f807da7
```

TestRepinJSON_DryRunEmitsEnvelope pins the shared --json shape for the path
that writes nothing: the apply object is present and null.

### CODE-cli-TestRepinJSON\_YesAppliesWithSameEnvelope-c8cfaeb: TestRepinJSON\_YesAppliesWithSameEnvelope
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin_test.go
x-reqmd.source-line: 74
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-repinJSON-f807da7
```

TestRepinJSON_YesAppliesWithSameEnvelope covers the applying path: the same
envelope carries a populated apply object and the file is rewritten.

### CODE-cli-TestRepinPredatedOnlyNeverPromisesAWrite-fd1f64a: TestRepinPredatedOnlyNeverPromisesAWrite
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/repin_test.go
x-reqmd.source-line: 108
x-reqmd.symbol-kind: function
trace: []
```

TestRepinPredatedOnlyNeverPromisesAWrite covers a tree whose only finding is a
predated pin: repin surfaces it, counts it as nothing to apply, and writes
nothing even with --yes. Counting predated deltas in the prompt promised
changes the run silently refused to make.

## internal/cli/root.go
### CODE-cli-NewRootCmd-c85094d: NewRootCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/root.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace: []
```

NewRootCmd builds the root cobra command. version is injected at build time
via -ldflags "-X main.version=..."; a dev build reports "(devel)" so
--version always exists.

### CODE-cli-usageOnArgError-ef08c9d: usageOnArgError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/root.go
x-reqmd.source-line: 55
x-reqmd.symbol-kind: function
trace: []
```

usageOnArgError makes every command's argument-count failure print its usage
line. Root sets SilenceUsage, so cobra's bare "accepts 1 arg(s), received 0"
would otherwise leave the caller without the command's syntax.

## internal/cli/schema\_dirs\_test.go
### CODE-cli-composedBaseID-bae99cb: composedBaseID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: const
trace: []
```

composedBaseID is the canonical URL a composed leaf names to reach the
shared base. Only a schema directory indexes it, so the base must be vendored
in `.reqmd/schemas` or listed with --schema-dir.

### CODE-cli-composedBase-604fc36: composedBase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: const
trace: []
```

composedBase is a shared schema definition: a vendored $id with the
attributes every document inherits. It must not be a document itself.

### CODE-cli-composedLeafSchema-801cd30: composedLeafSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: function
trace: []
```

composedLeafSchema composes the shared base by its canonical URL and adds one
property of its own. The document's ID prefix follows its document-id.

### CODE-cli-writeComposedSpec-0afaec1: writeComposedSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 56
x-reqmd.symbol-kind: function
trace: []
```

writeComposedSpec writes a one-document spec whose base lives at baseRel and
returns the spec root.

### CODE-cli-TestComposedSchema\_InheritedAttributesReachEveryCommand-d952457: TestComposedSchema\_InheritedAttributesReachEveryCommand
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace: []
```

TestComposedSchema_InheritedAttributesReachEveryCommand covers the whole
pipeline for a composed schema: a strict --filter (no --relaxed-filter) may
name an inherited attribute, and ls, stats and export html all carry it.

### CODE-cli-TestComposedSchema\_BrokenSchemaExitsTwo-4f9d412: TestComposedSchema\_BrokenSchemaExitsTwo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 126
x-reqmd.symbol-kind: function
trace: []
```

TestComposedSchema_BrokenSchemaExitsTwo: a composed schema that does not
compile is a parse error (exit 2) for every tree-reading command, check
included, not only for the ones that build a document tree.

### CODE-cli-TestSchemaDir\_SkipsDocumentDiscovery-9cb228d: TestSchemaDir\_SkipsDocumentDiscovery
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 156
x-reqmd.symbol-kind: function
trace: []
```

TestSchemaDir_SkipsDocumentDiscovery: a listed schema directory is indexed for
$id resolution and never discovered as a document, even though it holds a
schema.yaml. .reqmd is tool metadata and is skipped the same way.

### CODE-cli-TestSchemaDir\_FlagAndEnv-a0a83b6: TestSchemaDir\_FlagAndEnv
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 191
x-reqmd.symbol-kind: function
trace: []
```

TestSchemaDir_FlagAndEnv: --schema-dir, REQMD_SCHEMA_DIR and the two together
all feed the same registry.

### CODE-cli-TestSchemaDir\_EnvPathList-6228f30: TestSchemaDir\_EnvPathList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 236
x-reqmd.symbol-kind: function
trace: []
```

TestSchemaDir_EnvPathList: REQMD_SCHEMA_DIR is an OS path list, and empty
segments are ignored.

### CODE-cli-writeExplicitBaseSpec-56f7934: writeExplicitBaseSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 255
x-reqmd.symbol-kind: function
trace: []
```

writeExplicitBaseSpec writes a spec whose shareable base lives outside the
tree, and returns both. The base is reachable only through --schema-dir or
REQMD_SCHEMA_DIR, so no upward `.reqmd/schemas` discovery can hide a dropped
flag.

### CODE-cli-treeCommand-1cb534c: treeCommand
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 268
x-reqmd.symbol-kind: type
trace: []
```

treeCommand is one of the commands that compiles the schema to read the
attribute universe, which is why the schema registry has to reach it too.

### CODE-cli-treeCommands-c7e740d: treeCommands
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 274
x-reqmd.symbol-kind: var
trace: []
```

### CODE-cli-runTreeCommand-5335d0d: runTreeCommand
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 283
x-reqmd.symbol-kind: function
trace: []
```

runTreeCommand runs one treeCommand and returns everything it printed or
wrote, so text and file output are asserted the same way.

### CODE-cli-TestSchemaDir\_ReachesEveryTreeReadingCommand-0ce89f7: TestSchemaDir\_ReachesEveryTreeReadingCommand
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 303
x-reqmd.symbol-kind: function
trace: []
```

TestSchemaDir_ReachesEveryTreeReadingCommand: --schema-dir and
REQMD_SCHEMA_DIR feed the one registry an invocation builds, so an inherited
attribute reaches ls, stats and both exporters — and the base is unresolvable
(a schema error, exit 2) in every one of them when neither source names it.

### CODE-cli-TestSchemaDir\_BaselineReachesTheSnapshotRegistry-b550dd6: TestSchemaDir\_BaselineReachesTheSnapshotRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 345
x-reqmd.symbol-kind: function
trace: []
```

TestSchemaDir_BaselineReachesTheSnapshotRegistry: baseline diff reads each tag
through the shared discovery path with a registry of its own, so a base that
only an explicit directory holds resolves in both snapshots.

### CODE-cli-TestSchemaDir\_MissingDirectoryExitsOne-e766ca4: TestSchemaDir\_MissingDirectoryExitsOne
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 413
x-reqmd.symbol-kind: function
trace: []
```

TestSchemaDir_MissingDirectoryExitsOne: a --schema-dir that does not exist is
a command that cannot run, not a verdict on the requirements, so it exits 1
(main maps every failure that is not an ExitCodeError to 1) and names the
directory.

### CODE-cli-TestWatchServe\_SchemaDirReachesTheWorkspace-91abe13: TestWatchServe\_SchemaDirReachesTheWorkspace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 440
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-watch-7906aff
```

TestWatchServe_SchemaDirReachesTheWorkspace: watch and serve hand the
invocation's schema directories to the resident workspace, or a composed
schema would resolve in a session differently than in a check. The missing
directory fails the open, so the command never starts its loop — which is what
makes this assertion terminating: a session that dropped the flag would watch
or serve instead of failing.

The session runs in a goroutine because a dropped flag never returns. Cleanup
owns it: on failure the goroutine is waited for (and reported if it is still
running), so a regression cannot leak a live watcher into the rest of the run.

### CODE-cli-TestSchemaDir\_FlagAndEnvSameDirectory-5cac093: TestSchemaDir\_FlagAndEnvSameDirectory
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 484
x-reqmd.symbol-kind: function
trace: []
```

TestSchemaDir_FlagAndEnvSameDirectory: supplying one directory through both
--schema-dir and REQMD_SCHEMA_DIR is one entry, not two. The registry
deduplicates on the resolved path, so the second spelling must not turn the
directory's own $id into a duplicate-$id error and must not disable it.

### CODE-cli-TestSchemaDir\_RelativeRoot-d70d9e0: TestSchemaDir\_RelativeRoot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schema_dirs_test.go
x-reqmd.source-line: 510
x-reqmd.symbol-kind: function
trace: []
```

TestSchemaDir_RelativeRoot: the discovery exclusion and the composed-schema
resolution hold when the root is spelled relatively, which is how an editor
and a shell usually spell it. The registry's directories are absolute and
resolved on both sides, so a relative root cannot reintroduce the directory as
a document.

## internal/cli/schemaflags.go
### CODE-cli-schemaDirUsage-2938f0a: schemaDirUsage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schemaflags.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: const
trace: []
```

schemaDirUsage is the shared help text for --schema-dir, kept in one place so
every command that compiles a schema documents it identically.

### CODE-cli-addSchemaDirFlag-3d93332: addSchemaDirFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schemaflags.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: function
trace: []
```

addSchemaDirFlag registers the persistent --schema-dir flag every command that
compiles a schema inherits.

### CODE-cli-schemaDirectories-bde1327: schemaDirectories
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schemaflags.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: function
trace: []
```

schemaDirectories returns the schema directories this invocation was given:
the repeatable --schema-dir flag, then REQMD_SCHEMA_DIR split on the OS path
list separator, with empty entries ignored.

### CODE-cli-newSchemaRegistry-ae0e943: newSchemaRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/schemaflags.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: function
trace: []
```

newSchemaRegistry builds the invocation's one schema registry from those
directories and the tree being read.

## internal/cli/semantic\_potion.go
### CODE-cli-defaultSemanticMaxReqs-9d28f87: defaultSemanticMaxReqs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

Semantic search sizing: the preset --semantic-model starts from, and the
record count above which the vector index is refused (0 means unlimited).

### CODE-cli-defaultSemanticModel-bd26965: defaultSemanticModel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

Semantic search sizing: the preset --semantic-model starts from, and the
record count above which the vector index is refused (0 means unlimited).

### CODE-cli-semanticPresets-2e131b5: semanticPresets
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: var
trace: []
```

semanticPresets maps the names --semantic-model accepts onto the POTION models
they load. A model's width is read from the loaded weights, never assumed.

### CODE-cli-semanticPresetNames-adb6204: semanticPresetNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 33
x-reqmd.symbol-kind: var
trace: []
```

semanticPresetNames lists the presets in the order help and errors show them;
the map above has no order of its own.

### CODE-cli-statusSemanticError-d553905: statusSemanticError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: const
trace: []
```

Semantic statuses the serve handler reports while no engine exists. They spell
the engine's own names, which internal/search keeps unexported.

### CODE-cli-statusSemanticIndexing-5cf5901: statusSemanticIndexing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: const
trace: []
```

Semantic statuses the serve handler reports while no engine exists. They spell
the engine's own names, which internal/search keeps unexported.

### CODE-cli-statusSemanticLimit-ace3060: statusSemanticLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: const
trace: []
```

Semantic statuses the serve handler reports while no engine exists. They spell
the engine's own names, which internal/search keeps unexported.

### CODE-cli-statusSemanticOff-1f798c6: statusSemanticOff
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: const
trace: []
```

Semantic statuses the serve handler reports while no engine exists. They spell
the engine's own names, which internal/search keeps unexported.

### CODE-cli-statusSemanticReady-5bdd528: statusSemanticReady
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: const
trace: []
```

Semantic statuses the serve handler reports while no engine exists. They spell
the engine's own names, which internal/search keeps unexported.

### CODE-cli-semanticOptions-6a0d237: semanticOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: type
trace: []
```

semanticOptions is what the --semantic flags resolved to, plus the model cache
directory resolved once at serve startup.

#### CODE-cli-cacheLabel-9e18c97: cacheLabel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 109
x-reqmd.symbol-kind: method
trace: []
```

cacheLabel names the cache dir in the loading line, so a failed load points at
where the weights were expected.

### CODE-cli-embedderFactory-1a2d7c3: embedderFactory
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: type
trace: []
```

embedderFactory loads the model the background index is built with. Tests
inject a fake through it; production builds the go-potion adapter.

### CODE-cli-resolveSemanticFlags-cacec00: resolveSemanticFlags
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: function
trace: []
```

resolveSemanticFlags validates the semantic flags and applies the two rules
serve pins: an explicit --semantic-model implies --semantic, and
REQMD_SEMANTIC_MODEL only selects the preset for a run that is already on.

### CODE-cli-resolveModelCacheDir-0295847: resolveModelCacheDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: function
trace: []
```

resolveModelCacheDir picks the directory the POTION weights are cached in:
REQMD_MODEL_DIR, else an existing GO_POTION_HOME, else a reqmd directory under
the user cache. Taking the environment as arguments keeps the precedence
testable without mutating the process environment.

### CODE-cli-modelCacheDir-28601b1: modelCacheDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: function
trace: []
```

modelCacheDir resolves the model cache dir from the process environment.

### CODE-cli-potionEmbedder-4e78874: potionEmbedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 118
x-reqmd.symbol-kind: type
trace: []
```

potionEmbedder adapts a loaded *potion.Potion to search.Embedder. go-potion is
immutable after load and safe for concurrent use, so no lock is needed.

#### CODE-cli-Dims-b7e76d9: Dims
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 123
x-reqmd.symbol-kind: method
trace: []
```

Dims is the width the loaded model produces.

#### CODE-cli-Encode-6943424: Encode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 126
x-reqmd.symbol-kind: method
trace: []
```

Encode embeds one text.

#### CODE-cli-EncodeMany-306db8b: EncodeMany
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 129
x-reqmd.symbol-kind: method
trace: []
```

EncodeMany embeds a batch, which is what indexing calls.

#### CODE-cli-Close-92663c2: Close
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 134
x-reqmd.symbol-kind: method
trace: []
```

Close releases the model's mapped weights.

### CODE-cli-potionHomeOnce-d35aace: potionHomeOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 137
x-reqmd.symbol-kind: var
trace: []
```

potionHomeOnce makes the cache dir apply exactly once per process.

### CODE-cli-applyModelCacheDir-981476f: applyModelCacheDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 141
x-reqmd.symbol-kind: function
trace: []
```

applyModelCacheDir points go-potion at the resolved cache dir before the first
load. GO_POTION_HOME is the only cache knob the library offers.

### CODE-cli-loadPotionEmbedder-9b7e514: loadPotionEmbedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/semantic_potion.go
x-reqmd.source-line: 151
x-reqmd.symbol-kind: function
trace: []
```

loadPotionEmbedder is the production embedder factory: it applies the resolved
cache dir and loads the preset's weights, downloading them on first use.

## internal/cli/serve.go
### CODE-cli-defaultPageCacheBytes-7fc6fc6: defaultPageCacheBytes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: const
trace: []
```

defaultPageCacheBytes bounds the rendered-page cache. A paginated page is a
few hundred kilobytes, so this holds a working set of pages without ever
competing with the graph for memory.

### CODE-cli-staleBodyWait-d6c1f69: staleBodyWait
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: const
trace: []
```

staleBodyWait is the §3.6 torn-read budget: how long a request waits for the
in-flight snapshot publish before giving up on a document's prose.

### CODE-cli-newServeCmd-92943ea: newServeCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-runServe-213a29f: runServe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 120
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-serveSnapshot-2e2682e: serveSnapshot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 174
x-reqmd.symbol-kind: type
trace: []
```

serveSnapshot is the immutable view a request renders from. It is replaced
wholesale after every re-check, so a request never observes a half-patched
graph, and it holds no per-requirement derived state: pages read the graph,
and a document's prose is loaded (and hash-checked) on demand.

#### CODE-cli-clampPage-964f16c: clampPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 834
x-reqmd.symbol-kind: method
trace: []
```

clampPage caps a requested page at the document's last page. The cache key
must name the page the renderer will actually render, or an unbounded
?page=N value caches one byte-identical copy per value.

#### CODE-cli-resolveLink-f5d0814: resolveLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 918
x-reqmd.symbol-kind: method
trace: []
```

resolveLink maps a requirement ID to an href relative to the page being
rendered, carrying the page a paginated document puts the requirement on.

#### CODE-cli-docHref-f4afbd3: docHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 934
x-reqmd.symbol-kind: method
trace: []
```

docHref is a document's page-1 URL, or the given page's URL.

#### CODE-cli-reqHref-84007e5: reqHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1225
x-reqmd.symbol-kind: method
trace: []
```

reqHref is a requirement's URL inside the served preview: the page that holds
it plus its anchor.

### CODE-cli-cachedFileRecords-dca701f: cachedFileRecords
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 198
x-reqmd.symbol-kind: type
trace: []
```

cachedFileRecords is one .md file's projected search records plus the content
hash they were projected from, so an unchanged file costs no read.

### CODE-cli-serveData-5584b92: serveData
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 204
x-reqmd.symbol-kind: type
trace: []
```

serveData holds shared state for the serve command.

#### CODE-cli-buildSnapshot-125b1e8: buildSnapshot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 330
x-reqmd.symbol-kind: method
trace: []
```

buildSnapshot derives every rendering input from the workspace. It runs
after the workspace's own re-check, so it never races a mutation.

The graph's dense query state is filled on demand: its fill is a sync.Once and
runs the verdict roll-ups inside it, so no concurrent reader can race it. The
search projection reads DocSummary, LookupID, DocIndex and VerificationState
for every requirement, so that fill happens on every rebuild regardless.

#### CODE-cli-snapshot-4599bc8: snapshot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 360
x-reqmd.symbol-kind: method
trace: []
```

snapshot returns the current immutable view.

#### CODE-cli-publish-fbb2f2f: publish
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 369
x-reqmd.symbol-kind: method
trace: []
```

publish installs a new snapshot, and with it the index projected from that
snapshot, then drops every rendered page, which was rendered from the graph
the new snapshot replaces.

#### CODE-cli-publishedIndex-4147512: publishedIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 378
x-reqmd.symbol-kind: method
trace: []
```

publishedIndex is the index of the published snapshot, nil before the first
publish.

#### CODE-cli-kickSemantic-3dce59a: kickSemantic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 387
x-reqmd.symbol-kind: method
trace: []
```

kickSemantic cancels the build in flight and starts one over the current text
index, so no vector ever describes a tree the snapshot predates.

#### CODE-cli-buildSemantic-856bb70: buildSemantic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 418
x-reqmd.symbol-kind: method
trace: []
```

buildSemantic loads the model once and (re)builds the vector index over the
published text index. Every failure is a status: serve keeps serving.

#### CODE-cli-beginLoad-bbe3e0d: beginLoad
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 466
x-reqmd.symbol-kind: method
trace: []
```

beginLoad claims the model load: it re-checks the context and records both the
in-flight flag and the indexing status under one lock, so an edit that lands
before the load starts cannot start a second concurrent download.

#### CODE-cli-endLoad-77151bd: endLoad
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 479
x-reqmd.symbol-kind: method
trace: []
```

endLoad clears the in-flight flag on every exit path of a load, so a cancelled
or failed load cannot leave an edit waiting for a load that will never come.

#### CODE-cli-loadEngine-d90b122: loadEngine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 487
x-reqmd.symbol-kind: method
trace: []
```

loadEngine builds the engine around a freshly loaded model, or records why the
load failed and gives up on semantic search for this process.

#### CODE-cli-embedder-57f3124: embedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 520
x-reqmd.symbol-kind: method
trace: []
```

embedder builds the embedder the engine indexes with: the injected factory in
tests, the go-potion adapter otherwise.

#### CODE-cli-setSemanticStatus-520c11a: setSemanticStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 529
x-reqmd.symbol-kind: method
trace: []
```

setSemanticStatus publishes the status the handler reports while no engine
exists; an engine's own state wins once there is one.

#### CODE-cli-semanticState-6aa3fa5: semanticState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 538
x-reqmd.symbol-kind: method
trace: []
```

semanticState is the semantic block the handler reports plus the engine it may
answer from, which is nil until the model has loaded and until the vectors
describe idx, the index the caller is about to search.

#### CODE-cli-closeSemantic-2187fa4: closeSemantic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 560
x-reqmd.symbol-kind: method
trace: []
```

closeSemantic stops the background build and releases the mapped weights.

#### CODE-cli-logStatus-414a2f0: logStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 576
x-reqmd.symbol-kind: method
trace: []
```

logStatus prints one cycle's check status.

#### CODE-cli-startHTTP-7ce1200: startHTTP
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 589
x-reqmd.symbol-kind: method
trace: []
```

startHTTP starts the preview server.

#### CODE-cli-watch-7906aff: watch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 620
x-reqmd.symbol-kind: method
trace: []
```

watch applies change batches until Ctrl-C, notifying the browser after every
successful re-check.

#### CODE-cli-apply-d67b3a0: apply
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 632
x-reqmd.symbol-kind: method
trace: []
```

apply folds a change set into the workspace, publishes the snapshot behind it
and tells the browser to reload. Rendering happens later, per request, so an
edit never re-renders a page nobody is looking at.

#### CODE-cli-notifyClients-ce9f177: notifyClients
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 655
x-reqmd.symbol-kind: method
trace: []
```

notifyClients signals every connected browser to reload.

#### CODE-cli-sseHandler-ebdb35b: sseHandler
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 704
x-reqmd.symbol-kind: method
trace: []
```

sseHandler implements Server-Sent Events for live-reload.

#### CODE-cli-fileHandler-ebc01a2: fileHandler
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 767
x-reqmd.symbol-kind: method
trace: []
```

fileHandler serves rendered pages, rendering the requested one on demand.

#### CODE-cli-page-6fac967: page
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 808
x-reqmd.symbol-kind: method
trace: []
```

page returns a page's bytes, rendering it at most once at a time.

A hash mismatch means a re-check is in flight: the request waits for the new
snapshot (up to staleWait), retries once against it, and reports 503 rather
than render prose the graph does not describe.

#### CODE-cli-waitForSnapshot-d5174dc: waitForSnapshot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 846
x-reqmd.symbol-kind: method
trace: []
```

waitForSnapshot waits up to staleWait for a newer snapshot to be published.

#### CODE-cli-render-e06615c: render
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 860
x-reqmd.symbol-kind: method
trace: []
```

render renders one page of the current snapshot.

#### CODE-cli-renderDoc-ee12e12: renderDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 872
x-reqmd.symbol-kind: method
trace: []
```

renderDoc renders one page of one document through the shared renderer.

#### CODE-cli-renderIndex-4937578: renderIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 905
x-reqmd.symbol-kind: method
trace: []
```

renderIndex renders the project home from the graph.

#### CODE-cli-queueHref-4ef3cd6: queueHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 947
x-reqmd.symbol-kind: method
trace: []
```

queueHref is the deep link a project-home queue item points at: the page that
holds the requirement, keeping the queue's URL state.

#### CODE-cli-loadDocBodies-a600ac2: loadDocBodies
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 971
x-reqmd.symbol-kind: method
trace: []
```

loadDocBodies reads one document's Markdown and assembles its content tree.
Every file is hashed first: a mismatch means the tree on disk is newer than
the graph, so the caller must wait for the next snapshot instead of rendering
mismatched content.

#### CODE-cli-rebuildSearch-e7d26c3: rebuildSearch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1022
x-reqmd.symbol-kind: method
trace: []
```

rebuildSearch reprojects every document file's requirements into records and
returns the index they form. serve holds no bodies, so a file is read,
hash-checked and parsed only when its content moved; a file that cannot be
read, or that changed under the workspace mid-cycle, keeps its previous
records — the next watcher cycle catches up, and a torn read never fails the
snapshot. A file with no previous records loses its requirements for the
cycle, so that loss is reported rather than swallowed.

#### CODE-cli-fileRecords-f776fb4: fileRecords
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1100
x-reqmd.symbol-kind: method
trace: []
```

fileRecords projects one file's requirements into records. It reports whether
they are freshly projected, and so belong in the cache under this snapshot's
hash, plus why a file whose records could not be projected lost them.

#### CODE-cli-searchDoc-c07537e: searchDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1154
x-reqmd.symbol-kind: method
trace: []
```

searchDoc is the document context one file's requirements are projected into.
serve keeps neither bodies nor attribute maps, so the identity comes from the
graph and the verdict is a graph lookup.

#### CODE-cli-docID-50217cf: docID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1200
x-reqmd.symbol-kind: method
trace: []
```

docID names a document in the index: its x-reqmd document-id, else its path
relative to the served root.

#### CODE-cli-searchHandler-fd65cec: searchHandler
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1258
x-reqmd.symbol-kind: method
trace: []
```

searchHandler answers GET /api/search from the published index. HEAD answers
the same headers with no body. An index that does not exist yet answers an
empty response rather than 404: an empty tree is a valid tree to search.

### CODE-cli-serveOptions-21f776c: serveOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 248
x-reqmd.symbol-kind: type
trace: []
```

serveOptions is the non-CLI input a serveData needs: what to watch and the
semantic search settings the serve flags resolved to.

### CODE-cli-newServeData-d7ab6e2: newServeData
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 262
x-reqmd.symbol-kind: function
trace: []
```

newServeData opens the resident workspace and builds the render snapshot with
semantic search off.

### CODE-cli-newServeDataWith-c809a4e: newServeDataWith
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 271
x-reqmd.symbol-kind: function
trace: []
```

newServeDataWith is newServeData with the serve options. ctx bounds the
background model load and index build, so shutdown cancels both.

### CODE-cli-browserURL-71cd2aa: browserURL
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 669
x-reqmd.symbol-kind: function
trace: []
```

browserURL is the URL --open hands to the browser. A listen address may omit
its host (":9090", as the serve examples use), which is not a valid URL host,
so such an address opens on localhost.

### CODE-cli-openBrowser-c535b25: openBrowser
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 677
x-reqmd.symbol-kind: function
trace: []
```

openBrowser opens the given URL in the default system browser.

### CODE-cli-maxSSEClients-d87b378: maxSSEClients
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 697
x-reqmd.symbol-kind: const
trace: []
```

maxSSEClients caps concurrent live-reload streams: each holds a goroutine and
a file descriptor for as long as the browser keeps the tab open.

### CODE-cli-sseWriteTimeout-da865fe: sseWriteTimeout
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 701
x-reqmd.symbol-kind: const
trace: []
```

sseWriteTimeout bounds a single event write, so a client that stopped reading
cannot pin its goroutine and descriptor forever.

### CODE-cli-pageNumber-71d6bf9: pageNumber
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 788
x-reqmd.symbol-kind: function
trace: []
```

pageNumber parses the ?page=N query. Anything unparsable is page 1, which is
also what the renderer clamps.

### CODE-cli-errStaleBodies-458a97b: errStaleBodies
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 801
x-reqmd.symbol-kind: var
trace: []
```

errStaleBodies reports that a document's Markdown no longer matches the
snapshot's hashes, so rendering it would show prose newer than the graph.

### CODE-cli-searchJob-a3e2282: searchJob
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1009
x-reqmd.symbol-kind: type
trace: []
```

searchJob is one document file to project for the current snapshot.

### CODE-cli-projectRecords-5d8dbf2: projectRecords
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1136
x-reqmd.symbol-kind: function
trace: []
```

projectRecords walks one file's tree in document order and keeps one record
per authored requirement; sections and imported proxies project to nothing.

### CODE-cli-refreshRecords-13edc20: refreshRecords
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1175
x-reqmd.symbol-kind: function
trace: []
```

refreshRecords re-derives the fields a record inherits from its document
rather than from its own file.

### CODE-cli-recordKey-6bc9e89: recordKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1191
x-reqmd.symbol-kind: function
trace: []
```

recordKey mirrors search.RecordFrom's global record key: a document identity
plus the requirement's own ID, so two documents may share IDs.

### CODE-cli-docDisplayTitle-7235cb7: docDisplayTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1213
x-reqmd.symbol-kind: function
trace: []
```

docDisplayTitle is a document's display name: its heading title, else the
title its schema declares, else its directory name.

### CODE-cli-searchQuery-de95779: searchQuery
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1237
x-reqmd.symbol-kind: function
trace: []
```

searchQuery reads one /api/search request: free text plus the facet filters
the client keeps in its URL state.

### CODE-cli-answerSearch-7cef579: answerSearch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1298
x-reqmd.symbol-kind: function
trace: []
```

answerSearch queries the index and the engine. The same query, filters and
limit go down both paths: the engine fuses the text index with vector
neighbours, anything short of ready is text only. A hybrid answer keeps the
state its own snapshot was fused under, so a response can never claim ready
while its hits came from the engine's text-only fallback.

### CODE-cli-emptySearchResponse-d2652fb: emptySearchResponse
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1312
x-reqmd.symbol-kind: function
trace: []
```

emptySearchResponse is the envelope a client always gets: hits is [] rather
than null. The caller fills the semantic block from the engine's state.

### CODE-cli-pageCache-fcb1482: pageCache
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1322
x-reqmd.symbol-kind: type
trace: []
```

pageCache is a byte-bounded LRU of rendered pages with per-key single-flight:
two concurrent requests for the same page render it once.

#### CODE-cli-reset-141a21b: reset
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1360
x-reqmd.symbol-kind: method
trace: []
```

reset drops every cached page and invalidates in-flight results.

#### CODE-cli-load-61d8a90: load
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1373
x-reqmd.symbol-kind: method
trace: []
```

load returns a cached page for the current generation.

#### CODE-cli-store-933b73d: store
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1390
x-reqmd.symbol-kind: method
trace: []
```

store caches one page, evicting the least recently used pages until the cache
fits its byte budget.

#### CODE-cli-removeLocked-430ef72: removeLocked
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1407
x-reqmd.symbol-kind: method
trace: []
```

removeLocked drops one entry and its bytes.

#### CODE-cli-render-a511e5c: render
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1416
x-reqmd.symbol-kind: method
trace: []
```

render returns the page for key, rendering it through fn at most once at a
time. Concurrent requests for the same key share that one render.

### CODE-cli-pageEntry-041696c: pageEntry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1335
x-reqmd.symbol-kind: type
trace: []
```

pageEntry is one cached page body.

### CODE-cli-pageCall-c896e68: pageCall
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1342
x-reqmd.symbol-kind: type
trace: []
```

pageCall is one in-flight render other requests for the same key wait on.

### CODE-cli-newPageCache-65e8a72: newPageCache
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve.go
x-reqmd.source-line: 1350
x-reqmd.symbol-kind: function
trace: []
```

newPageCache returns a cache holding at most maxSize bytes of pages.

## internal/cli/serve\_semantic\_test.go
### CODE-cli-fakeEmbedder-2d2ab6a: fakeEmbedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: type
trace: []
```

fakeEmbedder is a deterministic search.Embedder: a tiny synonym table maps
words onto concept dimensions, so a test gets a real semantic neighbour
(cosine 1) without a network, a model cache or a real model.

#### CODE-cli-Dims-6620443: Dims
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: method
trace: []
```

Dims is the fake's width.

#### CODE-cli-Close-4b36908: Close
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 53
x-reqmd.symbol-kind: method
trace: []
```

Close is a no-op: the fake holds no weights.

#### CODE-cli-Encode-a31cbd6: Encode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 56
x-reqmd.symbol-kind: method
trace: []
```

Encode embeds one text.

#### CODE-cli-EncodeMany-626afc9: EncodeMany
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: method
trace: []
```

EncodeMany embeds a batch, or reports the armed failure.

#### CODE-cli-encode-ff665f6: encode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 74
x-reqmd.symbol-kind: method
trace: []
```

encode sets one component per concept word the text contains.

### CODE-cli-newFakeEmbedder-3387afa: newFakeEmbedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 38
x-reqmd.symbol-kind: function
trace: []
```

newFakeEmbedder returns a fake whose "temperature" family shares a concept
with "heat", which no requirement spells.

### CODE-cli-fakeFactory-4e1b554: fakeFactory
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 87
x-reqmd.symbol-kind: function
trace: []
```

fakeFactory is an embedder factory returning one fake and counting calls.

### CODE-cli-gatedEmbedder-eeedbe8: gatedEmbedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: type
trace: []
```

gatedEmbedder blocks EncodeMany while the gate is armed, so a test can look at
the palette status while a rebuild is in flight.

#### CODE-cli-open-d36ef82: open
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 115
x-reqmd.symbol-kind: method
trace: []
```

open releases the gate, at most once, so a failed assertion cannot leave the
build blocked in a shutdown that waits for it.

#### CODE-cli-EncodeMany-bd12497: EncodeMany
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 118
x-reqmd.symbol-kind: method
trace: []
```

EncodeMany signals once and blocks while the gate is armed.

### CODE-cli-newGatedEmbedder-f25acf8: newGatedEmbedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: function
trace: []
```

newGatedEmbedder returns a gated fake; release it to let a rebuild finish.

### CODE-cli-slowEmbedder-e01561a: slowEmbedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 131
x-reqmd.symbol-kind: type
trace: []
```

slowEmbedder blocks the build until the build context is cancelled, and counts
the Close calls the engine's shutdown makes.

#### CODE-cli-EncodeMany-0332369: EncodeMany
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 139
x-reqmd.symbol-kind: method
trace: []
```

EncodeMany parks until the build is cancelled: shutdown must release it.

#### CODE-cli-Close-8230868: Close
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 149
x-reqmd.symbol-kind: method
trace: []
```

Close counts the releases of the embedder.

### CODE-cli-semanticServe-c243d12: semanticServe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 156
x-reqmd.symbol-kind: function
trace: []
```

semanticServe starts a serveData over root with the given semantic settings and
a fake embedder, and stops the background build when the test ends.

### CODE-cli-waitSemanticStatus-fe11b64: waitSemanticStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 167
x-reqmd.symbol-kind: function
trace: []
```

waitSemanticStatus waits for the background build to reach want.

### CODE-cli-TestServeSemanticFlags-6507d31: TestServeSemanticFlags
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 185
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticFlags pins the flag rules of section 2.5 without starting a
server: an explicit model implies --semantic, the env var only picks a preset,
and neither a bad preset nor a negative budget survives validation.

### CODE-cli-TestServeSemanticBadFlagsExitOne-2968524: TestServeSemanticBadFlagsExitOne
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 253
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticBadFlagsExitOne pins the two fail-fast flags: a plain error
from RunE is exit code 1, and it names every preset the user could pick.

### CODE-cli-TestResolveModelCacheDir-850241b: TestResolveModelCacheDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 277
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-resolveModelCacheDir-0295847
```

TestResolveModelCacheDir pins the cache-dir precedence and the one failure
mode: no env var and no user cache dir is an error, not a panic.

### CODE-cli-TestServeSemanticIndexingReachesReady-eacdfb8: TestServeSemanticIndexingReachesReady
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 330
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticIndexingReachesReady pins the background build and the hybrid
answer: serve reports indexing first, then fuses vector neighbours into the
text hits, and an exact ID stays pinned at rank 1.

### CODE-cli-TestServeSemanticEditDuringLoadKeepsLoad-047b773: TestServeSemanticEditDuringLoadKeepsLoad
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 380
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticEditDuringLoadKeepsLoad pins that an edit only cancels a
build: cancelling an in-flight model load would restart the download and
re-print the "loading model" line for the same run.

### CODE-cli-TestServeSemanticMaxReqsHatch-1d1f035: TestServeSemanticMaxReqsHatch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 421
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticMaxReqsHatch pins decision D7's ordering: the count hatch
runs before the model is loaded, so an oversized tree never downloads weights,
and the endpoint keeps answering full-text hits.

### CODE-cli-TestServeSemanticLoadFailure-e491c9c: TestServeSemanticLoadFailure
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 445
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticLoadFailure pins the degradation: a model that cannot load is
reported as an error status, and the server keeps answering from text.

### CODE-cli-TestServeSemanticOffWithoutFlag-a4f592f: TestServeSemanticOffWithoutFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 464
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticOffWithoutFlag pins the default path: no engine, no vectors,
and the response says semantic search is off.

### CODE-cli-TestServeSemanticRebuildReportsIndexing-96dafd8: TestServeSemanticRebuildReportsIndexing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 481
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticRebuildReportsIndexing pins the stale-tree window: between an
edit and the rebuilt vectors, the engine is still ready for the tree it
indexed, so the handler must answer from the published index instead and the
palette must not claim ready.

### CODE-cli-TestServeSemanticRebuildAfterReady-334edf4: TestServeSemanticRebuildAfterReady
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 534
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticRebuildAfterReady pins a rebuild long after the engine is
ready: the edit re-indexes, and the hybrid hits and their hrefs follow it.

### CODE-cli-TestServeSemanticShutdownDuringBuild-5ad58d3: TestServeSemanticShutdownDuringBuild
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 570
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticShutdownDuringBuild pins the shutdown contract: cancelling
serve closes the engine exactly once, releases the build, and leaves no
goroutine behind.

### CODE-cli-TestServeSemanticDisabledMemory-ac3a389: TestServeSemanticDisabledMemory
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 606
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticDisabledMemory pins decision D7's memory hatch as the handler
reports it: the engine's own status is relayed, and text search keeps working.

### CODE-cli-TestServeSemanticTreeShrinkLeavesDisabledLimit-e639562: TestServeSemanticTreeShrinkLeavesDisabledLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 633
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticTreeShrinkLeavesDisabledLimit pins the hatch as a per-tree
decision: a run that was disabled_limit and whose tree then shrinks below
--semantic-max-reqs moves to indexing and on to ready.

### CODE-cli-TestServeSemanticBuildWithDeadContextDoesNotLoad-bc7f8a3: TestServeSemanticBuildWithDeadContextDoesNotLoad
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 691
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticBuildWithDeadContextDoesNotLoad pins the startup race: a build
whose context died before it reached the load must not download the model, and
must not leave the loading flag set for every later edit to wait on.

### CODE-cli-TestServeSearchHybridKeepsEngineState-b732295: TestServeSearchHybridKeepsEngineState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 727
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchHybridKeepsEngineState pins that a hybrid answer keeps the state
its own snapshot was fused under: the handler reads a state before it asks the
engine, and installing that read afterwards would let a response claim ready
while its hits came from the engine's text-only fallback.

### CODE-cli-TestServeSemanticConcurrentSearch-7f5a3d3: TestServeSemanticConcurrentSearch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_semantic_test.go
x-reqmd.source-line: 769
x-reqmd.symbol-kind: function
trace: []
```

TestServeSemanticConcurrentSearch hits the endpoint from several readers while
a semantic rebuild swaps the index and the vectors, under -race.

## internal/cli/serve\_test.go
### CODE-cli-serveGet-b4a9bce: serveGet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: function
trace: []
```

serveGet serves one request from the handler and returns the recorder.

### CODE-cli-servedIDs-a80eea4: servedIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: function
trace: []
```

servedIDs lists the requirement IDs the snapshot's graph holds.

### CODE-cli-TestServeDiscover\_WholeTree-62ae3f1: TestServeDiscover\_WholeTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 57
x-reqmd.symbol-kind: function
trace: []
```

TestServeDiscover_WholeTree verifies the serve pipeline builds the graph
and exports from the full tree: every requirement is served and coverage
resolves across documents.

### CODE-cli-TestServeProjectHome-f425efc: TestServeProjectHome
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: function
trace: []
```

TestServeProjectHome verifies `/` serves the project home page instead of
redirecting to the first document.

### CODE-cli-TestServeBodiesWaitForSnapshot-1194fb6: TestServeBodiesWaitForSnapshot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 108
x-reqmd.symbol-kind: function
trace: []
```

TestServeBodiesWaitForSnapshot covers the torn-read contract: a stale
document hash waits for the in-flight re-check, then renders the new prose.

### CODE-cli-TestServeBodiesStale503-52c4c03: TestServeBodiesStale503
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: function
trace: []
```

TestServeBodiesStale503 pins the persistent-mismatch answer: no snapshot ever
catches up, so the request refuses to render mismatched prose.

### CODE-cli-TestServePageKeyClampsToLastPage-324c436: TestServePageKeyClampsToLastPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 155
x-reqmd.symbol-kind: function
trace: []
```

TestServePageKeyClampsToLastPage pins the cache key: an unbounded ?page=N
must not cache a byte-identical copy of the only page per value.

### CODE-cli-TestPageCacheEvictsByBytes-76a7154: TestPageCacheEvictsByBytes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 179
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-pageCache-fcb1482
```

TestPageCacheEvictsByBytes keeps the cache inside its byte budget.

### CODE-cli-TestPageCacheDropsSupersededRender-a66efe8: TestPageCacheDropsSupersededRender
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 200
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-pageCache-fcb1482
```

TestPageCacheDropsSupersededRender is the reload regression: a page rendered
for snapshot N must neither be cached nor handed to a request after snapshot
N+1 is published, or a reload keeps showing pre-edit content until the next
edit.

### CODE-cli-TestPageCacheSingleFlight-a5970ac: TestPageCacheSingleFlight
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 231
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-pageCache-fcb1482
```

TestPageCacheSingleFlight renders one page once for two concurrent requests.

### CODE-cli-result-e3caf9a: result
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 235
x-reqmd.symbol-kind: type
trace: []
```

### CODE-cli-searchSchema-12eb9fc: searchSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 273
x-reqmd.symbol-kind: const
trace: []
```

searchSchema declares the custom `variant` attribute and the imported-proxy
flag, so a test can filter on an attribute and pin the imported exclusion.

### CODE-cli-writeSearchSpec-f5c1581: writeSearchSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 289
x-reqmd.symbol-kind: function
trace: []
```

writeSearchSpec builds two documents: sys holds an approved and a draft
requirement, sw holds an approved client tracing sys plus an imported proxy.

### CODE-cli-serveSearch-e0d804a: serveSearch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 304
x-reqmd.symbol-kind: function
trace: []
```

serveSearch calls the search endpoint and decodes the response envelope.

### CODE-cli-searchIDs-0cea7cf: searchIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 319
x-reqmd.symbol-kind: function
trace: []
```

searchIDs lists the hit IDs of a response.

### CODE-cli-sortedIDs-66cd07c: sortedIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 329
x-reqmd.symbol-kind: function
trace: []
```

sortedIDs lists a response's hit IDs in sorted order, for set comparisons:
BM25 order is a ranking, not part of the contract under test here.

### CODE-cli-TestServeSearchHandler-6bc7836: TestServeSearchHandler
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 337
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchHandler covers the /api/search envelope: one documented hit, the
no-store answer, and an empty result that still serializes as [].

### CODE-cli-TestServeSearchFilters-4358ce9: TestServeSearchFilters
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 396
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchFilters covers the doc, level, status, verdict and attr filters
and the facets they scope.

### CODE-cli-TestServeSearchEmptyQueryWithFilter-0013c3f: TestServeSearchEmptyQueryWithFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 430
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchEmptyQueryWithFilter pins the documented empty-query answer: no
hits, but facets over the records the filters select.

### CODE-cli-TestServeSearchExcludesImported-cc431c1: TestServeSearchExcludesImported
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 453
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchExcludesImported pins that an imported code proxy is served by
the graph but never indexed.

### CODE-cli-TestServeSearchLimit-91b2de5: TestServeSearchLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 474
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchLimit covers the documented limit default and maximum.

### CODE-cli-TestServeSearchMethodNotAllowed-ba56df4: TestServeSearchMethodNotAllowed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 511
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchMethodNotAllowed pins GET-only.

### CODE-cli-TestServeSearchBeforeIndex-ece1747: TestServeSearchBeforeIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 526
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchBeforeIndex pins the cold-start answer: no published index is an
empty response, not a 404.

### CODE-cli-TestServeSearchIncrementalRebuild-341f3fd: TestServeSearchIncrementalRebuild
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 543
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchIncrementalRebuild pins the per-file record cache: an edit
reprojects the changed file only, a new file joins the index and a deleted
file's records and cache entry go.

### CODE-cli-TestServeSearchIndexPublishesWithSnapshot-77a0b51: TestServeSearchIndexPublishesWithSnapshot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 602
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchIndexPublishesWithSnapshot pins that an index becomes
searchable only together with the snapshot it was projected from: a request
must never search the next tree while pages still render this one.

### CODE-cli-TestServeSearchHashMismatchKeepsCache-ee3f652: TestServeSearchHashMismatchKeepsCache
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 649
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchHashMismatchKeepsCache pins decision D2's mid-edit rule: a file
whose bytes no longer match the snapshot's hash keeps its previous records, and
the mismatch never fails the snapshot. The cache entry's hash is neither the
snapshot's nor the disk's, so neither the cache hit nor the freshness check can
short-circuit past the mismatch branch.

### CODE-cli-TestServeSearchColdReadLossWarns-a5e74f0: TestServeSearchColdReadLossWarns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 710
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchColdReadLossWarns pins decision D2's one lossy path: a file
with no cached records that cannot be projected loses its requirements for the
cycle, so it must say so instead of dropping them silently.

### CODE-cli-TestServeSearchVerdictRefreshOnCacheHit-1f8ac08: TestServeSearchVerdictRefreshOnCacheHit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 747
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchVerdictRefreshOnCacheHit pins that a verdict moved by a results
file reaches the index even though the requirement's markdown is byte-identical:
the cache hit re-derives the verdict, the facet and the filter follow it.

### CODE-cli-TestServeSearchRefreshesCachedDocFields-0edd4b2: TestServeSearchRefreshesCachedDocFields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 797
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchRefreshesCachedDocFields pins that a cache hit re-derives the
fields a record inherits from the graph rather than from its own file: a
schema-only cycle leaves every markdown file untouched, yet the index must
agree with the page it is served beside.

### CODE-cli-TestServeSearchConcurrentReads-045edb4: TestServeSearchConcurrentReads
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 824
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchConcurrentReads hits the endpoint while a rebuild swaps the
index, under -race.

### CODE-cli-TestServeSearchRefreshesCachedRecordKey-dfa082d: TestServeSearchRefreshesCachedRecordKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 869
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchRefreshesCachedRecordKey pins that a cache hit re-derives the
record's global key as well: a schema edit that renames a document leaves every
markdown file byte-identical, yet a key still spelling the old document
collides in the index and in the engine's row maps.

### CODE-cli-writePaginatedSpec-17ee12a: writePaginatedSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 904
x-reqmd.symbol-kind: function
trace: []
```

writePaginatedSpec builds a tree above the pagination threshold: one document
with 25,001 requirements (so page 2 exists) whose first requirement links to a
page-2 requirement that is itself in the broken-trace queue.

### CODE-cli-TestServePagination-ccc5a4e: TestServePagination
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 929
x-reqmd.symbol-kind: function
trace: []
```

TestServePagination covers the on-demand page routes: page 1 links to page 2,
page 2 is a real page with its own requirements, a cross-page trace link and a
project-home queue link both address the page that holds the requirement.

### CODE-cli-TestServePageMatchesExport-b42484c: TestServePageMatchesExport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 1008
x-reqmd.symbol-kind: function
trace: []
```

TestServePageMatchesExport below the pagination threshold: the served page and
the served project home are byte-identical to the exported ones.

### CODE-cli-TestServeSnapshotHoldsNoWholeTreeModel-421cf3b: TestServeSnapshotHoldsNoWholeTreeModel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 1108
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-serveSnapshot-2e2682e
```

TestServeSnapshotHoldsNoWholeTreeModel keeps the M3 decoupling honest: the
snapshot carries the graph and metadata only, never per-requirement state,
a title map or a link map.

### CODE-cli-TestBrowserURL-1c71586: TestBrowserURL
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 1129
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-browserURL-71cd2aa
```

TestBrowserURL covers the --open URL: a host-less listen address (":9090",
which serve's own example uses) must still yield a URL the browser accepts.

### CODE-cli-TestServeApply\_ResultsOnlyCycleRepublishes-21f643f: TestServeApply\_ResultsOnlyCycleRepublishes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 1149
x-reqmd.symbol-kind: function
trace: []
```

TestServeApply_ResultsOnlyCycleRepublishes pins serve's republish gate: a
results-file edit moves no document file, so a gate on Changed alone left the
served verdicts and the home-page fail count at their old values while the
tree's check had already failed.

### CODE-cli-writeCTRFStatus-c4ed397: writeCTRFStatus
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-001
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 1177
x-reqmd.symbol-kind: function
trace: []
```

writeCTRFStatus writes a one-test CTRF report bound to SW-001.

### CODE-cli-TestServeMultiFileH1Section-2100511: TestServeMultiFileH1Section
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 1186
x-reqmd.symbol-kind: function
trace: []
```

TestServeMultiFileH1Section pins that serve reads a document's bodies the way
`export html` does: a document's later .md file keeps its h1 as a titled
section, so the page shows a section heading and an outline entry instead of
an untitled preamble.

### CODE-cli-TestServeDocHrefEncodesPageName-95ad1ac: TestServeDocHrefEncodesPageName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 1239
x-reqmd.symbol-kind: function
trace: []
```

TestServeDocHrefEncodesPageName pins that a served page's name is
percent-encoded in every href while the routing map stays keyed on the raw
file name: the browser asks for /a%23b-requirements.html and net/http decodes
the path before the handler looks it up.

### CODE-cli-TestServeSearchHead-5eff070: TestServeSearchHead
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 1267
x-reqmd.symbol-kind: function
trace: []
```

TestServeSearchHead pins HEAD on /api/search: the GET headers with no body,
while other methods still answer 405 with the allowed set.

### CODE-cli-TestServeSSEClientCap-4085844: TestServeSSEClientCap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 1299
x-reqmd.symbol-kind: function
trace: []
```

TestServeSSEClientCap pins the live-reload cap: past maxSSEClients the
handler answers 503 with a retry hint instead of holding another connection.

### CODE-cli-TestServeSSELiveReload-c2f2988: TestServeSSELiveReload
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 1320
x-reqmd.symbol-kind: function
trace: []
```

TestServeSSELiveReload keeps the live-reload stream working under the cap and
the per-write deadline: a client connects, the watcher publishes, and the
client reads the reload event.

### CODE-cli-waitForSSELine-bac68dc: waitForSSELine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/serve_test.go
x-reqmd.source-line: 1361
x-reqmd.symbol-kind: function
trace: []
```

waitForSSELine reads lines until want arrives, failing the test if the stream
closes first.

## internal/cli/session.go
### CODE-cli-defaultDebounce-b48b2f7: defaultDebounce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: const
trace: []
```

defaultDebounce is the file-event debounce both resident commands use.

### CODE-cli-session-a3e10dd: session
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: type
trace: []
```

session is the load-then-run step every tree-reading command shares. It owns
the output stream the command writes to, so report formatting and its error
wording are not re-implemented per command, and it owns the exit status of the
failures the command still writes its output for.

#### CODE-cli-load-dcc9ca5: load
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 58
x-reqmd.symbol-kind: method
trace: []
```

load runs spec.Load with the flags the user set, reports the filter warnings
and the tree's file-level failures, and records the failure exit code.

#### CODE-cli-writeOutput-d4265fd: writeOutput
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: method
trace: []
```

writeOutput writes the report in the format the flags selected, so a command
only says what to write, not how a write failure is worded.

### CODE-cli-newSession-b04270d: newSession
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 48
x-reqmd.symbol-kind: function
trace: []
```

newSession binds a command's output stream and report format.

A tree-level parse failure is carried by the exit code, not by an error return:
the command has already written its documented object (a listing, a stats
table, the exported files) and only the run's status is left to report. The
post-run hook is where that status is applied, so every command that loads a
tree reports the same code without a line of its own.

### CODE-cli-writeParseErrors-48a626a: writeParseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 83
x-reqmd.symbol-kind: function
trace: []
```

writeParseErrors writes the tree's file-level read and parse failures one per
line, for the commands whose own output format has no parse-error section.

### CODE-cli-watchChanges-e5e1a4f: watchChanges
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 106
x-reqmd.symbol-kind: function
trace: []
```

watchChanges runs the resident loop every watch-mode command shares: it opens
the file watch and hands each change batch to apply until ctx is canceled. A
failed apply is reported and the loop keeps watching, because the developer is
about to fix it.

### CODE-cli-logStamp-1e6512a: logStamp
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 128
x-reqmd.symbol-kind: function
trace: []
```

logStamp writes one timestamped progress line to stderr.

### CODE-cli-signalContext-3da251a: signalContext
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 134
x-reqmd.symbol-kind: function
trace: []
```

signalContext returns a context cancelled on Ctrl-C or a termination request,
so a resident command stops on `kill` as well as on ^C.

### CODE-cli-formatMS-0c614d0: formatMS
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 139
x-reqmd.symbol-kind: function
trace: []
```

formatMS renders a duration as whole milliseconds.

### CODE-cli-changeLabel-3782dcf: changeLabel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 147
x-reqmd.symbol-kind: function
trace: []
```

changeLabel names what one cycle moved. Changed counts documents — a cycle
that re-reads several files of one document reports one — and a results-only
cycle re-reads no document at all but does change verdicts and counts, so it
must not be reported as "0 documents changed".

### CODE-cli-exitOnFindings-1df4cfc: exitOnFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 164
x-reqmd.symbol-kind: function
trace: []
```

exitOnFindings maps a report exit code to the process status: a clean run is
no error, findings are carried by reporter.ExitCodeError which main translates.

### CODE-cli-verdictsFromGraph-d3587d7: verdictsFromGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/session.go
x-reqmd.source-line: 172
x-reqmd.symbol-kind: function
trace: []
```

verdictsFromGraph adapts the graph's measure verdicts for the exporters.

## internal/cli/sharedview\_test.go
### CODE-cli-TestFilterView\_CommandsAgreeOnDuplicateIDDeclarations-f98e4ad: TestFilterView\_CommandsAgreeOnDuplicateIDDeclarations
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - DUP-001
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/sharedview_test.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: function
trace: []
```

TestFilterView_CommandsAgreeOnDuplicateIDDeclarations pins the one filtered
view every tree-reading command reports from. DUP-001 is declared twice — doc
a's low-priority declaration comes first, doc b's high-priority one second —
and the graph analyses the surviving (first) declaration only, so what a
command shows and what it reports have to come from the same rule:

	matches `priority == "low"`  → the surviving declaration is in view: doc a's
	                               row plus its broken-ref and duplicate-id
	                               findings.
	matches `priority == "high"` → only a dropped declaration matched: doc b's
	                               row, and no finding at all, because analysing
	                               doc a would report a declaration the filter
	                               excluded.

check, ls, stats and export json must agree on both, per requirement row and
per finding. They used to disagree: check applied the two-set rule while the
spec pipeline (ls, stats, export) filtered the graph by the union of matched
IDs, so export json wrote doc b's row next to doc a's findings.

### CODE-cli-runCheckView-beb1065: runCheckView
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/sharedview_test.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: function
trace: []
```

runCheckView returns check's requirement rows (doc basename + ID) and its
findings as (req_id, code) pairs. A filtered run that reports findings also
returns an exit-code error, which is the report being right, not the call
failing.

### CODE-cli-runListRows-b35e011: runListRows
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/sharedview_test.go
x-reqmd.source-line: 109
x-reqmd.symbol-kind: function
trace: []
```

runListRows returns ls's requirement rows (doc basename + ID).

### CODE-cli-runStatsTotal-45574a7: runStatsTotal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/sharedview_test.go
x-reqmd.source-line: 140
x-reqmd.symbol-kind: function
trace: []
```

runStatsTotal returns stats's filtered requirement count.

### CODE-cli-runExportJSON-97e8cdc: runExportJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/sharedview_test.go
x-reqmd.source-line: 157
x-reqmd.symbol-kind: function
trace: []
```

runExportJSON exports the NDJSON tables and returns the requirement rows (doc
basename + ID) and the findings as (req_id, code) pairs.

### CODE-cli-ndjsonLines-d29ccd2: ndjsonLines
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/sharedview_test.go
x-reqmd.source-line: 189
x-reqmd.symbol-kind: function
trace: []
```

ndjsonLines returns the non-empty lines of an NDJSON table.

## internal/cli/skill\_install.go
### CODE-cli-skillRoots-084ae11: skillRoots
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: var
trace: []
```

skillRoots are the well-known Agent Skills roots. Every vendor accepts the
same <root>/<skill>/SKILL.md layout, so one file serves all of them; only the
root differs per agent, and only `agents` is vendor-neutral.

### CODE-cli-skillRoot-c658758: skillRoot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: type
trace: []
```

### CODE-cli-skillInstalled-e7046e2: skillInstalled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

What the write policy did with one skill file.

### CODE-cli-skillUnchanged-996bee9: skillUnchanged
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

What the write policy did with one skill file.

### CODE-cli-skillUpdated-f7d667f: skillUpdated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

What the write policy did with one skill file.

### CODE-cli-skillInstallConfig-d268481: skillInstallConfig
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: type
trace: []
```

### CODE-cli-newSkillCmd-8124698: newSkillCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 46
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-newSkillInstallCmd-cf2b419: newSkillInstallCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 56
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-skillInstallRoots-5caa444: skillInstallRoots
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 104
x-reqmd.symbol-kind: function
trace: []
```

skillInstallRoots resolves the flags to one root per target, in flag order
and without duplicates, so `--target agents,all` writes and reports once.

### CODE-cli-lookupSkillRoot-24898da: lookupSkillRoot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 152
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-runSkillInstall-888353c: runSkillInstall
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 161
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-installSkill-92cb203: installSkill
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install.go
x-reqmd.source-line: 186
x-reqmd.symbol-kind: function
trace: []
```

installSkill writes one skill into root, rewriting the file only when its
content actually changed so a re-run keeps timestamps and reports no drift.

## internal/cli/skill\_install\_test.go
### CODE-cli-TestSkills\_Embedded-56fe8d4: TestSkills\_Embedded
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace: []
```

TestSkills_Embedded checks the bundled skills carry the frontmatter every
agent needs, and that the folder name matches the declared skill name.

### CODE-cli-TestSkillInstall\_SameStatusesAcrossRuns-ab3dd8b: TestSkillInstall\_SameStatusesAcrossRuns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install_test.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: function
trace: []
```

TestSkillInstall_SameStatusesAcrossRuns is the update path: a fresh install
reports installed, an untouched re-run unchanged, and a hand-edited file
updated.

### CODE-cli-TestSkillInstall\_Roots-7cac2d9: TestSkillInstall\_Roots
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install_test.go
x-reqmd.source-line: 73
x-reqmd.symbol-kind: function
trace: []
```

TestSkillInstall_Roots pins the vendor roots, including the ones where the
global layout differs from the project layout (copilot).

### CODE-cli-TestSkillInstall\_FlagErrors-7fccafd: TestSkillInstall\_FlagErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install_test.go
x-reqmd.source-line: 112
x-reqmd.symbol-kind: function
trace: []
```

TestSkillInstall_FlagErrors checks the combinations that would otherwise
silently ignore a flag.

### CODE-cli-TestSkillInstall\_RefusesSymlink-bc158b4: TestSkillInstall\_RefusesSymlink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install_test.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: function
trace: []
```

TestSkillInstall_RejectsSymlink makes sure installation never writes through
a link that points somewhere else.

### CODE-cli-TestSkillInstall\_CommandRejectsArgs-201d5de: TestSkillInstall\_CommandRejectsArgs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/skill_install_test.go
x-reqmd.source-line: 161
x-reqmd.symbol-kind: function
trace: []
```

TestSkillInstall_CommandRejectsArgs keeps the command a pure flag surface.

## internal/cli/stats.go
### CODE-cli-newStatsCmd-a1a9c0e: newStatsCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/stats.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: function
trace: []
```

## internal/cli/summaries.go
### CODE-cli-listingParseOptions-fda27ca: listingParseOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/summaries.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace: []
```

listingParseOptions selects what a listing parses. Only the unfiltered
listing may drop prose: filter pruning reads it to decide whether a leaf
section has content and survives, so a filtered run keeps the bodies.

### CODE-cli-buildDocSummaries-91fc2d7: buildDocSummaries
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/summaries.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace: []
```

buildDocSummaries converts parsed documents into a slice of DocumentSummary
for use by list and stats commands. Rows contain every node — requirements
and information items (containers + info blocks) — in document order.

## internal/cli/testutil\_test.go
### CODE-cli-writeFile-467aec0: writeFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: function
trace: []
```

writeFile writes content to rel under dir, creating parent directories.

### CODE-cli-runCmd-d07ae24: runCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 33
x-reqmd.symbol-kind: function
trace: []
```

runCmd executes a cobra command with args, capturing stdout+stderr. Errors and
usage are silenced the way the root command silences them, so what a test sees
is what main prints, not cobra's own "Error:" line.

### CODE-cli-ansiSeq-6d04997: ansiSeq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 46
x-reqmd.symbol-kind: var
trace: []
```

ansiSeq matches the color escapes the text reporters emit.

### CODE-cli-stripANSI-f6ad5d0: stripANSI
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: function
trace: []
```

stripANSI removes the color escapes, so a test pins the text a terminal shows.

### CODE-cli-mdReq-02dc542: mdReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: function
trace: []
```

mdReq renders a requirement heading plus its ```reqmd YAML block.

### CODE-cli-variantSchema-bec263f: variantSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 61
x-reqmd.symbol-kind: const
trace: []
```

variantSchema is a minimal schema declaring the custom `variant`
attribute. `status`, `trace`, and `requires-trace-from` are reqmd
built-ins injected automatically, so they need no declaration.

### CODE-cli-verifySchema-d624d19: verifySchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 75
x-reqmd.symbol-kind: const
trace: []
```

verifySchema adds the custom `verify` attribute used by measures in the
--filter + --results test.

### CODE-cli-writeVariantSpec-296fae0: writeVariantSpec
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-001
  - SW-002
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 92
x-reqmd.symbol-kind: function
trace: []
```

writeVariantSpec creates a single-document spec with SW-001 (Base) and
SW-002 (Premium). Returns the spec root.

### CODE-cli-writeDisjointSpec-f42e401: writeDisjointSpec
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-001
  - SYS-001
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 104
x-reqmd.symbol-kind: function
trace: []
```

writeDisjointSpec creates a two-doc spec whose only trace link (SW-001
[Base] → SYS-001 [Premium]) has zero variant overlap. Returns the root.

### CODE-cli-writeDisjointCleanSpec-b19b8f4: writeDisjointCleanSpec
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-001
  - SYS-001
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 117
x-reqmd.symbol-kind: function
trace: []
```

writeDisjointCleanSpec is like writeDisjointSpec but the trace link
overlaps (SW-001 [Base, Premium] → SYS-001 [Premium]) and the sw
schema declares `x-reqmd.disjoint-check: variant`.

### CODE-cli-writeCoverageSpec-23183cf: writeCoverageSpec
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SYS-001
  - SW-001
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 130
x-reqmd.symbol-kind: function
trace: []
```

writeCoverageSpec creates a two-doc V-model: SYS-001 (Base) expects
coverage from the software level; its only provider SW-001 (Premium)
traces to it. Returns the root.

### CODE-cli-writeMeasureSpec-22b61dd: writeMeasureSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 142
x-reqmd.symbol-kind: function
trace: []
```

writeMeasureSpec creates a single-doc spec with one Base measure
(verify: Test) that a manual result can trace to.

### CODE-cli-writeManualResult-1d27831: writeManualResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 152
x-reqmd.symbol-kind: function
trace: []
```

writeManualResult creates a manual-results dir with a single result of
the given outcome tracing to measureID. Returns the results dir.

### CODE-cli-gitHelper-0ba8471: gitHelper
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 172
x-reqmd.symbol-kind: function
trace: []
```

gitHelper returns a closure that runs git commands in dir with a
hermetic identity, failing the test on any error.

### CODE-cli-captureStderr-33a488f: captureStderr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 189
x-reqmd.symbol-kind: function
trace: []
```

captureStderr runs fn with os.Stderr redirected and returns what was written.
Filter warnings are printed straight to stderr (they are not part of a
command's output stream), so this is the only way to assert on them.

The pipe is drained while fn runs: a pipe buffers 64 KiB, so reading only
after fn returns deadlocks a command that writes more than that.

### CODE-cli-captured-9794e5d: captured
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 197
x-reqmd.symbol-kind: type
trace: []
```

### CODE-cli-TestCaptureStderrDrainsConcurrently-5b6d802: TestCaptureStderrDrainsConcurrently
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/testutil_test.go
x-reqmd.source-line: 224
x-reqmd.symbol-kind: function
trace: []
```

TestCaptureStderrDrainsConcurrently pins the concurrent read: a command that
writes more than the pipe's 64 KiB buffer would block forever on the write if
the read only started after it returned.

## internal/cli/version\_test.go
### CODE-cli-TestVersionFlagAlwaysExists-97ff59a: TestVersionFlagAlwaysExists
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/version_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace: []
```

TestVersionFlagAlwaysExists pins that --version is always available. cobra
omits the flag when the version string is empty, which is exactly what a
plain `go build` produces, so before this a dev build answered
"unknown flag: --version".

## internal/cli/watch.go
### CODE-cli-watchEvent-d5da98e: watchEvent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: type
trace: []
```

watchEvent is one NDJSON line of `watch --json`: one line per check cycle, so
an editor or IDE can drive a status bar without parsing the full report. The
findings themselves are one `check --json` away.

### CODE-cli-newWatchCmd-8b1f6da: newWatchCmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-runWatch-d0d2747: runWatch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch.go
x-reqmd.source-line: 108
x-reqmd.symbol-kind: function
trace: []
```

runWatch keeps the tree resident and re-checks incrementally until Ctrl-C.
Once the session has started it never returns a failure exit code: a watch
session reports what is wrong and keeps watching, because the developer is
about to fix it. A session that cannot start returns the failure, because
nothing was checked.

### CODE-cli-runWatchContext-603ef4e: runWatchContext
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch.go
x-reqmd.source-line: 116
x-reqmd.symbol-kind: function
trace: []
```

runWatchContext is runWatch with a caller-owned context, so the resident loop
can be driven (and stopped) without a process signal.

### CODE-cli-printWatchUpdate-65e3bf8: printWatchUpdate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch.go
x-reqmd.source-line: 173
x-reqmd.symbol-kind: function
trace: []
```

printWatchUpdate prints one incremental cycle: a one-line summary followed by
the findings that are active now. The full per-requirement report is
deliberately not reprinted — on a large tree it would drown the terminal.

### CODE-cli-writeWatchEvent-addb99f: writeWatchEvent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: function
trace: []
```

writeWatchEvent emits one compact NDJSON line for the cycle.

### CODE-cli-writeWatchError-702a231: writeWatchError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch.go
x-reqmd.source-line: 224
x-reqmd.symbol-kind: function
trace: []
```

writeWatchError emits the event for a cycle that could not be applied. Its
exit_code is the one a cold run over the same tree fails with: a cycle that
cannot be applied is a command-level failure (most often a --filter that no
longer compiles against the schemas), which is exit 1, never a verdict on the
requirements and never 0 — a consumer must not read "0 errors, exit 0" while
the tree stopped being checkable.

### CODE-cli-writeWatchLine-a903007: writeWatchLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch.go
x-reqmd.source-line: 229
x-reqmd.symbol-kind: function
trace: []
```

writeWatchLine writes one marshalled NDJSON line.

## internal/cli/watch\_test.go
### CODE-cli-TestWriteWatchEventCountsErrorsOnce-851eec1: TestWriteWatchEventCountsErrorsOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch_test.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-writeWatchEvent-addb99f
```

TestWriteWatchEventCountsErrorsOnce pins the NDJSON contract: a cycle's
"errors" is the one number the workspace already composed from graph
findings, Pass 1 validation errors and parse errors. Adding the report's
counts on top would report two errors for one bad attribute.

### CODE-cli-TestWriteWatchErrorEmitsEvent-e070439: TestWriteWatchErrorEmitsEvent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch_test.go
x-reqmd.source-line: 57
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-writeWatchError-702a231
```

TestWriteWatchErrorEmitsEvent pins the failure channel: when a cycle cannot be
applied, an NDJSON consumer must learn it, or it keeps the last good counts
while the tree stopped being checkable. The event carries exit_code 1 — the code
a cold run fails a command-level cycle error with — never 0, which would read as
"the tree is fine".

### CODE-cli-syncBuffer-f2c3fbe: syncBuffer
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch_test.go
x-reqmd.source-line: 86
x-reqmd.symbol-kind: type
trace: []
```

syncBuffer is a bytes.Buffer safe for concurrent use: the resident loop writes
from its own goroutine while the test polls what it has written so far.

#### CODE-cli-Write-764c527: Write
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch_test.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-cli-String-8659c01: String
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch_test.go
x-reqmd.source-line: 97
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-cli-events-bf71bc9: events
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch_test.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: method
trace: []
```

events parses the NDJSON lines written so far, ignoring a line that is still
being written.

### CODE-cli-waitForEvent-05f1613: waitForEvent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch_test.go
x-reqmd.source-line: 125
x-reqmd.symbol-kind: function
trace: []
```

waitForEvent polls the resident loop's output until an event matching want
appears. The loop is fed by a real filesystem watcher, so an edit made before
the watcher was installed is simply lost: the caller rewrites (with different
bytes, since an identical write is a no-op) while this waits.

### CODE-cli-watchFilterSchema-6db3527: watchFilterSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch_test.go
x-reqmd.source-line: 143
x-reqmd.symbol-kind: function
trace: []
```

watchFilterSchema declares the attribute the filter names, until the schema is
written without it. note makes two spellings of the same state differ, which is
what lets the test re-deliver an edit the watcher never saw.

### CODE-cli-TestRunWatch\_SurvivesAFilterFailureEndToEnd-b4abc5b: TestRunWatch\_SurvivesAFilterFailureEndToEnd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch_test.go
x-reqmd.source-line: 168
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runWatch-d0d2747
```

TestRunWatch_SurvivesAFilterFailureEndToEnd drives the resident loop the way a
developer does: `watch --json` on a tree whose --filter compiles, then a schema
edit that removes the declaration the filter names. The cycle cannot be
applied, so the loop must emit the error event (exit_code 1, the message), stay
alive, and converge on the cold answer once the declaration is back — a
resident session that exited, or that reported a tree it could not check, would
leave the developer with a false verdict.

### CODE-cli-runWatchAgain-4189a95: runWatchAgain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch_test.go
x-reqmd.source-line: 238
x-reqmd.symbol-kind: function
trace: []
```

runWatchAgain rewrites the schema with the declaration restored until the loop
reports an applied cycle, and returns that event. A rewritten schema that the
watcher never saw is retried with a different description, because an
identical write is a no-op for the resident cycle.

### CODE-cli-TestWatch\_UncompilableFilterExitsOne-b6fbe97: TestWatch\_UncompilableFilterExitsOne
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/cli/watch_test.go
x-reqmd.source-line: 259
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-watch-7906aff
```

TestWatch_UncompilableFilterExitsOne pins the documented startup-failure list:
a --filter that does not compile against the schemas on disk is a session that
cannot start, so `watch` reports it and exits 1 like any other command that
could not run — it never starts a loop that would have to evaluate the tree
unfiltered.

## reqmd-code/internal/cli/extract.go
### CODE-cli-extractFlags-e5f6c43: extractFlags
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: type
trace: []
```

extractFlags carries the CLI flags for extraction. Using a struct
(rather than free-floating variables) keeps the flag state
self-contained and easy to pass to runExtract.

### CODE-cli-usageError-1c33494: usageError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract.go
x-reqmd.source-line: 102
x-reqmd.symbol-kind: function
trace: []
```

usageError marks an invocation the command cannot act on — a wrong argument
count, an unparsable flag — as exit code 2 and appends the usage line
SilenceUsage suppressed. A data error never takes this path: its message stays
one line.

### CODE-cli-runExtract-7eb6f35: runExtract
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract.go
x-reqmd.source-line: 109
x-reqmd.symbol-kind: function
trace:
  - SW-IMP-001
```

reqmd:trace SW-IMP-001
runExtract is the cobra RunE body: run the pipeline, encode the bundle,
write it, and report the summary on stderr.

## reqmd-code/internal/cli/extract\_test.go
### CODE-cli-runTestExtract-4e9ac61: runTestExtract
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: function
trace: []
```

runTestExtract runs an extraction and returns the decoded bundle plus the
captured stdout/stderr text.

### CODE-cli-renderTo-67c9ee2: renderTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: function
trace: []
```

renderTo renders the bundle through reqmd-import's own build path — the
same code the real pipeline runs after the JSON hop — and returns the
rendered files keyed by slash-separated path.

### CODE-cli-docByDir-0dbd5c9: docByDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: function
trace: []
```

docByDir returns the bundle document that renders into the given directory.

### CODE-cli-allItems-6d195a2: allItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 76
x-reqmd.symbol-kind: function
trace: []
```

allItems flattens a document's item tree in render order.

### CODE-cli-TestRunExtract\_HappyPath-574371b: TestRunExtract\_HappyPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 85
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

### CODE-cli-TestRunExtract\_RejectsMissingSource-d630987: TestRunExtract\_RejectsMissingSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 170
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

### CODE-cli-TestRunExtract\_RejectsFileAsSource-72cc925: TestRunExtract\_RejectsFileAsSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 181
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

### CODE-cli-TestRunExtract\_RejectsUnknownLang-8dbede0: TestRunExtract\_RejectsUnknownLang
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 194
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

### CODE-cli-TestRunExtract\_SkipsNoiseDirs-918e8cc: TestRunExtract\_SkipsNoiseDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 207
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

### CODE-cli-TestRunExtract\_LangFilter-d332500: TestRunExtract\_LangFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 227
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

### CODE-cli-TestRunExtract\_Deterministic-9e7d9d0: TestRunExtract\_Deterministic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 240
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

### CODE-cli-TestRunExtract\_NoSymbolsNotParseFailure-3044ec8: TestRunExtract\_NoSymbolsNotParseFailure
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 255
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_NoSymbolsNotParseFailure verifies that a file with no
extractable symbols (e.g. a package-doc-only .go file) is not counted
as a parse failure in the summary.

### CODE-cli-TestRunExtract\_MultiLanguage-f737d9d: TestRunExtract\_MultiLanguage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 268
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_MultiLanguage walks a source tree containing one file per
registered language and verifies that every language plugin self-registers
and claims its extension.

### CODE-cli-TestRunExtract\_OutputFile-1921355: TestRunExtract\_OutputFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 312
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_OutputFile verifies -o writes the bundle to a file and keeps
stdout clean.

### CODE-cli-keys-e9c83db: keys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 339
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-TestRunExtract\_DocCommentBecomesSection-a750dec: TestRunExtract\_DocCommentBecomesSection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 350
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_DocCommentBecomesSection verifies the wiring end to end: the
symbol keeps the reqmd block and its doc prose moves into a child section, and
a Markdown heading in the doc does not break the rendered nesting.

### CODE-cli-runTestExtractErr-5ee29d8: runTestExtractErr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 390
x-reqmd.symbol-kind: function
trace: []
```

runTestExtractErr runs an extraction that is expected to fail.

### CODE-cli-itemByTitle-26f19cd: itemByTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 401
x-reqmd.symbol-kind: function
trace: []
```

itemByTitle finds one item in a document tree by its title.

### CODE-cli-TestRunExtract\_ExplicitSymbolLink-68e02e2: TestRunExtract\_ExplicitSymbolLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 414
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_ExplicitSymbolLink covers the explicit marker path: a test
traces to a same-package function by name, and the link survives rendering.

### CODE-cli-TestRunExtract\_MethodScopes-cf53ed2: TestRunExtract\_MethodScopes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 442
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_MethodScopes covers receiver-qualified references and the
C++ `::` spelling.

### CODE-cli-TestRunExtract\_BasePackageResolution-b90ca57: TestRunExtract\_BasePackageResolution
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 472
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_BasePackageResolution covers external test packages, where
the test lives in a different document from the symbol it tests.

### CODE-cli-TestRunExtract\_UnresolvedSymbolIsFatal-64918f1: TestRunExtract\_UnresolvedSymbolIsFatal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 497
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_UnresolvedSymbolIsFatal pins the hard-error contract: no
bundle, no stdout, and an existing -o file is left untouched.

### CODE-cli-TestRunExtract\_AmbiguousSymbolIsFatal-ac93fec: TestRunExtract\_AmbiguousSymbolIsFatal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 537
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_AmbiguousSymbolIsFatal covers a reference that matches the
same name in two packages.

### CODE-cli-TestRunExtract\_MalformedMarkerIsFatal-d3e1009: TestRunExtract\_MalformedMarkerIsFatal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 564
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_MalformedMarkerIsFatal covers prose left on the directive.

### CODE-cli-TestRunExtract\_QualifiedAndOptOut-74add7a: TestRunExtract\_QualifiedAndOptOut
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 582
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_QualifiedAndOptOut covers an explicit package qualifier and
the `none` opt-out, which must not create a link or an error.

### CODE-cli-TestRunExtract\_PythonTestLinksToModule-29fd858: TestRunExtract\_PythonTestLinksToModule
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 612
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_PythonTestLinksToModule covers a test file in its own
document reaching back to the module it tests.

### CODE-cli-TestRunExtract\_RequirementIDRefsPassThrough-389c640: TestRunExtract\_RequirementIDRefsPassThrough
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 634
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_RequirementIDRefsPassThrough keeps the ID path intact: an
ID-shaped marker becomes a ref, not a symbol lookup, and renders into trace.

### CODE-cli-TestRunExtract\_CaseMismatchIsFatal-b652bd8: TestRunExtract\_CaseMismatchIsFatal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 657
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_CaseMismatchIsFatal pins that explicit matching is
case-sensitive: a near-miss is an error, not a silent skip.

### CODE-cli-TestRunExtract\_BuildTagDuplicateNotAmbiguous-9263624: TestRunExtract\_BuildTagDuplicateNotAmbiguous
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 676
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_BuildTagDuplicateNotAmbiguous pins that build-tag twins are
deduplicated before indexing, so a reference to them resolves once.

### CODE-cli-TestRunExtract\_DuplicateLinksDeduped-563ad25: TestRunExtract\_DuplicateLinksDeduped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 706
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_DuplicateLinksDeduped pins that two spellings of the same
target produce one link.

### CODE-cli-testLinks-90933f8: testLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 727
x-reqmd.symbol-kind: function
trace: []
```

testLinks returns an item's links for assertions.

### CODE-cli-TestRunExtract\_LinkTestsOffByDefault-b997766: TestRunExtract\_LinkTestsOffByDefault
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 733
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_LinkTestsOffByDefault pins that conventions are opt-in.

### CODE-cli-TestRunExtract\_ConventionGo-d487a43: TestRunExtract\_ConventionGo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 753
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_ConventionGo covers CamelCase matching: longest candidate,
CamelCase boundaries, initial-case folding, methods, types, and the target
pool exclusions.

### CODE-cli-TestRunExtract\_ConventionGoExternalTestPackage-6a8f55c: TestRunExtract\_ConventionGoExternalTestPackage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 815
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_ConventionGoExternalTestPackage covers the `_test` half of
basePackage: a test in package alpha_test links to package alpha.

### CODE-cli-TestRunExtract\_ConventionPython-abc2a7f: TestRunExtract\_ConventionPython
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 835
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_ConventionPython covers snake_case across test documents.

### CODE-cli-TestRunExtract\_ConventionRustInline-99d6be6: TestRunExtract\_ConventionRustInline
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 853
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_ConventionRustInline covers an inline #[test] module.

### CODE-cli-TestRunExtract\_ConventionExplicitWins-9826cea: TestRunExtract\_ConventionExplicitWins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 872
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_ConventionExplicitWins pins that any explicit directive
(an ID ref or none) suppresses convention linking.

### CODE-cli-TestRunExtract\_ConventionAmbiguousWarns-2ddfda4: TestRunExtract\_ConventionAmbiguousWarns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 900
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_ConventionAmbiguousWarns pins non-fatal tie handling.

### CODE-cli-TestRunExtract\_ConventionNoGlobalFallback-b664803: TestRunExtract\_ConventionNoGlobalFallback
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 926
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_ConventionNoGlobalFallback pins that a test in one package
cannot link to a same-named symbol in an unrelated package.

### CODE-cli-TestRunExtract\_ConventionMethodBareName-f96ed1b: TestRunExtract\_ConventionMethodBareName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 945
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_ConventionMethodBareName pins the fallback that links a test
to a method when the test names the method without its receiver.

### CODE-cli-TestRunExtract\_ConventionFunctionBeatsBareMethod-392b2e3: TestRunExtract\_ConventionFunctionBeatsBareMethod
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 970
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_ConventionFunctionBeatsBareMethod pins the ranking: a real
function wins over a bare method name at the same match length.

### CODE-cli-TestRunExtract\_ConventionTwoBareMethodsAmbiguous-b410187: TestRunExtract\_ConventionTwoBareMethodsAmbiguous
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 997
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_ConventionTwoBareMethodsAmbiguous pins the tie: two methods
with the same bare name cannot be chosen between.

### CODE-cli-TestRunExtract\_MethodInOtherFileKeepsOwnLevel-d2b2734: TestRunExtract\_MethodInOtherFileKeepsOwnLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 1024
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_MethodInOtherFileKeepsOwnLevel pins that a method whose type
is declared in another file is still emitted (at its own file's level)
instead of being dropped during nesting.

### CODE-cli-TestRunExtract\_NonASCIISymbolsAreTraceable-bfa860a: TestRunExtract\_NonASCIISymbolsAreTraceable
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 1060
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_NonASCIISymbolsAreTraceable pins the producer's half of the ID
grammar: a name that is a legal identifier in Python, Rust or C but is not
ASCII (`función`) must still produce keys whose derived refs match reqmd's
trace-ref grammar, otherwise reqmd-import rejects the whole bundle and the
documented `reqmd-code | reqmd-import` pipeline fails on ordinary source.

### CODE-cli-TestRunExtract\_RootDocumentHasNoUpstream-1675d8b: TestRunExtract\_RootDocumentHasNoUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 1096
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-runExtract-7eb6f35
```

TestRunExtract_RootDocumentHasNoUpstream pins the tree's upstream wiring: the
root document sits above every package document, so the package default ("..")
could never resolve there and every imported tree would carry a permanent
dangling-upstream warning (and fail `reqmd check --strict`).

### CODE-cli-TestRootCmdArgCountIsInvocationError-f0ee582: TestRootCmdArgCountIsInvocationError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 1121
x-reqmd.symbol-kind: function
trace: []
```

TestRootCmdArgCountIsInvocationError pins the exit-code contract for a wrong
invocation: the usage line comes with it, so SilenceUsage cannot hide the
command's syntax, and it is not a verdict about the data (2, not 1).

### CODE-cli-TestRootCmdReportsVersion-0dbb198: TestRootCmdReportsVersion
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/cli/extract_test.go
x-reqmd.source-line: 1141
x-reqmd.symbol-kind: function
trace: []
```

TestRootCmdReportsVersion pins the dev-build fallback: with no ldflags there
is no version string, and cobra would otherwise omit --version entirely.

## reqmd-import/internal/cli/root.go
### CODE-cli-envError-52d2f40: envError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: type
trace: []
```

envError marks a failure that is not a verdict about the bundle: we could not
get or put the bytes, or the invocation itself was wrong. main exits 2 for
it, keeping "your bundle is wrong" (1) apart from "this run could not
happen" (2).

#### CODE-cli-ExitCode-c47ea4f: ExitCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root.go
x-reqmd.source-line: 115
x-reqmd.symbol-kind: method
trace: []
```

### CODE-cli-parseStatusMap-306167e: parseStatusMap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root.go
x-reqmd.source-line: 118
x-reqmd.symbol-kind: function
trace: []
```

parseStatusMap turns repeated "Source=reqmd" flags into a lookup table.

### CODE-cli-run-710e194: run
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root.go
x-reqmd.source-line: 133
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-defaultImportedFrom-aa05130: defaultImportedFrom
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root.go
x-reqmd.source-line: 178
x-reqmd.symbol-kind: function
trace: []
```

defaultImportedFrom fills each document's imported-from origin from the
output directory when the producer did not set one, so separate import runs
into differently-named directories stay distinct groups in the HTML overview.
A producer's explicit value always wins. --validate-only must not default
anything: it may pass -o yet never writes, and an empty origin is the honest
spelling of "no grouping asked for".

### CODE-cli-write-f11cd86: write
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root.go
x-reqmd.source-line: 206
x-reqmd.symbol-kind: function
trace: []
```

write applies the rendered files and reports what changed. The count is the
files this run actually wrote: an unchanged rerun or a skipped hand-authored
file is not a write.

## reqmd-import/internal/cli/root\_test.go
### CODE-cli-schemaURL-339429d: schemaURL
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: const
trace: []
```

### CODE-cli-bundleJSON-158cd41: bundleJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: const
trace: []
```

### CODE-cli-exitCodeOf-49269ab: exitCodeOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: function
trace: []
```

exitCodeOf reports the process exit code the command's error carries: a
failure that does not classify itself is a verdict about the bundle.

### CODE-cli-TestRunFromFile-0822526: TestRunFromFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 42
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-run-710e194
```

### CODE-cli-TestRunFromStdin-1dd082a: TestRunFromStdin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 69
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-run-710e194
```

### CODE-cli-TestRunFromStdinWithoutArgument-89157b5: TestRunFromStdinWithoutArgument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-run-710e194
```

TestRunFromStdinWithoutArgument pins the pipe-friendly default: no positional
argument means stdin, so `reqmd-code ./src | reqmd-import -o spec/x` works.

### CODE-cli-TestRunValidateOnly-63cc920: TestRunValidateOnly
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 107
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-run-710e194
```

TestRunValidateOnly covers the conformance path for third-party producers:
report every violation, need no -o, and touch no file.

### CODE-cli-TestDefaultImportedFrom-542e59c: TestDefaultImportedFrom
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 167
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-defaultImportedFrom-aa05130
```

TestDefaultImportedFrom pins the renderer's origin defaulting: it applies only
when writing (not --validate-only), only when an output directory is given,
falls back to the directory's base name, keeps a producer's explicit value,
and refuses a filesystem root as a group name.

### CODE-cli-TestRunOutputIsRequired-4dbc458: TestRunOutputIsRequired
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 206
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-run-710e194
```

TestRunOutputIsRequired pins the required-flag contract: rendering without -o
is an invocation error (exit 2, usage line), and "-" is not a directory.

### CODE-cli-TestRunRejectsTooManyArgs-6abf39c: TestRunRejectsTooManyArgs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 238
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-run-710e194
```

TestRunRejectsTooManyArgs pins the argument-count failure: usage line, exit 2.

### CODE-cli-TestRunStatusMap-4f860ec: TestRunStatusMap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 255
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-run-710e194
```

TestRunStatusMap covers the renderer-side status mapping flag: the flag is
repeatable, every mapping it carries is applied, and an unmapped value falls
back with a warning on stderr.

### CODE-cli-TestRunRejectsBadBundle-0628673: TestRunRejectsBadBundle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 288
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-run-710e194
```

### CODE-cli-TestRunRejectsMissingBundle-7a183b8: TestRunRejectsMissingBundle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 303
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-run-710e194
```

TestRunRejectsMissingBundle pins the other half of the exit-code contract: a
bundle that could not be opened is 2, not a verdict about its content.

### CODE-cli-TestRunRejectsMalformedStatusMap-2e856b7: TestRunRejectsMalformedStatusMap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 319
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-run-710e194
```

TestRunRejectsMalformedStatusMap pins that a flag value the command cannot
use is the invocation being wrong (2), not a verdict about the bundle.

### CODE-cli-TestRunRejectsUnknownFlag-c01db64: TestRunRejectsUnknownFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 336
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-run-710e194
```

TestRunRejectsUnknownFlag pins the other invocation failure: an unparsable
flag is exit 2 with the usage line, not a data verdict.

### CODE-cli-TestRootReportsVersion-10ba1de: TestRootReportsVersion
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/root_test.go
x-reqmd.source-line: 352
x-reqmd.symbol-kind: function
trace: []
```

TestRootReportsVersion pins the dev-build fallback: with no ldflags there is
no version string, and cobra would otherwise omit --version entirely.

## reqmd-import/internal/cli/write.go
### CODE-cli-legacyMarker-545945e: legacyMarker
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: const
trace: []
```

legacyMarker is the pre-rename marker emitted by reqmd-code before the
renderer moved to reqmd-import. It is still recognized so a re-run
overwrites an existing generated tree instead of mistaking it for
hand-authored content.

### CODE-cli-Status-b017a45: Status
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: type
trace: []
```

Status is what the write policy did with one rendered file.

### CODE-cli-StatusNew-d659771: StatusNew
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: const
trace: []
```

### CODE-cli-StatusSkipped-8cbccf7: StatusSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: const
trace: []
```

### CODE-cli-StatusUnchanged-f218f7e: StatusUnchanged
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: const
trace: []
```

### CODE-cli-StatusUpdated-2c2f6d0: StatusUpdated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: const
trace: []
```

### CODE-cli-Outcome-f942141: Outcome
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: type
trace: []
```

Outcome is one rendered file and the write policy's decision for it.

#### CODE-cli-Wrote-25b9a2e: Wrote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: method
trace: []
```

Wrote reports whether the file was created or overwritten.

### CODE-cli-Write-1256ce6: Write
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write.go
x-reqmd.source-line: 42
x-reqmd.symbol-kind: function
trace: []
```

Write applies every rendered file under outDir, creating directories as
needed. A file is only rewritten when its content changed; existing content
without the generated marker is reported as skipped and left untouched, so
hand-authored files are never clobbered.

### CODE-cli-writeIfChanged-40266ff: writeIfChanged
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: function
trace: []
```

### CODE-cli-isGenerated-06eadec: isGenerated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write.go
x-reqmd.source-line: 75
x-reqmd.symbol-kind: function
trace: []
```

isGenerated reports whether content carries the generated marker.

## reqmd-import/internal/cli/write\_test.go
### CODE-cli-TestIsGenerated-eed2d30: TestIsGenerated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-isGenerated-06eadec
```

### CODE-cli-TestWriteOutcomes-6723e97: TestWriteOutcomes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write_test.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-Write-1256ce6
```

TestWriteOutcomes pins the four decisions of the write policy: a missing file
is new, changed generated content is updated, identical content is unchanged
(mtime untouched), and hand-authored content is skipped.

### CODE-cli-TestWriteUpdatesGenerated-03c2131: TestWriteUpdatesGenerated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write_test.go
x-reqmd.source-line: 90
x-reqmd.symbol-kind: function
trace:
  - CODE-cli-Write-1256ce6
```

TestWriteUpdatesGenerated pins that a generated file whose content changed is
overwritten rather than skipped.

### CODE-cli-readAll-7e05c42: readAll
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-import/internal/cli/write_test.go
x-reqmd.source-line: 111
x-reqmd.symbol-kind: function
trace: []
```

