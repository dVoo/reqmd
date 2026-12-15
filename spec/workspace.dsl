workspace "ReqMD" "Specification authoring, validation, export, source-code and ALM requirement import" {

    model {

        // People
        author    = person "Requirement Author"  "Engineers writing specs in Markdown"
        viewer    = person "Viewer / Consumer"   "Engineers viewing and evaluating specs"
        reviewer  = person "Reviewer / Supplier" "Stakeholders and tier-1 suppliers reviewing specs"
        developer = person "Developer"           "Runs the extraction tool locally or in CI to generate traceability links"

        // ReqMD software system
        reqmd = softwareSystem "ReqMD Toolchain" "Text-first authoring, validation, export" {

            specRepo = container "Specification Repository" "Git repo holding *.md and schema.yaml" "Git / plain text" "Repository" {
                mdFiles    = component "*.md Spec Files"   "Requirement prose + reqmd blocks + YAML frontmatter per subsystem" "Markdown"
                schemaFile = component "schema.yaml"   "JSON Schema 2020-12 in YAML + x-reqmd upstream" "YAML"
            }

            reqmdCli = container "reqmd CLI" "Go binary: check (with --strict and --ignore), watch (resident re-check), ls, stats, export (CSV/HTML/NDJSON), serve (incremental live-reload, with opt-in semantic search through --semantic, --semantic-model and --semantic-max-reqs), baseline diff, repin (version-pin updates), init, skill install (the embedded Agent Skills written into .agents/skills or a --target/--global/--dir root) — all with --json and --filter output" "Go 1.27" "CLI" {
                parser       = component "Markdown Parser"  "Discovers schema.yaml per dir (skipping .reqmd and every registry schema directory, so a vendored schema.yaml is never a document; WalkDirs follows symlinked document directories with a cycle guard, rejects a non-regular *.md or schema.yaml instead of opening it, and escapes the file:// base URI so a directory named with #, % or ? cannot break it) and parses .md via goldmark AST with GFM and parallel worker pool; assembles the full content tree (every heading is a node except the first file's level-1 document title: requirement, or section when it has no reqmd block; h1 is never a requirement — only h2+ can be — and the h1 of every later file of a multi-file document is promoted to a titled top-level section with its ## headings nested beneath it, each file assembled on its own before the deterministic merge so a file without an h1 keeps its own top) with nothing dropped and deterministic file-order merging; for check it instead streams each file into per-file requirement facts (schema validation and --filter evaluated while the attribute maps are alive), so no content tree is ever materialized; a body-less mode keeps the same block structure but skips inline parsing and reads heading text from source; a file it cannot read or parse becomes a ParseError row, never an abort" "Go / goldmark"
                validator    = component "Schema Validator" "Injects built-in attrs (including the status lifecycle and additional-status-values) without mutating its inputs, rejects reserved-name redefinition, enforces Draft 2020-12 as the only dialect at the root and in every nested resource (a nested $schema naming anything else, or a nested x-reqmd, is rejected instead of silently honoured or dropped), validates attr maps against JSON Schema 2020-12, short-circuits provably-valid maps through an accept-only fast path while every rejection stays with the library, resolves a shared base schema through local $ref/allOf against the Schema $id Registry (never the network) and confines every file reference to the repository root above the schema (or the inspected tree root, or the schema's own directory) plus the registry's directories with symlinks resolved, so a relative ref may climb out of the spec subtree but never out of the repository, rejects a reference that only works on one machine, reuses a compilation by schema bytes plus base directory plus registry fingerprint plus authored property order plus a re-hashed dependency set, and reads the document's property projection (types, enums, required, items, built-in flag, authored-first order; a union states a type, enum or items schema only when every branch does (and never an items schema for an array that declares prefixItems, whose items constrains only the elements after the tuple prefix), and a one-sided if/then or if/else contributes property names only — it allows the values the condition does not match too) from the compiled schema AST so a composed attribute is first-class in ls/stats/export/filter, and accepts reqmd-suppress per requirement" "Go / santhosh-tekuri-jsonschema"
                schemaRegistry = component "Schema $id Registry" "The offline answer to a canonical schema URL: indexes the invocation's schema directories (--schema-dir/REQMD_SCHEMA_DIR first, then the .reqmd/schemas directories discovered walking upward from the inspected tree to the VCS root), maps a normalized $id to its vendored file — exact match first, then the longest URL prefix, with $id spelling therefore exact — and confines a prefix-mapped sibling path to the indexed schema directory where '..' is neutralised and a symlink out of the directory does not resolve. A vendored file that is not valid YAML, or one $id claimed by two files, is an indexing error (exit 1, before any document is validated); the registry is immutable per invocation and its fingerprint (directories, $id mappings, inspected tree) is part of the compile cache key, so two runs that see different registry content cannot share a compilation" "Go / yaml.v3"
                graphBuilder = component "Graph Builder"    "Builds the compact in-memory trace graph from either parsed documents or streamed per-file facts: a 40-byte pointer-free CachedNode array, requirement IDs in one arena with an open-addressed index, interned repeated values, and CSR outbound/inbound adjacency; resolves doc-id-qualified traces in parallel (the qualifier is a document-id, so results never depend on how the root path was spelled), flags the heading parent edge as structure so no cycle, disjoint-attribute or coverage check follows it, indexes declared x-reqmd.type values and document-id values (disjoint namespaces, doc-token-collision on collision) for token-based requires-trace-from coverage and outbound undeclared-upstream enforcement (unknown tokens warn with fuzzy did-you-mean hints; same-document traces always allowed; omitted/empty upstream strict), resolves each requirement's effective requires-trace-from (own attribute or inherited document default), keeps horizontal format: item-ref links in a separate side table excluded from vertical checks, and either keeps the parsed model and source-form refs (repin, export, serve) or drops them (check)" "Go"
                graphQuery   = component "Graph Query Surface" "Answers coverage, verification, trace-link, document-summary and upstream queries for the HTML exporter and serve from dense arrays filled once per graph revision, so a page render never walks the content tree or an attribute map" "Go"
                traceChecker = component "Trace Checker"   "Runs the graph check catalog against the in-memory node cache: structural integrity including doc-token-collision, unknown-upstream and undeclared-upstream, boundary-aware coverage, disjoint attributes, version pins (trace pins ERROR, item-ref pins WARNING), horizontal item-ref broken-ref/version-pin checks, and outcome-gated verdicts with the strict evidence roll-up; honors per-requirement reqmd-suppress" "Go"
                filter       = component "Attribute Filter" "Compiles --filter expressions (expr-lang) once, validates attribute names against all schemas, evaluates a missing attribute as nil so the requirement is excluded rather than the run aborted (a higher-order any/all/filter over a missing attribute included, while a type error on a value the requirement does carry stays fatal), and scopes per-requirement checks and coverage to the matching set" "Go / expr-lang"
                specLoader   = component "Spec Loader"     "One load path for every command that reads a tree: parser.Discover or StreamFacts, filter compile, --results load, graph build. Owns the shared filtered view, one fold over per-declaration decisions in document order (first declaration of a duplicated ID decides its graph membership) feeding both the report rows and the ID set that scopes the graph, so check, ls, stats, the exporters and the resident workspace cannot disagree. Returns a file-level read or parse failure as ParseErrors on the result, which every command prints as a PARSE ERROR row before exiting 2" "Go"
                exporter     = component "Exporter"        "One renderer for export html and serve: RenderDocPage and RenderIndex over RenderHooks (page URL, on-demand body loader, search endpoint, live reload, pagination, Filtered), rendering a server-rendered Document view plus on-demand Table/Trace/Coverage views from one shared page model, a graph-derived project home, CSV, and pagination above 2,000 requirements at 1,000 a page. The overview chain cards apply the hybrid rules (real cross-document trace pairs with count; explicit document-id upstream targets with zero traces shown muted/planned and hidden when --filter is active; type tokens with zero real traces omitted; real traces violating upstream highlighted as violations). Every rendered href is page-relative (index.html breadcrumb included), a trace link whose target the active filter excluded renders as an explicitly excluded link with no href, item-ref attribute values render as clickable forward links with pin/stale/broken state and the target card shows reverse backlinks grouped by field, the Mermaid runtime is loaded only on a page that rendered a diagram, a structured attribute value renders for a human (an object as a key/value list with literal keys, an array of objects as a table over the union of item keys, long or deep values folding into a native details disclosure, everything escaped, recursion depth-bounded) while CSV and the ls table keep model.FormatAttr's compact one-line JSON and an NDJSON row keeps the value in its attrs envelope, the toolbar's filter menus offer scalar attributes only and name the structured ones they omit in one line, CSV cells keep the authored value verbatim, and an -o directory disambiguates documents that share a directory leaf name (x-api-requirements.csv vs y-api-requirements.csv); every export also writes one compact search-index.js beside index.html, referenced from each page through its page-relative root prefix, so the exported tree is searchable across documents offline at any size — there is no requirement-count threshold above which search is omitted" "Go"
                searchEngine = component "Search Engine" "Projects requirements into flat stripped-plaintext records and answers cross-document queries: schema-free attribute projection into dot-joined text plus low-cardinality path=value tags, an immutable BM25 index (ID 5.0 above title 4.0 above attribute text 2.5 above document title 2.0 — deliberately below attribute text, so a container title cannot flood results — above rationale 1.5 and body 1.0, a multi-term query summing per-term scores so a record matching any term can rank, exact-ID and ID-prefix boosts, AND-combined document/type/status/verdict/attribute filters, facets, plain-text snippets, 20 results by default and 50 at most), a byte-deterministic compact script carrying metadata and tags only (compact type key ty) that export html writes as one search-index.js beside index.html, and an optional semantic engine fed by an injected Embedder that quantises vectors to int8, re-embeds only records whose text hash moved, drops a later duplicate key, fuses by reciprocal rank fusion (k=60, up to 60 text candidates and 60 vector neighbours, cosine floor 0.25, an exact ID pinned to rank 1, with total and the facet counts over the full text match plus every record only the vectors found) and degrades to full-text search on the requirement-count hatch, the memory hatch (a quarter of the process memory limit, counting 400 bytes per record on top of the int8 vector), a wrong-width vector, a failing model or a cancelled build, while an all-zero or non-finite vector degrades only its own record; sections, synthetic RESULT:/TC: nodes and x-reqmd.imported proxies never enter any index" "Go"
                jsonExporter = component "NDJSON Table Writer" "Writes requirements/traces/results/findings NDJSON tables for warehouse ingestion: built-ins promoted to columns, null-padded fixed columns, byte-deterministic output" "Go"
                scaffolder   = component "Scaffolder"      "Renders embedded (generic, aspice, results) or custom-directory templates into a new schema.yaml plus example document: only *.tmpl files are templates (plain files are copied verbatim), interpolated values are YAML-quoted, --id-prefix is rejected when it carries whitespace or ':', the rendered pair is parsed before writing so an empty scaffold fails loudly, and a built-in preset name is never shadowed by a same-named directory" "Go / text-template"
                reporter     = component "Reporter"        "Aggregates Pass 1 and graph check results, groups result-attributed findings into a verification section, streams formatted or JSON output (JSON one document section at a time) so the report is never held whole in memory, and sets the exit code. The summary counts distinct IDs per document so a duplicated ID is one requirement and valid + invalid == total, a document whose schema did not compile makes no validity claim (no valid field, an unvalidated marker), and check --json always emits one object carrying parse_errors and exit_code" "Go"
                differ       = component "Baseline Differ" "Compares requirements and schemas between two git tags via git archive, using r3labs/diff for attribute-level changes; the compared repository is the git work tree of <root>, so a spec tree in a subdirectory is discovered inside its own subtree of the extraction while an in-repo schema directory beside it is read from the snapshot's copy" "Go / r3labs-diff"
                verifyLoader = component "Verify Loader"   "Loads ephemeral verification results (CTRF JSON + manual markdown), binds entries via x-reqmd id/case/verifies (a test that declares x-reqmd but binds nothing warns as unbound-result), tolerates a fractional start/stop instead of failing the run, merges latest-wins per (measure, case) with a fail-wins tie-break at an identical stop so tests[] order cannot change the verdict, and synthesizes RESULT: pseudo-requirements and TC:<case> test-case nodes (marked Synthetic) for the rolled-up outcome-gated checks" "Go / stdlib"
                repinner     = component "Repinner"        "Computes version-pin deltas from the graph and rewrites the trace value in ```reqmd blocks in place to update ~N pins to the upstream's current version — prose, disposition-reason and other attributes stay byte-identical, a quoted item and an unclosed fence at EOF are rewritten, a reqmd-suppress naming version-pin is skipped, and predated pins are surfaced but never written or counted as applied" "Go / stdlib"
                workspace    = component "Resident Workspace" "Keeps the parsed tree resident at file granularity for watch and serve as the same per-file facts check streams: hashes each changed path before parsing (a content-identical event costs nothing), re-parses only the changed file, and then rebuilds the graph linearly from the resident facts and re-runs the complete check pass so incremental speed never weakens a check; holds each document's compiled schema, so a vendored base edit — or the document's own schema.yaml — rebuilds the $id registry, recompiles the documents that referenced it (a dependency-hash mismatch, never a stale cache hit), discards the compiled --filter so it is re-validated against the moved declared-attribute picture, and refreshes the property projection before re-checking, rebuilds the registry on every full re-read or .reqmd event so a schema directory appearing at runtime is indexed, drops the whole schema-derived state (projection, compilation, x-reqmd identity) when a schema stops compiling, so the resident report stays identical to a cold one, and fails a cycle it cannot apply as a whole — the report, counts and filter view stay at the last successful cycle, the compiled --filter is only recorded once a compile succeeds, and a cycle without one re-reads the whole tree so nothing is ever evaluated unfiltered, while any failed cycle marks the session dirty so the next cycle re-reads the tree instead of patching a half-applied one (that is what loads a document directory a failed cycle discovered)" "Go"
                watcher      = component "Change Watcher"  "Batches dirty paths across a debounce window, ignores editor scratch and backup names, picks up new document directories, forces a full re-read on event-queue overflow, and falls back to mtime polling that reports exact paths; watches the schema registry's directories and the directory of every file a compiled schema loaded (which may lie outside the inspected root or inside .reqmd) alongside the document tree, and re-reads that set while running so a repointed schema starts watching its new vendored directory without a restart, so a vendored base edit is observed exactly as an edit to a schema.yaml; a document directory reachable only through an in-tree symlink is discovered (and checked) but not watched, because the watch walk does not descend a symlink — a documented pre-existing difference" "Go / fsnotify"
            }
        }

        // reqmd-code: source-code requirement trace extraction tool
        extractionTool = softwareSystem "Extraction Tool" "Parses source code with Tree-sitter (C, C++, Go, Python, Rust grammars), extracts symbols, requirement IDs, and explicit or convention-based test links, and emits a reqmd-import/v1 exchange bundle (JSON) for the Import Tool to render as proxy requirements" {

            extractCli = container "Extraction CLI" "Walks the source tree, dispatches each file to the spec claiming its extension, parses in parallel, binds doc comments, groups symbols per package, and writes one reqmd-import/v1 bundle to stdout or -o" "Go / cobra" "CLI"

            languages = container "Language Extractors" "Table-driven Tree-sitter extraction: one Spec per language (grammar, embedded query, capture-to-symbol rules, doc spec) walked by a single Parse" "Go / tree-sitter" {
                registry     = component "Spec Registry"          "The `all` table of language specs plus `byName`/`ForExtension` lookup; adding a language is a new `<name>.go` spec appended to `all`" "Go"
                symbolMapper = component "Capture to Symbol Mapper" "Maps language-specific captures to the shared symbol model, populating method receivers from the enclosing type and excluding function-local declarations" "Go / tree-sitter query"
            }

            traceEngine = container "Trace Engine" "Classifies explicit reqmd:trace markers (requirement IDs, symbol references, none) from bound doc comments, resolves symbols exactly, adds opt-in --link-tests conventions, and optionally mines bare requirement IDs from prose via --heuristic-traces" "Go"

            symbolModel = container "Symbol Model" "Normalized symbol type plus the stable short hash over package and symbol that makes generated IDs line-independent" "Go"

            attrSchema = container "Standard Attr Schema" "Canonical provenance attribute set (x-reqmd.imported, source-file, source-line, symbol-kind, heuristic-trace) projected into every emitted document's schema" "YAML"
        }

        // reqmd-import: the single renderer for the exchange format
        importTool = softwareSystem "Import Tool" "Renders a reqmd-import/v1 exchange bundle into reqmd documents (schema.yaml + .md). The only component that writes Markdown or YAML, so every importer shares one set of quoting, heading, and schema rules" {

            exchangeFormat = container "Exchange Format" "reqmd-import/v1 JSON contract: a $schema URL, documents carrying a stable key, title, per-document properties/required and an optional x-reqmd block (id-prefix, type, document-id, flat upstream token list, requires-trace-from, external, imported-from, dir, file), plus a nested item tree whose kind is requirement (key, title, status, fields) or section. Building a bundle rejects a wrong $schema, empty document lists, duplicate or malformed document and item keys, a missing title or kind, fields on a section, undeclared or nested attr values, unresolved links, links to sections, escaping directories, nesting deeper than six heading levels, duplicate output paths, a rendered requirement ID the heading grammar cannot read back (an id-prefix producing \"PKG: sym\" is rejected, not silently written as PKG), invalid/path-like/duplicate x-reqmd tokens and a document-id colliding with a declared type" "JSON"

            renderer = container "Document Renderer" "Resolves item keys to reqmd IDs, renders the nested item tree in the order given with heading depth from nesting level, renders reqmd blocks with correct YAML quoting, emits each document's schema.yaml, and writes files idempotently behind a generated marker" "Go" "CLI" {
                idResolver   = component "ID & Reference Resolver"   "Stamps <id-prefix><key>, validates every rendered ID against the heading grammar reqmd reads it back with (it ends at the first ': '), rewrites links to the referenced requirement's full ID (qualifying a cross-document link with its document), passes refs through verbatim, and rejects duplicate keys, unresolved links, links to sections, reserved attrs, and escaping paths" "Go"
                schemaWriter = component "Schema Writer"             "Emits a document's schema.yaml from its properties/required plus the x-reqmd block (type, document-id, id-prefix, flat upstream token list, requires-trace-from, external, imported-from) and the JSON-Schema title header" "Go / yaml.v3"
            }
        }

        // External systems
        vscodeExt        = softwareSystem "VS Code / Editor"         "Author edits *.md and schema.yaml" "External"
        supplier         = softwareSystem "Tier-1 Supplier Tool"     "(Planned) Receives CSV export" "External"
        sourceRepository = softwareSystem "Source Repository"        "Git repository containing C, C++, Go, Python, Rust, and other source files with requirement references in comments or docstrings" "External"
        alm              = softwareSystem "ALM System"              "DOORS / codeBeamer / Polarion: database-backed requirement stores that export CSV or expose REST APIs" "External"
        customImporter   = softwareSystem "Custom Importer"         "A Python (or any language) script using the reqmd-io helper to turn an ALM export, CSV, or API into a reqmd-import/v1 bundle" "External"
        // The published GitHub Actions surface: the reusable workflows and
        // composite actions this repository ships, which run inside the consumer's
        // CI and are referenced by release tag. The runner platform is external.
        ci               = softwareSystem "CI Pipeline"              "GitHub Actions on push / pull request: the setup action, the code-proxies generator, the check, diff and pages reusable workflows and the pr-report action published by this repository run the CLI, consume the CTRF artifacts through --results and publish the verdict comment, the uploaded report artifacts and the Pages site" "External" {

            publishedSurface = container "Published Actions & Workflows" "The GitHub Actions surface this repository ships and consumers reference by release tag: YAML and bash only, no secrets, no pull_request_target, and no pull-requests: write or issues: write inside a reusable workflow, because GitHub rejects that job at startup on a fork pull request" "GitHub Actions YAML / bash" "External" {
                setupAction       = component "setup action"         "The one install primitive every workflow, action and consumer calls: installs all three release binaries — reqmd, reqmd-code and reqmd-import — named <tool>-<os>-<arch> (plus .exe on Windows) for linux/amd64, windows/amd64 and darwin/arm64 only, verifies each against its own line in the release's one SHA256SUMS.txt before moving it under its bare tool name, and appends the one shared binary directory to PATH (cygpath-translated on Windows), re-publishing only that entry when the same version is already installed, resolving the tag from inputs.version and failing loudly when neither the input nor github.action_ref names a release" "Composite action"
                codeProxiesAction = component "code-proxies action"  "Generates the code-proxy requirement documents during the run instead of committing them: installs through the setup action, writes one reqmd-code bundle for the source root into RUNNER_TEMP and renders it with reqmd-import -o into the caller-named directory inside the checked tree, as two sequential steps over a file rather than a pipe, so a rejected bundle (1) and an unwritable destination (2) keep their own exit codes instead of collapsing into the writer's SIGPIPE 141; a building block no reusable workflow calls, because a consumer may still commit the tree" "Composite action"
                checkWorkflow     = component "check workflow"       "The validation gate: runs check with --strict, --filter, --relaxed-filter, --ignore, --results and --schema-dir split into repeated flags from a quoted argument array, captures the exit code into GITHUB_OUTPUT with the counts, writes the step summary and optionally the report artifact, and re-exits with 0, 1 or 2 so the caller inherits reqmd's own verdict" "Reusable workflow"
                diffWorkflow      = component "diff workflow"        "Owns a full-history, tags-fetched checkout and runs baseline diff --json between an explicit base ref (or the pull request base commit) and HEAD, so a caller cannot hand it a shallow clone, and fails naming the ref it cannot resolve" "Reusable workflow"
                pagesWorkflow     = component "pages workflow"       "Runs export html -o _site and deploys it through actions/deploy-pages: permissions: {} at workflow level, contents: read plus pages: read on the build job, pages: write plus id-token: write on the deploy job only, and a deploy-level concurrency group derived from the artifact name so it cannot deadlock against a caller's own Pages pipeline" "Reusable workflow"
                prReportAction    = component "pr-report action"     "Renders exactly one sticky pull-request comment holding the check verdict and the requirement diff against the base, sanitizes every untrusted spec string before it reaches Markdown, updates the existing comment in place through the issues comments PATCH endpoint, and without a writable token (a fork) writes the same report to the job step summary with no comment attempted" "Composite action"
            }
        }
        testArtifacts    = softwareSystem "Test Result Artifacts"     "Ephemeral CTRF JSON reports and manual review/inspection markdown produced by CI runs and reviewers; loaded per check --results invocation, never persisted in the spec repo" "External"

        // People → systems
        author    -> vscodeExt          "Authors specs in"
        reviewer  -> specRepo           "Reviews diffs and comments on PRs"
        viewer    -> specRepo           "Reads rendered requirements from"
        developer -> extractionTool     "Configures and runs"
        developer -> sourceRepository   "Commits source code to"
        developer -> customImporter     "Writes and runs"

        // Editor → repo
        vscodeExt -> specRepo "Reads and writes"

        ci -> extractionTool "Runs on push / pull request"
        ci -> testArtifacts   "Publishes CTRF reports to"
        verifyLoader -> testArtifacts "Loads CTRF JSON and manual-results markdown from"

        // --- ReqMD CLI internal flow ---
        parser       -> mdFiles      "Reads and parses *.md via goldmark AST with frontmatter"
        parser       -> schemaFile   "Reads x-reqmd upstream from"
        specLoader   -> parser       "Loads the tree (Discover, or StreamFacts for check) and collects ParseErrors from"
        parser       -> validator    "Compiles each directory's schema and validates every requirement's attr map through"
        specLoader   -> filter       "Compiles the one --filter expression against the union of schemas"
        specLoader   -> verifyLoader "Loads and synthesizes --results input through"
        specLoader   -> graphBuilder "Builds the graph from the full tree, then scopes it with the filtered ID set"
        specLoader   -> reporter     "Feeds the shared filtered view and the parse-error rows to"
        exporter     -> specLoader   "Reads the pruned export tree and the filtered view from"
        validator    -> schemaFile   "Loads JSON Schema from"
        validator    -> schemaRegistry "Resolves a canonical $id and the files it loaded through"
        validator    -> parser       "Receives parsed attr maps from"
        graphBuilder -> parser       "Receives all parsed requirements from, or the streamed per-file facts when check builds without a content tree"
        graphQuery   -> graphBuilder "Projects node slots, CSR adjacency and document metadata into dense query arrays"
        traceChecker -> graphBuilder "Runs the graph check catalog against the compact node array"
        reporter     -> validator    "Receives Pass 1 errors from"
        reporter     -> traceChecker "Receives Pass 2 warnings and errors from"
        workspace    -> schemaRegistry "Rebuilds the registry on every full re-read and on any event inside a schema directory, then recompiles the documents that referenced it"
        workspace    -> graphBuilder "Rebuilds the graph linearly from its resident per-file facts after every edit"
        workspace    -> specLoader   "Derives its filtered view with the same fold (spec.ViewFromFacts) a cold run uses"
        workspace    -> exporter     "Publishes an immutable snapshot after every re-check (graph, document stubs, boundaries, output paths, per-file hashes), which serve renders pages from on request"
        exporter     -> workspace    "Asks for one document's prose on demand through RenderHooks.LoadDocBodies, hash-verified against the snapshot"
        exporter     -> graphQuery   "Reads coverage state, verification state, trace links and document summaries from graph"
        exporter     -> searchEngine "Projects the exported requirements into the records and the compact index it writes beside index.html through"
        reqmdCli     -> workspace    "Gates serve's per-file record rebuild on the per-file SHA-256 the resident workspace snapshot carries, and reprojects only the files whose bytes moved; the wiring lives in the CLI container, which hands the search engine finished records, so the engine itself reads nothing from the workspace"
        reqmdCli     -> graphQuery   "Reads each projected record's document identity, document type and verification verdict from, and passes them to the search engine as that record's document context"
        jsonExporter -> graphBuilder "Projects trace edges, findings, and rolled-up verdicts from"
        jsonExporter -> parser      "Reads content nodes in document order from"
        scaffolder   -> specRepo    "Writes the scaffolded schema.yaml and example .md to"
        differ       -> parser       "Parses both tag snapshots via"
        differ       -> schemaRegistry "Builds one registry per snapshot from the extracted tree"
        differ       -> specRepo     "Extracts tags via git archive from"
        differ       -> filter       "Compiles --filter once over the union of both snapshots"
        verifyLoader -> graphBuilder  "Synthesizes RESULT: pseudo-requirements and appends to doc slice before graph build"
        verifyLoader -> parser        "Reuses parser.Discover for manual-results markdown dirs"
        verifyLoader -> schemaRegistry "Compiles a manual-results schema against the invocation's registry (no registry discovery of its own)"
        repinner     -> graphBuilder "Reads the aligned out-edge table (pin + source form per reference) from a full graph build to compute version-pin deltas"
        repinner     -> specRepo     "Rewrites ```reqmd blocks in .md files to update ~N pins"
        traceChecker -> verifyLoader  "Runs missing-verdict / failing-verdict checks against result nodes"
        filter       -> parser        "Validates filter attribute names against all parsed schemas"
        filter       -> graphBuilder  "Scopes per-requirement checks and coverage to matching requirements"
        filter       -> reporter      "Filters results to matching requirements"
        filter       -> exporter      "Scopes CSV/HTML export to matching requirements"

        // --- Extraction tool internal flow ---
        extractionTool.extractCli -> extractionTool.languages   "Asks for the spec owning each file extension"
        extractionTool.extractCli -> extractionTool.traceEngine "Sends bound doc comments for trace classification"
        extractionTool.extractCli -> extractionTool.symbolModel "Builds stable item keys from"
        extractionTool.extractCli -> extractionTool.attrSchema  "Projects each document's property set from"

        // --- Extraction tool component internals ---
        extractionTool.languages.registry -> extractionTool.languages.symbolMapper "Selects the mapper matching the file's grammar"

        // --- CLI → repo ---
        reqmdCli -> specRepo "Reads *.md and schema.yaml from"

        // --- Cross-system ---
        extractionTool                  -> sourceRepository   "Reads source files from"

        // --- Import tool: one renderer for every producer ---
        extractionTool.extractCli       -> importTool          "Emits a reqmd-import/v1 bundle to"
        customImporter                  -> alm                 "Pulls requirements from"
        customImporter                  -> importTool          "Emits a reqmd-import/v1 bundle to"
        importTool.renderer             -> reqmd.specRepo      "Writes generated .md and schema.yaml to"
        importTool.renderer.idResolver  -> importTool.exchangeFormat "Reads documents and requirements from"
        importTool.renderer.schemaWriter -> importTool.renderer  "Defers document writes to"

        // --- CI runs both tools ---
        ci.publishedSurface.setupAction       -> reqmd.reqmdCli                  "Installs the pinned release binaries of"
        ci.publishedSurface.codeProxiesAction -> ci.publishedSurface.setupAction "Installs reqmd, reqmd-code and reqmd-import through, paying only the PATH entry when setup already ran"
        ci.publishedSurface.codeProxiesAction -> extractionTool                  "Runs reqmd-code over the source root into a bundle file under RUNNER_TEMP on"
        ci.publishedSurface.codeProxiesAction -> importTool                      "Runs reqmd-import -o into the caller-named directory of the checked spec tree on"
        ci.publishedSurface.checkWorkflow     -> reqmd.reqmdCli                  "Invokes check --json over the consumer tree on"
        ci.publishedSurface.diffWorkflow      -> reqmd.reqmdCli                  "Invokes baseline diff --json between the base ref and HEAD on"
        ci.publishedSurface.pagesWorkflow     -> reqmd.reqmdCli                  "Invokes export html -o _site on"
        ci.publishedSurface.prReportAction    -> reqmd.reqmdCli                  "Invokes check --json and baseline diff --json on"
        ci.publishedSurface.checkWorkflow     -> testArtifacts                   "Passes the CTRF and manual-result paths into the CLI through --results, and publishes the check report artifact alongside"
        ci.publishedSurface.diffWorkflow      -> testArtifacts                   "Publishes the baseline-diff JSON artifact alongside, when the caller asks for it"
        ci.publishedSurface.prReportAction    -> testArtifacts                   "Passes the CTRF and manual-result paths into the CLI through --results from"
        ci.publishedSurface.prReportAction    -> reviewer                        "Maintains one sticky verdict and requirement-diff comment for"
        ci.publishedSurface.pagesWorkflow     -> viewer                          "Publishes the exported, offline-ready HTML site for"
        ci -> reqmd.reqmdCli "Runs check/ls/stats/export/serve/baseline on"
        ci -> importTool     "Runs extraction and import on push / pull request"

        // --- Exports ---
        exporter     -> supplier         "Exports CSV to" "Planned"
    }

    views {

        // ReqMD views
        systemContext reqmd "SystemContext" "ReqMD system context" {
            include *
            autoLayout
        }

        container reqmd "Containers" "ReqMD containers" {
            include *
            autoLayout
        }

        component reqmdCli "CLI_Components" "reqmd CLI internals" {
            include *
            autoLayout
        }

        component specRepo "Repo_Components" "Specification repository contents" {
            include *
            autoLayout
        }

        // Extraction tool views
        systemContext extractionTool "ExtractionSystemContext" "Extraction tool system context" {
            include *
            autoLayout
        }

        container extractionTool "ExtractionContainers" "Extraction tool containers" {
            include *
            autoLayout
        }

        component extractionTool.languages "LanguagePluginComponents" "Language plugin registry and mappers" {
            include *
            autoLayout
        }

        // Import tool views
        systemContext importTool "ImportSystemContext" "Import tool system context" {
            include *
            autoLayout
        }

        container importTool "ImportContainers" "Import tool containers" {
            include *
            autoLayout
        }

        component importTool.renderer "ImportRendererComponents" "Document renderer internals" {
            include *
            autoLayout
        }

        // CI surface views: the workflows and composite actions this repository
        // publishes for consumers to call. The container is external to reqmd, so
        // it needs its own context/container views before its components can be
        // shown.
        systemContext ci "CISystemContext" "CI pipeline system context" {
            include *
            autoLayout
        }

        container ci "CIContainers" "Published GitHub Actions containers" {
            include *
            autoLayout
        }

        component ci.publishedSurface "CISurfaceComponents" "Published actions and reusable workflows" {
            include *
            autoLayout
        }

        // Single-container boxes (extractCli, traceEngine, symbolModel, attrSchema) appear in ExtractionContainers

        styles {
            element "Person" {
                shape Person
                background #08427b
                color #ffffff
            }
            element "Software System" {
                background #1168bd
                color #ffffff
            }
            element "External" {
                background #999999
                color #ffffff
            }
            element "Container" {
                background #438dd5
                color #ffffff
            }
            element "Component" {
                background #85bbf0
                color #000000
            }
            element "Repository" {
                shape Cylinder
                background #438dd5
                color #ffffff
            }
            element "Database" {
                shape Cylinder
                background #2e7d32
                color #ffffff
            }
            element "CLI" {
                shape RoundedBox
            }
            element "Relationship" {
                color #707070
            }
            element "Planned" {
                opacity 40
                stroke dashed
            }
        }
    }
}
