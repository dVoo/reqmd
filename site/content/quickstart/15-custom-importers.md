---
title: "Step 15 — Custom importers"
description: "Import requirements from DOORS, codeBeamer, or any CSV/API — and extract proxy requirements from source code — through one shared exchange format."
weight: 15
---

Import requirements from another tool (DOORS, codeBeamer, a CSV export, a
database) into a validated reqmd spec tree.

## The idea

Nobody should have to hand-write `reqmd` blocks, `schema.yaml`, or heading
levels. Instead, every producer emits **one JSON exchange format**, and a single
renderer turns it into reqmd documents:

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

The format is the extension point. There is only one renderer (Go), so a Python
importer cannot produce invalid Markdown or drift from the schema rules.

The full contract — every field, every rule the renderer enforces, and two
complete examples — lives on the [exchange format page](/exchange/v1/). The
machine-readable form is
[`schema.json`](/exchange/v1/schema.json); load it into your producer's tests.

## 1. The built-in code importer

[`reqmd-code`](/import/reqmd-code/) is the reference producer; its output is
rendered by [`reqmd-import`](/import/reqmd-import/). It also links a unit test
to the symbol it tests (`reqmd:trace`, or `--link-tests` by convention).

```sh
# reqmd-code extracts code symbols, reqmd-import renders them as reqmd docs.
# Run from the repository root: this is the pipeline that produces the
# committed spec/03-software/code-proxies/ tree, reqmd-code/ and python/ included.
reqmd-code . --id-prefix CODE- --link-tests --heuristic-traces | reqmd-import -o spec/03-software/code-proxies
reqmd check spec/
```

Each package becomes a document grouped into one section per source file, with
doc comments rendered as prose sections under their symbol. The root document and
packages declare explicit distinct `document-id`s (`imported-root`, package name)
distinct from the shared `type: imported-requirements`. Both `reqmd-code` and
`reqmd-import` accept a repeatable `--upstream <token>` flag: `reqmd-code` applies
tokens to packages (never the root) and automatically adds the
`imported-requirements` token to a package that emits cross-package traces.

## 2. A CSV importer (DOORS / codeBeamer)

`brakes.csv` in this folder is a typical DOORS export. The repo ships a generic
reader for both tools — it maps columns to fields, so no code changes per tool:

```sh
# build the renderer and the importer
go build -o reqmd-import ./reqmd-import/cmd/reqmd-import
go build -o reqmd ./cmd/reqmd

# CSV ──▶ exchange bundle
python python/examples/csv_import.py quickstart/15-custom-importers/brakes.csv \
  -o /tmp/brakes.json \
  --key brakes --dir brakes --id-prefix DOORS- --title "Brakes Module" \
  --type stakeholder-requirements --external \
  --id-column "Absolute Number" --title-column "Object Heading" \
  --body-column "Object Text" --parent-column Parent \
  --trace-column Links --attr priority=Priority \
  --kind-column "Object Type"

# check the bundle without writing anything, then render and check the tree
./reqmd-import /tmp/brakes.json --validate-only
./reqmd-import /tmp/brakes.json -o /tmp/doors-spec
./reqmd check /tmp/doors-spec
```

`--validate-only` reports every violation in one run and writes nothing — the
fastest loop when you are writing your own producer. Rendering with `-o` writes
the tree; validating it is a separate `reqmd check <outdir>` step, because the
renderer only guarantees the bundle's own rules and the reader of those files is
`reqmd`.

`--kind-column "Object Type"` turns DOORS' `Heading` and `Text` rows into
sections: a heading groups the requirements under it, a text row is a leaf prose
block. Both are the same `kind` in the format, because folder-versus-leaf is
derived from whether a section has children.

The result keeps the DOORS hierarchy and its stable object numbers as reqmd IDs
(`DOORS-17`), so re-imports never churn IDs and hand-written `trace:` links keep
resolving:

````markdown
## DOORS-1: Brakes module
```yaml reqmd
status: approved
priority: High
trace: []
```

The vehicle shall decelerate on demand.
````

## 3. Writing your own importer

Use the `reqmd_io` helper ([`python/` in the repo](https://github.com/dVoo/reqmd/tree/main/python)) — it only builds the
exchange JSON, no YAML or Markdown:

```python
from reqmd_io import Bundle, Document, Requirement, Section, XReqmd

doc = Document(
    key="codebeamer",
    title="codeBeamer Requirements",
    x_reqmd=XReqmd(
        id_prefix="CB-",
        type="stakeholder-requirements",
        document_id="codebeamer",
        upstream=["stakeholder-needs"],
        external=True,
    ),
    properties={"priority": {"type": "string"}},
)

doc.add(Section(title="Brakes", body="Braking subsystem."))
for item in my_codebeamer_pull():
    doc.add(
        Requirement(
            key=item.id,
            title=item.name,
            body=item.description,
            fields={"priority": item.priority},
            links=[link.target_key for link in item.links],
            refs=[link.external_id for link in item.external_links],
        ),
        parent=item.parent_id,
    )

Bundle([doc]).write("codebeamer.json")
```

```sh
reqmd-import codebeamer.json -o spec/00-codebeamer/
```

Key rules of the format:

- **`kind`** is `"requirement"` (content: gets a `reqmd` block, is validated,
  traced and counted) or `"section"` (structure only). It is mandatory.
- **`key`** is the source tool's own stable ID, unique within the document, and
  required on a requirement — as is its **`title`**: a requirement without a
  heading has nowhere to put its block. The reqmd ID becomes
  `<x-reqmd.id-prefix><key>`, and a key may not contain `/`, `~` or whitespace.
  Re-imports never churn IDs.
- **`links`** name other items by key — `"17"` in the same document,
  `"brakes/17"` across documents. They must resolve, and may only target
  requirements. **`refs`** hold requirement IDs owned elsewhere
  (`SYS-BRAKE-001`) and are passed through verbatim. Both land in the rendered
  `trace:` list, so both must be real reqmd IDs (`DOORS-17`, not `17`): pick an
  `id-prefix` that makes your ids fit.
- **`children`** nest items, in document order. A child cannot reference a
  missing parent and cannot form a cycle — the shape makes it unrepresentable.
  With `reqmd_io` the parent may be added before or after its children: `add`
  records the request and the document resolves it when rendered, raising
  `KeyError` for a key nothing declared.
- **`fields`** are the reqmd-block attributes (requirements only; a section with
  `fields` is rejected). Values are scalars or flat lists. Names may contain
  only letters, digits, `_`, `-` and `.`, and reqmd's built-ins (`status`,
  `trace`, `disposition`, `disposition-reason`, `requires-trace-from`,
  `version`) are reserved for the tool; declare the rest in `properties`.
- **`body`** is Markdown and must not contain headings — the renderer rejects
  one, because it would become a node of its own. Structure belongs in
  sections, where it can be nested and navigated.
- **`properties`** / **`required`** declare the reqmd-block JSON Schema, so the
  generated `schema.yaml` accepts exactly the attributes you emit.
- **`x-reqmd`** holds everything reqmd-specific (`id-prefix`, `type`,
  `document-id`, flat `upstream` token list, `requires-trace-from`, `external`,
  `dir`, `file`). Declared document-id and type values must be disjoint
  (`doc-token-collision`), and `upstream` is a flat list of document-id or type
  tokens — never a path or an object shape.
  A producer that is not reqmd-aware omits it, and requirement IDs become the
  bare keys — which only works while nothing traces to them, because a trace ref
  must be a real reqmd ID (`DOORS-17`, not `17`). Set an `id-prefix` as soon as
  your items link to each other or to the rest of the spec.

The renderer rejects a bundle it cannot render faithfully — a requirement
without a title, an undeclared attribute, a dangling link, a section with
links, a body containing a heading, a ref outside reqmd's ID grammar, a nesting
deeper than six heading levels — and reports **all** violations at once, each
addressed by item path (`brakes/Hydraulics/17`). It never silently normalizes,
reorders or drops anything.

## Validate

```sh
# without a reqmd binary on PATH:
./reqmd-import /tmp/brakes.json -o /tmp/doors-spec
./reqmd check /tmp/doors-spec
```

Expected: 3 valid requirements. The trace to `SYS-BRAKE-001` is reported as a
broken reference — correct, because that upstream requirement lives in another
document and is not in this scratch tree.
