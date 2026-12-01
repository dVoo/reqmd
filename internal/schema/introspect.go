package schema

// Property introspection over the compiled schema AST.
//
// The projection is the document's attribute universe, so it has to see through
// everything a schema.yaml may use to compose its properties: allOf, $ref into
// a vendored base schema, and the optional branches. It is read from the
// library's compiled tree rather than the raw YAML map, because that is the only
// place a $ref has already been followed.
//
// The walk is object-level: it collects property names and required names,
// recursing through the object-composition keywords, and merges each property's
// own metadata (type, enum, annotations, items) separately. A node is visited at
// most once per required-context, which is both the precedence rule (a schema
// reached through an optional branch is still walked as required when
// allOf/$ref reaches it) and the cycle guard.

import (
	"reflect"
	"slices"
	"sort"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
)

// PropertyInfo describes one schema property for introspection: the projection
// the attribute universe and the reporters read.
type PropertyInfo struct {
	Name        string
	Types       []string
	Enum        []any
	Title       string
	Description string
	Default     any
	// Items describes the items schema of an array property. It carries that
	// schema's own metadata and Name is empty: an item is not a property.
	Items    *PropertyInfo
	Required bool
	BuiltIn  bool
}

// visitKey identifies one object-level visit. reqCtx is a separate dimension
// because a schema first reached through an optional branch must still be walked
// as required when allOf/$ref reaches it, and because that is what makes a
// cyclic $ref terminate.
type visitKey struct {
	sch    *jsonschema.Schema
	reqCtx bool
}

// builtinNames is the set of injected built-in attribute names.
var builtinNames = func() map[string]bool {
	m := make(map[string]bool, len(builtinDefs))
	for _, a := range builtinDefs {
		m[a.Name] = true
	}
	return m
}()

// extractProperties projects the compiled schema onto its property list.
//
// The order is deterministic and authored-first: the document's own property
// keys in the order the schema file wrote them, then the names only a composed
// schema contributes, alphabetically, then the built-in attributes in their
// display order.
func extractProperties(root *jsonschema.Schema, authored []string) []PropertyInfo {
	props := make(map[string]*PropertyInfo)
	required := make(map[string]bool)
	walkObject(root, true, props, required, make(map[visitKey]bool))

	out := make([]PropertyInfo, 0, len(props))
	seen := make(map[string]bool, len(props))
	add := func(name string) {
		p, ok := props[name]
		if !ok || seen[name] {
			return
		}
		seen[name] = true
		p.Required = required[name]
		p.BuiltIn = builtinNames[name]
		out = append(out, *p)
	}

	for _, name := range authored {
		add(name)
	}
	inherited := make([]string, 0, len(props))
	for name := range props {
		if !seen[name] && !builtinNames[name] {
			inherited = append(inherited, name)
		}
	}
	sort.Strings(inherited)
	for _, name := range inherited {
		add(name)
	}
	for _, def := range builtinDefs {
		add(def.Name)
	}
	return out
}

// walkObject collects the property names and required names of one schema node
// and of everything composed into it. reqCtx is true when the node is reached
// through allOf/$ref of a node that applies to every requirement, which is what
// makes its `required` list bind.
func walkObject(sch *jsonschema.Schema, reqCtx bool, props map[string]*PropertyInfo, required map[string]bool, visited map[visitKey]bool) {
	if sch == nil {
		return
	}
	key := visitKey{sch: sch, reqCtx: reqCtx}
	if visited[key] {
		return
	}
	visited[key] = true

	if reqCtx {
		for _, name := range sch.Required {
			required[name] = true
		}
	}
	for name, sub := range sch.Properties {
		p, ok := props[name]
		if !ok {
			p = &PropertyInfo{Name: name}
			props[name] = p
		}
		mergeProperty(p, sub, make(map[*jsonschema.Schema]bool))
	}

	// Composition keeps the node's own required-context; the optional branches
	// never bind a required list.
	walkObject(sch.Ref, reqCtx, props, required, visited)
	for _, sub := range sch.AllOf {
		walkObject(sub, reqCtx, props, required, visited)
	}
	for _, sub := range sch.AnyOf {
		walkObject(sub, false, props, required, visited)
	}
	for _, sub := range sch.OneOf {
		walkObject(sub, false, props, required, visited)
	}
	walkObject(sch.If, false, props, required, visited)
	walkObject(sch.Then, false, props, required, visited)
	walkObject(sch.Else, false, props, required, visited)
	// Not, PatternProperties and $dynamicRef are deliberately not followed: a
	// negated or pattern-keyed schema cannot name the document's attributes, and
	// --relaxed-filter is the escape hatch for the rest.
}

// mergeProperty accumulates the metadata of one property across every schema
// node that declares it. The outermost declaration comes first, so it wins where
// a value is not narrowed (title, description, default) and its order is kept.
func mergeProperty(p *PropertyInfo, sub *jsonschema.Schema, seen map[*jsonschema.Schema]bool) {
	if sub == nil || seen[sub] {
		return
	}
	seen[sub] = true

	if sub.Types != nil {
		p.Types = intersectTypes(p.Types, sub.Types.ToStrings())
	}
	if sub.Enum != nil {
		p.Enum = intersectEnum(p.Enum, sub.Enum.Values)
	}
	if sub.Const != nil {
		p.Enum = intersectEnum(p.Enum, []any{*sub.Const})
	}
	if p.Title == "" {
		p.Title = sub.Title
	}
	if p.Description == "" {
		p.Description = sub.Description
	}
	if p.Default == nil && sub.Default != nil {
		p.Default = *sub.Default
	}
	if sub.Items2020 != nil {
		if p.Items == nil {
			p.Items = &PropertyInfo{}
		}
		mergeProperty(p.Items, sub.Items2020, seen)
	}

	mergeProperty(p, sub.Ref, seen)
	for _, s := range sub.AllOf {
		mergeProperty(p, s, seen)
	}
	for _, s := range sub.AnyOf {
		mergeProperty(p, s, seen)
	}
	for _, s := range sub.OneOf {
		mergeProperty(p, s, seen)
	}
}

// intersectTypes narrows the accumulated types to those the node also allows. A
// node that omits `type` does not narrow, and the first declaration's canonical
// order is kept.
func intersectTypes(base, leaf []string) []string {
	if base == nil {
		return slices.Clone(leaf)
	}
	out := make([]string, 0, len(base))
	for _, t := range base {
		if slices.Contains(leaf, t) {
			out = append(out, t)
		}
	}
	return out
}

// intersectEnum narrows the accumulated enum to the values the node also
// accepts, keeping the order of the declaration that came first: the document's
// own leaf declaration. A Const is a one-value enum.
func intersectEnum(base, leaf []any) []any {
	if base == nil {
		return slices.Clone(leaf)
	}
	out := make([]any, 0, len(base))
	for _, v := range base {
		if slices.ContainsFunc(leaf, func(w any) bool { return reflect.DeepEqual(v, w) }) {
			out = append(out, v)
		}
	}
	return out
}

// schemaTitle renders a schema's `$id`/`title` spelling: both when it has both,
// because "$id — title" is what names a document that declares only an id.
func schemaTitle(m map[string]any) string {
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
	return ""
}

// Projection renders the compiled property projection as the comparable map the
// baseline diff inspects: one `properties` entry per attribute, carrying its
// types, its enum, whether it is required and, for an array, the items schema.
// A field that says nothing (no type, no enum, not required) is omitted, so a
// delta line names only what actually changed.
//
// The compiled schema is the only place a composed attribute exists, so a change
// confined to a vendored base is a schema change here while the raw schema.yaml
// says nothing.
func Projection(c *Compiled) map[string]any {
	if c == nil {
		return nil
	}
	props := make(map[string]any, len(c.Props))
	for _, p := range c.Props {
		props[p.Name] = propertyProjection(p)
	}
	return map[string]any{"properties": props}
}

// propertyProjection reduces one property to the comparable fields.
func propertyProjection(p PropertyInfo) map[string]any {
	out := map[string]any{}
	if len(p.Types) > 0 {
		out["type"] = p.Types
	}
	if len(p.Enum) > 0 {
		out["enum"] = p.Enum
	}
	if p.Required {
		out["required"] = true
	}
	if p.Items != nil {
		out["items"] = propertyProjection(*p.Items)
	}
	return out
}
