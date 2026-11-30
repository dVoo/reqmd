# Package: schema

<!-- reqmd: generated -->

## internal/schema/builtin.go
### IMP-schema-BuiltinAttr-335448c: BuiltinAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: type
trace: []
```

BuiltinAttr describes a single reqmd built-in attribute.

### IMP-schema-builtinDefs-c113c63: builtinDefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: var
trace: []
```

builtinDefs is the canonical list of all reqmd built-in attributes.

Order defines the display order: trace first (most common), then the
remaining attributes in the order they were added to the tool.

### IMP-schema-IsBuiltin-11dd61b: IsBuiltin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: function
trace: []
```

IsBuiltin returns true if name is a reserved reqmd built-in attribute.

### IMP-schema-RejectBuiltinRedefinition-4335d76: RejectBuiltinRedefinition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 100
x-reqmd.symbol-kind: function
trace: []
```

RejectBuiltinRedefinition checks a user schema's attrs map for any
attribute names that are reserved by reqmd. Returns an error listing
all redefined names, or nil if the schema is clean.

### IMP-schema-InjectBuiltins-a14f691: InjectBuiltins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 121
x-reqmd.symbol-kind: function
trace: []
```

InjectBuiltins adds all built-in property definitions to the given
JSON Schema map's "properties" field, creating it if needed.
It does not modify the schema's "required" list — built-ins are
always optional. Each definition is copied, so later schema-specific
edits (see applyStatusAdditions) cannot mutate builtinDefs.

Must be called after Normalize and before Compile (JSON marshal).

## internal/schema/builtin\_test.go
### IMP-schema-TestIsBuiltin-fb6a98f: TestIsBuiltin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 7
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestRejectBuiltinRedefinition\_Empty-9f4ed04: TestRejectBuiltinRedefinition\_Empty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestRejectBuiltinRedefinition\_Clean-0f42f8c: TestRejectBuiltinRedefinition\_Clean
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestRejectBuiltinRedefinition\_RejectsBuiltins-f038a39: TestRejectBuiltinRedefinition\_RejectsBuiltins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestInjectBuiltins\_EmptySchema-8a82c34: TestInjectBuiltins\_EmptySchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 67
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestInjectBuiltins\_ExistingProps-9e6cff3: TestInjectBuiltins\_ExistingProps
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 82
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestRejectBuiltinRedefinition\_JSONSchema-0525396: TestRejectBuiltinRedefinition\_JSONSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestStatus\_BuiltInInjectedWithEnum-028e347: TestStatus\_BuiltInInjectedWithEnum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 124
x-reqmd.symbol-kind: function
trace: []
```

T2: Compile injects the built-in `status` attribute with the canonical
enum [draft, approved] into an empty schema. A subsequent validate
accepts both values and rejects everything else.

### IMP-schema-TestTrace\_BuiltInPattern-9876d61: TestTrace\_BuiltInPattern
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 150
x-reqmd.symbol-kind: function
trace: []
```

TestTrace_BuiltInPattern pins the trace item shape: authored IDs stay
strict (a lowercase typo is a validation error), while source-proxy IDs
(`IMP-<pkg>-<Symbol>-<7hex>`) are accepted so a test can trace to one.

### IMP-schema-contains-eebd9c5: contains
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 189
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-containsStr-6eb2fb0: containsStr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 193
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestInjectBuiltins\_KeepsMalformedProperties-c1b5144: TestInjectBuiltins\_KeepsMalformedProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 206
x-reqmd.symbol-kind: function
trace: []
```

TestInjectBuiltins_KeepsMalformedProperties pins that a non-map `properties`
value is left alone. Replacing it with a built-ins-only map would drop every
user property and silently disable all attribute validation; Normalize
reports the malformed shape instead.

## internal/schema/fast.go
### IMP-schema-fastValidator-384ee60: fastValidator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: type
trace: []
```

fastValidator is a compiled accept-only projection of one schema.

#### IMP-schema-accept-36cbfb0: accept
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 221
x-reqmd.symbol-kind: method
trace: []
```

accept reports true only when the schema certainly accepts attrs.

### IMP-schema-fastSchema-362ebd5: fastSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 35
x-reqmd.symbol-kind: type
trace: []
```

fastSchema is the projection of a property subschema: a scalar, or an array
of scalars.

#### IMP-schema-accept-80b040b: accept
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 244
x-reqmd.symbol-kind: method
trace: []
```

accept reports true only when p certainly accepts v, which must already be
unwrapped.

#### IMP-schema-acceptString-aa6872e: acceptString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 294
x-reqmd.symbol-kind: method
trace: []
```

acceptString applies the string keywords, which the library only consults
for string instances. Length is counted in runes, as there.

#### IMP-schema-acceptNumber-b03cf2a: acceptNumber
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 306
x-reqmd.symbol-kind: method
trace: []
```

acceptNumber applies the numeric keywords, which the library only consults
for number instances.

### IMP-schema-fastRootFields-6a6debb: fastRootFields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 51
x-reqmd.symbol-kind: var
trace: []
```

fastRootFields are the only jsonschema.Schema fields the root may set.
Anything else (a validation keyword the fast path does not implement, or a
field added by a future library version) disqualifies the schema.

### IMP-schema-fastPropFields-f28fc8a: fastPropFields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 58
x-reqmd.symbol-kind: var
trace: []
```

fastPropFields are the only fields a property subschema may set.

### IMP-schema-fastDraft-1b81479: fastDraft
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 69
x-reqmd.symbol-kind: const
trace: []
```

fastDraft is the only $schema the fast path models: draft-07 differs for
items/additionalItems, and an absent $schema means the library's default.

### IMP-schema-buildFastValidator-7559240: buildFastValidator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 73
x-reqmd.symbol-kind: function
trace: []
```

buildFastValidator projects a resolved schema, or returns nil when any part
of it is outside the whitelist. A nil result means "always use the library".

### IMP-schema-fastAdditionalProperties-b6b9a66: fastAdditionalProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 101
x-reqmd.symbol-kind: function
trace: []
```

fastAdditionalProperties classifies additionalProperties. Only the absent,
`true` and `false` forms are handled; a real subschema is out of scope.

### IMP-schema-buildFastSchema-10ba135: buildFastSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 117
x-reqmd.symbol-kind: function
trace: []
```

buildFastSchema projects one property subschema. allowItems is false for the
item schema itself, so arrays of scalars stay the only nesting.

### IMP-schema-fastScalarTypes-e238c2b: fastScalarTypes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 194
x-reqmd.symbol-kind: var
trace: []
```

fastScalarTypes are the type names a property subschema may declare.

### IMP-schema-fastFieldsOK-96931f9: fastFieldsOK
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 202
x-reqmd.symbol-kind: function
trace: []
```

fastFieldsOK reports whether s sets no field outside allowed. `Extra` is
skipped: the library only carries it through marshal/unmarshal and never
validates it, which is what makes `x-reqmd` inert.

### IMP-schema-unwrap-3d4e517: unwrap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 329
x-reqmd.symbol-kind: function
trace: []
```

unwrap follows pointers and interfaces exactly as the library's validator
does before inspecting a value.

### IMP-schema-jsonTypeOf-51a1e4f: jsonTypeOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 339
x-reqmd.symbol-kind: function
trace: []
```

jsonTypeOf mirrors the library's jsonType. ok is false for the kinds the
fast path does not model (structs, funcs, channels, complex, unsafe
pointers): those values go through the library instead.

### IMP-schema-typeMatches-043e801: typeMatches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 370
x-reqmd.symbol-kind: function
trace: []
```

typeMatches mirrors the library's type check, where "number" subsumes
"integer".

### IMP-schema-jsonEqual-3203492: jsonEqual
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 377
x-reqmd.symbol-kind: function
trace: []
```

jsonEqual reports whether v equals the schema literal, in the library's
equality sense: numbers compare by mathematical value (1, 1.0, int64(1) and
uint64(1) are one value), everything else by kind and value.

### IMP-schema-compareNumber-25ed21a: compareNumber
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 395
x-reqmd.symbol-kind: function
trace: []
```

compareNumber returns the sign of the instance number in v minus bound, as
the library computes it: exactly, through a big.Rat on both sides. ok is
false when v is not a number, so the keyword does not apply.

### IMP-schema-compareIntFloat-2d3d5c6: compareIntFloat
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 421
x-reqmd.symbol-kind: function
trace: []
```

compareIntFloat returns the sign of i - f exactly. Going through float64(i)
would round above 2^53 and disagree with the library's rational comparison.

### IMP-schema-compareUintFloat-d4e7977: compareUintFloat
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 446
x-reqmd.symbol-kind: function
trace: []
```

compareUintFloat returns the sign of u - f exactly, for the same reason.

## internal/schema/fast\_test.go
### IMP-schema-fastTestSchema-c684655: fastTestSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: function
trace: []
```

fastTestSchema exercises every keyword the fast path models: required,
additionalProperties: false, scalar types, enum, const, pattern, string and
array bounds, numeric bounds and items.

### IMP-schema-compileFast-a3436a3: compileFast
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: function
trace: []
```

compileFast compiles a schema and fails when it is not fast-path eligible,
so a parity test can never pass vacuously on the library's behalf.

### IMP-schema-libraryAccepts-35068f8: libraryAccepts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 61
x-reqmd.symbol-kind: function
trace: []
```

libraryAccepts runs the library itself. A panic counts as a rejection so the
differential tests keep running for values the library cannot model.

### IMP-schema-assertParity-602036f: assertParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: function
trace: []
```

assertParity asserts the fast path agrees with the library, and optionally
that both reach want (so a case cannot pass because both sides said no).

### IMP-schema-TestFastValidatorParityCases-69c098a: TestFastValidatorParityCases
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 86
x-reqmd.symbol-kind: function
trace: []
```

TestFastValidatorParityCases is the single-case rule matrix: every rule the
fast path implements, with a valid twin and an invalid twin.

### IMP-schema-TestFastValidatorErrorCorpus-f4144f6: TestFastValidatorErrorCorpus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 198
x-reqmd.symbol-kind: function
trace: []
```

TestFastValidatorErrorCorpus replays the error corpus: every requirement the
CLI flags must also be rejected by the fast path, and the clean ones accepted.

### IMP-schema-randomAttrs-fd207dd: randomAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 256
x-reqmd.symbol-kind: function
trace: []
```

randomAttrs builds one attribute map from the schema's property names plus
unknown keys, with values spanning the Go types YAML and callers produce.

### IMP-schema-TestFastValidatorRandomParity-a97cd3e: TestFastValidatorRandomParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 280
x-reqmd.symbol-kind: function
trace: []
```

TestFastValidatorRandomParity is the differential test: 20k random attribute
maps must agree with the library on every one.

### IMP-schema-TestFastValidatorRandomParityNumericFuzz-964326c: TestFastValidatorRandomParityNumericFuzz
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 305
x-reqmd.symbol-kind: function
trace: []
```

TestFastValidatorRandomParityNumericFuzz hunts the exact-comparison edge
cases: bounds and integer values clustered around 2^53 and 2^63, where a
float64 round-trip would disagree with the library's rationals.

### IMP-schema-TestFastValidatorEligibility-42f4775: TestFastValidatorEligibility
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 343
x-reqmd.symbol-kind: function
trace: []
```

TestFastValidatorEligibility asserts the disqualification rules: a schema
using a keyword outside the whitelist must fall back to the library
entirely.

### IMP-schema-fuzzSchema-248a2f2: fuzzSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 440
x-reqmd.symbol-kind: function
trace: []
```

fuzzSchema is a small eligible schema whose keywords the fuzzer exercises.

### IMP-schema-fuzzValue-956e9be: fuzzValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 458
x-reqmd.symbol-kind: function
trace: []
```

fuzzValues decodes one attribute value out of fuzz bytes.

### IMP-schema-FuzzFastValidatorParity-a5acf22: FuzzFastValidatorParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 473
x-reqmd.symbol-kind: function
trace: []
```

FuzzFastValidatorParity asserts the fast path never disagrees with the
library. The fuzz corpus is a seed list of attribute maps; each input is
decoded into up to four (key, value) pairs drawn from the schema's own
keywords plus unknown keys.

### IMP-schema-TestCompileDedupesIdenticalSchemas-6d18a5e: TestCompileDedupesIdenticalSchemas
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 512
x-reqmd.symbol-kind: function
trace: []
```

TestCompileDedupesIdenticalSchemas: a tree repeats the same schema.yaml
across directories, so identical bytes must share one compilation.

### IMP-schema-TestCompileDoesNotDedupeRefSchemas-e621575: TestCompileDoesNotDedupeRefSchemas
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 533
x-reqmd.symbol-kind: function
trace: []
```

TestCompileDoesNotDedupeRefSchemas: a schema with references resolves against
its own base URI, so it must not be shared across directories.

### IMP-schema-TestCompileDoesNotMutateInputOrSharedState-0ab1e5a: TestCompileDoesNotMutateInputOrSharedState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 566
x-reqmd.symbol-kind: function
trace: []
```

TestCompileDoesNotMutateInputOrSharedState: injecting built-ins and appending
x-reqmd.additional-status-values must not reach into the caller's map or the
package-level builtin definitions.

### IMP-schema-TestValidateFastPathIsUsed-ed8976e: TestValidateFastPathIsUsed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 630
x-reqmd.symbol-kind: function
trace: []
```

TestValidateFastPathIsUsed proves the wiring: a clean corpus skips the
library, and a rejected one still produces the library's message.

### IMP-schema-benchSchema-0a2a54d: benchSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 648
x-reqmd.symbol-kind: function
trace: []
```

benchSchema mirrors the shape `reqmd check` validates in bulk: required
priority enum, additionalProperties: false, and the injected built-ins
(trace's ID pattern is the expensive one).

### IMP-schema-benchAttrs-51bec86: benchAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 660
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-BenchmarkValidateLibrary-4478da0: BenchmarkValidateLibrary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 670
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkValidateLibrary is the reference: the library alone.

### IMP-schema-BenchmarkValidateFast-e33107f: BenchmarkValidateFast
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 682
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkValidateFast is the fast path alone.

### IMP-schema-BenchmarkValidateCompiled-0f18c3e: BenchmarkValidateCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 697
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkValidateCompiled is what Pass 1 actually calls.

### IMP-schema-TestFastValidatorAdditionalProperties-34ce330: TestFastValidatorAdditionalProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 710
x-reqmd.symbol-kind: function
trace: []
```

TestFastValidatorAdditionalProperties parities the three additionalProperties
forms the fast path accepts.

## internal/schema/schema.go
### IMP-schema-Compiled-e02bd77: Compiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: type
trace: []
```

Compiled holds a compiled schema ready for validation and property introspection.

#### IMP-schema-Validate-dc2b0c7: Validate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 533
x-reqmd.symbol-kind: method
trace: []
```

Validate checks a requirement's attrs against the compiled schema.

### IMP-schema-Compile-cf14b49: Compile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 58
x-reqmd.symbol-kind: function
trace: []
```

Compile validates the schema, injects built-in attrs, and compiles it
against JSON Schema 2020-12. schemaPath is the directory containing the
schema file.

### IMP-schema-schemaVersions-44f398e: schemaVersions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 138
x-reqmd.symbol-kind: var
trace: []
```

schemaVersions maps every accepted $schema URI (with any trailing '#' and
either scheme) to the exact spelling the validator library recognises. The
library rejects the other spellings at Validate time, which would turn a
config mistake into a per-requirement error, so they are canonicalised here.

### IMP-schema-normalizeSchemaVersion-7423854: normalizeSchemaVersion
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 149
x-reqmd.symbol-kind: function
trace: []
```

normalizeSchemaVersion rejects a $schema outside the two supported drafts
and rewrites an accepted one to the spelling the validator library expects.
It edits the map it is given, so callers pass the injection copy. Normalize
has already rejected a non-string $schema.

### IMP-schema-compiledCache-e77fd6b: compiledCache
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 162
x-reqmd.symbol-kind: var
trace: []
```

compiledCache dedupes compiled schemas by the SHA-256 of their normalized
bytes. Only $ref-free schemas are cached: theirs is the same schema whatever
the base URI, and Validate never mutates a Compiled.

### IMP-schema-compiledCacheMax-db34963: compiledCacheMax
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 169
x-reqmd.symbol-kind: const
trace: []
```

compiledCacheMax bounds the cache; a tree with more distinct schemas than
this drops it wholesale rather than growing without limit.

### IMP-schema-lookupCompiled-01b856d: lookupCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 171
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-storeCompiled-8484b66: storeCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 177
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-hasRef-75f9e51: hasRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 188
x-reqmd.symbol-kind: function
trace: []
```

hasRef reports whether the schema bytes contain a reference. The test is a
substring scan on purpose: a false positive only skips the cache.

### IMP-schema-copyForInjection-72aee6d: copyForInjection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 195
x-reqmd.symbol-kind: function
trace: []
```

copyForInjection returns a copy of a schema map with its own properties map,
so injecting built-ins and status additions leaves the input untouched.

### IMP-schema-TokenPattern-a531635: TokenPattern
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: const
trace: []
```

TokenPattern is the lowercase token shape shared by document-id values,
requires-trace-from coverage tokens (and its built-in item pattern) and
document defaults, which name document-ids or levels.

### IMP-schema-StatusAdditionPattern-8b1e864: StatusAdditionPattern
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 214
x-reqmd.symbol-kind: const
trace: []
```

StatusAdditionPattern matches x-reqmd.additional-status-values entries:
starts with a lowercase letter, then lowercase letters, digits, hyphen, or
underscore.

### IMP-schema-xReqmdKeys-d8b87e5: xReqmdKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 224
x-reqmd.symbol-kind: var
trace: []
```

xReqmdKeys is the complete set of keys accepted inside x-reqmd. Anything
else is a typo (`document_id`, `id_prefix`) or a field reqmd does not
understand, and would otherwise be dropped without a word.

### IMP-schema-validateXReqmd-6107aa7: validateXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 241
x-reqmd.symbol-kind: function
trace: []
```

validateXReqmd type-checks every x-reqmd field so a malformed declaration
fails schema compilation (exit code 2) instead of being silently discarded.
semantic validation of individual values (status additions, coverage
tokens) lives in the dedicated collectors.

### IMP-schema-requireString-6aaec26: requireString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 288
x-reqmd.symbol-kind: function
trace: []
```

requireString accepts a non-empty string value. The caller names the field.

### IMP-schema-requireToken-b4079e0: requireToken
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 301
x-reqmd.symbol-kind: function
trace: []
```

requireToken accepts a non-empty string matching the document-id token
pattern (it is used as a trace-ref prefix, so it must be predictable).

### IMP-schema-validateStringOrList-3a17a1e: validateStringOrList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 314
x-reqmd.symbol-kind: function
trace: []
```

validateStringOrList accepts a single string or a list of non-empty
strings (the shape used by disjoint-check).

### IMP-schema-validateUpstream-ab2a577: validateUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 334
x-reqmd.symbol-kind: function
trace: []
```

validateUpstream type-checks the upstream block: a map with a non-empty
`sources` list of directory paths, and no other keys.

### IMP-schema-collectRequiresTraceFromDefault-9bf7ba8: collectRequiresTraceFromDefault
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 372
x-reqmd.symbol-kind: function
trace: []
```

collectRequiresTraceFromDefault reads x-reqmd.requires-trace-from (the
document-wide default coverage expectation) from a normalized schema map,
validates each token, and returns the cleaned slice. A bare string is
accepted and treated as a one-token list. The empty list is allowed (it
means every requirement in the document opts out of downstream coverage).
Returns nil (no error) when the key is absent.

### IMP-schema-collectStatusAdditions-f44c619: collectStatusAdditions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 424
x-reqmd.symbol-kind: function
trace: []
```

collectStatusAdditions reads x-reqmd.additional-status-values from a
normalized schema map, validates each entry (lowercase only, no
duplication, no built-in collision), and returns the cleaned slice.
Returns nil (no error) when the field is absent or empty — empty
additions are a no-op.

### IMP-schema-applyStatusAdditions-c04654b: applyStatusAdditions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 474
x-reqmd.symbol-kind: function
trace: []
```

applyStatusAdditions appends the validated extension values to the
built-in `status` enum in the schema's properties. Called after
InjectBuiltins so the built-in definition is already present. The enum
slice is copied first: it is shared with the package-level builtinDefs
until InjectBuiltins clones the definition map, and one schema's additions
must never leak into the next.

### IMP-schema-orderedPropertyNames-3c943f8: orderedPropertyNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 501
x-reqmd.symbol-kind: function
trace: []
```

orderedPropertyNames is the single implementation of the property-order
convention: required fields in schema order, then remaining property
keys sorted alphabetically, then built-in attribute names not already
listed. Used by ExtractProperties.

### IMP-schema-Normalize-45f2527: Normalize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 561
x-reqmd.symbol-kind: function
trace: []
```

Normalize validates a schema and checks for built-in redefinition.
The schema must be valid JSON Schema 2020-12 (in YAML map form).
It is returned as-is; built-in attrs are injected later by Compile.

### IMP-schema-validateKeywordShapes-83fda13: validateKeywordShapes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 591
x-reqmd.symbol-kind: function
trace: []
```

validateKeywordShapes rejects a schema whose own keywords have the wrong
JSON type. The tool type-asserts several of them before validation runs
(ExtractProperties, InjectBuiltins), so a malformed one would otherwise drop
out silently and leave every requirement unvalidated instead of failing the
run. Keywords are checked in a fixed order so the reported error is stable.

### IMP-schema-requireStringArray-55d26cf: requireStringArray
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 645
x-reqmd.symbol-kind: function
trace: []
```

requireStringArray enforces an array of strings. The caller names the field.

### IMP-schema-jsonShape-523fc0b: jsonShape
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 661
x-reqmd.symbol-kind: function
trace: []
```

jsonShape names the JSON type of a decoded YAML value for error messages.

### IMP-schema-ExtractProperties-cf4b9c4: ExtractProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 682
x-reqmd.symbol-kind: function
trace: []
```

ExtractProperties extracts property order from a raw JSON Schema map.
Uses the google/jsonschema-go library to parse the schema struct.
Required fields first (in schema's required order), then optional
fields alphabetically, then built-in attributes at the end.

### IMP-schema-Title-85fc48a: Title
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 710
x-reqmd.symbol-kind: function
trace: []
```

Title extracts a human-readable title from a parsed schema.
Uses "$id — title", "$id", or "title" from the JSON Schema.

### IMP-schema-ParseXReqmd-08c877e: ParseXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 731
x-reqmd.symbol-kind: function
trace: []
```

ParseXReqmd is the single reader of a schema's x-reqmd extension block: it
validates the block strictly and decodes it. The block itself is optional
(nil, no error when absent); a malformed one is an error, never a silently
dropped block. The second return value is the validated
x-reqmd.additional-status-values additions.

### IMP-schema-decodeXReqmd-64ce27b: decodeXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 749
x-reqmd.symbol-kind: function
trace: []
```

decodeXReqmd converts the already-validated x-reqmd map into model.XReqmd.
Normalization happens on a shallow copy so the caller's schema map stays
pristine.

## internal/schema/schema\_test.go
### IMP-schema-validSchema-2914ec9: validSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: function
trace: []
```

validSchema is a valid JSON Schema 2020-12 in YAML map form.

### IMP-schema-TestCompile\_HappyPath-33e4447: TestCompile\_HappyPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestCompile\_BadSchema-b42fe2a: TestCompile\_BadSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestValidate\_ValidAttrs-90b6e61: TestValidate\_ValidAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestValidate\_MissingRequired-eec25ac: TestValidate\_MissingRequired
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 67
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestValidate\_WrongEnum-326c419: TestValidate\_WrongEnum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 89
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestValidate\_NilAttrs-6bcbc16: TestValidate\_NilAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 108
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestProperties\_NilSchema-309dfbe: TestProperties\_NilSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 123
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestProperties\_EmptySchema-2e9908c: TestProperties\_EmptySchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 130
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestProperties\_Ordering-b2905a2: TestProperties\_Ordering
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 144
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestProperties\_OnlyRequired-34bcd49: TestProperties\_OnlyRequired
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 169
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestProperties\_NoRequired-4f78a40: TestProperties\_NoRequired
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 192
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestCompile\_StatusAdditionsAccepted-70f42ac: TestCompile\_StatusAdditionsAccepted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 221
x-reqmd.symbol-kind: function
trace: []
```

Status built-in: extension mechanism (additional-status-values)
T8 / T17: additional-status-values accepted and applied to the built-in
`status` enum. Empty array is a no-op (T17), values extend the enum
(T8) so the validator accepts them.

### IMP-schema-TestCompile\_StatusAdditionsEmptyIsNoop-4cd6cc2: TestCompile\_StatusAdditionsEmptyIsNoop
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 244
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestCompile\_StatusAdditionsRejectsBuiltins-6a05643: TestCompile\_StatusAdditionsRejectsBuiltins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 259
x-reqmd.symbol-kind: function
trace: []
```

T9: built-in collision rejected as config-error.

### IMP-schema-TestCompile\_StatusAdditionsRejectsCapitalized-cf7278f: TestCompile\_StatusAdditionsRejectsCapitalized
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 276
x-reqmd.symbol-kind: function
trace: []
```

T10: capitalized additions rejected (lowercase-only is config-error).

### IMP-schema-TestCompile\_StatusAdditionsRejectsDuplicates-e40694d: TestCompile\_StatusAdditionsRejectsDuplicates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 297
x-reqmd.symbol-kind: function
trace: []
```

T18: duplicate additions rejected.

### IMP-schema-TestCompile\_StatusBuiltInIsInjectedAndRedefinitionRejected-787195e: TestCompile\_StatusBuiltInIsInjectedAndRedefinitionRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 316
x-reqmd.symbol-kind: function
trace: []
```

T12: user schema with `properties: {status: ...}` triggers the
built-in redefinition check.

### IMP-schema-TestCompile\_AdditionalPropertiesFalseAcceptsBuiltInStatus-19061c7: TestCompile\_AdditionalPropertiesFalseAcceptsBuiltInStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 337
x-reqmd.symbol-kind: function
trace: []
```

T15: schemas with `additionalProperties: false` (e.g. 00-aspice,
01-stakeholder) must still accept the new built-in `status` attribute.
The built-in is injected before the additionalProperties check runs,
so it's not flagged as an "additional" property.

### IMP-schema-compileWithRTF-989abb7: compileWithRTF
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 373
x-reqmd.symbol-kind: function
trace: []
```

x-reqmd.requires-trace-from document default

### IMP-schema-TestCompile\_RequiresTraceFromDefaultAccepted-d9d1299: TestCompile\_RequiresTraceFromDefaultAccepted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 384
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestCompile\_RequiresTraceFromDefaultRejected-2a1d672: TestCompile\_RequiresTraceFromDefaultRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 396
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestParseXReqmd\_RequiresTraceFromScalarNormalized-c0d0231: TestParseXReqmd\_RequiresTraceFromScalarNormalized
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 420
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestParseXReqmd\_RequiresTraceFromEmptyStaysDistinct-b20ac45: TestParseXReqmd\_RequiresTraceFromEmptyStaysDistinct
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 431
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestParseXReqmd\_RequiresTraceFromAbsentIsNil-9de8c84: TestParseXReqmd\_RequiresTraceFromAbsentIsNil
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 445
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestParseXReqmd\_MalformedBlockIsAnError-19eeb44: TestParseXReqmd\_MalformedBlockIsAnError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 456
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestParseXReqmd\_AbsentBlockIsNil-8e93066: TestParseXReqmd\_AbsentBlockIsNil
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 472
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestCompile\_RejectsMalformedKeywordShapes-f937154: TestCompile\_RejectsMalformedKeywordShapes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 491
x-reqmd.symbol-kind: function
trace: []
```

CS-01: an invalid JSON Schema must fail compilation, never validate nothing
TestCompile_RejectsMalformedKeywordShapes pins that a keyword whose value
has the wrong JSON type stops the schema from compiling. Each case used to
compile: Normalize type-asserted the keyword, dropped it, and InjectBuiltins
replaced a malformed `properties` with a built-ins-only map, so attributes
nothing declared validated clean (a typo silently disabled validation).

### IMP-schema-TestCompile\_MalformedPropertiesStillValidatesNothing-c159904: TestCompile\_MalformedPropertiesStillValidatesNothing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 570
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_MalformedPropertiesStillValidatesNothing is the behaviour the
shape check exists to prevent: with a list-valued `properties`, the tree
used to report every attribute - including undeclared ones - as valid.

### IMP-schema-TestCompile\_UnsupportedSchemaVersionRejected-e7dbbec: TestCompile\_UnsupportedSchemaVersionRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 586
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_UnsupportedSchemaVersionRejected pins that a $schema outside the
two supported drafts fails compilation. The library only rejects the version
at Validate time, which turned a config mistake into one ERROR finding per
requirement (exit 1) instead of a schema error (exit 2).

### IMP-schema-TestCompile\_AcceptedSchemaVersionSpellings-e77ccd3: TestCompile\_AcceptedSchemaVersionSpellings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 608
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_AcceptedSchemaVersionSpellings pins the accepted spellings: both
drafts with either scheme and an optional trailing '#'. Each is canonicalised
to the spelling the validator library recognises, so validation stays live
instead of failing per requirement.

### IMP-schema-TestCompile\_SpecialCharactersInDirectoryName-7ccd702: TestCompile\_SpecialCharactersInDirectoryName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 644
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_SpecialCharactersInDirectoryName pins the file:// base URI: a
directory name is user data, so '#', '%', '?' or a newline in it must stay a
path segment. Building the URI by string concatenation made every tree in
such a directory uncheckable ("must not have a fragment" / invalid escape).

## internal/schema/traceid\_test.go
### IMP-schema-TestTraceRefPatternMatchesRenderer-9d39e22: TestTraceRefPatternMatchesRenderer
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/traceid_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace: []
```

TestTraceRefPatternMatchesRenderer guards the one value that exists twice:
reqmd validates every trace ref against the built-in pattern, while the
renderer rejects a ref before writing it, using its own copy (reqmd-import is
a separate module and must not link reqmd core). Nothing but this test binds
the two, so a change on either side fails here instead of in a user's tree.

## internal/schema/xreqmd\_test.go
### IMP-schema-TestCompile\_XReqmdStrict-cc77a06: TestCompile\_XReqmdStrict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/xreqmd_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_XReqmdStrict checks that a malformed x-reqmd block fails schema
compilation instead of being silently dropped: dropping it took document-id,
level, id-prefix, ignore-status and every other declaration with it, so the
document quietly behaved as a different document.

### IMP-schema-TestCompile\_XReqmdAcceptsValidShapes-e87bc20: TestCompile\_XReqmdAcceptsValidShapes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/xreqmd_test.go
x-reqmd.source-line: 102
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_XReqmdAcceptsValidShapes covers the shapes that must keep
compiling: the full field set, both disjoint-check forms, and the
document-wide empty coverage opt-out.

## reqmd-code/internal/schema/template.go
### IMP-schema-standardSchema-982fa22: standardSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/schema/template.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: var
trace: []
```

go:embed standard_schema.yaml

### IMP-schema-Document-6ec321d: Document
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/schema/template.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: function
trace: []
```

Document returns the document metadata — title, attr properties and the
x-reqmd block — read from standard_schema.yaml. Callers override Key, Dir,
File, Title and the ID prefix per document.

### IMP-schema-asString-30a00ad: asString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/schema/template.go
x-reqmd.source-line: 67
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-asStrings-9ff793a: asStrings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/schema/template.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: function
trace: []
```

