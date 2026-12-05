# Package: filter

<!-- reqmd: generated -->

## internal/filter/filter.go
### CODE-filter-builtInVars-7de697e: builtInVars
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: var
trace: []
```

builtInVars are always available in the filter scope regardless of
schema declarations. `id` and `title` live on model.Node, not in
Attrs; the rest are the RFC §2.3 built-in attributes (status,
disposition, trace, version). They are always accepted by the typo
check even when no schema in the tree declares them; at evaluation time
a requirement lacking the attribute sees nil (see AllowUndefinedVariables).

### CODE-filter-Filter-fe786ff: Filter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 55
x-reqmd.symbol-kind: type
trace: []
```

Filter is a compiled attribute filter expression. It is safe for
concurrent use after construction — the underlying vm.Program is
read-only.

#### CODE-filter-Expr-2023150: Expr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 164
x-reqmd.symbol-kind: method
trace: []
```

Expr returns the original expression string.

#### CODE-filter-Refs-477c375: Refs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 168
x-reqmd.symbol-kind: method
trace: []
```

Refs returns the sorted, deduplicated list of variable names
referenced in the expression (excluding expr built-in functions).

#### CODE-filter-Warnings-c45f78a: Warnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 178
x-reqmd.symbol-kind: method
trace: []
```

Warnings renders the --relaxed-filter warnings for this compiled expression:
declared is the schema-declared attribute set, found the attributes
requirements actually carry. A referenced name no schema declares warns as
"not declared in any schema.yaml" when some requirement carries it, and as
"unknown attribute" otherwise.

The refs were collected at compile time, so rendering the warnings never
re-parses or re-compiles the expression.

#### CODE-filter-Match-57b6e5c: Match
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 208
x-reqmd.symbol-kind: method
trace: []
```

Match evaluates the compiled expression against a single requirement.
Returns (true, nil) if the requirement matches, (false, nil) if not,
and (false, err) if evaluation fails.

A requirement lacking a referenced attribute sees nil there, and expr
only fails once that nil reaches an operator, a field access or a
higher-order builtin that iterates it — `version > 3` on a requirement
without version, `meta.owner == "alice"` with no meta, `any(risks, {...})`
with no risks. That requirement simply does not match, as documented.
Every other failure — two concrete types that do not compare, a bad
regexp, a function applied to the wrong type, a non-bool result — is a
mistake in the expression itself and stays fatal.

#### CODE-filter-FilterDocs-2f82f12: FilterDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 259
x-reqmd.symbol-kind: method
trace: []
```

FilterDocs returns a new []model.Document containing only matching
requirements per document. Non-requirement nodes (containers and info
items) are always kept, so document structure and content survive
filtering. Documents with all requirements filtered out are kept (with
only items) so document-level structure is preserved for list/stats/
export output.

#### CODE-filter-FilterDocsAndIDs-97e9fb7: FilterDocsAndIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 267
x-reqmd.symbol-kind: method
trace: []
```

FilterDocsAndIDs returns the pruned documents plus the set of matching
requirement IDs from one evaluation per requirement. Used by the exports and
serve, which need both views of the same filtered tree.

#### CODE-filter-pruneNodes-5c73a8e: pruneNodes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 300
x-reqmd.symbol-kind: method
trace: []
```

pruneNodes returns the subset of a node list to keep: requirements are kept
only when they match the filter; children of a pruned requirement are
re-attached to the pruned node's position so no matching requirement is lost.

Sections are kept only when they still lead somewhere: a section with
surviving children stays (with their prose), a section that had children but
lost them all is dropped — its prose was an introduction to content the
filter removed — and a bare heading with no prose at all is dropped. A
section that never had children and carries prose (a leaf information item,
or the headingless document preamble) is content and is kept regardless of
the filter. This rule is presentational: it never affects which requirements
match, so `check` stays requirement-scoped.

Kept nodes are shallow copies — the input tree is never mutated, so multiple
filtered views of the same documents stay independent.

Every matching requirement's ID is added to ids, so one walk yields both the
pruned tree and the matching-ID set.

### CODE-filter-Compile-a260df6: Compile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 75
x-reqmd.symbol-kind: function
trace:
  - SW-FIL-001
```

reqmd:trace SW-FIL-001
Compile parses, validates, and compiles a filter expression (strict
mode).

validAttrs is the union of all schema property names (plus built-in
variable names) across every document in the tree. Referencing a name
not in this set is a compile-time ERROR — this catches typos and
references to attributes that no document declares.

The expression is compiled with AllowUndefinedVariables so that a
requirement whose document does not declare a referenced attribute
evaluates that variable to nil, and a failure caused by that nil
operand is a non-match: the req is excluded unless the expression
handles absence (e.g. `variant == nil`, `status != nil && version > 3`).

### CODE-filter-CompileRelaxed-1eadd2d: CompileRelaxed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: function
trace: []
```

CompileRelaxed compiles a filter expression without hard-failing on
attribute names that are not declared in any schema.yaml. validAttrs is
the expanded allowed set (schema-declared names plus every attribute
actually found on a requirement); declaredAttrs is the schema-declared
set plus built-ins and drives which references produce a warning. Every
referenced name outside declaredAttrs yields a warning instead of an
error, so undeclared-but-present attributes become filterable while true
typos no longer abort the run.

### CODE-filter-compile-d149656: compile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: function
trace: []
```

compile is the shared implementation for strict and relaxed modes.
strict=true returns an error for any referenced name outside validAttrs
(the global typo check). strict=false never errors on unknown names;
instead every name outside declaredAttrs is collected as a warning.

### CODE-filter-isNilOperand-aa14819: isNilOperand
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 241
x-reqmd.symbol-kind: function
trace: []
```

isNilOperand reports whether an evaluation failure was caused by an absent
attribute rather than by the expression itself. Absence has two shapes:

   - expr panics on a nil operand with the operand's type formatted by %T —
     "<nil>" for a missing attribute — and the VM turns that panic into a
     *file.Error with no wrapped cause ("invalid operation: <nil> > int",
     "cannot fetch owner from <nil>").
   - a higher-order builtin (any/all/none/one/count/filter/map/sum/sortBy)
     calls reflect.Value.Len on its operand, and on a missing or nil attribute
     that value is the zero Value: the recovered panic reaches the VM as a
     *reflect.ValueError wrapped as the *file.Error's cause, so Prev is not nil.

The reflect case is discriminated by Kind/Method rather than by the message:
only the invalid-kind Len panic means "no operand to iterate". A present
operand of the wrong type raises the same type with a concrete Kind (or a
different Method), and a wrapped cause can otherwise only come from a broken
expression, so both stay fatal.

### CODE-filter-buildEnv-76a4b5e: buildEnv
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 340
x-reqmd.symbol-kind: function
trace: []
```

buildEnv constructs the expr evaluation environment for a requirement:
the req's Attrs map plus `id` and `title` injected as top-level vars.
We copy into a new map to avoid mutating the original Attrs.

### CODE-filter-BuildValidAttrs-4f190c9: BuildValidAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 351
x-reqmd.symbol-kind: function
trace: []
```

BuildValidAttrs computes the union of all schema property names across
every document plus the built-in variable names. The result is used by
Compile for strict attribute validation.

### CODE-filter-BuildFoundAttrs-157302b: BuildFoundAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 368
x-reqmd.symbol-kind: function
trace: []
```

BuildFoundAttrs computes the union of every attribute key actually
present on some requirement in the tree, whether or not it is declared
in a schema.yaml. Relaxed filtering unions this with BuildValidAttrs so
undeclared-but-present attributes can be filtered.

### CODE-filter-WriteWarnings-d60a791: WriteWarnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 383
x-reqmd.symbol-kind: function
trace: []
```

WriteWarnings writes relaxed-mode filter warnings to w, one per line,
prefixed with "reqmd: warning: ". It is a no-op when warnings is empty
so callers can invoke it unconditionally.

### CODE-filter-CompileForDocs-787afca: CompileForDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 398
x-reqmd.symbol-kind: function
trace: []
```

CompileForDocs compiles an expression against the attribute union of the
given documents. It is the shared entry point for every CLI command that
accepts a --filter flag: Compile + BuildValidAttrs in one call.

When allowUndeclared is false the strict typo check applies and any
reference to an attribute not declared in a schema.yaml is an error.
When true, references to attributes found on any requirement are allowed
(undeclared-but-present) and every out-of-schema reference is returned as
a warning instead of an error. Returns (nil, nil, nil) when expr is empty.

### CODE-filter-refCollector-b8d7be1: refCollector
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 419
x-reqmd.symbol-kind: type
trace: []
```

refCollector implements ast.Visitor and collects the attribute names the
expression references, so they can be cross-referenced against validAttrs to
catch typos. An `$env["key"]` access contributes its key — the environment map
itself is not an attribute — and a `let` binding contributes only the values it
reads, never the local name it introduces.

#### CODE-filter-Visit-a17ddac: Visit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 427
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-filter-attrs-be5bfc3: attrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 450
x-reqmd.symbol-kind: method
trace: []
```

attrs returns the referenced attribute names: the `$env` map and the local
names the expression declares itself are not attributes.

### CODE-filter-envVar-ee1c84d: envVar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 425
x-reqmd.symbol-kind: const
trace: []
```

envVar is the expression environment map (`$env["key"]`).

### CODE-filter-InSet-927323e: InSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 466
x-reqmd.symbol-kind: function
trace: []
```

InSet reports whether reqID passes the active filter set. A nil set means no
filter is active, so every ID passes.

### CODE-filter-TreeFilter-fad296f: TreeFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 484
x-reqmd.symbol-kind: type
trace: []
```

TreeFilter is the one rule every pipeline reading a tree applies to --filter,
so the streamed check, the shared tree loader and the resident workspace
cannot drift apart about a broken schema or about what deserves a warning.

A document whose schema did not compile has no knowable property projection,
so the declared set is incomplete and "unknown attribute" would name the wrong
problem: the run already fails with the schema error's own exit code (2). The
expression is therefore compiled permissively in that case. Warnings are only
ever rendered for an explicitly requested --relaxed-filter, because a warning
beside the schema error that caused the relaxation is noise.

#### CODE-filter-Warnings-763d49a: Warnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 509
x-reqmd.symbol-kind: method
trace: []
```

Warnings renders the tree rule's warnings: none unless --relaxed-filter was
given explicitly. declared is the schema-declared set, found the attribute
names the requirements carry.

### CODE-filter-CompileTree-76588da: CompileTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 495
x-reqmd.symbol-kind: function
trace: []
```

CompileTree compiles expr against the schema-declared attribute set,
permissively when --relaxed-filter was given or when a schema failed to
compile. It returns an empty TreeFilter when expr is empty.

### CODE-filter-CompileDeclared-298f90c: CompileDeclared
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 525
x-reqmd.symbol-kind: function
trace: []
```

CompileDeclared compiles expr against the schema-declared attribute set alone.
It is the strict-mode body CompileTree delegates to, which is what every caller
that must compile before any requirement is loaded goes through: the streamed
check, the shared tree loader and the resident workspace alike.

Strict mode needs no more. In relaxed mode an undeclared-but-present name is
decided after the requirements are read, so this compile reports every
out-of-schema reference as a warning the caller re-renders once it knows what
the requirements declare.

## internal/filter/filter\_test.go
### CODE-filter-testReq-328520b: testReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: function
trace: []
```

### CODE-filter-testDocs-202d8ea: testDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: function
trace: []
```

### CODE-filter-validAttrsFor-d5cca1a: validAttrsFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: function
trace: []
```

### CODE-filter-TestCompileAndMatch\_Equality-8fffca1: TestCompileAndMatch\_Equality
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestCompileAndMatch\_ArrayIn-1c93a59: TestCompileAndMatch\_ArrayIn
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 88
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestCompileAndMatch\_NilAttribute-6d118bc: TestCompileAndMatch\_NilAttribute
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 112
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestCompileAndMatch\_NilCoalescing-1f25f20: TestCompileAndMatch\_NilCoalescing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 129
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestMatch\_MissingAttributeIsNonMatch-7421957: TestMatch\_MissingAttributeIsNonMatch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 171
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Match-57b6e5c
```

TestMatch_MissingAttributeIsNonMatch pins the documented absence rule for
expressions that do not guard it: a requirement lacking a referenced
attribute evaluates it to nil, and the expression simply does not match
instead of aborting the whole run. Both evaluation shapes are covered — a
nil reaching a comparison operator (`version > 3`) and a nil reaching a
field access (`meta.owner`).

### CODE-filter-TestMatch\_ListBuiltinOnMissingOrNilAttributeIsNonMatch-b6bfc25: TestMatch\_ListBuiltinOnMissingOrNilAttributeIsNonMatch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Match-57b6e5c
```

TestMatch_ListBuiltinOnMissingOrNilAttributeIsNonMatch pins the same absence
rule for expressions whose only nil operand is a higher-order builtin's
collection: a requirement with no `risks` attribute, or with `risks: nil`,
does not match — it does not abort the run. The builtin panics on the zero
reflect.Value it is handed, and that panic carries no operand to report.

### CODE-filter-TestMatch\_ListBuiltinOnPresentWrongTypeStaysFatal-94eb9fb: TestMatch\_ListBuiltinOnPresentWrongTypeStaysFatal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 241
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Match-57b6e5c
```

TestMatch_ListBuiltinOnPresentWrongTypeStaysFatal keeps the reclassification
narrow: the same builtins on a present operand of a non-iterable type are a
mistake in the expression, so the error is returned rather than swallowed as
a non-match. A present map raises the same *reflect.ValueError with a
different Method, a present int the same Method with a concrete Kind, so
only the invalid-kind Len panic counts as absence.

### CODE-filter-TestMatch\_TypeErrorStaysFatal-9558cdf: TestMatch\_TypeErrorStaysFatal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 263
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Match-57b6e5c
```

TestMatch_TypeErrorStaysFatal keeps the narrow reading of absence narrow: an
expression whose two concrete operand types do not compare is a mistake in
the filter, not a missing attribute, so it still aborts the run. A non-bool
result keeps failing the same way.

### CODE-filter-TestCompileAndMatch\_NumericComparison-12893e9: TestCompileAndMatch\_NumericComparison
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 287
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestCompileAndMatch\_BuiltInIDAndTitle-d27bc68: TestCompileAndMatch\_BuiltInIDAndTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 311
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestCompileAndMatch\_BooleanComposition-3fe2287: TestCompileAndMatch\_BooleanComposition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 335
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestCompile\_SyntaxError-8019356: TestCompile\_SyntaxError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 359
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestCompile\_UnknownAttribute-407e2d1: TestCompile\_UnknownAttribute
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 367
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestCompile\_EmptyExpression-1ae7b0a: TestCompile\_EmptyExpression
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 375
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestCompile\_AllowsExprBuiltins-71f36c6: TestCompile\_AllowsExprBuiltins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 382
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestCompile\_AllowsCrossSchemaAttribute-185a5b4: TestCompile\_AllowsCrossSchemaAttribute
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 398
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

### CODE-filter-TestFilterDocs-d2134a8: TestFilterDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 408
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-FilterDocs-2f82f12
```

### CODE-filter-TestFilterDocs\_PreservesDocStructure-0485295: TestFilterDocs\_PreservesDocStructure
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 438
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-FilterDocs-2f82f12
```

### CODE-filter-TestFilterDocs\_DoesNotMutateOriginal-6641d5c: TestFilterDocs\_DoesNotMutateOriginal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 464
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-FilterDocs-2f82f12
```

### CODE-filter-TestFilterDocs\_KeepsSectionsThatStillLeadSomewhere-295da3b: TestFilterDocs\_KeepsSectionsThatStillLeadSomewhere
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 483
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-FilterDocs-2f82f12
```

### CODE-filter-TestFilterDocs\_DropsSectionThatLostAllChildren-5424ce1: TestFilterDocs\_DropsSectionThatLostAllChildren
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 524
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-FilterDocs-2f82f12
```

A section that had children but lost them all to the filter is context for
content that is gone: it is dropped even when it carries prose.

### CODE-filter-TestFilterDocs\_KeepsLeafSectionsAndPreamble-8746b1e: TestFilterDocs\_KeepsLeafSectionsAndPreamble
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 550
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-FilterDocs-2f82f12
```

A leaf section is content: it survives a filter even with no requirements in
sight. A rationale-only section counts as content too.

### CODE-filter-titles-4cf1316: titles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 580
x-reqmd.symbol-kind: function
trace: []
```

titles is a debug helper for prune assertions.

### CODE-filter-TestFilterDocs\_ReattachesChildrenOfPrunedReq-c822721: TestFilterDocs\_ReattachesChildrenOfPrunedReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 588
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-FilterDocs-2f82f12
```

### CODE-filter-TestFilterDocsAndIDs\_MatchesSeparateCalls-5a8d517: TestFilterDocsAndIDs\_MatchesSeparateCalls
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 614
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-FilterDocsAndIDs-97e9fb7
```

FilterDocsAndIDs must return exactly what FilterDocs returns: the same
pruned tree (nested sections, a container that only partly matches, a pruned
requirement whose child survives) and the matching-ID set, from a single
evaluation pass.

### CODE-filter-TestExprAndRefs-3707609: TestExprAndRefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 671
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Expr-2023150
```

### CODE-filter-TestBuildValidAttrs-d411a09: TestBuildValidAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 692
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-BuildValidAttrs-4f190c9
```

### CODE-filter-undeclaredDocs-e3bdc27: undeclaredDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 712
x-reqmd.symbol-kind: function
trace: []
```

undeclaredDocs is testDocs plus a requirement carrying an attribute that
no schema declares (`owner`), the relaxed-filtering scenario.

### CODE-filter-TestBuildFoundAttrs-57b7a6b: TestBuildFoundAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 721
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-BuildFoundAttrs-157302b
```

### CODE-filter-TestCompileForDocs\_StrictRejectsUndeclared-ae86a23: TestCompileForDocs\_StrictRejectsUndeclared
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 733
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-CompileForDocs-787afca
```

TestCompileForDocs_StrictRejectsUndeclared pins the default behavior: the
global typo check rejects attributes that no schema declares.

### CODE-filter-TestCompileForDocs\_RelaxedAllowsFoundAttr-6e25897: TestCompileForDocs\_RelaxedAllowsFoundAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 743
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-CompileForDocs-787afca
```

TestCompileForDocs_RelaxedAllowsFoundAttr is the relaxed-filter contract:
an attribute present on a requirement becomes filterable even though no
schema.yaml declares it, and the deviation is reported as a warning.

### CODE-filter-TestCompileForDocs\_RelaxedWarnsOnTrulyUnknown-d916b6a: TestCompileForDocs\_RelaxedWarnsOnTrulyUnknown
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 770
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-CompileForDocs-787afca
```

TestCompileForDocs_RelaxedWarnsOnTrulyUnknown verifies relaxed mode turns
a genuine typo into a warning instead of aborting the run.

### CODE-filter-TestCompileForDocs\_RelaxedDeclaredAttrNoWarning-256c7a0: TestCompileForDocs\_RelaxedDeclaredAttrNoWarning
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 791
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-CompileForDocs-787afca
```

TestCompileForDocs_RelaxedDeclaredAttrNoWarning keeps relaxed mode quiet
for expressions that only use declared attributes.

### CODE-filter-TestCompileForDocs\_EmptyExpression-61baade: TestCompileForDocs\_EmptyExpression
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 802
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-CompileForDocs-787afca
```

TestCompileForDocs_EmptyExpression asserts the no-filter fast path.

### CODE-filter-TestInSet-606e87e: TestInSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 811
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-InSet-927323e
```

TestInSet pins the filter membership rule: a nil set means no filter is
active, so every ID passes.

### CODE-filter-TestMatch\_NilOperandInCompoundAndHigherOrder-c3a2177: TestMatch\_NilOperandInCompoundAndHigherOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 838
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Match-57b6e5c
```

TestMatch_NilOperandInCompoundAndHigherOrder: an absent attribute costs only
its own sub-expression. Before the nil guard, `version > 3` on a requirement
without version unwound the whole evaluation, so `version > 3 || status ==
"draft"` dropped a draft requirement, `!(version > 3)` errored instead of
matching, and `any(risks, {.score > 5})` stopped at the first risk that had no
score.

### CODE-filter-TestCompile\_EnvBracketAndLetBindings-0398f7e: TestCompile\_EnvBracketAndLetBindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 945
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

TestCompile_EnvBracketAndLetBindings: `$env["key"]` reads the environment map
under a key that is an attribute name, so the key — not the `$env` map — is
what the strict typo check validates. A `let` binding introduces a local name
that is not an attribute. Kebab-case built-ins must be usable both ways.

### CODE-filter-TestCompile\_DeepOperandChainStaysCompact-fb8cdec: TestCompile\_DeepOperandChainStaysCompact
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 994
x-reqmd.symbol-kind: function
trace:
  - CODE-filter-Compile-a260df6
```

TestCompile_DeepOperandChainStaysCompact pins the size of the nil guard: a
guard tests its operands (reading through an arithmetic chain to the leaves)
instead of re-evaluating the expression it guards, so a deep path or a long
chain compiles to a program proportional to what the user wrote. Wrapping each
level in its own conditional doubled the subtree per level instead — an
18-term chain took 23 s and a 20-deep path never finished.

## internal/filter/nilguard.go
### CODE-filter-nilGuard-a4c72b9: nilGuard
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: type
trace: []
```

nilGuard is the expr.Patch visitor that guards nil operands.

#### CODE-filter-Visit-f5f1a44: Visit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: method
trace: []
```

Visit rewrites one node after its children have been rewritten.

### CODE-filter-nilComparedOps-ee0b8ab: nilComparedOps
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 38
x-reqmd.symbol-kind: var
trace: []
```

nilComparedOps can only fail on a nil operand, never be true with one: a
comparison, a membership test or a string predicate. `not in` is absent
because expr parses it as `not (x in …)`, so the `in` guard applies and the
negation flips its answer exactly as it does for `!(version > 3)`.

### CODE-filter-nilArithmeticOps-07ef21c: nilArithmeticOps
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: var
trace: []
```

nilArithmeticOps produce a value another operator consumes. Arithmetic never
answers nil itself, so a chain is nil exactly when one of its leaves is: the
guard belongs on the operator around the chain (see nilTest).

### CODE-filter-guardMember-c4d9630: guardMember
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: function
trace: []
```

guardMember makes a member access nil-safe. `meta.owner` (and `risks[0]`,
also a member node) on a requirement without meta must read as nil instead of
failing, which is what optional chaining expresses: the chain is what makes
the nil test exact and single-evaluation.

### CODE-filter-guardBinary-d6d1edf: guardBinary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 99
x-reqmd.symbol-kind: function
trace: []
```

guardBinary guards a binary operator whose nil operand would panic.

### CODE-filter-guardNode-f3bf572: guardNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 116
x-reqmd.symbol-kind: function
trace: []
```

guardNode wraps node in `<operand> == nil ? fallback : node`, or leaves it
alone when the operand can never be nil.

### CODE-filter-guardOperands-1a6b3d8: guardOperands
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 124
x-reqmd.symbol-kind: function
trace: []
```

guardOperands wraps a binary node once, testing both operands, or returns it
unchanged when neither can be nil.

### CODE-filter-nilBuiltinFallback-bab1db1: nilBuiltinFallback
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 136
x-reqmd.symbol-kind: function
trace: []
```

nilBuiltinFallback returns the value that stands in for a builtin's absent
collection operand: a boolean predicate answers false, a value builder
answers nil, which the operator above neutralizes in turn. Every builtin here
panics on a nil collection; a builtin that handles nil itself (toJSON, get,
string, …) is left alone so its own answer survives.

### CODE-filter-nilTest-18a3dd0: nilTest
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 155
x-reqmd.symbol-kind: function
trace: []
```

nilTest returns an expression that is true exactly when n can evaluate to nil,
or nil when n can never be nil.

A guard this pass already emitted answers from its own condition instead of
re-evaluating what it guards: `Cond{c, nil, e}` is nil when c holds or when e
is. That is what keeps a guarded chain linear — the test reads the conditions,
never the accumulated expression.

### CODE-filter-conditional-3c65f3b: conditional
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 187
x-reqmd.symbol-kind: function
trace: []
```

conditional returns `cond ? exp1 : exp2`. Ternary is what expr's `?:` parses
to, and it requires a bool condition, which every nilTest is.

### CODE-filter-orTest-0055798: orTest
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 192
x-reqmd.symbol-kind: function
trace: []
```

orTest returns `a || b`, either side alone when the other can never be true.

### CODE-filter-isNilLiteral-ecce57b: isNilLiteral
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: function
trace: []
```

isNilLiteral reports whether n is the literal `nil`.

### CODE-filter-isIn-e60fba6: isIn
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/nilguard.go
x-reqmd.source-line: 208
x-reqmd.symbol-kind: function
trace: []
```

