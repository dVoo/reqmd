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
	"sort"
	"strings"

	"github.com/dVoo/reqmd/internal/model"
)

// BuiltinAttr describes a single reqmd built-in attribute.
type BuiltinAttr struct {
	Definition map[string]any
	Name       string
}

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
				// are `IMP-<pkg>-<Symbol>-<7hex>` and must be referenceable.
				"pattern": "^([a-z0-9_-]+/)?([A-Z][A-Z0-9]*(-[A-Z0-9]+)*-[A-Z]*[0-9]+|[A-Z][A-Z0-9]*(-[A-Za-z0-9_]+){2,}-[0-9a-f]{7})(~[0-9]+)?$",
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

// RejectBuiltinRedefinition checks a user schema's attrs map for any
// attribute names that are reserved by reqmd. Returns an error listing
// all redefined names, or nil if the schema is clean.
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
