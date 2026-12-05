# Package: graph

<!-- reqmd: generated -->

## internal/graph/analysis.go
### CODE-graph-CoverageCovered-528707b: CoverageCovered
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 6
x-reqmd.symbol-kind: const
trace: []
```

Coverage states reported in NodeCoverage.State. They describe what the
requires-trace-from check concluded for a single requirement, so exports
never infer coverage from link presence.

### CODE-graph-CoverageMissing-aa30c41: CoverageMissing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 6
x-reqmd.symbol-kind: const
trace: []
```

Coverage states reported in NodeCoverage.State. They describe what the
requires-trace-from check concluded for a single requirement, so exports
never infer coverage from link presence.

### CODE-graph-CoverageNotRequired-c4a9f1d: CoverageNotRequired
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 6
x-reqmd.symbol-kind: const
trace: []
```

Coverage states reported in NodeCoverage.State. They describe what the
requires-trace-from check concluded for a single requirement, so exports
never infer coverage from link presence.

### CODE-graph-CoverageUnresolved-1b08f3c: CoverageUnresolved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 6
x-reqmd.symbol-kind: const
trace: []
```

Coverage states reported in NodeCoverage.State. They describe what the
requires-trace-from check concluded for a single requirement, so exports
never infer coverage from link presence.

### CODE-graph-CoverageMissKind-cd1b85d: CoverageMissKind
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: type
trace: []
```

CoverageMissKind says which expectation a CoverageMiss reports as unmet: an
explicit `requires-trace-from` source nothing traces from, one that names no
known document-id or level, or — for a requirement that declares no
expectation — no inbound trace at all or no outbound reference.

### CODE-graph-CoverageMissMissing-65dae15: CoverageMissMissing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-CoverageMissNoDownstream-7b207f8: CoverageMissNoDownstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-CoverageMissUnknown-a61a45f: CoverageMissUnknown
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-CoverageMissUntraced-6c7caef: CoverageMissUntraced
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-CoverageMiss-857ed57: CoverageMiss
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: type
trace: []
```

CoverageMiss is one unmet coverage expectation. From names the expectation
and is empty for the two kinds a requirement declares none of (untraced,
no-downstream).

### CODE-graph-NodeCoverage-860badb: NodeCoverage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: type
trace: []
```

NodeCoverage is the one coverage conclusion for a requirement, from which
both the coverage check and the HTML coverage view are derived. Misses lists
every unmet expectation (so a covered requirement can still report a missing
outbound reference), and Drafts counts in-filter inbound requirements the
status gate ignored.

### CODE-graph-TraceLink-2cfbd0e: TraceLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/analysis.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: type
trace: []
```

TraceLink is one declared `trace` reference with its resolution and
version-pin state. Resolved is false for a dangling ref; ID is empty in that
case. Direction is "outdated", "predated", or "" for a
current/unpinned link, using the same skip rules as the version-pin check.

## internal/graph/arena.go
### CODE-graph-fnvOffset64-9006e94: fnvOffset64
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 10
x-reqmd.symbol-kind: const
trace: []
```

This file holds the graph's two string-compaction mechanisms: the requirement
ID arena (one contiguous byte buffer plus an open-addressed slot index) and
the interner for the repeated short strings. Both replace per-node string
headers, which on a million requirements cost more than the data.

### CODE-graph-fnvPrime64-d543d76: fnvPrime64
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 10
x-reqmd.symbol-kind: const
trace: []
```

This file holds the graph's two string-compaction mechanisms: the requirement
ID arena (one contiguous byte buffer plus an open-addressed slot index) and
the interner for the repeated short strings. Both replace per-node string
headers, which on a million requirements cost more than the data.

### CODE-graph-hashID-eecd0ec: hashID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: function
trace: []
```

hashID is FNV-1a over the ID bytes. A string map would need the ID as a
string to hash it, which is exactly the header the arena removes; hashing the
bytes keeps the index build allocation-free.

### CODE-graph-idIndex-4a60884: idIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: type
trace: []
```

idIndex is the graph's requirement-ID storage: every ID's bytes in one
contiguous buffer, in slot order, with offsets naming each slot's range, and
an open-addressed table mapping ID bytes to slot. Slots are dense
[0, len(offsets)-1) and are assigned in build order, so the arena and the
node slice are always aligned.

#### CODE-graph-reserve-4ff7bba: reserve
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 42
x-reqmd.symbol-kind: method
trace: []
```

reserve sizes the arena for n slots and their total ID bytes. Every slot is
inserted before any lookup between builds, so the table is sized for a load
factor of at most one half and never has to grow.

#### CODE-graph-str-5027e89: str
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 55
x-reqmd.symbol-kind: method
trace: []
```

str returns slot i's requirement ID. The arena is immutable once the build
finishes, so the string aliases it instead of copying its bytes.

#### CODE-graph-lookup-0e097b8: lookup
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: method
trace: []
```

lookup returns the slot holding the given ID.

#### CODE-graph-insert-7bf9297: insert
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 82
x-reqmd.symbol-kind: method
trace: []
```

insert appends id as the next slot and indexes it. Only the build inserts:
once it finishes the arena is immutable, which is what makes the zero-copy
string idIndex.str returns safe to keep.

### CODE-graph-interner-e57ed9e: interner
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: type
trace: []
```

interner deduplicates a stream of repeated short values (the
schema-enumerated status, disposition, verify and outcome values, or
requirement titles) into one dense table, so a node stores a two- or
four-byte id instead of a string header. Index 0 is the empty value.

A T narrower than the number of distinct values sets overflow: the build
reports it rather than silently merging two values under the full-table
sentinel.

### CODE-graph-newInterner-c1aeed2: newInterner
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 111
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph-intern-c43e826: intern
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 116
x-reqmd.symbol-kind: method
trace: []
```

intern returns s's id (0 for the empty string).

### CODE-graph-str-7f93819: str
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: method
trace: []
```

str returns the value with the given id.

### CODE-graph-release-16e6cff: release
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/arena.go
x-reqmd.source-line: 141
x-reqmd.symbol-kind: method
trace: []
```

release drops the dedupe map: the table is read-only after the build, and the
map is pure build state.

## internal/graph/build.go
### CODE-graph-New-16672c9: New
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 42
x-reqmd.symbol-kind: function
trace:
  - SW-GRA-001
```

reqmd:trace SW-GRA-001
New builds a pure Go in-memory adjacency graph from all parsed documents.
It creates one compact node per requirement and fills the CSR adjacency from
the trace attributes plus the heading parent edges. Broken trace references
(target ID not found in any document) are collected as WARNING results.

It retains the parsed model, which is also where a node's title and prose
come from, and every trace ref's authored text, which repin rewrites in
place: the export, repin and resident-workspace paths need all of it. The
check path streams facts instead (NewFromFacts).

Trace reference resolution:
   - "doc-id/ID" — the prefix is a document-id; nothing else qualifies a ref.
   - "ID" — resolved against the global ID map, which holds the surviving
     declaration of a duplicated ID.

### CODE-graph-NewFromFacts-7896f48: NewFromFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 92
x-reqmd.symbol-kind: function
trace: []
```

NewFromFacts builds the same graph New builds, from streamed requirement facts
instead of parsed documents. It is what `check` uses: the parsed content tree
and every attribute map are already released by the time the graph is built.

The facts carry what the checks read and nothing else — no prose, and a title
or a source-form trace ref only when the caller projected one
(model.FactOptions). A graph built here therefore has no Documents() and
refuses SetDisjointAttrs; its caller must pass the disjoint attribute set
instead.

### CODE-graph-factsCarrySourceRefs-a65ca34: factsCarrySourceRefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 129
x-reqmd.symbol-kind: function
trace: []
```

factsCarrySourceRefs reports whether the caller projected trace refs'
authored text onto the facts (model.FactOptions.KeepSourceRefs). It is one
projection-wide decision, so the first authored ref answers for the build.

### CODE-graph-newGraph-4d0724b: newGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 146
x-reqmd.symbol-kind: function
trace: []
```

newGraph allocates the dense storage a build fills in. Nothing appends to an
array after the build, so &g.nodes[i] is stable.

### CODE-graph-newDocMeta-8aa0c7c: newDocMeta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 163
x-reqmd.symbol-kind: function
trace: []
```

newDocMeta projects a document onto the metadata the checks need.

### CODE-graph-buildState-348e7ac: buildState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 182
x-reqmd.symbol-kind: type
trace: []
```

buildState is the transient state of one graph build: the file interner, the
staged edges and the per-document wiring context. None of it outlives
finish().

#### CODE-graph-startDoc-6c36c40: startDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: method
trace: []
```

startDoc opens a document: its metadata gets the next doc index, and its
requires-trace-from default is interned once instead of once per requirement.

#### CODE-graph-endDoc-6c2e21f: endDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 216
x-reqmd.symbol-kind: method
trace: []
```

endDoc closes the current document's slot range.

#### CODE-graph-add-4de629d: add
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 225
x-reqmd.symbol-kind: method
trace: []
```

add interns one requirement into the next node slot and indexes its ID. It
returns false when the ID is already claimed: first definition wins, the
duplicate is reported and the declaration is dropped — its trace refs, parent
and file never reach the graph.

#### CODE-graph-finish-912e9a9: finish
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 291
x-reqmd.symbol-kind: method
trace: []
```

finish wires the staged requirements, assembles the CSR adjacency and
releases the build-only tables.

#### CODE-graph-release-d6b9087: release
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 313
x-reqmd.symbol-kind: method
trace: []
```

release drops the build-only tables: the file interner, the wiring input and
the interner maps, none of which a finished graph reads.

#### CODE-graph-fileIdx-fdf0ca7: fileIdx
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 320
x-reqmd.symbol-kind: method
trace: []
```

fileIdx interns one source file, computing its directory once per file.

#### CODE-graph-wire-966c7db: wire
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 384
x-reqmd.symbol-kind: method
trace: []
```

wire resolves the trace refs and parent edges of every requirement slot in
parallel. Each worker owns a disjoint slot range, so no two workers touch the
same node; edges and findings are merged in slot order afterwards, which is
the order a serial wiring produced.

#### CODE-graph-wireSlot-1411b47: wireSlot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 422
x-reqmd.symbol-kind: method
trace: []
```

wireSlot resolves one requirement's trace refs and parent reference into
staged outbound edges, returning the findings the wiring produced (broken
references, a missing parent). id, file and refs are the declaring
requirement's.

Trace reference resolution:
   - "doc-id/ID" — the prefix is a document-id; nothing else qualifies a ref.
   - "ID" — resolved against the global ID index. Duplicate IDs are dropped at
     build (first definition wins), so a bare ID resolves to one requirement.

### CODE-graph-newBuildState-2a00dd8: newBuildState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 192
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph-rtfIndex-1b16527: rtfIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 333
x-reqmd.symbol-kind: method
trace: []
```

rtfIndex interns one requires-trace-from list. 0 means "not declared" and 1
the explicit empty opt-out, so a nil expectation is never confused with it.

### CODE-graph-supIndex-dbc79ab: supIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 342
x-reqmd.symbol-kind: method
trace: []
```

supIndex interns one suppression list (0 = none).

### CODE-graph-disjointIndex-c0c49d5: disjointIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 351
x-reqmd.symbol-kind: method
trace: []
```

disjointIndex interns one requirement's disjoint-check values (0 = none).

### CODE-graph-lookup-adf32b5: lookup
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 360
x-reqmd.symbol-kind: method
trace: []
```

lookup returns the slot of the requirement with the given ID.

### CODE-graph-lookupPrefix-4419939: lookupPrefix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 368
x-reqmd.symbol-kind: method
trace: []
```

lookupPrefix resolves the `<prefix>/<ID>` form of a trace ref. The prefix is a
document-id and nothing else: a directory path would resolve against paths
that carry the root argument, so the same tree would reach different verdicts
depending on how that argument was spelled.

### CODE-graph-indexDocuments-4bef881: indexDocuments
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 497
x-reqmd.symbol-kind: method
trace: []
```

indexDocuments (re)builds every document-level index and the document-level
findings (a duplicate document-id, an upstream source that resolves to no
discovered document) from g.docMeta.

### CODE-graph-inferBoundaries-7fc25a7: inferBoundaries
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 564
x-reqmd.symbol-kind: method
trace: []
```

inferBoundaries returns two maps describing the V-model topology:
   - rootDirs: directories that are at the top (have no upstream sources,
     or are declared external).
   - leafDirs: directories that are at the bottom (are not referenced as
     upstream sources by any other document).

It is a projection of model.ComputeDocBoundaries, the same computation the
HTML export uses, so the two can never disagree. The returned maps are pure
functions of the documents; callers should treat them as read-only.

### CODE-graph-boundaryDocs-c43473a: boundaryDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 583
x-reqmd.symbol-kind: method
trace: []
```

boundaryDocs projects the document metadata back onto the shape
model.ComputeDocBoundaries consumes, so boundary inference stays the one
implementation shared with the HTML export even when the parsed documents
are not retained.

### CODE-graph-resolveCoverageSource-602ac8e: resolveCoverageSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build.go
x-reqmd.source-line: 605
x-reqmd.symbol-kind: method
trace: []
```

resolveCoverageSource resolves a coverage-expectation token (a document-id or
a level name) to the set of documents that satisfy it. Returns nil/empty
when nothing matches.

## internal/graph/checks.go
### CODE-graph-CheckResults-f98967d: CheckResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 46
x-reqmd.symbol-kind: method
trace: []
```

CheckResults runs all Pass 2 validation checks and returns the combined results.
Checks performed:
   - Broken reference (WARNING): trace target not found; also includes
     duplicate ID errors collected during edge creation.
   - Circular dependency (ERROR): cycles detected via DFS.
   - Requires-trace-from coverage (WARNING): for each requirement that
     declares `requires-trace-from`, verifies that at least one requirement
     from each expected source (document-id or level) traces to it.
   - Generic untraced / no-downstream (WARNING) — fallback for requirements
     that do NOT declare `requires-trace-from`: the boundary inference
     still applies so a single requirement stays clean when its document
     is at the top or bottom of the V-model.
   - Disposition without reason (WARNING).
   - Mandatory disposition (ERROR).
   - Version pin (ERROR): outdated (`V > N`) and predated (`V < N`) version
     pins on trace references. Suppress per-node with
     `reqmd-suppress: [version-pin]`. Code: "version-pin", Direction:
     "outdated" or "predated".
   - ID prefix (ERROR).

### CODE-graph-graphBuildFindings-a83547d: graphBuildFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: method
trace: []
```

graphBuildFindings replays the findings the build collected: document-level
errors, duplicate IDs, and broken references. A finding that belongs to a
requirement is only the filtered view's business when that requirement is in
it — the reporter counts every finding it is handed, so an unscoped one would
make the summary and the exit code report a problem no line of the report
shows. Document-level findings (duplicate document-id, dangling upstream)
belong to no requirement and stay ungated.

### CODE-graph-sortCheckResults-989b323: sortCheckResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: function
trace: []
```

sortCheckResults orders findings deterministically. Every check walks Go
maps, whose iteration order is randomized, so a slot's findings must be
sorted before they are concatenated.

### CODE-graph-checkCircular-c98b028: checkCircular
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 134
x-reqmd.symbol-kind: method
trace: []
```

checkCircular reports every requirement that closes a cycle. Only a
requirement inside the active filter view is reported; a cycle made up
entirely of filtered-out requirements is none of the filtered view's
business, so the walk starts there and nowhere else.

### CODE-graph-ensureBoundaries-d241cd3: ensureBoundaries
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 182
x-reqmd.symbol-kind: method
trace: []
```

ensureBoundaries computes the V-model boundaries when CheckResults has not
run yet, so analysis callers get the same boundary inference.

### CODE-graph-coverageState-afd14ce: coverageState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 192
x-reqmd.symbol-kind: method
trace: []
```

coverageState is the one coverage conclusion for a requirement: what it
expects to be traced from, and which of those expectations nothing satisfies.
The coverage check and the dense HTML coverage view both read it.

### CODE-graph-explicitCoverage-af57a45: explicitCoverage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 204
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-inboundFrom-8fab110: inboundFrom
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 248
x-reqmd.symbol-kind: method
trace: []
```

inboundFrom reports whether an approved, in-filter inbound trace from one of
docs covers slot, and returns the distinct draft inbounds that name those same
documents: a draft does not satisfy coverage, it only explains the shortfall.

### CODE-graph-genericCoverage-ab8c9e6: genericCoverage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 282
x-reqmd.symbol-kind: method
trace: []
```

genericCoverage concludes coverage for a requirement that declares no
requires-trace-from of its own. An inbound trace from the active view
satisfies the expectation; a document at either end of the V-model, a heading
child and an `untraced` opt-out waive it. Independently of that, a
requirement with no outbound reference to the active view has no upstream
reference at all (no-downstream).

### CODE-graph-checkRequiresTraceFromCoverage-b763ab0: checkRequiresTraceFromCoverage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 315
x-reqmd.symbol-kind: method
trace: []
```

checkRequiresTraceFromCoverage projects the coverage conclusion onto
findings: one WARNING per unmet expectation, in the conclusion's own terms,
so the check and the coverage state cannot disagree about what is missing.

### CODE-graph-hasFilteredInbound-b63ba43: hasFilteredInbound
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 351
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-hasFilteredOutbound-82016fe: hasFilteredOutbound
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 363
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-checkDispositionReason-b62bc60: checkDispositionReason
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 373
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-checkMandatoryDisposition-f8f6727: checkMandatoryDisposition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 397
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-checkIDPrefixes-d92a5f0: checkIDPrefixes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 419
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-FilterCodes-e2ee777: FilterCodes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 481
x-reqmd.symbol-kind: function
trace: []
```

FilterCodes drops every finding whose code is in ignore, so `--ignore <code>`
scopes the report and the exit code together. It accepts every Code* value.
Shared by the check command and the resident workspace so the flag means one
thing in both paths.

### CODE-graph-pinStatus-f3ee71c: pinStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 494
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-checkVersionPins-9ee679f: checkVersionPins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 515
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-measureGate-567b976: measureGate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 562
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-checkMissingVerdict-c8e4978: checkMissingVerdict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 569
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-checkFailingVerdict-d16fe4c: checkFailingVerdict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 602
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-hasResultNodes-7d55ead: hasResultNodes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 645
x-reqmd.symbol-kind: method
trace: []
```

hasResultNodes reports whether any synthesized result pseudo-requirement
is present in the graph.

### CODE-graph-isMeasure-d3d8fed: isMeasure
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 649
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-expectsVerification-157ab7c: expectsVerification
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 656
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-isCoverageProvider-9153780: isCoverageProvider
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 664
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-checkDisjointAttribute-013f99b: checkDisjointAttribute
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 671
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-intersects-b1f2ba7: intersects
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/checks.go
x-reqmd.source-line: 722
x-reqmd.symbol-kind: function
trace: []
```

intersects reports whether two string slices have at least one element
in common. Both slices are assumed non-empty.

## internal/graph/csr.go
### CODE-graph-edgeParent-9e363dc: edgeParent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 9
x-reqmd.symbol-kind: const
trace: []
```

Per-edge flags. An outbound edge either comes from a `trace` reference or
from the heading hierarchy (ParentID, appended after the trace refs). The
adjacency keeps both, because the export shows the heading nesting, but every
check that reasons about references — circular, coverage, disjoint-attribute
and version-pin — must walk trace edges only: a parent edge is not a
reference to anything.

### CODE-graph-edgePinned-7eed6b6: edgePinned
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 9
x-reqmd.symbol-kind: const
trace: []
```

Per-edge flags. An outbound edge either comes from a `trace` reference or
from the heading hierarchy (ParentID, appended after the trace refs). The
adjacency keeps both, because the export shows the heading nesting, but every
check that reasons about references — circular, coverage, disjoint-attribute
and version-pin — must walk trace edges only: a parent edge is not a
reference to anything.

### CODE-graph-outEdgeMeta-bee14ff: outEdgeMeta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: type
trace: []
```

outEdgeMeta is one outbound edge's state, aligned with edgeCSR.outTargets.

#### CODE-graph-isTrace-ba0ba64: isTrace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: method
trace: []
```

isTrace reports whether the edge comes from a `trace` reference.

### CODE-graph-stagedEdge-1c4494e: stagedEdge
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: type
trace: []
```

stagedEdge is one resolved outbound edge before it is sorted into CSR order.
The wiring pass appends edges in (slot, declaration) order, so the CSR build
is a counting sort that keeps that order within each node — the order a
serial build has always produced.

### CODE-graph-edgeCSR-8160060: edgeCSR
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 42
x-reqmd.symbol-kind: type
trace: []
```

edgeCSR is the graph's adjacency in compressed-sparse-row form: outbound
edges grouped per source slot and inbound edges grouped per target slot, each
direction two dense arrays plus an offsets array of length nodes+1. A lookup
is one bounds pair and a subslice, so a node carries no slice of its own.

#### CODE-graph-build-702890a: build
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 53
x-reqmd.symbol-kind: method
trace: []
```

build assembles both directions from the staged edge list in nodes slots,
keeping the source-form ref of every edge when withRefs is set.

#### CODE-graph-outs-194254f: outs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 106
x-reqmd.symbol-kind: method
trace: []
```

outs returns slot's outbound targets and their edge state, in declaration
order.

#### CODE-graph-ins-f31faea: ins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 125
x-reqmd.symbol-kind: method
trace: []
```

ins returns the slots that trace to slot, in document order.

#### CODE-graph-outEdges-6a05144: outEdges
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 131
x-reqmd.symbol-kind: method
trace: []
```

outEdges returns slot's outbound targets, their edge state and their
source-form refs (nil when the build kept none), in declaration order.

### CODE-graph-tracesTo-2b08668: tracesTo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: method
trace: []
```

tracesTo reports whether src has a declared trace edge to dst, as opposed to
only the heading-hierarchy parent edge. The reverse adjacency carries no edge
state, so an inbound-walking check asks the source's own outbound edges.

### CODE-graph-outIDs-f527bd1: outIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 140
x-reqmd.symbol-kind: method
trace: []
```

outIDs returns slot's outbound targets as requirement IDs.

### CODE-graph-inIDs-19175d2: inIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 153
x-reqmd.symbol-kind: method
trace: []
```

inIDs returns the requirement IDs that trace to slot.

### CODE-graph-firstPinOccurrence-ee2d3b5: firstPinOccurrence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 171
x-reqmd.symbol-kind: function
trace: []
```

firstPinOccurrence reports whether edge j is the first pinned edge naming its
target with its pin. A trace list may repeat a target, and each distinct pin
is its own claim, so every one of them is checked and repinned; an exact
repeat of the same (target, pin) is the same claim and counts once. Trace
lists repeat a target only in hand-written specs, so the scan runs over a
handful of entries.

### CODE-graph-hasPinnedEdge-f1d219c: hasPinnedEdge
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/csr.go
x-reqmd.source-line: 183
x-reqmd.symbol-kind: function
trace: []
```

hasPinnedEdge reports whether any pinned edge of targets names dst. An
unpinned repeat of an already-pinned target is not an "unpinned pin" to
promote, so the promote path must skip it.

## internal/graph/evidence.go
### CODE-graph-severity-8c8004a: severity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: type
trace: []
```

Evidence-set roll-up (strict aggregation)
severity ranks verification outcomes for strict roll-up aggregation:
any fail → fail, else inconclusive → inconclusive, else skipped →
skipped, else pass; an empty evidence set has severity none.

### CODE-graph-sevFail-dc8e7f9: sevFail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-sevInconclusive-0745f31: sevInconclusive
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-sevNone-3c87e27: sevNone
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-sevPass-99c88c4: sevPass
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-sevSkipped-8bb8ffb: sevSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-outcomeSeverity-fde3f6c: outcomeSeverity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: function
trace: []
```

outcomeSeverity maps an outcome string onto the severity lattice.

### CODE-graph-severityOutcome-12d5cbe: severityOutcome
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 57
x-reqmd.symbol-kind: function
trace: []
```

severityOutcome maps a severity back to its outcome string ("" for none).

### CODE-graph-EvidenceItem-35e5173: EvidenceItem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 77
x-reqmd.symbol-kind: type
trace: []
```

EvidenceItem is one verification result contributing to a measure's
evidence set: its case key ("" for direct, uncased results), outcome,
source report file, and the synthesized test case's Markdown description
(empty for direct results and authored test cases).

### CODE-graph-evidenceItem-68bb8e5: evidenceItem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 84
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-evidenceCase-4b908ea: evidenceCase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-evidenceResult-18730a5: evidenceResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: type
trace: []
```

evidenceResult is the memoized outcome of measureEvidenceRec. draftIDs
holds the in-filter draft intermediaries in the evidence closure; a draft is
reachable through several paths in a diamond, so identity (not a counter) is
what gets deduplicated on merge.

### CODE-graph-measureEvidence-4a52af0: measureEvidence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 132
x-reqmd.symbol-kind: method
trace: []
```

measureEvidence gathers the evidence set of a requirement: its own
attached results plus the results of approved, in-filter nodes in its
inbound trace closure (downstream authored test cases and synthesized
cases). Draft in-filter intermediaries are not contributors and are
reported in the returned draft count. self holds the results attached
directly to the requirement; items is the deduplicated union (by case
key, keeping the higher severity).

Subtree results are memoized on the graph (invalidated by SetFilter), so a
diamond or chain over the same inbound closure is walked once per node
instead of once per path — the pre-memoization version re-visited the whole
closure for every requirement and was quadratic on deep chains. The
returned slices are read-only.

### CODE-graph-ownEvidence-e6e220c: ownEvidence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 141
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-measureEvidenceRec-a68862e: measureEvidenceRec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 155
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-dedupeEvidence-48cc927: dedupeEvidence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 201
x-reqmd.symbol-kind: function
trace: []
```

dedupeEvidence keeps one item per case key, keeping the higher severity.
Results are dominated by the "one item" case, so the map is only built
when there is something to deduplicate.

### CODE-graph-dedupeStrings-857a45c: dedupeStrings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 222
x-reqmd.symbol-kind: function
trace: []
```

dedupeStrings returns the input without duplicates, preserving order. The
returned slice aliases the input; draft lists are empty in the common case.

### CODE-graph-failingEvidence-f67bd40: failingEvidence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 239
x-reqmd.symbol-kind: method
trace: []
```

failingEvidence returns the evidence items whose outcome is fail.

### CODE-graph-severityOf-087a1fd: severityOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 250
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-measureSeverity-77a210e: measureSeverity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 289
x-reqmd.symbol-kind: method
trace: []
```

measureSeverity returns the rolled-up severity of a measure's evidence
set (sevNone when the set is empty).

### CODE-graph-checkVerdicts-50f5597: checkVerdicts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 293
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-NodeVerdict-84bafd6: NodeVerdict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 324
x-reqmd.symbol-kind: type
trace: []
```

NodeVerdict is the rolled-up verdict and a representative result source
file for a single node, resolved by the graph. It feeds exporters and
reporters; Outcome is the strict roll-up over the node's evidence set
(own attached results plus approved downstream test cases), and Evidence
lists the deduplicated items that make up that set (case, outcome, file,
description).

### CODE-graph-rollupVerdict-a36e2f2: rollupVerdict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 336
x-reqmd.symbol-kind: method
trace: []
```

rollupVerdict computes the strict verdict roll-up for a node from its
evidence set: the highest-severity outcome plus a representative source
file (the node's own attached result when present, else the file of the
highest-severity downstream item). ok is false when the evidence set is
empty. Shared by checkVerdicts and MeasureVerdicts so the roll-up rule
lives in one place.

### CODE-graph-MeasureVerdicts-ce3940b: MeasureVerdicts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 355
x-reqmd.symbol-kind: method
trace: []
```

### CODE-graph-HasResults-7adf509: HasResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence.go
x-reqmd.source-line: 383
x-reqmd.symbol-kind: method
trace: []
```

HasResults reports whether the graph contains any synthesized result
pseudo-requirements (i.e. `--results` was supplied).

## internal/graph/evidence\_test.go
### CODE-graph-evidenceChain-22d2085: evidenceChain
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SYS-001
  - TEST-001
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace: []
```

evidenceChain builds the three-level chain SYS-001 ← TEST-001 ← RESULT,
plus a direct result on SYS-001, with the tests document status supplied
by the caller (approved is a coverage provider, draft is not).

### CODE-graph-evidenceReq-e942444: evidenceReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 53
x-reqmd.symbol-kind: function
trace: []
```

evidenceReq builds a requirement node for the graph.

### CODE-graph-TestMeasureEvidence\_CachedMatchesUncached-837efe3: TestMeasureEvidence\_CachedMatchesUncached
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-measureEvidence-4a52af0
```

TestMeasureEvidence_CachedMatchesUncached compares the cached roll-up with
the freshly computed one (first call uncached, second served from the
cache) across a multi-level chain.

### CODE-graph-TestMeasureEvidence\_Memoized-38031a7: TestMeasureEvidence\_Memoized
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 93
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-measureEvidence-4a52af0
```

TestMeasureEvidence_Memoized proves the roll-up is served from the cache:
after the first call a stale answer is returned until the cache is
invalidated by the production invalidation path (SetFilter).

### CODE-graph-TestMeasureEvidence\_SetFilterInvalidates-2816fc3: TestMeasureEvidence\_SetFilterInvalidates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 116
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-measureEvidence-4a52af0
```

TestMeasureEvidence_SetFilterInvalidates ensures filter-scoped evidence is
recomputed after SetFilter instead of reusing the pre-filter answer.

### CODE-graph-TestMeasureVerdicts\_NoResultsSkipsRollup-fc8aa3d: TestMeasureVerdicts\_NoResultsSkipsRollup
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 134
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-MeasureVerdicts-ce3940b
```

TestMeasureVerdicts_NoResultsSkipsRollup pins the early exit every verdict
query shares: without result nodes no evidence is gathered at all.

### CODE-graph-evidenceResultDoc-690dd95: evidenceResultDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 153
x-reqmd.symbol-kind: function
trace: []
```

evidenceResultDoc wraps synthesized result nodes in a synthetic document, as
internal/verify produces.

### CODE-graph-resultNode-1e4ca48: resultNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 157
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph-TestMeasureEvidence\_DiamondDraftCountedOnce-36dd157: TestMeasureEvidence\_DiamondDraftCountedOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 171
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-measureEvidence-4a52af0
```

TestMeasureEvidence_DiamondDraftCountedOnce pins the diamond rule: a draft
intermediary reachable through two approved paths is still one ignored
draft, not two.

### CODE-graph-TestMeasureEvidence\_CycleTerminates-4de6353: TestMeasureEvidence\_CycleTerminates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 201
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-measureEvidence-4a52af0
```

TestMeasureEvidence_CycleTerminates proves a trace cycle neither hangs nor
caches a truncated evidence set.

### CODE-graph-longChain-12aa920: longChain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 227
x-reqmd.symbol-kind: function
trace: []
```

longChain builds a chain R-0 ← R-1 ← ... ← R-(n-1) of n requirements where
only the topmost one has a result, so every node's evidence closure reaches
it through the whole remainder of the chain: a memoized walk is O(n), a
per-requirement walk is O(n²).

### CODE-graph-TestMeasureEvidence\_LongChainLinear-602e683: TestMeasureEvidence\_LongChainLinear
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 251
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-measureEvidence-4a52af0
```

TestMeasureEvidence_LongChainLinear guards the quadratic regression on a
realistic deep --results chain: every node's roll-up must complete without
re-walking the whole closure per node.

### CODE-graph-BenchmarkMeasureEvidence\_LongChain-12f3ccd: BenchmarkMeasureEvidence\_LongChain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 276
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkMeasureEvidence_LongChain reports the per-node cost of the roll-up
on a deep chain.

### CODE-graph-TestMeasureVerdicts\_ScopedToFilter-e9735c5: TestMeasureVerdicts\_ScopedToFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/evidence_test.go
x-reqmd.source-line: 294
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-MeasureVerdicts-ce3940b
```

TestMeasureVerdicts_ScopedToFilter pins the verdict table to the graph's
--filter view. A measure outside the view has no requirements row in the
export, so its verdict must not become an orphan results row.

## internal/graph/from\_facts\_test.go
### CODE-graph-writeFactCorpus-b1e308e: writeFactCorpus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/from_facts_test.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: function
trace: []
```

writeFactCorpus lays out a tree that produces every graph-build finding a
streamed Pass 1 could lose: a duplicate requirement ID, a broken qualified
ref, a broken bare ref, a missing parent, a cycle, a version pin, a document
default coverage expectation, a duplicate document-id, a dangling upstream
source and a disjoint-attribute conflict.

### CODE-graph-TestNewFromFacts\_MatchesNew-1663808: TestNewFromFacts\_MatchesNew
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/from_facts_test.go
x-reqmd.source-line: 95
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-NewFromFacts-7896f48
```

TestNewFromFacts_MatchesNew pins the contract the streamed Pass 1 depends on:
a graph built from facts is the graph built from the parsed documents. It
compares node slots, the findings and the repin deltas (which cover the
source-form refs, pins and resolved edges).

### CODE-graph-compareGraphs-9adf879: compareGraphs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/from_facts_test.go
x-reqmd.source-line: 131
x-reqmd.symbol-kind: function
trace: []
```

compareGraphs compares two graphs slot for slot and finding for finding.

### CODE-graph-TestNewFromFacts\_DuplicateIsDropped-de43694: TestNewFromFacts\_DuplicateIsDropped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/from_facts_test.go
x-reqmd.source-line: 158
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-NewFromFacts-7896f48
```

TestNewFromFacts_DuplicateIsDropped pins the build rule for a repeated ID:
the first definition keeps the slot and its edges, the declaration is
reported exactly once and contributes nothing else — no second node, no
edges, no findings of its own.

### CODE-graph-TestNewFromFacts\_CoverageIsFilterScoped-9d78ae9: TestNewFromFacts\_CoverageIsFilterScoped
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - MID-001
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/from_facts_test.go
x-reqmd.source-line: 212
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-NewFromFacts-7896f48
```

TestNewFromFacts_CoverageIsFilterScoped pins that the filter narrows the
per-requirement checks on a facts graph: MID-001 inherits the document's
requires-trace-from default and is only reported as uncovered while it is in
view.

### CODE-graph-TestNewFromFacts\_ResultDocumentJoinsGraph-8654ad6: TestNewFromFacts\_ResultDocumentJoinsGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/from_facts_test.go
x-reqmd.source-line: 243
x-reqmd.symbol-kind: function
trace:
  - CODE-graph-NewFromFacts-7896f48
```

TestNewFromFacts_ResultDocumentJoinsGraph pins the --results path: facts
projected from the synthesized results document carry the outcome and the
RESULT: prefix, so the outcome-gated checks and the filter bypass behave as
they do on a model build.

### CODE-graph-TestCSR\_EdgeOrder-c8e0ae3: TestCSR\_EdgeOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/from_facts_test.go
x-reqmd.source-line: 286
x-reqmd.symbol-kind: function
trace: []
```

TestCSR_EdgeOrder pins the adjacency assembly: a node's outbound edges are its
trace refs in declaration order followed by the parent edge, an unresolved ref
contributes a finding but no edge, and the reverse direction is in document
(slot) order. Every finding and every repin delta depends on that order.

## internal/graph/graph.go
### CODE-graph-LevelError-0404fb1: LevelError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: const
trace: []
```

Check result severity levels.

### CODE-graph-LevelInfo-b980285: LevelInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: const
trace: []
```

Check result severity levels.

### CODE-graph-LevelWarning-53a630f: LevelWarning
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: const
trace: []
```

Check result severity levels.

### CODE-graph-CodeBrokenRef-324aeee: CodeBrokenRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeCircular-b3570c1: CodeCircular
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeCoverageSource-9e90dd3: CodeCoverageSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeDanglingUpstream-a5d88a9: CodeDanglingUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeDisjointAttribute-443a7cc: CodeDisjointAttribute
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeDispositionReason-cee4fa7: CodeDispositionReason
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeDuplicateDocumentID-9281ce1: CodeDuplicateDocumentID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeDuplicateID-36ed5d8: CodeDuplicateID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeFailingVerdict-bb0e0e1: CodeFailingVerdict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeIDPrefix-c361a85: CodeIDPrefix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeMandatoryDisposition-1c5733a: CodeMandatoryDisposition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeMissingCoverage-5c998ce: CodeMissingCoverage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeMissingParent-6d94284: CodeMissingParent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeMissingVerdict-4bad3ad: CodeMissingVerdict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeNoDownstream-10f9527: CodeNoDownstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeUnboundResult-cb09ffc: CodeUnboundResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeUnknownCoverageSource-0441a81: CodeUnknownCoverageSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeUntraced-094cf68: CodeUntraced
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeVerdict-5df84bd: CodeVerdict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-CodeVersionPin-2084bbf: CodeVersionPin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Machine-readable check codes. Every finding carries one, so callers can key
on a stable identifier instead of matching message text. The code doubles as
the `reqmd-suppress` name for the checks that support suppression.

### CODE-graph-DirOutdated-118b760: DirOutdated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: const
trace: []
```

Version-pin direction values.

### CODE-graph-DirPredated-3a7c657: DirPredated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: const
trace: []
```

Version-pin direction values.

### CODE-graph-CheckResult-ef41c76: CheckResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 66
x-reqmd.symbol-kind: type
trace: []
```

CheckResult describes a single Pass 2 trace validation finding.

### CODE-graph-docMeta-8e9d070: docMeta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: type
trace: []
```

docMeta is the per-document projection every graph keeps, so a node can name
its document and the document-level checks work without the parsed model.

### CODE-graph-flagExternal-251fae4: flagExternal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: const
trace: []
```

Node flags. A requirement's boolean state packs into one word, because the
record is a fixed-size, pointer-free value: a million nodes are one dense
array with no per-node allocation.

### CODE-graph-flagHasDispositionReason-85a3a50: flagHasDispositionReason
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: const
trace: []
```

Node flags. A requirement's boolean state packs into one word, because the
record is a fixed-size, pointer-free value: a million nodes are one dense
array with no per-node allocation.

### CODE-graph-flagIsChild-1a0449b: flagIsChild
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: const
trace: []
```

Node flags. A requirement's boolean state packs into one word, because the
record is a fixed-size, pointer-free value: a million nodes are one dense
array with no per-node allocation.

### CODE-graph-flagIsResult-51e716a: flagIsResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: const
trace: []
```

Node flags. A requirement's boolean state packs into one word, because the
record is a fixed-size, pointer-free value: a million nodes are one dense
array with no per-node allocation.

### CODE-graph-flagMandatoryDisposition-3d949f9: flagMandatoryDisposition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: const
trace: []
```

Node flags. A requirement's boolean state packs into one word, because the
record is a fixed-size, pointer-free value: a million nodes are one dense
array with no per-node allocation.

### CODE-graph-flagSynthetic-46fa932: flagSynthetic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: const
trace: []
```

Node flags. A requirement's boolean state packs into one word, because the
record is a fixed-size, pointer-free value: a million nodes are one dense
array with no per-node allocation.

### CODE-graph-CachedNode-c82f26b: CachedNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 119
x-reqmd.symbol-kind: type
trace: []
```

CachedNode is the graph's per-requirement record. Every field is a small
integer index or an interned value id — no string, slice, map or pointer — so
the record allocates nothing and stays 48 bytes at 1M requirements. Strings
live in the graph's arena and tables (ids, files, strs, titles), the
collections in graph-level tables, and the adjacency in edgeCSR.

Nodes live in the dense Graph.nodes slice; a slot is stable for the lifetime
of the graph, so a slot never dangles.

### CODE-graph-Graph-186bdff: Graph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 145
x-reqmd.symbol-kind: type
trace: []
```

Graph wraps a dense node slice with the indexes the Pass 2 checks need. It
is built once from parsed documents and queried by the check methods.

#### CODE-graph-SetFilter-3588adb: SetFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 187
x-reqmd.symbol-kind: method
trace: []
```

SetFilter restricts per-requirement checks to the given set of requirement
IDs. nil means no filter (check everything — the default); an empty
non-nil set means "the filter matched nothing" — no requirement is
checked. The distinction matters: a --filter expression that matches no
requirements must scope the graph to the empty set, not reset to
check-everything. The graph is always built from the full document tree
so trace references to filtered-out requirements still resolve; only the
per-req check/report loop is scoped.

#### CODE-graph-SetDisjointAttrs-8acf10b: SetDisjointAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 200
x-reqmd.symbol-kind: method
trace: []
```

SetDisjointAttrs enables the check for the named attributes, projecting their
values from the retained model. It requires a model build: a facts graph has
no attribute maps to project from, so the constructor must already have been
given every --disjoint-check attribute — naming one here would leave every
requirement looking exempt, which is a silent skip rather than a finding.
`check` passes the set to NewFromFacts for exactly that reason.

#### CODE-graph-projectDisjoint-30ea5a8: projectDisjoint
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 208
x-reqmd.symbol-kind: method
trace: []
```

projectDisjoint copies the configured disjoint attribute values from the
parsed requirements into the projection table. It is a no-op without the
model, whose values were projected into the table at build time.

#### CODE-graph-inFilter-25a0fba: inFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 238
x-reqmd.symbol-kind: method
trace: []
```

inFilter reports whether a requirement ID is in the active filter set. The
rule is filter.InSet's: a nil set means no filter is active, so everything is
in the view.

#### CODE-graph-eachInFilter-84f4027: eachInFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 243
x-reqmd.symbol-kind: method
trace: []
```

eachInFilter calls fn for every requirement node inside the active filter
view, in slot order. A per-requirement check walks its nodes through this one
loop, so a check cannot silently ignore the filter.

#### CODE-graph-hasModel-e018fa6: hasModel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 257
x-reqmd.symbol-kind: method
trace: []
```

hasModel reports whether the build retained the parsed documents, so a node's
title and prose are read from the model instead of being stored per slot. A
facts build (`check`) has none.

#### CODE-graph-fileOf-92fc958: fileOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 259
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-graph-dirOf-069a30b: dirOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 263
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-graph-status-92e0b2d: status
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 267
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-graph-disposition-5b9e0c2: disposition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 271
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-graph-verify-7116246: verify
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 275
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-graph-outcome-f57cfa9: outcome
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 279
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-graph-hasFlag-90d618b: hasFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 283
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-graph-ResolveTraceRef-89c568f: ResolveTraceRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 291
x-reqmd.symbol-kind: method
trace: []
```

Query / inspection methods on *Graph

#### CODE-graph-Documents-61288d7: Documents
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 311
x-reqmd.symbol-kind: method
trace: []
```

Documents returns the document slice the graph was built from, in the
order given to New. Exports and reporters use it to look up authored
metadata (attributes, titles) that the cached node view does not carry.
It returns nil for a graph built from facts.

#### CODE-graph-suppressed-87663e5: suppressed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 318
x-reqmd.symbol-kind: method
trace: []
```

suppressed reports whether the node opts out of the named check. The list is
the one authored in the reqmd block and holds a handful of names at most, so
a scan beats the per-node map it replaces.

#### CODE-graph-sourceRefs-ad926f4: sourceRefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 325
x-reqmd.symbol-kind: method
trace: []
```

sourceRefs returns slot's source-form trace refs, in declaration order (nil
when the build did not keep them). Unlike the per-edge refs they include the
refs that did not resolve, which link health reporting needs.

#### CODE-graph-body-9401103: body
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 334
x-reqmd.symbol-kind: method
trace: []
```

body returns slot's Markdown body. Only a model build has one: facts carry
no prose, so a facts build answers with the empty string.

#### CODE-graph-effectiveStatus-d36935e: effectiveStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 343
x-reqmd.symbol-kind: method
trace: []
```

effectiveStatus returns the built-in status value, falling back to
model.StatusDefault ("approved") when no status attr is declared.

### CODE-graph-disjointValues-6a102d7: disjointValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph.go
x-reqmd.source-line: 222
x-reqmd.symbol-kind: function
trace: []
```

disjointValues projects the configured disjoint-check attribute values of one
requirement. Absent attributes are not stored: an absent value means
"applies to all" and is exempt from the check.

## internal/graph/query.go
### CODE-graph-CoverageState-3b3ae34: CoverageState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: type
trace: []
```

CoverageState is the dense one-byte form of a requirement's coverage
conclusion, i.e. the Coverage* string of NodeCoverage.State.

#### CODE-graph-String-5cec4ff: String
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: method
trace: []
```

String returns the Coverage* spelling the rest of the code speaks.

### CODE-graph-CovCovered-353d273: CovCovered
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 24
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-CovMissing-2a395a9: CovMissing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 24
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-CovNotRequired-08887b5: CovNotRequired
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 24
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-CovUnresolved-4d35da4: CovUnresolved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 24
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-coverageCode-8dfb83a: coverageCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 45
x-reqmd.symbol-kind: function
trace: []
```

coverageCode maps a NodeCoverage.State onto its dense form.

### CODE-graph-VerificationState-f6952bb: VerificationState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: type
trace: []
```

VerificationState is the dense one-byte form of a requirement's rolled-up
verification outcome. VerdictNone means "no verdict", which is also the
answer for every node when the graph holds no result nodes.

#### CODE-graph-String-a8ff6da: String
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: method
trace: []
```

String returns the outcome spelling the report and the HTML export use ("" for
no verdict).

### CODE-graph-VerdictFail-fad320e: VerdictFail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-VerdictInconclusive-d6c888a: VerdictInconclusive
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-VerdictNone-2ad2f84: VerdictNone
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-VerdictPass-34f36bf: VerdictPass
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-VerdictSkipped-3e0cb0e: VerdictSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: const
trace: []
```

### CODE-graph-verificationCode-a9314fb: verificationCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 86
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph-DocSummary-ffae67b: DocSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 107
x-reqmd.symbol-kind: type
trace: []
```

DocSummary is one document's graph-side identity and position: what the
project home and the document pages need without the parsed model.

IgnoreStatus, AdditionalStatusValues, UpstreamSources and SchemaTitle are the
authored document metadata the HTML export renders. They need the retained
model, which the export path always builds; a facts build (`check`) reports
the zero value.

### CODE-graph-CoverageDetail-80a10d2: CoverageDetail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 127
x-reqmd.symbol-kind: type
trace: []
```

CoverageDetail is a requirement's coverage conclusion together with the
draft-inbound count the HTML shows as an explanation of a shortfall, and the
unmet expectations behind a missing or unresolved conclusion.

### CODE-graph-VerificationDetail-edffe27: VerificationDetail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: type
trace: []
```

VerificationDetail is a requirement's verification state plus the rolled-up
outcome, its representative source and the evidence items the HTML lists.

### CODE-graph-EdgeView-81c3dad: EdgeView
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 146
x-reqmd.symbol-kind: type
trace: []
```

EdgeView is one resolved trace link of the CSR adjacency. Ref and the pin
state are the authored ones, so a caller can show link health without
re-parsing; Ref is empty unless the graph kept source-form refs.

### CODE-graph-QueryGraph-4e9dc69: QueryGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 156
x-reqmd.symbol-kind: type
trace: []
```

QueryGraph is the read-only surface the HTML exporter and serve consume.

### CODE-graph-queryState-437db1c: queryState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 188
x-reqmd.symbol-kind: type
trace: []
```

queryState is the graph's dense query cache. It hangs off a pointer so a
rebuilt graph and a plain struct copy stay cheap, and so the lazy
fill needs no lock field on Graph itself.

### CODE-graph-newQueryState-55a8350: newQueryState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 199
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph-resetQuery-c91c476: resetQuery
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 202
x-reqmd.symbol-kind: method
trace: []
```

resetQuery drops the dense state after a mutation that can change it.

### CODE-graph-ensureQuery-9b25f37: ensureQuery
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 205
x-reqmd.symbol-kind: method
trace: []
```

ensureQuery fills the dense per-node state on first use and returns it.

### CODE-graph-ensureDocs-622bc4e: ensureDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 214
x-reqmd.symbol-kind: method
trace: []
```

ensureDocs fills the per-document summaries on first use. It is separate from
the node arrays so a project-home query does not pay a node-wide coverage
pass.

### CODE-graph-fillQuery-0d4bc86: fillQuery
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 227
x-reqmd.symbol-kind: method
trace: []
```

fillQuery populates the dense arrays from the one implementation of each
check, so a query and a check can never disagree. It also runs every verdict
roll-up, because those memoize into the graph's unsynchronized caches: doing
them inside the once means a later concurrent query only reads.

### CODE-graph-Prewarm-49a76f9: Prewarm
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 250
x-reqmd.symbol-kind: method
trace: []
```

Prewarm fills the dense query state (and with it the verdict memos) and the
document summaries before any concurrent reader starts. The lazy fills are
internally synchronized; calling this first additionally keeps the fill off
the critical path and makes the intent explicit at the render worker pool.

### CODE-graph-verificationCode-0d85041: verificationCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 257
x-reqmd.symbol-kind: method
trace: []
```

verificationCode is the dense roll-up state of one node: the outcome the
verdict checks roll up for it.

### CODE-graph-docSummaries-f7ee595: docSummaries
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 270
x-reqmd.symbol-kind: method
trace: []
```

docSummaries projects docMeta plus the shared boundary inference into the
per-document summary table.

### CODE-graph-docSchemaTitle-5a83c16: docSchemaTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 300
x-reqmd.symbol-kind: method
trace: []
```

docSchemaTitle is the document's schema title, the fallback page title when
the file carries no h1. It is the compiled schema's `$id`/`title` spelling,
the same value the report shows, so a document that declares only `$id` still
names itself.

### CODE-graph-docStatusAdditions-d6ffce2: docStatusAdditions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 308
x-reqmd.symbol-kind: method
trace: []
```

docStatusAdditions is a document's declared extra status values, or nil.

### CODE-graph-docTitle-af9ea97: docTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 318
x-reqmd.symbol-kind: method
trace: []
```

docTitle returns a document's h1 title. It lives in the retained model, which
the export path always keeps; a facts build (check) has no title and reports
none.

### CODE-graph-buildUpstream-155530c: buildUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 327
x-reqmd.symbol-kind: method
trace: []
```

buildUpstream resolves every document's `x-reqmd.upstream.sources` onto
document indices, once, in declaration order.

### CODE-graph-validNode-869fa47: validNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 348
x-reqmd.symbol-kind: method
trace: []
```

validNode reports whether idx names a node.

### CODE-graph-NodeCount32-535c83b: NodeCount32
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 351
x-reqmd.symbol-kind: method
trace: []
```

NodeCount32 is the dense-space node count.

### CODE-graph-DocCount-57ec8a6: DocCount
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 354
x-reqmd.symbol-kind: method
trace: []
```

DocCount returns the number of discovered documents.

### CODE-graph-LookupID-ec037b0: LookupID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 357
x-reqmd.symbol-kind: method
trace: []
```

LookupID resolves a requirement ID to its node index.

### CODE-graph-IDString-9634787: IDString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 360
x-reqmd.symbol-kind: method
trace: []
```

IDString returns a node's requirement ID.

### CODE-graph-Title-85555bb: Title
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 370
x-reqmd.symbol-kind: method
trace: []
```

Title returns a node's heading title, or "" when the build carries none: a
model build reads the retained node, a facts build its own title table (a
`check` build projects no titles, so it answers "").

### CODE-graph-DocIndex-14ae705: DocIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 381
x-reqmd.symbol-kind: method
trace: []
```

DocIndex returns the document a node belongs to.

### CODE-graph-DocSummary-df58cd9: DocSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 389
x-reqmd.symbol-kind: method
trace: []
```

DocSummary returns one document's summary.

### CODE-graph-DocNodeRange-9d98794: DocNodeRange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 399
x-reqmd.symbol-kind: method
trace: []
```

DocNodeRange returns the document's node slots: they are contiguous and in
document order, because the build appends per document.

### CODE-graph-CoverageState-59b2cee: CoverageState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 407
x-reqmd.symbol-kind: method
trace: []
```

CoverageState is one dense array read.

### CODE-graph-CoverageDetail-68d1ffc: CoverageDetail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 418
x-reqmd.symbol-kind: method
trace: []
```

CoverageDetail adds the draft-inbound count and the unmet expectations to the
coverage state. Only a missing or unresolved conclusion has misses, so the
explanation is recomputed for exactly those nodes instead of being held in a
per-node slice for the whole graph.

### CODE-graph-Synthetic-08eced6: Synthetic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 432
x-reqmd.symbol-kind: method
trace: []
```

Synthetic reports whether a node is evidence (a RESULT: pseudo-requirement
or a synthesized test case) rather than an authored requirement.

### CODE-graph-VerificationState-1fbcc09: VerificationState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 445
x-reqmd.symbol-kind: method
trace: []
```

VerificationState is one dense array read; it is VerdictNone unless the graph
holds result nodes.

### CODE-graph-VerificationDetail-8907805: VerificationDetail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 456
x-reqmd.symbol-kind: method
trace: []
```

VerificationDetail adds the rolled-up outcome, its representative source, the
evidence items and the eligibility gate to the verification state. The
roll-up is the memoized one the verdict checks use, so repeated calls reuse
it.

### CODE-graph-TraceLinks-beb2b09: TraceLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 476
x-reqmd.symbol-kind: method
trace: []
```

TraceLinks returns a requirement's declared trace refs in source order, each
resolved to its target and annotated with the resolved version and the
authored pin. Ref/Resolved answer link health for refs that do not resolve.

### CODE-graph-Outbound-381d683: Outbound
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 505
x-reqmd.symbol-kind: method
trace: []
```

Outbound returns a node's outbound edges (declared trace refs first, then the
heading parent edge) in declaration order.

### CODE-graph-Inbound-013db20: Inbound
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 532
x-reqmd.symbol-kind: method
trace: []
```

Inbound returns the nodes that trace to this one, in document order. The
reverse adjacency carries no edge state; the authored pin and ref belong to
the source's own outbound edge.

### CODE-graph-DocUpstream-e828e52: DocUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 550
x-reqmd.symbol-kind: method
trace: []
```

DocUpstream returns the document indices this document names as upstream
sources, resolved and in declaration order. Unresolvable sources are omitted
(they are already a dangling-upstream finding).

### CODE-graph-InFilter-89fceda: InFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query.go
x-reqmd.source-line: 563
x-reqmd.symbol-kind: method
trace: []
```

InFilter reports whether a node is inside the active --filter view.

## internal/graph/repin.go
### CODE-graph-RepinDelta-c85934f: RepinDelta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin.go
x-reqmd.source-line: 28
x-reqmd.symbol-kind: type
trace: []
```

RepinDelta describes a single version-pin change that the repin
command proposes or applies. One delta corresponds to one
requirement's one trace ref. DeltaKind distinguishes "outdated"
(pin < upstream.version) from "unpinned" (no pin against a
versioned upstream) when promoteUnpinned is true. Predated
findings (pin > upstream.version) are surfaced as DeltaPredated
and never auto-fixed by repin.

### CODE-graph-RepinDeltas-c2e94c2: RepinDeltas
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: method
trace: []
```

