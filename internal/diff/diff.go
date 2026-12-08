// Package diff compares two parsed spec snapshots (requirements and
// schemas) and produces a structured, attribute-level diff result.
package diff

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/schema"

	r3diff "github.com/r3labs/diff/v3"
)

// Category describes what happened to a requirement between baselines.
type Category string

// Requirement diff categories.
const (
	Added     Category = "added"
	Removed   Category = "removed"
	Modified  Category = "modified"
	Unchanged Category = "unchanged"
)

// AttrChange records a single attribute change within a requirement.
type AttrChange struct {
	OldVal any    `json:"oldVal"`
	NewVal any    `json:"newVal"`
	Key    string `json:"key"`
}

// MarshalJSON spells a non-finite number as text, so one .nan attribute cannot
// fail the whole --json report.
func (a AttrChange) MarshalJSON() ([]byte, error) {
	type plain AttrChange
	return json.Marshal(plain{Key: a.Key, OldVal: model.JSONSafe(a.OldVal), NewVal: model.JSONSafe(a.NewVal)})
}

// ReqDiff is the diff result for a single requirement.
type ReqDiff struct {
	ID          string   `json:"id"`
	Category    Category `json:"category"`
	Title       string   `json:"title,omitempty"`
	DocPath     string   `json:"docPath"`
	SectionPath string   `json:"sectionPath,omitempty"`
	// Source is the requirement's .md file, relative to the compared spec tree
	// (e.g. 03-software/firmware.md). A removed requirement names the file it was
	// removed from; an added or modified one names the file it is in now.
	Source string `json:"source,omitempty"`
	// Line is the 1-based line of the requirement's heading in Source, from the
	// same snapshot as Source. Zero means the parser could not locate it, and
	// the field is then omitted rather than pointing at line 0.
	Line          int          `json:"line,omitempty"`
	AttrChanges   []AttrChange `json:"attrChanges,omitempty"`
	BodyDiff      *TextDiff    `json:"bodyDiff,omitempty"`
	RationaleDiff *TextDiff    `json:"rationaleDiff,omitempty"`
}

// DocDiff is the diff result for a single document directory.
type DocDiff struct {
	Path      string    `json:"path"`
	Reqs      []ReqDiff `json:"requirements,omitempty"`
	Added     int       `json:"added"`
	Removed   int       `json:"removed"`
	Modified  int       `json:"modified"`
	Unchanged int       `json:"unchanged"`
}

// SchemaChange describes a single property change in a schema.
type SchemaChange struct {
	OldVal any    `json:"oldVal"`
	NewVal any    `json:"newVal"`
	Path   string `json:"path"`
}

// SchemaDiff is the diff result for a single document's schema.
type SchemaDiff struct {
	Path    string         `json:"path"`
	Changes []SchemaChange `json:"changes,omitempty"`
	Added   []string       `json:"added,omitempty"`   // new top-level keys
	Removed []string       `json:"removed,omitempty"` // removed top-level keys
}

// SubmoduleChange describes a submodule's pinned-commit change between two baselines.
type SubmoduleChange struct {
	Path   string `json:"path"`
	OldSHA string `json:"oldSha,omitempty"` // empty if submodule was added
	NewSHA string `json:"newSha,omitempty"` // empty if submodule was removed
	Status string `json:"status"`           // "added" | "removed" | "updated"
}

// DuplicateReq names a requirement ID that one document declares more than
// once. The diff keeps the first declaration — the one the graph's identity
// uses — so the later ones are reported here instead of vanishing.
type DuplicateReq struct {
	ID      string `json:"id"`
	DocPath string `json:"docPath"`
}

// Result is the top-level diff result between two baselines.
type Result struct {
	Tag1       string            `json:"tag1"`
	Tag2       string            `json:"tag2"`
	Filter     string            `json:"filter,omitempty"` // active --filter expression
	Documents  []DocDiff         `json:"documents"`
	Schemas    []SchemaDiff      `json:"schemas,omitempty"`
	Submodules []SubmoduleChange `json:"submodules,omitempty"`
	Duplicates []DuplicateReq    `json:"duplicates,omitempty"`
	Added      int               `json:"added"`
	Removed    int               `json:"removed"`
	Modified   int               `json:"modified"`
	Unchanged  int               `json:"unchanged"`
}

// Diff compares two sets of parsed documents and returns structured diff results.
// docs1 is the older baseline (tag1), docs2 is the newer baseline (tag2).
func Diff(docs1, docs2 []model.Document, schemas1, schemas2 map[string]map[string]any, tag1, tag2 string) *Result {
	// Build maps: reqID → Requirement, grouped by doc path. A duplicate ID is
	// reported, not dropped: the first declaration wins, matching the identity
	// the graph gives it.
	map1, dup1 := buildReqMap(docs1)
	map2, dup2 := buildReqMap(docs2)
	sections1 := buildSectionPaths(docs1)
	sections2 := buildSectionPaths(docs2)

	result := &Result{Tag1: tag1, Tag2: tag2, Duplicates: mergeDuplicates(dup1, dup2)}

	differ, _ := r3diff.NewDiffer()

	// Collect all document paths
	allPaths := make(map[string]bool)
	for p := range map1 {
		allPaths[p] = true
	}
	for p := range map2 {
		allPaths[p] = true
	}

	// Sort paths for deterministic output
	paths := make([]string, 0, len(allPaths))
	for p := range allPaths {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	for _, docPath := range paths {
		requids1 := map1[docPath]
		requids2 := map2[docPath]
		sect1 := sections1[docPath]
		sect2 := sections2[docPath]

		dd := DocDiff{Path: docPath}

		// All req IDs in this document across both baselines
		allIDs := make(map[string]bool)
		for id := range requids1 {
			allIDs[id] = true
		}
		for id := range requids2 {
			allIDs[id] = true
		}

		ids := make([]string, 0, len(allIDs))
		for id := range allIDs {
			ids = append(ids, id)
		}
		sort.Strings(ids)

		for _, id := range ids {
			r1, ok1 := requids1[id]
			r2, ok2 := requids2[id]

			var rd ReqDiff
			rd.ID = id
			rd.DocPath = docPath

			switch {
			case ok1 && !ok2:
				rd.Category = Removed
				rd.Title = r1.Title
				rd.Source = r1.Source
				rd.Line = r1.Line
				dd.Removed++
				result.Removed++

			case !ok1 && ok2:
				rd.Category = Added
				rd.Title = r2.Title
				rd.SectionPath = sect2[id]
				rd.Source = r2.Source
				rd.Line = r2.Line
				dd.Added++
				result.Added++

			default:
				// Both exist — diff the statement and the attributes. The heading
				// text is the requirement statement, so a retitle is a reviewable
				// change; a requirement that moved to a different chapter is a
				// modification even when every attribute is identical, so the
				// section path is reported as "parent".
				rd.Title = r2.Title
				rd.SectionPath = sect2[id]
				// The newer snapshot describes where the requirement is now.
				rd.Source = r2.Source
				rd.Line = r2.Line
				changes := diffAttrs(differ, r1.Attrs, r2.Attrs)
				if r1.Title != r2.Title {
					changes = append(changes, AttrChange{Key: "title", OldVal: r1.Title, NewVal: r2.Title})
				}
				if oldPath, newPath := sect1[id], sect2[id]; oldPath != newPath {
					changes = append(changes, AttrChange{Key: "parent", OldVal: oldPath, NewVal: newPath})
				}
				// Prose is content, not metadata: a body or rationale rewrite is a
				// reviewable change even with every attribute identical, and is
				// reported as a line diff rather than as an attribute. Byte-equal
				// prose is the common case, and equal bytes are always equal after
				// normalization, so skip the normalization passes entirely.
				var bodyDiff, rationaleDiff *TextDiff
				if r1.Body != r2.Body {
					bodyDiff = diffText(r1.Body, r2.Body)
				}
				if r1.Rationale != r2.Rationale {
					rationaleDiff = diffText(r1.Rationale, r2.Rationale)
				}
				if len(changes) > 0 || bodyDiff != nil || rationaleDiff != nil {
					rd.Category = Modified
					rd.AttrChanges = changes
					rd.BodyDiff = bodyDiff
					rd.RationaleDiff = rationaleDiff
					dd.Modified++
					result.Modified++
				} else {
					rd.Category = Unchanged
					dd.Unchanged++
					result.Unchanged++
				}
			}

			dd.Reqs = append(dd.Reqs, rd)
		}

		result.Documents = append(result.Documents, dd)
	}

	result.Schemas = SchemasWithDiffer(schemas1, schemas2)

	return result
}

// SchemasWithDiffer compares two sets of schemas. The sets are each document's
// compiled property projection, not the raw schema.yaml map: only the compiled
// form has followed a $ref, so only it can report a change confined to a composed
// base schema. The result shape is the raw-map one (property paths, plus the
// added/removed top-level keys of a schema that appeared or vanished).
//
// The comparison is a recursive walk of the maps, not a generic structure differ:
// a property that appears or vanishes is reported leaf by leaf
// (properties.risk.type, properties.risk.required, …), and a `type` or `enum`
// list is an unordered set, so reordering an enum is not a change and gaining a
// value is one line instead of a cascade of shifted indexes.
func SchemasWithDiffer(schemas1, schemas2 map[string]map[string]any) []SchemaDiff {
	allPaths := make(map[string]bool)
	for p := range schemas1 {
		allPaths[p] = true
	}
	for p := range schemas2 {
		allPaths[p] = true
	}

	var results []SchemaDiff
	for path := range allPaths {
		s1 := schemas1[path]
		s2 := schemas2[path]

		sd := SchemaDiff{Path: path}

		switch {
		case s1 == nil && s2 != nil:
			sd.Added = topLevelKeys(s2)
		case s1 != nil && s2 == nil:
			sd.Removed = topLevelKeys(s1)
		case s1 != nil && s2 != nil:
			sd.Changes = schemaChanges(s1, s2)
		}

		if len(sd.Changes) > 0 || len(sd.Added) > 0 || len(sd.Removed) > 0 {
			results = append(results, sd)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Path < results[j].Path
	})
	return results
}

// schemaChanges reports one SchemaChange per leaf of the two projections that
// differs, walking their keys in sorted order so the report is deterministic.
func schemaChanges(m1, m2 map[string]any) []SchemaChange {
	var out []SchemaChange
	diffMaps("", m1, m2, &out)
	return out
}

// diffMaps walks the union of two maps' keys. A side that is missing counts as an
// empty map, so the walk descends whenever every present side is a map and at
// least one is non-empty. A leaf is anything else: a scalar, a list, or a map so
// empty that it holds no leaf of its own — which is why an unconstrained `{}`
// property is reported once, at its own path, rather than vanishing into a
// comparison of two empty maps.
func diffMaps(prefix string, m1, m2 map[string]any, out *[]SchemaChange) {
	for _, key := range unionKeys(m1, m2) {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}

		oldVal, oldOK := m1[key]
		if oldVal == nil {
			oldOK = false // a nil value says as much as an absent key
		}
		newVal, newOK := m2[key]
		if newVal == nil {
			newOK = false
		}

		oldMap, oldIsMap := oldVal.(map[string]any)
		newMap, newIsMap := newVal.(map[string]any)
		if (!oldOK || oldIsMap) && (!newOK || newIsMap) && len(oldMap)+len(newMap) > 0 {
			diffMaps(path, oldMap, newMap, out)
			continue
		}

		if valuesEqual(oldVal, newVal) {
			continue
		}
		*out = append(*out, SchemaChange{Path: path, OldVal: oldVal, NewVal: newVal})
	}
}

// unionKeys returns the sorted union of two maps' keys.
func unionKeys(m1, m2 map[string]any) []string {
	keys := make([]string, 0, len(m1)+len(m2))
	seen := make(map[string]bool, len(m1)+len(m2))
	for _, m := range []map[string]any{m1, m2} {
		for k := range m {
			if !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
		}
	}
	sort.Strings(keys)
	return keys
}

// valuesEqual reports whether two projection leaves are the same value. A `type`
// or `enum` list is a set — the projection gives it no meaningful order — so a
// reorder is no change, and a number reads the same however it is spelled.
// Everything else compares structurally.
func valuesEqual(a, b any) bool {
	if setA, ok := asSet(a); ok {
		setB, ok := asSet(b)
		return ok && sameSet(setA, setB)
	}
	return schema.JSONEqual(a, b)
}

// asSet normalizes a projection list to a slice of values. `type` is a []string
// and `enum` a []any, and the two compare as the same kind of set.
func asSet(v any) ([]any, bool) {
	switch vals := v.(type) {
	case []string:
		out := make([]any, len(vals))
		for i, item := range vals {
			out[i] = item
		}
		return out, true
	case []any:
		return vals, true
	}
	return nil, false
}

// sameSet reports whether two value lists hold the same elements, in any order.
func sameSet(a, b []any) bool {
	if len(a) != len(b) {
		return false
	}
	matched := make([]bool, len(b))
	for _, x := range a {
		found := false
		for j, y := range b {
			if !matched[j] && schema.JSONEqual(x, y) {
				matched[j] = true
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func topLevelKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// buildReqMap groups requirements by document path, keeping the first
// declaration of an ID and reporting every later one as a duplicate.
func buildReqMap(docs []model.Document) (map[string]map[string]*model.Node, []DuplicateReq) {
	result := make(map[string]map[string]*model.Node)
	var duplicates []DuplicateReq
	for _, doc := range docs {
		byID := make(map[string]*model.Node)
		for _, req := range doc.Requirements() {
			if _, ok := byID[req.ID]; ok {
				duplicates = append(duplicates, DuplicateReq{ID: req.ID, DocPath: doc.Path})
				continue
			}
			byID[req.ID] = req
		}
		result[doc.Path] = byID
	}
	return result, duplicates
}

// mergeDuplicates merges the duplicates of both snapshots into one entry per
// document and ID: a duplicate declaration usually exists in both snapshots, and
// the same defect should not be reported twice.
func mergeDuplicates(lists ...[]DuplicateReq) []DuplicateReq {
	seen := make(map[DuplicateReq]bool)
	var out []DuplicateReq
	for _, list := range lists {
		for _, d := range list {
			if seen[d] {
				continue
			}
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}

// buildSectionPaths maps document path -> requirement ID -> the joined titles of
// its ancestor sections. Sections are context, not content: a requirement moving
// between chapters is a real review event even though no attribute changed, so
// the diff reports it as a "parent" delta on the requirement.
func buildSectionPaths(docs []model.Document) map[string]map[string]string {
	result := make(map[string]map[string]string)
	for _, doc := range docs {
		result[doc.Path] = model.CollectSectionPaths(doc.Nodes)
	}
	return result
}

// diffAttrs compares two attribute maps using r3labs/diff and returns changes.
func diffAttrs(differ *r3diff.Differ, old, new map[string]any) []AttrChange {
	if len(old) == 0 && len(new) == 0 {
		return nil
	}

	changelog, err := differ.Diff(old, new)
	if err != nil {
		// r3labs cannot represent every value shape: it refuses to compare two
		// values whose types differ, which is exactly the modification a reviewer
		// must see. Fall back to a structural comparison of the top-level
		// attributes instead of reporting "no attribute changed".
		return coarseAttrChanges(old, new)
	}

	var changes []AttrChange
	for _, c := range changelog {
		changes = append(changes, AttrChange{
			Key:    changeKey(c.Path, old, new),
			OldVal: c.From,
			NewVal: c.To,
		})
	}
	return changes
}

// coarseAttrChanges reports one whole-value change per top-level attribute whose
// value is not JSON-equal, used when r3labs refuses the comparison. It is coarser
// than the library's leaf-level paths but never silently drops a change.
func coarseAttrChanges(old, new map[string]any) []AttrChange {
	var changes []AttrChange
	for _, key := range unionKeys(old, new) {
		oldVal, oldOK := old[key]
		newVal, newOK := new[key]
		if oldOK && newOK && schema.JSONEqual(oldVal, newVal) {
			continue
		}
		changes = append(changes, AttrChange{Key: key, OldVal: oldVal, NewVal: newVal})
	}
	return changes
}

// changeKey names the changed attribute. r3labs reports a path as a flat list
// of map keys and slice indexes, so an array-element change arrives as
// ["variant", "1"]; reporting the bare index would drop the attribute name.
// Whether a step is an index is decided by the value it indexes — only a real
// slice container renders "[i]" — so a map key that is literally a number
// keeps its own name. The key depends on the path and the containers alone, so
// A→B and B→A stay mirrored.
func changeKey(path []string, old, new map[string]any) string {
	var b strings.Builder
	for i, step := range path {
		parent := valueAt(old, path[:i])
		if parent == nil {
			parent = valueAt(new, path[:i])
		}
		switch parent.(type) {
		case []any, []string:
			b.WriteString("[" + step + "]")
		default:
			if b.Len() > 0 {
				b.WriteByte('.')
			}
			b.WriteString(step)
		}
	}
	return b.String()
}

// valueAt follows path through nested maps and slices, reporting nil when a
// step does not exist on that side of the diff.
func valueAt(v any, path []string) any {
	for _, step := range path {
		switch c := v.(type) {
		case map[string]any:
			v = c[step]
		case []any:
			i, ok := sliceIndex(step, len(c))
			if !ok {
				return nil
			}
			v = c[i]
		case []string:
			i, ok := sliceIndex(step, len(c))
			if !ok {
				return nil
			}
			v = c[i]
		default:
			return nil
		}
	}
	return v
}

// sliceIndex parses an in-range index, so a path element only walks into a
// slice when it really indexes it.
func sliceIndex(s string, n int) (int, bool) {
	i, err := strconv.Atoi(s)
	if err != nil || i < 0 || i >= n {
		return 0, false
	}
	return i, true
}

// Submodules compares two maps of submodule path → commit SHA and returns
// a sorted list of SubmoduleChange. Submodules with the same SHA at both
// tags are omitted (no noise). Result is sorted by path for deterministic output.
func Submodules(subs1, subs2 map[string]string) []SubmoduleChange {
	seen := make(map[string]bool, len(subs1)+len(subs2))
	all := make([]string, 0, len(subs1)+len(subs2))

	// Collect all submodule paths
	for path := range subs1 {
		if !seen[path] {
			seen[path] = true
			all = append(all, path)
		}
	}
	for path := range subs2 {
		if !seen[path] {
			seen[path] = true
			all = append(all, path)
		}
	}

	// Sort for deterministic output
	sort.Strings(all)

	changes := make([]SubmoduleChange, 0)
	for _, path := range all {
		oldSHA, ok1 := subs1[path]
		newSHA, ok2 := subs2[path]

		switch {
		case !ok1 && ok2:
			// Submodule added
			changes = append(changes, SubmoduleChange{
				Path:   path,
				NewSHA: newSHA,
				Status: "added",
			})
		case ok1 && !ok2:
			// Submodule removed
			changes = append(changes, SubmoduleChange{
				Path:   path,
				OldSHA: oldSHA,
				Status: "removed",
			})
		case ok1 && ok2 && oldSHA != newSHA:
			// Submodule updated (SHA changed)
			changes = append(changes, SubmoduleChange{
				Path:   path,
				OldSHA: oldSHA,
				NewSHA: newSHA,
				Status: "updated",
			})
		}
		// Same SHA at both tags → omit (no noise)
	}

	return changes
}
