package exporter

import (
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dVoo/reqmd/internal/model"
)

// File-name suffixes of the exported per-document files. The name is the
// document directory's leaf verbatim, so it may carry URL syntax ("a#b",
// "a?x=1", "a%b"); every href built from it goes through PageHref.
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

// PageHref encodes an output path for use as an href: one PathEscape per
// segment, so a name the browser would otherwise split on its own syntax
// ("a#b" reads as a fragment, "a?x=1" as a query, "a%b" as a broken escape)
// stays one path segment. It is the identity on [A-Za-z0-9._~-], so ordinary
// ASCII exports keep their byte-identical hrefs, and it keeps ".." intact for
// the relative links between a page, its siblings and the project root.
//
// Only hrefs are encoded. The file names themselves stay raw, on disk and in
// every map keyed on them.
func PageHref(relPath string) string {
	segs := strings.Split(filepath.ToSlash(relPath), "/")
	for i, seg := range segs {
		// PathEscape keeps ':' inside a path segment, but as the only segment of
		// a relative URL it would read as a scheme; static/app.js safeHref
		// refuses such an href, so escape it here.
		segs[i] = strings.ReplaceAll(url.PathEscape(seg), ":", "%3A")
	}
	return strings.Join(segs, "/")
}
