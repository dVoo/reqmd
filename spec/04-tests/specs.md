
# reqmd Test Specifications

## Build and quality gates

The gate every change has to pass before anything else is asserted.

### TST-FIX-001: Build and test gate
```reqmd
status: approved
verify: Test
test-type: build
disposition: implemented
trace:
  - SW-CLI-001
```
The project shall build cleanly with `go build ./... ./reqmd-code/... ./reqmd-import/...` and all tests shall pass with `go test ./... ./reqmd-code/... ./reqmd-import/...` after every change.

*Rationale:* A build-and-test gate in CI prevents regressions. Existing tests must be maintained and extended as features are added; the workspace module boundary means `./...` alone does not cover the nested modules.

## Unit tests

Tests pinned at one package or one format contract, where a failure names the broken rule.

### TST-UNT-001: Core package unit tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-PAR-001
  - SW-ERR-001
  - SW-SCH-001
  - SW-GRA-001
  - SW-SAF-002
  - SW-CHK-001
  - SW-BAS-001
```
Unit tests shall cover the parser, schema, and graph packages with inline fixtures (no external files): attr scanning and scalar typing, discovery error handling (an unreadable, non-regular or unparsable file becomes a reported `ParseError` instead of aborting the walk, and a symlinked document directory is discovered once), every graph check condition (broken, duplicate, duplicate document-id, doc-token-collision, unknown-upstream, undeclared-upstream, circular, id-prefix, disposition, coverage, version pin, suppression), graph construction as a pure in-memory operation with no I/O, schema compilation paths (built-in injection, reserved-name rejection, `additional-status-values` validation, strict `x-reqmd` validation including the `type` rename error for `level`, path-like-token rejection, the flat upstream list and its map-shape error, duplicate-token rejection and the disjoint document-id/type namespace check, the trace pattern's digit-tail requirement for an authored ID), schema composition (a relative `$ref` with `allOf`, a sibling reference inside the referenced file resolving against that file, fragment-only `$ref`s, an offline `$id` registry's exact and prefix lookups with duplicate-`$id` rejection naming both files, a prefix-mapped sibling path that `..` cannot walk above its declaring directory and that does not resolve when it leaves the indexed schema directory through a symlink, `x-reqmd` and built-in redefinition rejected inside a referenced file, a non-portable reference rejected in the leaf and in a nested target, `unevaluatedProperties: false` accepting base + local + built-in attributes while rejecting an unknown one, and dependency-hash cache invalidation after editing a referenced file), the property projection in full (a union stating a type or enum only when every branch does, including a union whose branch states no type at all, `if` never narrowing, a one-sided `then`/`else` contributing names only, a union's `items` stated only when every branch states one and never alongside `prefixItems` — with a check that the projection, applied as a schema of its own, never rejects a value the compiled schema accepts — `number` intersected with `integer` narrowing to `integer`, and the complete built-in tail order of `PropertyNames`), and the schema diff over two compiled projections (a property a composed base introduces or a constraint it changes is a delta, an identical projection is none), the body and rationale line diff over two requirement snapshots (a body-only and a rationale-only rewrite is a modification, a formatting-only change — CRLF, trailing whitespace, leading or trailing blank lines — is not, while an internal blank line and indentation survive as content, a single hunk at line 1 carries no header, two changes separated by more than the context gap each carry one, a gap at the merge boundary stays one hunk while one line more splits it, the rendered lines are capped with `omitted` counting the rest while `added`/`removed` stay whole, the LCS cell budget falls back to a whole-paragraph replacement on both sides of its boundary, and added or removed requirements carry no prose diff), the JSON shape of those diffs (`omitempty` on `omitted`, absent diffs for equal prose), and the text renderer's prose block (the `body:`/`rationale:` labels, per-marker colour, an empty line for a blank context line, the omission footer, a modified requirement without prose printing only its heading, an unchanged requirement printing nothing at all, and the unfiltered report staying byte-identical), the heading line on both parse paths (a fixture asserting each reported line against the physical file for an ATX heading, a nested heading and a setext heading; a chunked file larger than the chunk threshold asserting the chunked and serial line numbers agree; an empty heading reporting none; and a scanner-versus-block-parser parity fixture plus its fuzz target comparing the field), and the requirement diff's `source` and `line` (present for added, modified and removed requirements, read from the newer snapshot except for a removed one, and omitted rather than zero when the heading is unresolvable), and the parent-child edge pass (a parent edge is structure: it creates no cycle, no disjoint-attribute finding, and satisfies no coverage expectation), fuzzy did-you-mean suggestions over runes (case-insensitive exact candidate wins, edit-distance thresholds 2 and 3 for tokens of length >=10, document-id then sorted type scan order), token-only outbound upstream enforcement (same-document traces allowed, omitted/empty upstream strict, sections/synthetic/result nodes skipped, unresolved upstream tokens never suppress the check), and horizontal `format: item-ref` handling (scalar, array and nested object/literal-dotted-key segments; broken-ref ERROR naming the field; version-pin WARNING naming the field; exclusion from upstream enforcement, coverage, circular, disjoint and verdict rollup).

*Rationale:* Inline fixtures keep tests self-contained and fast. These packages constitute the core validation pipeline and require the highest confidence; each check has distinct branches exercised independently.

### TST-UNT-002: Frontmatter, rendering, and client interaction tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-PAR-001
  - SW-EXP-001
```
Unit tests SHALL verify frontmatter extraction into `Document.Meta` on both the serial and the chunked path, first-file-wins merging across files, and that the block never reaches a node body, goldmark body rendering for inline code, emoji, alerts, and fenced blocks, search-and-filter client logic (debounce, AND-combined filters, card hide/show, count update, child card visibility), HTML item-ref rendering (clickable forward links with pin/stale/broken state and reverse backlinks grouped by field) and the server-rendered outline: correct parent/child nesting, expand/collapse, and scroll-spy targets.

*Rationale:* These features have distinct logic paths requiring dedicated coverage. Frontmatter touches the parser AST pipeline; the outline and filter are client-side behaviours verified through rendered HTML.

### TST-UNT-003: Content-tree and item tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-PAR-002
  - SW-EXP-002
```
Unit tests shall cover the content tree: preamble prose captured as a headingless section node, requirement-less files fully preserved, a heading without a `reqmd` block remaining `KindSection` whether or not it has children, mid-file headings becoming nodes instead of body text, `ParentID` pointing at the nearest ancestor requirement (never a section), thematic breaks kept in bodies, a level-1 heading with a reqmd block rejected as a parse error, a second level-1 heading rejected as a parse error, deterministic multi-file merge order, the chunked parallel path retaining the file preamble, and per-file h1 promotion in a multi-file document: the leading h1 of every file after the first becomes a level-1 section node carrying its title with the following prose as its body and its `##` headings nested beneath it, the document title still comes from the first file only, a file without an h1 keeps its own first heading as the top of its subtree instead of being swallowed by the previous file's section, leading prose before a file's h1 stays that file's own headingless node, both h1 parse errors above stay unchanged under promotion, and the block parser and the single-pass scanner produce identical nodes for all of this. Tests shall also cover item-aware output: `ls`/`stats` Kind columns and counts (a titled `section` row for each later file's h1), CSV rows in document order for all node kinds, HTML folder sections and leaf-section blocks, the untitled preamble rendering in the document body at its `sec-preamble` anchor with no empty-label outline entry while its children stay listed, a later file's rendered level-1 section folder carrying its title, a child requirement heading rendering one level deeper than that section, `pageModel` entries carrying `kind`/`parentId`/`children`, and `--filter` applying the section prune rule (folders whose children were all pruned are dropped, leaf sections with prose survive, bare headings are dropped).

*Rationale:* The content tree is the parser's core contract — content must never be dropped and nesting must stay faithful to the source. Item-aware output crosses the parser, reporter, and exporter packages, so it needs dedicated end-to-end coverage.

### TST-EXP-001: NDJSON table export tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-EXP-003
```
Unit tests shall cover the four NDJSON tables: the requirements table containing requirement rows only (no section rows, no node-kind column, and each row carrying the document's document `type` token in a `type` column) with `section_path` built from ancestor section titles, `ordinal` in document order and unchanged under `--filter`, built-in promotion to top-level columns (`version` as a string), the `attrs` envelope for remaining attributes, the full fixed column set present on every row (empty strings, with collections, `pin` and `version` null when unset), trace rows carrying ref/target/pin/resolution state with the target free of any `document/` qualifier, results rows including evidence cases with the results table written but empty when no results are loaded, findings rows carrying level/code/direction, and byte-identical output across repeated exports of the same tree.

*Rationale:* Warehouse consumers depend on a stable column set and on deterministic output; both are properties of the writer alone, so they are pinned at the writer level rather than through a warehouse round-trip.

### TST-INI-001: Scaffolding preset tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-INI-001
```
Unit tests shall cover `init`: every built-in preset passing its own check (including under `--id-prefix` and `--strict`), the results preset defaulting to `verify-results` type and `VR` prefix with an example that carries no trace ref, a hostile `--id-prefix` (whitespace or `:`) rejected before anything is written, interpolated schema values YAML-quoted against a directory or prefix that would break the document, a custom preset directory rendering only its `.tmpl` files and copying plain files verbatim, the example chosen by rank (`example.md` ahead of a `README.md`), a preset whose example yields no requirement failing instead of writing an empty document, a built-in preset name beating a same-named directory in the working directory, a failed template writing nothing, and the run aborting on an existing document unless `--force` is given.

*Rationale:* The scaffold is the first thing a new user runs and the templates are user-facing text, so a broken template or a wrong default is immediately visible; the custom-preset path shares the same renderer and must be exercised alongside the built-ins.

### TST-SKL-001: Agent skill installation tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-SKL-001
```
Unit tests shall cover `skill install`: the embedded set being non-empty with every `SKILL.md` carrying YAML frontmatter whose `name` matches its folder and whose `description` is present, the root table for every target in project scope and under `--global` (including `copilot`, whose global root is `~/.copilot/skills` while its project root is `.github/skills`, and `gemini`), `all` expanding to the five roots and a duplicate target collapsing to one, `--dir` resolving alone and being rejected alongside an explicit `--target` or `--global`, an unknown target erroring with the accepted values, `--dir` writing an install that reports `installed`, then `unchanged` (with the second run writing nothing), then `updated` for a hand-edited file whose content is restored, and a symlink at a target `SKILL.md` being refused with the link target left byte-identical. The home directory shall be resolved from a temporary `HOME` so no test touches the developer's real configuration, and the command shall reject a positional argument.

*Rationale:* The command's contract is the root table plus the three-way write outcome, and both are cheap to pin at the unit level because the flag surface is the whole behaviour. The symlink case is the one failure that could damage a file the user did not name, so it is tested rather than assumed.

### TST-REP-001: Version-pin repin tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-REPIN-001
```
Unit tests shall cover version-pin delta computation and application: outdated refs proposed and rewritten in place over a composed schema that compiles through the `$id` registry (so the composition path is exercised, not only the broken-schema failure), predated refs reported but never rewritten and excluded from the prompt and `applied` counts, `--promote-unpinned` adding unpinned refs only against a versioned upstream, whole-ref matching so a promote cannot rewrite the bare ID inside an already-pinned sibling, a requirement suppressed with `reqmd-suppress: [version-pin]` skipped, a quoted trace item and a `reqmd` fence left open at end of file both rewritten, a `disposition-reason` or custom attribute that mentions the same ref left byte-identical, JSON delta shape and counts, and rewrite scope limited to ` ```reqmd ` blocks so surrounding prose is preserved byte-for-byte. They shall also cover item-ref repin: top-level scalar and array `format: item-ref` pins rewritten with the same matching/suppression/predated rules, while nested-object item-ref fields are deferred.

*Rationale:* `repin` writes to source files, so a matching bug silently corrupts spec content. The whole-ref and reqmd-block-scope guarantees are the safety properties that must be regression-tested.

### TST-FIL-001: Filter package tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-FIL-001
  - SW-FIL-002
  - SW-SPC-001
```
Unit tests shall cover the `internal/filter` package: expression compilation (including rejection of undeclared attributes), matching against requirement attribute maps plus `id`/`title`, per-document nil handling (a missing attribute excludes the requirement instead of erroring), a higher-order list builtin (`any`/`all`/`count`) over an absent or nil attribute yielding a non-match while a present operand of the wrong type stays fatal, `CompileForDocs`/`InSet`, filter-aware coverage (a filtered-out inbound cannot satisfy a filtered-in requirement), and the `--relaxed-filter` path (`BuildFoundAttrs`, `CompileRelaxed` warnings).

Tests shall also cover the shared load path: the unfiltered tree, the pruned export set and the matched-ID set all come from one parse, no filter leaves the view empty and the export set equal to the tree, the compile-error wording is the loader's, and every command that reads a tree agrees with `check` about which declaration of a duplicated ID the filtered view keeps.

*Rationale:* The filter engine is the gate for scoping `check`, exports, and diffs. Compile-time typo rejection, nil exclusion, filter-aware coverage and the shared view are load-bearing: a per-command copy of the view is what previously let the commands disagree.

### TST-DIS-001: Disjoint-attribute check tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-DIS-001
  - SW-SUP-001
```
Unit tests shall cover the `disjoint-attribute` graph check: zero intersection produces an ERROR, overlapping values pass, empty/absent attribute is exempt, enablement via `--disjoint-check` and `x-reqmd.disjoint-check`, and suppression via `reqmd-suppress`.

*Rationale:* The check gates cross-cutting attribute consistency (variants, safety levels) that other trace checks do not; both the intersection logic and the exemption/suppression paths need coverage.

### TST-STS-001: Status lifecycle tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-STS-001
```
Unit tests shall cover the status lifecycle: missing status defaults to approved, draft requirements do not satisfy coverage, `x-reqmd.additional-status-values` validation (lowercase-only, reserved collision, duplicates), `x-reqmd.ignore-status` making all requirements coverage providers, and the draft-downstreams-ignored coverage message.

*Rationale:* The lifecycle is enforced across schema, graph, and exporter; the coverage-provider gate changes validation outcomes and must be regression-tested.

### TST-LEV-001: Level-typed coverage tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-LEV-001
```
Unit tests shall cover document-type and document-id `requires-trace-from` resolution: a type token expands to every document declaring it, coverage is satisfied by any approved inbound from those documents, document-id tokens resolve exactly, multiple tokens are ANDed while documents sharing a type are ORed, unknown tokens produce an `unknown-coverage-source` WARNING with a fuzzy did-you-mean hint, and a document-id colliding with a declared type produces `doc-token-collision`.

Unit tests shall also cover the `x-reqmd.requires-trace-from` document default (SYS-FMT-003): a requirement that does not declare the attribute inherits the document default and is checked against it; a requirement that declares its own attribute overrides the default; `requires-trace-from: []` opts a requirement out even under a non-empty default; an empty document default opts every requirement in the document out; and a document without a default leaves its requirements on the generic boundary-inference fallback.

*Rationale:* Type/document-id resolution changes coverage semantics for multi-document layers; the expansion, inheritance, and fallback paths must be verified independently.

### TST-VER-001: Verify package tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-VER-001
  - SW-VER-002
  - SW-VER-003
```
Unit tests shall cover the `internal/verify` package: CTRF JSON parsing (status→outcome mapping, flaky→inconclusive, uninstrumented tests skipped silently, `x-reqmd` that binds nothing warning as `unbound-result`, `~N` pin preservation, malformed JSON, non-CTRF shape handling, and a fractional `start`/`stop` truncated instead of failing the whole run), multi-file latest-wins merge by timestamp with the fail-wins tie-break at an identical `stop` in either `tests[]` order, manual-results loading via `parser.Discover`, non-CTRF JSON skip, and pseudo-requirement synthesis (ID, trace with pin, outcome attr, synthetic document flag). The registry wiring shall be pinned too: a manual-results `schema.yaml` composing a vendored base by `$id` resolves through the invocation's registry, and a schema directory in the results walk is not loaded as a results document.

*Rationale:* The verify package is the entry point for the V&V results feature. Each parsing path (CTRF, manual, auto-detection) has distinct logic that must be exercised independently; the merge semantics (latest-wins, pin stripping) are load-bearing for correctness.

### TST-VER-002: Outcome-gated graph checks tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-VER-004
```
Unit tests shall cover the `missing-verdict` and `failing-verdict` graph checks: no-op when no result nodes are present, missing-verdict fires for approved measures without results, missing-verdict skips draft measures, failing-verdict fires for a fail outcome at ERROR, failing-verdict does not fire for pass, and version-pin fires on stale result pins.

Unit tests shall also cover case-keyed binding and evidence roll-up: `extra.x-reqmd.case`/`verifies`/`description` parsing and silent skip of uninstrumented tests, latest-wins per (measure, case) by `stop`, synthesized `TC:<case>` nodes with `trace` edges and description bodies, cased `RESULT:` identities, roll-up over authored and synthesized downstream test cases (mixed evidence with one failing case fails the requirement), draft downstream cases reported as ignored by missing-verdict, filter-aware evidence, deferred/rejected measure exemption, `unbound-result` warnings and their `--ignore unbound-result` suppression, and the INFO `verdict` line plus the JSON/text results section.

*Rationale:* The outcome-gated checks are the core of the V-model right-side closure. Each check has status-gated and outcome-gated branches that must be independently verified to prevent false positives and false negatives. Case-keyed binding and roll-up change the merge, synthesis, and check semantics together, so they need dedicated coverage.

### TST-IMP-001: reqmd-code extraction tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-IMP-001
  - SW-IMP-002
  - SW-IMP-003
```
Unit tests shall cover the `reqmd-code` pipeline: language plugin parse/classification for C, C++, Go, Python, and Rust (kinds, method receivers, doc binding, top-level-only scope rules), trace extraction (explicit `reqmd:trace` markers and opt-in heuristic IDs), and the emitted exchange bundle (per-package documents with distinct id-prefixes, explicit distinct document-ids distinct from the shared imported-requirements type, repeatable `--upstream` tokens applied to packages but never the root, automatic `imported-requirements` upstream on packages with cross-package links, one file section per source file, key-identified requirements, methods nested under their type, doc comments rendered as child sections rather than requirement bodies, provenance attrs, deterministic output across runs, and duplicate-symbol dedup). Tests shall also cover doc binding across comment styles (Go marker spacing and CRLF, Python decorators and docstrings, Rust outer attributes with `#[test]` detection), `lang.IsTestFile`, trace classification (requirement IDs, symbol references, malformed targets, `none`), exact symbol resolution tiers and build-tag non-ambiguity, hard errors that write nothing, and `--link-tests` conventions (CamelCase boundaries, unexported Go folding, snake case, method keys plus the bare method-name fallback, non-fatal ambiguity, explicit/`none` override, and target-pool exclusions). Tests shall also cover methods whose type is declared in another file (emitted at their own file level, not dropped) and Markdown escaping of generated headings (`__init__` must survive as a literal ID). The bundle shall be decoded and rendered back through the shared exchange package so the producer/renderer contract is exercised end to end.

*Rationale:* reqmd-code closes the code side of the V-model; each language plugin has a distinct tree-sitter query and mapping that must be pinned, and the bundle's determinism is what makes re-running the extractor a safe no-op in CI.

### TST-IMP-002: Exchange format and renderer tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-IMP-004
  - SW-IMP-005
  - SW-IMP-006
  - SW-IMP-008
```
Tests shall enforce the format's invariants rather than any particular rendering. Every rejection rule stated in the exchange format document shall have a test that fails when the rule is removed, and every rejection shall be reported through one batched error naming the item path, in an order that does not change between runs. Every rendered requirement ID shall be checked against the heading grammar, so an `id-prefix` that would produce `PKG: sym` is rejected instead of silently yielding an ID of `PKG`. The renderer must also reject an invalid, path-like or duplicate `x-reqmd` token in `type`, `document-id`, `upstream` or `requires-trace-from`, and a declared `document-id` equal to a declared document type. Every valid bundle in the shared fixture corpus shall render without error, shall satisfy the published JSON Schema, and shall produce a tree `reqmd check` accepts — the corpus is a producer's starting point, so a fixture that only satisfies the schema would teach the wrong contract, and a freshly rendered bundle shall produce no `undeclared-upstream` finding from the root document. The exchange `x-reqmd` schema shall use `type` and a flat `upstream` string array, and the trace-ref grammar the renderer enforces shall be pinned equal to the core's built-in `trace` pattern, because it exists in both modules and nothing else links them. Rendering shall be asserted structurally — the heading outline (level, heading text, parsed reqmd block) and the item tree — never as matched substrings of generated Markdown, so formatting changes do not break a test that is about structure. Idempotency, quoting round-trip through a YAML parser, and the guarantee that hand-authored files are never rewritten shall be pinned.

*Rationale:* The renderer is the correctness boundary for every importer, including the ones not written in this repository. Pinning the rules instead of their wording means a new rule adds a test without rewriting the specification, and asserting structure instead of text means a formatting change cannot mask a nesting bug.

### TST-IMP-003: Python exchange helper tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-IMP-007
```
Tests shall pin the Python helper's contract with the format rather than its internals: a generated bundle shall satisfy the published JSON Schema when a JSON-Schema implementation is available (the neutrality proof — a producer can be written without any Go code), section and requirement items shall be distinguishable by kind alone, nesting shall be reachable through a parent key so a flat source table stays a flat loop, and empty values shall be omitted so the wire form matches the Go producer's.

*Rationale:* The helper mirrors a versioned contract; a drift would surface as a rejected bundle downstream rather than at the producer, so the mapping is pinned by test — but pinned against the published schema, which is the artefact a third party actually implements.

### TST-WSP-001: Resident workspace and linear rebuild tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-WSP-001
  - SW-WSP-002
  - SW-GRA-002
```
Tests shall prove the incremental session cannot report something a cold run would not: for every kind of edit (attribute change, broken reference, added requirement, schema violation, extra file in a document, changed document schema, deleted document, changed verification results) the resident report after applying the change set must be byte-identical to a freshly opened session's report over the same tree. They shall also prove the shortcuts are real — a content-identical touch reports no work, editing one file of a multi-file document leaves the other files' facts untouched, `--results` changes re-synthesize verdicts — and that a session keeps only the per-file facts `check` streams while a caller that asks for the parsed content tree still gets it. Editing a composed base schema outside the document directory shall invalidate the compilation that loaded it, refresh the property projection and re-check, and the session's watch roots shall include every schema registry directory and the directory of every loaded dependency — even one inside `.reqmd` or outside the inspected root — because the event-driven watcher works per directory. A cycle that cannot be applied shall be proven not to publish anything: with a `--filter` that compiles permissively only because a schema is broken, repairing that schema mid-session must fail the cycle with the strict unknown-attribute error, leave the report byte-identical to the last successful cycle, refuse a following `.md`-only edit rather than evaluating the tree unfiltered, and then converge — once a schema declares the attribute — on the report and requirement count of a cold run over the same tree, including a document directory the failed cycle discovered but never loaded. The filter's declared-attribute picture moves with a document's *own* `schema.yaml` too, not only with a vendored base: an incremental cycle that names one must re-validate the compiled `--filter` and fail with the compile error when the edit removes the declaration the filter names (or repairs a broken schema so the filter is no longer relaxed), keeping the last good report and converging on the cold report and exit code once the declaration is back. A cycle that fails for a reason other than the filter — an unreadable results file, say — must also leave the next cycle re-reading the whole tree rather than patching a half-applied one, so a document directory the failed batch named is reported as a cold run reports it.

The rebuild shall be verified differentially: a randomized suite applies 200 edits (status, version, added/dropped/broken trace references, pin changes, disposition, suppression, renames) to a multi-document fixture with version pins, coverage expectations, drafts and parent-child edges, and asserts after every edit that the resident findings equal a freshly opened session's over the same tree, alternating a changed-path batch with a forced full rescan so neither variant may change a finding. The fixture shall produce findings, and across the run at least four distinct finding codes, so the comparison cannot pass vacuously.

The watcher shall report the path of a file written by an atomic save (write a temporary file, rename it over the target) within the test's deadline.

### TST-SEA-001: Cross-document search tests
```reqmd
status: approved
verify: Test
test-type: unit
disposition: implemented
trace:
  - SW-SEA-001
```
Tests shall cover the search package's projection: a section, a synthetic `RESULT:`/`TC:` node and a requirement carrying `x-reqmd.imported: true` are excluded in both modes; a nested attribute object and an array of objects project to the same dot-joined path with array indices dropped; the tag rule keeps booleans and short single-line non-URL strings and leaves prose, URLs and numbers in the attribute text only; the projection is deterministic across map iteration order, sorts and deduplicates tags, caps the body and rationale, and collapse-strips Markdown — a fenced `mermaid` block contributes no keyword while link text survives and the URL does not. They shall cover ranking and query semantics: the text index sums per-term scores, so a multi-word query ranks a record matching any one of its terms, while the export client applies AND across terms, an exact ID outranks a title match, a query that prefixes an ID outranks a body match, a title match outranks a document-title match and a document title never outranks an attribute-text match at equal term frequency, a last-token prefix expansion scores below a full term match, every filter (document, type, status, verdict and repeated `attribute=value`) narrows the result set, facets count the four dimensions (document, type, status, verdict) over the matched set, item-ref attribute values remain searchable, and a snippet is plain text bounded around the match. The limit defaults to 20 and clamps at 50, and an empty query returns no hits but facets over the filtered set. `CompactScript` shall be byte-identical across runs and across a shuffled input record order, and shall carry no body, rationale or attribute text.

The semantic engine shall be exercised through a fake `Embedder`, with no model download and no environment mutation: a quantised cosine error stays below 0.02, both a 128- and a 256-dimension embedder work, an edit to one record of fifty re-encodes exactly one record, a record repeating another's key is dropped rather than indexed twice, an imported proxy is never embedded, an all-out-of-vocabulary record is stored as a zero vector that never matches while the engine still reports `ready`, and a wrong-width vector or an `Encode` error degrades the engine. The requirement-count, memory-limit and cancel hatches shall each publish their documented status while `Hybrid` keeps answering from the text index, the requirement-count hatch shall be refused before any model is loaded, so an oversized tree downloads nothing, and the memory hatch's arithmetic shall count the documented per-record overhead on top of the int8 vector, so a tree the int8 bytes alone would fit is still refused. Fusion shall be pinned to its constants and its counting rule: a vector neighbour at cosine 0.24 is dropped while 0.26 is a candidate, one list position is worth `1/(60+rank)`, the returned hits are clamped to the requested limit (default 20, maximum 50) after fusion, the filters still apply to both sides, an exact ID is pinned to rank 1, and `total` with the facet counts covers the full text match plus every record only the vectors found — not the capped candidate slice — falling back to the fused candidates alone only when the text path matched nothing. `Close` followed by a second `Close` is safe, and a build whose context is cancelled once a batch has been encoded keeps the previous snapshot rather than publishing the superseded one.

Integration tests shall pin the two consumers: `serve`'s `/api/search` returns the JSON envelope with `Cache-Control: no-store`, applies filters and reports facets, links a hit in a paginated document with its `?page=N`, excludes imported proxies, rebuilds the index after an edit, and serves concurrent requests while the index is replaced; and `export html` writes `search-index.js` beside `index.html` with a page-relative reference from every page (flat `-o` and nested no-`-o` layouts alike), byte-identical across two runs, and never emits or references the file in `serve` mode. A browser-driven test shall open a two-document export over `file://`, find a requirement by title and by a nested attribute tag across documents, and report no console errors.

*Rationale:* The package's whole value is that both consumers answer the same query the same way, so the projection, ranking and fusion rules each get a test that names the broken rule, and the export file's byte-determinism is what makes a searchable export diffable in CI.

## Integration and browser tests

Tests that cross package and module boundaries, or drive the produced artefacts.

### TST-INT-001: End-to-end integration tests
```reqmd
status: approved
verify: Test
test-type: integration
disposition: implemented
trace:
  - SW-EXP-001
  - SW-LEV-001
  - SW-VER-004
```
Integration tests shall run the full pipeline end-to-end: parse a multi-level requirement tree (including sub-requirements and items), validate all attributes, build the graph (including the parent-child pass), run the complete graph check catalog, and produce correct CSV/HTML output with hierarchical display. The repository's own `spec/` tree shall be the primary fixture: it must validate with zero invalid requirements and must exercise document-type/document-id coverage, document-level coverage defaults, verification results, and imported proxy documents.

That fixture shall be read as a V-model rather than as a pile of directories: every document declares its upstream targets as `document-id` or `type` tokens in `x-reqmd.upstream` (`00-aspice` and `01-stakeholder` are boundaries, and `02-system` draws on both `01-stakeholder` and `01a-aspice-stakeholder`), work descends to `04-tests`, and the test specifications at the bottom carry verification back up: `TST-*` requirements trace to the `SW-*` requirements above them (and the integration test traces to `SYS-*`), while `--results` binds `RESULT:` and `TC:` verdicts to the `TST-*` measures.

```mermaid
flowchart TD
    A["00-aspice: external base practices"]
    B["01-stakeholder: goals, top boundary"]
    C["01a-aspice-stakeholder: ASP-SR layer"]
    D["02-system: SYS features"]
    E["03-software: SW components and imported proxies"]
    F["04-tests: TST verification measures"]
    A -->|"feeds"| C
    B -->|"feeds"| D
    C -->|"feeds"| D
    D -->|"feeds"| E
    E -->|"feeds"| F
    F -.->|"TST-* trace SW-*"| E
    F -.->|"TST-INT-002 traces SYS-*"| D
    V["--results: RESULT: and TC: nodes"] -.->|"verdicts"| F
```

*Rationale:* Integration tests catch cross-package contract violations that unit tests miss. Using the project's own specification as the fixture keeps that specification executable and current.

### TST-INT-002: Import pipeline end-to-end
```reqmd
status: approved
verify: Test
test-type: integration
disposition: implemented
trace:
  - SYS-IMP-002
  - SYS-IMP-003
  - SYS-CON-001
  - SYS-CON-002
```
An end-to-end test shall exercise the pipeline across module boundaries, because every stage is otherwise tested only against hand-built fixtures. It shall take a real exchange bundle, render it, discover the rendered tree, validate it, and export it, then assert the outcome structurally: a section in the bundle is a section node in the parsed tree, the requirements beneath it are identified and validate with zero invalid, the requirements table carries requirement rows only with `section_path` naming their ancestor section and `ordinal` in document order, internal links and external refs both arrive as trace references, and CSV keeps the section row. A second integration test shall parse a real document with nested sections, prose and a leaf section, then assert both the unfiltered export and a filtered export: a folder that still leads to a matching requirement keeps its place, a folder whose requirements were all pruned is dropped, and a leaf section carrying prose survives. When a Python interpreter is available the documented CSV producer flow shall be exercised as well — CSV to bundle to rendered tree to a clean validation — and skipped with an explicit reason when it is not.

*Rationale:* The pieces are individually tested but the seams are not, and the defects found while writing these tests were seam defects — a phantom content node in every generated file, and a wrong expectation about what filtering keeps — which unit tests with hand-built fixtures cannot see.

### TST-HTM-001: HTML export, project home, and browser tests
```reqmd
status: approved
verify: Test
test-type: integration
disposition: implemented
trace:
  - SW-EXP-001
  - SW-SEC-001
  - SW-EXP-004
  - SW-EXP-005
  - SW-EXP-006
```
Tests shall cover the HTML export: server-rendered Document view with requirement cards, nested child cards, container sections and info blocks; attribute grid including undeclared attributes and array/nested values (an object rendered as a literal-key definition list, an array of objects as a table over the sorted union of item keys with an em dash for an absent cell, mixed and nested arrays as a list, a block-valued attribute row spanning the grid, folding past eight items or three levels of nesting, the depth cap's escaped JSON fallback, and escaping that never renders a value as a second round of entities); the toolbar offering filter menus for scalar and scalar-list attributes only, with a structured or mixed attribute excluded entirely and named in one line; coverage, verdict, and link-state chips including `no verdict` as a first-class outcome; escaped requirement text, attribute values, and embedded `pageModel` JSON; the project home page (catalog, health, actionable queues); and the analytical views. Tests shall also cover diagram rendering: a `mermaid` fence surviving the parser with its delimiters, the page emitting a `mermaid` container plus the pinned runtime script when it contains a diagram, and a page without one making no external request at all. A browser-driven smoke suite shall verify deep links, URL filter round-tripping (including explicitly empty filters), outline selection and resizing, palette navigation, matrix bounds, mobile outline behaviour, section folders folding their contents, a filtered-out parent keeping its visible children, popover dismissal, expanded table rows opening their detail block, and structured attributes rendering without escaped markup or a sticky header leaking into a nested table while staying searchable through nested keys and leaf values and summarized in a Table cell instead of `[object Object]`.

*Rationale:* The HTML export is the primary review surface, and most of its behaviour only exists after the embedded client script runs. Splitting DOM-level assertions from browser assertions keeps the fast suite meaningful while still pinning the interactive contract.

### TST-CLI-001: Command wiring and exit codes
```reqmd
status: approved
verify: Test
test-type: integration
disposition: implemented
trace:
  - SW-CLI-001
  - SW-SAF-001
  - SW-BAS-001
```
Tests shall cover command wiring through cobra: `check`, `ls`, `stats`, `export csv|html|json`, `serve`, and `baseline diff` flag parsing; filter compile errors surfacing as command failures; `--relaxed-filter` warnings; `--disjoint-check` from both flag and schema; the repeatable `--ignore <code>` flag dropping every finding that carries the named code (`--ignore version-pin`, `--ignore unbound-result`) while an unmatched code stays a no-op; and exit codes 0/1/2 for valid, invalid, and unparsable trees, where every tree-reading command still prints its normal output before exiting 2, `check --json` emits one object with `parse_errors` and `exit_code: 2`, and the resident session survives a broken file — driven end to end through the resident loop, a `--filter` that stops compiling mid-session must reach the NDJSON output as an error event with `exit_code: 1`, leave the session alive, and converge on the applied cycle once the declaration is restored. They shall cover the schema-directory surface too: a composed document's inherited attributes reaching `check`, `ls`, `stats`, both exporters and `baseline diff` alike, a `$ref` that does not resolve exiting 2 in `check` and in every other command, a `--schema-dir` directory never treated as a document directory, the same directory supplied by flag and by `REQMD_SCHEMA_DIR` (one entry, not a duplicate-`$id` error), a relative root (`.` with `--schema-dir ./vendored`) excluding the schema directory and resolving the composed schema exactly as an absolute one does, and the repeatable flag merged with that OS path list (an explicit directory winning over an unresolvable base, and empty segments ignored). `watch` and `serve` shall be driven through the CLI to show they hand the invocation's schema directories to the resident workspace, and a `--schema-dir` that does not exist shall exit 1 with the directory named, on `check` and on `ls` alike, because a command that cannot run is not a verdict on the requirements. They shall also drive `baseline diff` against real refs: requirements added, removed, and modified with attribute-level deltas, a changed section path reported as a `parent` delta, a changed title keyed `title`, an array-element change keyed by path, schema property deltas from the compiled projection (`type`, `enum`, `required`, `items`), a `--schema-dir` missing from the working tree and from both snapshots exiting 1 while one an older tag predates is skipped, `<root>` as a repository subdirectory whose in-repo `--schema-dir` is read from each snapshot (both when the working-tree copy is uncommitted and broken and when the directory is absent from the working tree but present at the tags), and `--filter` compiled once over both snapshots (a `--relaxed-filter` warning printed once).

*Rationale:* Flag wiring is the glue between the CLI surface and the packages; a dropped flag silently disables a check in CI, which no package-level test would catch.

### TST-SRV-001: Serve with results integration tests
```reqmd
status: approved
verify: Test
test-type: integration
disposition: implemented
trace:
  - SW-SRV-001
  - SW-VER-003
  - SW-VER-004
```
Integration tests shall verify that `serve --results <path>` loads verification results, renders verdict badges in the HTML output, watches result file paths for changes (both fsnotify and polling fallback), and triggers a rebuild when result files change. Tests shall confirm that CTRF JSON changes update verdict badges from pass to fail and that the `failing-verdict` check fires on rebuild.

*Rationale:* The `serve --results` feature combines the live-reload watcher with the verify pipeline. Both the fsnotify and polling watcher paths must be exercised to ensure result-file changes trigger rebuilds in both modes, and the verdict badge must be verified in the rendered HTML, not only in the graph checks.
