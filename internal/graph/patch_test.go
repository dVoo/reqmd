package graph_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// fuzzDocs builds the fixture the differential test mutates: three layers with
// cross-document traces, version pins, a coverage expectation, drafts,
// suppressions, a parent-child edge and one requirement per interesting check.
func fuzzDocs() []model.Document {
	node := func(id, src string, attrs map[string]any, children ...*model.Node) *model.Node {
		return &model.Node{Kind: model.KindRequirement, ID: id, Source: src, Attrs: attrs, Children: children}
	}
	section := func(title string, children ...*model.Node) *model.Node {
		return &model.Node{Kind: model.KindSection, Title: title, Level: 2, Children: children}
	}

	up := model.Document{
		Path:   "/spec/01-stakeholder",
		XReqmd: &model.XReqmd{DocumentID: "stakeholder", Level: "stakeholder-needs", IDPrefix: "STK-"},
		Nodes: []*model.Node{
			node("STK-001", "/spec/01-stakeholder/needs.md", map[string]any{
				"version": 2,
			}),
			node("STK-002", "/spec/01-stakeholder/needs.md", map[string]any{
				"reqmd-suppress": []any{"untraced"},
			}),
		},
	}
	mid := model.Document{
		Path: "/spec/02-system",
		XReqmd: &model.XReqmd{
			DocumentID:           "system",
			Level:                "system-requirements",
			IDPrefix:             "SYS-",
			Upstream:             &model.TraceUpstream{Sources: []string{"../01-stakeholder/"}},
			RequiresTraceFrom:    []string{"software-requirements"},
			MandatoryDisposition: true,
		},
		Nodes: []*model.Node{
			node("SYS-001", "/spec/02-system/sys.md", map[string]any{
				"trace": []any{"STK-001~2"},
			}),
			// A parent-child pair, so the missing-parent and IsChild paths are
			// exercised by the same fixture.
			section("Subsystem", node("SYS-002", "/spec/02-system/sys.md", map[string]any{
				"trace":       []any{"stakeholder/STK-001~2"},
				"disposition": "deferred",
			})),
		},
	}
	down := model.Document{
		Path: "/spec/03-software",
		XReqmd: &model.XReqmd{
			DocumentID: "software",
			Level:      "software-requirements",
			IDPrefix:   "SW-",
			Upstream:   &model.TraceUpstream{Sources: []string{"../02-system/"}},
		},
		Nodes: []*model.Node{
			node("SW-001", "/spec/03-software/sw.md", map[string]any{
				"trace":  []any{"system/SYS-001", "SYS-002"},
				"status": model.StatusApproved,
			}),
			node("SW-002", "/spec/03-software/sw.md", map[string]any{
				"trace":  []any{"NOPE-001"},
				"status": model.StatusDraft,
			}),
		},
	}
	// Fix up the ParentID the section implies so the parent edge exists.
	return []model.Document{up, mid, down}
}

// cloneDoc returns a deep copy of a document's node tree. The real caller
// (internal/workspace) re-parses the changed file and hands Patch brand-new
// nodes, leaving the graph's cached nodes untouched; the fuzz test must do the
// same, otherwise it would mutate the graph's own state behind its back.
func cloneDoc(d model.Document) model.Document {
	var cloneNodes func(nodes []*model.Node) []*model.Node
	cloneNodes = func(nodes []*model.Node) []*model.Node {
		out := make([]*model.Node, 0, len(nodes))
		for _, n := range nodes {
			c := *n
			c.Attrs = make(map[string]any, len(n.Attrs))
			for k, v := range n.Attrs {
				if list, ok := v.([]any); ok {
					v = slices.Clone(list)
				}
				c.Attrs[k] = v
			}
			c.Suppressions = slices.Clone(n.Suppressions)
			c.Children = cloneNodes(n.Children)
			out = append(out, &c)
		}
		return out
	}
	d.Nodes = cloneNodes(d.Nodes)
	return d
}

// fuzzMutate applies one random edit to one document and returns the documents
// that changed (as fresh copies). Edits that add, remove or rename a
// requirement are included on purpose: the patched graph must fall back to a
// rebuild for those.
func fuzzMutate(rnd *rand.Rand, docs []model.Document) []model.Document {
	docIdx := rnd.Intn(len(docs))
	doc := cloneDoc(docs[docIdx])

	all := doc.Requirements()
	if len(all) == 0 {
		return nil
	}
	target := all[rnd.Intn(len(all))]

	var pool []*model.Node
	for _, d := range docs {
		pool = append(pool, d.Requirements()...)
	}

	switch rnd.Intn(9) {
	case 0: // flip status
		if target.Attrs == nil {
			target.Attrs = map[string]any{}
		}
		if target.Attrs["status"] == model.StatusDraft {
			target.Attrs["status"] = model.StatusApproved
		} else {
			target.Attrs["status"] = model.StatusDraft
		}
	case 1: // bump or reset the version
		if target.Attrs == nil {
			target.Attrs = map[string]any{}
		}
		target.Attrs["version"] = 1 + rnd.Intn(4)
	case 2: // add a trace ref
		if target.Attrs == nil {
			target.Attrs = map[string]any{}
		}
		other := pool[rnd.Intn(len(pool))]
		refs, _ := target.Attrs["trace"].([]any)
		target.Attrs["trace"] = append(refs, other.ID)
	case 3: // drop a trace ref
		if refs, ok := target.Attrs["trace"].([]any); ok && len(refs) > 0 {
			target.Attrs["trace"] = refs[:len(refs)-1]
		}
	case 4: // break a trace ref
		if refs, ok := target.Attrs["trace"].([]any); ok && len(refs) > 0 {
			refs[rnd.Intn(len(refs))] = "GONE-999"
		}
	case 5: // disposition without a reason
		if target.Attrs == nil {
			target.Attrs = map[string]any{}
		}
		target.Attrs["disposition"] = "deferred"
		delete(target.Attrs, "disposition-reason")
	case 6: // flip a suppression
		if target.Attrs == nil {
			target.Attrs = map[string]any{}
		}
		if _, ok := target.Attrs["reqmd-suppress"]; ok {
			delete(target.Attrs, "reqmd-suppress")
		} else {
			target.Attrs["reqmd-suppress"] = []any{"untraced"}
		}
	case 7: // pin or unpin a ref
		if refs, ok := target.Attrs["trace"].([]any); ok && len(refs) > 0 {
			if str, ok := refs[0].(string); ok {
				if bare, _, pinned := model.StripPin(str); pinned {
					refs[0] = bare
				} else {
					refs[0] = bare + fmt.Sprintf("~%d", 1+rnd.Intn(3))
				}
			}
		}
	case 8: // rename the requirement: not patchable, must rebuild
		target.ID = target.ID + "-X"
	}

	docs[docIdx] = doc
	return []model.Document{doc}
}

// TestPatchEquivalence is the soundness gate for the incremental graph patch:
// after every random edit, the patched graph's findings must be exactly what a
// freshly built graph produces. A single mismatch means the patch path can
// report a different truth than a cold run, which would make `check --watch`
// untrustworthy.
func TestPatchEquivalence(t *testing.T) {
	rnd := rand.New(rand.NewSource(20261126))
	docs := fuzzDocs()

	fresh, err := graph.New(docs)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	patched := fresh
	want := fresh.CheckResults()
	applied := 0

	const steps = 200
	for step := range steps {
		changed := fuzzMutate(rnd, docs)
		if len(changed) > 0 {
			// The patch is attempted on the resident graph; a refusal means the
			// caller rebuilds, exactly as internal/workspace does.
			if patched.Patch(changed) {
				applied++
			} else if patched, err = graph.New(docs); err != nil {
				t.Fatalf("step %d: rebuild: %v", step, err)
			}
		}
		fresh, err = graph.New(docs)
		if err != nil {
			t.Fatalf("step %d: New: %v", step, err)
		}
		want = fresh.CheckResults()
		got := patched.CheckResults()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("step %d: patched graph diverged from a fresh build\n patched: %v\n  fresh: %v", step, got, want)
		}
		if patched.NodeCount() != fresh.NodeCount() {
			t.Fatalf("step %d: node count %d, want %d", step, patched.NodeCount(), fresh.NodeCount())
		}
	}
	// The comparison is worthless if every edit fell back to a rebuild.
	if applied < steps/2 {
		t.Fatalf("only %d of %d edits were patched in place; the patched path is not exercised", applied, steps)
	}
}

// TestPatch_RefusesStructuralChanges pins the escape hatch: a patch that would
// change the ID set must be refused instead of leaving a half-built graph.
func TestPatch_RefusesStructuralChanges(t *testing.T) {
	docs := fuzzDocs()
	g, err := graph.New(docs)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	before := g.CheckResults()

	// Add a requirement to one document.
	withExtra := docs[2]
	withExtra.Nodes = append(withExtra.Nodes, &model.Node{
		Kind:   model.KindRequirement,
		ID:     "SW-003",
		Source: "/spec/03-software/sw.md",
		Attrs:  map[string]any{"trace": []any{"system/SYS-001"}},
	})
	if g.Patch([]model.Document{withExtra}) {
		t.Fatal("Patch accepted an added requirement")
	}
	if got := g.CheckResults(); !reflect.DeepEqual(got, before) {
		t.Error("a refused patch mutated the graph")
	}

	// A new document path is also not patchable.
	if g.Patch([]model.Document{{
		Path:   "/spec/04-tests",
		XReqmd: &model.XReqmd{DocumentID: "tests"},
		Nodes:  []*model.Node{},
	}}) {
		t.Fatal("Patch accepted a new document")
	}
}
