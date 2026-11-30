package exchange

import (
	"bytes"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// updateGolden rewrites testdata/golden from the current renderer.
var updateGolden = flag.Bool("update", false, "rewrite testdata/golden from the current renderer")

const goldenRoot = "testdata/golden"

// TestRenderGolden pins the rendered Markdown/YAML for every valid bundle: the
// file set, the bytes, and therefore the heading levels, attribute order,
// quoting and generated marker. It is the writer's byte gate; regenerate with
// `go test ./reqmd-import/exchange -update` only for an intended output change.
func TestRenderGolden(t *testing.T) {
	for _, name := range validFixtures {
		t.Run(name, func(t *testing.T) {
			renderGoldenBundle(t, name, name, Options{})
		})
	}
}

// TestRenderGoldenStatusMap pins the renderer's status-mapping option, which the
// default render above cannot exercise: a mapped status replaces the value and
// leaves no provenance attribute, and the mapping extends the document's status
// enum. Its golden is the same fixture rendered through the map.
func TestRenderGoldenStatusMap(t *testing.T) {
	renderGoldenBundle(t, "status-mapping.json", "status-mapping-mapped",
		Options{StatusMap: map[string]string{"In Review": "review"}})
}

// renderGoldenBundle renders one valid fixture with the given options into
// testdata/golden/<dir>/ and pins the sorted file set and every file's bytes.
func renderGoldenBundle(t *testing.T, fixture, dir string, opts Options) {
	bundle, err := Decode(bytes.NewReader(readFixture(t, filepath.Join("valid", fixture))))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	files, err := bundle.BuildWith(opts)
	if err != nil {
		t.Fatalf("BuildWith: %v", err)
	}
	dir = filepath.Join(goldenRoot, dir)
	if *updateGolden {
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
	}
	want := goldenFiles(t, dir)
	got := make([]string, 0, len(files))
	for _, f := range files {
		got = append(got, f.Path)
		p := filepath.Join(dir, f.Path)
		if *updateGolden {
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, f.Data, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		existing, err := os.ReadFile(p)
		if err != nil {
			t.Errorf("missing golden %s: %v", p, err)
			continue
		}
		if string(existing) != string(f.Data) {
			t.Errorf("%s differs from the golden; rerun with -update if the change is intended:\n--- golden ---\n%s\n--- rendered ---\n%s",
				p, existing, f.Data)
		}
	}
	slices.Sort(got)
	if !*updateGolden && !slices.Equal(want, got) {
		t.Errorf("file set = %v, golden has %v", got, want)
	}
}

// goldenFiles lists the committed rendered files of one bundle, relative to its
// golden directory.
func goldenFiles(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		out = append(out, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}
