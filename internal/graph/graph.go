// Package graph builds a pure Go in-memory adjacency graph from parsed
// requirement documents and runs Pass 2 trace validation checks: broken
// references, circular dependencies, requires-trace-from coverage,
// disposition, ID prefix, version-pin staleness, and outcome-gated
// checks (missing-verdict, failing-verdict) per the reqmd validation
// pipeline.
//
// The graph lives only for the duration of a single CLI invocation — no
// persistent database or temp files are used.
//
// Trace references resolve by document-id (preferred) or by bare
// requirement ID (when globally unique). Path-qualified references
// (e.g. "03-software/SW-001") are no longer supported — use document-id
// prefixed references (e.g. "software/SW-001") instead.
package graph

import (
	"github.com/dVoo/reqmd/internal/filter"
	"github.com/dVoo/reqmd/internal/model"
	"slices"
	"strings"
)

// Check result severity levels.
const (
	LevelError   = "ERROR"
	LevelWarning = "WARNING"
	LevelInfo    = "INFO"
)

// Machine-readable check codes. Every finding carries one, so callers can key
// on a stable identifier instead of matching message text. The code doubles as
// the `reqmd-suppress` name for the checks that support suppression.
const (
	CodeVersionPin            = "version-pin"
	CodeMissingVerdict        = "missing-verdict"
	CodeFailingVerdict        = "failing-verdict"
	CodeVerdict               = "verdict"
	CodeBrokenRef             = "broken-ref"
	CodeMissingParent         = "missing-parent"
	CodeDuplicateID           = "duplicate-id"
	CodeDuplicateDocumentID   = "duplicate-document-id"
	CodeDocTokenCollision     = "doc-token-collision"
	CodeUnknownUpstream       = "unknown-upstream"
	CodeUndeclaredUpstream    = "undeclared-upstream"
	CodeCircular              = "circular"
	CodeUnknownCoverageSource = "unknown-coverage-source"
	CodeMissingCoverage       = "missing-coverage"
	// CodeCoverageSource opts a requirement out of the whole coverage
	// expectation, whatever kind of miss it would otherwise report.
	CodeCoverageSource       = "requires-trace-from-coverage"
	CodeUntraced             = "untraced"
	CodeNoDownstream         = "no-downstream"
	CodeDispositionReason    = "disposition-reason"
	CodeMandatoryDisposition = "mandatory-disposition"
	CodeIDPrefix             = "id-prefix"
	CodeDisjointAttribute    = "disjoint-attribute"
	CodeUnboundResult        = "unbound-result"
)

// Version-pin direction values.
const (
	DirOutdated = "outdated"
	DirPredated = "predated"
)

// CheckResult describes a single Pass 2 trace validation finding.
type CheckResult struct {
	Level     string // one of LevelError, LevelWarning, LevelInfo
	Code      string // machine-readable check identifier (e.g. "version-pin")
	Direction string // "outdated" | "predated" — only set for version-pin findings
	Outcome   string // verification verdict (pass|fail|skipped|inconclusive); only set for CodeVerdict
	ReqID     string
	File      string
	// Line is the 1-based line of the requirement's heading in File, 0 when
	// the finding belongs to no requirement or its line is unknown.
	Line    int
	Message string
}

// docMeta is the per-document projection every graph keeps, so a node can name
// its document and the document-level checks work without the parsed model.
type docMeta struct {
	dir          string // cleaned document directory
	documentID   string
	typeName     string
	idPrefix     string
	upstream     []string // raw x-reqmd.upstream token entries
	start        int      // first node slot owned by this document
	count        int      // number of node slots owned by this document
	ignoreStatus bool
	external     bool
	synthetic    bool
}

// Node flags. A requirement's boolean state packs into one word, because the
// record is a fixed-size, pointer-free value: a million nodes are one dense
// array with no per-node allocation.
const (
	flagExternal uint32 = 1 << iota
	flagIsResult
	flagIsChild
	// flagSynthetic marks nodes that come from a synthetic document (produced
	// by internal/verify), not from authored Markdown on disk. Synthetic nodes
	// have no schema, no ID prefix, and no source file that tooling may rewrite
	// in place (repin skips them). RESULT: pseudo-requirements are synthetic;
	// future synthesized test-case nodes will be too.
	flagSynthetic
	// flagSection marks a section node in a hand-built facts set. Both
	// production projections (graph.New and parser.ProjectFile) emit only
	// requirements, so this is defensive: NewFromFacts is a public input and
	// checks that must not blame a section skip it.
	flagSection
	flagMandatoryDisposition
	// flagHasDispositionReason records a disposition reason with non-blank
	// content, which is what the disposition check asks for. The reason text is
	// never reported, so the node does not keep it.
	flagHasDispositionReason
)

// CachedNode is the graph's per-requirement record. Every field is a small
// integer index or an interned value id — no string, slice, map or pointer — so
// the record allocates nothing and stays 48 bytes at 1M requirements. Strings
// live in the graph's arena and tables (ids, files, strs, titles), the
// collections in graph-level tables, and the adjacency in edgeCSR.
//
// Nodes live in the dense Graph.nodes slice; a slot is stable for the lifetime
// of the graph, so a slot never dangles.
type CachedNode struct {
	// rtfIdx indexes Graph.rtfLists (0 = no expectation, 1 = the explicit empty
	// opt-out), supIdx Graph.suppressions (0 = none), disjointIdx
	// Graph.disjoints (0 = no values), titleIdx Graph.titles, docIdx
	// Graph.docMeta and fileIdx Graph.files/Graph.fileDirs.
	docIdx      uint32
	fileIdx     uint32
	titleIdx    uint32
	rtfIdx      uint32
	supIdx      uint32
	disjointIdx uint32
	// version is the authored upstream version; it is 64-bit because the
	// public pin API is `int` and an authored `version: 3000000000` must not
	// truncate (it would invert the pin direction).
	version int64
	// The interned values sit after version so the record pads to 48 bytes
	// instead of 56: 24 (indices) + 8 (version) + 8 (values) + 4 (flags).
	statusID  uint16
	dispID    uint16
	verifyID  uint16
	outcomeID uint16
	// line is the 1-based heading line, 0 when the parser could not locate it.
	// It fits the record's tail padding, so 48 bytes stay 48 bytes.
	line  uint32
	flags uint32
}

// Graph wraps a dense node slice with the indexes the Pass 2 checks need. It
// is built once from parsed documents and queried by the check methods.
type Graph struct {
	filter           map[string]struct{}
	ignoreStatusDirs map[string]bool
	docByID          map[string]uint32   // document-id → docMeta index
	docByType        map[string][]uint32 // type → docMeta indices
	docIDKeys        []string            // sorted docByID keys, cached for fuzzy hints
	docTypeKeys      []string            // sorted docByType keys, cached for fuzzy hints
	// upstreamAllowed is the per-document set of document indices matched by the
	// document's x-reqmd.upstream tokens. Empty when upstream is omitted or [].
	upstreamAllowed [][]uint32
	ids             idIndex // requirement ID arena + slot index
	sevCache        map[string]severity
	evidenceCache   map[string]evidenceResult
	cachedLeafDirs  map[string]bool
	cachedRootDirs  map[string]bool
	query           *queryState      // dense per-node query state, filled on first query
	docs            []model.Document // the parsed documents; nil in a facts build
	reqsFlat        []*model.Node    // slot-aligned with nodes; nil in a facts build
	nodes           []CachedNode
	edges           edgeCSR // outbound and inbound trace adjacency
	docMeta         []docMeta
	disjointAttrs   []string
	// Horizontal item-ref links live in their own side table, never in edges:
	// parallel slices plus out/in offsets keep them out of every vertical
	// check and keep the per-node record pointer-free.
	itemRefFields     []itemRefFieldMeta
	itemRefSrc        []uint32
	itemRefDst        []uint32
	itemRefField      []uint32
	itemRefPin        []int64
	itemRefFlags      []uint8
	itemRefRaw        []string
	itemRefOutOffsets []uint32
	itemRefInOffsets  []uint32
	itemRefInIdx      []uint32
	// Interned strings and per-node collections. Each table is slot- or
	// id-indexed and owned by the graph, so the node record stays pointer-free.
	strs         interner[uint16]      // status, disposition, verify, outcome
	titles       interner[uint32]      // requirement titles, when the facts carry them
	files        []string              // distinct source files
	fileDirs     []string              // filepath.Dir per entry in files
	rtfLists     [][]string            // requires-trace-from lists
	suppressions [][]string            // reqmd-suppress lists
	disjoints    []map[string][]string // disjoint-check values per projection
	srcRefs      [][]string            // per-slot source-form refs, when the facts carry them
	dangling     []CheckResult
	docErrors    []CheckResult // document-level findings (no owning requirement)
	duplicateIDs []CheckResult
	hasResults   bool
	withRefs     bool // the build kept each trace ref's authored text
}

// SetFilter restricts per-requirement checks to the given set of requirement
// IDs. nil means no filter (check everything — the default); an empty
// non-nil set means "the filter matched nothing" — no requirement is
// checked. The distinction matters: a --filter expression that matches no
// requirements must scope the graph to the empty set, not reset to
// check-everything. The graph is always built from the full document tree
// so trace references to filtered-out requirements still resolve; only the
// per-req check/report loop is scoped.
func (g *Graph) SetFilter(ids map[string]struct{}) {
	g.filter = ids
	g.sevCache = nil      // roll-up results depend on the active filter
	g.evidenceCache = nil // evidence sets are filter-scoped too
	g.resetQuery()        // the dense coverage state is filter-scoped too
}

// SetDisjointAttrs enables the check for the named attributes, projecting their
// values from the retained model. It requires a model build: a facts graph has
// no attribute maps to project from, so the constructor must already have been
// given every --disjoint-check attribute — naming one here would leave every
// requirement looking exempt, which is a silent skip rather than a finding.
// `check` passes the set to NewFromFacts for exactly that reason.
func (g *Graph) SetDisjointAttrs(attrs []string) {
	g.disjointAttrs = attrs
	g.projectDisjoint()
}

// projectDisjoint copies the configured disjoint attribute values from the
// parsed requirements into the projection table. It is a no-op without the
// model, whose values were projected into the table at build time.
func (g *Graph) projectDisjoint() {
	if !g.hasModel() {
		return
	}
	// The table is rebuilt from scratch, so repeated calls cannot grow it.
	g.disjoints = []map[string][]string{nil}
	for i := range g.nodes {
		g.nodes[i].disjointIdx = g.disjointIndex(disjointValues(g.reqsFlat[i], g.disjointAttrs))
	}
}

// disjointValues projects the configured disjoint-check attribute values of one
// requirement. Absent attributes are not stored: an absent value means
// "applies to all" and is exempt from the check.
func disjointValues(req *model.Node, attrs []string) map[string][]string {
	var vals map[string][]string
	for _, attr := range attrs {
		if s := model.AttrStrings(req.Attrs, attr); len(s) > 0 {
			if vals == nil {
				vals = make(map[string][]string, len(attrs))
			}
			vals[attr] = s
		}
	}
	return vals
}

// inFilter reports whether a requirement ID is in the active filter set. The
// rule is filter.InSet's: a nil set means no filter is active, so everything is
// in the view.
func (g *Graph) inFilter(reqID string) bool { return filter.InSet(g.filter, reqID) }

// eachInFilter calls fn for every requirement node inside the active filter
// view, in slot order. A per-requirement check walks its nodes through this one
// loop, so a check cannot silently ignore the filter.
func (g *Graph) eachInFilter(fn func(slot uint32, id, file string)) {
	for slot := range g.nodes {
		s := uint32(slot)
		id := g.ids.str(s)
		if !g.inFilter(id) {
			continue
		}
		fn(s, id, g.fileOf(s))
	}
}

// hasModel reports whether the build retained the parsed documents, so a node's
// title and prose are read from the model instead of being stored per slot. A
// facts build (`check`) has none.
func (g *Graph) hasModel() bool { return g.docs != nil }

func (g *Graph) fileOf(slot uint32) string {
	return g.files[g.nodes[slot].fileIdx]
}

func (g *Graph) dirOf(slot uint32) string {
	return g.fileDirs[g.nodes[slot].fileIdx]
}

func (g *Graph) status(slot uint32) string {
	return g.strs.str(g.nodes[slot].statusID)
}

func (g *Graph) disposition(slot uint32) string {
	return g.strs.str(g.nodes[slot].dispID)
}

func (g *Graph) verify(slot uint32) string {
	return g.strs.str(g.nodes[slot].verifyID)
}

func (g *Graph) outcome(slot uint32) string {
	return g.strs.str(g.nodes[slot].outcomeID)
}

func (g *Graph) hasFlag(slot, flag uint32) bool {
	return g.nodes[slot].flags&flag != 0
}

// ---------------------------------------------------------------------------
// Query / inspection methods on *Graph
// ---------------------------------------------------------------------------

func (g *Graph) ResolveTraceRef(ref string) (id string, ok bool) {
	bare, _, _ := model.StripPin(ref)

	if prefix, idPart, found := strings.Cut(bare, "/"); found {
		if _, ok := g.lookupPrefix(prefix, idPart); !ok {
			return "", false
		}
		return idPart, true
	}

	if _, ok := g.lookup(bare); !ok {
		return "", false
	}
	return bare, true
}

// Documents returns the document slice the graph was built from, in the
// order given to New. Exports and reporters use it to look up authored
// metadata (attributes, titles) that the cached node view does not carry.
// It returns nil for a graph built from facts.
func (g *Graph) Documents() []model.Document {
	return g.docs
}

// suppressed reports whether the node opts out of the named check. The list is
// the one authored in the reqmd block and holds a handful of names at most, so
// a scan beats the per-node map it replaces.
func (g *Graph) suppressed(slot uint32, check string) bool {
	return slices.Contains(g.suppressions[g.nodes[slot].supIdx], check)
}

// sourceRefs returns slot's source-form trace refs, in declaration order (nil
// when the build did not keep them). Unlike the per-edge refs they include the
// refs that did not resolve, which link health reporting needs.
func (g *Graph) sourceRefs(slot uint32) []string {
	if int(slot) < len(g.srcRefs) {
		return g.srcRefs[slot]
	}
	return nil
}

// body returns slot's Markdown body. Only a model build has one: facts carry
// no prose, so a facts build answers with the empty string.
func (g *Graph) body(slot uint32) string {
	if !g.hasModel() {
		return ""
	}
	return g.reqsFlat[slot].Body
}

// effectiveStatus returns the built-in status value, falling back to
// model.StatusDefault ("approved") when no status attr is declared.
func (g *Graph) effectiveStatus(slot uint32) string {
	if s := g.status(slot); s != "" {
		return s
	}
	return model.StatusDefault
}
