// Package schema compiles and validates requirement attribute schemas.
//
// Schema format (schema.yaml) — standard JSON Schema 2020-12 in YAML:
//
//	$schema: "https://json-schema.org/draft/2020-12/schema"
//	$id: "ivi-requirements"
//	title: "IVI Requirements"
//	type: object
//	required: [status, asil, maturity, verify]
//	properties:
//	  status:
//	    type: string
//	    enum: [Draft, "In Review", Approved]
//	  asil:
//	    type: string
//	    enum: [QM, A, B, C, D]
//	  owner:
//	    type: string
//	additionalProperties: false
//
// reqmd built-in attributes (trace, disposition, disposition-reason,
// requires-trace-from, version) are injected automatically and must not
// appear in the schema.
package schema

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"

	"strings"
	"sync"
	"time"

	"github.com/dVoo/reqmd/internal/model"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

// Draft2020Schema is the only $schema reqmd accepts.
const Draft2020Schema = "https://json-schema.org/draft/2020-12/schema"

// draft2020 is the DraftVersion the library reports for Draft 2020-12.
const draft2020 = 2020

// Compiled holds a compiled schema ready for validation and property introspection.
type Compiled struct {
	// Props is the document's property projection over the compiled schema,
	// authored order first. It is the one contract every consumer reads.
	Props []PropertyInfo
	// Deps lists the absolute paths of every external schema file this
	// compilation loaded, sorted and deduplicated.
	Deps []string
	// DepHashes is the SHA-256 of each Deps file at compile time, keyed by path.
	// A cached compilation is only reused while every file still holds these
	// bytes.
	DepHashes map[string][32]byte
	// XReqmd is the decoded x-reqmd block, nil when the schema declares none.
	XReqmd *model.XReqmd
	// ItemRefFields lists every schema property declared with format: item-ref,
	// recursively through nested object properties and composed schemas.
	ItemRefFields []model.ItemRefField

	sch *jsonschema.Schema
	// fast is the accept-only fast path, nil when the schema is not eligible.
	fast *fastValidator
	// title is the schema's `$id`/`title` spelling.
	title string
}

// Title is the schema's `$id`/`title` spelling: the document title the report
// and the HTML page fall back to when a file carries no h1. It is empty when the
// schema never compiled.
func (c *Compiled) Title() string {
	if c == nil {
		return ""
	}
	return c.title
}

// PropertyNames renders the property projection as the ordered name list the
// model and the reporters carry.
func (c *Compiled) PropertyNames() []string {
	if c == nil {
		return nil
	}
	names := make([]string, len(c.Props))
	for i, p := range c.Props {
		names[i] = p.Name
	}
	return names
}

// maxSchemaProperties bounds the properties one schema may declare.
//
// shortcut: the bound stands in for santhosh-tekuri/jsonschema/v6's queue, which
// scans its pending set per enqueued schema, so compile time grows quadratically:
// 20k properties ≈ 2s, 60k ≈ 20s, 100k ≈ 82s. Upgrade when that dependency
// enqueues in amortised constant time.
const maxSchemaProperties = 50_000

// countProperties counts the property declarations anywhere in a schema, which
// is what drives the compiler's queue length.
func countProperties(v any) int {
	switch t := v.(type) {
	case map[string]any:
		n := 0
		if props, ok := t["properties"].(map[string]any); ok {
			n += len(props)
		}
		for _, item := range t {
			n += countProperties(item)
		}
		return n
	case []any:
		n := 0
		for _, item := range t {
			n += countProperties(item)
		}
		return n
	default:
		return 0
	}
}

// Compile validates the schema, injects built-in attrs, and compiles it
// against JSON Schema 2020-12. schemaPath is the directory containing the
// schema file. reg resolves a $ref whose canonical URL is not a local relative
// path; it may be nil, and then only relative file refs resolve.
func Compile(schemaRaw any, schemaPath string, reg *SchemaRegistry) (*Compiled, error) {
	// Normalize returns a JSON-valued copy, so the caller's map never sees the
	// injected built-ins below.
	norm, err := Normalize(schemaRaw)
	if err != nil {
		return nil, fmt.Errorf("normalizing schema: %w", err)
	}
	if n := countProperties(norm); n > maxSchemaProperties {
		return nil, fmt.Errorf("schema declares %d properties, more than the %d-property limit: "+
			"compiling past it takes minutes because the JSON Schema compiler scans its queue per "+
			"enqueued schema, so split the schema instead", n, maxSchemaProperties)
	}

	absBaseDir, err := filepath.Abs(schemaPath)
	if err != nil {
		absBaseDir = schemaPath
	}

	// A committed schema tree must resolve identically on another machine.
	if err := checkRefPortability(norm, filepath.Join(absBaseDir, "schema.yaml")); err != nil {
		return nil, err
	}

	// A document may not redefine a built-in attribute: reqmd injects them, so
	// the root object's own properties are checked here (where the user's map is
	// still intact) and the composed subschemas once the schema has compiled.
	if props, ok := norm["properties"].(map[string]any); ok {
		if err := RejectBuiltinRedefinition(props); err != nil {
			return nil, err
		}
	}

	// Validate the x-reqmd extension block strictly before anything reads it,
	// and harvest x-reqmd.additional-status-values (extensions to the built-in
	// status enum). Must run BEFORE InjectBuiltins so the additions are appended
	// to the built-in's enum AFTER injection.
	xr, additions, err := ParseXReqmd(norm, schemaPath)
	if err != nil {
		return nil, err
	}

	if err := normalizeSchemaVersion(norm); err != nil {
		return nil, err
	}
	InjectBuiltins(norm)
	applyStatusAdditions(norm, additions)

	// Schemas repeat verbatim across a tree (`reqmd check` compiles one per
	// document directory), so identical schemas in one directory reuse one
	// compilation. The key covers the schema bytes, the base directory (which is
	// what a relative $ref resolves against), the registry picture and the
	// schema file's authored property order, which the JSON encoding cannot see
	// because map keys are sorted. It is the JSON encoding because map iteration
	// order is random.
	schemaBytes, err := json.Marshal(norm)
	if err != nil {
		return nil, fmt.Errorf("marshaling schema to JSON: %w", err)
	}
	authored := authoredPropertyOrder(absBaseDir)
	var regFP [32]byte
	if reg != nil {
		regFP = reg.fp
	}
	key := compileCacheKey(sha256.Sum256(schemaBytes), absBaseDir, regFP, authored)

	// A document's $id is a canonical URL too. When a vendored schema already
	// answers for it, the compiler resolves the document's refs into that schema
	// instead of this file and reports a reference cycle at validation time;
	// name both files at compile time instead. Two byte-identical files are the
	// same schema reached under two paths (a vendored copy of a document's own
	// schema), so resolving to either is harmless.
	//
	// This runs before the compile cache: a schema whose bytes and authored order
	// are unchanged can still collide because a vendored file with the same $id
	// appeared or was edited, and the registry fingerprint deliberately excludes
	// file contents (see SchemaRegistry.computeFingerprint).
	leafID, _ := norm["$id"].(string)
	// The registry indexes `topLevelID`, which drops a trailing empty fragment,
	// so `https://example.com/req#` and `https://example.com/req` are one
	// canonical URL here too.
	leafID = strings.TrimSuffix(leafID, "#")
	if leafID != "" {
		if p, ok := reg.Lookup(leafID); ok {
			self := realPath(filepath.Join(absBaseDir, "schema.yaml"))
			if vendored := realPath(p); vendored != self && !sameFileContent(self, vendored) {
				return nil, fmt.Errorf("schema $id %q is declared by two files: %s and %s", leafID, self, vendored)
			}
		}
	}

	if c := lookupCompiled(key); c != nil {
		if depsUnchanged(c.DepHashes) {
			return c, nil
		}
		// A dependency changed on disk: this entry describes a schema that no
		// longer exists, so it is dropped before the recompile replaces it.
		dropCompiled(key)
	}

	// A directory name is user data: `a#b`, `a%b` or a newline inside it must
	// stay a path segment, never a fragment, escape or control character.
	baseURI := pathToFileURL(filepath.Join(absBaseDir, "schema.yaml"))

	ld := newLoader(reg, leafID, reg.bounds(absBaseDir))
	compiler := newCompiler(ld)
	if err := compiler.AddResource(baseURI, norm); err != nil {
		return nil, fmt.Errorf("loading schema %s: %w", baseURI, err)
	}
	sch, err := compiler.Compile(baseURI)
	if err != nil {
		return nil, fmt.Errorf("invalid schema: %w", err)
	}
	if err := rejectRootBuiltins(sch); err != nil {
		return nil, err
	}

	compiled := &Compiled{
		sch:       sch,
		fast:      buildFastValidator(sch, norm),
		XReqmd:    xr,
		Deps:      ld.depPaths(),
		DepHashes: ld.depHashes(),
		title:     schemaTitle(norm),
	}
	compiled.Props = extractProperties(sch, authored)
	compiled.ItemRefFields = extractItemRefFields(sch)
	storeCompiled(key, compiled)
	return compiled, nil
}

// sameFileContent reports whether two paths hold the same bytes. It is how a
// schema reached under two paths is told apart from two files claiming one $id.
func sameFileContent(a, b string) bool {
	left, err := os.ReadFile(a)
	if err != nil {
		return false
	}
	right, err := os.ReadFile(b)
	if err != nil {
		return false
	}
	return bytes.Equal(left, right)
}

// newCompiler returns a compiler for reqmd's dialect: JSON Schema Draft
// 2020-12, also the draft of a schema that omits $schema, with format
// assertions on, resolving every $ref through ld. A compiler accumulates
// resources and is not safe for concurrent use, so every Compile gets its own.
func newCompiler(ld jsonschema.URLLoader) *jsonschema.Compiler {
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	c.AssertFormat()
	c.RegisterFormat(&jsonschema.Format{Name: ItemRefFormat, Validate: validateItemRefFormat})
	if ld != nil {
		c.UseLoader(ld)
	}
	return c
}

// normalizeSchemaVersion rejects any $schema that is not Draft 2020-12 and
// rewrites the accepted spelling, so the draft never depends on a library
// default. An absent or empty $schema means Draft 2020-12 and is written out.
// It edits the map it is given, which Normalize already copied; Normalize has
// also rejected a non-string $schema.
func normalizeSchemaVersion(m map[string]any) error {
	raw, _ := m["$schema"].(string)
	if !acceptedDialect(raw) {
		return fmt.Errorf("unsupported $schema %q: reqmd requires JSON Schema Draft 2020-12", raw)
	}
	m["$schema"] = Draft2020Schema
	return nil
}

// acceptedDialect reports whether a $schema spelling is the only dialect reqmd
// compiles: Draft 2020-12, with an optional trailing #, or the empty string that
// marks an omitted $schema.
func acceptedDialect(raw string) bool {
	switch strings.TrimSuffix(strings.TrimSpace(raw), "#") {
	case "", Draft2020Schema:
		return true
	}
	return false
}

// compiledCache dedupes compiled schemas by their compile key. Validate never
// mutates a Compiled, so entries are shared between documents whose schema,
// base directory and registry picture agree.
var compiledCache = struct {
	sync.Mutex
	entries map[[32]byte]*Compiled
}{entries: make(map[[32]byte]*Compiled)}

// compiledCacheMax bounds the cache; a tree with more distinct schemas than
// this drops it wholesale rather than growing without limit.
const compiledCacheMax = 4096

// compileCacheKey identifies one compilation. The base directory is part of it
// because a relative $ref resolves against the schema's own directory: two
// documents with identical schema bytes must not share a compilation that
// loaded a different neighbour. The authored property order is part of it
// because a reordered `properties` mapping is byte-different but JSON-identical,
// and it decides the projection's column order.
func compileCacheKey(rootHash [32]byte, absBaseDir string, registryFingerprint [32]byte, authored []string) [32]byte {
	h := sha256.New()
	h.Write(rootHash[:])
	h.Write([]byte{0})
	h.Write([]byte(absBaseDir))
	h.Write([]byte{0})
	h.Write(registryFingerprint[:])
	for _, name := range authored {
		h.Write([]byte{0})
		h.Write([]byte(name))
	}
	var key [32]byte
	copy(key[:], h.Sum(nil))
	return key
}

func lookupCompiled(key [32]byte) *Compiled {
	compiledCache.Lock()
	defer compiledCache.Unlock()
	return compiledCache.entries[key]
}

func storeCompiled(key [32]byte, c *Compiled) {
	compiledCache.Lock()
	defer compiledCache.Unlock()
	if len(compiledCache.entries) >= compiledCacheMax {
		compiledCache.entries = make(map[[32]byte]*Compiled, compiledCacheMax)
	}
	compiledCache.entries[key] = c
}

func dropCompiled(key [32]byte) {
	compiledCache.Lock()
	defer compiledCache.Unlock()
	delete(compiledCache.entries, key)
}

// depsUnchanged re-hashes every dependency of a cached compilation. A compiled
// schema is only reusable while the files it loaded still hold the same bytes.
func depsUnchanged(deps map[string][32]byte) bool {
	for path, want := range deps {
		raw, err := os.ReadFile(path)
		if err != nil {
			return false
		}
		if sha256.Sum256(raw) != want {
			return false
		}
	}
	return true
}

// TokenPattern is the lowercase token shape shared by document-id, type,
// upstream and requires-trace-from tokens (and its built-in item pattern),
// which name document-ids or document types.
const TokenPattern = `^[a-z0-9_-]+$`

// StatusAdditionPattern matches x-reqmd.additional-status-values entries:
// starts with a lowercase letter, then lowercase letters, digits, hyphen, or
// underscore.
const StatusAdditionPattern = `^[a-z][a-z0-9_-]*$`

var (
	tokenPattern          = regexp.MustCompile(TokenPattern)
	statusAdditionPattern = regexp.MustCompile(StatusAdditionPattern)
)

// xReqmdKeys is the complete set of keys accepted inside x-reqmd. Anything
// else is a typo (`document_id`, `id_prefix`) or a field reqmd does not
// understand, and would otherwise be dropped without a word.
var xReqmdKeys = map[string]struct{}{
	"document-id":              {},
	"type":                     {},
	"id-prefix":                {},
	"external":                 {},
	"mandatory-disposition":    {},
	"ignore-status":            {},
	"upstream":                 {},
	"disjoint-check":           {},
	"requires-trace-from":      {},
	"additional-status-values": {},
	"imported-from":            {},
}

// validateXReqmd type-checks every x-reqmd field so a malformed declaration
// fails schema compilation (exit code 2) instead of being silently discarded.
// semantic validation of individual values (status additions, coverage
// tokens) lives in the dedicated collectors.
func validateXReqmd(normMap map[string]any, schemaPath string) error {
	raw, ok := normMap["x-reqmd"]
	if !ok {
		return nil
	}
	xr, ok := raw.(map[string]any)
	if !ok {
		return fmt.Errorf("%s/schema.yaml: x-reqmd: must be a map, got %T", schemaPath, raw)
	}

	// Iterate keys in sorted order so a schema with several problems always
	// reports the same one.
	for _, key := range slices.Sorted(maps.Keys(xr)) {
		val := xr[key]
		if _, known := xReqmdKeys[key]; !known {
			if key == "level" {
				return fmt.Errorf("%s/schema.yaml: x-reqmd: unknown x-reqmd key %q (renamed to %q)", schemaPath, key, "type")
			}
			return fmt.Errorf("%s/schema.yaml: x-reqmd: unknown key %q", schemaPath, key)
		}
		var err error
		switch key {
		case "document-id":
			err = requireToken(val)
		case "type":
			err = validateTypeToken(val)
		case "id-prefix", "imported-from":
			err = requireString(val)
		case "external", "mandatory-disposition", "ignore-status":
			if _, isBool := val.(bool); !isBool {
				err = fmt.Errorf("must be a boolean, got %T", val)
			}
		case "upstream":
			_, err = collectUpstream(normMap, schemaPath)
		case "disjoint-check":
			err = validateStringOrList(val)
		case "requires-trace-from":
			_, err = collectRequiresTraceFromDefault(normMap, schemaPath)
		case "additional-status-values":
			_, err = collectStatusAdditions(normMap, schemaPath)
		}
		if err != nil {
			if key == "upstream" || key == "requires-trace-from" || key == "additional-status-values" {
				return err // collectors already name the file and field
			}
			return fmt.Errorf("%s/schema.yaml: x-reqmd.%s: %w", schemaPath, key, err)
		}
	}
	return nil
}

// requireString accepts a non-empty string value. The caller names the field.
func requireString(val any) error {
	s, ok := val.(string)
	if !ok {
		return fmt.Errorf("must be a string, got %T", val)
	}
	if strings.TrimSpace(s) == "" {
		return fmt.Errorf("must not be empty")
	}
	return nil
}

// isPathLikeToken reports whether a token looks like a filesystem path rather
// than a document-id or type token. Path-like tokens get an explicit message
// before the token pattern check runs, so "../system" is never reported as a
// mere character-class violation.
func isPathLikeToken(s string) bool {
	return strings.ContainsAny(s, `/\`) || strings.Contains(s, "..") || strings.HasPrefix(s, ".")
}

// requireToken accepts a non-empty string matching the document-id token
// pattern (it is used as a trace-ref prefix, so it must be predictable).
func requireToken(val any) error {
	if err := requireString(val); err != nil {
		return err
	}
	s := val.(string)
	if isPathLikeToken(s) {
		return fmt.Errorf("invalid token %q: path-based links are not supported; use a document-id or document type token", s)
	}
	if !tokenPattern.MatchString(s) {
		return fmt.Errorf("invalid value %q: must be lowercase alphanumeric+hyphen+underscore, matching %s", s, TokenPattern)
	}
	return nil
}

// validateTypeToken validates x-reqmd.type: an optional non-empty token, with
// the path-like check before the token pattern so a directory path gets the
// explicit message.
func validateTypeToken(val any) error {
	if err := requireString(val); err != nil {
		return err
	}
	s := val.(string)
	if isPathLikeToken(s) {
		return fmt.Errorf("invalid token %q: path-based links are not supported; use a document-id or document type token", s)
	}
	if !tokenPattern.MatchString(s) {
		return fmt.Errorf("invalid token %q: must be lowercase alphanumeric+hyphen+underscore, matching %s", s, TokenPattern)
	}
	return nil
}

// validateStringOrList accepts a single string or a list of non-empty
// strings (the shape used by disjoint-check).
func validateStringOrList(val any) error {
	switch v := val.(type) {
	case string:
		return requireString(v)
	case []any:
		for _, item := range v {
			if err := requireString(item); err != nil {
				return err
			}
		}
		return nil
	case []string:
		return nil
	default:
		return fmt.Errorf("must be a string or an array of strings, got %T", val)
	}
}

// upstreamShapeMessage is the explicit error a path-based upstream map gets:
// the old shape was `upstream: {sources: [...]}` and silently accepting it (or
// reporting only a type mismatch) would hide that path-based links are gone.
const upstreamShapeMessage = `x-reqmd.upstream must be a list of document-id or type tokens (path-based upstream.sources was removed)`

// validateTokenList validates one token list (upstream or requires-trace-from).
// Tokens are trimmed, checked for the explicit path shape before the token
// pattern, and rejected when duplicated.
func validateTokenList(tokens []string, field, schemaPath string) ([]string, error) {
	seen := make(map[string]bool, len(tokens))
	out := make([]string, 0, len(tokens))
	for _, s := range tokens {
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.%s: empty/whitespace-only token rejected", schemaPath, field)
		}
		if isPathLikeToken(s) {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.%s: invalid token %q: path-based links are not supported; use a document-id or document type token", schemaPath, field, s)
		}
		if !tokenPattern.MatchString(s) {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.%s: invalid token %q: must be lowercase alphanumeric+hyphen+underscore, matching %s", schemaPath, field, s, TokenPattern)
		}
		if seen[s] {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.%s: duplicate token %q", schemaPath, field, s)
		}
		seen[s] = true
		out = append(out, s)
	}
	return out, nil
}

// collectUpstream reads x-reqmd.upstream: a flat list of document-id or type
// tokens. An empty list is allowed and means the same strict top boundary as an
// omitted upstream. A map/object shape (the removed path-based upstream.sources)
// fails with the explicit path-removal message.
func collectUpstream(normMap map[string]any, schemaPath string) ([]string, error) {
	xr, ok := normMap["x-reqmd"].(map[string]any)
	if !ok {
		return nil, nil
	}
	raw, ok := xr["upstream"]
	if !ok {
		return nil, nil
	}
	if _, isMap := raw.(map[string]any); isMap {
		return nil, fmt.Errorf("%s/schema.yaml: %s", schemaPath, upstreamShapeMessage)
	}
	var tokens []string
	switch v := raw.(type) {
	case []any:
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.upstream: every entry must be a string, got %T", schemaPath, item)
			}
			tokens = append(tokens, s)
		}
	case []string:
		tokens = append(tokens, v...)
	default:
		return nil, fmt.Errorf("%s/schema.yaml: %s", schemaPath, upstreamShapeMessage)
	}
	return validateTokenList(tokens, "upstream", schemaPath)
}

// collectRequiresTraceFromDefault reads x-reqmd.requires-trace-from (the
// document-wide default coverage expectation) from a normalized schema map,
// validates each token, and returns the cleaned slice. A bare string is
// accepted and treated as a one-token list. The empty list is allowed (it
// means every requirement in the document opts out of downstream coverage).
// Returns nil (no error) when the key is absent.
func collectRequiresTraceFromDefault(normMap map[string]any, schemaPath string) ([]string, error) {
	xr, ok := normMap["x-reqmd"].(map[string]any)
	if !ok {
		return nil, nil
	}
	raw, ok := xr["requires-trace-from"]
	if !ok {
		return nil, nil
	}

	var tokens []string
	switch v := raw.(type) {
	case string:
		tokens = []string{v}
	case []any:
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.requires-trace-from: every entry must be a string, got %T", schemaPath, item)
			}
			tokens = append(tokens, s)
		}
	case []string:
		tokens = append(tokens, v...)
	default:
		return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.requires-trace-from: must be an array of strings (or a single string), got %T", schemaPath, raw)
	}

	return validateTokenList(tokens, "requires-trace-from", schemaPath)
}

// collectStatusAdditions reads x-reqmd.additional-status-values from a
// normalized schema map, validates each entry (lowercase only, no
// duplication, no built-in collision), and returns the cleaned slice.
// Returns nil (no error) when the field is absent or empty — empty
// additions are a no-op.
func collectStatusAdditions(normMap map[string]any, schemaPath string) ([]string, error) {
	xr, ok := normMap["x-reqmd"].(map[string]any)
	if !ok {
		return nil, nil
	}
	raw, ok := xr["additional-status-values"]
	if !ok {
		return nil, nil
	}
	arr, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.additional-status-values: must be an array of strings", schemaPath)
	}
	if len(arr) == 0 {
		return nil, nil
	}

	seen := make(map[string]bool, len(arr))
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		s, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.additional-status-values: every entry must be a string, got %T", schemaPath, item)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.additional-status-values: empty/whitespace-only value rejected", schemaPath)
		}
		if strings.EqualFold(s, model.StatusDraft) || strings.EqualFold(s, model.StatusApproved) {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.additional-status-values: invalid value %q: reserved (use the built-in 'status' enum)", schemaPath, s)
		}
		if !statusAdditionPattern.MatchString(s) {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.additional-status-values: invalid value %q: must be lowercase alphanumeric+hyphen+underscore, matching %s", schemaPath, s, StatusAdditionPattern)
		}
		key := strings.ToLower(s)
		if seen[key] {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.additional-status-values: duplicate value %q", schemaPath, s)
		}
		seen[key] = true
		out = append(out, s)
	}
	return out, nil
}

// applyStatusAdditions appends the validated extension values to the
// built-in `status` enum in the schema's properties. Called after
// InjectBuiltins so the built-in definition is already present. The enum
// slice is copied first: it is shared with the package-level builtinDefs
// until InjectBuiltins clones the definition map, and one schema's additions
// must never leak into the next.
func applyStatusAdditions(normMap map[string]any, additions []string) {
	if len(additions) == 0 {
		return
	}
	props, ok := normMap["properties"].(map[string]any)
	if !ok {
		return
	}
	statusDef, ok := props[model.AttrStatus].(map[string]any)
	if !ok {
		return
	}
	enum, ok := statusDef["enum"].([]any)
	if !ok {
		return
	}
	enum = slices.Clone(enum)
	for _, v := range additions {
		enum = append(enum, v)
	}
	statusDef["enum"] = enum
}

// Validate checks a requirement's attrs against the compiled schema.
func (c *Compiled) Validate(attrs map[string]any) error {
	// The library models exactly the JSON type set: `[]string` is not an array
	// to it, `map[any]any` and NaN are rejected outright. Normalizing here is
	// what makes the fast path and the library agree on the same instance.
	norm, err := normalizeAttrs(attrs)
	if err != nil {
		return fmt.Errorf("validating attributes: %w", err)
	}
	// A clean corpus has no validation errors, so proving acceptance here
	// skips the library's per-call validator construction.
	if c.fast != nil && c.fast.accept(norm) {
		return nil
	}
	if err := c.sch.Validate(norm); err != nil {
		return wrapValidationError(norm, err)
	}
	return nil
}

// Normalize validates a schema and returns a JSON-valued copy of it: YAML-only
// values (map[any]any, timestamps) are converted and a malformed keyword fails
// here rather than silently dropping out later. Built-in attrs are injected
// afterwards by Compile, into the returned copy.
func Normalize(raw any) (map[string]any, error) {
	m, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("schema must be a YAML map")
	}
	norm, err := normalizeMap(m)
	if err != nil {
		return nil, err
	}
	if err := validateKeywordShapes(norm); err != nil {
		return nil, err
	}
	return norm, nil
}

// normalizeAttrs returns the JSON form of one requirement's attribute map.
func normalizeAttrs(attrs map[string]any) (map[string]any, error) {
	if attrs == nil {
		return map[string]any{}, nil
	}
	return normalizeMap(attrs)
}

// normalizeMap copies m, converting every value with normalizeValue and naming
// the offending key in the error.
func normalizeMap(m map[string]any) (map[string]any, error) {
	out := make(map[string]any, len(m))
	for k, v := range m {
		n, err := normalizeValue(v)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", k, err)
		}
		out[k] = n
	}
	return out, nil
}

// normalizeValue returns a copy of v holding only JSON values. YAML decodes
// mappings with non-string keys and bare timestamps that no JSON encoder
// accepts, and the validator needs the JSON type set. time.Time becomes an
// RFC 3339 string, matching the parser's own attribute normalization, so the
// same literal means the same value in a schema and in a reqmd block.
func normalizeValue(v any) (any, error) {
	switch t := v.(type) {
	case nil, bool, string, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return t, nil
	case float32:
		return finiteNumber(t, float64(t))
	case float64:
		return finiteNumber(t, t)
	case time.Time:
		return t.Format(time.RFC3339Nano), nil
	case []any:
		out := make([]any, len(t))
		for i, item := range t {
			n, err := normalizeValue(item)
			if err != nil {
				return nil, fmt.Errorf("[%d]: %w", i, err)
			}
			out[i] = n
		}
		return out, nil
	case map[string]any:
		return normalizeMap(t)
	}

	// A named type carries JSON data in another Go type: []string, map[string]int,
	// map[any]any. Convert those and reject everything else (structs, pointers,
	// json.Number) rather than letting the validator misread it as invalid JSON.
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		out := make([]any, rv.Len())
		for i := range out {
			n, err := normalizeValue(rv.Index(i).Interface())
			if err != nil {
				return nil, fmt.Errorf("[%d]: %w", i, err)
			}
			out[i] = n
		}
		return out, nil
	case reflect.Map:
		out := make(map[string]any, rv.Len())
		for iter := rv.MapRange(); iter.Next(); {
			key, ok := iter.Key().Interface().(string)
			if !ok {
				return nil, fmt.Errorf("object key %v is not a string", iter.Key().Interface())
			}
			n, err := normalizeValue(iter.Value().Interface())
			if err != nil {
				return nil, fmt.Errorf("%s: %w", key, err)
			}
			out[key] = n
		}
		return out, nil
	}
	return nil, fmt.Errorf("%T is not a JSON value", v)
}

// finiteNumber passes a number through, rejecting the values JSON cannot encode:
// the validator panics on them instead of reporting an error.
func finiteNumber(v any, f float64) (any, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return nil, fmt.Errorf("%v is not a JSON number (NaN and infinity cannot be encoded)", v)
	}
	return v, nil
}

// validateKeywordShapes rejects a schema whose own keywords have the wrong
// JSON type. The tool type-asserts several of them before validation runs
// (Normalize, InjectBuiltins), so a malformed one would otherwise drop
// out silently and leave every requirement unvalidated instead of failing the
// run. Keywords are checked in a fixed order so the reported error is stable.
func validateKeywordShapes(m map[string]any) error {
	if v, ok := m["$schema"]; ok {
		if _, isString := v.(string); !isString {
			return fmt.Errorf("$schema must be a string, got %s", jsonShape(v))
		}
	}
	for _, key := range []string{"properties", "patternProperties"} {
		if v, ok := m[key]; ok {
			if _, isObject := v.(map[string]any); !isObject {
				return fmt.Errorf("%s must be an object, got %s", key, jsonShape(v))
			}
		}
	}
	if v, ok := m["required"]; ok {
		if err := requireStringArray("required", v); err != nil {
			return err
		}
	}
	if v, ok := m["enum"]; ok {
		if _, isArray := v.([]any); !isArray {
			return fmt.Errorf("enum must be an array, got %s", jsonShape(v))
		}
	}
	if v, ok := m["type"]; ok {
		switch t := v.(type) {
		case string:
		case []any:
			for _, item := range t {
				if _, isString := item.(string); !isString {
					return fmt.Errorf("type must be a string or an array of strings, got an array containing %s", jsonShape(item))
				}
			}
		default:
			return fmt.Errorf("type must be a string or an array of strings, got %s", jsonShape(v))
		}
	}
	if v, ok := m["items"]; ok {
		// Draft 2020-12 replaced the tuple form with prefixItems; the library's
		// meta-validation rejects an array here, so say so up front. A boolean
		// `items: false` (or `true`) is a valid schema, like
		// additionalProperties.
		switch v.(type) {
		case bool, map[string]any:
		default:
			return fmt.Errorf("items must be a boolean or an object, got %s", jsonShape(v))
		}
	}
	if v, ok := m["additionalProperties"]; ok {
		switch v.(type) {
		case bool, map[string]any:
		default:
			return fmt.Errorf("additionalProperties must be a boolean or an object, got %s", jsonShape(v))
		}
	}
	return nil
}

// requireStringArray enforces an array of strings. The caller names the field.
func requireStringArray(key string, v any) error {
	switch arr := v.(type) {
	case []any:
		for _, item := range arr {
			if _, isString := item.(string); !isString {
				return fmt.Errorf("%s must be an array of strings, got an array containing %s", key, jsonShape(item))
			}
		}
	case []string:
	default:
		return fmt.Errorf("%s must be an array of strings, got %s", key, jsonShape(v))
	}
	return nil
}

// jsonShape names the JSON type of a decoded YAML value for error messages.
func jsonShape(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case map[string]any:
		return "an object"
	case []any, []string:
		return "an array"
	case string:
		return "a string"
	case bool:
		return "a boolean"
	default:
		return "a number"
	}
}

// authoredPropertyOrder returns the authored order of the schema file's
// top-level `properties` keys. Compile reads the file itself for it: YAML
// mapping order survives only in a yaml.Node, and the caller's decoded map has
// already lost it. A missing or unreadable file is not an error here — the
// caller's map is authoritative for the schema, and the order only feeds
// property introspection.
func authoredPropertyOrder(schemaDir string) []string {
	raw, err := os.ReadFile(filepath.Join(schemaDir, "schema.yaml"))
	if err != nil {
		return nil
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil || len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value != "properties" {
			continue
		}
		props := root.Content[i+1]
		if props.Kind != yaml.MappingNode {
			return nil
		}
		names := make([]string, 0, len(props.Content)/2)
		for j := 0; j+1 < len(props.Content); j += 2 {
			names = append(names, props.Content[j].Value)
		}
		return names
	}
	return nil
}

// ParseXReqmd is the single reader of a schema's x-reqmd extension block: it
// validates the block strictly and decodes it. The block itself is optional
// (nil, no error when absent); a malformed one is an error, never a silently
// dropped block. The second return value is the validated
// x-reqmd.additional-status-values additions.
func ParseXReqmd(m map[string]any, schemaPath string) (*model.XReqmd, []string, error) {
	if err := validateXReqmd(m, schemaPath); err != nil {
		return nil, nil, err
	}
	additions, err := collectStatusAdditions(m, schemaPath)
	if err != nil {
		return nil, nil, err
	}
	xr, err := decodeXReqmd(m)
	if err != nil {
		return nil, nil, fmt.Errorf("%s/schema.yaml: x-reqmd: %w", schemaPath, err)
	}
	return xr, additions, nil
}

// decodeXReqmd converts the already-validated x-reqmd map into model.XReqmd.
// Normalization happens on a shallow copy so the caller's schema map stays
// pristine.
func decodeXReqmd(m map[string]any) (*model.XReqmd, error) {
	raw, ok := m["x-reqmd"]
	if !ok {
		return nil, nil
	}
	// validateXReqmd has already rejected a non-map block.
	xrSrc := raw.(map[string]any)
	xrMap := make(map[string]any, len(xrSrc))
	maps.Copy(xrMap, xrSrc)

	// Normalize disjoint-check: a bare string becomes a one-element array so
	// the yaml.Unmarshal into []string succeeds.
	if dc, ok := xrMap["disjoint-check"]; ok {
		if v, isString := dc.(string); isString {
			if v != "" {
				xrMap["disjoint-check"] = []string{v}
			} else {
				delete(xrMap, "disjoint-check")
			}
		}
	}

	// Normalize upstream to a plain string slice, preserving an explicit empty
	// list as a non-nil empty slice (strict top boundary either way).
	if up, ok := xrMap["upstream"]; ok {
		switch v := up.(type) {
		case []any:
			strs := make([]string, 0, len(v))
			for _, item := range v {
				if s, ok := item.(string); ok {
					strs = append(strs, s)
				}
			}
			xrMap["upstream"] = strs
		case []string:
			xrMap["upstream"] = slices.Clone(v)
		}
	}

	// Normalize requires-trace-from the same way: a bare string becomes a
	// one-element array, and an empty array stays distinct from an absent key.
	if rtf, ok := xrMap["requires-trace-from"]; ok {
		switch v := rtf.(type) {
		case string:
			if v != "" {
				xrMap["requires-trace-from"] = []string{v}
			} else {
				delete(xrMap, "requires-trace-from")
			}
		case []any:
			strs := make([]string, 0, len(v))
			for _, item := range v {
				if s, ok := item.(string); ok {
					strs = append(strs, s)
				}
			}
			xrMap["requires-trace-from"] = strs
		}
	}

	// Re-marshal to YAML bytes, then unmarshal into model.XReqmd: this
	// handles all field types via the yaml struct tags.
	b, err := yaml.Marshal(xrMap)
	if err != nil {
		return nil, err
	}
	var xr model.XReqmd
	if err := yaml.Unmarshal(b, &xr); err != nil {
		return nil, err
	}

	// An explicitly-empty document default must survive the round-trip as a
	// non-nil empty slice (opt-out), never as nil.
	if _, present := xrMap["requires-trace-from"]; present && xr.RequiresTraceFrom == nil {
		xr.RequiresTraceFrom = []string{}
	}
	return &xr, nil
}
