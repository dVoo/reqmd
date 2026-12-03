package schema

// Local schema loading behind the jsonschema.URLLoader seam.
//
// A schema.yaml may compose a shared base schema with allOf + $ref. Transport is
// a policy, not part of the loader: only the "file" scheme is registered, so a
// schema tree stays readable offline, and an https or git+https fetcher can be
// added later without redesigning resolution. A canonical URL that resolves to
// nothing local fails closed with an actionable message.

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Fetcher retrieves one schema document by canonical URL and returns its bytes
// plus the local path it came from (empty when the transport has no local
// file). The local path is what a compilation records as a dependency.
type Fetcher interface {
	Fetch(canonicalURL string) (raw []byte, localPath string, err error)
}

// fileFetcher reads a schema from the local filesystem. bounds are the
// directories a compilation may read a file ref from: a relative ref may climb
// out of the checked subtree, but never out of the repository.
type fileFetcher struct{ bounds []string }

// Fetch reads a file: URL, refusing anything that is not a regular file inside
// the compilation's boundary. The boundary is compared on the symlink-resolved
// path, so a link cannot smuggle a read past it, and a path the invoking tree
// reaches through a symlink is compared where it really lives.
func (f fileFetcher) Fetch(canonicalURL string) ([]byte, string, error) {
	p, err := fileURLPath(canonicalURL)
	if err != nil {
		return nil, "", err
	}
	real, err := filepath.EvalSymlinks(p)
	if errors.Is(err, fs.ErrNotExist) {
		// A missing file must not answer "does this path exist?" differently
		// depending on which side of the boundary it sits: compare the path
		// where it would live, so a ref outside the repository is an escape
		// either way, and report the missing file only inside the boundary.
		// A dangling symlink points at its target's location, so the chain is
		// followed first: classifying by the link's own path would answer
		// "missing inside the boundary" and leak the target's lstat error.
		if real = resolveMissing(p); !f.within(real) {
			return nil, "", f.escape(canonicalURL)
		}
		return nil, "", err
	}
	if err != nil {
		return nil, "", err
	}
	if !f.within(real) {
		return nil, "", f.escape(canonicalURL)
	}
	st, err := os.Stat(real)
	if err != nil {
		return nil, "", err
	}
	if !st.Mode().IsRegular() {
		return nil, "", fmt.Errorf("%s is not a regular file", real)
	}
	raw, err := os.ReadFile(real)
	if err != nil {
		return nil, "", err
	}
	return raw, real, nil
}

// resolveMissing returns the canonical form of a path that does not exist: the
// symlink-resolved longest existing ancestor joined with the remaining cleaned
// tail, so a missing path is compared against a boundary where it would live.
// Components are resolved left to right and a symlink is followed at every step,
// not only at the leaf: a dangling link in the middle of the path points where
// the rest of the path would live just as much as a dangling leaf does, and a
// relative link reached through a symlinked directory resolves against that
// directory's real location. A symlinked root (macOS /var → /private/var)
// resolves the same way it does for an existing file.
func resolveMissing(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	volume := filepath.VolumeName(p)
	dir := volume + string(filepath.Separator)
	rest := strings.TrimPrefix(p[len(volume):], string(filepath.Separator))
	for _, name := range strings.Split(rest, string(filepath.Separator)) {
		switch name {
		case "", ".":
			continue
		case "..":
			dir = filepath.Dir(dir)
			continue
		}
		dir = followLink(filepath.Join(dir, name))
	}
	return dir
}

// danglingLinkHops bounds how many symlinks one path component is followed
// through, matching the kernel's own limit for one path lookup.
const danglingLinkHops = 40

// followLink follows the symlink chain at p, resolving each relative target
// against the link's own directory, and returns the path the chain ends at. A
// target that exists is canonicalized, so a link into a symlinked directory
// compares where the file really lives. Anything that is not a symlink — a
// missing component included — is returned unchanged.
func followLink(p string) string {
	for range danglingLinkHops {
		target, err := os.Readlink(p)
		if err != nil {
			return p
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(p), target)
		}
		p = filepath.Clean(target)
		if real, err := filepath.EvalSymlinks(p); err == nil {
			return real
		}
	}
	return p
}

// escape is the fail-closed answer for a file ref outside the compilation's
// boundary.
func (f fileFetcher) escape(canonicalURL string) error {
	root := ""
	if len(f.bounds) > 0 {
		root = f.bounds[0]
	}
	return fmt.Errorf("$ref %q escapes the repository root %q; keep composed schemas inside the repository, or pass --schema-dir / a vendored $id for schemas kept elsewhere", canonicalURL, root)
}

// within reports whether any boundary directory holds path.
func (f fileFetcher) within(path string) bool {
	return slices.ContainsFunc(f.bounds, func(root string) bool { return withinDir(root, path) })
}

// fileURLPath converts a file: URL to an OS path, Windows drive letters
// included.
func fileURLPath(canonicalURL string) (string, error) {
	u, err := url.Parse(canonicalURL)
	if err != nil {
		return "", err
	}
	if u.Scheme != "file" {
		return "", fmt.Errorf("%q is not a file: URL", canonicalURL)
	}
	if u.Host != "" && u.Host != "localhost" {
		return "", fmt.Errorf("%q names a remote host", canonicalURL)
	}
	p := u.Path
	if runtime.GOOS == "windows" {
		p = filepath.FromSlash(strings.TrimPrefix(p, "/"))
	}
	if p == "" {
		return "", fmt.Errorf("%q has no path", canonicalURL)
	}
	return p, nil
}

// pathToFileURL renders a path as a file: URL. A directory name is user data
// ("a#b", "a%b", "a b"), so the path must be escaped, never concatenated.
func pathToFileURL(p string) string {
	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(p)}).String()
}

// loader implements jsonschema.URLLoader for one Compile call: it resolves a
// $ref to a local file, decodes it through the one external-document pipeline,
// and records the file as a dependency of the compilation. A loader is used by
// a single compiler and is not safe for concurrent use.
type loader struct {
	fetchers map[string]Fetcher
	reg      *SchemaRegistry
	// bounds are the directories a file ref may resolve inside for this
	// compilation: the repository root and the registry's schema directories.
	bounds []string
	// leafID is the root schema's $id: it is what turns a relative $ref into a
	// URL, so it is quoted in the unresolved-ref hint.
	leafID string
	cache  map[string]*loadedSchema
	deps   map[string][32]byte
}

// loadedSchema is one decoded external schema, cached per run by URL.
type loadedSchema struct {
	doc       map[string]any
	localPath string
	hash      [32]byte
}

// newLoader returns the loader for one compilation. Only the file scheme is
// registered: remote fetching is deliberately disabled. bounds is the
// repository boundary every local file read is confined to.
func newLoader(reg *SchemaRegistry, leafID string, bounds []string) *loader {
	return &loader{
		fetchers: map[string]Fetcher{"file": fileFetcher{bounds: bounds}},
		reg:      reg,
		bounds:   bounds,
		leafID:   leafID,
		cache:    make(map[string]*loadedSchema),
		deps:     make(map[string][32]byte),
	}
}

// Load loads one referenced schema. The URL the library passes is absolute and
// already fragment-free; the fragment is stripped again so the cache key is
// stable whatever the library hands over.
func (l *loader) Load(rawURL string) (any, error) {
	canonical := stripFragment(rawURL)
	if s, ok := l.cache[canonical]; ok {
		l.record(s)
		return s.doc, nil
	}
	s, err := l.fetch(canonical)
	if err != nil {
		return nil, err
	}
	l.cache[canonical] = s
	l.record(s)
	return s.doc, nil
}

// fetch resolves canonical to a file and decodes it. The registry is consulted
// first: a vendored $id is what makes a canonical URL resolve offline.
func (l *loader) fetch(canonical string) (*loadedSchema, error) {
	if p, ok := l.reg.Lookup(canonical); ok {
		return l.read(fileFetcher{bounds: l.bounds}, pathToFileURL(p), p)
	}
	u, err := url.Parse(canonical)
	if err != nil {
		return nil, fmt.Errorf("resolving $ref %q: %w", canonical, err)
	}
	f, ok := l.fetchers[u.Scheme]
	if !ok {
		return nil, l.unresolved(canonical)
	}
	return l.read(f, canonical, "")
}

// read fetches u with f and runs the external-document pipeline over it.
func (l *loader) read(f Fetcher, u, localPath string) (*loadedSchema, error) {
	raw, path, err := f.Fetch(u)
	if err != nil {
		return nil, fmt.Errorf("resolving $ref %q: %w", u, err)
	}
	if localPath == "" {
		localPath = path
	}
	doc, hash, err := decodeExternalSchema(raw, localPath)
	if err != nil {
		return nil, err
	}
	return &loadedSchema{doc: doc, localPath: localPath, hash: hash}, nil
}

// record marks a loaded file as a dependency of this compilation.
func (l *loader) record(s *loadedSchema) {
	if s.localPath != "" {
		l.deps[s.localPath] = s.hash
	}
}

// depPaths returns the sorted, deduplicated dependency paths.
func (l *loader) depPaths() []string {
	return slices.Sorted(maps.Keys(l.deps))
}

// depHashes returns the dependency hashes, nil when nothing was loaded.
func (l *loader) depHashes() map[string][32]byte {
	if len(l.deps) == 0 {
		return nil
	}
	return l.deps
}

// unresolved is the fail-closed answer for a URL nothing local can serve.
func (l *loader) unresolved(canonical string) error {
	msg := fmt.Sprintf("unresolved remote $ref %q: remote schema fetching is disabled; vendor this schema in .reqmd/schemas/ or pass --schema-dir with matching $id", canonical)
	if isRemoteID(l.leafID) {
		msg += fmt.Sprintf(" (hint: the schema declares $id %q, which turns its relative $ref values into URLs; drop the $id or vendor the target)", l.leafID)
	}
	return errors.New(msg)
}

// isRemoteID reports whether an $id is an http(s) canonical URL.
func isRemoteID(id string) bool {
	lower := strings.ToLower(id)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

// decodeExternalSchema is the one pipeline every loaded $ref target goes
// through: decode, normalize (which also checks keyword shapes and rejects a
// built-in redefinition), portability, dialect, hash. A referenced schema is a
// shared definition, never a document schema, so it may not carry x-reqmd and
// never gets the built-in attributes injected.
func decodeExternalSchema(raw []byte, path string) (map[string]any, [32]byte, error) {
	var v any
	if err := yaml.Unmarshal(raw, &v); err != nil {
		return nil, [32]byte{}, fmt.Errorf("schema %s: %w", path, err)
	}
	norm, err := Normalize(v)
	if err != nil {
		return nil, [32]byte{}, fmt.Errorf("schema %s: %w", path, err)
	}
	if err := checkRefPortability(norm, path); err != nil {
		return nil, [32]byte{}, err
	}
	if err := normalizeSchemaVersion(norm); err != nil {
		return nil, [32]byte{}, fmt.Errorf("schema %s: %w", path, err)
	}
	if _, ok := norm["x-reqmd"]; ok {
		return nil, [32]byte{}, fmt.Errorf("schema %s: x-reqmd is only allowed in a document's schema.yaml, not in a referenced schema", path)
	}
	return norm, sha256.Sum256(raw), nil
}

// stripFragment removes a URL fragment: it addresses a location inside the
// document, so the document itself is cached by the fragmentless URL.
func stripFragment(u string) string {
	if i := strings.IndexByte(u, '#'); i >= 0 {
		return u[:i]
	}
	return u
}

// windowsDriveRef matches a Windows absolute path used as a reference.
var windowsDriveRef = regexp.MustCompile(`^[A-Za-z]:[/\\]`)

// checkRefPortability rejects two things that only work on the machine or the
// draft that wrote them: a $ref/$dynamicRef that escapes the repository, and a
// nested resource that switches the dialect. Keys are visited in sorted order so
// a schema with several bad references always reports the same one.
func checkRefPortability(doc any, where string) error {
	return checkPortableNode(doc, where, true)
}

func checkPortableNode(doc any, where string, root bool) error {
	switch v := doc.(type) {
	case map[string]any:
		for _, key := range []string{"$ref", "$dynamicRef"} {
			ref, ok := v[key].(string)
			if !ok {
				continue // a non-string reference is the library's error, not ours
			}
			if reason, bad := nonPortableRef(ref); bad {
				return fmt.Errorf("%s: %s %q: %s", where, key, ref, reason)
			}
		}
		// A resource nested below the document root may declare its own $schema,
		// and the library would honour the other dialect for that subtree while
		// the document claims 2020-12 — a silently weaker rule set (draft-07, for
		// one, ignores keywords next to $ref and accepts tuple items). The
		// document root is checked by normalizeSchemaVersion instead, which is
		// also why an empty $schema only counts as "the default draft" there: a
		// nested empty one passes the dialect test and then fails later as an
		// unresolved remote ref, naming the wrong problem.
		if !root {
			if raw, ok := v["$schema"]; ok {
				version, isString := raw.(string)
				if !isString || strings.TrimSpace(version) == "" || !acceptedDialect(version) {
					return fmt.Errorf("%s: nested $schema %v: a schema below the document root must declare JSON Schema Draft 2020-12", where, raw)
				}
			}
			// x-reqmd is a document-level extension: reqmd reads it once, at the
			// root. Accepting it below the root would silently drop it, so it is
			// rejected instead.
			if _, ok := v["x-reqmd"]; ok {
				return fmt.Errorf("%s: x-reqmd is only allowed at the top level of a document's schema.yaml", where)
			}
		}
		for _, k := range slices.Sorted(maps.Keys(v)) {
			if err := checkPortableNode(v[k], where, false); err != nil {
				return err
			}
		}
	case []any:
		for _, sub := range v {
			if err := checkPortableNode(sub, where, false); err != nil {
				return err
			}
		}
	}
	return nil
}

// nonPortableRef reports why a reference cannot be committed, or false when it
// is portable: a fragment ("#/..."), a relative path ("../base.yaml") or a
// non-file URI scheme (which resolves through the vendor registry).
func nonPortableRef(ref string) (string, bool) {
	switch {
	case strings.HasPrefix(strings.ToLower(ref), "file:"):
		return "a file: URL pins the reference to one machine; use a path relative to this file", true
	case strings.HasPrefix(ref, "/"):
		return "an absolute path pins the reference to one machine; use a path relative to this file", true
	case windowsDriveRef.MatchString(ref):
		return "a Windows absolute path pins the reference to one machine; use a path relative to this file", true
	case strings.HasPrefix(ref, `\\`):
		return "a UNC path pins the reference to one share; use a path relative to this file", true
	}
	return "", false
}
