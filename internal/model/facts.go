package model

import "strings"

// This file defines the fact form of a document: the flat, path-independent
// record of everything the graph, the checks and the report read, with the
// parsed content tree and every attribute map released. It is what a streamed
// Pass 1 produces (internal/parser.StreamFacts) and what the graph is built
// from (internal/graph.NewFromFacts), so validation never has to keep a whole
// tree alive.

// DocFileMeta is the per-file document metadata: path-independent, so a file
// rename keeps its facts valid. Only the h1 title is retained — YAML
// frontmatter is not read by any consumer of facts.
type DocFileMeta struct {
	Title string
}

// FactFinding is a Pass-1 finding that belongs to one requirement rather than
// to the graph: a schema validation failure. Suppression is a reqmd-block
// attribute, so no other Pass-1 finding exists.
type FactFinding struct {
	File    string
	ReqID   string
	Message string
	// Line is the 1-based line of the failing requirement's heading, 0 when the
	// parser could not locate it. It lets a finding deep-link into the file.
	Line int
}

// FileFacts is one file's streamed Pass-1 output. It holds no attribute maps
// and no prose.
type FileFacts struct {
	Meta      DocFileMeta
	Reqs      []ReqFact
	ValErrors []FactFinding
}

// TraceRefFact is one `trace` entry of a requirement, split into the parts the
// graph resolves and the checks read.
type TraceRefFact struct {
	// Ref is the reference with its `~N` pin stripped: the form the graph
	// resolves to a requirement ID.
	Ref string
	// Target is the resolved requirement ID, filled in by the graph build. It
	// is empty for a reference that does not resolve (a broken-ref finding).
	Target string
	// SourceRef is the reference exactly as authored, kept only when the
	// projecting caller sets FactOptions.KeepSourceRefs (repin rewrites it).
	SourceRef string
	Pin       int
	Pinned    bool
}

// ItemRefField describes one schema attribute declared with `format: item-ref`:
// a scalar string or array of strings whose values are requirement references.
// Segments is the path through nested object properties (a literal dotted
// property name is one segment); Path joins the segments with dots for display.
type ItemRefField struct {
	Segments []string
	Path     string
	Array    bool
}

// ItemRefFact is one horizontal item-ref value of a requirement.
type ItemRefFact struct {
	// Field/Path is the dotted attribute path the value was declared under.
	Field string
	Path  string
	// Segments is the field's schema path; a literal dotted property name is
	// one segment.
	Segments []string
	// Raw is the authored reference text, including any `~N` pin.
	Raw string
	// SourceRef is the authored reference text, retained when
	// FactOptions.KeepSourceRefs is set (repin rewrites it).
	SourceRef string
	// Ref is the reference with its `~N` pin stripped, the form the graph
	// resolves to a requirement ID.
	Ref    string
	Pin    int
	Pinned bool
}

// ReqFact is everything the graph and the report need from one requirement:
// the attribute values the checks read, no map and no prose.
type ReqFact struct {
	// Disjoint holds the projected values of the disjoint-check attributes,
	// keyed by attribute name. An absent attribute is omitted (it means
	// "applies to all", which the check treats as exempt).
	Disjoint          map[string][]string
	ID                string
	Title             string
	ParentID          string
	File              string
	Status            string
	Disposition       string
	DispositionReason string
	Verify            string
	Outcome           string
	// RequiresTraceFrom is the requirement's own `requires-trace-from`
	// expectation (nil when it declares none, empty for the explicit
	// `[]` opt-out); HasRequiresTraceFrom separates those two cases from
	// "absent", where the document default applies.
	RequiresTraceFrom []string
	Suppressions      []string
	TraceRefs         []TraceRefFact
	ItemRefs          []ItemRefFact
	Level             int
	Kind              Kind
	Version           int
	// Line is the 1-based line of the requirement's heading in File, 0 when the
	// parser could not locate it.
	Line                 int
	HasRequiresTraceFrom bool
	HasDispositionReason bool
	IsResult             bool
	IsChild              bool
	MandatoryDisposition bool
	External             bool
	// FilteredIn is true when the requirement is inside the active --filter
	// view. It is always true when no filter is active.
	FilteredIn bool
}

// DocFacts is one document directory's fact form: the document-level
// declarations the graph projects onto its nodes, plus its files' facts in
// document order.
type DocFacts struct {
	XReqmd        *XReqmd
	Path          string
	ItemRefFields []ItemRefField
	// SchemaTitle is the compiled schema's `$id`/`title` spelling the report
	// shows as the document title.
	SchemaTitle string
	// SchemaErr is the schema compile failure, empty when it compiled. A
	// document with a schema error still holds its parsed requirements: the
	// report lists them and only skips their validation.
	SchemaErr string
	Files     []FileFacts
	Synthetic bool
}

// FactOptions tunes the per-requirement projection.
type FactOptions struct {
	// DisjointAttrs names the array-typed attributes whose values are
	// projected onto every fact. Empty means no disjoint-attribute check is
	// configured.
	DisjointAttrs []string
	// KeepTitles retains each requirement's heading title. Callers that never
	// read a title (check) leave it false: every title is a fresh string per
	// requirement, and nothing on the check path reports it.
	KeepTitles bool
	// KeepSourceRefs retains every trace ref exactly as authored, which repin
	// needs to rewrite the source text.
	KeepSourceRefs bool
	// ItemRefFields names the schema attributes projected as horizontal item
	// references. Adding a field here makes FactFromNode extract its values.
	ItemRefFields []ItemRefField
}

// FactFromNode projects one parsed requirement onto its fact form. The
// document's x-reqmd block supplies the declarations that are inherited per
// requirement (external, mandatory disposition).
func FactFromNode(req *Node, xr *XReqmd, opts FactOptions) ReqFact {
	f := ReqFact{
		ID:                req.ID,
		ParentID:          req.ParentID,
		File:              req.Source,
		Line:              req.Line,
		Level:             req.Level,
		Kind:              req.Kind,
		Status:            AttrString(req.Attrs, AttrStatus),
		Disposition:       AttrString(req.Attrs, AttrDisposition),
		DispositionReason: AttrString(req.Attrs, AttrDispositionReason),
		Verify:            AttrString(req.Attrs, AttrVerify),
		Outcome:           AttrString(req.Attrs, AttrResultOutcome),
		Version:           AttrInt(req.Attrs, AttrVersion),
		Suppressions:      req.Suppressions,
		IsResult:          strings.HasPrefix(req.ID, "RESULT:"),
		IsChild:           req.ParentID != "",
		Disjoint:          DisjointValues(req.Attrs, opts.DisjointAttrs),
	}
	if opts.KeepTitles {
		f.Title = req.Title
	}
	// HasDispositionReason is the derived spelling the checks ask for: a
	// disposition needs a non-empty reason, and an empty reason reads exactly
	// like an absent one.
	f.HasDispositionReason = f.DispositionReason != ""
	// AttrStrings returns nil for an absent attribute and an empty (non-nil)
	// slice for an explicitly empty one, which is the opt-out the coverage
	// check relies on.
	if rtf := AttrStrings(req.Attrs, AttrRequiresTraceFrom); rtf != nil {
		f.RequiresTraceFrom, f.HasRequiresTraceFrom = rtf, true
	}
	// Only a `trace` array is wired (the graph reads it as []any); a ref list
	// of any other shape contributes no edges, so it contributes no facts.
	if list, ok := req.Attrs[AttrTrace].([]any); ok {
		refs := make([]TraceRefFact, 0, len(list))
		for _, item := range list {
			s, ok := item.(string)
			if !ok {
				continue
			}
			bare, pin, pinned := StripPin(s)
			ref := TraceRefFact{Ref: bare, Pin: pin, Pinned: pinned}
			if opts.KeepSourceRefs {
				ref.SourceRef = s
			}
			refs = append(refs, ref)
		}
		if len(refs) > 0 {
			f.TraceRefs = refs
		}
	}
	for _, field := range opts.ItemRefFields {
		for _, raw := range itemRefValues(req.Attrs, field.Segments) {
			bare, pin, pinned := StripPin(raw)
			ref := ItemRefFact{
				Field:    field.Path,
				Path:     field.Path,
				Segments: field.Segments,
				Raw:      raw,
				Ref:      bare,
				Pin:      pin,
				Pinned:   pinned,
			}
			if opts.KeepSourceRefs {
				ref.SourceRef = raw
			}
			f.ItemRefs = append(f.ItemRefs, ref)
		}
	}
	if xr != nil {
		f.External = xr.External
		f.MandatoryDisposition = xr.MandatoryDisposition
	}
	return f
}

// itemRefValues reads the item-ref value at segments from a requirement's
// attribute map. Nested object properties are traversed segment by segment;
// a literal dotted property key is accepted at any level as a fallback. Scalar
// strings and arrays of strings both contribute their string values; every
// other shape is ignored (schema validation reports it).
func itemRefValues(attrs map[string]any, segments []string) []string {
	v, ok := lookupAttrPath(attrs, segments)
	if !ok {
		return nil
	}
	switch val := v.(type) {
	case string:
		return []string{val}
	case []any:
		var out []string
		for _, item := range val {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return val
	default:
		return nil
	}
}

// lookupAttrPath resolves segments inside a nested attribute map, falling back
// to a literal dotted key joining the remaining segments at each level.
func lookupAttrPath(m map[string]any, segments []string) (any, bool) {
	if len(segments) == 0 {
		return nil, false
	}
	if len(segments) == 1 {
		v, ok := m[segments[0]]
		return v, ok
	}
	if child, ok := m[segments[0]]; ok {
		if cm, ok := child.(map[string]any); ok {
			if v, found := lookupAttrPath(cm, segments[1:]); found {
				return v, true
			}
		}
	}
	if v, ok := m[strings.Join(segments, ".")]; ok {
		return v, true
	}
	return nil, false
}

// DisjointValues projects the values of the named array attributes of a
// requirement. Absent attributes are not stored: an absent value means
// "applies to all" and is exempt from the disjoint-attribute check. This is the
// projection graph.disjointValues performs from the parsed model; facts have to
// project it themselves because the attribute map is gone by then.
func DisjointValues(attrs map[string]any, names []string) map[string][]string {
	var vals map[string][]string
	for _, attr := range names {
		if s := AttrStrings(attrs, attr); len(s) > 0 {
			if vals == nil {
				vals = make(map[string][]string, len(names))
			}
			vals[attr] = s
		}
	}
	return vals
}

// DocFactsFromDocument projects a parsed document onto its fact form. It is how
// a document that was never parsed from disk joins a fact set — the synthesized
// verification-results document joining the check pipeline.
func DocFactsFromDocument(doc Document, opts FactOptions) DocFacts {
	if len(opts.ItemRefFields) == 0 {
		opts.ItemRefFields = doc.ItemRefFields
	}
	nodes := doc.Requirements()
	reqs := make([]ReqFact, 0, len(nodes))
	for _, req := range nodes {
		reqs = append(reqs, FactFromNode(req, doc.XReqmd, opts))
	}
	return DocFacts{
		Path:          doc.Path,
		XReqmd:        doc.XReqmd,
		ItemRefFields: doc.ItemRefFields,
		Files:         []FileFacts{{Meta: DocFileMeta{Title: doc.Title}, Reqs: reqs}},
		Synthetic:     doc.Synthetic,
	}
}
