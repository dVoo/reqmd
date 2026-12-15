---
title: "Step 13 — Custom templates"
description: "Define your own requirement schema with a custom reqmd init preset."
weight: 13
---

Define your own requirement schema with a custom `reqmd init` preset.

## What's in this folder

```
13-custom-templates/
  preset/                   # the custom preset directory
    schema.yaml.tmpl        # Go template for schema.yaml
    example.md.tmpl         # Go template for the example .md file
```

This preset defines a **custom requirements template** with:

- `safety-level` (required) — QM, ASIL-A, ASIL-B, ASIL-C, ASIL-D
- `verification-method` (required) — test, review, analysis, inspection, demonstration
- `owner` (optional) — responsible team

## Scaffold from the custom preset

```sh
reqmd init my-safety/ --preset 13-custom-templates/preset/ --id-prefix SC
```

This produces:

```
my-safety/
  schema.yaml        # rendered from schema.yaml.tmpl
  requirements.md   # rendered from example.md.tmpl
```

## Validate the scaffolded output

```sh
reqmd check my-safety/
```

Expected: two requirements (`SC-001`, `SC-002`) pass validation.

## Template variables

Both `.tmpl` files are Go `text/template` files; these variables are available:

| Variable | Source | Example |
|----------|--------|---------|
| `{{ .ID }}` | the target directory's basename | `my-safety` |
| `{{ .Title }}` | `<dir> Requirements` (`<dir> Verification Results` for the `results` preset) | `my-safety Requirements` |
| `{{ .Type }}` | the preset's document type: `requirements`, or `verify-results` for the `results` preset | `requirements` |
| `{{ .DocumentID }}` | an explicit document-id derived from the directory name and distinct from the type | `my-safety` |
| `{{ .IDPrefix }}` | `--id-prefix` flag (`VR` by default for the `results` preset) | `SC` |

The preset owns the document identity — id, title, type and distinct document-id — so `reqmd init`
takes only `--preset`, `--id-prefix` and `--force`.

## Horizontal links: `depends-on` and `superseded-by`

Add horizontal relationships to a custom preset's schema as ordinary JSON Schema properties marked `format: item-ref`. They use the same reference grammar as `trace` (`ID`, `document-id/ID`, `~N` pin) but are not trace edges — they are excluded from upstream enforcement, coverage, cycles, `--disjoint-check`, vertical HTML document chains and verdict rollup:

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

In a requirement block:

```yaml
depends-on: [system/REQ-004~2]   # horizontal dependency, pins at v2
superseded-by: legacy/OLD-007    # horizontal replacement link
```

An unresolved value is ERROR `broken-ref` naming the field; an outdated or predated pin is WARNING `version-pin` naming the field. `reqmd repin` rewrites top-level scalar and array item-ref pins (nested-object repin is deferred). In HTML, each value renders as a clickable forward link carrying its pin/stale/broken state, and the target card shows reverse backlinks grouped by field (`Referenced by (depends-on): ...`).

## Create your own preset

1. Create a directory with `schema.yaml.tmpl` + `example.md.tmpl`
   (or plain `schema.yaml` + any `.md` file — no template syntax needed)
2. Use `{{ .ID }}`, `{{ .Title }}`, `{{ .Type }}`, `{{ .DocumentID }}`, `{{ .IDPrefix }}` variables
3. Scaffold with `reqmd init <dir> --preset <your-preset-dir>/ --id-prefix <PREFIX>` (the templates interpolate `{{ .IDPrefix }}` into requirement IDs and traces; unlike the built-in presets, a custom preset has no default prefix, so pass `--id-prefix`)

## Where to look things up

- `reqmd init` presets and flags: [`reqmd init` in the cheat sheet](/cheat-sheet/#reqmd-init--scaffold-a-new-project)
- Writing your own `schema.yaml`: [the `schema.yaml` file in the cheat sheet](/cheat-sheet/#the-schemayaml-file)

## What's next

You can scaffold custom document types. Finally, scope one spec tree into many configurations — go to [Step 14](/quickstart/14-variant-management/).
