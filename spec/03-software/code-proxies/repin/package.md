# Package: repin

<!-- reqmd: generated -->

## internal/repin/repin.go
### CODE-repin-Result-e706624: Result
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 33
x-reqmd.symbol-kind: type
trace: []
```

Result is the value Build returns: a sorted list of deltas plus a
per-file summary derived from the same list. The caller passes
Deltas to Apply or to one of the Format* functions.

The JSON field names form the stable contract for the
`reqmd repin --json` interface.

### CODE-repin-ApplyReport-fe50f25: ApplyReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: type
trace: []
```

ApplyReport describes the outcome of a repin apply step. Applied is
the number of pins actually rewritten on disk: one per delta that
found its ref inside a trace attribute, so prose that repeats the
same ref string — a disposition-reason, a custom note attribute — and
a block that suppresses version-pin never inflate it. A delta whose
SourceRef isn't found in a trace attribute is a no-op and not
counted. Skipped holds the predated deltas, which repin never
auto-fixes. Files is the number of distinct spec files actually
rewritten.

### CODE-repin-Applicable-e6c7f70: Applicable
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: function
trace: []
```

Applicable counts the deltas Apply will write and the distinct files
they touch. Predated findings are surfaced in the change list but
never auto-fixed, so this — not len(Deltas) — is the count the
confirmation prompt and any "will be applied" statement must show.

### CODE-repin-Build-e76efe3: Build
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: function
trace: []
```

Build parses the spec tree at root and returns the list of
version-pin changes that repin would propose (or apply, when
followed by Apply). When promoteUnpinned is true, refs without
a pin against a versioned upstream are also proposed for pinning
— converting "no claim" into "claimed at current version". reg is the
invocation's schema registry, and a schema that does not compile is a parse
error of the run.

The returned Result is sorted (delegated to graph.RepinDeltas).

### CODE-repin-Apply-5d0fd9b: Apply
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 131
x-reqmd.symbol-kind: function
trace:
  - SW-REPIN-001
```

reqmd:trace SW-REPIN-001
Apply rewrites each file containing at least one outdated or
unpinned delta. Predated deltas are reported back in the Skipped
slice and never applied — they are data-integrity errors that
require manual review.

The rewrite is scoped twice over. It only reads ```reqmd blocks
(parser.AttrBlockRanges), and inside a block it only touches the
value of the trace attribute: that is the only place a ref is a pin
claim. The same ref string spelled out in disposition-reason, in a
custom attribute, or in a comment is authored prose and stays
byte-identical. A block whose reqmd-suppress list names version-pin
is skipped entirely, because the graph drops that requirement's
finding and rewriting its pin would erase the suppression's reason
without a trace.

Files are read and rewritten relative to root through an os.Root, so a
delta path can never escape the requirements tree. If a write fails the
function returns the error; the apply report lists every delta that was
successfully applied.

### CODE-repin-rewrite-748c1ff: rewrite
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 161
x-reqmd.symbol-kind: type
trace: []
```

Read and rewrite every file before writing any: a failure partway through
(an escaping link, an unreadable file) must not leave a half-applied tree
behind an exit status that says nothing was written.

### CODE-repin-applyToFile-396fcb0: applyToFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 214
x-reqmd.symbol-kind: function
trace: []
```

applyToFile rewrites the trace attributes of src so that each delta's
SourceRef is replaced with the new ref form. The blocks come from the parser's
own fence scanner (parser.AttrBlockRanges), so a block `reqmd check` read as a
requirement's attributes is a block repin rewrites — an indented fence, a
`~~~` fence or a fence left unclosed at EOF included. A block that suppresses
version-pin is left alone: the graph proposes no change there.

Returns the (possibly rewritten) bytes and the number of pins actually
rewritten: one per delta whose ref was found and replaced, so repeating the
same ref string three times in one trace attribute counts once.

### CODE-repin-keyValueRange-521ab32: keyValueRange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 269
x-reqmd.symbol-kind: function
trace: []
```

keyValueRange returns the byte range of the value of a top-level key in a
reqmd block's inner YAML. Top-level means the key line sits at the block's base
indentation, so an indented fence (whose inner lines all carry the fence's
indent) still resolves. The range starts just past the colon and ends where
the key's node ends: a deeper-indented block collection below the key line
belongs to it, the next line back at base indentation does not. Comments and
blank lines outside the node are never part of it.

Only this range is a pin claim: everything else in the block is authored prose.

### CODE-repin-lineStop-9469e7f: lineStop
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 302
x-reqmd.symbol-kind: function
trace: []
```

lineStop returns the offset just past the line starting at pos, including its
terminator, or len(buf) for a last line without one.

### CODE-repin-blockSuppresses-4215bd9: blockSuppresses
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 311
x-reqmd.symbol-kind: function
trace: []
```

blockSuppresses reports whether a block's reqmd-suppress list names code. The
graph drops that requirement's finding, so a rewrite must drop the pin too.

### CODE-repin-isCodeByte-db6f90e: isCodeByte
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 333
x-reqmd.symbol-kind: function
trace: []
```

isCodeByte reports whether c can continue a finding code, so a suppression
entry matches a whole code and not a prefix of a longer one.

### CODE-repin-refPair-3f3a0d2: refPair
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 342
x-reqmd.symbol-kind: type
trace: []
```

refPair is a pre-computed (oldRef, newRef) pair ready for byte
matching. old and new are []byte (not strings) to avoid
repeated []byte() conversions inside the hot scan loop. key is the
identity of the written pin, so one replacement counts once even
when a delta is duplicated.

### CODE-repin-buildPairs-b1a95f0: buildPairs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 349
x-reqmd.symbol-kind: function
trace: []
```

buildPairs projects a slice of RepinDelta into refPairs, dropping
any delta whose old ref already equals the new ref (no-op).

### CODE-repin-applyPairsToValue-53d384e: applyPairsToValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 372
x-reqmd.symbol-kind: function
trace: []
```

applyPairsToValue scans a trace attribute's value and emits a new []byte with
every whole-ref match replaced, plus the keys of the pins it rewrote. At each
position it takes the earliest next match across all pairs, copies the
unmatched run verbatim, then emits the replacement.

Cost note: this is N sub-scans into one output buffer, where N is
len(pairs) — not a true single pass. For the typical repin
workload (a handful of deltas, small reqmd blocks) this is fine;
an Aho-Corasick automaton would be the single-pass alternative but
is overkill here.

### CODE-repin-nextRef-449edb5: nextRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 402
x-reqmd.symbol-kind: function
trace: []
```

nextRef returns the offset of the first whole-ref occurrence of old at or after
pos. A hit that is only part of a longer token is not a match, and the scan
advances one byte past it rather than giving up: an earlier mention of the
same ref inside a longer identifier must not hide a real one later in the
value.

### CODE-repin-isRefBoundary-7978e98: isRefBoundary
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - UP-001
  - XUP-001
  - UP-001~3
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 433
x-reqmd.symbol-kind: function
trace: []
```

isRefBoundary reports whether the match at [start, end) inside buf
is a whole ref (not a substring of a longer token). Both edges are
checked:
   - The byte before the match must be a list-element starter (`[`,
     `,`, whitespace, a quote, or start-of-value) so we don't match
     "UP-001" inside "XUP-001".
   - The byte after the match must be a list-element terminator (` `,
     `\t`, `\n`, `\r`, `,`, `]`, a quote, or end-of-value) so we don't
     match "UP-001" inside "UP-001X".
   - The byte after must NOT be `~` — that would mean we matched the
     prefix of a longer ref (e.g. "UP-001" inside "UP-001~3"), which
     must never be rewritten.

A quote is a boundary on both sides because YAML lets a list item or a whole
flow sequence be quoted: `trace: ["UP-001~3"]` is the same pin as
`trace: [UP-001~3]`.

### CODE-repin-newRefFrom-b432132: newRefFrom
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 464
x-reqmd.symbol-kind: function
trace: []
```

newRefFrom computes the new source-form ref string for a delta.
The transform is:
   - "doc-id/ID~1" + newPin=3 → "doc-id/ID~3"
   - "ID~1"       + newPin=3 → "ID~3"
   - "doc-id/ID"  + newPin=3 → "doc-id/ID~3"  (unpinned promote)
   - "ID"         + newPin=3 → "ID~3"          (unpinned promote)

### CODE-repin-FormatText-ef8de19: FormatText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 475
x-reqmd.symbol-kind: function
trace: []
```

FormatText renders the Result as the human-readable change list
shown by `reqmd repin` in dry-run mode. The format is:

	spec/path/to/file.md  REQ-ID  REF → REF~newPin
	...
	N outdated + M unpinned + P predated refs across K files.

### CODE-repin-FormatTextApplied-c2e84fe: FormatTextApplied
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin.go
x-reqmd.source-line: 498
x-reqmd.symbol-kind: function
trace: []
```

FormatTextApplied renders an ApplyReport as a one-line summary.
Used after a successful --yes run. One "change" is one rewritten
pin, not one byte replacement, so the number matches what the
confirmation prompt offered.

## internal/repin/repin\_test.go
### CODE-repin-writeFile-e36944a: writeFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace: []
```

Helpers
writeFile creates a temp dir, writes content, and returns the dir path
(caller is responsible for cleanup via t.TempDir()).

### CODE-repin-minimalSchema-67f296b: minimalSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: const
trace: []
```

minimalSchema is a permissive JSON Schema for reqmd blocks. Tests
only need the schema to exist (parser requires it); they don't
validate the attrs strictly.

### CODE-repin-makeTree-1cd1113: makeTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: function
trace: []
```

makeTree creates a two-doc spec tree with one upstream (versioned
at `upVersion`) and one downstream that traces to it with the
supplied pin (or no pin when pin is ""). The downstream's trace
line is rendered exactly as supplied so we can assert byte-level
edits in Apply.

### CODE-repin-TestBuild\_Outdated-1e31778: TestBuild\_Outdated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 61
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Build-e76efe3
```

Build

### CODE-repin-TestBuild\_PromoteUnpinned-9dcb605: TestBuild\_PromoteUnpinned
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 76
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Build-e76efe3
```

### CODE-repin-TestBuild\_NoPromoteUnpinned-0171e10: TestBuild\_NoPromoteUnpinned
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 90
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Build-e76efe3
```

### CODE-repin-TestBuild\_CurrentIsNoOp-e4931f1: TestBuild\_CurrentIsNoOp
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 101
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Build-e76efe3
```

### CODE-repin-TestApply\_RewritesAttrBlockOnly-7f89609: TestApply\_RewritesAttrBlockOnly
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 116
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

Apply: file rewrite semantics

### CODE-repin-TestApply\_PromoteAddsPin-026610f: TestApply\_PromoteAddsPin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 153
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

### CODE-repin-TestApply\_PreservesProseWithTilde-cc05272: TestApply\_PreservesProseWithTilde
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 171
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

### CODE-repin-TestApply\_Idempotent-be9805f: TestApply\_Idempotent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 213
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

### CODE-repin-TestApply\_UnpinnedPromoteDoesNotCorruptPinnedSiblings-c1fd101: TestApply\_UnpinnedPromoteDoesNotCorruptPinnedSiblings
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - UP-001
  - UP-001~3
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 238
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

TestApply_UnpinnedPromoteDoesNotCorruptPinnedSiblings guards
against a real bug discovered in the smoke test: a naive substring
match for SourceRef="UP-001" would rewrite the prefix of an
already-pinned ref "UP-001~3" to "UP-001~3~3". The apply path
must use whole-ref matching so an unpinned ref never corrupts a
pinned sibling.

### CODE-repin-TestApply\_SkipsPredated-6633c33: TestApply\_SkipsPredated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 296
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

### CODE-repin-TestApply\_MultipleDeltasSameFile-33d073f: TestApply\_MultipleDeltasSameFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 322
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

### CODE-repin-TestNewRefFrom-124c532: TestNewRefFrom
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 372
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-newRefFrom-b432132
```

newRefFrom

### CODE-repin-TestApply\_RewritesIndentedAndTildeFences-623529d: TestApply\_RewritesIndentedAndTildeFences
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 398
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

TestApply_RewritesIndentedAndTildeFences rewrites a ref inside the fence
shapes only the parser's fence scanner recognises: a fence indented by up to
three columns and a `~~~` fence. A rewrite scan that required column 0 or
"```" skipped both silently, reporting the delta as a no-op and leaving a
stale pin behind.

### CODE-repin-TestFormatText\_Empty-aedec57: TestFormatText\_Empty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 449
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-FormatText-ef8de19
```

FormatText

### CODE-repin-TestFormatText\_Outdated-6b59b62: TestFormatText\_Outdated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 456
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-FormatText-ef8de19
```

### CODE-repin-TestResultJSON\_Roundtrip-82619ce: TestResultJSON\_Roundtrip
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 475
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Result-e706624
```

JSON output

### CODE-repin-TestBuild\_SortedByFile-d604ba6: TestBuild\_SortedByFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 511
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Build-e76efe3
```

Sort order — repin reuses graph's sort; this is a regression test
to ensure Build preserves it.

### CODE-repin-TestApply\_PreservesFileMode-ff4fcfc: TestApply\_PreservesFileMode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 538
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

TestApply_PreservesFileMode verifies that rewriting a spec file keeps its
existing permissions instead of forcing a default mode.

### CODE-repin-TestApply\_FailingFileWritesNothing-682be97: TestApply\_FailingFileWritesNothing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 566
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

TestApply_FailingFileWritesNothing pins the two-phase apply: every file is
read and rewritten before any is written, so a file that cannot be read (a
link escaping the tree) fails the run without a half-applied result behind a
non-zero exit.

### CODE-repin-TestApply\_RewritesOnlyTheTraceValue-7911f14: TestApply\_RewritesOnlyTheTraceValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 611
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

Rewrite scope: a pin lives in the trace attribute and nowhere else
TestApply_RewritesOnlyTheTraceValue pins that a ref string repeated inside the
same reqmd block — in disposition-reason, in a custom attribute — is authored
prose and survives byte for byte, and that a pin repeated inside the trace
value counts once. Rewriting every textual occurrence turned one outdated pin
into "applied 3 changes".

### CODE-repin-TestApply\_CountsOneDuplicatePinOnce-78c058d: TestApply\_CountsOneDuplicatePinOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 658
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

TestApply_CountsOneDuplicatePinOnce covers a trace that spells the same pin
twice: both occurrences are the same claim, so both are rewritten and the
apply report says one.

### CODE-repin-TestApply\_RewritesEveryStalePinOnARepeatedTarget-62ee4a7: TestApply\_RewritesEveryStalePinOnARepeatedTarget
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 683
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

TestApply_RewritesEveryStalePinOnARepeatedTarget pins that a trace list
naming the same target twice is fully repinned: a stale pin must never
survive behind a later ref, and a second repin has nothing left to do.

### CODE-repin-TestApply\_SkipsVersionPinSuppressedBlock-412a082: TestApply\_SkipsVersionPinSuppressedBlock
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 734
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

TestApply_SkipsVersionPinSuppressedBlock pins that a block opting out of the
version-pin check is never rewritten. The graph proposes no change for it, so
rewriting it deleted the suppression's reason without a trace.

### CODE-repin-TestApply\_RewritesQuotedRefs-61adf27: TestApply\_RewritesQuotedRefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 779
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

TestApply_RewritesQuotedRefs pins that a quoted trace item is the same pin as
an unquoted one. A quote was not a ref boundary, so check kept proposing the
delta and Apply kept finding nothing to write — forever.

### CODE-repin-TestApply\_UnclosedFenceAtEOF-d3876ed: TestApply\_UnclosedFenceAtEOF
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 814
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Apply-5d0fd9b
```

TestApply_UnclosedFenceAtEOF pins that a reqmd fence left open at EOF is still
rewritten: the parse reads it as the requirement's attributes to the end of
the file, so the rewrite must see the same range. Yielding no range left the
delta permanently unapplied.

### CODE-repin-mdBlock-010268d: mdBlock
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 849
x-reqmd.symbol-kind: function
trace: []
```

mdBlock renders a requirement heading plus its raw ```reqmd block body.

### CODE-repin-TestApplicable\_ExcludesPredated-dab88fd: TestApplicable\_ExcludesPredated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 860
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Applicable-e6c7f70
```

Applicable: the count the prompt and the summary may promise
TestApplicable_ExcludesPredated pins that the prompt's count is the number of
pins Apply will write. Predated findings are surfaced in the change list and
skipped, so counting them promised work the run could not do.

### CODE-repin-composedBase-3f69028: composedBase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 879
x-reqmd.symbol-kind: const
trace: []
```

composedBase is a vendored shared schema: the downstream document composes it
by canonical $id, so repin only works over a tree whose schema *compiles*
through the registry.

### CODE-repin-TestBuild\_ComposedSchemaCompiles-63eab55: TestBuild\_ComposedSchemaCompiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/repin/repin_test.go
x-reqmd.source-line: 893
x-reqmd.symbol-kind: function
trace:
  - CODE-repin-Build-e76efe3
```

TestBuild_ComposedSchemaCompiles drives repin over a composed schema: the
document schema has no properties of its own, so a run without schema
composition support would be the failure path. Build proposes the delta,
Apply rewrites it, and a second Build is a no-op.

