package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dVoo/reqmd/internal/reporter"
)

// composedBaseID is the canonical URL a composed leaf names to reach the
// shared base. Only a schema directory indexes it, so the base must be vendored
// in `.reqmd/schemas` or listed with --schema-dir.
const composedBaseID = "https://example.test/reqmd/base.json"

// composedBase is a shared schema definition: a vendored $id with the
// attributes every document inherits. It must not be a document itself.
const composedBase = `$schema: https://json-schema.org/draft/2020-12/schema
$id: ` + composedBaseID + `
title: Shared base
type: object
required: [asil]
properties:
  asil:
    type: string
    enum: [A, B, C]
  owner:
    type: string
`

// composedLeafSchema composes the shared base by its canonical URL and adds one
// property of its own. The document's ID prefix follows its document-id.
func composedLeafSchema(ref, docID string) string {
	return `$schema: https://json-schema.org/draft/2020-12/schema
title: Software
type: object
properties:
  variant:
    type: array
    items:
      type: string
allOf:
  - $ref: ` + ref + `
x-reqmd:
  document-id: ` + docID + `
  level: software
  id-prefix: ` + strings.ToUpper(docID) + `-
`
}

// writeComposedSpec writes a one-document spec whose base lives at baseRel and
// returns the spec root.
func writeComposedSpec(t *testing.T, baseRel, ref string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, baseRel, composedBase)
	writeFile(t, root, "sw/schema.yaml", composedLeafSchema(ref, "sw"))
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+
		mdReq("SW-001", "Parser", "asil: A\nowner: team-a\nvariant: [Base]\n")+
		mdReq("SW-002", "Writer", "asil: B\nowner: team-b\nvariant: [Base]\n"))
	return root
}

// TestComposedSchema_InheritedAttributesReachEveryCommand covers the whole
// pipeline for a composed schema: a strict --filter (no --relaxed-filter) may
// name an inherited attribute, and ls, stats and export html all carry it.
func TestComposedSchema_InheritedAttributesReachEveryCommand(t *testing.T) {
	root := writeComposedSpec(t, ".reqmd/schemas/base.yaml", "https://example.test/reqmd/base.json")

	// A strict filter on an attribute only the base declares. Without the
	// compiled-schema projection this is "unknown attribute" and the run fails.
	out, err := runCmd(t, NewRootCmd(""), "check", root, "--filter", `owner == "team-a"`)
	if err != nil {
		t.Fatalf("check --filter on an inherited attribute failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "SW-001") || strings.Contains(out, "SW-002") {
		t.Fatalf("filter on the inherited attribute did not scope the report:\n%s", out)
	}

	out, err = runCmd(t, NewRootCmd(""), "ls", root)
	if err != nil {
		t.Fatalf("ls failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "owner") || !strings.Contains(out, "team-a") {
		t.Fatalf("ls does not show the inherited attribute:\n%s", out)
	}

	out, err = runCmd(t, NewRootCmd(""), "stats", root)
	if err != nil {
		t.Fatalf("stats failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "owner:") || !strings.Contains(out, "team-a") {
		t.Fatalf("stats does not group the inherited attribute:\n%s", out)
	}

	outDir := t.TempDir()
	if _, err := runCmd(t, NewRootCmd(""), "export", "html", root, "-o", outDir); err != nil {
		t.Fatalf("export html failed: %v", err)
	}
	var html strings.Builder
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("reading %s: %v", outDir, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".html") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(outDir, e.Name()))
		if err != nil {
			t.Fatalf("reading %s: %v", e.Name(), err)
		}
		html.Write(data)
	}
	if !strings.Contains(html.String(), "owner") || !strings.Contains(html.String(), "team-a") {
		t.Fatalf("export html does not carry the inherited attribute")
	}
}

// TestComposedSchema_BrokenSchemaExitsTwo: a composed schema that does not
// compile is a parse error (exit 2) for every tree-reading command, check
// included, not only for the ones that build a document tree.
func TestComposedSchema_BrokenSchemaExitsTwo(t *testing.T) {
	root := writeComposedSpec(t, ".reqmd/schemas/base.yaml", "https://example.test/reqmd/missing.json")
	outDir := t.TempDir()

	commands := [][]string{
		{"check", root},
		{"ls", root},
		// A --filter whose attribute universe is unknowable (the schema that
		// declares it does not compile) must still be exit 2 for the schema
		// error, not 1 for an "unknown attribute".
		{"ls", root, "--filter", `owner == "team-a"`},
		{"stats", root},
		{"export", "csv", root, "-o", outDir},
		{"export", "html", root, "-o", outDir},
		{"repin", root, "--json"},
	}
	for _, args := range commands {
		t.Run(args[0]+" "+strings.Join(args[1:2], " "), func(t *testing.T) {
			_, err := runCmd(t, NewRootCmd(""), args...)
			var exitErr *reporter.ExitCodeError
			if !errors.As(err, &exitErr) || exitErr.Code != 2 {
				t.Fatalf("%v = %v, want exit code 2", args, err)
			}
		})
	}
}

// TestSchemaDir_SkipsDocumentDiscovery: a listed schema directory is indexed for
// $id resolution and never discovered as a document, even though it holds a
// schema.yaml. .reqmd is tool metadata and is skipped the same way.
func TestSchemaDir_SkipsDocumentDiscovery(t *testing.T) {
	root := writeComposedSpec(t, ".reqmd/schemas/base.yaml", "https://example.test/reqmd/base.json")
	// A vendored schema directory that also holds a schema.yaml: indexed only
	// because it is listed, and never a document.
	writeFile(t, root, "vendored/schema.yaml", `$schema: https://json-schema.org/draft/2020-12/schema
title: Vendored
type: object
properties:
  asil:
    type: string
`)

	// Without the flag the vendored directory is an ordinary document directory.
	out, err := runCmd(t, NewRootCmd(""), "ls", root)
	if err != nil {
		t.Fatalf("ls failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, filepath.Join(root, "vendored")) {
		t.Fatalf("ls without --schema-dir should list the vendored directory:\n%s", out)
	}

	out, err = runCmd(t, NewRootCmd(""), "ls", root, "--schema-dir", filepath.Join(root, "vendored"))
	if err != nil {
		t.Fatalf("ls --schema-dir failed: %v\n%s", err, out)
	}
	if strings.Contains(out, "vendored") {
		t.Fatalf("ls --schema-dir still treats the schema directory as a document:\n%s", out)
	}
	if !strings.Contains(out, "team-a") {
		t.Fatalf("the composed attribute is missing after excluding the schema dir:\n%s", out)
	}
}

// TestSchemaDir_FlagAndEnv: --schema-dir, REQMD_SCHEMA_DIR and the two together
// all feed the same registry.
func TestSchemaDir_FlagAndEnv(t *testing.T) {
	// Two vendored bases outside the spec tree, each providing one $id.
	base1 := t.TempDir()
	base2 := t.TempDir()
	writeFile(t, base1, "base1.yaml", strings.Replace(composedBase, "reqmd/base.json", "reqmd/base1.json", 1))
	writeFile(t, base2, "base2.yaml", strings.Replace(composedBase, "reqmd/base.json", "reqmd/base2.json", 1))

	root := t.TempDir()
	for _, doc := range []struct{ dir, ref, id string }{
		{dir: "one", ref: "https://example.test/reqmd/base1.json", id: "one"},
		{dir: "two", ref: "https://example.test/reqmd/base2.json", id: "two"},
	} {
		writeFile(t, root, doc.dir+"/schema.yaml", composedLeafSchema(doc.ref, doc.id))
		writeFile(t, root, doc.dir+"/"+doc.dir+".md", "# "+doc.id+"\n\n"+
			mdReq(strings.ToUpper(doc.id)+"-001", "One", "asil: A\nowner: team-a\nvariant: [Base]\n"))
	}
	check := func(t *testing.T, args ...string) error {
		t.Helper()
		_, err := runCmd(t, NewRootCmd(""), append([]string{"check", root}, args...)...)
		return err
	}

	// Neither source: both documents fail to resolve their base.
	if err := check(t); err == nil {
		t.Fatal("check without a schema directory resolved a missing base")
	}

	// One base at a time leaves the other document unresolvable.
	if err := check(t, "--schema-dir", base1); err == nil {
		t.Fatal("check with only base1 passed although base2 is unresolved")
	}
	t.Setenv("REQMD_SCHEMA_DIR", base1)
	if err := check(t); err == nil {
		t.Fatal("check with REQMD_SCHEMA_DIR=base1 passed although base2 is unresolved")
	}

	// Both sources together: every base resolves and the tree is valid.
	t.Setenv("REQMD_SCHEMA_DIR", base2)
	if err := check(t, "--schema-dir", base1); err != nil {
		t.Fatalf("check with --schema-dir and REQMD_SCHEMA_DIR failed: %v", err)
	}
}

// TestSchemaDir_EnvPathList: REQMD_SCHEMA_DIR is an OS path list, and empty
// segments are ignored.
func TestSchemaDir_EnvPathList(t *testing.T) {
	base := t.TempDir()
	writeFile(t, base, "base.yaml", composedBase)

	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", composedLeafSchema("https://example.test/reqmd/base.json", "sw"))
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+
		mdReq("SW-001", "Parser", "asil: A\nowner: team-a\nvariant: [Base]\n"))

	t.Setenv("REQMD_SCHEMA_DIR", string(os.PathListSeparator)+base+string(os.PathListSeparator))
	if _, err := runCmd(t, NewRootCmd(""), "check", root); err != nil {
		t.Fatalf("check with a path-list REQMD_SCHEMA_DIR failed: %v", err)
	}
}

// writeExplicitBaseSpec writes a spec whose shareable base lives outside the
// tree, and returns both. The base is reachable only through --schema-dir or
// REQMD_SCHEMA_DIR, so no upward `.reqmd/schemas` discovery can hide a dropped
// flag.
func writeExplicitBaseSpec(t *testing.T) (root, baseDir string) {
	t.Helper()
	baseDir = t.TempDir()
	writeFile(t, baseDir, "base.yaml", composedBase)
	root = t.TempDir()
	writeFile(t, root, "sw/schema.yaml", composedLeafSchema(composedBaseID, "sw"))
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+
		mdReq("SW-001", "Parser", "asil: A\nowner: team-a\nvariant: [Base]\n"))
	return root, baseDir
}

// treeCommand is one of the commands that compiles the schema to read the
// attribute universe, which is why the schema registry has to reach it too.
type treeCommand struct {
	name string
	args []string
	out  string // the file an exporter writes, relative to its -o directory
}

var treeCommands = []treeCommand{
	{name: "ls", args: []string{"ls"}},
	{name: "stats", args: []string{"stats"}},
	{name: "export csv", args: []string{"export", "csv"}, out: "sw-requirements.csv"},
	{name: "export html", args: []string{"export", "html"}, out: "sw-requirements.html"},
}

// runTreeCommand runs one treeCommand and returns everything it printed or
// wrote, so text and file output are asserted the same way.
func runTreeCommand(t *testing.T, cmd treeCommand, root string, extra ...string) (string, error) {
	t.Helper()
	outDir := t.TempDir()
	args := append(append([]string{}, cmd.args...), root)
	if cmd.out != "" {
		args = append(args, "-o", outDir)
	}
	out, err := runCmd(t, NewRootCmd(""), append(args, extra...)...)
	if cmd.out != "" {
		if data, readErr := os.ReadFile(filepath.Join(outDir, cmd.out)); readErr == nil {
			out += string(data)
		}
	}
	return out, err
}

// TestSchemaDir_ReachesEveryTreeReadingCommand: --schema-dir and
// REQMD_SCHEMA_DIR feed the one registry an invocation builds, so an inherited
// attribute reaches ls, stats and both exporters — and the base is unresolvable
// (a schema error, exit 2) in every one of them when neither source names it.
func TestSchemaDir_ReachesEveryTreeReadingCommand(t *testing.T) {
	root, _ := writeExplicitBaseSpec(t)
	for _, cmd := range treeCommands {
		t.Run(cmd.name+" without a source", func(t *testing.T) {
			_, err := runTreeCommand(t, cmd, root)
			var exitErr *reporter.ExitCodeError
			if !errors.As(err, &exitErr) || exitErr.Code != 2 {
				t.Fatalf("%s = %v, want exit code 2 for the unresolvable $ref", cmd.name, err)
			}
		})
	}

	for _, source := range []struct {
		name string
		give func(t *testing.T, baseDir string) []string
	}{
		{name: "flag", give: func(_ *testing.T, baseDir string) []string {
			return []string{"--schema-dir", baseDir}
		}},
		{name: "env", give: func(t *testing.T, baseDir string) []string {
			t.Setenv("REQMD_SCHEMA_DIR", baseDir)
			return nil
		}},
	} {
		for _, cmd := range treeCommands {
			t.Run(cmd.name+" from the "+source.name, func(t *testing.T) {
				root, baseDir := writeExplicitBaseSpec(t)
				out, err := runTreeCommand(t, cmd, root, source.give(t, baseDir)...)
				if err != nil {
					t.Fatalf("%s via the %s failed: %v\n%s", cmd.name, source.name, err, out)
				}
				if !strings.Contains(out, "team-a") {
					t.Fatalf("%s does not carry the inherited attribute via the %s:\n%s", cmd.name, source.name, out)
				}
			})
		}
	}
}

// TestSchemaDir_BaselineReachesTheSnapshotRegistry: baseline diff reads each tag
// through the shared discovery path with a registry of its own, so a base that
// only an explicit directory holds resolves in both snapshots.
func TestSchemaDir_BaselineReachesTheSnapshotRegistry(t *testing.T) {
	baseDir := t.TempDir()
	writeFile(t, baseDir, "base.yaml", composedBase)

	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")
	writeFile(t, repo, "sw/schema.yaml", composedLeafSchema(composedBaseID, "sw"))
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+
		mdReq("SW-001", "Parser", "asil: A\nowner: team-a\nvariant: [Base]\n"))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")
	writeFile(t, repo, "sw/sw.md", "# Software\n\n"+
		mdReq("SW-001", "Parser", "asil: A\nowner: team-a\nvariant: [Base]\n")+
		mdReq("SW-002", "Writer", "asil: B\nowner: team-b\nvariant: [Base]\n"))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	// The vendored base only --schema-dir holds, so a snapshot that reads it fails
	// like a parse error of that snapshot: exit 2, with the row naming the
	// repository path — exactly what a check of the same tree reports.
	out, err := runCmd(t, NewRootCmd(""), "baseline", "diff", repo, "v1", "v2")
	var exitErr *reporter.ExitCodeError
	if !errors.As(err, &exitErr) || exitErr.Code != 2 {
		t.Fatalf("baseline diff with no vendored base = %v, want exit 2 (a parse error)\n%s", err, out)
	}
	if !strings.Contains(out, "PARSE ERROR") || !strings.Contains(out, "sw/schema.yaml") {
		t.Fatalf("baseline diff did not report the unparseable schema at its repository path:\n%s", out)
	}

	// The other class stays distinguishable: a command that cannot run exits 1, so
	// a script never mistakes it for a verdict on the requirements. Both snapshots
	// parse here, so only the missing tag can fail.
	out, err = runCmd(t, NewRootCmd(""), "baseline", "diff", repo, "v1", "no-such-tag", "--schema-dir", baseDir)
	var commandErr *reporter.ExitCodeError
	if err == nil || errors.As(err, &commandErr) {
		t.Fatalf("baseline diff with a missing tag = %v, want a plain command error (exit 1)\n%s", err, out)
	}
	if !strings.Contains(err.Error(), "no-such-tag") {
		t.Fatalf("the missing-tag error does not name the tag: %v", err)
	}

	out, err = runCmd(t, NewRootCmd(""), "baseline", "diff", repo, "v1", "v2", "--schema-dir", baseDir)
	if err != nil {
		t.Fatalf("baseline diff --schema-dir failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "SW-002") {
		t.Fatalf("the diff does not show SW-002 added:\n%s", out)
	}

	t.Setenv("REQMD_SCHEMA_DIR", baseDir)
	out, err = runCmd(t, NewRootCmd(""), "baseline", "diff", repo, "v1", "v2")
	if err != nil {
		t.Fatalf("baseline diff with REQMD_SCHEMA_DIR failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "SW-002") {
		t.Fatalf("the diff does not show SW-002 added under REQMD_SCHEMA_DIR:\n%s", out)
	}
}

// TestSchemaDir_MissingDirectoryExitsOne: a --schema-dir that does not exist is
// a command that cannot run, not a verdict on the requirements, so it exits 1
// (main maps every failure that is not an ExitCodeError to 1) and names the
// directory.
func TestSchemaDir_MissingDirectoryExitsOne(t *testing.T) {
	root := writeVariantSpec(t)
	missing := filepath.Join(t.TempDir(), "absent")
	for _, name := range []string{"check", "ls"} {
		t.Run(name, func(t *testing.T) {
			out, err := runCmd(t, NewRootCmd(""), name, root, "--schema-dir", missing)
			var exitErr *reporter.ExitCodeError
			if errors.As(err, &exitErr) {
				t.Fatalf("%s = exit %d with %s, want a command error (exit 1)", name, exitErr.Code, out)
			}
			if err == nil || !strings.Contains(err.Error(), missing) {
				t.Fatalf("%s with a missing --schema-dir = %v, want the error to name %s", name, err, missing)
			}
		})
	}
}

// TestWatchServe_SchemaDirReachesTheWorkspace: watch and serve hand the
// invocation's schema directories to the resident workspace, or a composed
// schema would resolve in a session differently than in a check. The missing
// directory fails the open, so the command never starts its loop — which is what
// makes this assertion terminating: a session that dropped the flag would watch
// or serve instead of failing.
//
// The session runs in a goroutine because a dropped flag never returns. Cleanup
// owns it: on failure the goroutine is waited for (and reported if it is still
// running), so a regression cannot leak a live watcher into the rest of the run.
func TestWatchServe_SchemaDirReachesTheWorkspace(t *testing.T) {
	root := writeVariantSpec(t)
	missing := filepath.Join(t.TempDir(), "absent")
	for _, name := range []string{"watch", "serve"} {
		t.Run(name, func(t *testing.T) {
			done := make(chan error, 1)
			go func() {
				_, err := runCmd(t, NewRootCmd(""), name, root, "--schema-dir", missing)
				done <- err
			}()
			finished := false
			wait := func(d time.Duration) (error, bool) {
				select {
				case err := <-done:
					finished = true
					return err, true
				case <-time.After(d):
					return nil, false
				}
			}
			t.Cleanup(func() {
				if finished {
					return
				}
				if _, ok := wait(5 * time.Second); !ok {
					t.Errorf("%s is still running after the test: the missing --schema-dir never failed the open", name)
				}
			})

			err, ok := wait(30 * time.Second)
			if !ok {
				t.Fatalf("%s started its loop despite the missing --schema-dir: the flag never reached workspace.Open", name)
			}
			if err == nil || !strings.Contains(err.Error(), missing) {
				t.Fatalf("%s with a missing --schema-dir = %v, want the error to name %s", name, err, missing)
			}
		})
	}
}

// TestSchemaDir_FlagAndEnvSameDirectory: supplying one directory through both
// --schema-dir and REQMD_SCHEMA_DIR is one entry, not two. The registry
// deduplicates on the resolved path, so the second spelling must not turn the
// directory's own $id into a duplicate-$id error and must not disable it.
func TestSchemaDir_FlagAndEnvSameDirectory(t *testing.T) {
	baseDir := t.TempDir()
	writeFile(t, baseDir, "base.yaml", composedBase)
	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", composedLeafSchema(composedBaseID, "sw"))
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+
		mdReq("SW-001", "Parser", "asil: A\nowner: team-a\nvariant: [Base]\n"))

	t.Setenv("REQMD_SCHEMA_DIR", baseDir)
	out, err := runCmd(t, NewRootCmd(""), "check", root, "--schema-dir", baseDir)
	if err != nil {
		t.Fatalf("the same directory via flag and env failed: %v\n%s", err, out)
	}
	if strings.Contains(out, "declared by two files") {
		t.Fatalf("the same directory was indexed twice:\n%s", out)
	}
	if !strings.Contains(out, "1 valid") {
		t.Fatalf("the composed document did not validate:\n%s", out)
	}
}

// TestSchemaDir_RelativeRoot: the discovery exclusion and the composed-schema
// resolution hold when the root is spelled relatively, which is how an editor
// and a shell usually spell it. The registry's directories are absolute and
// resolved on both sides, so a relative root cannot reintroduce the directory as
// a document.
func TestSchemaDir_RelativeRoot(t *testing.T) {
	root := writeComposedSpec(t, ".reqmd/schemas/base.yaml", composedBaseID)
	// A listed schema directory that also holds a schema.yaml: indexed only
	// because it is named, and never a document — even from a relative root.
	writeFile(t, root, "vendored/schema.yaml", `$schema: https://json-schema.org/draft/2020-12/schema
title: Vendored
type: object
properties:
  asil:
    type: string
`)
	t.Chdir(root)

	out, err := runCmd(t, NewRootCmd(""), "ls", ".", "--schema-dir", "./vendored")
	if err != nil {
		t.Fatalf("ls . --schema-dir ./vendored failed: %v\n%s", err, out)
	}
	if strings.Contains(out, "vendored") {
		t.Fatalf("a relative root reintroduced the schema directory as a document:\n%s", out)
	}
	if !strings.Contains(out, "team-a") || !strings.Contains(out, "team-b") {
		t.Fatalf("the composed attributes are missing from the relative-root listing:\n%s", out)
	}

	out, err = runCmd(t, NewRootCmd(""), "check", ".", "--schema-dir", "./vendored")
	if err != nil {
		t.Fatalf("check . --schema-dir ./vendored failed: %v\n%s", err, out)
	}
	if strings.Contains(out, "PARSE ERROR") {
		t.Fatalf("the relative root produced a parse error:\n%s", out)
	}
}
