# Package: diff

<!-- reqmd: generated -->

## internal/diff/diff.go
### CODE-diff-Category-246a6d8: Category
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: type
trace: []
```

Category describes what happened to a requirement between baselines.

### CODE-diff-Added-d5adc62: Added
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: const
trace: []
```

Requirement diff categories.

### CODE-diff-Modified-0e57aff: Modified
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: const
trace: []
```

Requirement diff categories.

### CODE-diff-Removed-f1267a4: Removed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: const
trace: []
```

Requirement diff categories.

### CODE-diff-Unchanged-a14e729: Unchanged
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: const
trace: []
```

Requirement diff categories.

### CODE-diff-AttrChange-3bd6b27: AttrChange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: type
trace: []
```

AttrChange records a single attribute change within a requirement.

#### CODE-diff-MarshalJSON-9e3db05: MarshalJSON
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: method
trace: []
```

MarshalJSON spells a non-finite number as text, so one .nan attribute cannot
fail the whole --json report.

### CODE-diff-plain-e7275f4: plain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 38
x-reqmd.symbol-kind: type
trace: []
```

### CODE-diff-ReqDiff-2a5fcbf: ReqDiff
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: type
trace: []
```

ReqDiff is the diff result for a single requirement.

### CODE-diff-DocDiff-91669bd: DocDiff
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 53
x-reqmd.symbol-kind: type
trace: []
```

DocDiff is the diff result for a single document directory.

### CODE-diff-SchemaChange-72ec63f: SchemaChange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 63
x-reqmd.symbol-kind: type
trace: []
```

SchemaChange describes a single property change in a schema.

### CODE-diff-SchemaDiff-04372e8: SchemaDiff
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: type
trace: []
```

SchemaDiff is the diff result for a single document's schema.

### CODE-diff-SubmoduleChange-4b899ca: SubmoduleChange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: type
trace: []
```

SubmoduleChange describes a submodule's pinned-commit change between two baselines.

### CODE-diff-DuplicateReq-b5c274f: DuplicateReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: type
trace: []
```

DuplicateReq names a requirement ID that one document declares more than
once. The diff keeps the first declaration — the one the graph's identity
uses — so the later ones are reported here instead of vanishing.

### CODE-diff-Result-8016ed9: Result
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: type
trace: []
```

Result is the top-level diff result between two baselines.

### CODE-diff-Diff-3bcbf07: Diff
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 110
x-reqmd.symbol-kind: function
trace: []
```

Diff compares two sets of parsed documents and returns structured diff results.
docs1 is the older baseline (tag1), docs2 is the newer baseline (tag2).

### CODE-diff-SchemasWithDiffer-a5b6a4c: SchemasWithDiffer
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 233
x-reqmd.symbol-kind: function
trace: []
```

SchemasWithDiffer compares two sets of schemas. The sets are each document's
compiled property projection, not the raw schema.yaml map: only the compiled
form has followed a $ref, so only it can report a change confined to a composed
base schema. The result shape is the raw-map one (property paths, plus the
added/removed top-level keys of a schema that appeared or vanished).

The comparison is a recursive walk of the maps, not a generic structure differ:
a property that appears or vanishes is reported leaf by leaf
(properties.risk.type, properties.risk.required, …), and a `type` or `enum`
list is an unordered set, so reordering an enum is not a change and gaining a
value is one line instead of a cascade of shifted indexes.

### CODE-diff-schemaChanges-2ee8e84: schemaChanges
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 271
x-reqmd.symbol-kind: function
trace: []
```

schemaChanges reports one SchemaChange per leaf of the two projections that
differs, walking their keys in sorted order so the report is deterministic.

### CODE-diff-diffMaps-94427bc: diffMaps
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 283
x-reqmd.symbol-kind: function
trace: []
```

diffMaps walks the union of two maps' keys. A side that is missing counts as an
empty map, so the walk descends whenever every present side is a map and at
least one is non-empty. A leaf is anything else: a scalar, a list, or a map so
empty that it holds no leaf of its own — which is why an unconstrained `{}`
property is reported once, at its own path, rather than vanishing into a
comparison of two empty maps.

### CODE-diff-unionKeys-5c8d157: unionKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 314
x-reqmd.symbol-kind: function
trace: []
```

unionKeys returns the sorted union of two maps' keys.

### CODE-diff-valuesEqual-9a005aa: valuesEqual
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 333
x-reqmd.symbol-kind: function
trace: []
```

valuesEqual reports whether two projection leaves are the same value. A `type`
or `enum` list is a set — the projection gives it no meaningful order — so a
reorder is no change, and a number reads the same however it is spelled.
Everything else compares structurally.

### CODE-diff-asSet-04a8c10: asSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 343
x-reqmd.symbol-kind: function
trace: []
```

asSet normalizes a projection list to a slice of values. `type` is a []string
and `enum` a []any, and the two compare as the same kind of set.

### CODE-diff-sameSet-3bbe646: sameSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 358
x-reqmd.symbol-kind: function
trace: []
```

sameSet reports whether two value lists hold the same elements, in any order.

### CODE-diff-topLevelKeys-e882203: topLevelKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 379
x-reqmd.symbol-kind: function
trace: []
```

### CODE-diff-buildReqMap-300da3e: buildReqMap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 390
x-reqmd.symbol-kind: function
trace: []
```

buildReqMap groups requirements by document path, keeping the first
declaration of an ID and reporting every later one as a duplicate.

### CODE-diff-mergeDuplicates-a0ea6da: mergeDuplicates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 410
x-reqmd.symbol-kind: function
trace: []
```

mergeDuplicates merges the duplicates of both snapshots into one entry per
document and ID: a duplicate declaration usually exists in both snapshots, and
the same defect should not be reported twice.

### CODE-diff-buildSectionPaths-e1bf1c9: buildSectionPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 429
x-reqmd.symbol-kind: function
trace: []
```

buildSectionPaths maps document path -> requirement ID -> the joined titles of
its ancestor sections. Sections are context, not content: a requirement moving
between chapters is a real review event even though no attribute changed, so
the diff reports it as a "parent" delta on the requirement.

### CODE-diff-diffAttrs-785aac9: diffAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 438
x-reqmd.symbol-kind: function
trace: []
```

diffAttrs compares two attribute maps using r3labs/diff and returns changes.

### CODE-diff-coarseAttrChanges-a43b723: coarseAttrChanges
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 466
x-reqmd.symbol-kind: function
trace: []
```

coarseAttrChanges reports one whole-value change per top-level attribute whose
value is not JSON-equal, used when r3labs refuses the comparison. It is coarser
than the library's leaf-level paths but never silently drops a change.

### CODE-diff-changeKey-12ed667: changeKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 486
x-reqmd.symbol-kind: function
trace: []
```

changeKey names the changed attribute. r3labs reports a path as a flat list
of map keys and slice indexes, so an array-element change arrives as
["variant", "1"]; reporting the bare index would drop the attribute name.
Whether a step is an index is decided by the value it indexes — only a real
slice container renders "[i]" — so a map key that is literally a number
keeps its own name. The key depends on the path and the containers alone, so
A→B and B→A stay mirrored.

### CODE-diff-valueAt-d7cfc0c: valueAt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 508
x-reqmd.symbol-kind: function
trace: []
```

valueAt follows path through nested maps and slices, reporting nil when a
step does not exist on that side of the diff.

### CODE-diff-sliceIndex-6792916: sliceIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 534
x-reqmd.symbol-kind: function
trace: []
```

sliceIndex parses an in-range index, so a path element only walks into a
slice when it really indexes it.

### CODE-diff-Submodules-15c6d17: Submodules
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff.go
x-reqmd.source-line: 545
x-reqmd.symbol-kind: function
trace: []
```

Submodules compares two maps of submodule path → commit SHA and returns
a sorted list of SubmoduleChange. Submodules with the same SHA at both
tags are omitted (no noise). Result is sorted by path for deterministic output.

## internal/diff/diff\_test.go
### CODE-diff-TestDiff\_Empty-e01da55: TestDiff\_Empty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

### CODE-diff-TestDiff\_Added-e11c4ce: TestDiff\_Added
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

### CODE-diff-TestDiff\_Removed-4b2a500: TestDiff\_Removed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 65
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

### CODE-diff-TestDiff\_Modified-01c3983: TestDiff\_Modified
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

### CODE-diff-TestDiff\_TypeChangeIsModified-196eed3: TestDiff\_TypeChangeIsModified
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 137
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

### CODE-diff-TestDiff\_Unchanged-af0c165: TestDiff\_Unchanged
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 167
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

### CODE-diff-TestDiff\_Mixed-32f4ddb: TestDiff\_Mixed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 193
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

### CODE-diff-TestDiff\_SectionMove-801595a: TestDiff\_SectionMove
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 250
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

TestDiff_SectionMove verifies that moving a requirement to another chapter is
reported as a modification with a "parent" delta, even though no attribute
changed: sections are context, and a move changes what the requirement is
about.

### CODE-diff-TestDiff\_TitleChange-53c7af6: TestDiff\_TitleChange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 296
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

TestDiff_TitleChange verifies that the heading text is diffed like an
attribute: the heading is the requirement statement, so a retitle is a
modification and must not be reported as unchanged.

### CODE-diff-TestDiff\_ArrayElementKey-4fe94f2: TestDiff\_ArrayElementKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 338
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

TestDiff_ArrayElementKey verifies that an array-element change is named after
its attribute, not after the bare slice index r3labs reports in the path.

### CODE-diff-TestDiff\_ChangeKeyNamesContainers-6fd8855: TestDiff\_ChangeKeyNamesContainers
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 374
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

TestDiff_ChangeKeyNamesContainers pins where a change key takes its name from:
a slice element renders as an index, a map key keeps its own name even when it
is spelled like a number, and a top-level attribute is the bare key.

### CODE-diff-TestDiff\_NumericMapKeyIsNotAnIndex-b3ef838: TestDiff\_NumericMapKeyIsNotAnIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 427
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

TestDiff_NumericMapKeyIsNotAnIndex pins the end-to-end fix: a map whose key
looks like an index is named by that key, not rendered as a slice element.

### CODE-diff-TestDiff\_DuplicateIDKeepsFirstDeclaration-5984fc0: TestDiff\_DuplicateIDKeepsFirstDeclaration
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 453
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Diff-3bcbf07
```

TestDiff_DuplicateIDKeepsFirstDeclaration pins the duplicate-ID fix: a second
declaration of an ID is reported instead of silently replacing the first, so the
first declaration's change is the one the diff shows.

### CODE-diff-projection-8d06c0d: projection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 484
x-reqmd.symbol-kind: function
trace: []
```

projection builds a one-document schema set from a property map, the shape the
compiled projection has when it reaches the diff.

### CODE-diff-schemaLines-92edc06: schemaLines
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 490
x-reqmd.symbol-kind: function
trace: []
```

schemaLines renders a schema diff's changes as `path: old → new`, the exact
lines the reporter prints.

### CODE-diff-showValue-01572c6: showValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 503
x-reqmd.symbol-kind: function
trace: []
```

showValue mirrors the reporter's leaf rendering so a shape can be pinned once,
here, without importing the package that renders it.

### CODE-diff-TestSchemas\_Shapes-dada593: TestSchemas\_Shapes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 529
x-reqmd.symbol-kind: function
trace: []
```

TestSchemas_Shapes pins every shape the baseline diff prints for a schema
change: a property added or removed is reported leaf by leaf, a `type` or
`enum` list is a set (so a reorder is no change), and an unconstrained `{}`
property is one line rather than none.

### CODE-diff-TestSchemas\_TopLevelKeys-149963a: TestSchemas\_TopLevelKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 669
x-reqmd.symbol-kind: function
trace: []
```

TestSchemas_TopLevelKeys pins the coarse half of the shape: a schema that
appeared or vanished reports its top-level keys instead of a leaf walk.

### CODE-diff-TestSchemas\_NoChange-f0d8882: TestSchemas\_NoChange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 682
x-reqmd.symbol-kind: function
trace: []
```

### CODE-diff-TestSubmodules\_Empty-2f1b385: TestSubmodules\_Empty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 695
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Submodules-15c6d17
```

### CODE-diff-TestSubmodules\_NilMaps-92fcc28: TestSubmodules\_NilMaps
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 702
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Submodules-15c6d17
```

### CODE-diff-TestSubmodules\_NoChange-e14c5e7: TestSubmodules\_NoChange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 709
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Submodules-15c6d17
```

### CODE-diff-TestSubmodules\_Added-d05731e: TestSubmodules\_Added
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 720
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Submodules-15c6d17
```

### CODE-diff-TestSubmodules\_Removed-78d4a10: TestSubmodules\_Removed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 746
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Submodules-15c6d17
```

### CODE-diff-TestSubmodules\_Updated-c244b93: TestSubmodules\_Updated
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 772
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Submodules-15c6d17
```

### CODE-diff-TestSubmodules\_Mixed-d9985cb: TestSubmodules\_Mixed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 797
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Submodules-15c6d17
```

### CODE-diff-TestSubmodules\_SortedOutput-1e3d7e8: TestSubmodules\_SortedOutput
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 825
x-reqmd.symbol-kind: function
trace:
  - CODE-diff-Submodules-15c6d17
```

### CODE-diff-compiledProjection-231ea96: compiledProjection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 853
x-reqmd.symbol-kind: function
trace: []
```

compiledProjection writes a leaf schema composing base.yaml and returns the
compiled property projection — the shape baseline diff actually compares.

### CODE-diff-TestSchemas\_CompiledProjection-dcffe17: TestSchemas\_CompiledProjection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/diff/diff_test.go
x-reqmd.source-line: 883
x-reqmd.symbol-kind: function
trace: []
```

TestSchemas_CompiledProjection is the unit-level pin for the shape baseline
diff compares: two compiled projections, so a delta a composed base owns is
visible. The CLI test pins the wiring; this one pins the comparison itself.

