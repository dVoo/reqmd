# Package: workspace

<!-- reqmd: generated -->

## internal/workspace/schemadep\_test.go
### CODE-workspace-depBase-17cbc88: depBase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: const
trace: []
```

depBase is a vendored shared schema: composed through its canonical $id, so
its file is a compilation dependency of the document schema.

### CODE-workspace-depLeaf-c699105: depLeaf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: const
trace: []
```

depLeaf composes depBase and declares nothing of its own.

### CODE-workspace-writeDepSpec-f610853: writeDepSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: function
trace: []
```

writeDepSpec writes a one-document spec whose schema composes a vendored base
in .reqmd/schemas.

### CODE-workspace-TestApply\_VendoredBaseEditRecompiles-e8943ec: TestApply\_VendoredBaseEditRecompiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 53
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_VendoredBaseEditRecompiles: editing a composed base schema outside
the document directory invalidates the compiled schema, refreshes the property
projection and re-checks live — and the resident answer still equals a cold
run, which is the invariant that lets watch and serve be trusted.

### CODE-workspace-TestWatchRoots\_IncludesSchemaDirs-610e4db: TestWatchRoots\_IncludesSchemaDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-watchRoots-ed93090
```

TestWatchRoots_IncludesSchemaDirs pins the wiring `reqmd watch` and `serve`
rely on: the schema directories and a dependency's directory become watch
roots of their own, so an edit there is observed even when it lives inside
.reqmd or outside Root. The event-driven watcher works per directory, which is
why the dependency's parent is what is watched.

### CODE-workspace-staleSysSchema-76bc70d: staleSysSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 133
x-reqmd.symbol-kind: const
trace: []
```

staleBase is depBase with an x-reqmd-shaped identity of its own: the document
schema carries it, and a failed compile must drop it.

### CODE-workspace-staleSwSchema-7127b9c: staleSwSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 143
x-reqmd.symbol-kind: const
trace: []
```

### CODE-workspace-staleSysDoc-38e6e2c: staleSysDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 156
x-reqmd.symbol-kind: const
trace: []
```

### CODE-workspace-writeStaleSpec-975c697: writeStaleSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 166
x-reqmd.symbol-kind: function
trace: []
```

writeStaleSpec writes a two-document V-model whose software schema composes a
vendored base and carries the x-reqmd identity the coverage check reads.

### CODE-workspace-TestApply\_BrokenComposedSchemaDropsXReqmd-8f12522: TestApply\_BrokenComposedSchemaDropsXReqmd
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 181
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_BrokenComposedSchemaDropsXReqmd: a schema that compiled once and
then fails must not keep the previous x-reqmd block. Its document-id, level,
upstream sources and disjoint-check names drive findings, so a stale block
makes the resident report disagree with a cold run over the same tree.

### CODE-workspace-missingDepLeaf-d3d8e15: missingDepLeaf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 216
x-reqmd.symbol-kind: const
trace: []
```

missingDepLeaf composes a vendored schema that does not exist yet, which is
what a template looks like before the directory holding it appears.

### CODE-workspace-TestApply\_NewSchemaDirConvergesToColdCheck-be26e46: TestApply\_NewSchemaDirConvergesToColdCheck
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 231
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_NewSchemaDirConvergesToColdCheck: a schema directory that appears
while watching is only visible to a rebuilt registry. The resident report must
converge to a cold check without a restart, whatever the batch carries: the new
file's path, a bare rescan, or an edit somewhere else entirely — the last one is
what a .reqmd/schemas directory appearing under an existing .reqmd looks like,
because the tree walk never announces a hidden directory.

### CODE-workspace-writeMissingDepSpec-4a6d215: writeMissingDepSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 284
x-reqmd.symbol-kind: function
trace: []
```

writeMissingDepSpec writes a one-document spec whose schema composes a vendored
base that does not exist yet, so nothing it declares can fail for a reason other
than the missing schema directory.

### CODE-workspace-TestWatch\_SchemaDirAboveTheRootAppears-e2a5f20: TestWatch\_SchemaDirAboveTheRootAppears
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 300
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Watch-f24549f
```

TestWatch_SchemaDirAboveTheRootAppears: the vendored directory the upward
discovery walk would find is created above the watched root, while the session
runs. Nothing in the watched tree reports it — the directory, the schema inside
it and the .reqmd holding it are all outside the root — so the session watches
the ancestor chain one directory at a time for exactly this, and the batch it
flushes makes the registry's directory set re-read. Without it the resident
report stays at the parse error a cold check no longer has.

### CODE-workspace-TestWatch\_SchemaDirUnderAnExistingReqmdAppears-f500dbf: TestWatch\_SchemaDirUnderAnExistingReqmdAppears
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 331
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Watch-f24549f
```

TestWatch_SchemaDirUnderAnExistingReqmdAppears: the .reqmd directory above the
root already exists, and only its schemas/ is created mid-session. The tree walk
installs no watch inside a hidden directory, so nothing would announce it — the
.reqmd itself is watched for this, and every applied batch re-states the
registry's directory set so a missed event cannot leave a stale registry.

### CODE-workspace-repointedLeaf-c4aff00: repointedLeaf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 362
x-reqmd.symbol-kind: function
trace: []
```

repointedLeaf composes a vendored base by relative ref, which is how a
template names a shared schema that is not addressable by $id.

### CODE-workspace-repointedBase-3d40df5: repointedBase
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 373
x-reqmd.symbol-kind: const
trace: []
```

### CODE-workspace-TestApply\_RepointedDependencyFollowsTheWatch-6feb26a: TestApply\_RepointedDependencyFollowsTheWatch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 386
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_RepointedDependencyFollowsTheWatch: repointing a schema at another
vendored directory moves the compilation's dependency set, so the watch roots
have to follow it. Otherwise an edit in the newly referenced directory is never
observed and the resident report stays stale while a cold check fails.

### CODE-workspace-TestApply\_RelativeRootAndSchemaDirReloads-4bd2bfe: TestApply\_RelativeRootAndSchemaDirReloads
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 436
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_RelativeRootAndSchemaDirReloads pins that one spelling governs the
resident session: with Root "." and SchemaDirs "./schemas", an edit event for
the dependency (spelled the way a relative watcher root reports it) must be
recognised as a schema change and recompile the document, exactly as
`reqmd watch <abs>` does.

### CODE-workspace-filterBrokenLeaf-12478e3: filterBrokenLeaf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 474
x-reqmd.symbol-kind: const
trace: []
```

filterBrokenLeaf composes a vendored base that does not exist yet: the document
schema starts out uncompilable, which is what makes --filter compile
permissively at startup.

### CODE-workspace-filterBaseWithoutNosuch-c87eac1: filterBaseWithoutNosuch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 486
x-reqmd.symbol-kind: const
trace: []
```

filterBaseWithoutNosuch is the repaired base without the attribute the filter
names, so repairing the $ref turns the permissive filter compile into a strict
one that fails.

### CODE-workspace-filterLeafWithNosuch-d18cdfe: filterLeafWithNosuch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 498
x-reqmd.symbol-kind: const
trace: []
```

filterLeafWithNosuch is the leaf schema declaring the attribute the filter
names: that edit repairs a filter compile failure mid-session, from the
document's own schema rather than from a vendored dependency.

### CODE-workspace-filterHardwareSchema-bcd8a15: filterHardwareSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 513
x-reqmd.symbol-kind: const
trace: []
```

filterHardwareSchema is a second document, discovered by the same cycle that
repairs the composed base. It is the directory a failed cycle stages and a
later successful one must load.

### CODE-workspace-TestApply\_FailedCycleReportsNothingAndConverges-6ff30c3: TestApply\_FailedCycleReportsNothingAndConverges
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/schemadep_test.go
x-reqmd.source-line: 530
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_FailedCycleReportsNothingAndConverges is the resident-session
contract for a cycle that cannot be applied: the session stays alive, the
report and its counts stay at the last successful cycle (no unfiltered answer,
no half-applied tree), and once the cause is fixed the next cycle produces the
report and requirement counts a cold run over the same tree produces —
including the document directory the failed cycle discovered.

The filter is the cause: while the schema is broken the filter compiles
permissively (the schema error already decides the exit code), and repairing
the $ref turns "nosuch" into an unknown attribute the strict compile rejects.

## internal/workspace/watcher.go
### CODE-workspace-PollInterval-380daec: PollInterval
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 20
x-reqmd.symbol-kind: const
trace: []
```

PollInterval is the fallback scan interval used when the platform watcher is
unavailable (inotify limits, unsupported filesystems).

### CODE-workspace-WatchOptions-87696db: WatchOptions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: type
trace: []
```

WatchOptions configures a filesystem watch.

### CODE-workspace-errWatcherUnavailable-e17cd71: errWatcherUnavailable
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: var
trace: []
```

errWatcherUnavailable reports that fsnotify could not be used.

### CODE-workspace-Watch-f24549f: Watch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: function
trace: []
```

Watch observes the spec tree and the verification-results directories and
delivers debounced batches of changed paths until ctx is done. The channel
is closed on return.

The paths are hints, not facts: the consumer stats and hashes each one, so
an atomic editor save (write temp, rename over the target), a deletion, a
duplicate event and a plain touch all resolve to the right minimal work.

### CODE-workspace-watcherInstallTimeout-b0a8242: watcherInstallTimeout
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 92
x-reqmd.symbol-kind: const
trace: []
```

watcherInstallTimeout bounds how long Watch waits for the platform watcher to
be installed before handing the channel back.

### CODE-workspace-watchFsnotify-10935e1: watchFsnotify
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 95
x-reqmd.symbol-kind: function
trace: []
```

watchFsnotify is the event-driven implementation.

### CODE-workspace-watchTree-ebdfdc3: watchTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 280
x-reqmd.symbol-kind: function
trace: []
```

watchTree adds dir and every directory below it to the watcher. fsnotify is
per directory, not recursive, and the tree keeps directories that are not
documents yet: a schema.yaml written into one of them turns it into a
document, and no watch on that directory would mean no event at all.

Hidden directories are skipped: a check never reads a document out of VCS or
tool metadata, and watching a .git tree costs thousands of watches.

### CODE-workspace-syncWatches-70edb9e: syncWatches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 299
x-reqmd.symbol-kind: function
trace: []
```

syncWatches makes the installed watches match the tree on disk: every
directory below the watched roots is watched, every .reqmd directory the schema
discovery walk passes and the directory that would hold it are watched one at a
time, and the watch on a directory that no longer exists is dropped. It runs at
startup and again before every rescan is delivered, because a rescan is exactly
the moment the tree's shape changed.

### CODE-workspace-containsAbs-07925bb: containsAbs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 351
x-reqmd.symbol-kind: function
trace: []
```

containsAbs reports whether dir is one of paths, comparing absolute forms: the
session's roots are spelled the way the invocation gave them, while the
discovery chain is always absolute.

### CODE-workspace-reqmdDirName-27b8317: reqmdDirName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 365
x-reqmd.symbol-kind: const
trace: []
```

reqmdDirName is the metadata directory name schema auto-discovery looks for,
upwards from the root.

### CODE-workspace-reqmdChain-ebef97e: reqmdChain
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 369
x-reqmd.symbol-kind: function
trace: []
```

reqmdChain lists every .reqmd directory the schema discovery walk passes for
opts.Root, nearest first, whether or not it exists.

### CODE-workspace-walkTree-a316f2d: walkTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 381
x-reqmd.symbol-kind: function
trace: []
```

walkTree walks one watched tree, calling fn for every directory and file that
can affect a check. A directory that cannot be read is skipped: a single
permission problem must not make the whole tree unwatchable.

### CODE-workspace-watchRewatchInterval-eda87a8: watchRewatchInterval
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 399
x-reqmd.symbol-kind: const
trace: []
```

watchRewatchInterval is how often the extra roots are re-read from the
session: a dependency directory first introduced into an unwatched directory
cannot report its own creation, so only the session can name it.

### CODE-workspace-watchRoots-ed93090: watchRoots
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 404
x-reqmd.symbol-kind: function
trace: []
```

watchRoots returns the roots whose directory trees are watched: the spec tree,
each results path (the directory itself, or the one holding a single results
file), and every extra directory a schema resolution depends on.

### CODE-workspace-extraRoots-a5929f7: extraRoots
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 429
x-reqmd.symbol-kind: function
trace: []
```

extraRoots returns the session's schema directories as they are now.

### CODE-workspace-rewatchExtra-4332376: rewatchExtra
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 439
x-reqmd.symbol-kind: function
trace: []
```

rewatchExtra installs the watch on every extra root the session needs now, so
a dependency directory that joined the compilation after the watches were
installed is picked up without a restart.

### CODE-workspace-rootNameSet-b55892d: rootNameSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 450
x-reqmd.symbol-kind: function
trace: []
```

rootNameSet is the watched root paths as spelled, so an event naming a root
is not mistaken for an unrelated entry in its parent's chain watch.

### CODE-workspace-isDir-3370a3b: isDir
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 460
x-reqmd.symbol-kind: function
trace: []
```

isDir reports whether path exists and is a directory.

### CODE-workspace-watchPolling-e74336a: watchPolling
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 467
x-reqmd.symbol-kind: function
trace: []
```

watchPolling is the fallback implementation: it compares modification times
and reports the exact paths that changed instead of forcing a full rebuild.

### CODE-workspace-snapshotMtimes-20855a7: snapshotMtimes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 507
x-reqmd.symbol-kind: function
trace: []
```

snapshotMtimes records the modification time of every watched file.

### CODE-workspace-isWatchedExtension-20b84bf: isWatchedExtension
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 528
x-reqmd.symbol-kind: function
trace: []
```

isWatchedExtension reports whether a file name can affect a check: Markdown
and schema files in the spec tree, JSON/Markdown in a results tree (CTRF
reports and manual result documents).

### CODE-workspace-isIgnoredName-a6dd125: isIgnoredName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/watcher.go
x-reqmd.source-line: 542
x-reqmd.symbol-kind: function
trace: []
```

isIgnoredName reports editor scratch and backup files that must never
trigger a re-check: atomic saves write a temp file and rename it over the
target, so the temp name appears in the same event batch as the real file.

A leading dot is not one of them: `.hidden.md` is a spec file like any other
for `check`, `ls` and `export`, so the resident session must watch it too.

## internal/workspace/workspace.go
### CODE-workspace-Options-58577d2: Options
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

### CODE-workspace-FileEntry-e5ad2b2: FileEntry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 64
x-reqmd.symbol-kind: type
trace: []
```

FileEntry is one .md file of a document directory.

### CODE-workspace-DocEntry-05d4a0a: DocEntry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 82
x-reqmd.symbol-kind: type
trace: []
```

DocEntry is one document directory: its schema and its files.

#### CODE-workspace-drop-91fdcdf: drop
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 100
x-reqmd.symbol-kind: method
trace: []
```

drop releases a document's file facts: the files are re-parsed on the next
load pass.

### CODE-workspace-ChangeSet-199e0d4: ChangeSet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 109
x-reqmd.symbol-kind: type
trace: []
```

ChangeSet is a debounced batch of paths that changed on disk. Apply treats
the paths as hints: each one is stat'ed and hashed, so a vanished file, a
schema edit and a touch all resolve to the right minimal work.

### CODE-workspace-Result-3773c95: Result
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 118
x-reqmd.symbol-kind: type
trace: []
```

Result summarises one update.

### CODE-workspace-Workspace-e930c29: Workspace
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: type
trace: []
```

Workspace is a resident spec tree plus its last check result.

#### CODE-workspace-Report-f52dff9: Report
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 209
x-reqmd.symbol-kind: method
trace: []
```

Report returns the latest check report. It is rebuilt by every Apply.

#### CODE-workspace-Documents-5d03403: Documents
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 215
x-reqmd.symbol-kind: method
trace: []
```

Documents returns the authored documents in directory order. The synthetic
results document is not included. The documents carry no content tree: the
check reads the per-file facts and `serve` re-reads a document's own files on
demand.

#### CODE-workspace-DocEntry-d494b4d: DocEntry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 226
x-reqmd.symbol-kind: method
trace: []
```

DocEntry returns the resident document for a directory, or nil.

#### CODE-workspace-FileHashes-ade6549: FileHashes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 238
x-reqmd.symbol-kind: method
trace: []
```

FileHashes returns every document's .md files and content hashes in document
order, as a copy. A caller that renders prose on demand compares what it reads
against these, so it never serves text newer than the graph it renders with.

#### CODE-workspace-Graph-008ae95: Graph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 257
x-reqmd.symbol-kind: method
trace: []
```

Graph returns the graph built by the last check.

#### CODE-workspace-CheckResults-7e2e641: CheckResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 260
x-reqmd.symbol-kind: method
trace: []
```

CheckResults returns the findings of the last check.

#### CODE-workspace-allDocs-be6818d: allDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 263
x-reqmd.symbol-kind: method
trace: []
```

allDocs lists the resident documents in directory order.

#### CODE-workspace-schemaDocs-cbc797f: schemaDocs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 276
x-reqmd.symbol-kind: method
trace: []
```

schemaDocs projects the resident schemas onto the document shape the shared
attribute-set helpers expect. It is what keeps the filter's declared
attributes and the disjoint-check set identical to a cold run's.

#### CODE-workspace-discover-5464494: discover
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 292
x-reqmd.symbol-kind: method
trace: []
```

discover (re)builds the document directory list, loads the schemas of the
documents that are new on disk, drops the ones that vanished and then parses
the files that have no facts yet. staleAll re-parses every resident document,
which is what a changed projection set requires.

#### CODE-workspace-loadSchema-aaecda0: loadSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 381
x-reqmd.symbol-kind: method
trace: []
```

loadSchema reads and compiles a document's schema.yaml. A schema that cannot
be read or parsed is recorded as the document's compile failure instead of
killing the session: there is nothing to validate its requirements against, so
they are reported unvalidated and stay out of the counts, exactly as for a
schema that does not compile.

#### CODE-workspace-schemaLoadFailed-4a2cf79: schemaLoadFailed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 412
x-reqmd.symbol-kind: method
trace: []
```

schemaLoadFailed records a schema that could not be read or parsed. The
document keeps listing its requirement rows, all unvalidated.

#### CODE-workspace-schemaBroken-f00c58d: schemaBroken
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 426
x-reqmd.symbol-kind: method
trace: []
```

schemaBroken reports whether any resident document's schema failed to load or
compile. Such a document has no dependency list — a compile that never got as
far as resolving a ref records none — so a file an event names cannot be
attributed to it by path; only the failure itself says a recompile is needed.

#### CODE-workspace-rebuildRegistry-5ea0045: rebuildRegistry
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 433
x-reqmd.symbol-kind: method
trace: []
```

rebuildRegistry re-indexes the invocation's schema directories. Watch and
serve call it when a vendored schema or a schema directory changed, so a new
or edited $id resolves before the affected schemas are recompiled.

#### CODE-workspace-reloadSchemas-7d1d3be: reloadSchemas
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 447
x-reqmd.symbol-kind: method
trace: []
```

reloadSchemas recompiles every resident document's schema after the registry
or a dependency changed, and forgets the compiled --filter: the declared
attribute set it was checked against may have moved with the schema.
schema.Compile re-hashes every dependency, so a cached compilation is only
reused when the bytes it loaded are still the same.

#### CODE-workspace-schemaDirStamp-5c7a16e: schemaDirStamp
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 462
x-reqmd.symbol-kind: method
trace: []
```

schemaDirStamp lists the directories a registry rebuild would index: the
configured ones and every .reqmd/schemas directory the upward walk passes that
exists. It is stat-only, which is what makes it cheap enough for every applied
batch — and that is what indexes a schema directory appearing where no watch
can announce it, without a tree walk per batch.

#### CODE-workspace-WatchDirs-05a6972: WatchDirs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 476
x-reqmd.symbol-kind: method
trace: []
```

WatchDirs lists the directories a resident session must also watch: the
schema registry's directories and the directory of every compiled schema
dependency. They may live outside Root, inside .reqmd, or in another project.

#### CODE-workspace-isSchemaPath-f6b378b: isSchemaPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 538
x-reqmd.symbol-kind: method
trace: []
```

isSchemaPath reports whether path can only affect schema compilation: a
dependency of a compiled schema (in the broken-schema case the file a relative
$ref names), or a file inside a schema registry directory.

#### CODE-workspace-loadFiles-dc4c8e6: loadFiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 577
x-reqmd.symbol-kind: method
trace: []
```

loadFiles parses every .md file of a document, in name order. A file that
cannot be read or parsed is recorded as a parse error and left out of the
document; the rest of the tree is unaffected, so a cold start survives exactly
the failures an edit already survives.

#### CODE-workspace-loadFile-d7e64f1: loadFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 606
x-reqmd.symbol-kind: method
trace: []
```

loadFile reads, parses and projects one .md file. A failure is recorded as the
file's parse error and returned.

#### CODE-workspace-setParseError-e333b02: setParseError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 622
x-reqmd.symbol-kind: method
trace: []
```

setParseError records one file's failure. loadFiles runs on the parallel
per-directory workers, so every access to parseErrors takes its mutex.

#### CODE-workspace-dropParseError-5c2a465: dropParseError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 629
x-reqmd.symbol-kind: method
trace: []
```

dropParseError forgets one file's failure.

#### CODE-workspace-dropParseErrors-9bcd162: dropParseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 637
x-reqmd.symbol-kind: method
trace: []
```

dropParseErrors clears the recorded failures of one document directory, which
re-reading all of its files replaces.

#### CODE-workspace-project-0517cd4: project
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 650
x-reqmd.symbol-kind: method
trace: []
```

project reduces one file to its fact form with the pipeline's one file→facts
projection (parser.ProjectFile). Only the bytes and the place the result is
stored differ from what `check` streams.

#### CODE-workspace-assemble-69270ef: assemble
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 685
x-reqmd.symbol-kind: method
trace: []
```

assemble fills a document's header fields from its resident metadata: the
path and x-reqmd block, its schema's title and declared properties, and the
title of its first file. The requirements are not merged in — they stay in the
per-file facts.

#### CODE-workspace-FilterWarnings-a3ab780: FilterWarnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 703
x-reqmd.symbol-kind: method
trace: []
```

FilterWarnings returns the --relaxed-filter warnings produced when the
filter was compiled. The caller prints them once, as a cold check does.

#### CODE-workspace-compiledFilter-66f0cea: compiledFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 707
x-reqmd.symbol-kind: method
trace: []
```

compiledFilter is the resident --filter expression, nil when no filter is
active. It is read on every projection, so it has one accessor.

#### CODE-workspace-compileFilter-a431bce: compileFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 722
x-reqmd.symbol-kind: method
trace: []
```

compileFilter compiles the --filter expression once, against the attributes
the schemas declare. The expression then runs per requirement in project,
while that requirement's attribute map is alive, so no later pass needs it.

filterCompiled is only set by a compile that succeeded: a session that cannot
evaluate its filter must not evaluate unfiltered, so every cycle retries this
(see Apply) until it succeeds. A failed compile also drops the previous
filter, which was checked against a schema picture that has since moved.

#### CODE-workspace-relaxedWarnings-d375b3b: relaxedWarnings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 750
x-reqmd.symbol-kind: method
trace: []
```

relaxedWarnings renders the --relaxed-filter warnings a cold run prints: one
per referenced name that is not declared in any schema.yaml, with the
requirements' own attributes settling whether it is undeclared-but-present
or unknown.

#### CODE-workspace-syncDisjoint-18dc070: syncDisjoint
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 775
x-reqmd.symbol-kind: method
trace: []
```

syncDisjoint recomputes the disjoint-check attribute set from the resident
schemas, rejects a set the schemas cannot support, and reports whether it
changed. A change invalidates every projected fact, whose values were copied
while the attribute map was alive.

#### CODE-workspace-loadResults-869ab6f: loadResults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 803
x-reqmd.symbol-kind: method
trace: []
```

loadResults (re)loads ephemeral verification results.

#### CODE-workspace-Apply-9f58289: Apply
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 826
x-reqmd.symbol-kind: method
trace: []
```

Apply folds a debounced change set into the resident tree and re-checks.

A cycle that fails leaves the report and the snapshot exactly as the last
successful cycle produced them and reports the error to the caller, which is
what keeps a resident session honest: it never reports a tree it could not
check, and it stays alive for the next edit. It also marks the session dirty,
so the next cycle re-reads the tree (discover with staleAll) instead of
patching a half-applied state: that is what loads a document directory a
failed cycle had already staged, and what makes the next successful cycle
produce the report a cold run over the same tree produces.

#### CODE-workspace-apply-7e03029: apply
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 834
x-reqmd.symbol-kind: method
trace: []
```

apply is Apply's body: one cycle, with no promise about the state it leaves
behind when it fails (Apply owns that promise).

#### CODE-workspace-reloadFile-f5970f8: reloadFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 985
x-reqmd.symbol-kind: method
trace: []
```

reloadFile re-reads one file, records a parse failure as a parse error (a
broken file must not kill the session) and splices it back into its document.
It reports whether the document's content changed. The hash is compared
before the file is parsed, so a duplicate watcher event or a content-identical
touch costs one read and nothing else.

#### CODE-workspace-removeFile-3c5fc85: removeFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 1021
x-reqmd.symbol-kind: method
trace: []
```

removeFile drops a deleted file from its document. The caller reassembles.

#### CODE-workspace-isResultPath-85fd1b1: isResultPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 1036
x-reqmd.symbol-kind: method
trace: []
```

isResultPath reports whether a path belongs to the ephemeral results layer
rather than to the spec tree: a results file itself, or any file under a
results directory. A single results file lives in one of the spec tree's own
directories, so containment is the only test that can be used here — matching
the whole parent directory would swallow every edit beside the file.

#### CODE-workspace-refresh-930e42a: refresh
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 1049
x-reqmd.symbol-kind: method
trace: []
```

refresh rebuilds the filter set, the graph and the report. It is the only
place that knows the order of the passes, so `reqmd watch` and `serve` can
never drift from a cold `check` run.

#### CODE-workspace-buildGraph-62433ef: buildGraph
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 1101
x-reqmd.symbol-kind: method
trace: []
```

buildGraph rebuilds the whole graph from the resident facts. There is no
in-place patch: a linear rebuild cannot disagree with a cold run, and it is
the reason an edit may add, delete or rename a requirement freely.

The resident facts are the input, and Options.KeepTitles/KeepSourceRefs decide
what those facts carry for the graph to read.

#### CODE-workspace-docFacts-681697a: docFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 1114
x-reqmd.symbol-kind: method
trace: []
```

docFacts assembles the resident facts one document at a time. The slices are
fresh, so a caller may rewrite a file's requirement list without touching the
resident facts the graph is built from.

#### CODE-workspace-reportFacts-3799b30: reportFacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 1145
x-reqmd.symbol-kind: method
trace: []
```

reportFacts returns the facts the report is built from: the resident facts
with every declaration the --filter expression excluded dropped. That is the
view `check` reports from — it prunes the streamed facts the same way — so a
resident session renders the same rows as a cold run: a requirement row needs
a matching declaration in that document, not merely a matching ID somewhere.
The resident facts keep every declaration, because the graph resolves trace
references against the whole tree and detects duplicate IDs from it, so the
prune runs on a cloned requirement list and never edits the resident one.

#### CODE-workspace-parseErrorList-04826c4: parseErrorList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 1164
x-reqmd.symbol-kind: method
trace: []
```

parseErrorList lists the session's file-level parse errors in path order, so
the report is identical whatever order the edits arrived in.

### CODE-workspace-Open-5666d6c: Open
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 173
x-reqmd.symbol-kind: function
trace: []
```

Open loads the whole tree once and runs a full check. The returned Result
describes that cold run.

### CODE-workspace-FileHash-73e2bae: FileHash
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 230
x-reqmd.symbol-kind: type
trace: []
```

FileHash is one .md file and the hash of the bytes it had when the resident
state was built.

### CODE-workspace-parallelEntries-8c0d629: parallelEntries
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 351
x-reqmd.symbol-kind: function
trace: []
```

parallelEntries runs fn over entries on one worker pool, the same way
parser.Discover does, so a cold watch/serve start costs what a cold check
costs. The error reported is the first entry in walk order regardless of
completion order.

### CODE-workspace-absPath-97923c3: absPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 499
x-reqmd.symbol-kind: function
trace: []
```

absPath renders p absolute, unchanged when it cannot be resolved. It is what
Open applies once to Root, SchemaDirs and ResultsPaths.

### CODE-workspace-absolutePaths-4389b13: absolutePaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 512
x-reqmd.symbol-kind: function
trace: []
```

absolutePaths renders every path of a copy of paths absolute, so the caller's
slice is never written through.

### CODE-workspace-canonicalPath-d44b25d: canonicalPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 527
x-reqmd.symbol-kind: function
trace: []
```

canonicalPath is the spelling a path comparison uses: absolute with symlinks
resolved. A path that cannot be resolved falls back to its cleaned absolute
form, because a comparison still has to answer and the read that follows
reports the real failure.

### CODE-workspace-withinPath-f251b2c: withinPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 560
x-reqmd.symbol-kind: function
trace: []
```

withinPath reports whether p is dir itself or below it, comparing canonical
forms so `./schemas/x.yaml` and `/abs/schemas/x.yaml` agree.

### CODE-workspace-isReqmdPath-469e056: isReqmdPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace.go
x-reqmd.source-line: 569
x-reqmd.symbol-kind: function
trace: []
```

isReqmdPath reports whether path lies inside a .reqmd metadata directory,
which is where an auto-discovered schema registry lives. Such a path settles
no document, but it can add the schema directory a leaf's ref needs, so the
registry has to be rebuilt before the next recompile.

## internal/workspace/workspace\_test.go
### CODE-workspace-testSchema-68a3783: testSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: const
trace: []
```

### CODE-workspace-writeSpec-90da82c: writeSpec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 36
x-reqmd.symbol-kind: function
trace: []
```

writeSpec creates a two-document V-model: sys ← sw, one requirement each.

### CODE-workspace-write-5d8f29b: write
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 46
x-reqmd.symbol-kind: function
trace: []
```

### CODE-workspace-reportText-1321c7d: reportText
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

### CODE-workspace-freshReport-2ca3322: freshReport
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

### CODE-workspace-TestApply\_MatchesColdRun-b37a2f1: TestApply\_MatchesColdRun
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 82
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_MatchesColdRun is the soundness contract of an incremental watch:
after any edit, the resident report must be exactly what a fresh full run
produces. Incremental speed may never weaken a check.

### CODE-workspace-changedPaths-4543484: changedPaths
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

### CODE-workspace-TestApply\_NoOpTouchDoesNothing-7c9709e: TestApply\_NoOpTouchDoesNothing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 197
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_NoOpTouchDoesNothing pins the hash short-circuit: an editor touch
or a duplicate event must not re-parse or re-check anything.

### CODE-workspace-TestApply\_SchemaEditInvalidatesDisjointCheck-0bcf2f4: TestApply\_SchemaEditInvalidatesDisjointCheck
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 222
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_SchemaEditInvalidatesDisjointCheck: a resident session that already
carries a disjoint-check set must re-validate it even though the set itself did
not change. Editing schema.yaml so the attribute is gone or no longer an array
used to hit syncDisjoint's unchanged-set early return, so watch/serve stayed
green on a tree a cold check rejects.

### CODE-workspace-TestOpen\_OnlyTouchedFileIsReparsed-77da9dd: TestOpen\_OnlyTouchedFileIsReparsed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 281
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Open-5666d6c
```

TestOpen_OnlyTouchedFileIsReparsed proves the per-file granularity: editing
one file of a document leaves the other file's parsed nodes untouched (same
pointer), so a large document does not pay for a full re-parse.

### CODE-workspace-TestWatch\_DeliversChangedPaths-996a41a: TestWatch\_DeliversChangedPaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 308
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Watch-f24549f
```

TestWatch_DeliversChangedPaths checks the watcher reports the file that
changed, including an atomic-save style write.

### CODE-workspace-TestApply\_ResultsChangeRebuildsVerdicts-601159f: TestApply\_ResultsChangeRebuildsVerdicts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 344
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_ResultsChangeRebuildsVerdicts checks that a changed results file
is re-read and re-synthesized.

### CODE-workspace-writeCTRF-42ef61c: writeCTRF
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SW-001
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 403
x-reqmd.symbol-kind: function
trace: []
```

writeCTRF writes a one-test CTRF report for SW-001 with the given status.

### CODE-workspace-hasCheck-0a6a8e4: hasCheck
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 412
x-reqmd.symbol-kind: function
trace: []
```

hasCheck reports whether a finding with the given code exists.

### CODE-workspace-TestApply\_AbsolutePaths-6c354f4: TestApply\_AbsolutePaths
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 423
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_RelativeRootSpelling checks that a change set with an absolute path
and a workspace opened with a relative root agree (paths are cleaned).

### CODE-workspace-TestResult\_CountsPass1AndParseErrors-e525da9: TestResult\_CountsPass1AndParseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 449
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Result-3773c95
```

TestResult_CountsPass1AndParseErrors pins the summary contract: a cycle that
reports findings must not print "0 errors". Pass 1 violations and parse
failures are errors in every other output, so they are errors here too.

### CODE-workspace-TestOpen\_IgnoreCodesDropsFindings-5a6f899: TestOpen\_IgnoreCodesDropsFindings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 467
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Open-5666d6c
```

TestOpen_IgnoreCodesDropsFindings pins `watch --ignore`: a finding whose code
is ignored is gone from the report and the cycle counts, so strict no longer
fails on it — exactly what `check --ignore` does.

### CODE-workspace-TestApply\_ParseErrorKeepsSessionAlive-a80bcc5: TestApply\_ParseErrorKeepsSessionAlive
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 501
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_ParseErrorKeepsSessionAlive checks that a broken file does not stop
the session: the file's requirements disappear, the problem becomes a parse
error in the report, and the next cycle still runs (so `reqmd watch --json` emits
an event for the cycle instead of dying).

### CODE-workspace-TestOpen\_ParseErrorDoesNotAbortColdStart-7fd6188: TestOpen\_ParseErrorDoesNotAbortColdStart
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 541
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Open-5666d6c
```

TestOpen_ParseErrorDoesNotAbortColdStart checks that a cold start survives the
files that do not read or parse, exactly as an edit does: `reqmd watch` and
`reqmd serve` would otherwise die on startup for the one error a live session
must survive, while a schema that fails to compile keeps them alive.

### CODE-workspace-TestOpen\_ParseErrorPerDocument-6e1d738: TestOpen\_ParseErrorPerDocument
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 601
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Open-5666d6c
```

TestOpen_ParseErrorPerDocument checks that every document reports its own
unparsable file: the per-directory workers run in parallel and write into the
same error set, so a lost or torn update would drop one document's row.

### CODE-workspace-fuzzReq-58c2fbf: fuzzReq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 628
x-reqmd.symbol-kind: type
trace: []
```

--- randomized edit fuzz ------------------------------------------------

The fuzz tree is an in-memory model rendered to disk, so a random edit is one
model change plus a re-render, and the watcher contract (report the changed
paths, deletions included) stays realistic.
fuzzReq is one requirement, rendered into its file's Markdown.

### CODE-workspace-fuzzFile-d3f5f37: fuzzFile
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 637
x-reqmd.symbol-kind: type
trace: []
```

fuzzFile is one .md file of a document, with its requirements in order.

#### CODE-workspace-markdown-5727e40: markdown
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 770
x-reqmd.symbol-kind: method
trace: []
```

markdown renders one file of the document.

### CODE-workspace-fuzzDoc-cef0679: fuzzDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 643
x-reqmd.symbol-kind: type
trace: []
```

fuzzDoc is one document directory of the fuzz tree.

#### CODE-workspace-schema-caa6654: schema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 742
x-reqmd.symbol-kind: method
trace: []
```

schema renders the document's schema.yaml.

### CODE-workspace-fuzzProperties-b8d99f8: fuzzProperties
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 661
x-reqmd.symbol-kind: const
trace: []
```

fuzzProperties is the shared property block: every attribute the mutations
touch, declared so no run is dominated by undeclared-attribute noise. The
built-in attributes (status, trace, version, ...) are injected by Compile and
must not be redeclared here: a schema that redeclares one does not compile.

### CODE-workspace-seedTree-86dfb71: seedTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 678
x-reqmd.symbol-kind: function
trace: []
```

seedTree is the fuzz start state: three linked layers with pins, a coverage
expectation, a suppression, a parked disposition, a broken ref and a
disjoint-attribute conflict — so every edit lands in a tree that already has
findings.

### CODE-workspace-flowList-83223cc: flowList
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 734
x-reqmd.symbol-kind: function
trace: []
```

flowList renders a YAML flow sequence; an empty slice is the explicit `[]`
opt-out, which is not the same as an undeclared attribute.

### CODE-workspace-renderAttrs-90e8bf4: renderAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 795
x-reqmd.symbol-kind: function
trace: []
```

renderAttrs renders a reqmd block body in a stable (sorted-key) form.

### CODE-workspace-writeFuzzTree-0188f16: writeFuzzTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 819
x-reqmd.symbol-kind: function
trace: []
```

writeFuzzTree renders the model to root, writing only files whose content
changed. It returns every rendered path plus the paths that had to be deleted,
which is exactly a watcher's change batch.

### CODE-workspace-reqSlot-7b3a3e8: reqSlot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 865
x-reqmd.symbol-kind: type
trace: []
```

reqSlot locates one requirement in the model so a mutation can edit or drop
it in place.

### CODE-workspace-slots-b0e2629: slots
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 872
x-reqmd.symbol-kind: function
trace: []
```

slots flattens the model into requirement positions, in document/file order.

### CODE-workspace-mutateTree-a4f08ea: mutateTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 887
x-reqmd.symbol-kind: function
trace: []
```

mutateTree applies one random edit, of the kinds a developer actually makes:
attribute edits, prose edits, add, delete, rename, duplicate-ID promotion and
schema edits. It may also add or drop a whole file or document directory.

### CODE-workspace-TestApply\_FuzzMatchesColdCheck-b19e545: TestApply\_FuzzMatchesColdCheck
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 998
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_FuzzMatchesColdCheck is the soundness gate for the resident
workspace: after every random edit the rebuilt findings must be exactly what a
cold check of the same tree produces — same codes, messages, order and
counts. A single mismatch means `reqmd watch` can report a different truth
than `reqmd check`.

### CODE-workspace-TestOpen\_FilterScopesDuplicateIDSurvivor-8a01e88: TestOpen\_FilterScopesDuplicateIDSurvivor
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - DUP-001
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1061
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Open-5666d6c
```

TestOpen_FilterScopesDuplicateIDSurvivor pins the resident session to the same
filtered view a cold `check` computes. DUP-001 is declared twice — doc a's
High declaration first, doc b's Low one second — so the graph analyses doc a's
declaration only and the view is derived from that survivor, not from the
union of matching declarations. A filter matching only doc b drops the ID from
the graph's view entirely; a filter matching doc a keeps it and its findings.
Deriving the view from the union reported doc a's duplicate-id finding under a
row drawn from doc b, and made `reqmd watch` disagree with `reqmd check`.

### CODE-workspace-TestOpen\_FilterParity-2dffed2: TestOpen\_FilterParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1109
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Open-5666d6c
```

TestOpen_FilterParity pins the --filter contract of the resident session: the
expression runs per requirement while its attribute map is still alive, the
relaxed warnings come out exactly as a cold whole-tree compile produces them,
and an expression that matches nothing scopes the graph to the empty set
instead of resetting to check-everything.

### CODE-workspace-TestApply\_ResultsFileInDocDirDoesNotShadowItsFiles-f5de2d8: TestApply\_ResultsFileInDocDirDoesNotShadowItsFiles
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1165
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_ResultsFileInDocDirDoesNotShadowItsFiles pins the results-path test:
a single results file lives inside one of the spec tree's own directories, so
matching the parent directory made every .md edit beside it a results-only
cycle that was never reloaded.

### CODE-workspace-nextChange-5b5009d: nextChange
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1198
x-reqmd.symbol-kind: function
trace: []
```

nextChange waits for the next change batch the watcher delivers.

### CODE-workspace-waitRescan-3151041: waitRescan
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1213
x-reqmd.symbol-kind: function
trace: []
```

waitRescan waits for a change batch that forces a rescan.

### CODE-workspace-applyUntilParity-f9a4bbd: applyUntilParity
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1234
x-reqmd.symbol-kind: function
trace: []
```

applyUntilParity applies change batches until the resident report equals a
cold run, and fails when it does not within the deadline. It is the
after-an-edit half of every watcher test.

### CODE-workspace-TestWatch\_PreExistingDirGainsSchema-08c2dc6: TestWatch\_PreExistingDirGainsSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1257
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Watch-f24549f
```

TestWatch_PreExistingDirGainsSchema pins the watch set: fsnotify is per
directory, so a schema.yaml written into a directory that existed before the
session started is only seen when that directory is watched too — not just the
directories that were documents at startup.

### CODE-workspace-TestWatch\_DocumentDirectoryRenameStaysCurrent-3a0fdc9: TestWatch\_DocumentDirectoryRenameStaysCurrent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1289
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Watch-f24549f
```

TestWatch_DocumentDirectoryRenameStaysCurrent pins the rescan the watcher
owes a renamed document directory: the rename delivers a directory event with
no file path of its own, so the pending rescan must be debounced and flushed
like any edit, and the watches must be re-aligned with the renamed tree. The
edit inside the renamed directory is the part that only the re-alignment can
see.

### CODE-workspace-TestWatch\_ReplacedRootStaysCurrent-278ee3f: TestWatch\_ReplacedRootStaysCurrent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1319
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Watch-f24549f
```

TestWatch_ReplacedRootStaysCurrent pins the root's parent watch: a root
renamed away and recreated keeps its path but not its inode, so the watch on
the old tree reports nothing and the new tree would stay invisible.

### CODE-workspace-TestWatch\_HiddenMarkdownIsWatched-b5bd185: TestWatch\_HiddenMarkdownIsWatched
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1344
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Watch-f24549f
```

TestWatch_HiddenMarkdownIsWatched pins the ignore list: a leading dot is not
an editor artifact, and `.hidden.md` is a spec file for check, ls and export,
so the resident session must watch it like any other.

### CODE-workspace-TestIsIgnoredName\_OnlyEditorArtifacts-7249b68: TestIsIgnoredName\_OnlyEditorArtifacts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1367
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-isIgnoredName-a6dd125
```

TestIsIgnoredName_OnlyEditorArtifacts pins what the ignore list is for: the
temp and lock names an editor leaves in the same event batch as the real file.
A dotted name is not one of them.

### CODE-workspace-brokenFileAttr-b522528: brokenFileAttr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1382
x-reqmd.symbol-kind: const
trace: []
```

brokenFileAttr is a reqmd block that does not parse, so the file is a parse
error of its document.

### CODE-workspace-TestApply\_DeletedDocDirDropsParseErrors-a3ef3cd: TestApply\_DeletedDocDirDropsParseErrors
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1388
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_DeletedDocDirDropsParseErrors: a document directory that vanished is
no longer a document, so the file failures it used to contribute must vanish
too. Leaving them behind kept PARSE ERROR rows and exit 2 alive forever in a
session whose tree a cold run would call clean.

### CODE-workspace-TestApply\_UnreadableSchemaRecovers-6bbf028: TestApply\_UnreadableSchemaRecovers
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1418
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_UnreadableSchemaRecovers: a schema read that failed must not leave
the last successful hash behind. With the stale hash kept, the next event
carrying the same bytes short-circuited the hash check and the failure became
permanent.

### CODE-workspace-TestApply\_BrokenRelativeRefRecovers-68be4d4: TestApply\_BrokenRelativeRefRecovers
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1459
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_BrokenRelativeRefRecovers: a document schema whose relative $ref does
not resolve records no dependency (it never got that far), so the file the ref
names is not a schema path. While a schema is broken, any schema file event has
to recompile, or the document could never be repaired by creating the file.

### CODE-workspace-TestOpen\_BrokenSchemaCompilesFilterPermissively-33128d7: TestOpen\_BrokenSchemaCompilesFilterPermissively
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1505
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Open-5666d6c
```

TestOpen_BrokenSchemaCompilesFilterPermissively: a schema that does not
compile leaves the declared attribute set incomplete, so a --filter expression
naming a name no schema declares is not "unknown" — the schema error is the
finding. The session must stay resident (exit 2, never 1) and print no
unknown-attribute warning.

### CODE-workspace-inlineSchema-784a30a: inlineSchema
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1539
x-reqmd.symbol-kind: function
trace: []
```

inlineSchema is a document schema that declares the filter's attributes
inline, i.e. what "repair by inlining" produces instead of composing a
vendored base. withNosuch decides whether the attribute the --filter names is
declared: without it, a strict filter compile fails.

### CODE-workspace-coldAnswer-bf126c8: coldAnswer
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1560
x-reqmd.symbol-kind: function
trace: []
```

coldAnswer opens a fresh workspace with the given options and returns its
report text, its exit code and the error the cold run fails with, so a
resident cycle can be compared with what `reqmd check` says about the same
tree.

### CODE-workspace-applyCycle-7374a3e: applyCycle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1572
x-reqmd.symbol-kind: function
trace: []
```

applyCycle applies one non-rescan batch naming paths and fails unless the
cycle was rejected with the filter compile failure, returning that error so a
caller can compare it with the cold run's.

### CODE-workspace-assertMatchesColdRun-7d68f16: assertMatchesColdRun
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1586
x-reqmd.symbol-kind: function
trace: []
```

assertMatchesColdRun fails unless the resident report and exit code are exactly
what a cold run over the same tree produces.

### CODE-workspace-TestApply\_DocumentSchemaEditRecompilesFilter-fa9bfd6: TestApply\_DocumentSchemaEditRecompilesFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1607
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_DocumentSchemaEditRecompilesFilter is the inline-repair direction of
the filter-invalidation bug: a document's own schema.yaml edit moves the
declared attribute set exactly as a vendored base edit does, so the compiled
--filter has to be rebuilt with it. The resident session starts with an
uncompilable schema (which relaxes the filter compile) and repairs it by
inlining the properties: the filter now compiles strictly and fails, which is
a cycle that cannot be applied, not a filtered view to publish.

### CODE-workspace-TestApply\_RemovedDeclarationInvalidatesFilter-86e580f: TestApply\_RemovedDeclarationInvalidatesFilter
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1644
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_RemovedDeclarationInvalidatesFilter is the other direction: the
filter compiles strictly at startup, and deleting the declaration it depends
on must fail the cycle that sees the edit rather than keep validating against
the attribute picture the filter was compiled with.

### CODE-workspace-TestApply\_NonFilterFailureReReadsTheTree-c0456a5: TestApply\_NonFilterFailureReReadsTheTree
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/workspace/workspace_test.go
x-reqmd.source-line: 1683
x-reqmd.symbol-kind: function
trace:
  - CODE-workspace-Apply-9f58289
```

TestApply_NonFilterFailureReReadsTheTree pins the dirty branch: a cycle can
fail for a reason other than the --filter (here a results read), and the next
cycle cannot trust the tree it left behind. The failed batch also named a file
of a document directory that did not exist yet, which is what makes the cycle
a rescan; the failure arrives before the walk, so the directory is not even
staged. The fix — the results file comes back — names only that file, so an
incremental cycle that trusted the half-applied tree would never read the new
document directory and would report a tree a cold run does not.

