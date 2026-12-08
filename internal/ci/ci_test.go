// Package ci holds no production code. Its single test guards the shipped
// GitHub Actions surface against the footguns the CI integration is built
// around: fork-PR token escalation, moving-branch action pins, broken composite
// metadata and any stray pull_request_target.
package ci

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed: cannot locate the test source file")
	}
	for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		if filepath.Dir(dir) == dir {
			t.Fatalf("no go.mod found above %s", filepath.Dir(file))
		}
	}
}

// yamlFile is one parsed .github file; root is the document's mapping node.
// Nodes keep `on` a literal string (YAML 1.1 would make it a boolean) and let
// the assertions run on decoded values rather than on raw text.
type yamlFile struct {
	rel  string // path relative to the repo root, for failure messages
	raw  string
	root *yaml.Node
}

func load(t *testing.T, root, path string) *yamlFile {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("%s does not parse as YAML: %v", path, err)
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		rel = path
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		t.Fatalf("%s: top level is not a YAML mapping", rel)
	}
	return &yamlFile{rel: rel, raw: string(data), root: doc.Content[0]}
}

// value returns the value node for key in mapping m, or nil when absent.
func value(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// text returns the scalar value of m[key], or "" when absent.
func text(m *yaml.Node, key string) string {
	if n := value(m, key); n != nil {
		return n.Value
	}
	return ""
}

// mapping returns m's key/value node pairs, or none when m is not a mapping.
func mapping(m *yaml.Node) [][2]*yaml.Node {
	var out [][2]*yaml.Node
	if m == nil || m.Kind != yaml.MappingNode {
		return out
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		out = append(out, [2]*yaml.Node{m.Content[i], m.Content[i+1]})
	}
	return out
}

// triggers normalises on: (mapping, sequence or scalar) into a set of events.
func triggers(on *yaml.Node) map[string]bool {
	set := make(map[string]bool)
	step := 1
	if on.Kind == yaml.MappingNode {
		step = 2
	}
	for i := 0; i < len(on.Content); i += step {
		set[on.Content[i].Value] = true
	}
	return set
}

// checkSteps validates every uses: under owner's steps and reports how many
// steps it saw.
func checkSteps(t *testing.T, f *yamlFile, owner *yaml.Node, where string) int {
	t.Helper()
	steps := value(owner, "steps")
	if steps == nil {
		return 0
	}
	if steps.Kind != yaml.SequenceNode {
		t.Fatalf("%s: %s.steps is not a sequence", f.rel, where)
	}
	for i, step := range steps.Content {
		if uses := value(step, "uses"); uses != nil {
			checkUses(t, f, where+".steps["+strconv.Itoa(i)+"].uses", uses.Value)
		}
	}
	return len(steps.Content)
}

func checkUses(t *testing.T, f *yamlFile, where, uses string) {
	t.Helper()
	if problem := usesProblem(uses); problem != "" {
		t.Errorf("%s: %s: %s", f.rel, where, problem)
	}
}

// usesProblem reports why a uses: value breaks the pin rules, or "" when it is
// fine. Kept separate from checkUses so the rules have their own table test.
func usesProblem(uses string) string {
	switch {
	case strings.HasPrefix(uses, "$/"):
		// GitHub.com self-repository syntax resolves to the action's own repo
		// at the running commit; an @ref is not just redundant but invalid.
		if strings.Contains(uses, "@") {
			return fmt.Sprintf("self-repository use %q must not carry an @ref", uses)
		}
		return ""
	case strings.HasPrefix(uses, "./"), strings.HasPrefix(uses, "docker://"):
		return "" // local action, or an image reference: not an owner/repo pin
	}
	_, ref, ok := strings.Cut(uses, "@")
	if !ok || strings.TrimSpace(ref) == "" {
		return fmt.Sprintf("remote action %q has no @ref; pin it to a major tag", uses)
	}
	if ref == "main" || ref == "master" {
		return fmt.Sprintf("remote action %q is pinned to the moving branch %q", uses, ref)
	}
	// Anything else that moves is the same supply-chain regression: a branch
	// pin can be repointed by whoever owns the upstream repository. Only a tag
	// (v4, v0.5-alpha) or a full commit SHA is accepted.
	if movingVendors[uses] {
		return ""
	}
	if !tagRef.MatchString(ref) && !shaRef.MatchString(ref) {
		return fmt.Sprintf("remote action %q is pinned to %q; pin a major tag (v4), a release tag (v0.5-alpha) or a full commit SHA", uses, ref)
	}
	return ""
}

var (
	// Tag shapes only: v4 (major), v1.2.3, v0.5-alpha, v1.0.0-rc.1. A ref like
	// `v4.x` or `release/v1` is a branch, not a release.
	tagRef = regexp.MustCompile(`^v[0-9]+(\.[0-9]+)*(-[0-9A-Za-z.]+)?$`)
	shaRef = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// movingVendors lists the refs that are neither a tag nor a SHA but are what
// the vendor documents: pypa publishes no major tag, `release/v1` is its
// stable branch.
var movingVendors = map[string]bool{
	"pypa/gh-action-pypi-publish@release/v1": true,
}

// writeAllowed is the complete set of write scopes a reusable workflow here may
// request: a Pages deploy needs exactly these two. Every other write scope
// either fails the run at startup on fork PRs (the token is read-only there) or
// is a privilege nothing in this repository needs.
var writeAllowed = map[string]bool{"pages": true, "id-token": true}

// checkWrites rejects a write scope a reusable workflow must not request. A nil
// permissions mapping requests nothing, so it passes.
func checkWrites(t *testing.T, f *yamlFile, where string, perms *yaml.Node) {
	t.Helper()
	for _, kv := range mapping(perms) {
		key, val := kv[0].Value, kv[1].Value
		if val != "write" {
			continue
		}
		want(t, writeAllowed[key],
			"%s: reusable workflow requests %s: write at %s; only pages/id-token writes survive a fork PR (its token is read-only and the run fails at startup)", f.rel, where, key)
	}
}

// usesPullRequestTarget reports whether the file configures the trigger. A
// comment explaining why it is never used is allowed; a live key or an if:
// expression naming it is not.
func usesPullRequestTarget(f *yamlFile) bool {
	for _, line := range strings.Split(f.raw, "\n") {
		if strings.Contains(line, "pull_request_target") && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			return true
		}
	}
	return false
}

// want records a failure; every message names the file and the offending value.
func want(t *testing.T, ok bool, format string, args ...any) {
	t.Helper()
	if !ok {
		t.Errorf(format, args...)
	}
}

// TestWorkflows checks every workflow: trigger hygiene, an explicit permissions:
// block on reusable files, and the pin discipline (a job-level `uses:` calls a
// reusable workflow and gets the same treatment as a step).
func TestWorkflows(t *testing.T) {
	root := repoRoot(t)
	files, err := filepath.Glob(filepath.Join(root, ".github", "workflows", "*.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no .github/workflows/*.yml found")
	}
	for _, path := range files {
		path := path
		t.Run(filepath.Base(path), func(t *testing.T) {
			t.Parallel()
			f := load(t, root, path)

			want(t, !usesPullRequestTarget(f), "%s: uses pull_request_target, which runs with a write token on fork PRs", f.rel)
			want(t, strings.TrimSpace(text(f.root, "name")) != "", "%s: missing workflow name", f.rel)
			on := value(f.root, "on")
			if on == nil {
				t.Fatalf("%s: missing on: trigger", f.rel)
			}
			// A reusable workflow runs inside the caller's token, so any write
			// scope it declares fails the run at startup on fork PRs, even when
			// every use of it sits behind an if:.
			if triggers(on)["workflow_call"] {
				perms := value(f.root, "permissions")
				if perms == nil || perms.Kind != yaml.MappingNode {
					t.Fatalf("%s: reusable workflow (on.workflow_call) needs an explicit permissions: mapping", f.rel)
				}
				checkWrites(t, f, "permissions", perms)
			}

			jobs := value(f.root, "jobs")
			if jobs == nil || jobs.Kind != yaml.MappingNode {
				t.Fatalf("%s: has no jobs mapping", f.rel)
			}
			for _, kv := range mapping(jobs) {
				job, name := kv[1], kv[0].Value
				// A job-level uses: calls a reusable workflow. Left unchecked,
				// `uses: dVoo/reqmd/.github/workflows/check.yml@main` would bring
				// back exactly the moving pin this test exists to prevent.
				if uses := value(job, "uses"); uses != nil {
					checkUses(t, f, "jobs."+name+".uses", uses.Value)
				}
				// Job-level permissions are what the runner actually grants; a
				// reusable workflow can request a write scope there instead of at
				// workflow level.
				if triggers(on)["workflow_call"] {
					checkWrites(t, f, "jobs."+name+".permissions", value(job, "permissions"))
				}
				checkSteps(t, f, job, "jobs."+name)
			}
		})
	}
}

// TestActions checks every composite action plus the per-action contract bits
// callers depend on by value, not by shape.
func TestActions(t *testing.T) {
	root := repoRoot(t)
	files, err := filepath.Glob(filepath.Join(root, ".github", "actions", "*", "action.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Skip("no .github/actions/*/action.yml yet")
	}
	contracts := map[string]struct {
		marker bool     // needs a hidden HTML comment marker naming reqmd
		wants  []string // must appear verbatim in the file
	}{
		// Sticky-comment marker: lose it and every push appends a duplicate.
		"pr-report": {marker: true},
		// The release publishes both halves of every asset name: the target
		// triple and one binary per tool. A rename of either breaks every
		// caller's install, and setup composes them as <tool>-<triple><ext>.
		// The digest comparison must normalise the hasher's line format: git-bash
		// prefixes an escaped digest with a backslash and macOS shasum has no
		// --ignore-missing, so a field-1 extraction fails on a correct binary.
		"setup": {wants: []string{"linux-amd64", "windows-amd64", "darwin-arm64", "reqmd-code", "reqmd-import", "[0-9a-fA-F]{64}"}},
		// The generator is a building block: it must install its own tools, name
		// the renderer's destination flag and never wire itself into a workflow.
		"code-proxies": {wants: []string{"reqmd-code", "reqmd-import", "-o"}},
	}
	for _, path := range files {
		path := path
		name := filepath.Base(filepath.Dir(path))
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := load(t, root, path)

			want(t, !usesPullRequestTarget(f), "%s: uses pull_request_target, which runs with a write token on fork PRs", f.rel)
			for _, key := range []string{"name", "description"} {
				want(t, strings.TrimSpace(text(f.root, key)) != "", "%s: missing %s", f.rel, key)
			}
			runs := value(f.root, "runs")
			if runs == nil {
				t.Fatalf("%s: missing runs", f.rel)
			}
			want(t, text(runs, "using") == "composite", "%s: runs.using is %q, want composite", f.rel, text(runs, "using"))
			want(t, checkSteps(t, f, runs, "runs") > 0, "%s: runs.steps is empty", f.rel)

			contract := contracts[name]
			for _, s := range contract.wants {
				want(t, strings.Contains(f.raw, s), "%s: does not mention %q", f.rel, s)
			}
			want(t, !contract.marker || hasMarker(f.raw), "%s: no hidden <!-- reqmd... --> sticky-comment marker", f.rel)
		})
	}
}

// TestPRReportRendersProseDiff runs the pr-report jq program against prose-only
// diffs. Nothing else exercises the renderer, so a jq typo, a broken dynamic
// fence or a regression in has_changes would only surface in a consumer's
// workflow.
func TestPRReportRendersProseDiff(t *testing.T) {
	jq, err := exec.LookPath("jq")
	if err != nil {
		t.Skip("jq not installed")
	}
	root := repoRoot(t)
	action := load(t, root, filepath.Join(root, ".github", "actions", "pr-report", "action.yml"))

	// The program is the text between the jq invocation and its redirect. It is
	// read rather than duplicated so the test always runs the shipped program.
	const open = `jq "${jq_args[@]}" '`
	start := strings.Index(action.raw, open)
	if start < 0 {
		t.Fatalf("%s: no jq program start", action.rel)
	}
	rest := action.raw[start+len(open):]
	end := strings.Index(rest, `' > "$rendered_json"`)
	if end < 0 {
		t.Fatalf("%s: no jq program end", action.rel)
	}
	program := filepath.Join(t.TempDir(), "render.jq")
	if err := os.WriteFile(program, []byte(rest[:end]), 0o600); err != nil {
		t.Fatal(err)
	}

	render := func(t *testing.T, diffJSON string) (core string, hasChanges bool) {
		t.Helper()
		diffPath := filepath.Join(t.TempDir(), "diff.json")
		if err := os.WriteFile(diffPath, []byte(diffJSON), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(jq, "-n",
			"--argjson", "exit_code", "0",
			"--argjson", "max_entries", "20",
			"--arg", "strict_input", "false",
			"--arg", "spec_dir", ".",
			"--arg", "dir_code", "code",
			"--arg", "check_err_prose", "",
			"--arg", "diff_note_prose", "",
			"--arg", "footer", "footer",
			"--argjson", "check", "[null]",
			"--slurpfile", "diff", diffPath,
			"-f", program)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("jq: %v\n%s", err, stderr.String())
		}
		var got struct {
			Core       string `json:"core"`
			HasChanges bool   `json:"has_changes"`
		}
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatalf("jq rendered invalid JSON: %v\n%s", err, out)
		}
		return got.Core, got.HasChanges
	}

	triple := strings.Repeat("`", 3)

	t.Run("body fence widens and has_changes is true", func(t *testing.T) {
		core, hasChanges := render(t, `{
  "tag1": "v1", "tag2": "v2", "added": 0, "removed": 0, "modified": 1, "unchanged": 0,
  "documents": [{"path": "sw", "added": 0, "removed": 0, "modified": 1, "unchanged": 0,
    "requirements": [{"id": "SW-001", "category": "modified", "docPath": "sw",
      "bodyDiff": {"lines": ["-old `+triple+` fence", "+new"], "added": 1, "removed": 1}}]}]
}`)
		if !hasChanges {
			t.Error("has_changes = false for a prose-only diff, want true")
		}
		for _, want := range []string{
			"#### Description changes (1)",
			"`body` (+1/-1)",
			"````\n-old ``` fence\n+new\n````",
		} {
			if !strings.Contains(core, want) {
				t.Errorf("report does not contain %q:\n%s", want, core)
			}
		}
	})

	t.Run("omitted lines are named", func(t *testing.T) {
		core, _ := render(t, `{
  "tag1": "v1", "tag2": "v2", "added": 0, "removed": 0, "modified": 1, "unchanged": 0,
  "documents": [{"path": "sw", "added": 0, "removed": 0, "modified": 1, "unchanged": 0,
    "requirements": [{"id": "SW-001", "category": "modified", "docPath": "sw",
      "rationaleDiff": {"lines": ["-a", "+b"], "added": 5, "removed": 2, "omitted": 3}}]}]
}`)
		for _, want := range []string{
			"_Rationale:_",
			"`rationale` (+5/-2)",
			"```\n-a\n+b\n... (3 more lines omitted)\n```",
		} {
			if !strings.Contains(core, want) {
				t.Errorf("report does not contain %q:\n%s", want, core)
			}
		}
	})

	t.Run("added row carrying prose is not a description change", func(t *testing.T) {
		core, _ := render(t, `{
  "tag1": "v1", "tag2": "v2", "added": 1, "removed": 0, "modified": 0, "unchanged": 0,
  "documents": [{"path": "sw", "added": 1, "removed": 0, "modified": 0, "unchanged": 0,
    "requirements": [{"id": "SW-001", "category": "added", "docPath": "sw",
      "bodyDiff": {"lines": ["+new"], "added": 1, "removed": 0}}]}]
}`)
		if strings.Contains(core, "#### Description changes") {
			t.Errorf("an added row must not render a description section:\n%s", core)
		}
	})
}

// TestActionScriptsAreValidBash parses every composite action's `run:` script
// with `bash -n`. A shipped action is a YAML wrapper around shell programs, and
// a stray quote inside a quoted jq program - an apostrophe in a comment is
// enough - closes the string and breaks the step at runtime while YAML, the jq
// program and the Go tests all still pass. Shell syntax is the one layer no
// other guard sees.
func TestActionScriptsAreValidBash(t *testing.T) {
	root := repoRoot(t)
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not available")
	}
	files, err := filepath.Glob(filepath.Join(root, ".github", "actions", "*", "action.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Skip("no .github/actions/*/action.yml yet")
	}
	for _, path := range files {
		path := path
		name := filepath.Base(filepath.Dir(path))
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := load(t, root, path)
			steps := value(value(f.root, "runs"), "steps")
			if steps == nil || steps.Kind != yaml.SequenceNode {
				return
			}
			for i, step := range steps.Content {
				script := text(step, "run")
				if strings.TrimSpace(script) == "" {
					continue
				}
				file := filepath.Join(t.TempDir(), "step-"+strconv.Itoa(i)+".sh")
				if err := os.WriteFile(file, []byte(script), 0o600); err != nil {
					t.Fatalf("%s: writing step %d: %v", f.rel, i, err)
				}
				out, err := exec.Command(bash, "-n", file).CombinedOutput()
				want(t, err == nil, "%s: step %d (%s) is not valid bash: %s",
					f.rel, i, text(step, "name"), strings.TrimSpace(string(out)))
			}
		})
	}
}

// TestReleaseShipsInstalledBinaries closes the gap between the install action and
// the release workflow: setup installs every name in its TOOLS list, so a release
// that builds fewer (or a differently named) binary fails in a caller's workflow
// instead of here. The asset name is <tool>-<triple><ext> on both sides.
func TestReleaseShipsInstalledBinaries(t *testing.T) {
	root := repoRoot(t)
	setup := load(t, root, filepath.Join(root, ".github", "actions", "setup", "action.yml"))
	release := load(t, root, filepath.Join(root, ".github", "workflows", "release.yml"))

	tools := regexp.MustCompile(`(?m)^\s*TOOLS="([^"]+)"$`).FindStringSubmatch(setup.raw)
	if tools == nil {
		t.Fatalf("%s: no TOOLS=\"reqmd ...\" line", setup.rel)
	}
	// `out="reqmd-code-${{ matrix.goos }}-..."` in the release: the tool name
	// is the literal that precedes the target triple.
	built := map[string]bool{}
	for _, m := range regexp.MustCompile(`out="(reqmd[-a-z]*)-\$\{\{ matrix\.goos`).FindAllStringSubmatch(release.raw, -1) {
		built[m[1]] = true
	}
	for _, tool := range strings.Fields(tools[1]) {
		want(t, built[tool], "%s: setup installs %q but %s never builds it; a caller's install would 404", setup.rel, tool, release.rel)
	}
}

// TestUsesProblem pins the rules themselves: every accepted form stays
// accepted, and every moving pin the workflow guard exists to catch is caught.
func TestUsesProblem(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	cases := []struct {
		uses string
		ok   bool
	}{
		{uses: "actions/checkout@v4", ok: true},
		{uses: "softprops/action-gh-release@v2", ok: true},
		{uses: "dVoo/reqmd/.github/workflows/check.yml@v0.5-alpha", ok: true},
		{uses: "actions/checkout@" + sha, ok: true},
		{uses: "$/.github/actions/setup", ok: true},
		{uses: "./.github/actions/setup", ok: true},
		{uses: "docker://alpine:3.20", ok: true},
		{uses: "pypa/gh-action-pypi-publish@release/v1", ok: true},
		{uses: "actions/checkout@main"},
		{uses: "actions/checkout@master"},
		{uses: "actions/checkout"},
		{uses: "actions/checkout@"},
		{uses: "actions/checkout@v"},
		{uses: "actions/checkout@release-branch"},
		{uses: "actions/checkout@v4.x"},
		{uses: "dVoo/reqmd/.github/workflows/check.yml@main"},
		{uses: "dVoo/reqmd/.github/workflows/check.yml@feature"},
		{uses: "$/.github/actions/setup@v1"},
	}
	for _, tc := range cases {
		problem := usesProblem(tc.uses)
		want(t, (problem == "") == tc.ok, "usesProblem(%q) = %q, want ok=%v", tc.uses, problem, tc.ok)
	}
}

// hasMarker reports whether raw contains a hidden HTML comment starting with
// reqmd, the handle pr-report greps for before updating instead of appending.
func hasMarker(raw string) bool {
	for _, line := range strings.Split(raw, "\n") {
		if i := strings.Index(line, "<!--"); i >= 0 &&
			strings.HasPrefix(strings.TrimSpace(strings.ToLower(line[i+len("<!--"):])), "reqmd") {
			return true
		}
	}
	return false
}
