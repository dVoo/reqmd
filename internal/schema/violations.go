package schema

// Rendering the validator's error tree as reqmd's own message.
//
// The library reports one tree per instance: a wrapper naming the schema, then a
// cause per failed keyword, then nested causes beneath a combinator. reqmd wants
// one line per leaf violation, each naming the requirement attribute it is
// about, because that line ends up after "❌  REQ-001" in the report.

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/message"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"

	"github.com/dVoo/reqmd/internal/model"
)

var violationPrinter = message.NewPrinter(language.English)

// wrapValidationError renders the library's error tree and adds the status hint,
// so an author who wrote "Draft" or "Approved" sees the built-in values at once.
// The hint is gated on the attribute being present and on a violation line about
// that attribute, so a sibling such as "status_note" never draws it.
func wrapValidationError(attrs map[string]any, err error) error {
	msg := violationMessage(err)
	if _, hasStatus := attrs[model.AttrStatus]; hasStatus && isAbout(msg, model.AttrStatus) {
		msg += "\n  → hint: did you mean \"draft\" or \"approved\"?"
	}
	if v, has := attrs[model.AttrRequiresTraceFrom]; has && isAbout(msg, model.AttrRequiresTraceFrom) && attrHasPathLikeToken(v) {
		msg += "\n  → hint: path-based links are not supported; use a document-id or document type token"
	}
	return fmt.Errorf("validating attributes: %s", msg)
}

// attrHasPathLikeToken reports whether one attribute value (a scalar or a list
// of scalars) carries a path-like token, so the requires-trace-from hint only
// appears when the value really looks like a directory path.
func attrHasPathLikeToken(v any) bool {
	switch val := v.(type) {
	case string:
		return isPathLikeToken(strings.TrimSpace(val))
	case []any:
		for _, item := range val {
			if s, ok := item.(string); ok && isPathLikeToken(strings.TrimSpace(s)) {
				return true
			}
		}
	case []string:
		for _, s := range val {
			if isPathLikeToken(strings.TrimSpace(s)) {
				return true
			}
		}
	}
	return false
}

// isAbout reports whether one rendered violation line is about the named
// attribute: lines are joined with "; " and an attributed line starts with its
// path, so the whole token matches and "status_note" does not answer for
// "status". A line at the instance root carries no path and never matches.
func isAbout(msg, name string) bool {
	for _, line := range strings.Split(msg, "; ") {
		if strings.HasPrefix(line, name+":") || strings.HasPrefix(line, name+"[") || strings.HasPrefix(line, `["`+name+`"]`) {
			return true
		}
	}
	return false
}

// violationMessage joins one line per leaf violation, sorted so an instance with
// several violations always renders the same message (the library reports them
// in map iteration order). A wrapper with nothing beneath it ("allOf failed") is
// not a leaf: reporting it would name a keyword instead of what the author got
// wrong.
func violationMessage(err error) string {
	var verr *jsonschema.ValidationError
	if !errors.As(err, &verr) {
		return err.Error()
	}
	if lines := renderLeaves(collectLeaves(verr, nil)); len(lines) > 0 {
		slices.Sort(lines)
		return strings.Join(lines, "; ")
	}
	return verr.LocalizedError(violationPrinter)
}

// leafViolation is one violation before it is rendered: the instance attribute it
// is about, its message, and whether it is the after-the-fact
// `unevaluatedProperties` complaint that a concrete fault on the same attribute
// already explains.
type leafViolation struct {
	path    string
	msg     string
	cascade bool
}

func (v leafViolation) String() string {
	if v.path == "" {
		return v.msg
	}
	return v.path + ": " + v.msg
}

// renderLeaves drops a redundant cascade and renders the rest.
func renderLeaves(leaves []leafViolation) []string {
	out := make([]string, 0, len(leaves))
	for _, leaf := range leaves {
		if leaf.cascade && explainedElsewhere(leaf, leaves) {
			continue
		}
		out = append(out, leaf.String())
	}
	return out
}

// explainedElsewhere reports whether another leaf already names the same
// attribute, or one beneath it: `unevaluatedProperties: not allowed` then only
// repeats "this attribute was not expected", which the concrete fault states
// better. A cascade with nothing else to say is still reported — an unknown
// attribute is exactly what the author has to remove.
func explainedElsewhere(cascade leafViolation, leaves []leafViolation) bool {
	if cascade.path == "" {
		return false
	}
	for _, other := range leaves {
		if other.cascade || other.path == "" {
			continue
		}
		if other.path == cascade.path {
			return true
		}
		if strings.HasPrefix(other.path, cascade.path+".") || strings.HasPrefix(other.path, cascade.path+"[") {
			return true
		}
	}
	return false
}

// collectLeaves appends one violation per leaf violation.
func collectLeaves(e *jsonschema.ValidationError, out []leafViolation) []leafViolation {
	if isWrapper(e.ErrorKind) {
		for _, cause := range e.Causes {
			out = collectLeaves(cause, out)
		}
		return out
	}
	leaf := leafViolation{path: attributePath(e.InstanceLocation)}
	switch k := e.ErrorKind.(type) {
	case *kind.FalseSchema:
		// The library says only "false schema" and names no keyword; that
		// tells an author nothing about what to remove.
		keyword := falseSchemaKeyword(e.SchemaURL)
		leaf.msg = keyword + ": not allowed"
		if keyword == "" {
			leaf.msg = "not allowed by the schema"
		}
		leaf.cascade = isUnevaluatedPropertiesKeyword(keyword)
	case *kind.PropertyNames:
		// The library replaces the nested failure's kind with PropertyNames and
		// keeps its causes, so the violated pattern is only visible there.
		parts := []string{k.LocalizedString(violationPrinter)}
		for _, cause := range e.Causes {
			for _, nested := range collectLeaves(cause, nil) {
				parts = append(parts, nested.msg)
			}
		}
		leaf.msg = strings.Join(parts, ": ")
	case *kind.Minimum:
		leaf.msg = "minimum: must be >= " + ratDecimal(k.Want) + ", got " + ratDecimal(k.Got)
	case *kind.Maximum:
		leaf.msg = "maximum: must be <= " + ratDecimal(k.Want) + ", got " + ratDecimal(k.Got)
	case *kind.ExclusiveMinimum:
		leaf.msg = "exclusiveMinimum: must be > " + ratDecimal(k.Want) + ", got " + ratDecimal(k.Got)
	case *kind.ExclusiveMaximum:
		leaf.msg = "exclusiveMaximum: must be < " + ratDecimal(k.Want) + ", got " + ratDecimal(k.Got)
	case *kind.Pattern:
		// The library quotes with %q, so a schema regex reaches the author with
		// every backslash doubled.
		leaf.msg = singleQuote(k.Got) + " does not match pattern " + singleQuote(k.Want)
	default:
		// A combinator (anyOf, oneOf) is one violation however many
		// alternatives it tried: descending into them would join alternatives
		// with "; ", which reads as "all of these must hold".
		leaf.msg = e.ErrorKind.LocalizedString(violationPrinter)
	}
	return append(out, leaf)
}

// singleQuote wraps s in single quotes. Only the quote itself is escaped: a
// backslash belongs to the regular expression and stays as written.
func singleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `\'`) + "'"
}

// ratDecimal renders an exact decimal for a JSON number. JSON numbers are
// decimal literals, so the fraction terminates; the value never goes through
// float64, which rounds past 2^53 and prints large numbers in scientific
// notation.
func ratDecimal(r *big.Rat) string {
	if r == nil {
		return "?"
	}
	if r.IsInt() {
		return r.Num().String()
	}
	scale := decimalScale(r.Denom())
	if scale < 0 {
		return r.RatString()
	}
	return r.FloatString(scale)
}

// decimalScale is the number of decimal places a fraction needs: the larger of
// the powers of 2 and of 5 that divide d, or -1 when d has another prime factor
// (which a decimal literal's denominator cannot).
func decimalScale(d *big.Int) int {
	n := new(big.Int).Set(d)
	twos, fives := 0, 0
	for n.Bit(0) == 0 {
		n.Rsh(n, 1)
		twos++
	}
	five := big.NewInt(5)
	for {
		q, rem := new(big.Int).QuoRem(n, five, new(big.Int))
		if rem.Sign() != 0 {
			break
		}
		n = q
		fives++
	}
	if n.Cmp(big.NewInt(1)) != 0 {
		return -1
	}
	return max(twos, fives)
}

// isWrapper reports whether an error only groups the violations beneath it: the
// schema and group wrappers, a $ref hop (the library wraps every referenced
// failure in one), and allOf, whose subschemas are genuinely conjunctive.
func isWrapper(k jsonschema.ErrorKind) bool {
	switch k.(type) {
	case *kind.Schema, *kind.Group, *kind.Reference, *kind.AllOf:
		return true
	}
	return false
}

// falseSchemaKeyword names the keyword that holds a false schema, read from the
// subschema's location ("…/schema.yaml#/unevaluatedProperties"), empty when the
// location carries no keyword pointer.
func falseSchemaKeyword(schemaURL string) string {
	if _, kw, ok := strings.Cut(schemaURL, "#/"); ok {
		return kw
	}
	return ""
}

// isUnevaluatedPropertiesKeyword reports whether a false schema sits at an
// `unevaluatedProperties` keyword: at the root the keyword is the whole pointer,
// in a subschema it is the last segment. A nested `unevaluatedProperties: false`
// is the same after-the-fact complaint as a root one, so it is a cascade too.
func isUnevaluatedPropertiesKeyword(keyword string) bool {
	return keyword == "unevaluatedProperties" ||
		strings.HasSuffix(keyword, "/unevaluatedProperties")
}

// attributePath renders the library's instance-location tokens as a reqmd
// attribute path: empty at the root, `priority` for a property, `trace[0]` for
// an array item, `meta.owner` for a nested object property. A key containing a
// dot is bracketed, so `labels.slo.checkout.latency` cannot be read as four
// nested attributes.
func attributePath(tokens []string) string {
	var b strings.Builder
	for i, tok := range tokens {
		switch {
		case isIndexToken(tok):
			b.WriteString("[" + tok + "]")
		case strings.ContainsAny(tok, ".[]"):
			b.WriteString(`["` + tok + `"]`)
		case i == 0:
			b.WriteString(tok)
		default:
			b.WriteString("." + tok)
		}
	}
	return b.String()
}

// isIndexToken reports whether an instance-location token indexes an array. A
// numeric object key is rendered the same way; it is the JSON Pointer
// convention, not a guess about the value.
func isIndexToken(tok string) bool {
	_, err := strconv.Atoi(tok)
	return err == nil
}
