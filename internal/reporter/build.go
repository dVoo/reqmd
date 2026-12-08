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
// compile is still listed with its requirement rows, all marked unvalidated,
// but none of them is counted or validated: there is nothing to validate them
// against.
//
// A requirement is counted once per document however many times the document
// declares its ID: the report renders one row per distinct ID, so the document
// count (and the summary total built from it) counts distinct IDs too. A
// declaration the graph dropped as a duplicate ID is therefore not an extra
// requirement.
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
			header.Unvalidated = true
			r.ParseErrors = append(r.ParseErrors, ParseError{
				File:    doc.Path,
				Message: "compiling schema: " + doc.SchemaErr,
			})
		}
		seen := make(map[string]struct{})
		for j := range doc.Files {
			file := &doc.Files[j]
			for k := range file.Reqs {
				id := file.Reqs[k].ID
				if !filter.InSet(filterSet, id) {
					continue
				}
				if _, dup := seen[id]; dup {
					continue
				}
				seen[id] = struct{}{}
				header.ReqIDs = append(header.ReqIDs, id)
			}
			for _, ve := range file.ValErrors {
				if filter.InSet(filterSet, ve.ReqID) {
					r.ValErrors = append(r.ValErrors, ValidationError{File: ve.File, Line: ve.Line, ReqID: ve.ReqID, Message: ve.Message})
				}
			}
		}
		header.ReqCount = len(header.ReqIDs)
		if schemaOK {
			r.TotalReqs += header.ReqCount
		}
		r.DocHeaders = append(r.DocHeaders, header)
	}
	r.ParseErrors = append(r.ParseErrors, parseErrors...)
	r.NewIndex()
	return r
}
