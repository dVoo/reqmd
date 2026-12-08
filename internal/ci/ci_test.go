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

// prReportHarness extracts the shipped jq renderer from the composite action
// and runs it the way the action step does: the reports arrive through
// --slurpfile (never OS ARG_MAX) and every other value is a --arg. The program
// is read out of the action rather than duplicated, so a jq typo, a broken
// fence or a dead link fails here instead of in a consumer's workflow.
type prReportHarness struct {
	jq      string
	program string
}

// Blob bases the harness passes unless a case overrides them.
const (
	headBlobBase = "https://github.com/dVoo/demo/blob/headsha0000"
	baseBlobBase = "https://github.com/dVoo/demo/blob/basesha0000"
)

// reportInput is one renderer invocation. An empty Check or Diff means "no
// report for this step" (the action passes [null] then).
type reportInput struct {
	Check      string
	Diff       string
	ExitCode   int
	MaxEntries int
	// SpecDir is the checked-out spec directory passed as spec_dir; empty
	// means ".", the repository root.
	SpecDir  string
	HeadBlob string
	BaseBlob string
	// NoRepo reproduces a deleted fork: no repository slug, so no links.
	NoRepo bool
}

type renderedReport struct {
	Core       string `json:"core"`
	Body       string `json:"body"`
	HasChanges bool   `json:"has_changes"`
}

func newPRReportHarness(t *testing.T) *prReportHarness {
	t.Helper()
	jq, err := exec.LookPath("jq")
	if err != nil {
		t.Skip("jq not installed")
	}
	root := repoRoot(t)
	action := load(t, root, filepath.Join(root, ".github", "actions", "pr-report", "action.yml"))

	// The program is the text between the jq invocation and its redirect.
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
	return &prReportHarness{jq: jq, program: program}
}

func (h *prReportHarness) render(t *testing.T, in reportInput) renderedReport {
	t.Helper()
	maxEntries := in.MaxEntries
	if maxEntries == 0 {
		maxEntries = 20
	}
	specDir := in.SpecDir
	if specDir == "" {
		specDir = "."
	}
	headBlob, baseBlob := in.HeadBlob, in.BaseBlob
	if headBlob == "" {
		headBlob = headBlobBase
	}
	if baseBlob == "" {
		baseBlob = baseBlobBase
	}
	if in.NoRepo {
		headBlob, baseBlob = "", ""
	}
	args := []string{
		"-n",
		"--argjson", "exit_code", strconv.Itoa(in.ExitCode),
		"--argjson", "max_entries", strconv.Itoa(maxEntries),
		"--arg", "strict_input", "false",
		"--arg", "spec_dir", specDir,
		"--arg", "dir_code", "code",
		"--arg", "check_err_prose", "",
		"--arg", "diff_note_prose", "",
		"--arg", "footer", "footer",
		"--arg", "head_blob", headBlob,
		"--arg", "base_blob", baseBlob,
	}
	for _, report := range []struct{ name, body string }{{"check", in.Check}, {"diff", in.Diff}} {
		if report.body == "" {
			args = append(args, "--argjson", report.name, "[null]")
			continue
		}
		path := filepath.Join(t.TempDir(), report.name+".json")
		if err := os.WriteFile(path, []byte(report.body), 0o600); err != nil {
			t.Fatal(err)
		}
		args = append(args, "--slurpfile", report.name, path)
	}
	args = append(args, "-f", h.program)

	var stderr strings.Builder
	cmd := exec.Command(h.jq, args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("jq: %v\n%s", err, stderr.String())
	}
	var got renderedReport
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("jq rendered invalid JSON: %v\n%s", err, out)
	}
	return got
}

// Fixtures shared by the renderer cases: a clean tree, a warnings-only tree
// with grouped version pins, and a failing tree whose schema edit fans out
// across documents.
const (
	checkCleanJSON = `{
  "documents": [{"path": "requirements", "schema_title": "Software",
    "requirements": [{"id": "SW-001", "valid": true}], "req_count": 1}],
  "parse_errors": [],
  "summary": {"total": 29, "valid": 29, "invalid": 0, "parse_errors": 0, "warnings": 0},
  "version": 1, "exit_code": 0
}`

	diffCleanJSON = `{
  "tag1": "1f0e3e2aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "tag2": "HEAD",
  "documents": [{"path": "03-software", "added": 0, "removed": 0, "modified": 0, "unchanged": 29}],
  "added": 0, "removed": 0, "modified": 0, "unchanged": 29
}`

	checkWarnJSON = `{
  "documents": [{"path": "requirements", "schema_title": "Test", "req_count": 3,
    "requirements": [
      {"id": "TST-001", "valid": true, "checks": [{"level": "WARNING", "code": "version-pin",
        "direction": "outdated", "source": "03-test/req.md", "line": 12,
        "message": "outdated version pin: upstream SW-001 is at v4, this requirement still pins ~3"}]},
      {"id": "TST-006", "valid": true, "checks": [{"level": "WARNING", "code": "version-pin",
        "direction": "outdated", "source": "03-test/req.md", "line": 40,
        "message": "outdated version pin: upstream SW-001 is at v4, this requirement still pins ~3"}]},
      {"id": "SW-001", "valid": true, "checks": [{"level": "INFO", "code": "verdict",
        "outcome": "pass", "source": "tests/sw.md", "message": "verified: pass"}]}
    ]}],
  "parse_errors": [],
  "summary": {"total": 46, "valid": 46, "invalid": 0, "parse_errors": 0, "warnings": 2},
  "version": 1, "exit_code": 0
}`

	diffWarnJSON = `{
  "tag1": "1f0e3e2aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "tag2": "HEAD",
  "documents": [{"path": "03-software", "added": 0, "removed": 0, "modified": 1, "unchanged": 28,
    "requirements": [{"id": "SW-001", "category": "modified", "title": "Software requirement",
      "docPath": "03-software", "source": "03-software/req.md", "line": 7,
      "attrChanges": [{"key": "version", "oldVal": 3, "newVal": 4}],
      "bodyDiff": {"lines": ["@@ -2,2 +2,4 @@", " a", "-b", "+c", "+d"], "added": 2, "removed": 1}}]}],
  "added": 0, "removed": 0, "modified": 1, "unchanged": 28
}`

	checkFailJSON = `{
  "documents": [{"path": "requirements", "schema_title": "Test", "req_count": 2,
    "requirements": [
      {"id": "TST-001", "valid": false, "checks": [{"level": "ERROR", "code": "version-pin",
        "direction": "predated", "source": "03-test/req.md", "line": 12,
        "message": "outdated version pin: upstream SW-001 is at v4, this requirement still pins ~3"}]},
      {"id": "TST-006", "valid": false, "checks": [{"level": "ERROR", "code": "version-pin",
        "direction": "outdated", "source": "03-test/req.md", "line": 40,
        "message": "outdated version pin: upstream SW-001 is at v4, this requirement still pins ~3"}]}
    ]}],
  "parse_errors": [],
  "summary": {"total": 46, "valid": 44, "invalid": 2, "parse_errors": 0, "warnings": 0, "strict": true},
  "version": 1, "exit_code": 1
}`

	diffFailJSON = `{
  "tag1": "1f0e3e2aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "tag2": "HEAD",
  "documents": [
    {"path": "01-stakeholder", "added": 1, "removed": 0, "modified": 0, "unchanged": 2,
      "requirements": [{"id": "STK-001", "category": "added", "title": "Stakeholder need",
        "docPath": "01-stakeholder", "source": "01-stakeholder/req.md", "line": 5}]},
    {"path": "03-software", "added": 0, "removed": 1, "modified": 1, "unchanged": 26,
      "requirements": [
        {"id": "SW-001", "category": "modified", "title": "Software requirement",
          "docPath": "03-software", "source": "03-software/req.md", "line": 7,
          "attrChanges": [{"key": "version", "oldVal": 3, "newVal": 4}],
          "bodyDiff": {"lines": ["@@ -2,2 +2,4 @@", " a", "-b", "+c", "+d"], "added": 2, "removed": 1}},
        {"id": "SW-009", "category": "removed", "title": "Old thing",
          "docPath": "03-software", "source": "03-software/old.md", "line": 3}]}
  ],
  "schemas": [
    {"path": "01-stakeholder", "changes": [{"path": "properties.verify.enum",
      "oldVal": ["pass", "fail", "skipped"], "newVal": ["pass", "fail", "skipped", "tbd"],
      "origin": "schemas/base.yaml"}]},
    {"path": "02-system", "changes": [{"path": "properties.verify.enum",
      "oldVal": ["pass", "fail", "skipped"], "newVal": ["pass", "fail", "skipped", "tbd"],
      "origin": "schemas/base.yaml"}]},
    {"path": "03-software", "changes": [{"path": "properties.verify.enum",
      "oldVal": ["pass", "fail", "skipped"], "newVal": ["pass", "fail", "skipped", "tbd"],
      "origin": "schemas/base.yaml"}]},
    {"path": "04-test", "changes": [
      {"path": "properties.verify.enum", "oldVal": ["pass", "fail", "skipped"],
        "newVal": ["pass", "fail", "skipped", "tbd"], "origin": "schemas/base.yaml"},
      {"path": "properties.status.type", "oldVal": ["draft", "active"], "newVal": ["active"]}]}
  ],
  "added": 1, "removed": 1, "modified": 1, "unchanged": 28
}`
)

// TestPRReportRendersProseDiff runs the pr-report jq program against prose-only
// diffs. Nothing else exercises the renderer, so a jq typo, a broken dynamic
// fence or a regression in has_changes would only surface in a consumer's
// workflow.
func TestPRReportRendersProseDiff(t *testing.T) {
	h := newPRReportHarness(t)
	triple := strings.Repeat("`", 3)

	t.Run("body fence widens, carries the diff language and has_changes is true", func(t *testing.T) {
		got := h.render(t, reportInput{Check: checkCleanJSON, Diff: `{
  "tag1": "v1", "tag2": "v2", "added": 0, "removed": 0, "modified": 1, "unchanged": 0,
  "documents": [{"path": "sw", "added": 0, "removed": 0, "modified": 1, "unchanged": 0,
    "requirements": [{"id": "SW-001", "category": "modified", "docPath": "sw",
      "bodyDiff": {"lines": ["-old ` + triple + ` fence", "+new"], "added": 1, "removed": 1}}]}]
}`})
		if !got.HasChanges {
			t.Error("has_changes = false for a prose-only diff, want true")
		}
		for _, want := range []string{
			"#### Description changes (1)",
			"`body` (+1/-1)",
			"````diff\n-old ``` fence\n+new\n````",
		} {
			if !strings.Contains(got.Core, want) {
				t.Errorf("report does not contain %q:\n%s", want, got.Core)
			}
		}
	})

	t.Run("omitted lines are named", func(t *testing.T) {
		got := h.render(t, reportInput{Check: checkCleanJSON, Diff: `{
  "tag1": "v1", "tag2": "v2", "added": 0, "removed": 0, "modified": 1, "unchanged": 0,
  "documents": [{"path": "sw", "added": 0, "removed": 0, "modified": 1, "unchanged": 0,
    "requirements": [{"id": "SW-001", "category": "modified", "docPath": "sw",
      "rationaleDiff": {"lines": ["-a", "+b"], "added": 5, "removed": 2, "omitted": 3}}]}]
}`})
		for _, want := range []string{
			"_Rationale:_",
			"`rationale` (+5/-2)",
			"```diff\n-a\n+b\n... (3 more lines omitted)\n```",
		} {
			if !strings.Contains(got.Core, want) {
				t.Errorf("report does not contain %q:\n%s", want, got.Core)
			}
		}
	})

	t.Run("added row carrying prose is not a description change", func(t *testing.T) {
		got := h.render(t, reportInput{Check: checkCleanJSON, Diff: `{
  "tag1": "v1", "tag2": "v2", "added": 1, "removed": 0, "modified": 0, "unchanged": 0,
  "documents": [{"path": "sw", "added": 1, "removed": 0, "modified": 0, "unchanged": 0,
    "requirements": [{"id": "SW-001", "category": "added", "docPath": "sw",
      "bodyDiff": {"lines": ["+new"], "added": 1, "removed": 0}}]}]
}`})
		if strings.Contains(got.Core, "#### Description changes") {
			t.Errorf("an added row must not render a description section:\n%s", got.Core)
		}
	})
}

// TestPRReportVerdictAlerts pins the banner: CAUTION when the check failed,
// WARNING when it passed with warnings, nothing at all on a clean pass, and no
// zero counters anywhere in the counts line.
func TestPRReportVerdictAlerts(t *testing.T) {
	h := newPRReportHarness(t)

	t.Run("clean pass has no alert and keeps the unchanged counter", func(t *testing.T) {
		core := h.render(t, reportInput{Check: checkCleanJSON, Diff: diffCleanJSON}).Core
		want(t, strings.Contains(core, "### ✅ reqmd check passed"), "clean pass lost its heading:\n%s", core)
		want(t, !strings.Contains(core, "> [!"), "a clean pass must not paint an alert (a TIP alert titles itself Tip):\n%s", core)
		want(t, strings.Contains(core, "no requirement changes (29 unchanged)"), "clean pass must name the unchanged count:\n%s", core)
		for _, zero := range []string{"0 parse errors", "0 warnings", "+0", "-0"} {
			want(t, !strings.Contains(core, zero), "clean pass still prints %q:\n%s", zero, core)
		}
	})

	t.Run("a real change drops the unchanged counter", func(t *testing.T) {
		core := h.render(t, reportInput{Check: checkCleanJSON, Diff: diffWarnJSON}).Core
		want(t, strings.Contains(core, "**~1** modified"), "modified count missing:\n%s", core)
		want(t, !strings.Contains(core, "unchanged"), "a changed diff must not print the unchanged counter:\n%s", core)
	})

	t.Run("a schema-only change drops the unchanged counter too", func(t *testing.T) {
		core := h.render(t, reportInput{Check: checkCleanJSON, Diff: `{
  "tag1": "v1", "tag2": "v2", "added": 0, "removed": 0, "modified": 0, "unchanged": 3,
  "documents": [{"path": "sw", "added": 0, "removed": 0, "modified": 0, "unchanged": 3}],
  "schemas": [{"path": "sw", "added": ["owner"], "removed": ["legacy"]}],
  "added": 0, "removed": 0, "modified": 0, "unchanged": 3
}`}).Core
		want(t, strings.Contains(core, "no requirement changes\n"), "schema-only diff lost its changes line:\n%s", core)
		want(t, !strings.Contains(core, "unchanged"), "unchanged count printed although the schema changed:\n%s", core)
	})

	t.Run("warnings only paint a WARNING alert", func(t *testing.T) {
		core := h.render(t, reportInput{Check: checkWarnJSON, Diff: diffWarnJSON}).Core
		want(t, strings.Contains(core, "> [!WARNING]\n> **Checks:**"), "warnings-only pass lost its alert:\n%s", core)
		want(t, strings.Contains(core, "2 warnings"), "warnings count missing:\n%s", core)
		want(t, !strings.Contains(core, "[!CAUTION]"), "a passing check must not paint CAUTION:\n%s", core)
		want(t, !strings.Contains(core, "0 parse errors"), "zero parse errors printed:\n%s", core)
		// The verdict rows `check --json` emits with results attached.
		want(t, strings.Contains(core, "· verdicts: 1 pass"), "verdict tally missing:\n%s", core)
	})

	t.Run("a failing check paints a CAUTION alert and no green tick", func(t *testing.T) {
		core := h.render(t, reportInput{Check: checkFailJSON, Diff: diffFailJSON, ExitCode: 1}).Core
		want(t, strings.Contains(core, "> [!CAUTION]\n> **Checks:**"), "failing check lost its alert:\n%s", core)
		want(t, strings.Contains(core, "### ❌ reqmd check failed"), "failing check lost its heading:\n%s", core)
		want(t, !strings.Contains(core, "✅"), "a failing report must not contain a green tick:\n%s", core)
		want(t, !strings.Contains(core, "[!WARNING]"), "a failing report must not paint WARNING:\n%s", core)
	})
}

// TestPRReportGroupsFindings pins one row per (level, code) with the affected
// requirements indented below it, and the repin next step for outdated pins
// only.
func TestPRReportGroupsFindings(t *testing.T) {
	h := newPRReportHarness(t)

	t.Run("shared message is hoisted with the requirements below", func(t *testing.T) {
		core := h.render(t, reportInput{Check: checkWarnJSON, Diff: diffWarnJSON}).Core
		for _, want := range []string{
			"#### Findings (2)",
			"- ⚠️ **`version-pin` (2)** — outdated version pin: upstream SW-001 is at v4, this requirement still pins ~3",
			"  - [`TST-001`](" + headBlobBase + "/03-test/req.md#L12)",
			"  - [`TST-006`](" + headBlobBase + "/03-test/req.md#L40)",
			"> [!NOTE]\n> **Next step:** Run `reqmd repin .` to update 2 outdated version pins. (It never rewrites predated pins.)",
		} {
			if !strings.Contains(core, want) {
				t.Errorf("report does not contain %q:\n%s", want, core)
			}
		}
	})

	t.Run("different messages fall back to per-item rows", func(t *testing.T) {
		core := h.render(t, reportInput{Diff: diffCleanJSON, Check: `{
  "documents": [{"path": "requirements", "schema_title": "Test", "req_count": 2,
    "requirements": [
      {"id": "BR-001", "valid": false, "checks": [{"level": "ERROR", "code": "broken-ref", "message": "ref to SW-404 does not resolve"}]},
      {"id": "BR-002", "valid": false, "checks": [{"level": "ERROR", "code": "broken-ref", "message": "ref to SW-405 does not resolve"}]}
    ]}],
  "summary": {"total": 2, "valid": 0, "invalid": 2, "parse_errors": 0, "warnings": 0},
  "version": 1, "exit_code": 1
}`}).Core
		want(t, strings.Contains(core, "- ❌ **`broken-ref` (2)**\n"),
			"a group with differing messages must not hoist one of them:\n%s", core)
		want(t, strings.Contains(core, "  - `BR-001` — ref to SW-404 does not resolve"), "per-item message missing:\n%s", core)
		want(t, strings.Contains(core, "  - `BR-002` — ref to SW-405 does not resolve"), "per-item message missing:\n%s", core)
	})

	t.Run("predated pins get no repin next step", func(t *testing.T) {
		core := h.render(t, reportInput{Diff: diffCleanJSON, Check: `{
  "documents": [{"path": "requirements", "schema_title": "Test", "req_count": 1,
    "requirements": [{"id": "TST-001", "valid": false, "checks": [{"level": "ERROR", "code": "version-pin",
      "direction": "predated", "message": "outdated version pin: upstream SW-001 is at v4, this requirement still pins ~3"}]}]}],
  "summary": {"total": 1, "valid": 0, "invalid": 1, "parse_errors": 0, "warnings": 0},
  "version": 1, "exit_code": 1
}`}).Core
		want(t, !strings.Contains(core, "reqmd repin"), "a predated pin must not invite a repin:\n%s", core)
	})
}

// TestPRReportTallyOrder pins the verdict segment: non-zero outcomes only, in
// canonical order, at most three, before the strict marker.
func TestPRReportTallyOrder(t *testing.T) {
	h := newPRReportHarness(t)
	core := h.render(t, reportInput{Diff: diffCleanJSON, Check: `{
  "documents": [{"path": "requirements", "schema_title": "Test", "req_count": 5,
    "requirements": [
      {"id": "SW-001", "valid": true, "checks": [{"level": "INFO", "code": "verdict", "outcome": "pass"}]},
      {"id": "SW-002", "valid": true, "checks": [{"level": "INFO", "code": "verdict", "outcome": "pass"}]},
      {"id": "SW-003", "valid": false, "checks": [{"level": "INFO", "code": "verdict", "outcome": "fail"}]},
      {"id": "SW-004", "valid": true, "checks": [{"level": "INFO", "code": "verdict", "outcome": "inconclusive"}]},
      {"id": "SW-005", "valid": true, "checks": [{"level": "INFO", "code": "verdict", "outcome": "skipped"}]}
    ]}],
  "summary": {"total": 5, "valid": 4, "invalid": 1, "parse_errors": 0, "warnings": 0, "strict": true},
  "version": 1, "exit_code": 1
}`}).Core
	want(t, strings.Contains(core, "· verdicts: 2 pass · 1 fail · 1 inconclusive · strict"),
		"verdict tally is not canonical, capped or ordered before strict:\n%s", core)
	want(t, !strings.Contains(core, "1 skipped"), "a fourth outcome must not be printed:\n%s", core)
}

// TestPRReportCapsFindingItems pins max-entries as a finding-item budget rather
// than a group budget: the fold counts findings, so a huge tree still shows
// rows instead of one header.
func TestPRReportCapsFindingItems(t *testing.T) {
	h := newPRReportHarness(t)
	core := h.render(t, reportInput{MaxEntries: 2, Diff: diffCleanJSON, Check: `{
  "documents": [{"path": "requirements", "schema_title": "Test", "req_count": 4,
    "requirements": [
      {"id": "SW-001", "valid": false, "checks": [{"level": "ERROR", "code": "broken-ref", "message": "a"}]},
      {"id": "SW-002", "valid": false, "checks": [{"level": "ERROR", "code": "broken-ref", "message": "b"}]},
      {"id": "SW-003", "valid": false, "checks": [{"level": "ERROR", "code": "untraced", "message": "c"}]},
      {"id": "SW-004", "valid": false, "checks": [{"level": "ERROR", "code": "untraced", "message": "d"}]}
    ]}],
  "summary": {"total": 4, "valid": 0, "invalid": 4, "parse_errors": 0, "warnings": 0},
  "version": 1, "exit_code": 1
}`}).Core
	// Two items fit inline: one from each group. The rest folds, and the fold
	// is labelled with finding counts.
	for _, want := range []string{
		"#### Findings (4)",
		"- ❌ **`broken-ref` (2)**",
		"- ❌ **`untraced` (2)**",
		"<summary>Show 2 of the remaining 2 findings</summary>",
	} {
		if !strings.Contains(core, want) {
			t.Errorf("report does not contain %q:\n%s", want, core)
		}
	}
}

// TestPRReportPrefixesDirForLinks pins the path prefix: a diff source is
// spec-relative while a check finding already carries the dir, so the prefix is
// added exactly once.
func TestPRReportPrefixesDirForLinks(t *testing.T) {
	h := newPRReportHarness(t)
	core := h.render(t, reportInput{SpecDir: "requirements", Check: `{
  "documents": [{"path": "requirements", "schema_title": "Test", "req_count": 1,
    "requirements": [{"id": "TST-001", "valid": true, "checks": [{"level": "WARNING", "code": "version-pin",
      "direction": "outdated", "source": "requirements/03-test/req.md", "line": 12, "message": "outdated version pin"}]}]}],
  "summary": {"total": 1, "valid": 1, "invalid": 0, "parse_errors": 0, "warnings": 1},
  "version": 1, "exit_code": 0
}`, Diff: diffWarnJSON}).Core
	for _, want := range []string{
		// Already carries the dir: no second prefix.
		"[`TST-001`](" + headBlobBase + "/requirements/03-test/req.md#L12)",
		// Spec-relative: prefixed once.
		"[`SW-001`](" + headBlobBase + "/requirements/03-software/req.md#L7)",
	} {
		if !strings.Contains(core, want) {
			t.Errorf("report does not contain %q:\n%s", want, core)
		}
	}
	want(t, !strings.Contains(core, "requirements/requirements/"), "the dir prefix was applied twice:\n%s", core)
}

// TestPRReportDedupesSchemaChanges pins one bullet per distinct (path, oldVal,
// newVal) with a set delta instead of a truncated pair of arrays.
func TestPRReportDedupesSchemaChanges(t *testing.T) {
	h := newPRReportHarness(t)
	core := h.render(t, reportInput{Check: checkFailJSON, Diff: diffFailJSON, ExitCode: 1}).Core

	for _, want := range []string{
		"#### Schema changes (2)",
		// Set-delta values are code spans, so a spec value can never inject a
		// mention or markdown: the rendered form is ``"tbd"``, not "tbd".
		"- `01-stakeholder` `properties.verify.enum`: added `\"tbd\"` (4 docs) via `schemas/base.yaml`",
		"- `04-test` `properties.status.type`: removed `\"draft\"`",
		"<summary>Documents</summary>",
		"  - `04-test`",
	} {
		if !strings.Contains(core, want) {
			t.Errorf("report does not contain %q:\n%s", want, core)
		}
	}
	want(t, !strings.Contains(core, "[...]"), "schema change still collapses to a truncated array:\n%s", core)
	want(t, strings.Count(core, "properties.verify.enum") == 1,
		"the same schema edit rendered %d times, want once:\n%s", strings.Count(core, "properties.verify.enum"), core)
}

// TestPRReportLinksAndBudget pins the fork-correct blob links (head for
// added/modified, base for removed, an anchor at the requirement heading) and
// the links-off budget tier that strips them again.
func TestPRReportLinksAndBudget(t *testing.T) {
	h := newPRReportHarness(t)

	t.Run("anchored, file-only and code-span rows", func(t *testing.T) {
		core := h.render(t, reportInput{Check: checkCleanJSON, Diff: `{
  "tag1": "v1", "tag2": "v2", "added": 0, "removed": 0, "modified": 3, "unchanged": 0,
  "documents": [{"path": "sw", "added": 0, "removed": 0, "modified": 3, "unchanged": 0,
    "requirements": [
      {"id": "SW-001", "category": "modified", "docPath": "sw", "source": "sw/req.md", "line": 9},
      {"id": "SW-002", "category": "modified", "docPath": "sw", "source": "sw/req.md"},
      {"id": "SW-003", "category": "modified", "docPath": "sw"}]}],
  "added": 0, "removed": 0, "modified": 3, "unchanged": 0
}`}).Core
		for _, want := range []string{
			// source + line: anchored at the requirement heading.
			"[`SW-001`](" + headBlobBase + "/sw/req.md#L9)",
			// source only: the file, no anchor.
			"[`SW-002`](" + headBlobBase + "/sw/req.md) ",
			// neither: a code span, and the document path as the file.
			"| ~ modified | `SW-003` | `sw` |",
		} {
			if !strings.Contains(core, want) {
				t.Errorf("report does not contain %q:\n%s", want, core)
			}
		}
	})

	t.Run("removed requirements link to the base commit", func(t *testing.T) {
		core := h.render(t, reportInput{Check: checkCleanJSON, Diff: diffFailJSON}).Core
		want(t, strings.Contains(core, "[`SW-009`]("+baseBlobBase+"/03-software/old.md#L3)"),
			"a removed requirement must link to the base commit:\n%s", core)
		want(t, strings.Contains(core, "[`STK-001`]("+headBlobBase+"/01-stakeholder/req.md#L5)"),
			"an added requirement must link to the head commit:\n%s", core)
	})

	t.Run("no repository slug means no links", func(t *testing.T) {
		core := h.render(t, reportInput{Check: checkWarnJSON, Diff: diffWarnJSON, NoRepo: true}).Core
		want(t, !strings.Contains(core, "]("), "a deleted fork (no repo slug) must not emit a dead link:\n%s", core)
		want(t, strings.Contains(core, "  - `TST-001`"), "the finding must degrade to a code span:\n%s", core)
	})

	t.Run("wide blob URLs are dropped before sections are", func(t *testing.T) {
		// A 30,000-character blob base puts two linked rows over the 60,000
		// character budget; the links-off tier has to win before the rows do.
		rows := make([]string, 40)
		for i := range rows {
			rows[i] = fmt.Sprintf(`{"id": "SW-%03d", "category": "modified", "title": "%s", "docPath": "03-software", "source": "03-software/req%03d.md", "line": %d}`,
				i, strings.Repeat("T", 80), i, i+1)
		}
		diff := fmt.Sprintf(`{
  "tag1": "v1", "tag2": "v2", "added": 0, "removed": 0, "modified": 40, "unchanged": 0,
  "documents": [{"path": "03-software", "added": 0, "removed": 0, "modified": 40, "unchanged": 0,
    "requirements": [%s]}],
  "added": 0, "removed": 0, "modified": 40, "unchanged": 0
}`, strings.Join(rows, ",\n"))
		got := h.render(t, reportInput{Check: checkCleanJSON, Diff: diff,
			HeadBlob: "https://github.com/dVoo/demo/blob/" + strings.Repeat("a", 30000)})
		want(t, len(got.Body) <= 60000, "report is %d characters, over the 60,000 budget", len(got.Body))
		want(t, strings.Contains(got.Core, "#### Requirement changes (40)"),
			"the requirement section was dropped instead of its links:\n%s", got.Core)
		want(t, !strings.Contains(got.Core, "#L"), "the links-off tier left an anchor behind:\n%s", got.Core)
		want(t, !strings.Contains(got.Core, "]("), "the links-off tier left a link behind:\n%s", got.Core)
		want(t, strings.Contains(got.Core, "`SW-039`"), "rows vanished with the links:\n%s", got.Core)
	})
}

// TestPRReportSampleComments prints the three comment shapes a reviewer has to
// judge: a clean pass, a warnings-only pass and a failure.
func TestPRReportSampleComments(t *testing.T) {
	h := newPRReportHarness(t)
	for _, tc := range []struct {
		name     string
		check    string
		diff     string
		exitCode int
	}{
		{"pass", checkCleanJSON, diffCleanJSON, 0},
		{"warn", checkWarnJSON, diffWarnJSON, 0},
		{"fail", checkFailJSON, diffFailJSON, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Logf("\n----- %s -----\n%s", tc.name, h.render(t, reportInput{Check: tc.check, Diff: tc.diff, ExitCode: tc.exitCode}).Core)
		})
	}
}

// TestPRReportOnChangeNormalisesHeadSHA guards the sticky comment's on-change
// comparison: every blob link embeds the head commit SHA, so the cores are
// compared with that SHA normalised (and the line anchor left alone).
func TestPRReportOnChangeNormalisesHeadSHA(t *testing.T) {
	root := repoRoot(t)
	action := load(t, root, filepath.Join(root, ".github", "actions", "pr-report", "action.yml"))
	expr := regexp.MustCompile(`sed -E '(s#[^']+#g)'`).FindStringSubmatch(action.raw)
	if expr == nil {
		t.Fatalf("%s: no sed expression normalising the blob SHA", action.rel)
	}
	sha := strings.Repeat("a", 40)
	in := "see " + headBlobBase[:strings.LastIndex(headBlobBase, "/")] + "/" + sha + "/03-software/req.md#L7\n"
	cmd := exec.Command("sed", "-E", expr[1])
	cmd.Stdin = strings.NewReader(in)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("sed -E %q: %v", expr[1], err)
	}
	want(t, strings.Contains(string(out), "/blob/COMMIT/03-software/req.md#L7"),
		"the head SHA is not normalised, so an unrelated push rewrites the comment: %q", string(out))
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
