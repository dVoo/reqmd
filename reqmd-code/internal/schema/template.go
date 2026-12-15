// Package schema loads the canonical reqmd-code document schema template
// (standard_schema.yaml) and projects it into the exchange document metadata
// that every generated document carries.
//
// standard_schema.yaml is the single source of truth for the reqmd-block
// properties reqmd-code emits; reqmd-import re-renders it as each document's
// schema.yaml, so there is no second copy to drift.
package schema

import (
	_ "embed"
	"fmt"

	"github.com/dVoo/reqmd/reqmd-import/exchange"

	"gopkg.in/yaml.v3"
)

//go:embed standard_schema.yaml
var standardSchema string

// Document returns the document metadata — title, attr properties and the
// x-reqmd block — read from standard_schema.yaml. Callers override Key, Dir,
// File, Title and the ID prefix per document.
func Document() (exchange.Document, error) {
	var raw map[string]any
	if err := yaml.Unmarshal([]byte(standardSchema), &raw); err != nil {
		return exchange.Document{}, fmt.Errorf("parse standard schema: %w", err)
	}

	d := exchange.Document{
		Title:  asString(raw["title"]),
		XReqmd: &exchange.XReqmd{},
	}
	if props, ok := raw["properties"].(map[string]any); ok {
		d.Properties = props
	}
	if required, ok := raw["required"].([]any); ok {
		for _, v := range required {
			if s, ok := v.(string); ok {
				d.Required = append(d.Required, s)
			}
		}
	}
	if x, ok := raw["x-reqmd"].(map[string]any); ok {
		d.XReqmd.Type = asString(x["type"])
		d.XReqmd.IDPrefix = asString(x["id-prefix"])
		if up, ok := x["upstream"]; ok {
			d.XReqmd.Upstream = asStrings(up)
		}
		// A declared requires-trace-from survives the projection, including
		// the empty list: that is the document-wide opt-out, and collapsing
		// it to "not declared" would re-enable the generic boundary checks.
		if rtf, ok := x["requires-trace-from"]; ok {
			list := asStrings(rtf)
			if list == nil {
				list = []string{}
			}
			d.XReqmd.RequiresTraceFrom = &list
		}
	}
	return d, nil
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func asStrings(v any) []string {
	switch items := v.(type) {
	case []string:
		return append([]string(nil), items...)
	case []any:
		out := make([]string, 0, len(items))
		for _, it := range items {
			if s, ok := it.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
