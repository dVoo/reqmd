package reporter

import (
	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// Build turns streamed Pass-1 facts plus the trace checks into the validation
// report. It is the one report builder: `check` and the resident workspace both
// feed it their facts, so the two cannot render different reports.
//
// parseErrors holds the findings that are not a document's schema failure
// (unreadable or unparsable files, a trace graph that failed to build); they
// are appended after the documents, so schema failures come first in document
// order and the fatal pipeline error last. A document whose schema failed to
// compile is still listed, but its requirements are never counted or
// validated: there is nothing to validate them against.
//
// filterSet scopes the report to the --filter view; a nil set means no filter is
// active. filterExpr is what the report echoes back as the active filter.
func Build(docs []model.DocFacts, parseErrors []ParseError, filterExpr string, filterSet map[string]struct{}, checks []graph.CheckResult, strict bool) *Report {
	r := &Report{
		Strict:      strict,
		Filter:      filterExpr,
		GraphChecks: checks,
	}
	for i := range docs {
		doc := &docs[i]
		header := DocHeader{Path: doc.Path, Title: doc.SchemaTitle}
		schemaOK := doc.SchemaErr == ""
		if !schemaOK {
			r.ParseErrors = append(r.ParseErrors, ParseError{
				File:    doc.Path,
				Message: "compiling schema: " + doc.SchemaErr,
			})
		}
		first := len(r.ValErrors)
		for j := range doc.Files {
			file := &doc.Files[j]
			for k := range file.Reqs {
				if id := file.Reqs[k].ID; filter.InSet(filterSet, id) {
					header.ReqIDs = append(header.ReqIDs, id)
				}
			}
			for _, ve := range file.ValErrors {
				if filter.InSet(filterSet, ve.ReqID) {
					r.ValErrors = append(r.ValErrors, ValidationError{File: ve.File, ReqID: ve.ReqID, Message: ve.Message})
				}
			}
		}
		header.ReqCount = len(header.ReqIDs)
		if schemaOK {
			r.TotalReqs += header.ReqCount
			// A requirement with several findings is invalid once, so the
			// remainder of the counted requirements validated cleanly.
			r.ValidReqs += header.ReqCount - countInvalid(r.ValErrors[first:], header.ReqIDs)
		}
		r.DocHeaders = append(r.DocHeaders, header)
	}
	r.ParseErrors = append(r.ParseErrors, parseErrors...)
	r.NewIndex()
	return r
}

// countInvalid counts the distinct requirements among ids that have at least
// one Pass-1 finding.
func countInvalid(errs []ValidationError, ids []string) int {
	if len(errs) == 0 {
		return 0
	}
	inDoc := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		inDoc[id] = struct{}{}
	}
	invalid := make(map[string]struct{})
	for _, ve := range errs {
		if _, ok := inDoc[ve.ReqID]; ok {
			invalid[ve.ReqID] = struct{}{}
		}
	}
	return len(invalid)
}
