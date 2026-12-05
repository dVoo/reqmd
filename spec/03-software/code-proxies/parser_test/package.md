# Package: parser\_test

<!-- reqmd: generated -->

## internal/parser/discovery\_test.go
### CODE-parser\_test-discoverySchema-4a177da: discoverySchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: const
trace: []
```

### CODE-parser\_test-discoveryDoc-f572801: discoveryDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: const
trace: []
```

### CODE-parser\_test-plainSchema-ed84cec: plainSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 33
x-reqmd.symbol-kind: const
trace: []
```

plainSchema is a shared definition: a valid schema with no $id of its own.

### CODE-parser\_test-writeDiscoveryFile-131163c: writeDiscoveryFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: function
trace: []
```

writeDiscoveryFile writes one fixture file, creating its directory.

### CODE-parser\_test-requirementIDs-91e06fe: requirementIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: function
trace: []
```

requirementIDs renders the assembled tree's requirement IDs in order.

### CODE-parser\_test-mustDiscover-00c400b: mustDiscover
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: function
trace: []
```

### CODE-parser\_test-TestDiscover\_FollowsSymlinkedDocDir-71b58b6: TestDiscover\_FollowsSymlinkedDocDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 75
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-Discover-cc87d2f
```

TestDiscover_FollowsSymlinkedDocDir pins that a document directory reached
through a symlink is validated instead of silently skipped: a symlinked
directory used to be invisible to filepath.Walk, so the tree reported one
requirement and exited 0 with the linked requirements hidden.

### CODE-parser\_test-TestDiscover\_FollowsSymlinkedRoot-ea1534f: TestDiscover\_FollowsSymlinkedRoot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 93
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-Discover-cc87d2f
```

TestDiscover_FollowsSymlinkedRoot pins the same rule for the root argument
itself: pointing at a symlink to the tree must validate the tree, not report
that no schema exists.

### CODE-parser\_test-TestDiscover\_SymlinkCycleTerminates-5a6a774: TestDiscover\_SymlinkCycleTerminates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 110
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-Discover-cc87d2f
```

TestDiscover_SymlinkCycleTerminates pins the canonical-path cycle guard: a
link back up the tree must not make discovery run forever or count a document
twice.

### CODE-parser\_test-TestMDFiles\_RejectsNonRegular-25d773d: TestMDFiles\_RejectsNonRegular
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 126
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-MDFiles-56667f4
```

TestMDFiles_RejectsNonRegular pins that a *.md entry which is not a regular
file is refused loudly: reading a FIFO blocks forever, so the run must
terminate with a diagnostic instead of hanging.

### CODE-parser\_test-TestDiscover\_RejectsNonRegularSchema-898047b: TestDiscover\_RejectsNonRegularSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 145
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-Discover-cc87d2f
```

TestDiscover_RejectsNonRegularSchema is the same guard for the schema file of
a document directory.

### CODE-parser\_test-TestDiscover\_RootSpellingIndependent-dc166a1: TestDiscover\_RootSpellingIndependent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 164
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-Discover-cc87d2f
```

TestDiscover_RootSpellingIndependent pins that the root argument's spelling
does not change the discovered documents: "." and the absolute path are the
same tree.

### CODE-parser\_test-TestDocDirs\_SkipsReqmdAndSchemaDirs-676fcc3: TestDocDirs\_SkipsReqmdAndSchemaDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 184
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-DocDirs-ddc1502
```

TestDocDirs_SkipsReqmdAndSchemaDirs: neither tool metadata (.reqmd) nor a
configured schema directory is a document, even when it holds a schema.yaml.
A vendored schema is a shared definition, and treating it as a document would
validate its own requirements against itself.

### CODE-parser\_test-mustRegistry-5db798b: mustRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 216
x-reqmd.symbol-kind: function
trace: []
```

mustRegistry indexes the given schema directories for a discovery test.

### CODE-parser\_test-TestDiscover\_RelativeRootSkipsRelativeSchemaDir-f1a3091: TestDiscover\_RelativeRootSkipsRelativeSchemaDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 229
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-Discover-cc87d2f
```

TestDiscover_RelativeRootSkipsRelativeSchemaDir pins the canonical skip set:
the registry spells its directories absolute while a walk of a relative root
keys on paths relative to it, so `reqmd check . --schema-dir ./schemas` used to
descend into the schema directory and report its schema.yaml as a document.

### CODE-parser\_test-TestDiscover\_RelativeRootAbsoluteSymlinkVisitsOnce-ced1170: TestDiscover\_RelativeRootAbsoluteSymlinkVisitsOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 257
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-Discover-cc87d2f
```

TestDiscover_RelativeRootAbsoluteSymlinkVisitsOnce pins the other half of the
same mismatch: with a relative root, the cycle guard's EvalSymlinks keys stayed
relative for real directories but absolute for an in-tree absolute link, so one
directory was walked twice and its requirements counted twice (a false
duplicate-ID failure).

### CODE-parser\_test-outlineOf-3c80e44: outlineOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 277
x-reqmd.symbol-kind: function
trace: []
```

outlineOf renders an assembled tree as indented lines, so one assertion can
pin a whole document's structure (level, kind, title, id, parent, body).

### CODE-parser\_test-multiFileDoc-1005b7e: multiFileDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 293
x-reqmd.symbol-kind: function
trace: []
```

multiFileDoc writes a document whose four .md files each carry their own h1
and prose, the shape a merged document takes on disk.

### CODE-parser\_test-TestDiscover\_MultiFileH1StaysSection-4e3994c: TestDiscover\_MultiFileH1StaysSection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 315
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-Discover-cc87d2f
```

TestDiscover_MultiFileH1StaysSection pins that only the first file's h1 is the
document title: a later file's h1 is a level-1 section, so its title survives
and its prose attaches to it instead of becoming an untitled preamble. Both
parse paths (block parser and the body-less byte scanner) must agree.

### CODE-parser\_test-TestDiscover\_DisjointCheckDoesNotMaskSchemaError-e94af20: TestDiscover\_DisjointCheckDoesNotMaskSchemaError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 379
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-Discover-cc87d2f
```

TestDiscover_DisjointCheckDoesNotMaskSchemaError: a schema that failed to
compile contributes no properties, so validating x-reqmd.disjoint-check
against the remaining schemas reported "declared in no schema.yaml" and hid
the schema's own PARSE ERROR (exit 2). The set is validated only when every
schema compiled, the rule --filter already follows.

### CODE-parser\_test-TestDiscover\_BrokenSymlinkNamesTarget-dc51c06: TestDiscover\_BrokenSymlinkNamesTarget
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 413
x-reqmd.symbol-kind: function
trace:
  - parser/CODE-parser-Discover-cc87d2f
```

TestDiscover_BrokenSymlinkNamesTarget pins the message a vanished link target
produces: the entry is still refused (exit 2, as before), but the diagnostic
names the link and where it pointed so the author knows what to restore.

