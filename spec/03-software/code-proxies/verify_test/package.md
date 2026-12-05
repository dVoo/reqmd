# Package: verify\_test

<!-- reqmd: generated -->

## internal/verify/results\_discovery\_test.go
### CODE-verify\_test-failingCTRF-7eab576: failingCTRF
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/results_discovery_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: const
trace: []
```

failingCTRF binds one measure to a failing test result.

### CODE-verify\_test-TestLoadMerged\_FollowsSymlinkedResultsDir-24d0efd: TestLoadMerged\_FollowsSymlinkedResultsDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/results_discovery_test.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-LoadMerged-bff839e
```

TestLoadMerged_FollowsSymlinkedResultsDir pins that --results pointing at a
symlinked directory loads its results: filepath.Walk does not descend into
the link, so a failing verdict used to be dropped silently and the run stayed
green.

### CODE-verify\_test-TestLoadMerged\_SymlinkedSubdirVisitedOnce-4ebef3a: TestLoadMerged\_SymlinkedSubdirVisitedOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/results_discovery_test.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-LoadMerged-bff839e
```

TestLoadMerged_SymlinkedSubdirVisitedOnce pins the canonical-path cycle guard
on the results walk: a link back to a directory already walked must neither
loop nor load its results twice.

### CODE-verify\_test-TestLoadMerged\_RejectsNonRegularResultsFile-d8c5c8f: TestLoadMerged\_RejectsNonRegularResultsFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/results_discovery_test.go
x-reqmd.source-line: 71
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-LoadMerged-bff839e
```

TestLoadMerged_RejectsNonRegularResultsFile pins that a results entry which is
not a regular file is reported instead of read: reading a FIFO blocks forever.

## internal/verify/results\_registry\_test.go
### CODE-verify\_test-vendoredResultsBase-babd29b: vendoredResultsBase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/results_registry_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: const
trace: []
```

vendoredResultsBase is a shared results schema reachable only through its $id:
a manual-results document composes it exactly like a spec document composes a
vendored base.

### CODE-verify\_test-manualResultsSchema-bae3546: manualResultsSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/results_registry_test.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: const
trace: []
```

manualResultsSchema composes the base by its canonical $id.

### CODE-verify\_test-manualResultDoc-c46a31a: manualResultDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/results_registry_test.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: const
trace: []
```

manualResultDoc is one manual-results requirement.

### CODE-verify\_test-TestLoadMerged\_ComposesVendoredID-3ffffdb: TestLoadMerged\_ComposesVendoredID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/results_registry_test.go
x-reqmd.source-line: 57
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-LoadMerged-bff839e
```

TestLoadMerged_ComposesVendoredID: the manual-results walk loads its schemas
through the invocation's one registry, so a results schema that composes a
vendored $id compiles instead of telling the user to vendor what they already
vendored.

### CODE-verify\_test-TestLoadMerged\_SchemaDirIsNotAResultsDocument-4787269: TestLoadMerged\_SchemaDirIsNotAResultsDocument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/results_registry_test.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-LoadMerged-bff839e
```

TestLoadMerged_SchemaDirIsNotAResultsDocument: the results walk skips the
registry's directories, so a schema directory that happens to live inside the
results tree is never discovered as a results document.

## internal/verify/verify\_test.go
### CODE-verify\_test-writeFixture-e0c0c1b: writeFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: function
trace: []
```

writeFixture writes fixture content to a file, failing the test on error.

### CODE-verify\_test-ctrfReport-79379c6: ctrfReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 28
x-reqmd.symbol-kind: function
trace: []
```

CTRF parser
ctrfReport builds a minimal CTRF JSON report with the given tests.

### CODE-verify\_test-TestLoadCTRF\_PassFail-b91f1a4: TestLoadCTRF\_PassFail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 38
x-reqmd.symbol-kind: function
trace: []
```

### CODE-verify\_test-TestLoadCTRF\_UninstrumentedTestSkippedSilently-d9022ec: TestLoadCTRF\_UninstrumentedTestSkippedSilently
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: function
trace: []
```

An uninstrumented test (no extra.x-reqmd block) is skipped silently:
the old per-test "no x-reqmd.id" warning is gone so suites can adopt
reqmd incrementally without spamming every uninstrumented test.

### CODE-verify\_test-TestLoadCTRF\_UnboundResultWarns-96e81b8: TestLoadCTRF\_UnboundResultWarns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: function
trace: []
```

A test with an x-reqmd block but nothing bindable (no id, no verifies)
yields an unbound-result warning.

### CODE-verify\_test-TestLoadCTRF\_VersionPinPreserved-f1c65fe: TestLoadCTRF\_VersionPinPreserved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 131
x-reqmd.symbol-kind: function
trace: []
```

### CODE-verify\_test-TestLoadCTRF\_FlakyIsInconclusive-ce6325e: TestLoadCTRF\_FlakyIsInconclusive
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 153
x-reqmd.symbol-kind: function
trace: []
```

### CODE-verify\_test-TestMergeLatest\_LatestByVerifiedAt-2266f70: TestMergeLatest\_LatestByVerifiedAt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 177
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-MergeLatest-79e3025
```

Multi-file merge

### CODE-verify\_test-TestMergeLatest\_PinStrippedFromKey-f51f924: TestMergeLatest\_PinStrippedFromKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 191
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-MergeLatest-79e3025
```

### CODE-verify\_test-TestLoadMerged\_NonCTRFJsonSkipped-b41e292: TestLoadMerged\_NonCTRFJsonSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 206
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-LoadMerged-bff839e
```

Auto-detection (non-CTRF json skipped)

### CODE-verify\_test-TestLoadMerged\_PlainJsonCTRFShapeAccepted-1e00f9b: TestLoadMerged\_PlainJsonCTRFShapeAccepted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 225
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-LoadMerged-bff839e
```

### CODE-verify\_test-TestLoadCTRF\_ResultsArrayRejected-fc5eec4: TestLoadCTRF\_ResultsArrayRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 242
x-reqmd.symbol-kind: function
trace: []
```

### CODE-verify\_test-TestLoadCTRF\_ResultsArrayJsonSkippedSilently-e97acae: TestLoadCTRF\_ResultsArrayJsonSkippedSilently
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 254
x-reqmd.symbol-kind: function
trace: []
```

### CODE-verify\_test-TestLoadCTRF\_MalformedJSONError-23d5f1e: TestLoadCTRF\_MalformedJSONError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 269
x-reqmd.symbol-kind: function
trace: []
```

### CODE-verify\_test-TestSynthesize\_ResultNodeIDAndTrace-0191e26: TestSynthesize\_ResultNodeIDAndTrace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 285
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-Synthesize-d4769b6
```

Synthesize

### CODE-verify\_test-TestLoadCTRF\_IDWithCase\_RecordsCaseKey-709880c: TestLoadCTRF\_IDWithCase\_RecordsCaseKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 315
x-reqmd.symbol-kind: function
trace: []
```

v2 binding (patterns C/D/E)

### CODE-verify\_test-TestLoadCTRF\_CaseAndVerifies\_SynthesizesCaseBinding-9262656: TestLoadCTRF\_CaseAndVerifies\_SynthesizesCaseBinding
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 341
x-reqmd.symbol-kind: function
trace: []
```

### CODE-verify\_test-TestLoadCTRF\_VerifiesOnly\_ImplicitCaseFromSuiteName-838ccf7: TestLoadCTRF\_VerifiesOnly\_ImplicitCaseFromSuiteName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 377
x-reqmd.symbol-kind: function
trace: []
```

### CODE-verify\_test-TestSynthesize\_CaseKeyedCreatesTCAndCasedResults-02d0ab5: TestSynthesize\_CaseKeyedCreatesTCAndCasedResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 413
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-Synthesize-d4769b6
```

### CODE-verify\_test-TestLoadCTRF\_TieBreakIsOrderIndependent-54b50fa: TestLoadCTRF\_TieBreakIsOrderIndependent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 468
x-reqmd.symbol-kind: function
trace: []
```

Regression: merge tie-break, non-object x-reqmd, fractional timestamps
Two results for the same measure carrying the same stop timestamp must merge
to the failing one whatever the order of tests[] (strict aggregation: any
fail means fail). Order alone used to decide, flipping the exit code.

### CODE-verify\_test-TestMergeLatest\_TieBreaksByOutcomeSeverity-1df0f29: TestMergeLatest\_TieBreaksByOutcomeSeverity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 492
x-reqmd.symbol-kind: function
trace:
  - verify/CODE-verify-MergeLatest-79e3025
```

On an exact (VerifiedAt, Source) tie the more severe outcome wins.

### CODE-verify\_test-TestLoadCTRF\_NonObjectXReqmdWarnsUnbound-e12cbe8: TestLoadCTRF\_NonObjectXReqmdWarnsUnbound
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 518
x-reqmd.symbol-kind: function
trace: []
```

A test whose extra.x-reqmd is not an object declares a binding that cannot
be resolved: it must warn as unbound-result instead of disappearing as if
the test were uninstrumented.

### CODE-verify\_test-TestLoadCTRF\_FractionalStartStop-4d3928e: TestLoadCTRF\_FractionalStartStop
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/verify/verify_test.go
x-reqmd.source-line: 547
x-reqmd.symbol-kind: function
trace: []
```

CTRF start/stop are plain JSON numbers; fractional epoch seconds decode and
truncate to milliseconds, and an undecodable timestamp must not discard the
rest of the report.

