# Package: test\_reqmd\_io

<!-- reqmd: generated -->

## python/tests/test\_reqmd\_io.py
### CODE-test\_reqmd\_io-SCHEMA\_PATH-ae8e619: SCHEMA\_PATH
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 30
x-reqmd.symbol-kind: const
trace: []
```

### CODE-test\_reqmd\_io-published\_schema-97ff86a: published\_schema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 35
x-reqmd.symbol-kind: function
trace: []
```

### CODE-test\_reqmd\_io-ItemTest-8b1f235: ItemTest
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 39
x-reqmd.symbol-kind: type
trace: []
```

#### CODE-test\_reqmd\_io-test\_omits\_empty\_fields-f7053c2: test\_omits\_empty\_fields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 40
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_kind\_distinguishes\_content\_from\_structure-7f258df: test\_kind\_distinguishes\_content\_from\_structure
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 43
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_keeps\_numbers\_and\_false\_fields-271abf9: test\_keeps\_numbers\_and\_false\_fields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 50
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_maps\_to\_kebab\_case-85a4432: test\_maps\_to\_kebab\_case
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 54
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_nested\_children\_render-68d6f9e: test\_nested\_children\_render
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 60
x-reqmd.symbol-kind: method
trace: []
```

### CODE-test\_reqmd\_io-DocumentTest-0a3d39f: DocumentTest
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 67
x-reqmd.symbol-kind: type
trace: []
```

#### CODE-test\_reqmd\_io-test\_requires\_key\_and\_title-4f23e9b: test\_requires\_key\_and\_title
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 68
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_matches\_the\_go\_encoder\_for\_an\_empty\_body-cecdbea: test\_matches\_the\_go\_encoder\_for\_an\_empty\_body
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 74
x-reqmd.symbol-kind: method
trace: []
```

The wire shape is pinned against the Go encoder's own output.

The expected string is what `json.Marshal` writes for
`exchange.Document{Key: "d", Title: "D", Items: []exchange.Item{
{Kind: "section", Title: "S"}}}` — Go's Document has no `omitempty` on
`key`/`title` and drops the empty `body`, and Item drops its empty
`key`. A tag change on either side of the contract fails here.

#### CODE-test\_reqmd\_io-test\_key\_and\_title\_survive\_when\_empty-0875264: test\_key\_and\_title\_survive\_when\_empty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 87
x-reqmd.symbol-kind: method
trace: []
```

Go's Document declares neither field `omitempty`, so an empty one is
still emitted; dropping it here would make the two encoders differ.

#### CODE-test\_reqmd\_io-test\_x\_reqmd\_is\_namespaced-8bc23a5: test\_x\_reqmd\_is\_namespaced
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 94
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_absent\_x\_reqmd\_is\_omitted-c8ed2e4: test\_absent\_x\_reqmd\_is\_omitted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 104
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_explicit\_empty\_requires\_trace\_from\_survives-ef9ad70: test\_explicit\_empty\_requires\_trace\_from\_survives
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 107
x-reqmd.symbol-kind: method
trace: []
```

An empty list is the format's "no downstream coverage" opt-out, so it
must not be dropped like the other empty values.

#### CODE-test\_reqmd\_io-test\_upstream\_is\_a\_block-e0a7008: test\_upstream\_is\_a\_block
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 114
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_imported\_from\_round\_trips-97b91b9: test\_imported\_from\_round\_trips
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 118
x-reqmd.symbol-kind: method
trace: []
```

The document-level import origin survives the wire round-trip, and
an empty one is omitted like the other optional x-reqmd fields.

#### CODE-test\_reqmd\_io-test\_add\_is\_chainable-ec20116: test\_add\_is\_chainable
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 125
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_add\_nests\_under\_parent\_key-1a76b4b: test\_add\_nests\_under\_parent\_key
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 130
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_add\_resolves\_a\_parent\_added\_later-8d428ee: test\_add\_resolves\_a\_parent\_added\_later
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 140
x-reqmd.symbol-kind: method
trace: []
```

A flat source table may list a child before its parent.

#### CODE-test\_reqmd\_io-test\_add\_keeps\_sibling\_order-66ff240: test\_add\_keeps\_sibling\_order
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 149
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_add\_unknown\_parent\_raises\_when\_rendered-3eac33e: test\_add\_unknown\_parent\_raises\_when\_rendered
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 157
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_add\_nests\_below\_the\_top\_level-1f95468: test\_add\_nests\_below\_the\_top\_level
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 163
x-reqmd.symbol-kind: method
trace: []
```

Parent lookup walks the whole tree, not just the top level.

### CODE-test\_reqmd\_io-BundleTest-cbd7c3e: BundleTest
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 173
x-reqmd.symbol-kind: type
trace: []
```

#### CODE-test\_reqmd\_io-test\_declares\_the\_schema\_url-e1adc4a: test\_declares\_the\_schema\_url
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 174
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_to\_json\_is\_valid\_json-8b31360: test\_to\_json\_is\_valid\_json
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 178
x-reqmd.symbol-kind: method
trace:
  - reqmd_io/CODE-reqmd_io-to_json-960ba93
```

#### CODE-test\_reqmd\_io-test\_write\_to\_file-d666727: test\_write\_to\_file
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 182
x-reqmd.symbol-kind: method
trace:
  - reqmd_io/CODE-reqmd_io-write-c799b20
```

#### CODE-test\_reqmd\_io-test\_write\_to\_stdout-6fb2a8a: test\_write\_to\_stdout
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 188
x-reqmd.symbol-kind: method
trace:
  - reqmd_io/CODE-reqmd_io-write-c799b20
```

### CODE-test\_reqmd\_io-TraceRefGrammarTest-c565b1d: TraceRefGrammarTest
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 195
x-reqmd.symbol-kind: type
trace: []
```

The grammar exists three times (this package, exchange.TraceRefPattern in
reqmd-import, and the published schema). Go asserts the first two agree; this
closes the third copy.

#### CODE-test\_reqmd\_io-test\_pattern\_is\_the\_published\_one-ad66433: test\_pattern\_is\_the\_published\_one
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 200
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_verdicts-3a90da0: test\_verdicts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 204
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_the\_schema\_pattern\_rejects\_the\_same\_strings-1677baf: test\_the\_schema\_pattern\_rejects\_the\_same\_strings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 212
x-reqmd.symbol-kind: method
trace: []
```

### CODE-test\_reqmd\_io-PublishedSchemaTest-689f393: PublishedSchemaTest
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 222
x-reqmd.symbol-kind: type
trace: []
```

The neutrality proof, runnable without `jsonschema`: every key the builder
emits is declared by the published schema, and every required key is
present. A field added to `to_dict()` without a matching schema change fails
here.

#### CODE-test\_reqmd\_io-setUp-2d0ab58: setUp
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 228
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-assert\_declared-dfb30a0: assert\_declared
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 232
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-check\_item-c93d699: check\_item
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 240
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-check\_bundle-c8928ba: check\_bundle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 248
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_builder\_emits\_only\_published\_keys-224ffb3: test\_builder\_emits\_only\_published\_keys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 260
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_an\_undeclared\_key\_is\_caught-5037aff: test\_an\_undeclared\_key\_is\_caught
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 286
x-reqmd.symbol-kind: method
trace: []
```

### CODE-test\_reqmd\_io-JsonSchemaConformanceTest-447cb40: JsonSchemaConformanceTest
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 293
x-reqmd.symbol-kind: type
trace: []
```

Full schema validation, skipped when `jsonschema` is not installed (the
published-schema walk above is the dependency-free gate).

#### CODE-test\_reqmd\_io-setUp-9dfef07: setUp
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 297
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-test\_reqmd\_io-test\_generated\_bundle\_matches\_schema-234ff1f: test\_generated\_bundle\_matches\_schema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: python/tests/test_reqmd_io.py
x-reqmd.source-line: 303
x-reqmd.symbol-kind: method
trace: []
```

