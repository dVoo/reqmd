
# reqmd System Features

## Document format and content model

How a requirement document is written and what a parse yields.

### SYS-FMT-001: Markdown requirement format
```reqmd
status: approved
priority: Critical
trace:
  - STK-GOAL-001
  - ASP-SR-001
  - ASP-SR-003
  - ASP-SR-020
```
Each requirement shall be authored as a Markdown heading of level 2 or deeper followed immediately by a fenced ` ```yaml reqmd ``` ` YAML block, then free-form prose. The fence info string shall be `yaml reqmd`, whose leading `yaml` tag gives the block YAML syntax highlighting in editors and on GitHub; the bare `reqmd` fence shall also be accepted, and the importer shall always write the highlighted form. The heading text is the requirement ID; an optional human-readable title may follow the ID after a colon and space (e.g., `## REQ-001: Login requirement`). A heading is a requirement exactly when its next AST sibling is a ` ```yaml reqmd ``` ` fence — requirement depth is not fixed, so any h2+ heading with an adjacent reqmd block is a requirement and its parent is the nearest enclosing requirement (SYS-CON-001 defines the headings that are not requirements). An optional `*Rationale:*` paragraph may follow the prose statement and is extracted from the body.

A level-1 heading can never be a requirement: a `reqmd` block under a level-1 heading is a parse error. In a document's first file the level-1 heading is the document title; in a later file of a multi-file document it becomes a top-level section carrying its title instead (SYS-CON-001).

*Rationale:* Detecting requirements by AST adjacency instead of a configured heading depth means documents may mix section headings and requirements at any depth, and a generated document needs no level convention. Nesting follows Markdown's native hierarchy, so sub-requirements express V-model decomposition without an explicit parent attribute.

### SYS-FMT-002: Built-in attribute system
```reqmd
status: approved
priority: Critical
trace:
  - STK-GOAL-002
  - ASP-SR-007
  - ASP-SR-013
```
The `reqmd` block shall support six built-in attributes — `trace`, `status`, `disposition`, `disposition-reason`, `version`, and `requires-trace-from` — that carry tool-level semantics in Pass 2 validation. Built-in attributes are injected automatically and must not be declared in `schema.yaml`. The parent-child relationship between requirements is structural (derived from the heading hierarchy in the parser), not an attribute — no `parent` built-in is needed. A document may additionally declare a project-defined `verify` attribute naming the verification method; an approved requirement carrying it is treated as a verification measure by the verdict checks (SYS-VAL-002).

*Rationale:* Separation of concerns: project-specific attributes go in `schema.yaml`; tool-level attributes are always available without schema boilerplate. Blocking redefinition prevents ambiguity. Keeping the parent relationship structural avoids redundant data — the heading hierarchy is the source of truth.

### SYS-FMT-003: Schema.yaml document configuration
```reqmd
status: approved
priority: Critical
trace:
  - STK-GOAL-003
  - ASP-SR-002
  - ASP-SR-009
  - ASP-SR-015
```
Each document directory shall contain exactly one `schema.yaml` that defines project-specific attributes using JSON Schema 2020-12 (YAML-serialized). The `$schema` key shall be the exact URI `https://json-schema.org/draft/2020-12/schema` (an optional trailing `#`), or absent — an absent or empty `$schema` means Draft 2020-12. Any other dialect (`http://`, draft-07, 2019-09, an unknown or a custom meta-schema) shall be a compile error, because validating a document against the wrong dialect silently changes what its keywords mean. The same rule shall hold below the document root: a nested resource that declares its own `$schema` shall be rejected unless it names Draft 2020-12 (an empty nested `$schema` included), because the library would otherwise honour the other dialect for that subtree while the document claims 2020-12 — a silently weaker rule set. `x-reqmd` shall likewise be rejected below the root of a document schema, because reqmd reads it once at the top level and accepting a nested copy would drop its type, document-id, id-prefix and status settings without a word. A schema whose composed `properties` declarations exceed the compiler's queue budget (50,000) shall be refused with the count and the limit named, because past it the JSON Schema compiler's queue scan turns compilation quadratic and a CI run would stall instead of reporting; a document schema keeps far below it. An optional `x-reqmd` extension block provides directory-level metadata (type, document-id, upstream, id-prefix, external, mandatory-disposition, requires-trace-from, ignore-status, additional-status-values, disjoint-check, imported-from). A schema that another schema reaches by canonical `$id` shall spell that `$id` exactly as the reference does: the registry matches the normalized string (a trailing `#` stripped) with no URL normalization beyond that, so a different case, a trailing slash or an unvendored host is a different id and the reference fails closed rather than resolving to a near match.

The `external: true` flag marks a directory as a proxy for artefacts originating outside authored reqmd specs (standards, architecture tools, test frameworks). Proxy directories suppress the untraced WARNING globally.

`x-reqmd.requires-trace-from` sets a document-wide default coverage expectation: a list of `document-id` or document-`type` tokens using the same vocabulary and resolver as the `requires-trace-from` attribute (token pattern `^[a-z0-9_-]+$`, path-like tokens rejected with the explicit unsupported-link message, duplicates rejected). Every requirement in the document that does not declare its own `requires-trace-from` attribute inherits this default; a requirement that declares the attribute overrides it entirely (no merging), and `requires-trace-from: []` opts that single requirement out of downstream coverage. A document without a default leaves its requirements on the generic boundary-inference fallback. The default is validated at schema compile time (an array of strings, or a single string); an empty default list means every requirement in the document expects no downstream coverage. Default tokens resolve exactly like per-requirement declarations (SYS-FMT-005).

The whole `x-reqmd` block shall be validated strictly when the schema compiles, failing the run with exit code 2 and a message naming the file and field: the block must be a map, every key must be one of the supported fields (an unknown key such as `document_id` is rejected rather than ignored; the removed `level` key is rejected with a message that it was renamed to `type`), `type`, `id-prefix`, `document-id` and `imported-from` must be strings (`type` and `document-id` matching `^[a-z0-9_-]+$` with path-like tokens rejected explicitly as unsupported), `external`, `mandatory-disposition` and `ignore-status` must be booleans, `upstream` must be a flat list of `document-id` or `type` tokens (omitted or empty is the strict top boundary, a map/object shape is rejected with the path-removal message, and path-like or duplicate tokens are rejected), `requires-trace-from` is validated as the same token list, and `disjoint-check` must be a string or a list of strings. A malformed field previously made the whole extension block unreadable, silently discarding `document-id`, `type`, `id-prefix` and the status and coverage declarations with it.

Export output filenames follow the convention `<dirname>-requirements.<ext>`, written alongside each document directory or into `-o <dir>` if specified. When two documents share a directory leaf name, the output name shall be disambiguated by the shortest unique run of parent path segments (`x-api-requirements.csv` and `y-api-requirements.csv`) instead of one silently overwriting the other, and every link inside a disambiguated export shall use the same resolved names.

*Rationale:* JSON Schema 2020-12 is a widely-supported standard with validators in every language. The `x-reqmd` block keeps reqmd-specific configuration in the same file without breaking standard JSON Schema validators.

### SYS-FMT-004: YAML frontmatter support
```reqmd
status: approved
priority: High
trace:
  - STK-GOAL-002
```
A `.md` file MAY begin with a YAML frontmatter block delimited by `---`. It SHALL be parsed as document metadata and SHALL NOT contribute a content-tree node or body prose. Metadata from the files of one document directory SHALL be merged with first-file-wins semantics. The `description` key SHALL be rendered as document-level prose below the document header in the HTML export. Frontmatter parsing must not interfere with requirement `attr`-block parsing within the same file, and a `---` thematic break further down a file remains body content.

*Rationale:* YAML frontmatter is the convention every Markdown toolchain uses (Jekyll, Hugo, GitHub Pages), so authors arrive expecting it to work; a document can then carry an abstract or a navigation hint without a separate file. Metadata is deliberately content-free: it never becomes a requirement, so it can never be traced, counted, or filtered. Document *configuration* stays in `schema.yaml`, the one manifest per directory that is validated at compile time (SYS-FMT-001).

### SYS-CON-001: Content tree — nothing dropped
```reqmd
status: approved
priority: High
trace:
  - STK-GOAL-003
  - STK-GOAL-005
  - ASP-SR-008
```
The parser shall capture the full document content as a content tree in which every heading is a node except the first file's level-1 document title, and every node is exactly one of two kinds: a heading followed by a `reqmd` block is a requirement; every other heading, and prose preceding the first heading, is a section. Whether a section behaves as a folder (has children) or as a leaf prose block shall be derived from its children at render time and never stored, so adding a subsection cannot change a node's kind. A level-1 heading shall never be a requirement: requirement headings shall be level 2 or higher, and a level-1 heading carrying a `reqmd` block is a parse error. Only one h1 may open a file: a level-1 heading that is not the first heading of its file is a parse error as well. The title exemption shall be narrowed to the document's first file: there the level-1 heading is captured as the document title and is never a content node, while in every later file of a multi-file document the leading level-1 heading is content and becomes a level-1 section node carrying its title, with the prose after it as that node's body and the file's `##` headings nesting beneath it. Prose, code blocks, and thematic breaks shall attach to the nearest open node's body. No content shall be dropped: leading prose, requirement-less files, and headings without attributes are all preserved as nodes.

*Rationale:* Requirements documents carry structure and narrative beyond requirement records. Dropping non-requirement content (as early prototypes did) made exported pages silently incomplete. The tree keeps document order and hierarchy faithful to the source so `ls`, `stats`, CSV, and HTML can render the document as written, not just its requirement subset.

### SYS-CON-002: Items in output commands
```reqmd
status: approved
priority: Medium
trace:
  - SYS-CON-001
```
Sections shall be visible in `ls` (a leading `Kind` column — `req`/`section` — with section rows showing heading text), `stats` (per-document item counts plus a kind breakdown), CSV export (a `Kind` column, rows in document order), and HTML export (collapsible folders for sections with children, plain blocks for leaf sections and the document preamble, and sidebar TOC entries). A section shall always be labelled by its own heading text, so a titled section — a later file's level-1 heading included — shows that title in `ls`, `stats` and the sidebar outline; an untitled section (the headingless document preamble) shall render as a plain block in the document view at its `sec-preamble` anchor but shall produce no outline entry, because an untitled section has nothing to label the entry with, while any children it has stay listed. Sections shall have no attributes and shall not participate in validation, trace checks or coverage. `--filter` shall prune requirements and keep a section only while it still leads somewhere: a section with surviving children is kept, a section whose children were all pruned is dropped (its prose introduced content the filter removed), a bare heading with neither prose nor rationale is dropped, and a section that never had children but carries prose or a rationale (a leaf information item, or the headingless document preamble) is kept. The prune rule is presentational only and shall not change the requirement set used by `check`, which stays requirement-scoped.

*Rationale:* Items are presentation, not specification: they carry no schema-validated data, so no graph check can attach to them. Keeping them out of validation prevents noise while still rendering the authored document faithfully.

## Validation and checks

What is validated, which checks run over the tree, and how findings are scoped and suppressed.

### SYS-VAL-001: Multi-pass validation pipeline
```reqmd
status: approved
priority: Critical
trace:
  - STK-GOAL-003
  - STK-GOAL-005
  - ASP-SR-004
  - ASP-SR-005
  - ASP-SR-006
  - ASP-SR-008
  - ASP-SR-011
```
The validation pipeline shall execute four passes in this order: Parse (goldmark AST), Pass 1 (JSON Schema validation with built-in injection), Graph build (pure Go in-memory adjacency with three sub-passes: node creation, trace-edge building, parent-child edge building), and the graph check pass, which reports this catalog (check code, severity, condition):

- `broken-ref` (WARNING for a `trace` target; ERROR for an unresolved `format: item-ref` value, with the attribute field named) — a referenced target does not resolve.
- `duplicate-id` (ERROR) — two requirements claim the same ID; the first definition wins.
- `duplicate-document-id` (ERROR) — two documents claim the same document-id; the first definition wins and references through the losing id are reported as broken.
- `doc-token-collision` (ERROR) — a declared `document-id` equals a declared document `type` anywhere in the loaded tree; the document-id and type namespaces must be strictly disjoint.
- `circular` (ERROR) — the trace graph contains a cycle.
- `untraced` (WARNING) — no inbound reference, and the requirement is neither at a root or leaf boundary nor a sub-requirement.
- `no-downstream` (WARNING) — no outbound reference, and the document is not at a root boundary. A document at the top of the V-model has no upstream to trace to, so demanding an upstream reference there would be unactionable.
- `missing-coverage` (WARNING) — a declared or inherited coverage expectation is unmet; the message names the ignored draft downstreams, if any.
- `unknown-coverage-source` (WARNING) — a `requires-trace-from` token resolves to neither a declared `document-id` nor a declared `type`; a fuzzy did-you-mean hint is appended when a close declaration exists.
- `unknown-upstream` (WARNING) — an `x-reqmd.upstream` token resolves to no declared `document-id` or `type`; reported per document with a fuzzy did-you-mean hint. An unknown token never suppresses `undeclared-upstream`.
- `undeclared-upstream` (ERROR) — a cross-document trace edge targets a document not matched by any token in the source document's `x-reqmd.upstream`. Same-document traces are always allowed, omitted or empty `upstream` is a strict top boundary, and section nodes, synthetic documents and synthetic/result nodes are skipped. Blamed on the source requirement and suppressible via `reqmd-suppress` or `--ignore`.
- `disposition-reason` (WARNING) — a non-`implemented` disposition carries no reason.
- `mandatory-disposition` (ERROR) — a document with `mandatory-disposition: true` has a requirement without a disposition.
- `id-prefix` (ERROR) — an ID does not match its document's `id-prefix`, or two documents claim the same prefix.
- `version-pin` (ERROR for trace pins, WARNING for `format: item-ref` pins naming the field) — a `~N` pin disagrees with the upstream's `version`; findings of either direction (`outdated` and `predated`) are dropped by `--ignore version-pin`.
- `missing-verdict` (WARNING) — an approved verification measure has no result.
- `failing-verdict` (ERROR) — a measure's rolled-up evidence is `fail`.
- `disjoint-attribute` (ERROR) — a trace link connects requirements with no overlapping value for a disjoint-checked attribute.
- `unbound-result` (WARNING) — a loaded verification entry declares `x-reqmd` but binds to no requirement; dropped by `--ignore unbound-result`.
- `verdict` (INFO) — the rolled-up outcome of a measure that has evidence; never affects the exit code.

Graph construction shall run concurrently with Pass 1 validation — it only reads the parsed tree — and its result shall be consumed after Pass 1 completes, so graph checks still run after validation.

Every finding shall carry one of the stable machine-readable codes listed above (the verification, disjoint-attribute and result-binding findings add `version-pin`, `missing-verdict`, `failing-verdict`, `verdict`, `disjoint-attribute` and `unbound-result`), surfaced as the `code` field of JSON output, so tooling can gate on a code instead of matching message text.

ERROR-level results shall produce exit code 1. WARNING and INFO results shall not, except that `--strict` promotes every WARNING-level result to a failing exit code: a check that only produces warnings (an incomplete tree, an unresolved reference) must not report success in CI. The JSON summary shall report `"strict": true` when the gate is active. A command that cannot run — an unusable flag value such as a `--schema-dir` naming a directory that does not exist, an unreadable root, or a tree in which discovery finds no `schema.yaml` — shall exit 1 as well, and that code shall never be a verdict on the requirements: nothing was validated, and the message names the directory, the root or the missing schema, so a caller can tell a broken invocation from invalid requirements. A schema *directory* that cannot be indexed belongs to that same exit-1 class, not to the exit-2 parse-error class: a file in it that is not valid YAML, or one `$id` declared by two files, fails while the invocation's one registry is being built, before any document is validated, so it is a broken input to the run (the message names the file) rather than a finding about a document. A document's `schema.yaml` that does not compile — including a `$ref` whose target does not compile — stays the per-document PARSE ERROR row and exit 2, because the rest of the tree is still reported and only that document is unvalidated.

A file that cannot be read or parsed — broken `reqmd` YAML, unclosed frontmatter, an unreadable file, a `schema.yaml` that does not compile for that document — shall be collected as a PARSE ERROR row rather than aborting the run: every tree-reading command (`check`, `ls`, `stats`, `export csv|html|json`, `repin`) prints its normal output for the files that did parse and then exits 2, and `check --json` always emits exactly one JSON object carrying `parse_errors` and `exit_code: 2`. `export json` is the exception in what it writes: it is all-or-nothing, so a run with a parse error writes no table at all and exits 2, because a warehouse loader that trusts a complete-looking snapshot must never ingest one that was read only in part. The resident session (`watch`, and `serve` on the same session) shall survive a broken file at startup: it reports the failure and keeps running, and a session that has started never exits non-zero — one that cannot start at all (an unusable `--schema-dir`, an unreadable root, a `--filter` that does not compile against the schemas on disk) exits 1 like any other command that cannot run.

The summary counters shall be self-consistent. `total` counts distinct requirement IDs per document, so a duplicated ID is one requirement, not two, and `valid + invalid == total` by construction: a requirement carrying any ERROR-level finding (schema or graph) is invalid exactly once, and document-level findings or findings for an excluded requirement cannot inflate the tally. A document whose `schema.yaml` failed to compile is listed with its requirement rows but makes no validity claim: it is counted in neither `total` nor `valid`/`invalid`, its JSON requirement rows omit the `valid` field, and the text report marks each row `not validated`.

Document discovery follows a recursive tree walk: every directory containing a `schema.yaml` is a document directory; all `*.md` files in that directory (non-recursive) are parsed against that directory's schema. A directory named `.reqmd` and every schema directory of the invocation's registry (the explicit `--schema-dir`/`REQMD_SCHEMA_DIR` directories and the auto-discovered `.reqmd/schemas` ones, absolute and with symlinks resolved) are skipped, so a `schema.yaml` inside a vendored schema directory is a shared definition and never a document. The skip set shall compare on the resolved absolute paths of both sides, so it excludes the same directories whatever spelling the root was given — a relative path, `.`, or an absolute path — instead of only for an absolute root. Symlinked document directories — and a symlinked `--results` directory — are followed with a cycle guard, so a link to a directory outside the root is discovered once instead of being skipped or walked forever. A `*.md` or `schema.yaml` entry that is not a regular file (a FIFO, a device) shall be rejected as a parse error naming the file instead of being opened and blocking the run, and a `*.md` symbolic link whose target does not exist shall name itself and its target (`broken symlink -> <target>`) rather than reporting a bare stat failure. A directory holding `*.md` files but no `schema.yaml` is not a document and validates nothing, so `check` shall name it on stderr as a warning — the report and the exit code are unchanged, because the omission is the author's configuration, not a validation finding. The schema `$id` is resolved against a `file://` base URI that is escaped, so a directory name containing `#`, `%`, `?` or a newline cannot truncate or mis-resolve it. A relative `$ref` may climb out of the inspected subtree — a document may compose `../../schemas/base.yaml` — but never out of the repository: a compilation is confined to the repository root found walking upward from the schema's directory for `.jj`/`.git`, else to the inspected tree root, else to the schema's own directory, plus every schema directory of the registry, and a file reference that resolves outside it (comparison on symlink-resolved paths) shall be rejected with the reference, the boundary and the remedy named, so a composed tree can never read a file elsewhere on the machine.

Properties come from the compiled schema, so a property a composed base declares is part of the document's attribute universe: the columns of `ls` and CSV, the groups of `stats`, the attribute menus of the HTML export, the `--disjoint-check` names, and a legal name in a strict `--filter`. Every tree-reading command compiles the schema (a schema that does not compile is a parse error and exits 2), so the attribute universe, the column order and the validation rules can never disagree about the same document. A required name binds when the node that declares it applies to every requirement (the root and everything reached through `allOf`/`$ref`), while a property reached only through `anyOf`, `oneOf`, `if`, `then` or `else` is registered but never required. A name a schema lists in `required` without a `properties` entry is likewise part of the universe, flagged required and stating nothing about its value. Property metadata shall follow the composition instead of assuming it. A property's own declaration, its `allOf` branches and its `$ref` all apply to every value, so they intersect: types intersect (keeping the first declaration's order), enums intersect (comparing values as JSON, so `1` and `1.0` are one value), a stated `const` is intersected with a stated `enum`, an enum is pruned to the values its type admits, and `number` intersected with `integer` is `integer` with the result kept a set. A `$defs` entry shared by two union branches is projected for each branch, so the union never mistakes a branch for one that states nothing. `anyOf`, `oneOf` and a two-sided `then`/`else` — one where the `if` and both branches are present — are alternatives, so they union; and a union states a type or an enum only when *every* branch states one, because a branch that says nothing allows anything and a constraint the schema does not enforce would be read as fact by `baseline diff`. `items` follows the same rule one level down: it is stated only when every branch states one, and never when the array declares `prefixItems`, whose `items` constrains only the elements after the tuple prefix. An `if` is a condition and never narrows, so it contributes property names only, and a one-sided `then` or `else` contributes names only too, because the values it does not cover stay unconstrained. A `required` list reached only through an alternative branch is understated — the name is registered but never required — and never invented. An outer `title`/`description`/`default` wins over an inherited one, and the walk terminates on a cyclic `$ref`.

Properties are ordered in `ls`, `stats`, CSV and the HTML export as: the leaf schema's own property keys in the order the file authored them, then the names only a composed schema contributes, alphabetically, then the built-in attributes in their display order.

The untraced check is suppressed for sub-requirements (`IsChild` flag set during graph construction), as their parent relationship provides the necessary trace context. A per-requirement check may be suppressed for a requirement (SYS-SUP-001); a document-level finding (`duplicate-document-id`, `doc-token-collision`, `unknown-upstream`) belongs to no single requirement, so only `--ignore` drops it.

Heading nesting is structure, not a trace reference. The parent edge is derived from the heading hierarchy, so it can never dangle (there is no `missing-parent` finding to report), it never participates in the `circular` or `disjoint-attribute` checks, and it never satisfies a `requires-trace-from` expectation — only a declared `trace` reference does that. Conversely, trace references resolve by document-id: an unqualified reference to an ID that several documents declare is resolved, not reported as ambiguous (a clash surfaces as `duplicate-id` on the declaring requirement), so the tool emits no ambiguity error.

The disposition workflow is defined as:
- No `disposition` set, or `disposition: implemented` → the requirement is subject to the coverage and boundary rules like any other.
- Any other value (for example `deferred` or `rejected`) → `disposition-reason` is REQUIRED (SYS-CHK-003), and the outcome-gated verification checks treat the requirement as not expecting a result yet.

Downstream trace expectations are governed by `requires-trace-from` and by per-requirement suppression (SYS-SUP-001), never inferred from `disposition`: `requires-trace-from: []` is the explicit opt-out.

Explicit `reqmd:trace <symbol>` directives are resolved and validated by `reqmd-code` at extraction time (SYS-IMP-001), before a bundle exists; this pass validates the emitted requirement-ID references.

Defining a reserved built-in attribute in `schema.yaml` produces a compile-time error — in the root `properties` and in every object subschema the root is composed of (`allOf`, `anyOf`, `oneOf`, `then`, `else`, and the `$ref` targets they resolve to), because those narrow the injected definition. An `if` subschema is a condition, not a redefinition, so conditioning on a built-in (`if: {properties: {status: {const: review}}}`) is legal.

The following diagram shows the pass order and where graph construction overlaps Pass 1:

```mermaid
flowchart TD
    DISC["Recursive walk: every dir with schema.yaml"]
    DISC --> PARSE["Parse *.md in a worker pool of runtime.NumCPU()"]
    PARSE --> TREE["Content tree, files merged in file order"]
    TREE --> P1["Pass 1: schema compile and validate (worker pool)"]
    TREE --> GN["graph.New (concurrent with Pass 1)"]
    P1 --> P2["graph check pass: CheckResults (concurrent groups, sorted order)"]
    GN -.->|joined after Pass 1| P2
    P2 --> REP["reporter: text or JSON report"]
    REP --> EXIT["exit code: 0 valid, 1 error, 2 parse error"]
```

*Rationale:* The pass order ensures each stage has complete information. Parse must finish before validation; the graph must be built before trace checks; all results are collected before reporting. Because graph construction only reads the parsed tree, it may overlap Pass 1 validation without changing what either stage sees; its result is consumed afterwards, which preserves report order and error precedence (parse and schema errors first). Three sub-passes within graph construction guarantee deterministic node initialization before edges are wired.

### SYS-CHK-004: Resident incremental re-checking
```reqmd
status: approved
priority: High
trace:
  - STK-GOAL-002
  - STK-GOAL-005
  - ASP-SR-004
  - ASP-SR-008
```
`reqmd watch` shall keep the whole parsed tree resident and re-check it after every file change, so a save produces feedback without re-reading, re-parsing or re-validating the rest of the tree. Re-parsing shall be scoped to the file that changed, and a change whose bytes are identical to the resident copy (an editor touch, a duplicate event, an atomic save that produced an identical file) shall cost one read and no work. The interactive session shall never drop documents out of the check: every cycle shall run the complete Pass 1 validation and the complete graph check pass over the whole tree, so a cross-document trace reference resolves exactly as in a cold run. `--strict`, `--results`, `--filter`, `--relaxed-filter`, `--ignore` and `--disjoint-check` shall apply unchanged; a session that has started never exits non-zero, because a developer who is watching is about to fix what it reports, while one that cannot start at all (an unusable `--schema-dir`, an unreadable root, a `--filter` that does not compile against the schemas on disk) exits 1 like any other command that cannot run. A file that is already broken when the session starts shall not end it: the error is reported every cycle until the file is fixed, exactly as in a cold run. A cycle that cannot be applied at all (a `--filter` that no longer compiles once a schema is repaired, a schema directory that cannot be indexed) shall fail as a whole rather than publish a tree it could not check: the report keeps the last successful cycle's content and counts, the `--json` error event carries `exit_code: 1`, publishes no report (so its requirement, error and warning counts are 0 by construction) and carries the failure in its message field, the session stays alive and never evaluates the tree unfiltered, and the next cycle re-reads the whole tree so it converges on what a cold `check` reports.

The watcher shall collect the changed paths across a configurable debounce window (`--debounce`, default 200 ms) and deliver them as a batch, so a burst of events causes one cycle. Events produced by an atomic save — writing a temporary file and renaming it over the target — shall be treated as a change of the target file, and editor scratch and backup files shall be ignored. File deletion and a new document directory shall be handled without a full restart of the session, and an event-queue overflow shall force a full re-read so that no edit can be lost. The schema registry shall be rebuilt on every full re-read and on any event inside a `.reqmd` directory or a known schema directory, so a vendored schema directory that appears while the session runs is indexed, and the watch set shall follow the compiled dependency set, so repointing a schema at another vendored directory starts watching that directory. Both shall hold for a session opened on a relative root exactly as for an absolute one: the registry's directories, the watched directories and the changed paths a batch reports are compared on resolved absolute paths, so one spelling of the root cannot make an event unrecognisable. The `.reqmd` directories of the upward discovery walk and their parents shall be watched one directory at a time (never walked: the chain reaches the VCS root), and every applied batch shall re-check which `.reqmd/schemas` directories a registry rebuild would discover, so a schema directory that appears above the watched root or under an existing `.reqmd` is indexed without a restart and without waiting for an unrelated edit. A schema that stops compiling shall leave no schema-derived state behind — its property projection, its x-reqmd identity block and its compilation — so the resident report carries exactly the findings a cold run over the same tree produces. When the platform watcher is unavailable the session shall fall back to polling that reports the exact changed paths.

The cycle output shall report the number of changed *documents* — a cycle that re-reads several files of one document counts it once, and a results-only cycle reports `results` instead of a document count — together with the elapsed time and the error and warning counts, followed by the currently active findings. With `--json` the session shall emit one newline-delimited event per cycle, so an editor integration can show status without parsing the human-readable report.

`reqmd serve` shall run on the same resident session, so the preview reports Pass 1 schema validation errors as well as graph findings, re-checks on save, and re-renders only the pages whose document changed, rendering a page on request rather than rebuilding the whole preview.

*Rationale:* A full-tree run at a few hundred thousand requirements takes seconds, which is too slow to sit inside an edit loop, and checking a subtree instead is unsound: trace references cross document boundaries, so a partial tree reports false coverage. Keeping the complete tree resident makes the fast path and the correct path the same path. Memory is the price, and it is bounded by the tree (a 100k-requirement corpus is a few hundred MB), which is why the session drops prose it never renders.

### SYS-VAL-002: Verification result ingestion and outcome-gated checks
```reqmd
status: approved
priority: High
trace:
  - STK-GOAL-005
  - ASP-SR-006
```
The `check` and `serve` commands shall accept a repeatable `--results <path>` flag that loads ephemeral verification results from CTRF JSON reports (automated tests) and manual-results markdown directories (review, inspection, analysis). Each path is auto-detected: directories are walked (a symlinked results directory is followed, with a cycle guard), `.ctrf.json` and CTRF-shaped `.json` files are parsed as CTRF, subdirectories with a `schema.yaml` are loaded as manual results via the standard document pipeline, and non-CTRF files are skipped silently. Single files are parsed as CTRF.

Results are loaded per invocation and are not persisted in the spec repo. CTRF test entries map to verification measures via the `x-reqmd.id` extra field (with optional `~N` version pin). CTRF `status` maps to a reqmd `outcome` (`passed→pass`, `failed→fail`, `skipped→skipped`, `pending|other|flaky→inconclusive`). Manual results carry `x-reqmd.outcome`, `x-reqmd.verifier`, `x-reqmd.evidence`, `x-reqmd.verified-at`, and `trace: [MEASURE-ID]`. `x-reqmd.verified-at` shall accept an RFC 3339 date-time (the canonical form, matching CTRF `stop`) or a bare `YYYY-MM-DD` date, which means midnight UTC. Across all inputs, the latest result per (measure, case) wins by timestamp; two results binding the same measure at the same `stop` timestamp are merged fail-wins — fail beats inconclusive, skipped and pass — so the verdict does not depend on the order of `tests[]` in the report. CTRF `start` and `stop` shall be read as millisecond epochs and a fractional value (a reporter emitting epoch seconds such as `1741000000.5`) shall be truncated rather than aborting the run, because one odd timestamp must not discard every result in the report.

Each merged result is synthesized as a pseudo-requirement (`RESULT:<measure>`, or `RESULT:<measure>#<case>` for a case-keyed result, with `trace: [MEASURE-ID~N]`, `x-reqmd.outcome: <verdict>`) appended to the document slice before graph build. Result attributes are tool-owned and namespaced under `x-reqmd.*` so they never collide with authored schema attributes. Two outcome-gated checks run when result nodes are present: `missing-verdict` (approved measure with no result, WARNING, suppressible) and `failing-verdict` (latest result is fail, ERROR, suppressible). The existing `version-pin` check applies to result→measure traces, reusing stale-verdict detection with no new logic. Draft measures are skipped by `missing-verdict`.

CTRF entries may additionally carry `x-reqmd.case`, `x-reqmd.verifies`, and `x-reqmd.description` so a run binds through an explicit test case: `id` alone attaches the result directly to a measure; `case` + `verifies` (or `verifies` alone, keyed by the normalized `(suite, name)`) synthesizes a test case whose `trace` edges target the verified requirements and whose body is the `description`. Results merge latest-wins per (measure, case) by CTRF `stop`. Outcome-gated checks roll up a measure's evidence over its own results and its approved downstream test cases (authored or synthesized) with strict aggregation (any fail → fail, else inconclusive → inconclusive, else skipped → skipped, else pass); draft downstream cases are reported as ignored, and deferred/rejected measures are exempt. `check` drops `unbound-result` warnings for entries that declare `x-reqmd` but bind to nothing with `--ignore unbound-result`; instrumented entries binding nowhere surface as broken references.

A measure whose evidence set is non-empty additionally emits an INFO `verdict` result naming the rolled-up outcome, so a clean run with `--results` is visibly distinct from a run without results. Findings attributed to result nodes are grouped in a verification-results section of the text report and in a `results` array of the JSON report.

*Rationale:* reqmd traces the left side of the V-model (stakeholder → system → software → test specs) but could not represent the right side: verification *results*. Every ASPICE BP that says "record the verification results including pass/fail status and evaluate" was unrepresentable. The `status: draft|approved` axis is a lifecycle gate, not a verdict — an approved, implemented test can still fail. Ephemeral results keep CI run-to-run churn out of git and `baseline diff`, while the outcome-gated checks close the V-model right side by enforcing that every approved measure has a passing latest verdict.

### SYS-CHK-003: Disjoint-attribute consistency check
```reqmd
status: approved
priority: Medium
trace:
  - STK-GOAL-003
  - ASP-SR-005
  - ASP-SR-011
```
The `check` command shall accept a repeatable `--disjoint-check <attr>` flag (and the equivalent `x-reqmd.disjoint-check` key in `schema.yaml`, string or array) that, for every trace link, verifies that the source and target requirements have at least one overlapping value for the named array-typed attribute. A zero intersection shall produce an ERROR (`disjoint-attribute`); an empty or absent value is exempt ("applies to all"). The check shall be suppressible per requirement via `reqmd-suppress: [disjoint-attribute]`. Every configured name shall be validated against the tree's compiled attribute universe: a name no schema declares, or one every declaring schema types as a non-array, shall be a startup error rather than a check that compares nothing and passes. That validation shall be skipped when any schema in the tree failed to compile, so the schema's own parse error (exit 2) is reported instead of being masked by a name the uncompilable schema would have declared — the same rule `--filter` follows.

*Rationale:* Attribute-consistency gates capture cross-cutting invariants that pure trace-structure checks miss — e.g. "a trace link may only connect two requirements that share a product variant or a safety level". They turn a manual review convention into an enforceable CI check with a single flag, without adding a new built-in attribute.

### SYS-STS-001: Requirement status lifecycle
```reqmd
status: approved
priority: Medium
trace:
  - STK-GOAL-003
  - STK-GOAL-005
  - ASP-SR-006
  - ASP-SR-008
```
`status` shall be a built-in attribute with enum `[draft, approved]`; a missing `status` shall default to `approved` (silently). Only `approved` requirements shall count as upstream coverage providers — a `draft` requirement referenced by a `trace` shall NOT satisfy a `requires-trace-from` expectation. Schemas may extend the enum via `x-reqmd.additional-status-values` (lowercase-only values, no built-in collision, no duplicates) or opt out of the lifecycle per document via `x-reqmd.ignore-status: true` (all requirements become coverage providers; the status filter is hidden in HTML export). When a missing-coverage message is produced and at least one inbound was filtered by the status gate, the message shall report how many draft downstreams were ignored, counting each draft downstream once and only those declared by the document the unmet token names — so a second expectation, or a draft in an unrelated document, cannot inflate the count.

*Rationale:* A lifecycle axis distinct from `disposition` lets teams keep in-progress requirements in the spec without letting them (falsely) satisfy coverage. Draft requirements remain traceable and validated, but cannot close a coverage expectation until promoted to `approved`.

### SYS-SUP-001: Check suppression
```reqmd
status: approved
priority: Medium
trace:
  - STK-GOAL-003
  - ASP-SR-008
```
Any requirement may declare a `reqmd-suppress: [<check-code>]` attribute listing graph checks to suppress for that requirement. The suppressible codes are `broken-ref`, `circular`, `untraced`, `no-downstream`, `undeclared-upstream`, `requires-trace-from-coverage` (opts out of the whole coverage expectation), `missing-coverage`, `unknown-coverage-source`, `disposition-reason`, `mandatory-disposition`, `id-prefix`, `version-pin`, `missing-verdict`, `failing-verdict`, and `disjoint-attribute`; the INFO `verdict` line is never suppressed because it is not a finding. Suppressed checks shall emit no result for the declaring requirement, in all commands that run graph checks. A document-level finding (`duplicate-document-id`, `doc-token-collision`, `unknown-upstream`) is not per-requirement suppressible: it belongs to the document, so only `--ignore` drops it. A derived requirement that has no upper-level parent shall either name its originating analysis or architecture document in its upstream tokens or suppress `untraced` with a `*Rationale:*` paragraph explaining the derivation.

*Rationale:* Not every check applies to every requirement; a deliberate, documented exception should not fail CI. Suppression is per-requirement and opt-in, so the default remains strict — an exception is visible in the source and auditable in review.

### SYS-FIL-001: Generic attribute filtering
```reqmd
status: approved
priority: Medium
trace:
  - STK-GOAL-003
  - STK-GOAL-005
  - ASP-SR-005
  - ASP-SR-008
  - ASP-SR-018
```
The `check`, `ls`, `stats`, `export csv`, `export html`, `export json`, and `baseline diff` commands shall accept a `--filter "<expr>"` flag that scopes the operation to requirements matching an expression evaluated against the requirement's attributes plus the built-in `id`, `title`, `status`, `disposition`, `trace`, and `version` variables. `serve` shall take no filtering flag: the live preview always contains the whole tree and the HTML viewer scopes itself from URL state. Expressions shall be compiled once at startup into bytecode, and compile-time validation shall reject expressions referencing attributes not declared in any `schema.yaml` (global typo check). A requirement that lacks a referenced attribute — whether a project attribute or an absent built-in such as `status` — shall evaluate it as nil and be excluded by the comparison rather than aborting the run, so a documented expression like `version > 3` works over a tree where only some requirements are versioned, and `status == nil or status == "approved"` selects the default-approved ones. The negated membership test needs parentheses around the comparison (`not ("Sport" in variant)`); the unparenthesised `not "Sport" in variant` is a compile error because `not` binds to the string.

Those commands and `baseline diff` shall also accept `--relaxed-filter`, which shall downgrade the typo check to a warning and admit any attribute actually present on a requirement even when no schema declares it, so an attribute set used in reqmd blocks without a schema change remains filterable. `baseline diff` compiles its filter once over both snapshots (and warns once), so filtering on an attribute that only the newer ref introduces works without a per-ref flag.

Coverage, verdicts and findings shall be evaluated strictly within the filtered subset, in both directions: a filtered-out requirement cannot satisfy the `requires-trace-from` expectation of a filtered-in requirement, so filtered-out requirements do not cause false coverage failures, and a finding that belongs to a filtered-out requirement shall not appear in the report, the counts, or the exit code (nor fail a `--strict` run). The graph is always built from the full tree so trace refs to filtered-out requirements still resolve; only per-requirement checks and coverage are scoped, and a rendered link to a filtered-out requirement is marked as excluded rather than broken. One filtered view shall serve every consumer — `check`, `ls`, `stats`, the exporters and the resident session — including which declaration of a duplicated ID the view keeps, so no two commands can disagree about what is in view.

*Rationale:* Large specs make full-tree review and incremental CI expensive. Attribute filtering lets teams scope `check`, exports, and diffs to the slice of the tree that a change touches, without losing the ability to resolve traces globally. Rejecting undeclared attribute names at compile time catches typos before they silently match nothing (with `--relaxed-filter` available where a tree intentionally carries informal attributes), and filter-aware coverage (RFC §3.2) keeps filtered-out requirements from causing false failures.

## Tracing and coverage

The trace model itself and the coverage expectations derived from it.

### SYS-TRC-001: Upstream-only trace model
```reqmd
status: approved
priority: Critical
trace:
  - STK-GOAL-005
  - ASP-SR-004
  - ASP-SR-007
  - ASP-SR-009
  - ASP-SR-011
  - ASP-SR-013
  - ASP-SR-017
  - ASP-SR-020
```
The trace model shall be upstream-only: each requirement declares its parent(s) via the `trace` attribute. Downstream links are derived automatically when the graph is built across all documents. The tool shall also support trace pinning via a `version` integer attribute and an optional `~N` suffix on trace values (e.g., `SYS-042~3` means "fulfills SYS-042 version 3"). Versions and pins are compared as unbounded integers: a `version` of `3000000000` and a pin of `~3000000000` are reported and compared exactly, with no 32-bit ceiling. Additionally, sub-requirements receive an automatic parent-child edge from the heading hierarchy during graph construction — no manual `trace` attribute is needed for the parent link, and that edge is structure rather than a trace reference (it neither creates a `circular` or `disjoint-attribute` finding nor satisfies a `requires-trace-from` expectation). V-model boundaries are inferred from document topology expressed by declared `x-reqmd.upstream` tokens: a document with no upstream tokens (or `external: true`) is a root boundary and suppresses untraced warnings, while a document not resolved as an upstream target by any other distinct document (the bottom of the V) suppresses both no-downstream and generic untraced warnings; an unresolved upstream token does not make a document a root.

Trace values may reference either an authored requirement ID (`SYS-042~3`) or a generated source-proxy ID (`<id-prefix><package>-<Symbol>-<7hex>`, optionally `document-id/`-qualified and `~N`-pinned). Both resolve through the same graph; the built-in trace pattern admits both forms, and an authored ID must end in a digit tail to be a valid trace target — `SYS-001-A` can be declared as a requirement but can never be referenced, because the pattern ends in `-[A-Z]*[0-9]+`.

A qualified trace reference names a `document-id`: `software/STK-001` resolves to STK-001 in the document that declares `document-id: software`, so the result does not depend on how the root path was spelled (absolute, relative, or containing `.`/`..` segments). Unqualified references (`STK-001`) resolve when the ID is unique in the graph. Reference resolution never reports ambiguity: an unqualified reference to an ID declared by several documents resolves, and the clash is reported by `duplicate-id` against the declaring requirement.

*Rationale:* Upstream-only declarations avoid redundancy — if every child names its parent, the full chain is determined without any requirement also listing its children. Version pinning lets PR reviewers detect upstream changes since the trace was last validated. Auto-edges for sub-requirements ensure decomposition hierarchy is always present without manual attribute maintenance. V-model boundaries are inferred from declared upstream tokens (document-id or type), eliminating per-requirement boilerplate and directory-path coupling.

Schema properties declared with JSON Schema `format: item-ref` express horizontal links between requirements (for example `depends-on` or `superseded-by`). An item-ref value uses the same reference grammar as `trace` — a bare ID, a `document-id/ID` qualifier and/or a `~N` version pin — and may be a scalar string, an array of strings, or nested inside object properties (a literal dotted key and a nested YAML map both resolve to the same field segments). Item-ref links are deliberately not trace edges: they are excluded from outbound upstream enforcement, `requires-trace-from` coverage, cycle/circular checks, `--disjoint-check`, vertical HTML document chains and verdict rollup. An unresolved item-ref value produces `broken-ref` at ERROR naming the field; an outdated or predated item-ref pin produces `version-pin` at WARNING naming the field; `repin` rewrites top-level scalar and array item-ref pins (nested-object YAML repin is deferred). In HTML a referenced value renders as a forward link with pin/stale/broken state and the target card shows reverse backlinks grouped by field; item-ref values remain searchable attribute values.

### SYS-FMT-005: Document-type trace coverage
```reqmd
status: approved
priority: High
trace:
  - STK-GOAL-005
  - ASP-SR-004
  - ASP-SR-020
```
A `requires-trace-from` token shall name either a `document-id` or a document `type`. Tokens are deduplicated, so naming the same source twice is one expectation and produces at most one finding. A document-id token resolves to the exact document declaring that id; a type token resolves to every document declaring that type. Multiple tokens in a list are ANDed (each must be satisfied), while documents sharing a type are ORed (an approved inbound from any one of them satisfies that token) — covering a V-model layer without listing each `document-id`. A token that matches neither a declared document-id nor a declared type shall produce an `unknown-coverage-source` WARNING with a fuzzy did-you-mean hint. Coverage tokens inherited from the `x-reqmd.requires-trace-from` document default (SYS-FMT-003) shall resolve identically: a requirement inheriting the default is subject to the same per-token checks, status gate, and filter-awareness as one declaring the tokens in its own `requires-trace-from` attribute. Because the `document-id` and `type` namespaces are globally disjoint (SYS-VAL-001 `doc-token-collision`), a token can never be ambiguous between the two selectors.

*Rationale:* Multi-document layers (e.g. several `system-requirements` directories owned by different teams) otherwise force every coverage expectation to enumerate every document-id. Type-typed coverage makes the V-model layer itself a first-class coverage target and stays robust as documents are added or removed within a layer, while an explicit document-id remains available when a specific document is mandatory.

## Exports and reporting

The artefacts reqmd produces for reviewers and for reporting platforms.

### SYS-HTM-001: Standalone HTML export
```reqmd
status: approved
priority: High
trace:
  - STK-GOAL-004
  - ASP-SR-010
  - ASP-SR-016
```
The HTML exporter SHALL produce a standalone page per document directory plus a project home page (`index.html`), with all requirement attributes, rendered prose, trace navigation, hierarchical document structure, and theme customization. Every rendered link SHALL be relative to the page that carries it — including the breadcrumb back to the home page, which is a page-relative `index.html` href — so an exported tree works from the filesystem, from a subpath, and from any host that is not the export root. The export SHALL require no network access at any point: the stylesheet and client controller are embedded, and no CDN script is loaded — with one deliberate exception, a page that contains a `mermaid` diagram loads the pinned Mermaid runtime so the diagram can be rendered in the browser (see SW-EXP-004). A page that rendered no diagram SHALL load no external script at all, so the exception reaches only the pages that need it. Every other page SHALL be complete without network access.

The page chrome SHALL consist of a compact sticky app bar (brand, document breadcrumb, view switcher, outline toggle, theme toggle), a collapsible, user-resizable sidebar outline with scroll-spy highlighting, and a single sticky search-and-filter toolbar. Attributes present on a requirement but declared in no `schema.yaml` SHALL still be rendered, marked as undeclared.

Each document page SHALL server-render a **Document** view (requirement cards with body and progressive disclosure for rationale, attributes, evidence, and traces) that remains fully readable without JavaScript. It SHALL additionally offer a **Table** view (dense sortable grid with a column chooser, type-aware sorting, and expandable rows), a **Trace** view (selected-requirement explorer with upstream/downstream neighbourhoods and a size-bounded full matrix), and a **Coverage** view (actionable exception lists for missing coverage, missing verdicts, failing verification, unresolved references, and stale version pins). The analytical views SHALL render on demand from one shared view model; the page SHALL NOT emit hidden Table, Matrix, or Dashboard DOM that the reader cannot see.

Coverage state SHALL be derived from the same graph analysis `reqmd check` runs — approved coverage providers, `requires-trace-from` expectations, and the status gate — and SHALL NOT be inferred from the presence of a trace link. Verification totals SHALL include `no verdict` as a first-class outcome and divide by all eligible approved measures, not only requirements that already have a result.

Every view, count, aggregate, and outline SHALL use one filtered requirement set derived from the search query and attribute filters. The filter state SHALL round-trip through the URL using repeated `f=<attr>:<value>` parameters, preserving explicitly empty filter sets and arbitrary attribute values. Opening a `#REQ-ID` deep link SHALL select the Document view and reveal the target.

The page SHALL provide a keyboard-driven command palette (⌘K / Ctrl+K) with focus trapping, a keyboard-shortcut help overlay; view controls SHALL expose accurate pressed states and shortcuts SHALL ignore modified keystrokes while typing. The palette SHALL search every document, not only the open one (SYS-HTM-002), and SHALL offer a two-state scope ("All docs" | "This doc") on document pages so a reader can narrow it to the open document: an exported page SHALL load the shared root `search-index.js` through its own page-relative prefix, and a served page SHALL query the live search endpoint, so the same palette answers the same query in both modes. No tree is large enough to disable this: search is never omitted or replaced by a note, whatever the requirement count.

The overview chain cards SHALL show real cross-document trace pairs with their trace count, render explicit document-id upstream targets that have zero real traces as muted/planned cards (hidden when a `--filter` view is active), omit type tokens with zero real traces, and highlight real traces that violate the source document's upstream declaration as violations. The filter hook (`RenderHooks.Filtered`) SHALL be set by `export html` when a filter expression is active and stay false in `serve`.

*Rationale:* The HTML export is the primary human-reviewable output for non-technical stakeholders. A fully self-contained, offline-capable page eliminates server dependencies for distribution, and one truthful analysis layer keeps the export consistent with `reqmd check`. A reviewer who has to know which document holds the requirement they are looking for is reading the export the wrong way round.

### SYS-HTM-002: Cross-document search
```reqmd
status: approved
priority: High
trace:
  - STK-GOAL-004
  - ASP-SR-016
```
Every requirement in the tree SHALL be searchable across documents from `index.html` or any document page — by ID, title, document title and attribute tags; in the live preview a search SHALL additionally match body prose and rationales — so a reader finds a requirement without knowing which document holds it. The HTML export SHALL ship its index with the exported tree, so cross-document search works offline from the filesystem with no server, and the live preview SHALL answer the same query through a JSON endpoint. A search SHALL be ranked by BM25 with the requirement ID weighted above the title, the title above attribute text, and prose last; an exact ID match SHALL always outrank a prose match, and live prefix expansion SHALL never outrank a full word. The offline export SHALL rank the same query in the browser over the shipped index with the same precedence — exact ID, then ID segment prefix, then ID token, then title, document title and attribute tags — and typo tolerance SHALL apply only when strict matching finds nothing, so a correct query is never widened. Results SHALL carry ID, title, document, type, status, verdict and a plain-text snippet, and SHALL be accompanied by counts per document, type, status and verdict over the matched set (over the fused candidate set when only vector neighbours match). Item-ref attribute values SHALL remain searchable as attribute values. In the live preview a search SHALL accept AND-combined filters over document, type, status, verdict and any number of `attribute=value` pairs, and SHALL default to 20 results per query and never return more than 50; the offline export SHALL filter the shipped index by document, status and verdict.

The exported index SHALL be a single compact file written beside `index.html`, carrying identity, document, status, verdict, attribute tags and a href relative to the export root, and SHALL carry neither body prose, rationales nor free-form attribute text. Each page SHALL reach it through its own page-relative root prefix, so the export works from a subdirectory, over `file://` or behind any host path. The file SHALL be byte-identical for an unchanged tree, so an export stays diffable and reproducible.

Semantic search SHALL be opt-in in the live preview only. Enabling it SHALL load a local embedding model in the background and fuse vector neighbours with the full-text ranking by reciprocal rank fusion, while the preview keeps answering from full-text search until the index is ready. The model SHALL be chosen by preset (`blink-8m` default, `multilingual`, `base-4m`) through `--semantic-model` or `REQMD_SEMANTIC_MODEL`, where an explicit flag implies `--semantic` and the environment variable only selects the preset for a run that is already enabled; an unknown preset SHALL fail startup, naming the valid presets. The model cache directory SHALL be resolved before the model loads — `REQMD_MODEL_DIR`, else an existing `GO_POTION_HOME`, else a `reqmd/models` directory under the user cache — and a first load SHALL name the selected preset and that directory. Escape hatches SHALL keep the preview answering rather than crash it: a requirement count above `--semantic-max-reqs` (default 50,000, `0` meaning unlimited, a negative value a startup error) SHALL be refused before any model is loaded, so an oversized tree downloads nothing; a vector store that would exceed a quarter of the process memory limit SHALL be refused before it is allocated; and a model that cannot be downloaded, loaded or encoded SHALL degrade to full-text search with the reason shown in the search palette. The preview SHALL report its state — `off`, `indexing`, `ready`, `disabled_limit`, `disabled_memory` or `error` — and search SHALL remain usable in every one of them.

A requirement projected from source code (`x-reqmd.imported: true`) SHALL never enter any index: an imported proxy is a pointer to code, not a requirement a reader searches for. The exclusion SHALL be unconditional — no flag, filter or schema setting SHALL opt an imported proxy back in.

*Rationale:* A reviewer looking for "temperature warning" does not know which of dozens of documents holds it, so a search that stops at the open document answers the wrong question. The export must stay offline, so the index ships with the tree and stays small: metadata and attribute tags, not prose. Semantic search costs a model download and gigabytes of resident memory on a large tree, so it is opt-in, never a prerequisite, and every failure degrades to the full-text search that always works.

### SYS-EXP-001: NDJSON tables for reporting platforms
```reqmd
status: approved
priority: Medium
trace:
  - STK-GOAL-004
  - ASP-SR-016
  - ASP-SR-018
```
`reqmd export json <root> [-o <dir>] [--results <path>...] [--filter "<expr>"]` shall write flat NDJSON tables for direct ingestion by reporting platforms (Databricks, Snowflake, BigQuery):

- `requirements.ndjson` — one row per **requirement** (sections are structure, not facts, and are excluded), carrying the document's document `type` token in a `type` column (there is no node-kind column), with built-in attributes promoted to top-level columns (`version` as a string, so a warehouse infers one column type) and the remaining attributes kept in an `attrs` envelope. Every fixed column shall be present in every row so warehouse schema inference sees the full column set: string columns are empty and collections, `pin` and `version` are null when unset. Sections still reach the fact table as context: each row carries `section_path` (the joined titles of its ancestor sections, empty at top level) so a reporting platform can group requirements by subsystem or chapter without a dimension table, and `ordinal` (1-based position within the document, unaffected by `--filter`) as the only authoring-order signal. Rows are ordered by document path and requirement ID; `section_path` groups, `ordinal` orders, and the row order itself is physical layout only.
- `traces.ndjson` — one row per declared trace reference of an exported requirement, carrying the declared reference, the target requirement ID (never carrying a `document/` qualifier, which has its own `doc_id` column), the pin, and whether the reference resolved.
- `results.ndjson` — one row per measure verdict with its evidence cases; always written, empty when `--results` is not supplied.
- `findings.ndjson` — one row per graph check finding.

The export shall be a pure function of the parsed tree plus results, so repeated exports of an unchanged tree are byte-identical. `--filter` shall scope `requirements.ndjson` to matching requirements while `traces.ndjson` and `findings.ndjson` stay computed over the full graph, so links into filtered-out requirements still resolve. The default output directory shall be the exported tree root.

*Rationale:* CSV serves suppliers and HTML serves reviewers; neither is joinable in a warehouse without preprocessing. Fixed-shape one-row-per-line tables let a dashboard SQL-join requirements, traces, verdicts, and findings without a parser, and byte-determinism makes the export diffable in CI.

### SYS-EXP-002: Faithful CSV cell values
```reqmd
status: approved
priority: Medium
trace:
  - STK-GOAL-004
  - ASP-SR-016
```
`reqmd export csv <root> [-o <dir>] [--filter "<expr>"]` shall write one row per item in document order, with the attribute columns in the documented order and every cell carrying the authored value verbatim: the exporter shall not neutralise a value that a spreadsheet would treat as a formula, because the CSV is also a plain data file and a silently rewritten `=…` value is a data-corruption bug in every non-spreadsheet consumer. The documented consequence is on the reader's side: a spreadsheet will evaluate a cell that starts with `=`, `+`, `-` or `@`, so a spec exported for spreadsheet review should not carry such a leading character in an attribute value.

*Rationale:* Two consumers read the same file — a supplier opening it in a spreadsheet and a script or warehouse loader reading the bytes — and only one of them interprets a leading `=`. Escaping for that one consumer would corrupt the value for the other, so the tool keeps the authored bytes and states the caveat instead of quietly rewriting requirement data.

### SYS-BAS-001: Baseline comparison via git tags
```reqmd
status: approved
priority: High
trace:
  - STK-GOAL-002
```
The tool shall provide a `reqmd baseline diff <root> <refA> [<refB>]` subcommand that compares requirement specifications between two git refs of the repository at `<root>`, without requiring a working-tree checkout; `<refB>` defaults to `HEAD`. The command shall extract the repository at each ref using `git archive | tar`, parse both versions with the standard pipeline, and produce a semantic diff showing added, removed, and modified requirements with attribute-level detail, plus schema changes derived from the compiled property projection: a property added or removed, and per property a change to its `type`, its `enum`, its `required` flag or its array `items`. Only a change to that projection is a schema delta — a comment, a reformatting or a reordered `properties` mapping that leaves the projection identical reports nothing. A property that appears or vanishes shall be reported leaf by leaf (`properties.risk.type`, `properties.risk.required`, …), and a `type` or `enum` list shall compare as an unordered set, so a reordered enum reports nothing and a new member is one line naming the whole set rather than an index that shifted. A requirement that moved to a different chapter shall be reported as modified with a `parent` delta carrying the old and new section path, because a move changes which part of the document the requirement belongs to even when no attribute changed; the section path is the joined titles of the requirement's ancestor sections. A changed heading title shall be reported as a modified requirement with an attribute change keyed `title`, and an element change inside an array attribute shall be keyed by its path (`variant[1]`) rather than a bare index, so the reader sees which value of which attribute moved. Sections themselves are context and are not diffed as entries. Each snapshot shall be compiled against its own schema directories: the auto-discovered `.reqmd/schemas` comes from the extracted tree, an explicit schema directory that lives inside the repository is indexed from its snapshot copy (so a tag-tree reference never reads uncommitted working-tree bytes), and those directories shall be excluded from document discovery in the snapshot too. The schema diff shall compare the compiled property projection — property names, `type`, `enum`, `required` and array `items` — so a change confined to a composed base schema is reported as a schema change, while the requirement projection reads the same resolved attributes. A `--schema-dir` that is missing from the working tree *and* from both compared snapshots shall be an error (exit 1, the directory named), because the invocation is misconfigured; a directory that exists in the working tree but not at an older tag shall be skipped for that snapshot instead, because the tag predates it rather than the caller having named it wrongly, and one that is in neither snapshot (never committed, or committed only after the ref) shall be skipped for both, because each snapshot reads its own tree and never the working tree. `<root>` may be a spec tree inside a larger repository: the compared repository shall be its git work tree, the whole repository shall be extracted, the documents shall be read from `<root>`'s subtree of the extraction with reported paths relative to it, and an in-repo schema directory beside that subtree shall be read from the snapshot's copy — a compiled schema may resolve a file `$ref` anywhere in the extracted repository. A ref whose tree does not contain `<root>`'s subtree at all shall be a snapshot discovery error naming that repository path and the ref. `--filter` shall be compiled once over both snapshots and then applied to each, so filtering on an attribute that only the newer ref introduces works and `--relaxed-filter` warns once. A filter that leaves no requirement in either snapshot shall warn instead of printing an empty diff that reads as "nothing changed", and the report shall name the active filter. A requirement ID that one document declares more than once shall be reported (a `duplicates` entry and a stderr warning) rather than dropped: the first declaration is the identity the graph uses, so the later ones are listed as duplicates. A requirement's body and rationale shall be diffed too, because prose is content and not metadata: both texts shall be normalized first — CRLF and lone CR to LF, trailing spaces and tabs dropped from each line, leading and trailing blank lines trimmed — so a change that only reformats the file reports nothing while blank lines and indentation inside the prose survive as content, and a text that differs after normalization shall make the requirement modified even when every attribute is identical. A differing text shall be reported as a line diff under a `body:` or `rationale:` label, made of unified-diff lines (`-` removed, `+` added, a leading space for context) with two context lines around each change, hunks merged across a gap of at most four unchanged lines, and a `@@ -a,b +c,d @@` header only for a hunk that elides lines, so a short diff starting at line 1 carries no header; removals shall be rendered red, additions green, and headers and the omission footer cyan. The rendered lines shall be capped at 40 with both the head and the tail kept, and the count of dropped lines shall be named as an omission, while the added and removed counts shall cover the whole diff and not only the part that fits. Alignment shall be stdlib-only: the common prefix and suffix lines are trimmed first, a longest-common-subsequence table aligns the differing middle, and past 400,000 table cells the diff shall degrade to every old line removed followed by every new line added rather than allocate a matrix that size. An added, removed or unchanged requirement shall carry no prose diff, and equal prose after normalization shall carry none either — which is what keeps a report for a tree whose prose did not move byte-identical to one printed before prose diffs existed. The `--json` report shall carry these diffs as `bodyDiff` and `rationaleDiff` objects of `lines`, `added`, `removed` and an `omitted` count present only when rendered lines were dropped, both fields absent when that text did not change. A changed requirement shall also name where it lives: `source` shall be its document path relative to the compared tree and `line` the 1-based line of its heading — the ATX heading line, or the first line of the paragraph that a setext heading underline follows — taken from the newer snapshot for an added or modified requirement and from the older one for a removed requirement, so a consumer can link a finding to the line the text sits on rather than to a directory; both fields shall be omitted rather than emitted as zero when the parser could not place the heading, which keeps the output for a tree whose headings all resolve unchanged in shape. Output shall be colored text by default with a `--json` flag for structured output.

*Rationale:* Requirement-level diffs enable change-impact analysis and release notes generation. Using git tags as baseline anchors means the diff inherits the team's existing version-control workflow — no separate baseline store to maintain. `git archive` avoids the need to check out tags in separate worktrees, keeping the operation fast and side-effect-free.

## CLI and tooling

The command surface and the workflows built on top of the validation pipeline.

### SYS-CLI-001: CLI subcommands
```reqmd
status: approved
priority: Critical
trace:
  - STK-GOAL-001
  - STK-GOAL-004
  - ASP-SR-008
  - ASP-SR-016
  - ASP-SR-018
```
The `reqmd` binary shall provide CLI subcommands: `check` (validate), `watch` (resident re-check on every save), `ls` (list), `stats` (attribute-value breakdown), `export csv|html|json` (CSV, standalone HTML, NDJSON tables), `init` (scaffold from a built-in or custom preset), `serve` (live-reloading HTML preview), `baseline diff` (compare a spec tree at two git refs), `repin` (bulk-update version pins), and `skill install` (write the bundled Agent Skills into an agent skill root). All commands accept a root directory for recursive document discovery; `check`, `serve`, and every `export` subcommand accept repeatable `--results` paths, and `check`, `watch`, `ls`, `stats`, `export csv|html|json`, and `baseline diff` accept `--filter`. Exit codes distinguish success (0), validation errors (1), and parse errors (2), where a read or parse failure is a report row rather than an abort: every tree-reading command still emits its normal output and exits 2 (SYS-VAL-001).

*Rationale:* A single binary that walks the directory tree and handles all document directories in one pass minimizes CI complexity. Distinct exit codes enable pipeline branching (fail build on errors, warn on warnings).

### SYS-CI-001: Published GitHub Actions surface
```reqmd
status: approved
priority: High
requires-trace-from: []
trace:
  - STK-GOAL-003
  - STK-GOAL-004
  - ASP-SR-008
  - ASP-SR-009
  - ASP-SR-017
```
The repository shall publish its continuous-integration integration as a versioned GitHub Actions surface — one composite setup action, a code-proxy generator composite action, the reusable workflows for the validation gate, the baseline diff and the Pages publish, and a pull-request report composite action — so a consumer repository runs `reqmd` in a pipeline without writing its own download, checksum, argument-splitting or exit-code plumbing, and every element of that surface shall be referenced by release tag rather than by branch. The `setup` composite action shall install all three release binaries — `reqmd`, `reqmd-code` and `reqmd-import` — and nothing else: it shall select the assets for the runner's operating system and architecture (`linux/amd64`, `windows/amd64`, `darwin/arm64`, with any other pair a hard failure naming the pair), compose each asset name as `<tool>-<target>` plus `.exe` on Windows alone, download every asset under its exact release filename beside the release's `SHA256SUMS.txt` (fetched once, because that file covers all three tools and a second copy could be a second set of bytes), pick out the one line naming that asset, and compare the SHA-256 of the downloaded bytes against it before moving the file into the binary directory as the bare tool name, because installing the two tools the code layer needs in the same step is what lets a caller chain one into the other without repeating the URL, the asset naming and the checksum policy in a second action. The line shall be selected by exact filename match rather than by asking a hash tool to check the whole list, because that file also lists the six assets of the other two targets and macOS `shasum` has no `--ignore-missing`, so a whole-list check either fails on binaries this job never wanted or has to skip them all and verifies nothing; and the download shall keep its release name until the comparison succeeds, because a rename first leaves the list nothing to match. The one directory it appends to `GITHUB_PATH` shall hold all three binaries and shall be the Windows form of the path on Windows, because Actions does not translate a POSIX path written from Git Bash into something a native step can execute. A second invocation of the same version in one job shall find the binaries in place and only re-publish that PATH entry, so a caller that chains this action with the generator below still downloads the release once. The tag to install shall come from the action's `version` input and fall back to its own `github.action_ref`, and a value that does not match `^v.+` shall fail the step naming the value it received, because `github.action_ref` is empty for a local `./` call and a commit SHA when the action is reached through GitHub's `$/` self-repository syntax, so anything that does not identify a release shall be reported instead of installing a build no release names. A reusable workflow cannot read its own tag either: each one shall resolve the tag from `job.workflow_ref` (the called workflow's own `…@refs/tags/<tag>` path) when no `version` input was given, pass that to `setup`, and fail with an instruction to pass `with.version` when its ref is a commit SHA or a branch.

The `code-proxies` composite action shall generate the code-proxy requirement documents at run time for a caller that does not commit them: it shall install through `setup`, run `reqmd-code` over the configured source root into a bundle file under the runner's temporary directory, and then run `reqmd-import <bundle> -o <out>`, where the destination shall be a required input with no default, because it has to name a directory inside the tree the following `reqmd check` reads and every consumer names its spec root differently, so a guessed path would write proxies where the check never looks. The two tools shall be chained through that file and never through a shell pipe, because under `pipefail` a bundle the renderer rejects makes the reader exit while the writer dies of `SIGPIPE`, so the step reports `reqmd-code`'s exit 141 for `reqmd-import`'s failure, while sequential steps keep each tool's own status — 1 for a bundle the renderer rejects, 2 for an unreadable or unwritable destination — and leave the bundle on disk for inspection. A language input shall reach `--lang` only when it is non-empty, and the two boolean inputs shall become real flags when they are `true` and be omitted otherwise, so that an empty value is never passed as an operand. The source root shall default to `.` and the ID prefix to `CODE-`, and the two switches shall default to link tests on and heuristic traces off: the whole repository is the only default that covers every module of a multi-module tree, the prefix keeps a generated layer out of the hand-authored ID space, a convention link is overridden by an explicit `reqmd:trace` directive and so is safe on by default, while a comment-mined ID for a requirement that has since disappeared becomes a warning that `--strict` fails on and therefore has to be asked for. The generator shall be a building block and shall not be called by any reusable workflow of this surface, and generating shall not be mandatory: a consumer that commits the generated tree, as this repository does, keeps working unchanged.

The validation-gate workflow shall take the tree, `--strict`, `--filter`, `--relaxed-filter`, `--ignore`, `--results`, `--schema-dir`, an upload switch and an artifact name as typed inputs, pass every one of them into bash through step environment variables, and build the `reqmd` command line as a quoted argument array, so a filter expression carrying double quotes and a results or schema path carrying a space both survive intact; `--ignore`, `--results` and `--schema-dir` are repeatable flags and shall be split into one flag per value — codes on commas or whitespace, paths on commas or newlines only, since a path may contain a space and no split may break one. It shall capture `reqmd`'s exit code instead of letting the step abort (a parse error is still a report row, so the run continues), write that code together with the total, valid, invalid, warning and parse-error counts to its `$GITHUB_OUTPUT` from that step, keep the JSON report in its own file, read every count from that file only after confirming the file is non-empty and parses (a usage error — a missing directory, an unknown filter attribute, an unreadable schema directory — leaves stdout empty and stderr as the only account of what happened), guard the report upload on `!cancelled() && inputs.upload-report` with `if-no-files-found: warn`, and re-exit with the captured code in a final step so the caller's job fails with `reqmd`'s own verdict, 1 for a validation error and 2 for a parse error, rather than a generic failure. No output shall be derived from `jobs.<id>.result`.

The diff workflow shall take the repository root, a base ref, a head ref defaulting to `HEAD`, the filter inputs and an optional schema directory, own its own full-history checkout with tags fetched (so a caller cannot hand it a shallow clone that cannot resolve the base ref), run `reqmd baseline diff --json` between the two refs, and fail naming the ref when it is absent from the clone, when the resolved base ref is empty on a non-pull-request event, or when the command exits without writing a report. The Pages workflow shall export the tree with `reqmd export html -o <output>` and deploy that directory, declaring `permissions: {}` at workflow level, granting `contents: read` and `pages: read` to the build job and `pages: write` and `id-token: write` to the deploy job alone, and placing its concurrency group on the deploy job, derived from the artifact name, with cancelling an in-progress deployment disabled — because a workflow-level `group: pages` deadlocks against a caller that already publishes a site under the conventional group name, and a cancellation interrupts a deployment mid-flight. What that workflow publishes is the exported tree itself, which is self-contained and offline-ready apart from the optional Mermaid runtime on a page that renders a diagram, so the site needs neither a generator on the runner nor a server for search.

The pull-request report composite action shall run `reqmd check --json` and `reqmd baseline diff --json` over the caller's already-checked-out tree and publish one report carrying both the check verdict — per-requirement checks, document findings, result findings and parse errors, not only the per-requirement checks — and the requirement diff against the base, with the added, removed and modified requirements and their attribute changes, as a single sticky comment identified by a footer marker: created on the first run and updated in place through `PATCH /repos/{owner}/{repo}/issues/comments/{id}` on every later run, including the run that repairs what an earlier run reported, so a fixed pull request never keeps an outdated report and a second comment is never appended. A requirement whose body or rationale changed shall be reported as modified there too: its row in the requirement table shall name which prose moved and by how many lines (`body` (+A/-R), `rationale` (+A/-R)) instead of falling through to the requirement title, because a prose-only change is otherwise a row with no detail at all, and a separate description-changes section shall render the line diff itself under the requirement ID and document path as _Body:_ / _Rationale:_ followed by a fenced block, whose fence shall be one backtick longer than the longest backtick run inside the diff and whose content shall not be HTML-escaped, since an entity inside a fenced block renders literally; every rendered line shall have runs of CR and LF collapsed to one space before it is fenced, because a newline inside a line would end the block early, and each line shall be capped at 500 characters and the block at 25 lines with the dropped lines counted and named, so a shortened block never reads as the whole diff. Those prose diffs shall contribute to the report's change count, so a pull request that only rewrites prose is still a change and a change-triggered comment mode still publishes it. A base ref missing from the clone shall be fetched on demand, and a `baseline diff` that still cannot run — a pull request that introduces the spec directory for the first time — shall degrade to a note in the report instead of failing the action. The action shall exit with `reqmd check`'s captured code, so the workflow status always reflects the spec rather than the commenter, and every step that talks to the API shall continue on error so a rate limit, a refused permission or a rejected comment body can never turn a valid tree red. A pull request from a fork carries a read-only job token, so the report shall be written to the job step summary alone with one warning annotation and no comment shall be attempted; a run that is not a pull request at all shall not be mistaken for an in-repository one merely because two empty repository ids compare equal. `comment-mode` shall select `always`, `on-change`, `on-failure` or `never`, and the step summary shall be written in every mode. The whole comment shall stay within GitHub's 60,000-character limit by narrowing the per-section row budget rather than dropping a section, and the description-changes section shall be the first thing dropped when even one row of each section cannot fit, because its blocks are the longest and the requirement table already names which prose moved. The verdict shall be read from the first six lines: a status alert shall follow the heading — caution for a failed check, warning for a pass that carries warnings, and no alert at all for a clean pass — while the heading itself keeps the verdict glyph and wording, because an alert degrades to a plain blockquote in an email notification, and a zero count shall be omitted from the alert and the change line so four zero counters never crowd the counts a reader acts on. Findings shall be grouped by level and check code, with the message hoisted to the group header only when every item of the group shares it and repeated per item otherwise, because a differing message is the diagnosis (which upstream moved, which attribute failed) and cannot be summarised away; each item shall link to the requirement heading — `…/blob/<sha>/<file>#L<n>`, using the head repository and commit for an added or modified requirement and the base ones for a removed one, so a deleted file is not linked on the newer side — and shall fall back to a code span when the report carries no file, since a dead link is worse than none. The per-section row budget shall bound finding items across the groups rather than the number of groups, because the check codes are a small fixed set while one group can hold hundreds of items. A group of outdated version pins shall carry a one-line next step naming `reqmd repin <dir>` and shall not offer it for a predated pin, which that command refuses to rewrite. Requirement rows shall name the requirement by its link and title, the file by its document path, and the change by an attribute delta or the prose marker, and shall be grouped per document once more than one document changed; added and removed rows shall leave the detail cell empty rather than repeating the title. Schema changes shall be deduplicated by property and value across the documents a shared base schema fans out to, shall report an array value as a set delta (`added "tbd"`) instead of a truncated before/after pair, shall name how many documents a change reaches and fold their paths past three, and shall escape every value as inline code so a schema value can never become a live mention; a schema-file origin shall be named only when the report carries one, because guessing a shared base from identical fan-out is wrong when the leaves were edited by hand. The comment shall be the only thing a mutated commit changes when the spec did not: links shall carry the pull request's head commit, and the change-triggered mode shall compare the previous report with the new one after normalising that commit out of both, so an unrelated push stays silent while a moved line anchor still republishes. A finding that names no check code shall render without a code label rather than as a null one, and attribute-validation findings shall carry the code `schema` so they group like every other finding.

Security constraints shall hold across the whole surface: every `inputs.*` and `github.event.*` value shall reach a shell only through a step `env:` variable and reach `reqmd` only as an element of a quoted argument array, so no filter expression, directory name or ref can inject shell syntax; every untrusted spec string rendered into Markdown shall be sanitised first — newlines collapsed, `<` and `>` written as entities outside code spans, a zero-width space inserted after `@`, `|` escaped inside a table cell, and a code span fenced with a backtick run longer than any it contains — while an HTML entity shall never be produced inside a code span, because GitHub renders it literally there. `pull_request_target` shall appear in none of this repository's workflows. The validation-gate and diff workflows shall declare `contents: read` and nothing else, the Pages workflow shall scope its two write scopes to the deploy job, and no reusable workflow shall declare `pull-requests: write` or `issues: write`, because GitHub refuses such a job before its first step on a fork pull request even when the writing step is guarded by an `if:`; a caller that combines these workflows with the report action may grant `pull-requests: write` at its own job level, where GitHub downgrades it to read-only on a fork. Third-party actions shall be pinned to a major tag, never to a branch, and every checkout shall run with `persist-credentials: false`.

*Rationale:* Every consumer of a spec pipeline wants the same four things — a validated gate, a change report, a published site and a review comment — and hand-copied YAML drifts immediately: one repository forgets `--strict`, the next pins a mutable branch, a third never verifies the binary it downloads, and a fourth reads the JSON report as though every document finding carried an id. Publishing the surface once puts the download URL, the checksum policy, the repeatable-flag splitting and the exit-code propagation in exactly one place, so a consumer upgrades by moving one tag. The split into reusable workflows and composite actions, and the requirement that no reusable workflow asks for a write scope, follows what GitHub actually allows a fork to run: a gate that stays inside a read-only token keeps working on untrusted contributions, and a report that degrades to the job summary keeps the reviewer informed without requesting a permission a fork can never grant. The three binaries are installed together because the code layer is one pipeline whose halves are useless alone, and the generator is a composite action rather than an input on the gate because a workflow that owns its own checkout cannot be handed a tree generated before it starts: a caller that writes its own job generates first and checks second, while the reusable workflows keep checking exactly what the tree holds in git.

### SYS-INI-001: Project scaffolding with presets
```reqmd
status: approved
priority: Medium
trace:
  - STK-GOAL-001
  - ASP-SR-002
  - ASP-SR-009
```
`reqmd init <dir>` shall scaffold a requirements directory containing a `schema.yaml` and an example `.md` document, and its whole flag surface shall be `--preset <name|dir>`, `--id-prefix <prefix>` and `--force`. Three built-in presets shall be available — `generic` (default, type `requirements`, prefix `REQ`), `aspice` (ASIL/safety attributes, prefix `SAFE`), and `results` (type `verify-results`, prefix `VR`, manual verification results carrying `x-reqmd.outcome`, `x-reqmd.verifier`, and `x-reqmd.verified-at`, with no trace in the example so a fresh scaffold carries no broken reference). The schema identity comes from the target directory: the `$id` is its base name and the title is `<dir> Requirements` (`<dir> Verification Results` for `results`).

Every built-in preset shall pass its own `reqmd check`, including under `--id-prefix` and `--strict`: the prefix-only override reaches the examples' IDs, and every interpolated schema value (id, title, type, document-id, prefix) is YAML-quoted, so a directory or prefix containing YAML-significant characters cannot corrupt the generated schema. An `--id-prefix` containing whitespace or `:` shall be rejected before anything is written, because those values cannot survive the heading grammar an ID has to round-trip through.

`--preset <dir>` shall load a custom preset directory that supplies `schema.yaml.tmpl` and/or `schema.yaml` plus one `.md` (or `.md.tmpl`) example. Only the `*.tmpl` variants are Go templates, rendered with the `.ID`, `.Title`, `.Type`, `.DocumentID`, and `.IDPrefix` variables; plain `schema.yaml` and plain `.md` files are used verbatim, so a preset may carry prose containing brace syntax. The example shall be chosen by preference (`example.md` first, then a file named after the preset directory, then any other `.md`, with `README.md` last), and the rendered pair shall be parsed in a throwaway directory before anything lands in the target: a preset whose example contains no requirement fails loudly instead of scaffolding an empty document.

A built-in preset name shall never be shadowed by a same-named directory in the working directory — `--preset generic` always means the embedded template, because that is the flag's default value. Existing files shall not be overwritten unless `--force` is given.

*Rationale:* A zero-setup start is what makes adoption cheap, and the `results` preset gives `check --results` a valid manual-results directory shape without the author reading the result schema first. Template-based custom presets let a team encode its house attributes once and scaffold consistently thereafter. A scaffold that fails its own check is worse than no scaffold, so the validity of every preset is part of the command's contract rather than a property of its templates.

### SYS-SKL-001: Agent skill installation
```reqmd
status: approved
priority: Medium
requires-trace-from: [software-requirements]
trace:
  - STK-GOAL-002
```
The `reqmd` binary shall ship its Agent Skills — the agentskills.io `SKILL.md` documents that teach an agent to author and to operate a reqmd tree — embedded in the binary, and provide a `reqmd skill install` subcommand that writes them into an agent's well-known skill root as `<root>/<skill>/SKILL.md`. The default root shall be the vendor-neutral `.agents/skills` in the working directory, which Codex, Cursor and GitHub Copilot all read; `--target` shall select from `agents`, `claude` (`.claude/skills`), `copilot` (`.github/skills`), `cursor` (`.cursor/skills`), `gemini` (`.gemini/skills`) or `all`, `--global` shall relocate the chosen roots under the user's home directory (`~/.agents/skills`, `~/.copilot/skills`, …), and `--dir <path>` shall name one explicit root. `--dir` combined with an explicit `--target` or with `--global` shall be an error rather than a silently ignored flag, and an unknown target name shall be an error naming the accepted values.

Installation shall be idempotent and shall report per file whether it was installed, updated or left unchanged: a file whose bytes match the bundled content is not rewritten, so re-running after an upgrade is the update path and an unchanged install keeps its timestamp. A symlink at a target path shall be refused rather than followed, so an installation can never write through a link into an unrelated file.

*Rationale:* The skills describe the loop better than any prose the tool could print, but publishing them as website downloads left the user to curl them into a directory they had to know and to re-download them by hand on every update. Bundling them makes the command work offline, keeps the installed text identical to the version of the binary that wrote it, and puts the site and the binary on one copy of the content. The vendor-neutral root covers every agent that follows the open standard, while `--target` covers the ones that read only their own directory; the skills are static Markdown, so writing the same bytes into two roots is cheaper than a symlink that git and Windows disagree about.

### SYS-REPIN-001: Bulk version-pin update via `reqmd repin`
```reqmd
status: approved
priority: High
requires-trace-from: [software-requirements]
trace:
  - STK-GOAL-002
```
The tool shall provide a `reqmd repin <root>` subcommand that scans the spec tree for trace refs whose `~N` version pin is below the upstream's current `version` and either lists the proposed changes (dry-run, default) or rewrites the affected ` ```reqmd ` blocks in place (`--yes`). Predated findings (pin ahead of upstream) shall be surfaced in the change list but never auto-fixed, because they are data-integrity errors, and they shall be excluded from the confirmation prompt's count and from the `applied` count, which cover only the pins actually written. The subcommand shall accept a `--promote-unpinned` flag that additionally proposes pins for trace refs without any `~N` against a versioned upstream, and a `--json` flag that emits a stable JSON contract (`deltas[]` with `kind` ∈ {`outdated`, `unpinned`, `predated`}, `req_id`, `file`, `target_id`, `source_ref`, `old_pin`, `new_pin`, `new_version`; plus `outdated`/`unpinned`/`predated` counts and a `by_file` map) and always emits that envelope, whose `apply` object is null when nothing was written. Without `--yes`, the command shall run by default in dry-run mode; in an interactive TTY it shall prompt for confirmation before applying.

A trace list that names one target more than once shall treat each distinct `~N` as its own claim: every outdated pin in it is reported and rewritten, while an exact repeat of the same ref counts once, so a stale pin cannot survive behind a current one.

`repin` shall also rewrite `~N` pins on top-level scalar and array `format: item-ref` attributes, using the same whole-ref matching, suppression and predated rules; nested-object item-ref fields are deferred (a documented shortcut, since the YAML token rewrite addresses top-level keys and literal dotted keys).

The rewrite shall replace the `trace` attribute value and nothing else: Markdown prose, a `disposition-reason` that happens to mention a ref, and any other attribute shall be left byte-identical, because the command edits source files and a text substitution would damage authored content. Within the block it shall reach a quoted trace item and a `reqmd` fence that is still open at end of file, so neither form is silently skipped. A requirement whose `reqmd-suppress` names `version-pin` shall be skipped, matching the check that reports the finding.

*Rationale:* The version-pin check (SYS-VAL-001) reports every outdated pin individually; without an apply path users have to hand-edit each `trace:` line. `repin` is the bulk-update counterpart to the check, with a mandatory dry-run/confirm step so the change set is reviewable before files are written. Whole-ref matching (not substring) prevents an unpinned promote from corrupting an already-pinned sibling, e.g. rewriting `UP-001` inside `UP-001~3` to `UP-001~3~3`. Predated findings are excluded from the apply set because they indicate that the upstream itself needs attention (a newer version was rolled back, or the pin is wrong), not that the pin should be lowered, and the counts say what will be written so a confirmation answers the question the user was asked.

## Import

Turning content authored elsewhere into validated reqmd documents.

### SYS-IMP-001: Source-code requirement extraction
```reqmd
status: approved
priority: High
trace:
  - STK-GOAL-002
  - STK-GOAL-005
  - ASP-SR-001
  - ASP-SR-002
  - ASP-SR-022
```
The toolchain shall include `reqmd-code`, a companion extraction tool that walks a source tree, dispatches each file to the tree-sitter language spec claiming its extension, extracts top-level symbols (functions, methods, types, constants, variables) from C, C++, Go, Python, and Rust source, and extracts explicit `reqmd:trace` markers (and, opt-in via `--heuristic-traces`, bare requirement IDs from prose) from the adjacent doc comment. It shall emit a `reqmd-import/v1` exchange bundle (JSON) on stdout: one document per package plus a requirement-less root document carrying the umbrella schema, with each source file a `kind: section` item titled by its path relative to the scanned root, each symbol a nested `kind: requirement` item carrying its own stable `key` of the form `<symbol>-<hash>` (hash over package+symbol so keys survive line shifts), the doc comment's prose and headings rendered as child `kind: section` items instead of a body, and methods nested under their type via `children`.

Each `reqmd:trace` target shall be classified as a requirement ID (emitted verbatim as a bundle ref and validated by `reqmd check`), a symbol reference (`Name`, `Type.Name`, `pkg/Name`, `pkg/Type.Name`, with `::` accepted as `.`), or the reserved `none` opt-out. Symbol references shall resolve exactly — case-sensitively, without prefix matching — against the symbols extracted in the same run, searching the same package, then the base package of a test package (`_test`/`test_`), then a globally unique match; a qualified `pkg/…` search shall not fall back. An unresolved, ambiguous, or malformed directive (a target containing whitespace) shall fail the extraction with a batched diagnostic before any bundle is written.

With the opt-in `--link-tests` flag, a test function or method identified by the language test-file convention or an AST test marker shall additionally link to a production function, method, or type whose name is the longest boundary-valid match of the test name (Go `TestX` CamelCase, with initial-case folding for unexported symbols; otherwise `test_x`; methods spelled `Type_Method`, with the bare method name as a fallback that a same-named function, method, or type outranks), searched in the same package then its base package only. Explicit directives (including `none`) suppress convention linking for that item; an ambiguous convention match warns without failing the run.

`reqmd-code` shall accept a repeatable `--upstream <token>` flag whose tokens are applied to every package document but never to the requirement-less root document, and shall automatically add the `imported-requirements` type token to a package document's upstream when that package emits a cross-package symbol or test trace (a link containing `/`). The root document and each package document shall declare explicit, distinct `document-id` values (the root e.g. `imported-root`, packages their package name) distinct from the shared `type: imported-requirements`, and the built-in standard schema shall use `type: imported-requirements` without any path-based upstream.

Generated requirements shall be first-class spec documents once rendered: `status: approved`, `x-reqmd.imported: true`, provenance attributes (`x-reqmd.source-file`, `x-reqmd.source-line`, `x-reqmd.symbol-kind`), and IDs of the form `<id-prefix><package>-<symbol>-<hash>`. The ID shall be ASCII whatever the language allows: a non-ASCII symbol name (a legal Python, Rust or C identifier) is sanitised into ASCII segments, while uniqueness still comes from the hash, so every generated ID is an importable trace target instead of producing a requirement nothing can reference. The generated files shall validate, export, and diff like any other spec document, closing the V-model gap from spec to code.

*Rationale:* Software requirements trace down to tests (ASP-SR-006) but not to the implementation that satisfies them. Automatic extraction turns source symbols into requirements in the same ID namespace, so a broken spec→code trace is caught by the same `reqmd check` that catches broken spec refs — and re-running the extractor keeps the code-side of the V-model current without hand-maintained mapping tables.

### SYS-IMP-002: External requirement import via an exchange format
```reqmd
status: approved
priority: High
trace:
  - STK-GOAL-002
  - STK-GOAL-005
  - ASP-SR-004
  - ASP-SR-022
```
The toolchain shall include `reqmd-import`, a renderer that turns an exchange-format JSON bundle into reqmd documents (`schema.yaml` plus `.md`). The exchange format shall be a versioned, documented contract that any producer can emit — the source-code extractor, a Python script, or a direct exporter from a database-backed ALM tool (DOORS, codeBeamer) — and `reqmd-import` shall be the only component that writes Markdown or YAML, so quoting, heading, and schema rules exist in exactly one place.

The format shall be neutral: nothing reqmd-specific shall be required of a producer. A bundle declares its version as a `$schema` URL, each document carries a stable `key` and `title`, and content is a nested tree of items whose `kind` is either `requirement` (content, rendered with a reqmd block) or `section` (structure only, never validated, traced or counted). Nesting shall be structural rather than referential, so a cycle, an out-of-order child, or a dangling parent is unrepresentable. Requirements carry the producer's own stable `key`, which is unique per document and becomes `<x-reqmd.id-prefix><key>`; `links` name other items by key within the document or as `<document-key>/<key>` across documents and are rewritten to full requirement IDs; `refs` carry external requirement IDs verbatim and are never resolved. Every reqmd-specific decision (ID prefix, type, document-id, flat upstream token list, coverage expectation, external, output file, import origin) shall live in the document's optional `x-reqmd` block, which a producer that is not reqmd-aware omits. `imported-from` names the import origin; the renderer defaults it from the output directory's base name, so distinct import runs (e.g. code vs DOORS) group separately in the HTML catalog. Attr-block properties and required fields shall be declarable per document so the generated `schema.yaml` accepts exactly the attributes the producer emits, and imported documents shall be renderable as `external: true` mirrors of content authored elsewhere.

The renderer shall refuse a bundle that is well-formed but whose rendered tree reqmd would reject, instead of writing it and failing later: every requirement must carry a title and a key that keeps its ID referenceable, every rendered requirement ID shall be validated against the heading grammar reqmd reads the ID back with (it ends at the first `: `, so an id prefix that produced `PKG: sym` is rejected rather than written as a requirement whose ID is `PKG`), a `ref` and a rewritten `link` must be a legal reqmd requirement ID, an attribute must be declared in `properties` and must not be a name reqmd reserves, two documents may not share an `id-prefix` or `document-id`, no two requirements may resolve to the same ID, a section may carry neither `links` nor `refs`, and a body may not contain a heading. The root document a producer emits shall declare no upstream tokens (a strict top boundary) and reqmd-code's root declares an explicit `document-id` distinct from its `type`; because the root carries no requirements, a fresh import reports no `undeclared-upstream` finding. `reqmd-import` shall accept a repeatable `--upstream <token>` flag that appends the tokens to every rendered document's `x-reqmd.upstream`.

*Rationale:* The per-tool mechanics of pulling requirements out of an ALM are a script's job (credentials, pagination, field mapping), not the spec tool's. Fixing one JSON contract and one renderer keeps every importer small, keeps the file syntax rules authoritative in a single implementation, and lets a new ALM be supported by a few dozen lines of Python rather than a new Markdown writer.

### SYS-IMP-003: Producer-facing validation and status mapping
```reqmd
status: approved
priority: Medium
trace:
  - STK-GOAL-002
```
The renderer shall report every violation of the exchange format in a single run, addressed by item path, so a producer fixes a batch instead of one error at a time, and it shall offer a validation-only mode that reports the same violations without writing any file — the conformance path for importers written outside this repository. Because a source system's status vocabulary is its own, the renderer shall accept a status mapping from the source value onto a reqmd status: a mapped value is used and added to the document's additional status values, while an unmapped foreign value falls back to reqmd's default and is preserved on the requirement as `x-reqmd.source-status`, so no producer is required to know reqmd's status names.

*Rationale:* The format's value is that a third party can implement it. One-error-at-a-time feedback and an implicit knowledge of reqmd's status vocabulary are exactly the friction that makes a contract unadoptable, while silently dropping a source status would lose the information that a reviewer needs.
