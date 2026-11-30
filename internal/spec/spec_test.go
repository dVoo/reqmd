package spec_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/spec"
)

// TestLoad_Filter covers the three things Load derives from one parse: the
// unfiltered docs, the pruned export set, and the matched-ID set that scopes
// the graph.
func TestLoad_Filter(t *testing.T) {
	root := writeSpec(t,
		mdReq("SW-001", "Base parser", "status: approved\nvariant: [Base]\n")+
			mdReq("SW-002", "Premium schema", "status: approved\nvariant: [Premium]\n"))

	res, err := spec.Load(root, spec.Options{Filter: `"Premium" in variant`})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(res.Docs) != 1 || len(res.Docs[0].Requirements()) != 2 {
		t.Fatalf("Docs = %d documents, want the full tree", len(res.Docs))
	}
	if got := reqIDs(res.ExportDocs[0].Requirements()); len(got) != 1 || got[0] != "SW-002" {
		t.Fatalf("ExportDocs requirements = %v, want [SW-002]", got)
	}
	if _, ok := res.View.Matched["SW-002"]; !ok || len(res.View.Matched) != 1 {
		t.Fatalf("View.Matched = %v, want only SW-002", res.View.Matched)
	}
	if _, ok := res.View.Graph["SW-002"]; !ok || len(res.View.Graph) != 1 {
		t.Fatalf("View.Graph = %v, want only SW-002", res.View.Graph)
	}
	if res.Graph == nil {
		t.Fatal("Graph is nil")
	}
}

// TestLoad_NoFilter checks the unfiltered case: the export set is the whole
// tree and no ID set scopes the graph.
func TestLoad_NoFilter(t *testing.T) {
	root := writeSpec(t, mdReq("SW-001", "Base parser", "status: approved\n"))

	res, err := spec.Load(root, spec.Options{})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if res.View.Matched != nil || res.View.Graph != nil {
		t.Fatalf("View = %+v, want the zero view", res.View)
	}
	if len(res.ExportDocs) != len(res.Docs) {
		t.Fatalf("ExportDocs = %d, Docs = %d, want equal", len(res.ExportDocs), len(res.Docs))
	}
}

// TestLoad_BadFilterKeepsWording pins the shared error wording so a command
// cannot drift back to its own.
func TestLoad_BadFilterKeepsWording(t *testing.T) {
	root := writeSpec(t, mdReq("SW-001", "Base parser", "status: approved\n"))

	_, err := spec.Load(root, spec.Options{Filter: `variant ==`})
	if err == nil || err.Error()[:18] != `compiling filter "` {
		t.Fatalf("err = %v, want compiling-filter wording", err)
	}
}

const testSchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Test Requirements"
type: object
properties:
  variant:
    type: array
    items:
      type: string
additionalProperties: false
`

// writeSpec writes a one-document spec and returns its root.
func writeSpec(t *testing.T, body string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sw", "schema.yaml"), testSchema)
	writeFile(t, filepath.Join(root, "sw", "sw.md"), "# Software\n\n"+body)
	return root
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func mdReq(id, title, attrs string) string {
	return "## " + id + ": " + title + "\n```reqmd\n" + attrs + "```\n\n"
}

func reqIDs(reqs []*model.Node) []string {
	out := make([]string, 0, len(reqs))
	for _, r := range reqs {
		out = append(out, r.ID)
	}
	return out
}
