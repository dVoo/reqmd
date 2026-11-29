package model

import "sort"

// CollectDisjointAttrs merges the --disjoint-check flags with every document's
// x-reqmd.disjoint-check declaration into a sorted, deduplicated slice. Nil when
// nothing is configured.
//
// It is the one copy of the rule, shared by the streamed check, the resident
// workspace and the exports: the facts and the graph must be given the same set,
// because the facts carry the projected values, not the attribute maps they came
// from.
func CollectDisjointAttrs(docs []Document, flags []string) []string {
	seen := make(map[string]struct{}, len(flags))
	for _, attr := range flags {
		if attr != "" {
			seen[attr] = struct{}{}
		}
	}
	for i := range docs {
		if docs[i].XReqmd == nil {
			continue
		}
		for _, attr := range docs[i].XReqmd.DisjointCheck {
			if attr != "" {
				seen[attr] = struct{}{}
			}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	out := make([]string, 0, len(seen))
	for attr := range seen {
		out = append(out, attr)
	}
	sort.Strings(out)
	return out
}
