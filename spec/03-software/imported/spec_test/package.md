# Package: spec\_test

<!-- reqmd: generated -->

## internal/spec/spec\_test.go
### IMP-spec\_test-TestLoad\_Filter-52ce7f4: TestLoad\_Filter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace: []
```

TestLoad_Filter covers the three things Load derives from one parse: the
unfiltered docs, the pruned export set, and the matched-ID set that scopes
the graph.

### IMP-spec\_test-TestLoad\_NoFilter-624a69b: TestLoad\_NoFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec_test.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: function
trace: []
```

TestLoad_NoFilter checks the unfiltered case: the export set is the whole
tree and no ID set scopes the graph.

### IMP-spec\_test-TestLoad\_BadFilterKeepsWording-61f3a4d: TestLoad\_BadFilterKeepsWording
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec_test.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: function
trace: []
```

TestLoad_BadFilterKeepsWording pins the shared error wording so a command
cannot drift back to its own.

### IMP-spec\_test-testSchema-08515ae: testSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec_test.go
x-reqmd.source-line: 69
x-reqmd.symbol-kind: const
trace: []
```

### IMP-spec\_test-writeSpec-06d4ee7: writeSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec_test.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: function
trace: []
```

writeSpec writes a one-document spec and returns its root.

### IMP-spec\_test-writeFile-79687e2: writeFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec_test.go
x-reqmd.source-line: 89
x-reqmd.symbol-kind: function
trace: []
```

### IMP-spec\_test-mdReq-2f217c4: mdReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec_test.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: function
trace: []
```

### IMP-spec\_test-reqIDs-b39f47f: reqIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec_test.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: function
trace: []
```

