package model

import (
	"reflect"
	"testing"
)

// TestCollectDisjointAttrs pins the merge rule the facts, the graph and the
// exports all share: flags and x-reqmd declarations are unioned, empty names
// dropped, duplicates collapsed and the result sorted, with nothing configured
// yielding nil.
func TestCollectDisjointAttrs(t *testing.T) {
	docs := []Document{
		{XReqmd: &XReqmd{DisjointCheck: []string{"variant", "mode"}}},
		{XReqmd: &XReqmd{DisjointCheck: []string{"variant", ""}}},
		{},
	}
	tests := []struct {
		name  string
		docs  []Document
		flags []string
		want  []string
	}{
		{name: "flags only", flags: []string{"rig", "rig"}, want: []string{"rig"}},
		{name: "x-reqmd only", docs: docs, want: []string{"mode", "variant"}},
		{name: "both merged", docs: docs, flags: []string{"aaa", "mode"}, want: []string{"aaa", "mode", "variant"}},
		{name: "empty names dropped", flags: []string{""}, docs: docs, want: []string{"mode", "variant"}},
		{name: "nothing configured", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CollectDisjointAttrs(tt.docs, tt.flags); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CollectDisjointAttrs = %v, want %v", got, tt.want)
			}
		})
	}
}
