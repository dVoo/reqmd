---
title: "Organizing your spec"
description: "How to organize repos, branches, variants, documents, links, and test levels in a reqmd spec tree."
weight: 9
---

You have two questions to answer when you set up a spec tree: **how do our repos and versions split up?** and **how do the documents inside one tree link together?** Part 1 covers the first: branches, variants, forks, submodules, and subtrees, with the everyday commands for each. Part 2 covers the second: document IDs and roles, upstream and coverage tokens, test levels, derived requirements, and horizontal links.

## Quick guide: pick your setup

| You want to… | Use | Every day |
|---|---|---|
| Evolve a spec, then reconcile | **Branch** | `git switch -c feat/…` · `reqmd baseline diff main <branch>` · merge |
| Ship several configurations from one spec | **Variant attribute** | `reqmd check --filter '…'` · `--disjoint-check variant` · CI matrix |
| Depend on a foreign spec, read-only | **Submodule** (pin) | bump the pin · `reqmd repin` · `reqmd check` |
| Depend on a foreign spec *and* edit it locally | **Subtree** (vendor) | `git subtree pull` · edit · `reqmd check` |
| Own a derived product, independent of the original | **Fork** | `git fetch upstream` · `git merge upstream/main` |
| Assemble several teams' specs into one tree | **Submodules** (or **subtrees**) | `git submodule update` · `reqmd check` |

## Branches, variants, or forks?

Two questions pick the mechanism: *same or separate repo?* and *temporary or permanent?*

<div class="divergence-matrix">
  <div class="dm-head"></div>
  <div class="dm-head">same repo</div>
  <div class="dm-head">separate repo</div>

  <div class="dm-axis">permanent</div>
  <div class="dm-card dm-variant"><span class="dm-title">Variant attribute</span><span class="dm-sub">coexist in one tree</span></div>
  <div class="dm-card dm-fork"><span class="dm-title">Fork</span><span class="dm-sub">permanent, independent</span></div>

  <div class="dm-axis">temporary</div>
  <div class="dm-card dm-branch"><span class="dm-title">Branch</span><span class="dm-sub">merge or die</span></div>
  <div class="dm-card dm-dead"><span class="dm-title">Wrong tool</span><span class="dm-sub">a branch that never merges</span></div>
</div>

- **Branch** (same repo, temporary) — change-in-progress that reconciles: it merges back or is discarded. See [Branches](#branches).
- **Variant attribute** (same repo, permanent) — coexisting configurations that ship together from one commit and share one `reqmd check`. See [Variants: one tree, many configurations](#variants-one-tree-many-configurations).
- **Fork** (separate repo, permanent) — a permanently independent repo with its own release cadence and review. See [Forks](#forks).
- **Wrong tool** (separate repo, temporary) — the empty cell. A branch that never merges and never dies is a fork or a variant, not a branch.

The decision flow:

```mermaid
flowchart TD
  Q1{"Reconcile?<br/>merge or die"}:::decision
  BR["Branch<br/>same repo · temporary"]:::branch
  Q2{"Release &amp; review<br/>independently?"}:::decision
  FK["Fork<br/>separate repo · own check"]:::fork
  VR["Variant attribute<br/>one tree · one check"]:::variant

  Q1 -->|yes| BR
  Q1 -->|no| Q2
  Q2 -->|yes| FK
  Q2 -->|no| VR

  classDef decision fill:#fffbeb,stroke:#b45309,stroke-width:1.5px,color:#18181b
  classDef branch fill:#fce8e6,stroke:#ea4335,stroke-width:2px,color:#18181b
  classDef fork fill:#f3e8fd,stroke:#9c27b0,stroke-width:2px,color:#18181b
  classDef variant fill:#fef3e8,stroke:#fbbc04,stroke-width:2px,color:#18181b
```

**Primary discriminator — the independence test.** If the two things release and review independently (separate cadence, no shared `check`), they're a fork. If they must ship together from one commit and share one review, they're variants. **The validation test** is the reqmd-native corollary: variants must pass `check` against each other in one tree ("A adds over B" must be answerable from one commit); forks are validated separately.

Submodules and subtrees aren't on this grid — they're the orthogonal *ownership/assembly* layer, covered under [Reusing another team's spec](#reusing-another-teams-spec) and [Submodules and subtrees](#submodules-and-subtrees).

## Reusing another team's spec

The first question is **intent**: do you just want to depend on it, do you need to change it, or do you want to own a fork? Each path has a different everyday flow.

```mermaid
%%{init: {'themeVariables': {'fontSize': '14px'}, 'flowchart': {'curve': 'basis', 'nodeSpacing': 40, 'rankSpacing': 70}}}%%
flowchart TD
  classDef foreign fill:#e8f0fe,stroke:#4285f4,stroke-width:2px,color:#1a1a1a
  classDef pin fill:#f1f3f4,stroke:#5f6368,stroke-width:2px,color:#1a1a1a
  classDef vendor fill:#e6f4ea,stroke:#34a853,stroke-width:2px,color:#1a1a1a
  classDef fork fill:#f3e8fd,stroke:#9c27b0,stroke-width:2px,color:#1a1a1a
  classDef intent fill:#ffffff,stroke:#9aa0a6,stroke-width:1.5px,color:#1a1a1a

  Q["<b>foreign spec</b><br/><i>you can read it, you may not write it</i>"]:::foreign

  A["<b>just depend on it</b><br/><i>read-only, never edit</i>"]:::intent
  B["<b>depend on it + edit it</b><br/><i>your changes tracked in your repo</i>"]:::intent
  C["<b>own a derived product</b><br/><i>independent release and review</i>"]:::intent

  SM["<b>submodule</b> — pin a commit<br/>trace LIB-001~2<br/><i>git submodule · reqmd repin</i>"]:::pin
  ST["<b>subtree</b> — vendor the files<br/>you own them, re-merge upstream<br/><i>git subtree add / pull</i>"]:::vendor
  FK["<b>fork</b> — own your copy<br/>merge upstream, PR back<br/><i>git fetch upstream · git merge</i>"]:::fork

  Q --> A
  Q --> B
  Q --> C
  A --> SM
  B --> ST
  C --> FK
```

Read left to right:

- **Just depend on it** → **submodule at a pin.** The foreign repo stays separate; your top-level repo records a commit SHA. Your requirements `trace:` up to it with version pins (`LIB-001~2`); `reqmd repin` updates the pins when you bump. No merge, ever — you never edit upstream. See [Submodules](#submodules).
- **Depend on it *and* edit it** → **subtree vendor.** The foreign files are copied into your tree and history, so your changes are ordinary commits in your repo (no write access to upstream needed). `git subtree pull` re-merges upstream with a real three-way merge. See [Subtrees](#subtrees).
- **Own a derived product** → **fork.** A permanently independent repo you own; you pull upstream changes with `git merge` and can contribute back by PR. See [Forks](#forks).

## Branches

**Use when** a change is in progress and will reconcile — merge or die. `reqmd baseline diff` compares two points in time of one tree, which is exactly a branch's life: before-merge vs after-merge, or release-tag vs release-tag.

**Every day:**

```sh
git switch -c feat/login-2fa
# edit requirements
reqmd check .                              # validate as you go
reqmd baseline diff main feat/login-2fa    # review the change before merging
git switch main && git merge feat/login-2fa
```

**Don't use it when** the difference is permanent:

- **Long-lived branches for variants** never merge and lose single-tree validation and review — use a `variant` attribute instead ([Variants: one tree, many configurations](#variants-one-tree-many-configurations)).
- **Long-lived branches that are really a separate product** bit-rot and can't release independently — that's a fork ([Forks](#forks)).

The one-line rule: **if your branch will never merge and never die, it isn't a branch.**

## Variants: one tree, many configurations

**Use when** coexisting configurations ship together from one commit: Base/Premium/Sport, platforms, regions, owners. You declare a `variant` array attribute in `schema.yaml` like any other custom attribute, tag each requirement, and scope every reporting command with `--filter "<expr>"` (the live preview always serves the whole tree and filters in the browser). One tree serves any number of configurations with no extra files, branches, or vocabulary.

**Every day:**

```sh
# one configuration's view (Sport-specific + common-to-all)
reqmd check . --filter '"Sport" in variant or variant == nil'
# catch a trace link between incompatible configurations
reqmd check . --disjoint-check variant
# the "what Premium adds over Base" evidence, from a single commit
reqmd baseline diff . HEAD~1 HEAD --filter 'variant == nil or "Base" in variant'
reqmd baseline diff . HEAD~1 HEAD --filter '"Premium" in variant or variant == nil'
```

In CI, run one `reqmd check --filter "${{ matrix.filter }}" --json` per configuration, plus a `--disjoint-check variant` job. Declare `x-reqmd.disjoint-check: variant` in `schema.yaml` to enforce it on every check.

A requirement with no `variant` attribute is "common to all" — the bare filter `"X" in variant` matches only requirements explicitly tagged X; add `or variant == nil` for the full configuration view.

See [Step 14 — Variant management](/quickstart/14-variant-management/) for a complete worked example.

## Forks

**Use when** you own a permanently independent product derived from another repo: separate release cadence, separate review, never validated against the original in one `check`. It never reconciles.

Two sub-types, same axis:

- **Host fork** (GitHub/GitLab "Fork" button) — the host records the parent link and gives a sync UI plus contribute-back-via-PR. Updates: "Sync fork" / `gh repo sync`.
- **Raw-git fork** (`git clone` + `git remote add upstream`) — manual relationship, works on any git host. Updates: `git fetch upstream && git merge`.

**Every day:**

```sh
git fetch upstream
git merge upstream/main                    # 3-way merge of upstream changes
reqmd baseline diff <upstream-tag> HEAD    # see how far you've diverged
```

**Fork vs depend at a pin vs vendor** — the discriminating question is whether you *modify* the foreign requirements:

| | Fork | Submodule (pin) | Subtree (vendor) |
|---|---|---|---|
| You own the requirements | yes | no | yes (the files) |
| Update from upstream means | merge upstream commits | bump the pin + `reqmd repin` | `git subtree pull` (3-way merge) |
| Conflicts on your edits | yes (merge tax) | no (you don't edit) | yes (re-merge) |
| reqmd mechanism | `baseline diff <upstream> HEAD` | `~N` pins + `repin` | vendored files diff as content |

**Fork** if you own and evolve a copy. **Submodule** if you consume at a pinned commit and don't modify it. **Subtree** if you modify it but want the changes tracked in your own repo without hosting a fork — see [Subtrees](#subtrees).

See [Step 10 — Submodule-friendly configuration](/quickstart/10-submodule-configuration/) for a worked example, and [Pin the parent downstream and keep upstream open](#pin-the-parent-downstream-and-keep-upstream-open) for how `upstream` and `requires-trace-from` work together.

## Submodules and subtrees

Two ways to assemble an owned tree from other repos, orthogonal to the divergence axes. Each team owns their own requirements repo; a top-level repo assembles them into one tree that `reqmd check` validates as a whole. The difference is *where the content lives*: a submodule keeps it in a separate repo behind a pinned reference; a subtree vendors it into your own tree and history.

### Submodules

**Use when** each team keeps its own repo and you assemble the pins — you depend on the submodules' live history without vendoring their content. This is **not a monorepo**: the content stays in the team repos; the top repo stores only a pin (gitlink) per directory. What's "mono" is the *checked-out* tree — after `git submodule update` the working tree looks like one repo, and `reqmd check` validates it as one.

A typical layout:

```
spec-assembly/
  stakeholder/        ← submodule: git@github.com:team/stakeholder-spec.git
  system/             ← submodule: git@github.com:team/system-spec.git
  software/           ← submodule: git@github.com:team/software-spec.git
  tests/              ← submodule: git@github.com:team/test-spec.git
```

**Every day:**

```sh
git clone --recurse-submodules <top-repo>
reqmd check .                       # the assembled tree validates as a whole
# when a team releases a new spec version:
git -C library fetch && git -C library checkout v1.3
reqmd repin .                       # update LIB-001~2 → ~3 (dry-run; --yes to apply)
reqmd check .
git commit -am "bump library to v1.3"
```

The baseline *is* the submodule pins: `reqmd baseline diff v1.0 v2.0` reads the pins at each tag and reports what changed across all submodules, plus which pins were updated. Submodules compose with all three divergence axes — a branch lives inside a team's submodule, variant attributes live inside its requirements, and a fork can be assembled as a submodule or kept as a separate repo.

### Subtrees

**Use when** you reuse a foreign spec but need to change it, and your changes must be tracked in *your* repo (no write access to upstream). `git subtree` vendors the files into your tree and history — a plain `git clone` gets everything, no `--recurse-submodules`, no `.gitmodules`, no live pointer.

**Every day:**

```sh
git subtree add --prefix=library https://github.com/org/spec-library.git main   # vendor it in
git subtree pull --prefix=library https://github.com/org/spec-library.git main  # 3-way merge upstream
git subtree push --prefix=library https://github.com/org/spec-library.git main  # contribute back
# edit library/ requirements as your own
reqmd check .
```

Because the upstream history is preserved (don't use `--squash`), `git subtree pull` performs a real three-way merge: your local edits survive upstream restructuring, instead of conflicting like a raw diff would. A vendored subtree is just another reqmd document directory with its own `schema.yaml`, so `trace:` refs resolve normally. The one difference from a submodule: `reqmd baseline diff` reports *submodule pin* changes, but a subtree has no gitlink — its changes surface as ordinary content diffs.

| | Submodule | Subtree |
|---|---|---|
| Content lives | separate repo, parent pins a SHA | copied into your tree + history |
| `git clone` | needs `--recurse-submodules` | plain clone, fully self-contained |
| Sync upstream | bump the pin + `reqmd repin` | `git subtree pull` (3-way merge) |
| Edit upstream content locally | not intended | yes — edits live in your history |
| reqmd diff surface | `baseline diff` reports pin changes | vendored files diff as normal content |

## How they fit together

The patterns above combine:

- **Branches** are for work in progress: you develop on a branch and merge it back.
- **Variants** live inside the merged tree as attributes for coexisting configurations.
- **Forks** are separate repos; each fork has its own branches and variants.
- **Submodules and subtrees** assemble owned or foreign repos into one validated tree.

A typical mature setup: each team owns its spec repo, a top-level repo assembles them (submodules for the repos you depend on, subtrees for foreign specs you edit), every tree carries `variant` attributes for its configurations, changes arrive on short-lived branches, and genuinely independent products live in forks.

## Part 2: Documents, links, and test levels

### Give each document a unique ID and a shared role

Every document's `schema.yaml` can declare two tokens:

- `type` — the role the document plays, such as `system-requirements` or `test-specs`. A `type` token used in `upstream` or `requires-trace-from` matches **every** document with that role.
- `document-id` — the document's own name, such as `system-brake`. It matches only that document. reqmd uses only the `document-id` you declare and never derives one from the directory name.

Keep the two namespaces separate across the loaded tree: a `document-id` that equals a declared `type` is an error (`doc-token-collision`):

```text
document-id "system-requirements" collides with document type "system-requirements" (document-id and type namespaces must be disjoint)
```

```yaml
# system/schema.yaml
x-reqmd:
  type: system-requirements     # shared role
  document-id: system-brake     # unique identity for this document
```

### Pin the parent downstream and keep upstream open

When several teams maintain their own documents, let each child point at the exact parent document it implements, and let the parent stay open to any child of the right role.

- In the **downstream** document, put the parent's exact `document-id` in `upstream`:
  ```yaml
  # software/schema.yaml
  x-reqmd:
    type: software-requirements
    document-id: software-brake
    upstream: [system-brake]          # only this system document is allowed
    requires-trace-from: [test-specs]
  ```
- In the **upstream** document, use a `type` token in `requires-trace-from`:
  ```yaml
  # system/schema.yaml
  x-reqmd:
    type: system-requirements
    document-id: system-brake
    upstream: [stakeholder-needs]
    requires-trace-from: [software-requirements]  # any software-requirements document may cover this
  ```

The two keys do different jobs:

- `upstream` says which documents this document's cross-document traces may target. Leave it out or set it to `[]` for a top-level document: cross-document traces are then rejected (`undeclared-upstream`), while traces inside the same document are still allowed.
- `requires-trace-from` says which downstream documents are expected to trace back to this one.

Two rules to remember:

- **Multiple tokens in one `requires-trace-from` list must all be covered** (AND). Use this when two documents are both required:
  ```yaml
  x-reqmd:
    requires-trace-from: [system-brake, safety-analysis]  # both must cover
  ```
- **Documents that share a `type` count as alternatives** (OR). An approved trace from any one of them satisfies that `type` token. Use a `document-id` when one specific document is mandatory, and a `type` when any document in that role will do.

A token that matches no declared `document-id` or `type` is a warning (`unknown-upstream` or `unknown-coverage-source`) with a did-you-mean suggestion. It never hides an `undeclared-upstream` error.

### Put each test level in its own document

Follow the test levels of your process (for example ASPICE 4.0 or ISO/IEC/IEEE 29119-2): each level verifies the requirements one step above it on the V, and lives in its own test specification document with a clear `type`.

| Test level | Verifies | Typical `type` |
|---|---|---|
| Unit / component test | Software requirements | `unit-test-specs` |
| Integration / interface test | System requirements and interfaces | `integration-test-specs` |
| Qualification / system test | Stakeholder needs and system-level goals | `qualification-test-specs` |

```yaml
# tests/unit/schema.yaml
x-reqmd:
  type: unit-test-specs
  document-id: tests-unit
  upstream: [software-brake, software-cluster]
  requires-trace-from: []
```

````markdown
## TC-UNIT-001: Brake pressure calculation
```reqmd
status: approved
verify: Test
test-type: unit
trace: [software-brake/SW-014]
```
````

Keep different test levels in separate documents: each level traces to its own upstream targets, sets `requires-trace-from: []` at the bottom of the V, and has its own verification measures and results.

### Explain requirements with no parent

A requirement sometimes has no upper-level parent: it comes from a safety analysis, an architecture decision, or a platform constraint. Do not leave it unexplained — either point to where it came from, or suppress the untraced warning and say why. Pick one of the two patterns:

1. **Name the originating document in `upstream` and trace to it.**
   ```yaml
   # system/schema.yaml
   x-reqmd:
     type: system-requirements
     document-id: system
     upstream: [stakeholder-needs, safety-analysis]
   ```
   ```yaml
   # features.md
   trace: [safety-analysis/AN-007]
   ```
2. **Suppress `untraced` and write a rationale** when no originating requirement exists:
   ````markdown
   ## SYS-042: Diagnostic heartbeat
   ```reqmd
   status: approved
   reqmd-suppress: [untraced]
   ```
   The system shall emit a diagnostic heartbeat every 500 ms.

   *Rationale:* Derived from the platform diagnostic specification (EXT-DIAG-3),
   which is not modelled as a reqmd document. Reviewed in CCB 2026-05-04.*
   ````

`reqmd-suppress: [untraced]` only silences the generic missing-coverage warning for a requirement with no inbound trace. Use it sparingly, and always add a `*Rationale:*` paragraph so a reviewer can see where the requirement came from.

### Keep vertical traces separate from horizontal links

Use `trace` for **vertical** V-model fulfillment. This is the graph that `upstream`, `requires-trace-from` coverage, cycle checks, version pins, and verdict rollup all check.

Use a JSON Schema property with `format: item-ref` for **horizontal** relationships such as `depends-on`, `superseded-by`, or a link to a peer interface. They use the same reference syntax as `trace` but are not trace edges:

```yaml
# schema.yaml properties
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
# requirement block
depends-on: [system/REQ-004~2]
superseded-by: legacy/OLD-007
```

Item-ref values accept `ID`, `document-id/ID`, `ID~N`, or `document-id/ID~N`, in a scalar, an array, or a nested object field. They are checked only for:

- `broken-ref` (ERROR, naming the field) when the target does not resolve;
- `version-pin` (WARNING, naming the field) when a `~N` pin is outdated or predated.

They are not included in `undeclared-upstream`, `requires-trace-from` coverage, `circular`, `--disjoint-check`, the HTML document chain, or verdict rollup. `reqmd repin` updates top-level scalar and array item-ref pins; nested-object pins are not rewritten yet. In HTML, each value is a clickable forward link with its pin/stale/broken state, the target card lists reverse references grouped by field (`Referenced by (depends-on): ...`), and the values can still be searched.
