package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repinJSONReport mirrors the `repin --json` envelope for the assertions below.
type repinJSONReport struct {
	Apply *struct {
		Applied int `json:"applied"`
		Files   int `json:"files"`
	} `json:"apply"`
	ByFile   map[string]int `json:"by_file"`
	Deltas   []any          `json:"deltas"`
	Outdated int            `json:"outdated"`
	Unpinned int            `json:"unpinned"`
	Predated int            `json:"predated"`
}

// writePinnedSpec builds a two-doc tree whose downstream pins an upstream at a
// stale version (UP-001~1 against version 3), so repin proposes one change.
func writePinnedSpec(t *testing.T) (root, downPath string) {
	t.Helper()
	root = t.TempDir()
	schema := "type: object\n"
	writeFile(t, root, "upstream/schema.yaml", schema)
	writeFile(t, root, "upstream/up.md", "# Upstream\n\n"+mdReq("UP-001", "Up", "status: approved\nversion: 3\n"))
	writeFile(t, root, "downstream/schema.yaml", schema)
	writeFile(t, root, "downstream/dn.md", "# Downstream\n\n"+mdReq("DN-001", "Down", "status: approved\ntrace: [UP-001~1]\n"))
	return root, filepath.Join(root, "downstream", "dn.md")
}

// TestRepinJSON_DryRunEmitsEnvelope pins the shared --json shape for the path
// that writes nothing: the apply object is present and null.
func TestRepinJSON_DryRunEmitsEnvelope(t *testing.T) {
	root, downPath := writePinnedSpec(t)

	out, err := runCmd(t, newRepinCmd(), "--json", root)
	if err != nil {
		t.Fatalf("repin --json: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"apply": null`) {
		t.Errorf("dry-run JSON has no null apply object:\n%s", out)
	}
	var rep repinJSONReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, out)
	}
	if rep.Apply != nil {
		t.Errorf("apply = %+v, want null for a dry run", rep.Apply)
	}
	if len(rep.Deltas) != 1 || rep.Outdated != 1 {
		t.Errorf("deltas = %d (outdated %d), want one outdated delta", len(rep.Deltas), rep.Outdated)
	}
	if rep.ByFile[downPath] != 1 {
		t.Errorf("by_file = %v, want the downstream file counted once", rep.ByFile)
	}

	src, err := os.ReadFile(downPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "UP-001~1") {
		t.Error("a dry run rewrote the file")
	}
}

// TestRepinJSON_YesAppliesWithSameEnvelope covers the applying path: the same
// envelope carries a populated apply object and the file is rewritten.
func TestRepinJSON_YesAppliesWithSameEnvelope(t *testing.T) {
	root, downPath := writePinnedSpec(t)

	out, err := runCmd(t, newRepinCmd(), "--json", "--yes", root)
	if err != nil {
		t.Fatalf("repin --json --yes: %v\n%s", err, out)
	}
	var rep repinJSONReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, out)
	}
	if rep.Apply == nil {
		t.Fatalf("apply is null after --yes:\n%s", out)
	}
	if rep.Apply.Applied != 1 || rep.Apply.Files != 1 {
		t.Errorf("apply = %+v, want 1 ref across 1 file", *rep.Apply)
	}
	if len(rep.Deltas) != 1 {
		t.Errorf("deltas = %d, want the proposal reported alongside the apply", len(rep.Deltas))
	}

	src, err := os.ReadFile(downPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "UP-001~3") {
		t.Errorf("file still carries the stale pin:\n%s", src)
	}
}

// TestRepinPredatedOnlyNeverPromisesAWrite covers a tree whose only finding is a
// predated pin: repin surfaces it, counts it as nothing to apply, and writes
// nothing even with --yes. Counting predated deltas in the prompt promised
// changes the run silently refused to make.
func TestRepinPredatedOnlyNeverPromisesAWrite(t *testing.T) {
	root := t.TempDir()
	schema := "type: object\n"
	writeFile(t, root, "upstream/schema.yaml", schema)
	writeFile(t, root, "upstream/up.md", "# Upstream\n\n"+mdReq("UP-001", "Up", "status: approved\nversion: 3\n"))
	writeFile(t, root, "downstream/schema.yaml", schema)
	downPath := filepath.Join(root, "downstream", "dn.md")
	before := "# Downstream\n\n" + mdReq("DN-001", "Down", "status: approved\ntrace: [UP-001~9]\n")
	writeFile(t, root, "downstream/dn.md", before)

	out, err := runCmd(t, newRepinCmd(), "--yes", root)
	if err != nil {
		t.Fatalf("repin --yes: %v\n%s", err, out)
	}
	if !strings.Contains(out, "0 outdated, 0 unpinned, 1 predated") {
		t.Errorf("predated finding not surfaced:\n%s", out)
	}
	if !strings.Contains(out, "no pins to rewrite") {
		t.Errorf("no explanation for writing nothing:\n%s", out)
	}
	src, err := os.ReadFile(downPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(src) != before {
		t.Errorf("predated pin was rewritten:\n%s", src)
	}
}
