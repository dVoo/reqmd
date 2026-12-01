# Package: workspace

<!-- reqmd: generated -->

## internal/workspace/watcher.go
### IMP-workspace-PollInterval-380daec: PollInterval
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 17
x-reqmd.symbol-kind: const
trace: []
```

PollInterval is the fallback scan interval used when the platform watcher is
unavailable (inotify limits, unsupported filesystems).

### IMP-workspace-WatchOptions-87696db: WatchOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: type
trace: []
```

WatchOptions configures a filesystem watch.

### IMP-workspace-errWatcherUnavailable-e17cd71: errWatcherUnavailable
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 30
x-reqmd.symbol-kind: var
trace: []
```

errWatcherUnavailable reports that fsnotify could not be used.

### IMP-workspace-Watch-f24549f: Watch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 39
x-reqmd.symbol-kind: function
trace: []
```

Watch observes the spec tree and the verification-results directories and
delivers debounced batches of changed paths until ctx is done. The channel
is closed on return.

The paths are hints, not facts: the consumer stats and hashes each one, so
an atomic editor save (write temp, rename over the target), a deletion, a
duplicate event and a plain touch all resolve to the right minimal work.

### IMP-workspace-watcherInstallTimeout-b0a8242: watcherInstallTimeout
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 76
x-reqmd.symbol-kind: const
trace: []
```

watcherInstallTimeout bounds how long Watch waits for the platform watcher to
be installed before handing the channel back.

### IMP-workspace-watchFsnotify-10935e1: watchFsnotify
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: function
trace: []
```

watchFsnotify is the event-driven implementation.

### IMP-workspace-watchTree-ebdfdc3: watchTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 234
x-reqmd.symbol-kind: function
trace: []
```

watchTree adds dir and every directory below it to the watcher. fsnotify is
per directory, not recursive, and the tree keeps directories that are not
documents yet: a schema.yaml written into one of them turns it into a
document, and no watch on that directory would mean no event at all.

Hidden directories are skipped: a check never reads a document out of VCS or
tool metadata, and watching a .git tree costs thousands of watches.

### IMP-workspace-syncWatches-70edb9e: syncWatches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 252
x-reqmd.symbol-kind: function
trace: []
```

syncWatches makes the installed watches match the tree on disk: every
directory below the watched roots is watched, and the watch on a directory
that no longer exists is dropped. It runs at startup and again before every
rescan is delivered, because a rescan is exactly the moment the tree's shape
changed.

### IMP-workspace-walkTree-a316f2d: walkTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 270
x-reqmd.symbol-kind: function
trace: []
```

walkTree walks one watched tree, calling fn for every directory and file that
can affect a check. A directory that cannot be read is skipped: a single
permission problem must not make the whole tree unwatchable.

### IMP-workspace-watchRoots-ed93090: watchRoots
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 288
x-reqmd.symbol-kind: function
trace: []
```

watchRoots returns the roots whose directory trees are watched: the spec tree
and each results path (the directory itself, or the one holding a single
results file).

### IMP-workspace-isDir-3370a3b: isDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 312
x-reqmd.symbol-kind: function
trace: []
```

isDir reports whether path exists and is a directory.

### IMP-workspace-watchPolling-e74336a: watchPolling
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 319
x-reqmd.symbol-kind: function
trace: []
```

watchPolling is the fallback implementation: it compares modification times
and reports the exact paths that changed instead of forcing a full rebuild.

### IMP-workspace-snapshotMtimes-20855a7: snapshotMtimes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 359
x-reqmd.symbol-kind: function
trace: []
```

snapshotMtimes records the modification time of every watched file.

### IMP-workspace-isWatchedExtension-20b84bf: isWatchedExtension
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 380
x-reqmd.symbol-kind: function
trace: []
```

isWatchedExtension reports whether a file name can affect a check: Markdown
and schema files in the spec tree, JSON/Markdown in a results tree (CTRF
reports and manual result documents).

### IMP-workspace-isIgnoredName-a6dd125: isIgnoredName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 394
x-reqmd.symbol-kind: function
trace: []
```

isIgnoredName reports editor scratch and backup files that must never
trigger a re-check: atomic saves write a temp file and rename it over the
target, so the temp name appears in the same event batch as the real file.

A leading dot is not one of them: `.hidden.md` is a spec file like any other
for `check`, `ls` and `export`, so the resident session must watch it too.

## internal/workspace/workspace.go
### IMP-workspace-Options-58577d2: Options
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: type
trace: []
```

Options configures a workspace. Every field mirrors a `reqmd check` flag, so
the resident session behaves exactly like a cold run with the same flags.

### IMP-workspace-FileEntry-e5ad2b2: FileEntry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: type
trace: []
```

FileEntry is one .md file of a document directory.

### IMP-workspace-DocEntry-05d4a0a: DocEntry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 78
x-reqmd.symbol-kind: type
trace: []
```

DocEntry is one document directory: its schema and its files.

#### IMP-workspace-drop-91fdcdf: drop
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 96
x-reqmd.symbol-kind: method
trace: []
```

drop releases a document's file facts: the files are re-parsed on the next
load pass.

### IMP-workspace-ChangeSet-199e0d4: ChangeSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: type
trace: []
```

ChangeSet is a debounced batch of paths that changed on disk. Apply treats
the paths as hints: each one is stat'ed and hashed, so a vanished file, a
schema edit and a touch all resolve to the right minimal work.

### IMP-workspace-Result-3773c95: Result
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: type
trace: []
```

Result summarises one update.

### IMP-workspace-Workspace-e930c29: Workspace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 129
x-reqmd.symbol-kind: type
trace: []
```

Workspace is a resident spec tree plus its last check result.

#### IMP-workspace-Report-f52dff9: Report
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 178
x-reqmd.symbol-kind: method
trace: []
```

Report returns the latest check report. It is rebuilt by every Apply.

#### IMP-workspace-Documents-5d03403: Documents
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 184
x-reqmd.symbol-kind: method
trace: []
```

Documents returns the authored documents in directory order. The synthetic
results document is not included. The documents carry no content tree: the
check reads the per-file facts and `serve` re-reads a document's own files on
demand.

#### IMP-workspace-DocEntry-d494b4d: DocEntry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 195
x-reqmd.symbol-kind: method
trace: []
```

DocEntry returns the resident document for a directory, or nil.

#### IMP-workspace-FileHashes-ade6549: FileHashes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 207
x-reqmd.symbol-kind: method
trace: []
```

FileHashes returns every document's .md files and content hashes in document
order, as a copy. A caller that renders prose on demand compares what it reads
against these, so it never serves text newer than the graph it renders with.

#### IMP-workspace-Graph-008ae95: Graph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 226
x-reqmd.symbol-kind: method
trace: []
```

Graph returns the graph built by the last check.

#### IMP-workspace-CheckResults-7e2e641: CheckResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 229
x-reqmd.symbol-kind: method
trace: []
```

CheckResults returns the findings of the last check.

#### IMP-workspace-allDocs-be6818d: allDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 232
x-reqmd.symbol-kind: method
trace: []
```

allDocs lists the resident documents in directory order.

#### IMP-workspace-schemaDocs-cbc797f: schemaDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 245
x-reqmd.symbol-kind: method
trace: []
```

schemaDocs projects the resident schemas onto the document shape the shared
attribute-set helpers expect. It is what keeps the filter's declared
attributes and the disjoint-check set identical to a cold run's.

#### IMP-workspace-discover-5464494: discover
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 261
x-reqmd.symbol-kind: method
trace: []
```

discover (re)builds the document directory list, loads the schemas of the
documents that are new on disk, drops the ones that vanished and then parses
the files that have no facts yet. staleAll re-parses every resident document,
which is what a changed projection set requires.

#### IMP-workspace-loadSchema-aaecda0: loadSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 342
x-reqmd.symbol-kind: method
trace: []
```

loadSchema reads and compiles a document's schema.yaml. A schema that cannot
be read or parsed is recorded as the document's compile failure instead of
killing the session: there is nothing to validate its requirements against, so
they are reported unvalidated and stay out of the counts, exactly as for a
schema that does not compile.

#### IMP-workspace-schemaLoadFailed-4a2cf79: schemaLoadFailed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 366
x-reqmd.symbol-kind: method
trace: []
```

schemaLoadFailed records a schema that could not be read or parsed. The
document keeps listing its requirement rows, all unvalidated.

#### IMP-workspace-loadFiles-dc4c8e6: loadFiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 376
x-reqmd.symbol-kind: method
trace: []
```

loadFiles parses every .md file of a document, in name order. A file that
cannot be read or parsed is recorded as a parse error and left out of the
document; the rest of the tree is unaffected, so a cold start survives exactly
the failures an edit already survives.

#### IMP-workspace-loadFile-d7e64f1: loadFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 405
x-reqmd.symbol-kind: method
trace: []
```

loadFile reads, parses and projects one .md file. A failure is recorded as the
file's parse error and returned.

#### IMP-workspace-setParseError-e333b02: setParseError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 421
x-reqmd.symbol-kind: method
trace: []
```

setParseError records one file's failure. loadFiles runs on the parallel
per-directory workers, so every access to parseErrors takes its mutex.

#### IMP-workspace-dropParseError-5c2a465: dropParseError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 428
x-reqmd.symbol-kind: method
trace: []
```

dropParseError forgets one file's failure.

#### IMP-workspace-dropParseErrors-9bcd162: dropParseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 436
x-reqmd.symbol-kind: method
trace: []
```

dropParseErrors clears the recorded failures of one document directory, which
re-reading all of its files replaces.

#### IMP-workspace-project-0517cd4: project
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 449
x-reqmd.symbol-kind: method
trace: []
```

project reduces one file to its fact form with the pipeline's one file→facts
projection (parser.ProjectFile). Only the bytes and the place the result is
stored differ from what `check` streams.

#### IMP-workspace-assemble-69270ef: assemble
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 484
x-reqmd.symbol-kind: method
trace: []
```

assemble fills a document's header fields from its resident metadata: the
path and x-reqmd block, its schema's title and declared properties, and the
title of its first file. The requirements are not merged in — they stay in the
per-file facts.

#### IMP-workspace-FilterWarnings-a3ab780: FilterWarnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 502
x-reqmd.symbol-kind: method
trace: []
```

FilterWarnings returns the --relaxed-filter warnings produced when the
filter was compiled. The caller prints them once, as a cold check does.

#### IMP-workspace-compileFilter-a431bce: compileFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 507
x-reqmd.symbol-kind: method
trace: []
```

compileFilter compiles the --filter expression once, against the attributes
the schemas declare. The expression then runs per requirement in project,
while that requirement's attribute map is alive, so no later pass needs it.

#### IMP-workspace-relaxedWarnings-d375b3b: relaxedWarnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 533
x-reqmd.symbol-kind: method
trace: []
```

relaxedWarnings renders the --relaxed-filter warnings a cold run prints: one
per referenced name that is not declared in any schema.yaml, with the
requirements' own attributes settling whether it is undeclared-but-present
or unknown.

#### IMP-workspace-syncDisjoint-18dc070: syncDisjoint
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 556
x-reqmd.symbol-kind: method
trace: []
```

syncDisjoint recomputes the disjoint-check attribute set from the resident
schemas and reports whether it changed. A change invalidates every projected
fact, whose values were copied while the attribute map was alive.

#### IMP-workspace-loadResults-869ab6f: loadResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 566
x-reqmd.symbol-kind: method
trace: []
```

loadResults (re)loads ephemeral verification results.

#### IMP-workspace-Apply-9f58289: Apply
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 580
x-reqmd.symbol-kind: method
trace: []
```

Apply folds a debounced change set into the resident tree and re-checks.

#### IMP-workspace-reloadFile-f5970f8: reloadFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 677
x-reqmd.symbol-kind: method
trace: []
```

reloadFile re-reads one file, records a parse failure as a parse error (a
broken file must not kill the session) and splices it back into its document.
It reports whether the document's content changed. The hash is compared
before the file is parsed, so a duplicate watcher event or a content-identical
touch costs one read and nothing else.

#### IMP-workspace-reparseDoc-5a6a0a9: reparseDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 716
x-reqmd.symbol-kind: method
trace: []
```

reparseDoc re-reads and re-projects every file of a document. A schema change
invalidates each requirement's validation and every projected disjoint value,
and the attribute maps those came from are gone, so the document is re-parsed
rather than re-validated: a full re-read is exactly loadFiles.

#### IMP-workspace-removeFile-3c5fc85: removeFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 721
x-reqmd.symbol-kind: method
trace: []
```

removeFile drops a deleted file from its document. The caller reassembles.

#### IMP-workspace-isResultPath-85fd1b1: isResultPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 736
x-reqmd.symbol-kind: method
trace: []
```

isResultPath reports whether a path belongs to the ephemeral results layer
rather than to the spec tree: a results file itself, or any file under a
results directory. A single results file lives in one of the spec tree's own
directories, so containment is the only test that can be used here — matching
the whole parent directory would swallow every edit beside the file.

#### IMP-workspace-refresh-930e42a: refresh
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 749
x-reqmd.symbol-kind: method
trace: []
```

refresh rebuilds the filter set, the graph and the report. It is the only
place that knows the order of the passes, so `reqmd watch` and `serve` can
never drift from a cold `check` run.

#### IMP-workspace-buildGraph-62433ef: buildGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 801
x-reqmd.symbol-kind: method
trace: []
```

buildGraph rebuilds the whole graph from the resident facts. There is no
in-place patch: a linear rebuild cannot disagree with a cold run, and it is
the reason an edit may add, delete or rename a requirement freely.

The resident facts are the input, and Options.KeepTitles/KeepSourceRefs decide
what those facts carry for the graph to read.

#### IMP-workspace-docFacts-681697a: docFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 817
x-reqmd.symbol-kind: method
trace: []
```

docFacts projects the resident entries onto the graph's input form. The
per-file fact slices are shared, never copied: only the small document
records are assembled per refresh.
docFacts assembles the resident facts one document at a time. The slices are
fresh, so a caller may rewrite a file's requirement list without touching the
resident facts the graph is built from.

#### IMP-workspace-reportFacts-3799b30: reportFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 848
x-reqmd.symbol-kind: method
trace: []
```

reportFacts returns the facts the report is built from: the resident facts
with every declaration the --filter expression excluded dropped. That is the
view `check` reports from — it prunes the streamed facts the same way — so a
resident session renders the same rows as a cold run: a requirement row needs
a matching declaration in that document, not merely a matching ID somewhere.
The resident facts keep every declaration, because the graph resolves trace
references against the whole tree and detects duplicate IDs from it, so a
filtered session copies the matching declarations instead of pruning its own.

#### IMP-workspace-parseErrorList-04826c4: parseErrorList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 867
x-reqmd.symbol-kind: method
trace: []
```

parseErrorList lists the session's file-level parse errors in path order, so
the report is identical whatever order the edits arrived in.

### IMP-workspace-Open-5666d6c: Open
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 154
x-reqmd.symbol-kind: function
trace: []
```

Open loads the whole tree once and runs a full check. The returned Result
describes that cold run.

### IMP-workspace-FileHash-73e2bae: FileHash
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 199
x-reqmd.symbol-kind: type
trace: []
```

FileHash is one .md file and the hash of the bytes it had when the resident
state was built.

### IMP-workspace-parallelEntries-8c0d629: parallelEntries
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 312
x-reqmd.symbol-kind: function
trace: []
```

parallelEntries runs fn over entries on one worker pool, the same way
parser.Discover does, so a cold watch/serve start costs what a cold check
costs. The error reported is the first entry in walk order regardless of
completion order.

## internal/workspace/workspace\_test.go
### IMP-workspace-testSchema-68a3783: testSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: const
trace: []
```

### IMP-workspace-writeSpec-90da82c: writeSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: function
trace: []
```

writeSpec creates a two-document V-model: sys ← sw, one requirement each.

### IMP-workspace-write-5d8f29b: write
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 46
x-reqmd.symbol-kind: function
trace: []
```

### IMP-workspace-reportText-1321c7d: reportText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: function
trace: []
```

reportText renders a report through the streaming writer the check command
uses.

### IMP-workspace-freshReport-2ca3322: freshReport
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: function
trace: []
```

freshReport opens a brand-new workspace over the current on-disk state and
returns its formatted report, i.e. the answer a cold `reqmd check` gives.

### IMP-workspace-TestApply\_MatchesColdRun-b37a2f1: TestApply\_MatchesColdRun
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 82
x-reqmd.symbol-kind: function
trace: []
```

TestApply_MatchesColdRun is the soundness contract of an incremental watch:
after any edit, the resident report must be exactly what a fresh full run
produces. Incremental speed may never weaken a check.

### IMP-workspace-changedPaths-4543484: changedPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 179
x-reqmd.symbol-kind: function
trace: []
```

changedPaths lists every currently watched file in the tree, which is a
superset of what a watcher would report (Apply filters by content hash).

### IMP-workspace-TestApply\_NoOpTouchDoesNothing-7c9709e: TestApply\_NoOpTouchDoesNothing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 197
x-reqmd.symbol-kind: function
trace: []
```

TestApply_NoOpTouchDoesNothing pins the hash short-circuit: an editor touch
or a duplicate event must not re-parse or re-check anything.

### IMP-workspace-TestOpen\_OnlyTouchedFileIsReparsed-77da9dd: TestOpen\_OnlyTouchedFileIsReparsed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 220
x-reqmd.symbol-kind: function
trace: []
```

TestOpen_OnlyTouchedFileIsReparsed proves the per-file granularity: editing
one file of a document leaves the other file's parsed nodes untouched (same
pointer), so a large document does not pay for a full re-parse.

### IMP-workspace-TestWatch\_DeliversChangedPaths-996a41a: TestWatch\_DeliversChangedPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 247
x-reqmd.symbol-kind: function
trace: []
```

TestWatch_DeliversChangedPaths checks the watcher reports the file that
changed, including an atomic-save style write.

### IMP-workspace-TestApply\_ResultsChangeRebuildsVerdicts-601159f: TestApply\_ResultsChangeRebuildsVerdicts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 283
x-reqmd.symbol-kind: function
trace: []
```

TestApply_ResultsChangeRebuildsVerdicts checks that a changed results file
is re-read and re-synthesized.

### IMP-workspace-writeCTRF-42ef61c: writeCTRF
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 342
x-reqmd.symbol-kind: function
trace: []
```

writeCTRF writes a one-test CTRF report for SW-001 with the given status.

### IMP-workspace-hasCheck-0a6a8e4: hasCheck
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 351
x-reqmd.symbol-kind: function
trace: []
```

hasCheck reports whether a finding with the given code exists.

### IMP-workspace-TestApply\_AbsolutePaths-6c354f4: TestApply\_AbsolutePaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 362
x-reqmd.symbol-kind: function
trace: []
```

TestApply_RelativeRootSpelling checks that a change set with an absolute path
and a workspace opened with a relative root agree (paths are cleaned).

### IMP-workspace-TestResult\_CountsPass1AndParseErrors-e525da9: TestResult\_CountsPass1AndParseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 388
x-reqmd.symbol-kind: function
trace: []
```

TestResult_CountsPass1AndParseErrors pins the summary contract: a cycle that
reports findings must not print "0 errors". Pass 1 violations and parse
failures are errors in every other output, so they are errors here too.

### IMP-workspace-TestOpen\_IgnoreCodesDropsFindings-5a6f899: TestOpen\_IgnoreCodesDropsFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 406
x-reqmd.symbol-kind: function
trace: []
```

TestOpen_IgnoreCodesDropsFindings pins `watch --ignore`: a finding whose code
is ignored is gone from the report and the cycle counts, so strict no longer
fails on it — exactly what `check --ignore` does.

### IMP-workspace-TestApply\_ParseErrorKeepsSessionAlive-a80bcc5: TestApply\_ParseErrorKeepsSessionAlive
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 440
x-reqmd.symbol-kind: function
trace: []
```

TestApply_ParseErrorKeepsSessionAlive checks that a broken file does not stop
the session: the file's requirements disappear, the problem becomes a parse
error in the report, and the next cycle still runs (so `reqmd watch --json` emits
an event for the cycle instead of dying).

### IMP-workspace-TestOpen\_ParseErrorDoesNotAbortColdStart-7fd6188: TestOpen\_ParseErrorDoesNotAbortColdStart
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 480
x-reqmd.symbol-kind: function
trace: []
```

TestOpen_ParseErrorDoesNotAbortColdStart checks that a cold start survives the
files that do not read or parse, exactly as an edit does: `reqmd watch` and
`reqmd serve` would otherwise die on startup for the one error a live session
must survive, while a schema that fails to compile keeps them alive.

### IMP-workspace-TestOpen\_ParseErrorPerDocument-6e1d738: TestOpen\_ParseErrorPerDocument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 540
x-reqmd.symbol-kind: function
trace: []
```

TestOpen_ParseErrorPerDocument checks that every document reports its own
unparsable file: the per-directory workers run in parallel and write into the
same error set, so a lost or torn update would drop one document's row.

### IMP-workspace-fuzzReq-58c2fbf: fuzzReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 566
x-reqmd.symbol-kind: type
trace: []
```

--- randomized edit fuzz ------------------------------------------------//
The fuzz tree is an in-memory model rendered to disk, so a random edit is one
model change plus a re-render, and the watcher contract (report the changed
paths, deletions included) stays realistic.
fuzzReq is one requirement, rendered into its file's Markdown.

### IMP-workspace-fuzzFile-d3f5f37: fuzzFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 575
x-reqmd.symbol-kind: type
trace: []
```

fuzzFile is one .md file of a document, with its requirements in order.

#### IMP-workspace-markdown-5727e40: markdown
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 718
x-reqmd.symbol-kind: method
trace: []
```

markdown renders one file of the document.

### IMP-workspace-fuzzDoc-cef0679: fuzzDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 581
x-reqmd.symbol-kind: type
trace: []
```

fuzzDoc is one document directory of the fuzz tree.

#### IMP-workspace-schema-caa6654: schema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 690
x-reqmd.symbol-kind: method
trace: []
```

schema renders the document's schema.yaml.

### IMP-workspace-fuzzProperties-b8d99f8: fuzzProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 597
x-reqmd.symbol-kind: const
trace: []
```

fuzzProperties is the shared property block: every attribute the mutations
touch, declared so no run is dominated by undeclared-attribute noise.

### IMP-workspace-seedTree-86dfb71: seedTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 626
x-reqmd.symbol-kind: function
trace: []
```

seedTree is the fuzz start state: three linked layers with pins, a coverage
expectation, a suppression, a parked disposition, a broken ref and a
disjoint-attribute conflict — so every edit lands in a tree that already has
findings.

### IMP-workspace-flowList-83223cc: flowList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 682
x-reqmd.symbol-kind: function
trace: []
```

flowList renders a YAML flow sequence; an empty slice is the explicit `[]`
opt-out, which is not the same as an undeclared attribute.

### IMP-workspace-renderAttrs-90e8bf4: renderAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 743
x-reqmd.symbol-kind: function
trace: []
```

renderAttrs renders a reqmd block body in a stable (sorted-key) form.

### IMP-workspace-writeFuzzTree-0188f16: writeFuzzTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 767
x-reqmd.symbol-kind: function
trace: []
```

writeFuzzTree renders the model to root, writing only files whose content
changed. It returns every rendered path plus the paths that had to be deleted,
which is exactly a watcher's change batch.

### IMP-workspace-reqSlot-7b3a3e8: reqSlot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 813
x-reqmd.symbol-kind: type
trace: []
```

reqSlot locates one requirement in the model so a mutation can edit or drop
it in place.

### IMP-workspace-slots-b0e2629: slots
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 820
x-reqmd.symbol-kind: function
trace: []
```

slots flattens the model into requirement positions, in document/file order.

### IMP-workspace-mutateTree-a4f08ea: mutateTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 835
x-reqmd.symbol-kind: function
trace: []
```

mutateTree applies one random edit, of the kinds a developer actually makes:
attribute edits, prose edits, add, delete, rename, duplicate-ID promotion and
schema edits. It may also add or drop a whole file or document directory.

### IMP-workspace-TestApply\_FuzzMatchesColdCheck-b19e545: TestApply\_FuzzMatchesColdCheck
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 946
x-reqmd.symbol-kind: function
trace: []
```

TestApply_FuzzMatchesColdCheck is the soundness gate for the resident
workspace: after every random edit the rebuilt findings must be exactly what a
cold check of the same tree produces — same codes, messages, order and
counts. A single mismatch means `reqmd watch` can report a different truth
than `reqmd check`.

### IMP-workspace-TestOpen\_FilterScopesDuplicateIDSurvivor-8a01e88: TestOpen\_FilterScopesDuplicateIDSurvivor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1009
x-reqmd.symbol-kind: function
trace: []
```

TestOpen_FilterScopesDuplicateIDSurvivor pins the resident session to the same
filtered view a cold `check` computes. DUP-001 is declared twice — doc a's
High declaration first, doc b's Low one second — so the graph analyses doc a's
declaration only and the view is derived from that survivor, not from the
union of matching declarations. A filter matching only doc b drops the ID from
the graph's view entirely; a filter matching doc a keeps it and its findings.
Deriving the view from the union reported doc a's duplicate-id finding under a
row drawn from doc b, and made `reqmd watch` disagree with `reqmd check`.

### IMP-workspace-TestOpen\_FilterParity-2dffed2: TestOpen\_FilterParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1057
x-reqmd.symbol-kind: function
trace: []
```

TestOpen_FilterParity pins the --filter contract of the resident session: the
expression runs per requirement while its attribute map is still alive, the
relaxed warnings come out exactly as a cold whole-tree compile produces them,
and an expression that matches nothing scopes the graph to the empty set
instead of resetting to check-everything.

### IMP-workspace-TestApply\_ResultsFileInDocDirDoesNotShadowItsFiles-f5de2d8: TestApply\_ResultsFileInDocDirDoesNotShadowItsFiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1113
x-reqmd.symbol-kind: function
trace: []
```

TestApply_ResultsFileInDocDirDoesNotShadowItsFiles pins the results-path test:
a single results file lives inside one of the spec tree's own directories, so
matching the parent directory made every .md edit beside it a results-only
cycle that was never reloaded.

### IMP-workspace-nextChange-5b5009d: nextChange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1146
x-reqmd.symbol-kind: function
trace: []
```

nextChange waits for the next change batch the watcher delivers.

### IMP-workspace-waitRescan-3151041: waitRescan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1161
x-reqmd.symbol-kind: function
trace: []
```

waitRescan waits for a change batch that forces a rescan.

### IMP-workspace-applyUntilParity-f9a4bbd: applyUntilParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1182
x-reqmd.symbol-kind: function
trace: []
```

applyUntilParity applies change batches until the resident report equals a
cold run, and fails when it does not within the deadline. It is the
after-an-edit half of every watcher test.

### IMP-workspace-TestWatch\_PreExistingDirGainsSchema-08c2dc6: TestWatch\_PreExistingDirGainsSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1205
x-reqmd.symbol-kind: function
trace: []
```

TestWatch_PreExistingDirGainsSchema pins the watch set: fsnotify is per
directory, so a schema.yaml written into a directory that existed before the
session started is only seen when that directory is watched too — not just the
directories that were documents at startup.

### IMP-workspace-TestWatch\_DocumentDirectoryRenameStaysCurrent-3a0fdc9: TestWatch\_DocumentDirectoryRenameStaysCurrent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1237
x-reqmd.symbol-kind: function
trace: []
```

TestWatch_DocumentDirectoryRenameStaysCurrent pins the rescan the watcher
owes a renamed document directory: the rename delivers a directory event with
no file path of its own, so the pending rescan must be debounced and flushed
like any edit, and the watches must be re-aligned with the renamed tree. The
edit inside the renamed directory is the part that only the re-alignment can
see.

### IMP-workspace-TestWatch\_HiddenMarkdownIsWatched-b5bd185: TestWatch\_HiddenMarkdownIsWatched
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1267
x-reqmd.symbol-kind: function
trace: []
```

TestWatch_HiddenMarkdownIsWatched pins the ignore list: a leading dot is not
an editor artifact, and `.hidden.md` is a spec file for check, ls and export,
so the resident session must watch it like any other.

### IMP-workspace-TestIsIgnoredName\_OnlyEditorArtifacts-7249b68: TestIsIgnoredName\_OnlyEditorArtifacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1290
x-reqmd.symbol-kind: function
trace: []
```

TestIsIgnoredName_OnlyEditorArtifacts pins what the ignore list is for: the
temp and lock names an editor leaves in the same event batch as the real file.
A dotted name is not one of them.

