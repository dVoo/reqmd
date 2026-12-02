package schema

// Schema $id registry: the offline answer to a canonical schema URL.
//
// A schema tree is committed and read on other machines, so a shared base
// schema is composed with a relative $ref, never with an absolute path or a
// file: URL. When a template carries an $id (a canonical vendored URL), the
// library resolves its relative $refs against that URL, and this registry maps
// those URLs back to the vendored files: an exact $id match first, then a URL
// prefix match to the directory of the file that declared the $id, which is how
// a sibling helper file without an $id of its own still resolves.

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// SchemaRegistry resolves a canonical schema URL to the vendored file that
// carries it. One registry serves one CLI run: watch and serve rebuild it when
// they reload the tree. It is immutable after construction and safe for
// concurrent use.
type SchemaRegistry struct {
	// dirs are the indexed schema directories, absolute and deduplicated, in
	// precedence order.
	dirs []string
	// byID maps a normalized top-level $id to its absolute file path.
	byID map[string]string
	// prefixes maps a canonical URL prefix to the directory of the file that
	// declared it, longest prefix first.
	prefixes []idPrefixMapping
	// fp identifies the resolved picture for the compile cache: two runs that
	// see different registry content must not share a compilation.
	fp [32]byte
	// inspectRoot is the tree the registry was built for. It is the fallback
	// repository boundary of a compilation: a schema whose tree holds no VCS
	// root may not resolve a file ref above it. For a snapshot it is the
	// extracted repository, not the inspected spec root inside it, because the
	// snapshot's sibling vendored directories are in the repository too.
	inspectRoot string
}

// idPrefixMapping resolves a relative $ref inside an $id-carrying schema to a
// file next to it. rootDir is the confinement boundary: a resolved path may
// never leave it, neither through `..` nor through a symlink.
type idPrefixMapping struct {
	uriPrefix string
	localDir  string
	rootDir   string
}

// NewSchemaRegistry indexes the schema directories of one CLI run: the explicit
// directories first (a missing one is a hard error, because the caller asked
// for it), then every .reqmd/schemas directory found walking upward from
// inspectRoot to and including the VCS root (a missing one is silently
// ignored). explicitDirs may be nil and inspectRoot may be empty: then the
// registry is empty and only relative file refs resolve.
func NewSchemaRegistry(explicitDirs []string, inspectRoot string) (*SchemaRegistry, error) {
	return newRegistry(explicitDirs, inspectRoot, "", inspectRoot)
}

// NewSnapshotRegistry indexes the schema directories of an extracted git
// snapshot of repoRoot. It exists because a snapshot is a repository of its own:
// the auto-discovered .reqmd/schemas directories are taken from the extracted
// tree, never from the working tree the snapshot was extracted from, and an
// explicit directory that lives inside repoRoot is indexed from the snapshot's
// own copy, so a tag-tree ref can never read uncommitted working-tree bytes. An
// explicit directory outside repoRoot stays as configured.
//
// snapshotRoot is the extracted repository (the archive of repoRoot), and
// inspectRoot is the tree being inspected inside it: the upward auto-discovery
// walk starts there and stops at snapshotRoot, while snapshotRoot itself is the
// boundary a compiled schema's file $ref may resolve inside. A spec root that is
// a repository subdirectory therefore still reaches a sibling vendored directory,
// exactly as the working-tree compilation does.
func NewSnapshotRegistry(explicitDirs []string, snapshotRoot, inspectRoot, repoRoot string) (*SchemaRegistry, error) {
	mapped := make([]string, 0, len(explicitDirs))
	for _, dir := range explicitDirs {
		p, inRepo := snapshotPath(dir, snapshotRoot, repoRoot)
		if inRepo {
			st, err := os.Stat(p)
			switch {
			case errors.Is(err, fs.ErrNotExist):
				// The directory did not exist at this ref: this tag predates it,
				// so it indexes nothing here and a schema referencing it fails
				// closed with the unresolved-$ref message. Only a missing entry
				// may be skipped — any other stat failure (or a regular file
				// named like the directory) is a mistake, not history.
				continue
			case err != nil:
				return nil, fmt.Errorf("schema directory %s: %w", dir, err)
			case !st.IsDir():
				return nil, fmt.Errorf("schema directory %s: not a directory", dir)
			}
		}
		mapped = append(mapped, p)
	}
	return newRegistry(mapped, inspectRoot, snapshotRoot, snapshotRoot)
}

// newRegistry builds the registry. walkRoot is where the upward discovery walk
// starts and stopDir is where it ends; empty stopDir means "the VCS root".
// boundary is the tree a compiled schema's file $ref may resolve inside, empty
// meaning walkRoot. A snapshot splits the two roles: the walk starts at the
// inspected spec root, while a ref may reach anything in the extracted
// repository.
func newRegistry(explicitDirs []string, walkRoot, stopDir, boundary string) (*SchemaRegistry, error) {
	if boundary == "" {
		boundary = walkRoot
	}
	dirs, err := schemaDirs(explicitDirs, walkRoot, stopDir)
	if err != nil {
		return nil, err
	}
	r := &SchemaRegistry{dirs: dirs, byID: make(map[string]string), inspectRoot: realPath(boundary)}
	for _, dir := range dirs {
		if err := r.index(dir); err != nil {
			return nil, err
		}
	}
	slices.SortStableFunc(r.prefixes, func(a, b idPrefixMapping) int {
		return len(b.uriPrefix) - len(a.uriPrefix)
	})
	r.fp = r.computeFingerprint()
	return r, nil
}

// snapshotPath maps a working-tree schema directory onto the extracted snapshot
// when it lives inside the compared repository. inRepo reports which happened.
func snapshotPath(dir, snapshotRoot, repoRoot string) (p string, inRepo bool) {
	repo, snap := realPath(repoRoot), realPath(snapshotRoot)
	rel, err := filepath.Rel(repo, realPath(dir))
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return dir, false
	}
	return filepath.Join(snap, rel), true
}

// Lookup resolves a canonical (fragmentless) schema URL to a local file: an
// exact $id match first, then the longest matching URL prefix. A path that
// escapes the declaring schema's root directory is never returned, so a vendor
// registry cannot be tricked into reading a file outside its own tree.
func (r *SchemaRegistry) Lookup(canonicalURL string) (string, bool) {
	if r == nil {
		return "", false
	}
	if p, ok := r.byID[canonicalURL]; ok {
		return p, true
	}
	for _, m := range r.prefixes {
		if !strings.HasPrefix(canonicalURL, m.uriPrefix) {
			continue
		}
		rel, err := url.PathUnescape(canonicalURL[len(m.uriPrefix):])
		if err != nil {
			continue
		}
		if p, ok := confinedJoin(m.rootDir, m.localDir, rel); ok {
			return p, true
		}
	}
	return "", false
}

// Dirs returns the indexed schema directories, absolute and deduplicated, in
// precedence order. Discovery skips them: a vendored schema is a shared
// definition, never a document directory.
func (r *SchemaRegistry) Dirs() []string {
	if r == nil {
		return nil
	}
	return slices.Clone(r.dirs)
}

// computeFingerprint hashes the indexed directories, the $id mappings and the
// inspected tree. File contents are not part of it: a dependency's bytes are
// checked per hit. The tree is part of it because inspectRoot is the fallback
// repository boundary of a compilation: two registries that bound a relative
// $ref differently must not share one compilation.
func (r *SchemaRegistry) computeFingerprint() [32]byte {
	h := sha256.New()
	io.WriteString(h, "root\x00"+r.inspectRoot+"\n")
	for _, dir := range r.dirs {
		io.WriteString(h, "dir\x00"+dir+"\n")
	}
	for _, id := range slices.Sorted(maps.Keys(r.byID)) {
		io.WriteString(h, "id\x00"+id+"\x00"+r.byID[id]+"\n")
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// index walks one schema directory and records every file that declares a
// top-level $id. A file without one is still reachable through a relative ref,
// so it is not indexed here.
func (r *SchemaRegistry) index(dir string) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !IsSchemaFile(p) {
			return nil
		}
		id, err := topLevelID(p)
		if err != nil {
			return err
		}
		if id == "" {
			return nil
		}
		if prev, ok := r.byID[id]; ok && prev != p {
			return fmt.Errorf("schema $id %q is declared by two files: %s and %s", id, prev, p)
		}
		r.byID[id] = p
		if m, ok := prefixMappingFor(id, p, dir); ok {
			r.prefixes = append(r.prefixes, m)
		}
		return nil
	})
}

// bounds returns the directories a file $ref of one compilation may resolve
// inside: the repository root above dir, else the registry's boundary (the tree
// it was built for: a snapshot's extracted repository, or the working tree's
// inspected root), else dir itself, plus every indexed schema directory (an
// explicitly configured one may live outside the repository, and that is exactly
// what it is for). It is nil-safe: a compilation without a registry still has its
// own directory as a boundary.
func (r *SchemaRegistry) bounds(dir string) []string {
	root := repositoryRoot(dir)
	if root == "" && r != nil {
		root = r.inspectRoot
	}
	if root == "" {
		root = realPath(dir)
	}
	out := []string{root}
	if r != nil {
		out = append(out, r.dirs...)
	}
	return out
}

// repositoryRoot walks upward from dir to the nearest directory holding a VCS
// checkout root (.jj or .git) and returns it, or "" when there is none. It is
// the boundary of a spec tree: a schema may compose a file anywhere inside the
// repository, never outside it.
func repositoryRoot(dir string) string {
	dir = realPath(dir)
	for {
		if isVCSRoot(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// realPath returns p absolute with symlinks resolved, or p unchanged when it
// cannot be resolved: every comparison against a boundary is on real paths, so
// a symlinked directory can never smuggle a read past it.
func realPath(p string) string {
	if p == "" {
		return ""
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	return abs
}

// schemaDirs resolves the directive order: explicit directories (hard error
// when missing), then auto-discovered .reqmd/schemas directories nearest first.
func schemaDirs(explicitDirs []string, inspectRoot, stopDir string) ([]string, error) {
	seen := make(map[string]bool)
	var out []string
	add := func(p string) error {
		abs := realPath(p)
		if seen[abs] {
			return nil
		}
		seen[abs] = true
		out = append(out, abs)
		return nil
	}
	for _, p := range explicitDirs {
		st, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("schema directory %s: %w", p, err)
		}
		if !st.IsDir() {
			return nil, fmt.Errorf("schema directory %s: not a directory", p)
		}
		if err := add(p); err != nil {
			return nil, err
		}
	}
	for _, p := range discoverSchemaDirs(inspectRoot, stopDir) {
		if err := add(p); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// discoverSchemaDirs collects the .reqmd/schemas directories CandidateSchemaDirs
// names that exist. A candidate that does not exist yet indexes nothing.
func discoverSchemaDirs(root, stopDir string) []string {
	var out []string
	for _, candidate := range CandidateSchemaDirs(root, stopDir) {
		if st, err := os.Stat(candidate); err == nil && st.IsDir() {
			out = append(out, candidate)
		}
	}
	return out
}

// CandidateSchemaDirs names every .reqmd/schemas directory the upward discovery
// walk considers for root — nearest first, to and including the VCS root —
// whether or not it exists, so a caller can notice one appearing while it
// watches. stopDir, when set, is where the walk ends, which is what keeps an
// extracted snapshot's discovery inside the snapshot.
func CandidateSchemaDirs(root, stopDir string) []string {
	if root == "" {
		return nil
	}
	dir, err := filepath.Abs(root)
	if err != nil {
		return nil
	}
	stop := realPath(stopDir)
	var out []string
	for {
		out = append(out, filepath.Join(dir, ".reqmd", "schemas"))
		if isVCSRoot(dir) || (stop != "" && dir == stop) {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return out
}

// isVCSRoot reports whether dir holds a VCS checkout root (.jj or .git). The
// auto-discovery walk never climbs past it, so a schema registry in a parent
// project is never picked up by accident.
func isVCSRoot(dir string) bool {
	for _, marker := range []string{".jj", ".git"} {
		if st, err := os.Stat(filepath.Join(dir, marker)); err == nil && st.IsDir() {
			return true
		}
	}
	return false
}

// IsSchemaFile reports whether p has a schema file extension: the files a
// registry indexes are exactly the files an event can edit.
func IsSchemaFile(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".yaml", ".yml", ".json":
		return true
	}
	return false
}

// topLevelID reads the top-level $id of one schema file, normalized (a trailing
// '#' fragment marker stripped). An absent or non-string $id is not an error:
// the file simply is not addressable by URL. A file that is not valid YAML is an
// error, because a broken vendored schema is a mistake, not an ignorable file.
func topLevelID(p string) (string, error) {
	raw, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	var doc any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return "", fmt.Errorf("reading schema %s: %w", p, err)
	}
	// A schema may be a boolean or an array at its top level (a values.yaml list
	// in a schema directory is ordinary). Such a file declares no $id: it is not
	// addressable, not broken.
	m, ok := doc.(map[string]any)
	if !ok {
		return "", nil
	}
	id, _ := m["$id"].(string)
	return strings.TrimSuffix(id, "#"), nil
}

// prefixMappingFor derives the URL prefix a file's $id implies. Only an
// absolute URL with something after the authority gets a prefix: mapping
// "https://" would silently resolve every remote ref into one directory.
func prefixMappingFor(id, file, rootDir string) (idPrefixMapping, bool) {
	i := strings.LastIndex(id, "/")
	if i < 0 {
		return idPrefixMapping{}, false
	}
	if j := strings.Index(id, "://"); j < 0 || i < j+3 {
		return idPrefixMapping{}, false
	}
	return idPrefixMapping{uriPrefix: id[:i+1], localDir: filepath.Dir(file), rootDir: rootDir}, true
}

// confinedJoin joins rel onto localDir and returns the resulting regular file
// only when it stays inside rootDir, with symlinks resolved.
func confinedJoin(rootDir, localDir, rel string) (string, bool) {
	clean := path.Clean("/" + rel)
	if clean == "/" {
		return "", false
	}
	p := filepath.Join(localDir, filepath.FromSlash(clean[1:]))
	if !withinDir(rootDir, p) {
		return "", false
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil || !withinDir(rootDir, real) {
		return "", false
	}
	st, err := os.Stat(real)
	if err != nil || !st.Mode().IsRegular() {
		return "", false
	}
	return real, true
}

// withinDir reports whether p is root itself or below it.
func withinDir(root, p string) bool {
	root, p = filepath.Clean(root), filepath.Clean(p)
	if p == root {
		return true
	}
	return strings.HasPrefix(p, root+string(filepath.Separator))
}
