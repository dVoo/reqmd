package schema

// Tests for composing a schema.yaml from a shared base schema: local $ref
// resolution, the $id vendor registry, ref portability and the dependency-aware
// compile cache.

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// writeTree materializes files under a fresh temp dir and returns its root.
// Keys are slash-separated paths relative to that root.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("MkdirAll(%s): %v", filepath.Dir(p), err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatalf("WriteFile(%s): %v", p, err)
		}
	}
	return dir
}

// compileDir reads dir/schema.yaml the way a consumer does and compiles it.
func compileDir(t *testing.T, dir string, reg *SchemaRegistry) (*Compiled, error) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "schema.yaml"))
	if err != nil {
		t.Fatalf("reading schema.yaml: %v", err)
	}
	var doc any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decoding schema.yaml: %v", err)
	}
	return Compile(doc, dir, reg)
}

func mustCompileDir(t *testing.T, dir string, reg *SchemaRegistry) *Compiled {
	t.Helper()
	c, err := compileDir(t, dir, reg)
	if err != nil {
		t.Fatalf("Compile(%s): %v", dir, err)
	}
	return c
}

const baseEnumSchema = `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  asil:
    type: string
    enum: [QM, A, B, C, D]
`

// TestCompile_AllOfWithRelativeRef: a leaf composes a shared base schema with
// allOf + a relative $ref, and a pure-allOf leaf (no properties of its own)
// still gets the injected built-ins.
func TestCompile_AllOfWithRelativeRef(t *testing.T) {
	for _, tc := range []struct {
		name string
		leaf string
	}{
		{
			name: "leaf with its own properties",
			leaf: `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: base.yaml
properties:
  owner:
    type: string
`,
		},
		{
			name: "pure-allOf leaf has no properties key",
			leaf: `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: base.yaml
`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeTree(t, map[string]string{"schema.yaml": tc.leaf, "base.yaml": baseEnumSchema})
			c := mustCompileDir(t, dir, nil)

			// The base's attribute and an injected built-in both validate.
			if err := c.Validate(map[string]any{"asil": "QM", "status": "approved", "version": 2}); err != nil {
				t.Errorf("base + built-in attributes rejected: %v", err)
			}
			if err := c.Validate(map[string]any{"asil": "Z"}); err == nil || !strings.Contains(err.Error(), "asil") {
				t.Errorf("base enum not in force: %v", err)
			}
			want := filepath.Join(dir, "base.yaml")
			if !slices.Equal(c.Deps, []string{want}) {
				t.Errorf("Deps = %v, want [%s]", c.Deps, want)
			}
			raw, err := os.ReadFile(want)
			if err != nil {
				t.Fatalf("reading base.yaml: %v", err)
			}
			if c.DepHashes[want] != sha256.Sum256(raw) {
				t.Errorf("DepHashes[%s] = %x, want the file's SHA-256", want, c.DepHashes[want])
			}
		})
	}
}

// TestCompile_SiblingRefResolvesAgainstItsOwnFile: a relative $ref inside a
// referenced file resolves against *that* file, not the leaf, so a base schema
// can live next to its own helpers in a subdirectory.
func TestCompile_SiblingRefResolvesAgainstItsOwnFile(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
$ref: sub/base.yaml
`,
		"sub/base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
allOf:
  - $ref: ./helper.yaml#/$defs/p
`,
		"sub/helper.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$defs:
  p:
    type: object
    properties:
      kind:
        type: string
        enum: [a, b]
`,
	})
	c := mustCompileDir(t, dir, nil)

	if err := c.Validate(map[string]any{"kind": "a"}); err != nil {
		t.Errorf("sibling helper rejected a valid kind: %v", err)
	}
	if err := c.Validate(map[string]any{"kind": "c"}); err == nil || !strings.Contains(err.Error(), "kind") {
		t.Errorf("sibling helper enum not in force: %v", err)
	}
	want := []string{filepath.Join(dir, "sub", "base.yaml"), filepath.Join(dir, "sub", "helper.yaml")}
	if !slices.Equal(c.Deps, want) {
		t.Errorf("Deps = %v, want %v", c.Deps, want)
	}
}

// TestCompile_NonPortableRefRejected: a committed schema tree must resolve on
// another machine, so an absolute or machine-specific reference fails loudly —
// in the leaf and in a referenced file alike.
func TestCompile_NonPortableRefRejected(t *testing.T) {
	refs := []string{
		"file:///tmp/base.yaml",
		"/etc/base.yaml",
		"C:/base.yaml",
		`C:\base.yaml`,
		`\\server\share\base.yaml`,
	}
	for _, ref := range refs {
		t.Run(strings.ReplaceAll(ref, "/", "_"), func(t *testing.T) {
			leaf := "$schema: https://json-schema.org/draft/2020-12/schema\ntype: object\nproperties:\n  v:\n    $ref: '" + ref + "'\n"
			dir := writeTree(t, map[string]string{"schema.yaml": leaf})
			_, err := compileDir(t, dir, nil)
			if err == nil {
				t.Fatalf("leaf $ref %q compiled, want a portability error", ref)
			}
			if !strings.Contains(err.Error(), fmt.Sprintf("%q", ref)) || !strings.Contains(err.Error(), "$ref") {
				t.Errorf("error %q does not name the offending $ref %q", err, ref)
			}
		})

		t.Run("nested/"+strings.ReplaceAll(ref, "/", "_"), func(t *testing.T) {
			base := "$schema: https://json-schema.org/draft/2020-12/schema\ntype: object\nproperties:\n  v:\n    $ref: '" + ref + "'\n"
			dir := writeTree(t, map[string]string{
				"schema.yaml": "$schema: https://json-schema.org/draft/2020-12/schema\ntype: object\n$ref: base.yaml\n",
				"base.yaml":   base,
			})
			_, err := compileDir(t, dir, nil)
			if err == nil {
				t.Fatalf("nested $ref %q compiled, want a portability error", ref)
			}
			if !strings.Contains(err.Error(), fmt.Sprintf("%q", ref)) {
				t.Errorf("error %q does not name the offending $ref %q", err, ref)
			}
		})
	}

	t.Run("portable refs are accepted", func(t *testing.T) {
		for _, ref := range []string{"#/$defs/x", "./base.yaml", "../base.yaml", "sub/base.yaml#/$defs/x"} {
			if reason, bad := nonPortableRef(ref); bad {
				t.Errorf("%q rejected as non-portable: %s", ref, reason)
			}
		}
	})
}

// TestSchemaRegistry_Lookup covers resolution: exact $id, the relative-sibling
// prefix a template's own $id implies, deduplication of $id, and confinement.
func TestSchemaRegistry_Lookup(t *testing.T) {
	root := writeTree(t, map[string]string{
		"vendor/base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.com/schemas/base.json
type: object
`,
		"vendor/helper.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$defs:
  p:
    type: string
`,
		"vendor/nested/deep.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.com/schemas/nested/deep.json
type: object
`,
	})
	reg, err := NewSchemaRegistry([]string{filepath.Join(root, "vendor")}, "")
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}

	if got, ok := reg.Lookup("https://example.com/schemas/base.json"); !ok || filepath.Base(got) != "base.yaml" {
		t.Errorf("exact $id lookup = %q, %v; want the vendored base.yaml", got, ok)
	}
	// No $id of its own: the prefix from base.yaml's $id is what finds it.
	if got, ok := reg.Lookup("https://example.com/schemas/helper.yaml"); !ok || filepath.Base(got) != "helper.yaml" {
		t.Errorf("relative-sibling lookup = %q, %v; want the vendored helper.yaml", got, ok)
	}
	if got, ok := reg.Lookup("https://example.com/schemas/nested/deep.json"); !ok || filepath.Base(got) != "deep.yaml" {
		t.Errorf("nested exact $id lookup = %q, %v; want deep.yaml", got, ok)
	}
	// A traversal never leaves the declaring registry directory.
	for _, escape := range []string{
		"https://example.com/schemas/%2e%2e/%2e%2e/etc/passwd",
		"https://example.com/schemas/../../etc/passwd",
	} {
		if got, ok := reg.Lookup(escape); ok {
			t.Errorf("Lookup(%q) = %q, want a refusal", escape, got)
		}
	}
	if _, ok := reg.Lookup("https://elsewhere.example/base.json"); ok {
		t.Error("a URL outside every $id prefix resolved")
	}
}

// TestNewSchemaRegistry_Errors pins the two construction failures: a missing
// explicit directory and one $id claimed by two files.
func TestNewSchemaRegistry_Errors(t *testing.T) {
	root := writeTree(t, map[string]string{
		"a/base.yaml": "$schema: https://json-schema.org/draft/2020-12/schema\n$id: https://example.com/base.json\n",
		"b/copy.yaml": "$schema: https://json-schema.org/draft/2020-12/schema\n$id: https://example.com/base.json#\n",
	})
	_, err := NewSchemaRegistry([]string{filepath.Join(root, "missing")}, "")
	if err == nil || !strings.Contains(err.Error(), "missing") {
		t.Errorf("missing explicit dir error = %v, want it named", err)
	}

	_, err = NewSchemaRegistry([]string{root}, "")
	if err == nil {
		t.Fatal("a duplicated $id registry built cleanly")
	}
	for _, want := range []string{"base.yaml", "copy.yaml"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("duplicate $id error %q does not name %s", err, want)
		}
	}
}

// TestNewSchemaRegistry_AutoDiscovery: .reqmd/schemas is found walking upward
// from the inspected root, and the walk stops at the VCS root.
func TestNewSchemaRegistry_AutoDiscovery(t *testing.T) {
	parent := writeTree(t, map[string]string{
		".reqmd/schemas/parent.yaml": "$schema: https://json-schema.org/draft/2020-12/schema\n$id: https://example.com/parent.json\n",
		"repo/.git/HEAD":             "ref: refs/heads/main\n",
		"repo/.reqmd/schemas/base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.com/base.json
`,
		"repo/docs/requirements/schema.yaml": "$schema: https://json-schema.org/draft/2020-12/schema\ntype: object\n",
	})
	inspect := filepath.Join(parent, "repo", "docs", "requirements")

	reg, err := NewSchemaRegistry(nil, inspect)
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	if len(reg.dirs) != 1 {
		t.Fatalf("indexed %d dirs, want only the repo's own .reqmd/schemas", len(reg.dirs))
	}
	if _, ok := reg.Lookup("https://example.com/base.json"); !ok {
		t.Error("the repo's .reqmd/schemas was not indexed")
	}
	// The walk stops at the VCS root: a registry in a parent project must not
	// leak into this tree.
	if _, ok := reg.Lookup("https://example.com/parent.json"); ok {
		t.Error("a .reqmd/schemas above the VCS root was indexed")
	}

	// No .reqmd/schemas anywhere: an empty registry, not an error.
	if _, err := NewSchemaRegistry(nil, t.TempDir()); err != nil {
		t.Errorf("NewSchemaRegistry with no schema dirs: %v", err)
	}
}

// TestCompile_RemoteIDResolvesThroughRegistry: a canonical https $id resolves
// to the vendored file, and a relative $ref inside that file resolves to its
// sibling without the sibling declaring an $id.
func TestCompile_RemoteIDResolvesThroughRegistry(t *testing.T) {
	root := writeTree(t, map[string]string{
		"vendor/base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.com/schemas/base.json
type: object
allOf:
  - $ref: helper.yaml#/$defs/p
`,
		"vendor/helper.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$defs:
  p:
    type: object
    properties:
      asil:
        type: string
        enum: [QM, A]
`,
		"doc/schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: https://example.com/schemas/base.json
`,
	})
	reg, err := NewSchemaRegistry([]string{filepath.Join(root, "vendor")}, "")
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	dir := filepath.Join(root, "doc")
	c := mustCompileDir(t, dir, reg)

	if err := c.Validate(map[string]any{"asil": "QM"}); err != nil {
		t.Errorf("vendored base rejected a valid attribute: %v", err)
	}
	if err := c.Validate(map[string]any{"asil": "Z"}); err == nil || !strings.Contains(err.Error(), "asil") {
		t.Errorf("vendored base enum not in force: %v", err)
	}
	want := []string{filepath.Join(root, "vendor", "base.yaml"), filepath.Join(root, "vendor", "helper.yaml")}
	if !slices.Equal(c.Deps, want) {
		t.Errorf("Deps = %v, want %v", c.Deps, want)
	}
}

// TestCompile_UnresolvedRemoteRefFailsClosed: an unmapped canonical URL is a
// hard error that says how to vendor the schema, and a leaf that declares an
// http(s) $id is told why its relative refs became URLs.
func TestCompile_UnresolvedRemoteRefFailsClosed(t *testing.T) {
	leaf := `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: https://example.com/schemas/missing.json
`
	dir := writeTree(t, map[string]string{"schema.yaml": leaf})
	_, err := compileDir(t, dir, nil)
	if err == nil {
		t.Fatal("an unresolved remote $ref compiled")
	}
	for _, want := range []string{"remote schema fetching is disabled", ".reqmd/schemas/", "--schema-dir", "matching $id"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "hint:") {
		t.Errorf("a leaf without an $id got the $id hint: %v", err)
	}

	// The same ref spelled relatively, under an http(s) $id, is a URL too.
	dir = writeTree(t, map[string]string{"schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.com/schemas/leaf.json
type: object
allOf:
  - $ref: missing.json
`})
	_, err = compileDir(t, dir, nil)
	if err == nil {
		t.Fatal("a relative ref under an http $id compiled")
	}
	if !strings.Contains(err.Error(), "hint:") || !strings.Contains(err.Error(), "turns its relative $ref values into URLs") {
		t.Errorf("error %q is missing the $id hint", err)
	}
}

// TestCompile_RefTargetContentRules: a referenced schema is a shared
// definition, not a document schema, so x-reqmd and a built-in redefinition are
// both rejected there.
func TestCompile_RefTargetContentRules(t *testing.T) {
	leaf := "$schema: https://json-schema.org/draft/2020-12/schema\ntype: object\n$ref: base.yaml\n"
	for _, tc := range []struct {
		name string
		base string
		want string
	}{
		{
			name: "x-reqmd in a ref target",
			base: "$schema: https://json-schema.org/draft/2020-12/schema\ntype: object\nx-reqmd:\n  level: system-requirements\n",
			want: "x-reqmd is only allowed in a document's schema.yaml",
		},
		{
			name: "built-in redefinition in a ref target",
			base: "$schema: https://json-schema.org/draft/2020-12/schema\ntype: object\nproperties:\n  status:\n    type: string\n",
			want: "reserved built-in attribute",
		},
		{
			name: "a non-2020-12 dialect in a ref target",
			base: "$schema: http://json-schema.org/draft-07/schema#\ntype: object\n",
			want: "requires JSON Schema Draft 2020-12",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeTree(t, map[string]string{"schema.yaml": leaf, "base.yaml": tc.base})
			_, err := compileDir(t, dir, nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Compile error = %v, want one containing %q", err, tc.want)
			}
		})
	}
}

// TestCompile_ExternalRefBooleanItems: Draft 2020-12 allows a boolean schema
// for `items` (`items: false` seals a prefixItems tuple). The shape check used
// to demand an object and rejected a perfectly valid external $ref target.
func TestCompile_ExternalRefBooleanItems(t *testing.T) {
	leaf := "$schema: https://json-schema.org/draft/2020-12/schema\ntype: object\n$ref: base.yaml\n"
	base := `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  pair:
    type: array
    prefixItems:
      - type: string
      - type: integer
    items: false
`
	dir := writeTree(t, map[string]string{"schema.yaml": leaf, "base.yaml": base})
	if _, err := compileDir(t, dir, nil); err != nil {
		t.Fatalf("Compile() with external items: false: %v", err)
	}
}

// TestCompile_NestedExternalRefAllowsBuiltinNames: only the root object's
// attribute namespace is reserved. A nested object schema (here the `release`
// attribute) is a different namespace, so its `status` and `version` fields are
// ordinary attributes and must not be read as a built-in redefinition.
func TestCompile_NestedExternalRefAllowsBuiltinNames(t *testing.T) {
	doc := `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  release:
    $ref: base.yaml
`
	base := `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  version: { type: string }
  status: { type: string }
`
	dir := writeTree(t, map[string]string{"schema.yaml": doc, "base.yaml": base})
	c := mustCompileDir(t, dir, nil)
	if err := c.Validate(map[string]any{"release": map[string]any{"version": "1.2.3", "status": "ga"}}); err != nil {
		t.Errorf("Validate(nested release): %v", err)
	}
}

// TestCompile_NestedDialectRejected: a resource nested below the document root
// may declare its own $schema, and the library would honour that dialect for the
// subtree while the document claims 2020-12. A subtree on another draft is a
// silently weaker rule set, so it is refused; restating 2020-12 is allowed.
func TestCompile_NestedDialectRejected(t *testing.T) {
	const nested = `$schema: https://json-schema.org/draft/2020-12/schema
$defs:
  short:
    $id: https://example.com/short
    $schema: %s
    type: string
properties:
  name:
    $ref: "#/$defs/short"
`
	for _, tc := range []struct {
		name, leaf, base, want string
	}{
		{
			name: "draft-07 resource in the leaf",
			leaf: fmt.Sprintf(nested, "http://json-schema.org/draft-07/schema#"),
			want: "nested $schema",
		},
		{
			name: "draft-07 resource inside a ref target",
			leaf: "$schema: https://json-schema.org/draft/2020-12/schema\ntype: object\n$ref: base.yaml\n",
			base: fmt.Sprintf(nested, "http://json-schema.org/draft-07/schema#"),
			want: "nested $schema",
		},
		{
			name: "empty nested $schema",
			leaf: fmt.Sprintf(nested, `""`),
			want: "nested $schema",
		},
		{
			name: "2020-12 restated in a nested resource",
			leaf: fmt.Sprintf(nested, "https://json-schema.org/draft/2020-12/schema#"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"schema.yaml": tc.leaf}
			if tc.base != "" {
				files["base.yaml"] = tc.base
			}
			dir := writeTree(t, files)
			_, err := compileDir(t, dir, nil)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("Compile error = %v, want none", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Compile error = %v, want one containing %q", err, tc.want)
			}
		})
	}
}

// TestCompile_UnevaluatedPropertiesWithAllOf: a leaf that closes itself with
// unevaluatedProperties: false must accept the base's attributes, its own and
// the injected built-ins, and reject anything else.
func TestCompile_UnevaluatedPropertiesWithAllOf(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: base.yaml
properties:
  owner:
    type: string
unevaluatedProperties: false
`,
		"base.yaml": baseEnumSchema,
	})
	c := mustCompileDir(t, dir, nil)

	good := map[string]any{
		"asil":    "QM", // from the base
		"owner":   "me", // from the leaf
		"status":  "approved",
		"trace":   []any{"X-1"},
		"version": 2,
	}
	if err := c.Validate(good); err != nil {
		t.Errorf("base + local + built-in attributes rejected: %v", err)
	}
	if err := c.Validate(map[string]any{"asil": "QM", "bogus": 1}); err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Errorf("unknown attribute not reported as unevaluated: %v", err)
	}
}

// TestCompile_BaseAdditionalProperties: additionalProperties: false inside an
// allOf branch sees only that branch's own properties, which is plain JSON
// Schema composition behaviour — the leaf's own attribute is "additional" from
// the base's point of view, and closing the whole object is the leaf's job.
func TestCompile_BaseAdditionalProperties(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: base.yaml
properties:
  owner:
    type: string
`,
		"base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  asil:
    type: string
additionalProperties: false
`,
	})
	c := mustCompileDir(t, dir, nil)

	if err := c.Validate(map[string]any{"asil": "QM"}); err != nil {
		t.Errorf("the base's own attribute rejected: %v", err)
	}
	if err := c.Validate(map[string]any{"asil": "QM", "owner": "me"}); err == nil || !strings.Contains(err.Error(), "owner") {
		t.Errorf("a leaf attribute outside the base's properties was accepted: %v", err)
	}
}

// TestCompile_DepCacheInvalidation: a cached compilation is reused only while
// its dependency files still hold the same bytes; editing or deleting one
// recompiles instead of serving a stale schema.
func TestCompile_DepCacheInvalidation(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: base.yaml
`,
		"base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  kind:
    type: string
    enum: [a]
`,
	})
	first := mustCompileDir(t, dir, nil)
	if err := first.Validate(map[string]any{"kind": "a"}); err != nil {
		t.Fatalf("first compilation rejects its own enum: %v", err)
	}
	if again := mustCompileDir(t, dir, nil); again != first {
		t.Error("an unchanged schema did not reuse its compilation")
	}

	if err := os.WriteFile(filepath.Join(dir, "base.yaml"), []byte(`$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  kind:
    type: string
    enum: [b]
`), 0o644); err != nil {
		t.Fatalf("rewriting base.yaml: %v", err)
	}
	second := mustCompileDir(t, dir, nil)
	if second == first {
		t.Fatal("an edited dependency served the cached compilation")
	}
	if err := second.Validate(map[string]any{"kind": "b"}); err != nil {
		t.Errorf("the recompiled schema does not see the new enum: %v", err)
	}
	if err := second.Validate(map[string]any{"kind": "a"}); err == nil {
		t.Error("the stale enum is still in force")
	}

	if err := os.Remove(filepath.Join(dir, "base.yaml")); err != nil {
		t.Fatalf("removing base.yaml: %v", err)
	}
	if _, err := compileDir(t, dir, nil); err == nil {
		t.Error("a vanished dependency still compiled from the cache")
	}
}

// TestCompile_AuthoredPropertyOrder: the schema file itself is the source of
// property order, because a decoded map has already lost it.
func TestCompile_AuthoredPropertyOrder(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  zeta:
    type: string
  alpha:
    type: string
  mid:
    type: string
`,
	})
	c := mustCompileDir(t, dir, nil)
	if want := []string{"zeta", "alpha", "mid"}; !slices.Equal(c.PropertyNames()[:3], want) {
		t.Errorf("PropertyNames = %v, want the authored order first %v", c.PropertyNames(), want)
	}
}

// TestCompile_NoRegistryZeroConfig: a leaf with no external refs compiles
// against no registry at all, which is the shape every existing schema has.
func TestCompile_NoRegistryZeroConfig(t *testing.T) {
	c, err := Compile(map[string]any{
		"$schema":  Draft2020Schema,
		"type":     "object",
		"required": []any{"owner"},
		"properties": map[string]any{
			"owner": map[string]any{"type": "string"},
		},
		"additionalProperties": false,
	}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Compile without a registry: %v", err)
	}
	if len(c.Deps) != 0 || len(c.DepHashes) != 0 {
		t.Errorf("Deps = %v, DepHashes = %v; want none", c.Deps, c.DepHashes)
	}
	if err := c.Validate(map[string]any{"owner": "team"}); err != nil {
		t.Errorf("Validate: %v", err)
	}
}

// TestCompile_RegistryFingerprintSeparatesCompilations: the compile cache key
// must vary with the registry picture. Two registries that map the same
// canonical $id to different vendored files must not share one compilation, or
// the second document validates against the first one's bytes.
func TestCompile_RegistryFingerprintSeparatesCompilations(t *testing.T) {
	const id = "https://example.com/schemas/base.json"
	vendored := func(enum string) string {
		return `$schema: https://json-schema.org/draft/2020-12/schema
$id: ` + id + `
type: object
properties:
  kind:
    type: string
    enum: [` + enum + `]
`
	}
	root := writeTree(t, map[string]string{
		"vendorA/base.yaml": vendored("a"),
		"vendorB/base.yaml": vendored("b"),
		"doc/schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: ` + id + `
`,
	})
	regA, err := NewSchemaRegistry([]string{filepath.Join(root, "vendorA")}, root)
	if err != nil {
		t.Fatalf("NewSchemaRegistry(vendorA): %v", err)
	}
	regB, err := NewSchemaRegistry([]string{filepath.Join(root, "vendorB")}, root)
	if err != nil {
		t.Fatalf("NewSchemaRegistry(vendorB): %v", err)
	}
	if regA.fp == regB.fp {
		t.Fatal("two registries with different $id mappings share a fingerprint")
	}

	dir := filepath.Join(root, "doc")
	a := mustCompileDir(t, dir, regA)
	b := mustCompileDir(t, dir, regB)
	if a == b {
		t.Fatal("two registries with different $id mappings shared one compilation")
	}
	if err := a.Validate(map[string]any{"kind": "a"}); err != nil {
		t.Errorf("registry A rejects its own enum: %v", err)
	}
	if err := b.Validate(map[string]any{"kind": "b"}); err != nil {
		t.Errorf("registry B rejects its own enum: %v", err)
	}
	if err := b.Validate(map[string]any{"kind": "a"}); err == nil {
		t.Error("registry B validates against registry A's bytes")
	}
}

// TestCompile_DocumentIDCollidesWithRegistry: the document's own $id is the
// same canonical URL a vendored schema answers for, so the compiler resolves the
// document's refs into the vendored file and reports a reference cycle at
// validation time. It must be a compile error naming both files.
func TestCompile_DocumentIDCollidesWithRegistry(t *testing.T) {
	root := writeTree(t, map[string]string{
		"vendor/base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.com/schemas/requirement.json
type: object
properties:
  owner: { type: string }
`,
		"doc/schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.com/schemas/requirement.json
type: object
allOf:
  - $ref: https://example.com/schemas/requirement.json
`,
	})
	reg, err := NewSchemaRegistry([]string{filepath.Join(root, "vendor")}, "")
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	_, err = compileDir(t, filepath.Join(root, "doc"), reg)
	if err == nil {
		t.Fatal("a document $id colliding with a vendored $id compiled")
	}
	for _, want := range []string{"declared by two files", filepath.Join(root, "doc", "schema.yaml"), filepath.Join(root, "vendor", "base.yaml")} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

// TestCompile_RepositoryBoundary: a relative $ref may climb out of the checked
// subtree but never out of the repository. A file outside is rejected even
// though it exists and is readable — lexically, and through a symlink — while an
// explicitly configured schema directory outside the repository stays readable.
func TestCompile_RepositoryBoundary(t *testing.T) {
	baseSchema := `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  kind:
    type: string
`
	leafRef := func(ref string) string {
		return `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: ` + ref + `
`
	}

	t.Run("climbing out of the spec subtree stays allowed", func(t *testing.T) {
		repo := writeTree(t, map[string]string{
			"repo/.jj/keep":            "",
			"repo/schemas/base.yaml":   baseSchema,
			"repo/spec/sw/schema.yaml": leafRef("../../schemas/base.yaml"),
		})
		doc := filepath.Join(repo, "repo", "spec", "sw")
		reg, err := NewSchemaRegistry(nil, doc)
		if err != nil {
			t.Fatalf("NewSchemaRegistry: %v", err)
		}
		c := mustCompileDir(t, doc, reg)
		want := filepath.Join(repo, "repo", "schemas", "base.yaml")
		if !slices.Equal(c.Deps, []string{want}) {
			t.Errorf("Deps = %v, want [%s]", c.Deps, want)
		}
	})

	t.Run("a ref that leaves the repository is rejected", func(t *testing.T) {
		parent := writeTree(t, map[string]string{
			"repo/.jj/keep": "",
			"secret/base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  leaked:
    type: string
`,
			"repo/spec/schema.yaml": leafRef("../../secret/base.yaml"),
		})
		doc := filepath.Join(parent, "repo", "spec")
		reg, err := NewSchemaRegistry(nil, doc)
		if err != nil {
			t.Fatalf("NewSchemaRegistry: %v", err)
		}
		_, err = compileDir(t, doc, reg)
		if err == nil {
			t.Fatal("a $ref outside the repository compiled")
		}
		for _, want := range []string{"escapes the repository root", filepath.Join(parent, "repo"), "--schema-dir"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not mention %q", err, want)
			}
		}
	})

	t.Run("a symlinked escape is rejected", func(t *testing.T) {
		parent := writeTree(t, map[string]string{
			"repo/.jj/keep": "",
			"secret/base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  leaked:
    type: string
`,
			"repo/spec/schema.yaml": leafRef("link.yaml"),
		})
		doc := filepath.Join(parent, "repo", "spec")
		if err := os.Symlink(filepath.Join(parent, "secret", "base.yaml"), filepath.Join(doc, "link.yaml")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		reg, err := NewSchemaRegistry(nil, doc)
		if err != nil {
			t.Fatalf("NewSchemaRegistry: %v", err)
		}
		if _, err := compileDir(t, doc, reg); err == nil {
			t.Fatal("a symlink out of the repository resolved")
		} else if !strings.Contains(err.Error(), "escapes the repository root") {
			t.Errorf("error %q is not the boundary rejection", err)
		}
	})

	t.Run("a missing ref outside the repository is rejected as an escape", func(t *testing.T) {
		parent := writeTree(t, map[string]string{
			"repo/.jj/keep":         "",
			"repo/spec/schema.yaml": leafRef("../../secret/missing.yaml"),
		})
		doc := filepath.Join(parent, "repo", "spec")
		reg, err := NewSchemaRegistry(nil, doc)
		if err != nil {
			t.Fatalf("NewSchemaRegistry: %v", err)
		}
		_, err = compileDir(t, doc, reg)
		if err == nil || !strings.Contains(err.Error(), "escapes the repository root") {
			t.Fatalf("error = %v, want a boundary escape", err)
		}
	})

	t.Run("a dangling symlink whose target is outside the repository is an escape", func(t *testing.T) {
		parent := writeTree(t, map[string]string{
			"repo/.jj/keep":         "",
			"repo/spec/schema.yaml": leafRef("link.yaml"),
		})
		doc := filepath.Join(parent, "repo", "spec")
		missing := filepath.Join(parent, "secret", "missing.yaml")
		if err := os.Symlink(missing, filepath.Join(doc, "link.yaml")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		reg, err := NewSchemaRegistry(nil, doc)
		if err != nil {
			t.Fatalf("NewSchemaRegistry: %v", err)
		}
		_, err = compileDir(t, doc, reg)
		if err == nil {
			t.Fatal("a dangling symlink out of the repository compiled")
		}
		// The answer must not depend on the target existing: reporting its
		// lstat error would turn the compiler into an existence oracle for
		// paths it is not allowed to read.
		if !strings.Contains(err.Error(), "escapes the repository root") {
			t.Errorf("error %q is not the boundary rejection", err)
		}
		for _, leaked := range []string{"lstat", missing} {
			if strings.Contains(err.Error(), leaked) {
				t.Errorf("error %q leaks %q", err, leaked)
			}
		}
	})

	t.Run("a dangling symlink inside the repository stays a missing file", func(t *testing.T) {
		dir := writeTree(t, map[string]string{
			".jj/keep":         "",
			"spec/schema.yaml": leafRef("link.yaml"),
		})
		doc := filepath.Join(dir, "spec")
		if err := os.Symlink(filepath.Join(doc, "missing.yaml"), filepath.Join(doc, "link.yaml")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		reg, err := NewSchemaRegistry(nil, doc)
		if err != nil {
			t.Fatalf("NewSchemaRegistry: %v", err)
		}
		_, err = compileDir(t, doc, reg)
		if err == nil {
			t.Fatal("a dangling symlink inside the repository compiled")
		}
		if strings.Contains(err.Error(), "escapes the repository root") {
			t.Errorf("error %q claims an escape that did not happen", err)
		}
		if !strings.Contains(err.Error(), "no such file or directory") {
			t.Errorf("error %q is not the missing-file error", err)
		}
	})

	t.Run("a dangling symlinked directory whose target is outside the repository is an escape", func(t *testing.T) {
		parent := writeTree(t, map[string]string{
			"repo/.jj/keep":         "",
			"repo/spec/schema.yaml": leafRef("dirlink/base.yaml"),
		})
		doc := filepath.Join(parent, "repo", "spec")
		missing := filepath.Join(parent, "secret", "missing_dir")
		if err := os.Symlink(missing, filepath.Join(doc, "dirlink")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		reg, err := NewSchemaRegistry(nil, doc)
		if err != nil {
			t.Fatalf("NewSchemaRegistry: %v", err)
		}
		_, err = compileDir(t, doc, reg)
		if err == nil {
			t.Fatal("a $ref through a dangling directory symlink out of the repository compiled")
		}
		// A dangling link in the middle of the path decides where the rest of
		// the path would live exactly as a dangling leaf does, so it must get
		// the same boundary answer instead of the target's lstat error.
		if !strings.Contains(err.Error(), "escapes the repository root") {
			t.Errorf("error %q is not the boundary rejection", err)
		}
		if strings.Contains(err.Error(), filepath.Dir(missing)) {
			t.Errorf("error %q leaks the outside prefix", err)
		}
	})

	t.Run("a relative dangling symlink reached through a symlinked directory is an escape", func(t *testing.T) {
		parent := writeTree(t, map[string]string{
			"repo/.jj/keep":           "",
			"repo/spec/a/schema.yaml": leafRef("b/c/sub/link.yaml"),
			"repo/spec/a/b/c/keep":    "",
		})
		doc := filepath.Join(parent, "repo", "spec", "a")
		// sub resolves to doc, so `sub/link.yaml` is doc/link.yaml, whose target
		// resolves against doc — not against the logical path through sub.
		if err := os.Symlink(doc, filepath.Join(doc, "b", "c", "sub")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		missing := filepath.Join(parent, "outside", "missing.yaml")
		if err := os.Symlink(filepath.Join("..", "..", "..", "outside", "missing.yaml"), filepath.Join(doc, "link.yaml")); err != nil {
			t.Fatalf("creating the dangling link: %v", err)
		}
		reg, err := NewSchemaRegistry(nil, doc)
		if err != nil {
			t.Fatalf("NewSchemaRegistry: %v", err)
		}
		_, err = compileDir(t, doc, reg)
		if err == nil {
			t.Fatal("a $ref through a dangling relative symlink out of the repository compiled")
		}
		if !strings.Contains(err.Error(), "escapes the repository root") {
			t.Errorf("error %q is not the boundary rejection", err)
		}
		if strings.Contains(err.Error(), missing) {
			t.Errorf("error %q leaks %q", err, missing)
		}
	})

	t.Run("an explicit schema directory outside the repository stays readable", func(t *testing.T) {
		root := writeTree(t, map[string]string{
			"repo/.jj/keep":         "",
			"vendor/base.yaml":      baseSchema,
			"repo/spec/schema.yaml": leafRef("../../vendor/base.yaml"),
		})
		doc := filepath.Join(root, "repo", "spec")
		reg, err := NewSchemaRegistry([]string{filepath.Join(root, "vendor")}, doc)
		if err != nil {
			t.Fatalf("NewSchemaRegistry: %v", err)
		}
		c := mustCompileDir(t, doc, reg)
		want := filepath.Join(root, "vendor", "base.yaml")
		if !slices.Equal(c.Deps, []string{want}) {
			t.Errorf("Deps = %v, want [%s]", c.Deps, want)
		}
	})
}

// TestCompile_PropertyOrderInvalidatesCache: a reordered `properties` mapping is
// byte-different but JSON-identical (map keys are sorted), and it decides the
// projection's column order, so it must not be a cache hit. A byte-identical
// schema still is one.
func TestCompile_PropertyOrderInvalidatesCache(t *testing.T) {
	schemaFor := func(first, second string) string {
		return `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  ` + first + `:
    type: string
  ` + second + `:
    type: string
`
	}
	dir := t.TempDir()
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "schema.yaml"), []byte(body), 0o644); err != nil {
			t.Fatalf("writing schema.yaml: %v", err)
		}
	}

	write(schemaFor("zeta", "alpha"))
	first := mustCompileDir(t, dir, nil)
	if want := []string{"zeta", "alpha"}; !slices.Equal(first.PropertyNames()[:2], want) {
		t.Fatalf("PropertyNames = %v, want the authored order %v first", first.PropertyNames(), want)
	}
	if again := mustCompileDir(t, dir, nil); again != first {
		t.Error("a byte-identical schema did not reuse its compilation")
	}

	write(schemaFor("alpha", "zeta"))
	second := mustCompileDir(t, dir, nil)
	if second == first {
		t.Fatal("reordering the properties mapping served the cached projection")
	}
	if want := []string{"alpha", "zeta"}; !slices.Equal(second.PropertyNames()[:2], want) {
		t.Errorf("PropertyNames = %v, want the new authored order %v first", second.PropertyNames(), want)
	}
}

// TestCompile_RejectsNestedSchema pins the dialect rule for a nested resource: an
// empty $schema passes the "accepted dialect" test at the root (it means the
// default draft) but names no dialect when it appears below the root, where the
// library would fail later as an unresolved remote ref and name the wrong
// problem.
func TestCompile_RejectsNestedSchema(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  kind:
    $schema: ""
    type: string
`,
	})
	_, err := compileDir(t, dir, nil)
	if err == nil || !strings.Contains(err.Error(), "nested $schema") {
		t.Fatalf("err = %v, want a nested $schema rejection", err)
	}
}

// TestCompile_RejectsNestedXReqmd pins the no-silent-drop policy: x-reqmd is read
// once, at the document root, so a nested one is rejected instead of ignored.
func TestCompile_RejectsNestedXReqmd(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  kind:
    type: string
    x-reqmd:
      document-id: nope
`,
	})
	_, err := compileDir(t, dir, nil)
	if err == nil || !strings.Contains(err.Error(), "x-reqmd is only allowed at the top level") {
		t.Fatalf("err = %v, want a nested x-reqmd rejection", err)
	}
}

// TestNewSchemaRegistry_SkipsNonMappingSchemas: a schema directory may hold files
// that are valid YAML but not mappings at the top level (a values.yaml list).
// Such a file declares no $id, so it indexes nothing; it must not fail every
// command.
func TestNewSchemaRegistry_SkipsNonMappingSchemas(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"values.yaml": "- A\n- B\n",
		"base.yaml":   baseEnumSchema,
		"schema.yaml": `$id: https://example.test/reqmd/base.json
type: object
`,
	})
	reg, err := NewSchemaRegistry([]string{dir}, "")
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	if _, ok := reg.Lookup("https://example.test/reqmd/base.json"); !ok {
		t.Error("the mapping schema in the same directory stopped being indexed")
	}
}

// TestCompile_RegistryBoundaryIsPartOfTheCompilation pins the registry's
// fingerprint: inspectRoot is the fallback repository boundary of a compilation,
// so two registries that bound a relative $ref differently must not share one.
// A shared compilation let a schema resolve a ref it may not read, or fail one it
// may.
func TestCompile_RegistryBoundaryIsPartOfTheCompilation(t *testing.T) {
	root := writeTree(t, map[string]string{
		"shared/base.yaml": baseEnumSchema,
		"sw/schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
title: Leaf
type: object
allOf:
  - $ref: ../shared/base.yaml
`,
	})
	inside, err := NewSchemaRegistry(nil, root)
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	mustCompileDir(t, filepath.Join(root, "sw"), inside)

	outside, err := NewSchemaRegistry(nil, t.TempDir())
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	if _, err := compileDir(t, filepath.Join(root, "sw"), outside); err == nil {
		t.Fatal("a registry whose boundary excludes shared/base.yaml reused the other registry's compilation")
	}
}

// TestRegistry_ConfinedJoinStaysInsideTheSchemaDir pins the boundary of a
// prefix-mapped sibling reference: it is the indexed schema directory, not the
// repository and not the declaring file's directory. Removing the real-path
// check from confinedJoin would resolve the symlink below and compile a file
// from outside the vendor directory, so this test is the guard's regression.
func TestRegistry_ConfinedJoinStaysInsideTheSchemaDir(t *testing.T) {
	const id = "https://example.test/reg/base.json"
	base := `$schema: https://json-schema.org/draft/2020-12/schema
$id: ` + id + `
type: object
properties:
  asil:
    type: string
`
	leaf := func(ref string) string {
		return `$schema: https://json-schema.org/draft/2020-12/schema
type: object
allOf:
  - $ref: ` + ref + `
`
	}
	// The escaped file is a valid schema, so a resolution that reaches it would
	// compile: only the boundary can reject it.
	secret := `$schema: https://json-schema.org/draft/2020-12/schema
type: object
properties:
  leaked:
    type: string
`
	root := writeTree(t, map[string]string{
		"vendor/base.json":    base,
		"doc/schema.yaml":     leaf("https://example.test/reg/escape.yaml"),
		"outside/secret.yaml": secret,
	})
	vendor := filepath.Join(root, "vendor")
	doc := filepath.Join(root, "doc")
	if err := os.Symlink(filepath.Join(root, "outside", "secret.yaml"), filepath.Join(vendor, "escape.yaml")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	reg, err := NewSchemaRegistry([]string{vendor}, doc)
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}

	// A sibling inside the indexed directory is the reference form the prefix
	// mapping exists for: it resolves.
	if got, ok := reg.Lookup("https://example.test/reg/base.json"); !ok || got != filepath.Join(vendor, "base.json") {
		t.Errorf("Lookup(base.json) = %q, %v; want the vendored file", got, ok)
	}
	// The symlinked sibling does not.
	if got, ok := reg.Lookup("https://example.test/reg/escape.yaml"); ok {
		t.Errorf("Lookup(escape.yaml) = %q; a symlink out of the schema directory resolved", got)
	}
	if _, err := compileDir(t, doc, reg); err == nil {
		t.Fatal("a $ref resolved through a symlink out of the schema directory")
	} else if !strings.Contains(err.Error(), "escape.yaml") {
		t.Errorf("error %q does not name the reference", err)
	}

	// `..` is neutralised, not rejected: it can never walk above the declaring
	// file's directory, so the relative form lands on a sibling there.
	got, ok := reg.Lookup("https://example.test/reg/%2e%2e/base.json")
	if !ok || got != filepath.Join(vendor, "base.json") {
		t.Errorf("Lookup(../base.json) = %q, %v; want the neutralised sibling", got, ok)
	}
}

// TestCompile_DocumentIDCollidesWithRegistry_TrailingHash: a document $id with
// an empty fragment (`…requirement.json#`) names the same canonical URL as the
// fragmentless vendored $id — the registry's index compares them that way — so
// the collision must be reported instead of reproducing the reference cycle.
func TestCompile_DocumentIDCollidesWithRegistry_TrailingHash(t *testing.T) {
	root := writeTree(t, map[string]string{
		"vendor/base.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.com/schemas/requirement.json
type: object
properties:
  owner: { type: string }
`,
		"doc/schema.yaml": `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.com/schemas/requirement.json#
type: object
allOf:
  - $ref: https://example.com/schemas/requirement.json
`,
	})
	reg, err := NewSchemaRegistry([]string{filepath.Join(root, "vendor")}, "")
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	_, err = compileDir(t, filepath.Join(root, "doc"), reg)
	if err == nil {
		t.Fatal("a document $id differing from the vendored $id only by a trailing # compiled")
	}
	if !strings.Contains(err.Error(), "declared by two files") {
		t.Errorf("error = %v, want a two-files collision", err)
	}
}

// TestCompile_DocumentIDCollisionSurvivesCompileCache: the collision check runs
// before the compile cache, because a schema whose own bytes are unchanged can
// still collide when the vendored file it names changes. Both files start
// byte-identical — which is the one legal overlap — so the first compile is
// cached; editing the vendored copy while it keeps its $id must then collide
// instead of returning the cached compilation.
func TestCompile_DocumentIDCollisionSurvivesCompileCache(t *testing.T) {
	const shared = `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.com/schemas/requirement.json
type: object
properties:
  owner: { type: string }
`
	root := writeTree(t, map[string]string{
		"vendor/base.yaml": shared,
		"doc/schema.yaml":  shared,
	})
	reg, err := NewSchemaRegistry([]string{filepath.Join(root, "vendor")}, "")
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	if _, err := compileDir(t, filepath.Join(root, "doc"), reg); err != nil {
		t.Fatalf("byte-identical copies are one schema and must compile: %v", err)
	}

	vendored := filepath.Join(root, "vendor", "base.yaml")
	if err := os.WriteFile(vendored, []byte(shared+"additionalProperties: false\n"), 0o644); err != nil {
		t.Fatalf("writing %s: %v", vendored, err)
	}
	_, err = compileDir(t, filepath.Join(root, "doc"), reg)
	if err == nil || !strings.Contains(err.Error(), "declared by two files") {
		t.Fatalf("error = %v, want the collision the edited vendored copy introduced", err)
	}
}
