# Package: filter

<!-- reqmd: generated -->

## internal/filter/filter.go
### IMP-filter-builtInVars-7de697e: builtInVars
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: var
trace: []
```

builtInVars are always available in the filter scope regardless of
schema declarations. `id` and `title` live on model.Node, not in
Attrs; the rest are the RFC §2.3 built-in attributes (status,
disposition, trace, version). They are always accepted by the typo
check even when no schema in the tree declares them; at evaluation time
a requirement lacking the attribute sees nil (see AllowUndefinedVariables).

### IMP-filter-Filter-fe786ff: Filter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 51
x-reqmd.symbol-kind: type
trace: []
```

Filter is a compiled attribute filter expression. It is safe for
concurrent use after construction — the underlying vm.Program is
read-only.

#### IMP-filter-Expr-2023150: Expr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 159
x-reqmd.symbol-kind: method
trace: []
```

Expr returns the original expression string.

#### IMP-filter-Refs-477c375: Refs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 163
x-reqmd.symbol-kind: method
trace: []
```

Refs returns the sorted, deduplicated list of variable names
referenced in the expression (excluding expr built-in functions).

#### IMP-filter-Warnings-c45f78a: Warnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 173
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

#### IMP-filter-Match-57b6e5c: Match
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 202
x-reqmd.symbol-kind: method
trace: []
```

Match evaluates the compiled expression against a single requirement.
Returns (true, nil) if the requirement matches, (false, nil) if not,
and (false, err) if evaluation fails.

A requirement lacking a referenced attribute sees nil there, and expr
only fails once that nil reaches an operator or a field access —
`version > 3` on a requirement without version, `meta.owner == "alice"`
with no meta. That requirement simply does not match, as documented.
Every other failure — two concrete types that do not compare, a bad
regexp, a function applied to the wrong type, a non-bool result — is a
mistake in the expression itself and stays fatal.

#### IMP-filter-FilterDocs-2f82f12: FilterDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 236
x-reqmd.symbol-kind: method
trace: []
```

FilterDocs returns a new []model.Document containing only matching
requirements per document. Non-requirement nodes (containers and info
items) are always kept, so document structure and content survive
filtering. Documents with all requirements filtered out are kept (with
only items) so document-level structure is preserved for list/stats/
export output.

#### IMP-filter-FilterDocsAndIDs-97e9fb7: FilterDocsAndIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 244
x-reqmd.symbol-kind: method
trace: []
```

FilterDocsAndIDs returns the pruned documents plus the set of matching
requirement IDs from one evaluation per requirement. Used by the exports and
serve, which need both views of the same filtered tree.

#### IMP-filter-pruneNodes-5c73a8e: pruneNodes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 277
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

### IMP-filter-Compile-a260df6: Compile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 71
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

### IMP-filter-CompileRelaxed-1eadd2d: CompileRelaxed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 84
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

### IMP-filter-compile-d149656: compile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 92
x-reqmd.symbol-kind: function
trace: []
```

compile is the shared implementation for strict and relaxed modes.
strict=true returns an error for any referenced name outside validAttrs
(the global typo check). strict=false never errors on unknown names;
instead every name outside declaredAttrs is collected as a warning.

### IMP-filter-isNilOperand-aa14819: isNilOperand
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 225
x-reqmd.symbol-kind: function
trace: []
```

isNilOperand reports whether an evaluation failure was caused by an absent
attribute rather than by the expression itself. expr panics on a nil operand
with the operand's type formatted by %T — "<nil>" for a missing attribute —
and the VM turns that panic into a *file.Error with no wrapped cause
("invalid operation: <nil> > int", "cannot fetch owner from <nil>"). A
wrapped cause means a real Go error was raised inside a function or a type
assertion, which is a broken expression, not absence.

### IMP-filter-buildEnv-76a4b5e: buildEnv
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 317
x-reqmd.symbol-kind: function
trace: []
```

buildEnv constructs the expr evaluation environment for a requirement:
the req's Attrs map plus `id` and `title` injected as top-level vars.
We copy into a new map to avoid mutating the original Attrs.

### IMP-filter-BuildValidAttrs-4f190c9: BuildValidAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 328
x-reqmd.symbol-kind: function
trace: []
```

BuildValidAttrs computes the union of all schema property names across
every document plus the built-in variable names. The result is used by
Compile for strict attribute validation.

### IMP-filter-BuildFoundAttrs-157302b: BuildFoundAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 345
x-reqmd.symbol-kind: function
trace: []
```

BuildFoundAttrs computes the union of every attribute key actually
present on some requirement in the tree, whether or not it is declared
in a schema.yaml. Relaxed filtering unions this with BuildValidAttrs so
undeclared-but-present attributes can be filtered.

### IMP-filter-WriteWarnings-d60a791: WriteWarnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 360
x-reqmd.symbol-kind: function
trace: []
```

WriteWarnings writes relaxed-mode filter warnings to w, one per line,
prefixed with "reqmd: warning: ". It is a no-op when warnings is empty
so callers can invoke it unconditionally.

### IMP-filter-CompileForDocs-787afca: CompileForDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 375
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

### IMP-filter-refCollector-b8d7be1: refCollector
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 394
x-reqmd.symbol-kind: type
trace: []
```

refCollector implements ast.Visitor and collects all IdentifierNode
values from the expression AST. These are cross-referenced against
validAttrs to catch typos.

#### IMP-filter-Visit-a17ddac: Visit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 398
x-reqmd.symbol-kind: method
trace: []
```

### IMP-filter-InSet-927323e: InSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 406
x-reqmd.symbol-kind: function
trace: []
```

InSet reports whether reqID passes the active filter set. A nil set means no
filter is active, so every ID passes.

### IMP-filter-TreeFilter-fad296f: TreeFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 424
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

#### IMP-filter-Warnings-763d49a: Warnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 449
x-reqmd.symbol-kind: method
trace: []
```

Warnings renders the tree rule's warnings: none unless --relaxed-filter was
given explicitly. declared is the schema-declared set, found the attribute
names the requirements carry.

### IMP-filter-CompileTree-76588da: CompileTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 435
x-reqmd.symbol-kind: function
trace: []
```

CompileTree compiles expr against the schema-declared attribute set,
permissively when --relaxed-filter was given or when a schema failed to
compile. It returns an empty TreeFilter when expr is empty.

### IMP-filter-CompileDeclared-298f90c: CompileDeclared
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter.go
x-reqmd.source-line: 465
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
### IMP-filter-testReq-328520b: testReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-testDocs-202d8ea: testDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-validAttrsFor-d5cca1a: validAttrsFor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompileAndMatch\_Equality-8fffca1: TestCompileAndMatch\_Equality
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 63
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompileAndMatch\_ArrayIn-1c93a59: TestCompileAndMatch\_ArrayIn
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 87
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompileAndMatch\_NilAttribute-6d118bc: TestCompileAndMatch\_NilAttribute
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 111
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompileAndMatch\_NilCoalescing-1f25f20: TestCompileAndMatch\_NilCoalescing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 128
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestMatch\_MissingAttributeIsNonMatch-7421957: TestMatch\_MissingAttributeIsNonMatch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 170
x-reqmd.symbol-kind: function
trace: []
```

TestMatch_MissingAttributeIsNonMatch pins the documented absence rule for
expressions that do not guard it: a requirement lacking a referenced
attribute evaluates it to nil, and the expression simply does not match
instead of aborting the whole run. Both evaluation shapes are covered — a
nil reaching a comparison operator (`version > 3`) and a nil reaching a
field access (`meta.owner`).

### IMP-filter-TestMatch\_TypeErrorStaysFatal-9558cdf: TestMatch\_TypeErrorStaysFatal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 201
x-reqmd.symbol-kind: function
trace: []
```

TestMatch_TypeErrorStaysFatal keeps the narrow reading of absence narrow: an
expression whose two concrete operand types do not compare is a mistake in
the filter, not a missing attribute, so it still aborts the run. A non-bool
result keeps failing the same way.

### IMP-filter-TestCompileAndMatch\_NumericComparison-12893e9: TestCompileAndMatch\_NumericComparison
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 225
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompileAndMatch\_BuiltInIDAndTitle-d27bc68: TestCompileAndMatch\_BuiltInIDAndTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 249
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompileAndMatch\_BooleanComposition-3fe2287: TestCompileAndMatch\_BooleanComposition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 273
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompile\_SyntaxError-8019356: TestCompile\_SyntaxError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 297
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompile\_UnknownAttribute-407e2d1: TestCompile\_UnknownAttribute
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 305
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompile\_EmptyExpression-1ae7b0a: TestCompile\_EmptyExpression
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 313
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompile\_AllowsExprBuiltins-71f36c6: TestCompile\_AllowsExprBuiltins
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 320
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompile\_AllowsCrossSchemaAttribute-185a5b4: TestCompile\_AllowsCrossSchemaAttribute
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 336
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestFilterDocs-d2134a8: TestFilterDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 346
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestFilterDocs\_PreservesDocStructure-0485295: TestFilterDocs\_PreservesDocStructure
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 376
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestFilterDocs\_DoesNotMutateOriginal-6641d5c: TestFilterDocs\_DoesNotMutateOriginal
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 402
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestFilterDocs\_KeepsSectionsThatStillLeadSomewhere-295da3b: TestFilterDocs\_KeepsSectionsThatStillLeadSomewhere
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 421
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestFilterDocs\_DropsSectionThatLostAllChildren-5424ce1: TestFilterDocs\_DropsSectionThatLostAllChildren
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 462
x-reqmd.symbol-kind: function
trace: []
```

A section that had children but lost them all to the filter is context for
content that is gone: it is dropped even when it carries prose.

### IMP-filter-TestFilterDocs\_KeepsLeafSectionsAndPreamble-8746b1e: TestFilterDocs\_KeepsLeafSectionsAndPreamble
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 488
x-reqmd.symbol-kind: function
trace: []
```

A leaf section is content: it survives a filter even with no requirements in
sight. A rationale-only section counts as content too.

### IMP-filter-titles-4cf1316: titles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 518
x-reqmd.symbol-kind: function
trace: []
```

titles is a debug helper for prune assertions.

### IMP-filter-TestFilterDocs\_ReattachesChildrenOfPrunedReq-c822721: TestFilterDocs\_ReattachesChildrenOfPrunedReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 526
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestFilterDocsAndIDs\_MatchesSeparateCalls-5a8d517: TestFilterDocsAndIDs\_MatchesSeparateCalls
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 552
x-reqmd.symbol-kind: function
trace: []
```

FilterDocsAndIDs must return exactly what FilterDocs returns: the same
pruned tree (nested sections, a container that only partly matches, a pruned
requirement whose child survives) and the matching-ID set, from a single
evaluation pass.

### IMP-filter-TestExprAndRefs-3707609: TestExprAndRefs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 609
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestBuildValidAttrs-d411a09: TestBuildValidAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 630
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-undeclaredDocs-e3bdc27: undeclaredDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 650
x-reqmd.symbol-kind: function
trace: []
```

undeclaredDocs is testDocs plus a requirement carrying an attribute that
no schema declares (`owner`), the relaxed-filtering scenario.

### IMP-filter-TestBuildFoundAttrs-57b7a6b: TestBuildFoundAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 659
x-reqmd.symbol-kind: function
trace: []
```

### IMP-filter-TestCompileForDocs\_StrictRejectsUndeclared-ae86a23: TestCompileForDocs\_StrictRejectsUndeclared
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 671
x-reqmd.symbol-kind: function
trace: []
```

TestCompileForDocs_StrictRejectsUndeclared pins the default behavior: the
global typo check rejects attributes that no schema declares.

### IMP-filter-TestCompileForDocs\_RelaxedAllowsFoundAttr-6e25897: TestCompileForDocs\_RelaxedAllowsFoundAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 681
x-reqmd.symbol-kind: function
trace: []
```

TestCompileForDocs_RelaxedAllowsFoundAttr is the relaxed-filter contract:
an attribute present on a requirement becomes filterable even though no
schema.yaml declares it, and the deviation is reported as a warning.

### IMP-filter-TestCompileForDocs\_RelaxedWarnsOnTrulyUnknown-d916b6a: TestCompileForDocs\_RelaxedWarnsOnTrulyUnknown
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 708
x-reqmd.symbol-kind: function
trace: []
```

TestCompileForDocs_RelaxedWarnsOnTrulyUnknown verifies relaxed mode turns
a genuine typo into a warning instead of aborting the run.

### IMP-filter-TestCompileForDocs\_RelaxedDeclaredAttrNoWarning-256c7a0: TestCompileForDocs\_RelaxedDeclaredAttrNoWarning
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 729
x-reqmd.symbol-kind: function
trace: []
```

TestCompileForDocs_RelaxedDeclaredAttrNoWarning keeps relaxed mode quiet
for expressions that only use declared attributes.

### IMP-filter-TestCompileForDocs\_EmptyExpression-61baade: TestCompileForDocs\_EmptyExpression
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 740
x-reqmd.symbol-kind: function
trace: []
```

TestCompileForDocs_EmptyExpression asserts the no-filter fast path.

### IMP-filter-TestInSet-606e87e: TestInSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/filter/filter_test.go
x-reqmd.source-line: 749
x-reqmd.symbol-kind: function
trace: []
```

TestInSet pins the filter membership rule: a nil set means no filter is
active, so every ID passes.

