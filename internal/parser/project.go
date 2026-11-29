package parser

import (
	"fmt"

	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/schema"
)

// FileProjection is the per-file input of a fact projection: everything the
// projection reads that does not come from the file itself.
type FileProjection struct {
	// XReqmd is the declaring document's x-reqmd block; nil when it has none.
	XReqmd *model.XReqmd
	// Compiled is the document's compiled schema. Nil means nothing is
	// validated, which is what a document whose schema failed to compile gets.
	Compiled *schema.Compiled
	// Filter is the compiled --filter expression; nil when no filter is active.
	Filter *filter.Filter
	// Refs names the attributes a relaxed --filter may reference. Their
	// presence on a requirement is recorded while the attribute map is alive,
	// because that is the only time it can be read.
	Refs []string
	// Fact holds the per-requirement projection knobs.
	Fact model.FactOptions
	// AllowChunking permits the nested intra-file chunk pool.
	AllowChunking bool
	// KeepBodies retains the parsed tree and the frontmatter in the result.
	KeepBodies bool
}

// Projection is one file's projected fact form, plus the parse output a caller
// that renders prose still needs.
type Projection struct {
	Facts model.FileFacts
	// FoundRefs lists the FileProjection.Refs names this file's requirements
	// declare.
	FoundRefs []string
	// Nodes and Meta are the parsed content tree and the frontmatter, kept only
	// when FileProjection.KeepBodies is set.
	Nodes []*model.Node
	Meta  map[string]any
}

// ProjectFile parses one file and reduces it to its fact form: each
// requirement's schema validation and --filter match happen here, while its
// attribute map is still alive, and the tree is released on return unless
// KeepBodies is set.
//
// It is the one file→facts projection in the pipeline. `check` streams it and
// the resident workspace projects each file with it, so the two can differ only
// in where the bytes come from and where the result is stored.
func ProjectFile(path string, src []byte, p FileProjection) (Projection, error) {
	nodes, title, meta, err := ParseSrc(src, path, ParseOptions{
		AllowChunking: p.AllowChunking,
		DropBodies:    !p.KeepBodies,
	})
	if err != nil {
		return Projection{}, fmt.Errorf("parsing %s: %w", path, err)
	}

	reqs := model.CollectRequirements(nodes)
	facts := model.FileFacts{
		Meta: model.DocFileMeta{Title: title},
		Reqs: make([]model.ReqFact, 0, len(reqs)),
	}
	for _, req := range reqs {
		fact := model.FactFromNode(req, p.XReqmd, p.Fact)
		if p.Filter != nil {
			match, matchErr := p.Filter.Match(req)
			if matchErr != nil {
				return Projection{}, &FilterError{Expr: p.Filter.Expr(), Err: matchErr, Eval: true}
			}
			fact.FilteredIn = match
		} else {
			fact.FilteredIn = true
		}
		// Only a requirement inside the filter view is validated, and only
		// when its document's schema compiled.
		if p.Compiled != nil && fact.FilteredIn {
			if verr := p.Compiled.Validate(req.Attrs); verr != nil {
				facts.ValErrors = append(facts.ValErrors, model.FactFinding{
					File:    req.Source,
					ReqID:   req.ID,
					Message: verr.Error(),
				})
			}
		}
		facts.Reqs = append(facts.Reqs, fact)
	}

	// Only a relaxed filter can reference an attribute no schema declares, and
	// only the names on this file's requirements can settle it, so presence is
	// recorded while the attribute map is still here.
	var foundRefs []string
	for _, ref := range p.Refs {
		for _, req := range reqs {
			if _, ok := req.Attrs[ref]; ok {
				foundRefs = append(foundRefs, ref)
				break
			}
		}
	}

	out := Projection{Facts: facts, FoundRefs: foundRefs}
	if p.KeepBodies {
		out.Nodes, out.Meta = nodes, meta
	}
	return out, nil
}
