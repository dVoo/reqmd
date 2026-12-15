// Package schema — built-in attribute definitions.
//
// reqmd reserves a set of attribute names that have tool-level meaning:
// trace, disposition, disposition-reason, requires-trace-from, version, status.
// These attributes are always valid in any reqmd block — they are injected
// into every schema before JSON Schema validation runs. Users must not
// redefine them in schema.yaml.
package schema

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// BuiltinAttr describes a single reqmd built-in attribute.
type BuiltinAttr struct {
	Definition map[string]any
	Name       string
}

// TraceRefPattern is the one reference grammar shared by the built-in `trace`
// item pattern and the `format: item-ref` validator: an optional document-id
// prefix, an authored or generated requirement ID, and an optional `~N` pin.
const TraceRefPattern = `^([a-z0-9_-]+/)?([A-Z][A-Z0-9]*(-[A-Z0-9]+)*-[A-Z]*[0-9]+|[A-Z][A-Z0-9]*(-[A-Za-z0-9_]+){2,}-[0-9a-f]{7})(~[0-9]+)?$`

// builtinDefs is the canonical list of all reqmd built-in attributes.
//
// Order defines the display order: trace first (most common), then the
// remaining attributes in the order they were added to the tool.
var builtinDefs = []BuiltinAttr{
	{
		Name: model.AttrTrace,
		Definition: map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "string",
				// Two branches: authored IDs keep the strict uppercase shape (a
				// typo stays a Pass-1 error), while generated source-proxy IDs
				// are `<id-prefix><pkg>-<Symbol>-<7hex>` and must be referenceable.
				"pattern": TraceRefPattern,
			},
			"description": "Upstream requirement ID references for traceability",
		},
	},
	{
		Name: model.AttrDisposition,
		Definition: map[string]any{
			"type":        "string",
			"enum":        []any{"implemented", "deferred", "rejected"},
			"description": "How this requirement's intent is addressed downstream",
		},
	},
	{
		Name: model.AttrDispositionReason,
		Definition: map[string]any{
			"type":        "string",
			"description": "Required when disposition is not 'implemented' — explains why",
		},
	},
	{
		Name: model.AttrRequiresTraceFrom,
		Definition: map[string]any{
			"type": "array",
			"items": map[string]any{
				"type":    "string",
				"pattern": TokenPattern,
			},
			"description": "Coverage expectations — which downstream document levels or document-ids are expected to trace to this requirement",
		},
	},
	{
		Name: model.AttrVersion,
		Definition: map[string]any{
			"type":        "integer",
			"description": "Version number — bumped on substantive changes to the requirement statement or rationale",
		},
	},
	{
		Name: model.AttrStatus,
		Definition: map[string]any{
			"type":        "string",
			"enum":        []any{model.StatusDraft, model.StatusApproved},
			"description": "Approval lifecycle. Default: approved. Only 'approved' satisfies traceability coverage.",
		},
	},
}

// IsBuiltin returns true if name is a reserved reqmd built-in attribute.
func IsBuiltin(name string) bool {
	for _, a := range builtinDefs {
		if a.Name == name {
			return true
		}
	}
	return false
}

// RejectBuiltinRedefinition checks a document schema's own properties map for
// attribute names that are reserved by reqmd. Returns an error listing
// all redefined names, or nil if the schema is clean. Built-ins declared by a
// composed subschema are caught by rejectRootBuiltins once the schema compiles.
func RejectBuiltinRedefinition(attrs map[string]any) error {
	var bad []string
	for key := range attrs {
		if IsBuiltin(key) {
			bad = append(bad, key)
		}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		return fmt.Errorf("reserved built-in attribute(s) must not appear in schema.yaml: %s; reqmd injects these automatically", strings.Join(bad, ", "))
	}
	return nil
}

// rejectRootBuiltins rejects a reserved reqmd built-in declared by any object
// subschema the document root is composed of: its allOf/anyOf/oneOf branches,
// its dependentSchemas partitions, its then/else parts, and the $ref and
// $dynamicRef targets those resolve to. Only the root object's attribute
// namespace is reserved — an object schema nested below a property may name an
// attribute `status` or `version` without redefining the built-in.
//
// An `if` subschema is a condition, not an assertion: it cannot narrow the
// injected built-in, so naming `status` there (or in the $ref it names)
// expresses `if status is approved, then …` — the most plausible conditional
// in a reqmd tree, and a legal one. Its own properties and references are
// therefore walked as non-binding; a node reached through it is still checked
// when a binding path reaches that same node.
//
// The root's own properties are skipped: InjectBuiltins put the built-ins
// there, and a user declaration at that level is already a Normalize error. So
// the root's properties are never checked, while everything it composes (its
// $ref included) is binding. A $ref back to the root is pre-marked as seen, so
// it cannot report the injected definitions as a redefinition.
func rejectRootBuiltins(sch *jsonschema.Schema) error {
	var bad []string
	// seen is keyed by the node and whether this path asserts the node: a node
	// first reached as a condition is still a redefinition when a binding path
	// reaches it later. The binding entry for the root is pre-marked.
	type walkKey struct {
		schema  *jsonschema.Schema
		binding bool
	}
	seen := map[walkKey]bool{{schema: sch, binding: true}: true}
	var walk func(*jsonschema.Schema, bool)
	// walkChildren visits every subschema that applies to the same instance.
	// Everything a node composes is as binding as the node itself — including
	// the applicators that compose in place (allOf/anyOf/oneOf,
	// dependentSchemas, then/else), so a compound condition under `if` stays a
	// condition instead of turning back into an assertion. Only an `if`
	// subschema is a condition, never binding.
	walkChildren := func(s *jsonschema.Schema, binding bool) {
		walk(s.Ref, binding)
		if s.DynamicRef != nil {
			walk(s.DynamicRef.Ref, binding)
		}
		for _, sub := range slices.Concat(s.AllOf, s.AnyOf, s.OneOf) {
			walk(sub, binding)
		}
		for _, sub := range s.DependentSchemas {
			walk(sub, binding)
		}
		walk(s.If, false)
		walk(s.Then, binding)
		walk(s.Else, binding)
	}
	walk = func(s *jsonschema.Schema, binding bool) {
		key := walkKey{schema: s, binding: binding}
		if s == nil || seen[key] {
			return
		}
		seen[key] = true
		if binding {
			for name := range s.Properties {
				if IsBuiltin(name) {
					bad = append(bad, name)
				}
			}
		}
		walkChildren(s, binding)
	}
	walkChildren(sch, true)
	if len(bad) == 0 {
		return nil
	}
	sort.Strings(bad)
	return fmt.Errorf("reserved built-in attribute(s) must not appear in schema.yaml: %s; reqmd injects these automatically", strings.Join(slices.Compact(bad), ", "))
}

// InjectBuiltins adds all built-in property definitions to the given
// JSON Schema map's "properties" field, creating it if needed.
// It does not modify the schema's "required" list — built-ins are
// always optional. Each definition is copied, so later schema-specific
// edits (see applyStatusAdditions) cannot mutate builtinDefs.
//
// Must be called after Normalize and before Compile (JSON marshal).
func InjectBuiltins(schema map[string]any) {
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		if _, present := schema["properties"]; present {
			// A malformed properties value is a Normalize error; replacing it
			// with built-ins only would silently disable all attribute validation.
			return
		}
		props = make(map[string]any)
		schema["properties"] = props
	}
	for _, a := range builtinDefs {
		props[a.Name] = maps.Clone(a.Definition)
	}
}
