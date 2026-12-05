package exporter

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dVoo/reqmd/internal/model"
)

// File-name suffixes of the exported per-document files.
//
// shortcut: the name is the document directory's leaf verbatim, so a leaf that
// carries URL syntax ("a#b", "a?x=1", "a%b") yields an href the browser reads
// as a fragment/query/escape and the link 404s. Upgrade by percent-encoding the
// page name at every href sink (export index, chain cards, search records, and
// serve's docHref) when such directory names matter.
const (
	PageSuffix = "-requirements.html"
	CSVSuffix  = "-requirements.csv"
)

// OutputPaths returns the exported page file name (no directory) for every
// document directory.
//
// The plain `<leaf>-requirements.html` name is kept whenever every document
// leaf name is unique, so existing exports stay byte-identical. A leaf name
// shared by several documents disambiguates with the shortest unique run of
// parent path segments joined by "-" (spec §3.5).
func OutputPaths(docs []model.Document) map[string]string {
	return outputPaths(docs, PageSuffix)
}

// CSVOutputPaths returns the exported CSV file name (no directory) for every
// document directory, disambiguated exactly like OutputPaths. A flat output
// directory would otherwise let two documents whose directories share a leaf
// name overwrite each other, losing one document's rows at exit 0.
func CSVOutputPaths(docs []model.Document) map[string]string {
	return outputPaths(docs, CSVSuffix)
}

func outputPaths(docs []model.Document, suffix string) map[string]string {
	paths := make(map[string]string, len(docs))
	byLeaf := make(map[string][]string, len(docs))
	for _, d := range docs {
		leaf := filepath.Base(d.Path)
		byLeaf[leaf] = append(byLeaf[leaf], d.Path)
	}

	// Assign the plain names first: they are what a candidate must not steal.
	used := make(map[string]bool, len(docs))
	leaves := make([]string, 0, len(byLeaf))
	for leaf := range byLeaf {
		leaves = append(leaves, leaf)
	}
	sort.Strings(leaves)
	for _, leaf := range leaves {
		if len(byLeaf[leaf]) == 1 {
			paths[byLeaf[leaf][0]] = leaf + suffix
			used[leaf+suffix] = true
		}
	}
	// Only colliding leaves are disambiguated, in sorted order so the result
	// does not depend on map iteration.
	for _, leaf := range leaves {
		if len(byLeaf[leaf]) == 1 {
			continue
		}
		for _, dir := range byLeaf[leaf] {
			paths[dir] = uniqueOutputPath(dir, suffix, used)
		}
	}
	return paths
}

// uniqueOutputPath picks the shortest parent-segment suffix of dir that names
// no other output file.
func uniqueOutputPath(dir, suffix string, used map[string]bool) string {
	segs := strings.Split(strings.Trim(filepath.ToSlash(dir), "/"), "/")
	for n := 2; n <= len(segs); n++ {
		candidate := strings.Join(segs[len(segs)-n:], "-") + suffix
		if !used[candidate] {
			used[candidate] = true
			return candidate
		}
	}
	// Every segment is already taken, which needs two documents with the same
	// directory — impossible in one tree. Stay deterministic anyway.
	base := strings.Join(segs, "-")
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s-%d%s", base, i, suffix)
		if !used[candidate] {
			used[candidate] = true
			return candidate
		}
	}
}

// PageOutputPath is the paginated page file name for page p (1-based). Page 1
// keeps the document's own file name so every existing link still resolves.
func PageOutputPath(slug string, page int) string {
	if page <= 1 {
		return slug + PageSuffix
	}
	return fmt.Sprintf("%s-p%d.html", strings.TrimSuffix(slug+PageSuffix, ".html"), page)
}

// DocSlug is the document's output name without the page suffix, i.e. the
// value RenderHooks.PageURL receives.
func DocSlug(outPath string) string {
	return strings.TrimSuffix(filepath.Base(outPath), PageSuffix)
}
