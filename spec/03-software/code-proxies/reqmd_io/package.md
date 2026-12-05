# Package: reqmd\_io

<!-- reqmd: generated -->

## python/reqmd\_io/\_\_init\_\_.py
### CODE-reqmd\_io-SCHEMA\_URL-dfaeec4: SCHEMA\_URL
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 46
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reqmd\_io-KIND\_REQUIREMENT-34bc767: KIND\_REQUIREMENT
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 48
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reqmd\_io-KIND\_SECTION-0c8e72b: KIND\_SECTION
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 49
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reqmd\_io-TRACE\_REF\_PATTERN-4e1dd0d: TRACE\_REF\_PATTERN
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 56
x-reqmd.symbol-kind: const
trace: []
```

The grammar reqmd accepts for every trace ref. It exists three times: here,
in reqmd-import/exchange's TraceRefPattern, and as the published schema's
`refs` pattern. The Go test asserts the first two agree and
tests/test_reqmd_io.py asserts this copy does too, so a change to any one
fails.

### CODE-reqmd\_io-\_\_all\_\_-dceea74: \_\_all\_\_
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 61
x-reqmd.symbol-kind: const
trace: []
```

### CODE-reqmd\_io-is\_trace\_ref-6d6f3e1: is\_trace\_ref
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 77
x-reqmd.symbol-kind: function
trace: []
```

Report whether ``value`` is a trace ref reqmd accepts.

Refs and resolved links land in the rendered ``trace:`` list, which reqmd
validates as a whole — a ref outside this grammar makes the rendered tree
invalid, after the import has already "succeeded". Check here first.

### CODE-reqmd\_io-\_clean-0a9e533: \_clean
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 87
x-reqmd.symbol-kind: function
trace: []
```

Drop empty values so the emitted bundle stays small (mirrors the Go
side's `omitempty`).

### CODE-reqmd\_io-Upstream-3236d98: Upstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 94
x-reqmd.symbol-kind: type
trace: []
```

A document's ``x-reqmd.upstream`` block.

#### CODE-reqmd\_io-to\_dict-ea67c28: to\_dict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 99
x-reqmd.symbol-kind: method
trace: []
```

### CODE-reqmd\_io-XReqmd-c8b2fc4: XReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 104
x-reqmd.symbol-kind: type
trace: []
```

Every reqmd-specific decision for one document.

A producer that only knows the neutral part of the format passes no
``x_reqmd`` at all; without ``id_prefix`` a requirement's ID is its bare
key.

#### CODE-reqmd\_io-to\_dict-ec79f94: to\_dict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 134
x-reqmd.symbol-kind: method
trace: []
```

### CODE-reqmd\_io-Item-a926aae: Item
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 152
x-reqmd.symbol-kind: type
trace: []
```

One content item.

``kind`` is the only difference between content and structure: a
requirement renders a reqmd block, a section renders structure only. Items
nest through ``children``; the flat ``parent`` argument of
:meth:`Document.add` is resolved into that tree, so a producer that holds a
flat table never has to build it by hand.

#### CODE-reqmd\_io-to\_dict-ddc0fb6: to\_dict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 172
x-reqmd.symbol-kind: method
trace: []
```

### CODE-reqmd\_io-Requirement-a66ec10: Requirement
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 188
x-reqmd.symbol-kind: type
trace: []
```

One imported requirement, identified by the source tool's own stable id.

``key`` and ``title`` are required: the rendered reqmd ID is the owning
document's ``id_prefix`` + ``key``, and the block belongs to a heading, so a
titleless requirement is rejected. ``links`` name other items by key
(``"17"`` in the same document, ``"brakes/17"`` across documents). ``refs``
hold external requirement IDs; they are passed through verbatim but must be
valid reqmd IDs, because they land in the rendered trace list — see
:func:`is_trace_ref`.

### CODE-reqmd\_io-Section-ec9f374: Section
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 204
x-reqmd.symbol-kind: type
trace: []
```

Structure: a heading with prose and children, never a reqmd block.

A section carries no ``fields``, ``status``, ``links`` or ``refs``; all are
rejected by the renderer, which has no block to put them in. An untitled
section renders as a plain prose block.

### CODE-reqmd\_io-Document-7a8454c: Document
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 216
x-reqmd.symbol-kind: type
trace: []
```

One reqmd document: a schema plus, when it has items, one Markdown file.

``key`` and ``title`` are required. Everything reqmd-specific lives in
``x_reqmd``; a producer that knows nothing about reqmd leaves it as None.

#### CODE-reqmd\_io-add-f7e3675: add
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 233
x-reqmd.symbol-kind: method
trace: []
```

Append an item, under ``parent`` when given. Returns self.

``parent`` may be added before or after this call: pending adds are
folded into the tree by the first :meth:`to_dict`, so a flat source
table (DOORS objects, CSV rows) stays one flat loop and no importer has
to re-implement nesting.

#### CODE-reqmd\_io-\_resolve-b677e15: \_resolve
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 244
x-reqmd.symbol-kind: method
trace: []
```

Fold the pending adds into the item tree, once.

#### CODE-reqmd\_io-to\_dict-3171cbc: to\_dict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 270
x-reqmd.symbol-kind: method
trace: []
```

### CODE-reqmd\_io-collect-b82f179: collect
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 250
x-reqmd.symbol-kind: function
trace: []
```

### CODE-reqmd\_io-Bundle-309242d: Bundle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 286
x-reqmd.symbol-kind: type
trace: []
```

A list of documents: the root of the exchange format.

#### CODE-reqmd\_io-add-64bce80: add
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 291
x-reqmd.symbol-kind: method
trace: []
```

Append a document. Returns self so calls can be chained.

#### CODE-reqmd\_io-to\_dict-bfbb389: to\_dict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 296
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-reqmd\_io-to\_json-960ba93: to\_json
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 302
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-reqmd\_io-write-c799b20: write
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/reqmd_io/__init__.py
x-reqmd.source-line: 305
x-reqmd.symbol-kind: method
trace: []
```

Write the bundle to ``path``; ``"-"`` (the default) writes to stdout.

