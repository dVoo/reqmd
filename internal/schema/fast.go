package schema

// Accept-only fast path over the compiled JSON Schema.
//
// Pass 1 validation is a hot loop on a clean corpus: every requirement is
// valid, and the library's reflect-based validator rebuilds its state per call.
// fastValidator answers "does this schema certainly accept these attrs?" for a
// strict subset of JSON Schema. accept returning true is a proof that the
// library would return nil, so the caller may skip it; false only means "not
// proven" and the library still runs, which keeps every rejection and its
// message byte-identical.
//
// Eligibility is a whitelist (see fastRootFields/fastPropFields): a schema
// using any keyword outside it, or any Go value the fast path does not model,
// is disqualified at Compile time and uses the library for every call.

import (
	"math"
	"reflect"
	"regexp"
	"unicode/utf8"

	jsonschema "github.com/google/jsonschema-go/jsonschema"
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
	minimum, maximum   *float64
	exclMin, exclMax   *float64
	items              *fastSchema
	pattern            *regexp.Regexp
	typ                string // `type`, empty when the keyword is absent
	enum               []any  // scalar members, nil when the keyword is absent
	constVal           any
	hasConst           bool
}

// fastRootFields are the only jsonschema.Schema fields the root may set.
// Anything else (a validation keyword the fast path does not implement, or a
// field added by a future library version) disqualifies the schema.
var fastRootFields = map[string]struct{}{
	"ID": {}, "Schema": {}, "Comment": {},
	"Title": {}, "Description": {}, "Deprecated": {}, "ReadOnly": {}, "WriteOnly": {}, "Examples": {},
	"Type": {}, "Required": {}, "Properties": {}, "AdditionalProperties": {},
}

// fastPropFields are the only fields a property subschema may set.
var fastPropFields = map[string]struct{}{
	"Comment": {},
	"Title":   {}, "Description": {}, "Deprecated": {}, "ReadOnly": {}, "WriteOnly": {}, "Examples": {},
	"Type": {}, "Enum": {}, "Const": {},
	"Minimum": {}, "Maximum": {}, "ExclusiveMinimum": {}, "ExclusiveMaximum": {},
	"MinLength": {}, "MaxLength": {}, "Pattern": {},
	"Items": {}, "MinItems": {}, "MaxItems": {},
}

// fastDraft is the only $schema the fast path models: draft-07 differs for
// items/additionalItems, and an absent $schema means the library's default.
const fastDraft = "https://json-schema.org/draft/2020-12/schema"

// buildFastValidator projects a resolved schema, or returns nil when any part
// of it is outside the whitelist. A nil result means "always use the library".
func buildFastValidator(root *jsonschema.Schema) *fastValidator {
	if root == nil || root.Type != "object" || !fastFieldsOK(root, fastRootFields) {
		return nil
	}
	if root.Schema != "" && root.Schema != fastDraft {
		return nil
	}
	denyAddl, ok := fastAdditionalProperties(root.AdditionalProperties)
	if !ok {
		return nil
	}
	f := &fastValidator{
		required: root.Required,
		denyAddl: denyAddl,
		props:    make(map[string]*fastSchema, len(root.Properties)),
	}
	for name, sub := range root.Properties {
		fs, ok := buildFastSchema(sub, true)
		if !ok {
			return nil
		}
		f.props[name] = fs
	}
	return f
}

// fastAdditionalProperties classifies additionalProperties. Only the absent,
// `true` and `false` forms are handled; a real subschema is out of scope.
func fastAdditionalProperties(a *jsonschema.Schema) (deny, ok bool) {
	switch {
	case a == nil:
		return false, true
	case a.Not != nil && reflect.ValueOf(*a.Not).IsZero():
		// How the library unmarshals `additionalProperties: false`.
		return true, true
	case reflect.ValueOf(*a).IsZero():
		// `additionalProperties: true`.
		return false, true
	}
	return false, false
}

// buildFastSchema projects one property subschema. allowItems is false for the
// item schema itself, so arrays of scalars stay the only nesting.
func buildFastSchema(s *jsonschema.Schema, allowItems bool) (*fastSchema, bool) {
	if s == nil || !fastFieldsOK(s, fastPropFields) {
		return nil, false
	}
	if s.Type == "object" {
		return nil, false
	}
	if s.Type != "" && !fastScalarTypes[s.Type] {
		return nil, false
	}
	if s.Items != nil && !allowItems {
		return nil, false
	}
	fs := &fastSchema{
		typ:      s.Type,
		minLen:   s.MinLength,
		maxLen:   s.MaxLength,
		minItems: s.MinItems,
		maxItems: s.MaxItems,
	}
	if s.Pattern != "" {
		re, err := regexp.Compile(s.Pattern)
		if err != nil {
			return nil, false
		}
		fs.pattern = re
	}
	if s.Enum != nil {
		// Only scalar members: array/object literals would need the library's
		// structural equality.
		for _, m := range s.Enum {
			switch m.(type) {
			case nil, string, bool, float64:
			default:
				return nil, false
			}
		}
		fs.enum = s.Enum
	}
	if s.Const != nil {
		switch (*s.Const).(type) {
		case nil, string, bool, float64:
			fs.hasConst, fs.constVal = true, *s.Const
		default:
			return nil, false
		}
	}
	for _, b := range []struct {
		src **float64
		dst **float64
	}{
		{&s.Minimum, &fs.minimum},
		{&s.Maximum, &fs.maximum},
		{&s.ExclusiveMinimum, &fs.exclMin},
		{&s.ExclusiveMaximum, &fs.exclMax},
	} {
		if *b.src == nil {
			continue
		}
		// The library compares against a big.Rat of the bound; a non-finite
		// bound does not survive that conversion.
		if v := **b.src; math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, false
		}
		*b.dst = *b.src
	}
	if s.Items != nil {
		items, ok := buildFastSchema(s.Items, false)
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

// fastFieldsOK reports whether s sets no field outside allowed. `Extra` is
// skipped: the library only carries it through marshal/unmarshal and never
// validates it, which is what makes `x-reqmd` inert.
func fastFieldsOK(s *jsonschema.Schema, allowed map[string]struct{}) bool {
	v := reflect.ValueOf(s).Elem()
	t := v.Type()
	for i := range t.NumField() {
		name := t.Field(i).Name
		if name == "Extra" {
			continue
		}
		if _, ok := allowed[name]; ok {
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
		if !p.accept(unwrap(reflect.ValueOf(val))) {
			return false
		}
	}
	return true
}

// accept reports true only when p certainly accepts v, which must already be
// unwrapped.
func (p *fastSchema) accept(v reflect.Value) bool {
	typ, ok := jsonTypeOf(v)
	if !ok {
		return false
	}
	if p.typ != "" && !typeMatches(typ, p.typ) {
		return false
	}
	if p.hasConst {
		if !jsonEqual(p.constVal, v) {
			return false
		}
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
		return p.acceptString(v.String())
	case "integer", "number":
		return p.acceptNumber(v)
	case "array":
		if p.minItems != nil && v.Len() < *p.minItems {
			return false
		}
		if p.maxItems != nil && v.Len() > *p.maxItems {
			return false
		}
		if p.items != nil {
			for i := 0; i < v.Len(); i++ {
				if !p.items.accept(unwrap(v.Index(i))) {
					return false
				}
			}
		}
	}
	return true
}

// acceptString applies the string keywords, which the library only consults
// for string instances. Length is counted in runes, as there.
func (p *fastSchema) acceptString(s string) bool {
	if p.minLen == nil && p.maxLen == nil && p.pattern == nil {
		return true
	}
	if n := utf8.RuneCountInString(s); p.minLen != nil && n < *p.minLen || p.maxLen != nil && n > *p.maxLen {
		return false
	}
	return p.pattern == nil || p.pattern.MatchString(s)
}

// acceptNumber applies the numeric keywords, which the library only consults
// for number instances.
func (p *fastSchema) acceptNumber(v reflect.Value) bool {
	for _, b := range []struct {
		bound *float64
		cmp   func(int) bool
	}{
		{p.minimum, func(c int) bool { return c >= 0 }},
		{p.maximum, func(c int) bool { return c <= 0 }},
		{p.exclMin, func(c int) bool { return c > 0 }},
		{p.exclMax, func(c int) bool { return c < 0 }},
	} {
		if b.bound == nil {
			continue
		}
		c, ok := compareNumber(v, *b.bound)
		if !ok || !b.cmp(c) {
			return false
		}
	}
	return true
}

// unwrap follows pointers and interfaces exactly as the library's validator
// does before inspecting a value.
func unwrap(v reflect.Value) reflect.Value {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		v = v.Elem()
	}
	return v
}

// jsonTypeOf mirrors the library's jsonType. ok is false for the kinds the
// fast path does not model (structs, funcs, channels, complex, unsafe
// pointers): those values go through the library instead.
func jsonTypeOf(v reflect.Value) (string, bool) {
	if !v.IsValid() {
		return "null", true
	}
	switch {
	case v.CanInt(), v.CanUint():
		return "integer", true
	case v.CanFloat():
		if _, frac := math.Modf(v.Float()); frac == 0 {
			return "integer", true
		}
		return "number", true
	}
	switch v.Kind() {
	case reflect.Bool:
		return "boolean", true
	case reflect.String:
		return "string", true
	case reflect.Slice, reflect.Array:
		return "array", true
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			return "", false
		}
		return "object", true
	}
	return "", false
}

// typeMatches mirrors the library's type check, where "number" subsumes
// "integer".
func typeMatches(got, want string) bool {
	return got == want || got == "integer" && want == "number"
}

// jsonEqual reports whether v equals the schema literal, in the library's
// equality sense: numbers compare by mathematical value (1, 1.0, int64(1) and
// uint64(1) are one value), everything else by kind and value.
func jsonEqual(literal any, v reflect.Value) bool {
	switch lit := literal.(type) {
	case nil:
		return !v.IsValid()
	case string:
		return v.Kind() == reflect.String && v.String() == lit
	case bool:
		return v.Kind() == reflect.Bool && v.Bool() == lit
	case float64:
		c, isNumber := compareNumber(v, lit)
		return isNumber && c == 0
	}
	return false
}

// compareNumber returns the sign of the instance number in v minus bound, as
// the library computes it: exactly, through a big.Rat on both sides. ok is
// false when v is not a number, so the keyword does not apply.
func compareNumber(v reflect.Value, bound float64) (cmp int, ok bool) {
	switch {
	case v.CanInt():
		return compareIntFloat(v.Int(), bound), true
	case v.CanUint():
		return compareUintFloat(v.Uint(), bound), true
	case v.CanFloat():
		f := v.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			// The library's big.Rat conversion leaves a non-finite float at the
			// zero Rat, so NaN and ±Inf compare as 0 there.
			f = 0
		}
		switch {
		case f < bound:
			return -1, true
		case f > bound:
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

// compareIntFloat returns the sign of i - f exactly. Going through float64(i)
// would round above 2^53 and disagree with the library's rational comparison.
func compareIntFloat(i int64, f float64) int {
	const int64Bound = 9223372036854775808.0 // 2^63, the first float above every int64
	switch {
	case f >= int64Bound:
		return -1
	case f < -int64Bound:
		return 1
	}
	ft := math.Trunc(f)
	switch fi := int64(ft); {
	case i < fi:
		return -1
	case i > fi:
		return 1
	}
	switch {
	case f > ft:
		return -1
	case f < ft:
		return 1
	}
	return 0
}

// compareUintFloat returns the sign of u - f exactly, for the same reason.
func compareUintFloat(u uint64, f float64) int {
	const uint64Bound = 18446744073709551616.0 // 2^64, the first float above every uint64
	switch {
	case f >= uint64Bound:
		return -1
	case f < 0:
		return 1
	}
	ft := math.Trunc(f)
	switch fu := uint64(ft); {
	case u < fu:
		return -1
	case u > fu:
		return 1
	}
	switch {
	case f > ft:
		return -1
	case f < ft:
		return 1
	}
	return 0
}
