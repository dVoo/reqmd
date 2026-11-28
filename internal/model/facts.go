package model

import "strings"

// This file defines the fact form of a document: the flat, path-independent
// record of everything the graph, the checks and the report read, with the
// parsed content tree and every attribute map released. It is what a streamed
// Pass 1 produces (internal/parser.StreamFacts) and what the graph is built
// from (internal/graph.NewFromFacts), so validation never has to keep a whole
// tree alive.

// FileKind discriminates what a FileFacts record holds. Requirement facts are
// the only kind produced today; FileKindResult reserves the slot for the
// verification-results fast path, so FileFacts never needs reshaping.
type FileKind uint8

const (
	// FileKindReq is a parsed authored .md file: requirements, their trace
	// refs and their schema validation findings.
	FileKindReq FileKind = iota + 1
	// FileKindResult is reserved for a verification-results file.
	FileKindResult
)

// ResultFact is one verification result in a FileFacts of kind
// FileKindResult. It is deliberately empty: --results entries are still
// synthesized into requirement facts (internal/verify), so nothing fills this
// slice yet and the results fast path owns its fields.
type ResultFact struct{}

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
}

// FileFacts is one file's streamed Pass-1 output. It holds no attribute maps
// and no prose.
type FileFacts struct {
	Kind      FileKind
	Meta      DocFileMeta
	Reqs      []ReqFact
	Results   []ResultFact // nil for FileKindReq
	ValErrors []FactFinding
	// ParseErr is the file's read/parse failure, empty when it parsed. The
	// streaming callers abort on it, so it exists for the fact cache, which
	// needs to record that a file cannot produce facts.
	ParseErr string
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
	RequiresTraceFrom    []string
	Suppressions         []string
	TraceRefs            []TraceRefFact
	Level                int
	Kind                 Kind
	Version              int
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
	XReqmd *XReqmd
	Path   string
	// SchemaTitle is the schema's `$id`/`title` spelling the report shows as
	// the document title (schema.Title).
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
}

// FactFromNode projects one parsed requirement onto its fact form. The
// document's x-reqmd block supplies the declarations that are inherited per
// requirement (external, mandatory disposition).
func FactFromNode(req *Node, xr *XReqmd, opts FactOptions) ReqFact {
	f := ReqFact{
		ID:                req.ID,
		ParentID:          req.ParentID,
		File:              req.Source,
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
	if xr != nil {
		f.External = xr.External
		f.MandatoryDisposition = xr.MandatoryDisposition
	}
	return f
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
	nodes := doc.Requirements()
	reqs := make([]ReqFact, 0, len(nodes))
	for _, req := range nodes {
		reqs = append(reqs, FactFromNode(req, doc.XReqmd, opts))
	}
	return DocFacts{
		Path:      doc.Path,
		XReqmd:    doc.XReqmd,
		Files:     []FileFacts{{Kind: FileKindReq, Meta: DocFileMeta{Title: doc.Title}, Reqs: reqs}},
		Synthetic: doc.Synthetic,
	}
}
