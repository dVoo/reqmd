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
// recursing through the object-composition keywords, and projects each property's
// own metadata (type, enum, annotations, items) separately. A node is visited at
// most once per required-context, which is both the precedence rule (a schema
// reached through an optional branch is still walked as required when
// allOf/$ref reaches it) and the cycle guard.
//
// Composition decides which way metadata folds: allOf and $ref apply together,
// so they intersect; anyOf and oneOf are alternatives, so they union. An `if`
// describes a condition and never narrows anything, and because a one-sided
// then/else says nothing about the values the other side allows, then/else only
// contribute metadata when both are present — a one-sided branch contributes its
// property names and nothing else. The distinction matters because a projection
// that states a constraint the schema does not enforce is worse than one that
// states none: `baseline diff` reads the projected types and enums as fact, and
// the column lists (`ls`, CSV, stats, HTML) take the names from the same
// projection. `items` follows the same soundness rule one level down: it is
// projected only when every branch states one, and never when the schema uses
// `prefixItems`, where `items` describes only the elements after the prefix.

import (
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
	// Scoped to this recursion branch: a $defs entry shared by two union
	// branches must be walked for each branch, or the second one looks like a
	// branch that states nothing and the union erases the constraint. The key
	// still guards a cycle, because it is present while the node is on the
	// stack.
	defer delete(visited, key)

	if reqCtx {
		for _, name := range sch.Required {
			required[name] = true
			// A required name need not have a properties entry of its own: the
			// requirement alone declares the attribute, so it belongs in the
			// projection (with nothing stated about its value).
			mergeIntersect(props, name, PropertyInfo{})
		}
	}
	for name, sub := range sch.Properties {
		mergeIntersect(props, name, projectProperty(sub, make(map[*jsonschema.Schema]bool)))
	}

	// Composition keeps the node's own required-context; the optional branches
	// never bind a required list.
	//
	// allOf and $ref apply together with everything else, so they narrow what
	// the projection says about a name.
	walkObject(sch.Ref, reqCtx, props, required, visited)
	for _, sub := range sch.AllOf {
		walkObject(sub, reqCtx, props, required, visited)
	}
	// anyOf and oneOf are alternatives: the projection is the union of what the
	// branches allow, never their intersection. A branch that says nothing about
	// a name leaves it unconstrained, which the union algebra below encodes.
	unionBranches(sch.AnyOf, props, required, visited)
	unionBranches(sch.OneOf, props, required, visited)
	// A condition tests a value; it never restricts it. So `if` only registers
	// the names it mentions (narrowing through it would turn
	// `if: {properties: {kind: {const: safety}}}` into a one-value kind).
	seen := make(map[*jsonschema.Schema]bool)
	registerNames(sch.If, props, seen)
	if sch.If != nil && sch.Then != nil && sch.Else != nil {
		// Two-sided: the value comes from one alternative or the other, so the
		// projection is their union.
		unionBranches([]*jsonschema.Schema{sch.Then, sch.Else}, props, required, visited)
	} else {
		// One-sided: `{if: X, then: A}` also allows every value X does not
		// match, which no branch states. The names stay in the attribute
		// universe; the values stay unconstrained.
		registerNames(sch.Then, props, seen)
		registerNames(sch.Else, props, seen)
	}
	// Not, PatternProperties, $dynamicRef, dependentSchemas/dependentRequired,
	// unevaluatedProperties and propertyNames are deliberately not followed: a
	// negated, pattern-keyed, dynamically resolved, dependency-conditional or
	// after-the-fact schema does not contribute statically enumerable property
	// declarations to the projection, so it adds neither names nor constraints
	// there. --relaxed-filter remains the escape hatch for an attribute one of
	// them declares.
}

// unionBranches folds the union of the given branches' projections into props. A
// branch that does not declare the name contributes no constraint, and the union
// of a constrained and an unconstrained branch is unconstrained: the value may
// come from the branch that allows anything.
func unionBranches(branches []*jsonschema.Schema, props map[string]*PropertyInfo, required map[string]bool, visited map[visitKey]bool) {
	live := make([]*jsonschema.Schema, 0, len(branches))
	for _, sub := range branches {
		if sub != nil {
			live = append(live, sub)
		}
	}
	if len(live) == 0 {
		return
	}
	per := make([]map[string]*PropertyInfo, len(live))
	names := make(map[string]bool)
	for i, sub := range live {
		m := make(map[string]*PropertyInfo)
		walkObject(sub, false, m, required, visited)
		per[i] = m
		for name := range m {
			names[name] = true
		}
	}
	for name := range names {
		list := make([]*PropertyInfo, len(per))
		for i, m := range per {
			list[i] = m[name]
		}
		mergeIntersect(props, name, unionProperty(list))
	}
}

// registerNames adds every property name a subtree mentions to the attribute
// universe without letting it constrain the projection: this is how a condition's
// names participate while its values stay unconstrained.
func registerNames(sch *jsonschema.Schema, props map[string]*PropertyInfo, seen map[*jsonschema.Schema]bool) {
	if sch == nil || seen[sch] {
		return
	}
	seen[sch] = true
	for name := range sch.Properties {
		mergeIntersect(props, name, PropertyInfo{})
	}
	for _, name := range sch.Required {
		mergeIntersect(props, name, PropertyInfo{})
	}
	registerNames(sch.Ref, props, seen)
	for _, sub := range sch.AllOf {
		registerNames(sub, props, seen)
	}
	for _, sub := range sch.AnyOf {
		registerNames(sub, props, seen)
	}
	for _, sub := range sch.OneOf {
		registerNames(sub, props, seen)
	}
	registerNames(sch.If, props, seen)
	registerNames(sch.Then, props, seen)
	registerNames(sch.Else, props, seen)
}

// mergeIntersect folds one property's constraints into the accumulator. A name
// reached through two paths that both apply is constrained by both.
func mergeIntersect(props map[string]*PropertyInfo, name string, p PropertyInfo) {
	cur, ok := props[name]
	if !ok {
		p.Name = name
		props[name] = &p
		return
	}
	*cur = intersectProperty(*cur, p)
}

// projectProperty projects one property's own schema onto its metadata.
//
// The property's own declaration, its allOf branches and its $ref all apply, so
// they intersect; its anyOf/oneOf branches are alternatives, so they union. A
// property-level then/else unions only when the if is two-sided: otherwise the
// unmatched side is unconstrained, and narrowing to the stated branch would
// claim a constraint the schema does not enforce. A property-level `if` itself
// never narrows. The seen set is the cycle guard for a recursive $ref.
func projectProperty(sch *jsonschema.Schema, seen map[*jsonschema.Schema]bool) PropertyInfo {
	if sch == nil || seen[sch] {
		return PropertyInfo{}
	}
	seen[sch] = true
	// Scoped to this recursion branch, for the same reason as walkObject's
	// visited set: a $defs entry shared by sibling union branches must be
	// projected for each of them.
	defer delete(seen, sch)

	out := PropertyInfo{
		Types:       typeList(sch.Types),
		Enum:        enumValues(sch),
		Title:       sch.Title,
		Description: sch.Description,
	}
	if sch.Default != nil {
		out.Default = *sch.Default
	}
	if sch.Items2020 != nil && len(sch.PrefixItems) == 0 {
		// `items` with `prefixItems` describes only the elements after the
		// tuple prefix, so it is not the array's element schema: a
		// prefixItems [integer] + items string accepts [1, "s"], and
		// projecting string as the item type would reject a value the
		// compiled schema accepts. Stating no item type is the safe
		// direction, exactly as one unconstrained union branch is.
		items := projectProperty(sch.Items2020, seen)
		out.Items = &items
	}

	out = intersectProperty(out, projectProperty(sch.Ref, seen))
	for _, sub := range sch.AllOf {
		out = intersectProperty(out, projectProperty(sub, seen))
	}
	for _, branches := range [][]*jsonschema.Schema{sch.AnyOf, sch.OneOf} {
		if union := unionProjection(branches, seen); union != nil {
			out = intersectProperty(out, *union)
		}
	}
	// A property-level `if` is a condition like any other: it never narrows. Its
	// then/else branches are the two sides of that condition, so they union only
	// when both exist — a one-sided then/else leaves the other side
	// unconstrained, and `.Items` follows the same rule (see unionProperty).
	if sch.If != nil && sch.Then != nil && sch.Else != nil {
		if union := unionProjection([]*jsonschema.Schema{sch.Then, sch.Else}, seen); union != nil {
			out = intersectProperty(out, *union)
		}
	}
	return pruneEnum(out)
}

// pruneEnum drops enum values the node's type list forbids. A value the type
// rules out can never be accepted, and the projection is read as fact by
// `baseline diff` and the column lists, so it must not be reported. A
// contradictory composition (empty intersection) states no allowed type at all,
// so it keeps the enum it has.
func pruneEnum(p PropertyInfo) PropertyInfo {
	if len(p.Types) == 0 || p.Enum == nil {
		return p
	}
	kept := make([]any, 0, len(p.Enum))
	for _, v := range p.Enum {
		t, ok := jsonTypeOf(v)
		if !ok {
			continue
		}
		switch {
		case slices.Contains(p.Types, t):
			kept = append(kept, v)
		case t == "number" && slices.Contains(p.Types, "integer") && isInteger(v):
			kept = append(kept, v)
		}
	}
	p.Enum = kept
	return p
}

// unionProjection is the union of the given branches' property projections, nil
// when no branch is present.
func unionProjection(branches []*jsonschema.Schema, seen map[*jsonschema.Schema]bool) *PropertyInfo {
	live := make([]*PropertyInfo, 0, len(branches))
	for _, sub := range branches {
		if sub == nil {
			continue
		}
		p := projectProperty(sub, seen)
		live = append(live, &p)
	}
	if len(live) == 0 {
		return nil
	}
	union := unionProperty(live)
	return &union
}

// typeList renders a schema's `type` as its canonical list, nil when unstated.
func typeList(types *jsonschema.Types) []string {
	if types == nil {
		return nil
	}
	return types.ToStrings()
}

// enumValues is the value set a node's enum and const state, nil when it states
// neither. A const is a one-value enum, and stating both intersects them: a value
// has to be one of the enum's and the const.
func enumValues(sch *jsonschema.Schema) []any {
	enum := sch.Enum
	if enum == nil {
		if sch.Const != nil {
			return []any{*sch.Const}
		}
		return nil
	}
	vals := slices.Clone(enum.Values)
	if sch.Const != nil {
		return intersectEnum(vals, []any{*sch.Const})
	}
	return vals
}

// intersectProperty narrows base by leaf. leaf's unstated fields (nil types,
// nil enum, empty title/description, nil default/items) state nothing, so they
// leave base as it was — that is what makes the zero PropertyInfo the identity of
// this operation and lets registerNames participate without constraining.
func intersectProperty(base, leaf PropertyInfo) PropertyInfo {
	out := base
	if leaf.Types != nil {
		out.Types = intersectTypes(base.Types, leaf.Types)
	}
	if leaf.Enum != nil {
		out.Enum = intersectEnum(base.Enum, leaf.Enum)
	}
	if out.Title == "" {
		out.Title = leaf.Title
	}
	if out.Description == "" {
		out.Description = leaf.Description
	}
	if out.Default == nil && leaf.Default != nil {
		out.Default = leaf.Default
	}
	if leaf.Items != nil {
		items := PropertyInfo{}
		if out.Items != nil {
			items = *out.Items
		}
		merged := intersectProperty(items, *leaf.Items)
		out.Items = &merged
	}
	// The intersection can leave an enum value the narrowed type forbids (an
	// allOf/$ref that states the enum, a leaf that states the type), and the
	// projection is read as fact elsewhere, so prune here as projectProperty
	// does at its own end.
	return pruneEnum(out)
}

// unionProperty is the projection of one name across the branches of a union.
// The branches are the alternatives a value may come from, so a type or enum
// appears only when every branch states one: an unconstrained branch allows
// everything, and intersecting the statements instead would fabricate a
// constraint the schema does not enforce.
//
// Items follows the same rule one level down: an array's element schema appears
// only when every branch states one, and is then the union of those item
// projections. A branch that states no items allows any element, so copying one
// branch's items would claim a constraint the schema does not enforce.
func unionProperty(branches []*PropertyInfo) PropertyInfo {
	out := PropertyInfo{}
	typesStated, enumStated, itemsStated := true, true, true
	var items []*PropertyInfo
	var first *PropertyInfo
	for _, p := range branches {
		if p == nil {
			typesStated, enumStated, itemsStated = false, false, false
			continue
		}
		if first == nil {
			first = p
		}
		if p.Types == nil {
			typesStated = false
		} else {
			out.Types = unionTypes(out.Types, p.Types)
		}
		if p.Enum == nil {
			enumStated = false
		} else {
			out.Enum = unionEnum(out.Enum, p.Enum)
		}
		if p.Items == nil {
			itemsStated = false
		} else {
			items = append(items, p.Items)
		}
	}
	if !typesStated {
		out.Types = nil
	}
	if !enumStated {
		out.Enum = nil
	}
	if itemsStated && len(items) > 0 {
		union := unionProperty(items)
		out.Items = &union
	}
	if first != nil {
		out.Title, out.Description = first.Title, first.Description
		out.Default = first.Default
	}
	return out
}

// intersectTypes narrows the accumulated types to those the node also allows,
// keeping the first declaration's canonical order. integer is a subset of number,
// so number ∩ integer = integer. An empty result stays an empty, non-nil list:
// a contradictory composition is visible as "no common type" rather than quietly
// becoming an unconstrained one.
func intersectTypes(base, leaf []string) []string {
	if base == nil {
		return slices.Clone(leaf)
	}
	if leaf == nil {
		return slices.Clone(base)
	}
	out := make([]string, 0, len(base))
	seen := make(map[string]bool, len(base))
	for _, t := range base {
		switch {
		case slices.Contains(leaf, t):
		case t == "number" && slices.Contains(leaf, "integer"):
			t = "integer"
		case t == "integer" && slices.Contains(leaf, "number"):
			t = "integer"
		default:
			continue
		}
		// Two branches may name the same narrowed type (integer ∩ number and
		// number ∩ integer both end as integer), so the result is a set.
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

// unionTypes returns the types either side allows, in first-declaration order.
// integer is a subset of number, so their union is number.
func unionTypes(base, leaf []string) []string {
	out := slices.Clone(base)
	for _, t := range leaf {
		if slices.Contains(out, t) {
			continue
		}
		switch {
		case t == "number" && slices.Contains(out, "integer"):
			for i, have := range out {
				if have == "integer" {
					out[i] = "number"
					break
				}
			}
		case t == "integer" && slices.Contains(out, "number"):
		default:
			out = append(out, t)
		}
	}
	return out
}

// intersectEnum narrows the accumulated enum to the values the node also
// accepts, keeping the order of the declaration that came first.
func intersectEnum(base, leaf []any) []any {
	if base == nil {
		return slices.Clone(leaf)
	}
	out := make([]any, 0, len(base))
	for _, v := range base {
		if slices.ContainsFunc(leaf, func(w any) bool { return JSONEqual(v, w) }) {
			out = append(out, v)
		}
	}
	return out
}

// unionEnum returns the values either side allows, in first-declaration order.
func unionEnum(base, leaf []any) []any {
	out := slices.Clone(base)
	for _, v := range leaf {
		if !slices.ContainsFunc(out, func(w any) bool { return JSONEqual(v, w) }) {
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
