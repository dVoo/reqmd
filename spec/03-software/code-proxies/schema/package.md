# Package: schema

<!-- reqmd: generated -->

## internal/schema/bench50k\_test.go
### CODE-schema-bench50kItems-a7bcac0: bench50kItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/bench50k_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: const
trace: []
```

The 50k benchmark answers one question with a number: how much does a tree of
realistic requirement attrs cost when the library validator runs instead of
the accept-only fast path? `reqmd check` validates one instance per
requirement, so the per-instance difference is the whole story of Pass 1.

The schema below exercises every rule the fast path implements (enum, pattern,
integer bounds, array items with an enum, additionalProperties: false) and
stays eligible for it, so both engines run the same rules on the same bytes.

### CODE-schema-bench50kSchema-a1287d7: bench50kSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/bench50k_test.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: function
trace: []
```

bench50kSchema is a plausible document schema: flat, strict, and inside the
fast path's whitelist.

### CODE-schema-bench50kAttrs-b384854: bench50kAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/bench50k_test.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: function
trace: []
```

bench50kAttrs renders one instance of a deterministic mix: every 50th is
invalid, cycling through the six rejection rules, so the benchmark measures
the reject path too - that is the path where the library's error tree costs
the most and the fast path bails out to it anyway.

### CODE-schema-BenchmarkValidate50k-ab3ece1: BenchmarkValidate50k
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/bench50k_test.go
x-reqmd.source-line: 75
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkValidate50k compares the three ways Pass 1 can spend an instance:
the library validator, the accept-only fast path, and Compiled.Validate, which
is what internal/parser actually calls (it normalizes first, then picks).

Run it with:

	go test ./internal/schema/ -run '^$' -bench BenchmarkValidate50k -benchmem -benchtime=20x

## internal/schema/builtin.go
### CODE-schema-BuiltinAttr-335448c: BuiltinAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: type
trace: []
```

BuiltinAttr describes a single reqmd built-in attribute.

### CODE-schema-builtinDefs-c113c63: builtinDefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: var
trace: []
```

builtinDefs is the canonical list of all reqmd built-in attributes.

Order defines the display order: trace first (most common), then the
remaining attributes in the order they were added to the tool.

### CODE-schema-IsBuiltin-11dd61b: IsBuiltin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 90
x-reqmd.symbol-kind: function
trace: []
```

IsBuiltin returns true if name is a reserved reqmd built-in attribute.

### CODE-schema-RejectBuiltinRedefinition-4335d76: RejectBuiltinRedefinition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 103
x-reqmd.symbol-kind: function
trace: []
```

RejectBuiltinRedefinition checks a document schema's own properties map for
attribute names that are reserved by reqmd. Returns an error listing
all redefined names, or nil if the schema is clean. Built-ins declared by a
composed subschema are caught by rejectRootBuiltins once the schema compiles.

### CODE-schema-rejectRootBuiltins-4423103: rejectRootBuiltins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 136
x-reqmd.symbol-kind: function
trace: []
```

rejectRootBuiltins rejects a reserved reqmd built-in declared by any object
subschema the document root is composed of: its allOf/anyOf/oneOf branches,
its dependentSchemas partitions, its then/else parts, and the $ref and
$dynamicRef targets those resolve to. Only the root object's attribute
namespace is reserved — an object schema nested below a property may name an
attribute `status` or `version` without redefining the built-in.

An `if` subschema is a condition, not an assertion: it cannot narrow the
injected built-in, so naming `status` there (or in the $ref it names)
expresses `if status is approved, then …` — the most plausible conditional
in a reqmd tree, and a legal one. Its own properties and references are
therefore walked as non-binding; a node reached through it is still checked
when a binding path reaches that same node.

The root's own properties are skipped: InjectBuiltins put the built-ins
there, and a user declaration at that level is already a Normalize error. So
the root's properties are never checked, while everything it composes (its
$ref included) is binding. A $ref back to the root is pre-marked as seen, so
it cannot report the injected definitions as a redefinition.

### CODE-schema-walkKey-8997bb4: walkKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 141
x-reqmd.symbol-kind: type
trace: []
```

seen is keyed by the node and whether this path asserts the node: a node
first reached as a condition is still a redefinition when a binding path
reaches it later. The binding entry for the root is pre-marked.

### CODE-schema-InjectBuiltins-a14f691: InjectBuiltins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin.go
x-reqmd.source-line: 198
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
### CODE-schema-TestIsBuiltin-fb6a98f: TestIsBuiltin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 8
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-IsBuiltin-11dd61b
```

### CODE-schema-TestRejectBuiltinRedefinition\_Empty-9f4ed04: TestRejectBuiltinRedefinition\_Empty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-RejectBuiltinRedefinition-4335d76
```

### CODE-schema-TestRejectBuiltinRedefinition\_Clean-0f42f8c: TestRejectBuiltinRedefinition\_Clean
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-RejectBuiltinRedefinition-4335d76
```

### CODE-schema-TestRejectBuiltinRedefinition\_RejectsBuiltins-f038a39: TestRejectBuiltinRedefinition\_RejectsBuiltins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 51
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-RejectBuiltinRedefinition-4335d76
```

### CODE-schema-TestInjectBuiltins\_EmptySchema-8a82c34: TestInjectBuiltins\_EmptySchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 68
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-InjectBuiltins-a14f691
```

### CODE-schema-TestInjectBuiltins\_ExistingProps-9e6cff3: TestInjectBuiltins\_ExistingProps
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 83
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-InjectBuiltins-a14f691
```

### CODE-schema-TestRejectBuiltinRedefinition\_JSONSchema-0525396: TestRejectBuiltinRedefinition\_JSONSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 104
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-RejectBuiltinRedefinition-4335d76
```

### CODE-schema-TestCompile\_RejectsBuiltinInAllOfAndDefs-dac5029: TestCompile\_RejectsBuiltinInAllOfAndDefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 126
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_RejectsBuiltinInAllOfAndDefs: a built-in declared inside a
root-composed branch — a composition keyword or a $defs entry the root
$refs — used to slip past the properties-only check and narrow the injected
built-in (status: enum [custom], say) instead of being rejected.

### CODE-schema-TestCompile\_RejectsBuiltinBehindInPlaceApplicators-abe18fd: TestCompile\_RejectsBuiltinBehindInPlaceApplicators
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 172
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_RejectsBuiltinBehindInPlaceApplicators: `dependentSchemas` and
`$dynamicRef` apply to the same object instance as the root, so a reserved
name declared there narrows the injected built-in exactly like an allOf
branch does. Both used to compile.

### CODE-schema-TestCompile\_RejectsBuiltinReachedThroughIfFirst-786d4f5: TestCompile\_RejectsBuiltinReachedThroughIfFirst
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 219
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_RejectsBuiltinReachedThroughIfFirst: the walk memo must key on
whether the node is reached as an assertion, not on the node alone. A node
first seen through the non-binding `if` is still a redefinition when a
binding path reaches the same schema later.

### CODE-schema-TestCompile\_AllowsBuiltinInIfCondition-ee44a0c: TestCompile\_AllowsBuiltinInIfCondition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 243
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_AllowsBuiltinInIfCondition: an `if` subschema is a condition,
never an assertion, so conditioning on a built-in attribute is legal. Only
walking it for property redefinitions rejected
`if: {properties: {status: {const: review}}}, then: {required: [...]}`,
the most plausible conditional in a tree that extends the status enum.

### CODE-schema-TestCompile\_AllowsBuiltinReachedOnlyThroughIf-55b84d1: TestCompile\_AllowsBuiltinReachedOnlyThroughIf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 267
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_AllowsBuiltinReachedOnlyThroughIf: the non-binding status of an
`if` propagates into the $ref it names, so a shared definition that declares
`status` is a condition when only an `if` reaches it. The same definition
reached from `then` is rejected (TestCompile_RejectsBuiltinReachedThroughIfFirst).

### CODE-schema-TestCompile\_AllowsBuiltinInCompoundIfCondition-6c2b977: TestCompile\_AllowsBuiltinInCompoundIfCondition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 287
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_AllowsBuiltinInCompoundIfCondition: everything an `if` composes
inherits its non-binding status, so a compound condition (allOf/anyOf/oneOf,
dependentSchemas, then/else below it, or a $ref to any of those) may test a
built-in. Propagating `binding` back to true inside the condition rejected an
`if: {allOf: …}` that names `status`, the ordinary way to condition on two
attributes at once.

### CODE-schema-TestStatus\_BuiltInInjectedWithEnum-028e347: TestStatus\_BuiltInInjectedWithEnum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 342
x-reqmd.symbol-kind: function
trace: []
```

T2: Compile injects the built-in `status` attribute with the canonical
enum [draft, approved] into an empty schema. A subsequent validate
accepts both values and rejects everything else.

### CODE-schema-TestTrace\_BuiltInPattern-9876d61: TestTrace\_BuiltInPattern
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 368
x-reqmd.symbol-kind: function
trace: []
```

TestTrace_BuiltInPattern pins the trace item shape: authored IDs stay
strict (a lowercase typo is a validation error), while source-proxy IDs
(`<id-prefix><pkg>-<Symbol>-<7hex>`) are accepted so a test can trace to one.

### CODE-schema-contains-eebd9c5: contains
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 407
x-reqmd.symbol-kind: function
trace: []
```

### CODE-schema-containsStr-6eb2fb0: containsStr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 411
x-reqmd.symbol-kind: function
trace: []
```

### CODE-schema-TestInjectBuiltins\_KeepsMalformedProperties-c1b5144: TestInjectBuiltins\_KeepsMalformedProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/builtin_test.go
x-reqmd.source-line: 424
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-InjectBuiltins-a14f691
```

TestInjectBuiltins_KeepsMalformedProperties pins that a non-map `properties`
value is left alone. Replacing it with a built-ins-only map would drop every
user property and silently disable all attribute validation; Normalize
reports the malformed shape instead.

## internal/schema/disjoint.go
### CODE-schema-ValidateDisjointAttrs-714986e: ValidateDisjointAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/disjoint.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: function
trace: []
```

ValidateDisjointAttrs rejects a disjoint-check attribute that no compiled
schema declares, or that every declaring schema types as something other than
an array.

## internal/schema/disjoint\_test.go
### CODE-schema-TestValidateDisjointAttrs-e9c7b7a: TestValidateDisjointAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/disjoint_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-ValidateDisjointAttrs-714986e
```

TestValidateDisjointAttrs pins the rule that keeps the disjoint-attribute gate
honest: a configured name must be declared by some schema in the tree, and at
least one declaring schema must type it as an array (or say nothing about its
type). Anything else compares nothing and passes.

## internal/schema/fast.go
### CODE-schema-fastValidator-384ee60: fastValidator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: type
trace: []
```

fastValidator is a compiled accept-only projection of one schema.

#### CODE-schema-accept-36cbfb0: accept
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 270
x-reqmd.symbol-kind: method
trace: []
```

accept reports true only when the schema certainly accepts attrs.

### CODE-schema-fastSchema-362ebd5: fastSchema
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

#### CODE-schema-accept-80b040b: accept
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 292
x-reqmd.symbol-kind: method
trace: []
```

accept reports true only when p certainly accepts v.

#### CODE-schema-acceptString-aa6872e: acceptString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 328
x-reqmd.symbol-kind: method
trace: []
```

acceptString applies the string keywords, which the library only consults for
string instances. Length is counted in runes, as there.

#### CODE-schema-acceptNumber-b03cf2a: acceptNumber
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 339
x-reqmd.symbol-kind: method
trace: []
```

acceptNumber applies the numeric keywords, which the library only consults for
number instances.

#### CODE-schema-acceptArray-d7e4160: acceptArray
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 364
x-reqmd.symbol-kind: method
trace: []
```

acceptArray applies the array keywords, which the library only consults for
array instances.

### CODE-schema-fastRootFields-6a6debb: fastRootFields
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

### CODE-schema-fastPropFields-f28fc8a: fastPropFields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 63
x-reqmd.symbol-kind: var
trace: []
```

fastPropFields are the only fields a property subschema may set.

### CODE-schema-buildFastValidator-7559240: buildFastValidator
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

### CODE-schema-hasFormatKeyword-68e8412: hasFormatKeyword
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

### CODE-schema-fastAdditionalProperties-b6b9a66: fastAdditionalProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 146
x-reqmd.symbol-kind: function
trace: []
```

fastAdditionalProperties classifies additionalProperties. The absent form,
`true`/`false`, and the compiled `{}`/`false` subschema (which the library
represents as a boolean schema) are handled; a real subschema is out of scope.

### CODE-schema-buildFastSchema-10ba135: buildFastSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 162
x-reqmd.symbol-kind: function
trace: []
```

buildFastSchema projects one property subschema. allowItems is false for the
item schema itself, so arrays of scalars stay the only nesting.

### CODE-schema-fastScalarTypes-e238c2b: fastScalarTypes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 219
x-reqmd.symbol-kind: var
trace: []
```

fastScalarTypes are the type names a property subschema may declare.

### CODE-schema-fastTypeName-404e351: fastTypeName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 226
x-reqmd.symbol-kind: function
trace: []
```

fastTypeName returns the single declared type, "" when the keyword is absent.
ok is false for a multi-type schema, which the fast path does not model.

### CODE-schema-fastScalarValue-43a1403: fastScalarValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 238
x-reqmd.symbol-kind: function
trace: []
```

fastScalarValue reports whether a schema literal is a scalar the fast path can
compare on its own.

### CODE-schema-fastFieldsOK-96931f9: fastFieldsOK
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 251
x-reqmd.symbol-kind: function
trace: []
```

fastFieldsOK reports whether sch sets no exported field outside allowed.
Unexported fields are the compiler's own bookkeeping — the resource a schema
belongs to, the evaluated-flags — and are never keywords, so they are skipped.

### CODE-schema-jsonTypeOf-51a1e4f: jsonTypeOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 381
x-reqmd.symbol-kind: function
trace: []
```

jsonTypeOf names the JSON type of v exactly as the library's typeOf does. ok
is false for the values it treats as invalid JSON — NaN, ±Inf and every Go
type outside the JSON set — so the fast path never accepts one.

### CODE-schema-typeMatches-043e801: typeMatches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 411
x-reqmd.symbol-kind: function
trace: []
```

typeMatches mirrors the library's type check: every number is a "number", and
an "integer" additionally requires a mathematically integral value.

### CODE-schema-isInteger-018eece: isInteger
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 421
x-reqmd.symbol-kind: function
trace: []
```

isInteger reports whether v is a number with no fractional part, decided the
way the library decides it: through an exact rational built from the decimal
form of the value.

### CODE-schema-numberRat-49fc740: numberRat
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 429
x-reqmd.symbol-kind: function
trace: []
```

numberRat converts an instance or schema number to the exact rational the
library compares with, built from its decimal form as there. ok is false for a
non-number, which leaves the numeric keywords inapplicable.

### CODE-schema-JSONEqual-6fd7ed2: JSONEqual
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 445
x-reqmd.symbol-kind: function
trace: []
```

JSONEqual reports whether two JSON values are equal in the library's sense:
numbers compare by mathematical value (1, 1.0 and int64(1) are one value),
arrays and objects element by element, everything else by type and value.
Schema enums and projected types are compared with it, so one number spelled
by YAML and by JSON does not read as a change.

### CODE-schema-jsonEqual-3203492: jsonEqual
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast.go
x-reqmd.source-line: 477
x-reqmd.symbol-kind: function
trace: []
```

jsonEqual reports whether v equals the schema literal, in the library's
equality sense: numbers compare by mathematical value (1, 1.0 and int64(1) are
one value), everything else by type and value.

## internal/schema/fast\_test.go
### CODE-schema-fastTestSchema-c684655: fastTestSchema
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

### CODE-schema-compileFast-a3436a3: compileFast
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

### CODE-schema-verdicts-9c3c51a: verdicts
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

### CODE-schema-assertParity-602036f: assertParity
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

### CODE-schema-TestFastValidatorParityCases-69c098a: TestFastValidatorParityCases
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 85
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-fastValidator-384ee60
```

TestFastValidatorParityCases is the single-case rule matrix: every rule the
fast path implements, with a valid twin and an invalid twin.

### CODE-schema-TestFastValidatorErrorCorpus-f4144f6: TestFastValidatorErrorCorpus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 197
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-fastValidator-384ee60
```

TestFastValidatorErrorCorpus is the rule matrix of the *rejected* requirement
shapes a spec tree produces: one case per rule the fast path must also reject
(missing required, bad enum, wrong type, bounds, pattern, undeclared
attribute, array bounds and item type, bad status, float-for-integer) plus the
twins that must still pass.

### CODE-schema-randomAttrs-fd207dd: randomAttrs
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

### CODE-schema-TestFastValidatorRandomParity-a97cd3e: TestFastValidatorRandomParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 279
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-fastValidator-384ee60
```

TestFastValidatorRandomParity is the differential test: 20k random attribute
maps must agree with the library on every one.

### CODE-schema-TestFastValidatorRandomParityNumericFuzz-964326c: TestFastValidatorRandomParityNumericFuzz
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 304
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-fastValidator-384ee60
```

TestFastValidatorRandomParityNumericFuzz hunts the exact-comparison edge
cases: bounds and integer values clustered around 2^53 and 2^63, where a
float64 round-trip would disagree with the library's rationals.

### CODE-schema-TestFastValidatorEligibility-42f4775: TestFastValidatorEligibility
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 342
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-fastValidator-384ee60
```

TestFastValidatorEligibility asserts the disqualification rules: a schema
using a keyword outside the whitelist must fall back to the library
entirely.

### CODE-schema-TestFastSchemaRejectsNestedDialect-a69b8b2: TestFastSchemaRejectsNestedDialect
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 466
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-fastSchema-362ebd5
```

TestFastSchemaRejectsNestedDialect: a subschema may switch dialects, so the
2020-12 guard is repeated for property subschemas and a nested resource can
never be fast-pathed.

### CODE-schema-fuzzSchema-248a2f2: fuzzSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 499
x-reqmd.symbol-kind: function
trace: []
```

fuzzSchema is a small eligible schema whose keywords the fuzzer exercises.

### CODE-schema-fuzzValue-956e9be: fuzzValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 517
x-reqmd.symbol-kind: function
trace: []
```

fuzzValues decodes one attribute value out of fuzz bytes.

### CODE-schema-FuzzFastValidatorParity-a5acf22: FuzzFastValidatorParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 532
x-reqmd.symbol-kind: function
trace: []
```

FuzzFastValidatorParity asserts the fast path never disagrees with the
library. The fuzz corpus is a seed list of attribute maps; each input is
decoded into up to four (key, value) pairs drawn from the schema's own
keywords plus unknown keys.

### CODE-schema-TestCompileDedupesWithinOneDirectory-5a178f3: TestCompileDedupesWithinOneDirectory
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 573
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompileDedupesWithinOneDirectory: a tree repeats the same schema.yaml
across directories, so identical schemas in one directory share one
compilation; the same bytes in another directory must not, because a relative
$ref resolves against the schema's own directory.

### CODE-schema-TestCompile\_LocalDefsRef-88127b2: TestCompile\_LocalDefsRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 601
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_LocalDefsRef: a fragment-only $ref resolves inside the schema
itself, with no external file involved.

### CODE-schema-TestCompileDoesNotMutateInputOrSharedState-0ab1e5a: TestCompileDoesNotMutateInputOrSharedState
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 627
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompileDoesNotMutateInputOrSharedState: injecting built-ins and appending
x-reqmd.additional-status-values must not reach into the caller's map or the
package-level builtin definitions.

### CODE-schema-TestValidateConsultsFastPath-d9b36e6: TestValidateConsultsFastPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 693
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Validate-dc2b0c7
```

TestValidateConsultsFastPath proves Validate really routes through the
compiled fast validator: Validate skips the library only when the fast path
has proven acceptance, so a corrupted fast validator that accepts everything
must make an invalid instance pass. Nothing else can explain a nil here.

### CODE-schema-TestValidateFastPathIsUsed-ed8976e: TestValidateFastPathIsUsed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 713
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Validate-dc2b0c7
```

TestValidateFastPathIsUsed pins the message a rejected attribute produces
through Validate (the fast path proves acceptance only, so the library renders
every rejection).

### CODE-schema-TestValidateViolationPaths-f30425f: TestValidateViolationPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 731
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Validate-dc2b0c7
```

TestValidateViolationPaths pins the attribute path of every leaf violation
shape reqmd relies on: a missing required property at the root, a property,
an array item, a nested object property and an undeclared attribute.

### CODE-schema-TestValidateConcurrentUnderRace-b8c32fa: TestValidateConcurrentUnderRace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 778
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Validate-dc2b0c7
```

TestValidateConcurrentUnderRace proves one compiled schema serves the parallel
per-directory validation of `reqmd check`: the library keeps no state between
calls, so a shared *Compiled is safe.

### CODE-schema-benchSchema-0a2a54d: benchSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 806
x-reqmd.symbol-kind: function
trace: []
```

benchSchema mirrors the shape `reqmd check` validates in bulk: required
priority enum, additionalProperties: false, and the injected built-ins
(trace's ID pattern is the expensive one).

### CODE-schema-benchAttrs-51bec86: benchAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 818
x-reqmd.symbol-kind: function
trace: []
```

### CODE-schema-BenchmarkValidateLibrary-4478da0: BenchmarkValidateLibrary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 828
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkValidateLibrary is the reference: the library alone.

### CODE-schema-BenchmarkValidateFast-e33107f: BenchmarkValidateFast
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 844
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkValidateFast is the fast path alone, on the instance Validate hands
it.

### CODE-schema-BenchmarkValidateCompiled-0f18c3e: BenchmarkValidateCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 862
x-reqmd.symbol-kind: function
trace: []
```

BenchmarkValidateCompiled is what Pass 1 actually calls.

### CODE-schema-TestFastValidatorAdditionalProperties-34ce330: TestFastValidatorAdditionalProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 875
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-fastValidator-384ee60
```

TestFastValidatorAdditionalProperties parities the three additionalProperties
forms the fast path accepts.

### CODE-schema-TestValidate\_FalseSubschema-abe86db: TestValidate\_FalseSubschema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/fast_test.go
x-reqmd.source-line: 920
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Validate-dc2b0c7
```

TestValidate_FalseSubschema pins the message for a schema that holds a false
subschema: the library reports only "false schema", so reqmd names the
keyword the author has to look at.

## internal/schema/introspect.go
### CODE-schema-PropertyInfo-d86ebed: PropertyInfo
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: type
trace: []
```

PropertyInfo describes one schema property for introspection: the projection
the attribute universe and the reporters read.

### CODE-schema-visitKey-2f2c026: visitKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 58
x-reqmd.symbol-kind: type
trace: []
```

visitKey identifies one object-level visit. reqCtx is a separate dimension
because a schema first reached through an optional branch must still be walked
as required when allOf/$ref reaches it, and because that is what makes a
cyclic $ref terminate.

### CODE-schema-builtinNames-53cde51: builtinNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: var
trace: []
```

builtinNames is the set of injected built-in attribute names.

### CODE-schema-extractProperties-adc81e4: extractProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: function
trace: []
```

extractProperties projects the compiled schema onto its property list.

The order is deterministic and authored-first: the document's own property
keys in the order the schema file wrote them, then the names only a composed
schema contributes, alphabetically, then the built-in attributes in their
display order.

### CODE-schema-walkObject-2417db2: walkObject
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 119
x-reqmd.symbol-kind: function
trace: []
```

walkObject collects the property names and required names of one schema node
and of everything composed into it. reqCtx is true when the node is reached
through allOf/$ref of a node that applies to every requirement, which is what
makes its `required` list bind.

### CODE-schema-unionBranches-2a198d3: unionBranches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 191
x-reqmd.symbol-kind: function
trace: []
```

unionBranches folds the union of the given branches' projections into props. A
branch that does not declare the name contributes no constraint, and the union
of a constrained and an unconstrained branch is unconstrained: the value may
come from the branch that allows anything.

### CODE-schema-registerNames-61d32cf: registerNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 223
x-reqmd.symbol-kind: function
trace: []
```

registerNames adds every property name a subtree mentions to the attribute
universe without letting it constrain the projection: this is how a condition's
names participate while its values stay unconstrained.

### CODE-schema-mergeIntersect-85c62cd: mergeIntersect
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 251
x-reqmd.symbol-kind: function
trace: []
```

mergeIntersect folds one property's constraints into the accumulator. A name
reached through two paths that both apply is constrained by both.

### CODE-schema-projectProperty-bc5be1c: projectProperty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 269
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

### CODE-schema-pruneEnum-d0534b9: pruneEnum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 325
x-reqmd.symbol-kind: function
trace: []
```

pruneEnum drops enum values the node's type list forbids. A value the type
rules out can never be accepted, and the projection is read as fact by
`baseline diff` and the column lists, so it must not be reported. A
contradictory composition (empty intersection) states no allowed type at all,
so it keeps the enum it has.

### CODE-schema-unionProjection-edd2b3e: unionProjection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 348
x-reqmd.symbol-kind: function
trace: []
```

unionProjection is the union of the given branches' property projections, nil
when no branch is present.

### CODE-schema-typeList-e6934ac: typeList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 365
x-reqmd.symbol-kind: function
trace: []
```

typeList renders a schema's `type` as its canonical list, nil when unstated.

### CODE-schema-enumValues-d73869f: enumValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 375
x-reqmd.symbol-kind: function
trace: []
```

enumValues is the value set a node's enum and const state, nil when it states
neither. A const is a one-value enum, and stating both intersects them: a value
has to be one of the enum's and the const.

### CODE-schema-intersectProperty-aa231c4: intersectProperty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 394
x-reqmd.symbol-kind: function
trace: []
```

intersectProperty narrows base by leaf. leaf's unstated fields (nil types,
nil enum, empty title/description, nil default/items) state nothing, so they
leave base as it was — that is what makes the zero PropertyInfo the identity of
this operation and lets registerNames participate without constraining.

### CODE-schema-unionProperty-72400b2: unionProperty
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 436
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

### CODE-schema-intersectTypes-b12c5d6: intersectTypes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 487
x-reqmd.symbol-kind: function
trace: []
```

intersectTypes narrows the accumulated types to those the node also allows,
keeping the first declaration's canonical order. integer is a subset of number,
so number ∩ integer = integer. An empty result stays an empty, non-nil list:
a contradictory composition is visible as "no common type" rather than quietly
becoming an unconstrained one.

### CODE-schema-unionTypes-6f90800: unionTypes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 518
x-reqmd.symbol-kind: function
trace: []
```

unionTypes returns the types either side allows, in first-declaration order.
integer is a subset of number, so their union is number.

### CODE-schema-intersectEnum-d1492b4: intersectEnum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 542
x-reqmd.symbol-kind: function
trace: []
```

intersectEnum narrows the accumulated enum to the values the node also
accepts, keeping the order of the declaration that came first.

### CODE-schema-unionEnum-84971a2: unionEnum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 556
x-reqmd.symbol-kind: function
trace: []
```

unionEnum returns the values either side allows, in first-declaration order.

### CODE-schema-schemaTitle-d510b0f: schemaTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 568
x-reqmd.symbol-kind: function
trace: []
```

schemaTitle renders a schema's `$id`/`title` spelling: both when it has both,
because "$id — title" is what names a document that declares only an id.

### CODE-schema-Projection-aaaf521: Projection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 591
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

### CODE-schema-propertyProjection-374c368: propertyProjection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect.go
x-reqmd.source-line: 603
x-reqmd.symbol-kind: function
trace: []
```

propertyProjection reduces one property to the comparable fields.

## internal/schema/introspect\_test.go
### CODE-schema-propsByName-654d070: propsByName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 9
x-reqmd.symbol-kind: function
trace: []
```

propsByName indexes a compiled schema's projection for assertions.

### CODE-schema-TestCompile\_InheritedProperties-d8441a9: TestCompile\_InheritedProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_InheritedProperties covers the composed case: a leaf composes a
shared base with allOf + a relative $ref. The inherited property is projected,
the base's required list binds through the composition, and the leaf's
narrower enum/type win while keeping the leaf's order.

### CODE-schema-TestCompile\_OptionalBranchesOnlyRegisterProperties-40f36e8: TestCompile\_OptionalBranchesOnlyRegisterProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_OptionalBranchesOnlyRegisterProperties: a property only an anyOf
or oneOf branch declares is part of the attribute universe, but never
required: any single branch satisfying the instance may omit it.

### CODE-schema-TestCompile\_CyclicRefTerminates-c1035ba: TestCompile\_CyclicRefTerminates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 140
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_CyclicRefTerminates: a schema that composes itself terminates,
both at the object level (allOf back to the root) and at the property level
(an array whose items are the definition that declares it).

### CODE-schema-TestCompile\_Title-91e0ad0: TestCompile\_Title
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 186
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_Title pins the schema title spelling: "$id — title", "$id",
"title", or nothing.

### CODE-schema-TestCompile\_DefaultsAndConst-e48d470: TestCompile\_DefaultsAndConst
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 217
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_DefaultsAndConst: Const is a one-value enum, and the outer
declaration's default wins over an inherited one.

### CODE-schema-TestCompile\_AnyOfUnionsTypes-f583106: TestCompile\_AnyOfUnionsTypes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 253
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_AnyOfUnionsTypes: anyOf branches are alternatives, so a property
constrained by them may be of any of their types. The enum is unknowable when
one branch states none, and must stay nil rather than be narrowed to the other
branch's values.

### CODE-schema-TestCompile\_UnionAcrossBranches-822dc60: TestCompile\_UnionAcrossBranches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 303
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_UnionAcrossBranches: several object-level anyOf/oneOf branches that
declare the same property are alternatives too, so their projections union
instead of intersecting to nothing.

### CODE-schema-TestCompile\_OneOfUnionsEnums-b86a81f: TestCompile\_OneOfUnionsEnums
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 326
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_OneOfUnionsEnums: when every branch states values, the union is the
set the property may take.

### CODE-schema-TestCompile\_AllOfIntegerNarrowsNumber-b16aa7f: TestCompile\_AllOfIntegerNarrowsNumber
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 350
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_AllOfIntegerNarrowsNumber pins the type lattice: integer is a
subset of number, so their intersection is integer.

### CODE-schema-TestCompile\_IfDoesNotNarrow-5dfa1ba: TestCompile\_IfDoesNotNarrow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 374
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_IfDoesNotNarrow: an `if` tests a value; it never constrains it,
and a one-sided then/else says nothing about the values the other side allows.
`{if: X, then: A}` also accepts every value X does not match, so the projection
must not claim A's enum — Validate({kind: y}) succeeds while a narrowed
projection would report A's values as the only ones.

### CODE-schema-TestCompile\_TwoSidedIfUnionsThenElse-2730684: TestCompile\_TwoSidedIfUnionsThenElse
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 442
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_TwoSidedIfUnionsThenElse: with both branches present the value does
come from one alternative or the other, so the then and else metadata union
instead of narrowing to the first branch.

### CODE-schema-TestUnionProperty\_Items-c5088b5: TestUnionProperty\_Items
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 478
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-unionProperty-72400b2
```

TestUnionProperty_Items pins the items rule: an array's element schema is only
projected when every branch states one (then it is the union of the item
projections), because a branch that states no items allows any element.

### CODE-schema-TestCompile\_AnyOfItemsIsNotCopiedFromOneBranch-f681f38: TestCompile\_AnyOfItemsIsNotCopiedFromOneBranch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 503
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_AnyOfItemsIsNotCopiedFromOneBranch: the same rule through a real
compilation, where the unsound answer used to be visible: anyOf [{items:
string}, {items: integer}] projects no item type while [1] validates.

### CODE-schema-TestCompile\_PrefixItemsIsNotAnItemType-22eeac3: TestCompile\_PrefixItemsIsNotAnItemType
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 541
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_PrefixItemsIsNotAnItemType: with `prefixItems` the `items`
schema describes only the elements after the tuple prefix, so it is not the
array's element schema. Projecting it would reject a value the compiled
schema accepts ([1, "s"] below), which is the same unsoundness the union
rule guards against. The projection therefore states no item type, and every
value the schema accepts is accepted when the projection is applied as a
schema of its own.

### CODE-schema-projectionSchema-2e92242: projectionSchema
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

### CODE-schema-projectedValue-8694ee9: projectedValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 614
x-reqmd.symbol-kind: function
trace: []
```

projectedValue renders one projected property's stated metadata as a schema.

### CODE-schema-TestCompile\_ContradictoryCompositionKeepsWhatItHas-6cc1336: TestCompile\_ContradictoryCompositionKeepsWhatItHas
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 634
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_ContradictoryCompositionKeepsWhatItHas: an empty intersection is a
real answer ("no common type"), not a reason to fabricate one.

### CODE-schema-TestPropertyNames\_BuiltinTailOrder-35cdb3b: TestPropertyNames\_BuiltinTailOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 666
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-PropertyNames-1706eb4
```

TestPropertyNames_BuiltinTailOrder pins the complete built-in tail: a
projection of a schema with no own properties is exactly the six injected
attributes in display order. A prefix-only assertion would let a reordering
of builtinDefs (or a name dropped from the injected set) through.

### CODE-schema-TestCompile\_RequiredWithoutPropertiesEntry-dd9f864: TestCompile\_RequiredWithoutPropertiesEntry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 690
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_RequiredWithoutPropertiesEntry: a `required` name that has no
`properties` entry is still a declared attribute — the schema demands it — so
it must enter the attribute universe, flagged required, with nothing stated
about its value. Otherwise `ls`, `stats`, CSV columns and a strict `--filter`
refuse to see an attribute the schema requires.

### CODE-schema-TestCompile\_SharedDefsAcrossUnionBranches-a6935b9: TestCompile\_SharedDefsAcrossUnionBranches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 718
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_SharedDefsAcrossUnionBranches: two alternatives that $ref the same
$defs entry are still two branches. A walk memo shared across them made the
second branch look like it stated nothing, so the union erased the constraint
and the projection claimed an unrestricted attribute.

### CODE-schema-TestCompile\_AlgebraNumericEqualityAndPruning-a06f4f5: TestCompile\_AlgebraNumericEqualityAndPruning
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 776
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_AlgebraNumericEqualityAndPruning covers the projection algebra:
numbers compare by mathematical value, so an int enum member and a float
projection member are one value; an enum is intersected with a stated const;
an intersected type list is a set; and an enum is pruned to the values its
type admits.

### CODE-schema-TestCompile\_PruneEnumAcrossObjectComposition-464b929: TestCompile\_PruneEnumAcrossObjectComposition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/introspect_test.go
x-reqmd.source-line: 828
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_PruneEnumAcrossObjectComposition: the enum and the narrowed type
can be stated by different subschemas of one object — a base allOf branch or
$ref states `enum: [1, "high"]`, a leaf states `type: integer` — and the
merged projection must drop the value the type rules out. Only the
property-level projection pruned its own result, so the object-level
intersection kept "high" and `baseline diff`/the column lists reported a value
the schema can never accept. The same holds one level down, inside `items`.

## internal/schema/load.go
### CODE-schema-Fetcher-5bc5673: Fetcher
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: type
trace: []
```

Fetcher retrieves one schema document by canonical URL and returns its bytes
plus the local path it came from (empty when the transport has no local
file). The local path is what a compilation records as a dependency.

### CODE-schema-fileFetcher-80d04a9: fileFetcher
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 38
x-reqmd.symbol-kind: type
trace: []
```

fileFetcher reads a schema from the local filesystem. bounds are the
directories a compilation may read a file ref from: a relative ref may climb
out of the checked subtree, but never out of the repository.

#### CODE-schema-Fetch-fc2e343: Fetch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: method
trace: []
```

Fetch reads a file: URL, refusing anything that is not a regular file inside
the compilation's boundary. The boundary is compared on the symlink-resolved
path, so a link cannot smuggle a read past it, and a path the invoking tree
reaches through a symlink is compared where it really lives.

#### CODE-schema-escape-deaea86: escape
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 140
x-reqmd.symbol-kind: method
trace: []
```

escape is the fail-closed answer for a file ref outside the compilation's
boundary.

#### CODE-schema-within-31dbfaa: within
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 149
x-reqmd.symbol-kind: method
trace: []
```

within reports whether any boundary directory holds path.

### CODE-schema-resolveMissing-2ccba58: resolveMissing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 92
x-reqmd.symbol-kind: function
trace: []
```

resolveMissing returns the canonical form of a path that does not exist: the
symlink-resolved longest existing ancestor joined with the remaining cleaned
tail, so a missing path is compared against a boundary where it would live.
Components are resolved left to right and a symlink is followed at every step,
not only at the leaf: a dangling link in the middle of the path points where
the rest of the path would live just as much as a dangling leaf does, and a
relative link reached through a symlinked directory resolves against that
directory's real location. A symlinked root (macOS /var → /private/var)
resolves the same way it does for an existing file.

### CODE-schema-danglingLinkHops-2c410e8: danglingLinkHops
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: const
trace: []
```

danglingLinkHops bounds how many symlinks one path component is followed
through, matching the kernel's own limit for one path lookup.

### CODE-schema-followLink-d9ed8dd: followLink
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 121
x-reqmd.symbol-kind: function
trace: []
```

followLink follows the symlink chain at p, resolving each relative target
against the link's own directory, and returns the path the chain ends at. A
target that exists is canonicalized, so a link into a symlinked directory
compares where the file really lives. Anything that is not a symlink — a
missing component included — is returned unchanged.

### CODE-schema-fileURLPath-ee3e024: fileURLPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 155
x-reqmd.symbol-kind: function
trace: []
```

fileURLPath converts a file: URL to an OS path, Windows drive letters
included.

### CODE-schema-pathToFileURL-e141b31: pathToFileURL
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 178
x-reqmd.symbol-kind: function
trace: []
```

pathToFileURL renders a path as a file: URL. A directory name is user data
("a#b", "a%b", "a b"), so the path must be escaped, never concatenated.

### CODE-schema-loader-67e6f27: loader
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 186
x-reqmd.symbol-kind: type
trace: []
```

loader implements jsonschema.URLLoader for one Compile call: it resolves a
$ref to a local file, decodes it through the one external-document pipeline,
and records the file as a dependency of the compilation. A loader is used by
a single compiler and is not safe for concurrent use.

#### CODE-schema-Load-467a245: Load
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 223
x-reqmd.symbol-kind: method
trace: []
```

Load loads one referenced schema. The URL the library passes is absolute and
already fragment-free; the fragment is stripped again so the cache key is
stable whatever the library hands over.

#### CODE-schema-fetch-9dccaa7: fetch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 240
x-reqmd.symbol-kind: method
trace: []
```

fetch resolves canonical to a file and decodes it. The registry is consulted
first: a vendored $id is what makes a canonical URL resolve offline.

#### CODE-schema-read-6107589: read
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 256
x-reqmd.symbol-kind: method
trace: []
```

read fetches u with f and runs the external-document pipeline over it.

#### CODE-schema-record-02983b8: record
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 272
x-reqmd.symbol-kind: method
trace: []
```

record marks a loaded file as a dependency of this compilation.

#### CODE-schema-depPaths-9902a46: depPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 279
x-reqmd.symbol-kind: method
trace: []
```

depPaths returns the sorted, deduplicated dependency paths.

#### CODE-schema-depHashes-cbf97de: depHashes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 284
x-reqmd.symbol-kind: method
trace: []
```

depHashes returns the dependency hashes, nil when nothing was loaded.

#### CODE-schema-unresolved-6a844be: unresolved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 292
x-reqmd.symbol-kind: method
trace: []
```

unresolved is the fail-closed answer for a URL nothing local can serve.

### CODE-schema-loadedSchema-291dbb2: loadedSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 200
x-reqmd.symbol-kind: type
trace: []
```

loadedSchema is one decoded external schema, cached per run by URL.

### CODE-schema-newLoader-c71cb35: newLoader
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: function
trace: []
```

newLoader returns the loader for one compilation. Only the file scheme is
registered: remote fetching is deliberately disabled. bounds is the
repository boundary every local file read is confined to.

### CODE-schema-isRemoteID-e5169af: isRemoteID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 301
x-reqmd.symbol-kind: function
trace: []
```

isRemoteID reports whether an $id is an http(s) canonical URL.

### CODE-schema-decodeExternalSchema-ff51296: decodeExternalSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 311
x-reqmd.symbol-kind: function
trace: []
```

decodeExternalSchema is the one pipeline every loaded $ref target goes
through: decode, normalize (which also checks keyword shapes and rejects a
built-in redefinition), portability, dialect, hash. A referenced schema is a
shared definition, never a document schema, so it may not carry x-reqmd and
never gets the built-in attributes injected.

### CODE-schema-stripFragment-0691f02: stripFragment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 334
x-reqmd.symbol-kind: function
trace: []
```

stripFragment removes a URL fragment: it addresses a location inside the
document, so the document itself is cached by the fragmentless URL.

### CODE-schema-windowsDriveRef-54bbc34: windowsDriveRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 342
x-reqmd.symbol-kind: var
trace: []
```

windowsDriveRef matches a Windows absolute path used as a reference.

### CODE-schema-checkRefPortability-a41edc0: checkRefPortability
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 348
x-reqmd.symbol-kind: function
trace: []
```

checkRefPortability rejects two things that only work on the machine or the
draft that wrote them: a $ref/$dynamicRef that escapes the repository, and a
nested resource that switches the dialect. Keys are visited in sorted order so
a schema with several bad references always reports the same one.

### CODE-schema-checkPortableNode-524ae2b: checkPortableNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 352
x-reqmd.symbol-kind: function
trace: []
```

### CODE-schema-nonPortableRef-94a7fbd: nonPortableRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/load.go
x-reqmd.source-line: 404
x-reqmd.symbol-kind: function
trace: []
```

nonPortableRef reports why a reference cannot be committed, or false when it
is portable: a fragment ("#/..."), a relative path ("../base.yaml") or a
non-file URI scheme (which resolves through the vendor registry).

## internal/schema/refs\_test.go
### CODE-schema-writeTree-9c0beb7: writeTree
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

### CODE-schema-compileDir-e136858: compileDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: function
trace: []
```

compileDir reads dir/schema.yaml the way a consumer does and compiles it.

### CODE-schema-mustCompileDir-d210f55: mustCompileDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: function
trace: []
```

### CODE-schema-baseEnumSchema-987af9f: baseEnumSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: const
trace: []
```

### CODE-schema-TestCompile\_AllOfWithRelativeRef-4c8f875: TestCompile\_AllOfWithRelativeRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_AllOfWithRelativeRef: a leaf composes a shared base schema with
allOf + a relative $ref, and a pure-allOf leaf (no properties of its own)
still gets the injected built-ins.

### CODE-schema-TestCompile\_SiblingRefResolvesAgainstItsOwnFile-abd90eb: TestCompile\_SiblingRefResolvesAgainstItsOwnFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 124
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_SiblingRefResolvesAgainstItsOwnFile: a relative $ref inside a
referenced file resolves against *that* file, not the leaf, so a base schema
can live next to its own helpers in a subdirectory.

### CODE-schema-TestCompile\_NonPortableRefRejected-521ef75: TestCompile\_NonPortableRefRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 161
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_NonPortableRefRejected: a committed schema tree must resolve on
another machine, so an absolute or machine-specific reference fails loudly —
in the leaf and in a referenced file alike.

### CODE-schema-TestSchemaRegistry\_Lookup-765bf67: TestSchemaRegistry\_Lookup
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Lookup-c86998e
```

TestSchemaRegistry_Lookup covers resolution: exact $id, the relative-sibling
prefix a template's own $id implies, deduplication of $id, and confinement.

### CODE-schema-TestNewSchemaRegistry\_Errors-1d6a17c: TestNewSchemaRegistry\_Errors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 256
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-NewSchemaRegistry-f99c1be
```

TestNewSchemaRegistry_Errors pins the two construction failures: a missing
explicit directory and one $id claimed by two files.

### CODE-schema-TestNewSchemaRegistry\_AutoDiscovery-7b3460e: TestNewSchemaRegistry\_AutoDiscovery
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 279
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-NewSchemaRegistry-f99c1be
```

TestNewSchemaRegistry_AutoDiscovery: .reqmd/schemas is found walking upward
from the inspected root, and the walk stops at the VCS root.

### CODE-schema-TestCompile\_RemoteIDResolvesThroughRegistry-edec876: TestCompile\_RemoteIDResolvesThroughRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 315
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_RemoteIDResolvesThroughRegistry: a canonical https $id resolves
to the vendored file, and a relative $ref inside that file resolves to its
sibling without the sibling declaring an $id.

### CODE-schema-TestCompile\_UnresolvedRemoteRefFailsClosed-d0c2a99: TestCompile\_UnresolvedRemoteRefFailsClosed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 360
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_UnresolvedRemoteRefFailsClosed: an unmapped canonical URL is a
hard error that says how to vendor the schema, and a leaf that declares an
http(s) $id is told why its relative refs became URLs.

### CODE-schema-TestCompile\_RefTargetContentRules-64916aa: TestCompile\_RefTargetContentRules
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 399
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_RefTargetContentRules: a referenced schema is a shared
definition, not a document schema, so x-reqmd and a built-in redefinition are
both rejected there.

### CODE-schema-TestCompile\_ExternalRefBooleanItems-aea9726: TestCompile\_ExternalRefBooleanItems
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 435
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_ExternalRefBooleanItems: Draft 2020-12 allows a boolean schema
for `items` (`items: false` seals a prefixItems tuple). The shape check used
to demand an object and rejected a perfectly valid external $ref target.

### CODE-schema-TestCompile\_NestedExternalRefAllowsBuiltinNames-57ed82c: TestCompile\_NestedExternalRefAllowsBuiltinNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 457
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_NestedExternalRefAllowsBuiltinNames: only the root object's
attribute namespace is reserved. A nested object schema (here the `release`
attribute) is a different namespace, so its `status` and `version` fields are
ordinary attributes and must not be read as a built-in redefinition.

### CODE-schema-TestCompile\_NestedDialectRejected-501028b: TestCompile\_NestedDialectRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 481
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_NestedDialectRejected: a resource nested below the document root
may declare its own $schema, and the library would honour that dialect for the
subtree while the document claims 2020-12. A subtree on another draft is a
silently weaker rule set, so it is refused; restating 2020-12 is allowed.

### CODE-schema-TestCompile\_UnevaluatedPropertiesWithAllOf-e3ab61b: TestCompile\_UnevaluatedPropertiesWithAllOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 539
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_UnevaluatedPropertiesWithAllOf: a leaf that closes itself with
unevaluatedProperties: false must accept the base's attributes, its own and
the injected built-ins, and reject anything else.

### CODE-schema-TestCompile\_BaseAdditionalProperties-6509547: TestCompile\_BaseAdditionalProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 573
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_BaseAdditionalProperties: additionalProperties: false inside an
allOf branch sees only that branch's own properties, which is plain JSON
Schema composition behaviour — the leaf's own attribute is "additional" from
the base's point of view, and closing the whole object is the leaf's job.

### CODE-schema-TestCompile\_DepCacheInvalidation-562d327: TestCompile\_DepCacheInvalidation
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 604
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_DepCacheInvalidation: a cached compilation is reused only while
its dependency files still hold the same bytes; editing or deleting one
recompiles instead of serving a stale schema.

### CODE-schema-TestCompile\_AuthoredPropertyOrder-9a2ba23: TestCompile\_AuthoredPropertyOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 657
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_AuthoredPropertyOrder: the schema file itself is the source of
property order, because a decoded map has already lost it.

### CODE-schema-TestCompile\_NoRegistryZeroConfig-5c17e8a: TestCompile\_NoRegistryZeroConfig
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 678
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_NoRegistryZeroConfig: a leaf with no external refs compiles
against no registry at all, which is the shape every existing schema has.

### CODE-schema-TestCompile\_RegistryFingerprintSeparatesCompilations-888917b: TestCompile\_RegistryFingerprintSeparatesCompilations
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 703
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_RegistryFingerprintSeparatesCompilations: the compile cache key
must vary with the registry picture. Two registries that map the same
canonical $id to different vendored files must not share one compilation, or
the second document validates against the first one's bytes.

### CODE-schema-TestCompile\_DocumentIDCollidesWithRegistry-a6856c6: TestCompile\_DocumentIDCollidesWithRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 757
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_DocumentIDCollidesWithRegistry: the document's own $id is the
same canonical URL a vendored schema answers for, so the compiler resolves the
document's refs into the vendored file and reports a reference cycle at
validation time. It must be a compile error naming both files.

### CODE-schema-TestCompile\_RepositoryBoundary-ca4853c: TestCompile\_RepositoryBoundary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 791
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_RepositoryBoundary: a relative $ref may climb out of the checked
subtree but never out of the repository. A file outside is rejected even
though it exists and is readable — lexically, and through a symlink — while an
explicitly configured schema directory outside the repository stays readable.

### CODE-schema-TestCompile\_PropertyOrderInvalidatesCache-6813a39: TestCompile\_PropertyOrderInvalidatesCache
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 1033
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_PropertyOrderInvalidatesCache: a reordered `properties` mapping is
byte-different but JSON-identical (map keys are sorted), and it decides the
projection's column order, so it must not be a cache hit. A byte-identical
schema still is one.

### CODE-schema-TestCompile\_RejectsNestedSchema-e4e2cce: TestCompile\_RejectsNestedSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 1076
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_RejectsNestedSchema pins the dialect rule for a nested resource: an
empty $schema passes the "accepted dialect" test at the root (it means the
default draft) but names no dialect when it appears below the root, where the
library would fail later as an unresolved remote ref and name the wrong
problem.

### CODE-schema-TestCompile\_RejectsNestedXReqmd-84bd334: TestCompile\_RejectsNestedXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 1094
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_RejectsNestedXReqmd pins the no-silent-drop policy: x-reqmd is read
once, at the document root, so a nested one is rejected instead of ignored.

### CODE-schema-TestNewSchemaRegistry\_SkipsNonMappingSchemas-8888f4a: TestNewSchemaRegistry\_SkipsNonMappingSchemas
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 1115
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-NewSchemaRegistry-f99c1be
```

TestNewSchemaRegistry_SkipsNonMappingSchemas: a schema directory may hold files
that are valid YAML but not mappings at the top level (a values.yaml list).
Such a file declares no $id, so it indexes nothing; it must not fail every
command.

### CODE-schema-TestCompile\_RegistryBoundaryIsPartOfTheCompilation-2eb8a39: TestCompile\_RegistryBoundaryIsPartOfTheCompilation
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 1137
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_RegistryBoundaryIsPartOfTheCompilation pins the registry's
fingerprint: inspectRoot is the fallback repository boundary of a compilation,
so two registries that bound a relative $ref differently must not share one.
A shared compilation let a schema resolve a ref it may not read, or fail one it
may.

### CODE-schema-TestRegistry\_ConfinedJoinStaysInsideTheSchemaDir-f06f0a9: TestRegistry\_ConfinedJoinStaysInsideTheSchemaDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 1167
x-reqmd.symbol-kind: function
trace: []
```

TestRegistry_ConfinedJoinStaysInsideTheSchemaDir pins the boundary of a
prefix-mapped sibling reference: it is the indexed schema directory, not the
repository and not the declaring file's directory. Removing the real-path
check from confinedJoin would resolve the symlink below and compile a file
from outside the vendor directory, so this test is the guard's regression.

### CODE-schema-TestCompile\_DocumentIDCollidesWithRegistry\_TrailingHash-d5883ff: TestCompile\_DocumentIDCollidesWithRegistry\_TrailingHash
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 1233
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_DocumentIDCollidesWithRegistry_TrailingHash: a document $id with
an empty fragment (`…requirement.json#`) names the same canonical URL as the
fragmentless vendored $id — the registry's index compares them that way — so
the collision must be reported instead of reproducing the reference cycle.

### CODE-schema-TestCompile\_DocumentIDCollisionSurvivesCompileCache-d6c4bd4: TestCompile\_DocumentIDCollisionSurvivesCompileCache
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/refs_test.go
x-reqmd.source-line: 1267
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_DocumentIDCollisionSurvivesCompileCache: the collision check runs
before the compile cache, because a schema whose own bytes are unchanged can
still collide when the vendored file it names changes. Both files start
byte-identical — which is the one legal overlap — so the first compile is
cached; editing the vendored copy while it keeps its $id must then collide
instead of returning the cached compilation.

## internal/schema/registry.go
### CODE-schema-SchemaRegistry-f103c40: SchemaRegistry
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

#### CODE-schema-Lookup-c86998e: Lookup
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

#### CODE-schema-Dirs-66952b4: Dirs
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

#### CODE-schema-computeFingerprint-0a5e87f: computeFingerprint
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

#### CODE-schema-index-83e1a94: index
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

#### CODE-schema-bounds-b288139: bounds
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

### CODE-schema-idPrefixMapping-a556f15: idPrefixMapping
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

### CODE-schema-NewSchemaRegistry-f99c1be: NewSchemaRegistry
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

### CODE-schema-NewSnapshotRegistry-f4e9865: NewSnapshotRegistry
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

### CODE-schema-newRegistry-5152a01: newRegistry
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

### CODE-schema-snapshotPath-6d2747f: snapshotPath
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

### CODE-schema-repositoryRoot-c0663a8: repositoryRoot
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

### CODE-schema-realPath-ee1df2f: realPath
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

### CODE-schema-schemaDirs-0dff52f: schemaDirs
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

### CODE-schema-discoverSchemaDirs-03e1af0: discoverSchemaDirs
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

### CODE-schema-CandidateSchemaDirs-8027b06: CandidateSchemaDirs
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

### CODE-schema-isVCSRoot-1aae7c4: isVCSRoot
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

### CODE-schema-IsSchemaFile-6a810b1: IsSchemaFile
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

### CODE-schema-topLevelID-a1c7a62: topLevelID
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

### CODE-schema-prefixMappingFor-0ef4fed: prefixMappingFor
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

### CODE-schema-confinedJoin-9e1d67c: confinedJoin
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

### CODE-schema-withinDir-20c9a1a: withinDir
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
### CODE-schema-Draft2020Schema-dab3000: Draft2020Schema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 50
x-reqmd.symbol-kind: const
trace: []
```

Draft2020Schema is the only $schema reqmd accepts.

### CODE-schema-draft2020-dfb9b7f: draft2020
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 53
x-reqmd.symbol-kind: const
trace: []
```

draft2020 is the DraftVersion the library reports for Draft 2020-12.

### CODE-schema-Compiled-e02bd77: Compiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 56
x-reqmd.symbol-kind: type
trace: []
```

Compiled holds a compiled schema ready for validation and property introspection.

#### CODE-schema-Title-b0e5c55: Title
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 80
x-reqmd.symbol-kind: method
trace: []
```

Title is the schema's `$id`/`title` spelling: the document title the report
and the HTML page fall back to when a file carries no h1. It is empty when the
schema never compiled.

#### CODE-schema-PropertyNames-1706eb4: PropertyNames
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 89
x-reqmd.symbol-kind: method
trace: []
```

PropertyNames renders the property projection as the ordered name list the
model and the reporters carry.

#### CODE-schema-Validate-dc2b0c7: Validate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 681
x-reqmd.symbol-kind: method
trace: []
```

Validate checks a requirement's attrs against the compiled schema.

### CODE-schema-maxSchemaProperties-9d85b2c: maxSchemaProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 106
x-reqmd.symbol-kind: const
trace: []
```

maxSchemaProperties bounds the properties one schema may declare.

shortcut: the bound stands in for santhosh-tekuri/jsonschema/v6's queue, which
scans its pending set per enqueued schema, so compile time grows quadratically:
20k properties ≈ 2s, 60k ≈ 20s, 100k ≈ 82s. Upgrade when that dependency
enqueues in amortised constant time.

### CODE-schema-countProperties-b10806a: countProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 110
x-reqmd.symbol-kind: function
trace: []
```

countProperties counts the property declarations anywhere in a schema, which
is what drives the compiler's queue length.

### CODE-schema-Compile-cf14b49: Compile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 136
x-reqmd.symbol-kind: function
trace: []
```

Compile validates the schema, injects built-in attrs, and compiles it
against JSON Schema 2020-12. schemaPath is the directory containing the
schema file. reg resolves a $ref whose canonical URL is not a local relative
path; it may be nil, and then only relative file refs resolve.

### CODE-schema-sameFileContent-f78e679: sameFileContent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 267
x-reqmd.symbol-kind: function
trace: []
```

sameFileContent reports whether two paths hold the same bytes. It is how a
schema reached under two paths is told apart from two files claiming one $id.

### CODE-schema-newCompiler-5bdfe23: newCompiler
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 283
x-reqmd.symbol-kind: function
trace: []
```

newCompiler returns a compiler for reqmd's dialect: JSON Schema Draft
2020-12, also the draft of a schema that omits $schema, with format
assertions on, resolving every $ref through ld. A compiler accumulates
resources and is not safe for concurrent use, so every Compile gets its own.

### CODE-schema-normalizeSchemaVersion-7423854: normalizeSchemaVersion
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 298
x-reqmd.symbol-kind: function
trace: []
```

normalizeSchemaVersion rejects any $schema that is not Draft 2020-12 and
rewrites the accepted spelling, so the draft never depends on a library
default. An absent or empty $schema means Draft 2020-12 and is written out.
It edits the map it is given, which Normalize already copied; Normalize has
also rejected a non-string $schema.

### CODE-schema-acceptedDialect-615be65: acceptedDialect
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 310
x-reqmd.symbol-kind: function
trace: []
```

acceptedDialect reports whether a $schema spelling is the only dialect reqmd
compiles: Draft 2020-12, with an optional trailing #, or the empty string that
marks an omitted $schema.

### CODE-schema-compiledCache-e77fd6b: compiledCache
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 321
x-reqmd.symbol-kind: var
trace: []
```

compiledCache dedupes compiled schemas by their compile key. Validate never
mutates a Compiled, so entries are shared between documents whose schema,
base directory and registry picture agree.

### CODE-schema-compiledCacheMax-db34963: compiledCacheMax
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 328
x-reqmd.symbol-kind: const
trace: []
```

compiledCacheMax bounds the cache; a tree with more distinct schemas than
this drops it wholesale rather than growing without limit.

### CODE-schema-compileCacheKey-3ca7c30: compileCacheKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 336
x-reqmd.symbol-kind: function
trace: []
```

compileCacheKey identifies one compilation. The base directory is part of it
because a relative $ref resolves against the schema's own directory: two
documents with identical schema bytes must not share a compilation that
loaded a different neighbour. The authored property order is part of it
because a reordered `properties` mapping is byte-different but JSON-identical,
and it decides the projection's column order.

### CODE-schema-lookupCompiled-01b856d: lookupCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 352
x-reqmd.symbol-kind: function
trace: []
```

### CODE-schema-storeCompiled-8484b66: storeCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 358
x-reqmd.symbol-kind: function
trace: []
```

### CODE-schema-dropCompiled-3bd5e6a: dropCompiled
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 367
x-reqmd.symbol-kind: function
trace: []
```

### CODE-schema-depsUnchanged-dcbb86f: depsUnchanged
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 375
x-reqmd.symbol-kind: function
trace: []
```

depsUnchanged re-hashes every dependency of a cached compilation. A compiled
schema is only reusable while the files it loaded still hold the same bytes.

### CODE-schema-TokenPattern-a531635: TokenPattern
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 391
x-reqmd.symbol-kind: const
trace: []
```

TokenPattern is the lowercase token shape shared by document-id values,
requires-trace-from coverage tokens (and its built-in item pattern) and
document defaults, which name document-ids or levels.

### CODE-schema-StatusAdditionPattern-8b1e864: StatusAdditionPattern
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 396
x-reqmd.symbol-kind: const
trace: []
```

StatusAdditionPattern matches x-reqmd.additional-status-values entries:
starts with a lowercase letter, then lowercase letters, digits, hyphen, or
underscore.

### CODE-schema-xReqmdKeys-d8b87e5: xReqmdKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 406
x-reqmd.symbol-kind: var
trace: []
```

xReqmdKeys is the complete set of keys accepted inside x-reqmd. Anything
else is a typo (`document_id`, `id_prefix`) or a field reqmd does not
understand, and would otherwise be dropped without a word.

### CODE-schema-validateXReqmd-6107aa7: validateXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 424
x-reqmd.symbol-kind: function
trace: []
```

validateXReqmd type-checks every x-reqmd field so a malformed declaration
fails schema compilation (exit code 2) instead of being silently discarded.
semantic validation of individual values (status additions, coverage
tokens) lives in the dedicated collectors.

### CODE-schema-requireString-6aaec26: requireString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 471
x-reqmd.symbol-kind: function
trace: []
```

requireString accepts a non-empty string value. The caller names the field.

### CODE-schema-requireToken-b4079e0: requireToken
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 484
x-reqmd.symbol-kind: function
trace: []
```

requireToken accepts a non-empty string matching the document-id token
pattern (it is used as a trace-ref prefix, so it must be predictable).

### CODE-schema-validateStringOrList-3a17a1e: validateStringOrList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 497
x-reqmd.symbol-kind: function
trace: []
```

validateStringOrList accepts a single string or a list of non-empty
strings (the shape used by disjoint-check).

### CODE-schema-validateUpstream-ab2a577: validateUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 517
x-reqmd.symbol-kind: function
trace: []
```

validateUpstream type-checks the upstream block: a map with a non-empty
`sources` list of directory paths, and no other keys.

### CODE-schema-collectRequiresTraceFromDefault-9bf7ba8: collectRequiresTraceFromDefault
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 555
x-reqmd.symbol-kind: function
trace: []
```

collectRequiresTraceFromDefault reads x-reqmd.requires-trace-from (the
document-wide default coverage expectation) from a normalized schema map,
validates each token, and returns the cleaned slice. A bare string is
accepted and treated as a one-token list. The empty list is allowed (it
means every requirement in the document opts out of downstream coverage).
Returns nil (no error) when the key is absent.

### CODE-schema-collectStatusAdditions-f44c619: collectStatusAdditions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 607
x-reqmd.symbol-kind: function
trace: []
```

collectStatusAdditions reads x-reqmd.additional-status-values from a
normalized schema map, validates each entry (lowercase only, no
duplication, no built-in collision), and returns the cleaned slice.
Returns nil (no error) when the field is absent or empty — empty
additions are a no-op.

### CODE-schema-applyStatusAdditions-c04654b: applyStatusAdditions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 657
x-reqmd.symbol-kind: function
trace: []
```

applyStatusAdditions appends the validated extension values to the
built-in `status` enum in the schema's properties. Called after
InjectBuiltins so the built-in definition is already present. The enum
slice is copied first: it is shared with the package-level builtinDefs
until InjectBuiltins clones the definition map, and one schema's additions
must never leak into the next.

### CODE-schema-Normalize-45f2527: Normalize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 704
x-reqmd.symbol-kind: function
trace: []
```

Normalize validates a schema and returns a JSON-valued copy of it: YAML-only
values (map[any]any, timestamps) are converted and a malformed keyword fails
here rather than silently dropping out later. Built-in attrs are injected
afterwards by Compile, into the returned copy.

### CODE-schema-normalizeAttrs-ec44fe9: normalizeAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 720
x-reqmd.symbol-kind: function
trace: []
```

normalizeAttrs returns the JSON form of one requirement's attribute map.

### CODE-schema-normalizeMap-0efa747: normalizeMap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 729
x-reqmd.symbol-kind: function
trace: []
```

normalizeMap copies m, converting every value with normalizeValue and naming
the offending key in the error.

### CODE-schema-normalizeValue-0487f7c: normalizeValue
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 746
x-reqmd.symbol-kind: function
trace: []
```

normalizeValue returns a copy of v holding only JSON values. YAML decodes
mappings with non-string keys and bare timestamps that no JSON encoder
accepts, and the validator needs the JSON type set. time.Time becomes an
RFC 3339 string, matching the parser's own attribute normalization, so the
same literal means the same value in a schema and in a reqmd block.

### CODE-schema-finiteNumber-c2461b2: finiteNumber
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 806
x-reqmd.symbol-kind: function
trace: []
```

finiteNumber passes a number through, rejecting the values JSON cannot encode:
the validator panics on them instead of reporting an error.

### CODE-schema-validateKeywordShapes-83fda13: validateKeywordShapes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 818
x-reqmd.symbol-kind: function
trace: []
```

validateKeywordShapes rejects a schema whose own keywords have the wrong
JSON type. The tool type-asserts several of them before validation runs
(Normalize, InjectBuiltins), so a malformed one would otherwise drop
out silently and leave every requirement unvalidated instead of failing the
run. Keywords are checked in a fixed order so the reported error is stable.

### CODE-schema-requireStringArray-55d26cf: requireStringArray
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 876
x-reqmd.symbol-kind: function
trace: []
```

requireStringArray enforces an array of strings. The caller names the field.

### CODE-schema-jsonShape-523fc0b: jsonShape
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 892
x-reqmd.symbol-kind: function
trace: []
```

jsonShape names the JSON type of a decoded YAML value for error messages.

### CODE-schema-authoredPropertyOrder-074fc35: authoredPropertyOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 915
x-reqmd.symbol-kind: function
trace: []
```

authoredPropertyOrder returns the authored order of the schema file's
top-level `properties` keys. Compile reads the file itself for it: YAML
mapping order survives only in a yaml.Node, and the caller's decoded map has
already lost it. A missing or unreadable file is not an error here — the
caller's map is authoritative for the schema, and the order only feeds
property introspection.

### CODE-schema-ParseXReqmd-08c877e: ParseXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 950
x-reqmd.symbol-kind: function
trace: []
```

ParseXReqmd is the single reader of a schema's x-reqmd extension block: it
validates the block strictly and decodes it. The block itself is optional
(nil, no error when absent); a malformed one is an error, never a silently
dropped block. The second return value is the validated
x-reqmd.additional-status-values additions.

### CODE-schema-decodeXReqmd-64ce27b: decodeXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema.go
x-reqmd.source-line: 968
x-reqmd.symbol-kind: function
trace: []
```

decodeXReqmd converts the already-validated x-reqmd map into model.XReqmd.
Normalization happens on a shallow copy so the caller's schema map stays
pristine.

## internal/schema/schema\_test.go
### CODE-schema-validSchema-2914ec9: validSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: function
trace: []
```

validSchema is a valid JSON Schema 2020-12 in YAML map form.

### CODE-schema-TestCompile\_HappyPath-33e4447: TestCompile\_HappyPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 33
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

### CODE-schema-TestCompile\_BadSchema-b42fe2a: TestCompile\_BadSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

### CODE-schema-TestValidate\_ValidAttrs-90b6e61: TestValidate\_ValidAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Validate-dc2b0c7
```

### CODE-schema-TestValidate\_MissingRequired-eec25ac: TestValidate\_MissingRequired
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Validate-dc2b0c7
```

### CODE-schema-TestValidate\_WrongEnum-326c419: TestValidate\_WrongEnum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 92
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Validate-dc2b0c7
```

### CODE-schema-TestValidate\_NilAttrs-6bcbc16: TestValidate\_NilAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 111
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Validate-dc2b0c7
```

### CODE-schema-TestCompile\_StatusAdditionsAccepted-70f42ac: TestCompile\_StatusAdditionsAccepted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 136
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

The property projection is tested in introspect_test.go: it is read from the
compiled schema, not from the raw map.
Status built-in: extension mechanism (additional-status-values)
T8 / T17: additional-status-values accepted and applied to the built-in
`status` enum. Empty array is a no-op (T17), values extend the enum
(T8) so the validator accepts them.

### CODE-schema-TestCompile\_StatusAdditionsEmptyIsNoop-4cd6cc2: TestCompile\_StatusAdditionsEmptyIsNoop
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 159
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

### CODE-schema-TestCompile\_StatusAdditionsRejectsBuiltins-6a05643: TestCompile\_StatusAdditionsRejectsBuiltins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 174
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

T9: built-in collision rejected as config-error.

### CODE-schema-TestCompile\_StatusAdditionsRejectsCapitalized-cf7278f: TestCompile\_StatusAdditionsRejectsCapitalized
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 191
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

T10: capitalized additions rejected (lowercase-only is config-error).

### CODE-schema-TestCompile\_StatusAdditionsRejectsDuplicates-e40694d: TestCompile\_StatusAdditionsRejectsDuplicates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 212
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

T18: duplicate additions rejected.

### CODE-schema-TestCompile\_StatusBuiltInIsInjectedAndRedefinitionRejected-787195e: TestCompile\_StatusBuiltInIsInjectedAndRedefinitionRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 231
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

T12: user schema with `properties: {status: ...}` triggers the
built-in redefinition check.

### CODE-schema-TestCompile\_AdditionalPropertiesFalseAcceptsBuiltInStatus-19061c7: TestCompile\_AdditionalPropertiesFalseAcceptsBuiltInStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 252
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

T15: schemas with `additionalProperties: false` (e.g. 00-aspice,
01-stakeholder) must still accept the new built-in `status` attribute.
The built-in is injected before the additionalProperties check runs,
so it's not flagged as an "additional" property.

### CODE-schema-compileWithRTF-989abb7: compileWithRTF
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 288
x-reqmd.symbol-kind: function
trace: []
```

x-reqmd.requires-trace-from document default

### CODE-schema-TestCompile\_RequiresTraceFromDefaultAccepted-d9d1299: TestCompile\_RequiresTraceFromDefaultAccepted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 299
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

### CODE-schema-TestCompile\_RequiresTraceFromDefaultRejected-2a1d672: TestCompile\_RequiresTraceFromDefaultRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 311
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

### CODE-schema-TestParseXReqmd\_RequiresTraceFromScalarNormalized-c0d0231: TestParseXReqmd\_RequiresTraceFromScalarNormalized
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 335
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-ParseXReqmd-08c877e
```

### CODE-schema-TestParseXReqmd\_RequiresTraceFromEmptyStaysDistinct-b20ac45: TestParseXReqmd\_RequiresTraceFromEmptyStaysDistinct
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 346
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-ParseXReqmd-08c877e
```

### CODE-schema-TestParseXReqmd\_RequiresTraceFromAbsentIsNil-9de8c84: TestParseXReqmd\_RequiresTraceFromAbsentIsNil
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 360
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-ParseXReqmd-08c877e
```

### CODE-schema-TestParseXReqmd\_MalformedBlockIsAnError-19eeb44: TestParseXReqmd\_MalformedBlockIsAnError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 371
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-ParseXReqmd-08c877e
```

### CODE-schema-TestParseXReqmd\_AbsentBlockIsNil-8e93066: TestParseXReqmd\_AbsentBlockIsNil
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 387
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-ParseXReqmd-08c877e
```

### CODE-schema-TestCompile\_RejectsMalformedKeywordShapes-f937154: TestCompile\_RejectsMalformedKeywordShapes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 406
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

CS-01: an invalid JSON Schema must fail compilation, never validate nothing
TestCompile_RejectsMalformedKeywordShapes pins that a keyword whose value
has the wrong JSON type stops the schema from compiling. Each case used to
compile: Normalize type-asserted the keyword, dropped it, and InjectBuiltins
replaced a malformed `properties` with a built-ins-only map, so attributes
nothing declared validated clean (a typo silently disabled validation).

### CODE-schema-TestCompile\_MalformedPropertiesStillValidatesNothing-c159904: TestCompile\_MalformedPropertiesStillValidatesNothing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 485
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_MalformedPropertiesStillValidatesNothing is the behaviour the
shape check exists to prevent: with a list-valued `properties`, the tree
used to report every attribute - including undeclared ones - as valid.

### CODE-schema-TestCompile\_UnsupportedSchemaVersionRejected-e7dbbec: TestCompile\_UnsupportedSchemaVersionRejected
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 501
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_UnsupportedSchemaVersionRejected pins that a $schema outside
Draft 2020-12 fails compilation. Validating against the wrong dialect would
accept schemas whose keywords mean something else, so it is a schema error
(exit 2), never a per-requirement finding.

### CODE-schema-TestCompile\_SchemaVersionAcceptance-50ecde8: TestCompile\_SchemaVersionAcceptance
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 530
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_SchemaVersionAcceptance pins the accepted spellings: the exact
2020-12 URI with an optional trailing '#', and an absent or empty $schema,
which means 2020-12 as well. Each compiles with validation live, so a
canonicalisation regression cannot pass silently.

### CODE-schema-TestCompile\_UnresolvedRelativeRef-1c58e6a: TestCompile\_UnresolvedRelativeRef
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 565
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_UnresolvedRelativeRef pins that a $ref to a file that is not
there fails compilation and names the missing target. A document is validated
against its own schema.yaml plus the files it references, so a typo in a
neighbour must not compile to a silently unvalidated attribute.

### CODE-schema-TestValidate\_FormatAssertions-bb9ae59: TestValidate\_FormatAssertions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 579
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Validate-dc2b0c7
```

### CODE-schema-TestCompile\_YAMLOnlyValues-c88bb4d: TestCompile\_YAMLOnlyValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 627
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_YAMLOnlyValues pins the schema side of Normalize: an unquoted
date becomes the same RFC 3339 string the parser gives the same literal in a
reqmd block, and a non-finite number is a schema error (it cannot be encoded
as JSON).

### CODE-schema-TestValidate\_YAMLOnlyValues-4ae7504: TestValidate\_YAMLOnlyValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 659
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Validate-dc2b0c7
```

TestValidate_YAMLOnlyValues pins the attribute side: a NaN attribute is
reported, never a panic from the validator's rational comparison, and a map
with non-string keys is named instead of silently dropped.

### CODE-schema-TestCompile\_SpecialCharactersInDirectoryName-7ccd702: TestCompile\_SpecialCharactersInDirectoryName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 687
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_SpecialCharactersInDirectoryName pins the file:// base URI: a
directory name is user data, so '#', '%', '?' or a newline in it must stay a
path segment. Building the URI by string concatenation made every tree in
such a directory uncheckable ("must not have a fragment" / invalid escape).

### CODE-schema-TestCompile\_PropertyLimit-863e74e: TestCompile\_PropertyLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/schema_test.go
x-reqmd.source-line: 715
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_PropertyLimit pins the guard in front of the compiler's quadratic
queue: an absurd property count fails fast with a message naming both numbers
instead of compiling for minutes, while a large-but-sane schema still compiles.

## internal/schema/traceid\_test.go
### CODE-schema-TestTraceRefPatternMatchesRenderer-9d39e22: TestTraceRefPatternMatchesRenderer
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
### CODE-schema-violationPrinter-20b3b09: violationPrinter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: var
trace: []
```

### CODE-schema-wrapValidationError-77f17a3: wrapValidationError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 33
x-reqmd.symbol-kind: function
trace: []
```

wrapValidationError renders the library's error tree and adds the status hint,
so an author who wrote "Draft" or "Approved" sees the built-in values at once.
The hint is gated on the attribute being present and on a violation line about
that attribute, so a sibling such as "status_note" never draws it.

### CODE-schema-isAbout-f863ef9: isAbout
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 45
x-reqmd.symbol-kind: function
trace: []
```

isAbout reports whether one rendered violation line is about the named
attribute: lines are joined with "; " and an attributed line starts with its
path, so the whole token matches and "status_note" does not answer for
"status". A line at the instance root carries no path and never matches.

### CODE-schema-violationMessage-788e786: violationMessage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: function
trace: []
```

violationMessage joins one line per leaf violation, sorted so an instance with
several violations always renders the same message (the library reports them
in map iteration order). A wrapper with nothing beneath it ("allOf failed") is
not a leaf: reporting it would name a keyword instead of what the author got
wrong.

### CODE-schema-leafViolation-8b0011f: leafViolation
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 75
x-reqmd.symbol-kind: type
trace: []
```

leafViolation is one violation before it is rendered: the instance attribute it
is about, its message, and whether it is the after-the-fact
`unevaluatedProperties` complaint that a concrete fault on the same attribute
already explains.

#### CODE-schema-String-671ed66: String
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: method
trace: []
```

### CODE-schema-renderLeaves-db5ad30: renderLeaves
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 89
x-reqmd.symbol-kind: function
trace: []
```

renderLeaves drops a redundant cascade and renders the rest.

### CODE-schema-explainedElsewhere-45dd5ae: explainedElsewhere
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: function
trace: []
```

explainedElsewhere reports whether another leaf already names the same
attribute, or one beneath it: `unevaluatedProperties: not allowed` then only
repeats "this attribute was not expected", which the concrete fault states
better. A cascade with nothing else to say is still reported — an unknown
attribute is exactly what the author has to remove.

### CODE-schema-collectLeaves-506b97a: collectLeaves
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 124
x-reqmd.symbol-kind: function
trace: []
```

collectLeaves appends one violation per leaf violation.

### CODE-schema-singleQuote-dd7ae6c: singleQuote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 175
x-reqmd.symbol-kind: function
trace: []
```

singleQuote wraps s in single quotes. Only the quote itself is escaped: a
backslash belongs to the regular expression and stays as written.

### CODE-schema-ratDecimal-01e45ee: ratDecimal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 183
x-reqmd.symbol-kind: function
trace: []
```

ratDecimal renders an exact decimal for a JSON number. JSON numbers are
decimal literals, so the fraction terminates; the value never goes through
float64, which rounds past 2^53 and prints large numbers in scientific
notation.

### CODE-schema-decimalScale-6842213: decimalScale
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 200
x-reqmd.symbol-kind: function
trace: []
```

decimalScale is the number of decimal places a fraction needs: the larger of
the powers of 2 and of 5 that divide d, or -1 when d has another prime factor
(which a decimal literal's denominator cannot).

### CODE-schema-isWrapper-903f5b7: isWrapper
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 225
x-reqmd.symbol-kind: function
trace: []
```

isWrapper reports whether an error only groups the violations beneath it: the
schema and group wrappers, a $ref hop (the library wraps every referenced
failure in one), and allOf, whose subschemas are genuinely conjunctive.

### CODE-schema-falseSchemaKeyword-3aabc13: falseSchemaKeyword
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 236
x-reqmd.symbol-kind: function
trace: []
```

falseSchemaKeyword names the keyword that holds a false schema, read from the
subschema's location ("…/schema.yaml#/unevaluatedProperties"), empty when the
location carries no keyword pointer.

### CODE-schema-isUnevaluatedPropertiesKeyword-68491a0: isUnevaluatedPropertiesKeyword
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 247
x-reqmd.symbol-kind: function
trace: []
```

isUnevaluatedPropertiesKeyword reports whether a false schema sits at an
`unevaluatedProperties` keyword: at the root the keyword is the whole pointer,
in a subschema it is the last segment. A nested `unevaluatedProperties: false`
is the same after-the-fact complaint as a root one, so it is a cascade too.

### CODE-schema-attributePath-6181fcb: attributePath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 257
x-reqmd.symbol-kind: function
trace: []
```

attributePath renders the library's instance-location tokens as a reqmd
attribute path: empty at the root, `priority` for a property, `trace[0]` for
an array item, `meta.owner` for a nested object property. A key containing a
dot is bracketed, so `labels.slo.checkout.latency` cannot be read as four
nested attributes.

### CODE-schema-isIndexToken-954a395: isIndexToken
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations.go
x-reqmd.source-line: 277
x-reqmd.symbol-kind: function
trace: []
```

isIndexToken reports whether an instance-location token indexes an array. A
numeric object key is rendered the same way; it is the JSON Pointer
convention, not a guess about the value.

## internal/schema/violations\_test.go
### CODE-schema-violationsSchema-cd6da17: violationsSchema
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

### CODE-schema-renderMessage-a827c5b: renderMessage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: function
trace: []
```

renderMessage renders the failure Compile+Validate reports for attrs.

### CODE-schema-TestViolationMessage-bc87352: TestViolationMessage
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-violationMessage-788e786
```

TestViolationMessage pins the rendered text of every leaf shape, and proves
the line order does not depend on the library's map iteration order: each case
is rendered many times and must always produce the same string.

### CODE-schema-TestViolationWrappersAreNotLeaves-e02a138: TestViolationWrappersAreNotLeaves
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 157
x-reqmd.symbol-kind: function
trace: []
```

TestViolationWrappersAreNotLeaves: a wrapper only groups the violations
beneath it, and a wrapper with nothing beneath it renders nothing at all —
"allOf failed" names a keyword instead of what the author got wrong.

### CODE-schema-TestViolationFalseSchema-09e00a5: TestViolationFalseSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 189
x-reqmd.symbol-kind: function
trace: []
```

TestViolationFalseSchema: the library's bare "false schema" names no keyword,
so reqmd reads it from the subschema location and falls back when the location
carries no keyword pointer.

### CODE-schema-TestViolationStatusHint-fddbe20: TestViolationStatusHint
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 213
x-reqmd.symbol-kind: function
trace: []
```

TestViolationStatusHint: the hint is gated on both the status attribute and a
violation line about it, so it never pollutes an unrelated failure — not even
one of a sibling whose name starts with "status".

### CODE-schema-TestViolationPropertyNamesNamesThePattern-901ef15: TestViolationPropertyNamesNamesThePattern
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 268
x-reqmd.symbol-kind: function
trace: []
```

TestViolationPropertyNamesNamesThePattern: the library replaces the nested
failure's kind with PropertyNames and keeps its cause, so a bare "invalid
propertyName" used to hide which pattern the key violated.

### CODE-schema-TestViolationUnevaluatedCascadeIsSuppressed-356fe3b: TestViolationUnevaluatedCascadeIsSuppressed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 291
x-reqmd.symbol-kind: function
trace: []
```

TestViolationUnevaluatedCascadeIsSuppressed: a value that violates the branch
that declares it also fails `unevaluatedProperties` (the property stays
unevaluated because the branch did not validate), and reporting both accuses a
declared attribute of being unknown. The concrete fault is the one to report.

### CODE-schema-TestViolationNestedUnevaluatedCascadeIsSuppressed-46269b0: TestViolationNestedUnevaluatedCascadeIsSuppressed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/violations_test.go
x-reqmd.source-line: 341
x-reqmd.symbol-kind: function
trace: []
```

TestViolationNestedUnevaluatedCascadeIsSuppressed: `unevaluatedProperties` in a
subschema is the same after-the-fact complaint as at the root, and the library
names it by its full subschema pointer
("…/properties/nested/unevaluatedProperties"), so the cascade has to be
recognised by the last pointer segment. Both halves matter: the leaf that only
repeats a concrete fault is dropped, and the leaf that is the only explanation
of an undeclared key is kept.

## internal/schema/xreqmd\_test.go
### CODE-schema-TestCompile\_XReqmdStrict-cc77a06: TestCompile\_XReqmdStrict
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/xreqmd_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_XReqmdStrict checks that a malformed x-reqmd block fails schema
compilation instead of being silently dropped: dropping it took document-id,
level, id-prefix, ignore-status and every other declaration with it, so the
document quietly behaved as a different document.

### CODE-schema-TestCompile\_XReqmdAcceptsValidShapes-e87bc20: TestCompile\_XReqmdAcceptsValidShapes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/schema/xreqmd_test.go
x-reqmd.source-line: 102
x-reqmd.symbol-kind: function
trace:
  - CODE-schema-Compile-cf14b49
```

TestCompile_XReqmdAcceptsValidShapes covers the shapes that must keep
compiling: the full field set, both disjoint-check forms, and the
document-wide empty coverage opt-out.

## reqmd-code/internal/schema/template.go
### CODE-schema-standardSchema-982fa22: standardSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/schema/template.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: var
trace: []
```

go:embed standard_schema.yaml

### CODE-schema-Document-6ec321d: Document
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

### CODE-schema-asString-30a00ad: asString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/schema/template.go
x-reqmd.source-line: 67
x-reqmd.symbol-kind: function
trace: []
```

### CODE-schema-asStrings-9ff793a: asStrings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/schema/template.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: function
trace: []
```

