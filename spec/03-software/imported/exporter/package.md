# Package: exporter

<!-- reqmd: generated -->

## internal/exporter/boundary\_test.go
### IMP-exporter-TestComputeBoundaries\_MixedTopology-c690610: TestComputeBoundaries\_MixedTopology
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/boundary_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace: []
```

The boundary computation lives in internal/model; these cases pin its
topology rules where the HTML export reads them.

### IMP-exporter-TestComputeBoundaries\_ExternalOverridesSources-d8fb15c: TestComputeBoundaries\_ExternalOverridesSources
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/boundary_test.go
x-reqmd.source-line: 58
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestComputeBoundaries\_NilXReqmd-f1e8644: TestComputeBoundaries\_NilXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/boundary_test.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestComputeBoundaries\_EmptySources-eebf857: TestComputeBoundaries\_EmptySources
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/boundary_test.go
x-reqmd.source-line: 84
x-reqmd.symbol-kind: function
trace: []
```

## internal/exporter/browser\_test.go
### IMP-exporter-browserFixture-a979123: browserFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: function
trace: []
```

browserFixture builds a document whose requirements exercise every state:
covered, missing coverage, a failing verdict, and a draft requirement that
the default status filter hides.

### IMP-exporter-exportBrowserFixture-7f72731: exportBrowserFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 63
x-reqmd.symbol-kind: function
trace: []
```

exportBrowserFixture writes the fixture page and returns its path.

### IMP-exporter-browserHarness-8506996: browserHarness
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 82
x-reqmd.symbol-kind: const
trace: []
```

browserHarness drives the exported page and reports results through the
document title, which --dump-dom prints.

### IMP-exporter-deepLinkHarness-092fda4: deepLinkHarness
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 163
x-reqmd.symbol-kind: const
trace: []
```

### IMP-exporter-restoredStateHarness-8e71cdf: restoredStateHarness
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 178
x-reqmd.symbol-kind: const
trace: []
```

### IMP-exporter-findChrome-ba3a8cb: findChrome
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 196
x-reqmd.symbol-kind: function
trace: []
```

findChrome returns the first usable headless-capable browser.

### IMP-exporter-runHeadless-9b7fc94: runHeadless
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: function
trace: []
```

runHeadless loads one exported page through file:// with the given harness
appended and returns the decoded RESULT payload.

### IMP-exporter-stringSet-f736881: stringSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 251
x-reqmd.symbol-kind: function
trace: []
```

stringSet converts a decoded JSON array of strings into a set.

### IMP-exporter-assertNoJSErrors-521bcf3: assertNoJSErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 266
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExportBrowserSmoke-39a9a50: TestHTMLExportBrowserSmoke
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 276
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserSmoke is the end-to-end guard for workflows that only
exist in the client: offline load, filtering, sorting, the on-demand views,
the bounded matrix, and keyboard operation.

### IMP-exporter-TestHTMLExportBrowserDeepLink-0c47a85: TestHTMLExportBrowserDeepLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 336
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserDeepLink verifies a #REQ-ID deep link opens Document
mode and reveals the target.

### IMP-exporter-TestHTMLExportBrowserRestoresURLState-6a90c76: TestHTMLExportBrowserRestoresURLState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 355
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserRestoresURLState verifies a shared URL reproduces the
exact filtered view, including values with commas and colons.

### IMP-exporter-TestHTMLExportBrowserExplicitEmptyFilters-7a5ba17: TestHTMLExportBrowserExplicitEmptyFilters
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 375
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserExplicitEmptyFilters verifies `?f=` keeps the document
default status filter cleared after reload.

### IMP-exporter-TestHTMLExportBrowserOutlineResize-a3bc093: TestHTMLExportBrowserOutlineResize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 392
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserOutlineResize verifies the outline width handle: arrow
keys change the one width variable the grid consumes, and double-click
restores the default.

### IMP-exporter-TestHTMLExportBrowserMobileOutline-e7e2291: TestHTMLExportBrowserMobileOutline
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 441
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserMobileOutline verifies the outline becomes a drawer at
mobile width and the toolbar stops sticking when vertical space is tight.

### IMP-exporter-exportNestedFilterFixture-bf5116a: exportNestedFilterFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 472
x-reqmd.symbol-kind: function
trace: []
```

exportNestedFilterFixture exports a section containing a draft parent
requirement with an approved child, so the default status filter hides the
parent but not the child.

### IMP-exporter-TestHTMLExportBrowserFilteredParentKeepsVisibleChild-072f90e: TestHTMLExportBrowserFilteredParentKeepsVisibleChild
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 506
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserFilteredParentKeepsVisibleChild verifies that hiding a
parent card does not hide its visible children in the outline, and that a
jump reopens a collapsed section folder.

### IMP-exporter-TestHTMLExportBrowserPopoverAndDetail-e6e0e18: TestHTMLExportBrowserPopoverAndDetail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 544
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserPopoverAndDetail covers the two interaction fixes that
only exist in the client: filter menus close like popovers (outside click,
Escape), and an expanded table row shows its detail block already open.

### IMP-exporter-TestHTMLExportBrowserMatrixBound-dc99342: TestHTMLExportBrowserMatrixBound
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 579
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserMatrixBound verifies the full matrix refuses to draw
beyond its cell limit and points the reviewer at the trace neighbourhood.

### IMP-exporter-TestHTMLExportBrowserLinkSemantics-e6d4d20: TestHTMLExportBrowserLinkSemantics
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 651
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserLinkSemantics covers the navigation fixes: external
trace nodes are links, requirement references inside analytical views open
the Document view, and the shortcuts dialog receives focus.

### IMP-exporter-TestHTMLExportBrowserContextJumps-61d6857: TestHTMLExportBrowserContextJumps
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 713
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserContextJumps verifies that jumping from a coverage
queue keeps the reviewer's filters and that the result count names the
reason requirements are hidden.

### IMP-exporter-TestHTMLExportBrowserOutlineSelectsRequirement-9f7b2f3: TestHTMLExportBrowserOutlineSelectsRequirement
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 754
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserOutlineSelectsRequirement verifies the trace explorer is
driven by the outline (the requirement list the reader already has) instead
of a separate picker, and that an outline click keeps filters and state.

### IMP-exporter-TestHTMLExportBrowserSelectionPersistence-4d61dfe: TestHTMLExportBrowserSelectionPersistence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 814
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserSelectionPersistence covers the outline selection rules:
the same requirement stays selected across views, the Trace view is the
selection (not the scroll position), and a Table outline click stays in the
table instead of reopening the reading view.

### IMP-exporter-TestHTMLExportBrowserDocumentJumpScrollsToSelection-24f22f9: TestHTMLExportBrowserDocumentJumpScrollsToSelection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 908
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserDocumentJumpScrollsToSelection verifies that entering the
reading view lands on the selected requirement (not the top of the
document), and that the outline's position highlight agrees with it.

### IMP-exporter-TestHTMLExportBrowserJumpClearsStickyChrome-46305f0: TestHTMLExportBrowserJumpClearsStickyChrome
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 967
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserJumpClearsStickyChrome verifies that a jump (palette,
deep link, or view switch) leaves the requirement heading below the sticky
app bar and toolbar instead of hidden underneath them.

### IMP-exporter-TestHTMLExportBrowserSparseColumnsHidden-4576236: TestHTMLExportBrowserSparseColumnsHidden
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1017
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserSparseColumnsHidden verifies that table columns which
are blank or nearly blank across the rows are dropped (an empty column reads
as a bug) while the column chooser still offers them.

### IMP-exporter-TestHTMLExportModHintIsPlatformCorrect-e618d41: TestHTMLExportModHintIsPlatformCorrect
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1078
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportModHintIsPlatformCorrect verifies the palette shortcut is
spelled for the reader's platform instead of always claiming ⌘K.

### IMP-exporter-TestHTMLExportBrowserPaletteNavigation-b07a5cc: TestHTMLExportBrowserPaletteNavigation
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1124
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserPaletteNavigation covers the command palette with a
requirement query: arrow keys step one row at a time, hover does not fight
the keyboard, typing keeps the focus in the input, and Enter runs the
highlighted row.

### IMP-exporter-TestHTMLExportBrowserPaletteFuzzy-c785d42: TestHTMLExportBrowserPaletteFuzzy
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1195
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserPaletteFuzzy covers abbreviation matching in the
command palette: "sysfm1" must find SYS-001-style IDs whose segments the
query skips part of, and ids are ranked ahead of incidental title hits.

## internal/exporter/csv.go
### IMP-exporter-CSV-4877f3a: CSV
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/csv.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: type
trace: []
```

CSV exports document content as comma-separated values. When verdicts
are set via SetVerdicts, extra columns (Verdict, Verdict Source, Verdict
Cases) are appended per row.

#### IMP-exporter-SetVerdicts-5a7abe8: SetVerdicts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/csv.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: method
trace: []
```

SetVerdicts stores verification verdicts for CSV export. When non-nil,
extra columns (Verdict, Verdict Source, Verdict Cases) are appended to
the output.

#### IMP-exporter-Export-e9edde0: Export
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/csv.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: method
trace: []
```

## internal/exporter/docchain.go
### IMP-exporter-RenderContext-58b5069: RenderContext
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: type
trace: []
```

RenderContext holds precomputed document chain and link resolution data
for cross-document HTML traceability. It is shared by the export and serve commands.

#### IMP-exporter-BuildChainGraph-f460196: BuildChainGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 122
x-reqmd.symbol-kind: method
trace: []
```

BuildChainGraph constructs the tiered document trace graph for the given doc.

Upstream tiers (negative levels) are computed by BFS outward from the current
doc following upstream.sources references. Docs at the same shortest
distance are grouped into a single horizontal tier so parallel branches at
the same level render side-by-side. External docs (x-reqmd.external: true)
are flagged so the renderer can mark them.

Downstream tiers are computed symmetrically by BFS following inverted
references (docs whose upstream.sources point at the current doc, or any
other already-reached downstream doc).

Self-references and visited nodes are tracked globally to terminate cycles.

### IMP-exporter-docLinkInfo-538ca38: docLinkInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: type
trace: []
```

### IMP-exporter-absDocInfo-50f98bc: absDocInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: type
trace: []
```

### IMP-exporter-NewRenderContext-cf49397: NewRenderContext
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: function
trace: []
```

NewRenderContext precomputes the cross-document chain data. Page names come
from OutputPaths, so the chain and the written files always agree about
collision-triggered disambiguation.

### IMP-exporter-ChainCard-7c51781: ChainCard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: type
trace: []
```

ChainCard represents a single document in the chain graph visualization.

### IMP-exporter-ChainTier-41d8237: ChainTier
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 90
x-reqmd.symbol-kind: type
trace: []
```

ChainTier is a horizontal row of docs at the same trace distance.

### IMP-exporter-DocChainGraph-229e95f: DocChainGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 98
x-reqmd.symbol-kind: type
trace: []
```

DocChainGraph is the full tiered document graph for a single current doc.
It is the source of truth for the Confluence-Flow visualization.

#### IMP-exporter-HasContent-031093e: HasContent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: method
trace: []
```

HasContent reports whether the graph has any tier that should be rendered.

### IMP-exporter-upstreamTierLabel-257c99f: upstreamTierLabel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 235
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-downstreamTierLabel-46dba48: downstreamTierLabel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 239
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-tierLabel-1fa0b78: tierLabel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 245
x-reqmd.symbol-kind: function
trace: []
```

tierLabel formats a chain tier header: the bare noun at one level of
distance, otherwise "<noun> · N levels <direction>".

### IMP-exporter-eachChainCard-9f44252: eachChainCard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 255
x-reqmd.symbol-kind: function
trace: []
```

eachChainCard calls fn for every card in the graph's upstream and
downstream tiers (never the current card). Shared by the three card
path-rewriting functions below.

### IMP-exporter-ResolveChainOutputs-b4bf6ab: ResolveChainOutputs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 275
x-reqmd.symbol-kind: function
trace: []
```

ResolveChainOutputs replaces every non-current card's Path — which the
render context seeds with the flat output file name (e.g.
"01-stakeholder-requirements.html") — with the real output path for that
document, as reported by outPath(dirName). Callers know where each page
is actually written (flat into an output dir, or into each document's own
dir), so they supply the mapping. Relative card paths are then produced
by RelativizeChainGraph.

### IMP-exporter-RelativizeChainGraph-fd140dc: RelativizeChainGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 291
x-reqmd.symbol-kind: function
trace: []
```

RelativizeChainGraph rewrites every non-current card's Path to be
relative to baseDir. This is a free function (not a method) so callers
in other packages can use it without exposing the unexported fields
of DocChainGraph.

### IMP-exporter-BasenameChainGraph-c3014af: BasenameChainGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 305
x-reqmd.symbol-kind: function
trace: []
```

BasenameChainGraph collapses every non-current card's Path to its
basename. Useful when all HTML files are served at a single URL root
(the dev server).

## internal/exporter/docchain\_test.go
### IMP-exporter-makeDoc-967426e: makeDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace: []
```

makeDoc constructs a minimal model.Document with the given path, title and
optional x-reqmd block. Requirements are empty (the chain graph doesn't need
any) and schema is the bare map containing the title.

### IMP-exporter-makeXReqmd-f261749: makeXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: function
trace: []
```

makeXReqmd is a tiny constructor for XReqmd pointer values.

### IMP-exporter-TestBuildChainGraphSimpleLinear-fdb374a: TestBuildChainGraphSimpleLinear
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestBuildChainGraphParallelBranches-fec9442: TestBuildChainGraphParallelBranches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestBuildChainGraphExternalFlag-b8a454c: TestBuildChainGraphExternalFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 93
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestBuildChainGraphCycle-0f31159: TestBuildChainGraphCycle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 112
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestBuildChainGraphDeeperLevels-ca5d1c3: TestBuildChainGraphDeeperLevels
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 134
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestBuildChainGraphNoUpstream-8342a2f: TestBuildChainGraphNoUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 165
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestResolveAndRelativizeChainOutputs-012d207: TestResolveAndRelativizeChainOutputs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 181
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestBuildChainGraphAbsoluteSource-efb3731: TestBuildChainGraphAbsoluteSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 218
x-reqmd.symbol-kind: function
trace: []
```

TestBuildChainGraphAbsoluteSource pins that an absolute upstream source names
the document directory directly: the chain then agrees with the boundary view
(model.ComputeDocBoundaries) instead of nesting the path under the declaring
document.

## internal/exporter/exporter\_test.go
### IMP-exporter-schemaWithTitle-be55a35: schemaWithTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestCSVExport-2cda038: TestCSVExport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestCSVExportSpecialTypes-8b79af8: TestCSVExportSpecialTypes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 87
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExportDocChain-b22f386: TestHTMLExportDocChain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 136
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExportDocChainExternal-6ed6705: TestHTMLExportDocChainExternal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 248
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExportDocChainDeep-aebe84c: TestHTMLExportDocChainDeep
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 299
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExportDocChainCrowded-470a28a: TestHTMLExportDocChainCrowded
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 362
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExportNoDocLinks-dbc8d25: TestHTMLExportNoDocLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 400
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestCSVExportItems-db45cdc: TestCSVExportItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 427
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestCSVExportVerdicts-e321c76: TestCSVExportVerdicts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 460
x-reqmd.symbol-kind: function
trace: []
```

## internal/exporter/html.go
### IMP-exporter-staticFS-5a7bdab: staticFS
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 28
x-reqmd.symbol-kind: var
trace: []
```

go:embed static

### IMP-exporter-mustReadStatic-35352d1: mustReadStatic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-VerdictInfo-3d839d7: VerdictInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: type
trace: []
```

VerdictInfo carries the rolled-up verification verdict for a single
measure: the outcome, a representative source file, the case keys that
contributed (for CSV), and the full evidence list (for HTML).

### IMP-exporter-schemaTitle-9cb6a59: schemaTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: function
trace: []
```

schemaTitle safely extracts the title field from a document's parsed
schema. Returns "" when Schema is nil, not a map, or has no string title.

### IMP-exporter-docTitle-4498ba2: docTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace: []
```

docTitle returns the title used for rendering a document page or card:
the parsed file h1 (document title), falling back to the schema title.

### IMP-exporter-faviconSVG-fbc5520: faviconSVG
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 80
x-reqmd.symbol-kind: const
trace: []
```

faviconSVG is the site's brand mark inlined as a data URI, so an exported
page carries an icon without a second file or a network request. The CSS
media query keeps it legible on dark tab bars.

### IMP-exporter-favicon-31df4ba: favicon
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 83
x-reqmd.symbol-kind: var
trace: []
```

favicon is the data URI written into every exported page's <head>.

### IMP-exporter-mermaidCDN-02784fc: mermaidCDN
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 90
x-reqmd.symbol-kind: const
trace: []
```

mermaidCDN is the pinned Mermaid UMD runtime that a page containing a diagram
loads, and the only external request an exported page ever makes (SW-EXP-004).
The UMD build is used, not the ESM module: ES modules are blocked by CORS on
file://, and an exported tree must open offline. Keep the version in step
with the documentation site's pin.

### IMP-exporter-bodyParser-cc1ffb9: bodyParser
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: var
trace: []
```

bodyParser and bodyRenderer convert stored body Markdown to HTML. goldmark v2
separates parsing from rendering, so each document body is parsed once and
rendered with the presentation extensions: GitHub alerts, emoji shortcodes,
chroma highlighting, and client-side Mermaid diagrams.

### IMP-exporter-bodyRenderer-d0402f5: bodyRenderer
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: var
trace: []
```

### IMP-exporter-mermaidInitThemed-86e4c20: mermaidInitThemed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 128
x-reqmd.symbol-kind: const
trace: []
```

goldmark-diagram emits a fixed mermaid.initialize call with no theme, so a
diagram would always render in Mermaid's light palette. It also appends the
runtime script to every rendered body that holds a diagram, so a page with
several diagrams would load the pinned runtime once per diagram.

renderMarkdown therefore strips the emitted runtime block and the page
emits it once, themed, when the document contains a diagram. The coupling to
the upstream strings is deliberate: if they stop matching, every diagram
loads its own runtime again in the light palette, which is what
TestHTMLExportMermaidDiagram guards against.

### IMP-exporter-mermaidInitUpstream-40da68e: mermaidInitUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 128
x-reqmd.symbol-kind: const
trace: []
```

goldmark-diagram emits a fixed mermaid.initialize call with no theme, so a
diagram would always render in Mermaid's light palette. It also appends the
runtime script to every rendered body that holds a diagram, so a page with
several diagrams would load the pinned runtime once per diagram.

renderMarkdown therefore strips the emitted runtime block and the page
emits it once, themed, when the document contains a diagram. The coupling to
the upstream strings is deliberate: if they stop matching, every diagram
loads its own runtime again in the light palette, which is what
TestHTMLExportMermaidDiagram guards against.

### IMP-exporter-mermaidRuntimeOnce-a0a50a6: mermaidRuntimeOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 128
x-reqmd.symbol-kind: const
trace: []
```

goldmark-diagram emits a fixed mermaid.initialize call with no theme, so a
diagram would always render in Mermaid's light palette. It also appends the
runtime script to every rendered body that holds a diagram, so a page with
several diagrams would load the pinned runtime once per diagram.

renderMarkdown therefore strips the emitted runtime block and the page
emits it once, themed, when the document contains a diagram. The coupling to
the upstream strings is deliberate: if they stop matching, every diagram
loads its own runtime again in the light palette, which is what
TestHTMLExportMermaidDiagram guards against.

### IMP-exporter-mermaidRuntimeUpstream-e9195a6: mermaidRuntimeUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 128
x-reqmd.symbol-kind: const
trace: []
```

goldmark-diagram emits a fixed mermaid.initialize call with no theme, so a
diagram would always render in Mermaid's light palette. It also appends the
runtime script to every rendered body that holds a diagram, so a page with
several diagrams would load the pinned runtime once per diagram.

renderMarkdown therefore strips the emitted runtime block and the page
emits it once, themed, when the document contains a diagram. The coupling to
the upstream strings is deliberate: if they stop matching, every diagram
loads its own runtime again in the light palette, which is what
TestHTMLExportMermaidDiagram guards against.

### IMP-exporter-renderMarkdown-c4860fb: renderMarkdown
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 142
x-reqmd.symbol-kind: function
trace: []
```

renderMarkdown renders markdown content to safe HTML and reports through
diagram whether it emitted a real Mermaid diagram: the only thing that makes
a page load the pinned runtime (SW-EXP-004). The test is the node the client
renderer draws, a fenced code block whose language is mermaid, so a
```mermaid fence quoted in inline code or nested inside another example is no
diagram and pulls in no external request.

### IMP-exporter-hasMermaidFence-684e246: hasMermaidFence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 161
x-reqmd.symbol-kind: function
trace: []
```

hasMermaidFence reports whether the parse tree holds a fenced code block the
Mermaid client renderer draws. It reads the parsed nodes, never the raw body
text: the same language lookup the renderer does, on the same node kind.

### IMP-exporter-pageBufferSize-7c8ec5e: pageBufferSize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 176
x-reqmd.symbol-kind: const
trace: []
```

pageBufferSize is the buffered-writer size for one exported page.

### IMP-exporter-renderModelJSON-0b90809: renderModelJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 179
x-reqmd.symbol-kind: function
trace: []
```

renderModelJSON writes the shared view model the client renders from.

### IMP-exporter-renderScript-f1c838d: renderScript
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 184
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-formatAttrLabel-8be58cc: formatAttrLabel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 192
x-reqmd.symbol-kind: function
trace: []
```

formatAttrLabel converts a snake_case or kebab-case attribute name to
a human-readable title-case label (e.g. "disposition-reason" → "Disposition Reason").

### IMP-exporter-formatAttrHTML-1cde9fb: formatAttrHTML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 205
x-reqmd.symbol-kind: function
trace: []
```

formatAttrHTML renders an attribute value as rich HTML for the card grid.
Arrays become inline pill tags. Nested maps become a compact <pre> JSON block.
All output is already HTML-escaped where needed by the caller.

### IMP-exporter-attrPillsHTML-5f89fa2: attrPillsHTML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 234
x-reqmd.symbol-kind: function
trace: []
```

attrPillsHTML renders an array attribute value as inline pill tags.

### IMP-exporter-renderChainGraph-ec41759: renderChainGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 258
x-reqmd.symbol-kind: function
trace: []
```

renderChainGraph writes the Document Stack chain as HTML to b.
The output is pure HTML/CSS — no JavaScript.

### IMP-exporter-renderChainZone-347b221: renderChainZone
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 280
x-reqmd.symbol-kind: function
trace: []
```

renderChainZone writes one horizontal zone (upstream or downstream)
with its header and stacked tiers.

### IMP-exporter-renderChainSeparator-dfd1416: renderChainSeparator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 298
x-reqmd.symbol-kind: function
trace: []
```

renderChainSeparator writes the chevron rule between chain zones.

### IMP-exporter-renderChainCard-92666bd: renderChainCard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 307
x-reqmd.symbol-kind: function
trace: []
```

renderChainCard writes one <a> (or <span> for the current doc) card.

## internal/exporter/html\_test.go
### IMP-exporter-graphFor-42f8551: graphFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace: []
```

graphFor builds the requirement graph the views read their state from.

### IMP-exporter-filteredGraph-590dbb7: filteredGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace: []
```

filteredGraph builds the same graph with an active --filter view holding
exactly keep. A nil keep means unfiltered.

### IMP-exporter-exportPage-753db53: exportPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: function
trace: []
```

exportPage renders one document without a graph and returns the HTML.

### IMP-exporter-exportPageGraph-b07f7c1: exportPageGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 45
x-reqmd.symbol-kind: function
trace: []
```

exportPageGraph renders one document against a graph and returns the HTML.

### IMP-exporter-pageModelOf-5578d77: pageModelOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 55
x-reqmd.symbol-kind: function
trace: []
```

pageModelOf extracts and decodes the embedded page model.

### IMP-exporter-basicDoc-20af48e: basicDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 69
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExport-ea186e5: TestHTMLExport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 95
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExportSectionFolderWrapsChildren-7b2c3da: TestHTMLExportSectionFolderWrapsChildren
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 179
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportSectionFolderWrapsChildren pins the folder contract: a section
with children is a collapsible details block that actually contains them, so
clicking the summary folds the content.

### IMP-exporter-TestHTMLExportRequirementChildrenGrouped-cdfe3af: TestHTMLExportRequirementChildrenGrouped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 210
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportRequirementChildrenGrouped pins that a requirement's children
(methods, sub-requirements, doc sections) sit in one container after it, so
the content frame shows the same hierarchy as the outline.

### IMP-exporter-TestHTMLExportHeaderEyebrow-fadd28b: TestHTMLExportHeaderEyebrow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 248
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportHeaderEyebrow pins the document identity line above the title.

### IMP-exporter-TestHTMLExportOfflineContent-8b4836d: TestHTMLExportOfflineContent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 261
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportOfflineContent is the Phase 0/1 regression guard: primary
content is visible by default, and nothing loads from a CDN.

### IMP-exporter-TestHTMLExportHTMLEscaping-3a09054: TestHTMLExportHTMLEscaping
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 291
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExportModelIsHTMLSafe-a5d99de: TestHTMLExportModelIsHTMLSafe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 322
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportModelIsHTMLSafe pins that author-controlled values in the
embedded JSON cannot break out of the script element.

### IMP-exporter-TestHTMLExportModelOmitsBodies-42a84a0: TestHTMLExportModelOmitsBodies
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 348
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportModelOmitsBodies verifies the duplicate-data fix: the reading
view is the only representation of requirement prose.

### IMP-exporter-TestHTMLExportTraceAttributeNotInGrid-76c925c: TestHTMLExportTraceAttributeNotInGrid
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 365
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExportArrayPillsAndNestedObjects-145c708: TestHTMLExportArrayPillsAndNestedObjects
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 378
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExportItems-820ff8f: TestHTMLExportItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 419
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestHTMLExport\_UndeclaredAttributeRendered-7cd4750: TestHTMLExport\_UndeclaredAttributeRendered
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 467
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExport_UndeclaredAttributeRendered verifies undeclared attributes
still render (flagged) and feed the filter menu.

### IMP-exporter-TestHTMLExportTraceLinkState-864d49b: TestHTMLExportTraceLinkState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 506
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportTraceLinkState checks pins, versions, and link health in the
shared model and the server-rendered links.

### IMP-exporter-TestHTMLExportDownstreamLinkDirection-1c8effe: TestHTMLExportDownstreamLinkDirection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 563
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportDownstreamLinkDirection pins that a requirement's inbound
links appear as Down (who traces to it), never as Up.

### IMP-exporter-TestMatrixTooltipDirection-ff8c0eb: TestMatrixTooltipDirection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 604
x-reqmd.symbol-kind: function
trace: []
```

TestMatrixTooltipDirection pins the client's direction-specific matrix
tooltip, the regression from the old downstream matrix.

### IMP-exporter-TestHTMLExportCoverageStates-20de61d: TestHTMLExportCoverageStates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 617
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportCoverageStates checks that coverage comes from graph
semantics, not link presence: a draft downstream does not cover.

### IMP-exporter-TestHTMLExportNoVerdictIsFirstClass-5de0635: TestHTMLExportNoVerdictIsFirstClass
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 652
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportNoVerdictIsFirstClass verifies unverified eligible measures
show a no-verdict chip and are marked eligible in the model, so the client
denominator includes them.

### IMP-exporter-TestHTMLExportEvidenceList-248536c: TestHTMLExportEvidenceList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 694
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportEvidenceList keeps the rolled-up evidence rendering.

### IMP-exporter-TestHTMLExportLargeDocumentBound-184d97b: TestHTMLExportLargeDocumentBound
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 725
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportLargeDocumentBound guards against quadratic hidden markup:
a large document's output grows linearly and emits no matrix/table DOM.

### IMP-exporter-TestProjectIndex-5f32171: TestProjectIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 767
x-reqmd.symbol-kind: function
trace: []
```

TestProjectIndex checks the project home page content and queues.

### IMP-exporter-TestHTMLExportMermaidDiagram-1448465: TestHTMLExportMermaidDiagram
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 817
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportMermaidDiagram covers diagram rendering: the fence becomes a
client-rendered container carrying the pinned runtime, and a page without a
diagram stays free of that external request. It also pins the theme handoff:
goldmark-diagram's hard-coded light-only initialise call must be rewritten to
pick the palette from the `dark` class, and app.js re-renders on toggle. The
client bundle carries the click-to-enlarge wiring, which clones the rendered
svg into an overlay instead of re-rendering or moving it.

### IMP-exporter-TestHTMLExportAlert-1fcb599: TestHTMLExportAlert
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 859
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportAlert covers the extension that replaced fenced divs: a GitHub
alert block in a body renders as a styled callout with its kind-specific
class, not as a plain blockquote.

### IMP-exporter-TestHTMLExportMermaidNoFalsePositive-62244b5: TestHTMLExportMermaidNoFalsePositive
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 882
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportMermaidNoFalsePositive pins SW-EXP-004 for the cases where the
body text mentions a mermaid fence but renders no diagram: the runtime is
loaded for a fenced mermaid block the renderer draws, never for text that
only spells the fence out (an inline code span, or a fence nested inside
another example).

### IMP-exporter-TestHTMLExportMermaidFenceForms-15446b0: TestHTMLExportMermaidFenceForms
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 900
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportMermaidFenceForms pins that every fence form the renderer draws
a diagram for still loads the runtime: a tilde fence, a longer fence, and an
info string with a leading space.

### IMP-exporter-TestRenderDocPageIndexHref-ede4224: TestRenderDocPageIndexHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 919
x-reqmd.symbol-kind: function
trace: []
```

TestRenderDocPageIndexHref pins the app-bar brand link. The default
per-document-directory layout writes the page one level below the project
home, so the page has to carry the caller's relative href; without one the
renderer keeps the sibling literal that serve and export -o rely on.

### IMP-exporter-TestHTMLExportFilteredTraceTargets-96fd547: TestHTMLExportFilteredTraceTargets
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 945
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportFilteredTraceTargets pins L5-03: a trace target that resolved
in the full tree but sits outside the --filter view has no anchor on any
exported page. It must render as a non-clickable "excluded by filter" span
and keep Resolved true, so neither the coverage view nor the client counts it
as a broken reference, while a genuinely unresolved ref stays link--broken.

### IMP-exporter-TestProjectIndexFilterScope-d0edc39: TestProjectIndexFilterScope
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1025
x-reqmd.symbol-kind: function
trace: []
```

TestProjectIndexFilterScope pins that the project home describes the exported
view: a filtered-out requirement gets no queue row, no search entry and no
catalog count, so nothing on the home page links to an anchor the filtered
export never writes.

## internal/exporter/json.go
### IMP-exporter-JSON-210eb34: JSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 24
x-reqmd.symbol-kind: type
trace: []
```

JSON exports the parsed tree as NDJSON tables. Verdicts set via
SetVerdicts are emitted by ExportResults; the graph passed to the
Export* methods is the single source of truth for trace edges,
verdicts, and findings.

#### IMP-exporter-SetVerdicts-7642e8a: SetVerdicts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: method
trace: []
```

SetVerdicts stores verification verdicts for JSON export, mirroring CSV.

#### IMP-exporter-ExportRequirements-0cdaae2: ExportRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: method
trace:
  - SW-EXP-003
```

reqmd:trace SW-EXP-003
ExportRequirements writes one NDJSON row per requirement across all authored
documents. Sections are structure, not facts, so they are not rows: their
titles reach the fact table as the `section_path` column on the requirements
beneath them. Synthetic documents (verification results and test cases) are
skipped: the requirement table is authored truth.

Rows are encoded per document as they are built: document order is already
deterministic and the ordinal column preserves it, so no sort is needed.

ordinals maps every requirement ID to its 1-based position in the
unfiltered document order, so a --filtered export keeps the authored
numbering instead of renumbering the surviving rows.

#### IMP-exporter-ExportTraces-87ecca4: ExportTraces
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 150
x-reqmd.symbol-kind: method
trace: []
```

ExportTraces writes one NDJSON row per declared trace reference, read
from the raw `trace` attribute values and resolved against the graph.
Both are needed: the attribute carries the declared intent (including
dangling refs), the graph carries resolution. Rows are encoded per
document as they are built, in document order.

#### IMP-exporter-ExportResults-d7ba418: ExportResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 219
x-reqmd.symbol-kind: method
trace: []
```

ExportResults writes one NDJSON row per measure with a non-empty
evidence set. Verdicts come from the graph's strict roll-up over a
measure's own results and its approved downstream test cases, so the
value matches what HTML badges and CSV columns show. Rows are encoded in
document order, which is where the verdicts come from.

The table is scoped to the graph's --filter view: a verdict for a measure
the export excluded would join to no requirements row.

#### IMP-exporter-ExportFindings-1e3ee58: ExportFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 267
x-reqmd.symbol-kind: method
trace: []
```

ExportFindings writes one NDJSON row per graph check finding (the same
results the text and JSON reporters print), encoded in the deterministic
order the graph produces them.

### IMP-exporter-promotedAttrs-6e2ebea: promotedAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: var
trace: []
```

promotedAttrs maps a built-in requirement attribute to the top-level
NDJSON key it is promoted to, so warehouse SQL can read it directly
instead of digging into the attrs envelope.

### IMP-exporter-jsonRequirement-5e44e8f: jsonRequirement
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: type
trace: []
```

jsonRequirement is one row of requirements.ndjson. Built-in attributes
are promoted to top-level keys; the remaining declared attributes stay
in Attrs so nothing is lost.

Every fixed key is present in every row so warehouse schema inference —
DuckDB, Spark, Snowflake's infer_schema — sees the full column set
regardless of which row it samples. String fields are "" when unset;
collections, pin, version, and Attrs are null when unset.

### IMP-exporter-jsonTrace-7a728a5: jsonTrace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: type
trace: []
```

jsonTrace is one row of traces.ndjson: one declared trace reference.
To is the target requirement ID and never carries a `doc-id/` qualifier:
DocID holds the qualifier on its own, and Ref always holds the raw form
as written. Resolved is false for a dangling reference; such a ref also
appears in findings.ndjson, so consumers can count or filter it themselves.

### IMP-exporter-jsonCase-0ceebc8: jsonCase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 195
x-reqmd.symbol-kind: type
trace: []
```

jsonCase is one contributing verification result in a measure's
evidence set.

### IMP-exporter-jsonResult-21d5a0d: jsonResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: type
trace: []
```

jsonResult is one row of results.ndjson: one rolled-up measure verdict.

### IMP-exporter-jsonFinding-13fc831: jsonFinding
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 254
x-reqmd.symbol-kind: type
trace: []
```

jsonFinding is one row of findings.ndjson, mirroring the reporter's
CheckResult fields. ERROR and WARNING both appear; consumers filter.

### IMP-exporter-remainingAttrs-dbbe94e: remainingAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 289
x-reqmd.symbol-kind: function
trace: []
```

remainingAttrs returns a copy of attrs without the promoted built-in
keys, so a value never appears both top-level and in the envelope.

### IMP-exporter-jsonVersion-ca75da8: jsonVersion
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 308
x-reqmd.symbol-kind: function
trace: []
```

jsonVersion renders the `version` attribute as a decimal string so the
column has one type regardless of the YAML scalar, or null when absent.

## internal/exporter/json\_test.go
### IMP-exporter-jsonDocs-2b7e0bb: jsonDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: function
trace: []
```

jsonDocs builds a small two-document tree: one upstream with a version,
one downstream that traces to it with a pin and a dangling ref. Enough to
exercise every table.

### IMP-exporter-jsonOrdinals-4072e66: jsonOrdinals
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: function
trace: []
```

jsonOrdinals mirrors the unfiltered ordinal map the CLI builds: every
requirement ID maps to its 1-based position in authored document order.

### IMP-exporter-encodeRows-d3b8475: encodeRows
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestJSONExportRequirements-57bc282: TestJSONExportRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 138
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestJSONExportTraces-5ab6144: TestJSONExportTraces
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 217
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestJSONExportFindings-e5864f8: TestJSONExportFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 281
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestJSONExportOrdinalStableUnderFilter-5d17068: TestJSONExportOrdinalStableUnderFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 324
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestJSONExportDeterministic-4e5c108: TestJSONExportDeterministic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 352
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestJSONExportStableColumns-7e6119c: TestJSONExportStableColumns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 385
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestJSONExportResults-8dd3038: TestJSONExportResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 461
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestJSONExportResults\_ScopedToFilter-e23824e: TestJSONExportResults\_ScopedToFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 511
x-reqmd.symbol-kind: function
trace: []
```

TestJSONExportResults_ScopedToFilter pins the results table to the same
view as the requirement table it joins. A measure the --filter excludes has
no requirements row, so emitting its verdict would give a warehouse join an
orphan row.

### IMP-exporter-TestJSONExportResultsWithoutResults-dde095a: TestJSONExportResultsWithoutResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 537
x-reqmd.symbol-kind: function
trace: []
```

## internal/exporter/model.go
### IMP-exporter-filterSet-116d20c: filterSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: type
trace: []
```

filterSet is the per-attribute sorted unique values collected across
all requirements, used to populate the search toolbar filter menus.

### IMP-exporter-traceLink-902a08b: traceLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: type
trace: []
```

traceLink is one trace link as the views present it: the graph's authored
ref and pin health, the target's title, and its cross-document href. Href is
empty for a same-page target, which the client and the card address by
fragment; an unresolved link carries the authored Ref only. FilteredOut marks
a link whose target resolved in the full tree but is outside the exported
view: it is not broken, so Resolved stays true, but it has no href because no
exported page carries its anchor.

#### IMP-exporter-href-13b9bd2: href
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 38
x-reqmd.symbol-kind: method
trace: []
```

href is the href the link renders with: the cross-document target, or the
same-page fragment when the target sits on this page.

### IMP-exporter-pageNode-1d781d9: pageNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 51
x-reqmd.symbol-kind: type
trace: []
```

pageNode is one content node in the shared view model. Body and rationale
are deliberately absent: the server-rendered Document view is their single
representation and analytical views read them from the DOM.

### IMP-exporter-pageDocMeta-f12c074: pageDocMeta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 68
x-reqmd.symbol-kind: type
trace: []
```

pageDocMeta carries the document facts the client toolbar and views show.

### IMP-exporter-pageQueue-8ec7a1c: pageQueue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: type
trace: []
```

pageQueue is one actionable exception queue the document view renders. The
client groups the filtered requirements by membership; the membership, the
note wording, and the explanation all come from projectQueueSpecs.

### IMP-exporter-pageModel-86c2446: pageModel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 89
x-reqmd.symbol-kind: type
trace: []
```

pageModel is the single view model for one exported document page. Every
analytical view, count, aggregate, and outline is derived from it, and the
filters are the only filtering input.

### IMP-exporter-coverageLabels-780347f: coverageLabels
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: var
trace: []
```

coverageLabels is the chip text for every coverage state, so the client does
not keep its own copy of the vocabulary.

### IMP-exporter-renderData-77ae77e: renderData
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 112
x-reqmd.symbol-kind: type
trace: []
```

renderData is the single O(n) intermediate produced by buildRenderData: it
powers the server-rendered TOC, the filter menus, and the view model.

### IMP-exporter-buildRenderData-e6e8856: buildRenderData
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 127
x-reqmd.symbol-kind: function
trace: []
```

buildRenderData runs a single O(n) pass over the document content tree to
produce the per-document data the rendering helpers need: the filter set,
the per-status breakdown, and the stable DOM anchors.

Every node gets a stable anchor: requirements anchor on their ID,
containers and info items on a generated "info-N" anchor (N = document
order sequence). The same anchors are used by the TOC and by the rendered
DOM so scroll-spy stays consistent.

### IMP-exporter-buildPageModel-c285b4e: buildPageModel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 184
x-reqmd.symbol-kind: function
trace: []
```

buildPageModel turns the document tree and the graph's query surface into the
shared view model. resolveLink maps a requirement ID to a cross-document
href; a nil resolver yields same-page fragments. propOrder is the schema
property order used to order the table's attribute columns.

### IMP-exporter-sectionSlug-a859f7e: sectionSlug
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 201
x-reqmd.symbol-kind: function
trace: []
```

sectionSlug turns a section title into a stable DOM anchor: lowercase ASCII
letters and digits, runs of anything else collapsed to a single hyphen. An
untitled section (the document preamble) becomes "sec-preamble".

### IMP-exporter-pageMeta-17405bc: pageMeta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 230
x-reqmd.symbol-kind: function
trace: []
```

pageMeta fills the document-level model fields.

### IMP-exporter-modelHref-9521b8a: modelHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 256
x-reqmd.symbol-kind: function
trace: []
```

modelHref resolves cross-document links for the model, falling back to an
empty href (the client uses the same-page anchor).

### IMP-exporter-pageNodeFor-04547bc: pageNodeFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 267
x-reqmd.symbol-kind: function
trace: []
```

pageNodeFor converts one content node, attaching graph-derived state for
requirement nodes.

### IMP-exporter-pageQueues-9d40a9d: pageQueues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 302
x-reqmd.symbol-kind: function
trace: []
```

pageQueues projects the project-home queue specs into the document view
model, so the client renders the same titles, explanations, and filters.

### IMP-exporter-attributeColumns-0320a2d: attributeColumns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 319
x-reqmd.symbol-kind: function
trace: []
```

attributeColumns returns every attribute present on at least one
requirement, in schema property order followed by undeclared extras A→Z.
`trace` and `status` are excluded: both have dedicated presentation
(trace link columns and the status chip/column).

### IMP-exporter-attrsForModel-78c252a: attrsForModel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 353
x-reqmd.symbol-kind: function
trace: []
```

attrsForModel copies a requirement's attributes for the client model,
dropping `trace` (represented by the Up links).

### IMP-exporter-nodeFacts-0ffa10d: nodeFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 370
x-reqmd.symbol-kind: type
trace: []
```

nodeFacts is what one requirement reads from the graph for its card and its
model row: the coverage conclusion, the verification roll-up, and the trace
links. It is a read of the query surface, not a cached analysis.

### IMP-exporter-factsAt-4a7d224: factsAt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 379
x-reqmd.symbol-kind: function
trace: []
```

factsAt reads one requirement's facts from the graph. withDown adds the
reverse links, which only the document views render.

### IMP-exporter-lookupNode-ef8c648: lookupNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 396
x-reqmd.symbol-kind: function
trace: []
```

lookupNode resolves a requirement ID to its graph node, reporting false when
there is no graph or the ID is unknown.

### IMP-exporter-upstreamLinks-318c688: upstreamLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 407
x-reqmd.symbol-kind: function
trace: []
```

upstreamLinks reads a requirement's declared trace refs as the views present them:
a link to an authored requirement keeps its target's title and href, an
unresolved one stays visible as a broken ref, and a link that points at
evidence (a synthetic node) is dropped. The slice is always non-nil.

### IMP-exporter-downLinks-d86652b: downLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 441
x-reqmd.symbol-kind: function
trace: []
```

downLinks mirrors every inbound trace link into its target's downstream list,
keeping the authored pin and its health, sorted by source ID so the output is
deterministic.

### IMP-exporter-pageHref-5993ea4: pageHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 479
x-reqmd.symbol-kind: function
trace: []
```

pageHref resolves a target's cross-document href for the model. A same-page
fragment needs no href: the client and the card fall back to it.

### IMP-exporter-missFroms-c7a58df: missFroms
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 491
x-reqmd.symbol-kind: function
trace: []
```

missFroms splits the unmet expectations behind a missing or unresolved
conclusion into the known sources and the unknown ones.

### IMP-exporter-sortedKeys-081ec53: sortedKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 503
x-reqmd.symbol-kind: function
trace: []
```

sortedKeys returns the keys of a string-keyed map in sorted order.

## internal/exporter/outpath.go
### IMP-exporter-CSVSuffix-a96a62f: CSVSuffix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: const
trace: []
```

File-name suffixes of the exported per-document files.

### IMP-exporter-PageSuffix-075ae60: PageSuffix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: const
trace: []
```

File-name suffixes of the exported per-document files.

### IMP-exporter-OutputPaths-a85ac6d: OutputPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: function
trace: []
```

OutputPaths returns the exported page file name (no directory) for every
document directory.

The plain `<leaf>-requirements.html` name is kept whenever every document
leaf name is unique, so existing exports stay byte-identical. A leaf name
shared by several documents disambiguates with the shortest unique run of
parent path segments joined by "-" (spec §3.5).

### IMP-exporter-CSVOutputPaths-e2fb33d: CSVOutputPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 33
x-reqmd.symbol-kind: function
trace: []
```

CSVOutputPaths returns the exported CSV file name (no directory) for every
document directory, disambiguated exactly like OutputPaths. A flat output
directory would otherwise let two documents whose directories share a leaf
name overwrite each other, losing one document's rows at exit 0.

### IMP-exporter-outputPaths-b85cd8d: outputPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-uniqueOutputPath-cbc5523: uniqueOutputPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 73
x-reqmd.symbol-kind: function
trace: []
```

uniqueOutputPath picks the shortest parent-segment suffix of dir that names
no other output file.

### IMP-exporter-PageOutputPath-c14f3cf: PageOutputPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: function
trace: []
```

PageOutputPath is the paginated page file name for page p (1-based). Page 1
keeps the document's own file name so every existing link still resolves.

### IMP-exporter-DocSlug-52ca047: DocSlug
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: function
trace: []
```

DocSlug is the document's output name without the page suffix, i.e. the
value RenderHooks.PageURL receives.

## internal/exporter/pages.go
### IMP-exporter-DefaultPageSize-5ce9675: DefaultPageSize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: const
trace: []
```

Pagination contract (spec §3.4): above the threshold a document renders as
pages of PageSize requirements, each page holding whole top-level subtrees so
a section is never split across two pages.

### IMP-exporter-DefaultPaginationThreshold-d299dae: DefaultPaginationThreshold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: const
trace: []
```

Pagination contract (spec §3.4): above the threshold a document renders as
pages of PageSize requirements, each page holding whole top-level subtrees so
a section is never split across two pages.

### IMP-exporter-DefaultSearchThreshold-ffd5f02: DefaultSearchThreshold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: const
trace: []
```

Pagination contract (spec §3.4): above the threshold a document renders as
pages of PageSize requirements, each page holding whole top-level subtrees so
a section is never split across two pages.

### IMP-exporter-RenderHooks-208bf5e: RenderHooks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: type
trace: []
```

RenderHooks parameterizes the shared page renderer so `export html` and
`reqmd serve` render from the same code with different URL and data sources.

#### IMP-exporter-threshold-3fae283: threshold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: method
trace: []
```

threshold is the requirement count above which a document paginates.

#### IMP-exporter-pageSize-e6274ba: pageSize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: method
trace: []
```

pageSize is the requirement count one paginated page holds.

#### IMP-exporter-searchOmitted-074cfae: searchOmitted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 87
x-reqmd.symbol-kind: method
trace: []
```

searchOmitted reports whether the project home must leave the inline search
payload out and rely on the live endpoint instead.

#### IMP-exporter-paginate-2d91179: paginate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: method
trace: []
```

paginate is the page count above the threshold, independent of their size.

#### IMP-exporter-Paginates-8f3fc9e: Paginates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 102
x-reqmd.symbol-kind: method
trace: []
```

Paginates reports whether a tree with reqCount requirements renders as multiple
pages under these hooks.

#### IMP-exporter-SearchOmitted-f09348e: SearchOmitted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 106
x-reqmd.symbol-kind: method
trace: []
```

SearchOmitted reports whether the project home must leave the inline search
payload out. Callers that wire an endpoint ask this, not Paginates.

### IMP-exporter-DocPageSpec-3c4b8b8: DocPageSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 110
x-reqmd.symbol-kind: type
trace: []
```

DocPageSpec is everything one document page render needs. Page is 1-based;
a document below the pagination threshold renders as exactly one page.

### IMP-exporter-docPage-e8fdaaf: docPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 129
x-reqmd.symbol-kind: type
trace: []
```

docPage is one page's slice of a document: whole top-level subtrees, in
document order.

### IMP-exporter-documentPages-156979d: documentPages
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 137
x-reqmd.symbol-kind: function
trace: []
```

documentPages slices a document into render pages. Below the threshold — and
for a document that is empty — it returns the document's own node slice in a
single page, so the render path stays byte-identical.

### IMP-exporter-rankPages-b3ab94c: rankPages
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 165
x-reqmd.symbol-kind: function
trace: []
```

rankPages slices a document into pages of exactly `size` requirements in
document rank order. A section that spans a page boundary keeps its heading on
both pages, pruned to that page's requirements.

### IMP-exporter-clampPage-9e9897a: clampPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 179
x-reqmd.symbol-kind: function
trace: []
```

clampPage keeps the nodes whose requirement rank falls in [lo, hi). A
requirement node is kept whole, a section keeps a shallow copy pruned to the
page, and a node without requirements belongs to the page its position falls
on. base is the rank of the first node in nodes.

### IMP-exporter-PageOf-8a55774: PageOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 204
x-reqmd.symbol-kind: function
trace: []
```

PageOf is the 1-based page a node renders on under the hooks' pagination.
Below the threshold every node is on page 1; a paginated serve document is
sliced by requirement rank, so the answer is one division.

### IMP-exporter-treeRequirements-3687d3e: treeRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 214
x-reqmd.symbol-kind: function
trace: []
```

treeRequirements counts the requirement nodes rooted at n.

### IMP-exporter-DocPageCount-7fd1af6: DocPageCount
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 230
x-reqmd.symbol-kind: function
trace: []
```

DocPageCount returns how many pages a document renders as under hooks.

### IMP-exporter-DocumentPages-bac51fd: DocumentPages
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 237
x-reqmd.symbol-kind: function
trace: []
```

DocumentPages returns the requirement IDs of every page of a document, in
page order, so a caller can map an ID to the page file that holds it without
re-deriving the slicing.

### IMP-exporter-RenderDocPage-e9b71bb: RenderDocPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 253
x-reqmd.symbol-kind: function
trace: []
```

RenderDocPage writes page spec.Page of a document. It is the single document
renderer: `export html` writes each page to its own file and `serve` renders
the requested page on demand.

### IMP-exporter-renderPager-568e715: renderPager
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 345
x-reqmd.symbol-kind: function
trace: []
```

renderPager writes the document-level page navigation of a paginated
document: where this page sits and links to its neighbours.
renderPager writes the page row. first is the 1-based index of this page's
first requirement; pages are split on subtree boundaries, so it cannot be
derived from the page number. A nil PageURL means the caller cannot address
other pages (serve before it wires page routes), so no link is emitted rather
than an empty href.

### IMP-exporter-pagerCSS-f2276bc: pagerCSS
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 369
x-reqmd.symbol-kind: const
trace: []
```

pagerCSS styles the pagination row of a paginated document page.

### IMP-exporter-renderLiveReload-a624d51: renderLiveReload
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 376
x-reqmd.symbol-kind: function
trace: []
```

renderLiveReload writes the serve-mode reload snippet.

### IMP-exporter-liveReloadScript-dc363fa: liveReloadScript
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 382
x-reqmd.symbol-kind: const
trace: []
```

liveReloadScript reloads the page when the serve process republishes a
snapshot; the export never emits it.

### IMP-exporter-RenderIndex-0dc8902: RenderIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 386
x-reqmd.symbol-kind: function
trace: []
```

RenderIndex writes the project home page. It is the single project-home
renderer used by `export html` and `serve`.

### IMP-exporter-searchPlaceholder-645b9a7: searchPlaceholder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 436
x-reqmd.symbol-kind: const
trace: []
```

searchPlaceholder is the note a project home shows when the requirement tree
is too large to embed its search index and no search endpoint is available.

## internal/exporter/pages\_test.go
### IMP-exporter-pagedDoc-88c2d7b: pagedDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: function
trace: []
```

pagedDoc is a document of `sections` top-level sections, each holding
`perSection` requirements.

### IMP-exporter-pagerHooks-4d16fa7: pagerHooks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 38
x-reqmd.symbol-kind: function
trace: []
```

pagerHooks paginates aggressively so a small fixture exercises the >threshold
code path.

### IMP-exporter-TestOutputPaths-c0d472d: TestOutputPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: function
trace: []
```

TestOutputPaths keeps the plain leaf-based name while leaf names are unique
(so existing exports stay byte-identical) and disambiguates collisions with
parent segments.

### IMP-exporter-TestCSVOutputPaths-6b17bfd: TestCSVOutputPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 95
x-reqmd.symbol-kind: function
trace: []
```

TestCSVOutputPaths pins that the CSV file names disambiguate exactly like the
page names: a flat -o directory would otherwise let two documents whose
directory leaf names match overwrite each other at exit 0.

### IMP-exporter-TestRenderDocPageSinglePage-2b3cb38: TestRenderDocPageSinglePage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 124
x-reqmd.symbol-kind: function
trace: []
```

TestRenderDocPageSinglePage pins that below the threshold the shared renderer
emits one page with no pagination markup.

### IMP-exporter-TestRenderDocPagePaginates-c47209b: TestRenderDocPagePaginates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 141
x-reqmd.symbol-kind: function
trace: []
```

TestRenderDocPagePaginates covers the >threshold contract: 1,000-size pages
of whole top-level subtrees, page-local content, and the pager links.

### IMP-exporter-TestRenderIndexSearchPayload-8831470: TestRenderIndexSearchPayload
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 183
x-reqmd.symbol-kind: function
trace: []
```

TestRenderIndexSearchPayload covers the search-index carve-out: below the
threshold the index is embedded and the page is unchanged; above it the
payload is omitted and a note or a search endpoint takes its place.

### IMP-exporter-unevenDoc-3b8e165: unevenDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 233
x-reqmd.symbol-kind: function
trace: []
```

unevenDoc is a document of two sections with 3 and 12 requirements, which
tells rank pagination (serve) apart from subtree packing (export html).

### IMP-exporter-TestRenderDocPageRankPagination-f8cfb2d: TestRenderDocPageRankPagination
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 255
x-reqmd.symbol-kind: function
trace: []
```

TestRenderDocPageRankPagination pins serve's page slicing: exactly pageSize
requirements per page in rank order, a spanning section kept (pruned) on both
pages, and the same pager links as subtree packing.

### IMP-exporter-TestPageOf-1ff7234: TestPageOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 300
x-reqmd.symbol-kind: function
trace: []
```

TestPageOf pins the O(1) requirement-to-page answer serve builds deep links
from.

## internal/exporter/project.go
### IMP-exporter-CoverageSummary-b108d40: CoverageSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: type
trace: []
```

CoverageSummary counts the coverage states of the given requirements.

### IMP-exporter-VerdictSummary-3236c9d: VerdictSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: type
trace: []
```

VerdictSummary counts verification states over the eligible measures of the
given requirements. Unverified eligible measures are counted as NoVerdict,
so percentages always divide by the eligible total.

### IMP-exporter-LinkSummary-6938ace: LinkSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: type
trace: []
```

LinkSummary counts trace link health across the given requirements.

### IMP-exporter-ProjectDoc-975307f: ProjectDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 48
x-reqmd.symbol-kind: type
trace: []
```

ProjectDoc is one document row on the project home page.

### IMP-exporter-ProjectIndex-cbf0bb1: ProjectIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 63
x-reqmd.symbol-kind: type
trace: []
```

ProjectIndex is the project-level home page: document discovery,
project-wide health, actionable queues, and cross-document search.

#### IMP-exporter-Export-8c71d4d: Export
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 211
x-reqmd.symbol-kind: method
trace: []
```

Export writes the project home page.

#### IMP-exporter-renderTiles-72bbbbc: renderTiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 214
x-reqmd.symbol-kind: method
trace: []
```

renderTiles writes the project-wide summary tiles.

#### IMP-exporter-renderSearch-057694b: renderSearch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 294
x-reqmd.symbol-kind: method
trace: []
```

renderSearch writes the cross-document search input and result list. inline
is false above the pagination threshold, where the requirement index is not
embedded: the live server then searches through its endpoint instead.

#### IMP-exporter-renderQueues-c87e993: renderQueues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 389
x-reqmd.symbol-kind: method
trace: []
```

renderQueues writes the actionable exception lists. It scans every
requirement of every catalogued document once, in catalog order, and caps
each queue so the page stays bounded; the full count is kept so the section
can say what was cut.

shortcut: the scan also walks each node's trace links, which is the
whole-subtree cost the home page pays. Cache the queue items per snapshot if
"/" becomes hot on a 1M tree.

#### IMP-exporter-queueHref-9909c93: queueHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 450
x-reqmd.symbol-kind: method
trace: []
```

queueHref is the deep link one queue item points at: the hook's URL when the
caller can address pages (serve), else the document's own page carrying the
queue's view state (export).

#### IMP-exporter-renderCatalog-ada131e: renderCatalog
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 589
x-reqmd.symbol-kind: method
trace: []
```

renderCatalog writes the document catalog table.

### IMP-exporter-NewProjectIndex-0ea572f: NewProjectIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 74
x-reqmd.symbol-kind: function
trace: []
```

NewProjectIndex builds the project home model from the graph's query surface.
docs is the caller's catalog, so a filtered export publishes only what it
exports; hrefFor maps a document directory path to the exported page href.
Every document is resolved to its graph index by path, never by position.

### IMP-exporter-docIndexByPath-3f22f9e: docIndexByPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 129
x-reqmd.symbol-kind: function
trace: []
```

docIndexByPath resolves a document directory to its graph document index.

### IMP-exporter-docTotals-ccbcbdf: docTotals
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 147
x-reqmd.symbol-kind: function
trace: []
```

docTotals aggregates one document's coverage, verification and link health
straight from the graph, scoped to the active --filter view so it describes
the requirements the export actually writes: a filtered-out requirement has
no page and no anchor to link to. collect adds every in-view requirement ID
to *ids (and its title to titleMap), which only the below-threshold inline
search payload needs.

### IMP-exporter-searchEndpointScript-b426680: searchEndpointScript
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 323
x-reqmd.symbol-kind: const
trace: []
```

searchEndpointScript queries the live search endpoint and renders the same
rows the inline payload renders.

### IMP-exporter-queueItem-d6f06de: queueItem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 371
x-reqmd.symbol-kind: type
trace: []
```

queueItem is one actionable finding on the project page.

### IMP-exporter-queueItemCap-d057086: queueItemCap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 379
x-reqmd.symbol-kind: const
trace: []
```

queueItemCap is the number of rows one project-home queue shows.

### IMP-exporter-filepathBase-39a8116: filepathBase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 461
x-reqmd.symbol-kind: function
trace: []
```

filepathBase returns the last path element, tolerating URL separators.

### IMP-exporter-queueSpec-2b56656: queueSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 472
x-reqmd.symbol-kind: type
trace: []
```

queueSpec is one actionable queue: a title, an explanation, and the matcher
that decides which requirement states belong to it. The same set drives the
project home (server-rendered) and the document page's client-side queues,
so titles, explanations and note wording exist once.

### IMP-exporter-stateFilter-c0f8479: stateFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 484
x-reqmd.symbol-kind: type
trace: []
```

stateFilter is one client filter selection: state.coverage or state.verdict.

### IMP-exporter-projectQueueSpecs-bd0367a: projectQueueSpecs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 490
x-reqmd.symbol-kind: var
trace: []
```

projectQueueSpecs is the fixed set of exception queues on the project home.

### IMP-exporter-missingCoverageNote-db9d580: missingCoverageNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 534
x-reqmd.symbol-kind: function
trace: []
```

missingCoverageNote matches requirements whose coverage expectation is not
met by an approved downstream requirement.

### IMP-exporter-unresolvedCoverageNote-d270f27: unresolvedCoverageNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 547
x-reqmd.symbol-kind: function
trace: []
```

unresolvedCoverageNote matches requirements expecting coverage from an
unknown document-id or level.

### IMP-exporter-missingVerdictNote-8a68a5f: missingVerdictNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 556
x-reqmd.symbol-kind: function
trace: []
```

missingVerdictNote matches eligible measures with no result.

### IMP-exporter-failingVerdictNote-c6db047: failingVerdictNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 564
x-reqmd.symbol-kind: function
trace: []
```

failingVerdictNote matches measures whose rolled-up verdict is fail.

### IMP-exporter-brokenTraceNote-bbf7d9c: brokenTraceNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 573
x-reqmd.symbol-kind: function
trace: []
```

brokenTraceNote matches requirements with unresolved, outdated, or predated
outbound trace links.

### IMP-exporter-attentionClass-2201240: attentionClass
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 632
x-reqmd.symbol-kind: function
trace: []
```

attentionClass returns a modifier class when a count should stand out.

### IMP-exporter-projectIndexCapacity-973368d: projectIndexCapacity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 640
x-reqmd.symbol-kind: const
trace: []
```

projectIndexCapacity pre-sizes the cross-document search index.

### IMP-exporter-renderProjectJSON-4c8539d: renderProjectJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 644
x-reqmd.symbol-kind: function
trace: []
```

renderProjectJSON writes the cross-document requirement index used by the
project search.

### IMP-exporter-entry-4a2c802: entry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 645
x-reqmd.symbol-kind: type
trace: []
```

## internal/exporter/render.go
### IMP-exporter-normalizeAttrValue-cf3603f: normalizeAttrValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 28
x-reqmd.symbol-kind: function
trace: []
```

The HTML export has one server-rendered reading view and three analytical
views rendered on demand from the embedded page model:

	document — quiet card-per-requirement reading view (works without JS)
	table    — dense sortable grid with a column chooser and row expansion
	trace    — selected-requirement trace explorer with a bounded matrix
	coverage — actionable coverage, verification, and link-health lists

Every view, count, aggregate, and outline reads the same filtered
requirement set, so the toolbar means one thing.
normalizeAttrValue collapses []any / []string / scalar attribute
values into a uniform []string, dropping nil entries and nested maps.

### IMP-exporter-buildFilters-67a8eed: buildFilters
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 66
x-reqmd.symbol-kind: function
trace: []
```

buildFilters collects per-attribute unique values across all requirements
into a filterSet. Attributes with fewer than two distinct values are omitted
(single-value filters are not useful).

### IMP-exporter-collectFilterValues-5487f74: collectFilterValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: function
trace: []
```

collectFilterValues gathers the distinct values of every filterable
attribute. The trace attribute never becomes a filter; status values are
skipped when the document opts out of the status lifecycle.

### IMP-exporter-orderFilterValues-0a26312: orderFilterValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 106
x-reqmd.symbol-kind: function
trace: []
```

orderFilterValues returns one attribute's values in display order: status is
canonical (draft, approved, declared additions, then A→Z); everything else
is sorted A→Z.

### IMP-exporter-sortedStatusValues-bd62ea3: sortedStatusValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 125
x-reqmd.symbol-kind: function
trace: []
```

sortedStatusValues returns the given status values in canonical order:
built-ins [draft, approved] first, then declared additions A→Z, then any
unrecognized values A→Z.

### IMP-exporter-statusBreakdownItem-a3f0268: statusBreakdownItem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 156
x-reqmd.symbol-kind: type
trace: []
```

statusBreakdownItem describes one status value and its count.

### IMP-exporter-countStatusBreakdown-fe5005e: countStatusBreakdown
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 164
x-reqmd.symbol-kind: function
trace: []
```

countStatusBreakdown tallies status values across all requirements in a
document, in display order: built-in (draft, approved) first, then
additions A→Z. Values not declared are treated as StatusDefault.

### IMP-exporter-statusColor-1a3f7db: statusColor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 189
x-reqmd.symbol-kind: function
trace: []
```

statusColor returns the CSS color expression for a status value. Built-ins
return a CSS variable so the active theme selects the right value.

### IMP-exporter-effectiveStatus-bbda605: effectiveStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 217
x-reqmd.symbol-kind: function
trace: []
```

effectiveStatus returns the requirement's status, defaulting to approved.

### IMP-exporter-countItems-fd559eb: countItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 225
x-reqmd.symbol-kind: function
trace: []
```

countItems tallies non-requirement nodes (containers + info items).

### IMP-exporter-maxHeadingLevel-cb1ef80: maxHeadingLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 237
x-reqmd.symbol-kind: const
trace: []
```

Content headings start at h2 (h1 is the document title) and stop at h6.

### IMP-exporter-minHeadingLevel-55c9a36: minHeadingLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 237
x-reqmd.symbol-kind: const
trace: []
```

Content headings start at h2 (h1 is the document title) and stop at h6.

### IMP-exporter-itemHeadingTag-bed1fcf: itemHeadingTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 245
x-reqmd.symbol-kind: function
trace: []
```

itemHeadingTag returns the HTML heading tag for an item's native markdown
level. Top-level items start at h2 (h1 is the document title); nested items
keep their native depth, floored one level below their parent.

### IMP-exporter-renderDocHead-c2c6172: renderDocHead
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 264
x-reqmd.symbol-kind: function
trace: []
```

renderDocHead writes the <!DOCTYPE> + <html> + <head> block. The
stylesheet and client script are inlined: there is no runtime CDN request,
so an exported page is fully offline. The theme is applied by a small head
script before first paint to avoid a light/dark flash. The one exception is
a diagram-bearing body, which the Mermaid extender annotates with its own
pinned runtime script (see SW-EXP-004).

### IMP-exporter-brandMark-a3bdb12: brandMark
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 282
x-reqmd.symbol-kind: const
trace: []
```

brandMark is the same inline mark the documentation site uses: four blocks
joined by traces. currentColor lets it inherit the export accent in both
themes, so no second brand colour is introduced.

### IMP-exporter-renderBodyOpen-5d442da: renderBodyOpen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 289
x-reqmd.symbol-kind: function
trace: []
```

renderBodyOpen writes the <body>, the app bar, the shell open, and the
server-rendered outline. The view switcher lives in the app bar so the
sticky toolbar is exactly one search-and-filter row. indexHref is the page's
relative link to the project home: in the per-document-directory layout the
page sits one level below it.

### IMP-exporter-renderTOC-5664c60: renderTOC
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 316
x-reqmd.symbol-kind: function
trace: []
```

renderTOC writes the server-rendered outline. It works without JavaScript;
the client hides items that fall outside the filtered requirement set.

### IMP-exporter-renderDocHeader-f617d05: renderDocHeader
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 362
x-reqmd.symbol-kind: function
trace: []
```

renderDocHeader writes the document eyebrow, title, count line, status
distribution, boundary badges, and the frontmatter description. The trace
chain lives at the top of the reading view, below the toolbar.

### IMP-exporter-renderStatusBar-47f95f5: renderStatusBar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 415
x-reqmd.symbol-kind: function
trace: []
```

renderStatusBar writes the proportional status distribution and its legend,
so the mix is readable at a glance without a chart library.

### IMP-exporter-docEyebrow-9600d47: docEyebrow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 436
x-reqmd.symbol-kind: function
trace: []
```

docEyebrow identifies the document's position in the spec tree above the
title: the declared level and document-id when present.

### IMP-exporter-renderDocChain-0bf4359: renderDocChain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 451
x-reqmd.symbol-kind: function
trace: []
```

renderDocChain writes the optional document chain navigation block.

### IMP-exporter-renderToolbar-c1616bd: renderToolbar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 486
x-reqmd.symbol-kind: function
trace: []
```

renderToolbar writes the search field, the live count, the active-filter
chips placeholder, and the per-attribute filter menus. The view switcher
lives in the app bar, so this is a single sticky row.

### IMP-exporter-renderDocumentView-5d5c146: renderDocumentView
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 538
x-reqmd.symbol-kind: function
trace:
  - SW-EXP-002
```

reqmd:trace SW-EXP-002
renderDocumentView writes the server-rendered reading view: one card per
requirement, containers as collapsible sections, and info items as plain
blocks. Contents are visible by default (no x-cloak), so the reading view
survives a JavaScript failure or an offline file:// open.

### IMP-exporter-renderEmptyState-6c308e4: renderEmptyState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 573
x-reqmd.symbol-kind: function
trace: []
```

renderEmptyState writes a consistent empty-state block.

### IMP-exporter-renderSectionOpen-fda944d: renderSectionOpen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 583
x-reqmd.symbol-kind: function
trace: []
```

renderSectionOpen writes a non-requirement node and, when it is a titled
section with children, opens the collapsible folder that must wrap those
children. The caller renders the children and then calls renderSectionClose;
a section without children is a plain prose block, heading optional — an
untitled section is the document preamble.

### IMP-exporter-renderSectionClose-0f0772f: renderSectionClose
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 606
x-reqmd.symbol-kind: function
trace: []
```

renderSectionClose closes what renderSectionOpen started.

### IMP-exporter-sectionIsFolder-da1fa6d: sectionIsFolder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 616
x-reqmd.symbol-kind: function
trace: []
```

sectionIsFolder reports whether a section is rendered as a collapsible
folder. An untitled section has no summary to click, so its children render
directly instead of inside a details element nobody can open.

### IMP-exporter-renderCard-4292b6c: renderCard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 623
x-reqmd.symbol-kind: function
trace: []
```

renderCard writes one requirement card. Semantic state is carried on data
attributes (used by CSS and the client) plus at most a few state chips, so
the reading view stays quiet.

### IMP-exporter-detailMeta-b4d21c6: detailMeta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 676
x-reqmd.symbol-kind: function
trace: []
```

detailMeta summarises what the collapsed detail block holds, so a reader
can tell whether opening it is worth the click.

### IMP-exporter-plural-66ff5c4: plural
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 693
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-renderCardHeader-8577c39: renderCardHeader
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 701
x-reqmd.symbol-kind: function
trace: []
```

renderCardHeader writes the ID/title heading and the anchor link.

### IMP-exporter-renderCardFlags-979ca3f: renderCardFlags
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 718
x-reqmd.symbol-kind: function
trace: []
```

renderCardFlags writes the state chips. Only exceptional or decision-
relevant states are shown: draft/custom status, coverage problems, and any
verdict. A covered requirement with an approved status adds no chrome.

### IMP-exporter-statusChip-b95da2e: statusChip
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 741
x-reqmd.symbol-kind: function
trace: []
```

statusChip renders a chip only for non-approved statuses: an approved
requirement adds no chrome.

### IMP-exporter-coverageChip-f82b232: coverageChip
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 752
x-reqmd.symbol-kind: function
trace: []
```

coverageChip renders coverage problems only (missing or unresolved); a
covered or not-required requirement adds no chrome.

### IMP-exporter-verdictChip-0cf63a9: verdictChip
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 780
x-reqmd.symbol-kind: function
trace: []
```

verdictChip renders the rolled-up verdict, or an explicit no-verdict chip
for an eligible measure when results were loaded.

### IMP-exporter-attrRow-18a99f7: attrRow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 796
x-reqmd.symbol-kind: type
trace: []
```

attrRow is one rendered attribute cell in a requirement card.

### IMP-exporter-attrRows-e82db4c: attrRows
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 805
x-reqmd.symbol-kind: function
trace: []
```

attrRows returns the attribute cells to render, in display order: the
schema property order first, then any remaining attributes actually present
on the requirement sorted A→Z. The trace attribute is skipped.

### IMP-exporter-renderAttrGrid-23c9b19: renderAttrGrid
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 834
x-reqmd.symbol-kind: function
trace: []
```

renderAttrGrid writes the attribute definition list.

### IMP-exporter-renderRationale-e48ec03: renderRationale
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 851
x-reqmd.symbol-kind: function
trace: []
```

renderRationale writes the rationale block when present.

### IMP-exporter-renderEvidenceList-38ef797: renderEvidenceList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 859
x-reqmd.symbol-kind: function
trace: []
```

renderEvidenceList writes the rolled-up verification evidence.

### IMP-exporter-renderTraceLinks-c0549dc: renderTraceLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 885
x-reqmd.symbol-kind: function
trace: []
```

renderTraceLinks writes the upstream/downstream trace columns with the
authored reference, title, pin, and resolution state.

### IMP-exporter-renderTraceColumn-7b51849: renderTraceColumn
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 896
x-reqmd.symbol-kind: function
trace: []
```

renderTraceColumn writes one direction column.

### IMP-exporter-renderTraceLink-7ef88c7: renderTraceLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 908
x-reqmd.symbol-kind: function
trace: []
```

renderTraceLink writes one link with its pin/version state.

### IMP-exporter-renderPalette-8a06c99: renderPalette
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 943
x-reqmd.symbol-kind: function
trace: []
```

renderPalette writes the command-palette overlay. Overlays are the only
content hidden until the client boots.

### IMP-exporter-renderShortcuts-c47e1b1: renderShortcuts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 959
x-reqmd.symbol-kind: function
trace: []
```

renderShortcuts writes the keyboard-shortcut dialog.

### IMP-exporter-renderBodyClose-a5a946e: renderBodyClose
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 987
x-reqmd.symbol-kind: function
trace: []
```

renderBodyClose writes the end of the shell and document.

## internal/exporter/render\_test.go
### IMP-exporter-testDoc-f9ee094: testDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: function
trace: []
```

testDoc builds a document with a container, requirement children, and an
info item so the render data covers every node kind.

### IMP-exporter-TestBuildRenderData\_SlugAnchors-58f3692: TestBuildRenderData\_SlugAnchors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 53
x-reqmd.symbol-kind: function
trace: []
```

TestBuildRenderData_SlugAnchors covers the section anchor rules: a slug from
the title, a deterministic suffix on collisions, and a fixed anchor for the
untitled preamble.

### IMP-exporter-TestBuildRenderData\_SlugNeverShadowsRequirementID-431feb7: TestBuildRenderData\_SlugNeverShadowsRequirementID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 85
x-reqmd.symbol-kind: function
trace: []
```

TestBuildRenderData_SlugNeverShadowsRequirementID guards the collision rule:
a requirement whose ID happens to look like a section slug keeps its own
anchor, and the section takes the next free suffix.

### IMP-exporter-TestBuildRenderData-2b68936: TestBuildRenderData
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestBuildRenderDataIgnoreStatus-d03e1fa: TestBuildRenderDataIgnoreStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 145
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestBuildFiltersOmitsSingleValueAttrs-16c43f2: TestBuildFiltersOmitsSingleValueAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 157
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestBuildFiltersStatusOrdering-cdfe9f7: TestBuildFiltersStatusOrdering
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 168
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestNormalizeAttrValue-232c71f: TestNormalizeAttrValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 183
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestSortedStatusValues-363fa83: TestSortedStatusValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 208
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestItemHeadingTagNativeLevels-6d0fc83: TestItemHeadingTagNativeLevels
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 219
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestDocTitleFallback-43206a0: TestDocTitleFallback
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 247
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestAttributeColumns-7fd3a4d: TestAttributeColumns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 259
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestBuildPageModel-d7d6eae: TestBuildPageModel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 269
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestBuildPageModelResolveLink-35121e6: TestBuildPageModelResolveLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 314
x-reqmd.symbol-kind: function
trace: []
```

### IMP-exporter-TestDocTitleFallsBackToPathInExport-fc54ff0: TestDocTitleFallsBackToPathInExport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 332
x-reqmd.symbol-kind: function
trace: []
```

## internal/exporter/verdict.go
### IMP-exporter-VerdictInfoFromGraph-4e7e699: VerdictInfoFromGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/verdict.go
x-reqmd.source-line: 8
x-reqmd.symbol-kind: function
trace: []
```

VerdictInfoFromGraph converts a graph-side rolled-up NodeVerdict into the
exporter's render type, carrying the outcome, representative source file,
the contributing case keys (for CSV), and the evidence items (for HTML).

