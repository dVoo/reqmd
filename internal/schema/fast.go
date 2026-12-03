package schema

// Accept-only fast path over the compiled JSON Schema.
//
// Pass 1 validation is a hot loop on a clean corpus: every requirement is
// valid, and the library rebuilds its validator state on every call.
// fastValidator answers "does this schema certainly accept these attrs?" for a
// strict subset of JSON Schema. accept returning true is a proof that the
// library would return nil, so the caller may skip it; false only means "not
// proven" and the library still runs.
//
// Eligibility is a whitelist over the exported fields of jsonschema.Schema (see
// fastRootFields/fastPropFields): a schema using any keyword outside it — $ref,
// allOf, anyOf, oneOf, not, if/then/else, unevaluatedProperties,
// patternProperties, a `format` key, … — is disqualified at Compile time and
// uses the library for every call. The fast path only ever reads values
// Normalize has already reduced to the JSON type set, so its type switch is
// total.

import (
	"fmt"
	"math"
	"math/big"
	"reflect"
	"unicode/utf8"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
)

// fastValidator is a compiled accept-only projection of one schema.
type fastValidator struct {
	props    map[string]*fastSchema
	required []string
	denyAddl bool // additionalProperties: false
}

// fastSchema is the projection of a property subschema: a scalar, or an array
// of scalars.
type fastSchema struct {
	minItems, maxItems *int
	minLen, maxLen     *int
	minimum, maximum   *big.Rat
	exclMin, exclMax   *big.Rat
	items              *fastSchema
	pattern            jsonschema.Regexp
	typ                string // `type`, empty when the keyword is absent
	enum               []any  // scalar members, nil when the keyword is absent
	constVal           any
	hasConst           bool
}

// fastRootFields are the only schema fields the root may set. Anything else (a
// validation keyword the fast path does not implement, or a keyword field added
// by a future library version) disqualifies the schema.
var fastRootFields = map[string]struct{}{
	"ID": {}, "DraftVersion": {}, "Location": {},
	"Title": {}, "Description": {}, "Comment": {}, "Default": {},
	"Deprecated": {}, "ReadOnly": {}, "WriteOnly": {}, "Examples": {},
	"Types": {}, "Required": {}, "Properties": {}, "AdditionalProperties": {},
}

// fastPropFields are the only fields a property subschema may set.
var fastPropFields = map[string]struct{}{
	"DraftVersion": {}, "Location": {}, "Bool": {},
	"Comment": {}, "Default": {},
	"Title": {}, "Description": {}, "Deprecated": {}, "ReadOnly": {}, "WriteOnly": {}, "Examples": {},
	"Types": {}, "Enum": {}, "Const": {},
	"Minimum": {}, "Maximum": {}, "ExclusiveMinimum": {}, "ExclusiveMaximum": {},
	"MinLength": {}, "MaxLength": {}, "Pattern": {},
	"Items2020": {}, "MinItems": {}, "MaxItems": {},
}

// buildFastValidator projects a compiled schema, or returns nil when any part of
// it is outside the whitelist. A nil result means "always use the library".
// raw is the normalized schema the compiled one came from, read only for the
// `format` key: the compiler leaves Format nil for a format name it does not
// know, so the compiled tree alone cannot tell that the keyword is there.
func buildFastValidator(sch *jsonschema.Schema, raw map[string]any) *fastValidator {
	if sch == nil || sch.DraftVersion != draft2020 || !fastFieldsOK(sch, fastRootFields) {
		return nil
	}
	if hasFormatKeyword(raw) {
		return nil
	}
	if typ, ok := fastTypeName(sch.Types); !ok || typ != "object" {
		return nil
	}
	denyAddl, ok := fastAdditionalProperties(sch.AdditionalProperties)
	if !ok {
		return nil
	}
	f := &fastValidator{
		required: sch.Required,
		denyAddl: denyAddl,
		props:    make(map[string]*fastSchema, len(sch.Properties)),
	}
	for name, sub := range sch.Properties {
		fs, ok := buildFastSchema(sub, true)
		if !ok {
			return nil
		}
		f.props[name] = fs
	}
	return f
}

// hasFormatKeyword reports whether a `format` key appears anywhere in the
// schema. Format assertions are the library's business, so a schema that asks
// for one is never fast-pathed — whatever the format name.
func hasFormatKeyword(v any) bool {
	switch v := v.(type) {
	case map[string]any:
		if _, ok := v["format"]; ok {
			return true
		}
		for key, sub := range v {
			if key == "properties" {
				// The keys of a properties map are attribute names, not
				// keywords: an attribute named `format` asserts nothing.
				if props, ok := sub.(map[string]any); ok {
					for _, prop := range props {
						if hasFormatKeyword(prop) {
							return true
						}
					}
					continue
				}
			}
			if hasFormatKeyword(sub) {
				return true
			}
		}
	case []any:
		for _, item := range v {
			if hasFormatKeyword(item) {
				return true
			}
		}
	}
	return false
}

// fastAdditionalProperties classifies additionalProperties. The absent form,
// `true`/`false`, and the compiled `{}`/`false` subschema (which the library
// represents as a boolean schema) are handled; a real subschema is out of scope.
func fastAdditionalProperties(addl any) (deny, ok bool) {
	switch a := addl.(type) {
	case nil:
		return false, true
	case bool:
		return !a, true
	case *jsonschema.Schema:
		if a != nil && a.Bool != nil {
			return !*a.Bool, true
		}
	}
	return false, false
}

// buildFastSchema projects one property subschema. allowItems is false for the
// item schema itself, so arrays of scalars stay the only nesting.
func buildFastSchema(sch *jsonschema.Schema, allowItems bool) (*fastSchema, bool) {
	// A subschema inherits the root's dialect, but a resource may switch
	// dialects at any depth, so the property is checked as the root is.
	if sch == nil || sch.DraftVersion != draft2020 || !fastFieldsOK(sch, fastPropFields) {
		return nil, false
	}
	if sch.Bool != nil {
		// An empty subschema compiles to the boolean `true` schema, which
		// accepts every instance. The `false` schema is not modelled.
		return &fastSchema{}, *sch.Bool
	}
	typ, ok := fastTypeName(sch.Types)
	if !ok || typ != "" && !fastScalarTypes[typ] {
		return nil, false
	}
	if sch.Items2020 != nil && !allowItems {
		return nil, false
	}
	fs := &fastSchema{
		typ:      typ,
		minLen:   sch.MinLength,
		maxLen:   sch.MaxLength,
		minItems: sch.MinItems,
		maxItems: sch.MaxItems,
		pattern:  sch.Pattern,
		minimum:  sch.Minimum,
		maximum:  sch.Maximum,
		exclMin:  sch.ExclusiveMinimum,
		exclMax:  sch.ExclusiveMaximum,
	}
	if sch.Enum != nil {
		// Only scalar members: array/object literals would need the library's
		// structural equality.
		for _, m := range sch.Enum.Values {
			if !fastScalarValue(m) {
				return nil, false
			}
		}
		fs.enum = sch.Enum.Values
	}
	if sch.Const != nil {
		if !fastScalarValue(*sch.Const) {
			return nil, false
		}
		fs.hasConst, fs.constVal = true, *sch.Const
	}
	if sch.Items2020 != nil {
		items, ok := buildFastSchema(sch.Items2020, false)
		if !ok {
			return nil, false
		}
		fs.items = items
	}
	return fs, true
}

// fastScalarTypes are the type names a property subschema may declare.
var fastScalarTypes = map[string]bool{
	"string": true, "integer": true, "number": true,
	"boolean": true, "array": true, "null": true,
}

// fastTypeName returns the single declared type, "" when the keyword is absent.
// ok is false for a multi-type schema, which the fast path does not model.
func fastTypeName(types *jsonschema.Types) (name string, ok bool) {
	if types == nil || types.IsEmpty() {
		return "", true
	}
	if names := types.ToStrings(); len(names) == 1 {
		return names[0], true
	}
	return "", false
}

// fastScalarValue reports whether a schema literal is a scalar the fast path can
// compare on its own.
func fastScalarValue(v any) bool {
	switch v.(type) {
	case nil, string, bool,
		float32, float64, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return true
	}
	return false
}

// fastFieldsOK reports whether sch sets no exported field outside allowed.
// Unexported fields are the compiler's own bookkeeping — the resource a schema
// belongs to, the evaluated-flags — and are never keywords, so they are skipped.
func fastFieldsOK(sch *jsonschema.Schema, allowed map[string]struct{}) bool {
	v := reflect.ValueOf(sch).Elem()
	t := v.Type()
	for i := range t.NumField() {
		field := t.Field(i)
		if field.PkgPath != "" { // unexported
			continue
		}
		if _, ok := allowed[field.Name]; ok {
			continue
		}
		if !v.Field(i).IsZero() {
			return false
		}
	}
	return true
}

// accept reports true only when the schema certainly accepts attrs.
func (f *fastValidator) accept(attrs map[string]any) bool {
	for _, name := range f.required {
		if _, ok := attrs[name]; !ok {
			return false
		}
	}
	for key, val := range attrs {
		p, ok := f.props[key]
		if !ok {
			if f.denyAddl {
				return false
			}
			continue
		}
		if !p.accept(val) {
			return false
		}
	}
	return true
}

// accept reports true only when p certainly accepts v.
func (p *fastSchema) accept(v any) bool {
	typ, ok := jsonTypeOf(v)
	if !ok {
		return false
	}
	if p.typ != "" && !typeMatches(v, typ, p.typ) {
		return false
	}
	if p.hasConst && !jsonEqual(p.constVal, v) {
		return false
	}
	if p.enum != nil {
		found := false
		for _, member := range p.enum {
			if jsonEqual(member, v) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	switch typ {
	case "string":
		return p.acceptString(v.(string))
	case "number":
		return p.acceptNumber(v)
	case "array":
		return p.acceptArray(v.([]any))
	}
	return true
}

// acceptString applies the string keywords, which the library only consults for
// string instances. Length is counted in runes, as there.
func (p *fastSchema) acceptString(s string) bool {
	if p.minLen != nil || p.maxLen != nil {
		if n := utf8.RuneCountInString(s); p.minLen != nil && n < *p.minLen || p.maxLen != nil && n > *p.maxLen {
			return false
		}
	}
	return p.pattern == nil || p.pattern.MatchString(s)
}

// acceptNumber applies the numeric keywords, which the library only consults for
// number instances.
func (p *fastSchema) acceptNumber(v any) bool {
	if p.minimum == nil && p.maximum == nil && p.exclMin == nil && p.exclMax == nil {
		return true
	}
	rat, ok := numberRat(v)
	if !ok {
		return false
	}
	if p.minimum != nil && rat.Cmp(p.minimum) < 0 {
		return false
	}
	if p.maximum != nil && rat.Cmp(p.maximum) > 0 {
		return false
	}
	if p.exclMin != nil && rat.Cmp(p.exclMin) <= 0 {
		return false
	}
	if p.exclMax != nil && rat.Cmp(p.exclMax) >= 0 {
		return false
	}
	return true
}

// acceptArray applies the array keywords, which the library only consults for
// array instances.
func (p *fastSchema) acceptArray(items []any) bool {
	if p.minItems != nil && len(items) < *p.minItems || p.maxItems != nil && len(items) > *p.maxItems {
		return false
	}
	if p.items != nil {
		for _, item := range items {
			if !p.items.accept(item) {
				return false
			}
		}
	}
	return true
}

// jsonTypeOf names the JSON type of v exactly as the library's typeOf does. ok
// is false for the values it treats as invalid JSON — NaN, ±Inf and every Go
// type outside the JSON set — so the fast path never accepts one.
func jsonTypeOf(v any) (string, bool) {
	switch n := v.(type) {
	case nil:
		return "null", true
	case bool:
		return "boolean", true
	case string:
		return "string", true
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return "", false
		}
		return "number", true
	case float32:
		if math.IsNaN(float64(n)) || math.IsInf(float64(n), 0) {
			return "", false
		}
		return "number", true
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return "number", true
	case []any:
		return "array", true
	case map[string]any:
		return "object", true
	}
	return "", false
}

// typeMatches mirrors the library's type check: every number is a "number", and
// an "integer" additionally requires a mathematically integral value.
func typeMatches(v any, got, want string) bool {
	if got == want {
		return true
	}
	return want == "integer" && got == "number" && isInteger(v)
}

// isInteger reports whether v is a number with no fractional part, decided the
// way the library decides it: through an exact rational built from the decimal
// form of the value.
func isInteger(v any) bool {
	rat, ok := numberRat(v)
	return ok && rat.IsInt()
}

// numberRat converts an instance or schema number to the exact rational the
// library compares with, built from its decimal form as there. ok is false for a
// non-number, which leaves the numeric keywords inapplicable.
func numberRat(v any) (*big.Rat, bool) {
	switch v.(type) {
	case float32, float64, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
	default:
		return nil, false
	}
	rat, ok := new(big.Rat).SetString(fmt.Sprint(v))
	return rat, ok
}

// JSONEqual reports whether two JSON values are equal in the library's sense:
// numbers compare by mathematical value (1, 1.0 and int64(1) are one value),
// arrays and objects element by element, everything else by type and value.
// Schema enums and projected types are compared with it, so one number spelled
// by YAML and by JSON does not read as a change.
func JSONEqual(a, b any) bool {
	switch x := a.(type) {
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !JSONEqual(x[i], y[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k, xv := range x {
			yv, ok := y[k]
			if !ok || !JSONEqual(xv, yv) {
				return false
			}
		}
		return true
	}
	return jsonEqual(a, b)
}

// jsonEqual reports whether v equals the schema literal, in the library's
// equality sense: numbers compare by mathematical value (1, 1.0 and int64(1) are
// one value), everything else by type and value.
func jsonEqual(literal, v any) bool {
	switch lit := literal.(type) {
	case nil:
		return v == nil
	case bool:
		b, ok := v.(bool)
		return ok && b == lit
	case string:
		s, ok := v.(string)
		return ok && s == lit
	}
	l, ok := numberRat(literal)
	if !ok {
		return false
	}
	r, ok := numberRat(v)
	return ok && l.Cmp(r) == 0
}
