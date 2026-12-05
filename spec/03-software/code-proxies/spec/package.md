# Package: spec

<!-- reqmd: generated -->

## internal/spec/spec.go
### CODE-spec-Options-c296a3a: Options
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: type
trace: []
```

Options are the knobs a command passes to Load.

### CODE-spec-Result-d17525d: Result
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: type
trace: []
```

Result is the loaded tree plus everything derived from it.

### CODE-spec-FilterView-6670017: FilterView
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec.go
x-reqmd.source-line: 61
x-reqmd.symbol-kind: type
trace: []
```

FilterView is what a --filter expression puts in view, in the two forms every
command reports from: one requirement row per (document, ID), and the ID set
the graph may analyse.

### CODE-spec-viewFold-2715242: viewFold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec.go
x-reqmd.source-line: 80
x-reqmd.symbol-kind: type
trace: []
```

viewFold derives a FilterView from per-declaration filter decisions taken in
document order. It is the single implementation of the rule, so the stream
path (check, watch, serve — the decision is recorded per requirement while
its attribute map is alive) and the content-tree path (ls, stats, export —
the decision comes from evaluating the same Filter) cannot disagree about
the filtered view.

#### CODE-spec-add-70008e1: add
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec.go
x-reqmd.source-line: 97
x-reqmd.symbol-kind: method
trace: []
```

add records one declaration in document order. The first declaration of an ID
decides its graph membership, because that is the one the graph keeps.

### CODE-spec-newViewFold-d688778: newViewFold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec.go
x-reqmd.source-line: 85
x-reqmd.symbol-kind: function
trace: []
```

### CODE-spec-ViewFromFacts-63d151c: ViewFromFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec.go
x-reqmd.source-line: 112
x-reqmd.symbol-kind: function
trace: []
```

ViewFromFacts derives the view from a stream's facts, whose declarations
carry their own filter decision. Call it only when a filter is active: with no
filter no requirement is marked FilteredIn.

### CODE-spec-ViewFromDocs-72119ea: ViewFromDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec.go
x-reqmd.source-line: 134
x-reqmd.symbol-kind: function
trace: []
```

ViewFromDocs derives the same view from the content tree by evaluating f
once per declaration, in document order. The exports also prune that same
tree, so a filtered tree is walked twice; the graph set cannot be had from
the pruned tree alone, and re-deriving it per command was how ls, stats,
export and the resident workspace came to disagree with check.

### CODE-spec-schemaFailed-d2fc76a: schemaFailed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec.go
x-reqmd.source-line: 150
x-reqmd.symbol-kind: function
trace: []
```

schemaFailed reports whether a schema that did not compile left the tree's
property projection unknowable.

### CODE-spec-Load-1e65d48: Load
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/spec/spec.go
x-reqmd.source-line: 162
x-reqmd.symbol-kind: function
trace: []
```

Load parses root and returns the tree, the filtered view, and the graph.

A file that cannot be read or parsed is collected into Result.ParseErrors
instead of failing the load, so every tree-reading command reports the same
failures and exits 2. Only an unreadable root, an invalid --filter expression,
unreadable --results input, or a graph that cannot be built is an error here.

