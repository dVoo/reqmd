---
name: reqmd-authoring
description: Create, write, and maintain reqmd requirement documents. Use to scaffold a document directory with reqmd init, author schema.yaml (JSON Schema 2020-12 plus the x-reqmd block), compose requirement headings with fenced attr YAML blocks, apply id-prefix/document-id/type/upstream-token rules, declare horizontal format: item-ref links, use built-in attributes (trace, status, disposition, version, verify, requires-trace-from, reqmd-suppress), keep section headings, and evolve a spec tree without breaking the trace graph. Triggers include "add a requirement", "new spec directory", "write schema.yaml", "reqmd block", "id-prefix", "document-id", "document type", and "restructure requirements".
---

# Authoring reqmd documents

How to create, write, and maintain reqmd Markdown. For running commands and
fixing findings, use the `reqmd-usage` skill.

## When to use

- Add a requirement, a document directory, or a whole spec tree.
- Write or change a `schema.yaml`.
- Decide between a requirement, a container, and an info heading.
- Introduce a new attribute, status value, or document type.
- Restructure a document without breaking existing trace links.

## Ground rules

1. **Read the directory's `schema.yaml` before adding a requirement.** With
   `additionalProperties: false`, an undeclared attribute fails validation.
2. **The heading is the entity.** The ID in the heading is the trace target;
   never rename it. To retire a requirement, keep the heading and set
   `disposition: rejected` with a reason.
3. **Preserve prose.** A change is a heading/`attr` edit, not a file rewrite.
   Keep the rationale and history.
4. **Nothing is dropped.** Headings without `reqmd` blocks are content
   (containers/info) — do not delete them to "tidy up".
5. **One document directory = one `schema.yaml`.** Different subsystems can
   have different schemas.
6. **Run `reqmd check <root>` after every edit.** See `reqmd-usage`.

## Directory layout

Any directory containing a `schema.yaml` is a document directory. reqmd
validates every `.md` directly inside it (non-recursive), then recurses into
subdirectories. Document directories nest naturally by V-model level:

```
requirements/
├── 01-stakeholder/
│   ├── schema.yaml            # type: stakeholder-needs, document-id: stakeholder
│   └── goals.md
├── 02-system/
│   ├── schema.yaml            # type: system-requirements, upstream: [stakeholder-needs]
│   └── features.md
├── 03-software/
│   ├── schema.yaml
│   └── components.md
└── 04-tests/
    ├── schema.yaml            # mandatory-disposition: true
    └── boot-test.md
```

Scaffold with a preset instead of hand-writing the first files:

```sh
reqmd init my-feat/ --id-prefix SYS                    # generic (default)
reqmd init my-feat/ --preset aspice --id-prefix REQ    # ASPICE template
reqmd init reviews/ --preset results --id-prefix VR    # manual V&V results
reqmd init my-feat/ --preset ./my-preset/              # custom preset dir
```

## Requirement anatomy

A requirement is a level-2+ heading, a fenced `reqmd` block (YAML), then
free-form prose. An optional title follows the ID after a colon and space.

````markdown
## SYS-001: Boot sequence

```reqmd
status: approved
priority: High
verify: Test
version: 1
trace: [stakeholder/STK-GOAL-001]
requires-trace-from: [software]
```

The system shall complete the boot sequence within 2 seconds of ignition on.

*Rationale:* Fast boot is the top perceived-quality driver.
````

- The heading text is the ID plus optional title.
- The reqmd fence language is `yaml reqmd` (which adds YAML highlighting) or the
  bare `reqmd` — the parser looks for those two forms and nothing else.
  `reqmd-import` always writes the `yaml reqmd` form.
- `*Rationale:*` is extracted and rendered separately; body prose is everything
  else.
- Sub-requirements nest under the nearest shallower requirement heading.

### ID rules

- ID pattern: `^[A-Z][A-Z0-9]*(-[A-Z0-9]+)*$` with a trailing number segment —
  e.g. `SYS-001`, `STK-GOAL-002`, `SYS-FMT-003`.
- No colons or spaces inside the ID; they delimit the optional title
  (`## SYS-001: Boot sequence`).
- When `x-reqmd.id-prefix` is set, every ID in that directory must start with
  it (otherwise ERROR).
- Two directories may not declare the same `id-prefix` (ERROR); two documents
  may not define the same ID (ERROR).
- Requirement headings must be **h2 or higher**. An `h1` is the document title
  and never a requirement; an `h1` with a `reqmd` block is a parse error.

## Content model: requirement or section

Every heading becomes a node. Choose deliberately:

| Kind | When | Behaviour |
|---|---|---|
| `req` | heading followed by a `reqmd` block | validated, traced, filtered, exported |
| `section` | any heading without a `reqmd` block, plus the headingless leading prose | folder when it has children, plain prose block otherwise; `section` rows in `ls`/CSV; no attributes, no validation/trace/coverage participation |

Sections carry no attributes and skip all validation, trace, and coverage
checks. `--filter` prunes requirements and drops a section left empty. Use
sections for document structure, overviews, and explanatory prose — anything
that is not itself a requirement.

```markdown
# System Overview            ← h1: document title (not a node)

Intro prose.                 ← section (headingless)

## Functional Requirements   ← section (no reqmd block, has children)

### SYS-001: Boot            ← requirement

### SYS-002: Shutdown        ← requirement

## Glossary                  ← section (no reqmd block, no children)
```

## `schema.yaml`

Standard JSON Schema 2020-12 (YAML-serialized) plus an optional `x-reqmd`
extension block for reqmd-specific document metadata.

````yaml
$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "system-requirements"          # relative URI; resolves against the file path
title: "System Requirements"
type: object                        # always object (a requirement's attributes)
required: [priority, verify]
properties:
  priority:
    type: string
    enum: [Critical, High, Medium, Low]
  verify:
    type: string
    enum: [Test, Review, Inspection, Analysis, Demonstration]
  variant:
    type: array
    items:
      type: string
      enum: [Base, Premium, Sport]
additionalProperties: false         # reject undeclared attributes

x-reqmd:
  type: system-requirements              # document type token
  document-id: system                    # stable document-id, distinct from every type
  id-prefix: SYS-
  upstream: [stakeholder-needs]          # flat doc-id/type tokens; omitted or [] = strict top
  requires-trace-from: [software-requirements]
  mandatory-disposition: true
  external: false
````

### `x-reqmd` fields

| Field | Purpose |
|---|---|
| `type` | Document type token (`^[a-z0-9_-]+$`). A `type` token in `upstream`/`requires-trace-from` matches every document declaring it; must be globally disjoint from every declared `document-id` (collision = ERROR `doc-token-collision`). |
| `document-id` | Stable short identifier (`^[a-z0-9_-]+$`); used in qualified `trace: [doc-id/ID]` refs and as an exact selector in upstream/coverage tokens. Only explicitly declared values participate — never folder-name derived — and it must not collide with any declared `type`. |
| `id-prefix` | Required ID prefix for this directory. |
| `upstream` | Flat list of `document-id` or `type` tokens naming allowed cross-document trace targets. Omitted or `[]` is a strict top boundary (`undeclared-upstream` on cross-document traces; same-document traces always allowed). Object/map shape rejects with the path-removal message; path-like and duplicate tokens are compile errors; unknown tokens warn as `unknown-upstream` with a fuzzy did-you-mean and never suppress `undeclared-upstream`. |
| `requires-trace-from` | Document-wide default coverage expectation (document-id or type tokens), inherited by requirements without their own attribute. Multiple tokens are ANDed; documents sharing a type are ORed. Empty list opts the document out. Unknown tokens warn as `unknown-coverage-source` with a fuzzy did-you-mean. |
| `mandatory-disposition` | `true` makes a missing `disposition` an ERROR. |
| `external` | `true` marks imported/generated reference requirements: trace targets, not authored here; untraced warnings suppressed; pins out of scope. |
| `additional-status-values` | Lowercase extensions to the built-in status enum. |
| `ignore-status` | `true` makes all requirements coverage providers regardless of status; hides the status filter in HTML. |
| `disjoint-check` | Array-typed attribute(s) that trace-linked requirements must overlap on. |

Use stable `document-id`s for anything assembled from submodules or independent
repos, and qualify trace refs with them. Declared `document-id` values and
declared `type` values must be globally disjoint across the loaded tree; a
collision is ERROR `doc-token-collision`. Paths are never valid tokens: upstream
and requires-trace-from take only `document-id`/`type` tokens matching
`^[a-z0-9_-]+$` (object-shaped `upstream` and path-like tokens are schema
compile errors). Unknown tokens warn as `unknown-upstream` or
`unknown-coverage-source` with a fuzzy did-you-mean hint; a cross-document trace
outside `upstream` is ERROR `undeclared-upstream`.

`reqmd-code` and `reqmd-import` accept a repeatable `--upstream <token>` flag:
`reqmd-code` applies tokens to package documents (never the root, which stays a
strict top boundary) and automatically adds `imported-requirements` to a
package's `upstream` when it emits a cross-package symbol or test trace;
`reqmd-import` appends the tokens to every rendered document.

### Horizontal links (`format: item-ref`)

Declare a JSON Schema property with `format: item-ref` for horizontal links
such as `depends-on` or `superseded-by` (scalar or array; nested object
properties work through field segments). Values use the same grammar as `trace`
— `ID`, `doc-id/ID`, `ID~N`, `doc-id/ID~N`. Item-refs are not trace edges: they
are excluded from upstream enforcement, coverage, `circular`,
`--disjoint-check`, vertical HTML chains and verdict rollup. Unresolved values
are ERROR `broken-ref` naming the field; stale pins are WARNING `version-pin`
naming the field. HTML renders forward links with pin/stale/broken state and
reverse backlinks grouped by field.

### Standard JSON Schema fields to use

`$schema`, `$id` (relative), `title`, `type: object`, `required`,
`properties` (`type`/`enum`/`description`/`items`), and
`additionalProperties: false`. Declare in `required` every attribute that must
be present on each requirement.

### Built-in attributes — do NOT redeclare

reqmd injects these automatically. Listing them in `properties` is a schema
compile error.

| Attribute | Meaning |
|---|---|
| `trace` | Upstream refs, e.g. `[SYS-001, stakeholder/STK-002, SYS-001~3]`. |
| `requires-trace-from` | Expected downstream coverage (document-id or type tokens; AND across tokens, OR across documents sharing a type); `[]` opts out. |
| `status` | `draft` or `approved` (default `approved`). |
| `disposition` | `implemented`, `deferred`, `rejected`. |
| `disposition-reason` | Required for `deferred`/`rejected`. |
| `version` | Integer version used by pin staleness checks. |
| `verify` | `Test`, `Review`, `Inspection`, `Analysis`, `Demonstration`. |
| `reqmd-suppress` | Checks to suppress for this requirement. |
| `external` | Per-requirement external marker. |

## Status, disposition, coverage

- `draft` means visible but **not a coverage provider**. `approved` (or omitted)
  counts.
- `deferred`/`rejected` require `disposition-reason`.
- Coverage expectations: per requirement, or once per document:
  `x-reqmd.requires-trace-from: [software-requirements, tests]`. A requirement
  attribute replaces the document default entirely; `[]` opts that requirement
  out. Tokens are `document-id`s or document `type`s; every token must resolve
  to a declared document-id or type (otherwise `unknown-coverage-source`
  WARNING with a fuzzy did-you-mean hint).
- Only add `requires-trace-from: []` when no downstream coverage is genuinely
  expected — it is a contract, not a way to silence a warning.
- Extend status only when the built-ins are genuinely too narrow:
  `x-reqmd.additional-status-values: [review]` (lowercase, no collisions,
  no duplicates).

## Version pins

Add `version: N` to an upstream that changes over time. Downstreams that
verified against a specific revision record it on the trace ref:

````markdown
## DN-001
```reqmd
status: approved
trace: [UP-001~3]
```
````

Keep pins current with `reqmd repin` (see `reqmd-usage`). Never author a pin
higher than the upstream's current version — predated pins are data-integrity
errors. Top-level scalar and array `format: item-ref` fields may also carry
`~N` pins; they are reported at WARNING naming the field and rewritten by
`repin`, while nested-object item-ref repin is deferred.

## Frontmatter and body features

Each `.md` file may start with YAML frontmatter. `description` is rendered
below the document header in HTML; keys from multiple files merge
first-file-wins. Metadata is never content — it cannot be traced, counted, or
filtered — so document configuration stays in `schema.yaml`.

```markdown
---
description: "This document defines the **system requirements** for boot."
---
```

Body Markdown supports GFM tables/task lists, mermaid blocks, GitHub alerts
(`> [!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]`, `[!CAUTION]`), syntax
highlighting, and emoji shortcodes.

## Maintenance workflow

1. **Read** the target document's `schema.yaml` and a neighboring requirement
   for conventions (`reqmd ls <root>` shows current attributes).
2. **Edit** the heading/`attr`/prose, or create the new directory with
   `reqmd init`.
3. **Check** `reqmd check <root>`; fix ERROR-level findings, then confirm no
   new WARNING-level findings.
4. **Migrate deliberately.** When renaming/merging requirements, keep IDs,
   update every inbound `trace:`, and re-run coverage checks. For large waves,
   use `reqmd repin --yes` for pins and `reqmd baseline diff` to review the
   semantic change before/after.
5. **Keep `x-reqmd.document-id` stable** across directory moves; that is what
   makes qualified refs survive restructuring and submodule assembly.

## Anti-patterns

- Adding an attribute not declared in `properties` (fails under
  `additionalProperties: false`).
- Dropping the `reqmd` fence language, or writing `yaml`/no language (write
  `yaml reqmd` when you want YAML highlighting).
- Using an `h1` for a requirement.
- Putting a colon/space in an ID, or renaming an ID.
- Deleting section headings to simplify the file.
- Writing paths in `trace:` or `upstream` instead of `document-id`/type tokens
  (path-like tokens are rejected at schema compile time, and object-shaped
  `upstream` fails explicitly).
- Using the old V-model layer key; the document field is `type`.
- Assuming a folder name becomes the `document-id`; only explicitly declared
  document-ids participate.
- Using `external: true` as a path workaround — it changes validation and
  boundary semantics.
- Editing generated/imported or `RESULT:`/`TC:` nodes by hand.
- Leaving `disposition: deferred|rejected` without a reason.

## Verification

- `reqmd check <root>` exits 0; `--json` has no ERROR-level checks and no new
  warnings.
- `reqmd ls <root>` shows the new requirement with the attributes you intended,
  and sections where expected.
- Every new `trace:` resolves to an existing ID (`reqmd ls <root> | grep <ID>`).
- `reqmd stats <root>` reflects the new attribute values.
