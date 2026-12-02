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
x-reqmd.source-line: 31
x-reqmd.symbol-kind: type
trace: []
```

fastValidator is a compiled accept-only projection of one schema.

#### IMP-schema-accept-36cbfb0: accept
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 253
x-reqmd.symbol-kind: method
trace: []
```

accept reports true only when the schema certainly accepts attrs.

### IMP-schema-fastSchema-362ebd5: fastSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 39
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
x-reqmd.source-line: 275
x-reqmd.symbol-kind: method
trace: []
```

accept reports true only when p certainly accepts v.

#### IMP-schema-acceptString-aa6872e: acceptString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 311
x-reqmd.symbol-kind: method
trace: []
```

acceptString applies the string keywords, which the library only consults for
string instances. Length is counted in runes, as there.

#### IMP-schema-acceptNumber-b03cf2a: acceptNumber
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 322
x-reqmd.symbol-kind: method
trace: []
```

acceptNumber applies the numeric keywords, which the library only consults for
number instances.

#### IMP-schema-acceptArray-d7e4160: acceptArray
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 347
x-reqmd.symbol-kind: method
trace: []
```

acceptArray applies the array keywords, which the library only consults for
array instances.

### IMP-schema-fastRootFields-6a6debb: fastRootFields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 55
x-reqmd.symbol-kind: var
trace: []
```

fastRootFields are the only schema fields the root may set. Anything else (a
validation keyword the fast path does not implement, or a keyword field added
by a future library version) disqualifies the schema.

### IMP-schema-fastPropFields-f28fc8a: fastPropFields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 63
x-reqmd.symbol-kind: var
trace: []
```

fastPropFields are the only fields a property subschema may set.

### IMP-schema-buildFastValidator-7559240: buildFastValidator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: function
trace: []
```

buildFastValidator projects a compiled schema, or returns nil when any part of
it is outside the whitelist. A nil result means "always use the library".
raw is the normalized schema the compiled one came from, read only for the
`format` key: the compiler leaves Format nil for a format name it does not
know, so the compiled tree alone cannot tell that the keyword is there.

### IMP-schema-hasFormatKeyword-68e8412: hasFormatKeyword
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 110
x-reqmd.symbol-kind: function
trace: []
```

hasFormatKeyword reports whether a `format` key appears anywhere in the
schema. Format assertions are the library's business, so a schema that asks
for one is never fast-pathed — whatever the format name.

### IMP-schema-fastAdditionalProperties-b6b9a66: fastAdditionalProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 133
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
x-reqmd.source-line: 145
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
x-reqmd.source-line: 202
x-reqmd.symbol-kind: var
trace: []
```

fastScalarTypes are the type names a property subschema may declare.

### IMP-schema-fastTypeName-404e351: fastTypeName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: function
trace: []
```

fastTypeName returns the single declared type, "" when the keyword is absent.
ok is false for a multi-type schema, which the fast path does not model.

### IMP-schema-fastScalarValue-43a1403: fastScalarValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 221
x-reqmd.symbol-kind: function
trace: []
```

fastScalarValue reports whether a schema literal is a scalar the fast path can
compare on its own.

### IMP-schema-fastFieldsOK-96931f9: fastFieldsOK
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 234
x-reqmd.symbol-kind: function
trace: []
```

fastFieldsOK reports whether sch sets no exported field outside allowed.
Unexported fields are the compiler's own bookkeeping — the resource a schema
belongs to, the evaluated-flags — and are never keywords, so they are skipped.

### IMP-schema-jsonTypeOf-51a1e4f: jsonTypeOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 364
x-reqmd.symbol-kind: function
trace: []
```

jsonTypeOf names the JSON type of v exactly as the library's typeOf does. ok
is false for the values it treats as invalid JSON — NaN, ±Inf and every Go
type outside the JSON set — so the fast path never accepts one.

### IMP-schema-typeMatches-043e801: typeMatches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 394
x-reqmd.symbol-kind: function
trace: []
```

typeMatches mirrors the library's type check: every number is a "number", and
an "integer" additionally requires a mathematically integral value.

### IMP-schema-isInteger-018eece: isInteger
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 404
x-reqmd.symbol-kind: function
trace: []
```

isInteger reports whether v is a number with no fractional part, decided the
way the library decides it: through an exact rational built from the decimal
form of the value.

### IMP-schema-numberRat-49fc740: numberRat
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 412
x-reqmd.symbol-kind: function
trace: []
```

numberRat converts an instance or schema number to the exact rational the
library compares with, built from its decimal form as there. ok is false for a
non-number, which leaves the numeric keywords inapplicable.

### IMP-schema-jsonEqual-3203492: jsonEqual
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 426
x-reqmd.symbol-kind: function
trace: []
```

jsonEqual reports whether v equals the schema literal, in the library's
equality sense: numbers compare by mathematical value (1, 1.0 and int64(1) are
one value), everything else by type and value.

## internal/schema/fast\_test.go
### IMP-schema-fastTestSchema-c684655: fastTestSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 17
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
x-reqmd.source-line: 48
x-reqmd.symbol-kind: function
trace: []
```

compileFast compiles a schema and fails when it is not fast-path eligible,
so a parity test can never pass vacuously on the library's behalf.

### IMP-schema-verdicts-9c3c51a: verdicts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: function
trace: []
```

verdicts runs both engines on the instance Validate would hand them. A value
Normalize rejects never reaches either, so both reject it.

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
x-reqmd.source-line: 85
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
x-reqmd.source-line: 197
x-reqmd.symbol-kind: function
trace: []
```

TestFastValidatorErrorCorpus is the rule matrix of the *rejected* requirement
shapes a spec tree produces: one case per rule the fast path must also reject
(missing required, bad enum, wrong type, bounds, pattern, undeclared
attribute, array bounds and item type, bad status, float-for-integer) plus the
twins that must still pass.

### IMP-schema-randomAttrs-fd207dd: randomAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 255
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
x-reqmd.source-line: 279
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
x-reqmd.source-line: 304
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
x-reqmd.source-line: 342
x-reqmd.symbol-kind: function
trace: []
```

TestFastValidatorEligibility asserts the disqualification rules: a schema
using a keyword outside the whitelist must fall back to the library
entirely.

### IMP-schema-TestFastSchemaRejectsNestedDialect-a69b8b2: TestFastSchemaRejectsNestedDialect
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 456
x-reqmd.symbol-kind: function
trace: []
```

TestFastSchemaRejectsNestedDialect: a subschema may switch dialects, so the
2020-12 guard is repeated for property subschemas and a nested resource can
never be fast-pathed.

### IMP-schema-fuzzSchema-248a2f2: fuzzSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 489
x-reqmd.symbol-kind: function
trace: []
```

fuzzSchema is a small eligible schema whose keywords the fuzzer exercises.

### IMP-schema-fuzzValue-956e9be: fuzzValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 507
x-reqmd.symbol-kind: function
trace: []
```

fuzzValues decodes one attribute value out of fuzz bytes.

### IMP-schema-FuzzFastValidatorParity-a5acf22: FuzzFastValidatorParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 522
x-reqmd.symbol-kind: function
trace: []
```

FuzzFastValidatorParity asserts the fast path never disagrees with the
library. The fuzz corpus is a seed list of attribute maps; each input is
decoded into up to four (key, value) pairs drawn from the schema's own
keywords plus unknown keys.

### IMP-schema-TestCompileDedupesWithinOneDirectory-5a178f3: TestCompileDedupesWithinOneDirectory
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 563
x-reqmd.symbol-kind: function
trace: []
```

TestCompileDedupesWithinOneDirectory: a tree repeats the same schema.yaml
across directories, so identical schemas in one directory share one
compilation; the same bytes in another directory must not, because a relative
$ref resolves against the schema's own directory.

### IMP-schema-TestCompile\_LocalDefsRef-88127b2: TestCompile\_LocalDefsRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 591
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_LocalDefsRef: a fragment-only $ref resolves inside the schema
itself, with no external file involved.

### IMP-schema-TestCompileDoesNotMutateInputOrSharedState-0ab1e5a: TestCompileDoesNotMutateInputOrSharedState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 617
x-reqmd.symbol-kind: function
trace: []
```

TestCompileDoesNotMutateInputOrSharedState: injecting built-ins and appending
x-reqmd.additional-status-values must not reach into the caller's map or the
package-level builtin definitions.

### IMP-schema-TestValidateConsultsFastPath-d9b36e6: TestValidateConsultsFastPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 683
x-reqmd.symbol-kind: function
trace: []
```

TestValidateConsultsFastPath proves Validate really routes through the
compiled fast validator: Validate skips the library only when the fast path
has proven acceptance, so a corrupted fast validator that accepts everything
must make an invalid instance pass. Nothing else can explain a nil here.

### IMP-schema-TestValidateFastPathIsUsed-ed8976e: TestValidateFastPathIsUsed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 703
x-reqmd.symbol-kind: function
trace: []
```

TestValidateFastPathIsUsed pins the message a rejected attribute produces
through Validate (the fast path proves acceptance only, so the library renders
every rejection).

### IMP-schema-TestValidateViolationPaths-f30425f: TestValidateViolationPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 721
x-reqmd.symbol-kind: function
trace: []
```

TestValidateViolationPaths pins the attribute path of every leaf violation
shape reqmd relies on: a missing required property at the root, a property,
an array item, a nested object property and an undeclared attribute.

### IMP-schema-TestValidateConcurrentUnderRace-b8c32fa: TestValidateConcurrentUnderRace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 768
x-reqmd.symbol-kind: function
trace: []
```

TestValidateConcurrentUnderRace proves one compiled schema serves the parallel
per-directory validation of `reqmd check`: the library keeps no state between
calls, so a shared *Compiled is safe.

### IMP-schema-benchSchema-0a2a54d: benchSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 796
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
x-reqmd.source-line: 808
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-BenchmarkValidateLibrary-4478da0: BenchmarkValidateLibrary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 818
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkValidateLibrary is the reference: the library alone.

### IMP-schema-BenchmarkValidateFast-e33107f: BenchmarkValidateFast
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 834
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkValidateFast is the fast path alone, on the instance Validate hands
it.

### IMP-schema-BenchmarkValidateCompiled-0f18c3e: BenchmarkValidateCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 852
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkValidateCompiled is what Pass 1 actually calls.

### IMP-schema-TestFastValidatorAdditionalProperties-34ce330: TestFastValidatorAdditionalProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 865
x-reqmd.symbol-kind: function
trace: []
```

TestFastValidatorAdditionalProperties parities the three additionalProperties
forms the fast path accepts.

### IMP-schema-TestValidate\_FalseSubschema-abe86db: TestValidate\_FalseSubschema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 910
x-reqmd.symbol-kind: function
trace: []
```

TestValidate_FalseSubschema pins the message for a schema that holds a false
subschema: the library reports only "false schema", so reqmd names the
keyword the author has to look at.

## internal/schema/introspect.go
### IMP-schema-PropertyInfo-d86ebed: PropertyInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: type
trace: []
```

PropertyInfo describes one schema property for introspection: the projection
the attribute universe and the reporters read.

### IMP-schema-visitKey-2f2c026: visitKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: type
trace: []
```

visitKey identifies one object-level visit. reqCtx is a separate dimension
because a schema first reached through an optional branch must still be walked
as required when allOf/$ref reaches it, and because that is what makes a
cyclic $ref terminate.

### IMP-schema-builtinNames-53cde51: builtinNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 65
x-reqmd.symbol-kind: var
trace: []
```

builtinNames is the set of injected built-in attribute names.

### IMP-schema-extractProperties-adc81e4: extractProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: function
trace: []
```

extractProperties projects the compiled schema onto its property list.

The order is deterministic and authored-first: the document's own property
keys in the order the schema file wrote them, then the names only a composed
schema contributes, alphabetically, then the built-in attributes in their
display order.

### IMP-schema-walkObject-2417db2: walkObject
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 120
x-reqmd.symbol-kind: function
trace: []
```

walkObject collects the property names and required names of one schema node
and of everything composed into it. reqCtx is true when the node is reached
through allOf/$ref of a node that applies to every requirement, which is what
makes its `required` list bind.

### IMP-schema-unionBranches-2a198d3: unionBranches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 182
x-reqmd.symbol-kind: function
trace: []
```

unionBranches folds the union of the given branches' projections into props. A
branch that does not declare the name contributes no constraint, and the union
of a constrained and an unconstrained branch is unconstrained: the value may
come from the branch that allows anything.

### IMP-schema-registerNames-61d32cf: registerNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 214
x-reqmd.symbol-kind: function
trace: []
```

registerNames adds every property name a subtree mentions to the attribute
universe without letting it constrain the projection: this is how a condition's
names participate while its values stay unconstrained.

### IMP-schema-mergeIntersect-85c62cd: mergeIntersect
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 239
x-reqmd.symbol-kind: function
trace: []
```

mergeIntersect folds one property's constraints into the accumulator. A name
reached through two paths that both apply is constrained by both.

### IMP-schema-projectProperty-bc5be1c: projectProperty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 257
x-reqmd.symbol-kind: function
trace: []
```

projectProperty projects one property's own schema onto its metadata.

The property's own declaration, its allOf branches and its $ref all apply, so
they intersect; its anyOf/oneOf branches are alternatives, so they union. A
property-level then/else unions only when the if is two-sided: otherwise the
unmatched side is unconstrained, and narrowing to the stated branch would
claim a constraint the schema does not enforce. A property-level `if` itself
never narrows. The seen set is the cycle guard for a recursive $ref.

### IMP-schema-unionProjection-edd2b3e: unionProjection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 306
x-reqmd.symbol-kind: function
trace: []
```

unionProjection is the union of the given branches' property projections, nil
when no branch is present.

### IMP-schema-typeList-e6934ac: typeList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 323
x-reqmd.symbol-kind: function
trace: []
```

typeList renders a schema's `type` as its canonical list, nil when unstated.

### IMP-schema-enumValues-d73869f: enumValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 332
x-reqmd.symbol-kind: function
trace: []
```

enumValues is the value set a node's enum or const states, nil when it states
neither. A const is a one-value enum.

### IMP-schema-intersectProperty-aa231c4: intersectProperty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 346
x-reqmd.symbol-kind: function
trace: []
```

intersectProperty narrows base by leaf. leaf's unstated fields (nil types,
nil enum, empty title/description, nil default/items) state nothing, so they
leave base as it was — that is what makes the zero PropertyInfo the identity of
this operation and lets registerNames participate without constraining.

### IMP-schema-unionProperty-72400b2: unionProperty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 384
x-reqmd.symbol-kind: function
trace: []
```

unionProperty is the projection of one name across the branches of a union.
The branches are the alternatives a value may come from, so a type or enum
appears only when every branch states one: an unconstrained branch allows
everything, and intersecting the statements instead would fabricate a
constraint the schema does not enforce.

Items follows the same rule one level down: an array's element schema appears
only when every branch states one, and is then the union of those item
projections. A branch that states no items allows any element, so copying one
branch's items would claim a constraint the schema does not enforce.

### IMP-schema-intersectTypes-b12c5d6: intersectTypes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 435
x-reqmd.symbol-kind: function
trace: []
```

intersectTypes narrows the accumulated types to those the node also allows,
keeping the first declaration's canonical order. integer is a subset of number,
so number ∩ integer = integer. An empty result stays an empty, non-nil list:
a contradictory composition is visible as "no common type" rather than quietly
becoming an unconstrained one.

### IMP-schema-unionTypes-6f90800: unionTypes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 458
x-reqmd.symbol-kind: function
trace: []
```

unionTypes returns the types either side allows, in first-declaration order.
integer is a subset of number, so their union is number.

### IMP-schema-intersectEnum-d1492b4: intersectEnum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 482
x-reqmd.symbol-kind: function
trace: []
```

intersectEnum narrows the accumulated enum to the values the node also
accepts, keeping the order of the declaration that came first.

### IMP-schema-unionEnum-84971a2: unionEnum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 496
x-reqmd.symbol-kind: function
trace: []
```

unionEnum returns the values either side allows, in first-declaration order.

### IMP-schema-schemaTitle-d510b0f: schemaTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 508
x-reqmd.symbol-kind: function
trace: []
```

schemaTitle renders a schema's `$id`/`title` spelling: both when it has both,
because "$id — title" is what names a document that declares only an id.

### IMP-schema-Projection-aaaf521: Projection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 531
x-reqmd.symbol-kind: function
trace: []
```

Projection renders the compiled property projection as the comparable map the
baseline diff inspects: one `properties` entry per attribute, carrying its
types, its enum, whether it is required and, for an array, the items schema.
A field that says nothing (no type, no enum, not required) is omitted, so a
delta line names only what actually changed.

The compiled schema is the only place a composed attribute exists, so a change
confined to a vendored base is a schema change here while the raw schema.yaml
says nothing.

### IMP-schema-propertyProjection-374c368: propertyProjection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 543
x-reqmd.symbol-kind: function
trace: []
```

propertyProjection reduces one property to the comparable fields.

## internal/schema/introspect\_test.go
### IMP-schema-propsByName-654d070: propsByName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 9
x-reqmd.symbol-kind: function
trace: []
```

propsByName indexes a compiled schema's projection for assertions.

### IMP-schema-TestCompile\_InheritedProperties-d8441a9: TestCompile\_InheritedProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_InheritedProperties covers the composed case: a leaf composes a
shared base with allOf + a relative $ref. The inherited property is projected,
the base's required list binds through the composition, and the leaf's
narrower enum/type win while keeping the leaf's order.

### IMP-schema-TestCompile\_OptionalBranchesOnlyRegisterProperties-40f36e8: TestCompile\_OptionalBranchesOnlyRegisterProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_OptionalBranchesOnlyRegisterProperties: a property only an anyOf
or oneOf branch declares is part of the attribute universe, but never
required: any single branch satisfying the instance may omit it.

### IMP-schema-TestCompile\_CyclicRefTerminates-c1035ba: TestCompile\_CyclicRefTerminates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 140
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_CyclicRefTerminates: a schema that composes itself terminates,
both at the object level (allOf back to the root) and at the property level
(an array whose items are the definition that declares it).

### IMP-schema-TestCompile\_Title-91e0ad0: TestCompile\_Title
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 186
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_Title pins the schema title spelling: "$id — title", "$id",
"title", or nothing.

### IMP-schema-TestCompile\_DefaultsAndConst-e48d470: TestCompile\_DefaultsAndConst
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 217
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_DefaultsAndConst: Const is a one-value enum, and the outer
declaration's default wins over an inherited one.

### IMP-schema-TestCompile\_AnyOfUnionsTypes-f583106: TestCompile\_AnyOfUnionsTypes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 253
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_AnyOfUnionsTypes: anyOf branches are alternatives, so a property
constrained by them may be of any of their types. The enum is unknowable when
one branch states none, and must stay nil rather than be narrowed to the other
branch's values.

### IMP-schema-TestCompile\_UnionAcrossBranches-822dc60: TestCompile\_UnionAcrossBranches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 303
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_UnionAcrossBranches: several object-level anyOf/oneOf branches that
declare the same property are alternatives too, so their projections union
instead of intersecting to nothing.

### IMP-schema-TestCompile\_OneOfUnionsEnums-b86a81f: TestCompile\_OneOfUnionsEnums
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 326
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_OneOfUnionsEnums: when every branch states values, the union is the
set the property may take.

### IMP-schema-TestCompile\_AllOfIntegerNarrowsNumber-b16aa7f: TestCompile\_AllOfIntegerNarrowsNumber
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 350
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_AllOfIntegerNarrowsNumber pins the type lattice: integer is a
subset of number, so their intersection is integer.

### IMP-schema-TestCompile\_IfDoesNotNarrow-5dfa1ba: TestCompile\_IfDoesNotNarrow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 374
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_IfDoesNotNarrow: an `if` tests a value; it never constrains it,
and a one-sided then/else says nothing about the values the other side allows.
`{if: X, then: A}` also accepts every value X does not match, so the projection
must not claim A's enum — Validate({kind: y}) succeeds while a narrowed
projection would report A's values as the only ones.

### IMP-schema-TestCompile\_TwoSidedIfUnionsThenElse-2730684: TestCompile\_TwoSidedIfUnionsThenElse
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 442
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_TwoSidedIfUnionsThenElse: with both branches present the value does
come from one alternative or the other, so the then and else metadata union
instead of narrowing to the first branch.

### IMP-schema-TestUnionProperty\_Items-c5088b5: TestUnionProperty\_Items
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 478
x-reqmd.symbol-kind: function
trace: []
```

TestUnionProperty_Items pins the items rule: an array's element schema is only
projected when every branch states one (then it is the union of the item
projections), because a branch that states no items allows any element.

### IMP-schema-TestCompile\_AnyOfItemsIsNotCopiedFromOneBranch-f681f38: TestCompile\_AnyOfItemsIsNotCopiedFromOneBranch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 503
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_AnyOfItemsIsNotCopiedFromOneBranch: the same rule through a real
compilation, where the unsound answer used to be visible: anyOf [{items:
string}, {items: integer}] projects no item type while [1] validates.

### IMP-schema-TestCompile\_PrefixItemsIsNotAnItemType-22eeac3: TestCompile\_PrefixItemsIsNotAnItemType
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 541
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_PrefixItemsIsNotAnItemType: with `prefixItems` the `items`
schema describes only the elements after the tuple prefix, so it is not the
array's element schema. Projecting it would reject a value the compiled
schema accepts ([1, "s"] below), which is the same unsoundness the union
rule guards against. The projection therefore states no item type, and every
value the schema accepts is accepted when the projection is applied as a
schema of its own.

### IMP-schema-projectionSchema-2e92242: projectionSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 602
x-reqmd.symbol-kind: function
trace: []
```

projectionSchema renders the projected metadata of the given properties back as
a JSON Schema: exactly the types, enums and item schemas the projection states.
Applied to a value the compiled schema accepts, it is the soundness check.

### IMP-schema-projectedValue-8694ee9: projectedValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 614
x-reqmd.symbol-kind: function
trace: []
```

projectedValue renders one projected property's stated metadata as a schema.

### IMP-schema-TestCompile\_ContradictoryCompositionKeepsWhatItHas-6cc1336: TestCompile\_ContradictoryCompositionKeepsWhatItHas
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 634
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_ContradictoryCompositionKeepsWhatItHas: an empty intersection is a
real answer ("no common type"), not a reason to fabricate one.

### IMP-schema-TestPropertyNames\_BuiltinTailOrder-35cdb3b: TestPropertyNames\_BuiltinTailOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 666
x-reqmd.symbol-kind: function
trace: []
```

TestPropertyNames_BuiltinTailOrder pins the complete built-in tail: a
projection of a schema with no own properties is exactly the six injected
attributes in display order. A prefix-only assertion would let a reordering
of builtinDefs (or a name dropped from the injected set) through.

## internal/schema/load.go
### IMP-schema-Fetcher-5bc5673: Fetcher
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: type
trace: []
```

Fetcher retrieves one schema document by canonical URL and returns its bytes
plus the local path it came from (empty when the transport has no local
file). The local path is what a compilation records as a dependency.

### IMP-schema-fileFetcher-80d04a9: fileFetcher
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: type
trace: []
```

fileFetcher reads a schema from the local filesystem. bounds are the
directories a compilation may read a file ref from: a relative ref may climb
out of the checked subtree, but never out of the repository.

#### IMP-schema-Fetch-fc2e343: Fetch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: method
trace: []
```

Fetch reads a file: URL, refusing anything that is not a regular file inside
the compilation's boundary. The boundary is compared on the symlink-resolved
path, so a link cannot smuggle a read past it, and a path the invoking tree
reaches through a symlink is compared where it really lives.

#### IMP-schema-escape-deaea86: escape
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 71
x-reqmd.symbol-kind: method
trace: []
```

escape is the fail-closed answer for a file ref outside the compilation's
boundary.

#### IMP-schema-within-31dbfaa: within
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 80
x-reqmd.symbol-kind: method
trace: []
```

within reports whether any boundary directory holds path.

### IMP-schema-fileURLPath-ee3e024: fileURLPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 86
x-reqmd.symbol-kind: function
trace: []
```

fileURLPath converts a file: URL to an OS path, Windows drive letters
included.

### IMP-schema-pathToFileURL-e141b31: pathToFileURL
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 109
x-reqmd.symbol-kind: function
trace: []
```

pathToFileURL renders a path as a file: URL. A directory name is user data
("a#b", "a%b", "a b"), so the path must be escaped, never concatenated.

### IMP-schema-loader-67e6f27: loader
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 117
x-reqmd.symbol-kind: type
trace: []
```

loader implements jsonschema.URLLoader for one Compile call: it resolves a
$ref to a local file, decodes it through the one external-document pipeline,
and records the file as a dependency of the compilation. A loader is used by
a single compiler and is not safe for concurrent use.

#### IMP-schema-Load-467a245: Load
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 154
x-reqmd.symbol-kind: method
trace: []
```

Load loads one referenced schema. The URL the library passes is absolute and
already fragment-free; the fragment is stripped again so the cache key is
stable whatever the library hands over.

#### IMP-schema-fetch-9dccaa7: fetch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 171
x-reqmd.symbol-kind: method
trace: []
```

fetch resolves canonical to a file and decodes it. The registry is consulted
first: a vendored $id is what makes a canonical URL resolve offline.

#### IMP-schema-read-6107589: read
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 187
x-reqmd.symbol-kind: method
trace: []
```

read fetches u with f and runs the external-document pipeline over it.

#### IMP-schema-record-02983b8: record
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: method
trace: []
```

record marks a loaded file as a dependency of this compilation.

#### IMP-schema-depPaths-9902a46: depPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 210
x-reqmd.symbol-kind: method
trace: []
```

depPaths returns the sorted, deduplicated dependency paths.

#### IMP-schema-depHashes-cbf97de: depHashes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 215
x-reqmd.symbol-kind: method
trace: []
```

depHashes returns the dependency hashes, nil when nothing was loaded.

#### IMP-schema-unresolved-6a844be: unresolved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 223
x-reqmd.symbol-kind: method
trace: []
```

unresolved is the fail-closed answer for a URL nothing local can serve.

### IMP-schema-loadedSchema-291dbb2: loadedSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 131
x-reqmd.symbol-kind: type
trace: []
```

loadedSchema is one decoded external schema, cached per run by URL.

### IMP-schema-newLoader-c71cb35: newLoader
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 140
x-reqmd.symbol-kind: function
trace: []
```

newLoader returns the loader for one compilation. Only the file scheme is
registered: remote fetching is deliberately disabled. bounds is the
repository boundary every local file read is confined to.

### IMP-schema-isRemoteID-e5169af: isRemoteID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 232
x-reqmd.symbol-kind: function
trace: []
```

isRemoteID reports whether an $id is an http(s) canonical URL.

### IMP-schema-decodeExternalSchema-ff51296: decodeExternalSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 242
x-reqmd.symbol-kind: function
trace: []
```

decodeExternalSchema is the one pipeline every loaded $ref target goes
through: decode, normalize (which also checks keyword shapes and rejects a
built-in redefinition), portability, dialect, hash. A referenced schema is a
shared definition, never a document schema, so it may not carry x-reqmd and
never gets the built-in attributes injected.

### IMP-schema-stripFragment-0691f02: stripFragment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 265
x-reqmd.symbol-kind: function
trace: []
```

stripFragment removes a URL fragment: it addresses a location inside the
document, so the document itself is cached by the fragmentless URL.

### IMP-schema-windowsDriveRef-54bbc34: windowsDriveRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 273
x-reqmd.symbol-kind: var
trace: []
```

windowsDriveRef matches a Windows absolute path used as a reference.

### IMP-schema-checkRefPortability-a41edc0: checkRefPortability
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 279
x-reqmd.symbol-kind: function
trace: []
```

checkRefPortability rejects two things that only work on the machine or the
draft that wrote them: a $ref/$dynamicRef that escapes the repository, and a
nested resource that switches the dialect. Keys are visited in sorted order so
a schema with several bad references always reports the same one.

### IMP-schema-checkPortableNode-524ae2b: checkPortableNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 283
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-nonPortableRef-94a7fbd: nonPortableRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 335
x-reqmd.symbol-kind: function
trace: []
```

nonPortableRef reports why a reference cannot be committed, or false when it
is portable: a fragment ("#/..."), a relative path ("../base.yaml") or a
non-file URI scheme (which resolves through the vendor registry).

## internal/schema/refs\_test.go
### IMP-schema-writeTree-9c0beb7: writeTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 21
x-reqmd.symbol-kind: function
trace: []
```

writeTree materializes files under a fresh temp dir and returns its root.
Keys are slash-separated paths relative to that root.

### IMP-schema-compileDir-e136858: compileDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: function
trace: []
```

compileDir reads dir/schema.yaml the way a consumer does and compiles it.

### IMP-schema-mustCompileDir-d210f55: mustCompileDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-baseEnumSchema-987af9f: baseEnumSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: const
trace: []
```

### IMP-schema-TestCompile\_AllOfWithRelativeRef-4c8f875: TestCompile\_AllOfWithRelativeRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_AllOfWithRelativeRef: a leaf composes a shared base schema with
allOf + a relative $ref, and a pure-allOf leaf (no properties of its own)
still gets the injected built-ins.

### IMP-schema-TestCompile\_SiblingRefResolvesAgainstItsOwnFile-abd90eb: TestCompile\_SiblingRefResolvesAgainstItsOwnFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 124
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_SiblingRefResolvesAgainstItsOwnFile: a relative $ref inside a
referenced file resolves against *that* file, not the leaf, so a base schema
can live next to its own helpers in a subdirectory.

### IMP-schema-TestCompile\_NonPortableRefRejected-521ef75: TestCompile\_NonPortableRefRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 161
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_NonPortableRefRejected: a committed schema tree must resolve on
another machine, so an absolute or machine-specific reference fails loudly —
in the leaf and in a referenced file alike.

### IMP-schema-TestSchemaRegistry\_Lookup-765bf67: TestSchemaRegistry\_Lookup
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: function
trace: []
```

TestSchemaRegistry_Lookup covers resolution: exact $id, the relative-sibling
prefix a template's own $id implies, deduplication of $id, and confinement.

### IMP-schema-TestNewSchemaRegistry\_Errors-1d6a17c: TestNewSchemaRegistry\_Errors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 256
x-reqmd.symbol-kind: function
trace: []
```

TestNewSchemaRegistry_Errors pins the two construction failures: a missing
explicit directory and one $id claimed by two files.

### IMP-schema-TestNewSchemaRegistry\_AutoDiscovery-7b3460e: TestNewSchemaRegistry\_AutoDiscovery
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 279
x-reqmd.symbol-kind: function
trace: []
```

TestNewSchemaRegistry_AutoDiscovery: .reqmd/schemas is found walking upward
from the inspected root, and the walk stops at the VCS root.

### IMP-schema-TestCompile\_RemoteIDResolvesThroughRegistry-edec876: TestCompile\_RemoteIDResolvesThroughRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 315
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_RemoteIDResolvesThroughRegistry: a canonical https $id resolves
to the vendored file, and a relative $ref inside that file resolves to its
sibling without the sibling declaring an $id.

### IMP-schema-TestCompile\_UnresolvedRemoteRefFailsClosed-d0c2a99: TestCompile\_UnresolvedRemoteRefFailsClosed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 360
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_UnresolvedRemoteRefFailsClosed: an unmapped canonical URL is a
hard error that says how to vendor the schema, and a leaf that declares an
http(s) $id is told why its relative refs became URLs.

### IMP-schema-TestCompile\_RefTargetContentRules-64916aa: TestCompile\_RefTargetContentRules
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 399
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_RefTargetContentRules: a referenced schema is a shared
definition, not a document schema, so x-reqmd and a built-in redefinition are
both rejected there.

### IMP-schema-TestCompile\_NestedDialectRejected-501028b: TestCompile\_NestedDialectRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 436
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_NestedDialectRejected: a resource nested below the document root
may declare its own $schema, and the library would honour that dialect for the
subtree while the document claims 2020-12. A subtree on another draft is a
silently weaker rule set, so it is refused; restating 2020-12 is allowed.

### IMP-schema-TestCompile\_UnevaluatedPropertiesWithAllOf-e3ab61b: TestCompile\_UnevaluatedPropertiesWithAllOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 494
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_UnevaluatedPropertiesWithAllOf: a leaf that closes itself with
unevaluatedProperties: false must accept the base's attributes, its own and
the injected built-ins, and reject anything else.

### IMP-schema-TestCompile\_BaseAdditionalProperties-6509547: TestCompile\_BaseAdditionalProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 528
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_BaseAdditionalProperties: additionalProperties: false inside an
allOf branch sees only that branch's own properties, which is plain JSON
Schema composition behaviour — the leaf's own attribute is "additional" from
the base's point of view, and closing the whole object is the leaf's job.

### IMP-schema-TestCompile\_DepCacheInvalidation-562d327: TestCompile\_DepCacheInvalidation
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 559
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_DepCacheInvalidation: a cached compilation is reused only while
its dependency files still hold the same bytes; editing or deleting one
recompiles instead of serving a stale schema.

### IMP-schema-TestCompile\_AuthoredPropertyOrder-9a2ba23: TestCompile\_AuthoredPropertyOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 612
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_AuthoredPropertyOrder: the schema file itself is the source of
property order, because a decoded map has already lost it.

### IMP-schema-TestCompile\_NoRegistryZeroConfig-5c17e8a: TestCompile\_NoRegistryZeroConfig
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 633
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_NoRegistryZeroConfig: a leaf with no external refs compiles
against no registry at all, which is the shape every existing schema has.

### IMP-schema-TestCompile\_RegistryFingerprintSeparatesCompilations-888917b: TestCompile\_RegistryFingerprintSeparatesCompilations
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 658
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_RegistryFingerprintSeparatesCompilations: the compile cache key
must vary with the registry picture. Two registries that map the same
canonical $id to different vendored files must not share one compilation, or
the second document validates against the first one's bytes.

### IMP-schema-TestCompile\_RepositoryBoundary-ca4853c: TestCompile\_RepositoryBoundary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 712
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_RepositoryBoundary: a relative $ref may climb out of the checked
subtree but never out of the repository. A file outside is rejected even
though it exists and is readable — lexically, and through a symlink — while an
explicitly configured schema directory outside the repository stays readable.

### IMP-schema-TestCompile\_PropertyOrderInvalidatesCache-6813a39: TestCompile\_PropertyOrderInvalidatesCache
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 821
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_PropertyOrderInvalidatesCache: a reordered `properties` mapping is
byte-different but JSON-identical (map keys are sorted), and it decides the
projection's column order, so it must not be a cache hit. A byte-identical
schema still is one.

### IMP-schema-TestCompile\_RejectsNestedSchema-e4e2cce: TestCompile\_RejectsNestedSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 864
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_RejectsNestedSchema pins the dialect rule for a nested resource: an
empty $schema passes the "accepted dialect" test at the root (it means the
default draft) but names no dialect when it appears below the root, where the
library would fail later as an unresolved remote ref and name the wrong
problem.

### IMP-schema-TestCompile\_RejectsNestedXReqmd-84bd334: TestCompile\_RejectsNestedXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 882
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_RejectsNestedXReqmd pins the no-silent-drop policy: x-reqmd is read
once, at the document root, so a nested one is rejected instead of ignored.

### IMP-schema-TestNewSchemaRegistry\_SkipsNonMappingSchemas-8888f4a: TestNewSchemaRegistry\_SkipsNonMappingSchemas
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 903
x-reqmd.symbol-kind: function
trace: []
```

TestNewSchemaRegistry_SkipsNonMappingSchemas: a schema directory may hold files
that are valid YAML but not mappings at the top level (a values.yaml list).
Such a file declares no $id, so it indexes nothing; it must not fail every
command.

### IMP-schema-TestCompile\_RegistryBoundaryIsPartOfTheCompilation-2eb8a39: TestCompile\_RegistryBoundaryIsPartOfTheCompilation
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 925
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_RegistryBoundaryIsPartOfTheCompilation pins the registry's
fingerprint: inspectRoot is the fallback repository boundary of a compilation,
so two registries that bound a relative $ref differently must not share one.
A shared compilation let a schema resolve a ref it may not read, or fail one it
may.

### IMP-schema-TestRegistry\_ConfinedJoinStaysInsideTheSchemaDir-f06f0a9: TestRegistry\_ConfinedJoinStaysInsideTheSchemaDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 955
x-reqmd.symbol-kind: function
trace: []
```

TestRegistry_ConfinedJoinStaysInsideTheSchemaDir pins the boundary of a
prefix-mapped sibling reference: it is the indexed schema directory, not the
repository and not the declaring file's directory. Removing the real-path
check from confinedJoin would resolve the symlink below and compile a file
from outside the vendor directory, so this test is the guard's regression.

## internal/schema/registry.go
### IMP-schema-SchemaRegistry-f103c40: SchemaRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: type
trace: []
```

SchemaRegistry resolves a canonical schema URL to the vendored file that
carries it. One registry serves one CLI run: watch and serve rebuild it when
they reload the tree. It is immutable after construction and safe for
concurrent use.

#### IMP-schema-Lookup-c86998e: Lookup
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 154
x-reqmd.symbol-kind: method
trace: []
```

Lookup resolves a canonical (fragmentless) schema URL to a local file: an
exact $id match first, then the longest matching URL prefix. A path that
escapes the declaring schema's root directory is never returned, so a vendor
registry cannot be tricked into reading a file outside its own tree.

#### IMP-schema-Dirs-66952b4: Dirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 179
x-reqmd.symbol-kind: method
trace: []
```

Dirs returns the indexed schema directories, absolute and deduplicated, in
precedence order. Discovery skips them: a vendored schema is a shared
definition, never a document directory.

#### IMP-schema-computeFingerprint-0a5e87f: computeFingerprint
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 191
x-reqmd.symbol-kind: method
trace: []
```

computeFingerprint hashes the indexed directories, the $id mappings and the
inspected tree. File contents are not part of it: a dependency's bytes are
checked per hit. The tree is part of it because inspectRoot is the fallback
repository boundary of a compilation: two registries that bound a relative
$ref differently must not share one compilation.

#### IMP-schema-index-83e1a94: index
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 208
x-reqmd.symbol-kind: method
trace: []
```

index walks one schema directory and records every file that declares a
top-level $id. A file without one is still reachable through a relative ref,
so it is not indexed here.

#### IMP-schema-bounds-b288139: bounds
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 241
x-reqmd.symbol-kind: method
trace: []
```

bounds returns the directories a file $ref of one compilation may resolve
inside: the repository root above dir, else the registry's boundary (the tree
it was built for: a snapshot's extracted repository, or the working tree's
inspected root), else dir itself, plus every indexed schema directory (an
explicitly configured one may live outside the repository, and that is exactly
what it is for). It is nil-safe: a compilation without a registry still has its
own directory as a boundary.

### IMP-schema-idPrefixMapping-a556f15: idPrefixMapping
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 57
x-reqmd.symbol-kind: type
trace: []
```

idPrefixMapping resolves a relative $ref inside an $id-carrying schema to a
file next to it. rootDir is the confinement boundary: a resolved path may
never leave it, neither through `..` nor through a symlink.

### IMP-schema-NewSchemaRegistry-f99c1be: NewSchemaRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 69
x-reqmd.symbol-kind: function
trace: []
```

NewSchemaRegistry indexes the schema directories of one CLI run: the explicit
directories first (a missing one is a hard error, because the caller asked
for it), then every .reqmd/schemas directory found walking upward from
inspectRoot to and including the VCS root (a missing one is silently
ignored). explicitDirs may be nil and inspectRoot may be empty: then the
registry is empty and only relative file refs resolve.

### IMP-schema-NewSnapshotRegistry-f4e9865: NewSnapshotRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 87
x-reqmd.symbol-kind: function
trace: []
```

NewSnapshotRegistry indexes the schema directories of an extracted git
snapshot of repoRoot. It exists because a snapshot is a repository of its own:
the auto-discovered .reqmd/schemas directories are taken from the extracted
tree, never from the working tree the snapshot was extracted from, and an
explicit directory that lives inside repoRoot is indexed from the snapshot's
own copy, so a tag-tree ref can never read uncommitted working-tree bytes. An
explicit directory outside repoRoot stays as configured.

snapshotRoot is the extracted repository (the archive of repoRoot), and
inspectRoot is the tree being inspected inside it: the upward auto-discovery
walk starts there and stops at snapshotRoot, while snapshotRoot itself is the
boundary a compiled schema's file $ref may resolve inside. A spec root that is
a repository subdirectory therefore still reaches a sibling vendored directory,
exactly as the working-tree compilation does.

### IMP-schema-newRegistry-5152a01: newRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 118
x-reqmd.symbol-kind: function
trace: []
```

newRegistry builds the registry. walkRoot is where the upward discovery walk
starts and stopDir is where it ends; empty stopDir means "the VCS root".
boundary is the tree a compiled schema's file $ref may resolve inside, empty
meaning walkRoot. A snapshot splits the two roles: the walk starts at the
inspected spec root, while a ref may reach anything in the extracted
repository.

### IMP-schema-snapshotPath-6d2747f: snapshotPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 141
x-reqmd.symbol-kind: function
trace: []
```

snapshotPath maps a working-tree schema directory onto the extracted snapshot
when it lives inside the compared repository. inRepo reports which happened.

### IMP-schema-repositoryRoot-c0663a8: repositoryRoot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 260
x-reqmd.symbol-kind: function
trace: []
```

repositoryRoot walks upward from dir to the nearest directory holding a VCS
checkout root (.jj or .git) and returns it, or "" when there is none. It is
the boundary of a spec tree: a schema may compose a file anywhere inside the
repository, never outside it.

### IMP-schema-realPath-ee1df2f: realPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 277
x-reqmd.symbol-kind: function
trace: []
```

realPath returns p absolute with symlinks resolved, or p unchanged when it
cannot be resolved: every comparison against a boundary is on real paths, so
a symlinked directory can never smuggle a read past it.

### IMP-schema-schemaDirs-0dff52f: schemaDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 293
x-reqmd.symbol-kind: function
trace: []
```

schemaDirs resolves the directive order: explicit directories (hard error
when missing), then auto-discovered .reqmd/schemas directories nearest first.

### IMP-schema-discoverSchemaDirs-03e1af0: discoverSchemaDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 327
x-reqmd.symbol-kind: function
trace: []
```

discoverSchemaDirs collects the .reqmd/schemas directories CandidateSchemaDirs
names that exist. A candidate that does not exist yet indexes nothing.

### IMP-schema-CandidateSchemaDirs-8027b06: CandidateSchemaDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 342
x-reqmd.symbol-kind: function
trace: []
```

CandidateSchemaDirs names every .reqmd/schemas directory the upward discovery
walk considers for root — nearest first, to and including the VCS root —
whether or not it exists, so a caller can notice one appearing while it
watches. stopDir, when set, is where the walk ends, which is what keeps an
extracted snapshot's discovery inside the snapshot.

### IMP-schema-isVCSRoot-1aae7c4: isVCSRoot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 369
x-reqmd.symbol-kind: function
trace: []
```

isVCSRoot reports whether dir holds a VCS checkout root (.jj or .git). The
auto-discovery walk never climbs past it, so a schema registry in a parent
project is never picked up by accident.

### IMP-schema-IsSchemaFile-6a810b1: IsSchemaFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 380
x-reqmd.symbol-kind: function
trace: []
```

IsSchemaFile reports whether p has a schema file extension: the files a
registry indexes are exactly the files an event can edit.

### IMP-schema-topLevelID-a1c7a62: topLevelID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 392
x-reqmd.symbol-kind: function
trace: []
```

topLevelID reads the top-level $id of one schema file, normalized (a trailing
'#' fragment marker stripped). An absent or non-string $id is not an error:
the file simply is not addressable by URL. A file that is not valid YAML is an
error, because a broken vendored schema is a mistake, not an ignorable file.

### IMP-schema-prefixMappingFor-0ef4fed: prefixMappingFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 415
x-reqmd.symbol-kind: function
trace: []
```

prefixMappingFor derives the URL prefix a file's $id implies. Only an
absolute URL with something after the authority gets a prefix: mapping
"https://" would silently resolve every remote ref into one directory.

### IMP-schema-confinedJoin-9e1d67c: confinedJoin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 428
x-reqmd.symbol-kind: function
trace: []
```

confinedJoin joins rel onto localDir and returns the resulting regular file
only when it stays inside rootDir, with symlinks resolved.

### IMP-schema-withinDir-20c9a1a: withinDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/registry.go
x-reqmd.source-line: 449
x-reqmd.symbol-kind: function
trace: []
```

withinDir reports whether p is root itself or below it.

## internal/schema/schema.go
### IMP-schema-Draft2020Schema-dab3000: Draft2020Schema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: const
trace: []
```

Draft2020Schema is the only $schema reqmd accepts.

### IMP-schema-draft2020-dfb9b7f: draft2020
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: const
trace: []
```

draft2020 is the DraftVersion the library reports for Draft 2020-12.

### IMP-schema-Compiled-e02bd77: Compiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 55
x-reqmd.symbol-kind: type
trace: []
```

Compiled holds a compiled schema ready for validation and property introspection.

#### IMP-schema-Title-b0e5c55: Title
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: method
trace: []
```

Title is the schema's `$id`/`title` spelling: the document title the report
and the HTML page fall back to when a file carries no h1. It is empty when the
schema never compiled.

#### IMP-schema-PropertyNames-1706eb4: PropertyNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: method
trace: []
```

PropertyNames renders the property projection as the ordered name list the
model and the reporters carry.

#### IMP-schema-Validate-dc2b0c7: Validate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 593
x-reqmd.symbol-kind: method
trace: []
```

Validate checks a requirement's attrs against the compiled schema.

### IMP-schema-Compile-cf14b49: Compile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: function
trace: []
```

Compile validates the schema, injects built-in attrs, and compiles it
against JSON Schema 2020-12. schemaPath is the directory containing the
schema file. reg resolves a $ref whose canonical URL is not a local relative
path; it may be nil, and then only relative file refs resolve.

### IMP-schema-newCompiler-5bdfe23: newCompiler
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 196
x-reqmd.symbol-kind: function
trace: []
```

newCompiler returns a compiler for reqmd's dialect: JSON Schema Draft
2020-12, also the draft of a schema that omits $schema, with format
assertions on, resolving every $ref through ld. A compiler accumulates
resources and is not safe for concurrent use, so every Compile gets its own.

### IMP-schema-normalizeSchemaVersion-7423854: normalizeSchemaVersion
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 211
x-reqmd.symbol-kind: function
trace: []
```

normalizeSchemaVersion rejects any $schema that is not Draft 2020-12 and
rewrites the accepted spelling, so the draft never depends on a library
default. An absent or empty $schema means Draft 2020-12 and is written out.
It edits the map it is given, which Normalize already copied; Normalize has
also rejected a non-string $schema.

### IMP-schema-acceptedDialect-615be65: acceptedDialect
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 223
x-reqmd.symbol-kind: function
trace: []
```

acceptedDialect reports whether a $schema spelling is the only dialect reqmd
compiles: Draft 2020-12, with an optional trailing #, or the empty string that
marks an omitted $schema.

### IMP-schema-compiledCache-e77fd6b: compiledCache
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 234
x-reqmd.symbol-kind: var
trace: []
```

compiledCache dedupes compiled schemas by their compile key. Validate never
mutates a Compiled, so entries are shared between documents whose schema,
base directory and registry picture agree.

### IMP-schema-compiledCacheMax-db34963: compiledCacheMax
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 241
x-reqmd.symbol-kind: const
trace: []
```

compiledCacheMax bounds the cache; a tree with more distinct schemas than
this drops it wholesale rather than growing without limit.

### IMP-schema-compileCacheKey-3ca7c30: compileCacheKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 249
x-reqmd.symbol-kind: function
trace: []
```

compileCacheKey identifies one compilation. The base directory is part of it
because a relative $ref resolves against the schema's own directory: two
documents with identical schema bytes must not share a compilation that
loaded a different neighbour. The authored property order is part of it
because a reordered `properties` mapping is byte-different but JSON-identical,
and it decides the projection's column order.

### IMP-schema-lookupCompiled-01b856d: lookupCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 265
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-storeCompiled-8484b66: storeCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 271
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-dropCompiled-3bd5e6a: dropCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 280
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-depsUnchanged-dcbb86f: depsUnchanged
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 288
x-reqmd.symbol-kind: function
trace: []
```

depsUnchanged re-hashes every dependency of a cached compilation. A compiled
schema is only reusable while the files it loaded still hold the same bytes.

### IMP-schema-TokenPattern-a531635: TokenPattern
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 304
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
x-reqmd.source-line: 309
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
x-reqmd.source-line: 319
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
x-reqmd.source-line: 336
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
x-reqmd.source-line: 383
x-reqmd.symbol-kind: function
trace: []
```

requireString accepts a non-empty string value. The caller names the field.

### IMP-schema-requireToken-b4079e0: requireToken
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 396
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
x-reqmd.source-line: 409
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
x-reqmd.source-line: 429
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
x-reqmd.source-line: 467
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
x-reqmd.source-line: 519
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
x-reqmd.source-line: 569
x-reqmd.symbol-kind: function
trace: []
```

applyStatusAdditions appends the validated extension values to the
built-in `status` enum in the schema's properties. Called after
InjectBuiltins so the built-in definition is already present. The enum
slice is copied first: it is shared with the package-level builtinDefs
until InjectBuiltins clones the definition map, and one schema's additions
must never leak into the next.

### IMP-schema-Normalize-45f2527: Normalize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 616
x-reqmd.symbol-kind: function
trace: []
```

Normalize validates a schema and returns a JSON-valued copy of it: YAML-only
values (map[any]any, timestamps) are converted and a malformed keyword fails
here rather than silently dropping out later. Built-in attrs are injected
afterwards by Compile, into the returned copy.

### IMP-schema-normalizeAttrs-ec44fe9: normalizeAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 640
x-reqmd.symbol-kind: function
trace: []
```

normalizeAttrs returns the JSON form of one requirement's attribute map.

### IMP-schema-normalizeMap-0efa747: normalizeMap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 649
x-reqmd.symbol-kind: function
trace: []
```

normalizeMap copies m, converting every value with normalizeValue and naming
the offending key in the error.

### IMP-schema-normalizeValue-0487f7c: normalizeValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 666
x-reqmd.symbol-kind: function
trace: []
```

normalizeValue returns a copy of v holding only JSON values. YAML decodes
mappings with non-string keys and bare timestamps that no JSON encoder
accepts, and the validator needs the JSON type set. time.Time becomes an
RFC 3339 string, matching the parser's own attribute normalization, so the
same literal means the same value in a schema and in a reqmd block.

### IMP-schema-finiteNumber-c2461b2: finiteNumber
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 726
x-reqmd.symbol-kind: function
trace: []
```

finiteNumber passes a number through, rejecting the values JSON cannot encode:
the validator panics on them instead of reporting an error.

### IMP-schema-validateKeywordShapes-83fda13: validateKeywordShapes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 738
x-reqmd.symbol-kind: function
trace: []
```

validateKeywordShapes rejects a schema whose own keywords have the wrong
JSON type. The tool type-asserts several of them before validation runs
(Normalize, InjectBuiltins), so a malformed one would otherwise drop
out silently and leave every requirement unvalidated instead of failing the
run. Keywords are checked in a fixed order so the reported error is stable.

### IMP-schema-requireStringArray-55d26cf: requireStringArray
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 792
x-reqmd.symbol-kind: function
trace: []
```

requireStringArray enforces an array of strings. The caller names the field.

### IMP-schema-jsonShape-523fc0b: jsonShape
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 808
x-reqmd.symbol-kind: function
trace: []
```

jsonShape names the JSON type of a decoded YAML value for error messages.

### IMP-schema-authoredPropertyOrder-074fc35: authoredPropertyOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 831
x-reqmd.symbol-kind: function
trace: []
```

authoredPropertyOrder returns the authored order of the schema file's
top-level `properties` keys. Compile reads the file itself for it: YAML
mapping order survives only in a yaml.Node, and the caller's decoded map has
already lost it. A missing or unreadable file is not an error here — the
caller's map is authoritative for the schema, and the order only feeds
property introspection.

### IMP-schema-ParseXReqmd-08c877e: ParseXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 866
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
x-reqmd.source-line: 884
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
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace: []
```

validSchema is a valid JSON Schema 2020-12 in YAML map form.

### IMP-schema-TestCompile\_HappyPath-33e4447: TestCompile\_HappyPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestCompile\_BadSchema-b42fe2a: TestCompile\_BadSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 43
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestValidate\_ValidAttrs-90b6e61: TestValidate\_ValidAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 51
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestValidate\_MissingRequired-eec25ac: TestValidate\_MissingRequired
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 69
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestValidate\_WrongEnum-326c419: TestValidate\_WrongEnum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 91
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestValidate\_NilAttrs-6bcbc16: TestValidate\_NilAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 110
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestCompile\_StatusAdditionsAccepted-70f42ac: TestCompile\_StatusAdditionsAccepted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: function
trace: []
```

The property projection is tested in introspect_test.go: it is read from the
compiled schema, not from the raw map.
Status built-in: extension mechanism (additional-status-values)
T8 / T17: additional-status-values accepted and applied to the built-in
`status` enum. Empty array is a no-op (T17), values extend the enum
(T8) so the validator accepts them.

### IMP-schema-TestCompile\_StatusAdditionsEmptyIsNoop-4cd6cc2: TestCompile\_StatusAdditionsEmptyIsNoop
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 158
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestCompile\_StatusAdditionsRejectsBuiltins-6a05643: TestCompile\_StatusAdditionsRejectsBuiltins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 173
x-reqmd.symbol-kind: function
trace: []
```

T9: built-in collision rejected as config-error.

### IMP-schema-TestCompile\_StatusAdditionsRejectsCapitalized-cf7278f: TestCompile\_StatusAdditionsRejectsCapitalized
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 190
x-reqmd.symbol-kind: function
trace: []
```

T10: capitalized additions rejected (lowercase-only is config-error).

### IMP-schema-TestCompile\_StatusAdditionsRejectsDuplicates-e40694d: TestCompile\_StatusAdditionsRejectsDuplicates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 211
x-reqmd.symbol-kind: function
trace: []
```

T18: duplicate additions rejected.

### IMP-schema-TestCompile\_StatusBuiltInIsInjectedAndRedefinitionRejected-787195e: TestCompile\_StatusBuiltInIsInjectedAndRedefinitionRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 230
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
x-reqmd.source-line: 251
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
x-reqmd.source-line: 287
x-reqmd.symbol-kind: function
trace: []
```

x-reqmd.requires-trace-from document default

### IMP-schema-TestCompile\_RequiresTraceFromDefaultAccepted-d9d1299: TestCompile\_RequiresTraceFromDefaultAccepted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 298
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestCompile\_RequiresTraceFromDefaultRejected-2a1d672: TestCompile\_RequiresTraceFromDefaultRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 310
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestParseXReqmd\_RequiresTraceFromScalarNormalized-c0d0231: TestParseXReqmd\_RequiresTraceFromScalarNormalized
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 334
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestParseXReqmd\_RequiresTraceFromEmptyStaysDistinct-b20ac45: TestParseXReqmd\_RequiresTraceFromEmptyStaysDistinct
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 345
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestParseXReqmd\_RequiresTraceFromAbsentIsNil-9de8c84: TestParseXReqmd\_RequiresTraceFromAbsentIsNil
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 359
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestParseXReqmd\_MalformedBlockIsAnError-19eeb44: TestParseXReqmd\_MalformedBlockIsAnError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 370
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestParseXReqmd\_AbsentBlockIsNil-8e93066: TestParseXReqmd\_AbsentBlockIsNil
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 386
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestCompile\_RejectsMalformedKeywordShapes-f937154: TestCompile\_RejectsMalformedKeywordShapes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 405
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
x-reqmd.source-line: 484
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
x-reqmd.source-line: 500
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_UnsupportedSchemaVersionRejected pins that a $schema outside
Draft 2020-12 fails compilation. Validating against the wrong dialect would
accept schemas whose keywords mean something else, so it is a schema error
(exit 2), never a per-requirement finding.

### IMP-schema-TestCompile\_SchemaVersionAcceptance-50ecde8: TestCompile\_SchemaVersionAcceptance
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 529
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_SchemaVersionAcceptance pins the accepted spellings: the exact
2020-12 URI with an optional trailing '#', and an absent or empty $schema,
which means 2020-12 as well. Each compiles with validation live, so a
canonicalisation regression cannot pass silently.

### IMP-schema-TestCompile\_UnresolvedRelativeRef-1c58e6a: TestCompile\_UnresolvedRelativeRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 564
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_UnresolvedRelativeRef pins that a $ref to a file that is not
there fails compilation and names the missing target. A document is validated
against its own schema.yaml plus the files it references, so a typo in a
neighbour must not compile to a silently unvalidated attribute.

### IMP-schema-TestValidate\_FormatAssertions-bb9ae59: TestValidate\_FormatAssertions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 578
x-reqmd.symbol-kind: function
trace: []
```

### IMP-schema-TestCompile\_YAMLOnlyValues-c88bb4d: TestCompile\_YAMLOnlyValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 626
x-reqmd.symbol-kind: function
trace: []
```

TestCompile_YAMLOnlyValues pins the schema side of Normalize: an unquoted
date becomes the same RFC 3339 string the parser gives the same literal in a
reqmd block, and a non-finite number is a schema error (it cannot be encoded
as JSON).

### IMP-schema-TestValidate\_YAMLOnlyValues-4ae7504: TestValidate\_YAMLOnlyValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 658
x-reqmd.symbol-kind: function
trace: []
```

TestValidate_YAMLOnlyValues pins the attribute side: a NaN attribute is
reported, never a panic from the validator's rational comparison, and a map
with non-string keys is named instead of silently dropped.

### IMP-schema-TestCompile\_SpecialCharactersInDirectoryName-7ccd702: TestCompile\_SpecialCharactersInDirectoryName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 686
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

## internal/schema/violations.go
### IMP-schema-violationPrinter-20b3b09: violationPrinter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 26
x-reqmd.symbol-kind: var
trace: []
```

### IMP-schema-wrapValidationError-77f17a3: wrapValidationError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: function
trace: []
```

wrapValidationError renders the library's error tree and adds the status hint,
so an author who wrote "Draft" or "Approved" sees the built-in values at once.
The hint is gated on the attribute being present and on a violation line about
that attribute, so a sibling such as "status_note" never draws it.

### IMP-schema-isAbout-f863ef9: isAbout
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: function
trace: []
```

isAbout reports whether one rendered violation line is about the named
attribute: lines are joined with "; " and an attributed line starts with its
path, so the whole token matches and "status_note" does not answer for
"status". A line at the instance root carries no path and never matches.

### IMP-schema-violationMessage-788e786: violationMessage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 58
x-reqmd.symbol-kind: function
trace: []
```

violationMessage joins one line per leaf violation, sorted so an instance with
several violations always renders the same message (the library reports them
in map iteration order). A wrapper with nothing beneath it ("allOf failed") is
not a leaf: reporting it would name a keyword instead of what the author got
wrong.

### IMP-schema-collectLeaves-506b97a: collectLeaves
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 71
x-reqmd.symbol-kind: function
trace: []
```

collectLeaves appends one line per leaf violation.

### IMP-schema-isWrapper-903f5b7: isWrapper
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: function
trace: []
```

isWrapper reports whether an error only groups the violations beneath it: the
schema and group wrappers, a $ref hop (the library wraps every referenced
failure in one), and allOf, whose subschemas are genuinely conjunctive.

### IMP-schema-falseSchemaMessage-0780b17: falseSchemaMessage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 107
x-reqmd.symbol-kind: function
trace: []
```

falseSchemaMessage names the keyword that holds a false schema, read from the
subschema's location ("…/schema.yaml#/unevaluatedProperties"). An author
cannot act on the library's bare "false schema".

### IMP-schema-attributePath-6181fcb: attributePath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 117
x-reqmd.symbol-kind: function
trace: []
```

attributePath renders the library's instance-location tokens as a reqmd
attribute path: empty at the root, `priority` for a property, `trace[0]` for
an array item, `meta.owner` for a nested object property.

### IMP-schema-isIndexToken-954a395: isIndexToken
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: function
trace: []
```

isIndexToken reports whether an instance-location token indexes an array. A
numeric object key is rendered the same way; it is the JSON Pointer
convention, not a guess about the value.

## internal/schema/violations\_test.go
### IMP-schema-violationsSchema-cd6da17: violationsSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace: []
```

violationsSchema is one schema covering the leaf shapes the renderer has to
name: a flat property, an array item, a nested object, the three combinators
and an undeclared attribute.

### IMP-schema-renderMessage-a827c5b: renderMessage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 46
x-reqmd.symbol-kind: function
trace: []
```

renderMessage renders the failure Compile+Validate reports for attrs.

### IMP-schema-TestViolationMessage-bc87352: TestViolationMessage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 62
x-reqmd.symbol-kind: function
trace: []
```

TestViolationMessage pins the rendered text of every leaf shape, and proves
the line order does not depend on the library's map iteration order: each case
is rendered many times and must always produce the same string.

### IMP-schema-TestViolationWrappersAreNotLeaves-e02a138: TestViolationWrappersAreNotLeaves
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 124
x-reqmd.symbol-kind: function
trace: []
```

TestViolationWrappersAreNotLeaves: a wrapper only groups the violations
beneath it, and a wrapper with nothing beneath it renders nothing at all —
"allOf failed" names a keyword instead of what the author got wrong.

### IMP-schema-TestViolationFalseSchema-09e00a5: TestViolationFalseSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 156
x-reqmd.symbol-kind: function
trace: []
```

TestViolationFalseSchema: the library's bare "false schema" names no keyword,
so reqmd reads it from the subschema location and falls back when the location
carries no keyword pointer.

### IMP-schema-TestViolationStatusHint-fddbe20: TestViolationStatusHint
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 180
x-reqmd.symbol-kind: function
trace: []
```

TestViolationStatusHint: the hint is gated on both the status attribute and a
violation line about it, so it never pollutes an unrelated failure — not even
one of a sibling whose name starts with "status".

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

