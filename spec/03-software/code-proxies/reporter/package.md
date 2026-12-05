# Package: reporter

<!-- reqmd: generated -->

## internal/reporter/build.go
### CODE-reporter-Build-8c66fca: Build
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/build.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: function
trace: []
```

Build turns streamed Pass-1 facts plus the trace checks into the validation
report. It is the one report builder: `check` and the resident workspace both
feed it their facts, so the two cannot render different reports.

parseErrors holds the findings that are not a document's schema failure
(unreadable or unparsable files, a trace graph that failed to build); they
are appended after the documents, so schema failures come first in document
order and the fatal pipeline error last. A document whose schema failed to
compile is still listed with its requirement rows, all marked unvalidated,
but none of them is counted or validated: there is nothing to validate them
against.

A requirement is counted once per document however many times the document
declares its ID: the report renders one row per distinct ID, so the document
count (and the summary total built from it) counts distinct IDs too. A
declaration the graph dropped as a duplicate ID is therefore not an extra
requirement.

filterSet scopes the report to the --filter view; a nil set means no filter is
active. filterExpr is what the report echoes back as the active filter.

## internal/reporter/build\_test.go
### CODE-reporter-TestBuild\_ValidCountsInvalidOnce-3e24c0f: TestBuild\_ValidCountsInvalidOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/build_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-Build-8c66fca
```

TestBuild_ValidCountsInvalidOnce pins the summary contract the streamed check
and the resident workspace share: a requirement with several Pass-1 findings
is invalid once, and a document whose schema failed to compile lists its
requirements without counting or validating them.

### CODE-reporter-TestBuild\_SummaryTripleSelfConsistent-0e46517: TestBuild\_SummaryTripleSelfConsistent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/build_test.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-Build-8c66fca
```

TestBuild_SummaryTripleSelfConsistent pins the summary as one consistent
triple: a document that declares the same ID twice and fails both
declarations is one requirement, invalid once, so total == valid + invalid in
both renderings. The old expectation was 3 total / 2 valid / 1 invalid: it
counted the duplicated ID's two declarations and reported the ID as valid and
invalid at the same time.

### CODE-reporter-TestBuild\_GraphErrorDoesNotAlsoCountValid-04fd5fd: TestBuild\_GraphErrorDoesNotAlsoCountValid
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/build_test.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-Build-8c66fca
```

TestBuild_GraphErrorDoesNotAlsoCountValid is the duplicate-ID repro: the
graph keeps the first declaration of an ID and reports the duplicate as an
ERROR, so the report renders one row that is invalid. The old arithmetic
reported "1 total, 1 valid, 1 invalid" — the same requirement valid and
invalid at once.

### CODE-reporter-TestBuild\_NonRequirementFindingsDoNotInflateInvalid-0169ec5: TestBuild\_NonRequirementFindingsDoNotInflateInvalid
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/build_test.go
x-reqmd.source-line: 136
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-Build-8c66fca
```

TestBuild_NonRequirementFindingsDoNotInflateInvalid pins that graph findings
with no counted requirement — document-level findings, results-level findings
attributed to synthesized nodes, loader warnings — leave the summary triple
at every-requirement-valid. They used to be added to invalid on top of
TotalReqs-ValidReqs, so a clean tree with one document finding reported a
smaller valid count than it had requirements.

### CODE-reporter-TestBuild\_SummaryMatchesRows-9983857: TestBuild\_SummaryMatchesRows
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/build_test.go
x-reqmd.source-line: 167
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-Build-8c66fca
```

TestBuild_SummaryMatchesRows pins the invariant on the builders' own output:
the summary total is the number of rendered requirement rows, the document
req_count fields add up to it, and valid + invalid closes the triple. A
document whose schema failed to compile renders its rows (with no validity
claim) but contributes to none of the three tallies.

### CODE-reporter-TestBuild\_UnvalidatedDocumentOmitsValid-6d76f43: TestBuild\_UnvalidatedDocumentOmitsValid
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/build_test.go
x-reqmd.source-line: 242
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-Build-8c66fca
```

TestBuild_UnvalidatedDocumentOmitsValid is the schema-compile-failure repro:
the document is listed with its requirement row, but the row claims nothing.
The text form used to print "all attributes valid" for it while the summary
counted it zero times.

## internal/reporter/diff.go
### CODE-reporter-colorBold-1d71556: colorBold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reporter-colorCyan-ce187da: colorCyan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reporter-colorGreen-2c55b9c: colorGreen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reporter-colorRed-a0f63fc: colorRed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reporter-colorReset-7cd7b40: colorReset
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reporter-colorYellow-55a4909: colorYellow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reporter-FormatDiff-2a9528e: FormatDiff
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace: []
```

FormatDiff produces a human-readable colored text diff.

### CODE-reporter-shortHash-b263d54: shortHash
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: function
trace: []
```

shortHash returns the first 7 characters of a SHA, or the full SHA if shorter.

### CODE-reporter-formatSubmoduleChange-bdeb209: formatSubmoduleChange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 122
x-reqmd.symbol-kind: function
trace: []
```

formatSubmoduleChange returns the formatted line and color for a submodule change.

### CODE-reporter-renderSubmoduleSection-dcf35fb: renderSubmoduleSection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 137
x-reqmd.symbol-kind: function
trace: []
```

renderSubmoduleSection renders the submodule changes section.
Returns an empty string if there are no submodule changes.

### CODE-reporter-FormatDiffJSON-ba26c18: FormatDiffJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 153
x-reqmd.symbol-kind: function
trace: []
```

FormatDiffJSON produces JSON output.

### CODE-reporter-formatValue-a56317e: formatValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff.go
x-reqmd.source-line: 162
x-reqmd.symbol-kind: function
trace: []
```

formatValue renders an attribute value for display.

## internal/reporter/diff\_test.go
### CODE-reporter-TestFormatDiff\_Submodules-7ebb990: TestFormatDiff\_Submodules
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff_test.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatDiff-2a9528e
```

### CODE-reporter-TestFormatDiff\_NoSubmodules-321d12f: TestFormatDiff\_NoSubmodules
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff_test.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatDiff-2a9528e
```

### CODE-reporter-TestShortHash-38bc934: TestShortHash
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff_test.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-shortHash-b263d54
```

### CODE-reporter-TestFormatValue-fdb9c5e: TestFormatValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff_test.go
x-reqmd.source-line: 75
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-formatValue-a56317e
```

TestFormatValue pins each leaf rendering: a list is comma-space separated (so
a type list and an enum list read alike), an empty constraint map is `{}`, and
an absent value is `<nil>`.

### CODE-reporter-plain-b76a606: plain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff_test.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: function
trace: []
```

plain strips the ANSI colors FormatDiff emits, so a test can pin the text a
terminal shows.

### CODE-reporter-ansiSeq-510c8f8: ansiSeq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff_test.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: var
trace: []
```

### CODE-reporter-TestFormatDiff\_SchemaShapes-ce5564e: TestFormatDiff\_SchemaShapes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff_test.go
x-reqmd.source-line: 107
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatDiff-2a9528e
```

TestFormatDiff_SchemaShapes pins the `  ~ <path>: <old> → <new>` block the
command prints for every schema delta shape.

### CODE-reporter-TestFormatDiff\_UnfilteredByteIdentical-a4581e0: TestFormatDiff\_UnfilteredByteIdentical
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff_test.go
x-reqmd.source-line: 137
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatDiff-2a9528e
```

TestFormatDiff_UnfilteredByteIdentical pins every byte of an unfiltered report:
the --filter support must not change what `reqmd baseline diff` printed before
it, in text or in JSON.

### CODE-reporter-TestFormatDiff\_FilterHeader-0c00ff8: TestFormatDiff\_FilterHeader
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/diff_test.go
x-reqmd.source-line: 201
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatDiff-2a9528e
```

TestFormatDiff_FilterHeader pins the filter echo: an active filter is named in
the text header and carried as a field in the JSON output.

## internal/reporter/reporter.go
### CODE-reporter-ValidationError-7751545: ValidationError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: type
trace: []
```

ValidationError describes a single requirement that failed validation.

### CODE-reporter-ParseError-d4d4381: ParseError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 26
x-reqmd.symbol-kind: type
trace: []
```

ParseError describes a structural problem (file unreadable, bad YAML, etc.).

### CODE-reporter-ExitCodeError-1585eb7: ExitCodeError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 33
x-reqmd.symbol-kind: type
trace: []
```

ExitCodeError wraps a desired process exit code so that main.go
can set exit code via cobra error handling instead of os.Exit in command handlers.

#### CODE-reporter-Error-d7589b1: Error
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-reporter-ExitCode-0014db4: ExitCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 42
x-reqmd.symbol-kind: method
trace: []
```

ExitCode returns the process exit code this error carries.

### CODE-reporter-DocHeader-4245769: DocHeader
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 45
x-reqmd.symbol-kind: type
trace: []
```

DocHeader holds per-document metadata for the validate output header.

### CODE-reporter-Report-2c840c8: Report
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 57
x-reqmd.symbol-kind: type
trace: []
```

Report holds all results from a validation run.

#### CODE-reporter-NewIndex-266d9a6: NewIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 75
x-reqmd.symbol-kind: method
trace: []
```

NewIndex populates the pre-indexed maps from the flat slices.
Bucketing by reqID makes the per-reqID lookups in Format()/FormatJSON() O(1)
instead of scanning all errors/checks per requirement.

#### CODE-reporter-ExitCode-22aced1: ExitCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: method
trace: []
```

ExitCode returns the appropriate exit code per the spec:

	0 = all valid
	1 = validation errors
	2 = parse errors

With Strict set, WARNING-level findings also exit 1: a partial-subtree
check that only reports warnings must not be a false green in CI.

#### CODE-reporter-counts-5083288: counts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 115
x-reqmd.symbol-kind: method
trace: []
```

counts tallies WARNING and ERROR-level graph checks in a single pass.
Shared by ExitCode and summaryCounts so the numbers are computed the same
way everywhere.

#### CODE-reporter-summaryCounts-4290990: summaryCounts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 139
x-reqmd.symbol-kind: method
trace: []
```

summaryCounts returns the two summary tallies the text and JSON reports
share: how many counted requirements are invalid, and how many graph findings
are warnings. A requirement is invalid when it has at least one ERROR-level
finding — a Pass-1 schema error or a graph check — and it is invalid exactly
once however many findings it has, so the same ID declared twice and failing
both times is one invalid requirement, not two. The count is taken over the
rendered requirement rows, so it can never disagree with them: a requirement
that passes the schema but fails a graph check is invalid and not also valid.
Findings with no counted requirement — document-level findings, results-level
findings attributed to synthesized nodes, findings in a document whose schema
did not compile, findings for a requirement the --filter excluded — cannot
inflate the tally.

#### CODE-reporter-resultFindings-da40197: resultFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 173
x-reqmd.symbol-kind: method
trace: []
```

resultFindings returns graph checks that belong to the verification
results layer rather than to an authored requirement: findings attributed
to synthesized nodes (RESULT:/TC: IDs) and loader warnings (unbound-result).
These are rendered in a dedicated results section, never as
requirement-attributed findings.

#### CODE-reporter-docFindings-09eab80: docFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 188
x-reqmd.symbol-kind: method
trace: []
```

docFindings returns graph checks that belong to a document rather than to a
requirement (duplicate document-id, dangling upstream source). They have no
ReqID, so they are rendered in their own section.

#### CODE-reporter-FormatTo-e514492: FormatTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 202
x-reqmd.symbol-kind: method
trace: []
```

FormatTo streams the text report to w. bufio.Writer latches the first write
error and reports it from Flush, so a failing writer aborts nothing early but
is never silently dropped.

#### CODE-reporter-writeText-8370c64: writeText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 208
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-reporter-FormatJSONTo-ffdfa94: FormatJSONTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 653
x-reqmd.symbol-kind: method
trace: []
```

FormatJSONTo streams the JSON report to w one document section at a time, so
peak memory is one document's requirements instead of the whole tree's.
The surrounding structure is written by hand with exactly the prefix/indent
pairs json.MarshalIndent(jr, "", "  ") uses at each nesting level.

#### CODE-reporter-writeJSON-84f9f91: writeJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 661
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-reporter-jsonSection-0d5db89: jsonSection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 724
x-reqmd.symbol-kind: method
trace: []
```

jsonSection builds one document's JSON section, the unit of streaming
granularity. Requirements are de-duplicated exactly as Format does.

### CODE-reporter-traceCheckCodes-2872341: traceCheckCodes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 364
x-reqmd.symbol-kind: var
trace: []
```

traceCheckCodes are the graph findings that really are rendered as trace,
coverage and verification-result checks. Any other failing finding — a
duplicate ID, an attribute-level check — has no line there, so the status
line must not point the reader at the trace checks for it.

### CODE-reporter-findingsDetail-3129b09: findingsDetail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 382
x-reqmd.symbol-kind: function
trace: []
```

findingsDetail is what a requirement's status line says when its findings
render on the lines below it: the one finding kind it names if the ID is a
duplicate, else the generic attribute verdict, which points at the trace
checks only when the remaining findings are trace checks.

### CODE-reporter-FormatListTo-62042ec: FormatListTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 409
x-reqmd.symbol-kind: function
trace: []
```

FormatListTo streams the list table to w. Every column width is a constant
(typeWidth, idWidth, attrWidth), so no row has to be measured and a row is
written as soon as it is formatted — `ls` on a million nodes used to buffer
the entire table just to print it.

### CODE-reporter-attrWidth-dd0788b: attrWidth
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 415
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reporter-idWidth-6b9d231: idWidth
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 415
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reporter-typeWidth-2d11c9e: typeWidth
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 415
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reporter-writeList-5fd9d99: writeList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 421
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-sanitizeCell-1548c7d: sanitizeCell
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 465
x-reqmd.symbol-kind: function
trace: []
```

sanitizeCell keeps one table cell on one line: a value carrying a newline,
carriage return or tab would break the row grid, and a pipe would read as a
column separator. Each control run becomes a single space, so the column count
and the widths stay fixed. Every cell goes through it, header property names
and the ID/title column included; only the closed Kind enum is exempt.

### CODE-reporter-FormatStatsTo-5947f29: FormatStatsTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 493
x-reqmd.symbol-kind: function
trace: []
```

FormatStatsTo streams the stats breakdown to w: the per-document header
shows requirement and item counts, and a type breakdown section precedes the
attribute-value breakdowns.

### CODE-reporter-writeStats-8625c14: writeStats
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 501
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-DocumentSummary-360b609: DocumentSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 545
x-reqmd.symbol-kind: type
trace: []
```

DocumentSummary is the data needed for list/stats display.

### CODE-reporter-NodeRow-a2eea22: NodeRow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 555
x-reqmd.symbol-kind: type
trace: []
```

NodeRow is a single row in list/stats output: a requirement or an
information item (container/info), in document order.

### CODE-reporter-attributeCounts-eb7d80a: attributeCounts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 566
x-reqmd.symbol-kind: function
trace: []
```

attributeCounts tallies string attribute values per declared property
across a document's rows. Properties with no string values are omitted.
Shared by the text and JSON stats formatters so both report identical
breakdowns.

### CODE-reporter-sortedKeys-a407aab: sortedKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 582
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-jsonSummary-86ada34: jsonSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 595
x-reqmd.symbol-kind: type
trace: []
```

JSON output types (private — serialized via json.Marshal)

### CODE-reporter-jsonDocSection-6795f5d: jsonDocSection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 605
x-reqmd.symbol-kind: type
trace: []
```

### CODE-reporter-jsonReqResult-b005c6d: jsonReqResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 612
x-reqmd.symbol-kind: type
trace: []
```

### CODE-reporter-jsonChk-655adcc: jsonChk
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 620
x-reqmd.symbol-kind: type
trace: []
```

### CODE-reporter-jsonParseErr-341f8fe: jsonParseErr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 630
x-reqmd.symbol-kind: type
trace: []
```

### CODE-reporter-jsonListRow-72c7e70: jsonListRow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 635
x-reqmd.symbol-kind: type
trace: []
```

### CODE-reporter-jsonStatsDoc-6293ad3: jsonStatsDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 642
x-reqmd.symbol-kind: type
trace: []
```

### CODE-reporter-writeJSONField-4e5fd75: writeJSONField
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 781
x-reqmd.symbol-kind: function
trace: []
```

writeJSONField appends one top-level member, indented to depth 1 like
json.MarshalIndent(jr, "", "  ") renders it.

### CODE-reporter-jsonChecks-9cc6075: jsonChecks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 795
x-reqmd.symbol-kind: function
trace: []
```

jsonChecks converts findings to their JSON form. withID is false for
document-scoped findings, which carry no requirement ID.

### CODE-reporter-FormatListJSONTo-5e30f46: FormatListJSONTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 820
x-reqmd.symbol-kind: function
trace: []
```

FormatListJSONTo streams the list report to w one row at a time, so peak
memory is one row's attributes instead of the whole report's — `ls --json` on
a million rows used to materialize every document's rows before writing a
byte. The surrounding structure is hand-framed with exactly the
prefix/indent pairs json.MarshalIndent(jr, "", "  ") uses at each depth
(document at 2, its fields at 3, rows at 4, row fields at 5).

### CODE-reporter-writeListJSON-fc61707: writeListJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 828
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-listRowPrefix-e9d22a6: listRowPrefix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 871
x-reqmd.symbol-kind: const
trace: []
```

listRowPrefix is the indentation of a row object inside a document's `rows`
array (depth 4). json.MarshalIndent uses it as the indentation prefix, so the
row's own fields land at depth 5 and its attrs object at depth 6, exactly as
the whole-report marshal renders them.

### CODE-reporter-writeJSONIndented-e97ac90: writeJSONIndented
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 876
x-reqmd.symbol-kind: function
trace: []
```

writeJSONIndented marshals v with the indentation prefix of its nesting depth
— the whitespace json.MarshalIndent would put before v's closing bracket —
and appends it. An empty prefix means a single-line value (a string field).

### CODE-reporter-FormatStatsJSONTo-31a9867: FormatStatsJSONTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 896
x-reqmd.symbol-kind: function
trace: []
```

FormatStatsJSONTo streams the stats report to w one document at a time. Its
per-document payload is already row-independent (attribute value counts), so
the document is the streaming unit, exactly as in Report.FormatJSONTo.

### CODE-reporter-writeStatsJSON-4cc7606: writeStatsJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter.go
x-reqmd.source-line: 904
x-reqmd.symbol-kind: function
trace: []
```

## internal/reporter/reporter\_test.go
### CODE-reporter-mustUnmarshal-cbdc45e: mustUnmarshal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: function
trace: []
```

mustUnmarshal decodes JSON string into a map for assertion checks.

### CODE-reporter-textReport-c66c877: textReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: function
trace: []
```

The command paths stream into cmd.OutOrStdout(); the tests below render the
same output through those streaming writers.

### CODE-reporter-jsonReport-d472f7e: jsonReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-listText-187010d: listText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-listJSON-f9f03d8: listJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-statsText-3767c12: statsText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 61
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-statsJSON-73eba5f: statsJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-TestExitCode-67062c7: TestExitCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: function
trace: []
```

--- ExitCode ---

### CODE-reporter-TestFormat\_Empty-4b3c13f: TestFormat\_Empty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 142
x-reqmd.symbol-kind: function
trace: []
```

--- Format (empty) ---

### CODE-reporter-TestFormat\_WithValidationErrors-0fb0226: TestFormat\_WithValidationErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 152
x-reqmd.symbol-kind: function
trace: []
```

--- Format (validation errors) ---

### CODE-reporter-TestFormat\_WithNewFormat-2c91a63: TestFormat\_WithNewFormat
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 189
x-reqmd.symbol-kind: function
trace: []
```

--- Format (new format with DocHeaders) ---

### CODE-reporter-TestFormat\_DuplicateReqIDPrintsFindingsOnce-1ad55df: TestFormat\_DuplicateReqIDPrintsFindingsOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 245
x-reqmd.symbol-kind: function
trace: []
```

--- Duplicate requirement IDs ---
A document holding the same requirement ID three times lists that ID three
times in ReqIDs; every finding bucketed to the ID must still print once, and
the ID counts as the one requirement it is — not as three.

### CODE-reporter-TestFindingsDetail-eeb81e9: TestFindingsDetail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 280
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-findingsDetail-3129b09
```

TestFindingsDetail pins which annotation a requirement's status line carries
when its findings are printed below it: a duplicate ID names itself, and a
non-trace attribute check points at the findings rather than at trace checks
that hold nothing for it. A duplicate outranks the generic wording.

### CODE-reporter-TestFormatJSON\_DuplicateReqIDRendersOnce-ce6bf9a: TestFormatJSON\_DuplicateReqIDRendersOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 302
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-TestFormat\_EmptyWithDocHeaders-654afa3: TestFormat\_EmptyWithDocHeaders
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 331
x-reqmd.symbol-kind: function
trace: []
```

--- Format (empty with DocHeaders) ---

### CODE-reporter-TestExitCode\_GraphErrorChangesExitCode-b8da1e6: TestExitCode\_GraphErrorChangesExitCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 356
x-reqmd.symbol-kind: function
trace: []
```

--- ExitCode with graph errors ---

### CODE-reporter-TestFormat\_WithParseErrors-219535a: TestFormat\_WithParseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 370
x-reqmd.symbol-kind: function
trace: []
```

--- Format (parse errors) ---

### CODE-reporter-TestFormatListTo-2882cac: TestFormatListTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 395
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatListTo-62042ec
```

--- FormatList ---

### CODE-reporter-TestFormatList\_WithTitle-3a5f904: TestFormatList\_WithTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 444
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-TestFormatListJSON\_WithTitle-ce5e1e2: TestFormatListJSON\_WithTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 467
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-TestFormatStatsTo-639f9e9: TestFormatStatsTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 505
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatStatsTo-5947f29
```

--- FormatStats ---

### CODE-reporter-TestFormatJSON\_Simple-25c543a: TestFormatJSON\_Simple
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 547
x-reqmd.symbol-kind: function
trace: []
```

--- JSON output ---

### CODE-reporter-TestFormatJSON\_Empty-cedf301: TestFormatJSON\_Empty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 631
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-TestFormatJSON\_ParseErrors-9e07194: TestFormatJSON\_ParseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 649
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-TestFormatJSON\_GraphErrors-936fba3: TestFormatJSON\_GraphErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 676
x-reqmd.symbol-kind: function
trace: []
```

TestFormatJSON_GraphErrors pins the summary of a report whose only failure is
a graph ERROR on a requirement that passed the schema. The old numbers were
2 valid + 1 invalid for one invalid requirement: the same requirement was
counted as valid (Pass 1 clean) and as invalid (graph error) at once. The
requirement is invalid exactly once, so valid is 2-1 and the triple closes.

### CODE-reporter-TestFormatListJSONTo-8422a06: TestFormatListJSONTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 706
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatListJSONTo-5e30f46
```

### CODE-reporter-TestFormatStatsJSONTo-34d3c27: TestFormatStatsJSONTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 738
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatStatsJSONTo-31a9867
```

### CODE-reporter-TestFormatTo\_ResultsSection-6212894: TestFormatTo\_ResultsSection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 772
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatTo-e514492
```

### CODE-reporter-TestFormatListTo\_Golden-66e4ba8: TestFormatListTo\_Golden
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 812
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatListTo-62042ec
```

TestFormatListTo_Golden pins the streamed table bytes directly. Column widths
are constants, so a formatter regression is visible here without an A/B run
against an old binary. The fixtures cover the shapes those widths were chosen
for: a section row, a titled requirement, an absent attribute, a multi-line
attribute value (printed raw, historical behaviour), and a value wider than
its column (printed in full, never truncated).

### CODE-reporter-TestFormatListTo\_SanitizesMultilineAndPipe-5d70547: TestFormatListTo\_SanitizesMultilineAndPipe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 863
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatListTo-62042ec
```

TestFormatListTo_SanitizesMultilineAndPipe: a value carrying a newline,
carriage return, tab or pipe used to break the row grid — the extra line had no
columns at all and a pipe read as a separator. Each run of them collapses to a
single space, so every row is one line with the header's column count.

### CODE-reporter-TestFormatListTo\_SanitizesIDTitleAndPropertyNames-c55d620: TestFormatListTo\_SanitizesIDTitleAndPropertyNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/reporter_test.go
x-reqmd.source-line: 904
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatListTo-62042ec
```

TestFormatListTo_SanitizesIDTitleAndPropertyNames: the ID/title column and the
header row were printed raw, so a heading like `## R-1 | alpha: beta<TAB>` or a
schema property named `a|b` added a column and the table stopped being a fixed
grid. Both now go through sanitizeCell, so every row carries exactly the
header's cell count — and a title without those characters is unchanged.

## internal/reporter/stream\_test.go
### CODE-reporter-streamFixture-b8a17c7: streamFixture
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-002
  - SW-003
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 26
x-reqmd.symbol-kind: function
trace: []
```

streamFixture exercises every branch both writers have: several documents,
duplicate requirement IDs (suppression), pass-1 errors, graph checks at all
three levels, a verdict, a multi-line "→ hint" message, parse errors, both
finding sections, an active filter, and a document whose schema failed to
compile (listed with unvalidated rows).

The numbers below are the ones the invariant allows: TotalReqs counts the 5
rendered rows of the validated document, so total 5 == 3 valid + 2 invalid
(SW-002 has a Pass-1 error, SW-003 a graph ERROR). The results-level ERROR,
the document-level ERROR and the unbound-result warning are not counted.

### CODE-reporter-referenceReport-9334eb9: referenceReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 66
x-reqmd.symbol-kind: type
trace: []
```

referenceReport is the whole-tree JSON shape the pre-streaming FormatJSON
marshalled in one call. Only the parity test needs it now.

### CODE-reporter-referenceJSON-1c01a35: referenceJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: function
trace: []
```

referenceJSON rebuilds the report the pre-streaming way — one jsonReport value
marshalled in a single call — so the streamed framing is compared against the
algorithm it replaced, not against itself.

### CODE-reporter-TestFormatTo\_MatchesFormat-1ef0605: TestFormatTo\_MatchesFormat
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 116
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatTo-e514492
```

### CODE-reporter-TestFormatTo\_EmptyReport-654afb4: TestFormatTo\_EmptyReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 161
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatTo-e514492
```

### CODE-reporter-failAfterWriter-2f1addf: failAfterWriter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 177
x-reqmd.symbol-kind: type
trace: []
```

failAfterWriter accepts limit bytes, then fails. bufio.Writer latches the
error, so both writers must surface it from the flush.

#### CODE-reporter-Write-fa573fc: Write
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 182
x-reqmd.symbol-kind: method
trace: []
```

### CODE-reporter-TestFormatTo\_PropagatesWriteError-25ee57a: TestFormatTo\_PropagatesWriteError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 192
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatTo-e514492
```

### CODE-reporter-TestFormatTo\_SuccessfulWriter-2fabeac: TestFormatTo\_SuccessfulWriter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 204
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatTo-e514492
```

### CODE-reporter-bigReport-fbea3b6: bigReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 218
x-reqmd.symbol-kind: function
trace: []
```

bigReport spreads n requirements over docs documents plus one finding each,
the shape of a real spec tree: the non-streaming path holds every document's
requirements at once, the streamer only the current document's.

### CODE-reporter-BenchmarkFormatJSONTo-aaf8029: BenchmarkFormatJSONTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 242
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkFormatJSONTo is the reporting microbenchmark for the streaming
JSON writer on a 10k-requirement report.

### CODE-reporter-referenceListReport-5b91dd1: referenceListReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 265
x-reqmd.symbol-kind: type
trace: []
```

ls --json / stats --json streaming
referenceListReport is the pre-streaming list value: every document and all
of its rows marshalled in one call.

### CODE-reporter-referenceListDoc-d6591db: referenceListDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 269
x-reqmd.symbol-kind: type
trace: []
```

### CODE-reporter-listFixture-d4a83a3: listFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 280
x-reqmd.symbol-kind: function
trace: []
```

listFixture exercises what the hand-framed list writer must reproduce:
sections (no attrs) mixed with requirements, a nil and an empty properties
list, multi-line and HTML/backslash/quote-escaped attribute values, unicode
(multi-byte and astral), an omitted optional field, and an empty document
whose rows array must still render as [].

### CODE-reporter-referenceListJSON-9800a2d: referenceListJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 301
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-TestFormatListJSONTo\_MatchesMarshalIndent-ed2ae44: TestFormatListJSONTo\_MatchesMarshalIndent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 326
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatListJSONTo-5e30f46
```

### CODE-reporter-referenceStatsReport-9f857b0: referenceStatsReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 339
x-reqmd.symbol-kind: type
trace: []
```

referenceStatsReport is the pre-streaming stats value.

### CODE-reporter-referenceStatsJSON-4fa4e74: referenceStatsJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 345
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reporter-TestFormatStatsJSONTo\_MatchesMarshalIndent-94f5a33: TestFormatStatsJSONTo\_MatchesMarshalIndent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 363
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatStatsJSONTo-31a9867
```

### CODE-reporter-flushRecorder-463d10a: flushRecorder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 386
x-reqmd.symbol-kind: type
trace: []
```

flushRecorder counts the writes a report is delivered in and remembers how
much of it arrived in the first one. A materializing formatter hands over the
whole report in a single Write; a streamer flushes every 4 KiB, long before
the last document has been formatted.

#### CODE-reporter-Write-5466a9d: Write
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 393
x-reqmd.symbol-kind: method
trace: []
```

### CODE-reporter-bigList-f55cd3c: bigList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 405
x-reqmd.symbol-kind: function
trace: []
```

bigList spreads n requirement rows over docs documents, the shape of a real
spec tree: the non-streaming writer holds every row of every document before
the first byte leaves, the streamer one row.

### CODE-reporter-TestFormatListJSONTo\_StreamsIncrementally-f550bcf: TestFormatListJSONTo\_StreamsIncrementally
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 430
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatListJSONTo-5e30f46
```

TestFormatListJSONTo_StreamsIncrementally proves the output reaches the
writer long before the last document is formatted: a whole-report marshal
delivers its only Write after everything is built.

### CODE-reporter-TestFormatListJSONTo\_PropagatesWriteError-d36b380: TestFormatListJSONTo\_PropagatesWriteError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/stream_test.go
x-reqmd.source-line: 466
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatListJSONTo-5e30f46
```

## internal/reporter/strict\_test.go
### CODE-reporter-TestExitCode\_Strict-d20cc8d: TestExitCode\_Strict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/strict_test.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace: []
```

TestExitCode_Strict pins the CI gate: without --strict a partial-subtree
check that only reports warnings exits 0 (a false green), and INFO-level
verdicts must never fail a run even in strict mode.

### CODE-reporter-TestFormatJSONTo\_StrictFlag-0c3fb44: TestFormatJSONTo\_StrictFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/strict_test.go
x-reqmd.source-line: 53
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatJSONTo-ffdfa94
```

TestFormatJSONTo_StrictFlag checks the machine-readable summary advertises the
active gate, so an IDE or CI script can tell why exit_code is 1.

### CODE-reporter-TestFormatTo\_DocumentFindings-908392e: TestFormatTo\_DocumentFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/reporter/strict_test.go
x-reqmd.source-line: 71
x-reqmd.symbol-kind: function
trace:
  - CODE-reporter-FormatTo-e514492
```

TestFormatTo_DocumentFindings checks document-scoped findings (a duplicate
document-id or a dangling upstream source has no owning requirement) are
rendered instead of being silently dropped.

