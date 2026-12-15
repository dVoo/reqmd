package model

import "testing"

// TestComputeDocBoundaries_TokenTopology pins the shared token-based boundary
// rules: document-id and type tokens resolve to documents, self-edges do not
// count, unresolved tokens do not create a root, and external is always a root.
func TestComputeDocBoundaries_TokenTopology(t *testing.T) {
	docs := []Document{
		{Path: "/spec/root", XReqmd: &XReqmd{DocumentID: "root", Type: "root-needs"}},
		{Path: "/spec/a", XReqmd: &XReqmd{DocumentID: "a", Type: "group", Upstream: []string{"root"}}},
		{Path: "/spec/b", XReqmd: &XReqmd{DocumentID: "b", Type: "group", Upstream: []string{"a"}}},
		{Path: "/spec/leaf", XReqmd: &XReqmd{DocumentID: "leaf", Type: "leaf-tests", Upstream: []string{"group"}}},
		{Path: "/spec/self", XReqmd: &XReqmd{DocumentID: "self", Type: "self-type", Upstream: []string{"self"}}},
		{Path: "/spec/unknown", XReqmd: &XReqmd{DocumentID: "unknown", Type: "unknown-type", Upstream: []string{"missing"}}},
		{Path: "/spec/ext", XReqmd: &XReqmd{DocumentID: "ext", Type: "ext-type", External: true, Upstream: []string{"root"}}},
	}
	got := ComputeDocBoundaries(docs)
	cases := []struct {
		path string
		root bool
		leaf bool
		why  string
	}{
		{"/spec/root", true, false, "no upstream tokens, referenced by a"},
		{"/spec/a", false, false, "has upstream, referenced by b"},
		{"/spec/b", false, false, "has upstream, referenced by leaf's type token"},
		{"/spec/leaf", false, true, "has upstream, nobody references it"},
		{"/spec/self", false, true, "self-edge excluded; non-empty upstream keeps it off root"},
		{"/spec/unknown", false, true, "unresolved token does not make a root"},
		{"/spec/ext", true, true, "external overrides upstream and is unreferenced"},
	}
	for _, tc := range cases {
		b, ok := got[tc.path]
		if !ok {
			t.Fatalf("missing boundary for %s", tc.path)
		}
		if b.IsRoot != tc.root || b.IsLeaf != tc.leaf {
			t.Errorf("%s: got %+v, want root=%v leaf=%v (%s)", tc.path, b, tc.root, tc.leaf, tc.why)
		}
	}
}

// TestTokenIndex_DocumentIDWinsAndTypeResolvesAll pins resolver precedence and
// type fan-out: a document-id resolves exactly one document, and a type token
// resolves every document declaring that type.
func TestTokenIndex_DocumentIDWinsAndTypeResolvesAll(t *testing.T) {
	docs := []Document{
		{Path: "/spec/a", XReqmd: &XReqmd{DocumentID: "shared", Type: "group"}},
		{Path: "/spec/b", XReqmd: &XReqmd{DocumentID: "other", Type: "group"}},
		{Path: "/spec/c", XReqmd: &XReqmd{DocumentID: "c", Type: "shared"}},
	}
	index := NewTokenIndex(docs)
	if ids := index.Resolve("shared"); len(ids) != 1 || ids[0] != 0 {
		t.Errorf("Resolve(shared) = %v, want only document 0 (document-id precedence)", ids)
	}
	if ids := index.Resolve("group"); len(ids) != 2 || ids[0] != 0 || ids[1] != 1 {
		t.Errorf("Resolve(group) = %v, want documents 0 and 1", ids)
	}
	if ids := index.Resolve("missing"); len(ids) != 0 {
		t.Errorf("Resolve(missing) = %v, want none", ids)
	}
	if !index.IsDocumentID("shared") || index.IsDocumentID("group") {
		t.Error("IsDocumentID should distinguish document-id keys from type keys")
	}
}
