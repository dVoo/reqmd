
# reqmd Software Components

## Parsing and content model

Discovery, AST parsing, the content tree, and the error handling that wraps them.

### SW-PAR-001: Goldmark-based markdown parser
```reqmd
status: approved
package: parser
priority: Critical
trace:
  - SYS-FMT-001
  - SYS-FMT-004
```
The parser package shall use goldmark to walk the Markdown AST, extracting requirement IDs from headings and YAML attributes from fenced ` ```reqmd ``` ` blocks. The package shall also extract YAML frontmatter from `.md` files, with first-file-wins merge semantics across files in the same document directory, and parse files in parallel via a worker pool sized to `runtime.NumCPU()` with deterministic (file-order) result merging. Heading structure, parent chains, and content capture are defined in SW-PAR-002.

When the caller does not need prose (`DropBodies`, which `watch`, `repin`, `export json`, `ls` and `stats` use, and which `check` uses indirectly by streaming each file into per-file requirement facts rather than into a content tree), the parser shall extract the content tree with a single-pass byte scanner, and fall back to a block-only goldmark parse for any construct the scanner does not reproduce exactly. That block-only parse keeps the same CommonMark block parsers and the same structural extensions, but no inline parsers and no link-reference paragraph transformer; a heading's text shall then be read from its raw source segments, and inline-parsed individually only when it contains a character that inline parsing would consume (`\`, `*`, `_`, backtick, `[`, `<`, `&`). Both paths shall produce titles, sections, attributes and order identical to a full parse. Node prose and rationale may be released, except that a caller that lists every node (`ls`, `stats`) shall still receive the level-0 headingless prose node.

*Rationale:* goldmark provides a battle-tested CommonMark AST. Deterministic merge ordering keeps output stable regardless of goroutine scheduling. Content-tree semantics live in SW-PAR-002.

### SW-PAR-002: Content-tree parsing
```reqmd
status: approved
package: parser
priority: High
requires-trace-from: [test-specs]
trace:
  - SYS-CON-001
```
The parser package shall emit a flat node stream per `.md` file — one `model.Node` per heading (kind requirement or section) except the first file's level-1 document title, which is captured as the document title and excluded from the stream — with prose, rationales, code blocks, and thematic breaks attached to the open node's body — and assemble each file's stream independently into a content tree with `assembleTree`: parent = nearest preceding heading with a shallower level; `ParentID` set for requirements to the nearest ancestor requirement; every non-requirement heading keeps `KindSection` regardless of whether it has children, so folder-ness stays derived from `Children`. In every file after the first, the leading level-1 heading shall be promoted to a level-1 section node carrying its heading text, with the prose after it as that node's body and the file's `##` headings nesting beneath it. Each file shall still be assembled on its own before any merging, so a file without a level-1 heading keeps its own first heading as the top of its subtree and is never swallowed by the previous file's section, and prose that precedes a file's level-1 heading stays that file's own headingless node instead of joining the preceding file's content. Requirement headings shall be level 2 or higher; a level-1 heading with a `reqmd` block shall be rejected as a parse error, and a level-1 heading that is not the first heading in its file shall be rejected too, so a title can never be silently discarded. Frontmatter is not used as a title fallback: the h1 is the only title source. Multi-file documents shall merge per-file trees in `mdFiles` (sorted) order so output ordering is deterministic regardless of parse parallelism, take the document title from the first file's h1 heading only (a later file's h1 is a section, never the document title), and the parallel chunked path shall include the file preamble in chunk 0 so leading prose and headings are never dropped. The block parser and the single-pass scanner shall produce identical nodes for this per-file h1 promotion, including the node's level, kind, title and body placement.

*Rationale:* The chunked parse path previously split files at root-requirement boundaries, silently discarding the preamble. Assembly after concatenating chunk node streams (instead of per-chunk) preserves nesting across chunk boundaries (e.g. a section in chunk 0 holding a requirement in chunk 1) while keeping parse parallelism.

### SW-ERR-001: Parser discovery error handling
```reqmd
status: approved
package: parser
priority: High
trace:
  - SYS-FMT-001
```
The parser package shall surface discovery errors (unreadable directories, malformed schema.yaml, unparseable .md) as `ParseError` entries in the report rather than aborting the run, so that a single bad file does not mask the rest of the tree. `Discover` walks the tree, locates every directory containing a `schema.yaml` — skipping `.reqmd` and the invocation registry's schema directories, whose `schema.yaml` is a shared definition — compiles each document's schema, and parses all `.md` files in that directory in parallel; per-file failures and a schema that does not compile are collected and reported with file context, and the tree-reading commands exit 2 for them.

The walk itself (`WalkDirs`) shall follow a symlinked directory — including one pointing outside the root — and shall keep a set of resolved paths so a symlink cycle is walked once and then skipped, instead of being silently dropped or followed forever. An entry that is not a regular file (a FIFO, a device) shall be reported as a read error naming the path rather than opened, because opening it would block the run. The schema `$id` base URI shall be built with the directory path escaped, so a directory name containing `#`, `%`, `?` or a newline cannot truncate it.

Because `ParseError` is a report row and not an abort, every tree-reading command (`check`, `ls`, `stats`, `export csv|html|json`, `repin`) prints its normal output and exits 2, `check --json` always emits exactly one object carrying `parse_errors` and `exit_code: 2`, and the resident session (`watch`, and `serve` on the same session) survives a broken file at startup: it reports the failure and keeps running, and a session that has started never exits non-zero — one that cannot start at all (an unusable `--schema-dir`, an unreadable root, a `--filter` that does not compile against the schemas on disk) exits 1 like any other command that cannot run.

*Rationale:* Partial-failure reporting lets CI surface every problem in one run instead of failing fast on the first error and hiding subsequent issues. Parallel parsing keeps large trees fast; error collection preserves the worker-pool's throughput benefit. A command that aborts on the first unreadable file also cannot report the rest of the tree, so the collection is what makes the parse-error row and its exit code useful.

## Schema and validation

Compiling the JSON Schema, enforcing the status lifecycle, and the suppression list.

### SW-SCH-001: JSON Schema compilation
```reqmd
status: approved
package: schema
priority: Critical
trace:
  - SYS-FMT-002
  - SYS-FMT-003
  - SYS-TRC-001
```
The schema package shall compile `schema.yaml` via `github.com/santhosh-tekuri/jsonschema/v6` with Draft 2020-12 as the only accepted dialect and format assertions enabled, so `format: date`, `uri` or `date-time` is enforced rather than inert. An absent or empty `$schema` shall be written out as Draft 2020-12, and any other dialect — draft-07, 2019-09 — shall be a schema error (exit 2), never a compiler default; a property subschema shall be checked for the same dialect before the fast path claims it. Normalization shall hand both the compiler and the validator only JSON values: a YAML mapping with non-string keys becomes `map[string]any`, a named slice becomes `[]any`, a bare YAML timestamp becomes the same RFC 3339 string the parser gives the same literal in a `reqmd` block, and a non-finite number (`.nan`, `.inf`) is a clear error instead of a validator panic. The package shall inject the six built-in attribute definitions — `trace`, `disposition`, `disposition-reason`, `requires-trace-from`, `version`, and `status`, in that display order — before validation, extend the `status` enum from `x-reqmd.additional-status-values` when the document declares it, and provide property introspection over the *compiled* schema AST rather than the raw map, because only the compiled tree has followed a `$ref`: an object-level walk with a visited set keyed by (schema, required-context) collects every property name and every required name through `$ref`, `allOf` and the optional branches, so a schema first reached through an optional branch is still walked as required when `allOf`/`$ref` reaches it and a cyclic reference terminates; `not`, `patternProperties`, `$dynamicRef`, `dependentSchemas`/`dependentRequired`, `unevaluatedProperties` and `propertyNames` are not followed: they contribute neither a name nor a constraint, and `--relaxed-filter` is the escape hatch for an attribute one of them declares. The projection shall record each property's types (`Type.ToStrings()`), its enum (from `enum` plus `const` as a one-value enum), its title, description and default (the outer declaration winning when set), the metadata of an array's `items`, whether it is required, and whether it is a built-in, in a deterministic order: the leaf schema file's authored key order (read from the `yaml.Node`, since a decoded map has lost it), then the composed-only names alphabetically, then the built-in attributes. The metadata shall follow the composition: a property's own declaration, its `allOf` branches and its `$ref` all apply, so they intersect — types intersect keeping the first declaration's order (a node that states no `type` does not narrow, and `number` intersected with `integer` is `integer`) and enums intersect keeping that order — while `anyOf`, `oneOf` and a two-sided `then`/`else` (one whose `if` and both branches are present) are alternatives, so they union, and a union states a type or an enum only when every branch states one, because a branch that says nothing allows anything; an array's `items` follows the same rule one level down, stated only when every branch states one and never when the array declares `prefixItems`, whose `items` constrains only the elements after the tuple prefix; an `if`, and a one-sided `then` or `else`, contribute property names only, and a `required` name reached only through an alternative branch is registered but never required. Normalization shall copy the caller's schema map and injection shall copy the shared built-in definitions, so compiling one document can never change the semantics of the next. A reference to another file (`$ref` outside the document) shall resolve to a local file only: a relative reference resolves against the file that declares it and may climb out of the inspected subtree, but never out of the repository — a compilation is confined to the repository root found walking upward from the schema's directory for `.jj`/`.git`, else to the inspected tree root, else to the schema's own directory, plus every registry directory, comparison is on symlink-resolved paths, and an escaping reference is rejected with the reference, the boundary and the remedy named — a canonical `$id` resolves through an offline schema registry built from the explicit schema directories and the `.reqmd/schemas` directories found walking upward from the inspected tree to the VCS root, and a reference that only works on the machine that wrote it (`file:` URL, absolute path, Windows drive path, UNC path) shall be rejected in the leaf and in every referenced file, while a fragment-only or relative reference and a non-file URI scheme are accepted. The registry shall index only a file that declares a top-level `$id`, treat one `$id` claimed by two files as an error naming both, and resolve a prefix-mapped sibling path inside the boundary of the *indexed schema directory* the declaring file belongs to: `..` is neutralised (the path is cleaned to an absolute form and joined under the declaring file's directory, so it can never walk above it) rather than rejected, and a path or a symlink that resolves outside the indexed directory does not resolve at all. A referenced file shall be decoded through one pipeline — normalization, the portability and dialect checks, reserved-name rejection, and the rejection of `x-reqmd` in a shared definition — and shall never receive the injected built-ins, since it is not a document schema. A reference that neither the registry nor a fetcher can serve shall fail closed with an actionable message, because remote schema fetching is disabled by design. A compilation shall record every loaded file with its SHA-256 and be reused only while all of them still hold those bytes, and its cache key shall include the schema's own directory, the registry fingerprint (the indexed directories and their `$id` mappings) and the schema file's authored property order — which the JSON-normalized bytes cannot show, because map keys are sorted — so one document's dependencies can never validate another's requirements and a reordered `properties` mapping is recompiled instead of keeping the old column order. Redefining any built-in in `schema.yaml` shall be a compile-time error.

The schema package shall short-circuit validation with an accept-only fast path: for a schema whose keywords fall inside a documented whitelist (`type`, `required`, `additionalProperties`, and property-level `type`, `enum`, `const`, `pattern`, `minLength`/`maxLength`, `minimum`/`maximum`/`exclusiveMinimum`/`exclusiveMaximum`, `minItems`/`maxItems`, `items`), a positive result is a proof that the JSON Schema library would accept the same attributes, and any other schema — `$ref`, `$dynamicRef`, `allOf`/`anyOf`/`oneOf`, `not`, `if`/`then`/`else`, `unevaluatedProperties`, `patternProperties`, `format`, a multi-type `type`, or a keyword field added by a future library version — falls back to the library for every call. A rejected attribute value shall always be reported by the library, so the finding text is identical with and without the fast path, and the finding shall name the failing leaf with its attribute path (`priority`, `trace[0]`, `meta.owner`) rather than a nested wrapper such as `allOf failed`: `allOf` and the schema/group wrappers are flattened into the leaves beneath them, an `anyOf` or `oneOf` is reported as one violation naming the keyword (`mode: 'anyOf' failed`, and for `oneOf` the library's message naming the matched subschemas) instead of a `; `-joined list of alternatives that reads as a conjunction, and the collected lines are sorted so one invalid instance always renders one identical message; a numeric bound is rendered from its exact rational with its direction (`minimum: must be >= 10, got 3`), a `propertyNames` failure carries the cause it hides, a schema regex is printed without `%q` double-escaping, an attribute key containing a dot is bracketed, and an `unevaluatedProperties` complaint is dropped when another leaf already names that attribute (or one beneath it). A nil operand in a compound filter expression is neutralized per sub-expression rather than unwinding the whole evaluation. The parent-child hierarchy is structural (from parser heading detection), not schema-driven — no built-in attribute is needed. The injected `trace` item pattern shall accept two branches: authored uppercase requirement IDs and generated source-proxy IDs (`<id-prefix><package>-<Symbol>-<7hex>`), each optionally document-qualified and `~N`-pinned. The authored branch ends in `-[A-Z]*[0-9]+`, so a requirement ID must end in a digit tail to be a legal trace target: `SYS-001-A` can be declared but never referenced, and the constraint is documented rather than widened. `version` and a `~N` pin are bounded only by the integer range the JSON decoder accepts, so a value such as `3000000000` is validated, compared and rewritten exactly.

*Rationale:* santhosh-tekuri/jsonschema/v6 enforces the Draft 2020-12 meta-schema at compile time, so a malformed keyword is a schema error (exit 2) instead of a silently dropped rule, and it accepts decoded Go values directly — no marshal/unmarshal round-trip on the hot path. Its number comparisons are exact rationals and its instance type set is strictly JSON, which is why normalization happens before either engine sees a value. Pass 1 dominates a large check (a clean corpus validates every requirement once), and the library allocates validation state per call, so a provably-conservative accept path is the cheapest way to keep the full JSON Schema semantics while removing that cost; rejecting stays exclusively the library's job so no error text or edge-case semantics can drift. Identical schemas shared by many document directories are compiled once per content hash. Keeping parent-child out of the schema keeps the validation layer focused on project-specific attributes.

### SW-STS-001: Status lifecycle enforcement
```reqmd
status: approved
package: schema
priority: Medium
trace:
  - SYS-STS-001
```
The schema package shall validate `x-reqmd.additional-status-values` (lowercase-only matching `^[a-z][a-z0-9_-]*$`, no reserved built-in collision, no duplicates) and extend the built-in `status` enum per document accordingly. The graph shall gate coverage on status: only `approved` requirements satisfy a `requires-trace-from` expectation, and a missing-coverage message shall append the count of draft downstreams ignored. The exporter shall hide the status filter for documents with `x-reqmd.ignore-status: true`.

*Rationale:* The status axis is enforced at three points — schema (valid extension values), graph (coverage provider gate), and exporter (status filter visibility) — so the lifecycle is consistent across validation, coverage, and rendered output.

### SW-SUP-001: Check suppression
```reqmd
status: approved
package: graph
priority: Medium
trace:
  - SYS-SUP-001
```
The graph package shall parse a `reqmd-suppress: [<code>...]` attribute into each requirement's suppression set and skip the listed graph checks when collecting results for that requirement.

*Rationale:* Suppression is a per-requirement opt-out evaluated at result-collection time, so it composes with every existing and future graph check without touching each check's logic.

## Graph, checks and filtering

The in-memory graph, the check catalog that runs over it, and the filter that scopes a view.

### SW-GRA-001: In-memory directed graph
```reqmd
status: approved
package: graph
priority: Critical
trace:
  - SYS-VAL-001
```
The graph package shall build a pure Go in-memory directed graph via three sub-passes: Pass 1 appends one `CachedNode` per requirement to a densely indexed slice, in document order, so a node's slot is also its document-order rank; Pass 2 resolves every `trace` reference in parallel against the requirement-ID index, in disjoint slot ranges; Pass 3 sorts the staged edges into the reverse direction in document order and adds the parent-child edges from the parser-set `ParentID` field. The parent-child edge is flagged as structure rather than a reference, so the checks that walk declared references (cycle, disjoint attribute, inbound coverage) never follow it. No external graph database is used at runtime.

`CachedNode` shall be a fixed-size, pointer-free record — small integer indexes plus interned value ids, 40 bytes at a million requirements — so the node set is one dense array with no per-node allocation and no per-node string, slice or map. Requirement IDs shall live in a single arena (the ID bytes in slot order plus an open-addressed slot index), repeated short attribute values in an interner, and files, titles, `requires-trace-from` and suppression lists in graph-level tables. Outbound and inbound adjacency shall both be compressed-sparse-row (an offsets array plus a targets array, with a parallel edge-metadata array carrying the `~N` pin and, when the build keeps them, the source-form reference), so an edge lookup is one bounds pair and a subslice rather than a slice per node.

The graph shall be buildable in two retention modes from the same node-creation, indexing and edge-wiring code: a full build from parsed documents that keeps the parsed documents, requirement titles and every source-form reference (used by `repin`, `export`, `serve` and the resident watch session), and a lean build from streamed requirement facts (`NewFromFacts`, used by `check`) that carries no parsed document at all and takes the checked disjoint-attribute values already projected. Both modes shall produce identical check results, and duplicate-ID declarations shall be dropped from the node set but replayed as edges and findings so the result does not depend on which declaration won.

The graph shall expose its read-only query surface through one interface (`QueryGraph`): per-node coverage, verification and trace-link state, outbound and inbound edge views, document summaries and ranges, and the document-level upstream graph. Every answer shall come from the node array, the ID arena, the CSR adjacency or a dense per-node state array filled once per graph revision (lazily, on first query) and invalidated by `SetFilter`, so a query never walks the content tree, an attribute map or a Go map.

During Pass 1 each node's `requires-trace-from` expectation shall be resolved to its effective value: the requirement's own attribute when declared, otherwise the enclosing document's `x-reqmd.requires-trace-from` default when set. A requirement-level `requires-trace-from: []` and an empty document default both mean "no downstream coverage expected"; a node whose requirement declares nothing in a document without a default keeps `nil` so the generic boundary-inference fallback applies.

*Rationale:* Three sub-passes guarantee deterministic node initialization before edge construction. The `IsChild` flag propagates into untraced-check suppression. Pure Go adjacency eliminates temp-directory I/O and serialization overhead. A pointer-free node record, an ID arena and CSR adjacency are what keep a million-requirement graph to about a gigabyte of peak RSS: per-node string headers and per-node slices cost more than the data they hold.

### SW-CHK-001: Trace integrity, coverage, and workflow checks
```reqmd
status: approved
package: graph
priority: Critical
trace:
  - SYS-FMT-002
  - SYS-TRC-001
  - SYS-VAL-001
```
The graph package shall implement the graph check pass over the built adjacency. Each check is listed with its suppression code in parentheses:

- Structural integrity — broken reference (`broken-ref`: WARNING for a `trace` target, ERROR for an unresolved `format: item-ref` value naming the attribute field), duplicate ID (`duplicate-id`, ERROR), duplicate document-id (`duplicate-document-id`, ERROR), document-id/type namespace collision (`doc-token-collision`, ERROR), unknown upstream token (`unknown-upstream`, WARNING, reported per document with a fuzzy did-you-mean hint), undeclared cross-document upstream edge (`undeclared-upstream`, ERROR blamed on the source requirement and suppressible; same-document traces are always allowed, omitted or empty `upstream` is strict, and section/synthetic/result nodes are skipped), cycle (`circular`, ERROR), and ID prefix mismatch or collision (`id-prefix`, ERROR).
- Coverage — `untraced` (WARNING, suppressed at root and leaf boundaries and for sub-requirements via `IsChild`), `no-downstream` (WARNING, suppressed at the root boundary: a document at the top of the V has no upstream to trace to), `missing-coverage` and `unknown-coverage-source` (both WARNING, the latter with a fuzzy did-you-mean hint) for a declared or inherited expectation. Coverage tokens resolve as `document-id` (exact) or `type` (every document declaring it); multiple tokens are ANDed while documents sharing a type are ORed. Both coverage checks are filter-aware and use the V-model boundary inference when a requirement declares no expectation, and the boundary inference shall resolve `x-reqmd.upstream` document-id/type tokens through the same document index so it agrees with the HTML export chain whatever spelling of the root path the run used; an unresolved token does not turn a document into a root.
- Workflow — `disposition-reason` (WARNING) and `mandatory-disposition` (ERROR).

Every per-requirement check shall honour the declaring requirement's suppression set and the active filter, and every finding it returns shall carry its stable code; a document-level finding has no declaring requirement, so it is unaffected by `reqmd-suppress` and only `--ignore` drops it. A finding that belongs to a requirement outside the filter view shall not be returned at all, so neither the report nor the exit code can see it. The independent check groups shall run concurrently into fixed result slots which are then sorted, so the reported order is identical on every run without depending on Go map iteration order. ERROR-level results produce exit code 1 and a file-level parse failure produces exit code 2; WARNING and INFO results do not, unless `--strict` is active. SYS-VAL-001 defines the full catalog including the verification and attribute-consistency checks implemented by SW-VER-004 and SW-DIS-001.

The parent-child edge is structure, not a declared reference: the graph keeps it out of the `circular` and `disjoint-attribute` walks and out of the inbound coverage count, so heading nesting can neither create a cycle nor satisfy a `requires-trace-from` expectation. A parent edge cannot dangle, because the parent is the nearest ancestor requirement the parser already resolved, so no missing-parent finding is produced. The package emits no ambiguity finding either: a qualified reference resolves through `document-id` (never through the directory path), and two declarations of one ID are reported by `duplicate-id`.

*Rationale:* ISO 26262 requires demonstrated absence of broken or circular traces. ERROR-level checks enforce structural integrity; WARNING-level checks flag maintainability concerns without blocking CI. Untraced suppression for sub-requirements avoids false positives — children are expected to be referenced by their parent, not by external traces.

### SW-GRA-002: Linear graph rebuild from resident facts
```reqmd
status: approved
package: graph
priority: High
trace:
  - SYS-VAL-001
  - SYS-CHK-004
```
The workspace shall rebuild the whole graph linearly from the resident per-file requirement facts on every applied change, instead of mutating the resident graph in place. The rebuild and a cold run shall share one node-creation, indexing and edge-wiring path (`NewFromFacts`), so the two cannot disagree, and the per-file facts shall be shared with the rebuild rather than copied, so only the small document records are reassembled per cycle.

Because the rebuild is linear and unconditional, an edit may add, delete or rename a requirement, promote a previously duplicated ID, change a document's schema or the document set, or change the verification results, and none of those needs a special case or a refusal path. Every check shall then run over the complete graph, unchanged, and the result of a cycle shall be indistinguishable from a cold run over the same tree.

*Rationale:* Mutating the resident graph in place has to preserve the ID index, the ambiguity detection and the duplicate suppression while the ID set changes, which is exactly where it becomes unsound — the previous implementation had to refuse any edit that added, deleted or renamed a requirement. Rebuilding from facts that are already resident costs one linear pass over compact records, needs no refusal path, and cannot drift from a cold run, which is the property the incremental session exists to guarantee.

### SW-WSP-001: Resident workspace session
```reqmd
status: approved
package: workspace
priority: High
trace:
  - SYS-CHK-004
```
A resident workspace session shall hold the tree in memory at file granularity — each document directory keeping its per-file requirement facts, its compiled schema and its file order — in the same fact form `check` streams, with every attribute map and prose body released, so a changed file costs one read, one content-hash comparison, one parse and one schema validation of that file only, while the document set handed to the checks is always the complete tree. A change shall re-parse only the files whose content hash changed; a schema change shall recompile that document's schema; and every applied change shall then rebuild the graph linearly from the resident facts (SW-GRA-002) and re-run the complete check pass. A schema that fails to compile shall leave none of the previous compilation's schema-derived state behind — neither the property projection nor the `x-reqmd` identity block — so a broken composed base cannot keep the document's type, document-id, upstream tokens or disjoint-check names alive in findings a cold run does not produce. A full re-read, and any event inside a `.reqmd` directory or a known schema directory, shall rebuild the schema registry before the recompile, so a vendored schema directory that appears while the session runs is indexed without a restart. A cycle that cannot be applied shall fail as a whole: the report, its counts and the filter view stay exactly as the last successful cycle left them, and the failure is returned instead of a half-applied tree being published. The compiled `--filter` shall only be recorded by a compile that succeeded, every cycle shall retry the compile while the session has none, and a cycle that still has no filter shall re-read the whole tree from disk — never evaluate it unfiltered — which is also what loads a document directory a failed cycle discovered, so the next successful cycle produces the same report and requirement counts as a cold check. The session shall build the same report structure a cold `check` run produces, so both share one formatter, and shall be able to keep the parsed content tree for a caller that renders it, to bound resident memory.

*Rationale:* Speed must not come from checking less. Keeping the whole tree resident makes the incremental path and the correct path identical, and building the shared report structure guarantees a watch session and a CI run cannot disagree about what is wrong. Holding facts rather than parsed documents means the resident session and a cold `check` carry the same per-requirement state, so resident memory tracks the graph instead of the Markdown.

### SW-WSP-002: Change watcher
```reqmd
status: approved
package: workspace
priority: High
trace:
  - SYS-CHK-004
```
The watcher shall accumulate the changed paths across a debounce window and deliver them as one batch, classify each path when the batch is applied rather than when the event arrives (so an atomic save, a deletion and a duplicate event need no special casing beyond ignoring scratch and backup names), add a newly created document directory to the watch set, and force a full re-read when the platform reports an event-queue overflow so that no edit can be lost. The watch set shall also include the schema registry's directories and the directory of every file a compiled schema loaded — which may lie outside the inspected root or inside `.reqmd` — and a change to one of them shall rebuild the registry, recompile the affected schemas, refresh the property projection and the compiled `--filter`, and re-check the whole tree, so a vendored base edit is observed exactly as an edit to a document schema. The watch set shall follow the session's compiled dependency set rather than being fixed at startup, so repointing a schema from one vendored directory to another starts watching the new one — a directory first introduced where nothing was watched cannot report its own creation, so the session is re-asked for its roots while the watch runs. When the platform watcher cannot be installed it shall fall back to polling that compares modification times and reports the exact changed paths, and the consumer shall stat and hash each reported path so a content-identical event costs no work. A document directory reachable only through an in-tree symlink is followed by discovery — and so by `check` — but is not watched: the directory walk that installs the watches does not descend a symlink. An edit there is not reported by an ordinary edit elsewhere either, because an incremental cycle re-reads only the paths its batch names; it is observed only by a cycle that re-reads the whole tree — an edit to or the deletion of a document's own `schema.yaml`, an event under `.reqmd` or a schema directory, a schema directory appearing, a new document directory appearing, a cycle recovering from a failure or from a `--filter` that no longer compiles, a watcher overflow, or a restart.

*Rationale:* A watcher that only signals "something changed" forces a full rebuild and loses the incremental advantage; a watcher that trusts event names mis-handles the write-temp-then-rename pattern every editor uses. Reporting paths as hints and deciding centrally keeps one code path correct for all of them.

### SW-DIS-001: Disjoint-attribute graph check
```reqmd
status: approved
package: graph
priority: Medium
trace:
  - SYS-CHK-003
```
The graph package shall implement `checkDisjointAttribute` (code `disjoint-attribute`), enabled via `SetDisjointAttrs` populated from the `--disjoint-check` flag or `x-reqmd.disjoint-check`. For every trace edge, the source and target requirements must share at least one value of each named array attribute; zero intersection shall produce an ERROR result, and an empty or absent value is exempt. The check shall respect `reqmd-suppress`.

*Rationale:* The check is a pure graph pass over already-built edges, so it adds no new data structures; naming the attribute per invocation keeps it project-configurable without a new built-in.

### SW-LEV-001: Document-type coverage resolution
```reqmd
status: approved
package: graph
priority: High
trace:
  - SYS-FMT-005
```
The graph package shall index document directories by declared `document-id` (exact selector) and `x-reqmd.type` (group selector), resolving each `requires-trace-from` token against that index: a token matching a declared type expands to every document declaring that type (any approved inbound from any of them satisfies coverage), a token matching a declared document-id resolves to the exact document, a token matching neither shall produce an `unknown-coverage-source` WARNING with a fuzzy did-you-mean hint, and the two namespaces are globally disjoint (`doc-token-collision`). Multiple tokens in a list are ANDed, while the documents sharing a type are ORed. Coverage tokens inherited from the `x-reqmd.requires-trace-from` document default (resolved onto the node during Pass 1, SYS-FMT-003) shall be resolved through the same index and are indistinguishable from per-requirement declarations downstream of node creation.

*Rationale:* Token indexing is built once at graph construction from data the parser already exposes, so coverage checks stay O(1) per token while remaining correct as directories within a type are added or removed.

### SW-SAF-001: Finding-code suppression in check
```reqmd
status: approved
package: cli
priority: Medium
trace:
  - SYS-VAL-001
```
The `check` command shall accept one repeatable `--ignore <code>` flag that drops every finding carrying that machine-readable check code before the report and the exit code are computed, so `--ignore version-pin` and `--ignore unbound-result` suppress those codes by name instead of through a per-check flag. Suppression is per code and complete: it removes `version-pin` findings of either direction rather than demoting one of them, and a code that matches no finding is a no-op rather than an error, so a stale ignore list cannot fail a run.

*Rationale:* The check code is already the stable handle that CI annotations and dashboards key on, so it is the right unit of suppression: one repeatable flag covers version pins, unbound results and every future code, and dropping a finding the team has explicitly accepted keeps the exit code a statement about what is actually left.

### SW-SAF-002: Graph construction safety
```reqmd
status: approved
package: graph
priority: High
trace:
  - SYS-VAL-001
```
The graph package's `New` constructor shall build the in-memory directed graph from parsed requirements without performing I/O or side effects, so that graph construction is deterministic and cannot fail at runtime. Node creation, trace-edge building, and parent-child edge building run as three ordered sub-passes over the already-parsed in-memory document set.

*Rationale:* Keeping graph construction pure (no file I/O, no network, no allocations beyond the adjacency slices) means the graph can be rebuilt cheaply on every file change in `serve` mode and unit-tested without fixtures. The three-sub-pass ordering guarantees nodes exist before edges are wired.

### SW-FIL-001: Attribute filter engine
```reqmd
status: approved
package: filter
priority: Medium
trace:
  - SYS-FIL-001
```
The `internal/filter` package shall compile a `--filter` expression once at startup into bytecode using expr-lang, reject at compile time any expression referencing an attribute not declared in some `schema.yaml` (global typo check), and evaluate the bytecode against each requirement's attribute map plus the built-in `id` and `title` variables. Per-document attribute absence shall evaluate to nil (no error) via `AllowUndefinedVariables`, and a nil value shall make the comparison false, so the requirement is excluded rather than aborting the run: the documented `version > 3` works on a tree where only some requirements are versioned, and `status == nil` selects the ones with no status. The same neutrality shall cover every node that fails on a nil operand — a member access (compiled as optional chaining, so a path is evaluated once and costs what the author wrote), a slice or index whose base or index is absent, an arithmetic chain (`version + 1 > 3` is one guard reaching the chain's operands, not one guard per `+`), and a higher-order builtin or `len` over an absent collection (`any`/`all`/`none`/`one` answer false, a value builder answers nil) — while a present operand of the wrong type stays a fatal expression error. The package shall provide the per-declaration decision (`Match`), a `MatchingIDs` helper, and document filtering (`FilterDocs`, `FilterDocsAndIDs`).

Under `--relaxed-filter` the package shall instead downgrade the typo check to a warning and admit any attribute present on a requirement even when no schema declares it: `BuildFoundAttrs` collects the attribute keys actually used, `CompileRelaxed` compiles against that union and returns the warnings, and `WriteWarnings` emits them once per compile — which is why `baseline diff` compiles its filter over both snapshots in one call and warns once.

*Rationale:* Compile-once/eval-many keeps per-requirement filtering cheap on large trees; the global schema check turns attribute typos into a startup error instead of silent empty matches, with `--relaxed-filter` as the opt-out for trees that intentionally carry informal attributes.

### SW-FIL-002: Higher-order expressions over structured attributes
```reqmd
status: approved
package: filter
priority: Medium
requires-trace-from: [test-specs]
trace:
  - SYS-FIL-001
```
`--filter` shall remain the full-fidelity path for structured attributes. A higher-order expression such as `any(risks, {.severity == "high"})` shall yield a non-match on a requirement that does not carry the attribute instead of aborting the run, because an absent operand is absence rather than a type error. A genuine type error on a value the requirement does carry — two concrete types that do not compare, a bad regexp, a function applied to the wrong type, a non-boolean result — shall stay fatal and be reported against the requirement and the expression, because a filter that cannot decide about a present value must fail loudly instead of silently dropping the requirement.

*Rationale:* Absence-tolerant filters are what make a structured attribute usable on a tree where only some requirements declare it, while a wrong-typed value is an authoring mistake that a silent non-match would hide. Discriminating the two on the node kind of the failed operand keeps the tolerance as narrow as the documented missing-attribute rule.

### SW-SPC-001: Shared tree load and filtered view
```reqmd
status: approved
package: spec
priority: High
trace:
  - SYS-FIL-001
  - SYS-CLI-001
```
The `internal/spec` package shall be the one load path for every command that reads a tree: parse the documents, apply `--filter`, load ephemeral `--results`, and build the trace graph, so the sequence and its error wording exist once. A file that cannot be read or parsed shall come back as `ParseErrors` on the result instead of failing the load — the documents that did parse are still returned, so the caller prints what it can and exits 2 — while an unreadable root, an invalid filter expression, an unreadable `--results` input and a graph that cannot be built remain load errors.

The package shall own the filtered view, in the two forms every command reports from: one requirement row per (document, ID), and the ID set the graph may analyse. One fold (`viewFold`) shall derive both from per-declaration decisions taken in document order, with the first declaration of an ID deciding its graph membership — because that is the declaration the graph keeps — so an ID whose only match is a dropped duplicate leaves the graph view instead of being analysed. The stream path (`check`, `watch`, `serve`, where the decision is recorded per requirement while its attribute map is alive) and the content-tree path (`ls`, `stats`, the exporters) shall feed the same fold, so no two commands can disagree about what is in view or about which declaration a duplicated ID contributes. The graph shall be built from the full tree and then scoped with that ID set, so trace references into filtered-out requirements still resolve while per-requirement checks and coverage stay inside the view.

*Rationale:* Re-deriving the filtered view per command is how `ls`, `stats`, the exports and the resident workspace came to disagree with `check` about a duplicated ID. One fold makes the disagreement unrepresentable, and keeping the unfiltered tree as the graph's input is what lets a scoped run still resolve a reference that leaves the view.

## Verification results

Ingesting automated and manual evidence and rolling it up into outcome-gated checks.

### SW-VER-001: CTRF report parser
```reqmd
status: approved
package: verify
priority: High
trace:
  - SYS-VAL-002
```
The `internal/verify` package shall parse CTRF JSON reports (top-level `results.tests[]`) and map each test to a measure ID via the `tests[].extra.x-reqmd.id` field. CTRF `status` shall map to reqmd `outcome` as: `passed→pass`, `failed→fail`, `skipped→skipped`, `pending|other→inconclusive`, and any status with `flaky: true→inconclusive`. `start` and `stop` shall decode as millisecond epochs through a numeric type that accepts a fractional or otherwise surprising value and truncates it to whole milliseconds (an undecodable value becoming unknown), so one odd timestamp cannot discard every result in the report. Tests with no `x-reqmd` block shall be skipped silently (incremental adoption), and tests carrying `verifies` shall bind through a synthesized `TC:<case>` test case rather than a measure ID. A test that declares `x-reqmd` but binds nothing (neither `id` nor `verifies`) shall emit an `unbound-result` WARNING, suppressible with `--ignore unbound-result`. The `~N` version pin in the measure ID shall be preserved.

*Rationale:* CTRF is the open standard for JSON test reports. Using its `extra` extension point for the measure ID survives test renaming and avoids brittle name-parsing. Flaky tests are inconclusive because a pass-after-fail is not a clean pass.

### SW-VER-002: Manual-results markdown loader
```reqmd
status: approved
package: verify
priority: High
trace:
  - SYS-VAL-002
```
The `internal/verify` package shall load manual-results markdown directories via `parser.Discover`, extracting `x-reqmd.outcome`, `x-reqmd.verifier`, `x-reqmd.evidence`, `x-reqmd.verified-at`, and `trace` from each requirement's reqmd block. Manual-results dirs live outside the spec root and carry their own user-supplied `schema.yaml`; a symlinked results directory shall be followed (through the same cycle-guarded walk as document discovery), so a results tree linked into the spec directory is loaded rather than silently skipped. That `schema.yaml` shall compile against the invocation's single schema registry — the `.reqmd/schemas` directories discovered upward from the inspected spec root plus every `--schema-dir`/`REQMD_SCHEMA_DIR` entry — so a result schema may compose a vendored base by `$id` exactly as a document schema does, and a relative `$ref` in it is confined by the normal repository-boundary rule (the repository root above the results directory, else the inspected tree root). A results directory shall not get an auto-discovered `.reqmd/schemas` of its own: it is an input, not a tree root, so the registry is the one the spec root produced.

*Rationale:* Reusing the existing document pipeline for manual results avoids a parallel parser and keeps schema validation uniform. Keeping results outside the spec root ensures a normal `check` never sees them.

### SW-VER-003: Result merge and synthesis
```reqmd
status: approved
package: verify
priority: High
trace:
  - SYS-VAL-002
```
The `internal/verify` package shall merge all loaded results by (measure, case) key (stripping `~N` pins from the key), keeping the latest result per key by CTRF `tests[].stop` (ms-epoch) or manual `x-reqmd.verified-at`. Results that are otherwise indistinguishable — the same key and the same timestamp — shall be merged fail-wins (fail, then inconclusive, then skipped, then pass), so the surviving verdict does not depend on the order of `tests[]` in the report. Each merged result shall be synthesized as a pseudo-requirement with ID `RESULT:<target>` (`RESULT:<target>#<case>` when the result is case-keyed), `trace: [MEASURE-ID~N]` (pin preserved for version-pin checks), `x-reqmd.outcome: <verdict>`, and `status: approved`, then appended to the document slice before `graph.New`. Result attributes (`x-reqmd.outcome`, `x-reqmd.verifier`, `x-reqmd.evidence`, `x-reqmd.verified-at`) are tool-owned and namespaced under `x-reqmd.*` so they never collide with authored schema attributes.

*Rationale:* Collapsing to one result per measure reflects "latest verdict wins" without storing history in-file. The synthetic `RESULT:` prefix lets graph checks distinguish result nodes from authored ones. Preserving the pin on the trace edge makes the existing `version-pin` check detect stale results with no new logic.

### SW-VER-004: Outcome-gated graph checks
```reqmd
status: approved
package: graph
priority: High
trace:
  - SYS-VAL-002
```
The graph shall run two new checks when result pseudo-requirements are present: `missing-verdict` (WARNING — an approved verification measure, identified by a non-empty `verify` attribute, has no result tracing to it; draft measures are skipped) and `failing-verdict` (ERROR — a measure's latest result has outcome `fail`). Both checks are no-ops when no result nodes exist. Both are suppressible via `reqmd-suppress`.

Each check shall operate on the measure's rolled-up evidence set: its own attached results plus the results attached to approved, in-filter nodes in its inbound trace closure (authored downstream test specs and synthesized test cases). Aggregation is strict — any fail → fail, else inconclusive → inconclusive, else skipped → skipped, else empty → none, else pass — computed bottom-up and memoized so a check pass stays linear. A measure whose evidence set is non-empty shall also emit an INFO-level `verdict` result carrying the rolled-up outcome, so a run with `--results` is visibly distinct from a run without results. `missing-verdict` messages report the count of draft downstream cases ignored; `failing-verdict` names the failing case(s) and their source file(s). Deferred/rejected measures (expectsVerification) are exempt from both checks. The `MeasureVerdicts` accessor shall expose the rolled-up verdict and its evidence set per node for exporters.

*Rationale:* A measure is defined by the `verify` attribute, not by inbound edges — a measure with no result has no inbound result edge, so the check must key on `verify`. Draft measures are skipped because a draft measure is not yet expected to have results. Roll-up closes the V-model gap where requirements are verified through downstream test specs or CI cases rather than a direct result edge; the severity lattice is associative, so bottom-up memoization keeps large trees linear.

## Exporters

The three output formats and the trace-link resolution they share.

### SW-EXP-001: CSV, HTML, and NDJSON export
```reqmd
status: approved
package: exporter
priority: High
trace:
  - SYS-CLI-001
  - SYS-HTM-001
  - SYS-EXP-002
```
The exporter package shall produce the CSV, HTML, and NDJSON output formats. CSV streams attribute columns through a `bufio.Writer`; HTML is described below; NDJSON is defined in SW-EXP-003.

A CSV cell shall carry the authored value verbatim — no formula neutralisation — and the exporter shall write one file per document under `-o`, disambiguated by the shortest unique run of parent path segments when two documents share a directory leaf name, so neither a `=SUM(...)` value nor a shared leaf name silently changes what a row or a file means. `export csv` without `-o` writes alongside each document directory under the same naming rule.

The HTML export shall render a server-rendered Document view per document (compact app bar with brand, document breadcrumb, view switcher, outline and theme toggles; server-rendered, user-resizable sidebar outline with scroll-spy highlighting; one sticky search-and-filter toolbar whose attribute menus are built from every scalar attribute present on a requirement, including undeclared ones, while a structured attribute is left out of the menus and named as omitted in one line (SW-EXP-006); neutral requirement cards with status/coverage/verdict chips, goldmark-rendered body, and a collapsible detail block for the attribute grid, rationale, evidence, and trace links; a doc-level trace chain section; and nested sub-requirement cards). The Document view shall be visible by default — no `x-cloak` or other client-only hiding — so the reading view survives a failed script or an offline `file://` open.

The HTML export shall serve Table, Trace, and Coverage views from one embedded `pageModel` (requirement nodes with attributes, coverage state, verdict eligibility, and resolved upstream/downstream links). Analytical views shall render on demand in the client; the exporter shall not emit hidden Table, Trace, or Coverage markup. The page model shall not duplicate body or rationale text that already appears in the Document view.

The HTML export and the live preview shall share one renderer: the exporter shall expose a document-page renderer and a project-home renderer, parameterised by the caller's hooks (page URL shape, on-demand body loader, search endpoint, live-reload script, pagination settings, graph query surface, queue links), so `export html` and `serve` cannot render different markup for the same tree. Both shall read coverage, verification, trace-link and document-summary state through the graph's read-only query surface rather than from a whole-tree analysis, and shall project search records through `internal/search` (SW-SEA-001) rather than the graph.

The HTML export shall adapt coverage, verification, and link health from the graph's per-node coverage, verification and trace-link queries, including `no verdict` in the verification denominator over eligible measures, and shall carry version-pin direction per link so stale links are never inferred from link presence. An item-ref attribute value shall render as a clickable forward link carrying its version-pin staleness and broken state, and the target requirement card shall render subtle reverse backlinks grouped by field (`Referenced by (<field>): ...`). The overview chain cards shall apply the hybrid card rules: real cross-document trace pairs are shown with their count, explicit document-id upstream targets with zero real traces are shown muted/planned and hidden when a filter is active (`RenderHooks.Filtered`), type tokens with zero real traces are omitted, and real traces that violate the upstream declaration are highlighted as violations.

A document above 2,000 requirements shall be exported as pages of 1,000 requirements each, with whole top-level subtrees kept on one page so a section is never split, and the first page keeping the document's own file name; a page link shall address the page a requirement is on, and the live preview shall slice by requirement rank instead so the page of a requirement is one graph read. A document at or below the threshold shall render as exactly one page, and pagination shall never be selectable from the command line: the threshold alone decides, so an ordinary tree keeps the single-page form without a flag. Page file names shall be derived from the document's directory name, and shall be disambiguated by the shortest unique run of parent path segments only when several documents share that name, with the cross-document chain and every rendered link using the same resolved names. Every export shall additionally write one compact cross-document index (`search-index.js`) beside `index.html`, and every page shall reference it through its own page-relative root prefix. There is no requirement-count threshold: an export never omits, notes or trims the search index, so one exported tree is one offline-searchable project whatever its size.

The HTML export shall embed its stylesheet and client controller and load no external scripts (no CDN), and shall render a project home page (`index.html`) whose content order puts project-wide health and the document catalog ahead of the actionable exception queues, with imported documents folded into per-origin groups and a "Hide imported" toggle that also hides imported queue rows, so a reader can open a document without scrolling past long exception lists. Every rendered href shall be page-relative, including the breadcrumb back to the home page, so the tree works from the filesystem and from any subpath. The one external request a page may make is the pinned Mermaid runtime on a page that contains a diagram (SW-EXP-004), so a page with no diagram makes no external request at all.

The HTML export SHALL render requirement body and rationale through goldmark to support inline Markdown syntax (code spans, emphasis, emoji, alerts, fenced code blocks) and client-side diagrams rather than plain text escaping.

*Rationale:* CSV covers bulk data exchange; HTML supports human traceability review with full Markdown rendering and navigation features. Nested child cards preserve V-model decomposition visually. One renderer for the export and the preview means a reviewer and an author see the same page, and pagination is what lets a single huge document be reviewed at all: the threshold keeps every ordinary tree's output byte-identical to the single-page form without asking the author to choose.

### SW-EXP-002: Item-aware export
```reqmd
status: approved
package: exporter
priority: Medium
requires-trace-from: [test-specs]
trace:
  - SYS-CON-002
```
The exporter package shall render the document tree depth-first: requirement cards with child cards nested, sections with children as collapsible folders (a later file's level-1 section included, labelled with its heading text), and leaf sections (including the headingless document preamble) as plain blocks. Requirement anchors shall be the requirement ID; section anchors shall be a slug derived from the section title (`sec-<slug>`, `sec-preamble` for an untitled section) with a deterministic numeric suffix on collision, so a bookmark to a section survives the insertion of unrelated items and a filtered export uses the same anchors as the unfiltered one. Print output shall reveal the contents of collapsed folders. Top-level items shall render at heading level 2 (level 1 is the document title) and nested items at their native depth, so the heading outline never starts below the title; a section or requirement heading deeper than its parent shall render one heading level lower, so a child requirement heading floors one level below the top-level heading (an h3 beneath a later file's level-1 section heading, which renders at h2). The server-rendered sidebar outline shall mirror the same tree and omit an untitled section — it has no text to label the entry with — while still walking that section's children, so no outline entry renders with an empty label; scroll-spy shall observe only the nodes the outline links to. The embedded `pageModel` shall carry every node (requirements plus `section` items) with a `kind` discriminator, so filtering, counts, and scroll-spy agree with the DOM; the client-side search and counts shall apply to requirements only, while the command palette shall additionally offer section titles as navigation targets (opening the folder and scrolling to it) without counting them, and shall offer cross-document hits from the shared search surface (SW-SEA-001) in both the export and the live preview. CSV export shall emit a `Kind` column and rows for all nodes in document order.

*Rationale:* Structure must not be lost between Markdown and the review surface. Deriving the outline, the filter set, and the view model from one tree walk keeps the file view faithful to the source and avoids a second, drifting representation of the document (the previous flat `parentId`/`children` index).

### SW-EXP-003: NDJSON table export
```reqmd
status: approved
package: exporter
priority: Medium
requires-trace-from: [test-specs]
trace:
  - SYS-EXP-001
```
The exporter shall expose one writer per table — requirements, traces, results, and findings — each serializing one record per JSON line. The requirements table shall contain requirement rows only: sections are structure, so their titles are carried as a `section_path` column on the requirements beneath them (ancestor section titles joined by ` / `, empty when there is no section ancestor) rather than as rows of their own, and each row carries `ordinal`, its 1-based position in document order and unaffected by `--filter`. Each row carries the document's document `type` token in a `type` column; node kind is not a column (sections are excluded). Built-in attributes shall be promoted to top-level columns (`trace`, `requires_trace_from`, `status`, `disposition`, `disposition_reason`, `version` as a string, `verify`), remaining attributes shall stay in an `attrs` envelope, and every fixed column shall be emitted on every row so warehouse schema inference sees the full column set: string columns are empty and collections, `pin` and `version` are null when unset. Requirement rows shall be ordered by document path and requirement ID; `section_path` provides grouping and `ordinal` provides authoring order, while the physical row order carries no meaning. A writer shall be a pure function of (tree, results): no state carried between calls, and byte-identical output for identical input. Trace rows shall carry the declared reference, the target requirement ID (never carrying a `document/` qualifier, which has its own `doc_id` column), the pin, and the resolution state; finding rows shall carry level, code, direction, outcome, file, and message.

*Rationale:* Warehouse loaders infer schema from a sample of rows, so a column missing from the sampled row becomes a load error. Promoting the built-ins and padding every row costs a few bytes and removes per-query JSON extraction, while determinism makes the export diffable and cacheable.

### SW-EXP-004: Mermaid diagrams in exported HTML
```reqmd
status: approved
package: exporter
priority: Medium
requires-trace-from: [test-specs]
trace:
  - SYS-HTM-001
```
The parser shall preserve a fenced code block labelled `mermaid` in a node body or rationale verbatim, delimiters included, as body Markdown; a diagram renderer shall be registered only on the export renderer, never on the parsing goldmark instance, so the parser can never consume a diagram fence. The HTML export shall render such blocks as `mermaid` containers holding the source and shall render the diagram in the browser with the Mermaid client runtime, loaded from one version-pinned CDN URL held in a single constant in the exporter. The runtime shall be loaded as a classic script, not an ES module, so an exported tree opened over `file://` still renders. This load is the only documented exception to the export's network-free guarantee: a page that contains no diagram shall make no external request, and the export shall require no browser, no Node.js, and no Mermaid CLI on the exporting machine. Server-side diagram rendering is out of scope. The diagram source shall remain visible as text when scripting is disabled, so a page whose runtime failed to load still conveys the diagram's content.

*Rationale:* Mermaid is the diagram vocabulary the documentation site already uses, so one runtime keeps the two pipelines consistent. Client-side rendering keeps a single static binary and a fast export; the alternatives are rejected because shelling out to the Mermaid CLI needs a Chromium install and costs seconds per diagram, and a server-side Go renderer costs binary size and a toolchain floor. Vendoring the runtime into the binary was rejected too, because it adds megabytes to every build for a feature most specs do not use.

### SW-EXP-005: Structured attribute rendering
```reqmd
status: approved
package: exporter
priority: High
requires-trace-from: [test-specs]
trace:
  - SYS-HTM-001
```
The HTML export and the live preview shall render a non-scalar attribute value for a human reader, server-side and with no JavaScript, so the Document view is complete offline and from `file://`: an object renders as a `<dl class="attr__map">` key/value list whose keys stay literal rather than title-cased, so a `patternProperties` key or a filter field path reads exactly as authored; an array of scalars stays an inline pill list; an array of objects renders as a table whose columns are the union of the item keys, with `—` in a cell an item does not carry; and an array that mixes scalars with objects or nested arrays renders as a list. An array longer than eight items, or a compound value nested three levels deep, shall fold into a native `<details>` disclosure that print output expands. Recursion shall stop at depth 8 with an escaped JSON fallback, so a self-referential `$defs` schema and pathological input cannot overflow the renderer.

Every rendered value shall be HTML-escaped, and a value shall never be rendered as escaped markup: a string that already contains `<` renders as that text rather than as a second round of entities.

The formats shall diverge deliberately. HTML rendering is for humans and may show a table or a list, while the machine formats stay machine-readable: CSV and the `ls` text table keep emitting a non-scalar value as compact one-line JSON through `model.FormatAttr`, and a `export json` row keeps it as a JSON value in its `attrs` envelope.

*Rationale:* A list of risk objects or a nested configuration map is unreadable as a one-line JSON blob on a review page, and `[object Object]` is worse. Native HTML keeps the page self-contained and printable without a client script. Leaving the machine formats on `model.FormatAttr` means the human renderer changes nothing for a warehouse loader, a dashboard, or a grep over `ls` output.

### SW-EXP-006: Viewer filter menus, search and table summaries
```reqmd
status: approved
package: exporter
priority: Medium
requires-trace-from: [test-specs]
trace:
  - SYS-HTM-001
```
The viewer toolbar's attribute filter menus shall offer scalar and scalar-list attributes only: an attribute that carries an object or a nested array on any requirement shall be excluded from the menus entirely rather than offered with part of its values, and the toolbar shall state in one line which attributes it omitted and that they remain searchable. Client-side search shall reach the nested keys and leaf values of a structured value, depth-bounded, so an item reachable only through an object key or a nested array is still found. The Table view shall show a compact human summary for a structured cell — the item count and a prefix of its first item's leaf values, e.g. `owner: billing-team, team: finance +1` — instead of `[object Object]` or a blank cell, so a populated column is no longer auto-hidden as empty.

`--filter` remains the full-fidelity path for structured attributes (SW-FIL-002): a menu may omit a structured attribute, the command line shall not.

*Rationale:* A menu built from compact JSON would offer `{"severity":"high"}` as a chip no reader can reason about, and a menu that silently drops half of a value's identity is worse than one that says what it dropped. Search and the table summary are where a structured attribute is genuinely useful, so both read the value structurally while the CLI filter keeps all of it.


### SW-SEC-001: Exporter trace-link resolution
```reqmd
status: approved
package: exporter
priority: High
trace:
  - SYS-HTM-001
```
The `internal/exporter` package shall resolve cross-document trace links through a `resolveLink` callback supplied by the render layer, which maps a requirement ID to its output-relative HTML path, so rendered pages contain only safe relative links (no absolute filesystem paths). Every identifier, title, attribute value, and rendered path shall pass through `html.EscapeString` before it is written into markup, and the embedded `pageModel` JSON shall be escaped so requirement text cannot close its script element. A link target that does not resolve to a known requirement shall be rendered as plain text rather than a dead anchor, and a target that resolves but sits outside the active filter view shall be rendered as an explicitly excluded link with no href — it is on no exported page, so linking to it would be a dead anchor and calling it unresolved would be a false finding.

*Rationale:* HTML export is the primary human-review artifact and may be served over HTTP or opened from the filesystem. Relative-only links keep the output portable, and escaping at every interpolation point means requirement prose — which is untrusted input from the exporter's point of view — cannot inject markup or script.

## Search

The cross-document projection and index both the export and the live preview answer from.

### SW-SEA-001: Cross-document search package
```reqmd
status: approved
package: search
priority: High
requires-trace-from: [test-specs]
trace:
  - SYS-HTM-002
```
The `internal/search` package shall own the cross-document search contract both consumers share, and shall import `internal/model` only: schema knowledge never reaches the search layer, and a requirement's verification verdict arrives through the projection's `Doc.Verdict` callback. It shall provide four things: a projection, a BM25 text index, the compact export script, and an optional semantic engine fused with the text ranking.

The projection (`RecordFrom`) shall flatten one content node into a record carrying the global key (`<document-id>/<requirement-id>`, because two documents may share an ID), the requirement ID, document ID, document title, type, status (defaulting to `approved`), verdict, title, body, rationale, projected attribute text (including item-ref attribute values), attribute tags and href. It shall skip sections, synthetic `RESULT:`/`TC:` nodes, and requirements whose `x-reqmd.imported` attribute is true — the imported marker unconditionally, so neither the text index, the vector store nor the exported script ever carries a proxy. Prose shall be stripped to plain text before it is retained: fenced `mermaid` blocks are dropped entirely (their keywords are not requirement content), other fenced code keeps its text, link text is kept and URLs dropped, blockquote, heading and list markers and inline emphasis syntax are removed, and whitespace is collapsed; underscores inside an identifier survive. The retained body shall be capped at 2000 characters and the rationale at 500, so the index stays resident without holding documents. Attributes shall be projected heuristically and schema-free: the built-ins already carried by a dedicated field (`status`, `trace`, `requires-trace-from`, `disposition-reason`, `version`, `reqmd-suppress`) and the imported marker are skipped at the top level, maps are walked in sorted key order with dot-joined paths, array indices are dropped from the path, and every scalar leaf appends `<path> <value>` to the attribute text, while a boolean or a short (at most 48 characters) non-URL single-line string also emits one low-cardinality `<path>=<value>` tag; tags are sorted and deduplicated, the walk is depth-bounded, and the output is deterministic. Records shall be sorted canonically by document, href and ID so any emitted index is byte-reproducible.

The text index shall be an immutable BM25 index built once from records and then read concurrently without locking: field weights shall be ID 5.0, title 4.0, document title 2.0, attribute text 2.5, rationale 1.5 and body 1.0, with occurrence counts and document length both weighted. The document title sits deliberately below attribute text, so a container title cannot flood results the way a requirement's own title can. A multi-term query shall sum each term's score, so a record matching any one of the terms can rank; combining terms with AND is the export client's rule, not this index's. The query shall boost an exact ID and an ID prefix above term matches while a last-token vocabulary prefix expansion is scored at half weight, so live typing cannot outrank a full word. `Search` shall accept free text plus AND-combined document, type, status, verdict and repeatable `attribute=value` filters, return at most the requested limit (default 20, maximum 50) of hits with a plain-text snippet (never HTML, so the caller escapes and highlights it), and return counts per document, type, status and verdict over the matched set. An empty query shall return no hits and facets over the filtered set, and every response shall carry the semantic state block.

The compact export script (`CompactScript`) shall render `window.__REQMD_SEARCH_INDEX__=<json>;` from a sorted copy of the records, carrying ID, title, document ID and title, type, status, verdict, attribute tags and href only — no body, rationale or attribute text — and shall be byte-identical for the same records; its compact JSON names the type field `ty` (the title uses `t`). Encoding shall be ordinary JSON marshalling, which escapes `<`, `>` and `&`, so a title can never break out of a `<script>` element. The package shall not write files: the caller decides where the index lives, and `export html` writes exactly one `search-index.js` from this script beside `index.html`, while the live preview emits none.

The semantic engine shall accept an injected `Embedder` (`Dims`, `Encode`, `EncodeMany`, `Close`), so the package carries no model dependency and tests never load one; its width shall always be read from `Embedder.Dims()`, never assumed. `Build` shall publish a new immutable snapshot instead of mutating the live one, quantise vectors to int8 and renormalise only when a vector is more than a tolerance from unit length, embed in bounded batches, and reuse a vector whose source text hashes the same as in the previous build, so an edit re-encodes only the records it changed. Because a duplicate key or hit identity would leave one row unreachable, a later record repeating an earlier one shall be dropped, so the first record in the caller's canonical order wins. A requirement the tokeniser reduces to no vocabulary at all embeds as a zero vector that simply never matches, and a zero-magnitude vector shall degrade only that record rather than the engine, while a non-finite (NaN or infinite) vector, a wrong-width vector or a failing `Encode` call shall degrade the engine, because those are encoder faults rather than ordinary out-of-vocabulary text. Before allocating anything, `Build` shall check the requirement-count hatch, then read the width, then refuse a vector store larger than a quarter of the process memory limit, counting a documented 400 bytes of per-record overhead on top of the int8 vector; a cancelled context shall keep the previous snapshot, and a failing embedder, an unknown width or a refused tree shall publish a documented non-ready state that still answers from the text index. `Hybrid` shall answer from the text index while not ready and, once ready, fuse both rankings by reciprocal rank fusion (`k = 60`, up to 60 text candidates and 60 vector neighbours, and a cosine floor of 0.25 below which a vector neighbour is not a candidate) with an exact-ID match pinned to rank 1, marking each hit's match kind as `text`, `semantic` or `both`, applying the same filters as the text index, and clamping the returned hits to the requested limit (default 20, maximum 50) after fusion. It shall report `total` and the facet counts over the full text match plus every record only the vectors found — never over the capped candidate slice — and only when the text path matched nothing are the fused candidates the whole counted set. `Close` shall be idempotent and shall release the embedder.

*Rationale:* One package owns the record shape, the ranking and the fusion, so `export html` and `serve` cannot disagree about what a search matches or how it is ordered. Schema-free attribute projection keeps `internal/search` a pure function of the content model, and the length caps plus the metadata-only export form are what keep a resident index affordable on a million-requirement tree while the exported tree stays searchable offline. The semantic engine is optional and total: every hatch degrades to full-text search instead of failing a preview.

## CLI and serve

Command dispatch and the live-reload preview.

### SW-CLI-001: Cobra command dispatch
```reqmd
status: approved
package: cli
priority: Critical
trace:
  - SYS-CLI-001
```
The `internal/cli` package shall use cobra to dispatch subcommands and coordinate the full pipeline: parse documents, compile schemas, validate attributes, build the graph, load verification results, run graph checks, and stream the report to stdout with the appropriate exit code. Every command that reads a tree shall obtain it through the shared loader (SW-SPC-001), which is what makes the filtered view and the parse-error rows identical across `check`, `ls`, `stats`, the exporters, `baseline diff`, `repin` and the resident session. `--schema-dir <path>` shall be a persistent flag on the root command, inherited by every command that compiles a schema (`check`, `ls`, `stats`, `export`, `baseline`, `repin`, `watch`, `serve`), repeatable and merged with the `REQMD_SCHEMA_DIR` OS path list (empty segments ignored); each invocation shall build exactly one schema registry from the target root and those directories and pass it down explicitly, so no per-invocation decision lives in a package-level variable. The one package-level structure is the schema compile cache in `internal/schema`: it holds immutable `*Compiled` values keyed by content (schema bytes, base directory, registry fingerprint and authored property order), re-hashes every dependency before a hit, is bounded (at 4096 distinct schemas it drops the whole table rather than growing further) and can be cleared at any moment without changing a result, so it shares work without carrying state from one invocation into the next. A listed directory that does not exist is an error, because the caller named it, and it shall exit 1 — the command could not run, so the code must not read as a verdict on the requirements (the directory is named on stderr) — while a `.reqmd/schemas` directory that the upward walk does not find is simply absent, so a repository without vendored schemas needs no configuration. A file-level read or parse failure shall be a PARSE ERROR row rather than a command failure: every tree-reading command prints its normal output, then exits 2, and `check --json` emits exactly one JSON object carrying `parse_errors` and `exit_code: 2`. The report shall be written incrementally to the command's output writer — the text form as it is produced, the JSON form one document section at a time — so the whole report is never held in memory. `check` shall never materialize a document tree at all: it shall stream every file into per-file requirement facts, evaluating schema validation and `--filter` while each requirement's attribute map is alive, release the parsed tree, build the graph from those facts (no parsed documents, no source-form references, disjoint-attribute values projected up front), and release the requirement facts once the graph and report have consumed them, because it needs only the check results. `--relaxed-filter` registration is shared (`addRelaxedFilterFlag`), and filter compilation, the rendered warnings (`filter.WriteWarnings(w, warnings)` over the list the command's own compilation returns — `filter.TreeFilter.Warnings` for a tree, the list `filter.CompileForDocs` returns for `baseline diff`, which compiles once over its two snapshots), and command-specific `--results` loading live in the packages that own them (`internal/filter`, `internal/verify`), so the semantics cannot drift between `check`, `ls`, `stats`, the exporters, and `baseline diff` even though each command wires its own flags; `serve` takes no filtering flag because its preview always contains the whole tree and the viewer scopes itself from URL state. `check` shall additionally accept `--strict`, which makes every WARNING-level finding fail the run. The resident session shall be the `watch` subcommand rather than a `check` flag: `watch <root>` takes exactly the policy flags of `check` (`--strict`, `--results`, `--filter`, `--relaxed-filter`, `--ignore`, `--disjoint-check`, `--json`) plus `--debounce`, keeps the tree resident and re-checks incrementally until interrupted, survives a broken file at startup by reporting it and keeping the session alive, and never exits non-zero once it has started — a session that cannot start at all (an unusable `--schema-dir`, an unreadable root, a `--filter` that does not compile against the schemas on disk) exits 1 like any other command that cannot run. A cycle that cannot be applied (`Apply` returns an error: a `--filter` that no longer compiles once a schema is repaired, a schema registry that cannot be rebuilt) shall fail as a whole: the resident report, its counts and the filter view stay exactly as the last successful cycle left them rather than being updated from a half-applied tree, the `--json` error event carries `exit_code: 1` (the code a cold run fails a command-level error with), publishes no report so its requirement, error and warning counts are zero by construction, and the session stays alive. The cycle shall never evaluate the tree unfiltered: the compiled filter is only recorded once a compile succeeded, every cycle retries the compile while it has none, and a cycle that still has no filter re-reads the whole tree — which is also what loads a document directory a failed cycle discovered but never read, so the next successful cycle produces the same report and requirement counts as a cold check of the same tree.

The following diagram shows the component data flow the dispatcher coordinates, from discovery through the graph checks to each consumer, including the two entry points that bypass the check pass (`repin`, `baseline diff`):

```mermaid
flowchart LR
    P["parser: Discover, or StreamFacts for check"]
    SP["spec: load, filter view, results, graph"]
    M["model: content tree, or per-file facts"]
    S["schema.Compile and Validate: Pass 1"]
    G["graph: NewFromFacts or New"]
    K["graph.CheckResults: concurrent check groups, sorted"]
    R["reporter: text or JSON report, exit code"]
    E["exporter: csv, html, ndjson"]
    V["verify: CTRF and manual results"]
    F["filter: expr-lang pruning"]
    RP["repin: version-pin rewrite"]
    BD["baseline diff: two git tags"]
    D["diff: semantic comparison"]

    P --> M
    P --> SP
    SP --> V
    M --> S
    M --> G
    SP --> G
    M --> E
    S --> R
    V --> G
    G --> K
    G --> E
    K --> R
    K -->|"export json findings"| E
    F -->|"SetFilter"| G
    F -->|"filtered docs"| E
    P --> RP
    G --> RP
    BD -->|"DiscoverAtTagWithSchemas"| D
    D -->|"FormatDiff"| R
```

*Rationale:* Cobra provides standard CLI conventions (help text, flags, subcommands). A single coordinator function ensures consistent pipeline execution across all commands.

### SW-SRV-001: Live-reload serve subcommand
```reqmd
status: approved
package: cli
priority: Medium
trace:
  - SYS-CLI-001
  - SYS-HTM-001
  - SYS-HTM-002
```
The `serve` subcommand shall keep the requirements tree resident on the same workspace session `reqmd watch` uses, so a save re-checks incrementally instead of rebuilding from disk. Each cycle shall run the complete Pass 1 validation and the complete graph check pass, and the status line shall report requirement, error and warning counts from both. A file that cannot be read or parsed shall not stop the session: startup survives a broken file by reporting it as a parse error and serving the rest of the tree, and the next save re-checks it like any other change. Pages shall be rendered on request from the latest session snapshot rather than all at once, the project home included, and the reload event shall be pushed to connected browsers via Server-Sent Events as soon as the re-check completes. A request shall never observe a half-updated graph.

A snapshot shall hold the graph, the document stubs, the computed document boundaries, the output paths and the per-file content hashes, and shall not hold a whole-tree analysis: a page shall be rendered from the graph's query surface, and a document's Markdown shall be read and hash-checked against the snapshot only when one of its pages is requested. A hash mismatch means a re-check is in flight, so the request shall wait up to two seconds for the next snapshot, retry once against it, and otherwise answer `503` with `Retry-After: 1` rather than render prose the graph does not describe. A rendered page shall be cached in a byte-bounded LRU with per-key single-flight, and a render that finishes for a superseded snapshot shall be neither cached nor served.

`serve` shall render through the same renderer as `export html` (SW-EXP-001) and shall keep no parsed content trees or attribute maps — its cross-document search projection is the one place plaintext is retained, length-capped per requirement (SW-SEA-001): it shall load the tree through the resident workspace, which holds per-file requirement facts and no content trees, and shall read a document's Markdown, hash-checked against the snapshot, only when one of its pages is requested. A document above 2,000 requirements shall paginate at 1,000 requirements a page addressed by `?page=N`, and the project home shall always search through its JSON search endpoint (`/api/search`, SW-SEA-001) rather than an embedded requirement index, at every tree size.

The `serve` subcommand shall accept a repeatable `--results <path>` flag that loads ephemeral verification results (CTRF JSON or manual-results markdown) via the same pipeline as `check --results`. When results are loaded, verdict badges (pass/fail/skipped/inconclusive) are rendered on measure cards in the HTML output, and the `failing-verdict` and `missing-verdict` graph checks run on every rebuild. Result file paths (directories and individual `.ctrf.json`/`.json` files) shall also be watched for changes — alongside spec files — so that editing a CTRF JSON or manual-results markdown triggers a rebuild after the `--debounce` window and a browser refresh.

The semantic flags shall be opt-in and shall never turn a model problem into a startup error: `--semantic` enables vector search, `--semantic-model <preset>` selects the preset and implies `--semantic`, and `--semantic-max-reqs <n>` (default 50,000, `0` meaning unlimited, a negative value a startup error) bounds the requirement count. A preset shall map to exactly one model — `blink-8m` (the default), `multilingual`, `base-4m` — whose vector width is read from the loaded weights rather than assumed, and an unknown preset shall fail startup naming the valid ones, while `REQMD_SEMANTIC_MODEL` shall select the preset only for a run that is already enabled and shall never enable semantic search itself. The model cache directory shall be resolved once at startup with the documented precedence — `REQMD_MODEL_DIR`, else an existing `GO_POTION_HOME`, else a `reqmd/models` directory under the user cache — and applied through `GO_POTION_HOME` exactly once per process before the first load, because that is the only cache knob the model library offers; a resolution failure shall be carried as a semantic status rather than abort startup.

The weights shall be downloaded on first use into that directory and reused from it on later runs, and a first load shall name the selected preset and that directory, so a failed load points at where the weights were expected. The model shall load and the vector index shall be built in the background, so the preview answers every query from full-text search until the index is ready; an edit shall republish the text index and restart the build over it, so no vector ever describes a tree the snapshot predates, and an in-flight load shall not be cancelled by an edit, because restarting it would restart the download. The state shall be reported in the semantic block of every search response — `off`, `indexing`, `ready`, `disabled_limit`, `disabled_memory` or `error` — a degraded state naming its reason in the palette, and search shall stay usable in each of them. Three escape hatches shall keep the preview serving instead of crashing it: a requirement count above `--semantic-max-reqs` shall be refused before the model is loaded, so an oversized tree downloads nothing and a later cycle re-checks the hatch rather than the weights; a vector store that would exceed a quarter of the process memory limit shall be refused by the engine before it is allocated (SW-SEA-001); and a model that cannot be downloaded, loaded or encoded shall degrade to full-text search with the failure on stderr and the reason in the palette. A load failure shall be final for the process: a later edit restarts the index build but never retries the model.

*Rationale:* A live preview shortens the author→review feedback loop for the HTML output. fsnotify gives sub-second response on supported platforms; the polling fallback keeps `serve` usable on network filesystems and in containers. Separating graph checks from full validation keeps rebuilds fast enough for interactive use. Keeping the bodies on disk and the analysis out of the snapshot is what keeps a million-requirement preview inside a single-digit gigabyte; serving a wrong page is never an option, so a request that cannot see a consistent snapshot fails fast and lets the browser retry. Extending `--results` to `serve` closes the V-model right side in the interactive authoring loop: a failing verdict turns the status line red immediately, without leaving the editor to run `check`.

## Scaffolding, pinning and baselines

The authoring and maintenance commands around the core pipeline.

### SW-INI-001: Scaffolding presets
```reqmd
status: approved
package: cli
priority: Medium
requires-trace-from: [test-specs]
trace:
  - SYS-INI-001
```
The `init` subcommand shall render a schema template and an example document from one of three embedded presets (`generic`, `aspice`, `results`) or from a custom preset directory, then write both into the target directory. Embedded templates shall be `go:embed`-ed so the binary has no runtime asset dependency. The command's flag surface shall be `--preset`, `--id-prefix` and `--force` only; the schema identity comes from the target directory (the `$id` is its base name, the title is `<dir> Requirements`, or `<dir> Verification Results` for `results`), and per-preset defaults supply the document type and id prefix (`REQ`, `SAFE`, `VR`). The `results` preset shall default to type `verify-results` and prefix `VR` (no trailing hyphen), and each scaffold writes an explicit `document-id` distinct from its `type` token; the results example declares no trace, so a fresh scaffold carries no broken reference.

Every built-in preset shall pass its own `check`, including under `--id-prefix` and `--strict`: `--id-prefix` reaches the example IDs through the same `prefixID` helper, and every interpolated template value (id, title, type, document-id, prefix) shall be YAML-quoted, so a directory name or prefix containing a colon, `#` or quote cannot corrupt the generated schema. An `--id-prefix` containing whitespace or `:` shall be rejected before the directory is created, because such an ID could not survive the heading grammar. The rendered pair shall be parsed in a throwaway directory before either file is written, so a preset whose example yields no requirement fails loudly instead of scaffolding an empty document and leaving a `schema.yaml` behind.

A custom preset shall be detected by path shape (separator, `.`, `..`, or an existing directory) and shall supply `schema.yaml.tmpl` or `schema.yaml` plus a `.md.tmpl` or `.md` example. Only the `.tmpl` variants are Go templates, rendered with `.ID`, `.Title`, `.Type`, `.DocumentID`, and `.IDPrefix`; plain `schema.yaml` and `.md` files shall be copied verbatim, so a preset may contain prose with brace syntax. The example shall be chosen by rank — `example.md` first, then the file named after the preset directory, then any other `.md`, with `README.md` last — and a `.tmpl` variant wins a tie. A built-in preset name shall never be resolved to a same-named directory in the working directory, because `--preset`'s default value names a built-in. An existing `schema.yaml` or example document shall abort the run unless `--force` is given.

*Rationale:* Embedding the templates keeps `reqmd init` usable from a single downloaded binary. Built-in and custom presets share one renderer, so the built-ins exercise the custom path on every run and the custom feature cannot rot into a separate code path. A scaffold is the first thing a new user evaluates and the cheapest thing to test, so making "every preset passes its own check" a requirement is what keeps the flag surface and the templates honest.

### SW-SKL-001: Bundled agent skills
```reqmd
status: approved
package: cli
priority: Medium
requires-trace-from: [test-specs]
trace:
  - SYS-SKL-001
```
The skill documents shall live in `internal/skills/<name>/SKILL.md` and be embedded by a `internal/skills` package, so the binary and the Hugo site (which mounts that directory at `static/skills`) serve one copy of each file rather than two that can drift. The install command shall resolve the flags to roots by a pure function: the default is `.agents/skills`, `--target` lists one or more of `agents`, `claude`, `copilot`, `cursor`, `gemini` (or `all`), `--global` joins each vendor's home-relative root (`~/.agents/skills`, `~/.copilot/skills`, …) onto `os.UserHomeDir()`, and `--dir` short-circuits the list. Resolved roots shall be deduplicated in flag order, so a repeated target or repeated target and `all` writes and reports once, and the flag combinations that cannot be honoured (`--dir` with an explicit `--target`, `--dir` with `--global`) plus an unknown target name shall fail before anything is written. A home directory that cannot be resolved shall be an error naming `--dir` as the escape hatch rather than a silent fallback into the working directory.

Each skill file shall be written only when its bytes differ from the bundled content, and a symlink at the target path shall be refused rather than followed, so re-running the command after an upgrade updates what changed, reports the rest unchanged, and never writes through a link. Output shall name each file with its status and close each root with its installed, updated and unchanged counts.

*Rationale:* A single embedded copy is what keeps the website's skills and the binary's skills the same document; a duplicated directory would drift silently and never show up in a test until an agent read the stale one. The status-per-file report is the whole update story for a command with no state of its own: there is no manifest to read, so a user sees exactly what a re-run changed.

### SW-REPIN-001: Version-pin delta computation and in-place rewrite
```reqmd
status: approved
package: repin
priority: High
requires-trace-from: [test-specs]
trace:
  - SYS-REPIN-001
```
The `repin` package shall separate computation from application: `Build(root, promoteUnpinned)` parses the tree and returns a sorted result of deltas (kind `outdated`, `unpinned`, or `predated`) plus per-file counts, and `Apply(root, deltas)` rewrites the affected files in place, touching only ` ```reqmd ` blocks so surrounding Markdown prose is preserved byte for byte. Within a block it shall replace the value of `trace` only: a `disposition-reason` or a custom attribute that mentions the same ref, and prose outside the block, shall stay byte-identical, and a quoted trace item and a `reqmd` fence still open at end of file shall both be reached rather than skipped. A requirement whose `reqmd-suppress` names `version-pin` shall be skipped, so the apply set matches the findings the check reports. A delta whose original source ref is not found in any reqmd block shall be a no-op and shall not count as applied; predated deltas shall be listed in the apply report's skipped set and never written, and shall be excluded from the prompt's count and from the `applied` count, which cover only pins that are actually written. Replacements shall match whole refs (bounded by non-identifier bytes) so an unpinned promote cannot rewrite the bare ID inside an already-pinned sibling, and the `--json` contract (`deltas[]`, `by_file`, and the `outdated`/`unpinned`/`predated` counts, with `apply` null when nothing was written) shall be stable and always emitted.

*Rationale:* The command edits source files, so its safety properties are the whole feature: an unanchored string replacement would corrupt an adjacent pinned ref, and a rewrite escaping the reqmd block would damage authored prose. Splitting computation from application keeps the dry-run and the apply path on one change set, so what the user reviewed is exactly what is written.

### SW-BAS-001: Baseline diff via git tags
```reqmd
status: approved
package: cli
priority: High
trace:
  - SYS-BAS-001
```
The `baseline diff <tag1> <tag2>` subcommand shall compare requirement specifications between two git tags without a working-tree checkout, by extracting the repository at each tag via `git archive | tar`, parsing both versions with the standard pipeline, and producing a semantic diff of requirements (added, removed, modified with attribute-level detail, where a changed section path is reported as a `parent` delta on the requirement) and schemas. The compared repository shall be the git work tree of the given root, resolved once, not the root itself: the whole repository is extracted, documents are discovered inside the root's subtree of the extraction, and reported document and parse-error paths are relative to that subtree, so `<root>` may be a spec tree inside a larger repository. The schema delta shall be the compiled property projection: a property added or removed, and per property a change to its `type`, `enum`, `required` flag or array `items` — never "any schema change", so a comment, a reformatting or a reordered `properties` mapping that leaves the projection identical reports nothing, while a change confined to a composed base schema is reported. A property that appears or vanishes shall be reported leaf by leaf (`properties.risk.type`, `properties.risk.required`, …), and a `type` or `enum` list shall compare as an unordered set, so a reordered enum reports nothing and a new member is one line naming the whole set rather than an index that shifted. Each snapshot shall build its own schema registry: the auto-discovered `.reqmd/schemas` comes from the extracted tree, walking upward from the root's subtree to the extraction's repository root, an explicit schema directory inside the repository is indexed from the snapshot's copy — never the working tree's possibly uncommitted bytes — and the registry's directories are excluded from the snapshot's document discovery, so a schema directory is a shared definition in both snapshots too; a compiled schema may resolve a file `$ref` anywhere in the extracted repository, so a spec tree in a subdirectory still reaches a sibling vendored directory. A tag whose tree does not contain the root's subtree at all shall fail with a snapshot discovery error that names that repository path and the ref, not a temp extraction path. A `--schema-dir` that is missing from the working tree *and* from both snapshots shall fail the run (a misconfigured invocation, reported like any other unusable flag value), while one that is missing from the working tree but present in a snapshot — or that an older tag predates — shall be skipped for the snapshot that lacks it, because that is history rather than a misconfiguration. A changed heading title shall be reported as a modified requirement carrying an attribute change keyed `title`, and an element change inside an array attribute shall be keyed by its path (`variant[1]`) rather than a bare index, so a reviewer reads which value of which attribute moved. `--filter` shall be compiled once against the union of both snapshots and then applied to each, so filtering on an attribute that only the newer ref declares works and `--relaxed-filter` warns once instead of per ref. It shall also report added, removed, and updated git submodules via `git ls-tree`. A requirement's body and rationale shall be diffed as well: both texts shall be normalized before comparison (CRLF and lone CR to LF, trailing spaces and tabs dropped per line, leading and trailing blank lines trimmed), a text that is equal after normalization shall produce no diff at all so a formatting-only edit is not a modification, and a differing text shall make the requirement modified even when no attribute changed. The diff shall be a list of unified-diff lines — `-` removed, `+` added, a leading space for context, `@@ -a,b +c,d @@` for a hunk header — built from two context lines around each change, hunks merged when at most four unchanged lines separate them, and a header emitted only when the hunk elides lines; alignment shall trim the common prefix and suffix first, align the differing middle with an int32 longest-common-subsequence table, and fall back to every old line removed followed by every new line added past 400,000 cells rather than allocate a matrix that size. The rendered list shall be capped at 40 lines keeping the head and the tail, with the dropped count reported separately, while the added and removed counts shall cover the whole diff. In the text report each diff shall be printed under a `body:` / `rationale:` label, indented under the requirement line and deeper than its attribute deltas, with removals red, additions green, hunk headers and the omission footer cyan and context lines plain, and a blank context line printed as an empty line rather than an indent followed by trailing whitespace. An added, removed or unchanged requirement shall carry neither diff. Both shall appear in `--json` output as `bodyDiff` and `rationaleDiff` objects carrying `lines`, `added`, `removed` and an `omitted` count present only when lines were dropped, and the text form shall remain coloured by default with `--json` for structured output. Each requirement diff shall also carry `source`, its document path relative to the compared tree, and `line`, the 1-based heading line — the ATX heading line or the first line of a setext heading's underlined paragraph — read from the newer snapshot for an added or modified requirement and from the older one for a removed requirement, because a consumer that renders a change list needs to link the requirement by file and line rather than by directory; both fields shall be omitted when the parser could not place the heading, so an unresolvable heading never reports line zero. The two parse paths shall agree on that number: the block parser that `baseline diff` uses and the byte scanner `reqmd check` streams through shall both report the same heading line, including for a file large enough to be parsed in chunks, where the chunk-relative line shall be offset by the lines preceding the chunk, and the parity fixture and its fuzz target shall compare the field rather than only the text so the two cannot drift apart silently. A requirement-scoped check finding shall carry the same `source` and `line`, resolved from the requirement's heading once the concurrent check groups have joined rather than per check, so a finding can be linked to the line it is about; a finding that belongs to no requirement keeps none, and a duplicate-ID finding keeps the line of the declaration that was dropped, since the ID otherwise resolves to a first definition in another file. Attribute-validation findings shall carry the code `schema` so they group and label like every other finding instead of rendering without an identifier.

*Rationale:* Requirement-level diffs drive change-impact analysis and release notes. Using git tags as baseline anchors inherits the team's existing version-control workflow; `git archive` avoids checking out tags into separate worktrees, keeping the operation fast and side-effect-free. Submodule diff surfaces pinned-dependency drift that requirement diffs alone miss.

## Import pipeline

Source extraction, the neutral exchange format, and the single renderer every producer feeds.

### SW-IMP-001: Source-code extraction pipeline
```reqmd
status: approved
package: extract
priority: High
trace:
  - SYS-IMP-001
```
The `reqmd-code` extractor shall walk a source tree, dispatch each file to the `lang` plugin claiming its extension, parse symbols in parallel via a worker pool, bind adjacent doc comments, and extract explicit `reqmd:trace` markers plus (opt-in) heuristic bare-ID references from the bound docs. It shall group symbols into per-package documents whose items are one `kind: section` per source file (titled by the path relative to the scanned root), with the symbols as that section's children and methods nested under their type; a method whose type lives in another file stays at its own file's level. Doc comments shall be emitted as child `kind: section` items rather than requirement bodies — the prose before the first heading as an untitled section, every heading as a further section — so no body ever contains a heading, and symbols reach the exchange bundle emitter as key-identified requirements with stable, line-independent IDs.

Doc binding shall strip at most one leading space from each Go line comment (preserving tab and four-space indentation) and tolerate CRLF; bind Python module, class, and function docstrings; walk past Rust outer attributes (`#[...]`, including `#[test]`) while stopping at inner-attribute and module-doc boundaries (`#![...]`, `//!`, `/*!`); and bind Python comments above decorators by walking from the `decorated_definition` wrapper. Test symbols shall be marked (`IsTest`) from AST markers (Rust `#[test]`, including path-qualified forms), and `lang.IsTestFile` shall recognise the Go, Python, Rust, C, and C++ test-file conventions.

The extractor shall classify `reqmd:trace` targets into requirement IDs, symbol references, the `none` opt-out, and malformed tokens; build a symbol index over the deduplicated per-package symbols (build-tag twins share one entry) keyed by bare name and `Type.Name`; and resolve explicit symbols exactly (same package, base package, then globally unique; a qualified `pkg/…` searches only that package). With `--link-tests`, it shall additionally match test names by longest boundary-valid prefix against production functions, methods, and types in the same package then its base package, using `Type_Method` and a bare method-name fallback that a same-named non-method outranks, excluding constants, variables, and test symbols from the target pool, and warn non-fatally on an ambiguous match.

*Rationale:* Decoupling the walk from parsing (and parsing from emitting) keeps the pipeline independently testable and lets the worker pool absorb per-file tree-sitter cost.

### SW-IMP-002: Language spec registry
```reqmd
status: approved
package: lang
priority: High
trace:
  - SYS-IMP-001
```
The `internal/lang` registry shall be one table of `Spec` values — one per supported language (C, C++, Go, Python, Rust), each holding its tree-sitter grammar, its embedded `queries/<name>.scm`, its capture-to-kind rules (with ancestor rejection, receiver resolvers and the member-promotion parent chain that turns a class/impl-body declaration into a method), its package rule, its doc-comment spec and its optional inline-test marker — walked by a single `Parse` that sees each declaration node exactly once. Each language shall map its tree-sitter captures to the shared symbol model, populate method receivers from the enclosing type, and emit only top-level symbols (function-local declarations are excluded so same-named locals cannot collide on one ID).

*Rationale:* One `Parse` over declarative per-language tables means a grammar rule is data, not a fifth copy of the walk; scope rules keep generated IDs unique within a package.

### SW-IMP-003: Exchange bundle emitter
```reqmd
status: approved
package: extract
priority: High
trace:
  - SYS-IMP-001
```
The extractor shall emit a `reqmd-import/v1` JSON bundle declaring `$schema: https://reqmd.dev/exchange/v1/schema.json` and containing one document per package plus a requirement-less root document that carries the umbrella schema; each document declares a stable `key` and `title`. The root document and each package document shall declare explicit `document-id` values distinct from the shared document type (`imported-root` for the root, the package name for a package; the standard schema uses `type: imported-requirements` and no path-based upstream), and the root document shall declare no upstream tokens so it stays a strict top boundary, so a fresh import reports no `undeclared-upstream` or `unknown-upstream` finding. `reqmd-code` shall accept a repeatable `--upstream <token>` flag whose tokens are applied to every package document but never to the root, and shall automatically add the `imported-requirements` type token to a package document's upstream when that package emits a cross-package symbol or test trace (a link containing `/`). Each package document shall declare its own `x-reqmd.id-prefix` (`<id-prefix><package>-`), `x-reqmd.document-id`, `x-reqmd.dir` and `file`, and the standard attr properties read from `internal/schema/standard_schema.yaml` (the single source of truth for the provenance attribute set), so a requirement's rendered ID is `<id-prefix><package>-<key>`. Each requirement item shall carry a document-local, line-independent `key` (`<symbol>-<hash>`), `status: approved`, the symbol name as its title, explicit trace markers as `refs`, opt-in heuristic matches as the `x-reqmd.heuristic-trace` field, and the provenance fields (`x-reqmd.imported`, `x-reqmd.source-file`, `x-reqmd.source-line`, `x-reqmd.symbol-kind`); the doc comment becomes child `kind: section` items and a method nests under its type through `children`, so a body never contains a heading.

The emitter shall order symbols deterministically by (file, start line, name) so repeated runs produce byte-identical output, and shall skip a duplicate `(package, symbol, receiver)` — including a symbol declared twice under mutually exclusive build tags — with a warning rather than emitting two requirements with the same ID. The key's readable segment (`RefSegment`) shall be ASCII: an ASCII word character survives unchanged, so every existing ID stays byte-identical, and any other rune becomes `_`, so a symbol named `función` — a legal identifier in Python, Rust and C — still produces an ID that a trace ref can match instead of a bundle the renderer rejects. The substitution is lossy on purpose and carries no uniqueness duty: the hash over the raw name still separates `función` from `funcion`.

Resolved explicit symbol references and convention test links shall be emitted as `Item.Links` (rewritten by the renderer to `<id>` or `<pkg>/<id>`), while requirement-ID targets are emitted as `Item.Refs`; duplicate links to one target shall collapse. An explicit reference error (unresolved, ambiguous, malformed) shall abort the run with a batched, sorted, capped diagnostic before JSON marshaling or any write, leaving stdout empty and an `-o` file untouched. The bundle shall be one JSON document written to stdout or to `-o <file>` (`-` meaning stdout), and the process shall exit 0 when it was written, 1 when a `reqmd:trace` directive is wrong, and 2 when the source tree could not be read or the bundle could not be written, so CI can tell a broken source comment from an unusable source tree.

*Rationale:* The emitter is the boundary between code analysis and file syntax: it produces a data structure, not Markdown, so a determinism bug surfaces as a diff in the bundle instead of a corrupted requirement file. The root document is a container, not a requirement set, and declaring explicit distinct document-id/type tokens with a strict top boundary means a fresh import never produces an undeclared-upstream warning.

### SW-IMP-004: Exchange format contract
```reqmd
status: approved
package: exchange
priority: High
trace:
  - SYS-IMP-002
```
The `reqmd-import/exchange` package shall define the exchange bundle types (`Bundle`, `Document`, `Item`, `XReqmd`) and be the shared contract between producers and the renderer, so the format cannot drift between them. Decoding shall reject unknown fields and trailing data (a producer typo fails loudly), preserve numeric values exactly, and refuse nesting deeper than 32 levels. Building a bundle shall validate every rule in one pass and report the violations together (at most 20, each addressed by item path, with a notice when the cap hid further violations, in a stable order) instead of stopping at the first: `$schema` not the v1 URL, an empty document list, a duplicate document key, a document key containing `/` or whitespace, a missing document title, an unknown or missing `kind`, a requirement without `key` or without `title`, a duplicate key within a document, an item key containing `/`, `~` or whitespace, `fields`, `status`, `links` or `refs` on a section, a `fields` name that is reserved for reqmd's built-ins or for the renderer, malformed, undeclared in `properties`, or carrying a nested value, `fields` on a document that declares no `properties`, a `required` attribute missing from a requirement, a `link` that does not resolve or resolves to a section, a title containing a line break, a body containing a heading (ATX or setext outside a fenced block), a directory escaping the output root, nesting deeper than six heading levels, two documents claiming the same output path, an invalid/path-like/duplicate `x-reqmd` token in `type`, `document-id`, `upstream` or `requires-trace-from`, and a declared `document-id` equal to a declared document `type`.

Because reqmd constrains the rendered tree and not the bundle, building shall also reject a bundle whose rendering could not be valid: two documents sharing an `id-prefix` or a `document-id`, a declared `document-id` colliding with a declared document `type`, invalid/path-like/duplicate `x-reqmd` token lists, two requirements resolving to the same ID anywhere in the bundle, and a `ref` — or a `link` rewritten to a trace ref — outside reqmd's trace-ref grammar. Every rendered requirement ID shall be validated against the heading grammar the renderer writes into and reqmd reads back from: reqmd cuts a heading at the first `: `, so an ID that contains that sequence, or that has surrounding whitespace or a line break, is read back as a different ID (the remainder silently becoming the title) — an `id-prefix` of `PKG: ` is therefore rejected at the contract boundary rather than written as a requirement whose ID is `PKG`. This is the heading grammar's rule, not a second ID grammar: an ID that does round-trip, a non-ASCII one included, is accepted. The trace-ref grammar itself is duplicated in this module (which must not link reqmd core) and pinned equal to the built-in `trace` pattern by a test in the core.

The following diagram shows the bundle as the pipeline's only shared contract: both producers emit that bundle and neither writes Markdown or YAML, so the renderer is the single writer of the rendered reqmd tree.

```mermaid
flowchart LR
    SRC["source tree to scan"]
    SPECS["lang specs: tree-sitter parse per file"]
    CODE["reqmd-code: symbols into package documents"]
    PY["reqmd_io: Python dataclasses for other producers"]
    BND["exchange/v1 Bundle: documents, nested items, links, refs"]
    VAL["exchange.Build: one-pass validation of the whole bundle"]
    WRT["exchange renderer: schema.yaml plus markdown; internal/cli writes if changed"]
    OUT["rendered reqmd tree"]

    SRC --> SPECS
    SPECS --> CODE
    CODE -->|"JSON on stdout"| BND
    PY -->|"JSON on stdout"| BND
    BND --> VAL
    VAL -->|"file set"| WRT
    WRT --> OUT
```

*Rationale:* Every producer (a Go binary, a Python script, a future ReqIF reader) is untrusted input from the renderer's point of view. Failing at the contract boundary gives a precise message about the bundle instead of a malformed requirement file, and a shared types package makes producer/renderer drift a compile error rather than a runtime surprise.

### SW-IMP-005: Document renderer
```reqmd
status: approved
package: exchange
priority: High
trace:
  - SYS-IMP-002
```
The renderer shall resolve each requirement's ID to `<id-prefix><key>`, rewrite `links` to the referenced requirement's full ID (qualifying a cross-document link with the target's declared document-id only — never its directory; a target with no document-id yields a bare ID, and bundle-wide rendered-ID uniqueness keeps it unambiguous), and pass `refs` through verbatim. It shall render the item tree in the order given: each item's heading depth comes from its nesting level (`##` for depth 0, one more `#` per level), and the renderer shall never reorder, deduplicate or drop an item. A section shall render its heading and prose without a reqmd block; an item without a title shall render as a plain prose block. It shall render the reqmd block with `status` first, the remaining attributes in sorted key order, and the trace list last, quoting any value containing YAML-significant characters and rendering flat lists as block sequences; it shall reject a nested map or list attribute. Output shall be byte-deterministic and idempotent: a file is rewritten only when its content changes, a generated file carries the `<!-- reqmd: generated -->` marker (plus the pre-rename `reqmd-code` marker for trees generated before the split), and content without a marker is never touched.

*Rationale:* One renderer is what makes the exchange format worth having: quoting, heading depth, and determinism live in a single implementation, so a new importer cannot invent a second, subtly different Markdown dialect, and re-running an import in CI is a safe no-op that leaves hand-authored files alone.

### SW-IMP-006: Document schema writer
```reqmd
status: approved
package: exchange
priority: High
trace:
  - SYS-IMP-002
```
For every document in a bundle the renderer shall emit a `schema.yaml` built from the document's `properties` and `required` lists plus its `x-reqmd` metadata (`type`, `document-id`, `id-prefix`, flat `upstream` token list, `requires-trace-from`, `external`, `additional-status-values`, `imported-from`), and the JSON-Schema header fields (`$schema`, `$id`, `title`, `description`, `type: object`, `additionalProperties: false`). When the producer omits `imported-from`, the renderer shall default it from the output directory's base name. When a status has no mapping and the renderer therefore writes `x-reqmd.source-status` onto the requirements, it shall declare that attribute in the generated `properties`, so the closed schema accepts the document it belongs to. Empty optional sections shall be omitted rather than emitted as empty mappings, and the serialization shall be deterministic so an unchanged bundle produces a byte-identical schema.

*Rationale:* Producers describe the reqmd block as data; the renderer owns the JSON-Schema envelope so every generated document is validated against exactly the attributes its producer emits, without anyone hand-writing a schema.

### SW-IMP-007: Python exchange helper
```reqmd
status: approved
package: reqmd_io
priority: Medium
trace:
  - SYS-IMP-002
```
The `reqmd_io` Python package shall provide dataclasses (`Bundle`, `Document`, `Item`, `Requirement`, `Section`) that serialize to the exchange format, with the format's hyphens and `omitempty`-equivalent behaviour (empty values omitted), and shall contain no Markdown or YAML logic. It shall be dependency-free and importable as `reqmd_io`; `Document.add(item, parent=<key>)` shall nest by key so a producer holding a flat table keeps a flat loop instead of assembling the item tree by hand. The repository shall ship a runnable example importer that reads a DOORS/codeBeamer CSV export into a bundle and maps a row-type column onto requirement versus section. Its test suite shall validate a generated bundle against the published `schema.json` when a JSON-Schema library is available, which proves the format is implementable without any Go code.

*Rationale:* Importer authors should not hand-build dictionaries and rediscover the format's edge cases, but a second renderer in another language would drift from the Go one; restricting the helper to serialization gives the ergonomics without the divergence risk.

### SW-IMP-008: Batched validation and status mapping
```reqmd
status: approved
package: exchange
priority: High
trace:
  - SYS-IMP-003
```
`exchange.Build` shall collect every violation of the exchange format in one pass and return them together as a `ValidationError` (at most 20 entries, each addressed by item path, in a stable order, with a trailing count when the cap was hit) instead of stopping at the first, so a producer fixes a batch. `--validate-only` shall run the same validation and report the document and file counts on stderr without reading or planning the output directory, and so shall need no `-o`. `--status-map "Source=reqmd"` shall translate a source status vocabulary, with one mapping per flag and the flag repeatable (no comma-separated form): a mapped value is used and added to the document's `x-reqmd.additional-status-values` when it is not a built-in, a value that already looks like a reqmd status passes through unchanged, and any other value falls back to `approved` while the original is preserved on the requirement as `x-reqmd.source-status` and the fallback is reported as a warning on stderr. The renderer shall read the bundle from the positional file argument, or from stdin when that argument is `-` or omitted, and shall require `-o <dir>` to render — refusing `-` because the output is a directory and never an implicit default, so a stray `schema.yaml` in the working directory cannot become the spec root. The process shall exit 0 when the documents were written or the bundle validated, 1 when the bundle's content is wrong, and 2 when the bytes could not be read or written or the invocation itself was wrong, so a caller can tell a broken bundle from an unusable environment.

*Rationale:* The format's value is that a third party can implement it; one-error-at-a-time feedback and an implicit knowledge of reqmd's status names are the friction that makes a contract unadoptable, while dropping a source status silently would lose what a reviewer needs.
