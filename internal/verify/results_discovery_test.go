package verify_test

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/dVoo/reqmd/internal/verify"
)

// failingCTRF binds one measure to a failing test result.
const failingCTRF = `{"results":{"tests":[
	{"name":"t1","status":"failed","stop":1741000010,"extra":{"x-reqmd":{"id":"MEAS-001"}}}
]}}`

// TestLoadMerged_FollowsSymlinkedResultsDir pins that --results pointing at a
// symlinked directory loads its results: filepath.Walk does not descend into
// the link, so a failing verdict used to be dropped silently and the run stayed
// green.
func TestLoadMerged_FollowsSymlinkedResultsDir(t *testing.T) {
	root := t.TempDir()
	store := filepath.Join(root, "store")
	if err := os.Mkdir(store, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeFixture(t, filepath.Join(store, "fail.ctrf.json"), failingCTRF)
	latest := filepath.Join(root, "latest")
	if err := os.Symlink(store, latest); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	merged, _, err := verify.LoadMerged([]string{latest}, nil)
	if err != nil {
		t.Fatalf("LoadMerged: %v", err)
	}
	r, ok := merged[verify.ResultKey{Target: "MEAS-001"}]
	if !ok || r.Outcome != verify.OutcomeFail {
		t.Fatalf("merged = %v, want the linked failing result for MEAS-001", merged)
	}
}

// TestLoadMerged_SymlinkedSubdirVisitedOnce pins the canonical-path cycle guard
// on the results walk: a link back to a directory already walked must neither
// loop nor load its results twice.
func TestLoadMerged_SymlinkedSubdirVisitedOnce(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeFixture(t, filepath.Join(dir, "sub", "fail.ctrf.json"), failingCTRF)
	if err := os.Symlink(filepath.Join(dir, "sub"), filepath.Join(dir, "link")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if err := os.Symlink(dir, filepath.Join(dir, "loop")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	merged, _, err := verify.LoadMerged([]string{dir}, nil)
	if err != nil {
		t.Fatalf("LoadMerged: %v", err)
	}
	if len(merged) != 1 {
		t.Errorf("merged = %d, want 1 (a directory reached twice is loaded once)", len(merged))
	}
}

// TestLoadMerged_RejectsNonRegularResultsFile pins that a results entry which is
// not a regular file is reported instead of read: reading a FIFO blocks forever.
func TestLoadMerged_RejectsNonRegularResultsFile(t *testing.T) {
	if err := syscall.Mkfifo(filepath.Join(t.TempDir(), "probe"), 0o600); err != nil {
		t.Skipf("mkfifo unsupported: %v", err)
	}
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe.ctrf.json"), 0o600); err != nil {
		t.Fatalf("mkfifo: %v", err)
	}

	_, _, err := verify.LoadMerged([]string{dir}, nil)
	if err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("err = %v, want a not-a-regular-file error", err)
	}
}
