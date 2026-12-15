package exchange

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// maxProblems caps how many violations one run reports, so a large broken
// bundle produces a readable list instead of thousands of lines.
const maxProblems = 20

// maxRenderDepth is the deepest nesting the renderer accepts: depth 0 renders
// "##", so depth 4 is "######" and depth 5 would be seven hashes, which
// CommonMark does not treat as a heading.
const maxRenderDepth = 4

// Options carries the renderer's non-format configuration.
type Options struct {
	// StatusMap translates a source system's status vocabulary onto reqmd's
	// ("In Review" -> "review"). An unmapped value falls back to reqmd's
	// default and keeps the original as x-reqmd.source-status.
	StatusMap map[string]string
	// Warn receives non-fatal producer advisories (a status that had to fall
	// back to the default). nil discards them. They are only emitted when the
	// bundle validates, so a failing run stays readable.
	Warn func(string)
	// Upstream appends these document-id or type tokens to every rendered
	// document's x-reqmd.upstream. The CLI --upstream flag feeds it.
	Upstream []string
}

// provenanceAttr carries a source status that had no reqmd equivalent. The
// renderer writes it, so it is reserved for producers and declared in the
// generated schema when it appears.
const provenanceAttr = "x-reqmd.source-status"

// writtenAttr says when the renderer emits a reserved attribute.
type writtenAttr int

const (
	notWritten writtenAttr = iota
	// writtenAlways: every requirement renders it, so `required` can never fail
	// on it.
	writtenAlways
	// writtenOnFallback: only a requirement whose status had no mapping renders
	// it, so `required` would not hold for the rest of the document.
	writtenOnFallback
)

// attrSpec is everything the renderer knows about one reqmd-block name that is
// not a producer's to set.
type attrSpec struct {
	// reason is what the report says when a producer sets it through fields.
	reason string
	// builtin marks a name reqmd reserves in every schema it compiles, so a
	// document may not redeclare it in properties either.
	builtin bool
	// written is when the renderer emits it.
	written writtenAttr
}

// attrSpecs is the one table of reqmd-block entries a producer may not set
// through fields: the renderer owns the three it writes, and reqmd reserves the
// rest as built-ins that a schema.yaml cannot redeclare (so a generated block
// could never declare them either).
var attrSpecs = map[string]attrSpec{
	"disposition":         {reason: "reqmd built-in attribute", builtin: true},
	"disposition-reason":  {reason: "reqmd built-in attribute", builtin: true},
	"requires-trace-from": {reason: "reqmd built-in attribute", builtin: true},
	"status":              {reason: "the renderer writes it from the item's status", builtin: true, written: writtenAlways},
	"trace":               {reason: "the renderer writes it from links and refs", builtin: true, written: writtenAlways},
	"version":             {reason: "reqmd built-in attribute", builtin: true},
	provenanceAttr:        {reason: "the renderer writes it when a status has no mapping", written: writtenOnFallback},
}

// writerOwned reports whether the renderer always emits the attribute, so a
// document may require it without any producer field backing it.
func writerOwned(name string) bool {
	return attrSpecs[name].written == writtenAlways
}

// reqmdBuiltin reports whether reqmd reserves the attribute in every schema it
// compiles. x-reqmd.source-status is renderer-owned but not a reqmd built-in, so
// it is the one reserved name a document may declare.
func reqmdBuiltin(name string) bool {
	return attrSpecs[name].builtin
}

// ValidationError reports every violation found in one pass. Producers fix a
// batch, not one error at a time.
type ValidationError struct {
	Problems []string
}

func (e *ValidationError) Error() string {
	var b strings.Builder
	b.WriteString("invalid exchange bundle:")
	for _, p := range e.Problems {
		b.WriteString("\n  - ")
		b.WriteString(p)
	}
	return b.String()
}

// statusAdditionPattern matches x-reqmd.additional-status-values entries.
var statusAdditionPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

// builtinStatuses are reqmd's built-in status values, in the order the rendered
// schema enumerates them.
var builtinStatuses = []string{"draft", "approved", "rejected", "deferred"}

// Build validates the bundle and renders every document to output files. A
// document without items produces only its schema.yaml; one with items also
// produces its .md file. Items keep the order they were given in, at every
// level — the renderer never reorders, normalizes or drops anything.
func (b *Bundle) Build() ([]File, error) {
	return b.BuildWith(Options{})
}

// BuildWith is Build with renderer options (status mapping).
func (b *Bundle) BuildWith(opts Options) ([]File, error) {
	v := &validator{opts: opts, warned: map[string]bool{}}
	files := v.validate(b)
	if len(v.problems) > 0 {
		return nil, &ValidationError{Problems: v.problems}
	}
	if v.renderErr != nil {
		return nil, v.renderErr
	}
	v.emitWarnings()
	return files, nil
}

// validator accumulates one run's violations and warnings. Everything a rule
// needs to know about another document comes from index, so the validator keeps
// no second copy of the bundle and no per-document render state.
type validator struct {
	opts     Options
	problems []string
	// index holds each document's identity: where it writes, how its IDs are
	// formed, what qualifies a ref to it, and every item key it defines. It is
	// complete before the first content rule runs, because a content rule may
	// reference another document.
	index []docIndex
	// byDocKey maps a document key to its entry in index, for cross-document
	// links.
	byDocKey map[string]int
	// renderErr is the first thing the writer refused to render. Items are
	// rendered while they are checked, so a render failure can only surface on a
	// bundle that passed every rule, where it is a real error.
	renderErr error
	// total counts every violation, including the ones dropped by the cap.
	total int
	// warnings holds producer advisories, emitted only when the bundle is valid.
	warnings []string
	// warned dedupes warnings, which are per document and value, not per item.
	warned map[string]bool
}

func (v *validator) addf(format string, args ...any) {
	v.total++
	if len(v.problems) >= maxProblems {
		return
	}
	v.problems = append(v.problems, fmt.Sprintf(format, args...))
}

// warnf records one advisory once, however many items trigger it.
func (v *validator) warnf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if v.warned[msg] {
		return
	}
	v.warned[msg] = true
	v.warnings = append(v.warnings, msg)
}

// emitWarnings hands the collected advisories to the caller.
func (v *validator) emitWarnings() {
	if v.opts.Warn == nil {
		return
	}
	for _, w := range v.warnings {
		v.opts.Warn(w)
	}
}

// noteRenderErr keeps the first render failure. The writer and the rules must
// not drift apart silently: an item the rules accepted has to render.
func (v *validator) noteRenderErr(err error) {
	if err != nil && v.renderErr == nil {
		v.renderErr = err
	}
}

// itemRef is one indexed item: what a link resolves to, and how an error message
// names it.
func (v *validator) checkDocuments(b *Bundle) []File {
	files := make([]File, 0, 2*len(b.Documents))
	for i := range b.Documents {
		files = append(files, v.checkDocument(&b.Documents[i], &v.index[i])...)
	}
	return files
}

// checkDocument applies the document-level rules, then checks and renders the
// items in one walk. The files come back even when the document has problems: a
// run with problems discards them.
func (v *validator) checkDocument(d *Document, di *docIndex) []File {
	if err := checkSingleLine("document title", d.Title); err != nil {
		v.addf("document %q: %v", docName(d), err)
	}
	if d.Title == "" {
		v.addf("document %q: title is required", docName(d))
	}
	if err := checkBody("document preamble", d.Body); err != nil {
		v.addf("document %q: %v", docName(d), err)
	}
	// reqmd injects its built-ins into every schema, so a document that
	// redeclares one renders a schema.yaml reqmd refuses to compile.
	for _, name := range sortedKeys(d.Properties) {
		if reqmdBuiltin(name) {
			v.addf("document %q: properties must not declare the reqmd built-in attribute %q", docName(d), name)
		}
	}

	// Validate the document's x-reqmd token lists before rendering; the
	// standard schema and the CLI --upstream tokens are combined here exactly
	// as renderSchema combines them.
	var xrUpstream []string
	if d.XReqmd != nil {
		xrUpstream = d.XReqmd.Upstream
		if d.XReqmd.RequiresTraceFrom != nil {
			v.checkTokenList(d, "x-reqmd.requires-trace-from", *d.XReqmd.RequiresTraceFrom)
		}
	}
	combinedUpstream := append(append([]string(nil), xrUpstream...), v.opts.Upstream...)
	v.checkTokenList(d, "x-reqmd.upstream", combinedUpstream)

	st := &docState{seen: make(map[string]string, len(d.Items)), upstream: v.opts.Upstream}
	writeDocumentHead(&st.md, d.Title, d.Body)
	v.checkItems(d, di, st, d.Items, nil, 0)

	schema, err := renderSchema(d, st)
	if err != nil {
		v.noteRenderErr(err)
		return nil
	}
	files := make([]File, 0, 2)
	files = append(files, File{Path: path.Join(di.dir, "schema.yaml"), Data: []byte(GeneratedMarker + "\n" + schema)})
	if len(d.Items) > 0 {
		files = append(files, File{Path: di.rel, Data: []byte(st.md.String())})
	}
	return files
}

// docState is one document's content pass: the Markdown being rendered and what
// the rules accumulate on the way. It is created per document and dropped, so the
// validator keeps no per-document render state.
type docState struct {
	// md is the .md file being rendered while the items are checked.
	md strings.Builder
	// seen maps an item key to the item that first claimed it, so a duplicate is
	// reported against both items.
	seen map[string]string
	// additions holds statuses that extend the document's status enum.
	additions []string
	// provenance records a status that fell back to the default: the rendered
	// schema must then declare the attribute the requirement carries.
	provenance bool
	// upstream holds the extra upstream tokens supplied via --upstream.
	upstream []string
}

// checkItems applies the content rules to an item tree and writes each item's
// rendered block into the document as it goes: a block is exactly what the rules
// just accepted, so the rules and the writer cannot drift apart. The `required`
// rule is folded in here — it is a per-item rule, not a second walk over the tree.
func (v *validator) checkItems(d *Document, di *docIndex, st *docState, items []Item, itemPath []string, depth int) {
	for i := range items {
		it := &items[i]
		here := append(append([]string(nil), itemPath...), itemLabel(it))
		where := strings.Join(here, "/")
		ri := renderedItem{Kind: it.Kind, Title: it.Title, Body: it.Body, Depth: depth}

		switch it.Kind {
		case KindRequirement:
			if it.Key == "" {
				v.addf("document %q: item %q is a requirement without a key", docName(d), where)
			} else if err := checkKeyChars("requirement key", it.Key); err != nil {
				v.addf("document %q: %q: %v", docName(d), where, err)
			}
			// A requirement without a heading has nowhere to put its reqmd
			// block: the block would be swallowed by the previous item.
			if it.Title == "" {
				v.addf("document %q: item %q is a requirement without a title", docName(d), where)
			}
			if err := checkBody("requirement body", it.Body); err != nil {
				v.addf("document %q: %q: %v", docName(d), where, err)
			}
			v.checkKeyUnique(d, st.seen, it.Key, where)
			if err := checkSingleLine("requirement title", it.Title); err != nil {
				v.addf("document %q: %q: %v", docName(d), where, err)
			}
			v.checkFields(d, it, where)
			v.checkRequired(d, it, where)

			// The ID is the indexed one: the document prefix is joined there.
			if ref, ok := di.item(it.Key); ok {
				ri.ID = ref.id
			}
			// Links, then refs, then status: the order the report has always
			// used. The rendered trace is the refs the producer wrote, followed
			// by one ref per link.
			links := v.checkLinks(d, di, it, where)
			v.checkRefs(d, it, where)
			ri.Trace = make([]string, 0, len(it.Refs)+len(links))
			ri.Trace = append(ri.Trace, it.Refs...)
			ri.Trace = append(ri.Trace, links...)
			status, sourceStatus := v.checkStatus(d, st, it, where)
			ri.Status = status
			ri.Fields = renderFields(it.Fields, sourceStatus)
		case KindSection:
			if len(it.Fields) > 0 {
				v.addf("document %q: %q is a section and must not carry fields", docName(d), where)
			}
			if it.Status != "" {
				v.addf("document %q: %q is a section and must not carry a status", docName(d), where)
			}
			// A section renders no reqmd block, so a link or ref on it could
			// never be written out: accepting it would silently drop it.
			if len(it.Links) > 0 {
				v.addf("document %q: %q is a section and must not carry links", docName(d), where)
			}
			if len(it.Refs) > 0 {
				v.addf("document %q: %q is a section and must not carry refs", docName(d), where)
			}
			if it.Key != "" {
				if err := checkKeyChars("section key", it.Key); err != nil {
					v.addf("document %q: %q: %v", docName(d), where, err)
				}
			}
			v.checkKeyUnique(d, st.seen, it.Key, where)
			if err := checkSingleLine("section title", it.Title); err != nil {
				v.addf("document %q: %q: %v", docName(d), where, err)
			}
			if err := checkBody("section body", it.Body); err != nil {
				v.addf("document %q: %q: %v", docName(d), where, err)
			}
		default:
			v.addf("document %q: %q has kind %q, want %q or %q",
				docName(d), where, it.Kind, KindRequirement, KindSection)
		}

		if depth > maxRenderDepth {
			v.addf("document %q: %q would render heading level %d; Markdown allows six (flatten in the producer)",
				docName(d), where, 2+depth)
		}
		s, err := renderItem(ri)
		if err != nil {
			v.noteRenderErr(err)
		} else {
			st.md.WriteString(s)
		}
		v.checkItems(d, di, st, it.Children, here, depth+1)
	}
}

// checkKeyUnique records where a key was claimed and reports a second item
// claiming it. Keys are optional, so an empty key is skipped instead of being
// treated as a repeated claim.
func (v *validator) checkKeyUnique(d *Document, seen map[string]string, key, where string) {
	if key == "" {
		return
	}
	if prev, dup := seen[key]; dup {
		v.addf("document %q: key %q is used by both %q and %q", docName(d), key, prev, where)
		return
	}
	seen[key] = where
}

// checkRequired reports every attribute the document declares as required that
// this requirement does not carry. status and trace are exempt: the renderer
// always writes them.
func (v *validator) checkRequired(d *Document, it *Item, where string) {
	for _, name := range d.Required {
		if writerOwned(name) {
			continue
		}
		if _, ok := it.Fields[name]; !ok {
			v.addf("document %q: requirement %q is missing required attribute %q",
				docName(d), docName(d)+"/"+where, name)
		}
	}
}

func (v *validator) checkFields(d *Document, it *Item, where string) {
	// A document that declares no properties renders a closed schema, so every
	// attribute it writes would be rejected downstream.
	if len(it.Fields) > 0 && len(d.Properties) == 0 {
		v.addf("document %q: %q has attributes but the document declares no properties", docName(d), where)
	}
	// Sorted so the report is stable and the problem cap never hides a
	// different subset on each run.
	for _, name := range sortedKeys(it.Fields) {
		val := it.Fields[name]
		if spec, reserved := attrSpecs[name]; reserved {
			v.addf("document %q: %q: attribute %q is reserved: %s", docName(d), where, name, spec.reason)
			continue
		}
		if err := checkAttrKey(name); err != nil {
			v.addf("document %q: %q: %v", docName(d), where, err)
			continue
		}
		if len(d.Properties) > 0 {
			if _, declared := d.Properties[name]; !declared {
				v.addf("document %q: %q: attribute %q is not declared in the document's properties",
					docName(d), where, name)
			}
		}
		if err := checkScalarValue(name, val); err != nil {
			v.addf("document %q: %q: %v", docName(d), where, err)
		}
	}
}

// checkLinks validates a requirement's links and returns the trace refs they
// render to, in link order: a link is resolved once, here, and the rendered block
// carries exactly what these rules accepted.
func (v *validator) checkLinks(d *Document, di *docIndex, it *Item, where string) []string {
	refs := make([]string, 0, len(it.Links))
	for _, link := range it.Links {
		target, key := di, link
		qualified := false
		if docKey, bare, ok := cutDocRef(link); ok {
			j, found := v.byDocKey[docKey]
			if !found {
				v.addf("document %q: %q links to unknown document %q", docName(d), where, docKey)
				continue
			}
			target, key, qualified = &v.index[j], bare, true
		}
		ref, found := target.item(key)
		switch {
		case !found:
			v.addf("document %q: %q links to %q, which is not in the bundle", docName(d), where, link)
		case ref.kind != KindRequirement:
			v.addf("document %q: %q links to %q, which is a section; links may only target requirements",
				docName(d), where, link)
		default:
			rendered := ref.id
			if qualified && target.qualifier != "" {
				rendered = target.qualifier + "/" + ref.id
			}
			if !IsTraceRef(rendered) {
				v.addf("document %q: %q links to %q, which renders the trace ref %q; reqmd requires %s",
					docName(d), where, link, rendered, TraceRefPattern.String())
			}
			refs = append(refs, rendered)
		}
	}
	return refs
}

// checkRefs rejects an external ref the rendered trace list cannot carry.
// The ref is passed through verbatim, so a wording outside reqmd's grammar makes
// the document fail `reqmd check` after a successful import.
func (v *validator) checkRefs(d *Document, it *Item, where string) {
	for _, ref := range it.Refs {
		if !IsTraceRef(ref) {
			v.addf("document %q: %q refs %q, which is not a reqmd requirement ID; reqmd requires %s",
				docName(d), where, ref, TraceRefPattern.String())
		}
	}
}

// checkStatus validates a requirement's status and returns the value to render
// plus, when the source vocabulary could not be mapped, the original to keep as
// provenance. It also records what the rendered schema has to declare.
func (v *validator) checkStatus(d *Document, st *docState, it *Item, where string) (status, sourceStatus string) {
	if it.Status == "" {
		return "approved", ""
	}
	mapped, ok := v.opts.StatusMap[it.Status]
	if !ok {
		// No mapping: a value that already looks like a reqmd status passes
		// through (and extends the enum when it is not a built-in).
		if isReqmdStatus(it.Status) {
			recordAddition(st, it.Status)
			return it.Status, ""
		}
		// A foreign word ("In Review"): the renderer falls back to the default
		// and keeps the original as provenance, rather than rejecting a producer
		// for using its own vocabulary.
		st.provenance = true
		v.warnf("document %q: status %q is not a reqmd status; rendered as approved and kept as x-reqmd.source-status (map it with --status-map %q=<status>)",
			docName(d), it.Status, it.Status)
		return "approved", it.Status
	}
	if !isReqmdStatus(mapped) {
		v.addf("document %q: %q maps status %q to %q, which is not a valid reqmd status value",
			docName(d), where, it.Status, mapped)
		return "approved", ""
	}
	recordAddition(st, mapped)
	return mapped, ""
}

// recordAddition extends a document's status enum for a non-built-in status.
func recordAddition(st *docState, status string) {
	if isBuiltinStatus(status) {
		return
	}
	st.additions = append(st.additions, status)
}

// renderFields returns the reqmd-block entries to write, with the source status
// appended when the status had no mapping. The copy keeps the injection out of
// the caller's bundle: the name is reserved for producers, so a second Build of
// the same value would otherwise report it.
func renderFields(fields map[string]any, sourceStatus string) map[string]any {
	if sourceStatus == "" {
		return fields
	}
	out := make(map[string]any, len(fields)+1)
	maps.Copy(out, fields)
	out[provenanceAttr] = sourceStatus
	return out
}

// isBuiltinStatus reports whether a status is one of reqmd's built-ins.
func isBuiltinStatus(s string) bool { return slices.Contains(builtinStatuses, s) }

// isReqmdStatus reports whether a value is a status reqmd can carry: a built-in
// or a valid x-reqmd.additional-status-values token.
func isReqmdStatus(s string) bool {
	return isBuiltinStatus(s) || statusAdditionPattern.MatchString(s)
}

// renderSchema renders one document's schema.yaml. It reads the content pass's
// accumulators: a fallback status leaves x-reqmd.source-status on requirements and
// a mapped status extends the enum, and the schema is closed-world, so it has to
// declare both.
func renderSchema(d *Document, st *docState) (string, error) {
	m := map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"type":                 "object",
		"additionalProperties": false,
	}
	if d.Title != "" {
		m["title"] = d.Title
	}
	props := d.Properties
	if st.provenance {
		props = make(map[string]any, len(d.Properties)+1)
		for k, val := range d.Properties {
			props[k] = val
		}
		if _, declared := props[provenanceAttr]; !declared {
			props[provenanceAttr] = map[string]any{"type": "string"}
		}
	}
	if len(props) > 0 {
		m["properties"] = props
	}
	if len(d.Required) > 0 {
		m["required"] = d.Required
	}

	x := map[string]any{}
	upstream := st.upstream
	if d.XReqmd != nil {
		xr := d.XReqmd
		if xr.Type != "" {
			x["type"] = xr.Type
		}
		if xr.DocumentID != "" {
			x["document-id"] = xr.DocumentID
		}
		if xr.IDPrefix != "" {
			x["id-prefix"] = xr.IDPrefix
		}
		if xr.External {
			x["external"] = true
		}
		if xr.ImportedFrom != "" {
			x["imported-from"] = xr.ImportedFrom
		}
		if xr.RequiresTraceFrom != nil {
			x["requires-trace-from"] = *xr.RequiresTraceFrom
		}
		if xr.Upstream != nil {
			upstream = append(slices.Clone(xr.Upstream), upstream...)
		}
	}
	if upstream != nil {
		x["upstream"] = append([]string{}, upstream...)
	}
	if len(st.additions) > 0 {
		seen := make(map[string]struct{}, len(builtinStatuses))
		for _, s := range builtinStatuses {
			seen[s] = struct{}{}
		}
		out := make([]string, 0, len(st.additions))
		for _, s := range st.additions {
			if _, dup := seen[s]; dup {
				continue
			}
			seen[s] = struct{}{}
			out = append(out, s)
		}
		sort.Strings(out)
		x["additional-status-values"] = out
	}
	if len(x) > 0 {
		m["x-reqmd"] = x
	}

	out, err := yaml.Marshal(m)
	if err != nil {
		return "", fmt.Errorf("render schema for %q: %w", docName(d), err)
	}
	return string(out), nil
}

// docName is how a document is named in a report: its key, or a placeholder when
// it has none.
func docName(d *Document) string {
	if d.Key == "" {
		return "(unnamed)"
	}
	return d.Key
}

// Dir is the output directory, from x-reqmd.file's sibling config. It defaults
// to the document key so a neutral producer needs no layout knowledge.
func (d *Document) Dir() string {
	if d.XReqmd != nil && d.XReqmd.Dir != "" {
		return d.XReqmd.Dir
	}
	return d.Key
}

// fileName is the .md filename, defaulting to requirements.md.
func (d *Document) fileName() string {
	if d.XReqmd != nil && d.XReqmd.File != "" {
		return d.XReqmd.File
	}
	return "requirements.md"
}

// itemLabel is how an item is addressed in an error message: its title when it
// has one (that is what a producer or reviewer recognises), else its key, else
// a placeholder for a headingless block.
func itemLabel(it *Item) string {
	if it.Title != "" {
		return it.Title
	}
	if it.Key != "" {
		return it.Key
	}
	return "(untitled)"
}

// cutDocRef splits a "doc-key/key" link. A bare key is document-local.
func cutDocRef(link string) (string, string, bool) {
	before, after, ok := strings.Cut(link, "/")
	if !ok || before == "" || after == "" {
		return "", link, false
	}
	return before, after, true
}

// checkSingleLine rejects a producer string that would break the one-line
// structure of a heading or document title: a line break injects extra Markdown
// lines and can steal the reqmd block of the next item.
func checkSingleLine(field, value string) error {
	if strings.ContainsAny(value, "\n\r") {
		return fmt.Errorf("%s must not contain a line break", field)
	}
	return nil
}

// checkKeyChars rejects a key that cannot be written into a heading and read
// back as an ID: whitespace ends the heading, "/" is the cross-document
// qualifier separator (a key containing it would be indistinguishable from
// "doc/key"), and "~" starts a version pin.
func checkKeyChars(field, key string) error {
	if strings.ContainsAny(key, "/~ \t\n\r\v\f") {
		return fmt.Errorf("%s %q must not contain '/', '~' or whitespace", field, key)
	}
	return nil
}

// checkRenderedID rejects a rendered requirement ID that a heading cannot
// carry unchanged. reqmd reads an ID by cutting the heading text at the first
// ": " and trimming the result, so an ID containing that sequence — or one
// with a line break or surrounding whitespace — is read back as a different
// ID (the remainder silently becomes part of the title). The import would
// report success and reqmd check would then fail on a prefix or trace
// mismatch, so the renderer rejects it here instead. This is the heading
// grammar's rule, not a second ID grammar: an ID that does round-trip — a
// non-ASCII one included — is accepted.
func checkRenderedID(id string) error {
	switch {
	case strings.Contains(id, ": "):
		return fmt.Errorf("rendered requirement ID %q contains \": \", which reqmd reads as the end of the ID", id)
	case strings.TrimSpace(id) != id:
		return fmt.Errorf("rendered requirement ID %q has leading or trailing whitespace, which reqmd trims off", id)
	}
	return checkSingleLine(fmt.Sprintf("rendered requirement ID %q", id), id)
}

// checkBody rejects prose that would change the structure the bundle declares.
// A heading line in a body becomes a node of its own (stealing the following
// reqmd block), so both ATX and setext forms are refused; fenced blocks are
// skipped so a Markdown example is legal — including a nested one, since a
// fence only closes on a run at least as long as the one that opened it.
func checkBody(field, body string) error {
	if body == "" {
		return nil
	}
	lines := strings.Split(body, "\n")
	fence := fenceState{}
	for i, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		stripped := strings.TrimLeft(line, " ")
		if len(line)-len(stripped) > 3 {
			continue // indented code, never a heading
		}
		if marker, width := fenceMarker(stripped); marker != 0 {
			switch {
			case fence.char == 0:
				fence = fenceState{char: marker, width: width}
			case fence.char == marker && width >= fence.width:
				fence = fenceState{}
			}
			continue
		}
		if fence.char != 0 {
			continue
		}
		if isATXHeading(stripped) {
			return fmt.Errorf("%s line %d is a heading (%q); body must contain no headings", field, i+1, line)
		}
		if i > 0 && isSetextUnderline(stripped) && continuesParagraph(lines[i-1]) {
			return fmt.Errorf("%s line %d underlines a heading (%q); body must contain no headings", field, i+1, line)
		}
	}
	return nil
}

// fenceState is the open code fence: its character and run length.
type fenceState struct {
	char  byte
	width int
}

// fenceMarker reports the fence character and run length when the line is a
// fence delimiter.
func fenceMarker(line string) (byte, int) {
	if len(line) < 3 || (line[0] != '`' && line[0] != '~') {
		return 0, 0
	}
	width := 0
	for width < len(line) && line[width] == line[0] {
		width++
	}
	if width < 3 {
		return 0, 0
	}
	return line[0], width
}

// isATXHeading reports whether a line is an ATX heading ("## Title").
func isATXHeading(line string) bool {
	hashes := 0
	for hashes < len(line) && line[hashes] == '#' {
		hashes++
	}
	return hashes > 0 && hashes <= 6 && (hashes == len(line) || line[hashes] == ' ' || line[hashes] == '\t')
}

// isSetextUnderline reports whether a line underlines the line above it.
func isSetextUnderline(line string) bool {
	trimmed := strings.TrimRight(strings.TrimSuffix(line, "\r"), " \t")
	if trimmed == "" {
		return false
	}
	c := trimmed[0]
	if c != '=' && c != '-' {
		return false
	}
	for i := 1; i < len(trimmed); i++ {
		if trimmed[i] != c {
			return false
		}
	}
	return true
}

// continuesParagraph reports whether a line can be underlined by a setext
// heading. A list item, a blockquote, or an indented code block cannot: there
// the underline is a thematic break, which is legal prose.
func continuesParagraph(line string) bool {
	line = strings.TrimSuffix(line, "\r")
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || trimmed != strings.TrimLeft(line, " ") {
		return false
	}
	if len(line)-len(trimmed) >= 4 {
		return false
	}
	switch trimmed[0] {
	case '>', '-', '*', '+':
		return false
	}
	// An ordered list marker ("1.", "12)") also starts a block, not a paragraph.
	digits := len(trimmed) - len(strings.TrimLeft(trimmed, "0123456789"))
	if digits > 0 && digits < len(trimmed) {
		if c := trimmed[digits]; c == '.' || c == ')' {
			return false
		}
	}
	return true
}

// sortedKeys returns a map's keys in sorted order, so a report never depends on
// map iteration order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// checkAttrKey rejects an attribute name that cannot be written as "key: value".
// reqmd's attr scanner splits each line at the first colon and never unquotes
// keys, so a key containing a colon would silently arrive under a different
// name ("a:b: v" is read as attribute "a").
func checkAttrKey(name string) error {
	if name == "" {
		return fmt.Errorf("attribute name must not be empty")
	}
	for _, r := range name {
		switch {
		case r == '_' || r == '-' || r == '.':
		case r >= '0' && r <= '9':
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		default:
			return fmt.Errorf("attribute %q: name may only contain letters, digits, '_', '-' and '.'", name)
		}
	}
	return nil
}

// checkScalarValue rejects an attribute value the renderer cannot write: reqmd
// reqmd blocks hold scalars and flat lists of scalars, never nested structures
// and never null (which the writer cannot emit, so it would drop the attribute
// silently).
func checkScalarValue(name string, v any) error {
	switch kind, _, bad := kindOf(v); kind {
	case kindBadValue:
		if bad == nil {
			return fmt.Errorf("attribute %q: null is not a valid value; a reqmd block holds scalars and flat lists of scalars", name)
		}
		return fmt.Errorf("attribute %q: nested %T values are not supported", name, bad)
	case kindBadListItem:
		if bad == nil {
			return fmt.Errorf("attribute %q: list items must not be null", name)
		}
		return fmt.Errorf("attribute %q: list items must be scalars, got %T", name, bad)
	}
	return nil
}

// cleanRelDir normalizes a document directory and rejects paths that escape the
// output root.
func cleanRelDir(dir string) (string, error) {
	if dir == "" {
		return "", nil
	}
	c := path.Clean(dir)
	if c == "." {
		return "", nil
	}
	if path.IsAbs(c) || c == ".." || len(c) > 3 && c[:3] == "../" {
		return "", fmt.Errorf("dir %q escapes the output root", dir)
	}
	return c, nil
}

// cleanFileName rejects a .md name that is not a plain file name in the
// document directory.
func cleanFileName(name string) (string, error) {
	if name == "" {
		return "requirements.md", nil
	}
	if err := checkSingleLine("file name", name); err != nil {
		return "", err
	}
	if path.Base(name) != name || name == "." || name == ".." {
		return "", fmt.Errorf("file %q must be a plain file name in the document directory", name)
	}
	return name, nil
}
