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
	return fmt.Errorf("validating attributes: %s", msg)
}

// isAbout reports whether one rendered violation line is about the named
// attribute: lines are joined with "; " and an attributed line starts with its
// path, so the whole token matches and "status_note" does not answer for
// "status". A line at the instance root carries no path and never matches.
func isAbout(msg, name string) bool {
	for _, line := range strings.Split(msg, "; ") {
		if strings.HasPrefix(line, name+":") {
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
	if leaves := collectLeaves(verr, nil); len(leaves) > 0 {
		slices.Sort(leaves)
		return strings.Join(leaves, "; ")
	}
	return verr.LocalizedError(violationPrinter)
}

// collectLeaves appends one line per leaf violation.
func collectLeaves(e *jsonschema.ValidationError, out []string) []string {
	if isWrapper(e.ErrorKind) {
		for _, cause := range e.Causes {
			out = collectLeaves(cause, out)
		}
		return out
	}
	// A combinator (anyOf, oneOf) is one violation however many alternatives it
	// tried: descending into them would join alternatives with "; ", which
	// reads as "all of these must hold".
	msg := e.ErrorKind.LocalizedString(violationPrinter)
	if _, ok := e.ErrorKind.(*kind.FalseSchema); ok {
		// The library says only "false schema" and names no keyword; that
		// tells an author nothing about what to remove.
		msg = falseSchemaMessage(e.SchemaURL)
	}
	if path := attributePath(e.InstanceLocation); path != "" {
		msg = path + ": " + msg
	}
	return append(out, msg)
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

// falseSchemaMessage names the keyword that holds a false schema, read from the
// subschema's location ("…/schema.yaml#/unevaluatedProperties"). An author
// cannot act on the library's bare "false schema".
func falseSchemaMessage(schemaURL string) string {
	if _, kw, ok := strings.Cut(schemaURL, "#/"); ok {
		return kw + ": not allowed"
	}
	return "not allowed by the schema"
}

// attributePath renders the library's instance-location tokens as a reqmd
// attribute path: empty at the root, `priority` for a property, `trace[0]` for
// an array item, `meta.owner` for a nested object property.
func attributePath(tokens []string) string {
	var b strings.Builder
	for i, tok := range tokens {
		switch {
		case i == 0:
			b.WriteString(tok)
		case isIndexToken(tok):
			b.WriteString("[" + tok + "]")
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
