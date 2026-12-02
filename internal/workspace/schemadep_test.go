package workspace

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// depBase is a vendored shared schema: composed through its canonical $id, so
// its file is a compilation dependency of the document schema.
const depBase = `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.test/reqmd/base.json
title: Shared base
type: object
required: [asil]
properties:
  asil:
    type: string
    enum: [A, B]
`

// depLeaf composes depBase and declares nothing of its own.
const depLeaf = `$schema: https://json-schema.org/draft/2020-12/schema
title: Software
type: object
allOf:
  - $ref: https://example.test/reqmd/base.json
x-reqmd:
  document-id: sw
  level: software
  id-prefix: SW-
`

// writeDepSpec writes a one-document spec whose schema composes a vendored base
// in .reqmd/schemas.
func writeDepSpec(t *testing.T) (root, basePath string) {
	t.Helper()
	root = t.TempDir()
	write(t, root, ".reqmd/schemas/base.yaml", depBase)
	write(t, root, "sw/schema.yaml", depLeaf)
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Parser\n```reqmd\nasil: A\n```\n")
	return root, filepath.Join(root, ".reqmd", "schemas", "base.yaml")
}

// TestApply_VendoredBaseEditRecompiles: editing a composed base schema outside
// the document directory invalidates the compiled schema, refreshes the property
// projection and re-checks live — and the resident answer still equals a cold
// run, which is the invariant that lets watch and serve be trusted.
func TestApply_VendoredBaseEditRecompiles(t *testing.T) {
	root, basePath := writeDepSpec(t)
	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := len(ws.Report().ValErrors); got != 0 {
		t.Fatalf("ValErrors = %d, want a clean tree", got)
	}
	if !slices.Contains(ws.WatchDirs(), filepath.Dir(basePath)) {
		t.Fatalf("WatchDirs = %v, want the schema directory %s", ws.WatchDirs(), filepath.Dir(basePath))
	}

	// The base narrows the enum, so the requirement's value becomes invalid.
	write(t, root, ".reqmd/schemas/base.yaml", depBase+"  owner:\n    type: string\n")
	res, err := ws.Apply(ChangeSet{Paths: []string{basePath}})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if res.Changed == 0 {
		t.Fatal("Apply reported no change for the schema dependency")
	}
	var props []string
	for _, doc := range ws.Documents() {
		props = doc.Properties
	}
	if !slices.Contains(props, "owner") {
		t.Fatalf("Properties = %v, want the base's new property", props)
	}
	if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
		t.Fatalf("report after a schema-dep edit differs from a cold run:\n got:\n%s\nwant:\n%s", got, want)
	}

	// The base rejects the authored value, so the live report must carry the
	// violation — again identical to the cold run.
	write(t, root, ".reqmd/schemas/base.yaml", `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.test/reqmd/base.json
title: Shared base
type: object
required: [asil]
properties:
  asil:
    type: string
    enum: [B]
`)
	if _, err := ws.Apply(ChangeSet{Paths: []string{basePath}}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if len(ws.Report().ValErrors) == 0 {
		t.Fatal("the narrowed enum did not invalidate the requirement")
	}
	if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
		t.Fatalf("report after narrowing the base differs from a cold run:\n got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWatchRoots_IncludesSchemaDirs pins the wiring `reqmd watch` and `serve`
// rely on: the schema directories and a dependency's directory become watch
// roots of their own, so an edit there is observed even when it lives inside
// .reqmd or outside Root. The event-driven watcher works per directory, which is
// why the dependency's parent is what is watched.
func TestWatchRoots_IncludesSchemaDirs(t *testing.T) {
	root, basePath := writeDepSpec(t)
	outside := t.TempDir()
	write(t, outside, "shared.yaml", strings.Replace(depBase, "reqmd/base.json", "reqmd/outside.json", 1))

	ws, _, err := Open(Options{Root: root, SchemaDirs: []string{outside}})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	roots := watchRoots(WatchOptions{Root: root, ExtraDirs: ws.WatchDirs})
	for _, want := range []string{filepath.Dir(basePath), outside} {
		if !slices.Contains(roots, want) {
			t.Errorf("watchRoots = %v, want %s", roots, want)
		}
	}
}

// staleBase is depBase with an x-reqmd-shaped identity of its own: the document
// schema carries it, and a failed compile must drop it.
const staleSysSchema = `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.test/reqmd/base.json
title: Shared base
type: object
properties:
  asil:
    type: string
    enum: [A, B]
`

const staleSwSchema = `$schema: https://json-schema.org/draft/2020-12/schema
title: Software
type: object
allOf:
  - $ref: https://example.test/reqmd/base.json
x-reqmd:
  document-id: sw
  level: software
  upstream:
    sources:
      - ../sys/
`

const staleSysDoc = `$schema: https://json-schema.org/draft/2020-12/schema
title: System
type: object
x-reqmd:
  document-id: sys
  level: system
`

// writeStaleSpec writes a two-document V-model whose software schema composes a
// vendored base and carries the x-reqmd identity the coverage check reads.
func writeStaleSpec(t *testing.T) (root, basePath string) {
	t.Helper()
	root = t.TempDir()
	write(t, root, ".reqmd/schemas/base.yaml", staleSysSchema)
	write(t, root, "sys/schema.yaml", staleSysDoc)
	write(t, root, "sys/sys.md", "# System\n\n## SYS-001: Platform\n```reqmd\nrequires-trace-from: [software]\n```\n")
	write(t, root, "sw/schema.yaml", staleSwSchema)
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Client\n```reqmd\nasil: A\ntrace: [sys/SYS-001]\n```\n")
	return root, filepath.Join(root, ".reqmd", "schemas", "base.yaml")
}

// TestApply_BrokenComposedSchemaDropsXReqmd: a schema that compiled once and
// then fails must not keep the previous x-reqmd block. Its document-id, level,
// upstream sources and disjoint-check names drive findings, so a stale block
// makes the resident report disagree with a cold run over the same tree.
func TestApply_BrokenComposedSchemaDropsXReqmd(t *testing.T) {
	root, basePath := writeStaleSpec(t)
	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
		t.Fatalf("cold report mismatch:\n got:\n%s\nwant:\n%s", got, want)
	}

	// The base now redefines a built-in, so every leaf composing it stops
	// compiling: the software document has no schema-derived identity left.
	write(t, root, ".reqmd/schemas/base.yaml", `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.test/reqmd/base.json
title: Shared base
type: object
properties:
  status:
    type: string
`)
	if _, err := ws.Apply(ChangeSet{Paths: []string{basePath}}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
		t.Fatalf("report after breaking the composed base differs from a cold run:\n got:\n%s\nwant:\n%s", got, want)
	}
	for _, doc := range ws.Documents() {
		if doc.Path == filepath.Join(root, "sw") && doc.XReqmd != nil {
			t.Errorf("the resident document kept a stale x-reqmd block: %+v", doc.XReqmd)
		}
	}
}

// missingDepLeaf composes a vendored schema that does not exist yet, which is
// what a template looks like before the directory holding it appears.
const missingDepLeaf = `$schema: https://json-schema.org/draft/2020-12/schema
title: Software
type: object
allOf:
  - $ref: https://example.test/reqmd/base.json
x-reqmd:
  document-id: sw
`

// TestApply_NewSchemaDirConvergesToColdCheck: a schema directory that appears
// while watching is only visible to a rebuilt registry. The resident report must
// converge to a cold check without a restart, whatever the batch carries: the new
// file's path, a bare rescan, or an edit somewhere else entirely — the last one is
// what a .reqmd/schemas directory appearing under an existing .reqmd looks like,
// because the tree walk never announces a hidden directory.
func TestApply_NewSchemaDirConvergesToColdCheck(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event func(root, basePath string) ChangeSet
	}{
		{
			name:  "the new schema file is reported",
			event: func(_, basePath string) ChangeSet { return ChangeSet{Paths: []string{basePath}} },
		},
		{
			name:  "only a rescan is reported",
			event: func(string, string) ChangeSet { return ChangeSet{FullRescan: true} },
		},
		{
			name: "an unrelated edit is reported",
			event: func(root, _ string) ChangeSet {
				return ChangeSet{Paths: []string{filepath.Join(root, "sw", "sw.md")}}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			root := filepath.Join(repo, "spec")
			write(t, root, "sw/schema.yaml", missingDepLeaf)
			write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Parser\n```reqmd\nasil: A\n```\n")

			ws, _, err := Open(Options{Root: root})
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			if len(ws.Report().ParseErrors) == 0 {
				t.Fatal("a schema composing a missing vendored file compiled")
			}

			// The registry the session started with cannot know this directory.
			write(t, repo, ".reqmd/schemas/base.yaml", depBase)
			basePath := filepath.Join(repo, ".reqmd", "schemas", "base.yaml")
			if _, err := ws.Apply(tc.event(root, basePath)); err != nil {
				t.Fatalf("Apply: %v", err)
			}
			if !slices.Contains(ws.WatchDirs(), filepath.Dir(basePath)) {
				t.Errorf("WatchDirs = %v, want the new schema directory %s", ws.WatchDirs(), filepath.Dir(basePath))
			}
			if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
				t.Fatalf("the resident report did not converge to a cold run:\n got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// writeMissingDepSpec writes a one-document spec whose schema composes a vendored
// base that does not exist yet, so nothing it declares can fail for a reason other
// than the missing schema directory.
func writeMissingDepSpec(t *testing.T, repo string) (root string) {
	t.Helper()
	write(t, repo, ".jj/keep", "") // the discovery walk stops at the VCS root
	root = filepath.Join(repo, "spec")
	write(t, root, "sw/schema.yaml", missingDepLeaf)
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Parser\n```reqmd\nasil: A\n```\n")
	return root
}

// TestWatch_SchemaDirAboveTheRootAppears: the vendored directory the upward
// discovery walk would find is created above the watched root, while the session
// runs. Nothing in the watched tree reports it — the directory, the schema inside
// it and the .reqmd holding it are all outside the root — so the session watches
// the ancestor chain one directory at a time for exactly this, and the batch it
// flushes makes the registry's directory set re-read. Without it the resident
// report stays at the parse error a cold check no longer has.
func TestWatch_SchemaDirAboveTheRootAppears(t *testing.T) {
	repo := t.TempDir()
	root := writeMissingDepSpec(t, repo)

	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if len(ws.Report().ParseErrors) == 0 {
		t.Fatal("a schema composing a missing vendored file compiled")
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	changes, err := Watch(ctx, WatchOptions{Root: root, Debounce: 20 * time.Millisecond})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}

	write(t, repo, ".reqmd/schemas/base.yaml", depBase)
	applyUntilParity(t, ws, changes, root)
	if got := len(ws.Report().ParseErrors); got != 0 {
		t.Errorf("ParseErrors = %d after the schema directory appeared, want a clean report", got)
	}
}

// TestWatch_SchemaDirUnderAnExistingReqmdAppears: the .reqmd directory above the
// root already exists, and only its schemas/ is created mid-session. The tree walk
// installs no watch inside a hidden directory, so nothing would announce it — the
// .reqmd itself is watched for this, and every applied batch re-states the
// registry's directory set so a missed event cannot leave a stale registry.
func TestWatch_SchemaDirUnderAnExistingReqmdAppears(t *testing.T) {
	repo := t.TempDir()
	// The metadata directory exists, its schemas/ does not, so the discovery walk
	// finds nowhere to resolve the composed base.
	write(t, repo, ".reqmd/refs.yaml", "# vendored refs, not a schema directory\n")
	root := writeMissingDepSpec(t, repo)

	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if len(ws.Report().ParseErrors) == 0 {
		t.Fatal("a schema composing a missing vendored file compiled")
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	changes, err := Watch(ctx, WatchOptions{Root: root, Debounce: 20 * time.Millisecond})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}

	write(t, repo, ".reqmd/schemas/base.yaml", depBase)
	applyUntilParity(t, ws, changes, root)
	if got := len(ws.Report().ParseErrors); got != 0 {
		t.Errorf("ParseErrors = %d after .reqmd/schemas appeared, want a clean report", got)
	}
}

// repointedLeaf composes a vendored base by relative ref, which is how a
// template names a shared schema that is not addressable by $id.
func repointedLeaf(vendor string) string {
	return `$schema: https://json-schema.org/draft/2020-12/schema
title: Software
type: object
allOf:
  - $ref: ../../` + vendor + `/base.yaml
x-reqmd:
  document-id: sw
`
}

const repointedBase = `$schema: https://json-schema.org/draft/2020-12/schema
title: Shared base
type: object
properties:
  asil:
    type: string
    enum: [%s]
`

// TestApply_RepointedDependencyFollowsTheWatch: repointing a schema at another
// vendored directory moves the compilation's dependency set, so the watch roots
// have to follow it. Otherwise an edit in the newly referenced directory is never
// observed and the resident report stays stale while a cold check fails.
func TestApply_RepointedDependencyFollowsTheWatch(t *testing.T) {
	repo := t.TempDir()
	write(t, repo, ".jj/keep", "")
	root := filepath.Join(repo, "spec")
	write(t, repo, "vendor-a/base.yaml", fmt.Sprintf(repointedBase, "A"))
	write(t, repo, "vendor-b/base.yaml", fmt.Sprintf(repointedBase, "B"))
	write(t, root, "sw/schema.yaml", repointedLeaf("vendor-a"))
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Parser\n```reqmd\nasil: B\n```\n")

	ws, _, err := Open(Options{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if !slices.Contains(ws.WatchDirs(), filepath.Join(repo, "vendor-a")) {
		t.Fatalf("WatchDirs = %v, want the first dependency directory", ws.WatchDirs())
	}

	// Repoint the leaf at vendor-b: the compilation now depends on that file.
	schemaPath := filepath.Join(root, "sw", "schema.yaml")
	write(t, root, "sw/schema.yaml", repointedLeaf("vendor-b"))
	if _, err := ws.Apply(ChangeSet{Paths: []string{schemaPath}}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	wantDep := filepath.Join(repo, "vendor-b")
	dirs := ws.WatchDirs()
	if !slices.Contains(dirs, wantDep) {
		t.Fatalf("WatchDirs = %v, want the repointed dependency directory %s", dirs, wantDep)
	}
	if slices.Contains(dirs, filepath.Join(repo, "vendor-a")) {
		t.Errorf("WatchDirs = %v still names the dropped dependency directory", dirs)
	}
	if roots := watchRoots(WatchOptions{Root: root, ExtraDirs: ws.WatchDirs}); !slices.Contains(roots, wantDep) {
		t.Errorf("watchRoots = %v, want the repointed dependency directory %s", roots, wantDep)
	}

	// An edit in the newly watched directory now reaches the session.
	write(t, repo, "vendor-b/base.yaml", fmt.Sprintf(repointedBase, "A"))
	if _, err := ws.Apply(ChangeSet{Paths: []string{filepath.Join(wantDep, "base.yaml")}}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if got, want := reportText(t, ws.Report()), freshReport(t, root); got != want {
		t.Fatalf("report after editing the repointed dependency differs from a cold run:\n got:\n%s\nwant:\n%s", got, want)
	}
}

// TestApply_RelativeRootAndSchemaDirReloads pins that one spelling governs the
// resident session: with Root "." and SchemaDirs "./schemas", an edit event for
// the dependency (spelled the way a relative watcher root reports it) must be
// recognised as a schema change and recompile the document, exactly as
// `reqmd watch <abs>` does.
func TestApply_RelativeRootAndSchemaDirReloads(t *testing.T) {
	root := t.TempDir()
	write(t, root, "schemas/base.yaml", depBase)
	write(t, root, "sw/schema.yaml", depLeaf)
	write(t, root, "sw/sw.md", "# Software\n\n## SW-001: Parser\n```reqmd\nasil: A\n```\n")
	t.Chdir(root)

	ws, _, err := Open(Options{Root: ".", SchemaDirs: []string{"./schemas"}})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := len(ws.Report().ValErrors); got != 0 {
		t.Fatalf("ValErrors = %d, want a clean tree", got)
	}

	write(t, root, "schemas/base.yaml", depBase+"  owner:\n    type: string\n")
	res, err := ws.Apply(ChangeSet{Paths: []string{filepath.Join(".", "schemas", "base.yaml")}})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if res.Changed == 0 {
		t.Fatal("Apply ignored the relative schema dependency path")
	}
	var props []string
	for _, doc := range ws.Documents() {
		props = doc.Properties
	}
	if !slices.Contains(props, "owner") {
		t.Fatalf("Properties = %v, want the base's new property after the relative edit", props)
	}
	if got := len(ws.Report().ValErrors); got != 0 {
		t.Fatalf("ValErrors = %d, want the tree to stay clean after the schema edit", got)
	}
}

// filterBrokenLeaf composes a vendored base that does not exist yet: the document
// schema starts out uncompilable, which is what makes --filter compile
// permissively at startup.
const filterBrokenLeaf = `$schema: https://json-schema.org/draft/2020-12/schema
title: Software
type: object
allOf:
  - $ref: ../shared/base.yaml
x-reqmd:
  document-id: sw
`

// filterBaseWithoutNosuch is the repaired base without the attribute the filter
// names, so repairing the $ref turns the permissive filter compile into a strict
// one that fails.
const filterBaseWithoutNosuch = `$schema: https://json-schema.org/draft/2020-12/schema
title: Shared base
type: object
properties:
  variant:
    type: string
    enum: [Base, Premium]
`

// filterLeafWithNosuch is the leaf schema declaring the attribute the filter
// names: that edit repairs a filter compile failure mid-session, from the
// document's own schema rather than from a vendored dependency.
const filterLeafWithNosuch = `$schema: https://json-schema.org/draft/2020-12/schema
title: Software
type: object
allOf:
  - $ref: ../shared/base.yaml
properties:
  nosuch:
    type: string
x-reqmd:
  document-id: sw
`

// filterHardwareSchema is a second document, discovered by the same cycle that
// repairs the composed base. It is the directory a failed cycle stages and a
// later successful one must load.
const filterHardwareSchema = `$schema: https://json-schema.org/draft/2020-12/schema
title: Hardware
type: object
x-reqmd:
  document-id: hw
`

// TestApply_FailedCycleReportsNothingAndConverges is the resident-session
// contract for a cycle that cannot be applied: the session stays alive, the
// report and its counts stay at the last successful cycle (no unfiltered answer,
// no half-applied tree), and once the cause is fixed the next cycle produces the
// report and requirement counts a cold run over the same tree produces —
// including the document directory the failed cycle discovered.
//
// The filter is the cause: while the schema is broken the filter compiles
// permissively (the schema error already decides the exit code), and repairing
// the $ref turns "nosuch" into an unknown attribute the strict compile rejects.
func TestApply_FailedCycleReportsNothingAndConverges(t *testing.T) {
	root := t.TempDir()
	write(t, root, "sw/schema.yaml", filterBrokenLeaf)
	write(t, root, "sw/sw.md", "# Software\n\n"+
		"## SW-001: Parser\n```reqmd\nvariant: Base\n```\n"+
		"## SW-002: Export\n```reqmd\nvariant: Premium\n```\n")

	opts := Options{Root: root, FilterExpr: `nosuch != "x" && variant != "Premium"`}
	ws, res, err := Open(opts)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if want := 1; res.Reqs != want {
		t.Fatalf("cold Reqs = %d, want %d (the broken schema relaxes the filter)", res.Reqs, want)
	}
	before := reportText(t, ws.Report())

	// Repairing the $ref makes the schema compile, so the filter is now checked
	// strictly and fails. A new document directory appears in the same batch.
	write(t, root, "shared/base.yaml", filterBaseWithoutNosuch)
	write(t, root, "hw/schema.yaml", filterHardwareSchema)
	write(t, root, "hw/hw.md", "# Hardware\n\n## HW-001: Board\n```reqmd\nvariant: Base\n```\n")
	basePath := filepath.Join(root, "shared", "base.yaml")
	if _, err := ws.Apply(ChangeSet{Paths: []string{basePath, filepath.Join(root, "hw", "schema.yaml")}}); err == nil {
		t.Fatal("the mid-session filter compile failure did not fail the cycle")
	} else if !strings.Contains(err.Error(), `unknown attribute "nosuch"`) {
		t.Fatalf("Apply error = %v, want the unknown-attribute compile failure", err)
	}
	if got := reportText(t, ws.Report()); got != before {
		t.Fatalf("the failed cycle changed the report:\n got:\n%s\nwant:\n%s", got, before)
	}
	// The directory the failed cycle discovered is staged with no facts: it was
	// never reported, and loading its files is the next successful cycle's job.
	if hw := ws.DocEntry(filepath.Join(root, "hw")); hw == nil || len(hw.Files) != 0 {
		t.Fatalf("hw = %+v, want it staged with no facts yet", hw)
	}

	// A .md-only edit must not bypass the broken filter: the cycle fails again
	// instead of reporting an unfiltered tree.
	if _, err := ws.Apply(ChangeSet{Paths: []string{filepath.Join(root, "hw", "hw.md")}}); err == nil {
		t.Fatal("a .md-only edit bypassed the broken filter")
	}
	if got := reportText(t, ws.Report()); got != before {
		t.Fatalf("the failed .md-only cycle changed the report:\n got:\n%s\nwant:\n%s", got, before)
	}

	// The fix: a schema declares the attribute the filter names. The next cycle
	// loads the document directory the failed one staged and matches a cold run
	// exactly. This batch names one document's schema.yaml, which an incremental
	// cycle would apply on its own — the staged directory is what it must not
	// leave behind, and the filter is what must be recompiled first.
	write(t, root, "sw/schema.yaml", filterLeafWithNosuch)
	res, err = ws.Apply(ChangeSet{Paths: []string{filepath.Join(root, "sw", "schema.yaml")}})
	if err != nil {
		t.Fatalf("Apply after the fix: %v", err)
	}
	cold, coldRes, err := Open(opts)
	if err != nil {
		t.Fatalf("cold Open after the fix: %v", err)
	}
	if got, want := reportText(t, ws.Report()), reportText(t, cold.Report()); got != want {
		t.Fatalf("the resident report did not converge after the fix:\n got:\n%s\nwant:\n%s", got, want)
	}
	if res.Reqs != coldRes.Reqs {
		t.Fatalf("resident Reqs = %d, want the cold run's %d", res.Reqs, coldRes.Reqs)
	}
	if want := 2; res.Reqs != want {
		t.Fatalf("Reqs = %d, want %d (SW-001 and HW-001; the staged directory must be loaded)", res.Reqs, want)
	}
	if !strings.Contains(reportText(t, ws.Report()), "HW-001") {
		t.Error("the report does not list the requirement of the directory discovered mid-session")
	}
}
