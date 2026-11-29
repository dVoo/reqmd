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
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/dVoo/reqmd/internal/model"

	jsonschema "github.com/google/jsonschema-go/jsonschema"
	"gopkg.in/yaml.v3"
)

// Compiled holds a compiled schema ready for validation and property introspection.
type Compiled struct {
	resolved *jsonschema.Resolved
	// fast is the accept-only fast path, nil when the schema is not eligible.
	fast *fastValidator
	// XReqmd is the decoded x-reqmd block, nil when the schema declares none.
	XReqmd *model.XReqmd
}

// Compile validates the schema, injects built-in attrs, and compiles it
// against JSON Schema 2020-12. schemaPath is the directory containing the
// schema file.
func Compile(schemaRaw any, schemaPath string) (*Compiled, error) {
	norm, err := Normalize(schemaRaw)
	if err != nil {
		return nil, fmt.Errorf("normalizing schema: %w", err)
	}

	// Inject built-in attribute definitions into every schema
	normMap, ok := norm.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("schema must be a map")
	}

	// Validate the x-reqmd extension block strictly before anything reads it,
	// and harvest x-reqmd.additional-status-values (extensions to the built-in
	// status enum). Must run BEFORE InjectBuiltins so a user-defined
	// `properties.status` is still rejected by Normalize (built-in
	// redefinition), but the additions themselves are appended to the built-in's
	// enum AFTER injection.
	xr, additions, err := ParseXReqmd(normMap, schemaPath)
	if err != nil {
		return nil, err
	}

	// Inject into a copy: the caller's map is also read by ExtractProperties
	// and Title, which must not see the injected built-ins.
	injected := copyForInjection(normMap)
	if err := normalizeSchemaVersion(injected); err != nil {
		return nil, err
	}
	InjectBuiltins(injected)
	applyStatusAdditions(injected, additions)
	norm = injected

	schemaBytes, err := json.Marshal(norm)
	if err != nil {
		return nil, fmt.Errorf("marshaling schema to JSON: %w", err)
	}

	// Schemas repeat verbatim across a tree (`reqmd check` compiles one per
	// document directory), so identical bytes reuse one compilation. A schema
	// with references is resolved against its own base URI and is never cached.
	key := sha256.Sum256(schemaBytes)
	shared := !hasRef(schemaBytes)
	if shared {
		if c := lookupCompiled(key); c != nil {
			return c, nil
		}
	}

	var s jsonschema.Schema
	if err = json.Unmarshal(schemaBytes, &s); err != nil {
		return nil, fmt.Errorf("unmarshaling schema: %w", err)
	}

	absPath, err := filepath.Abs(schemaPath)
	if err != nil {
		absPath = schemaPath
	}
	// A directory name is user data: `a#b`, `a%b` or a newline inside it must
	// stay a path segment, never a fragment, escape or control character.
	baseURI := (&url.URL{Scheme: "file", Path: filepath.ToSlash(filepath.Join(absPath, "schema.yaml"))}).String()

	resolved, err := s.Resolve(&jsonschema.ResolveOptions{
		BaseURI: baseURI,
	})
	if err != nil {
		return nil, fmt.Errorf("resolving schema: %w", err)
	}

	c := &Compiled{resolved: resolved, fast: buildFastValidator(resolved.Schema()), XReqmd: xr}
	if shared {
		storeCompiled(key, c)
	}
	return c, nil
}

// schemaVersions maps every accepted $schema URI (with any trailing '#' and
// either scheme) to the exact spelling the validator library recognises. The
// library rejects the other spellings at Validate time, which would turn a
// config mistake into a per-requirement error, so they are canonicalised here.
var schemaVersions = map[string]string{
	"https://json-schema.org/draft/2020-12/schema": "https://json-schema.org/draft/2020-12/schema",
	"http://json-schema.org/draft/2020-12/schema":  "https://json-schema.org/draft/2020-12/schema",
	"https://json-schema.org/draft-07/schema":      "https://json-schema.org/draft-07/schema#",
	"http://json-schema.org/draft-07/schema":       "http://json-schema.org/draft-07/schema#",
}

// normalizeSchemaVersion rejects a $schema outside the two supported drafts
// and rewrites an accepted one to the spelling the validator library expects.
// It edits the map it is given, so callers pass the injection copy. Normalize
// has already rejected a non-string $schema.
func normalizeSchemaVersion(m map[string]any) error {
	raw := m["$schema"].(string)
	canonical, ok := schemaVersions[strings.TrimSuffix(strings.TrimSpace(raw), "#")]
	if !ok {
		return fmt.Errorf("unsupported $schema %q: must be the 2020-12 (https://json-schema.org/draft/2020-12/schema) or draft-07 (http://json-schema.org/draft-07/schema#) meta-schema", raw)
	}
	m["$schema"] = canonical
	return nil
}

// compiledCache dedupes compiled schemas by the SHA-256 of their normalized
// bytes. Only $ref-free schemas are cached: theirs is the same schema whatever
// the base URI, and Validate never mutates a Compiled.
var compiledCache = struct {
	sync.Mutex
	entries map[[32]byte]*Compiled
}{entries: make(map[[32]byte]*Compiled)}

// compiledCacheMax bounds the cache; a tree with more distinct schemas than
// this drops it wholesale rather than growing without limit.
const compiledCacheMax = 4096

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

// hasRef reports whether the schema bytes contain a reference. The test is a
// substring scan on purpose: a false positive only skips the cache.
func hasRef(schemaBytes []byte) bool {
	return bytes.Contains(schemaBytes, []byte("$ref")) ||
		bytes.Contains(schemaBytes, []byte("$dynamicRef"))
}

// copyForInjection returns a copy of a schema map with its own properties map,
// so injecting built-ins and status additions leaves the input untouched.
func copyForInjection(normMap map[string]any) map[string]any {
	out := make(map[string]any, len(normMap))
	maps.Copy(out, normMap)
	if props, ok := normMap["properties"].(map[string]any); ok {
		copied := make(map[string]any, len(props))
		maps.Copy(copied, props)
		out["properties"] = copied
	}
	return out
}

// TokenPattern is the lowercase token shape shared by document-id values,
// requires-trace-from coverage tokens (and its built-in item pattern) and
// document defaults, which name document-ids or levels.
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
	"level":                    {},
	"id-prefix":                {},
	"external":                 {},
	"mandatory-disposition":    {},
	"ignore-status":            {},
	"upstream":                 {},
	"disjoint-check":           {},
	"requires-trace-from":      {},
	"additional-status-values": {},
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
			return fmt.Errorf("%s/schema.yaml: x-reqmd: unknown key %q", schemaPath, key)
		}
		var err error
		switch key {
		case "document-id":
			err = requireToken(val)
		case "level", "id-prefix":
			err = requireString(val)
		case "external", "mandatory-disposition", "ignore-status":
			if _, isBool := val.(bool); !isBool {
				err = fmt.Errorf("must be a boolean, got %T", val)
			}
		case "upstream":
			err = validateUpstream(val)
		case "disjoint-check":
			err = validateStringOrList(val)
		case "requires-trace-from":
			_, err = collectRequiresTraceFromDefault(normMap, schemaPath)
		case "additional-status-values":
			_, err = collectStatusAdditions(normMap, schemaPath)
		}
		if err != nil {
			if key == "requires-trace-from" || key == "additional-status-values" {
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

// requireToken accepts a non-empty string matching the document-id token
// pattern (it is used as a trace-ref prefix, so it must be predictable).
func requireToken(val any) error {
	if err := requireString(val); err != nil {
		return err
	}
	s := val.(string)
	if !tokenPattern.MatchString(s) {
		return fmt.Errorf("invalid value %q: must be lowercase alphanumeric+hyphen+underscore, matching %s", s, TokenPattern)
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

// validateUpstream type-checks the upstream block: a map with a non-empty
// `sources` list of directory paths, and no other keys.
func validateUpstream(val any) error {
	m, ok := val.(map[string]any)
	if !ok {
		return fmt.Errorf("must be a map with a 'sources' list, got %T", val)
	}
	for key := range m {
		if key != "sources" {
			return fmt.Errorf("unknown key %q (only 'sources' is supported)", key)
		}
	}
	sources, ok := m["sources"]
	if !ok {
		return fmt.Errorf("must declare a 'sources' list")
	}
	list, ok := sources.([]any)
	if !ok {
		return fmt.Errorf("sources must be a list of directory paths, got %T", sources)
	}
	if len(list) == 0 {
		// An empty list means the same as omitting the block (the document is a
		// root), so it is almost always a truncated edit; say so instead of
		// silently ignoring it.
		return fmt.Errorf("sources must not be empty (omit the upstream block for a root document)")
	}
	for _, item := range list {
		if err := requireString(item); err != nil {
			return err
		}
	}
	return nil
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

	seen := make(map[string]bool, len(tokens))
	out := make([]string, 0, len(tokens))
	for _, s := range tokens {
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.requires-trace-from: empty/whitespace-only token rejected", schemaPath)
		}
		if !tokenPattern.MatchString(s) {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.requires-trace-from: invalid token %q: must be lowercase alphanumeric+hyphen+underscore, matching %s", schemaPath, s, TokenPattern)
		}
		if seen[s] {
			return nil, fmt.Errorf("%s/schema.yaml: x-reqmd.requires-trace-from: duplicate token %q", schemaPath, s)
		}
		seen[s] = true
		out = append(out, s)
	}
	return out, nil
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

// orderedPropertyNames is the single implementation of the property-order
// convention: required fields in schema order, then remaining property
// keys sorted alphabetically, then built-in attribute names not already
// listed. Used by ExtractProperties.
func orderedPropertyNames(required []string, optional map[string]bool) []string {
	seen := make(map[string]bool, len(required)+len(optional)+len(builtinDefs))
	result := make([]string, 0, len(required)+len(optional)+len(builtinDefs))

	for _, r := range required {
		if !seen[r] {
			result = append(result, r)
			seen[r] = true
		}
	}

	var optKeys []string
	for k := range optional {
		if !seen[k] {
			optKeys = append(optKeys, k)
		}
	}
	sort.Strings(optKeys)
	result = append(result, optKeys...)
	for _, k := range optKeys {
		seen[k] = true
	}

	for _, a := range builtinDefs {
		if !seen[a.Name] {
			result = append(result, a.Name)
		}
	}
	return result
}

// Validate checks a requirement's attrs against the compiled schema.
func (c *Compiled) Validate(attrs map[string]any) error {
	if attrs == nil {
		attrs = map[string]any{}
	}
	// A clean corpus has no validation errors, so proving acceptance here
	// skips the library's reflective pass. Rejections still go through it,
	// which keeps their messages byte-identical.
	if c.fast != nil && c.fast.accept(attrs) {
		return nil
	}
	err := c.resolved.Validate(attrs)
	if err == nil {
		return nil
	}
	// Augment status-enum violations with a hint so authors immediately
	// see the correct built-in values. Catches "Draft", "Approved",
	// "Verified" — anything not in [draft, approved, ...additions].
	// We gate on both: caller supplied a `status` attr AND the error
	// message references `status` (so we don't pollute other failures).
	if _, hasStatus := attrs[model.AttrStatus]; hasStatus && strings.Contains(err.Error(), "status") {
		return fmt.Errorf("%w\n  → hint: did you mean \"draft\" or \"approved\"?", err)
	}
	return fmt.Errorf("validating attributes: %w", err)
}

// Normalize validates a schema and checks for built-in redefinition.
// The schema must be valid JSON Schema 2020-12 (in YAML map form).
// It is returned as-is; built-in attrs are injected later by Compile.
func Normalize(raw any) (any, error) {
	m, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("schema must be a YAML map with '$schema' key")
	}

	// Must have $schema to be valid JSON Schema
	if _, has := m["$schema"]; !has {
		return nil, fmt.Errorf("schema must have a '$schema' key (e.g. \"https://json-schema.org/draft/2020-12/schema\")")
	}

	if err := validateKeywordShapes(m); err != nil {
		return nil, err
	}

	// Check for built-in redefinition in properties
	if props, ok := m["properties"].(map[string]any); ok {
		if err := RejectBuiltinRedefinition(props); err != nil {
			return nil, err
		}
	}

	return raw, nil
}

// validateKeywordShapes rejects a schema whose own keywords have the wrong
// JSON type. The tool type-asserts several of them before validation runs
// (ExtractProperties, InjectBuiltins), so a malformed one would otherwise drop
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
		switch v.(type) {
		case map[string]any, []any: // 2020-12 schema, or draft-07 tuple form
		default:
			return fmt.Errorf("items must be an object or an array, got %s", jsonShape(v))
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

// ExtractProperties extracts property order from a raw JSON Schema map.
// Uses the google/jsonschema-go library to parse the schema struct.
// Required fields first (in schema's required order), then optional
// fields alphabetically, then built-in attributes at the end.
func ExtractProperties(schemaRaw any) (propNames []string) {
	m, ok := schemaRaw.(map[string]any)
	if !ok {
		return nil
	}

	var required []string
	if req, ok := m["required"].([]any); ok {
		required = make([]string, 0, len(req))
		for _, r := range req {
			if s, ok := r.(string); ok {
				required = append(required, s)
			}
		}
	}

	optional := make(map[string]bool)
	if props, ok := m["properties"].(map[string]any); ok {
		for k := range props {
			optional[k] = true
		}
	}

	return orderedPropertyNames(required, optional)
}

// Title extracts a human-readable title from a parsed schema.
// Uses "$id — title", "$id", or "title" from the JSON Schema.
func Title(schema any) string {
	if m, ok := schema.(map[string]any); ok {
		id, _ := m["$id"].(string)
		title, _ := m["title"].(string)
		switch {
		case id != "" && title != "":
			return id + " — " + title
		case id != "":
			return id
		case title != "":
			return title
		}
	}
	return ""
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
