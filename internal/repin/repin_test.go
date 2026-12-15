package repin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/schema"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// writeFile creates a temp dir, writes content, and returns the dir path
// (caller is responsible for cleanup via t.TempDir()).
func writeFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

// minimalSchema is a permissive JSON Schema for reqmd blocks. Tests
// only need the schema to exist (parser requires it); they don't
// validate the attrs strictly.
const minimalSchema = `type: object
`

// makeTree creates a two-doc spec tree with one upstream (versioned
// at `upVersion`) and one downstream that traces to it with the
// supplied pin (or no pin when pin is ""). The downstream's trace
// line is rendered exactly as supplied so we can assert byte-level
// edits in Apply.
func makeTree(t *testing.T, upVersion int, downTrace string) string {
	t.Helper()
	root := t.TempDir()
	// Upstream doc
	writeFile(t, root, "upstream/schema.yaml", minimalSchema)
	writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\ntitle: Up\nversion: "+
		strconv.Itoa(upVersion)+"\n```\nThe upstream.\n")
	// Downstream doc
	writeFile(t, root, "downstream/schema.yaml", minimalSchema)
	writeFile(t, root, "downstream/dn.md", "## DN-001\n```reqmd\ntitle: Down\ntrace: ["+downTrace+"]\n```\nThe downstream.\n")
	return root
}

// ---------------------------------------------------------------------------
// Build
// ---------------------------------------------------------------------------

func TestBuild_Outdated(t *testing.T) {
	root := makeTree(t, 3, "UP-001~1")
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 1 || res.Deltas[0].Kind != "outdated" {
		t.Fatalf("Build = %+v, want 1 outdated delta", res)
	}
	if res.Outdated != 1 || res.Unpinned != 0 || res.Predated != 0 {
		t.Errorf("counts = (outdated=%d, unpinned=%d, predated=%d), want (1,0,0)",
			res.Outdated, res.Unpinned, res.Predated)
	}
}

func TestBuild_PromoteUnpinned(t *testing.T) {
	root := makeTree(t, 4, "UP-001")
	res, err := Build(root, true, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 1 || res.Deltas[0].Kind != "unpinned" {
		t.Fatalf("Build = %+v, want 1 unpinned delta", res)
	}
	if res.Unpinned != 1 {
		t.Errorf("Unpinned = %d, want 1", res.Unpinned)
	}
}

func TestBuild_NoPromoteUnpinned(t *testing.T) {
	root := makeTree(t, 4, "UP-001")
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 0 {
		t.Errorf("Build = %+v, want no deltas (unpinned skipped without promote)", res)
	}
}

func TestBuild_CurrentIsNoOp(t *testing.T) {
	root := makeTree(t, 3, "UP-001~3")
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 0 {
		t.Errorf("Build = %+v, want empty (pin == upstream.version)", res)
	}
}

// ---------------------------------------------------------------------------
// Apply: file rewrite semantics
// ---------------------------------------------------------------------------

func TestApply_RewritesAttrBlockOnly(t *testing.T) {
	root := makeTree(t, 3, "UP-001~1")
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	rep, err := Apply(root, res.Deltas)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if rep.Applied != 1 {
		t.Fatalf("Applied = %d, want 1", rep.Applied)
	}
	dnPath := filepath.Join(root, "downstream/dn.md")
	got, err := os.ReadFile(dnPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	gotStr := string(got)
	if !strings.Contains(gotStr, "trace: [UP-001~3]") {
		t.Errorf("downstream file missing updated trace, got:\n%s", gotStr)
	}
	if strings.Contains(gotStr, "UP-001~1") {
		t.Errorf("downstream file still contains old pin UP-001~1, got:\n%s", gotStr)
	}
	// Prose body must be preserved.
	if !strings.Contains(gotStr, "The downstream.") {
		t.Errorf("downstream file lost prose body, got:\n%s", gotStr)
	}
	// Upstream file must be untouched.
	upPath := filepath.Join(root, "upstream/up.md")
	upGot, _ := os.ReadFile(upPath)
	if !strings.Contains(string(upGot), "The upstream.") {
		t.Errorf("upstream file unexpectedly modified:\n%s", string(upGot))
	}
}

func TestApply_PromoteAddsPin(t *testing.T) {
	root := makeTree(t, 5, "UP-001")
	res, err := Build(root, true, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if _, err = Apply(root, res.Deltas); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(got), "trace: [UP-001~5]") {
		t.Errorf("expected pin to be promoted to ~5, got:\n%s", string(got))
	}
}

func TestApply_PreservesProseWithTilde(t *testing.T) {
	// Defensive: ensure strings like "in case ~0 cases" in prose are
	// NOT touched. We put a tilde-bearing phrase in the prose body
	// outside the reqmd block; Apply must not corrupt it.
	root := t.TempDir()
	writeFile(t, root, "upstream/schema.yaml", minimalSchema)
	writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\ntitle: Up\nversion: 3\n```\n")
	writeFile(t, root, "downstream/schema.yaml", minimalSchema)
	writeFile(t, root, "downstream/dn.md", strings.Join([]string{
		"## DN-001",
		"```reqmd",
		"title: Down",
		"trace: [UP-001~1]",
		"```",
		"Prose notes about upstream: in case ~0 cases the pin changes.",
		"",
		"*Rationale:* ~0 is the safe default.",
	}, "\n"))

	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if _, err = Apply(root, res.Deltas); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	s := string(got)
	if !strings.Contains(s, "in case ~0 cases") {
		t.Errorf("prose 'in case ~0 cases' was modified; got:\n%s", s)
	}
	if !strings.Contains(s, "~0 is the safe default") {
		t.Errorf("prose '~0 is the safe default' was modified; got:\n%s", s)
	}
	if !strings.Contains(s, "trace: [UP-001~3]") {
		t.Errorf("reqmd block trace not updated, got:\n%s", s)
	}
}

func TestApply_Idempotent(t *testing.T) {
	root := makeTree(t, 3, "UP-001~1")
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if _, err = Apply(root, res.Deltas); err != nil {
		t.Fatalf("first Apply: %v", err)
	}
	// Second Build should produce no deltas — pin now == upstream.
	res2, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build (post-apply): %v", err)
	}
	if len(res2.Deltas) != 0 {
		t.Errorf("second Build = %+v, want empty (idempotent)", res2)
	}
}

// TestApply_UnpinnedPromoteDoesNotCorruptPinnedSiblings guards
// against a real bug discovered in the smoke test: a naive substring
// match for SourceRef="UP-001" would rewrite the prefix of an
// already-pinned ref "UP-001~3" to "UP-001~3~3". The apply path
// must use whole-ref matching so an unpinned ref never corrupts a
// pinned sibling.
func TestApply_UnpinnedPromoteDoesNotCorruptPinnedSiblings(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "upstream/schema.yaml", minimalSchema)
	writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\nversion: 3\n```\n")
	writeFile(t, root, "downstream/schema.yaml", minimalSchema)
	writeFile(t, root, "downstream/dn.md", strings.Join([]string{
		"## DN-001",
		"```reqmd",
		"title: Already pinned",
		"trace: [UP-001~3, UP-002~9]",
		"```",
		"## DN-002",
		"```reqmd",
		"title: Unpinned",
		"trace: [UP-001, UP-002]",
		"```",
	}, "\n"))
	// Add a second upstream to give the unpinned refs a real target.
	writeFile(t, root, "upstream/up2.md", "## UP-002\n```reqmd\nversion: 9\n```\n")

	// Without --promote, no changes (everything is current or pinned).
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 0 {
		t.Fatalf("Build = %+v, want empty", res)
	}

	// With --promote, the unpinned refs become ~N. The pinned refs
	// must remain untouched: no `~3~3` or `~5~9` corruption.
	res, err = Build(root, true, nil)
	if err != nil {
		t.Fatalf("Build promote: %v", err)
	}
	if _, err = Apply(root, res.Deltas); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	s := string(got)
	// Pinned refs must remain exactly as they were.
	if !strings.Contains(s, "trace: [UP-001~3, UP-002~9]") {
		t.Errorf("pinned refs corrupted; got:\n%s", s)
	}
	// Unpinned refs must now be pinned to upstream version.
	// DN-002's trace (originally UP-001, UP-002) must now be pinned.
	if !strings.Contains(s, "title: Unpinned\ntrace: [UP-001~3, UP-002~9]") {
		t.Errorf("unpinned refs not promoted correctly; got:\n%s", s)
	}
	// Defensive: no doubled `~`s anywhere.
	if strings.Contains(s, "~~") {
		t.Errorf("double-tilde corruption detected; got:\n%s", s)
	}
}

func TestApply_SkipsPredated(t *testing.T) {
	root := makeTree(t, 2, "UP-001~9")
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 1 || res.Deltas[0].Kind != "predated" {
		t.Fatalf("Build = %+v, want 1 predated delta", res)
	}
	rep, err := Apply(root, res.Deltas)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if rep.Applied != 0 {
		t.Errorf("Applied = %d, want 0 (predated never auto-fixed)", rep.Applied)
	}
	if len(rep.Skipped) != 1 {
		t.Errorf("Skipped = %d, want 1", len(rep.Skipped))
	}
	// File must be unchanged.
	got, _ := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if !strings.Contains(string(got), "UP-001~9") {
		t.Errorf("predated pin was rewritten, got:\n%s", string(got))
	}
}

func TestApply_MultipleDeltasSameFile(t *testing.T) {
	// Two requirements in the same file, both outdated against the
	// same upstream at version 5.
	root := t.TempDir()
	writeFile(t, root, "upstream/schema.yaml", minimalSchema)
	writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\ntitle: Up\nversion: 5\n```\n")
	writeFile(t, root, "downstream/schema.yaml", minimalSchema)
	writeFile(t, root, "downstream/dn.md", strings.Join([]string{
		"## DN-001",
		"```reqmd",
		"title: First",
		"trace: [UP-001~1]",
		"```",
		"## DN-002",
		"```reqmd",
		"title: Second",
		"trace: [UP-001~2]",
		"```",
	}, "\n"))
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 2 {
		t.Fatalf("Build = %+v, want 2 deltas", res)
	}
	rep, err := Apply(root, res.Deltas)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if rep.Applied != 2 {
		t.Errorf("Applied = %d, want 2", rep.Applied)
	}
	if rep.Files != 1 {
		t.Errorf("Files = %d, want 1", rep.Files)
	}
	got, _ := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	s := string(got)
	if strings.Contains(s, "UP-001~1") || strings.Contains(s, "UP-001~2") {
		t.Errorf("old pins remain, got:\n%s", s)
	}
	if !strings.Contains(s, "UP-001~5") {
		t.Errorf("new pin ~5 not present, got:\n%s", s)
	}
}

// ---------------------------------------------------------------------------
// newRefFrom
// ---------------------------------------------------------------------------

func TestNewRefFrom(t *testing.T) {
	cases := []struct {
		ref    string
		want   string
		newPin int
	}{
		{ref: "UP-001~1", newPin: 3, want: "UP-001~3"},
		{ref: "upstream/UP-001~1", newPin: 3, want: "upstream/UP-001~3"},
		{ref: "UP-001", newPin: 5, want: "UP-001~5"},                   // unpinned promote
		{ref: "upstream/UP-001", newPin: 5, want: "upstream/UP-001~5"}, // qualified unpinned promote
		{ref: "UP-001~0", newPin: 4, want: "UP-001~4"},                 // ~0 → ~4
	}
	for _, c := range cases {
		d := graph.RepinDelta{SourceRef: c.ref, NewPin: c.newPin}
		got := newRefFrom(d)
		if got != c.want {
			t.Errorf("newRefFrom(%q, pin=%d) = %q, want %q", c.ref, c.newPin, got, c.want)
		}
	}
}

// TestApply_RewritesIndentedAndTildeFences rewrites a ref inside the fence
// shapes only the parser's fence scanner recognises: a fence indented by up to
// three columns and a `~~~` fence. A rewrite scan that required column 0 or
// "```" skipped both silently, reporting the delta as a no-op and leaving a
// stale pin behind.
func TestApply_RewritesIndentedAndTildeFences(t *testing.T) {
	cases := []struct {
		name  string
		open  string
		close string
	}{
		{name: "indented two", open: "  ```reqmd", close: "  ```"},
		{name: "indented three", open: "   ```reqmd", close: "   ```"},
		{name: "tilde fence", open: "~~~reqmd", close: "~~~"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, "upstream/schema.yaml", minimalSchema)
			writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\nversion: 3\n```\n")
			writeFile(t, root, "downstream/schema.yaml", minimalSchema)
			writeFile(t, root, "downstream/dn.md",
				"## DN-001\n"+c.open+"\ntrace: [UP-001~1]\n"+c.close+"\n")

			res, err := Build(root, false, nil)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if len(res.Deltas) != 1 || res.Deltas[0].Kind != "outdated" {
				t.Fatalf("Build = %+v, want 1 outdated delta", res)
			}
			rep, err := Apply(root, res.Deltas)
			if err != nil {
				t.Fatalf("Apply: %v", err)
			}
			if rep.Applied != 1 || rep.Files != 1 {
				t.Errorf("Apply = %+v, want 1 applied in 1 file", rep)
			}
			got, err := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			if !strings.Contains(string(got), "UP-001~3") {
				t.Errorf("pin not rewritten, got:\n%s", got)
			}
			if strings.Contains(string(got), "UP-001~1") {
				t.Errorf("stale pin remains, got:\n%s", got)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// FormatText
// ---------------------------------------------------------------------------

func TestFormatText_Empty(t *testing.T) {
	got := FormatText(Result{ByFile: map[string]int{}})
	if got != "no version-pin changes needed\n" {
		t.Errorf("FormatText(empty) = %q", got)
	}
}

func TestFormatText_Outdated(t *testing.T) {
	res := Result{
		Deltas: []graph.RepinDelta{
			{File: "/x/a.md", ReqID: "A-1", SourceRef: "UP-001~1", NewPin: 3},
		},
		ByFile:   map[string]int{"/x/a.md": 1},
		Outdated: 1,
	}
	got := FormatText(res)
	want := "/x/a.md  A-1  UP-001 → UP-001~3\n1 outdated, 0 unpinned, 0 predated across 1 files.\n"
	if got != want {
		t.Errorf("FormatText = %q, want %q", got, want)
	}
}

// ---------------------------------------------------------------------------
// JSON output
// ---------------------------------------------------------------------------

func TestResultJSON_Roundtrip(t *testing.T) {
	res := Result{
		Deltas: []graph.RepinDelta{
			{Kind: "outdated", ReqID: "DN-001", File: "/x/dn.md", TargetID: "UP-001", SourceRef: "UP-001~1", OldPin: 1, NewPin: 3, NewVersion: 3},
		},
		ByFile:   map[string]int{"/x/dn.md": 1},
		Outdated: 1,
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	// Stable field presence — protects the documented JSON schema.
	for _, key := range []string{`"kind":"outdated"`, `"req_id":"DN-001"`, `"target_id":"UP-001"`, `"source_ref":"UP-001~1"`, `"old_pin":1`, `"new_pin":3`, `"new_version":3`, `"outdated":1`} {
		if !strings.Contains(string(b), key) {
			t.Errorf("JSON missing key %q in: %s", key, string(b))
		}
	}
	// Roundtrip.
	var got Result
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(got.Deltas) != 1 || got.Deltas[0].NewPin != 3 {
		t.Errorf("roundtrip = %+v, want NewPin=3", got)
	}
	if got.Outdated != 1 {
		t.Errorf("roundtrip Outdated = %d, want 1", got.Outdated)
	}
}

// ---------------------------------------------------------------------------
// Sort order — repin reuses graph's sort; this is a regression test
// to ensure Build preserves it.
// ---------------------------------------------------------------------------

func TestBuild_SortedByFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "upstream/schema.yaml", minimalSchema)
	writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\nversion: 5\n```\n")
	// Two downstream docs in non-alphabetical order to verify sort.
	writeFile(t, root, "z/schema.yaml", minimalSchema)
	writeFile(t, root, "z/zz.md", "## Z-1\n```reqmd\ntrace: [UP-001~1]\n```\n")
	writeFile(t, root, "a/schema.yaml", minimalSchema)
	writeFile(t, root, "a/aa.md", "## A-1\n```reqmd\ntrace: [UP-001~2]\n```\n")

	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 2 {
		t.Fatalf("Build = %+v, want 2 deltas", res)
	}
	if !sort.StringsAreSorted([]string{filepath.Base(res.Deltas[0].File), filepath.Base(res.Deltas[1].File)}) {
		// Just confirm /a/ comes before /z/ via a path comparison.
		if res.Deltas[0].File > res.Deltas[1].File {
			t.Errorf("deltas not sorted by file: %v", []string{res.Deltas[0].File, res.Deltas[1].File})
		}
	}
}

// TestApply_PreservesFileMode verifies that rewriting a spec file keeps its
// existing permissions instead of forcing a default mode.
func TestApply_PreservesFileMode(t *testing.T) {
	root := makeTree(t, 3, "UP-001~1")
	dnPath := filepath.Join(root, "downstream/dn.md")
	if err := os.Chmod(dnPath, 0o640); err != nil {
		t.Fatalf("Chmod: %v", err)
	}

	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if _, err := Apply(root, res.Deltas); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	info, err := os.Stat(dnPath)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if got, want := info.Mode().Perm(), os.FileMode(0o640); got != want {
		t.Errorf("file mode = %o, want %o", got, want)
	}
}

// TestApply_FailingFileWritesNothing pins the two-phase apply: every file is
// read and rewritten before any is written, so a file that cannot be read (a
// link escaping the tree) fails the run without a half-applied result behind a
// non-zero exit.
func TestApply_FailingFileWritesNothing(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a.md", "## DN-001\n```reqmd\ntrace: [UP-001~1]\n```\n")
	writeFile(t, root, "b.md", "## DN-002\n```reqmd\ntrace: [UP-001~1]\n```\n")
	outside := t.TempDir()
	writeFile(t, outside, "c.md", "## DN-003\n```reqmd\ntrace: [UP-001~1]\n```\n")
	if err := os.Symlink(filepath.Join(outside, "c.md"), filepath.Join(root, "c.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	delta := func(name string) graph.RepinDelta {
		return graph.RepinDelta{
			Kind:       "outdated",
			File:       filepath.Join(root, name),
			TargetID:   "UP-001",
			SourceRef:  "UP-001~1",
			OldPin:     1,
			NewPin:     5,
			NewVersion: 5,
		}
	}

	if _, err := Apply(root, []graph.RepinDelta{delta("a.md"), delta("b.md"), delta("c.md")}); err == nil {
		t.Fatal("Apply succeeded with a file outside the tree")
	}
	for _, name := range []string{"a.md", "b.md"} {
		got, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(got), "UP-001~1") {
			t.Errorf("%s was rewritten before the failing file was detected:\n%s", name, got)
		}
	}
}

// ---------------------------------------------------------------------------
// Rewrite scope: a pin lives in the trace attribute and nowhere else
// ---------------------------------------------------------------------------

// TestApply_RewritesOnlyTheTraceValue pins that a ref string repeated inside the
// same reqmd block — in disposition-reason, in a custom attribute — is authored
// prose and survives byte for byte, and that a pin repeated inside the trace
// value counts once. Rewriting every textual occurrence turned one outdated pin
// into "applied 3 changes".
func TestApply_RewritesOnlyTheTraceValue(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "upstream/schema.yaml", minimalSchema)
	writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\nversion: 5\n```\n")
	writeFile(t, root, "downstream/schema.yaml", minimalSchema)
	block := strings.Join([]string{
		"trace: [UP-001~3]",
		"disposition: deferred",
		"disposition-reason: seen in UP-001~3 discussion, revisit later",
		"note: UP-001~3 covers this in prose",
		"",
	}, "\n")
	writeFile(t, root, "downstream/dn.md", "## DN-001\n```reqmd\n"+block+"```\n")

	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 1 {
		t.Fatalf("Build = %+v, want 1 delta", res)
	}
	rep, err := Apply(root, res.Deltas)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if rep.Applied != 1 {
		t.Errorf("Applied = %d, want 1 (one pin, not three text replacements)", rep.Applied)
	}
	got, err := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	want := "## DN-001\n```reqmd\n" + strings.Join([]string{
		"trace: [UP-001~5]",
		"disposition: deferred",
		"disposition-reason: seen in UP-001~3 discussion, revisit later",
		"note: UP-001~3 covers this in prose",
		"",
	}, "\n") + "```\n"
	if string(got) != want {
		t.Errorf("rewrite touched more than the trace value:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// TestApply_CountsOneDuplicatePinOnce covers a trace that spells the same pin
// twice: both occurrences are the same claim, so both are rewritten and the
// apply report says one.
func TestApply_CountsOneDuplicatePinOnce(t *testing.T) {
	root := makeTree(t, 5, "UP-001~3, UP-001~3")
	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 1 {
		t.Fatalf("Build = %+v, want 1 delta (identical refs are one claim)", res)
	}
	rep, err := Apply(root, res.Deltas)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if rep.Applied != 1 {
		t.Errorf("Applied = %d, want 1", rep.Applied)
	}
	got, _ := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if !strings.Contains(string(got), "trace: [UP-001~5, UP-001~5]") {
		t.Errorf("duplicate pin not rewritten in place, got:\n%s", got)
	}
}

// TestApply_RewritesEveryStalePinOnARepeatedTarget pins that a trace list
// naming the same target twice is fully repinned: a stale pin must never
// survive behind a later ref, and a second repin has nothing left to do.
func TestApply_RewritesEveryStalePinOnARepeatedTarget(t *testing.T) {
	cases := []struct {
		name    string
		trace   string
		want    string
		changes int
	}{
		{"both stale", "UP-001~4, UP-001~1", "UP-001~5, UP-001~5", 2},
		{"stale then current", "UP-001~4, UP-001~5", "UP-001~5, UP-001~5", 1},
		{"identical repeat", "UP-001~4, UP-001~4", "UP-001~5, UP-001~5", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := makeTree(t, 5, c.trace)
			res, err := Build(root, false, nil)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if len(res.Deltas) != c.changes {
				t.Fatalf("Build = %+v, want %d deltas", res, c.changes)
			}
			rep, err := Apply(root, res.Deltas)
			if err != nil {
				t.Fatalf("Apply: %v", err)
			}
			if rep.Applied != c.changes {
				t.Errorf("Applied = %d, want %d", rep.Applied, c.changes)
			}
			got, err := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			if want := "trace: [" + c.want + "]"; !strings.Contains(string(got), want) {
				t.Errorf("want %q, got:\n%s", want, got)
			}

			// Idempotent: nothing stale is left for a second run.
			res, err = Build(root, false, nil)
			if err != nil {
				t.Fatalf("Build again: %v", err)
			}
			if len(res.Deltas) != 0 {
				t.Errorf("second Build = %+v, want no deltas", res)
			}
		})
	}
}

// TestApply_SkipsVersionPinSuppressedBlock pins that a block opting out of the
// version-pin check is never rewritten. The graph proposes no change for it, so
// rewriting it deleted the suppression's reason without a trace.
func TestApply_SkipsVersionPinSuppressedBlock(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "upstream/schema.yaml", minimalSchema)
	writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\nversion: 5\n```\n")
	writeFile(t, root, "downstream/schema.yaml", minimalSchema)
	writeFile(t, root, "downstream/dn.md",
		"# Downstream\n\n"+
			mdBlock("DN-100", "trace: [UP-001~3]\n")+
			mdBlock("DN-200", "trace: [UP-001~3]\nreqmd-suppress: [version-pin]\n"))

	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 1 || res.Deltas[0].ReqID != "DN-100" {
		t.Fatalf("Build = %+v, want the single unsuppressed delta", res)
	}
	rep, err := Apply(root, res.Deltas)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if rep.Applied != 1 {
		t.Errorf("Applied = %d, want 1", rep.Applied)
	}
	got, _ := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	s := string(got)
	if !strings.Contains(s, "trace: [UP-001~5]\n```\n\n## DN-200") {
		t.Errorf("unsuppressed pin not rewritten, got:\n%s", s)
	}
	if !strings.Contains(s, "trace: [UP-001~3]\nreqmd-suppress: [version-pin]") {
		t.Errorf("suppressed block was rewritten, got:\n%s", s)
	}

	res2, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build (post-apply): %v", err)
	}
	if len(res2.Deltas) != 0 {
		t.Errorf("Build after apply = %+v, want empty (suppression still honoured)", res2.Deltas)
	}
}

// TestApply_RewritesQuotedRefs pins that a quoted trace item is the same pin as
// an unquoted one. A quote was not a ref boundary, so check kept proposing the
// delta and Apply kept finding nothing to write — forever.
func TestApply_RewritesQuotedRefs(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "upstream/schema.yaml", minimalSchema)
	writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\nversion: 5\n```\n")
	writeFile(t, root, "downstream/schema.yaml", minimalSchema)
	writeFile(t, root, "downstream/dn.md",
		"# Downstream\n\n"+
			mdBlock("DN-010", "trace: [\"UP-001~3\"]\n")+
			mdBlock("DN-020", "trace: ['UP-001~3']\n"))

	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 2 {
		t.Fatalf("Build = %+v, want 2 deltas", res)
	}
	rep, err := Apply(root, res.Deltas)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if rep.Applied != 2 {
		t.Errorf("Applied = %d, want 2", rep.Applied)
	}
	got, _ := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	s := string(got)
	if !strings.Contains(s, `trace: ["UP-001~5"]`) || !strings.Contains(s, `trace: ['UP-001~5']`) {
		t.Errorf("quoted refs not rewritten, got:\n%s", s)
	}
}

// TestApply_UnclosedFenceAtEOF pins that a reqmd fence left open at EOF is still
// rewritten: the parse reads it as the requirement's attributes to the end of
// the file, so the rewrite must see the same range. Yielding no range left the
// delta permanently unapplied.
func TestApply_UnclosedFenceAtEOF(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "upstream/schema.yaml", minimalSchema)
	writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\nversion: 5\n```\n")
	writeFile(t, root, "downstream/schema.yaml", minimalSchema)
	writeFile(t, root, "downstream/dn.md", "## DN-010\n```reqmd\ntrace: [UP-001~3]\n")

	res, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Deltas) != 1 {
		t.Fatalf("Build = %+v, want 1 delta", res)
	}
	rep, err := Apply(root, res.Deltas)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if rep.Applied != 1 {
		t.Errorf("Applied = %d, want 1", rep.Applied)
	}
	got, _ := os.ReadFile(filepath.Join(root, "downstream/dn.md"))
	if string(got) != "## DN-010\n```reqmd\ntrace: [UP-001~5]\n" {
		t.Errorf("unclosed block not rewritten in place, got:\n%s", got)
	}
	res2, err := Build(root, false, nil)
	if err != nil {
		t.Fatalf("Build (post-apply): %v", err)
	}
	if len(res2.Deltas) != 0 {
		t.Errorf("Build after apply = %+v, want empty (idempotent)", res2.Deltas)
	}
}

// mdBlock renders a requirement heading plus its raw ```reqmd block body.
func mdBlock(id, attrs string) string {
	return "## " + id + "\n```reqmd\n" + attrs + "```\n\n"
}

// ---------------------------------------------------------------------------
// Applicable: the count the prompt and the summary may promise
// ---------------------------------------------------------------------------

// TestApplicable_ExcludesPredated pins that the prompt's count is the number of
// pins Apply will write. Predated findings are surfaced in the change list and
// skipped, so counting them promised work the run could not do.
func TestApplicable_ExcludesPredated(t *testing.T) {
	deltas := []graph.RepinDelta{
		{Kind: "outdated", File: "/x/a.md", SourceRef: "UP-001~1", NewPin: 3},
		{Kind: "predated", File: "/x/b.md", SourceRef: "UP-002~9", NewPin: 3},
		{Kind: "unpinned", File: "/x/a.md", SourceRef: "UP-003", NewPin: 3},
		{Kind: "predated", File: "/x/a.md", SourceRef: "UP-004~9", NewPin: 1},
	}
	changes, files := Applicable(deltas)
	if changes != 2 || files != 1 {
		t.Errorf("Applicable = (%d, %d), want (2, 1)", changes, files)
	}
	if changes, files := Applicable(nil); changes != 0 || files != 0 {
		t.Errorf("Applicable(nil) = (%d, %d), want (0, 0)", changes, files)
	}
}

// composedBase is a vendored shared schema: the downstream document composes it
// by canonical $id, so repin only works over a tree whose schema *compiles*
// through the registry.
const composedBase = `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.test/repin/base.json
title: Shared base
type: object
properties:
  asil:
    type: string
    enum: [A, B]
`

// TestBuild_ComposedSchemaCompiles drives repin over a composed schema: the
// document schema has no properties of its own, so a run without schema
// composition support would be the failure path. Build proposes the delta,
// Apply rewrites it, and a second Build is a no-op.
func TestBuild_ComposedSchemaCompiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, ".reqmd/schemas/base.yaml", composedBase)
	writeFile(t, root, "upstream/schema.yaml", `$schema: https://json-schema.org/draft/2020-12/schema
type: object
x-reqmd:
  document-id: up
  type: system-requirements
  id-prefix: UP-
`)
	writeFile(t, root, "upstream/up.md", "## UP-001\n```reqmd\nversion: 3\n```\nThe upstream.\n")
	writeFile(t, root, "downstream/schema.yaml", `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: https://example.test/repin/base.json
x-reqmd:
  document-id: dn
  type: software-requirements
  upstream: [up]
  id-prefix: DN-
`)
	writeFile(t, root, "downstream/dn.md",
		"## DN-001\n```reqmd\nasil: A\ntrace: [UP-001~1]\n```\nThe downstream.\n")

	reg, err := schema.NewSchemaRegistry(nil, root)
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	res, err := Build(root, false, reg)
	if err != nil {
		t.Fatalf("Build over a composed schema: %v", err)
	}
	if len(res.Deltas) != 1 || res.Deltas[0].Kind != "outdated" || res.Deltas[0].NewPin != 3 {
		t.Fatalf("Build = %+v, want one outdated delta pinning UP-001~3", res)
	}
	if _, err := Apply(root, res.Deltas); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	again, err := Build(root, false, reg)
	if err != nil {
		t.Fatalf("Build after Apply: %v", err)
	}
	if len(again.Deltas) != 0 {
		t.Errorf("Build after Apply = %+v, want no deltas", again)
	}
}
