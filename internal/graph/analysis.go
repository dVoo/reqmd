package graph

// Coverage states reported in NodeCoverage.State. They describe what the
// requires-trace-from check concluded for a single requirement, so exports
// never infer coverage from link presence.
const (
	CoverageCovered     = "covered"
	CoverageMissing     = "missing-coverage"
	CoverageNotRequired = "not-required"
	CoverageUnresolved  = "unresolved"
)

// CoverageMiss is one unmet `requires-trace-from` expectation. Unknown is
// true when the expected source names no known document-id or level.
type CoverageMiss struct {
	From    string
	Unknown bool
}

// NodeCoverage is the presentation view of one requirement's upstream
// coverage: the same conclusion checkRequiresTraceFromCoverage reaches,
// without the CheckResult wrapper. Misses is empty unless State is
// CoverageMissing or CoverageUnresolved; Drafts counts in-filter inbound
// requirements ignored by the status gate.
type NodeCoverage struct {
	State  string
	Misses []CoverageMiss
	Drafts int
}

// TraceLink is one declared `trace` reference with its resolution and
// version-pin state. Resolved is false for a dangling ref; ID is empty in that
// case. Direction is "outdated", "predated", or "" for a
// current/unpinned link, using the same skip rules as the version-pin check.
type TraceLink struct {
	Ref       string
	ID        string
	Pin       int
	Version   int
	Direction string
	Pinned    bool
	Resolved  bool
}
