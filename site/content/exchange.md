---
title: "Exchange format v1"
description: "The neutral JSON contract between requirement producers (ALM exports, source-code extractors, scripts) and reqmd — field reference, rules, and the published JSON Schema."
url: "/exchange/v1/"
weight: 10
aliases: ["/exchange/"]
---

The exchange format is how requirement data enters reqmd from anywhere else —
a DOORS or codeBeamer export, a database query, a source-code extractor, a
spreadsheet converter. One producer writes a JSON bundle; `reqmd-import` renders
it into reqmd documents (`schema.yaml` plus Markdown).

Nothing in the format depends on reqmd. There is no reqmd-only required field,
no id scheme to know about, and no YAML to get right. If you can write JSON and
read the two tables below, you can produce a bundle.

Two directions feed the same contract:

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

The built-in producer is [reqmd-code](/import/reqmd-code/); the renderer is
[reqmd-import](/import/reqmd-import/). Load the [JSON Schema](/exchange/v1/schema.json)
into your producer's tests and validate a bundle before you ever run the
renderer.

**The v1 shape is the current contract, not a compatibility promise.** This
revision breaks the earlier draft in place: the document's `level` field is now
`type`, and `upstream` changed from a `{ sources[] }` object to a flat list of
document-id or type tokens. Bundles written against the earlier keys must be
updated (unknown `x-reqmd` keys are rejected). The published schema, examples,
and producer/renderer tests are updated together with the contract; additive,
optional fields may still appear (a consumer must ignore keys it does not
know).

```sh
reqmd-code ./src                     | reqmd-import -o spec/code  # a built-in producer
python my_alm_export.py -o bundle.json                            # your own producer
reqmd-import bundle.json --validate-only                          # check a bundle, write nothing
reqmd-import bundle.json -o spec/alm                              # render it
```

## 1. Shape

```text
bundle    { "$schema", documents[] }
document  { key, title, body?, items[], properties?, required?, x-reqmd{}? }
item      { kind, key?, title?, body?, fields?, status?, links?, refs?, children[]? }
```

Everything below is the contract. The machine-readable form is
[`/exchange/v1/schema.json`](/exchange/v1/schema.json) — load it into your
producer's tests and validate before you ever call `reqmd-import`.

## 2. Bundle

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `$schema` | string | yes | Exactly `https://reqmd.dev/exchange/v1/schema.json`. Any other value is rejected. |
| `documents` | array | yes | One or more documents, rendered in array order. An empty array is an error. |

Unknown fields anywhere in the bundle are rejected. A producer typo fails
loudly instead of silently dropping data.

## 3. Document

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `key` | string | yes | Stable document identity, unique across the bundle, no `/` and no whitespace. Qualifies cross-document links. |
| `title` | string | yes | The document title (a single line). |
| `body` | string | no | Preamble prose rendered under the title, before the first item. |
| `items` | array | no | The document's content, in document order. |
| `properties` | object | no | JSON Schema property definitions for requirement fields. |
| `required` | array | no | Field names every requirement in this document must carry. |
| `x-reqmd` | object | no | Renderer configuration (see §7). Omit it entirely if you are not reqmd-aware. |

A document with no `items` produces only a `schema.yaml` — that is a legitimate
way to declare a document `type` or a shared `id-prefix`.

## 4. Item

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `kind` | `"requirement"` \| `"section"` | yes | See below. |
| `key` | string | requirements | Stable identity, unique within the document. No `/`, `~` or whitespace. |
| `title` | string | requirements | Heading text (a single line). An untitled section renders as plain prose with no heading; a requirement without a title is rejected, because its block has no heading to belong to. |
| `body` | string | no | Markdown prose. **Must not contain headings** (see §6). |
| `fields` | object | no | Attributes of the generated reqmd block. Requirements only. |
| `status` | string | no | Free-form status; the renderer maps it (see §8). |
| `links` | array of strings | no | Keys of other items. Must resolve. Requirements only. |
| `refs` | array of strings | no | External requirement IDs, passed through verbatim. Requirements only. |
| `children` | array | no | Nested items, in document order. |

### `kind`

- **`requirement`** — content. Renders as a heading with a `reqmd` block, takes
  part in validation, tracing, coverage and every export. Requires `key`.
- **`section`** — structure. Renders as a heading with prose and children, and
  gets no `reqmd` block. Never validated, never traced to, never counted as
  coverage. Rejects `fields`, `status`, `links` and `refs`: it has no block to
  carry them, so accepting one would silently drop it.

That is the whole difference. `kind` answers exactly one question — *does this
item get a reqmd block* — and nothing else. Whether a section contains children
or is a leaf is derived, never declared.

An empty section is meaningful (a placeholder chapter) and is rendered as-is.

### Nesting

`children` replaces a parent pointer entirely. Nesting therefore cannot contain
a cycle, cannot reference a missing parent, and cannot be out of order; there is
no rule to learn. Item order is document order.

## 5. Identity, `links` and `refs`

`key` is the producer's own stable ID for an item — a DOORS object number, a
codeBeamer item ID, a database primary key. Keys are unique **within a
document**, not across the bundle.

A key becomes part of an ID, so it may not contain whitespace, `/`, or `~`: the
first ends the heading, the second is the cross-document separator
(`<document-key>/<key>`), and the third starts a version pin. A `key` is an
opaque string otherwise — `"17"` is fine, and so is a GUID.

- `links` entries name other items: a bare `key` refers to the same document,
  `doc-key/key` refers to an item in another document of the same bundle.
  Every entry must resolve to a requirement — linking to a section is an error.
- `refs` entries are requirement IDs owned elsewhere, written out verbatim
  (`SYS-BRAKE-001`). They are never resolved against the bundle; if the target
  is missing from your reqmd tree, `reqmd check` reports it.

Use `links` for "the other end of this link is in this bundle". Use `refs` for
"the other end lives in a document I am not importing". The renderer stamps
`links` into full requirement IDs; `refs` pass through untouched.

Both end up in the rendered `trace:` list, and reqmd validates every entry of
that list, so both must be legal reqmd requirement IDs:

```text
^([a-z0-9_-]+/)?([A-Z][A-Z0-9]*(-[A-Z0-9]+)*-[A-Z]*[0-9]+|[A-Z][A-Z0-9]*(-[A-Za-z0-9_]+){2,}-[0-9a-f]{7})(~[0-9]+)?$
```

Plain words (`sys-001`), lowercase IDs, and bare numbers without a prefix do
not match: they make the rendered document fail validation. Pick an
`x-reqmd.id-prefix` (and, for another document's `document-id`) so the IDs you
produce and reference land inside the grammar — `DOORS-` + `17` gives
`DOORS-17`. The renderer rejects a `ref`, and a `link` whose rendered ID falls
outside the grammar, before it writes anything.

A requirement's *own* ID is not pattern-checked — reqmd does not constrain IDs,
only trace refs. So a key that cannot form a valid ID still imports; the
requirement simply cannot be traced to, because every ref naming it would be
rejected. Setting an `id-prefix` is what keeps that from happening by accident.
The one exception is the heading grammar itself: a rendered ID containing
`": "` (`id-prefix: "DOORS: "` with key `17`) is rejected outright —
`rendered requirement ID "DOORS: 17" contains ": ", which reqmd reads as the
end of the ID` — instead of writing a heading whose ID then parses as something
else.

Empty values are absent: a `links: []`, an empty `fields: {}` or a `status: ""`
means the same to the renderer as omitting the field, so omit them (the
published JSON Schema is stricter about presence, and a producer that validates
against it should just leave them out).

## 6. `body`

`body` is Markdown and is rendered as written. It **must not contain headings**
— not `# …` and not a setext underline (`Text` followed by `---` or `===`).
Structure belongs in `kind: "section"` items, where it can be nested and
navigated.

The renderer rejects a body that would add structure, because the heading would
become a node of its own — stealing the `reqmd` block of the item after it and
fabricating a requirement nothing declared. Markdown examples in a body must be
fenced so they are not headings; a fenced block is skipped by the check.

`````text
````markdown
## This is an example, not a heading
````
`````

## 7. `x-reqmd` — renderer configuration

Everything reqmd-specific lives here, so a producer that only reads the neutral
fields never needs to look at it.

| Field | Meaning |
| --- | --- |
| `id-prefix` | Prepended to every requirement key to form the reqmd ID. Without it, the ID is the bare key. |
| `type` | The document's type token (`^[a-z0-9_-]+$`). A type token in `upstream`/`requires-trace-from` matches every document declaring it; must be globally disjoint from declared `document-id` values. |
| `document-id` | The document's exact identity inside the reqmd tree; also the qualifier reqmd uses in cross-document trace refs and an exact upstream/coverage selector. Only explicitly declared values participate. |
| `upstream` | Flat list of `document-id` or `type` tokens naming allowed cross-document trace targets. Omitted or `[]` is a strict top boundary; invalid/path-like/duplicate tokens and a map/object shape are rejected by the renderer and schema compiler; unknown tokens warn `unknown-upstream` with a fuzzy hint. |
| `requires-trace-from` | Document default for the coverage expectation applied to every requirement (same document-id or type token vocabulary; multiple tokens ANDed, documents sharing a type ORed). |
| `external` | Marks the document as a mirror of content authored elsewhere. |
| `imported-from` | Import origin this document belongs to. The renderer defaults it from the output directory's base name when omitted; reqmd groups imported documents by it in the HTML overview. |
| `dir` | Output directory relative to the output root (default: the document `key`). It may not escape the root. |
| `file` | Output Markdown filename inside the document directory (default `requirements.md`). |

A document whose requirements are rendered with an `id-prefix` must not share
that prefix with another document, and two documents must not share a
`document-id`: reqmd keys the tree by both, so a collision makes IDs duplicate
and cross-document refs ambiguous. The renderer rejects either one. Declared
`document-id` and `type` values must also be globally disjoint; the renderer
rejects a collision with `document-id %q collides with document type %q
(document-id and type namespaces must be disjoint)` — the same condition reqmd
check reports as ERROR `doc-token-collision`.

When `document-id` differs from `key`, `key` stays the bundle-internal
qualifier and `document-id` is what appears in emitted trace references. A
document with no declared `document-id` emits bare (unqualified) IDs for
cross-document links — a directory path is never used as a qualifier — and
relies on bundle-wide rendered-ID uniqueness.

`reqmd-import` accepts a repeatable `--upstream <token>` flag that appends a
document-id or type token to every rendered document's `x-reqmd.upstream`.
`reqmd-code` accepts the same flag and applies tokens to package documents only
(the umbrella root stays a strict top boundary), automatically adding the
`imported-requirements` type token to a package's `upstream` when it emits a
cross-package symbol or test trace (a link containing `/`); its root and package
documents declare explicit distinct `document-id`s (`imported-root`, package
name) distinct from the shared `type: imported-requirements`.

## 8. `status`

`status` is a free-form string in the bundle: a source system's own vocabulary
(`Approved`, `In Review`, `Draft`) is fine. `reqmd-import` maps it:

- with `--status-map "Approved=approved" --status-map "In Review=review"` each
  mapped value is used — the flag is repeatable, one `Source=reqmd` per flag;
- an unmapped value falls back to reqmd's default (`approved`) and the original
  is preserved as `x-reqmd.source-status` on the requirement, with a warning on
  stderr;
- mapped values are added to the document's `x-reqmd.additional-status-values`,
  so the rendered tree still validates.

The mapped and the fallback paths both leave the rendered document valid: an
unmapped value is declared as `x-reqmd.source-status` in the generated
`schema.yaml`, and the fallback is reported on stderr so it is not silent.
Omit `status` entirely if the source has none.

## 9. Rules the renderer enforces

All of these are hard errors, reported together (up to 20 at a time, with a
count when more were found, in a stable order) and addressed by item path —
`brakes/Brakes/17`, or the title path when a section has no key. The renderer
never normalizes, reorders or drops anything.

- `$schema` is not exactly the v1 URL
- `documents` is empty, or two documents share a `key`
- a document `key` contains `/` or whitespace, or a `title` contains a line break
- `kind` is missing or unknown
- a requirement has no `key` or no `title`; two items in one document share a `key`
- an item `key` contains `/`, `~` or whitespace
- a `section` carries `fields`, `status`, `links` or `refs`
- a `links` entry does not resolve, or resolves to a section
- a `fields` name is a reqmd built-in (`status`, `trace`, `disposition`,
  `disposition-reason`, `requires-trace-from`, `version`) or the
  renderer-owned `x-reqmd.source-status`
- `fields` names an attribute the document's `properties` does not declare, or
  the document declares no `properties` at all
- a `required` field has no value on some requirement in the document
- a `fields` value is a nested object or list, or an attribute name contains a
  character reqmd's attr scanner cannot read back
- a `ref`, or the ID a `link` renders to, is outside the reqmd requirement-ID
  grammar (§5)
- two documents share an `id-prefix` or a `document-id`, or two requirements
  anywhere in the bundle resolve to the same ID
- an invalid `x-reqmd.type` or `x-reqmd.document-id` token, or path-like or
  duplicate tokens in `x-reqmd.upstream` or `x-reqmd.requires-trace-from`
- a declared `document-id` equal to a declared document `type`
  (`document-id %q collides with document type %q (document-id and type namespaces must be disjoint)`)
- a `body` contains a heading (ATX or setext, outside a fenced block)
- nesting exceeds the decode depth limit (32)
- an item nestles deeper than six heading levels (`######`); flatten in the producer
- two documents would write the same file, or a `dir` escapes the output root

## 10. Two examples

### A source tool with sections (DOORS, codeBeamer)

```json
{
  "$schema": "https://reqmd.dev/exchange/v1/schema.json",
  "documents": [
    {
      "key": "brakes",
      "title": "Brakes Module",
      "properties": {
        "priority": { "type": "string", "enum": ["High", "Low"] }
      },
      "required": ["priority"],
      "x-reqmd": { "id-prefix": "DOORS-", "type": "stakeholder-requirements", "document-id": "brakes", "external": true },
      "items": [
        {
          "kind": "section",
          "title": "Hydraulics",
          "body": "The hydraulic circuit.",
          "children": [
            {
              "kind": "requirement",
              "key": "17",
              "title": "Brake request",
              "body": "The vehicle shall decelerate on demand.",
              "status": "Approved",
              "fields": { "priority": "High" },
              "refs": ["SYS-BRAKE-001"],
              "links": ["42"]
            },
            {
              "kind": "requirement",
              "key": "42",
              "title": "Brake pressure",
              "fields": { "priority": "High" }
            }
          ]
        }
      ]
    }
  ]
}
```

Rendered: `DOORS-17` and `DOORS-42` under a `Hydraulics` section, with a trace
to the external `SYS-BRAKE-001` and to sibling `DOORS-42`.

### A code extractor (flat requirements, methods nested under their type)

```json
{
  "$schema": "https://reqmd.dev/exchange/v1/schema.json",
  "documents": [
    {
      "key": "parser",
      "title": "Package: parser",
      "x-reqmd": { "id-prefix": "IMP-parser-", "type": "software-requirements", "document-id": "parser" },
      "items": [
        {
          "kind": "requirement",
          "key": "Parser-1a2b3c4",
          "title": "Parser",
          "body": "Parses a document.",
          "children": [
            { "kind": "requirement", "key": "Parse-5e6f7a8", "title": "Parse" }
          ]
        }
      ]
    }
  ]
}
```

## 11. What this format does not do

- **No round-trip export yet.** `reqmd` cannot emit a bundle from an existing
  tree. The format is designed to carry everything a round trip would need
  (nesting, stable keys, no normalization), but the export direction is future
  work.
- **No section identity.** Sections have no permanent ID, so a link cannot point
  at one and there is nothing to bookmark across re-imports.
- **No field inheritance.** Every requirement repeats its own attributes;
  nothing is inherited from an enclosing section.
- **No typed links.** `links` carry no link kind (derives / satisfies /
  verifies). Map them to fields, or wait for a later version.
