# Package: graph\_test

<!-- reqmd: generated -->

## internal/graph/boundary\_test.go
### CODE-graph\_test-threeLayerChain-4385400: threeLayerChain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: function
trace: []
```

threeLayerChain builds /docs/up ← /docs/mid ← /docs/leaf with one
requirement each and the given upstream source spellings, so boundary
inference can be exercised without depending on how the root path was
spelled when discovery ran.

### CODE-graph\_test-TestBoundaries\_RelativeSourceSpellings-172dde7: TestBoundaries\_RelativeSourceSpellings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: function
trace: []
```

TestBoundaries_RelativeSourceSpellings pins the regression that made every
`upstream.sources` entry dead: the raw source string used to be compared
against the document path, so nothing ever matched and every document was
treated as a leaf. All spellings that name the same directory must produce
the same topology.

### CODE-graph\_test-TestBoundaries\_PathSpellingIndependence-cf8e6c6: TestBoundaries\_PathSpellingIndependence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 67
x-reqmd.symbol-kind: function
trace: []
```

TestBoundaries_PathSpellingIndependence checks that a document path spelled
with "." or a trailing separator, or invoked absolutely, yields the same
topology: the check output must not depend on how the root was typed.

### CODE-graph\_test-threeLayerChainSpelled-069e0fb: threeLayerChainSpelled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: function
trace: []
```

threeLayerChainSpelled is threeLayerChain with the root document's path
spelled by the caller.

### CODE-graph\_test-TestBoundaries\_ParityWithExporter-8f1fc15: TestBoundaries\_ParityWithExporter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 101
x-reqmd.symbol-kind: function
trace: []
```

TestBoundaries_ParityWithExporter locks the single-implementation contract:
the Pass 2 graph checks and the HTML export must classify every document
identically, so a boundary can never mean one thing in the report and
another in the exported page.

### CODE-graph\_test-TestNew\_DuplicateDocumentID-62a4336: TestNew\_DuplicateDocumentID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 130
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

TestNew_DuplicateDocumentID checks that two documents claiming one
document-id is an ERROR: it silently misroutes every `id/REQ` reference.

### CODE-graph\_test-TestNew\_DanglingUpstream-82be6e0: TestNew\_DanglingUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 173
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

TestNew_DanglingUpstream checks that an `upstream.sources` entry naming no
discovered document is reported (a typo silently changes the topology).

### CODE-graph\_test-TestCheckResults\_EveryFindingHasCode-e7ddffa: TestCheckResults\_EveryFindingHasCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-CheckResults-f98967d
```

TestCheckResults_EveryFindingHasCode guards the machine-readable contract:
a finding without a Code cannot be gated on by --strict policies or tooling.

### CODE-graph\_test-TestIDPrefixes\_SameDocumentSharedPrefix-9b9399e: TestIDPrefixes\_SameDocumentSharedPrefix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 242
x-reqmd.symbol-kind: function
trace: []
```

TestIDPrefixes_SameDocumentSharedPrefix verifies a document split over
several .md files may use one prefix without tripping the collision rule,
and that findings stay deterministic across runs.

### CODE-graph\_test-rootDirs-bd4652e: rootDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 265
x-reqmd.symbol-kind: function
trace: []
```

rootDirs and leafDirs read the graph's boundary inference through the
per-document summary the exporter and serve use.

### CODE-graph\_test-leafDirs-aff906e: leafDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 266
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-boundaryDirs-a431f80: boundaryDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 268
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-assertDirs-b30eff0: assertDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 286
x-reqmd.symbol-kind: function
trace: []
```

assertDirs compares a sorted path slice against the expectation.

### CODE-graph\_test-TestCheckResults\_Deterministic-53c0cb1: TestCheckResults\_Deterministic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/boundary_test.go
x-reqmd.source-line: 302
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-CheckResults-f98967d
```

TestCheckResults_Deterministic checks that two runs over the same documents
produce byte-identical findings. Every check group walks Go maps, so without
sorting the reported order (and therefore any golden output a user diffs)
would change from run to run.

## internal/graph/build\_test.go
### CODE-graph\_test-fuzzDocs-662daa8: fuzzDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: function
trace: []
```

fuzzDocs builds the fixture the build-parity tests use: three layers
with cross-document traces, version pins, a coverage expectation, drafts,
suppressions, a parent-child edge and one requirement per interesting check.

### CODE-graph\_test-parityFixtures-35fa749: parityFixtures
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 86
x-reqmd.symbol-kind: function
trace: []
```

parityFixtures are the graph fixtures both constructors must agree on:
fuzzDocs (traces, pins, coverage, drafts, suppressions, parent edges) plus a
duplicate-ID document and an all-checks document.

### CODE-graph\_test-specDocs-1a9ec3e: specDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 108
x-reqmd.symbol-kind: function
trace: []
```

specDocs parses the repository's own spec tree, the largest graph fixture in
the repo. Skipped when the tree is not present (module used standalone).

### CODE-graph\_test-documentsAsFacts-cd64f4f: documentsAsFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 123
x-reqmd.symbol-kind: function
trace: []
```

documentsAsFacts projects parsed documents onto the fact form the streamed
check path produces.

### CODE-graph\_test-TestBuild\_ConstructorParity-ce127b0: TestBuild\_ConstructorParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 134
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-build-702890a
```

TestBuild_ConstructorParity proves the two constructors see the same graph:
New retains the model while NewFromFacts works from streamed facts, and both
must produce the same nodes and the same findings.

### CODE-graph\_test-TestBuild\_Documents-9e80437: TestBuild\_Documents
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 164
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-build-702890a
```

TestBuild_Documents pins what each constructor retains: New keeps the parsed
model, which is where a node's title and prose come from, and NewFromFacts
keeps none of it.

### CODE-graph\_test-TestBuild\_Messages-a7f40a3: TestBuild\_Messages
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 185
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-build-702890a
```

TestBuild_Messages pins the verbatim text of the findings that come out of
graph construction: the same findings from both constructors.

### CODE-graph\_test-sortFindings-3c305b4: sortFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 257
x-reqmd.symbol-kind: function
trace: []
```

sortFindings orders findings by the same key the report uses, so the
assertion does not depend on slot order.

### CODE-graph\_test-lessFinding-3fd67e4: lessFinding
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 265
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-bigDocs-c46e8cf: bigDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 281
x-reqmd.symbol-kind: function
trace: []
```

bigDocs builds a synthetic tree with n requirements, every one of them
carrying a pinned trace ref and a suppression — the two per-node collections
that used to be maps.

### CODE-graph\_test-TestLeanBuild\_NoPerNodeMaps-1162c48: TestLeanBuild\_NoPerNodeMaps
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 311
x-reqmd.symbol-kind: function
trace: []
```

TestLeanBuild_NoPerNodeMaps pins the representation: a node record is a
fixed-size value of integer indices only — no string, slice, map or pointer —
so a million nodes are one dense array with no per-node allocation. The
collections live in graph-level tables, the adjacency in the CSR arrays and
the strings in the ID arena and interner.

### CODE-graph\_test-BenchmarkBuildScan-d231cda: BenchmarkBuildScan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 356
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkBuildScan measures the retained objects and bytes per requirement of
the facts build, which is the graph's whole footprint for `check`.

### CODE-graph\_test-TestNew\_QualifiedRefResolvesByDocumentIDOnly-79d2f84: TestNew\_QualifiedRefResolvesByDocumentIDOnly
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 377
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

TestNew_QualifiedRefResolvesByDocumentIDOnly pins CS-03 (L3-01, L10-04): a
`<prefix>/<ID>` ref names a document-id and nothing else. The dropped
directory fallback compared the prefix to the declaring file's directory, so
one tree reached opposite verdicts depending on how the root argument was
spelled — with root "." the directory was the bare "sys" and the ref
resolved, with an absolute root it was "/spec/sys" and the ref broke.

### CODE-graph\_test-TestNew\_LargeVersionAndPinAreNotTruncated-d376843: TestNew\_LargeVersionAndPinAreNotTruncated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/build_test.go
x-reqmd.source-line: 417
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

TestNew_LargeVersionAndPinAreNotTruncated pins CS-05 (L4-02, L4-03, L10-08):
the authored version and pin are 64-bit. Truncated to int32, an authored
`~3000000000` was reported as -1294967296 (and repin then lowered a predated
pin), while `version: 4294967297` compared equal to pin ~1 and disabled the
check.

## internal/graph/filter\_test.go
### CODE-graph\_test-TestFilterAwareCoverage\_FilteredOutInboundNoFalseFailure-f72457f: TestFilterAwareCoverage\_FilteredOutInboundNoFalseFailure
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: function
trace: []
```

Filter-aware coverage checking (RFC §3.2)
TestFilterAwareCoverage_FilteredOutInboundNoFalseFailure verifies that
a requirement excluded by the filter does not cause a false coverage
failure for a filtered-in requirement. This is the core behavioral
guarantee of RFC §3.2: "A requirement excluded by the filter cannot be
required as, or count as, a coverage provider for another excluded
requirement."

### CODE-graph\_test-TestFilterAwareCoverage\_FilteredInProviderSatisfies-5cc3985: TestFilterAwareCoverage\_FilteredInProviderSatisfies
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 97
x-reqmd.symbol-kind: function
trace: []
```

TestFilterAwareCoverage_FilteredInProviderSatisfies verifies that a
filtered-in inbound requirement properly satisfies coverage.

### CODE-graph\_test-TestFilterAwareCoverage\_DocumentDefault-8fe20cd: TestFilterAwareCoverage\_DocumentDefault
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 140
x-reqmd.symbol-kind: function
trace: []
```

TestFilterAwareCoverage_DocumentDefault verifies filter-aware coverage
interacts with the x-reqmd.requires-trace-from document default: an
inherited expectation behaves like a per-requirement one under --filter.

### CODE-graph\_test-TestFilter\_NoFilter\_ParityWithUnfiltered-a6c1b74: TestFilter\_NoFilter\_ParityWithUnfiltered
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 189
x-reqmd.symbol-kind: function
trace: []
```

TestFilter_NoFilter_ParityWithUnfiltered verifies that an empty filter
set produces identical results to no filter at all.

### CODE-graph\_test-TestDisjointAttribute\_ZeroIntersection\_Errors-0665bca: TestDisjointAttribute\_ZeroIntersection\_Errors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 238
x-reqmd.symbol-kind: function
trace: []
```

Disjoint-attribute check (RFC §3.5)
TestDisjointAttribute_ZeroIntersection_Errors verifies that a trace link
between two requirements with non-overlapping variant arrays produces an
ERROR.

### CODE-graph\_test-TestDisjointAttribute\_PartialOverlap\_NoError-c19a427: TestDisjointAttribute\_PartialOverlap\_NoError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 276
x-reqmd.symbol-kind: function
trace: []
```

TestDisjointAttribute_PartialOverlap_NoError verifies that overlapping
values do not trigger an error.

### CODE-graph\_test-TestDisjointAttribute\_EmptyAttribute\_Exempt-7d2dc7e: TestDisjointAttribute\_EmptyAttribute\_Exempt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 308
x-reqmd.symbol-kind: function
trace: []
```

TestDisjointAttribute_EmptyAttribute_Exempt verifies that a requirement
with an empty/absent variant attribute is exempt (treated as "applies to all").

### CODE-graph\_test-TestDisjointAttribute\_NoAttrsSet\_NoCheck-59286f6: TestDisjointAttribute\_NoAttrsSet\_NoCheck
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 340
x-reqmd.symbol-kind: function
trace: []
```

TestDisjointAttribute_NoAttrsSet_NoCheck verifies that without
SetDisjointAttrs, the check is a no-op.

### CODE-graph\_test-filterByMessage-f8326fc: filterByMessage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 373
x-reqmd.symbol-kind: function
trace: []
```

Test helpers

### CODE-graph\_test-filterByCode-940e9bc: filterByCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 383
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-contains-cf5eec3: contains
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 393
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-containsImpl-3e592f5: containsImpl
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 397
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestFilter\_GatesBuildFindings-09c02fb: TestFilter\_GatesBuildFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/filter_test.go
x-reqmd.source-line: 413
x-reqmd.symbol-kind: function
trace: []
```

TestFilter_GatesBuildFindings pins the count/report invariant for the two
findings the build collects itself. A broken reference and a duplicate ID
belong to the requirement that declares them, so a requirement outside the
--filter view contributes neither: the reporter counts every finding it is
handed, and a counted-but-unrendered finding makes `check` exit 1 on a
report that shows no problem at all. Document-level findings (duplicate
document-id, dangling upstream) belong to no requirement and stay ungated.

## internal/graph/graph\_test.go
### CODE-graph\_test-req-267e4ee: req
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: function
trace: []
```

Helper factories

### CODE-graph\_test-doc-89b07e8: doc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 26
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-nodeCount-0dc9d89: nodeCount
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: function
trace: []
```

nodeCount is the graph's requirement count in its dense (uint32) form.

### CODE-graph\_test-upstreamIDs-fee5ee7: upstreamIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: function
trace: []
```

upstreamIDs returns the requirement IDs a requirement's outbound edges point
at, i.e. the adjacency the dense query surface exposes.

### CODE-graph\_test-downstreamIDs-ba38610: downstreamIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: function
trace: []
```

downstreamIDs returns the requirement IDs that trace to a requirement.

### CODE-graph\_test-docWithXReqmd-56289a9: docWithXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 58
x-reqmd.symbol-kind: function
trace: []
```

docWithXReqmd creates a document with a custom XReqmd configuration.

### CODE-graph\_test-TestNew\_EmptyDocs-3951219: TestNew\_EmptyDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 71
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

1. Empty docs

### CODE-graph\_test-TestNew\_SingleDocNoTraces-25a3ee8: TestNew\_SingleDocNoTraces
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 89
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

Helpers

### CODE-graph\_test-TestNew\_ValidTrace-4ec3872: TestNew\_ValidTrace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 124
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

3. Valid trace — two requirements, one traces to the other

### CODE-graph\_test-TestNew\_DanglingTrace-cc5846e: TestNew\_DanglingTrace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 198
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

4. Dangling trace — one req traces to a non-existent ID

### CODE-graph\_test-TestNew\_CircularTrace-b4c4fb9: TestNew\_CircularTrace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 245
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

5. Circular trace — A→B→C→A

### CODE-graph\_test-TestNew\_OrphanDetection-ca28cfa: TestNew\_OrphanDetection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 283
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

6. Orphan detection — A→B means A has no incoming → orphan

### CODE-graph\_test-TestNew\_LeafBoundarySuppressesUntraced-eeaf8a0: TestNew\_LeafBoundarySuppressesUntraced
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 318
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

7. Orphan suppression via directory boundary (no upstream sources)
TestNew_LeafBoundarySuppressesUntraced closes the gap left when the leaf rule
was added to the check: a requirement at the bottom of the V has no possible
downstream tracer, so generic untraced must stay silent there.

### CODE-graph\_test-TestNew\_RootBoundarySuppressesOrphan-fa26002: TestNew\_RootBoundarySuppressesOrphan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 346
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNew\_NonBoundaryOrphanAndMissing-92dfcdf: TestNew\_NonBoundaryOrphanAndMissing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 394
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

8. Orphan and missing-downstream when NOT in a boundary directory

### CODE-graph\_test-TestNew\_DispositionSuppressesOrphan-b5783e9: TestNew\_DispositionSuppressesOrphan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 453
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

9. Orphan suppression via disposition (no root boundary, but disposition set)

### CODE-graph\_test-TestNew\_DispositionWithoutRationale-887598d: TestNew\_DispositionWithoutRationale
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 495
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

10. Disposition without rationale — deferred/rejected with no rationale

### CODE-graph\_test-TestNew\_NeedsCoverageSatisfied-7fe97b4: TestNew\_NeedsCoverageSatisfied
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 548
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

11. `needs` attribute — explicit coverage expectations

### CODE-graph\_test-TestNew\_NeedsCoverageMissing-0c33538: TestNew\_NeedsCoverageMissing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 598
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNew\_NeedsCoverageUnknownTarget-ae444a3: TestNew\_NeedsCoverageUnknownTarget
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 638
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNew\_NeedsEmptySaysNoCoverageExpected-6cd29a6: TestNew\_NeedsEmptySaysNoCoverageExpected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 666
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNew\_NeedsSuppressesGenericOrphan-6ee3508: TestNew\_NeedsSuppressesGenericOrphan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 691
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestXReqmdDefault\_InheritedAndSatisfied-a0808da: TestXReqmdDefault\_InheritedAndSatisfied
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SYS-FMT-003
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 730
x-reqmd.symbol-kind: function
trace: []
```

x-reqmd.requires-trace-from document default (SYS-FMT-003)

### CODE-graph\_test-TestXReqmdDefault\_InheritedMissingCoverageWarns-7c196f2: TestXReqmdDefault\_InheritedMissingCoverageWarns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 757
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestSuppress\_UsesFindingCode-549642a: TestSuppress\_UsesFindingCode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 788
x-reqmd.symbol-kind: function
trace: []
```

TestSuppress_UsesFindingCode pins that a finding's own machine code is its
suppression name. The coverage check used to compare against the internal
"requires-trace-from-coverage" name, so the documented
`reqmd-suppress: [missing-coverage]` silently did nothing.

### CODE-graph\_test-TestXReqmdDefault\_EmptyDefaultOptsOutDocument-06f714a: TestXReqmdDefault\_EmptyDefaultOptsOutDocument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 878
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestXReqmdDefault\_RequirementEmptyOverridesDefault-98ff597: TestXReqmdDefault\_RequirementEmptyOverridesDefault
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 906
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestXReqmdDefault\_RequirementTokensOverrideDefault-8fa6afb: TestXReqmdDefault\_RequirementTokensOverrideDefault
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 938
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestXReqmdDefault\_LevelTokenResolves-7721197: TestXReqmdDefault\_LevelTokenResolves
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 977
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestXReqmdDefault\_UnknownTokenWarns-59f401b: TestXReqmdDefault\_UnknownTokenWarns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1010
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestXReqmdDefault\_StatusGateAppliesToInheritedDefault-88bf732: TestXReqmdDefault\_StatusGateAppliesToInheritedDefault
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1028
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestNew\_QualifiedTraceByDocumentID-beaad4b: TestNew\_QualifiedTraceByDocumentID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1060
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNeighbors-b80a675: TestNeighbors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1102
x-reqmd.symbol-kind: function
trace: []
```

12. Neighbors — A traces to B and C

### CODE-graph\_test-TestNeighbors\_NonExistent-be45fdd: TestNeighbors\_NonExistent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1155
x-reqmd.symbol-kind: function
trace: []
```

13. Neighbors — non-existent reqID

### CODE-graph\_test-TestNew\_CrossDocTrace-75db6ec: TestNew\_CrossDocTrace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1180
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

14. Cross-document trace resolution

### CODE-graph\_test-TestNew\_MultipleBrokenRefs-4d09bde: TestNew\_MultipleBrokenRefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1230
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

15. Multiple broken refs from same requirement

### CODE-graph\_test-TestNew\_ExternalSuppressesOrphan-edb2f77: TestNew\_ExternalSuppressesOrphan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1266
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

16. External suppresses orphan

### CODE-graph\_test-TestNew\_ChildSuppressesOrphan-6dc8030: TestNew\_ChildSuppressesOrphan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1294
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

17. Child requirement suppresses orphan via IsChild

### CODE-graph\_test-TestNew\_DuplicateIDAcrossDocuments-3378030: TestNew\_DuplicateIDAcrossDocuments
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1325
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

18. Duplicate ID across documents

### CODE-graph\_test-TestNew\_PrefixCollisionIsError-2c9d507: TestNew\_PrefixCollisionIsError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1358
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

19. Prefix collision is WARNING, not ERROR

### CODE-graph\_test-TestNew\_VersionPinCurrent-689a8e7: TestNew\_VersionPinCurrent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1388
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

20. Version-pin checks — current, outdated, predated, no-pin, missing version, external, suppressed

### CODE-graph\_test-TestNew\_VersionPinOutdated-b73f1f6: TestNew\_VersionPinOutdated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1412
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNew\_VersionPinPredated-a7d0045: TestNew\_VersionPinPredated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1453
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNew\_VersionPinDeterministicOrder-d48b40c: TestNew\_VersionPinDeterministicOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1491
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-slicesEqual-8eaea0f: slicesEqual
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1545
x-reqmd.symbol-kind: function
trace: []
```

slicesEqual is a tiny string-slice equality helper for the test above.

### CODE-graph\_test-TestNew\_VersionPinNoPinIsClean-b8c1fdd: TestNew\_VersionPinNoPinIsClean
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1557
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNew\_VersionPinUpstreamNoVersionIsClean-3422b1d: TestNew\_VersionPinUpstreamNoVersionIsClean
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1581
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNew\_VersionPinExternalUpstreamIsClean-31b24f9: TestNew\_VersionPinExternalUpstreamIsClean
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1603
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNew\_VersionPinSuppression-329c1f1: TestNew\_VersionPinSuppression
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1629
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNew\_VersionPinChildWithPin-6a4fc53: TestNew\_VersionPinChildWithPin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1655
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestNew\_VersionPinQualifiedRef-e26aa59: TestNew\_VersionPinQualifiedRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1695
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

### CODE-graph\_test-TestStatus\_DefaultIsApproved-2cdf0f5: TestStatus\_DefaultIsApproved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1744
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-status-92e0b2d
```

Status lifecycle tests
T3: missing status attr → default (approved). A node with no `status`
attr is treated as approved, so it counts as a coverage provider.

### CODE-graph\_test-TestStatus\_DraftDoesNotProvideCoverage-59c4fc5: TestStatus\_DraftDoesNotProvideCoverage
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - STK-001
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1778
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-status-92e0b2d
```

T4: a draft inbound does NOT satisfy coverage. STK-001 needs [system]
but the only system doc is draft → missing-coverage warning.

### CODE-graph\_test-TestStatus\_ApprovedProvidesCoverage-591dffe: TestStatus\_ApprovedProvidesCoverage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1813
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-status-92e0b2d
```

T5: an approved inbound DOES satisfy coverage.

### CODE-graph\_test-TestStatus\_ApprovedIsCaseInsensitive-8c90b6f: TestStatus\_ApprovedIsCaseInsensitive
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1844
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-status-92e0b2d
```

T6: case-insensitive — "APPROVED" still counts as approved.

### CODE-graph\_test-TestStatus\_IgnoreStatusOptsOut-af8b7d5: TestStatus\_IgnoreStatusOptsOut
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1876
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-status-92e0b2d
```

T11: ignore-status: true document → all requirements are coverage
providers regardless of their `status` value (even draft).

### CODE-graph\_test-TestStatus\_MessageMentionsDraftCount-7492021: TestStatus\_MessageMentionsDraftCount
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1909
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-status-92e0b2d
```

T13: updated checkNeedsCoverage message includes "(%d draft downstreams
ignored)" when at least one inbound is filtered by the status gate.

### CODE-graph\_test-TestStatus\_MessageHasNoParentheticalWhenZeroDrafts-f363bab: TestStatus\_MessageHasNoParentheticalWhenZeroDrafts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1953
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-status-92e0b2d
```

T16: when draftCount == 0, message has no parenthetical. This is the
classic case where the need simply has no inbound at all (orphan-ish).

### CODE-graph\_test-TestStatus\_IgnoreAndAdditionsCombination-9d797f0: TestStatus\_IgnoreAndAdditionsCombination
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 1996
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-status-92e0b2d
```

T19: ignore-status + additional-status-values combination. The ignore
flag bypasses the status gate entirely, AND the schema accepts the
extension value.

### CODE-graph\_test-TestStatus\_UnknownValueIsNotApproved-9baa120: TestStatus\_UnknownValueIsNotApproved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 2036
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-status-92e0b2d
```

T7: schema-level reject of capitalized status. Compile fails when
user puts `status: Implemented` in a reqmd block that doesn't match
the new built-in enum. (The validator catches it; we mirror the test
here on the graph side: an uppercase status attr in the data is
treated as a non-coverage provider because it's not "approved".)

### CODE-graph\_test-TestStatus\_AdditionalPropertiesFalseGraphBuilds-f4017b9: TestStatus\_AdditionalPropertiesFalseGraphBuilds
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 2079
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-status-92e0b2d
```

T15 (graph-side counterpart): schemas with `additionalProperties: false`
(e.g. 00-aspice, 01-stakeholder) must still parse and inject the
built-in `status` attribute. The full Validate() path is exercised
against the real spec/ tree by the CLI check command. Here we just
confirm the graph builds without panic on a flat additionalProperties
schema that contains `status` in the resulting attribute set.

### CODE-graph\_test-TestStatus\_FullPipelineAgainstMigratedSpec-edc0f99: TestStatus\_FullPipelineAgainstMigratedSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 2107
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-status-92e0b2d
```

T14: full pipeline against the migrated spec/ tree. The 4 migrated
dirs (01a, 02, 03, 04) plus 00 and 01 must all build a graph
successfully and produce no coverage errors stemming from the status
gate. The graph must reflect the new status values without errors.

### CODE-graph\_test-TestNew\_HeadingParentEdgeIsNotATraceRef-48b0802: TestNew\_HeadingParentEdgeIsNotATraceRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 2159
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

Helpers
TestNew_HeadingParentEdgeIsNotATraceRef pins CS-16 (L3-03): a heading parent
edge is structure, not a reference. Walking it as one produced a circular
ERROR for a tree whose exported trace graph is acyclic, reported
disjoint-attribute ERRORs between a parent and its child, and let mere
nesting satisfy a requires-trace-from expectation.

### CODE-graph\_test-TestNew\_CoverageTokensDedupedAndDraftsScoped-441f003: TestNew\_CoverageTokensDedupedAndDraftsScoped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/graph_test.go
x-reqmd.source-line: 2251
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-New-16672c9
```

TestNew_CoverageTokensDedupedAndDraftsScoped pins CS-16 (L3-06, L4-S3): a
requires-trace-from token spelled twice is one expectation, and the draft
shortfall counts each draft downstream once, only from the documents the
token names. Before, the tokens produced byte-identical findings and the
draft count was a per-node running total across every token.

## internal/graph/query\_test.go
### CODE-graph\_test-queryFixture-4135297: queryFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: function
trace: []
```

queryFixture is the graph every query invariant runs against: a V-model chain
whose top document declares no upstream, a requirement covered only by a
draft inbound (missing coverage with a draft count), a cycle, an unresolved
reference, a version pin, a duplicate ID and a parent-child edge.

### CODE-graph\_test-resultDocs-85f5ea8: resultDocs
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - MID-001
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 67
x-reqmd.symbol-kind: function
trace: []
```

resultDocs appends a synthetic results document that verifies MID-001, so the
dense verification state has a verdict to report.

### CODE-graph\_test-buildFixture-653b2e3: buildFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 80
x-reqmd.symbol-kind: function
trace: []
```

buildFixture builds the graph from docs with every retention option the
exporter path uses.

### CODE-graph\_test-TestQueryGraph\_StatesAreSpecific-8058785: TestQueryGraph\_StatesAreSpecific
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 92
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-QueryGraph-4e9dc69
```

TestQueryGraph_StatesAreSpecific locks the fixture's semantics: every dense
state array is checked against values derived by hand from the fixture, so a
broken fill cannot pass.

### CODE-graph\_test-TestQueryGraph\_Titles-e514a0c: TestQueryGraph\_Titles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 175
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-QueryGraph-4e9dc69
```

TestQueryGraph_Titles pins where a title comes from: a model build reads the
retained node, a facts build its own title table, and both answer the same.

### CODE-graph\_test-TestQueryGraph\_FilterInvalidatesDenseState-11a3be5: TestQueryGraph\_FilterInvalidatesDenseState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 210
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-QueryGraph-4e9dc69
```

TestQueryGraph_FilterInvalidatesDenseState proves the coverage array is
recomputed for the active --filter view instead of going stale.

### CODE-graph\_test-edgeIDs-31c2c23: edgeIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 230
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-docIndex-58a3824: docIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 241
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestQueryGraph\_CoverageDetailMisses-99fcb94: TestQueryGraph\_CoverageDetailMisses
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 255
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-QueryGraph-4e9dc69
```

TestQueryGraph_CoverageDetailMisses locks the unmet-expectation detail the
HTML coverage chip renders: the missing source names, which of them are
unknown, and the draft count.

### CODE-graph\_test-TestQueryGraph\_DocSchemaTitleFallsBackToID-3c3a497: TestQueryGraph\_DocSchemaTitleFallsBackToID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 308
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-QueryGraph-4e9dc69
```

TestQueryGraph_DocSchemaTitleFallsBackToID pins the schema-title fallback on a
document whose schema declares only `$id`: the summary names it, exactly as
the report does, instead of showing nothing.

### CODE-graph\_test-TestQueryGraph\_SyntheticFlag-f860c2c: TestQueryGraph\_SyntheticFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 321
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-QueryGraph-4e9dc69
```

TestQueryGraph_SyntheticFlag pins the authored/evidence split the exporter
uses to decide which nodes may appear as trace links.

### CODE-graph\_test-TestQueryGraph\_DocSummaryMetadata-c4c0360: TestQueryGraph\_DocSummaryMetadata
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 350
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-QueryGraph-4e9dc69
```

TestQueryGraph_DocSummaryMetadata pins the authored document metadata the
HTML export reads (status opt-out, extra status values, upstream sources,
ID prefix and the schema-title fallback).

### CODE-graph\_test-querySnapshot-e99a2d6: querySnapshot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 390
x-reqmd.symbol-kind: function
trace: []
```

querySnapshot is a canonical rendering of every QueryGraph answer, so a
concurrent read can be compared against a serial one.

### CODE-graph\_test-TestQueryGraph\_ConcurrentQueries-b4adee6: TestQueryGraph\_ConcurrentQueries
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/query_test.go
x-reqmd.source-line: 410
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-QueryGraph-4e9dc69
```

TestQueryGraph_ConcurrentQueries runs the whole query surface from several
goroutines at once. Under -race this proves the lazy fill and the verdict
memos are single-fill and read-only afterwards, which is what lets the HTML
export render pages on a worker pool and serve read a live snapshot.

## internal/graph/repin\_test.go
### CODE-graph\_test-reqWithSuppressions-de5b2e2: reqWithSuppressions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace: []
```

reqWithSuppressions builds a Requirement with a non-empty Suppressions
slice — needed for tests that exercise reqmd-suppress handling, because
the synthetic req() factory leaves Suppressions as nil.

### CODE-graph\_test-TestRepinDeltas\_Outdated-ddde2ae: TestRepinDeltas\_Outdated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: outdated pin

### CODE-graph\_test-TestRepinDeltas\_Current-860500f: TestRepinDeltas\_Current
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: current pin → no delta

### CODE-graph\_test-TestRepinDeltas\_Predated-d8fa80d: TestRepinDeltas\_Predated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: predated pin → reported but not auto-fixable

### CODE-graph\_test-TestRepinDeltas\_UnpinnedNoPromote-98e2368: TestRepinDeltas\_UnpinnedNoPromote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 116
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: unpinned ref (no promote) → empty

### CODE-graph\_test-TestRepinDeltas\_UnpinnedPromote-a30bced: TestRepinDeltas\_UnpinnedPromote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 137
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: unpinned ref (promote) → unpinned delta

### CODE-graph\_test-TestRepinDeltas\_ExternalSkipped-6325c87: TestRepinDeltas\_ExternalSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 172
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: external upstream → skipped

### CODE-graph\_test-TestRepinDeltas\_UnversionedSkipped-24d2f96: TestRepinDeltas\_UnversionedSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 193
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: unversioned upstream → skipped

### CODE-graph\_test-TestRepinDeltas\_Suppressed-a3ca150: TestRepinDeltas\_Suppressed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 214
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: suppressed node → skipped

### CODE-graph\_test-TestRepinDeltas\_QualifiedSourceRef-e928c8e: TestRepinDeltas\_QualifiedSourceRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 235
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: qualified ref (doc-id/ID~N) → SourceRef preserves the form

### CODE-graph\_test-TestRepinDeltas\_ResultSkipped-f14a86d: TestRepinDeltas\_ResultSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 260
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: result pseudo-requirement is not a source

### CODE-graph\_test-TestRepinDeltas\_SyntheticSkipped-24f7093: TestRepinDeltas\_SyntheticSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 284
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: any node from a Synthetic document is not a source
(future synthesized test-case nodes must not be rewritten in the report)

### CODE-graph\_test-TestRepinDeltas\_Sorted-ddd1237: TestRepinDeltas\_Sorted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 313
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

RepinDeltas: stable sort by file → reqID → sourceRef

### CODE-graph\_test-TestRepinAndPinCheck\_DistinctPinsOnSameTarget-08069f1: TestRepinAndPinCheck\_DistinctPinsOnSameTarget
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 352
x-reqmd.symbol-kind: function
trace: []
```

Repeated trace targets
A trace list may pin the same target at several pins. Each distinct pin is
its own claim, so every stale one is reported and repinned: comparing only the
last pinned occurrence hid an earlier stale pin from both the check and repin.
An exact repeat of one (target, pin) stays one claim.

### CODE-graph\_test-TestRepinDeltas\_RepeatedUnpinnedRefOneDelta-4cd5404: TestRepinDeltas\_RepeatedUnpinnedRefOneDelta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 410
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-RepinDeltas-c2e94c2
```

An unpinned ref repeated in one trace list is one claim too, so promote
proposes it once.

### CODE-graph\_test-TestRepinAndPinCheck\_RepeatedTargetKeepsStalePin-9b4a446: TestRepinAndPinCheck\_RepeatedTargetKeepsStalePin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/repin_test.go
x-reqmd.source-line: 435
x-reqmd.symbol-kind: function
trace: []
```

A trace list may name the same target twice, once pinned and once not. The
pin is a claim per target, so the stale pin must still be reported and
repinned even when a later unpinned occurrence of the same target follows —
dropping it would silently pass a stale version pin.

## internal/graph/verify\_test.go
### CODE-graph\_test-resultReq-fbde745: resultReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace: []
```

resultReq builds a synthesized verification-result pseudo-requirement
tracing to measureID with the given outcome.

### CODE-graph\_test-measureReq-794b472: measureReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: function
trace: []
```

measureReq builds a verification-measure requirement (an authored req
that a result traces to). By default it has status approved.

### CODE-graph\_test-resultDoc-55a42cb: resultDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-measureDoc-66866b4: measureDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestCheckResults\_NoResults\_NoOutcomeChecks-3a1b22b: TestCheckResults\_NoResults\_NoOutcomeChecks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 55
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-CheckResults-f98967d
```

No result nodes → outcome checks are no-ops

### CODE-graph\_test-TestMissingVerdict\_MeasureWithoutResult-ccad749: TestMissingVerdict\_MeasureWithoutResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 74
x-reqmd.symbol-kind: function
trace: []
```

missing-verdict: approved measure with no result → WARNING

### CODE-graph\_test-TestMissingVerdict\_MeasureWithResult\_NoFinding-c5f09be: TestMissingVerdict\_MeasureWithResult\_NoFinding
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 97
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestMissingVerdict\_DraftMeasureSkipped-20f688f: TestMissingVerdict\_DraftMeasureSkipped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestFailingVerdict\_MeasureFails-04c7e51: TestFailingVerdict\_MeasureFails
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 133
x-reqmd.symbol-kind: function
trace: []
```

failing-verdict: measure with fail result → ERROR

### CODE-graph\_test-TestFailingVerdict\_MeasurePasses\_NoFinding-584ebda: TestFailingVerdict\_MeasurePasses\_NoFinding
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 156
x-reqmd.symbol-kind: function
trace: []
```

### CODE-graph\_test-TestVersionPin\_StaleResultPin-84d772d: TestVersionPin\_StaleResultPin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 176
x-reqmd.symbol-kind: function
trace: []
```

version-pin reuse: stale result pin triggers existing check

### CODE-graph\_test-staleResultReq-ef37d32: staleResultReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: function
trace: []
```

staleResultReq builds a result whose trace carries a ~N pin.

### CODE-graph\_test-bootTimeCase-3f1bc0f: bootTimeCase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 221
x-reqmd.symbol-kind: const
trace: []
```

case-keyed chains (patterns C/D/E): cased results + synthesized TC nodes
bootTimeCase is the case key used by the case-keyed chain fixtures.

### CODE-graph\_test-casedResultReq-41bde99: casedResultReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 224
x-reqmd.symbol-kind: function
trace: []
```

casedResultReq builds a case-keyed result node tracing to the given target.

### CODE-graph\_test-tcNodeReq-237c305: tcNodeReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 237
x-reqmd.symbol-kind: function
trace: []
```

tcNodeReq builds a synthesized test-case node tracing to its verifies refs.

### CODE-graph\_test-TestCaseKeyedResult\_MeasureChecks-2b4ae57: TestCaseKeyedResult\_MeasureChecks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 251
x-reqmd.symbol-kind: function
trace: []
```

A cased result (pattern C) attaches to an authored measure and flows
through the existing checks like any other result.

### CODE-graph\_test-TestSynthChain\_TCToRequirement\_NoBrokenRefs-02b40b6: TestSynthChain\_TCToRequirement\_NoBrokenRefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 282
x-reqmd.symbol-kind: function
trace: []
```

A synthesized test case (patterns D/E) traces to the requirements it
verifies; result → case → requirement edges resolve without broken refs.
The requirement's rolled-up evidence set includes the passing case, so no
missing-verdict fires (this is the roll-up behavior landed in the
evidence-set phase).

### CODE-graph\_test-TestRollup\_MixedEvidenceOneFailingFails-b155496: TestRollup\_MixedEvidenceOneFailingFails
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 328
x-reqmd.symbol-kind: function
trace: []
```

Mixed evidence on one requirement: a direct passing result (A) plus a
failing case on an authored downstream test (C). Any fail → fail.

### CODE-graph\_test-TestRollup\_DraftTCIgnored-87b3c65: TestRollup\_DraftTCIgnored
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 356
x-reqmd.symbol-kind: function
trace: []
```

A draft downstream test case does not contribute evidence; the requirement
stays missing-verdict and the message reports the ignored draft.

### CODE-graph\_test-TestRollup\_FilterExcludesTestsDoc-e6e2079: TestRollup\_FilterExcludesTestsDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 383
x-reqmd.symbol-kind: function
trace: []
```

Under --filter, evidence is computed within the filtered subset: excluding
the tests document leaves the requirement uncovered without a false fail.

### CODE-graph\_test-TestVerdict\_DeferredDispositionSuppresses-7766189: TestVerdict\_DeferredDispositionSuppresses
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 413
x-reqmd.symbol-kind: function
trace: []
```

Deferred/rejected dispositions do not expect verification: neither
missing-verdict nor failing-verdict fires for them.

### CODE-graph\_test-TestMeasureVerdicts\_EvidenceCarriesDescription-c526d97: TestMeasureVerdicts\_EvidenceCarriesDescription
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/graph/verify_test.go
x-reqmd.source-line: 435
x-reqmd.symbol-kind: function
trace:
  - graph/CODE-graph-MeasureVerdicts-ce3940b
```

The evidence items surfaced by MeasureVerdicts carry the synthesized test
case's Markdown description, so exporters can render it inline.

