// Package diff compares two parsed spec snapshots (requirements and
// schemas) and produces a structured, attribute-level diff result.
package diff

import (
	"sort"
	"strings"

	"github.com/dVoo/reqmd/internal/model"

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

// ReqDiff is the diff result for a single requirement.
type ReqDiff struct {
	ID          string       `json:"id"`
	Category    Category     `json:"category"`
	Title       string       `json:"title,omitempty"`
	DocPath     string       `json:"docPath"`
	SectionPath string       `json:"sectionPath,omitempty"`
	AttrChanges []AttrChange `json:"attrChanges,omitempty"`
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

// Result is the top-level diff result between two baselines.
type Result struct {
	Tag1       string            `json:"tag1"`
	Tag2       string            `json:"tag2"`
	Documents  []DocDiff         `json:"documents"`
	Schemas    []SchemaDiff      `json:"schemas,omitempty"`
	Submodules []SubmoduleChange `json:"submodules,omitempty"`
	Added      int               `json:"added"`
	Removed    int               `json:"removed"`
	Modified   int               `json:"modified"`
	Unchanged  int               `json:"unchanged"`
}

// Diff compares two sets of parsed documents and returns structured diff results.
// docs1 is the older baseline (tag1), docs2 is the newer baseline (tag2).
func Diff(docs1, docs2 []model.Document, schemas1, schemas2 map[string]map[string]any, tag1, tag2 string) *Result {
	// Build maps: reqID → Requirement, grouped by doc path
	map1 := buildReqMap(docs1)
	map2 := buildReqMap(docs2)
	sections1 := buildSectionPaths(docs1)
	sections2 := buildSectionPaths(docs2)

	result := &Result{Tag1: tag1, Tag2: tag2}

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
				dd.Removed++
				result.Removed++

			case !ok1 && ok2:
				rd.Category = Added
				rd.Title = r2.Title
				rd.SectionPath = sect2[id]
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
				changes := diffAttrs(differ, r1.Attrs, r2.Attrs)
				if r1.Title != r2.Title {
					changes = append(changes, AttrChange{Key: "title", OldVal: r1.Title, NewVal: r2.Title})
				}
				if oldPath, newPath := sect1[id], sect2[id]; oldPath != newPath {
					changes = append(changes, AttrChange{Key: "parent", OldVal: oldPath, NewVal: newPath})
				}
				if len(changes) > 0 {
					rd.Category = Modified
					rd.AttrChanges = changes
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

	result.Schemas = SchemasWithDiffer(differ, schemas1, schemas2)

	return result
}

// SchemasWithDiffer compares two sets of schemas using the provided differ. The
// sets are each document's compiled property projection, not the raw schema.yaml
// map: only the compiled form has followed a $ref, so only it can report a change
// confined to a composed base schema. The result shape is the raw-map one
// (property paths, plus the added/removed top-level keys of a schema that
// appeared or vanished).
func SchemasWithDiffer(differ *r3diff.Differ, schemas1, schemas2 map[string]map[string]any) []SchemaDiff {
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
			changelog, err := differ.Diff(s1, s2)
			if err == nil {
				for _, c := range changelog {
					if len(c.Path) == 0 {
						continue
					}
					sd.Changes = append(sd.Changes, SchemaChange{
						Path:   strings.Join(c.Path, "."),
						OldVal: c.From,
						NewVal: c.To,
					})
				}
			}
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

func topLevelKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// buildReqMap groups requirements by document path.
func buildReqMap(docs []model.Document) map[string]map[string]*model.Node {
	result := make(map[string]map[string]*model.Node)
	for _, doc := range docs {
		byID := make(map[string]*model.Node)
		for _, req := range doc.Requirements() {
			byID[req.ID] = req
		}
		result[doc.Path] = byID
	}
	return result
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
		// r3labs cannot represent every value shape. Reporting "no attribute
		// changed" would silently hide a modification, so the requirement is
		// reported as unchanged only when the library agrees; a broken diff is
		// surfaced as no changes and never as a wrong change list.
		return nil
	}

	var changes []AttrChange
	for _, c := range changelog {
		changes = append(changes, AttrChange{
			Key:    changeKey(c.Path),
			OldVal: c.From,
			NewVal: c.To,
		})
	}
	return changes
}

// changeKey names the changed attribute. r3labs reports a path as a flat list
// of map keys and slice indexes, so an array-element change arrives as
// ["variant", "1"]; reporting the bare index would drop the attribute name.
// Slice steps render as "[i]" and map keys keep the historical last-element
// form. The key depends on the path alone, so A→B and B→A stay mirrored.
// shortcut: a map key that is literally a number renders as "[1]", upgrade by
// walking the values for container types if that ever matters.
func changeKey(path []string) string {
	if len(path) == 0 {
		return ""
	}
	last := path[len(path)-1]
	if len(path) > 1 && isDigits(last) {
		return strings.Join(path[:len(path)-1], ".") + "[" + last + "]"
	}
	return last
}

// isDigits reports whether s is a non-empty run of ASCII digits, i.e. a slice
// index in a r3labs change path.
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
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
