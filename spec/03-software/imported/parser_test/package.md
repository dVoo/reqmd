# Package: parser\_test

<!-- reqmd: generated -->

## internal/parser/discovery\_test.go
### IMP-parser\_test-discoverySchema-4a177da: discoverySchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: const
trace: []
```

### IMP-parser\_test-discoveryDoc-f572801: discoveryDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: const
trace: []
```

### IMP-parser\_test-plainSchema-ed84cec: plainSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: const
trace: []
```

plainSchema is a shared definition: a valid schema with no $id of its own.

### IMP-parser\_test-writeDiscoveryFile-131163c: writeDiscoveryFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: function
trace: []
```

writeDiscoveryFile writes one fixture file, creating its directory.

### IMP-parser\_test-requirementIDs-91e06fe: requirementIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: function
trace: []
```

requirementIDs renders the assembled tree's requirement IDs in order.

### IMP-parser\_test-mustDiscover-00c400b: mustDiscover
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: function
trace: []
```

### IMP-parser\_test-TestDiscover\_FollowsSymlinkedDocDir-71b58b6: TestDiscover\_FollowsSymlinkedDocDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 73
x-reqmd.symbol-kind: function
trace: []
```

TestDiscover_FollowsSymlinkedDocDir pins that a document directory reached
through a symlink is validated instead of silently skipped: a symlinked
directory used to be invisible to filepath.Walk, so the tree reported one
requirement and exited 0 with the linked requirements hidden.

### IMP-parser\_test-TestDiscover\_FollowsSymlinkedRoot-ea1534f: TestDiscover\_FollowsSymlinkedRoot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: function
trace: []
```

TestDiscover_FollowsSymlinkedRoot pins the same rule for the root argument
itself: pointing at a symlink to the tree must validate the tree, not report
that no schema exists.

### IMP-parser\_test-TestDiscover\_SymlinkCycleTerminates-5a6a774: TestDiscover\_SymlinkCycleTerminates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 108
x-reqmd.symbol-kind: function
trace: []
```

TestDiscover_SymlinkCycleTerminates pins the canonical-path cycle guard: a
link back up the tree must not make discovery run forever or count a document
twice.

### IMP-parser\_test-TestMDFiles\_RejectsNonRegular-25d773d: TestMDFiles\_RejectsNonRegular
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 124
x-reqmd.symbol-kind: function
trace: []
```

TestMDFiles_RejectsNonRegular pins that a *.md entry which is not a regular
file is refused loudly: reading a FIFO blocks forever, so the run must
terminate with a diagnostic instead of hanging.

### IMP-parser\_test-TestDiscover\_RejectsNonRegularSchema-898047b: TestDiscover\_RejectsNonRegularSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 143
x-reqmd.symbol-kind: function
trace: []
```

TestDiscover_RejectsNonRegularSchema is the same guard for the schema file of
a document directory.

### IMP-parser\_test-TestDiscover\_RootSpellingIndependent-dc166a1: TestDiscover\_RootSpellingIndependent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 162
x-reqmd.symbol-kind: function
trace: []
```

TestDiscover_RootSpellingIndependent pins that the root argument's spelling
does not change the discovered documents: "." and the absolute path are the
same tree.

### IMP-parser\_test-TestDocDirs\_SkipsReqmdAndSchemaDirs-676fcc3: TestDocDirs\_SkipsReqmdAndSchemaDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 182
x-reqmd.symbol-kind: function
trace: []
```

TestDocDirs_SkipsReqmdAndSchemaDirs: neither tool metadata (.reqmd) nor a
configured schema directory is a document, even when it holds a schema.yaml.
A vendored schema is a shared definition, and treating it as a document would
validate its own requirements against itself.

### IMP-parser\_test-mustRegistry-5db798b: mustRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 212
x-reqmd.symbol-kind: function
trace: []
```

mustRegistry indexes the given schema directories for a discovery test.

### IMP-parser\_test-TestDiscover\_RelativeRootSkipsRelativeSchemaDir-f1a3091: TestDiscover\_RelativeRootSkipsRelativeSchemaDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 225
x-reqmd.symbol-kind: function
trace: []
```

TestDiscover_RelativeRootSkipsRelativeSchemaDir pins the canonical skip set:
the registry spells its directories absolute while a walk of a relative root
keys on paths relative to it, so `reqmd check . --schema-dir ./schemas` used to
descend into the schema directory and report its schema.yaml as a document.

### IMP-parser\_test-TestDiscover\_RelativeRootAbsoluteSymlinkVisitsOnce-ced1170: TestDiscover\_RelativeRootAbsoluteSymlinkVisitsOnce
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/parser/discovery_test.go
x-reqmd.source-line: 253
x-reqmd.symbol-kind: function
trace: []
```

TestDiscover_RelativeRootAbsoluteSymlinkVisitsOnce pins the other half of the
same mismatch: with a relative root, the cycle guard's EvalSymlinks keys stayed
relative for real directories but absolute for an in-tree absolute link, so one
directory was walked twice and its requirements counted twice (a false
duplicate-ID failure).

