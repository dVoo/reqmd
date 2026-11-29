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

// CoverageMissKind says which expectation a CoverageMiss reports as unmet: an
// explicit `requires-trace-from` source nothing traces from, one that names no
// known document-id or level, or — for a requirement that declares no
// expectation — no inbound trace at all or no outbound reference.
type CoverageMissKind uint8

const (
	CoverageMissMissing CoverageMissKind = iota
	CoverageMissUnknown
	CoverageMissUntraced
	CoverageMissNoDownstream
)

// CoverageMiss is one unmet coverage expectation. From names the expectation
// and is empty for the two kinds a requirement declares none of (untraced,
// no-downstream).
type CoverageMiss struct {
	From string
	Kind CoverageMissKind
}

// NodeCoverage is the one coverage conclusion for a requirement, from which
// both the coverage check and the HTML coverage view are derived. Misses lists
// every unmet expectation (so a covered requirement can still report a missing
// outbound reference), and Drafts counts in-filter inbound requirements the
// status gate ignored.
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
