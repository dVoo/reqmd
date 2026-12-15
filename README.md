# ReqMD

**ReqMD** (pronounced "req-em-dee") is a lightweight CLI tool for writing,
validating, and exporting requirement specifications in plain Markdown. Designed
for teams that want Git-native, text-first requirements management without a
heavy toolchain.

```
$ reqmd check quickstart/02-trace-your-spec/
=
Schema : software-requirements — Software Requirements
File   : quickstart/02-trace-your-spec/software  (1 requirements)
=
  ✅  SW-001  all attributes valid

=
Schema : stakeholder-goals — Stakeholder Goals
File   : quickstart/02-trace-your-spec/stakeholder  (1 requirements)
=
  ✅  STK-GOAL-001  all attributes valid

=
Schema : system-requirements — System Requirements
File   : quickstart/02-trace-your-spec/system  (1 requirements)
=
  ✅  SYS-001  all attributes valid

=
Schema : test-specs — Test Specifications
File   : quickstart/02-trace-your-spec/tests  (2 requirements)
=
  ✅  TEST-001  all attributes valid
  ✅  TEST-002  all attributes valid

Summary: 5 total, 5 valid, 0 invalid, 0 parse errors
```

---

## Contents

- [Installation](#installation)
- [Quick start](#quick-start)
- [Core concepts](#core-concepts)
- [Commands](#commands)
- [Baseline diff](#baseline-diff)
- [Trace validation in detail](#trace-validation-in-detail)
- [Best practices](#best-practices)
- [FAQ](#faq)
- [Disposition workflow](#disposition-workflow)
- [Importing requirements](#importing-requirements)
- [Verification & validation results](#verification--validation-results)
- [Exit codes](#exit-codes)
- [Real-world workflow](#real-world-workflow)
- [GitHub Actions](#github-actions)
- [Design principles](#design-principles)
- [Self-hosted requirements](#self-hosted-requirements)
- [Licence](#licence)

---

## Installation

### Pre-built binaries

Each tagged release publishes pre-built `reqmd`, `reqmd-code`, and
`reqmd-import` binaries
for Linux (amd64), Windows (amd64), and macOS (arm64) plus a `SHA256SUMS.txt`
file. Download them from the [Releases page](https://github.com/dVoo/reqmd/releases)
and verify with:

```sh
sha256sum -c SHA256SUMS.txt --ignore-missing
```

> Note: every released `reqmd` binary is pure Go — no Cgo, no build tags, no
> runtime library to install. The former `export graph` subcommand and its
> `ladybug` build tag are gone; `export json` covers machine-readable output.

### Build from source

Requires Go 1.27 or newer.

```sh
git clone https://github.com/dVoo/reqmd
cd reqmd
go build -o reqmd ./cmd/reqmd
go build -o reqmd-code ./reqmd-code/cmd/reqmd-code     # source-code extractor
# the single renderer for the exchange format v1:
go build -o reqmd-import ./reqmd-import/cmd/reqmd-import
```

To install into `$(go env GOPATH)/bin` instead of building in place:

```sh
go install ./cmd/reqmd
go install ./reqmd-code/cmd/reqmd-code
go install ./reqmd-import/cmd/reqmd-import

# or by module path, from a tagged release:
go install github.com/dVoo/reqmd/cmd/reqmd@latest
```

The repo is a Go workspace (`go.work`) linking all three modules. Because `./...`
stops at the nested module boundary, name the other modules explicitly:

```sh
./reqmd-code <source-dir> | ./reqmd-import -o <target-dir>     # code -> proxy requirements
./reqmd-import bundle.json -o spec/00-doors/                  # exchange bundle -> requirements
go test ./... ./reqmd-code/... ./reqmd-import/...             # tests for all modules
```

The importer reads stdin when the bundle operand is omitted; `-` means stdin
too. Both tools share one exit-code contract: `0` ok, `1` the data is wrong,
`2` the bytes could not be read or written (or the invocation was wrong).

---

## Quick start

Scaffold a project and validate it — no clone required if you installed the
binary:

```sh
reqmd init demo/
reqmd check demo/
reqmd ls demo/
reqmd stats demo/
reqmd check --json demo/
reqmd export csv demo/ -o /tmp/out/
reqmd export html demo/ -o /tmp/out/
```

`reqmd init` supports the `generic` (default), `aspice`, and `results` presets,
plus custom preset directories:

```sh
reqmd init my-requirements/                            # generic preset (default)
reqmd init my-requirements/ --preset aspice            # automotive SPICE template
reqmd init my-results/ --preset results --id-prefix VR # manual verification results
reqmd init my-project/ --preset ./my-preset/           # custom preset directory
```

The repo ships a worked tutorial with a complete four-level V-model tree. From
a clone, validate it and watch it live:

```sh
reqmd check quickstart/02-trace-your-spec/   # 5 requirements, all valid
reqmd serve quickstart/02-trace-your-spec/          # live-reloading HTML preview
reqmd serve quickstart/02-trace-your-spec/ --open    # ...and open it in a browser
```

New here? The [10-minute QUICKSTART.md](QUICKSTART.md) walks through a
three-document trace chain, and the [`quickstart/`](quickstart/) tree has a
numbered step for every feature.

---

## Core Concepts

### 1. Requirement files

Each requirement is a Markdown heading followed by a fenced `reqmd` block with
YAML attributes, then free-form prose. The fence is tagged ` ```yaml reqmd ` —
the leading `yaml` gives the block syntax highlighting in editors and on GitHub.
A bare ` ```reqmd ` fence without the language tag is accepted too; `reqmd-import`
always writes the highlighted form. The heading text **is** the requirement ID.
An optional title can follow the ID after a colon and space:

````markdown
## IVI-FUN-001: Fast startup
```reqmd
status: approved
asil: QM
maturity: Production
verify: Test
owner: TierOneSupplierA
trace: [SYS-001, SAFE-003]
version: 1
```
The system shall display the home screen within 5 seconds after ignition on,
provided the head unit is operational.

*Rationale:* Fast startup improves perceived quality.
````

Demonstrates: `trace` (upstream refs), `version` (version pinning), and the `ID: Title` syntax (optional human-readable title after the ID).

```markdown
## IVI-FUN-002
```reqmd
status: draft
asil: B
maturity: Prototype
verify: Test
owner: TierOneSupplierA
trace: [SYS-007]
disposition: deferred
disposition-reason: "Moved to Phase 2 — requires next PCB revision"
```
The system shall disable manual text entry while vehicle speed is greater
than 0 km/h, except for approved passenger-only functions.
```

Demonstrates: `disposition` + `disposition-reason` (defers traces, suppresses warnings).

```markdown
## IVI-FUN-003
```reqmd
status: draft
maturity: Concept
verify: Test
```
The system shall resume the last active audio source after an ignition cycle.
```

No built-in attrs — triggers untraced, no upstream reference, and any missing
required fields from the schema.

**Rules:**
- Heading must start with a unique requirement ID (e.g. `IVI-FUN-001`, `SYS-001`)
- An optional title can follow the ID after a colon and space: `## IVI-FUN-001: Fast startup`
- The `reqmd` block must be valid YAML — keys must match the directory's schema
- Requirement IDs use uppercase letters, digits, and hyphens: `^[A-Z][A-Z0-9]*(-[A-Z0-9]+)*$` with a trailing number segment (e.g. `STK-GOAL-001`, `SYS-FMT-002`). Optional version pinning suffix `~N` is allowed for trace references (e.g. `SYS-001~3`). Colons and spaces are not allowed in IDs — they delimit the optional title.
- **To be a trace target, an ID must end in a digit tail.** The heading accepts a laxer shape than a reference does, so `SYS-001-A` can be declared but never referenced: a `trace` entry pointing at it fails schema validation (`does not match regular expression`). Keep IDs ending in digits when anything traces to them.
- If `x-reqmd.id-prefix` is set, every ID in that directory must start with the declared prefix

### 1a. Content model — nothing is dropped

reqmd parses the full document content, not just requirements. Every heading
becomes a node in a document tree:

| Node kind | When | Rendered as |
|-----------|------|-------------|
| **requirement** | heading followed by a `reqmd` block | card (HTML/CSV/ls row) |
| **section** | any heading without a `reqmd` block, plus the leading headingless prose | collapsible folder section in HTML when it has children, plain block otherwise; `section` rows in `ls`/CSV |

Prose and other blocks attach to the nearest open heading's body. Leading
prose before any heading is captured as a headingless section — content
is never dropped. Headings nest folder-like, and whether a section renders as
a folder or a leaf is derived from its children — never stored:

```markdown
# System Overview                      ← document title

Intro prose.                           ← section (headingless leaf)

## SYS-001: Platform                   ← requirement
```reqmd
status: approved
```

### Functional Overview                ← section under SYS-001

## SYS-002: Safety                     ← requirement
```

Sections have no attributes and participate in no validation or trace checks
(`check` stays requirement-scoped); they exist to preserve and display
document structure in `ls`, `stats`, CSV, and HTML exports (including the
sidebar TOC). `--filter` prunes requirements and then drops sections left
empty: a folder section keeps its place while at least one matching
requirement is beneath it, and a prose-only leaf section always survives.

When several `.md` files in one directory form a single document, only the
first file's `#` heading is the document title; the leading `#` heading of every
later file becomes a top-level section with that title, and the file's `##`
headings nest beneath it — shown as a titled folder in the HTML document view
and in the sidebar outline, and as a titled `section` row in `ls`/`stats`/CSV.
Prose before the first `##` is the document's headingless preamble: it renders
in the document body (at its `sec-preamble` anchor) but produces no outline
entry, because an untitled section has nothing to label it with.

### 2. Schema files (`schema.yaml`)

Every directory with requirements needs a `schema.yaml` — standard JSON Schema 2020-12
in YAML, defining which attributes are allowed, required, and their types. Draft
2020-12 is the **only** accepted dialect: a schema declaring any other `$schema`
(draft-07, 2019-09, …) is a parse error, not a validation error.

```yaml
x-reqmd:
  type: software-requirements     # document type token (also a selector for upstream/coverage tokens)
  document-id: ivi                # stable document-id token, globally distinct from every type
  upstream: [system-requirements] # flat list of document-id or type tokens (no paths)
  id-prefix: IVI-FUN-             # enforce ID prefix

$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "ivi-requirements"
title: "IVI Requirements"
type: object
# Only your own attributes — status, trace, version, disposition,
# disposition-reason and requires-trace-from are built-ins (see below),
# injected automatically and rejected here as a redefinition.
required: [asil, maturity, verify]
properties:
  asil:
    type: string
    enum: [QM, A, B, C, D]
  maturity:
    type: string
    enum: [Concept, Prototype, Production, Serial]
  verify:
    type: string
    enum: [Test, Analysis, Inspection, Review]
  owner:
    type: string
  priority:
    type: string
    enum: [Low, Medium, High, Critical]
  safety_relevant:
    type: boolean
additionalProperties: false
```

#### Composing a shared base schema

A document schema may compose a shared base schema with `allOf` and a local
`$ref` instead of repeating the same properties in every directory:

```yaml
$schema: "https://json-schema.org/draft/2020-12/schema"
type: object
allOf:
  - $ref: ../shared/base.yaml
properties:
  owner:
    type: string
unevaluatedProperties: false
```

References are files in the tree, never a download: a relative `$ref` resolves
against the file that declares it, and a base schema that declares a canonical
`$id` resolves through a vendored schema directory (`.reqmd/schemas/`), never
over the network. A relative `$ref` may climb out of the inspected subtree — a
document at `spec/sw/schema.yaml` composes `../../schemas/base.yaml` — but never
out of the repository: a compilation is confined to the repository root (the
nearest directory holding `.jj` or `.git`), or to the inspected tree root when
there is none, plus every `--schema-dir`. A reference that resolves outside it —
directly or through a symlink — is a schema error naming the reference and the
boundary, because a composed tree must not be able to read a file elsewhere on
the machine. A reference that only works on the machine that wrote it — a
`file:` URL, an absolute path, a Windows drive path, a UNC path — is rejected,
in the leaf and in every referenced file, because the tree is committed and read
elsewhere. A referenced file is a shared definition, not a document: it may not
carry `x-reqmd` and may not redefine a built-in attribute, and it never receives
the injected built-ins. Editing a referenced file invalidates the compilation
that loaded it, so a stale schema is never served from cache. A referenced file
that does not exist is a schema error (exit 2), never a silently unvalidated
document.

Closing the composed object is the leaf's job, and it takes two rules. A base
template must **not** set `additionalProperties: false`: inside an `allOf`
branch that keyword sees only the branch's own `properties` (plain JSON Schema
composition semantics), so it would reject every attribute the team's leaf
declares. The leaf closes the object instead, with
`unevaluatedProperties: false`, which sees everything the composition
evaluated — base, local and injected built-ins — and rejects only a genuinely
unknown attribute.

Composed attributes are first-class everywhere: the property list is read from
the *compiled* schema, so a property the base declares is a column in `ls` and
CSV, a group in `stats`, an attribute in the HTML export, part of the
`--disjoint-check` universe, and a legal name in a strict `--filter` (no
`--relaxed-filter` needed). A property only an `anyOf`/`oneOf`/`if` branch
declares is registered too, but never as required. A base's `required` list
binds through the composition, its `enum`/`type` narrow the leaf's, and the
column order is the leaf's own key order, then the inherited names
alphabetically, then the built-in attributes.

#### Schema directories (`--schema-dir`)

A shared base is resolved by a relative `$ref`, by an `$id` vendored in a
`.reqmd/schemas/` directory found walking upward from the inspected tree to the
VCS root, or by an explicit directory:

```sh
reqmd check spec/ --schema-dir ../shared-schemas        # repeatable
REQMD_SCHEMA_DIR=../shared-schemas:./more-schemas reqmd check spec/
```

`--schema-dir` is a persistent flag (inherited by `check`, `ls`, `stats`,
`export`, `baseline`, `repin`, `watch` and `serve`) and is merged with
`REQMD_SCHEMA_DIR`, an OS path list whose empty segments are ignored. A listed
directory is indexed by `$id` and is **never** a document directory: a
`schema.yaml` inside it is a shared definition, not a tree of requirements, so
discovery skips it (as it skips `.reqmd` itself). That holds however the root
was spelled — `reqmd check spec/`, `reqmd check .` from inside `spec/` and an
absolute path all skip the same directories. `watch` and `serve` also watch
the schema directories and the directory of every file a compiled schema loaded,
so editing a vendored base re-indexes the registry, recompiles the affected
schemas and re-checks live — again regardless of how the root was spelled. The
watch set follows the session: a schema that is repointed at another vendored
directory starts watching that directory, and a `.reqmd/schemas/` directory that
appears while the session runs is indexed at the next re-read — no restart.

One window is inherent to that, and it is worth knowing. A dependency directory
the session was not already watching is only found by re-reading the dependency
list, which happens every 2 seconds (once per poll interval with the polling
fallback). An edit made inside it before that watch is installed is not reported
— the session keeps the compilation it made from the bytes it read, until the
next change in a watched path brings it back in sync. The schema *registry* has
no such window: the `.reqmd/` directories the upward discovery walk passes are
watched one by one, so a `.reqmd/` appearing above the root and a
`.reqmd/schemas/` appearing under an existing `.reqmd/` are both announced when
they appear, and every applied batch also re-stats the candidate
`.reqmd/schemas/` paths, so a missed event cannot leave a stale registry. The
tree walk installs no watch below a hidden directory, so an edit deeper inside a
`.reqmd/` that is not one of the indexed schema directories is not announced by
itself — it arrives on the next cycle a watched path triggers. None of this
needs a restart.

#### Multi-team schema composition

One central template owns the attributes every team must declare; each team
owns a leaf that adds its own. The template is vendored into the repo pinned to
a release tag, so the tree stays readable offline and a template update is a
reviewable diff:

```sh
# vendor once, pinned to a tag — <template-repo-url> is your template repository
# (git@github.com:org/reqmd-schema-template.git in this example)
git subtree add  --prefix=.reqmd/schemas/org <template-repo-url> v1.4.0 --squash
# update later
git subtree pull --prefix=.reqmd/schemas/org <template-repo-url> v1.5.0 --squash
```

| | Central template (`base.yaml`) | Team leaf (`schema.yaml`) |
|---|---|---|
| Owns | the shared attributes and their `required` list | the team's own attributes |
| `x-reqmd` | **never** — a referenced file is a shared definition | yes: `type`, `document-id`, `upstream`, `id-prefix`, … |
| `$id` | optional; a canonical `https://` URL is resolved offline through the vendored directory | optional; usually omitted so relative refs resolve against the leaf |
| Composition | may itself `$ref` a sibling template file; its relative refs resolve inside the vendored subtree | `allOf` with one `$ref` to the template |
| Object closure | **no** `additionalProperties: false` (it would reject the leaf's own attributes) | `unevaluatedProperties: false` |
| Dialect | Draft 2020-12 (`$schema` or omitted) | Draft 2020-12 |
| File name | Outside a schema directory it must not be `schema.yaml`: that name marks a *document* directory, so a base called `schema.yaml` would turn its own directory into a document with no requirements. Inside `.reqmd/schemas/` or a `--schema-dir` the name carries no meaning at all: discovery skips the whole directory, and a file there is reachable only by the `$id` it declares (or by a relative `$ref`), so any name works | always `schema.yaml` |

Two `$ref` styles are supported, and both resolve without network access:

```yaml
# 1. relative file path — the leaf carries no http(s) $id, which would turn its
#    relative refs into URLs that only a registry could resolve
allOf:
  - $ref: ../.reqmd/schemas/org/base.yaml

# 2. canonical $id URI, resolved through .reqmd/schemas/ or --schema-dir
allOf:
  - $ref: https://schemas.example.com/org/base.yaml
```

**Known limits.** Remote fetching is disabled by design, so a canonical
`https://` `$id` must be vendored in `.reqmd/schemas/` (or a `--schema-dir`)
with that exact `$id` — otherwise the reference fails closed with an actionable
message — a spelling that differs in case or in a trailing slash is a different
id, not a near match. A `--schema-dir` that exists in neither the working tree
nor either compared snapshot is an error, because you asked for it; a directory
that exists in the working tree but not at an older tag is skipped for that tag,
because the tag predates it. A directory that is in neither compared snapshot —
never committed, or committed only after the ref — is skipped for **both**
snapshots, because each snapshot reads its own tree and never the working tree. An absent `.reqmd/schemas/` directory is simply
ignored. A reference that does not resolve is a hard error (exit 2), never a
silently unvalidated document, and one `$id` claimed by two files is an error
naming both. A reference that only works on the machine that wrote it — a
`file:` URL, an absolute path, a Windows drive path, a UNC path — is rejected,
because the spec tree is committed and read elsewhere.

### 3. Built-in attributes

These attributes are reserved by reqmd and injected automatically — you must
**not** list them in `schema.yaml`:

| Attribute | Type | Description |
|-----------|------|-------------|
| `trace` | `ref[]` | Cross-document upstream references, e.g. `[SYS-001, SAFE-003]` |
| `disposition` | `enum` | How intent is addressed: `implemented`, `deferred`, or `rejected` |
| `disposition-reason` | `string` | Required when disposition ≠ `implemented` |
| `requires-trace-from` | `string[]` | Coverage expectations — which downstream document types or document-ids are expected to trace to this requirement (multiple tokens are ANDed; documents sharing a type are ORed). Omitted on a requirement → inherits the document's `x-reqmd.requires-trace-from` default when one is set. |
| `version` | `int` | Version number for trace pinning (e.g. `SYS-001~3`) |
| `status` | `enum` | Approval lifecycle. Default: `approved`. Only `approved` satisfies traceability coverage. |

All built-in attributes are **optional**. A schema may declare at most 50,000
properties across its composition: past that the JSON Schema compiler's queue
scan turns compilation quadratic (20k ≈ 2s, 100k ≈ 82s), so `reqmd` refuses the
schema with a message naming the count and the limit instead of stalling a CI
run. A directory's spec never approaches it — a generated one that does should
be split.

Redefining them in `schema.yaml` is a compile error — in the root
`properties` and in any object subschema the root is composed of (`allOf`/`anyOf`/`oneOf`/`then`/`else`
and their `$ref` targets). An `if` subschema is a condition, not a redefinition, so
`if: {properties: {status: {const: review}}}` is legal.

### 3a. Per-document coverage defaults

When every requirement in a document shares the same downstream expectation,
declare it once in `x-reqmd.requires-trace-from` instead of repeating it on
each requirement:

```yaml
x-reqmd:
  type: system-requirements
  document-id: system
  upstream: [stakeholder]
  requires-trace-from: [software-requirements]
```

Every requirement that does **not** declare its own `requires-trace-from`
attribute inherits this default. A requirement may override it by declaring the
attribute (the declared tokens replace the default entirely — no merging), and
`requires-trace-from: []` opts that single requirement out of downstream
coverage. An empty document default (`requires-trace-from: []`) opts out every
requirement in the document — useful for bottom-of-V layers. The default accepts the same tokens as the attribute (`document-id`s and document `type`s — a `type` token matches every document declaring that type; multiple tokens are ANDed while documents sharing a type are ORed), and is validated at schema compile time: an unknown token warns later with a fuzzy did-you-mean hint, and path-like or duplicate tokens are compile errors.
When neither the requirement nor the document declares a default, reqmd falls
back to generic boundary inference.

### 4. Status lifecycle

Every requirement has an approval status. The built-in enum is `[draft, approved]`.
Omitting `status` is equivalent to `status: approved` (silent default).

**Coverage rule:** only `approved` requirements count as upstream coverage
providers. A `draft` requirement can be referenced by a `trace`, but it does
**not** satisfy a `requires-trace-from:` expectation. This is the only behavioral difference
between `draft` and `approved` — drafts remain visible, exported, and clickable,
they simply do not complete a coverage chain.

```yaml
## REQ-001: System boot
```reqmd
status: approved
trace: [STK-001]
```

```yaml
## REQ-002: Power management (in progress)
```reqmd
status: draft
trace: [STK-002]
requires-trace-from: [system]
```
The `requires-trace-from: [system]` declaration will emit a warning while REQ-002 is still
`draft`, because no system-level requirement traces here yet. Bump it to
`status: approved` once downstream work is complete.

The coverage-gate message keeps authors informed:

```
no upstream trace: no approved requirement from "system" traces to this item (3 draft downstreams ignored)
```

The `(N draft downstreams ignored)` parenthetical appears only when at least
one inbound candidate was filtered by the status gate. When no inbound exists
at all, the message is silent on draft counts. Each draft downstream is counted
once, and only from the documents the token names.

> [!IMPORTANT]
> **A missing `status` counts as `approved`, so it does satisfy coverage.** A `draft` requirement may be traced to but never counts as a `requires-trace-from` provider — that is the only behavioural difference between the two.

### 4a. Extending the status enum

When the built-in enum is too narrow, declare extensions in `x-reqmd`:

```yaml
x-reqmd:
  additional-status-values: [review, in-progress]
```

Rules (violations are **config errors** at compile time):
- Values must be lowercase, matching `^[a-z][a-z0-9_-]*$`.
- `draft` and `approved` cannot be redeclared.
- Duplicates are rejected.
- An empty array (`[]`) is a no-op.

Extensions appear in the status filter and header breakdown alongside the
built-ins. Their dot color is hash-derived (DJB2a, 4 collision-free hue
regions) so authors don't need to configure colors.

### 4b. Opting out of the lifecycle

Documents that don't follow the lifecycle (legacy imports, generated specs,
one-off documents) can opt out:

```yaml
x-reqmd:
  ignore-status: true
```

In an `ignore-status` document:
- All requirements count as coverage providers, regardless of their `status`.
- The status filter is hidden in the HTML export.
- The status breakdown row is not rendered.

### 5. Directory metadata (`x-reqmd`)

The `x-reqmd` key in `schema.yaml` carries directory-level metadata. It's optional —
standard JSON Schema validators ignore it because of the `x-` prefix.

```yaml
x-reqmd:
  type: software-requirements                  # document type token
  document-id: ivi-software                    # stable document-id, globally distinct from every type
  upstream: [system-requirements]              # flat document-id/type tokens; omitted or [] = strict top boundary
  mandatory-disposition: false                 # promote missing disposition to ERROR
  external: false                              # proxy for non-reqmd artefacts
  id-prefix: IVI-FUN-                          # enforce ID prefix
  requires-trace-from: [test-specs]            # default downstream coverage tokens (doc-id or type)
```

| Field | What it does |
|-------|-------------|
| `type` | Document type token (`^[a-z0-9_-]+$`). A `type` token matches every document declaring it when used in `upstream` or `requires-trace-from`; it must be globally distinct from every declared `document-id` (a collision is ERROR `doc-token-collision`). |
| `document-id` | Stable identifier for the document (`^[a-z0-9_-]+$`). Used to disambiguate `trace: [doc-id/ID]` references and as an exact selector in `upstream`/`requires-trace-from` tokens. Only explicitly declared values participate — reqmd never derives one from a folder name — and it must not collide with any declared `type`. |
| `upstream` | Flat list of `document-id` or `type` tokens naming the documents this document's cross-document traces may target. Omitted or `[]` is a strict top boundary: cross-document traces are rejected as `undeclared-upstream`, while same-document traces are always allowed. An unresolved token warns as `unknown-upstream` (with a fuzzy did-you-mean) and never suppresses `undeclared-upstream`. A map/object shape is rejected with the path-removal message. |
| `mandatory-disposition` | When `true`, missing `disposition` becomes an **ERROR** |
| `external` | When `true`, marks as proxy directory; untraced warnings suppressed |
| `imported-from` | Import origin for the document. Imported documents group by this value in the HTML catalog (one folded group per origin, with a "Hide imported" toggle that also hides imported queue rows). `reqmd-import` defaults it from the output directory's base name when a producer omits it. |
| `id-prefix` | Enforces that all requirement IDs start with this prefix; collision is an ERROR |
| `requires-trace-from` | Document-wide default coverage expectation; inherited by requirements that don't declare their own `requires-trace-from` (see [Per-document coverage defaults](#3a-per-document-coverage-defaults)) |
| `disjoint-check` | Names an array-typed attribute (e.g. `variant`) that trace-linked requirements must share at least one value of. Repeatable as an array. Also settable via `--disjoint-check` on `check` and `watch`. A name no schema in the tree declares, or one every declaring schema types as a non-array, is a startup error rather than a check that silently passes; when a schema in the tree fails to compile, its parse error (exit 2) is reported instead. Suppression: `reqmd-suppress: [disjoint-attribute]`. |
| `additional-status-values` | Lowercase extensions to the built-in `status` enum (e.g. `[review]`). See [Status lifecycle](#4-status-lifecycle). |
| `ignore-status` | When `true`, the document opts out of the status lifecycle (see [Opting out](#4b-opting-out-of-the-lifecycle)) |

> [!WARNING]
> **The `x-reqmd` block is validated strictly.** An unknown key (a typo such as `id_prefix`), the removed `level` key (rejected with a message that it was renamed to `type`), a wrong-typed field, a path-like token, a duplicate token or a map-shaped `upstream` is a compile error: the document is a `PARSE ERROR` row, its requirements report as unvalidated, the rest of the tree is still checked, and the run exits 2. It is never silently ignored, because dropping the block would also lose its `document-id`, `type`, `id-prefix`, and `ignore-status` settings.

### 5a. Horizontal links (`format: item-ref`)

A JSON Schema property declared with `format: item-ref` links two requirements horizontally — for example `depends-on` or `superseded-by` — using the same reference grammar as `trace`: a bare ID, a `document-id/ID` qualifier, and/or a `~N` version pin. The property may be a scalar string, an array of strings, or nested inside object properties (a literal dotted key and a nested YAML map resolve to the same field segments).

```yaml
properties:
  depends-on:
    type: array
    items:
      type: string
      format: item-ref
  superseded-by:
    type: string
    format: item-ref
```

```yaml
depends-on:
  - system-controller/CAN-014~2
superseded-by: legacy-bus/LBUS-007
```

Item-ref links are deliberately **not** trace edges: they are excluded from outbound upstream enforcement, `requires-trace-from` coverage, cycle/`circular` checks, `--disjoint-check`, vertical HTML document chains and verdict rollup. An unresolved item-ref value produces `broken-ref` at **ERROR** naming the field; an outdated or predated item-ref pin produces `version-pin` at **WARNING** naming the field. `reqmd repin` rewrites top-level scalar and array item-ref pins; nested-object YAML repin is deferred. In HTML a referenced value renders as a clickable forward link with its pin/stale/broken state, and the target card shows subtle reverse backlinks grouped by field (`Referenced by (depends-on): ...`). Item-ref values remain searchable attribute values.

**Simple rule:**
- No `external` field or `external: false` → normal authored requirement directory
- `external: true` → proxy/generated directory for external or scanned artefacts

### 6. Directory layout

Any folder with a `schema.yaml` is a document directory. ReqMD validates all `.md`
files inside it (non-recursive), then recurses into subdirectories.

```
requirements/
├── stakeholder/
│   ├── schema.yaml                # type: stakeholder-needs
│   └── needs.md
├── sys/requirements/
│   ├── schema.yaml                # type: system-requirements
│   └── system-functions.md
├── swe/requirements/
│   ├── schema.yaml                # type: software-requirements
│   ├── startup.md
│   └── media.md
├── tests/swe/unit/
│   ├── schema.yaml                # type: test-spec-unit
│   └── ecum-tests.md
├── external/
│   └── autosar-ecum/
│       └── schema.yaml            # external: true — committed config only
└── .github/workflows/
    └── validate.yml               # CI: runs reqmd check on every PR
```

Discovery follows **symlinked document directories** (and a symlinked
`--results` directory) with a cycle guard, so a shared or vendored document
directory can be linked in. It does **not** read non-regular files: a FIFO,
socket, or device is rejected loudly instead of blocking the walk — a `*.md`
becomes a `PARSE ERROR` row (`reading: not a regular file`, exit 2), and a
`schema.yaml` fails discovery (`discovering documents: … not a regular file`,
exit 1). A `*.md` symlink whose target is gone reports itself as
`broken symlink -> <target>` (still exit 2). A directory holding `.md` files but
no `schema.yaml` validates nothing, so `check` names it on stderr
(`warning: <dir> has .md files but no schema.yaml`) — a warning only, the exit
code and the report are unchanged. A directory name containing `#`, `%`, `?`,
or a newline validates normally — it does not break the schema's base URI.

### 7. Document frontmatter (YAML)

Each `.md` file MAY start with YAML frontmatter delimited by `---`, parsed via
[goldmark-meta](https://github.com/yuin/goldmark-meta). The `description` key
provides document-level prose rendered in the HTML export below the document
header:

```yaml
---
description: "This document defines the **stakeholder goals** that drive all downstream requirements."
---
```

Frontmatter keys from multiple `.md` files in the same document directory are
merged with first-file-wins semantics, and are available as document metadata
(`Document.Meta`). `description` is processed through goldmark, so inline
Markdown (bold, code, links) works. Metadata never becomes content: it is not a
requirement, is not counted, traced or filtered, and does not appear in the
document body. Document *configuration* (types, upstream tokens, id prefixes)
stays in `schema.yaml`.

### 8. Goldmark extensions

ReqMD uses [goldmark](https://github.com/yuin/goldmark) for Markdown rendering
in both parsing and HTML export, with these extensions enabled:

| Extension | Package | What it does |
|-----------|---------|-------------|
| **GFM** | `github.com/yuin/goldmark/v2/extension` | Tables, strikethrough, autolinks, task lists |
| **Frontmatter** | `github.com/yuin/goldmark-meta/v2` | YAML metadata block (`---`) |
| **Alerts** | `github.com/yuin/goldmark-alert` | GitHub-style `> [!NOTE]` callouts |
| **Diagrams** | `github.com/yuin/goldmark-diagram` | Client-side Mermaid rendering from ` ```mermaid ` blocks |
| **Highlighting** | `github.com/yuin/goldmark-highlighting/v3` | Syntax-highlighted code blocks via chroma |
| **Emoji** | `github.com/yuin/goldmark-emoji/v2` | GitHub-style `:joy:` → 😊 emoji |

`reqmd` runs goldmark **v2**. The parser walks the AST with the structural
extensions (GFM, frontmatter); the presentational ones (alerts, diagrams,
highlighting, emoji) live on the HTML renderer, so a body is stored as Markdown
and rendered on export. A fenced `mermaid` block in a body or rationale therefore
renders as a diagram **only in the HTML export** — `csv`, `json`, and `ls` keep
the raw Markdown — and that one page then fetches the version-pinned Mermaid
runtime from a CDN (`SW-EXP-004`).

### 9. Attribute filtering (`--filter`)

Every command that reports on requirements (`check`, `ls`, `stats`,
`export csv|html|json`, `baseline diff`) accepts
`--filter "<expr>"` — an [expr-lang](https://expr-lang.org) expression
evaluated against a requirement's attributes plus six built-in variables
that are always accepted: `id`, `title`, `status`, `disposition`, `trace`,
`version`. A missing attribute evaluates to `nil`, so
`variant == nil` selects requirements that do not declare it, and a comparison
against a missing attribute is simply false — `version > 3` matches the
requirements that declare a `version` above 3 and skips the rest instead of
aborting. Because an absent `status` means `approved`, matching the default is
`status == nil or status == "approved"`.

The filtered subset is the *whole* world for the run: coverage, verdicts, and
findings are evaluated inside it in **both** directions, so a filtered-out
requirement can neither require nor provide coverage and its findings never
reach the counts or the exit code. Filtering one layer out of a V-model chain
therefore leaves its neighbours uncovered — pick a predicate that keeps both
sides of each edge (a shared attribute such as variant, owner, or process
area), not one that keeps a single level.

By default a referenced name must be declared in some `schema.yaml` in the
tree; anything else is a hard error, which turns typos into failures
instead of silently matching nothing:

```sh
reqmd check quickstart/14-variant-management/ --filter 'variant == "Premium"'   # ok: variant is declared
reqmd check quickstart/14-variant-management/ --filter 'variantt == "Premium"'  # error: unknown attribute
```

`--relaxed-filter` downgrades that check to a warning and additionally
allows any attribute **present on a requirement**, even when no schema
declares it (attributes are always parsed, so an undeclared one is
filterable as-is). The warning names the attribute and the run continues:

```sh
reqmd check spec/ --filter 'owner == "alice"' --relaxed-filter
# reqmd: warning: filter references attribute "owner" not declared in any schema.yaml
```

> [!TIP]
> **`--relaxed-filter` does two things:** it downgrades an undeclared attribute from a hard error to a warning, *and* it accepts an attribute present on a requirement even when no schema declares it. Good for one-off exploration; keep it off CI, where a mistyped attribute should fail rather than warn.

Use it when a team keeps informal attributes in the reqmd blocks, or while
introducing a new attribute ahead of its schema change. The HTML export
applies the same rule to its toolbar: the filter menus are built from the
scalar attributes actually present on a requirement, and undeclared ones are
shown in the card grid marked `· undeclared` (see §9a for the structured ones
the menus leave out).

> [!NOTE]
> **The HTML export opens filtered to `status: approved`.** On first load the
> viewer shows only approved requirements unless the document sets
> `x-reqmd.ignore-status: true`. This is deliberate: the first screen is what
> is approved for review. To see drafts, clear the status chip in the toolbar,
> or share an explicitly empty filter set with `?f=` — a URL that carries no
> `f=` at all gets the default back.

### 9a. Structured attributes in the HTML export

`export html` and `reqmd serve` render attributes for a human reader, not for a
machine. An object becomes a key/value list whose keys stay literal, so a
`patternProperties` key or a field path you would write in `--filter` reads
exactly as authored; an array of scalars stays inline pills; an array of objects
becomes a table whose columns are the union of the item keys, with `—` where an
item lacks one; a mixed or nested array becomes a list. An array longer than
eight items, or a deeply nested value, folds into a `<details>` disclosure that
prints expanded, and every rendered value is HTML-escaped — no
`[object Object]`, and a value containing `<` shows as that text:

```yaml
risks:
  - severity: high
    owner: billing-team
  - severity: low
```

renders as a two-column table (`severity`, `owner`), not as one JSON line.

The toolbar's filter menus offer scalar (and scalar-list) attributes only. An
attribute that carries an object or a nested array anywhere in the tree is left
out of the menus entirely, and the toolbar says so in one line: those attributes
stay searchable in the viewer (search reaches nested keys and leaf values), and
`--filter` — `any(risks, {.severity == "high"})` — remains the full-fidelity way
to scope on them. The Table view shows a compact summary instead of a blank
cell, e.g. `owner: billing-team, team: finance +1`.

Every other output stays machine-readable: CSV and the `ls` text table keep
emitting a non-scalar value as compact one-line JSON, and an `export json` row
keeps it as a JSON value inside `attrs`.

### 9b. Cross-document search

`export html` writes one `search-index.js` beside `index.html`, and every page
loads it through its own page-relative prefix, so ⌘K / Ctrl+K searches every
requirement in the tree from any page while working offline over `file://`. A
requirement matches by ID, title, document title and attribute tag, and every
hit carries its document type, status and verdict. The index carries metadata and
attribute tags only (never prose), including item-ref attribute values, is byte-identical for an unchanged tree, and
never lists a requirement imported from source code
(`x-reqmd.imported: true`). There is no size threshold: a huge tree exports the
same searchable project, only with a larger index file.

`reqmd serve` answers the same query from `/api/search` instead, where the
palette also matches body prose and rationales (the resident index keeps
stripped, length-capped plaintext). The offline export's chips narrow by
document, status and verdict while `serve`'s `/api/search` additionally accepts
and facets a document-type filter (`type`) and reports counts per document,
type, status and verdict; the offline export reports document, status and
verdict facets. With `--semantic` the
preview loads a local embedding model in the background and fuses vector matches
into the ranking; until the index is ready — or if the model cannot be loaded,
the tree is above `--semantic-max-reqs`, or the vectors would not fit the memory
limit — the palette answers from full-text search and shows which state it is
in. An unknown preset fails startup and names the valid ones.

---

## Commands

| Command | What it does |
|---------|--------------|
| `reqmd check <root>` | Validate every `.md` against its `schema.yaml`, run the trace/coverage checks, and report. `--strict` fails on WARNINGs too; `--json`; `--ignore <code>` drops a finding code (repeatable). |
| `reqmd watch <root>` | The same check, resident: re-parses only the changed file and re-runs the complete pass on every save, reporting how many **documents** changed — a cycle that re-reads several files of one document counts it once, and a results-only cycle says `results changed` instead. |
| `reqmd ls` / `reqmd stats` | Table of all content / attribute-value breakdown per document. |
| `reqmd init <dir>` | Scaffold a directory with `schema.yaml` and an example file (`--preset generic\|aspice\|results`, or a custom preset dir). |
| `reqmd export csv\|html\|json <root> -o <dir>` | CSV files, standalone HTML, or four flat NDJSON tables. |
| `reqmd serve <root>` | Live-reloading HTML preview over the resident tree (`--addr`, `--open`, `--debounce`, `--results`, `--semantic`, `--semantic-model`, `--semantic-max-reqs`). |
| `reqmd baseline diff <root> <refA> [<refB>]` | Semantic diff of the spec tree between two git refs. |
| `reqmd repin <root> [-y]` | Propose or apply `~N` version-pin updates (trace refs and top-level item-ref fields) to the upstream's current version. |
| `reqmd skill install` | Write the bundled Agent Skills into an agent skill root (`.agents/skills` by default; `--target`, `--global`, `--dir`). |

Every flag, every exit code, and every `schema.yaml` option: **[cheat sheet](https://reqmd.dev/cheat-sheet/)**.
`--filter "<expr>"`, `--relaxed-filter`, `--disjoint-check <attr>` and
`--schema-dir <path>` are shared across the reporting commands and documented
above; they are not repeated here.

Aliases: `check` = `validate` or `v`; `ls` = `list` or `l`.

`serve` also takes the search flags: `--semantic` enables the opt-in vector
search, `--semantic-model <preset>` (`blink-8m`, `multilingual`, `base-4m`)
selects the model and implies `--semantic`, and `--semantic-max-reqs <n>`
(default `50000`, `0` unlimited, negative an error) refuses the vector index
above that requirement count. Model weights are cached in `REQMD_MODEL_DIR`,
else an existing `GO_POTION_HOME`, else `<user cache>/reqmd/models`.

Environment variables: `REQMD_SCHEMA_DIR` (vendored schema path list, above),
`REQMD_MODEL_DIR` and `GO_POTION_HOME` (semantic model cache), 
`REQMD_SEMANTIC_MODEL` (default semantic preset; it selects the model for a run
that is already enabled and never turns semantic search on), `REQMD_GOGC` (GC
percent, default 100) and `REQMD_SCAN_STATS=1` (fast-scanner fallback rate on
stderr).

The examples below use a project scaffolded with `reqmd init demo/`, so every
line is reproducible.

### Example: `check`

```
=
Schema : demo — demo Requirements
File   : demo  (2 requirements)
=
  ✅  REQ-001  all attributes valid
  ✅  REQ-002  all attributes valid

Summary: 2 total, 2 valid, 0 invalid, 0 parse errors
```

- `✅` — every attribute passed schema validation and every trace check
- `⚠` — trace validation warning (broken reference, untraced, no upstream reference, disposition without reason); exits 0 unless `--strict`
- `❌` — schema validation error (missing required, wrong type, invalid enum); sets exit code 1

### Example: `ls`

```
=== demo ===
Kind       | ID                       | owner        | trace        | disposition  | disposition-reason | requires-trace-from | version      | status       |
-------------------------------------------------------------------------------------------------------------------------------------------------
section    |                          |              |              |              |              |              |              |              |
req        | REQ-001                  | Team Alpha   |              |              |              |              |              | draft        |
req        | REQ-002                  | Team Beta    | ["REQ-001"]  |              |              |              |              | draft        |
```

Every node appears in document order with a leading `Kind` column —
`req` for requirements, `section` for headings without `reqmd` blocks
(folders and leaves alike, shown with their heading text).
User-defined attributes first, then built-in attributes. Empty cells mean the
requirement didn't set that attribute. Non-string values (arrays, integers,
booleans) are formatted automatically.

### Example: `stats`

```
Requirements: 2
Documents:    1

=== demo (2 reqs, 1 item) ===
  kind:
    req                  2
    section              1
  owner:
    Team Alpha           1
    Team Beta            1
  status:
    draft                2
```

### Example: `ls --json` and `stats --json`

Both emit one object with a `documents` array. `ls --json` keeps every node in
document order in `rows`, discriminated by `kind` (`req` or `section`): `attrs`
is present on requirements only, and `id`/`title` are omitted when empty.

```json
{ "documents": [ { "path": "02-system", "properties": ["owner", "status", "trace"],
  "rows": [ { "kind": "section" },
    { "kind": "req", "id": "SYS-001", "attrs": { "owner": "Team Alpha", "status": "draft" } } ] } ] }
```

`stats --json` swaps `rows` for per-document counts plus an `attribute_stats`
breakdown of the document's declared attributes. The buckets are **string**
values: an array- or number-valued attribute still counts in `req_count`, but
it is not bucketed here.

```json
{ "documents": [ { "path": "02-system", "req_count": 2, "item_count": 1,
    "attribute_stats": { "owner": { "Team Alpha": 1, "Team Beta": 1 }, "status": { "draft": 2 } } } ],
  "total_requirements": 2, "total_documents": 1 }
```

### Example: `check --json`

```json
{
  "documents": [
    {
      "path": "demo",
      "schema_title": "demo — demo Requirements",
      "requirements": [
        {
          "id": "REQ-001",
          "valid": true
        },
        {
          "id": "REQ-002",
          "valid": true
        }
      ],
      "req_count": 2
    }
  ],
  "parse_errors": [],
  "summary": {
    "total": 2,
    "valid": 2,
    "invalid": 0,
    "parse_errors": 0,
    "warnings": 0
  },
  "version": 1,
  "exit_code": 0
}
```

The accounting rules behind `summary`:

- `total` counts **distinct requirement IDs**, not declarations — a duplicated
  ID is one requirement, counted once (and reported as `duplicate-id`).
- `valid + invalid == total`: a requirement carrying any ERROR — schema or
  graph — is `invalid` exactly once, however many findings it has.
- A document whose schema did not compile is **unvalidated**, not valid: its
  requirements appear with `id` only (the `valid` field is omitted) and the
  text report prints `⚠  <ID>  not validated: schema did not compile`. Such
  requirements are excluded from `total`/`valid`/`invalid`; the document shows
  up in `parse_errors` instead.

---

## Baseline diff

Compare two requirement baselines anchored by git tags without checking either
one out. `reqmd baseline diff <root> <refA> [<refB>]` extracts the repository at
`<root>` (usually `.`) at each ref — `<refB>` defaults to `HEAD` — via
`git archive | tar`, parses both versions through the standard pipeline, and
produces a semantic diff:

- **Requirements**: added (green `+`), removed (red `-`), and modified
  (yellow `~`) with attribute-level detail. A changed heading title is a
  **modified requirement** with an attribute change keyed `title`, and an
  array-element change is keyed by path (`variant[1]: "Sport" (new)`), not by
  a bare index. A rewritten body or rationale is a modification too, reported
  as a unified line diff under a `body:` / `rationale:` label — `-` lines in
  red, `+` lines in green, two unchanged context lines plain, and a
  `@@ -a,b +c,d @@` header only for a hunk that elides lines. Every changed
  requirement also carries `source` (its `.md` file, relative to the compared
  tree) and `line` (the 1-based line of its heading, so a consumer can link
  straight to it): the newer snapshot's file for an added or modified
  requirement, the older one's for a removed requirement.
- **Schemas**: the compiled property projection of each document's schema —
  properties added or removed and, per property, a change to its `type`, its
  `enum`, its `required` flag or its array `items`. A property that appears or
  vanishes is reported leaf by leaf (`properties.risk.type`,
  `properties.risk.required`, …), and a `type` or `enum` list is compared as a
  **set**: gaining a value is one line naming the whole set, while reordering one
  is not a change at all. The projection is read from the *compiled* schema, so a
  change confined to a composed base schema is reported too, not only a change to
  a directory's own `schema.yaml`. Formatting, comment and keyword-order edits
  that leave the projection unchanged are not reported.

`--filter` is compiled **once** over both snapshots' schemas, so filtering on
an attribute that only the newer ref declares works (with `--relaxed-filter`,
an attribute no snapshot declares warns a single time). A filter that keeps no
requirement in either snapshot warns rather than printing an empty diff that
reads as "nothing changed".

A requirement ID declared twice in one document is reported as a `duplicates`
entry (and on stderr) instead of vanishing: the diff keeps the first
declaration, the identity the graph uses.

### Body and rationale diffs

Prose is content, not metadata, so a body or rationale that changed makes a
requirement **modified** even when every attribute is identical. Both texts are
normalized before comparing — CRLF and lone CR become LF, trailing spaces and
tabs are dropped from each line, and leading/trailing blank lines are trimmed —
so an editor that only reformatted the file reports nothing, while blank lines
and indentation *inside* the prose are content and survive. A text that differs
after normalization is rendered as a unified diff: `-old` in red, `+new` in
green, two context lines around each change, and a `@@ -a,b +c,d @@` header only
when the hunk elides lines. Hunks merge when at most four unchanged lines
separate them, and a text that is empty on one side diffs from/to zero lines.

The rendering is capped at 40 lines, keeping both the head and the tail so a
whole-paragraph rewrite still shows the new text, with the dropped lines named
as `... (N more lines omitted)`; `added` and `removed` always count the full
diff, not the part that fits. Alignment is stdlib-only: the common prefix and
suffix lines are trimmed first (cheap, and they come back as context where a
hunk needs them), an int32 LCS table aligns the differing middle, and a table
larger than 400,000 cells degrades to every old line removed followed by every
new line added — a whole-paragraph edit reads the same either way, and the
report never allocates a matrix that size.

An added, removed or unchanged requirement never carries a prose diff, and a
nil diff is what keeps a tree whose prose did not move byte-identical to the
report it printed before prose diffs existed.

Use `--json` for a structured report suitable for CI or release-note generation.
Each modified requirement carries `bodyDiff` and/or `rationaleDiff` objects —
`{"lines": [...], "added": N, "removed": N, "omitted": N}` — where `lines`
holds the unified-diff lines (`-`, `+`, a leading space for context, `@@` for a
hunk header), `added`/`removed` cover the whole diff, and `omitted` appears only
when the rendered lines were capped. Both fields are absent when the text did
not change.

```json
{
  "documents": [
    {
      "path": "02-system",
      "requirements": [
        {
          "id": "SYS-FMT-001",
          "category": "modified",
          "docPath": "02-system",
          "source": "02-system/features.md",
          "line": 17,
          "attrChanges": [{"key": "priority", "oldVal": "High", "newVal": "Critical"}],
          "bodyDiff": {
            "lines": [
              " The system shall format the storage",
              "+A second pass shall verify the partition table.",
              " and report the result."
            ],
            "added": 1,
            "removed": 0
          },
          "rationaleDiff": {
            "lines": ["-Fast boot matters.", "+Fast boot matters more than throughput."],
            "added": 1,
            "removed": 1
          }
        }
      ]
    }
  ]
}
```

Errors exit non-zero — a missing tag or a failed `git archive` exits 1, while a
snapshot that cannot be parsed prints its `PARSE ERROR` rows and exits 2, like
any other tree-reading command — but a *successful* diff exits `0`: the changes
it reports are informational, not validation failures.

```sh
reqmd baseline diff . v1.0.0 v1.1.0
```

Example output (illustrative):

```text
=== Baseline Diff: v1.0.0 → v1.1.0 ===

--- ivi-requirements/ ---
  + IVI-FUN-004  (added)
  - IVI-FUN-002  (removed)
  ~ IVI-FUN-001  (modified)
      asil: "QM" → "B"
      trace: [SYS-001] → [SYS-001, SAFE-003]
      body:
         The system shall display the home screen within 5 seconds
        -after ignition on.
        +after the ignition is switched on, provided the head unit is
        +operational.
      rationale:
        -Fast startup improves perceived quality.
        +Fast startup improves perceived quality and first-use trust.

--- Schema Changes ---
ivi-requirements/
  ~ properties.asil.enum: [A, B] → [A, B, C]
  ~ properties.asil.required: <nil> → true
  ~ properties.notes: <nil> → {}
  ~ properties.owner.type: <nil> → [string]
  ~ properties.safety_relevant.type: [boolean, string] → [string]
  ~ properties.variant.items.enum: [Base] → [Base, Premium]

Summary: 1 added, 1 removed, 1 modified, 3 unchanged
```

The extraction uses `git archive` so no working-tree checkout or extra worktree
is needed; both baselines are processed in temporary directories. `<root>` may be
a spec tree inside a larger repository: the compared repository is its git work
tree, the whole repository is extracted, the documents are read from `<root>`'s
subtree of the extraction, and reported paths stay relative to `<root>`. Each
snapshot compiles against **its own** schema directories: the `.reqmd/schemas/`
registry is read from the extracted tree (walking upward from `<root>`'s subtree
to the repository root), and an in-repo `--schema-dir` is read from the
snapshot's copy, so a tag tree never sees uncommitted working-tree schema bytes —
and that directory is excluded from document discovery in both snapshots, so its
`schema.yaml` is never diffed as a document. A schema directory that lives
outside the compared repository stays indexed as configured, exactly as it is for
a working-tree run.

### Submodule changes

When comparing two git tags, `reqmd baseline diff` also reports submodule
changes (pinned commit SHA differences) in a `--- Submodule Changes ---`
section. This is always-on and uses `git ls-tree -t <tag>` to read the
submodule pins. The section is hidden when the repository has no submodules.

Example output:

```
--- Submodule Changes ---
  vendor/spec-a:  a1b2c3d  →  e4f5g6h  (updated)
  vendor/spec-b:  f7g8h9i  →  (removed)
  vendor/spec-c:  (added)   →  j0k1l2m
```

---

## Trace validation in detail

The `trace` attribute links requirements across documents. Each value is a
requirement ID (uppercase letters, digits, hyphens) with optional version pinning
(e.g. `SYS-001~3` means "fulfills SYS-001 version 3").

### Version pins

A downstream requirement can pin the upstream version it was last verified
against. When the upstream `version` is bumped, the pin becomes stale and
reqmd flags the downstream as needing re-verification (change-impact analysis,
ISO 29148).

```yaml
# Upstream declares its current version
```reqmd
id: UP-001
version: 3
```

```yaml
# Downstream pins the version it was verified against
```reqmd
id: DN-001
trace: [UP-001~2]   # re-verify against UP-001 v3
```

Findings:

| Condition | Meaning | Level | Demote with |
|-----------|---------|-------|-------------|
| `pin < upstream.version` | Outdated — upstream bumped, downstream needs re-verify | **ERROR** | `--ignore version-pin` |
| `pin > upstream.version` | Predated — downstream claims a non-existent version | **ERROR** | (never — data integrity) |
| `pin == upstream.version` | Current | — | — |
| No pin | No version check applies | — | — |
| Upstream `version: 0` / unset | No ground truth to compare | — | — |
| Upstream `x-reqmd.external: true` | Out of scope | — | — |

A pin on a `format: item-ref` attribute is checked with the same predicate and reported at WARNING naming the field; trace pins remain ERROR.

Suppression per-requirement: `reqmd-suppress: [version-pin]`.

`version` and the authored `~N` pin are plain integers with no 32-bit ceiling:
`version: 3000000000` reported against a `~3000000000` pin compares exactly
(equal → current, off by one → outdated/predated, with the real numbers in the
message).

Bulk-fix all outdated pins in a tree with `reqmd repin <root> --yes`
(prints a dry-run change list by default; safe to re-run after
applying). `repin` rewrites **only the trace reference value** — an `~N` inside
`disposition-reason`, a custom attribute, or body prose is left byte-identical,
quoted trace items keep their quoting, and a `reqmd` fence left unclosed at EOF
is still rewritten. A requirement whose `reqmd-suppress` names `version-pin` is
skipped. A trace list that names one target twice is each pin's own claim:
every outdated pin in it is rewritten, not only the last one. The dry run lists
every delta (predated ones included, since they are not applied) and summarises
them by kind — `N outdated, N unpinned, N predated` —
while the prompt and `applied N changes` count only the pins that will be/were
actually written; predated pins are then listed again as skipped, for manual
review. `repin` also rewrites `~N` pins on top-level scalar and array
`format: item-ref` fields; nested-object item-ref repin is deferred (a
documented shortcut).

> [!WARNING]
> **A `predated` pin (pin ahead of the upstream `version`) is always an ERROR and `repin` never rewrites it** — it signals that the upstream needs attention, not the downstream. `--ignore version-pin` drops the finding entirely; `reqmd repin` is the fix for `outdated`.

When multiple documents share the same ID prefix (e.g., two teams both use `STK-`), use a stable `document-id` to qualify references:

```yaml
trace:
  - stakeholder-a/STK-001   # `stakeholder-a` is x-reqmd.document-id, not a directory path
  - STK-002                 # unqualified: works when ID is globally unique
```

A qualified reference (`stakeholder-a/STK-001`) resolves by **document-id only** — never by directory path — so a result does not depend on how the spec root was spelled (`.` vs `spec/` vs an absolute path). Use document-ID-qualified references when integrating independently-authored documents, including git submodules; reqmd reports no separate "ambiguous reference" finding, so a duplicated ID is caught by `duplicate-id` and a reference to it is your signal to qualify it.

Declared `document-id` and document `type` values must be globally disjoint across the loaded tree: a document-id that equals a declared type is an ERROR `doc-token-collision` (`document-id %q collides with document type %q`). `document-id` is empty unless explicitly declared — reqmd never derives it from directory names — and only declared document-ids participate in token resolution.


ReqMD builds an **ephemeral graph** of all requirements and their traces, then
runs these checks:

| Check | Code | Level | Condition | Exit code? |
|-------|------|-------|-----------|------------|
| **Broken reference** | `broken-ref` | WARNING (ERROR for item-ref) | `trace` references an ID not found in any document (WARNING); an unresolved `format: item-ref` value is ERROR naming the attribute field | No (item-ref: **Yes**) |
| **Circular dependency** | `circular` | ERROR | Cycle detected via DFS along `TRACES` edges | **Yes** |
| **requires-trace-from coverage** | `missing-coverage` | WARNING | When a requirement declares `requires-trace-from: [..]` (or inherits a `x-reqmd.requires-trace-from` document default), at least one inbound edge must originate from each named `document-id` or `type` (multiple tokens are ANDed; documents sharing a type are ORed) | No |
| **Unknown coverage source** | `unknown-coverage-source` | WARNING | A `requires-trace-from` token names neither a declared `document-id` nor a declared `type`; a fuzzy did-you-mean hint is appended when close | No |
| **Untraced (generic)** | `untraced` | WARNING | Fallback: no incoming traces, not a top- or bottom-boundary dir, not a sub-req, no `requires-trace-from` and no document default | No |
| **No upstream reference (generic)** | `no-downstream` | WARNING | Fallback: no outgoing traces, not a top-boundary dir, no `requires-trace-from` and no document default | No |
| **Disposition without reason** | `disposition-reason` | WARNING | `disposition` is `deferred`/`rejected` but reason is missing | No |
| **Mandatory disposition** | `mandatory-disposition` | ERROR | `mandatory-disposition: true` and `disposition` is missing | **Yes** |
| **ID prefix mismatch** | `id-prefix` | ERROR | ID doesn't start with directory's `id-prefix` | **Yes** |
| **ID prefix collision** | `id-prefix` | ERROR | Two directories declare the same `id-prefix` | **Yes** |
| **Duplicate ID** | `duplicate-id` | ERROR | Same requirement ID defined in two different documents | **Yes** |
| **Duplicate document-id** | `duplicate-document-id` | ERROR | Two documents declare the same `x-reqmd.document-id`, which would misroute every `doc-id/ID` reference | **Yes** |
| **Document-id/type collision** | `doc-token-collision` | ERROR | A declared `document-id` equals a declared document `type` anywhere in the loaded tree (the document-id and type namespaces must be disjoint) | **Yes** |
| **Attribute validation** | `schema` | ERROR | A `reqmd` block does not validate against the directory's schema (a missing required attribute, a value outside an `enum`, an undeclared attribute). Carries `source` and `line` like a graph finding; `--ignore schema` does not silence it, because it is a validation failure rather than a graph check | **Yes** |
| **Unknown upstream token** | `unknown-upstream` | WARNING | An `x-reqmd.upstream` token resolves to no declared `document-id` or `type`; reported per **document** with a fuzzy did-you-mean hint. Never suppresses `undeclared-upstream` | No |
| **Undeclared upstream** | `undeclared-upstream` | ERROR | A cross-document trace edge targets a document not matched by any token in the source document's `x-reqmd.upstream`. Same-document traces are always allowed; omitted/empty upstream is strict; section/synthetic/result nodes are skipped; blamed on the source requirement and suppressible | **Yes** |
| **Version pin outdated** | `version-pin` | ERROR (WARNING for item-ref) | `trace: [UP-001~2]` but `UP-001` is at `version: 3` — upstream bumped, downstream needs re-verify. Drop it with `--ignore version-pin`; an item-ref pin reports at WARNING naming the field | **Yes** |
| **Version pin predated** | `version-pin` | ERROR (WARNING for item-ref) | `trace: [UP-001~5]` but `UP-001` is at `version: 2` — downstream claims a version that doesn't exist | **Yes** |
| **Disjoint attribute** | `disjoint-attribute` | ERROR | A `--disjoint-check <attr>` is active and a trace link's source and target have zero overlapping values for that attribute (empty/absent = "applies to all", exempt) | **Yes** |
| **Missing verdict** | `missing-verdict` | WARNING | An approved verification measure (a requirement with a `verify` attribute) has no verification result tracing to it. Only fires when `--results` is supplied. | No |
| **Failing verdict** | `failing-verdict` | ERROR | A verification measure's latest result has outcome `fail`. Only fires when `--results` is supplied. | **Yes** |
| **Verdict** | `verdict` | INFO | A measure's rolled-up verdict, reported for the record. Only fires when `--results` is supplied. | No |
| **Unbound result** | `unbound-result` | WARNING | A verification entry declares `x-reqmd` but binds to no requirement or test case | No |

Each finding carries its `code` in `check --json` (`findings[].code`) and in `export json`'s `findings.ndjson`, so CI annotations and dashboards key on a stable string instead of matching message text. The exit-code column is the default behaviour; `check --strict` makes every WARNING exit 1 as well. There is no `missing-parent` finding: a requirement's parent comes from the heading nesting, so it always exists — and that parent edge is **structure, not a trace reference**. It creates no circular-trace or disjoint-attribute error and does not satisfy `requires-trace-from` coverage; only authored `trace` entries do.

Boundary inference: a document whose `x-reqmd.upstream` is omitted or `[]`
(or that is `external: true`) is **top-boundary** (generic untraced suppressed;
its cross-document traces are ERROR `undeclared-upstream` because its upstream
set is empty). A document that no other distinct document resolves an upstream
token to is **bottom-boundary** (generic untraced and generic
no-upstream-reference suppressed). Unresolved tokens do not make a document a
root. For fine-grained control, declare
`requires-trace-from: [..]` on a requirement — or once per document via
`x-reqmd.requires-trace-from` (see [Per-document coverage defaults](#3a-per-document-coverage-defaults))
— to specify exactly which document-ids or types must trace to it; use
`requires-trace-from: []` to explicitly opt out of generic boundary coverage.

Per-requirement check suppression uses the `reqmd-suppress` attr, which the
parser strips before validation — it never needs a `schema.yaml` declaration:
```yaml
reqmd-suppress:
  - untraced
  - id-prefix
```
Only **ERROR** level checks affect the exit code by default; WARNING and INFO are
informational. `check --strict` promotes every WARNING to a failure — that is
the CI gate, because otherwise a broken reference, an unknown upstream token or
an unknown coverage source leaves the run green.

Supported suppression names: `broken-ref`, `circular`, `untraced`, `no-downstream`,
`undeclared-upstream`, `disposition-reason`, `mandatory-disposition`, `id-prefix`, `version-pin`,
`requires-trace-from-coverage`, `missing-verdict`, `failing-verdict`,
`disjoint-attribute`.

`duplicate-document-id`, `doc-token-collision` and `unknown-upstream` are
**document-level** findings: they belong to the document, so `reqmd-suppress`
on a requirement cannot silence them — only `reqmd check --ignore <code>` does.

> The coverage finding reports the JSON code `missing-coverage` but is suppressed
> as `requires-trace-from-coverage`; the other names match their codes exactly.

## Best practices

Five rules that keep a real multi-team spec tree sound — the [site page](https://reqmd.dev/best-practices/) expands each with examples:

1. **Keep `document-id` and `type` globally disjoint.** Give every independently maintained document a unique `document-id` (never derived from its folder) and a `type` shared by documents that play the same role; a collision is ERROR `doc-token-collision`.
2. **Use asymmetric multi-subsystem linking with a two-line contract.** A downstream document pins an exact parent via an explicit `document-id` in `upstream` (e.g. `upstream: [system-brake]`), while the upstream document stays decoupled with a type token in `requires-trace-from` (e.g. `requires-trace-from: [software-requirements]`). Remember that multiple tokens in a list are ANDed and multiple documents sharing a type are ORed; use an explicit `document-id` when a specific document is mandatory.
3. **Separate test levels as the V-model does.** Follow ASPICE 4.0 / ISO 29119-2: unit tests verify software requirements, integration tests verify interfaces/system requirements, and qualification tests verify stakeholder needs — one test specification document per level, with explicit `trace` edges to the measures it verifies.
4. **Handle derived items explicitly.** A requirement with no upper-level parent shall either name its originating analysis or architecture document in `upstream` or declare `reqmd-suppress: [untraced]` with a mandatory `*Rationale:*` explaining the derivation.
5. **Keep vertical and horizontal traceability separate.** Vertical fulfillment uses `trace` (enforced upstream, audited for coverage and cycles). Horizontal relationships such as `depends-on` or `superseded-by` use JSON Schema `format: item-ref` — checked for broken references and stale pins, shown in HTML with forward links and reverse backlinks, and never mixed into vertical checks.

## FAQ

### How do I trace to a parent document when its path is unknown?

Paths are never required. Declare tokens in the parent and child schemas and trace by `document-id` or document `type`:

```yaml
# system/schema.yaml
x-reqmd:
  document-id: system
  type: system-requirements
  upstream: [stakeholder-needs]   # type token: any document declaring this type is an allowed parent
```

```yaml
# stakeholder/schema.yaml
x-reqmd:
  document-id: stakeholder
  type: stakeholder-needs
  requires-trace-from: [system]   # exact document-id: this specific document must trace up
```

Reference the parent by document ID in Markdown attributes:

```yaml
trace:
  - stakeholder/STK-001
```

Use the same tokens in `requires-trace-from`, for example
`requires-trace-from: [system-requirements]` (a type token matches every document declaring that type; multiple tokens are ANDed while documents sharing a type are ORed). When the documents are assembled, run `reqmd check` from a common root containing all submodules. ReqMD discovers all schemas below that root and resolves `document-id/requirement-id` references.

An `upstream` token that matches no declared document-id or type is WARNING
`unknown-upstream` with a fuzzy did-you-mean hint; a cross-document trace to a
document not matched by the source document's `upstream` is ERROR
`undeclared-upstream`. Omitted or empty `upstream` is a strict top boundary, and
same-document traces are always allowed. The HTML chain cards show real
cross-document trace pairs with counts, planned explicit document-id upstream
targets (muted, hidden when `--filter` is active), omit zero-trace type tokens,
and highlight traces that violate upstream as violations. `external: true` is
not a path workaround; it changes the document's validation and boundary
semantics.

See [`quickstart/10-submodule-configuration/`](quickstart/10-submodule-configuration/)
for a complete three-level example.

## Disposition workflow

When a stakeholder requirement can't be immediately implemented, use the built-in
`disposition` + `disposition-reason` attributes instead of leaving silent gaps:

```yaml
disposition: deferred
disposition-reason: "Deferred to v2.0 — HW SPI interface not available until next PCB revision"
```

| Disposition | What it signals | Rationale needed? |
|-------------|-----------------|-------------------|
| `implemented` | Actively developed | No |
| `deferred` | Accepted, postponed | **Yes** |
| `rejected` | Not accepted | **Yes** |

Disposition is orthogonal to trace coverage. Use `requires-trace-from: []` to explicitly state that no downstream coverage is expected.

## Importing requirements

Requirements rarely start inside reqmd. Two import paths share one JSON **exchange
format** (the [exchange format v1](https://reqmd.dev/exchange/v1/)) and one renderer, so no importer can produce invalid
Markdown or drift from the schema rules:

```mermaid
flowchart TD
  ALM["DOORS · codeBeamer<br/>CSV · your script"]:::external
  CODE["tree-sitter source<br/>reqmd-code"]:::tool
  BUNDLE(["Exchange bundle v1<br/>JSON contract"]):::hero
  IMP[["reqmd-import<br/>sole MD/YAML writer"]]:::tool
  OUT[".md + schema.yaml"]:::artifact
  CHK("reqmd check"):::tool

  ALM -->|JSON| BUNDLE
  CODE -->|JSON| BUNDLE
  BUNDLE -->|single renderer| IMP
  IMP ==>|writes| OUT
  OUT -.->|validates| CHK

  classDef hero fill:#4f46e5,stroke:#3730a3,stroke-width:2px,color:#ffffff
  classDef tool fill:#eef2ff,stroke:#4f46e5,stroke-width:2px,color:#18181b
  classDef external fill:#f4f4f5,stroke:#71717a,stroke-width:1.5px,color:#18181b
  classDef artifact fill:#ecfdf5,stroke:#16a34a,stroke-width:1.5px,color:#18181b
```

> [!IMPORTANT]
> **Producers only emit the bundle — `reqmd-import` is the only writer of Markdown/YAML**, so no importer formats a heading or a reqmd block itself. Every `body` must contain no headings, and the renderer rejects one: a heading in a body would become a node of its own and steal the next item's block. `refs` and resolved `links` must be legal reqmd requirement IDs, and a requirement needs a `title` — the renderer checks the invariants of the tree it is about to write, not only the shape of the JSON. That includes the **rendered** ID: an `x-reqmd.id-prefix` whose value ends up producing `DOORS: 17` is rejected (`contains ": "`, which reqmd reads as the end of the ID) instead of writing an ID that parses as something else. The imported root document declares no upstream tokens (reqmd-code's root declares explicit `document-id: imported-root`, distinct from the shared `type: imported-requirements`), so it is a strict top boundary and a fresh import raises no `unknown-upstream` or `undeclared-upstream` finding. Both `reqmd-code` and `reqmd-import` accept a repeatable `--upstream <token>` flag: `reqmd-code` applies the tokens to every package document but never the root and automatically adds the `imported-requirements` type token to a package's `upstream` when it emits a cross-package symbol or test trace; `reqmd-import` appends the tokens to every rendered document.

**Source code.** `reqmd-code` extracts functions, types, and methods from C, C++,
Go, Python, and Rust via tree-sitter and emits an exchange bundle; `reqmd-import`
renders it as generated proxy documents, so traces from authored requirements
resolve down to the code that implements them:

```sh
reqmd-code . --id-prefix CODE- --link-tests --heuristic-traces | reqmd-import -o spec/03-software/code-proxies
# Repeatable --upstream tokens apply to package documents (root stays strict top)
reqmd-code . --upstream system-requirements | reqmd-import -o spec/03-software/code-proxies
reqmd check spec/
```

The operand is the repository root, not one package tree: `.` is what produces
the committed `spec/03-software/code-proxies/` pages, `reqmd-code/`,
`reqmd-import/` and `python/` included. A narrower operand such as `./internal` regenerates a
tree that silently loses those modules.

A legal but non-ASCII identifier is importable: `reqmd-code` sanitises the
symbol name into ASCII for the ID segment (`lämpen_steuerung` →
`IMP-mod-l_mpen_steuerung-fcc952b`) and keeps the original name as the title.
Uniqueness still comes from the hash suffix, so two symbols that sanitise alike
stay distinct.

`reqmd-code` also links a unit test to the code it tests. Put a `reqmd:trace`
directive in the test's doc comment:

```go
// reqmd:trace Parse
// reqmd:trace Parser.Parse
// reqmd:trace clang/Parse
// reqmd:trace SW-PAR-001~2
// reqmd:trace none
func TestParseFromDisk(t *testing.T) {}
```

One target per line (or comma-separated): a bare `Name`/`Type.Method` is a
symbol in the same package, `Parser::Parse` is accepted for `Parser.Parse`,
`pkg/Name` is package-qualified, a requirement ID is passed through to
`trace:`, and `none` opts out of convention linking. An inline `// comment` on
a directive line is part of the target and is rejected as malformed.

Symbol targets resolve exactly (case-sensitive, no prefix matching) and become
real trace edges to the generated requirement. An unknown, ambiguous, or
malformed directive fails the extraction — before any bundle is written — with
a batched diagnostic. `--link-tests` (off by default) links tests that have no
directive by name (`TestParse` → `Parse`, `test_parse` → `parse`, methods
as `Type_Method` or their bare name when unambiguous); explicit directives win and an ambiguous convention match only
warns. Details and per-language limits:
[reqmd-code](https://reqmd.dev/import/reqmd-code/).

**ALM tools.** Any tool that can export CSV can feed reqmd. The Python package
[`reqmd-io`](https://pypi.org/project/reqmd-io/) (`pip install reqmd-io`) emits
the same exchange format from typed dataclasses, and the repo ships a generic
DOORS/codeBeamer CSV reader:

```sh
python python/examples/csv_import.py doors-export.csv -o /tmp/doors.json --id-prefix DOORS-
reqmd-import /tmp/doors.json -o spec/00-doors/
```

Rendered documents are generated — review them as diffs, commit them, and trace
to them like any other requirement. See
[`quickstart/15-custom-importers/`](quickstart/15-custom-importers/) for a
worked example.

### Worked example — deferred with rationale (passes)

```markdown
## STAKE-007
```reqmd
status: approved
disposition: deferred
disposition-reason: "Deferred to Phase 2 per steering committee 2025-03-14"
```
The system shall support over-the-air firmware updates for all ECUs.
```
**Result:** ✅ `disposition: deferred` requires reason. Reason present → no
"disposition without reason" warning. `requires-trace-from: []` → no "no upstream reference" warning.
No `trace` → correct for a postponed need.

### Worked example — rejected without reason (warning)

```markdown
## STAKE-008
```reqmd
status: approved
disposition: rejected
```
The system shall support wireless charging.
```
**Result:** ⚠ WARNING — `disposition: rejected` but no `disposition-reason` provided.

---
## Verification & validation results

reqmd traces the left side of the V-model (stakeholder → system → software →
test specs). The `--results` flag closes the right side by loading ephemeral
verification results and running outcome-gated checks against the
verification measures (requirements with a `verify` attribute).

Results are **ephemeral**: they are loaded per `check` invocation, never
written to the spec repo. This keeps CI run-to-run churn out of git and
out of `baseline diff`.

### Two ingestion paths, one flag

```
reqmd check <root> --results ./ci-out/ --results ./reviews/
```

Each `--results` path is auto-detected:

- **Directory** (walked):
  - `.ctrf.json` → parsed as a [CTRF](https://ctrf.io/) report.
  - Plain `.json` with a CTRF top-level `results` object → parsed as CTRF.
  - Other `.json` (coverage.json, junit exports) → skipped silently.
  - Subdirectories with a `schema.yaml` → loaded as **manual results**
    (markdown `reqmd` blocks with `x-reqmd.outcome`, `x-reqmd.verifier`,
    `x-reqmd.evidence`, `x-reqmd.verified-at`, `trace: [MEASURE-ID]`).
- **File**: parsed as CTRF (`.ctrf.json` or CTRF-shaped `.json`).

### CTRF mapping (automated tests)

Each CTRF `results.tests[]` entry carries an `extra.x-reqmd` block that
binds the run to the spec. All fields are optional:

| Field | What it does |
|---|---|
| `id` | Binds the result directly to a measure requirement ID (optional `~N` pin). The requirement itself is the verification measure. |
| `case` | A stable test-case identity for this run. With `id`, it keys the result (several cases may attach to one measure); without `id` it names a synthesized test case. |
| `verifies` | Upstream requirement IDs the test exercises (optional `~N` pins). Without `id` it synthesizes a test case `TC:<case>` that traces to these requirements, where `<case>` is the explicit `case` when given, otherwise the normalized `suite/name` (the bare test name when the report has no suite). |
| `description` | Markdown body for a synthesized test case (used only when the result binds to a case, never to an authored node). |

A test with neither `id` nor `verifies` is uninstrumented and skipped
silently, so suites can adopt reqmd incrementally. A test that declares
`x-reqmd` but binds nothing (e.g. `case` only) yields an `unbound-result`
WARNING (silence it with `--ignore unbound-result`).

CTRF `status` → reqmd `outcome`:

| CTRF status | reqmd outcome |
|---|---|
| `passed` | `pass` |
| `failed` | `fail` |
| `skipped` | `skipped` |
| `pending` / `other` / unknown | `inconclusive` |
| any status + `flaky: true` | `inconclusive` |

The CTRF file itself (duration, logs, extra fields) is the "corresponding
verification measure data" every ASPICE record BP requires; it is linked
from the result's `x-reqmd.evidence` field.

### Manual results (review / inspection / analysis)

> [!WARNING]
> **A result markdown with no `trace:` binds to its own requirement ID** — a self-edge that satisfies no measure and raises no warning, so it reads like a passing record while verifying nothing. `x-reqmd.verified-at` takes an RFC 3339 date-time or a bare `YYYY-MM-DD` date (midnight UTC).

For non-test methods, author results as markdown with a user-supplied
`schema.yaml` in a directory outside the spec root:

```yaml
# example manual-results schema.yaml
$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "verify-results"
title: "Verification Results"
type: object
required: [x-reqmd.outcome, x-reqmd.verifier, x-reqmd.verified-at]
properties:
  x-reqmd.outcome: { enum: [pass, fail, skipped, inconclusive] }
  x-reqmd.verifier: { type: string }
  x-reqmd.evidence: { type: string, description: "URI/path to minutes, record, or CTRF file" }
  x-reqmd.verified-at: { type: string, format: date-time }
additionalProperties: false
x-reqmd:
  type: verify-results
  document-id: reviews
```

```markdown
## VR-001: Parser review result
```reqmd
x-reqmd.outcome: pass
x-reqmd.verifier: "D. Author"
x-reqmd.verified-at: 2026-07-15T09:30:00Z
trace: [TST-FIX-001]
```
Parser review passed.
```

That results `schema.yaml` compiles against the **invocation's** schema registry —
the `.reqmd/schemas/` directories discovered upward from the spec root plus every
`--schema-dir`/`REQMD_SCHEMA_DIR` entry — so a result schema may compose a
vendored base by `$id` exactly as a document schema does. It may also use a
relative `$ref`, confined like any other: to the repository root found walking up
from the results schema's directory, or to the inspected spec root when there is
none. A results directory does **not** get its own auto-discovered
`.reqmd/schemas/` registry: it is an input, not a tree root, so the registry is
the one the spec root produced.

`x-reqmd.verified-at` takes an RFC 3339 date-time (as above) or a bare
`YYYY-MM-DD` date, which means midnight UTC. It is the ordering timestamp:
the latest result per (measure, case) wins, using the same latest-wins rule
as CTRF `tests[].stop`.

Two things to watch when authoring a result:

- A manual result with **no** `trace` binds to its own ID. That is a
  self-edge: it satisfies no measure and raises no warning, so a result that
  silently verifies nothing looks like a passing record. Always state the
  measure.
- `trace` may also target a synthesized test case, `trace: [TC:<case>]`,
  using the same case key a CTRF entry produced (`suite/name`, or the bare
  test name when the report has no suite).

### Outcome-gated checks

When `--results` is supplied, checks run against each measure's rolled-up
**evidence set**: its own attached results plus the results of approved
downstream test cases (authored or synthesized) in its inbound trace
closure. Aggregation is strict — any `fail` → fail, else inconclusive →
inconclusive, else skipped → skipped, else pass. Draft measures and
deferred/rejected dispositions are skipped.

| Check | Level | Condition | Suppression |
|---|---|---|---|
| **missing-verdict** | WARNING | An approved measure's evidence set is empty. Draft downstream cases are reported as ignored. | `reqmd-suppress: [missing-verdict]` |
| **failing-verdict** | ERROR | A measure's rolled-up verdict is `fail`; the message names the failing case(s). | `reqmd-suppress: [failing-verdict]` |

Result-attributed findings (stale version pins on result edges,
`unbound-result`) are reported in a dedicated **Verification results**
section of `check` output and in the JSON `results` array.

The existing **version-pin** check also applies to result→measure and
case→requirement traces: pin a result with `MEASURE-ID~3` against a measure
now at `version: 4` and the `outdated` finding fires (drop it with
`--ignore version-pin`). This is how stale-verdict is detected — no new check,
just the existing one on a new edge type.

### History

Result history is not stored in-file. Each run loads the latest CTRF /
manual results; the previous run's results are discarded. Across all
`--results` inputs, the latest result per (measure, case) wins by CTRF
`tests[].stop` (ms-epoch) or manual `x-reqmd.verified-at` (RFC 3339
date-time, or a bare date read as midnight UTC). Run-to-run history lives
in CI artifacts, not in reqmd.

Two results for the same measure with the **same** `stop` merge fail-wins
regardless of their order in `tests[]` (fail beats inconclusive, skipped, and
pass), so a duplicated timestamp cannot hide a failure. `start`/`stop` may be
fractional — a non-integer timestamp is accepted instead of aborting the run.

### Exporting results

All export formats support `--results`:

| Format | What `--results` adds |
|--------|----------------------|
| **CSV** | Three extra columns: `Verdict` (rolled-up pass/fail/skipped/inconclusive), `Verdict Source` (result file) and `Verdict Cases` (the case keys that contributed, `; `-joined) |
| **HTML** | Color-coded verdict chips on measure cards — green (pass), red (fail), orange (inconclusive), gray (skipped), plus an explicit **no verdict** chip for eligible measures without a result. The rolled-up evidence list shows the contributing case, outcome, and source file. |
| **JSON** | `results.ndjson` — one row per measure verdict (rolled-up outcome, contributing cases, source). Only with `--results`; otherwise the file is written empty. |

The CSV header is `Kind,ID,Title,<properties…>,Body,Rationale[,Verdict…]`. Every
header is unique: a schema property named like one of those fixed columns
(`Kind`, `Body`, …) is emitted as `attr:Kind`, `attr:Body`.

`export json` is all-or-nothing: a tree with `PARSE ERROR` rows writes **no**
table and exits 2, so a warehouse loader never ingests a partial snapshot at
exit 0. `export csv` and `export html` still export what they could read.

```sh
reqmd export csv requirements/ --results ci-out/ -o docs/
reqmd export html requirements/ --results ci-out/ -o docs/
```

Without `--results`, all export formats are unchanged — no verdict columns or badges.

### Scaffolding a results directory

Use `reqmd init` with the `results` preset to scaffold a manual verification
results directory (review, inspection, analysis, demonstration):

```sh
reqmd init my-results/ --preset results
reqmd init my-results/ --preset results --id-prefix REV
```

This creates `schema.yaml` (with `type: verify-results` and an explicit `document-id` distinct from the type, required `x-reqmd.outcome`/`x-reqmd.verifier`/`x-reqmd.verified-at` attributes) and `results.md` (one example result). See the [Commands](#commands) table for all `init` flags.

Every built-in preset scaffolds a tree that passes its own `reqmd check`,
including under `--strict` and with any `--id-prefix`; schema values that
interpolate the prefix are YAML-quoted. `--id-prefix` rejects whitespace and
`:` (they would break the heading grammar). A built-in preset name always
resolves to the built-in — a local directory called `generic/`, `aspice/` or
`results/` in the working directory does not shadow it; pass `--preset ./results/`
to use the directory.

### Custom presets

`reqmd init` accepts a directory path for `--preset` in addition to the
built-in names. A custom preset is a directory containing:

- `schema.yaml.tmpl` + `example.md.tmpl` (Go template files, rendered), or
- `schema.yaml` + any `.md` file (plain files, used **verbatim** — only `*.tmpl`
  is rendered)

Templates support Go `text/template` syntax with five variables:
`{{ .ID }}`, `{{ .Title }}`, `{{ .Type }}`, `{{ .DocumentID }}`, `{{ .IDPrefix }}`.
The built-in presets set `type` and an explicit `document-id` distinct from it,
so a scaffolded tree never collides the document-id and type namespaces.

`example.md` is preferred when the preset holds several `.md` files, and a
preset with no example document at all is an error (`custom preset: no
example.md.tmpl or .md file in …`) rather than an empty scaffold. The generated
tree is validated before `init` reports success, so a preset that would produce
an invalid document fails there instead of handing you a broken tree.

```sh
reqmd init my-project/ --preset ./my-preset/ --id-prefix MY
```

---

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | All valid |
| 1 | Validation errors, an ERROR-level trace check, any WARNING with `--strict`, **or** an invocation that cannot run at all |
| 2 | A **parse error**: a file that cannot be read or parsed (broken `reqmd` YAML, an unclosed frontmatter block, a non-regular file such as a FIFO), or a `schema.yaml` that does not compile (not valid JSON Schema, a `$schema` that is not Draft 2020-12 — the only accepted dialect, an unknown or wrong-typed `x-reqmd` key, a `$ref` that resolves to nothing, or a reference that only works on the machine that wrote it) |

A command that cannot run also exits 1, and that number is **not a verdict on
the requirements**: an unusable flag value (a `--schema-dir` naming a directory
that does not exist), a root that cannot be read, or a tree in which no
`schema.yaml` was found. Nothing was validated, so a script that reads only the
code cannot tell "your requirements are invalid" from "reqmd never got to look"
— check the message, which names the directory, the root or the missing schema.

A `reqmd` block's YAML error names the line in the **`.md` file**, not the line
inside the block, and a `schema.yaml` syntax error names its line too.

A parse error is a **row in the report**, not an abort. Every tree-reading
command — `check`, `ls`, `stats`, `export csv|html|json`, `repin` — still
prints its normal output over the files that did parse, lists the failure as
`PARSE ERROR` (a `parse_errors[]` entry in JSON), and exits 2. This holds for a
non-compiling schema in all of them, including `ls`, `stats` and `export`,
which compile the schema to read the attribute universe: the columns, the
`stats` groups and the validation rules can never disagree about the same
document. A `$ref` to a base schema that does not resolve is such an error too,
never a silently unvalidated document. A parse error
outranks a validation error: a tree with both exits 2, not 1. `check --json`
always emits its JSON object, with `parse_errors` populated and
`"exit_code": 2`; `repin --json` likewise always emits its envelope.
`baseline diff` reports those rows too and exits 2, without a diff: a snapshot
that does not parse cannot be compared.
`watch` and `serve` report a broken file at startup and keep running — a
running session never exits non-zero, it just shows the error on every cycle
until the file is fixed. A cycle that cannot be applied at all (the `--filter`
stopped compiling against the repaired schemas, a schema directory that cannot
be indexed) is reported as an error event carrying `exit_code: 1` under
`--json` — its `reqs`/`errors`/`warnings` are 0 by construction, because the
event publishes no report; read `exit_code` and `error` — and leaves the
previous report and counts untouched rather than reporting
a tree it could not check, and the session reruns the whole tree on the next
cycle, so it converges on what a cold `check` would say. A session that cannot
start at all — an unusable `--schema-dir`, an unreadable root, a `--filter` that
does not compile against the schemas on disk — exits 1 like any other command. One difference worth knowing: a document directory reachable only
through an in-tree symlink is found by `check` (discovery follows the link) but
is **not watched**, because the directory walk that installs the watches does not
descend a symlink. An ordinary edit elsewhere does not pick it up either, since
an incremental cycle re-reads only the paths its batch names: an edit there is
observed only by a cycle that re-reads the whole tree — an edit to or the deletion
of a document's own `schema.yaml`, an event under `.reqmd` or a schema directory, a
schema directory appearing, a new document directory appearing, a cycle recovering
from a failure or from a `--filter` that no longer compiles, a watcher overflow, or
a restart.

---

## Real-world workflow

```sh
# Scaffold a new requirements project
reqmd init my-project/ --preset generic

# Validate your entire requirements tree
reqmd check requirements/

# CI gate: warnings fail too
reqmd check --strict requirements/

# Re-check on every save while editing (tree stays resident)
reqmd watch requirements/

# List all requirements with all attributes
reqmd ls requirements/

# Check attribute coverage
reqmd stats requirements/

# Export for stakeholder review
reqmd export html requirements/ -o docs/

# Generate CSV for spreadsheet import
reqmd export csv requirements/ -o docs/

# Flat NDJSON tables for a warehouse (Databricks, Snowflake, BigQuery)
reqmd export json requirements/ -o json-out/ --results ci-out/

# JSON for CI scripting
reqmd check --json requirements/

# Load ephemeral V&V results and run outcome-gated checks
reqmd check requirements/ --results ci-out/ --results reviews/

# Export with verification verdicts (badges in HTML, columns in CSV)
reqmd export html requirements/ --results ci-out/ -o docs/
reqmd export csv requirements/ --results ci-out/ -o docs/

# Scaffold a manual verification results directory
reqmd init reviews/ --preset results --id-prefix VR

# Live preview while editing
reqmd serve requirements/          # http://localhost:8080
reqmd serve requirements/ --open   # ...and open it in a browser
reqmd serve requirements/ --results tests/  # with verdict badges
reqmd serve requirements/ --semantic  # hybrid vector + full-text search
```

Wire `reqmd check --strict requirements/` into CI (GitHub Actions, GitLab CI, etc.)
to catch missing attributes, broken trace links, and incomplete coverage on
every PR, and run it on the assembled root — a check on one document directory
cannot resolve the trace chains that leave it. Use `--json` output for
programmatic parsing, and `reqmd watch requirements/` while editing.

---

## GitHub Actions

There are three ways to adopt reqmd in GitHub Actions, and none of them builds
it: the release ships three static binaries per platform (`reqmd`, `reqmd-code`,
`reqmd-import`), so installing is a download and a checksum check. **Reusable
workflows** (`dVoo/reqmd/.github/workflows/check.yml`, `diff.yml`,
`pages.yml`) are the low-effort path — the called workflow owns its own
checkout, installs the release, runs the command and fails with reqmd's own
exit code, so the calling job needs no steps at all. **Composite actions**
(`.github/actions/setup` to install the three verified binaries,
`.github/actions/code-proxies` to generate the code-proxy layer during the run
instead of committing it, `.github/actions/pr-report` to maintain a sticky
pull-request comment) are for a job you already own — a self-hosted runner, a
matrix, steps before or after.
The pull-request report is one sticky comment per `dir` + `filter` pair, and it is
built to be read from the top: a verdict heading, then a status alert (`[!CAUTION]`
for a failed check, `[!WARNING]` for a pass carrying warnings, nothing for a clean
pass) holding the counts, with zero counters omitted; then findings grouped by
check code, each item linked to the requirement's heading line; then a requirement
table grouped per changed document; then a description-changes section whose prose
diffs are rendered in a ```diff fence, so GitHub paints the removals red and the
additions green. Schema changes appear once per distinct change rather than once per
document that inherits a shared base, with an array delta reported as a set
(`added "tbd"`) instead of a truncated before/after pair.

**The plain CLI** works in any other job or CI system: download the assets for
your platform from the [Releases page](https://github.com/dVoo/reqmd/releases),
verify them against `SHA256SUMS.txt`, and run `reqmd check --strict`. Always pin a
release tag (`@v0.6-alpha`), never a branch.

```yaml
# .github/workflows/requirements.yml — in YOUR repository
name: Requirements
on: [pull_request]

jobs:
  requirements:
    uses: dVoo/reqmd/.github/workflows/check.yml@v0.6-alpha
    with:
      dir: requirements/
      strict: true          # any WARNING fails the gate
```

Inputs, outputs, the `--strict` gate, fork pull-request permissions, the
semantic diff between two refs and publishing the HTML export to GitHub Pages
are documented on [reqmd.dev/ci](https://reqmd.dev/ci/); the workflow and action
sources live under [`.github/`](.github/) in this repository.

The `pr-report` comment carries the same prose diffs the CLI prints, as Markdown
rather than colour: a modified requirement's table row names which prose moved
and by how much (`body` (+3/-1) / `rationale` (+0/-2)), and a
**Description changes** section below the table renders the lines in a fenced
diff block whose fence is longer than any backtick run it wraps. Newlines inside
a rendered line are collapsed to a space, each line is capped at 500 characters
and the block at 25 lines (the dropped count is named), and the whole comment
stays inside GitHub's 60,000-character limit by narrowing the per-section row
budget — the description section is the first thing dropped when even one row
per section cannot fit. A prose-only pull request counts as *changed*, so
`comment-mode: on-change` still publishes it.

---

## Design principles

- **No lock-in.** Your data is plain Markdown and YAML — openable in any editor,
  renderable on GitHub/GitLab, diffable with standard Git tools.
- **No database.** The trace graph is ephemeral, built in a temp directory on
  each invocation and discarded when done. The `*.md` files are the single
  source of truth — nothing is committed except text files.
- **Per-directory schemas.** Different subsystems (IVI, safety, system) can have
  different required fields and validation rules, all validated in one pass.
- **Scale.** Parses thousands of files in parallel using a `runtime.NumCPU()`
  worker pool. Measured on a 12-thread laptop, on tmpfs (the sandbox root has no
  real disk, so the I/O side is best case), one run per command; peak RSS is the
  max over runs and varies about ±10 % between runs, so read small deltas as
  directional:

  | Tree | Wall | Peak RSS |
  |---|---|---|
  | the bundled `spec/` (3,261 reqs, 31 docs), `check` | 61 ms | 35 MB |
  | connected V-model, 1,000,000 reqs, 42 docs, `check` | 1.04 s | 1.02 GB |
  | same tree, `check --json` | 1.19 s | 1.16 GB |
  | same tree, `ls --json` | 2.41 s | 1.68 GB |

  `check` never holds the document tree: each file is read, scanned, schema
  validated and filter-matched, reduced to a compact per-file fact record, and
  released before the graph is built. Peak RSS is therefore the compact graph —
  a 40-byte pointer-free node record over one ID arena plus CSR adjacency — and
  not the parsed attribute maps, which is what took `check` at 1M from 1.44 s /
  1.84 GB to 1.04 s / 1.02 GB. `serve` on the same tree peaks at 1.97 GB and
  republishes an edit in 0.66 s, with a 168 KB project home and a 2.0 MB
  paginated page (previously 8.67 GB, 5.03 s, 150 MB and 190 MB). Its 1.5 GB RSS
  and 0.55 s edit targets are **not** met, and a cold page render is 0.38 s, not
  the targeted <150 ms. Reproduce with `./bench.sh --topology connected
  --scales 1000000` — the harness reports wall time, exact peak RSS and
  requirement throughput, and with `--ab <older-binary>` it also proves that
  both binaries produce byte-identical output. `REQMD_GOGC` (default 100) trades
  CPU for RSS, and `REQMD_SCAN_STATS=1` prints the fast scanner's fallback rate
  so a corpus that silently stopped using it is visible.
- **Dogfooding.** The reqmd tool's own requirements are defined in `spec/`
  using the reqmd format and validate with `reqmd check spec/`. This ensures
  the format is always production-ready for the team's own use.

---

## Self-hosted requirements

ReqMD dogfoods its own format. The `spec/` directory contains a complete
6-level V-model tree defining the tool itself:

| Level | Directory | Reqs | Description |
|-------|-----------|:----:|-------------|
| External | `spec/00-aspice/` | 191 | Automotive SPICE v4.0 base practices (`external: true`) |
| Stakeholder | `spec/01-stakeholder/` | 7 | Stakeholder goals (top boundary, no upstream) |
| ASPICE SR | `spec/01a-aspice-stakeholder/` | 19 | ASPICE stakeholder requirements mapped to base practices |
| System | `spec/02-system/` | 26 | Feature specifications |
| Software | `spec/03-software/` | 43 | Component-level design |
| Tests | `spec/04-tests/` | 23 | Test specifications (mandatory-disposition) |

All 313 hand-authored requirements validate cleanly (each document also
carries its `## ` headings as section items). The tree also contains
the generated `spec/03-software/code-proxies/` proxy documents, which
`reqmd-code` regenerates from the tool's own source — 3,544 generated
requirements across 26 packages (run `reqmd stats spec/` for the current
totals). Generating them in CI is what makes committing them optional:
[`.github/actions/code-proxies`](.github/actions/code-proxies/) runs
`reqmd-code` and `reqmd-import` in your own job, before the check that reads
their output.

```sh
$ reqmd check spec/
# ... every requirement valid, 0 parse errors

$ reqmd serve spec/          # live-reloading HTML preview
$ reqmd export html spec/ -o /tmp/out/
Wrote /tmp/out/00-aspice-requirements.html
Wrote /tmp/out/01-stakeholder-requirements.html
Wrote /tmp/out/01a-aspice-stakeholder-requirements.html
Wrote /tmp/out/02-system-requirements.html
Wrote /tmp/out/03-software-requirements.html
... one page per imported document directory, in tree order (31 document pages)
Wrote /tmp/out/04-tests-requirements.html
Wrote /tmp/out/search-index.js
Wrote /tmp/out/index.html
```

`index.html` is the project home: a document catalog (imported documents folded
into per-origin groups with a "Hide imported" toggle), project-wide coverage and
verification summaries, actionable queues (missing coverage, missing verdicts,
failing verification, broken/stale traces), and the command palette (⌘K / Ctrl+K)
for cross-document search. `search-index.js` is the compact index every page
loads, so the whole exported tree is searchable offline from `index.html` with
no server.

### Documentation website

The `site/` directory is a self-contained [Hugo](https://gohugo.io) project
(no external theme) hosting the public docs at **<https://reqmd.dev>**. On
every push to `main` that touches `site/**`, the
[`.github/workflows/hugo.yml`](.github/workflows/hugo.yml) workflow installs
Hugo extended, builds with `hugo --minify -s site`, and deploys `site/public/`
to GitHub Pages via `actions/deploy-pages`.

Build locally to preview:

```sh
hugo server -s site --buildDrafts --disableFastRender
```

The AI docs at [reqmd.dev/ai](https://reqmd.dev/ai) offer three
[Agent Skills](https://agentskills.io) — `reqmd-usage`, `reqmd-authoring` and
`reqmd-importers`. They live in `internal/skills/<name>/SKILL.md`, are embedded
in the binary (`reqmd skill install` writes them into `.agents/skills/`, and
`--target`/`--global`/`--dir` pick another root), and are mounted into the site
so they are published at `/skills/<name>/SKILL.md` and indexed in `llms.txt`.

One-time repo setup (web UI): **Settings → Pages → Build and deployment →
Source = "GitHub Actions"**, and set the custom domain to `reqmd.dev` (a
`CNAME` file is committed at `site/static/CNAME`). Point the apex domain's DNS
A records at the [GitHub Pages IPs](https://docs.github.com/en/pages/configuring-a-custom-domain-for-your-github-pages-site/managing-a-custom-domain-for-your-github-pages-site).

## Licence

ReqMD is licensed under the GNU General Public License v3.0 (see `LICENSE`).
Third-party notices — the MIT licence of `github.com/trengrj/go-potion`, compiled
into the binary, and the terms of the POTION model weights `reqmd serve
--semantic` downloads at run time — are in
[`THIRD_PARTY_NOTICES`](THIRD_PARTY_NOTICES).
