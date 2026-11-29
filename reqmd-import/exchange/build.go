package exchange

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/dVoo/reqmd/reqmd-import/internal/writer"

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
}

// reservedAttrs are the reqmd-block entries a producer may not set through
// fields: the renderer owns two of them, and reqmd reserves the rest as
// built-ins that a schema.yaml cannot redeclare (so a generated block could
// never declare them either).
var reservedAttrs = map[string]string{
	"disposition":           "reqmd built-in attribute",
	"disposition-reason":    "reqmd built-in attribute",
	"requires-trace-from":   "reqmd built-in attribute",
	"status":                "the renderer writes it from the item's status",
	"trace":                 "the renderer writes it from links and refs",
	"version":               "reqmd built-in attribute",
	"x-reqmd.source-status": "the renderer writes it when a status has no mapping",
}

// writerOwned reports whether the renderer always emits the attribute, so a
// document may require it without any producer field backing it.
func writerOwned(name string) bool {
	return name == "status" || name == "trace"
}

// reqmdBuiltin reports whether reqmd reserves the attribute in every schema it
// compiles, so a document may not redeclare it in properties either.
// x-reqmd.source-status is renderer-owned but not a reqmd built-in, so it is the
// one reserved name a document may declare.
func reqmdBuiltin(name string) bool {
	_, reserved := reservedAttrs[name]
	return reserved && name != provenanceAttr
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

// provenanceAttr carries a source status that had no reqmd equivalent. The
// renderer writes it, so it is reserved for producers and declared in the
// generated schema when it appears.
const provenanceAttr = "x-reqmd.source-status"

// traceRefGrammar renders the accepted trace-ref grammar for error messages.
var traceRefGrammar = TraceRefPattern.String()

// Build validates the bundle and renders every document to output files. A
// document without items produces only its schema.yaml; one with items also
// produces its .md file. Items keep the order they were given in, at every
// level — the renderer never reorders, normalizes or drops anything.
func (b *Bundle) Build() ([]writer.File, error) {
	return b.BuildWith(Options{})
}

// BuildWith is Build with renderer options (status mapping).
func (b *Bundle) BuildWith(opts Options) ([]writer.File, error) {
	v := &validator{opts: opts, warned: map[string]bool{}, provenance: map[int]bool{}}
	v.validate(b)
	if len(v.problems) > 0 {
		return nil, &ValidationError{Problems: v.problems}
	}
	v.emitWarnings()
	return v.render(b)
}

// validator accumulates violations and the per-document render state.
type validator struct {
	opts     Options
	problems []string
	// documents is the bundle being validated, kept for cross-document link
	// resolution and for rendering after validation succeeds.
	documents []Document
	// docKeys maps a document key to its index, for cross-document links.
	docKeys map[string]int
	// kinds maps a document index to key -> item kind, so link targets can be
	// checked without re-walking the tree.
	kinds map[int]map[string]string
	// additions holds mapped statuses that extend a document's enum, keyed by
	// document index.
	additions map[int][]string
	// ids maps a document index to key -> rendered requirement ID, so links can
	// be resolved to the exact ref they become.
	ids map[int]map[string]string
	// provenance records the documents where a status had to fall back to the
	// default, keyed by document index: the rendered schema must declare the
	// x-reqmd.source-status attribute it then carries.
	provenance map[int]bool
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

func (v *validator) validate(b *Bundle) {
	v.documents = b.Documents
	v.docKeys = make(map[string]int, len(b.Documents))
	v.additions = make(map[int][]string, len(b.Documents))

	if b.Schema != SchemaURL {
		v.addf("bundle $schema is %q, want %q", b.Schema, SchemaURL)
	}
	if len(b.Documents) == 0 {
		v.addf("bundle has no documents")
		return
	}

	// Pass 1: document identity, so cross-document links can resolve.
	for i := range b.Documents {
		d := &b.Documents[i]
		if d.Key == "" {
			v.addf("document %d has no key", i)
			continue
		}
		if strings.ContainsAny(d.Key, "/") || strings.ContainsAny(d.Key, " \t\n\r\v\f") {
			v.addf("document %q: key must not contain '/' or whitespace", d.Key)
			continue
		}
		if prev, dup := v.docKeys[d.Key]; dup {
			v.addf("document key %q is used by both document %d and %d", d.Key, prev+1, i+1)
			continue
		}
		v.docKeys[d.Key] = i
	}

	// Pass 1b: key -> kind and key -> rendered ID per document, so a link can be
	// resolved to the exact trace ref it becomes while the content pass walks
	// the tree.
	v.kinds = make(map[int]map[string]string, len(b.Documents))
	v.ids = make(map[int]map[string]string, len(b.Documents))
	for i := range b.Documents {
		v.kinds[i] = map[string]string{}
		v.ids[i] = map[string]string{}
		var walk func(items []Item)
		walk = func(items []Item) {
			for j := range items {
				if k := items[j].Key; k != "" {
					v.kinds[i][k] = items[j].Kind
					if items[j].Kind == KindRequirement {
						v.ids[i][k] = b.Documents[i].itemID(k)
					}
				}
				walk(items[j].Children)
			}
		}
		walk(b.Documents[i].Items)
	}

	// Pass 1c: identity the renderer derives, which reqmd constrains tree-wide.
	v.validateDerivedIdentity()

	// Pass 2: per-document content.
	for i := range b.Documents {
		v.validateDocument(i, &b.Documents[i])
	}

	if v.total > len(v.problems) {
		v.problems = append(v.problems, fmt.Sprintf("… and %d more (only the first %d violations are shown)",
			v.total-len(v.problems), maxProblems))
	}
}

// known reports whether a document passed the identity pass, so the rules that
// depend on its key should run for it.
func (v *validator) known(idx int) bool {
	d := &v.documents[idx]
	return d.Key != "" && v.docKeys[d.Key] == idx
}

// validateDerivedIdentity rejects a bundle whose rendered tree cannot be valid,
// even though the bundle itself is well-formed: reqmd rejects two documents
// sharing an id-prefix, resolves cross-document refs through the document-id,
// and requires requirement IDs to be unique across the whole tree. Every check
// here is on a value the renderer computes, not on one the producer wrote.
func (v *validator) validateDerivedIdentity() {
	prefixes := make(map[string]int, len(v.documents))
	documentIDs := make(map[string]int, len(v.documents))
	ids := make(map[string]string, len(v.documents))

	for i := range v.documents {
		d := &v.documents[i]
		if !v.known(i) {
			continue
		}
		if p := d.prefix(); p != "" {
			if prev, dup := prefixes[p]; dup {
				v.addf("document %q: id-prefix %q is also used by document %q; reqmd rejects a prefix shared by two documents",
					docName(d), p, docName(&v.documents[prev]))
			} else {
				prefixes[p] = i
			}
		}
		if d.XReqmd != nil && d.XReqmd.DocumentID != "" {
			if prev, dup := documentIDs[d.XReqmd.DocumentID]; dup {
				v.addf("document %q: document-id %q is also used by document %q; cross-document refs would be ambiguous",
					docName(d), d.XReqmd.DocumentID, docName(&v.documents[prev]))
			} else {
				documentIDs[d.XReqmd.DocumentID] = i
			}
		}

		local := make(map[string]string, len(d.Items))
		var walk func(items []Item, path []string)
		walk = func(items []Item, path []string) {
			for j := range items {
				it := &items[j]
				here := append(append([]string(nil), path...), itemLabel(it))
				if it.Kind == KindRequirement && it.Key != "" {
					id := d.itemID(it.Key)
					where := docName(d) + "/" + strings.Join(here, "/")
					if _, dup := local[id]; !dup {
						local[id] = where
						if prev, taken := ids[id]; taken {
							v.addf("document %q: requirement %q produces the ID %q, which %q already produces",
								docName(d), strings.Join(here, "/"), id, prev)
						} else {
							ids[id] = where
						}
					}
				}
				walk(it.Children, here)
			}
		}
		walk(d.Items, nil)
	}
}

func (v *validator) validateDocument(idx int, d *Document) {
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
	// Keys are document-local, so uniqueness is checked per document.
	seen := make(map[string]string, len(d.Items))
	v.validateItems(idx, d, d.Items, nil, 0, seen)

	// `required` must actually be satisfied by every requirement.
	requiredSet := make(map[string]struct{}, len(d.Required))
	for _, name := range d.Required {
		requiredSet[name] = struct{}{}
	}
	if len(requiredSet) > 0 {
		var walk func(items []Item, path []string)
		walk = func(items []Item, itemPath []string) {
			for i := range items {
				it := &items[i]
				here := append(append([]string(nil), itemPath...), itemLabel(it))
				if it.Kind == KindRequirement {
					for _, name := range d.Required {
						if writerOwned(name) {
							continue
						}
						if _, ok := it.Fields[name]; !ok {
							v.addf("document %q: requirement %q is missing required attribute %q",
								docName(d), strings.Join(here, "/"), name)
						}
					}
				}
				walk(it.Children, here)
			}
		}
		walk(d.Items, []string{docName(d)})
	}
}

func (v *validator) validateItems(idx int, d *Document, items []Item, itemPath []string, depth int, seen map[string]string) {
	for i := range items {
		it := &items[i]
		here := append(append([]string(nil), itemPath...), itemLabel(it))
		where := strings.Join(here, "/")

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
			if it.Key != "" {
				if err := checkRenderedID(d.itemID(it.Key)); err != nil {
					v.addf("document %q: %q (key %q): %v", docName(d), where, it.Key, err)
				}
			}
			if prev, dup := seen[it.Key]; dup && it.Key != "" {
				v.addf("document %q: key %q is used by both %q and %q", docName(d), it.Key, prev, where)
			}
			seen[it.Key] = where
			if err := checkSingleLine("requirement title", it.Title); err != nil {
				v.addf("document %q: %q: %v", docName(d), where, err)
			}
			v.validateFields(d, it, where)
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
				if prev, dup := seen[it.Key]; dup {
					v.addf("document %q: key %q is used by both %q and %q", docName(d), it.Key, prev, where)
				}
				seen[it.Key] = where
			}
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

		if it.Kind == KindRequirement {
			v.validateLinks(idx, d, it, where)
			v.validateRefs(d, it, where)
			v.validateStatus(idx, d, it, where)
		}

		if depth > maxRenderDepth {
			v.addf("document %q: %q would render heading level %d; Markdown allows six (flatten in the producer)",
				docName(d), where, 2+depth)
		}
		v.validateItems(idx, d, it.Children, here, depth+1, seen)
	}
}

func (v *validator) validateFields(d *Document, it *Item, where string) {
	// A document that declares no properties renders a closed schema, so every
	// attribute it writes would be rejected downstream.
	if len(it.Fields) > 0 && len(d.Properties) == 0 {
		v.addf("document %q: %q has attributes but the document declares no properties", docName(d), where)
	}
	// Sorted so the report is stable and the problem cap never hides a
	// different subset on each run.
	for _, name := range sortedKeys(it.Fields) {
		val := it.Fields[name]
		if reason, reserved := reservedAttrs[name]; reserved {
			v.addf("document %q: %q: attribute %q is reserved: %s", docName(d), where, name, reason)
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

func (v *validator) validateLinks(idx int, d *Document, it *Item, where string) {
	for _, link := range it.Links {
		targetDoc, targetKey := idx, link
		if docKey, key, qualified := cutDocRef(link); qualified {
			j, ok := v.docKeys[docKey]
			if !ok {
				v.addf("document %q: %q links to unknown document %q", docName(d), where, docKey)
				continue
			}
			targetDoc, targetKey = j, key
		}
		kind, found := v.lookup(targetDoc, targetKey)
		switch {
		case !found:
			v.addf("document %q: %q links to %q, which is not in the bundle", docName(d), where, link)
		case kind != KindRequirement:
			v.addf("document %q: %q links to %q, which is a section; links may only target requirements",
				docName(d), where, link)
		default:
			ref, err := v.resolveLink(idx, link)
			if err != nil {
				v.addf("document %q: %q: %v", docName(d), where, err)
			} else if !IsTraceRef(ref) {
				v.addf("document %q: %q links to %q, which renders the trace ref %q; reqmd requires %s",
					docName(d), where, link, ref, traceRefGrammar)
			}
		}
	}
}

// validateRefs rejects an external ref the rendered trace list cannot carry.
// The ref is passed through verbatim, so a wording outside reqmd's grammar makes
// the document fail `reqmd check` after a successful import.
func (v *validator) validateRefs(d *Document, it *Item, where string) {
	for _, ref := range it.Refs {
		if !IsTraceRef(ref) {
			v.addf("document %q: %q refs %q, which is not a reqmd requirement ID; reqmd requires %s",
				docName(d), where, ref, traceRefGrammar)
		}
	}
}

// lookup finds an item by key in a document and returns its kind.
func (v *validator) lookup(idx int, key string) (string, bool) {
	kind, ok := v.kinds[idx][key]
	return kind, ok
}

func (v *validator) validateStatus(idx int, d *Document, it *Item, where string) {
	if it.Status == "" {
		return
	}
	mapped, ok := v.opts.StatusMap[it.Status]
	if !ok {
		// No mapping: a value that already looks like a reqmd status passes
		// through (and extends the enum when it is not a built-in).
		if !isReqmdStatus(it.Status) {
			// A foreign word ("In Review"): the renderer falls back to the
			// default and keeps the original as provenance, rather than
			// rejecting a producer for using its own vocabulary.
			v.provenance[idx] = true
			v.warnf("document %q: status %q is not a reqmd status; rendered as approved and kept as x-reqmd.source-status (map it with --status-map %q=<status>)",
				docName(d), it.Status, it.Status)
			return
		}
		v.recordAddition(idx, it.Status)
		return
	}
	if !isReqmdStatus(mapped) {
		v.addf("document %q: %q maps status %q to %q, which is not a valid reqmd status value",
			docName(d), where, it.Status, mapped)
		return
	}
	v.recordAddition(idx, mapped)
}

// recordAddition extends a document's status enum for a non-built-in status.
func (v *validator) recordAddition(idx int, status string) {
	if isBuiltinStatus(status) {
		return
	}
	v.additions[idx] = append(v.additions[idx], status)
}

// isBuiltinStatus reports whether a status is one of reqmd's built-ins.
func isBuiltinStatus(s string) bool {
	switch s {
	case "draft", "approved", "rejected", "deferred":
		return true
	}
	return false
}

// isReqmdStatus reports whether a value is a status reqmd can carry: a built-in
// or a valid x-reqmd.additional-status-values token.
func isReqmdStatus(s string) bool {
	return isBuiltinStatus(s) || statusAdditionPattern.MatchString(s)
}

func (v *validator) render(b *Bundle) ([]writer.File, error) {
	var files []writer.File
	written := make(map[string]string)

	for i := range b.Documents {
		d := &b.Documents[i]
		dir, err := cleanRelDir(d.Dir())
		if err != nil {
			return nil, fmt.Errorf("document %q: %w", docName(d), err)
		}
		name, err := cleanFileName(d.FileName())
		if err != nil {
			return nil, fmt.Errorf("document %q: %w", docName(d), err)
		}

		schema, err := v.renderSchema(i, d)
		if err != nil {
			return nil, err
		}
		if err := add(&files, written, dir, "schema.yaml", []byte(writer.GeneratedMarker+"\n"+schema)); err != nil {
			return nil, err
		}
		if len(d.Items) == 0 {
			continue
		}
		items, err := v.renderItems(i, d, d.Items, 0)
		if err != nil {
			return nil, err
		}
		md, err := writer.RenderDocument(d.Title, d.Body, items)
		if err != nil {
			return nil, err
		}
		if err := add(&files, written, dir, name, []byte(md)); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// renderItems flattens the item tree into render order, resolving IDs, links,
// the status mapping and each item's heading depth.
func (v *validator) renderItems(idx int, d *Document, items []Item, depth int) ([]writer.Item, error) {
	out := make([]writer.Item, 0, len(items))
	for i := range items {
		it := &items[i]
		wi := writer.Item{
			Kind:  it.Kind,
			Title: it.Title,
			Body:  it.Body,
			Depth: depth,
		}
		if it.Kind == KindRequirement {
			wi.ID = d.itemID(it.Key)
			wi.Trace = append(wi.Trace, it.Refs...)
			for _, link := range it.Links {
				resolved, err := v.resolveLink(idx, link)
				if err != nil {
					return nil, fmt.Errorf("document %q: %w", docName(d), err)
				}
				wi.Trace = append(wi.Trace, resolved)
			}
			status, original := v.mapStatus(it.Status)
			wi.Status = status
			wi.Fields = it.Fields
			if original != "" {
				// Copy: the injection must not leak back into the caller's
				// bundle, which would make a second Build of the same value fail
				// now that the name is reserved for producers.
				wi.Fields = make(map[string]any, len(it.Fields)+1)
				for k, val := range it.Fields {
					wi.Fields[k] = val
				}
				wi.Fields[provenanceAttr] = original
			}
		}
		out = append(out, wi)
		children, err := v.renderItems(idx, d, it.Children, depth+1)
		if err != nil {
			return nil, err
		}
		out = append(out, children...)
	}
	return out, nil
}

// mapStatus returns the reqmd status to render and, when the source value could
// not be mapped, the original value to preserve as provenance.
func (v *validator) mapStatus(status string) (mapped, original string) {
	if status == "" {
		return "approved", ""
	}
	if m, ok := v.opts.StatusMap[status]; ok {
		return m, ""
	}
	if isReqmdStatus(status) {
		return status, ""
	}
	return "approved", status
}

// resolveLink renders a link as the trace ref it becomes: the target's prefixed
// ID, qualified by its document-id (or directory) when the link crosses
// documents.
func (v *validator) resolveLink(sourceDoc int, link string) (string, error) {
	docKey, key, qualified := cutDocRef(link)
	if !qualified {
		if ref, ok := v.ids[sourceDoc][link]; ok {
			return ref, nil
		}
		return "", fmt.Errorf("link %q does not resolve", link)
	}
	j, ok := v.docKeys[docKey]
	if !ok {
		return "", fmt.Errorf("link %q names unknown document %q", link, docKey)
	}
	ref, ok := v.ids[j][key]
	if !ok {
		return "", fmt.Errorf("link %q does not resolve", link)
	}
	return qualifyRef(&v.documents[j], ref), nil
}

// qualifyRef renders a cross-document trace ref. reqmd resolves
// "<document-id>/<id>", falling back to "<dir>/<id>", so the emitted ref uses
// the target's document-id when it has one and its directory otherwise.
func qualifyRef(target *Document, id string) string {
	if target.XReqmd != nil && target.XReqmd.DocumentID != "" {
		return target.XReqmd.DocumentID + "/" + id
	}
	if dir := target.Dir(); dir != "" {
		return dir + "/" + id
	}
	return id
}

func (v *validator) renderSchema(idx int, d *Document) (string, error) {
	m := map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"type":                 "object",
		"additionalProperties": false,
	}
	// A fallback status leaves x-reqmd.source-status on the requirement, so the
	// generated schema must declare it: the schema is closed-world.
	props := d.Properties
	if v.provenance[idx] {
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
	if d.XReqmd != nil {
		xr := d.XReqmd
		if xr.Level != "" {
			x["level"] = xr.Level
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
		if xr.RequiresTraceFrom != nil {
			x["requires-trace-from"] = *xr.RequiresTraceFrom
		}
		if xr.Upstream != nil && len(xr.Upstream.Sources) > 0 {
			x["upstream"] = map[string]any{"sources": xr.Upstream.Sources}
		}
	}
	if extra := v.additions[idx]; len(extra) > 0 {
		seen := map[string]struct{}{"draft": {}, "approved": {}, "rejected": {}, "deferred": {}}
		out := make([]string, 0, len(extra))
		for _, s := range extra {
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

// add appends a rendered file, rejecting a second document claiming the same
// output path.
func add(files *[]writer.File, written map[string]string, dir, name string, data []byte) error {
	rel := path.Join(dir, name)
	if prev, dup := written[rel]; dup {
		return fmt.Errorf("output path %q is claimed by both %q and %q", rel, prev, dir)
	}
	written[rel] = dir
	*files = append(*files, writer.File{Path: rel, Data: data})
	return nil
}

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

// FileName is the .md filename, defaulting to requirements.md.
func (d *Document) FileName() string {
	if d.XReqmd != nil && d.XReqmd.File != "" {
		return d.XReqmd.File
	}
	return "requirements.md"
}

// prefix is the ID prefix, empty for a document without x-reqmd.
func (d *Document) prefix() string {
	if d.XReqmd == nil {
		return ""
	}
	return d.XReqmd.IDPrefix
}

// itemID is the reqmd ID a requirement key renders to. It is the only place
// that joins the document prefix and the key.
func (d *Document) itemID(key string) string { return d.prefix() + key }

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
// reqmd blocks hold scalars and flat lists of scalars, never nested structures.
func checkScalarValue(name string, v any) error {
	switch val := v.(type) {
	case nil, string, bool, int, int64, float64, json.Number:
		return nil
	case []any:
		for _, item := range val {
			switch item.(type) {
			case nil, string, bool, int, int64, float64, json.Number:
			default:
				return fmt.Errorf("attribute %q: list items must be scalars, got %T", name, item)
			}
		}
		return nil
	case []string:
		return nil
	default:
		return fmt.Errorf("attribute %q: nested %T values are not supported", name, v)
	}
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
