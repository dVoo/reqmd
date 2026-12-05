# Package: exporter

<!-- reqmd: generated -->

## internal/exporter/boundary\_test.go
### CODE-exporter-TestComputeBoundaries\_MixedTopology-c690610: TestComputeBoundaries\_MixedTopology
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

### CODE-exporter-TestComputeBoundaries\_ExternalOverridesSources-d8fb15c: TestComputeBoundaries\_ExternalOverridesSources
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/boundary_test.go
x-reqmd.source-line: 58
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestComputeBoundaries\_NilXReqmd-f1e8644: TestComputeBoundaries\_NilXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/boundary_test.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestComputeBoundaries\_EmptySources-eebf857: TestComputeBoundaries\_EmptySources
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/boundary_test.go
x-reqmd.source-line: 84
x-reqmd.symbol-kind: function
trace: []
```

## internal/exporter/browser\_test.go
### CODE-exporter-browserFixture-a979123: browserFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: function
trace: []
```

browserFixture builds a document whose requirements exercise every state:
covered, missing coverage, a failing verdict, and a draft requirement that
the default status filter hides.

### CODE-exporter-exportBrowserFixture-7f72731: exportBrowserFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: function
trace: []
```

exportBrowserFixture writes the fixture page and returns its path.

### CODE-exporter-browserHarness-8506996: browserHarness
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 83
x-reqmd.symbol-kind: const
trace: []
```

browserHarness drives the exported page and reports results through the
document title, which --dump-dom prints.

### CODE-exporter-deepLinkHarness-092fda4: deepLinkHarness
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 173
x-reqmd.symbol-kind: const
trace: []
```

### CODE-exporter-restoredStateHarness-8e71cdf: restoredStateHarness
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 188
x-reqmd.symbol-kind: const
trace: []
```

### CODE-exporter-findChrome-ba3a8cb: findChrome
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 206
x-reqmd.symbol-kind: function
trace: []
```

findChrome returns the first usable headless-capable browser.

### CODE-exporter-runHeadless-9b7fc94: runHeadless
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 220
x-reqmd.symbol-kind: function
trace: []
```

runHeadless loads one exported page through file:// with the given harness
appended and returns the decoded RESULT payload. The page is copied into a
fresh directory, so it must not need its siblings.

### CODE-exporter-runHeadlessInPlace-3717922: runHeadlessInPlace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 228
x-reqmd.symbol-kind: function
trace: []
```

runHeadlessInPlace is runHeadless for a page whose siblings must keep
resolving — an export's search-index.js and its other document pages. The
harness page is written next to the real one, so relative links still work.

### CODE-exporter-harnessPage-49b5821: harnessPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 234
x-reqmd.symbol-kind: function
trace: []
```

harnessPage writes a copy of the page carrying the harness before </body>.

### CODE-exporter-runHarnessPage-33d7886: runHarnessPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 249
x-reqmd.symbol-kind: function
trace: []
```

runHarnessPage drives one page in the headless browser.

### CODE-exporter-crossDocExportFixture-e6a07cf: crossDocExportFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 284
x-reqmd.symbol-kind: function
trace: []
```

crossDocExportFixture renders a nested two-document export — index.html at
the root, one page per document one level down, and search-index.js beside
index.html — into one temp dir and returns the system document's page. It
cannot use the CLI's export path (internal/cli imports this package), so it
renders the four files with the same calls the exporter makes.

### CODE-exporter-crossDocExportIndex-463cdd6: crossDocExportIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 292
x-reqmd.symbol-kind: function
trace: []
```

crossDocExportIndex is crossDocExportFixture with a hand-written index: a nil
records slice derives search-index.js from the graph, a non-nil one writes
exactly those records, so a test controls ranking, facet counts, and hrefs.

### CODE-exporter-compactRecord-e957456: compactRecord
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 392
x-reqmd.symbol-kind: type
trace: []
```

compactRecord is one hand-written search-index.js entry, spelled exactly the
way internal/search.CompactScript writes it.

### CODE-exporter-TestHTMLExportBrowserCrossDocSearch-d801851: TestHTMLExportBrowserCrossDocSearch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 408
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserCrossDocSearch covers the export-mode palette: the
shared compact index answers a title and an attribute-tag query from a
nested document page, and a hit carries the document badge and the link
relative to the export root.

### CODE-exporter-TestHTMLExportBrowserProjectPalette-fe33edb: TestHTMLExportBrowserProjectPalette
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 527
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserProjectPalette covers the project home's chrome: index.html
renders the same palette and shortcut dialog a document page has, so Ctrl K
must open it, a query must reach the shared cross-document index, and an open
result list must be able to hold a live reload back.

### CODE-exporter-paletteRow-edfa5eb: paletteRow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 580
x-reqmd.symbol-kind: function
trace: []
```

paletteRow finds a rendered palette row by its ID label.

### CODE-exporter-stringSet-f736881: stringSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 591
x-reqmd.symbol-kind: function
trace: []
```

stringSet converts a decoded JSON array of strings into a set.

### CODE-exporter-assertNoJSErrors-521bcf3: assertNoJSErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 606
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestHTMLExportBrowserSmoke-39a9a50: TestHTMLExportBrowserSmoke
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 616
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserSmoke is the end-to-end guard for workflows that only
exist in the client: offline load, filtering, sorting, the on-demand views,
the bounded matrix, and keyboard operation.

### CODE-exporter-TestHTMLExportBrowserDeepLink-0c47a85: TestHTMLExportBrowserDeepLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 678
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserDeepLink verifies a #REQ-ID deep link opens Document
mode and reveals the target.

### CODE-exporter-TestHTMLExportBrowserRestoresURLState-6a90c76: TestHTMLExportBrowserRestoresURLState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 697
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserRestoresURLState verifies a shared URL reproduces the
exact filtered view, including values with commas and colons.

### CODE-exporter-TestHTMLExportBrowserExplicitEmptyFilters-7a5ba17: TestHTMLExportBrowserExplicitEmptyFilters
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 717
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserExplicitEmptyFilters verifies `?f=` keeps the document
default status filter cleared after reload.

### CODE-exporter-TestHTMLExportBrowserOutlineResize-a3bc093: TestHTMLExportBrowserOutlineResize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 734
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserOutlineResize verifies the outline width handle: arrow
keys change the one width variable the grid consumes, and double-click
restores the default.

### CODE-exporter-TestHTMLExportBrowserMobileOutline-e7e2291: TestHTMLExportBrowserMobileOutline
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 783
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserMobileOutline verifies the outline becomes a drawer at
mobile width and the toolbar stops sticking when vertical space is tight.

### CODE-exporter-exportNestedFilterFixture-bf5116a: exportNestedFilterFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 814
x-reqmd.symbol-kind: function
trace: []
```

exportNestedFilterFixture exports a section containing a draft parent
requirement with an approved child, so the default status filter hides the
parent but not the child.

### CODE-exporter-TestHTMLExportBrowserFilteredParentKeepsVisibleChild-072f90e: TestHTMLExportBrowserFilteredParentKeepsVisibleChild
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 848
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserFilteredParentKeepsVisibleChild verifies that hiding a
parent card does not hide its visible children in the outline, and that a
jump reopens a collapsed section folder.

### CODE-exporter-TestHTMLExportBrowserPopoverAndDetail-e6e0e18: TestHTMLExportBrowserPopoverAndDetail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 886
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserPopoverAndDetail covers the two interaction fixes that
only exist in the client: filter menus close like popovers (outside click,
Escape), and an expanded table row shows its detail block already open.

### CODE-exporter-TestHTMLExportBrowserMatrixBound-dc99342: TestHTMLExportBrowserMatrixBound
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 921
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserMatrixBound verifies the full matrix refuses to draw
beyond its cell limit and points the reviewer at the trace neighbourhood.

### CODE-exporter-TestHTMLExportBrowserLinkSemantics-e6d4d20: TestHTMLExportBrowserLinkSemantics
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 993
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserLinkSemantics covers the navigation fixes: external
trace nodes are links, requirement references inside analytical views open
the Document view, and the shortcuts dialog receives focus.

### CODE-exporter-TestHTMLExportBrowserContextJumps-61d6857: TestHTMLExportBrowserContextJumps
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1055
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserContextJumps verifies that jumping from a coverage
queue keeps the reviewer's filters and that the result count names the
reason requirements are hidden.

### CODE-exporter-TestHTMLExportBrowserOutlineSelectsRequirement-9f7b2f3: TestHTMLExportBrowserOutlineSelectsRequirement
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1096
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserOutlineSelectsRequirement verifies the trace explorer is
driven by the outline (the requirement list the reader already has) instead
of a separate picker, and that an outline click keeps filters and state.

### CODE-exporter-TestHTMLExportBrowserSelectionPersistence-4d61dfe: TestHTMLExportBrowserSelectionPersistence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1156
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserSelectionPersistence covers the outline selection rules:
the same requirement stays selected across views, the Trace view is the
selection (not the scroll position), and a Table outline click stays in the
table instead of reopening the reading view.

### CODE-exporter-TestHTMLExportBrowserDocumentJumpScrollsToSelection-24f22f9: TestHTMLExportBrowserDocumentJumpScrollsToSelection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1250
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserDocumentJumpScrollsToSelection verifies that entering the
reading view lands on the selected requirement (not the top of the
document), and that the outline's position highlight agrees with it.

### CODE-exporter-TestHTMLExportBrowserJumpClearsStickyChrome-46305f0: TestHTMLExportBrowserJumpClearsStickyChrome
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1309
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserJumpClearsStickyChrome verifies that a jump (palette,
deep link, or view switch) leaves the requirement heading below the sticky
app bar and toolbar instead of hidden underneath them.

### CODE-exporter-TestHTMLExportBrowserSparseColumnsHidden-4576236: TestHTMLExportBrowserSparseColumnsHidden
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1359
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserSparseColumnsHidden verifies that table columns which
are blank or nearly blank across the rows are dropped (an empty column reads
as a bug) while the column chooser still offers them.

### CODE-exporter-TestHTMLExportModHintIsPlatformCorrect-e618d41: TestHTMLExportModHintIsPlatformCorrect
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1420
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportModHintIsPlatformCorrect verifies the palette shortcut is
spelled for the reader's platform instead of always claiming ⌘K.

### CODE-exporter-TestHTMLExportBrowserPaletteNavigation-b07a5cc: TestHTMLExportBrowserPaletteNavigation
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1466
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserPaletteNavigation covers the command palette with a
requirement query: arrow keys step one row at a time, hover does not fight
the keyboard, typing keeps the focus in the input, and Enter runs the
highlighted row.

### CODE-exporter-TestHTMLExportBrowserPaletteFuzzy-c785d42: TestHTMLExportBrowserPaletteFuzzy
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SYS-001
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1537
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserPaletteFuzzy covers abbreviation matching in the
command palette: "sysfm1" must find SYS-001-style IDs whose segments the
query skips part of, and ids are ranked ahead of incidental title hits.

### CODE-exporter-exportNestedAttrFixture-74dbbb5: exportNestedAttrFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1590
x-reqmd.symbol-kind: function
trace: []
```

exportNestedAttrFixture exports a document whose attribute shapes are the
ones that used to render as escaped JSON: a nested object, an array of
objects, and a scalar array long enough to fold.

### CODE-exporter-TestHTMLExportBrowserNestedAttributes-0ad21fd: TestHTMLExportBrowserNestedAttributes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1635
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserNestedAttributes verifies the static attribute markup
survives both views: objects and object arrays render as real elements, the
app's sticky/sortable table rules do not leak into the nested table, and a
folded list stays shut until the reader opens it.

### CODE-exporter-exportStructuredAttrFixture-63bde5d: exportStructuredAttrFixture
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1696
x-reqmd.symbol-kind: function
trace: []
```

exportStructuredAttrFixture exports a document whose attributes are the
shapes the filter menus, the search box, and the table used to lose: an
object, an array of objects, a mixed string-or-object attribute, and a
depth-3 nested object.

### CODE-exporter-TestHTMLExportBrowserStructuredAttrs-1159ff0: TestHTMLExportBrowserStructuredAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1756
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserStructuredAttrs covers the parts of structured-attribute
support that only exist in the client: nested search, compact table cells,
and a table column that survives on the strength of its summary.

### CODE-exporter-compactTestRecords-97ad57b: compactTestRecords
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-003
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1939
x-reqmd.symbol-kind: function
trace: []
```

compactTestRecords is the hand-written index the scoring and facet tests use.
SW-003 spells "ledger" as "ledgr" so a test can tell a typo match from a
strict one; the hrefs are the ones the export layout produces.

### CODE-exporter-paletteLabels-4d2105a: paletteLabels
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1951
x-reqmd.symbol-kind: const
trace: []
```

paletteLabels returns the requirement IDs the palette currently lists.

### CODE-exporter-paletteSteps-bc5e124: paletteSteps
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1959
x-reqmd.symbol-kind: const
trace: []
```

paletteSteps runs a list of steps one after another, spaced to outlast the
client's search debounce, and writes the RESULT payload after the last one.

### CODE-exporter-TestHTMLExportBrowserCompactScoring-bbcb28d: TestHTMLExportBrowserCompactScoring
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 1973
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserCompactScoring pins the documented matching rules of the
export-mode index: AND semantics, the one-edit fallback (only for terms of
four or more characters that strict matching missed), the ranking order, and
the snippet highlight following the matcher's stemming.

### CODE-exporter-TestHTMLExportBrowserCompactFacets-5be008c: TestHTMLExportBrowserCompactFacets
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2077
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserCompactFacets covers the facet counts and a chip that
narrows the result set and survives a query change.

### CODE-exporter-TestHTMLExportBrowserPaletteHrefGuard-e145270: TestHTMLExportBrowserPaletteHrefGuard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2186
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserPaletteHrefGuard is the XSS guard: the palette renders
hrefs straight from search-index.js, which is untrusted static data, so a
crafted record must not navigate when its row is run. The vetting happens at
click time (openHit -> safeHref), not at render.

### CODE-exporter-TestHTMLExportBrowserPaletteHrefVetting-31d6a92: TestHTMLExportBrowserPaletteHrefVetting
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2230
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserPaletteHrefVetting pins which hrefs the palette may
follow. The row stores the record href verbatim (the root prefix and vetting
are applied in openHit at click time), and a javascript: or cross-origin
scheme is dropped there — covered by the external-link guard's safeHref
assertions. This test proves the data flows and the bad schemes do not
navigate.

### CODE-exporter-TestHTMLExportBrowserExternalLinkGuard-fd5ab29: TestHTMLExportBrowserExternalLinkGuard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2297
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserExternalLinkGuard routes the trace and matrix anchors
for another document through the href vetting as well.

### CODE-exporter-TestHTMLExportBrowserExternalLinkModifierClick-db4747f: TestHTMLExportBrowserExternalLinkModifierClick
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2366
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserExternalLinkModifierClick pins that the trace view only
takes over a plain primary click: a modified or non-primary click belongs to
the browser, so Ctrl/Cmd/Shift/Alt-click and middle-click still open a new
tab or window.

### CODE-exporter-navigationReceiver-fd8a45d: navigationReceiver
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2432
x-reqmd.symbol-kind: const
trace: []
```

navigationReceiver reports on the page a suite navigated to; it answers only
when the sender marked the browsing context, so a failed navigation leaves no
RESULT payload at all.

### CODE-exporter-TestHTMLExportBrowserCrossDocHitNavigates-a0b6f6e: TestHTMLExportBrowserCrossDocHitNavigates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2448
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserCrossDocHitNavigates clicks a cross-document hit on a
nested page and lands on the other document's page with the root prefix
applied.

### CODE-exporter-TestHTMLExportBrowserCatalogRowNavigates-895bfba: TestHTMLExportBrowserCatalogRowNavigates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2497
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserCatalogRowNavigates covers the project home's clickable
catalog rows: the whole row, not only its title link, opens the document.

### CODE-exporter-TestHTMLExportBrowserServerSearchGuard-cbc494d: TestHTMLExportBrowserServerSearchGuard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2534
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserServerSearchGuard covers the serve-mode client against a
stubbed endpoint: no request for an empty query, the sequence guard dropping a
superseded response, and a failed request surfacing as an error, not as "0
matches".

### CODE-exporter-appendHarness-edf8426: appendHarness
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2633
x-reqmd.symbol-kind: function
trace: []
```

appendHarness writes the harness into a page in place, for a page the browser
navigates to and that must still resolve its relative assets.

### CODE-exporter-TestHTMLExportBrowserHostileIDs-a6aba07: TestHTMLExportBrowserHostileIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2648
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserHostileIDs covers the ID-bearing selectors: a requirement
ID with a quote or a backslash must not throw out of a click handler or abort
the view switch.

### CODE-exporter-TestHTMLExportBrowserBadFragment-1c60512: TestHTMLExportBrowserBadFragment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2715
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportBrowserBadFragment covers an invalid percent escape in the deep
link: it must not abort the rest of the controller's init.

### CODE-exporter-stringSlice-e846e0b: stringSlice
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/browser_test.go
x-reqmd.source-line: 2744
x-reqmd.symbol-kind: function
trace: []
```

stringSlice converts a decoded JSON array of strings into a Go slice.

## internal/exporter/csv.go
### CODE-exporter-CSV-4877f3a: CSV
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

#### CODE-exporter-SetVerdicts-5a7abe8: SetVerdicts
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

#### CODE-exporter-Export-e9edde0: Export
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/csv.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: method
trace: []
```

### CODE-exporter-metaColumns-11e45b2: metaColumns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/csv.go
x-reqmd.source-line: 98
x-reqmd.symbol-kind: var
trace: []
```

metaColumns are the fixed CSV headers, plus the verdict ones when they are
active. A schema may declare a property with one of these names.

### CODE-exporter-propertyColumns-004643a: propertyColumns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/csv.go
x-reqmd.source-line: 108
x-reqmd.symbol-kind: function
trace: []
```

propertyColumns renders the user-property headers. Two columns with the same
header make every consumer's type inference and column selection ambiguous, so
a property whose name collides with a fixed meta column is qualified with
`attr:`. Only a colliding property is renamed: the ordinary column set is
unchanged.

## internal/exporter/docchain.go
### CODE-exporter-RenderContext-58b5069: RenderContext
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

#### CODE-exporter-BuildChainGraph-f460196: BuildChainGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 123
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

### CODE-exporter-docLinkInfo-538ca38: docLinkInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: type
trace: []
```

### CODE-exporter-absDocInfo-50f98bc: absDocInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: type
trace: []
```

### CODE-exporter-NewRenderContext-cf49397: NewRenderContext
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

### CODE-exporter-ChainCard-7c51781: ChainCard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: type
trace: []
```

ChainCard represents a single document in the chain graph visualization.

### CODE-exporter-ChainTier-41d8237: ChainTier
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: type
trace: []
```

ChainTier is a horizontal row of docs at the same trace distance.

### CODE-exporter-DocChainGraph-229e95f: DocChainGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: type
trace: []
```

DocChainGraph is the full tiered document graph for a single current doc.
It is the source of truth for the Confluence-Flow visualization.

#### CODE-exporter-HasContent-031093e: HasContent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 106
x-reqmd.symbol-kind: method
trace: []
```

HasContent reports whether the graph has any tier that should be rendered.

### CODE-exporter-upstreamTierLabel-257c99f: upstreamTierLabel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 239
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-downstreamTierLabel-46dba48: downstreamTierLabel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 243
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-tierLabel-1fa0b78: tierLabel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 249
x-reqmd.symbol-kind: function
trace: []
```

tierLabel formats a chain tier header: the bare noun at one level of
distance, otherwise "<noun> · N levels <direction>".

### CODE-exporter-eachChainCard-9f44252: eachChainCard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 259
x-reqmd.symbol-kind: function
trace: []
```

eachChainCard calls fn for every card in the graph's upstream and
downstream tiers (never the current card). Shared by the three card
path-rewriting functions below.

### CODE-exporter-ResolveChainOutputs-b4bf6ab: ResolveChainOutputs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 282
x-reqmd.symbol-kind: function
trace: []
```

ResolveChainOutputs replaces every non-current card's Path — which the
render context seeds with the flat output file name (e.g.
"01-stakeholder-requirements.html") — with the real output path for that
document, as reported by outPath(docDir). Callers know where each page
is actually written (flat into an output dir, or into each document's own
dir), so they supply the mapping. The map is keyed on the card's full
document directory (model.Document.Path), never its leaf name: two documents
may share a leaf name and still resolve to different pages. The current doc
keeps its empty Path so it renders as a same-page card, not a self link.
Relative card paths are then produced by RelativizeChainGraph.

### CODE-exporter-RelativizeChainGraph-fd140dc: RelativizeChainGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 299
x-reqmd.symbol-kind: function
trace: []
```

RelativizeChainGraph rewrites every non-current card's Path to be
relative to baseDir. This is a free function (not a method) so callers
in other packages can use it without exposing the unexported fields
of DocChainGraph. The result feeds an href, so it is slash-separated on
every platform.

### CODE-exporter-BasenameChainGraph-c3014af: BasenameChainGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain.go
x-reqmd.source-line: 313
x-reqmd.symbol-kind: function
trace: []
```

BasenameChainGraph collapses every non-current card's Path to its
basename. Useful when all HTML files are served at a single URL root
(the dev server).

## internal/exporter/docchain\_test.go
### CODE-exporter-makeDoc-967426e: makeDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace: []
```

makeDoc constructs a minimal model.Document with the given path, title and
optional x-reqmd block. Requirements are empty (the chain graph doesn't need
any) and the schema title is the bare title string.

### CODE-exporter-makeXReqmd-f261749: makeXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace: []
```

makeXReqmd is a tiny constructor for XReqmd pointer values.

### CODE-exporter-TestBuildChainGraphSimpleLinear-fdb374a: TestBuildChainGraphSimpleLinear
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-BuildChainGraph-f460196
```

### CODE-exporter-TestBuildChainGraphParallelBranches-fec9442: TestBuildChainGraphParallelBranches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 65
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-BuildChainGraph-f460196
```

### CODE-exporter-TestBuildChainGraphExternalFlag-b8a454c: TestBuildChainGraphExternalFlag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-BuildChainGraph-f460196
```

### CODE-exporter-TestBuildChainGraphCycle-0f31159: TestBuildChainGraphCycle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-BuildChainGraph-f460196
```

### CODE-exporter-TestBuildChainGraphDeeperLevels-ca5d1c3: TestBuildChainGraphDeeperLevels
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-BuildChainGraph-f460196
```

### CODE-exporter-TestBuildChainGraphNoUpstream-8342a2f: TestBuildChainGraphNoUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 166
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-BuildChainGraph-f460196
```

### CODE-exporter-TestResolveAndRelativizeChainOutputs-012d207: TestResolveAndRelativizeChainOutputs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 182
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestResolveChainOutputsUsesFullDocDir-8ecd2af: TestResolveChainOutputsUsesFullDocDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 218
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-ResolveChainOutputs-b4bf6ab
```

TestResolveChainOutputsUsesFullDocDir pins that cards resolve on the full
document directory: two documents sharing a leaf directory name are two
different pages, so a leaf-name lookup would send both cards to one page.

### CODE-exporter-TestRelativizeChainGraphUsesSlashes-25290f9: TestRelativizeChainGraphUsesSlashes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 262
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-RelativizeChainGraph-fd140dc
```

TestRelativizeChainGraphUsesSlashes pins the separator of the relative card
path: it is rendered as an href, so a Windows build must not leak
filepath.Separator into the link.

### CODE-exporter-TestBuildChainGraphAbsoluteSource-efb3731: TestBuildChainGraphAbsoluteSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/docchain_test.go
x-reqmd.source-line: 280
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-BuildChainGraph-f460196
```

TestBuildChainGraphAbsoluteSource pins that an absolute upstream source names
the document directory directly: the chain then agrees with the boundary view
(model.ComputeDocBoundaries) instead of nesting the path under the declaring
document.

## internal/exporter/exporter\_test.go
### CODE-exporter-TestCSVExport-2cda038: TestCSVExport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-CSV-4877f3a
```

### CODE-exporter-TestCSVExportSpecialTypes-8b79af8: TestCSVExportSpecialTypes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 73
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-CSV-4877f3a
```

### CODE-exporter-TestHTMLExportDocChain-b22f386: TestHTMLExportDocChain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 126
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestHTMLExportDocChainExternal-6ed6705: TestHTMLExportDocChainExternal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 238
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestHTMLExportDocChainDeep-aebe84c: TestHTMLExportDocChainDeep
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 289
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestHTMLExportDocChainCrowded-470a28a: TestHTMLExportDocChainCrowded
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 352
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestHTMLExportNoDocLinks-dbc8d25: TestHTMLExportNoDocLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 390
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestCSVExportItems-db45cdc: TestCSVExportItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 417
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-CSV-4877f3a
```

### CODE-exporter-TestCSVExportVerdicts-e321c76: TestCSVExportVerdicts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 450
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-CSV-4877f3a
```

### CODE-exporter-TestCSVExport\_MetaColumnNameCollision-6e0d2f3: TestCSVExport\_MetaColumnNameCollision
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/exporter_test.go
x-reqmd.source-line: 490
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-CSV-4877f3a
```

TestCSVExport_MetaColumnNameCollision: a schema may declare a property named
like a fixed CSV column (`Type`, `Body`, ...). Two identical headers make every
consumer's column selection ambiguous, so the property column is qualified —
without renaming any non-colliding column.

## internal/exporter/html.go
### CODE-exporter-staticFS-5a7bdab: staticFS
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: var
trace: []
```

go:embed static

### CODE-exporter-mustReadStatic-35352d1: mustReadStatic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-VerdictInfo-3d839d7: VerdictInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 51
x-reqmd.symbol-kind: type
trace: []
```

VerdictInfo carries the rolled-up verification verdict for a single
measure: the outcome, a representative source file, the case keys that
contributed (for CSV), and the full evidence list (for HTML).

### CODE-exporter-docTitle-4498ba2: docTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 61
x-reqmd.symbol-kind: function
trace: []
```

docTitle returns the title used for rendering a document page or card:
the parsed file h1 (document title), falling back to the compiled schema's
`$id`/`title` spelling.

### CODE-exporter-faviconSVG-fbc5520: faviconSVG
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 71
x-reqmd.symbol-kind: const
trace: []
```

faviconSVG is the site's brand mark inlined as a data URI, so an exported
page carries an icon without a second file or a network request. The CSS
media query keeps it legible on dark tab bars.

### CODE-exporter-favicon-31df4ba: favicon
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 74
x-reqmd.symbol-kind: var
trace: []
```

favicon is the data URI written into every exported page's <head>.

### CODE-exporter-mermaidCDN-02784fc: mermaidCDN
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-EXP-004
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: const
trace: []
```

mermaidCDN is the pinned Mermaid UMD runtime that a page containing a diagram
loads, and the only external request an exported page ever makes (SW-EXP-004).
The UMD build is used, not the ESM module: ES modules are blocked by CORS on
file://, and an exported tree must open offline. Keep the version in step
with the documentation site's pin.

### CODE-exporter-bodyParser-cc1ffb9: bodyParser
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 87
x-reqmd.symbol-kind: var
trace: []
```

bodyParser and bodyRenderer convert stored body Markdown to HTML. goldmark v2
separates parsing from rendering, so each document body is parsed once and
rendered with the presentation extensions: GitHub alerts, emoji shortcodes,
chroma highlighting, and client-side Mermaid diagrams.

### CODE-exporter-bodyRenderer-d0402f5: bodyRenderer
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: var
trace: []
```

### CODE-exporter-mermaidInitThemed-86e4c20: mermaidInitThemed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 119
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

### CODE-exporter-mermaidInitUpstream-40da68e: mermaidInitUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 119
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

### CODE-exporter-mermaidRuntimeOnce-a0a50a6: mermaidRuntimeOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 119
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

### CODE-exporter-mermaidRuntimeUpstream-e9195a6: mermaidRuntimeUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 119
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

### CODE-exporter-renderMarkdown-c4860fb: renderMarkdown
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-EXP-004
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 133
x-reqmd.symbol-kind: function
trace: []
```

renderMarkdown renders markdown content to safe HTML and reports through
diagram whether it emitted a real Mermaid diagram: the only thing that makes
a page load the pinned runtime (SW-EXP-004). The test is the node the client
renderer draws, a fenced code block whose language is mermaid, so a
```mermaid fence quoted in inline code or nested inside another example is no
diagram and pulls in no external request.

### CODE-exporter-hasMermaidFence-684e246: hasMermaidFence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 152
x-reqmd.symbol-kind: function
trace: []
```

hasMermaidFence reports whether the parse tree holds a fenced code block the
Mermaid client renderer draws. It reads the parsed nodes, never the raw body
text: the same language lookup the renderer does, on the same node kind.

### CODE-exporter-pageBufferSize-7c8ec5e: pageBufferSize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 167
x-reqmd.symbol-kind: const
trace: []
```

pageBufferSize is the buffered-writer size for one exported page.

### CODE-exporter-encodeModelJSON-0c88c9b: encodeModelJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 174
x-reqmd.symbol-kind: function
trace: []
```

encodeModelJSON encodes the shared view model the client renders from. A value
JSON cannot encode (a non-finite YAML float such as `.nan` or `.inf`) fails the
page instead of emitting an empty model: the client would render a page whose
table, trace and coverage views are silently blank. It runs before any page
byte is written, so a failure leaves the caller's writer untouched.

### CODE-exporter-renderModelJSON-0b90809: renderModelJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 183
x-reqmd.symbol-kind: function
trace: []
```

renderModelJSON writes the pre-encoded view model.

### CODE-exporter-renderScript-f1c838d: renderScript
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 187
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-formatAttrLabel-8be58cc: formatAttrLabel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 195
x-reqmd.symbol-kind: function
trace: []
```

formatAttrLabel converts a snake_case or kebab-case attribute name to
a human-readable title-case label (e.g. "disposition-reason" → "Disposition Reason").

### CODE-exporter-attrLinkRe-8fd4d38: attrLinkRe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: var
trace: []
```

attrLinkRe matches the linkable spans of an attribute value, in order:
http(s) URLs, mailto: links, then bare emails. The body classes are ASCII and
exclude the markup delimiters, so a hostile value cannot extend a match into
an attribute; the boundary guards live in linkifyAttrText.

### CODE-exporter-linkifyAttrText-ffa9ad0: linkifyAttrText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 218
x-reqmd.symbol-kind: function
trace: []
```

linkifyAttrText escapes s and links its URL and email spans. Matching runs on
the raw string and each span is escaped exactly once, so a query `&` becomes
one `&amp;` and a quote in the value closes the attribute instead of opening
a second one.

### CODE-exporter-trimAttrLinkTrail-ee897fb: trimAttrLinkTrail
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 253
x-reqmd.symbol-kind: function
trace: []
```

trimAttrLinkTrail drops the sentence punctuation and unmatched closing
brackets a URL picks up from surrounding prose, keeping balanced pairs such
as a Wikipedia-style Foo_(bar).

### CODE-exporter-attrLinkAllowed-4c5116b: attrLinkAllowed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 275
x-reqmd.symbol-kind: function
trace: []
```

attrLinkAllowed applies the boundaries a regexp without lookaround cannot: no
link inside a word, and no bare email inside a path or an SSH remote
(git@host:org/repo), where it is an address no reader can click.

### CODE-exporter-isHTTPAttrLink-2994df9: isHTTPAttrLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 292
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-isASCIIAlnum-d4f0568: isASCIIAlnum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 296
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-maxAttrDepth-e362968: maxAttrDepth
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 302
x-reqmd.symbol-kind: const
trace: []
```

Attribute value rendering limits: long arrays and deeply nested compounds
fold into <details> so one attribute cannot own the card.

### CODE-exporter-maxAttrFoldDepth-8bfa241: maxAttrFoldDepth
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 302
x-reqmd.symbol-kind: const
trace: []
```

Attribute value rendering limits: long arrays and deeply nested compounds
fold into <details> so one attribute cannot own the card.

### CODE-exporter-maxAttrInlineItems-905e202: maxAttrInlineItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 302
x-reqmd.symbol-kind: const
trace: []
```

Attribute value rendering limits: long arrays and deeply nested compounds
fold into <details> so one attribute cannot own the card.

### CODE-exporter-maxAttrTableCols-fe8f362: maxAttrTableCols
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 302
x-reqmd.symbol-kind: const
trace: []
```

Attribute value rendering limits: long arrays and deeply nested compounds
fold into <details> so one attribute cannot own the card.

### CODE-exporter-formatAttrHTML-1cde9fb: formatAttrHTML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 313
x-reqmd.symbol-kind: function
trace: []
```

formatAttrHTML renders an attribute value as static HTML for the card grid.
No JavaScript is involved, so it also prints and works from file://.

### CODE-exporter-formatAttrValue-45bc887: formatAttrValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 318
x-reqmd.symbol-kind: function
trace: []
```

formatAttrValue renders one attribute value at nesting depth depth.

### CODE-exporter-attrSliceKind-ef98c4b: attrSliceKind
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 379
x-reqmd.symbol-kind: type
trace: []
```

attrSliceKind classifies an array so the renderer picks one shape for it.

### CODE-exporter-sliceAllObject-48c2c18: sliceAllObject
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 381
x-reqmd.symbol-kind: const
trace: []
```

### CODE-exporter-sliceAllScalar-dc90e8f: sliceAllScalar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 381
x-reqmd.symbol-kind: const
trace: []
```

### CODE-exporter-sliceMixed-b3618f7: sliceMixed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 381
x-reqmd.symbol-kind: const
trace: []
```

### CODE-exporter-classifySlice-8dec176: classifySlice
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 389
x-reqmd.symbol-kind: function
trace: []
```

classifySlice reports whether every item is a scalar, every item is a map, or
the array mixes shapes (nested arrays count as neither).

### CODE-exporter-attrColumns-41b0df0: attrColumns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 412
x-reqmd.symbol-kind: function
trace: []
```

attrColumns returns the sorted union of keys across a slice of maps.

### CODE-exporter-attrPillsHTML-5f89fa2: attrPillsHTML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 425
x-reqmd.symbol-kind: function
trace: []
```

attrPillsHTML renders a slice of scalars as inline pills.

### CODE-exporter-attrMapHTML-7819f40: attrMapHTML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 448
x-reqmd.symbol-kind: function
trace: []
```

attrMapHTML renders one object as a nested definition list. Keys stay raw:
patternProperties keys (de, en) and CLI filter paths must match literally.

### CODE-exporter-attrTableHTML-e18565e: attrTableHTML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 469
x-reqmd.symbol-kind: function
trace: []
```

attrTableHTML renders a slice of objects as a table over the union of keys.
The wrapper scrolls horizontally on screen and keeps the print rule for a
closed <details> from forcing display:block onto the table.

### CODE-exporter-isFlatObjectSlice-3cd2a14: isFlatObjectSlice
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 497
x-reqmd.symbol-kind: function
trace: []
```

isFlatObjectSlice reports whether every item is an object and every value
renders inline, the only shape a table cell can hold without floating a box
of its own inside a borderless cell.

### CODE-exporter-attrItemsHTML-777cf5e: attrItemsHTML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 515
x-reqmd.symbol-kind: function
trace: []
```

attrItemsHTML renders a slice of objects as stacked blocks: the shape for
items too wide or too nested for a table. It keeps the caller's depth, so
swapping a table for blocks costs no nesting level and hides nothing.

### CODE-exporter-attrListHTML-2841c10: attrListHTML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 533
x-reqmd.symbol-kind: function
trace: []
```

attrListHTML renders a slice of mixed shapes as a bullet list.

### CODE-exporter-attrFoldHTML-f0b8193: attrFoldHTML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 544
x-reqmd.symbol-kind: function
trace: []
```

attrFoldHTML wraps a compound value in a native disclosure.

### CODE-exporter-attrJSONFallbackHTML-fe42700: attrJSONFallbackHTML
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 549
x-reqmd.symbol-kind: function
trace: []
```

attrJSONFallbackHTML is the terminal rendering for values too deep to expand.

### CODE-exporter-isBlockAttrValue-884a30d: isBlockAttrValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 559
x-reqmd.symbol-kind: function
trace: []
```

isBlockAttrValue reports whether a value renders as a block element, so the
grid row spans both columns instead of squeezing it beside its label.

### CODE-exporter-renderChainGraph-ec41759: renderChainGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 574
x-reqmd.symbol-kind: function
trace: []
```

renderChainGraph writes the Document Stack chain as HTML to b.
The output is pure HTML/CSS — no JavaScript.

### CODE-exporter-renderChainZone-347b221: renderChainZone
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 596
x-reqmd.symbol-kind: function
trace: []
```

renderChainZone writes one horizontal zone (upstream or downstream)
with its header and stacked tiers.

### CODE-exporter-renderChainSeparator-dfd1416: renderChainSeparator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 614
x-reqmd.symbol-kind: function
trace: []
```

renderChainSeparator writes the chevron rule between chain zones.

### CODE-exporter-renderChainCard-92666bd: renderChainCard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html.go
x-reqmd.source-line: 623
x-reqmd.symbol-kind: function
trace: []
```

renderChainCard writes one <a> (or <span> for the current doc) card.

## internal/exporter/html\_test.go
### CODE-exporter-graphFor-42f8551: graphFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: function
trace: []
```

graphFor builds the requirement graph the views read their state from.

### CODE-exporter-filteredGraph-590dbb7: filteredGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: function
trace: []
```

filteredGraph builds the same graph with an active --filter view holding
exactly keep. A nil keep means unfiltered.

### CODE-exporter-exportPage-753db53: exportPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: function
trace: []
```

exportPage renders one document without a graph and returns the HTML.

### CODE-exporter-exportPageGraph-b07f7c1: exportPageGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 46
x-reqmd.symbol-kind: function
trace: []
```

exportPageGraph renders one document against a graph and returns the HTML.

### CODE-exporter-pageModelOf-5578d77: pageModelOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 56
x-reqmd.symbol-kind: function
trace: []
```

pageModelOf extracts and decodes the embedded page model.

### CODE-exporter-basicDoc-20af48e: basicDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestHTMLExport-ea186e5: TestHTMLExport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestHTMLExportSectionFolderWrapsChildren-7b2c3da: TestHTMLExportSectionFolderWrapsChildren
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 180
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportSectionFolderWrapsChildren pins the folder contract: a section
with children is a collapsible details block that actually contains them, so
clicking the summary folds the content.

### CODE-exporter-TestHTMLExportRequirementChildrenGrouped-cdfe3af: TestHTMLExportRequirementChildrenGrouped
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 211
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportRequirementChildrenGrouped pins that a requirement's children
(methods, sub-requirements, doc sections) sit in one container after it, so
the content frame shows the same hierarchy as the outline.

### CODE-exporter-TestHTMLExportHeaderEyebrow-fadd28b: TestHTMLExportHeaderEyebrow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 249
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportHeaderEyebrow pins the document identity line above the title.

### CODE-exporter-TestHTMLExportOfflineContent-8b4836d: TestHTMLExportOfflineContent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 262
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportOfflineContent is the Phase 0/1 regression guard: primary
content is visible by default, and nothing loads from a CDN.

### CODE-exporter-TestHTMLExportHTMLEscaping-3a09054: TestHTMLExportHTMLEscaping
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 292
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestHTMLExportModelIsHTMLSafe-a5d99de: TestHTMLExportModelIsHTMLSafe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 323
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportModelIsHTMLSafe pins that author-controlled values in the
embedded JSON cannot break out of the script element.

### CODE-exporter-TestHTMLExportModelOmitsBodies-42a84a0: TestHTMLExportModelOmitsBodies
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 349
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportModelOmitsBodies verifies the duplicate-data fix: the reading
view is the only representation of requirement prose.

### CODE-exporter-TestHTMLExportTraceAttributeNotInGrid-76c925c: TestHTMLExportTraceAttributeNotInGrid
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 366
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestHTMLExportArrayPillsAndNestedObjects-145c708: TestHTMLExportArrayPillsAndNestedObjects
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 379
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestHTMLExport\_ToolbarOmittedFiltersNote-932bfdc: TestHTMLExport\_ToolbarOmittedFiltersNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 422
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestFormatAttrHTML\_ArrayOfObjects-06abbe0: TestFormatAttrHTML\_ArrayOfObjects
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 479
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-formatAttrHTML-1cde9fb
```

TestFormatAttrHTML_ArrayOfObjects verifies a flat array of objects renders as
a table over the sorted union of keys, with markers for absent cells.

### CODE-exporter-TestFormatAttrHTML\_NestedObjectArray-57c4db1: TestFormatAttrHTML\_NestedObjectArray
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 506
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-formatAttrHTML-1cde9fb
```

TestFormatAttrHTML_NestedObjectArray verifies that an array whose items carry
nested objects renders as stacked blocks, never as a table with a box floating
inside a cell.

### CODE-exporter-TestFormatAttrHTML\_StackedObjectArray-36f613b: TestFormatAttrHTML\_StackedObjectArray
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 535
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-formatAttrHTML-1cde9fb
```

TestFormatAttrHTML_StackedObjectArray covers the shapes that reach the stacked
block renderer: nesting, recursion, too many columns, an empty item beside a
nested one, and folding past the inline limit.

### CODE-exporter-TestLinkifyAttrText-216a4b0: TestLinkifyAttrText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 593
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-linkifyAttrText-ffa9ad0
```

TestLinkifyAttrText covers the link grammar: what becomes an anchor, what the
anchor says, what stays inert, and that a hostile value cannot escape an
attribute.

### CODE-exporter-TestFormatAttrHTML\_LinksOnlyInValues-83fdafa: TestFormatAttrHTML\_LinksOnlyInValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 652
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-formatAttrHTML-1cde9fb
```

TestFormatAttrHTML_LinksOnlyInValues verifies links land in scalar values,
pills, table cells and map values, and never in a key or a column head.

### CODE-exporter-TestHTMLExport\_StackedItemsAndLinksAreServerRendered-6cd5389: TestHTMLExport\_StackedItemsAndLinksAreServerRendered
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 686
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExport_StackedItemsAndLinksAreServerRendered proves the exported page
itself carries the stacked blocks and the anchor, so print and a no-JS reader
keep both.

### CODE-exporter-TestFormatAttrHTML\_MixedAndNestedArrays-b428bf5: TestFormatAttrHTML\_MixedAndNestedArrays
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 713
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-formatAttrHTML-1cde9fb
```

TestFormatAttrHTML_MixedAndNestedArrays covers the shapes that are neither a
scalar list nor a table: mixed items, nested arrays, and empty objects.

### CODE-exporter-nestedAttrMap-b2bc57c: nestedAttrMap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 736
x-reqmd.symbol-kind: function
trace: []
```

nestedAttrMap builds a map tree depth levels deep, one key per level.

### CODE-exporter-TestFormatAttrHTML\_FoldingAndDepthCap-b841a15: TestFormatAttrHTML\_FoldingAndDepthCap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 747
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-formatAttrHTML-1cde9fb
```

TestFormatAttrHTML_FoldingAndDepthCap verifies long arrays fold, deep trees
fold once, and runaway nesting degrades to a JSON fallback instead of
recursing without bound.

### CODE-exporter-TestFormatAttrHTML\_EscapesAndRawPatternKeys-b5a27a5: TestFormatAttrHTML\_EscapesAndRawPatternKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 776
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-formatAttrHTML-1cde9fb
```

TestFormatAttrHTML_EscapesAndRawPatternKeys verifies attribute HTML escapes
hostile content while patternProperties keys keep their literal spelling.

### CODE-exporter-TestHTMLExport\_BlockRowModifierAndUndeclaredObject-d083eff: TestHTMLExport\_BlockRowModifierAndUndeclaredObject
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 810
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExport_BlockRowModifierAndUndeclaredObject verifies a compound
attribute spans the grid even when it is undeclared.

### CODE-exporter-TestHTMLExportItems-820ff8f: TestHTMLExportItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 829
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestHTMLExport\_UndeclaredAttributeRendered-7cd4750: TestHTMLExport\_UndeclaredAttributeRendered
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 877
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExport_UndeclaredAttributeRendered verifies undeclared attributes
still render (flagged) and feed the filter menu.

### CODE-exporter-TestHTMLExportTraceLinkState-864d49b: TestHTMLExportTraceLinkState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 916
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportTraceLinkState checks pins, versions, and link health in the
shared model and the server-rendered links.

### CODE-exporter-TestHTMLExportDownstreamLinkDirection-1c8effe: TestHTMLExportDownstreamLinkDirection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 973
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportDownstreamLinkDirection pins that a requirement's inbound
links appear as Down (who traces to it), never as Up.

### CODE-exporter-TestMatrixTooltipDirection-ff8c0eb: TestMatrixTooltipDirection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1014
x-reqmd.symbol-kind: function
trace: []
```

TestMatrixTooltipDirection pins the client's direction-specific matrix
tooltip, the regression from the old downstream matrix.

### CODE-exporter-TestHTMLExportCoverageStates-20de61d: TestHTMLExportCoverageStates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1027
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportCoverageStates checks that coverage comes from graph
semantics, not link presence: a draft downstream does not cover.

### CODE-exporter-TestHTMLExportNoVerdictIsFirstClass-5de0635: TestHTMLExportNoVerdictIsFirstClass
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1062
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportNoVerdictIsFirstClass verifies unverified eligible measures
show a no-verdict chip and are marked eligible in the model, so the client
denominator includes them.

### CODE-exporter-TestHTMLExportEvidenceList-248536c: TestHTMLExportEvidenceList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1104
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportEvidenceList keeps the rolled-up evidence rendering.

### CODE-exporter-TestHTMLExportLargeDocumentBound-184d97b: TestHTMLExportLargeDocumentBound
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1135
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportLargeDocumentBound guards against quadratic hidden markup:
a large document's output grows linearly and emits no matrix/table DOM.

### CODE-exporter-TestProjectIndex-5f32171: TestProjectIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1177
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-ProjectIndex-cbf0bb1
```

TestProjectIndex checks the project home page content and queues.

### CODE-exporter-TestProjectIndexImportedGroups-088cb29: TestProjectIndexImportedGroups
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1225
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-ProjectIndex-cbf0bb1
```

TestProjectIndexImportedGroups pins the imported-document presentation: one
folded group per import origin, the zero-requirement umbrella folded into the
group summary (not a row), a hide-imported toggle, and imported queue rows
tagged so the toggle can drop them.

### CODE-exporter-TestHTMLExportMermaidDiagram-1448465: TestHTMLExportMermaidDiagram
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1290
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

### CODE-exporter-TestHTMLExportAlert-1fcb599: TestHTMLExportAlert
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1332
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportAlert covers the extension that replaced fenced divs: a GitHub
alert block in a body renders as a styled callout with its kind-specific
class, not as a plain blockquote.

### CODE-exporter-TestHTMLExportMermaidNoFalsePositive-62244b5: TestHTMLExportMermaidNoFalsePositive
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-EXP-004
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1355
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportMermaidNoFalsePositive pins SW-EXP-004 for the cases where the
body text mentions a mermaid fence but renders no diagram: the runtime is
loaded for a fenced mermaid block the renderer draws, never for text that
only spells the fence out (an inline code span, or a fence nested inside
another example).

### CODE-exporter-TestHTMLExportMermaidFenceForms-15446b0: TestHTMLExportMermaidFenceForms
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1373
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportMermaidFenceForms pins that every fence form the renderer draws
a diagram for still loads the runtime: a tilde fence, a longer fence, and an
info string with a leading space.

### CODE-exporter-TestRenderDocPageIndexHref-ede4224: TestRenderDocPageIndexHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1392
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-RenderDocPage-e9b71bb
```

TestRenderDocPageIndexHref pins the app-bar brand link. The default
per-document-directory layout writes the page one level below the project
home, so the page has to carry the caller's relative href; without one the
renderer keeps the sibling literal that serve and export -o rely on.

### CODE-exporter-TestHTMLExportFilteredTraceTargets-96fd547: TestHTMLExportFilteredTraceTargets
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1418
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportFilteredTraceTargets pins L5-03: a trace target that resolved
in the full tree but sits outside the --filter view has no anchor on any
exported page. It must render as a non-clickable "excluded by filter" span
and keep Resolved true, so neither the coverage view nor the client counts it
as a broken reference, while a genuinely unresolved ref stays link--broken.

### CODE-exporter-TestProjectIndexFilterScope-d0edc39: TestProjectIndexFilterScope
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1497
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-ProjectIndex-cbf0bb1
```

TestProjectIndexFilterScope pins that the project home describes the exported
view: a filtered-out requirement gets no queue row and no catalog count, so
nothing on the home page links to an anchor the filtered export never writes.

### CODE-exporter-TestHTMLExportMultiFileH1Section-29ce97a: TestHTMLExportMultiFileH1Section
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1549
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExportMultiFileH1Section covers a document merged from several .md
files: the first file's h1 is the title, a later file's h1 is a level-1
section. The untitled preamble still renders in the body but must not produce
an empty outline entry, and the section's children nest one heading level
below it.

### CODE-exporter-TestHTMLExport\_NonJSONAttrReturnsError-e1bbdaf: TestHTMLExport\_NonJSONAttrReturnsError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1616
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExport_NonJSONAttrReturnsError: a non-finite YAML float (.nan, .inf) is
not JSON. The model encoder used to discard json.Marshal's error and emit an
empty <script id="req-model"></script>, which left the client rendering
silently blank table, trace and coverage views.

### CODE-exporter-countingWriter-afa28d0: countingWriter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1636
x-reqmd.symbol-kind: type
trace: []
```

countingWriter counts the bytes a render pushes into it and keeps none.

#### CODE-exporter-Write-8d2e347: Write
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1638
x-reqmd.symbol-kind: method
trace: []
```

### CODE-exporter-TestHTMLExport\_NonJSONAttrWritesNothing-17304f1: TestHTMLExport\_NonJSONAttrWritesNothing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1646
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExport_NonJSONAttrWritesNothing: the page model is encoded before the
page head reaches the writer, so a failed render streams no partial page to a
caller that resolves an error by writing out what it got.

### CODE-exporter-TestHTMLExport\_FilterCheckboxEscapesCR-4b5b2be: TestHTMLExport\_FilterCheckboxEscapesCR
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/html_test.go
x-reqmd.source-line: 1668
x-reqmd.symbol-kind: function
trace: []
```

TestHTMLExport_FilterCheckboxEscapesCR: HTML normalizes a raw carriage return
in an attribute value to a line feed, so a filter chip whose value contains one
never matched the JSON model's value. The checkbox value keeps it as a
character reference.

## internal/exporter/json.go
### CODE-exporter-JSON-210eb34: JSON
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

#### CODE-exporter-SetVerdicts-7642e8a: SetVerdicts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: method
trace: []
```

SetVerdicts stores verification verdicts for JSON export, mirroring CSV.

#### CODE-exporter-ExportRequirements-0cdaae2: ExportRequirements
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

#### CODE-exporter-ExportTraces-87ecca4: ExportTraces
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

#### CODE-exporter-ExportResults-d7ba418: ExportResults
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

#### CODE-exporter-ExportFindings-1e3ee58: ExportFindings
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

### CODE-exporter-promotedAttrs-6e2ebea: promotedAttrs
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

### CODE-exporter-jsonRequirement-5e44e8f: jsonRequirement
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

### CODE-exporter-jsonTrace-7a728a5: jsonTrace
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

### CODE-exporter-jsonCase-0ceebc8: jsonCase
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

### CODE-exporter-jsonResult-21d5a0d: jsonResult
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: type
trace: []
```

jsonResult is one row of results.ndjson: one rolled-up measure verdict.

### CODE-exporter-jsonFinding-13fc831: jsonFinding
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

### CODE-exporter-remainingAttrs-dbbe94e: remainingAttrs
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

### CODE-exporter-jsonVersion-ca75da8: jsonVersion
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json.go
x-reqmd.source-line: 313
x-reqmd.symbol-kind: function
trace: []
```

jsonVersion renders the `version` attribute as a decimal string so the
column has one type regardless of the YAML scalar, or null when absent.

## internal/exporter/json\_test.go
### CODE-exporter-jsonDocs-2b7e0bb: jsonDocs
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

### CODE-exporter-jsonOrdinals-4072e66: jsonOrdinals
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

### CODE-exporter-encodeRows-d3b8475: encodeRows
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-TestJSONExportRequirements-57bc282: TestJSONExportRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 138
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-JSON-210eb34
```

### CODE-exporter-TestJSONExportTraces-5ab6144: TestJSONExportTraces
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 217
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-JSON-210eb34
```

### CODE-exporter-TestJSONExportFindings-e5864f8: TestJSONExportFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 281
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-JSON-210eb34
```

### CODE-exporter-TestJSONExportOrdinalStableUnderFilter-5d17068: TestJSONExportOrdinalStableUnderFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 324
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-JSON-210eb34
```

### CODE-exporter-TestJSONExportDeterministic-4e5c108: TestJSONExportDeterministic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 352
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-JSON-210eb34
```

### CODE-exporter-TestJSONExportStableColumns-7e6119c: TestJSONExportStableColumns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 385
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-JSON-210eb34
```

### CODE-exporter-TestJSONExportResults-8dd3038: TestJSONExportResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 461
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-JSON-210eb34
```

### CODE-exporter-TestJSONExportResults\_ScopedToFilter-e23824e: TestJSONExportResults\_ScopedToFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 511
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-JSON-210eb34
```

TestJSONExportResults_ScopedToFilter pins the results table to the same
view as the requirement table it joins. A measure the --filter excludes has
no requirements row, so emitting its verdict would give a warehouse join an
orphan row.

### CODE-exporter-TestJSONExportResultsWithoutResults-dde095a: TestJSONExportResultsWithoutResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 537
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-JSON-210eb34
```

### CODE-exporter-TestJSONExportRequirements\_NonStringVerifyPreserved-e61cdb2: TestJSONExportRequirements\_NonStringVerifyPreserved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/json_test.go
x-reqmd.source-line: 556
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-JSON-210eb34
```

TestJSONExportRequirements_NonStringVerifyPreserved: `verify` is promoted to a
top-level string column, but only a string value has one. A list of
verification methods (verify: [test, inspection]) used to be dropped from both
the column and the attrs envelope, so the export lost the data outright.

## internal/exporter/model.go
### CODE-exporter-filterSet-116d20c: filterSet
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

### CODE-exporter-traceLink-902a08b: traceLink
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

#### CODE-exporter-href-13b9bd2: href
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

### CODE-exporter-pageNode-1d781d9: pageNode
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

### CODE-exporter-pageDocMeta-f12c074: pageDocMeta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 68
x-reqmd.symbol-kind: type
trace: []
```

pageDocMeta carries the document facts the client toolbar and views show.

### CODE-exporter-pageQueue-8ec7a1c: pageQueue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: type
trace: []
```

pageQueue is one actionable exception queue the document view renders. The
client groups the filtered requirements by membership; the membership, the
note wording, and the explanation all come from projectQueueSpecs.

### CODE-exporter-pageModel-86c2446: pageModel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 92
x-reqmd.symbol-kind: type
trace: []
```

pageModel is the single view model for one exported document page. Every
analytical view, count, aggregate, and outline is derived from it, and the
filters are the only filtering input.

### CODE-exporter-coverageLabels-780347f: coverageLabels
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 106
x-reqmd.symbol-kind: var
trace: []
```

coverageLabels is the chip text for every coverage state, so the client does
not keep its own copy of the vocabulary.

### CODE-exporter-renderData-77ae77e: renderData
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 115
x-reqmd.symbol-kind: type
trace: []
```

renderData is the single O(n) intermediate produced by buildRenderData: it
powers the server-rendered TOC, the filter menus, and the view model.

### CODE-exporter-buildRenderData-e6e8856: buildRenderData
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 131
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

### CODE-exporter-buildPageModel-c285b4e: buildPageModel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 190
x-reqmd.symbol-kind: function
trace: []
```

buildPageModel turns the document tree and the graph's query surface into the
shared view model. resolveLink maps a requirement ID to a cross-document
href; a nil resolver yields same-page fragments. propOrder is the schema
property order used to order the table's attribute columns.

### CODE-exporter-sectionSlug-a859f7e: sectionSlug
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 207
x-reqmd.symbol-kind: function
trace: []
```

sectionSlug turns a section title into a stable DOM anchor: lowercase ASCII
letters and digits, runs of anything else collapsed to a single hyphen. An
untitled section (the document preamble) becomes "sec-preamble".

### CODE-exporter-pageMeta-17405bc: pageMeta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 236
x-reqmd.symbol-kind: function
trace: []
```

pageMeta fills the document-level model fields.

### CODE-exporter-modelHref-9521b8a: modelHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 262
x-reqmd.symbol-kind: function
trace: []
```

modelHref resolves cross-document links for the model, falling back to an
empty href (the client uses the same-page anchor).

### CODE-exporter-pageNodeFor-04547bc: pageNodeFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 273
x-reqmd.symbol-kind: function
trace: []
```

pageNodeFor converts one content node, attaching graph-derived state for
requirement nodes.

### CODE-exporter-pageQueues-9d40a9d: pageQueues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 308
x-reqmd.symbol-kind: function
trace: []
```

pageQueues projects the project-home queue specs into the document view
model, so the client renders the same titles, explanations, and filters.

### CODE-exporter-attributeColumns-0320a2d: attributeColumns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 325
x-reqmd.symbol-kind: function
trace: []
```

attributeColumns returns every attribute present on at least one
requirement, in schema property order followed by undeclared extras A→Z.
`trace` and `status` are excluded: both have dedicated presentation
(trace link columns and the status chip/column).

### CODE-exporter-attrsForModel-78c252a: attrsForModel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 359
x-reqmd.symbol-kind: function
trace: []
```

attrsForModel copies a requirement's attributes for the client model,
dropping `trace` (represented by the Up links).

### CODE-exporter-nodeFacts-0ffa10d: nodeFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 376
x-reqmd.symbol-kind: type
trace: []
```

nodeFacts is what one requirement reads from the graph for its card and its
model row: the coverage conclusion, the verification roll-up, and the trace
links. It is a read of the query surface, not a cached analysis.

### CODE-exporter-factsAt-4a7d224: factsAt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 385
x-reqmd.symbol-kind: function
trace: []
```

factsAt reads one requirement's facts from the graph. withDown adds the
reverse links, which only the document views render.

### CODE-exporter-lookupNode-ef8c648: lookupNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 402
x-reqmd.symbol-kind: function
trace: []
```

lookupNode resolves a requirement ID to its graph node, reporting false when
there is no graph or the ID is unknown.

### CODE-exporter-upstreamLinks-318c688: upstreamLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 413
x-reqmd.symbol-kind: function
trace: []
```

upstreamLinks reads a requirement's declared trace refs as the views present them:
a link to an authored requirement keeps its target's title and href, an
unresolved one stays visible as a broken ref, and a link that points at
evidence (a synthetic node) is dropped. The slice is always non-nil.

### CODE-exporter-downLinks-d86652b: downLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 447
x-reqmd.symbol-kind: function
trace: []
```

downLinks mirrors every inbound trace link into its target's downstream list,
keeping the authored pin and its health, sorted by source ID so the output is
deterministic.

### CODE-exporter-pageHref-5993ea4: pageHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 485
x-reqmd.symbol-kind: function
trace: []
```

pageHref resolves a target's cross-document href for the model. A same-page
fragment needs no href: the client and the card fall back to it.

### CODE-exporter-missFroms-c7a58df: missFroms
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 497
x-reqmd.symbol-kind: function
trace: []
```

missFroms splits the unmet expectations behind a missing or unresolved
conclusion into the known sources and the unknown ones.

### CODE-exporter-sortedKeys-081ec53: sortedKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/model.go
x-reqmd.source-line: 509
x-reqmd.symbol-kind: function
trace: []
```

sortedKeys returns the keys of a string-keyed map in sorted order.

## internal/exporter/outpath.go
### CODE-exporter-CSVSuffix-a96a62f: CSVSuffix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: const
trace: []
```

File-name suffixes of the exported per-document files. The name is the
document directory's leaf verbatim, so it may carry URL syntax ("a#b",
"a?x=1", "a%b"); every href built from it goes through PageHref.

### CODE-exporter-PageSuffix-075ae60: PageSuffix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: const
trace: []
```

File-name suffixes of the exported per-document files. The name is the
document directory's leaf verbatim, so it may carry URL syntax ("a#b",
"a?x=1", "a%b"); every href built from it goes through PageHref.

### CODE-exporter-OutputPaths-a85ac6d: OutputPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 28
x-reqmd.symbol-kind: function
trace: []
```

OutputPaths returns the exported page file name (no directory) for every
document directory.

The plain `<leaf>-requirements.html` name is kept whenever every document
leaf name is unique, so existing exports stay byte-identical. A leaf name
shared by several documents disambiguates with the shortest unique run of
parent path segments joined by "-" (spec §3.5).

### CODE-exporter-CSVOutputPaths-e2fb33d: CSVOutputPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: function
trace: []
```

CSVOutputPaths returns the exported CSV file name (no directory) for every
document directory, disambiguated exactly like OutputPaths. A flat output
directory would otherwise let two documents whose directories share a leaf
name overwrite each other, losing one document's rows at exit 0.

### CODE-exporter-outputPaths-b85cd8d: outputPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-uniqueOutputPath-cbc5523: uniqueOutputPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 76
x-reqmd.symbol-kind: function
trace: []
```

uniqueOutputPath picks the shortest parent-segment suffix of dir that names
no other output file.

### CODE-exporter-PageOutputPath-c14f3cf: PageOutputPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: function
trace: []
```

PageOutputPath is the paginated page file name for page p (1-based). Page 1
keeps the document's own file name so every existing link still resolves.

### CODE-exporter-DocSlug-52ca047: DocSlug
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 108
x-reqmd.symbol-kind: function
trace: []
```

DocSlug is the document's output name without the page suffix, i.e. the
value RenderHooks.PageURL receives.

### CODE-exporter-PageHref-d27fe84: PageHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/outpath.go
x-reqmd.source-line: 121
x-reqmd.symbol-kind: function
trace: []
```

PageHref encodes an output path for use as an href: one PathEscape per
segment, so a name the browser would otherwise split on its own syntax
("a#b" reads as a fragment, "a?x=1" as a query, "a%b" as a broken escape)
stays one path segment. It is the identity on [A-Za-z0-9._~-], so ordinary
ASCII exports keep their byte-identical hrefs, and it keeps ".." intact for
the relative links between a page, its siblings and the project root.

Only hrefs are encoded. The file names themselves stay raw, on disk and in
every map keyed on them.

## internal/exporter/pages.go
### CODE-exporter-DefaultPageSize-5ce9675: DefaultPageSize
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

### CODE-exporter-DefaultPaginationThreshold-d299dae: DefaultPaginationThreshold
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

### CODE-exporter-RenderHooks-208bf5e: RenderHooks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: type
trace: []
```

RenderHooks parameterizes the shared page renderer so `export html` and
`reqmd serve` render from the same code with different URL and data sources.

#### CODE-exporter-threshold-3fae283: threshold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: method
trace: []
```

threshold is the requirement count above which a document paginates.

#### CODE-exporter-pageSize-e6274ba: pageSize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: method
trace: []
```

pageSize is the requirement count one paginated page holds.

#### CODE-exporter-paginate-2d91179: paginate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 80
x-reqmd.symbol-kind: method
trace: []
```

paginate is the page count above the threshold, independent of their size.

#### CODE-exporter-Paginates-8f3fc9e: Paginates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 86
x-reqmd.symbol-kind: method
trace: []
```

Paginates reports whether a tree with reqCount requirements renders as multiple
pages under these hooks.

### CODE-exporter-DocPageSpec-3c4b8b8: DocPageSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 90
x-reqmd.symbol-kind: type
trace: []
```

DocPageSpec is everything one document page render needs. Page is 1-based;
a document below the pagination threshold renders as exactly one page.

### CODE-exporter-docPage-e8fdaaf: docPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: type
trace: []
```

docPage is one page's slice of a document: whole top-level subtrees, in
document order.

### CODE-exporter-documentPages-156979d: documentPages
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 121
x-reqmd.symbol-kind: function
trace: []
```

documentPages slices a document into render pages. Below the threshold — and
for a document that is empty — it returns the document's own node slice in a
single page, so the render path stays byte-identical.

### CODE-exporter-PageCountFor-047f237: PageCountFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 150
x-reqmd.symbol-kind: function
trace: []
```

PageCountFor reports how many pages a document with count requirements
paginates into under these hooks, so a caller that keys anything on a page
number asks the renderer's own pagination rule instead of trusting the
requested value. Exact for PageByRank pagination, the mode serve renders in.

### CODE-exporter-rankPages-b3ab94c: rankPages
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 161
x-reqmd.symbol-kind: function
trace: []
```

rankPages slices a document into pages of exactly `size` requirements in
document rank order. A section that spans a page boundary keeps its heading on
both pages, pruned to that page's requirements.

### CODE-exporter-clampPage-9e9897a: clampPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 175
x-reqmd.symbol-kind: function
trace: []
```

clampPage keeps the nodes whose requirement rank falls in [lo, hi). A
requirement node is kept whole, a section keeps a shallow copy pruned to the
page, and a node without requirements belongs to the page its position falls
on. base is the rank of the first node in nodes.

### CODE-exporter-PageOf-8a55774: PageOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 200
x-reqmd.symbol-kind: function
trace: []
```

PageOf is the 1-based page a node renders on under the hooks' pagination.
Below the threshold every node is on page 1; a paginated serve document is
sliced by requirement rank, so the answer is one division.

### CODE-exporter-treeRequirements-3687d3e: treeRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 210
x-reqmd.symbol-kind: function
trace: []
```

treeRequirements counts the requirement nodes rooted at n.

### CODE-exporter-DocPageCount-7fd1af6: DocPageCount
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 226
x-reqmd.symbol-kind: function
trace: []
```

DocPageCount returns how many pages a document renders as under hooks.

### CODE-exporter-DocumentPages-bac51fd: DocumentPages
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 233
x-reqmd.symbol-kind: function
trace: []
```

DocumentPages returns the requirement IDs of every page of a document, in
page order, so a caller can map an ID to the page file that holds it without
re-deriving the slicing.

### CODE-exporter-RenderDocPage-e9b71bb: RenderDocPage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 249
x-reqmd.symbol-kind: function
trace: []
```

RenderDocPage writes page spec.Page of a document. It is the single document
renderer: `export html` writes each page to its own file and `serve` renders
the requested page on demand.

### CODE-exporter-renderPager-568e715: renderPager
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 350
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

### CODE-exporter-pagerCSS-f2276bc: pagerCSS
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 374
x-reqmd.symbol-kind: const
trace: []
```

pagerCSS styles the pagination row of a paginated document page.

### CODE-exporter-renderSearchIndexScript-dbf11b9: renderSearchIndexScript
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 384
x-reqmd.symbol-kind: function
trace: []
```

renderSearchIndexScript references the export's cross-document index. The
index is written once at the export root, so each page derives the path from
its own link to index.html. serve carries a live endpoint instead and never
emits or references the file.

### CODE-exporter-DocDisplayTitle-e057b4c: DocDisplayTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 394
x-reqmd.symbol-kind: function
trace: []
```

DocDisplayTitle is a document's display title: the parsed h1, else the title
its schema declares. It is the title a page and the search index show, so the
document's identity has one spelling.

### CODE-exporter-renderLiveReload-a624d51: renderLiveReload
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 397
x-reqmd.symbol-kind: function
trace: []
```

renderLiveReload writes the serve-mode reload snippet.

### CODE-exporter-liveReloadScript-dc363fa: liveReloadScript
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 403
x-reqmd.symbol-kind: const
trace: []
```

liveReloadScript reloads the page when the serve process republishes a
snapshot; the export never emits it.

### CODE-exporter-RenderIndex-0dc8902: RenderIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages.go
x-reqmd.source-line: 407
x-reqmd.symbol-kind: function
trace: []
```

RenderIndex writes the project home page. It is the single project-home
renderer used by `export html` and `serve`.

## internal/exporter/pages\_test.go
### CODE-exporter-pagedDoc-88c2d7b: pagedDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace: []
```

pagedDoc is a document of `sections` top-level sections, each holding
`perSection` requirements.

### CODE-exporter-pagerHooks-4d16fa7: pagerHooks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: function
trace: []
```

pagerHooks paginates aggressively so a small fixture exercises the >threshold
code path.

### CODE-exporter-TestOutputPaths-c0d472d: TestOutputPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-OutputPaths-a85ac6d
```

TestOutputPaths keeps the plain leaf-based name while leaf names are unique
(so existing exports stay byte-identical) and disambiguates collisions with
parent segments.

### CODE-exporter-TestCSVOutputPaths-6b17bfd: TestCSVOutputPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-CSVOutputPaths-e2fb33d
```

TestCSVOutputPaths pins that the CSV file names disambiguate exactly like the
page names: a flat -o directory would otherwise let two documents whose
directory leaf names match overwrite each other at exit 0.

### CODE-exporter-TestPageHref-65c1944: TestPageHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 127
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-PageHref-d27fe84
```

TestPageHref pins the href encoding of output paths: identity on ordinary
ASCII names (so existing exports stay byte-identical), one escape per path
segment for a name the browser would otherwise split, and a path that decodes
back to the file on disk.

### CODE-exporter-TestRenderDocPageSinglePage-2b3cb38: TestRenderDocPageSinglePage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 152
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-RenderDocPage-e9b71bb
```

TestRenderDocPageSinglePage pins that below the threshold the shared renderer
emits one page with no pagination markup.

### CODE-exporter-TestRenderDocPagePaginates-c47209b: TestRenderDocPagePaginates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 169
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-RenderDocPage-e9b71bb
```

TestRenderDocPagePaginates covers the >threshold contract: 1,000-size pages
of whole top-level subtrees, page-local content, and the pager links.

### CODE-exporter-hasSearchIndexTag-9029efe: hasSearchIndexTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 211
x-reqmd.symbol-kind: function
trace: []
```

hasSearchIndexTag reports whether a page references the export index as a
script tag. The inlined client bundle mentions the file name too, so the
check is on the markup, not the bare string.

### CODE-exporter-TestRenderIndexSearchMode-f118f51: TestRenderIndexSearchMode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 219
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-RenderIndex-0dc8902
```

TestRenderIndexSearchMode covers the endpoint as the single mode switch: a
served home wires the client to the live endpoint and references no index
file, while an exported home references the offline index and no endpoint.
The palette chrome is the same in both, so the home is searchable either way.

### CODE-exporter-TestRenderDocPageSearchIndexScript-81ebff6: TestRenderDocPageSearchIndexScript
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 287
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-RenderDocPage-e9b71bb
```

TestRenderDocPageSearchIndexScript pins the page side of the export index:
every exported document page loads the one file by its root prefix, before
the inline app script, with no ES module and no server-only reference.

### CODE-exporter-unevenDoc-3b8e165: unevenDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 329
x-reqmd.symbol-kind: function
trace: []
```

unevenDoc is a document of two sections with 3 and 12 requirements, which
tells rank pagination (serve) apart from subtree packing (export html).

### CODE-exporter-TestRenderDocPageRankPagination-f8cfb2d: TestRenderDocPageRankPagination
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 351
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-RenderDocPage-e9b71bb
```

TestRenderDocPageRankPagination pins serve's page slicing: exactly pageSize
requirements per page in rank order, a spanning section kept (pruned) on both
pages, and the same pager links as subtree packing.

### CODE-exporter-TestPageOf-1ff7234: TestPageOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/pages_test.go
x-reqmd.source-line: 396
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-PageOf-8a55774
```

TestPageOf pins the O(1) requirement-to-page answer serve builds deep links
from.

## internal/exporter/project.go
### CODE-exporter-CoverageSummary-b108d40: CoverageSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: type
trace: []
```

CoverageSummary counts the coverage states of the given requirements.

### CODE-exporter-VerdictSummary-3236c9d: VerdictSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: type
trace: []
```

VerdictSummary counts verification states over the eligible measures of the
given requirements. Unverified eligible measures are counted as NoVerdict,
so percentages always divide by the eligible total.

### CODE-exporter-LinkSummary-6938ace: LinkSummary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: type
trace: []
```

LinkSummary counts trace link health across the given requirements.

### CODE-exporter-ProjectDoc-975307f: ProjectDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: type
trace: []
```

ProjectDoc is one document row on the project home page.

### CODE-exporter-ProjectIndex-cbf0bb1: ProjectIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: type
trace: []
```

ProjectIndex is the project-level home page: document discovery,
project-wide health, actionable queues, and cross-document search.

#### CODE-exporter-Export-8c71d4d: Export
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 193
x-reqmd.symbol-kind: method
trace: []
```

Export writes the project home page.

#### CODE-exporter-renderTiles-72bbbbc: renderTiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 196
x-reqmd.symbol-kind: method
trace: []
```

renderTiles writes the project-wide summary tiles.

#### CODE-exporter-renderQueues-c87e993: renderQueues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 302
x-reqmd.symbol-kind: method
trace: []
```

renderQueues writes the actionable exception lists. It scans every
requirement of every catalogued document once, in catalog order, and caps
each queue per bucket (authored and imported, 50 each) so hiding imported
documents later cannot have let imported rows crowd out authored exceptions.

shortcut: the scan also walks each node's trace links, which is the
whole-subtree cost the home page pays. Cache the queue items per snapshot if
"/" becomes hot on a 1M tree.

#### CODE-exporter-renderQueueItem-e59f209: renderQueueItem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 381
x-reqmd.symbol-kind: method
trace: []
```

renderQueueItem writes one queue row, tagging imported rows so the
hide-imported toggle can drop them without disturbing authored findings.

#### CODE-exporter-queueHref-9909c93: queueHref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 393
x-reqmd.symbol-kind: method
trace: []
```

queueHref is the deep link one queue item points at: the hook's URL when the
caller can address pages (serve), else the document's own page carrying the
queue's view state (export).

#### CODE-exporter-renderCatalog-ada131e: renderCatalog
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 535
x-reqmd.symbol-kind: method
trace: []
```

renderCatalog writes the document catalog: authored documents as the main
table, imported documents grouped into folded details sections by import
origin. The two lists are kept apart so a reader can hide every imported
proxy tree at once.

#### CODE-exporter-renderDocTable-e084d09: renderDocTable
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 555
x-reqmd.symbol-kind: method
trace: []
```

renderDocTable writes one document grid. skipEmpty drops zero-requirement
documents from the rows (the imported umbrella schema-only docs fold into the
group summary instead of reading as an empty row).

#### CODE-exporter-renderDocRow-4e4b6c5: renderDocRow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 574
x-reqmd.symbol-kind: method
trace: []
```

renderDocRow writes one catalog row.

#### CODE-exporter-renderImportedGroups-c6689f3: renderImportedGroups
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 618
x-reqmd.symbol-kind: method
trace: []
```

renderImportedGroups writes one folded <details> per import origin, in the
order the origins first appear in the (path-sorted) imported list. The
zero-requirement umbrella document of a group contributes to the summary but
not to the table rows.

### CODE-exporter-NewProjectIndex-0ea572f: NewProjectIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 73
x-reqmd.symbol-kind: function
trace: []
```

NewProjectIndex builds the project home model from the graph's query surface.
docs is the caller's catalog, so a filtered export publishes only what it
exports; hrefFor maps a document directory path to the exported page href.
Every document is resolved to its graph index by path, never by position.

### CODE-exporter-docImportedFrom-672e1c0: docImportedFrom
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 112
x-reqmd.symbol-kind: function
trace: []
```

docImportedFrom reads a document's import origin, trimmed so a blank string
never becomes an unnamed group.

### CODE-exporter-DocIndexByPath-71e0dfe: DocIndexByPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 120
x-reqmd.symbol-kind: function
trace: []
```

DocIndexByPath resolves a document directory to its graph document index.

### CODE-exporter-docTotals-ccbcbdf: docTotals
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 136
x-reqmd.symbol-kind: function
trace: []
```

docTotals aggregates one document's coverage, verification and link health
straight from the graph, scoped to the active --filter view so it describes
the requirements the export actually writes: a filtered-out requirement has
no page and no anchor to link to.

### CODE-exporter-queueItem-d6f06de: queueItem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 284
x-reqmd.symbol-kind: type
trace: []
```

queueItem is one actionable finding on the project page.

### CODE-exporter-queueItemCap-d057086: queueItemCap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 292
x-reqmd.symbol-kind: const
trace: []
```

queueItemCap is the number of rows one project-home queue shows.

### CODE-exporter-filepathBase-39a8116: filepathBase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 404
x-reqmd.symbol-kind: function
trace: []
```

filepathBase returns the last path element, tolerating URL separators.

### CODE-exporter-queueSpec-2b56656: queueSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 415
x-reqmd.symbol-kind: type
trace: []
```

queueSpec is one actionable queue: a title, an explanation, and the matcher
that decides which requirement states belong to it. The same set drives the
project home (server-rendered) and the document page's client-side queues,
so titles, explanations and note wording exist once.

### CODE-exporter-stateFilter-c0f8479: stateFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 427
x-reqmd.symbol-kind: type
trace: []
```

stateFilter is one client filter selection: state.coverage or state.verdict.

### CODE-exporter-projectQueueSpecs-bd0367a: projectQueueSpecs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 433
x-reqmd.symbol-kind: var
trace: []
```

projectQueueSpecs is the fixed set of exception queues on the project home.

### CODE-exporter-missingCoverageNote-db9d580: missingCoverageNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 477
x-reqmd.symbol-kind: function
trace: []
```

missingCoverageNote matches requirements whose coverage expectation is not
met by an approved downstream requirement.

### CODE-exporter-unresolvedCoverageNote-d270f27: unresolvedCoverageNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 490
x-reqmd.symbol-kind: function
trace: []
```

unresolvedCoverageNote matches requirements expecting coverage from an
unknown document-id or level.

### CODE-exporter-missingVerdictNote-8a68a5f: missingVerdictNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 499
x-reqmd.symbol-kind: function
trace: []
```

missingVerdictNote matches eligible measures with no result.

### CODE-exporter-failingVerdictNote-c6db047: failingVerdictNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 507
x-reqmd.symbol-kind: function
trace: []
```

failingVerdictNote matches measures whose rolled-up verdict is fail.

### CODE-exporter-brokenTraceNote-bbf7d9c: brokenTraceNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 516
x-reqmd.symbol-kind: function
trace: []
```

brokenTraceNote matches requirements with unresolved, outdated, or predated
outbound trace links.

### CODE-exporter-importedGroup-fdddb29: importedGroup
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 607
x-reqmd.symbol-kind: type
trace: []
```

importedGroup is one import origin's folded set of documents.

### CODE-exporter-groupImported-57fe1cd: groupImported
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 640
x-reqmd.symbol-kind: function
trace: []
```

groupImported folds the imported document list into per-origin groups.

### CODE-exporter-attentionClass-2201240: attentionClass
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/project.go
x-reqmd.source-line: 662
x-reqmd.symbol-kind: function
trace: []
```

attentionClass returns a modifier class when a count should stand out.

## internal/exporter/render.go
### CODE-exporter-normalizeAttrValue-cf3603f: normalizeAttrValue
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
values into a uniform []string, dropping nil entries and nested compounds.

### CODE-exporter-isStructuredAttrValue-7e1d257: isStructuredAttrValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 66
x-reqmd.symbol-kind: function
trace: []
```

isStructuredAttrValue reports whether an attribute value carries compounds,
which have no chip text a filter menu or the URL could ever match.

### CODE-exporter-buildFilters-67a8eed: buildFilters
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 85
x-reqmd.symbol-kind: function
trace: []
```

buildFilters collects per-attribute unique values across all requirements
into a filterSet. Attributes with fewer than two distinct values are omitted
(single-value filters are not useful); structured attributes are omitted too
and returned by name so the toolbar can say where they went.

### CODE-exporter-collectFilterValues-5487f74: collectFilterValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: function
trace: []
```

collectFilterValues gathers the distinct values of every filterable
attribute. The trace attribute never becomes a filter; status values are
skipped when the document opts out of the status lifecycle. One structured
value disqualifies the whole attribute, so a mixed string-or-object attribute
cannot keep a menu for its scalar half.

### CODE-exporter-orderFilterValues-0a26312: orderFilterValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: function
trace: []
```

orderFilterValues returns one attribute's values in display order: status is
canonical (draft, approved, declared additions, then A→Z); everything else
is sorted A→Z.

### CODE-exporter-sortedStatusValues-bd62ea3: sortedStatusValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 154
x-reqmd.symbol-kind: function
trace: []
```

sortedStatusValues returns the given status values in canonical order:
built-ins [draft, approved] first, then declared additions A→Z, then any
unrecognized values A→Z.

### CODE-exporter-statusBreakdownItem-a3f0268: statusBreakdownItem
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 185
x-reqmd.symbol-kind: type
trace: []
```

statusBreakdownItem describes one status value and its count.

### CODE-exporter-countStatusBreakdown-fe5005e: countStatusBreakdown
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 193
x-reqmd.symbol-kind: function
trace: []
```

countStatusBreakdown tallies status values across all requirements in a
document, in display order: built-in (draft, approved) first, then
additions A→Z. Values not declared are treated as StatusDefault.

### CODE-exporter-statusColor-1a3f7db: statusColor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 218
x-reqmd.symbol-kind: function
trace: []
```

statusColor returns the CSS color expression for a status value. Built-ins
return a CSS variable so the active theme selects the right value.

### CODE-exporter-effectiveStatus-bbda605: effectiveStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 246
x-reqmd.symbol-kind: function
trace: []
```

effectiveStatus returns the requirement's status, defaulting to approved.

### CODE-exporter-countItems-fd559eb: countItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 254
x-reqmd.symbol-kind: function
trace: []
```

countItems tallies non-requirement nodes (containers + info items).

### CODE-exporter-maxHeadingLevel-cb1ef80: maxHeadingLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 266
x-reqmd.symbol-kind: const
trace: []
```

Content headings start at h2 (h1 is the document title) and stop at h6.

### CODE-exporter-minHeadingLevel-55c9a36: minHeadingLevel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 266
x-reqmd.symbol-kind: const
trace: []
```

Content headings start at h2 (h1 is the document title) and stop at h6.

### CODE-exporter-itemHeadingTag-bed1fcf: itemHeadingTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 274
x-reqmd.symbol-kind: function
trace: []
```

itemHeadingTag returns the HTML heading tag for an item's native markdown
level. Top-level items start at h2 (h1 is the document title); nested items
keep their native depth, floored one level below their parent.

### CODE-exporter-renderDocHead-c2c6172: renderDocHead
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-EXP-004
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 295
x-reqmd.symbol-kind: function
trace: []
```

renderDocHead writes the <!DOCTYPE> + <html> + <head> block. The
stylesheet and client script are inlined: there is no runtime CDN request,
so an exported page is fully offline. The theme is applied by a small head
script before first paint to avoid a light/dark flash. The one exception is
a diagram-bearing body, which the Mermaid extender annotates with its own
pinned runtime script (see SW-EXP-004).

### CODE-exporter-brandMark-a3bdb12: brandMark
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 313
x-reqmd.symbol-kind: const
trace: []
```

brandMark is the same inline mark the documentation site uses: four blocks
joined by traces. currentColor lets it inherit the export accent in both
themes, so no second brand colour is introduced.

### CODE-exporter-rootPrefix-ff5c072: rootPrefix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 320
x-reqmd.symbol-kind: function
trace: []
```

rootPrefix is the prefix that turns an export-root-relative href into a
page-relative one, derived from the page's own relative link to the project
home: "" when the page sits beside index.html, "../" per directory level
below it. Document pages and the project home derive it the same way, so a
cross-document link resolves from either.

### CODE-exporter-renderBodyTag-b163e8a: renderBodyTag
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 330
x-reqmd.symbol-kind: function
trace: []
```

renderBodyTag writes the open <body> tag with the page chrome the client
reads: the page kind, the live search endpoint (serve only) and the prefix
that reaches the export root (only for a page below it).

### CODE-exporter-renderBodyOpen-5d442da: renderBodyOpen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 346
x-reqmd.symbol-kind: function
trace: []
```

renderBodyOpen writes the <body>, the app bar, the shell open, and the
server-rendered outline. The view switcher lives in the app bar so the
sticky toolbar is exactly one search-and-filter row. indexHref is the page's
relative link to the project home: in the per-document-directory layout the
page sits one level below it, which also sets the page's root prefix.

### CODE-exporter-renderTOC-5664c60: renderTOC
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 373
x-reqmd.symbol-kind: function
trace: []
```

renderTOC writes the server-rendered outline. It works without JavaScript;
the client hides items that fall outside the filtered requirement set.

### CODE-exporter-renderDocHeader-f617d05: renderDocHeader
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 425
x-reqmd.symbol-kind: function
trace: []
```

renderDocHeader writes the document eyebrow, title, count line, status
distribution, boundary badges, and the frontmatter description. The trace
chain lives at the top of the reading view, below the toolbar.

### CODE-exporter-renderStatusBar-47f95f5: renderStatusBar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 478
x-reqmd.symbol-kind: function
trace: []
```

renderStatusBar writes the proportional status distribution and its legend,
so the mix is readable at a glance without a chart library.

### CODE-exporter-docEyebrow-9600d47: docEyebrow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 499
x-reqmd.symbol-kind: function
trace: []
```

docEyebrow identifies the document's position in the spec tree above the
title: the declared level and document-id when present.

### CODE-exporter-renderDocChain-0bf4359: renderDocChain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 514
x-reqmd.symbol-kind: function
trace: []
```

renderDocChain writes the optional document chain navigation block.

### CODE-exporter-renderToolbar-c1616bd: renderToolbar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 549
x-reqmd.symbol-kind: function
trace: []
```

renderToolbar writes the search field, the live count, the active-filter
chips placeholder, and the per-attribute filter menus. The view switcher
lives in the app bar, so this is a single sticky row.

### CODE-exporter-escapeAttributeValue-c1c9a3c: escapeAttributeValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 602
x-reqmd.symbol-kind: function
trace: []
```

escapeAttributeValue escapes a filter value for an attribute context and keeps
the carriage returns and line feeds an HTML parser would normalize away. The
checkbox's DOM value is compared with the value carried by #req-model, which is
JSON and preserves them, so a raw CR would match nothing.

### CODE-exporter-maxOmittedInline-49122fb: maxOmittedInline
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 612
x-reqmd.symbol-kind: const
trace: []
```

maxOmittedInline is how many structured attribute labels the toolbar note
spells out before folding the rest into "+N more".

### CODE-exporter-renderOmittedFiltersNote-0353a83: renderOmittedFiltersNote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 616
x-reqmd.symbol-kind: function
trace: []
```

renderOmittedFiltersNote names the attributes that have no filter menu
because their values are structured, so their absence reads as a decision.

### CODE-exporter-renderDocumentView-5d5c146: renderDocumentView
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 638
x-reqmd.symbol-kind: function
trace:
  - SW-EXP-002
```

reqmd:trace SW-EXP-002
renderDocumentView writes the server-rendered reading view: one card per
requirement, containers as collapsible sections, and info items as plain
blocks. Contents are visible by default (no x-cloak), so the reading view
survives a JavaScript failure or an offline file:// open.

### CODE-exporter-renderEmptyState-6c308e4: renderEmptyState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 673
x-reqmd.symbol-kind: function
trace: []
```

renderEmptyState writes a consistent empty-state block.

### CODE-exporter-renderSectionOpen-fda944d: renderSectionOpen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 683
x-reqmd.symbol-kind: function
trace: []
```

renderSectionOpen writes a non-requirement node and, when it is a titled
section with children, opens the collapsible folder that must wrap those
children. The caller renders the children and then calls renderSectionClose;
a section without children is a plain prose block, heading optional — an
untitled section is the document preamble.

### CODE-exporter-renderSectionClose-0f0772f: renderSectionClose
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 706
x-reqmd.symbol-kind: function
trace: []
```

renderSectionClose closes what renderSectionOpen started.

### CODE-exporter-sectionIsFolder-da1fa6d: sectionIsFolder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 716
x-reqmd.symbol-kind: function
trace: []
```

sectionIsFolder reports whether a section is rendered as a collapsible
folder. An untitled section has no summary to click, so its children render
directly instead of inside a details element nobody can open.

### CODE-exporter-renderCard-4292b6c: renderCard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 723
x-reqmd.symbol-kind: function
trace: []
```

renderCard writes one requirement card. Semantic state is carried on data
attributes (used by CSS and the client) plus at most a few state chips, so
the reading view stays quiet.

### CODE-exporter-detailMeta-b4d21c6: detailMeta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 776
x-reqmd.symbol-kind: function
trace: []
```

detailMeta summarises what the collapsed detail block holds, so a reader
can tell whether opening it is worth the click.

### CODE-exporter-plural-66ff5c4: plural
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 793
x-reqmd.symbol-kind: function
trace: []
```

### CODE-exporter-renderCardHeader-8577c39: renderCardHeader
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 801
x-reqmd.symbol-kind: function
trace: []
```

renderCardHeader writes the ID/title heading and the anchor link.

### CODE-exporter-renderCardFlags-979ca3f: renderCardFlags
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 818
x-reqmd.symbol-kind: function
trace: []
```

renderCardFlags writes the state chips. Only exceptional or decision-
relevant states are shown: draft/custom status, coverage problems, and any
verdict. A covered requirement with an approved status adds no chrome.

### CODE-exporter-statusChip-b95da2e: statusChip
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 841
x-reqmd.symbol-kind: function
trace: []
```

statusChip renders a chip only for non-approved statuses: an approved
requirement adds no chrome.

### CODE-exporter-coverageChip-f82b232: coverageChip
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 852
x-reqmd.symbol-kind: function
trace: []
```

coverageChip renders coverage problems only (missing or unresolved); a
covered or not-required requirement adds no chrome.

### CODE-exporter-verdictChip-0cf63a9: verdictChip
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 880
x-reqmd.symbol-kind: function
trace: []
```

verdictChip renders the rolled-up verdict, or an explicit no-verdict chip
for an eligible measure when results were loaded.

### CODE-exporter-attrRow-18a99f7: attrRow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 896
x-reqmd.symbol-kind: type
trace: []
```

attrRow is one rendered attribute cell in a requirement card.

### CODE-exporter-attrRows-e82db4c: attrRows
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 905
x-reqmd.symbol-kind: function
trace: []
```

attrRows returns the attribute cells to render, in display order: the
schema property order first, then any remaining attributes actually present
on the requirement sorted A→Z. The trace attribute is skipped.

### CODE-exporter-renderAttrGrid-23c9b19: renderAttrGrid
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 934
x-reqmd.symbol-kind: function
trace: []
```

renderAttrGrid writes the attribute definition list.

### CODE-exporter-renderRationale-e48ec03: renderRationale
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 954
x-reqmd.symbol-kind: function
trace: []
```

renderRationale writes the rationale block when present.

### CODE-exporter-renderEvidenceList-38ef797: renderEvidenceList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 962
x-reqmd.symbol-kind: function
trace: []
```

renderEvidenceList writes the rolled-up verification evidence.

### CODE-exporter-renderTraceLinks-c0549dc: renderTraceLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 988
x-reqmd.symbol-kind: function
trace: []
```

renderTraceLinks writes the upstream/downstream trace columns with the
authored reference, title, pin, and resolution state.

### CODE-exporter-renderTraceColumn-7b51849: renderTraceColumn
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 999
x-reqmd.symbol-kind: function
trace: []
```

renderTraceColumn writes one direction column.

### CODE-exporter-renderTraceLink-7ef88c7: renderTraceLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 1011
x-reqmd.symbol-kind: function
trace: []
```

renderTraceLink writes one link with its pin/version state.

### CODE-exporter-renderPalette-8a06c99: renderPalette
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 1046
x-reqmd.symbol-kind: function
trace: []
```

renderPalette writes the command-palette overlay. Overlays are the only
content hidden until the client boots.

### CODE-exporter-renderShortcuts-c47e1b1: renderShortcuts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 1066
x-reqmd.symbol-kind: function
trace: []
```

renderShortcuts writes the keyboard-shortcut dialog.

### CODE-exporter-renderBodyClose-a5a946e: renderBodyClose
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render.go
x-reqmd.source-line: 1094
x-reqmd.symbol-kind: function
trace: []
```

renderBodyClose writes the end of the shell and document.

## internal/exporter/render\_test.go
### CODE-exporter-testDoc-f9ee094: testDoc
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

### CODE-exporter-TestBuildRenderData\_SlugAnchors-58f3692: TestBuildRenderData\_SlugAnchors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 53
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-buildRenderData-e6e8856
```

TestBuildRenderData_SlugAnchors covers the section anchor rules: a slug from
the title, a deterministic suffix on collisions, and a fixed anchor for the
untitled preamble.

### CODE-exporter-TestBuildRenderData\_SlugNeverShadowsRequirementID-431feb7: TestBuildRenderData\_SlugNeverShadowsRequirementID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 85
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-buildRenderData-e6e8856
```

TestBuildRenderData_SlugNeverShadowsRequirementID guards the collision rule:
a requirement whose ID happens to look like a section slug keeps its own
anchor, and the section takes the next free suffix.

### CODE-exporter-TestBuildRenderData-2b68936: TestBuildRenderData
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-buildRenderData-e6e8856
```

### CODE-exporter-TestBuildRenderDataIgnoreStatus-d03e1fa: TestBuildRenderDataIgnoreStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 145
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-buildRenderData-e6e8856
```

### CODE-exporter-TestBuildFiltersOmitsSingleValueAttrs-16c43f2: TestBuildFiltersOmitsSingleValueAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 157
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-buildFilters-67a8eed
```

### CODE-exporter-TestBuildFilters\_ExcludesStructuredAndMixedAttrs-741494e: TestBuildFilters\_ExcludesStructuredAndMixedAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 175
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-buildFilters-67a8eed
```

TestBuildFilters_ExcludesStructuredAndMixedAttrs guards the whole attribute:
one structured value anywhere disqualifies the menu, and scalar arrays and
trace keep their existing treatment.

### CODE-exporter-TestBuildFiltersStatusOrdering-cdfe9f7: TestBuildFiltersStatusOrdering
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 210
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-buildFilters-67a8eed
```

### CODE-exporter-TestNormalizeAttrValue-232c71f: TestNormalizeAttrValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 229
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-normalizeAttrValue-cf3603f
```

### CODE-exporter-TestSortedStatusValues-363fa83: TestSortedStatusValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 256
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-sortedStatusValues-bd62ea3
```

### CODE-exporter-TestItemHeadingTagNativeLevels-6d0fc83: TestItemHeadingTagNativeLevels
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 267
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-itemHeadingTag-bed1fcf
```

### CODE-exporter-TestDocTitleFallback-43206a0: TestDocTitleFallback
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 297
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-docTitle-4498ba2
```

### CODE-exporter-TestAttributeColumns-7fd3a4d: TestAttributeColumns
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 309
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-attributeColumns-0320a2d
```

### CODE-exporter-TestBuildPageModel-d7d6eae: TestBuildPageModel
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 319
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-buildPageModel-c285b4e
```

### CODE-exporter-TestBuildPageModelResolveLink-35121e6: TestBuildPageModelResolveLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 364
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-buildPageModel-c285b4e
```

### CODE-exporter-TestDocTitleFallsBackToDirBaseInExport-afe7cd1: TestDocTitleFallsBackToDirBaseInExport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 382
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-docTitle-4498ba2
```

### CODE-exporter-TestRootPrefix-712c892: TestRootPrefix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 395
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-rootPrefix-ff5c072
```

TestRootPrefix pins the prefix that turns a root-relative export href into a
page-relative one: empty beside index.html, "../" per directory level below.

### CODE-exporter-TestRenderDocPageBodyChrome-7fe133d: TestRenderDocPageBodyChrome
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 415
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-RenderDocPage-e9b71bb
```

TestRenderDocPageBodyChrome pins the body attributes the client reads: the
page kind, the root prefix of a page below the export root, and the search
endpoint only when serving.

### CODE-exporter-TestRenderDocPageEscapesFilterAttributeNames-0b88a4f: TestRenderDocPageEscapesFilterAttributeNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 452
x-reqmd.symbol-kind: function
trace:
  - CODE-exporter-RenderDocPage-e9b71bb
```

TestRenderDocPageEscapesFilterAttributeNames pins the attribute context of
the filter toolbar: an attribute name is written into data-filter-attr and
data-filter-group, so a name carrying markup must be escaped instead of
closing the attribute and injecting an element.

### CODE-exporter-TestLiveReloadDispatchesCancelableReload-1e27054: TestLiveReloadDispatchesCancelableReload
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/exporter/render_test.go
x-reqmd.source-line: 478
x-reqmd.symbol-kind: function
trace: []
```

TestLiveReloadDispatchesCancelableReload pins the SSE contract: the snippet
announces the reload through a cancelable event and reloads only when it was
not cancelled, so the client can hold the page open mid-search.

## internal/exporter/verdict.go
### CODE-exporter-VerdictInfoFromGraph-4e7e699: VerdictInfoFromGraph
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

