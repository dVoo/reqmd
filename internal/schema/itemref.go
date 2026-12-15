package schema

// JSON Schema `format: item-ref` horizontal links.
//
// An item-ref attribute is an ordinary schema property whose value is a
// requirement reference, using the same grammar as the built-in `trace` item
// pattern. The property may be a scalar string, an array of strings, or sit
// inside nested object properties. Extraction walks the compiled schema so a
// property inherited through allOf/$ref is seen exactly like one declared on the
// document schema itself.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/dVoo/reqmd/internal/model"
	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
)

// ItemRefFormat is the JSON Schema format name that marks a requirement
// reference attribute.
const ItemRefFormat = "item-ref"

var traceRefPattern = regexp.MustCompile(TraceRefPattern)

// validateItemRefFormat is the format assertion for `format: item-ref`:
// non-strings are left to the schema's own type check, strings must match the
// shared trace-ref grammar (optional doc-id prefix and `~N` pin included).
func validateItemRefFormat(v any) error {
	s, ok := v.(string)
	if !ok {
		return nil
	}
	if !traceRefPattern.MatchString(s) {
		return fmt.Errorf("invalid item-ref %q: does not match %s", s, TraceRefPattern)
	}
	return nil
}

// extractItemRefFields collects every item-ref field in a compiled schema,
// sorted deterministically by path. Composition keywords are followed so a base
// template's fields are included; the seen set is the recursion cycle guard.
func extractItemRefFields(root *jsonschema.Schema) []model.ItemRefField {
	found := make(map[string]model.ItemRefField)
	walkItemRefObject(root, nil, make(map[*jsonschema.Schema]bool), found)
	out := make([]model.ItemRefField, 0, len(found))
	for _, f := range found {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return segmentsKey(out[i].Segments) < segmentsKey(out[j].Segments)
	})
	return out
}

func segmentsKey(segments []string) string {
	return strings.Join(segments, "\x00")
}

func walkItemRefObject(sch *jsonschema.Schema, prefix []string, visited map[*jsonschema.Schema]bool, found map[string]model.ItemRefField) {
	if sch == nil || visited[sch] {
		return
	}
	visited[sch] = true
	defer delete(visited, sch)

	names := make([]string, 0, len(sch.Properties))
	for name := range sch.Properties {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		sub := sch.Properties[name]
		segments := append(append([]string(nil), prefix...), name)
		scalar, array := itemRefKinds(sub, make(map[*jsonschema.Schema]bool))
		if scalar || array {
			key := segmentsKey(segments)
			field, exists := found[key]
			if !exists {
				field = model.ItemRefField{Segments: segments, Path: strings.Join(segments, "."), Array: array}
			} else if array {
				field.Array = true
			}
			found[key] = field
		}
		// A nested object property may itself declare item-ref fields through
		// its own properties or composition.
		walkItemRefObject(sub, segments, visited, found)
	}

	// Do not descend into Items2020: an array of objects' nested properties
	// are not projected by model.itemRefValues, so advertising them here would
	// silently skip resolution. Array-of-strings item-refs are captured at the
	// property level by itemRefKinds.
	walkItemRefObject(sch.Ref, prefix, visited, found)
	for _, branches := range [][]*jsonschema.Schema{sch.AllOf, sch.AnyOf, sch.OneOf} {
		for _, sub := range branches {
			walkItemRefObject(sub, prefix, visited, found)
		}
	}
	walkItemRefObject(sch.Then, prefix, visited, found)
	walkItemRefObject(sch.Else, prefix, visited, found)
}

// itemRefKinds reports whether a property schema is itself a scalar item-ref
// (directly or through composition) or an array whose item schema is one.
func itemRefKinds(sch *jsonschema.Schema, seen map[*jsonschema.Schema]bool) (scalar, array bool) {
	if sch == nil || seen[sch] {
		return false, false
	}
	seen[sch] = true
	defer delete(seen, sch)

	if hasItemRefFormat(sch, make(map[*jsonschema.Schema]bool)) {
		scalar = true
	}
	if sch.Items2020 != nil && hasItemRefFormat(sch.Items2020, make(map[*jsonschema.Schema]bool)) {
		array = true
	}
	for _, sub := range []*jsonschema.Schema{sch.Ref, sch.Then, sch.Else} {
		s, a := itemRefKinds(sub, seen)
		scalar = scalar || s
		array = array || a
	}
	for _, branches := range [][]*jsonschema.Schema{sch.AllOf, sch.AnyOf, sch.OneOf} {
		for _, sub := range branches {
			s, a := itemRefKinds(sub, seen)
			scalar = scalar || s
			array = array || a
		}
	}
	return scalar, array
}

// hasItemRefFormat reports whether sch itself (or a schema composed into it)
// carries `format: item-ref`. It does not descend into object properties.
func hasItemRefFormat(sch *jsonschema.Schema, seen map[*jsonschema.Schema]bool) bool {
	if sch == nil || seen[sch] {
		return false
	}
	seen[sch] = true
	defer delete(seen, sch)

	if sch.Format != nil && sch.Format.Name == ItemRefFormat {
		return true
	}
	if hasItemRefFormat(sch.Ref, seen) {
		return true
	}
	for _, branches := range [][]*jsonschema.Schema{sch.AllOf, sch.AnyOf, sch.OneOf} {
		for _, sub := range branches {
			if hasItemRefFormat(sub, seen) {
				return true
			}
		}
	}
	return hasItemRefFormat(sch.Then, seen) || hasItemRefFormat(sch.Else, seen)
}
