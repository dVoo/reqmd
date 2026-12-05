# Package: model

<!-- reqmd: generated -->

## internal/model/builtin.go
### CODE-model-AttrDisposition-acdff3a: AttrDisposition
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: const
trace: []
```

Built-in attribute keys used in requirement reqmd blocks. They are
injected into every schema by internal/schema.Compile and accessed by
graph checks and HTML export.

### CODE-model-AttrDispositionReason-f8355ee: AttrDispositionReason
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: const
trace: []
```

Built-in attribute keys used in requirement reqmd blocks. They are
injected into every schema by internal/schema.Compile and accessed by
graph checks and HTML export.

### CODE-model-AttrRequiresTraceFrom-261c85c: AttrRequiresTraceFrom
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: const
trace: []
```

Built-in attribute keys used in requirement reqmd blocks. They are
injected into every schema by internal/schema.Compile and accessed by
graph checks and HTML export.

### CODE-model-AttrStatus-0033655: AttrStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: const
trace: []
```

Built-in attribute keys used in requirement reqmd blocks. They are
injected into every schema by internal/schema.Compile and accessed by
graph checks and HTML export.

### CODE-model-AttrTrace-e4c0e28: AttrTrace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: const
trace: []
```

Built-in attribute keys used in requirement reqmd blocks. They are
injected into every schema by internal/schema.Compile and accessed by
graph checks and HTML export.

### CODE-model-AttrVerify-394826e: AttrVerify
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: const
trace: []
```

Built-in attribute keys used in requirement reqmd blocks. They are
injected into every schema by internal/schema.Compile and accessed by
graph checks and HTML export.

### CODE-model-AttrVersion-253d1dd: AttrVersion
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 11
x-reqmd.symbol-kind: const
trace: []
```

Built-in attribute keys used in requirement reqmd blocks. They are
injected into every schema by internal/schema.Compile and accessed by
graph checks and HTML export.

### CODE-model-AttrSuppress-ffc80dc: AttrSuppress
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 24
x-reqmd.symbol-kind: const
trace: []
```

AttrSuppress is the reqmd-block key that lists the finding codes a
requirement suppresses. It is tool metadata, not an attribute: ApplyAttrs
moves it into Node.Suppressions so schema validation never sees it.

### CODE-model-AttrID-182e8ae: AttrID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 28
x-reqmd.symbol-kind: const
trace: []
```

AttrID and AttrTitle are the filter-visible variables that live on the node
itself rather than in its reqmd attribute block.

### CODE-model-AttrTitle-24ed673: AttrTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 28
x-reqmd.symbol-kind: const
trace: []
```

AttrID and AttrTitle are the filter-visible variables that live on the node
itself rather than in its reqmd attribute block.

### CODE-model-AttrResultEvidence-cca1fcb: AttrResultEvidence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: const
trace: []
```

Tool-owned attribute keys used on synthesized verification-result
pseudo-requirements (internal/verify). They are namespaced under
x-reqmd.* — the same convention as reqmd-code's provenance attributes —
so they can never collide with authored schema attributes.

### CODE-model-AttrResultOutcome-5a2e39e: AttrResultOutcome
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: const
trace: []
```

Tool-owned attribute keys used on synthesized verification-result
pseudo-requirements (internal/verify). They are namespaced under
x-reqmd.* — the same convention as reqmd-code's provenance attributes —
so they can never collide with authored schema attributes.

### CODE-model-AttrResultVerifiedAt-30b0e27: AttrResultVerifiedAt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: const
trace: []
```

Tool-owned attribute keys used on synthesized verification-result
pseudo-requirements (internal/verify). They are namespaced under
x-reqmd.* — the same convention as reqmd-code's provenance attributes —
so they can never collide with authored schema attributes.

### CODE-model-AttrResultVerifier-5a573d0: AttrResultVerifier
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: const
trace: []
```

Tool-owned attribute keys used on synthesized verification-result
pseudo-requirements (internal/verify). They are namespaced under
x-reqmd.* — the same convention as reqmd-code's provenance attributes —
so they can never collide with authored schema attributes.

### CODE-model-StripPin-f9a274d: StripPin
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - UP-001
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: function
trace: []
```

StripPin removes a trailing `~N` version pin from a requirement ref.
Returns the bare ref, the pin value, and true if a numeric pin was
present. A `~` followed by a non-numeric suffix is NOT treated as a
pin (e.g. "UP-001~abc" returns ("UP-001~abc", 0, false)) — this
matches the graph layer's parsing and prevents mis-stripping refs
that contain `~` for other reasons.

This is the single source of truth for `~N` stripping across the
codebase: graph (Pass 2 pin extraction), repin (newRefFrom, stripPin
for display), and verify (MergeLatest key normalization).

### CODE-model-StatusApproved-be78e3d: StatusApproved
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: const
trace: []
```

Built-in status enum values. The default (when no status attr is
declared) is StatusApproved — see StatusDefault.

### CODE-model-StatusDraft-a123da1: StatusDraft
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: const
trace: []
```

Built-in status enum values. The default (when no status attr is
declared) is StatusApproved — see StatusDefault.

### CODE-model-StatusDefault-2219a8f: StatusDefault
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: const
trace: []
```

StatusDefault is the implicit status when none is declared on a
requirement. The built-in `status` attribute is enum [draft, approved];
`approved` is the coverage-providing value.

## internal/model/builtin\_test.go
### CODE-model-TestStripPin-4488901: TestStripPin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/builtin_test.go
x-reqmd.source-line: 5
x-reqmd.symbol-kind: function
trace:
  - CODE-model-StripPin-f9a274d
```

## internal/model/disjoint.go
### CODE-model-CollectDisjointAttrs-84f7a06: CollectDisjointAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/disjoint.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: function
trace: []
```

CollectDisjointAttrs merges the --disjoint-check flags with every document's
x-reqmd.disjoint-check declaration into a sorted, deduplicated slice. Nil when
nothing is configured.

It is the one copy of the rule, shared by the streamed check, the resident
workspace and the exports: the facts and the graph must be given the same set,
because the facts carry the projected values, not the attribute maps they came
from.

## internal/model/disjoint\_test.go
### CODE-model-TestCollectDisjointAttrs-3978122: TestCollectDisjointAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/disjoint_test.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: function
trace:
  - CODE-model-CollectDisjointAttrs-84f7a06
```

TestCollectDisjointAttrs pins the merge rule the facts, the graph and the
exports all share: flags and x-reqmd declarations are unioned, empty names
dropped, duplicates collapsed and the result sorted, with nothing configured
yielding nil.

## internal/model/facts.go
### CODE-model-DocFileMeta-2a2317d: DocFileMeta
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: type
trace: []
```

This file defines the fact form of a document: the flat, path-independent
record of everything the graph, the checks and the report read, with the
parsed content tree and every attribute map released. It is what a streamed
Pass 1 produces (internal/parser.StreamFacts) and what the graph is built
from (internal/graph.NewFromFacts), so validation never has to keep a whole
tree alive.
DocFileMeta is the per-file document metadata: path-independent, so a file
rename keeps its facts valid. Only the h1 title is retained — YAML
frontmatter is not read by any consumer of facts.

### CODE-model-FactFinding-7d836a7: FactFinding
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts.go
x-reqmd.source-line: 22
x-reqmd.symbol-kind: type
trace: []
```

FactFinding is a Pass-1 finding that belongs to one requirement rather than
to the graph: a schema validation failure. Suppression is a reqmd-block
attribute, so no other Pass-1 finding exists.

### CODE-model-FileFacts-f37f87d: FileFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: type
trace: []
```

FileFacts is one file's streamed Pass-1 output. It holds no attribute maps
and no prose.

### CODE-model-TraceRefFact-7a738c4: TraceRefFact
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts.go
x-reqmd.source-line: 38
x-reqmd.symbol-kind: type
trace: []
```

TraceRefFact is one `trace` entry of a requirement, split into the parts the
graph resolves and the checks read.

### CODE-model-ReqFact-df88fe6: ReqFact
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: type
trace: []
```

ReqFact is everything the graph and the report need from one requirement:
the attribute values the checks read, no map and no prose.

### CODE-model-DocFacts-3d06a65: DocFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts.go
x-reqmd.source-line: 92
x-reqmd.symbol-kind: type
trace: []
```

DocFacts is one document directory's fact form: the document-level
declarations the graph projects onto its nodes, plus its files' facts in
document order.

### CODE-model-FactOptions-0a8add0: FactOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts.go
x-reqmd.source-line: 107
x-reqmd.symbol-kind: type
trace: []
```

FactOptions tunes the per-requirement projection.

### CODE-model-FactFromNode-3138116: FactFromNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts.go
x-reqmd.source-line: 124
x-reqmd.symbol-kind: function
trace: []
```

FactFromNode projects one parsed requirement onto its fact form. The
document's x-reqmd block supplies the declarations that are inherited per
requirement (external, mandatory disposition).

### CODE-model-DisjointValues-4aac3d6: DisjointValues
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts.go
x-reqmd.source-line: 187
x-reqmd.symbol-kind: function
trace: []
```

DisjointValues projects the values of the named array attributes of a
requirement. Absent attributes are not stored: an absent value means
"applies to all" and is exempt from the disjoint-attribute check. This is the
projection graph.disjointValues performs from the parsed model; facts have to
project it themselves because the attribute map is gone by then.

### CODE-model-DocFactsFromDocument-f3ba5a4: DocFactsFromDocument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts.go
x-reqmd.source-line: 203
x-reqmd.symbol-kind: function
trace: []
```

DocFactsFromDocument projects a parsed document onto its fact form. It is how
a document that was never parsed from disk joins a fact set — the synthesized
verification-results document joining the check pipeline.

## internal/model/facts\_test.go
### CODE-model-factNode-b50ea4a: factNode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts_test.go
x-reqmd.source-line: 9
x-reqmd.symbol-kind: function
trace: []
```

factNode is a requirement carrying every attribute the fact projection reads.

### CODE-model-TestFactFromNode\_ProjectsChecksFields-4d51c69: TestFactFromNode\_ProjectsChecksFields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts_test.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: function
trace:
  - CODE-model-FactFromNode-3138116
```

TestFactFromNode_ProjectsChecksFields pins the projection the graph reads: a
fact carries the attribute values the checks need, with the version pin split
off the trace ref and no attribute map left behind.

### CODE-model-TestFactFromNode\_RequiresTraceFromPresence-51964a5: TestFactFromNode\_RequiresTraceFromPresence
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts_test.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: function
trace:
  - CODE-model-FactFromNode-3138116
```

TestFactFromNode_RequiresTraceFromPresence pins the three-way
requires-trace-from state the coverage check distinguishes: absent (inherit
the document default), explicitly empty (the opt-out) and declared.

### CODE-model-TestFactFromNode\_OptOutProjection-fc3cda5: TestFactFromNode\_OptOutProjection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts_test.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: function
trace:
  - CODE-model-FactFromNode-3138116
```

TestFactFromNode_OptOutProjection pins what a facts-only caller keeps: no
titles, no source refs, no disjoint values unless asked for.

### CODE-model-TestDocFactsFromDocument\_FlattensRequirements-8627c46: TestDocFactsFromDocument\_FlattensRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/facts_test.go
x-reqmd.source-line: 132
x-reqmd.symbol-kind: function
trace:
  - CODE-model-DocFactsFromDocument-f3ba5a4
```

TestDocFactsFromDocument_FlattensRequirements pins the projection of a
synthesized document (the verification-results pseudo-document) onto facts:
one file, its requirements in document order.

## internal/model/format.go
### CODE-model-FormatScalar-41a318f: FormatScalar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/format.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: function
trace: []
```

FormatScalar converts a primitive scalar value to its string
representation. It handles the types that YAML decoding produces for
attribute values: string, bool, int, int64, uint, uint64, float64. Non-scalar types
(slices, maps) return "" — callers should handle those with
encoding/json or a domain-specific renderer.

This is the shared scalar formatter used by the exporter and reporter
packages to avoid duplicating the same type switch in four places.

### CODE-model-AttrString-ac410c6: AttrString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/format.go
x-reqmd.source-line: 46
x-reqmd.symbol-kind: function
trace: []
```

Attribute accessors. Attr values come from the YAML reqmd block and are
typed by the parser (string, bool, int, []any of those). These helpers
are the single place that type-switches on them; every consumer (graph
checks, exporters, reporters) reads attrs through them instead of
reimplementing the same switch.
AttrString returns the string value of attrs[key], or "" when the key
is absent or holds a non-string value.

### CODE-model-AttrStrings-b28638f: AttrStrings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/format.go
x-reqmd.source-line: 55
x-reqmd.symbol-kind: function
trace: []
```

AttrStrings reads an array attr as []string. Returns nil when the key is
absent (so callers can tell "not set" from "explicitly empty") and
[]string{} when the key is present but the array is empty. Non-string
items are dropped.

### CODE-model-AttrList-6a7d22b: AttrList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/format.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: function
trace: []
```

AttrList returns an array attr in its native []any form, converting a
[]string. Returns nil when the key is absent or not an array.

### CODE-model-AttrInt-1b173ec: AttrInt
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/format.go
x-reqmd.source-line: 98
x-reqmd.symbol-kind: function
trace: []
```

AttrInt reads an integer attr, handling the types that appear in
practice: int and int64 (YAML decode) and float64 (JSON round-trip).
Returns 0 when the key is absent or undecodable.

### CODE-model-FormatAttr-04da9dc: FormatAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/format.go
x-reqmd.source-line: 113
x-reqmd.symbol-kind: function
trace: []
```

FormatAttr renders an attribute value for display: scalars through
FormatScalar, slices and maps as compact JSON. Unknown types render as
"" so a table cell never shows Go syntax.

### CODE-model-JSONSafe-c8f490f: JSONSafe
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/format.go
x-reqmd.source-line: 131
x-reqmd.symbol-kind: function
trace: []
```

JSONSafe returns v with every non-finite float64 replaced by its string
spelling ("NaN", "+Inf", "-Inf"). JSON cannot carry those values, so one
attribute holding .nan would otherwise fail a whole export or diff report.

## internal/model/format\_test.go
### CODE-model-TestFormatScalarAndAttr\_Uint64-a965422: TestFormatScalarAndAttr\_Uint64
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/format_test.go
x-reqmd.source-line: 9
x-reqmd.symbol-kind: function
trace:
  - CODE-model-FormatScalar-41a318f
```

TestFormatScalarAndAttr_Uint64: an attribute that YAML decodes as an unsigned
integer (a value above math.MaxInt64 for a number, or any uint) used to render
as the empty string in CSV, the `ls` table and the HTML card — a silently
blanked value, while `export json` printed the number.

## internal/model/node.go
### CODE-model-Kind-382a382: Kind
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 13
x-reqmd.symbol-kind: type
trace: []
```

Kind discriminates the node types in a document's content tree.

#### CODE-model-String-0301365: String
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 29
x-reqmd.symbol-kind: method
trace: []
```

String returns the lowercase display name used in text and JSON output.

### CODE-model-KindRequirement-ace5645: KindRequirement
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: const
trace: []
```

### CODE-model-KindSection-031c53d: KindSection
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: const
trace: []
```

### CODE-model-Node-aaeb5ec: Node
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: type
trace: []
```

Node is a single content node in a parsed Markdown document. Every
heading becomes a node; a node is a requirement iff it has an adjacent
reqmd block. Prose and other blocks attach to the nearest open heading's
Body. Nodes form a tree via Children, preserving document order.

### CODE-model-ApplyAttrs-930561c: ApplyAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 63
x-reqmd.symbol-kind: function
trace: []
```

ApplyAttrs installs a requirement's decoded reqmd block: the map becomes
n.Attrs and the tool-owned suppression list moves out of it into
n.Suppressions, so schema validation never sees it. Both parse paths (the
goldmark block parser and the byte scanner) call this, so they cannot
disagree about which keys are attributes.

### CODE-model-XReqmd-25ba149: XReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: type
trace: []
```

XReqmd holds reqmd-specific directory metadata from schema.yaml.
All fields map directly to the x-reqmd extension block.

### CODE-model-TraceUpstream-c4a21d4: TraceUpstream
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: type
trace: []
```

TraceUpstream declares the upstream source directories.

### CODE-model-CollectSectionPaths-2a19657: CollectSectionPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: function
trace: []
```

CollectSectionPaths returns, for every requirement in the tree, the titles of
its ancestor sections joined by " / " (empty when it has none). It is the one
implementation of "where does this requirement sit in the document?" shared by
the NDJSON export (the section_path column) and the baseline diff (a parent
delta), so the two can never disagree.

### CODE-model-sectionPathSeparator-8ff6927: sectionPathSeparator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 127
x-reqmd.symbol-kind: const
trace: []
```

sectionPathSeparator joins ancestor section titles in a section path.

### CODE-model-Document-57ebc69: Document
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 140
x-reqmd.symbol-kind: type
trace: []
```

Document groups all content sharing a single schema.yaml. Nodes holds
the ordered content tree; every heading in every .md file is a node
except the first file's level-1 document title (see parser). Title is the
first file's h1 heading, when present, and SchemaTitle is the compiled
schema's `$id`/`title` spelling used when the file carries no h1.

Synthetic marks documents that do not originate from authored Markdown
on disk — currently the pseudo-document of verification results
synthesized by internal/verify, later also synthesized test cases. Nodes
of a synthetic document carry no schema, no ID prefix, and no source file
that tooling may rewrite (e.g. repin must skip them).

#### CODE-model-Requirements-83ad233: Requirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 154
x-reqmd.symbol-kind: method
trace: []
```

Requirements returns all requirement-kind nodes in document order
(depth-first). The returned pointers reference the tree itself, so
in-place mutation updates the document.

### CODE-model-CollectRequirements-a8770c2: CollectRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 160
x-reqmd.symbol-kind: function
trace: []
```

CollectRequirements walks a node tree depth-first and returns all
requirement-kind nodes in document order.

### CODE-model-DocBoundary-2387104: DocBoundary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 181
x-reqmd.symbol-kind: type
trace: []
```

DocBoundary describes a document directory's position in the V-model chain.
IsRoot is true when the document has no upstream sources (or is declared
external). IsLeaf is true when no other document references it as an
upstream source.

### CODE-model-ResolveUpstreamSource-63b27f4: ResolveUpstreamSource
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 191
x-reqmd.symbol-kind: function
trace: []
```

ResolveUpstreamSource resolves one `x-reqmd.upstream.sources` entry declared
by the document in docDir to the directory path it names. Relative sources
are resolved against docDir ("../00-aspice/"); absolute sources name a
directory directly. The result is cleaned so it compares equal to
Document.Path.

### CODE-model-ComputeDocBoundaries-cd2c8c3: ComputeDocBoundaries
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node.go
x-reqmd.source-line: 206
x-reqmd.symbol-kind: function
trace: []
```

ComputeDocBoundaries returns the boundary for each document directory path.
A document is a root boundary when it has no upstream sources, or is
declared external. A document is a leaf boundary when it is not referenced
as an upstream source by any other document.

This is the single implementation of boundary inference: the Pass 2 trace
checks and the HTML export both read it, so they can never disagree. Keys
are cleaned directory paths, matching Document.Path.

## internal/model/node\_test.go
### CODE-model-TestNodeAllFields-4f66d3a: TestNodeAllFields
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node_test.go
x-reqmd.source-line: 5
x-reqmd.symbol-kind: function
trace:
  - CODE-model-Node-aaeb5ec
```

### CODE-model-TestNodeEdgeCases-7f138f6: TestNodeEdgeCases
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node_test.go
x-reqmd.source-line: 45
x-reqmd.symbol-kind: function
trace:
  - CODE-model-Node-aaeb5ec
```

### CODE-model-TestKindString-4623907: TestKindString
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node_test.go
x-reqmd.source-line: 67
x-reqmd.symbol-kind: function
trace:
  - CODE-model-Kind-382a382
```

### CODE-model-TestCollectRequirements-e08b61e: TestCollectRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node_test.go
x-reqmd.source-line: 82
x-reqmd.symbol-kind: function
trace:
  - CODE-model-CollectRequirements-a8770c2
```

### CODE-model-TestDocumentRequirements-0d84ca1: TestDocumentRequirements
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node_test.go
x-reqmd.source-line: 102
x-reqmd.symbol-kind: function
trace:
  - CODE-model-Document-57ebc69
```

### CODE-model-TestDocumentZeroNodes-71758c0: TestDocumentZeroNodes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/model/node_test.go
x-reqmd.source-line: 128
x-reqmd.symbol-kind: function
trace:
  - CODE-model-Document-57ebc69
```

## reqmd-code/internal/model/short\_hash.go
### CODE-model-ShortHash-5aa3366: ShortHash
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/model/short_hash.go
x-reqmd.source-line: 24
x-reqmd.symbol-kind: function
trace: []
```

ShortHash produces a stable 7-hex-char FNV-1a-64 hash over (pkg, name),
masked to 28 bits. It exists as a single shared utility so the cobra
`extract` command and any future entry point produce byte-identical
IDs for the same source. Two callers previously duplicated this
function; keeping it here removes the maintenance hazard.

The FNV-1a-64 offset basis and prime are the standard constants
(0xcbf29ce484222325 and 0x100000001b3, respectively). The 28-bit
mask is "7 hex chars" — long enough to make accidental collisions
negligible for any realistic source tree, short enough to keep IDs
readable in generated .md files.

A single XOR of the ':' separator is mixed in between the pkg and
name halves: adding the separator as a normal hashed byte would
self-cancel under XOR, so the explicit XOR is what disambiguates
("x:y") from ("x::y") and similar.

### CODE-model-RefSegment-85f15ee: RefSegment
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/model/short_hash.go
x-reqmd.source-line: 48
x-reqmd.symbol-kind: function
trace: []
```

RefSegment rewrites a symbol name into the readable segment of a generated
reqmd ID. reqmd's trace-ref grammar allows only ASCII there
([A-Za-z0-9_]+), so a symbol named `función` — a legal identifier in Python,
Rust and C — would otherwise produce an ID no ref could match, and
reqmd-import would reject the whole bundle.

ASCII word characters survive unchanged, so every existing ID stays
byte-identical; every other rune becomes '_'. That substitution is lossy on
purpose and carries no uniqueness duty: an ID always ends in ShortHash over
the raw name, which still separates `función` from `funcion`.

## reqmd-code/internal/model/symbol.go
### CODE-model-SymbolKind-9dece46: SymbolKind
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/model/symbol.go
x-reqmd.source-line: 8
x-reqmd.symbol-kind: type
trace: []
```

SymbolKind enumerates the top-level declarations a language plugin can
extract. Each language plugin maps its AST node kinds to one of these
values; the writer treats them uniformly.

### CODE-model-SymbolConst-0d7f4e7: SymbolConst
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/model/symbol.go
x-reqmd.source-line: 10
x-reqmd.symbol-kind: const
trace: []
```

### CODE-model-SymbolFunction-45ca65c: SymbolFunction
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/model/symbol.go
x-reqmd.source-line: 10
x-reqmd.symbol-kind: const
trace: []
```

### CODE-model-SymbolMethod-866e67d: SymbolMethod
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/model/symbol.go
x-reqmd.source-line: 10
x-reqmd.symbol-kind: const
trace: []
```

### CODE-model-SymbolType-a1c089c: SymbolType
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/model/symbol.go
x-reqmd.source-line: 10
x-reqmd.symbol-kind: const
trace: []
```

### CODE-model-SymbolVar-0a710d5: SymbolVar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/model/symbol.go
x-reqmd.source-line: 10
x-reqmd.symbol-kind: const
trace: []
```

### CODE-model-Symbol-ef16294: Symbol
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/model/symbol.go
x-reqmd.source-line: 32
x-reqmd.symbol-kind: type
trace: []
```

Symbol describes one top-level declaration extracted from a source file.
It is produced by language plugins and consumed by the extractor's
normalizer/tracer, which turn it into a GeneratedReq for the writer.

Coordinates are 1-based for human readability (matching what editors show).

### CODE-model-StripReceiverName-9a492f8: StripReceiverName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: reqmd-code/internal/model/symbol.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace: []
```

StripReceiverName normalizes a receiver string to its parent type name:
strips an optional leading '*' (pointer receiver) and any surrounding
brackets the AST may emit. Used to look up a method's parent type in
the per-package ID map. Uses TrimPrefix/TrimSuffix, not TrimLeft with a
cutset, so interior characters are not stripped.

