package cli

import (
	"strings"
	"testing"
)

// TestBaselineDiff_TwoTagFilter compares two tags of the repository named on
// the command line and verifies --filter scopes both snapshots (RFC §3.3). A
// missing second ref diffs against HEAD.
func TestBaselineDiff_TwoTagFilter(t *testing.T) {
	repo := t.TempDir()
	git := gitHelper(t, repo)
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")

	base := "# Software\n\n" +
		mdReq("SW-001", "Base parser", "status: approved\nvariant: [Base]\n") +
		mdReq("SW-002", "Premium schema", "status: approved\nvariant: [Premium]\n")
	writeFile(t, repo, "sw/schema.yaml", variantSchema)
	writeFile(t, repo, "sw/sw.md", base)
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1")

	writeFile(t, repo, "sw/sw.md", base+mdReq("SW-003", "Premium export", "status: approved\nvariant: [Premium]\n"))
	git("add", "-A")
	git("commit", "-qm", "v2")
	git("tag", "v2")

	// Unfiltered: SW-003 appears as added.
	out, err := runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2")
	if err != nil {
		t.Fatalf("baseline diff failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "SW-003") {
		t.Fatalf("unfiltered diff should show SW-003 added:\n%s", out)
	}

	// Omitting the second ref diffs the first against HEAD (v2 here).
	out, err = runCmd(t, newBaselineDiffCmd(), repo, "v1")
	if err != nil {
		t.Fatalf("baseline diff against HEAD failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "SW-003") {
		t.Fatalf("HEAD diff should show SW-003 added:\n%s", out)
	}

	// Filter to Base: SW-003 (Premium) is excluded from both snapshots.
	out, err = runCmd(t, newBaselineDiffCmd(), repo, "v1", "v2", "--filter", `"Base" in variant`)
	if err != nil {
		t.Fatalf("baseline diff --filter failed: %v\n%s", err, out)
	}
	if strings.Contains(out, "SW-003") {
		t.Fatalf("filtered diff should not show SW-003:\n%s", out)
	}
}
