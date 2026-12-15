---
name: reqmd-importers
description: Write a reqmd importer — pull requirements out of DOORS, codeBeamer, a CSV, an API or a database into reqmd by emitting the exchange format (JSON) with `x-reqmd.type`, `document-id` and flat `upstream` tokens, and letting reqmd-import render it into schema.yaml + Markdown.
---

# Writing a reqmd importer

## When to use

You have requirements in another system (DOORS, codeBeamer, Polarion, JAMA, a
CSV export, a REST API, a database) and want them validated, traceable and
reviewable in reqmd. Also relevant when a producer emits a bundle that
`reqmd-import` rejects and you need to know why.

Not for this: reading reqmd (that is `reqmd ls`/`export`), or writing Markdown
by hand (that is the authoring quickstart).

## Ground rules

1. **Your importer emits JSON, never Markdown or YAML.** `reqmd-import` is the
   only writer, so quoting, heading depth and schema rules exist once.
2. **Keep the source tool's own stable ID as `key`.** The rendered reqmd ID is
   `<x-reqmd.id-prefix><key>` (`DOORS-17`). Re-imports must never churn IDs, or
   every hand-written `trace:` breaks.
3. **Never invent a reqmd ID.** Supply `key`; the renderer stamps the ID.
4. **Structure is `kind: "section"`, content is `kind: "requirement"`.** A
   section has no fields, is never traced to and is never counted as coverage.
5. **Validate before you render.** `reqmd-import bundle.json --validate-only`
   reports every violation in one run and writes nothing.
6. The authoritative contract is `/exchange/v1/` (source:
   `site/content/exchange.md`) plus `schema.json` next to it. Read it before
   inventing a field.

## Procedure

### 1. Decide the boundary

One reqmd document per module/tracker/spec, not one per item. Documents are
cheap; cross-document links need an explicit `document-id`. Keep declared
`document-id` values globally disjoint from declared document `type` values —
a collision is ERROR `doc-token-collision`.

### 2. Choose the document shape

```python
from reqmd_io import Document, XReqmd

doc = Document(
    key="brakes",                      # bundle-internal identity, unique, no "/"
    title="Brakes Module",             # required
    x_reqmd=XReqmd(                    # everything reqmd-specific
        id_prefix="DOORS-",
        type="stakeholder-requirements",
        document_id="brakes",          # exact selector, distinct from every type
        upstream=["stakeholder-needs"], # flat document-id or type tokens (no paths)
        external=True,                 # a mirror of content authored elsewhere
        dir="brakes",                  # output directory; omit to use the key
    ),
    properties={"priority": {"type": "string"}},   # reqmd-block JSON Schema
    required=["priority"],
)
```

### 3. Fetch and map items

```python
from reqmd_io import Bundle, Document, Requirement, Section

for obj in doors_module.objects:
    if obj.type == "Heading":
        doc.add(Section(key=obj.number, title=obj.heading,
                        body=obj.text or ""))
        continue
    doc.add(
        Requirement(
            key=obj.absolute_number,
            title=obj.heading,
            body=obj.text,                   # Markdown, no headings
            fields={"priority": obj.priority},
            links=obj.internal_link_keys,    # other items in this bundle
            refs=obj.external_link_ids,      # IDs owned elsewhere, verbatim
        ),
        parent=obj.parent_number or "",      # breadth-first is fine
    )
```

`doc.add(item, parent=key)` nests by key, so a flat table stays a flat loop.
Parents are resolved when the bundle is rendered, so a child may be added
before its parent; a `parent` no item claims raises `KeyError` at render time.

### 4. `links` versus `refs`

- `links` — keys of other items **in this bundle**. The renderer resolves and
  rewrites them; an unresolved link is an error. Use `"17"` for the same
  document and `"brakes/17"` across documents. They must target requirements.
- `refs` — requirement IDs owned by **someone else** (`SYS-BRAKE-001`). Written
  verbatim into `trace:`. Never resolved by the importer; `reqmd check` reports
  a missing target, which is the correct signal for an external document.

Both end up in the rendered `trace:` list.

### 5. Declare the attr schema

Every key you put in `fields` must appear in the document's `properties`, or the
renderer rejects the requirement. Values are strings, numbers, booleans or flat
lists of those. A JSON string stays a string even when it reads like `123`,
`null` or `true` — send a real number when you mean one.

`required` means "every requirement in this document carries it". Nothing is
inherited from a section: repeat the attribute on each requirement.

### 6. Render and validate

```sh
reqmd-import bundle.json --validate-only     # validate only
reqmd-import bundle.json -o spec/00-doors/   # render
reqmd check spec/00-doors/                   # validate the rendered tree
```

Re-running is a no-op when nothing changed; files without the
`<!-- reqmd: generated -->` marker are never touched.

Repeatable `--upstream <token>` appends a document-id or type token to every
rendered document's `x-reqmd.upstream` (the token pattern is
`^[a-z0-9_-]+$`; path-like tokens are rejected by `reqmd check`). `reqmd-code`
accepts the same flag, applies tokens to package documents only (the root stays
a strict top boundary), and automatically adds the `imported-requirements` type
token to a package's `upstream` when it emits a cross-package symbol or test
trace. The root document and packages declare explicit distinct `document-id`s
(e.g. `imported-root`, package name) distinct from their `type`.

## Format reference

Document:

| Field | Required | Meaning |
| --- | --- | --- |
| `key` | yes | Document identity, unique in the bundle, no `/` or whitespace |
| `title` | yes | Level-1 heading |
| `body` | no | Preamble prose under the title |
| `items` | no | Nested items, in document order |
| `properties` / `required` | no | Attr-block JSON Schema (requirements only) |
| `x-reqmd` | no | `id-prefix`, `type`, `document-id`, flat `upstream` token list, `requires-trace-from`, `external`, `dir`, `file` |

Item:

| Field | Required | Meaning |
| --- | --- | --- |
| `kind` | yes | `"requirement"` or `"section"` |
| `key` | requirements | Stable source ID, unique per document, no `/`, `~` or whitespace |
| `title` | requirements | Heading text (single line); required, because the block belongs to a heading |
| `body` | no | Markdown, **no headings** (ATX or setext, outside a fence) |
| `fields` | no | Attr-block entries (rejected on sections; no reqmd built-in names) |
| `status` | no | Source vocabulary; map with `--status-map` |
| `links` | no | Keys of other items, must resolve to requirements |
| `refs` | no | External requirement IDs, verbatim, in reqmd's ID grammar |
| `children` | no | Nested items, document order |

Bundle: `{"$schema": "https://reqmd.dev/exchange/v1/schema.json", "documents": [...]}`.
Unknown fields are rejected everywhere.

## Rejections you will hit

All are reported together, addressed by item path (`brakes/Hydraulics/17`):

- `kind` missing or unknown; a requirement without `key` or without `title`;
  duplicate keys; an item `key` containing `/`, `~` or whitespace
- `fields`, `status`, `links` or `refs` on a section
- an attribute not declared in `properties`, `fields` on a document that
  declares no `properties`, or a name reqmd reserves (`status`, `trace`,
  `disposition`, `disposition-reason`, `requires-trace-from`, `version`);
  an unsatisfied `required`; a nested object/list as an attribute value; an
  attribute name outside `[A-Za-z0-9._-]`
- a `link` that does not resolve, or resolves to a section
- a `ref`, or the ID a `link` renders to, outside reqmd's requirement-ID grammar
  (plain words and bare numbers: pick an `id-prefix` that makes your IDs fit)
- a `body` containing a heading, in any item or in the document preamble
- a title containing a line break; a document `key` containing `/`
- two documents sharing an `id-prefix` or `document-id`, or two requirements
  resolving to the same ID (a document-id equal to a declared type is caught by
  `reqmd check` as ERROR `doc-token-collision`); path-like or duplicate upstream
  tokens are rejected when the rendered schema compiles
- nesting deeper than six heading levels (flatten in the producer)
- two documents claiming the same output path; a `dir` escaping the root

Fence a Markdown example in a `body`: a fenced block is skipped by the check.

## Pitfalls

- **Reusing keys across source modules.** Keys are document-scoped, so `17` in
  two documents is fine — but a cross-document `link` must say `doc-key/17`.
- **`body` with Markdown headings.** The renderer rejects it, because the
  heading would steal the next item's block. Split structure into sections,
  and fence examples.
- **Numbers typed as strings.** `fields={"line": "12"}` renders as `"12"`; if
  the schema says integer, pass `12`.
- **Sections with fields.** A source heading that carries its own metadata has
  no representation: put the metadata on the requirements beneath it.
- **Assuming the reqmd ID.** Always `<id-prefix><key>`; never hand-mint one.
- **Reusing a type as a document-id.** Declared `document-id` and `type` values
  must be globally disjoint (`doc-token-collision`); only explicitly declared
  document-ids participate in qualified refs and upstream/coverage tokens.

## Worked example

`python/examples/csv_import.py` is a complete DOORS/codeBeamer reader; see
quickstart step 15 for the invocation, including `--kind-column "Object Type"`
to turn `Heading`/`Text` rows into sections.
