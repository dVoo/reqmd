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
  ⚠  SYS-001  attributes valid (see trace checks below)
  ⚠  SYS-001  no upstream trace: no approved requirement from "software" traces to this item (1 draft downstreams ignored)

=
Schema : test-specs — Test Specifications
File   : quickstart/02-trace-your-spec/tests  (2 requirements)
=
  ✅  TEST-001  all attributes valid
  ✅  TEST-002  all attributes valid

Summary: 5 total, 5 valid, 0 invalid, 0 parse errors, 1 warnings
```

---

## Contents

- [Installation](#installation)
- [Quick start](#quick-start)
- [Core concepts](#core-concepts)
- [Commands](#commands)
- [Baseline diff](#baseline-diff)
- [Trace validation in detail](#trace-validation-in-detail)
- [FAQ](#faq)
- [Disposition workflow](#disposition-workflow)
- [Importing requirements](#importing-requirements)
- [Verification & validation results](#verification--validation-results)
- [Exit codes](#exit-codes)
- [Real-world workflow](#real-world-workflow)
- [Design principles](#design-principles)
- [Self-hosted requirements](#self-hosted-requirements)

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

> Note: the released `reqmd` binaries are built **without** the `ladybug`
> build tag, so `reqmd export graph` is a stub that prints an error. This
> keeps the release binaries pure-Go and dependency-free (no `liblbug`,
> no OpenSSL, no runtime library setup). To enable `export graph`, build
> from source with `-tags ladybug` (requires liblbug; see
> [go-ladybug's docs](https://github.com/LadybugDB/go-ladybug#installation)).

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
./reqmd-code <source-dir> | ./reqmd-import - -o <target-dir>  # code -> proxy requirements
./reqmd-import bundle.json -o spec/00-doors/                  # exchange bundle -> requirements
go test ./... ./reqmd-code/... ./reqmd-import/...             # tests for all modules
```

The graph export subcommand requires Cgo support; build with
`go build -tags ladybug -o reqmd ./cmd/reqmd` to include it.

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
reqmd check quickstart/02-trace-your-spec/   # 5 requirements, one trace warning
reqmd serve quickstart/02-trace-your-spec/   # opens a live-reloading HTML preview
reqmd serve quickstart/02-trace-your-spec/ --headless   # terminal-only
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
# System Overview                      ← section (folder)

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

### 2. Schema files (`schema.yaml`)

Every directory with requirements needs a `schema.yaml` — standard JSON Schema 2020-12
in YAML, defining which attributes are allowed, required, and their types.

```yaml
x-reqmd:
  level: software-requirements    # V-model layer label
  id-prefix: IVI-FUN-             # enforce ID prefix

$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "ivi-requirements"
title: "IVI Requirements"
type: object
required: [asil, maturity, status, verify]
properties:
  status:
    type: string
    enum: [draft, approved]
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

### 3. Built-in attributes

These attributes are reserved by reqmd and injected automatically — you must
**not** list them in `schema.yaml`:

| Attribute | Type | Description |
|-----------|------|-------------|
| `trace` | `ref[]` | Cross-document upstream references, e.g. `[SYS-001, SAFE-003]` |
| `disposition` | `enum` | How intent is addressed: `implemented`, `deferred`, or `rejected` |
| `disposition-reason` | `string` | Required when disposition ≠ `implemented` |
| `requires-trace-from` | `string[]` | Coverage expectations — which downstream levels or document-ids are expected to trace to this requirement. Omitted on a requirement → inherits the document's `x-reqmd.requires-trace-from` default when one is set. |
| `version` | `int` | Version number for trace pinning (e.g. `SYS-001~3`) |
| `status` | `enum` | Approval lifecycle. Default: `approved`. Only `approved` satisfies traceability coverage. |

All built-in attributes are **optional**. Redefining them in `schema.yaml` is a compile error.

### 3a. Per-document coverage defaults

When every requirement in a document shares the same downstream expectation,
declare it once in `x-reqmd.requires-trace-from` instead of repeating it on
each requirement:

```yaml
x-reqmd:
  level: system-requirements
  document-id: system
  requires-trace-from: [software-requirements]
```

Every requirement that does **not** declare its own `requires-trace-from`
attribute inherits this default. A requirement may override it by declaring the
attribute (the declared tokens replace the default entirely — no merging), and
`requires-trace-from: []` opts that single requirement out of downstream
coverage. An empty document default (`requires-trace-from: []`) opts out every
requirement in the document — useful for bottom-of-V layers. The default accepts
the same tokens as the attribute (`document-id`s and `level`s — a `level` token
matches every document at that layer) and is validated at schema compile time.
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
at all, the message is silent on draft counts.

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
  level: software-requirements                 # V-model layer label
  upstream:                          # parent layer config
    level: system-requirements
    sources:
      - ../sys/
  mandatory-disposition: false                 # promote missing disposition to ERROR
  external: false                              # proxy for non-reqmd artefacts
  id-prefix: IVI-FUN-                          # enforce ID prefix
  requires-trace-from: [test-spec-unit]        # default downstream coverage for every requirement
```

| Field | What it does |
|-------|-------------|
| `level` | Labels the V-model layer. **Only functional use:** a `requires-trace-from` token may name a `level` (instead of a `document-id`); reqmd resolves it to every directory declaring that level. Not used for HTML chain navigation or boundary inference (those use `upstream.sources`). |
| `document-id` | Stable identifier for the document. Used to disambiguate `trace: [doc-id/ID]` references and as the `requires-trace-from:` coverage target |
| `upstream.sources` | Relative paths to upstream document directories. **This** drives HTML document-chain navigation and path-based boundary inference. |
| `mandatory-disposition` | When `true`, missing `disposition` becomes an **ERROR** |
| `external` | When `true`, marks as proxy directory; untraced warnings suppressed |
| `id-prefix` | Enforces that all requirement IDs start with this prefix; collision is an ERROR |
| `requires-trace-from` | Document-wide default coverage expectation; inherited by requirements that don't declare their own `requires-trace-from` (see [Per-document coverage defaults](#3a-per-document-coverage-defaults)) |
| `disjoint-check` | Names an array-typed attribute (e.g. `variant`) that trace-linked requirements must share at least one value of. Repeatable as an array. Also settable via `--disjoint-check` on `check` and `export json`. Suppression: `reqmd-suppress: [disjoint-attribute]`. |
| `additional-status-values` | Lowercase extensions to the built-in `status` enum (e.g. `[review]`). See [Status lifecycle](#4-status-lifecycle). |
| `ignore-status` | When `true`, the document opts out of the status lifecycle (see [Opting out](#4b-opting-out-of-the-lifecycle)) |

> [!WARNING]
> **The `x-reqmd` block is validated strictly.** An unknown key (a typo such as `id_prefix`) or a wrong-typed field is a compile error and the run stops with exit 2. It is never silently ignored, because dropping the block would also lose its `document-id`, `level`, `id-prefix`, and `ignore-status` settings.

**Simple rule:**
- No `external` field or `external: false` → normal authored requirement directory
- `external: true` → proxy/generated directory for external or scanned artefacts

### 6. Directory layout

Any folder with a `schema.yaml` is a document directory. ReqMD validates all `.md`
files inside it (non-recursive), then recurses into subdirectories.

```
requirements/
├── stakeholder/
│   ├── schema.yaml                # level: stakeholder-needs
│   └── needs.md
├── sys/requirements/
│   ├── schema.yaml                # level: system-requirements
│   └── system-functions.md
├── swe/requirements/
│   ├── schema.yaml                # level: software-requirements
│   ├── startup.md
│   └── media.md
├── tests/swe/unit/
│   ├── schema.yaml                # level: test-spec-unit
│   └── ecum-tests.md
├── external/
│   └── autosar-ecum/
│       └── schema.yaml            # external: true — committed config only
└── .github/workflows/
    └── validate.yml               # CI: runs reqmd check on every PR
```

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
document body. Document *configuration* (levels, upstream traces, id prefixes)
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
`variant == nil` selects requirements that do not declare it.

By default a referenced name must be declared in some `schema.yaml` in the
tree; anything else is a hard error, which turns typos into failures
instead of silently matching nothing:

```sh
reqmd check spec/ --filter 'variant == "Premium"'   # ok: declared
reqmd check spec/ --filter 'variantt == "Premium"'  # error: unknown attribute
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
applies the same rule to its toolbar: the filter menus are built from every
attribute actually present on a requirement, and undeclared ones are shown
in the card grid marked `· undeclared`.

> [!NOTE]
> **The HTML export opens filtered to `status: approved`.** On first load the
> viewer shows only approved requirements unless the document sets
> `x-reqmd.ignore-status: true`. This is deliberate: the first screen is what
> is approved for review. To see drafts, clear the status chip in the toolbar,
> or share an explicitly empty filter set with `?f=` — a URL that carries no
> `f=` at all gets the default back.

---

## Commands

| Command | What it does |
|---------|--------------|
| `reqmd check <root>` | Validate all `.md` against their `schema.yaml` recursively |
| `reqmd check <file> -s <schema>` | Validate a single file against an explicit schema |
| `reqmd check --json <root>` | JSON validation report |
| `reqmd check --strict <root>` | Exit 1 on any WARNING-level finding, not just errors. The CI gate: without it a half-linked or partially assembled tree exits 0. `--json` adds `"strict": true` to the summary. |
| `reqmd check --watch <root>` | `-w`. Keep the tree resident and re-check on every save: an edit re-parses only the changed file, rebuilds the graph linearly from the resident per-file facts, then runs the **complete** check pass, so cross-document trace resolution is never weakened. `--debounce <dur>` (default 200 ms) sets the file-event window. `--json` emits one NDJSON event per cycle: `{"event":"...","changed":N,"reqs":N,"errors":N,"warnings":N,"exit_code":N,"duration_ms":N}`, where `event` is `initial` for the first cycle and `update` for every re-check. Ctrl-C to stop. |
| `reqmd check --relaxed-versions <root>` | Demote outdated version-pin findings from ERROR to WARNING (predated stays ERROR) |
| `reqmd check --results <path> <root>` | Load ephemeral verification results (CTRF `.ctrf.json` or manual-results dirs) and run outcome-gated checks (missing-verdict, failing-verdict). `--results` is repeatable; auto-detects CTRF vs manual by extension + shape. Verdicts roll up over downstream test cases. |
| `reqmd check --ignore-unbound-results <root>` | Suppress `unbound-result` warnings for verification entries that declare `x-reqmd` but bind to nothing. |
| `reqmd check --filter "<expr>" <root>` | Scope validation to requirements matching an [expr-lang](https://expr-lang.org) expression (e.g. `"Premium" in variant`). Coverage checking becomes filter-aware: filtered-out requirements cannot cause false coverage failures. `--json` adds a `"filter"` field to the summary. `--relaxed-filter` turns a reference to an attribute declared in no `schema.yaml` into a warning, and also allows attributes that are present on requirements but undeclared. |
| `reqmd check --disjoint-check <attr> <root>` | Check that trace-linked requirements have overlapping values for the named array-typed attribute (e.g. `variant`). Zero intersection → ERROR; empty/absent = "applies to all" (exempt). Repeatable. Also settable via `x-reqmd.disjoint-check` in `schema.yaml`. |
| `reqmd init <dir>` | Scaffold a new requirements directory with schema.yaml and example file. Presets: `generic` (default), `aspice`, `results` (manual verification results), or a custom preset directory path. Flags: `--preset`, `--id-prefix`, `--id`, `--title`, `--level`, `--force` |
| `reqmd ls <root>` | Table of all content in document order with a leading `Type` column (`req` / `section`). Requirements show their attributes; sections show their heading text. `--filter "<expr>"` scopes to matching requirements and drops sections left empty (a prose-only leaf section survives); `--relaxed-filter` allows undeclared attributes. |
| `reqmd ls --json <root>` | JSON list — every node in the `rows` array with a `type` discriminator. `--filter` supported. |
| `reqmd stats <root>` | Attribute-value breakdown per document, plus requirement/item counts and a type breakdown. `--filter "<expr>"` scopes to matching requirements; `--relaxed-filter` allows undeclared attributes. |
| `reqmd stats --json <root>` | JSON stats. `--filter` supported. |
| `reqmd export csv <root> -o <dir>` | CSV export with Type, Body and Rationale columns, emitted in document order for requirements and items alike. `--results <path>` (repeatable) adds Verdict, Verdict Source and Verdict Cases columns. `--filter "<expr>"` exports only matching requirements; `--relaxed-filter` allows undeclared attributes. |
| `reqmd export html <root> -o <dir>` | Standalone HTML: a **project home** (`index.html`) plus one page per document, from the same renderer `reqmd serve` uses. A document above 2,000 requirements is written as pages of 1,000 requirements (`-p2.html`, `-p3.html`, …, whole top-level subtrees so a section is never split); `--single-file` keeps the old one-page-per-document output for archival use, and a project home above 25,000 requirements shows a note instead of the embedded cross-document search index. Page file names stay `<directory>-requirements.html` unless two documents share a directory name, in which case the shortest unique run of parent segments disambiguates them. The **Document** view is server-rendered (compact app bar carrying the Document/Table/Trace/Coverage switcher, resizable sidebar outline with scroll-spy, one sticky search/filter toolbar, requirement cards with status/coverage/verdict chips and collapsible attribute/rationale/evidence/trace details) and stays readable without JavaScript. **Table** (sortable grid with column chooser and expandable rows), **Trace** (selected-requirement explorer plus a size-bounded matrix), and **Coverage** (actionable exception lists) render on demand from one shared view model, so no hidden analytical DOM is emitted. Coverage, verification (including `no verdict` in the denominator), and link health are derived from the same graph analysis `reqmd check` runs. The export embeds its CSS, client script, and favicon (a data URI) — no CDN, fully offline, except that a page containing a `mermaid` diagram loads a version-pinned Mermaid runtime so the diagram renders in the browser (the one documented network exception). Chrome: ⌘K command palette, keyboard shortcuts (`/`, `g d`/`g t`/`g r`/`g c`, `t`, `?`), and URL-synced state using repeated `f=attr:value` params (`?q=&f=&view=&req=`) so a filtered view is shareable. The first load shows only `status: approved` requirements unless the document opts out with `x-reqmd.ignore-status: true` (see [Attribute filtering](#9-attribute-filtering---filter)). `--results` renders verdict chips and evidence; `--filter` exports only matching requirements; `--relaxed-filter` allows undeclared attributes. |
| `reqmd export json <root> -o <dir>` | Four flat NDJSON tables for reporting platforms (Databricks, Snowflake, BigQuery): `requirements.ndjson` (one row per requirement of the authored documents — sections and synthetic result/test-case nodes are not emitted; built-ins promoted to top-level keys, remaining attributes in an `attrs` envelope), `traces.ndjson` (one row per declared trace ref of the exported requirements, with `pin` and `resolved`), `results.ndjson` (one row per measure verdict; always written, empty without `--results`), and `findings.ndjson` (one row per check finding). A pure function of tree + results, so repeated exports are byte-identical. `--filter "<expr>"` narrows `requirements.ndjson` and `traces.ndjson` (`--relaxed-filter` allows undeclared attributes); refs still resolve against the full tree and findings are filter-aware; `--disjoint-check` findings land in `findings.ndjson`. |
| `reqmd export graph <root> -o <dir>` | Exports trace graph to ladybugdb for Cypher querying (requires `-tags ladybug` build). `--results <path>` (repeatable) includes `RESULT:` nodes with `outcome` and `source` properties, enabling graph traversal from requirements through measures to verification results. |
| `reqmd serve <root>` | Watch for changes and serve live-reloading HTML preview with SSE auto-reload (flags: `--addr`, `--headless`, `--no-open`, `--debounce`, `--results`). It runs on the same resident workspace as `check --watch`, so it reports schema validation errors as well as graph findings, re-checks incrementally, and renders a page only when it is requested. It always serves the whole tree; the viewer's toolbar and URL state do the filtering. A document above 2,000 requirements paginates at 1,000 requirements a page (`?page=N`); above 25,000 requirements in the project the home searches through `/api/search` instead of an embedded index. A document's Markdown is read and hash-checked on demand; if it no longer matches the graph (a re-check is in flight) the request waits up to 2 s for the next snapshot, retries once, and otherwise answers `503` with `Retry-After: 1` rather than show prose the graph does not describe. Rendered pages are cached in a 256 MB byte-bounded LRU. Because `serve` resolves its root to an absolute path, the pages it writes embed absolute document directories, so a shared page shows local paths. |
| `reqmd baseline diff <tag1> <tag2>` | Compare requirements and submodule pins between two git tags (flags: `--json`, `--filter "<expr>"` to scope both snapshots, `--relaxed-filter` to allow undeclared attributes) |
| `reqmd baseline diff --filter-a "<expr>" --filter-b "<expr>" [<ref>]` | Compare two filtered views of the same commit (default `HEAD`). Useful for "what does Premium add over Base" reports from a single commit. |
| `reqmd repin <root> [-y/--yes] [--json] [--promote-unpinned]` | Propose or apply `~N` version-pin updates so trace refs match the upstream's current `version`. Dry-run by default; `--yes` applies. `--promote-unpinned` also pins refs that have no `~N` against a versioned upstream. Predated findings (pin > upstream) are surfaced but never auto-fixed. |

Aliases: `check` = `validate` or `v`; `ls` = `list` or `l`.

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
Type       | ID                       | owner        | trace        | disposition  | disposition-reason | requires-trace-from | version      | status       |
-------------------------------------------------------------------------------------------------------------------------------------------------
section    |                          |              |              |              |              |              |              |              |
req        | REQ-001                  | Team Alpha   |              |              |              |              |              | draft        |
req        | REQ-002                  | Team Beta    | ["REQ-001"]  |              |              |              |              | draft        |
```

Every node appears in document order with a leading `Type` column —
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
  type:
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
document order in `rows`, discriminated by `type` (`req` or `section`): `attrs`
is present on requirements only, and `id`/`title` are omitted when empty.

```json
{ "documents": [ { "path": "02-system", "properties": ["owner", "status", "trace"],
  "rows": [ { "type": "section" },
    { "type": "req", "id": "SYS-001", "attrs": { "owner": "Team Alpha", "status": "draft" } } ] } ] }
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

---

## Baseline diff

Compare two requirement baselines anchored by git tags without checking either
one out. `reqmd baseline diff <tag1> <tag2>` extracts the repository at each tag
via `git archive | tar`, parses both versions through the standard pipeline, and
produces a semantic diff:

- **Requirements**: added (green `+`), removed (red `-`), and modified
  (yellow `~`) with attribute-level detail.
- **Schemas**: new properties, removed properties, and changes to `required`
  fields.

Use `--json` for a structured report suitable for CI or release-note generation.
Errors exit non-zero — a missing tag, a failed `git archive`, a parse error or
an invalid `--filter` — but a *successful* diff exits `0`: the changes
it reports are informational, not validation failures.

```sh
reqmd baseline diff v1.0.0 v1.1.0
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

--- Schema Changes ---
ivi-requirements/
  + owner (new top-level key)
  - safety_relevant (removed top-level key)
  ~ required: [asil, maturity, status, verify] → [asil, maturity, status, verify, owner]

Summary: 1 added, 1 removed, 1 modified, 3 unchanged
```

The extraction uses `git archive` so no working-tree checkout or extra worktree
is needed; both baselines are processed in temporary directories.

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
| `pin < upstream.version` | Outdated — upstream bumped, downstream needs re-verify | **ERROR** | `--relaxed-versions` |
| `pin > upstream.version` | Predated — downstream claims a non-existent version | **ERROR** | (never — data integrity) |
| `pin == upstream.version` | Current | — | — |
| No pin | No version check applies | — | — |
| Upstream `version: 0` / unset | No ground truth to compare | — | — |
| Upstream `x-reqmd.external: true` | Out of scope | — | — |

Suppression per-requirement: `reqmd-suppress: [version-pin]`.

Bulk-fix all outdated pins in a tree with `reqmd repin <root> --yes`
(prints a dry-run change list by default; safe to re-run after
applying).

> [!WARNING]
> **A `predated` pin (pin ahead of the upstream `version`) is always an ERROR and `repin` never rewrites it** — it signals that the upstream needs attention, not the downstream. `--relaxed-versions` softens only `outdated`.

When multiple documents share the same ID prefix (e.g., two teams both use `STK-`), use a stable `document-id` to qualify references:

```yaml
trace:
  - stakeholder-a/STK-001   # `stakeholder-a` is x-reqmd.document-id, not a directory path
  - STK-002                 # unqualified: works when ID is globally unique
```

If an unqualified reference matches IDs in multiple documents, reqmd reports an
ERROR suggesting the qualified form. Use document-ID-qualified references when
integrating independently-authored documents, including git submodules.


ReqMD builds an **ephemeral graph** of all requirements and their traces, then
runs these checks:

| Check | Code | Level | Condition | Exit code? |
|-------|------|-------|-----------|------------|
| **Broken reference** | `broken-ref` | WARNING | `trace` references an ID not found in any document | No |
| **Circular dependency** | `circular` | ERROR | Cycle detected via DFS along `TRACES` edges | **Yes** |
| **requires-trace-from coverage** | `missing-coverage` | WARNING | When a requirement declares `requires-trace-from: [..]` (or inherits a `x-reqmd.requires-trace-from` document default), at least one inbound edge must originate from each named `document-id` or `level` | No |
| **Unknown coverage source** | `unknown-coverage-source` | WARNING | A `requires-trace-from` token names a `document-id` or `level` that resolves to no document | No |
| **Untraced (generic)** | `untraced` | WARNING | Fallback: no incoming traces, not a top- or bottom-boundary dir, not a sub-req, no `requires-trace-from` and no document default | No |
| **No upstream reference (generic)** | `no-downstream` | WARNING | Fallback: no outgoing traces, not a top-boundary dir, no `requires-trace-from` and no document default | No |
| **Disposition without reason** | `disposition-reason` | WARNING | `disposition` is `deferred`/`rejected` but reason is missing | No |
| **Mandatory disposition** | `mandatory-disposition` | ERROR | `mandatory-disposition: true` and `disposition` is missing | **Yes** |
| **ID prefix mismatch** | `id-prefix` | ERROR | ID doesn't start with directory's `id-prefix` | **Yes** |
| **ID prefix collision** | `id-prefix` | ERROR | Two directories declare the same `id-prefix` | **Yes** |
| **Duplicate ID** | `duplicate-id` | ERROR | Same requirement ID defined in two different documents | **Yes** |
| **Duplicate document-id** | `duplicate-document-id` | ERROR | Two documents declare the same `x-reqmd.document-id`, which would misroute every `doc-id/ID` reference | **Yes** |
| **Ambiguous reference** | `ambiguous-ref` | ERROR | Unqualified trace reference matches IDs in multiple documents | **Yes** |
| **Missing parent** | `missing-parent` | ERROR | The requirement's parent requirement from the heading hierarchy does not exist | **Yes** |
| **Dangling upstream source** | `dangling-upstream` | WARNING | An `x-reqmd.upstream.sources` entry resolves to no discovered document (usually a typo; it silently changes boundary inference) | No |
| **Version pin outdated** | `version-pin` | ERROR | `trace: [UP-001~2]` but `UP-001` is at `version: 3` — upstream bumped, downstream needs re-verify. Demote to WARNING with `--relaxed-versions` | **Yes** |
| **Version pin predated** | `version-pin` | ERROR | `trace: [UP-001~5]` but `UP-001` is at `version: 2` — downstream claims a version that doesn't exist | **Yes** |
| **Disjoint attribute** | `disjoint-attribute` | ERROR | A `--disjoint-check <attr>` is active and a trace link's source and target have zero overlapping values for that attribute (empty/absent = "applies to all", exempt) | **Yes** |
| **Missing verdict** | `missing-verdict` | WARNING | An approved verification measure (a requirement with a `verify` attribute) has no verification result tracing to it. Only fires when `--results` is supplied. | No |
| **Failing verdict** | `failing-verdict` | ERROR | A verification measure's latest result has outcome `fail`. Only fires when `--results` is supplied. | **Yes** |
| **Verdict** | `verdict` | INFO | A measure's rolled-up verdict, reported for the record. Only fires when `--results` is supplied. | No |
| **Unbound result** | `unbound-result` | WARNING | A verification entry declares `x-reqmd` but binds to no requirement or test case | No |

Each finding carries its `code` in `check --json` (`findings[].code`) and in `export json`'s `findings.ndjson`, so CI annotations and dashboards key on a stable string instead of matching message text. The exit-code column is the default behaviour; `check --strict` makes every WARNING exit 1 as well.

Boundary inference: Directories with no `upstream.sources` are
**top-boundary** (generic untraced suppressed). Directories not referenced by
any other directory's `upstream.sources` are **bottom-boundary**
(generic untraced and generic no-upstream-reference suppressed). For fine-grained control, declare
`requires-trace-from: [..]` on a requirement — or once per document via
`x-reqmd.requires-trace-from` (see [Per-document coverage defaults](#3a-per-document-coverage-defaults))
— to specify exactly which document-ids or levels must trace to it; use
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
the CI gate, because otherwise a broken reference or a dangling upstream source
leaves the run green.

Supported suppression names: `broken-ref`, `circular`, `untraced`, `no-downstream`,
`disposition-reason`, `mandatory-disposition`, `id-prefix`, `version-pin`,
`requires-trace-from-coverage`, `missing-verdict`, `failing-verdict`,
`disjoint-attribute`, `dangling-upstream`.

> The coverage finding reports the JSON code `missing-coverage` but is suppressed
> as `requires-trace-from-coverage`; the other names match their codes exactly.

## FAQ

### How do I trace to a parent document when its path is unknown?

Use a stable `x-reqmd.document-id` and omit `x-reqmd.upstream.sources`. Paths are
not needed to resolve requirement traces. Give each independently maintained
document a unique ID:

```yaml
# system/schema.yaml
x-reqmd:
  document-id: system
  level: system-requirements
  upstream:
    level: stakeholder-needs
    # sources intentionally omitted; the integration repository chooses the path
```

Reference the parent by document ID in Markdown attributes:

```yaml
trace:
  - stakeholder/STK-001
```

Use the same stable IDs in `requires-trace-from`, for example
`requires-trace-from: [software]`. When the documents are assembled, run
`reqmd check` from a common root containing all submodules. ReqMD discovers all
schemas below that root and resolves `document-id/requirement-id` references.

`upstream.sources` remains optional but is still used for HTML document-chain
navigation and path-based boundary inference. Add it only where the assembled
repository has a stable layout. `external: true` is not a path workaround; it
changes the document's validation and boundary semantics.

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
> **Producers only emit the bundle — `reqmd-import` is the only writer of Markdown/YAML**, so no importer formats a heading or a reqmd block itself. Every `body` must contain no headings, and the renderer rejects one: a heading in a body would become a node of its own and steal the next item's block. `refs` and resolved `links` must be legal reqmd requirement IDs, and a requirement needs a `title` — the renderer checks the invariants of the tree it is about to write, not only the shape of the JSON.

**Source code.** `reqmd-code` extracts functions, types, and methods from C, C++,
Go, Python, and Rust via tree-sitter and emits an exchange bundle; `reqmd-import`
renders it as generated proxy documents, so traces from authored requirements
resolve down to the code that implements them:

```sh
reqmd-code ./internal | reqmd-import - -o spec/03-software/imported
reqmd check spec/
```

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
WARNING (suppressible with `--ignore-unbound-results`).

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
  level: verify-results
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
now at `version: 4` and the `outdated` finding fires (demotable via
`--relaxed-versions`). This is how stale-verdict is detected — no new check,
just the existing one on a new edge type.

### History

Result history is not stored in-file. Each run loads the latest CTRF /
manual results; the previous run's results are discarded. Across all
`--results` inputs, the latest result per (measure, case) wins by CTRF
`tests[].stop` (ms-epoch) or manual `x-reqmd.verified-at` (RFC 3339
date-time, or a bare date read as midnight UTC). Run-to-run history lives
in CI artifacts, not in reqmd.

### Exporting results

All export formats support `--results`:

| Format | What `--results` adds |
|--------|----------------------|
| **CSV** | Three extra columns: `Verdict` (rolled-up pass/fail/skipped/inconclusive), `Verdict Source` (result file) and `Verdict Cases` (the case keys that contributed, `; `-joined) |
| **HTML** | Color-coded verdict chips on measure cards — green (pass), red (fail), orange (inconclusive), gray (skipped), plus an explicit **no verdict** chip for eligible measures without a result. The rolled-up evidence list shows the contributing case, outcome, and source file. |
| **JSON** | `results.ndjson` — one row per measure verdict (rolled-up outcome, contributing cases, source). Only with `--results`; otherwise the file is written empty. |
| **Graph** | `RESULT:` pseudo-nodes with `outcome` and `source` properties, connected via `TracesTo` edges to their measures. Enables Cypher traversal from requirements through measures to verification results. |

```sh
reqmd export csv requirements/ --results ci-out/ -o docs/
reqmd export html requirements/ --results ci-out/ -o docs/
reqmd export graph requirements/ --results ci-out/ -o graph/
```

Without `--results`, all export formats are unchanged — no verdict columns, badges, or result nodes.

### Scaffolding a results directory

Use `reqmd init` with the `results` preset to scaffold a manual verification
results directory (review, inspection, analysis, demonstration):

```sh
reqmd init my-results/ --preset results
reqmd init my-results/ --preset results --id-prefix REV
```

This creates `schema.yaml` (with `level: verify-results`, required `x-reqmd.outcome`/`x-reqmd.verifier`/`x-reqmd.verified-at` attributes) and `results.md` (one example result). See the [Commands](#commands) table for all `init` flags.

### Custom presets

`reqmd init` accepts a directory path for `--preset` in addition to the
built-in names. A custom preset is a directory containing:

- `schema.yaml.tmpl` + `example.md.tmpl` (Go template files, preferred), or
- `schema.yaml` + any `.md` file (plain files, used verbatim)

Templates support Go `text/template` syntax with four variables:
`{{ .ID }}`, `{{ .Title }}`, `{{ .Level }}`, `{{ .IDPrefix }}`.

```sh
reqmd init my-project/ --preset ./my-preset/ --id-prefix MY
```

---

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | All valid |
| 1 | Validation errors, an ERROR-level trace check, or any WARNING with `--strict` |
| 2 | Schema or file parse error (including an invalid `x-reqmd` block) |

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
reqmd check requirements/ --watch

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
reqmd serve requirements/          # browser auto-opens
reqmd serve requirements/ --headless  # terminal-only
reqmd serve requirements/ --results tests/  # with verdict badges
```

Wire `reqmd check --strict requirements/` into CI (GitHub Actions, GitLab CI, etc.)
to catch missing attributes, broken trace links, and incomplete coverage on
every PR, and run it on the assembled root — a check on one document directory
cannot resolve the trace chains that leave it. Use `--json` output for
programmatic parsing, and `reqmd check requirements/ --watch` while editing.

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
  | the bundled `spec/` (1,883 reqs, 35 docs), `check` | 61 ms | 35 MB |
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
| System | `spec/02-system/` | 24 | Feature specifications |
| Software | `spec/03-software/` | 35 | Component-level design |
| Tests | `spec/04-tests/` | 21 | Test specifications (mandatory-disposition) |

All 297 hand-authored requirements validate cleanly (each document also
carries its `## ` headings as section items). The tree also contains
the generated `spec/03-software/imported/` proxy documents, which
`reqmd-code` regenerates from the tool's own source — 1878 requirements across
32 documents in total:

```sh
$ reqmd check spec/
# ... 1878 total, 1878 valid, 0 invalid, 0 parse errors

$ reqmd serve spec/          # live-reloading HTML preview
$ reqmd export html spec/ -o /tmp/out/
Wrote /tmp/out/00-aspice-requirements.html
Wrote /tmp/out/01-stakeholder-requirements.html
Wrote /tmp/out/01a-aspice-stakeholder-requirements.html
Wrote /tmp/out/02-system-requirements.html
Wrote /tmp/out/03-software-requirements.html
Wrote /tmp/out/04-tests-requirements.html
... plus one page per imported component directory (32 pages total)
Wrote /tmp/out/index.html
```

`index.html` is the project home: a document catalog, project-wide coverage and
verification summaries, actionable queues (missing coverage, missing verdicts,
failing verification, broken/stale traces), and cross-document requirement
search.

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

The AI docs at [reqmd.dev/ai](https://reqmd.dev/ai) link two downloadable
[Agent Skills](https://agentskills.io) served as static files:
`site/static/skills/reqmd-usage/SKILL.md` (operating an existing tree) and
`site/static/skills/reqmd-authoring/SKILL.md` (creating and maintaining
documents). Both are published at `/skills/<name>/SKILL.md` and indexed in
`llms.txt`.

One-time repo setup (web UI): **Settings → Pages → Build and deployment →
Source = "GitHub Actions"**, and set the custom domain to `reqmd.dev` (a
`CNAME` file is committed at `site/static/CNAME`). Point the apex domain's DNS
A records at the [GitHub Pages IPs](https://docs.github.com/en/pages/configuring-a-custom-domain-for-your-github-pages-site/managing-a-custom-domain-for-your-github-pages-site).
