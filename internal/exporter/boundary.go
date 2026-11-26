// Package exporter renders parsed reqmd documents into portable formats:
// standalone HTML, CSV, and the LadybugDB graph export.
package exporter

import "github.com/dVoo/reqmd/internal/model"

// DocBoundary describes a document directory's position in the V-model chain.
// IsRoot is true when the document has no upstream sources (or is
// declared external). IsLeaf is true when no other document references
// it as an upstream source.
type DocBoundary = model.DocBoundary

// ComputeDocBoundaries returns the boundary for each document directory path.
// It forwards to the shared implementation in internal/model so the exported
// HTML and the Pass 2 trace checks can never disagree about the V-model
// topology.
func ComputeDocBoundaries(docs []model.Document) map[string]DocBoundary {
	return model.ComputeDocBoundaries(docs)
}
