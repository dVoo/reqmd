package cli

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/dVoo/reqmd/reqmd-import/exchange"
)

func TestIsGenerated(t *testing.T) {
	if !isGenerated([]byte("# hi\n" + exchange.GeneratedMarker + "\nbody")) {
		t.Error("expected isGenerated=true for content with marker")
	}
	// Trees generated before the renderer moved to reqmd-import carry the
	// pre-rename marker; a re-run must still recognize them as generated
	// instead of treating them as hand-authored and refusing to update them.
	if !isGenerated([]byte("# hi\n" + legacyMarker + "\nbody")) {
		t.Error("expected isGenerated=true for content with the legacy marker")
	}
	if isGenerated([]byte("# hi\nno marker here")) {
		t.Error("expected isGenerated=false for content without marker")
	}
	if isGenerated(nil) {
		t.Error("expected isGenerated=false for nil content")
	}
}

// TestWriteOutcomes pins the four decisions of the write policy: a missing file
// is new, changed generated content is updated, identical content is unchanged
// (mtime untouched), and hand-authored content is skipped.
func TestWriteOutcomes(t *testing.T) {
	dir := t.TempDir()
	files := []exchange.File{
		{Path: "schema.yaml", Data: []byte(exchange.GeneratedMarker + "\nschema: 1\n")},
		{Path: "p/package.md", Data: []byte("# Package: p\n" + exchange.GeneratedMarker + "\n")},
		{Path: "hand.md", Data: []byte(exchange.GeneratedMarker + "\nmine\n")},
	}
	handAuthored := "# hand-authored\nstatus: draft\n"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hand.md"), []byte(handAuthored), 0o644); err != nil {
		t.Fatal(err)
	}

	outcomes, err := Write(dir, files)
	if err != nil {
		t.Fatalf("first Write: %v", err)
	}
	want := []Outcome{
		{Path: "schema.yaml", Status: StatusNew},
		{Path: "p/package.md", Status: StatusNew},
		{Path: "hand.md", Status: StatusSkipped},
	}
	if len(outcomes) != len(want) {
		t.Fatalf("outcomes = %v, want %v", outcomes, want)
	}
	for i := range want {
		if outcomes[i] != want[i] {
			t.Errorf("outcome[%d] = %v, want %v", i, outcomes[i], want[i])
		}
	}

	first := readAll(t, dir)
	outcomes, err = Write(dir, files)
	if err != nil {
		t.Fatalf("second Write: %v", err)
	}
	for _, o := range outcomes {
		if o.Wrote() {
			t.Errorf("second run rewrote %s (status %q); generated content is unchanged", o.Path, o.Status)
		}
	}
	if second := readAll(t, dir); !bytes.Equal(first, second) {
		t.Errorf("Write not idempotent:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "hand.md")); err != nil {
		t.Fatal(err)
	} else if string(got) != handAuthored {
		t.Errorf("hand-authored file was clobbered:\nwant:\n%s\ngot:\n%s", handAuthored, got)
	}
}

// TestWriteUpdatesGenerated pins that a generated file whose content changed is
// overwritten rather than skipped.
func TestWriteUpdatesGenerated(t *testing.T) {
	dir := t.TempDir()
	if _, err := Write(dir, []exchange.File{{Path: "schema.yaml", Data: []byte(exchange.GeneratedMarker + "\nv1\n")}}); err != nil {
		t.Fatal(err)
	}
	outcomes, err := Write(dir, []exchange.File{{Path: "schema.yaml", Data: []byte(exchange.GeneratedMarker + "\nv2\n")}})
	if err != nil {
		t.Fatal(err)
	}
	if got := outcomes[0].Status; got != StatusUpdated {
		t.Errorf("status = %q, want %q", got, StatusUpdated)
	}
	got, err := os.ReadFile(filepath.Join(dir, "schema.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got, []byte("v2")) {
		t.Errorf("generated file not updated: %q", got)
	}
}

func readAll(t *testing.T, dir string) []byte {
	t.Helper()
	var paths []string
	if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			paths = append(paths, path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	sort.Strings(paths)
	var out []byte
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, data...)
	}
	return out
}
