package search

import (
	"context"
	"crypto/sha256"
	"math"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
)

// Semantic statuses reported by SemanticEngine.State.
const (
	semanticOff            = "off"
	semanticIndexing       = "indexing"
	semanticReady          = "ready"
	semanticDisabledLimit  = "disabled_limit"
	semanticDisabledMemory = "disabled_memory"
	semanticError          = "error"
)

// Hybrid search tuning: candidates per side, reciprocal rank fusion k, and the
// cosine floor below which a vector neighbour is not a candidate at all.
const (
	semanticCandidates = 60
	semanticRRFK       = 60
	semanticCosineMin  = 0.25
)

// Embedding batches and quantisation: the embedder is called with at most
// semanticBatch texts at a time, and a vector is renormalised only when it is
// more than semanticNormTolerance away from unit length.
const (
	semanticBatch         = 64
	semanticNormTolerance = 1e-3
	semanticInt8Scale     = 127
	// semanticRecordBytes is the per-record overhead the memory hatch accounts
	// for beyond the int8 vector: the snapshot's Record struct (eleven strings
	// plus a slice header), the cached vector's header and the two key-to-row
	// map entries, measured at roughly 420 bytes on the Go heap.
	semanticRecordBytes = 400
)

// Limits on the text handed to the embedder: a couple of pages of prose plus
// the attribute line, which caps the free-form attribute text.
const (
	semanticTextLimit  = 2000
	semanticAttrsLimit = 256
)

// Embedder turns text into one embedding vector per input. Dims is read once
// per build; EncodeMany is the batched form used for indexing.
type Embedder interface {
	Dims() int
	Encode(text string) ([]float32, error)
	EncodeMany(texts []string) ([][]float32, error)
	Close() error
}

// SemanticConfig configures the optional semantic engine. A nil Embedder means
// semantic search is off; MemoryLimit nil means the process GOMEMLIMIT is read.
type SemanticConfig struct {
	Embedder    Embedder
	Model       string
	MaxReqs     int
	MemoryLimit func() int64
}

// cachedVec is one record's quantised vector and the hash of the text it was
// produced from, kept across builds so unchanged records are never re-embedded.
type cachedVec struct {
	hash [32]byte
	vec  []int8
}

// semanticSnapshot is the immutable index Hybrid reads. Build publishes a new
// snapshot instead of mutating the old one, so readers never lock a live index.
type semanticSnapshot struct {
	base  *TextIndex
	recs  []Record
	ident map[string]int // hit identity to row, for mapping text hits onto records
	rows  map[string]int // record key to row in vecs
	vecs  []int8         // len(recs)*dims, row-major
	dims  int
}

// SemanticEngine is the optional vector half of the search: it embeds records in
// the background and fuses vector neighbours with BM25 hits.
type SemanticEngine struct {
	cfg SemanticConfig

	buildMu sync.Mutex // serialises Build and Close (the cache is build-owned)
	mu      sync.RWMutex

	state     Semantic
	snap      semanticSnapshot
	prevCache map[string]cachedVec

	closed bool
}

// NewSemanticEngine returns an engine that reports "off" without an embedder and
// "indexing" until the first Build completes with one.
func NewSemanticEngine(cfg SemanticConfig) *SemanticEngine {
	e := &SemanticEngine{
		cfg:       cfg,
		prevCache: map[string]cachedVec{},
		state:     Semantic{Enabled: cfg.Embedder != nil, Status: semanticOff, Model: cfg.Model},
	}
	if cfg.Embedder != nil {
		e.state.Status = semanticIndexing
	}
	return e
}

// State returns the engine's current semantic status.
func (e *SemanticEngine) State() Semantic {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.state
}

// Base returns the text index the engine's vectors describe, published together
// with the state it reports. A caller that holds a newer index compares the two
// pointers to learn whether the vectors are stale; reading it from the engine
// rather than tracking it beside Build is what makes the pair unbreakable.
func (e *SemanticEngine) Base() *TextIndex {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.snap.base
}

// Build rebuilds the vector index over recs and swaps it in. It never returns an
// error and never panics: an oversized tree, a tight memory limit, a cancelled
// context or a failing embedder all degrade to a documented state with the
// previous snapshot either replaced by an empty one (hatches) or kept (cancel).
func (e *SemanticEngine) Build(ctx context.Context, recs []Record, base *TextIndex) {
	if ctx == nil {
		ctx = context.Background()
	}
	e.buildMu.Lock()
	defer e.buildMu.Unlock()

	emb := e.cfg.Embedder
	if emb == nil {
		e.degrade(Semantic{Status: semanticOff, Model: e.cfg.Model}, base)
		return
	}
	if e.isClosed() {
		return
	}
	// Checked before Dims so an oversized tree never loads a model.
	if e.cfg.MaxReqs > 0 && len(recs) > e.cfg.MaxReqs {
		e.degrade(Semantic{Enabled: true, Status: semanticDisabledLimit, Model: e.cfg.Model}, base)
		return
	}
	dims := emb.Dims()
	if dims <= 0 {
		e.degrade(Semantic{Enabled: true, Status: semanticError, Model: e.cfg.Model}, base)
		return
	}
	if e.memoryPressed(len(recs), dims) {
		e.degrade(Semantic{Enabled: true, Status: semanticDisabledMemory, Model: e.cfg.Model}, base)
		return
	}
	if ctx.Err() != nil {
		return // abandoned before any work: keep the previous snapshot
	}

	// A duplicate Key would make one of the two rows unreachable through the
	// key-to-row maps, so later duplicates are dropped here: the first in the
	// caller's canonical order wins.
	snapshot := make([]Record, 0, len(recs))
	seenKey := make(map[string]struct{}, len(recs))
	seenIdent := make(map[string]struct{}, len(recs))
	for _, rec := range recs {
		key, ident := semanticKey(rec), recordIdent(rec)
		if _, ok := seenKey[key]; ok {
			continue
		}
		if _, ok := seenIdent[ident]; ok {
			continue
		}
		seenKey[key], seenIdent[ident] = struct{}{}, struct{}{}
		snapshot = append(snapshot, rec)
	}
	snap := semanticSnapshot{
		base:  base,
		recs:  snapshot,
		ident: make(map[string]int, len(snapshot)),
		rows:  make(map[string]int, len(snapshot)),
		vecs:  make([]int8, len(snapshot)*dims),
		dims:  dims,
	}
	next := make(map[string]cachedVec, len(snapshot))

	type pending struct {
		row  int
		key  string
		hash [32]byte
		text string
	}
	var todo []pending
	for i := range snapshot {
		rec := &snapshot[i]
		text := BuildSemanticText(*rec)
		hash := sha256.Sum256([]byte(text))
		key := semanticKey(*rec)
		snap.rows[key] = i
		snap.ident[recordIdent(*rec)] = i
		if prev, ok := e.prevCache[key]; ok && prev.hash == hash && len(prev.vec) == dims {
			copy(snap.vecs[i*dims:(i+1)*dims], prev.vec)
			next[key] = prev
			continue
		}
		todo = append(todo, pending{row: i, key: key, hash: hash, text: text})
	}

	for start := 0; start < len(todo); start += semanticBatch {
		if ctx.Err() != nil {
			return // cancelled: the previous snapshot stays live and consistent
		}
		end := min(start+semanticBatch, len(todo))
		texts := make([]string, end-start)
		for i, p := range todo[start:end] {
			texts[i] = p.text
		}
		vectors, err := emb.EncodeMany(texts)
		if err != nil || len(vectors) != len(texts) {
			e.degrade(Semantic{Enabled: true, Status: semanticError, Model: e.cfg.Model}, base)
			return
		}
		for i, vector := range vectors {
			quantised, ok := quantize(vector, dims)
			if !ok {
				e.degrade(Semantic{Enabled: true, Status: semanticError, Model: e.cfg.Model}, base)
				return
			}
			p := todo[start+i]
			copy(snap.vecs[p.row*dims:(p.row+1)*dims], quantised)
			next[p.key] = cachedVec{hash: p.hash, vec: quantised}
		}
	}

	if ctx.Err() != nil {
		return // cancelled after the last batch: the previous snapshot stays live
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	e.state = Semantic{Enabled: true, Status: semanticReady, Model: e.cfg.Model, Indexed: len(snapshot)}
	e.snap = snap
	e.prevCache = next
}

// Hybrid answers q from the text index, fusing vector neighbours in once the
// engine is ready. A not-ready engine, an empty query, or a nil text index
// degrades to plain full-text search.
func (e *SemanticEngine) Hybrid(q Query) Response {
	// The read lock is held for the whole call, encoding included, so Close can
	// never release the embedder underneath a running query.
	e.mu.RLock()
	defer e.mu.RUnlock()
	state, snap := e.state, e.snap

	// A query the text tokeniser cannot read is not a query: the text path finds
	// nothing, so the semantic side must not invent a hit from punctuation.
	if state.Status != semanticReady || snap.base == nil || len(tokenize(q.Q)) == 0 {
		return withSemantic(e.textFallback(q, snap.base), state)
	}
	query, ok := e.embedQuery(q.Q, snap.dims)
	if !ok {
		return withSemantic(e.textFallback(q, snap.base), state)
	}
	return e.hybrid(q, snap, query, state)
}

// Close releases the embedder and drops the index. Later Build calls are no-ops.
func (e *SemanticEngine) Close() {
	e.buildMu.Lock()
	defer e.buildMu.Unlock()
	if e.isClosed() {
		return // idempotent: the embedder is released exactly once
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	// closed is set while the write lock excludes every Hybrid, so no query can
	// be inside Encode when the embedder is released below.
	e.closed = true
	if emb := e.cfg.Embedder; emb != nil {
		_ = emb.Close()
	}
	e.state = Semantic{Status: semanticOff, Model: e.cfg.Model}
	e.snap = semanticSnapshot{}
	e.prevCache = map[string]cachedVec{}
}

// hybrid fuses BM25 hits with vector neighbours by reciprocal rank.
func (e *SemanticEngine) hybrid(q Query, snap semanticSnapshot, query []int8, state Semantic) Response {
	// The text index applies doc/level/status/verdict/attr itself; reusing its
	// scope keeps both sides on exactly the same records.
	allowed := e.allowedKeys(q, snap.base)

	// The unexported cap lets the fusion see semanticCandidates text rows while
	// /api/search keeps its documented 50-hit ceiling.
	textResp, textRows := snap.base.search(q, semanticCandidates)
	textHits := textResp.Hits
	// textMatched is every row the text path matched, not just the capped hits:
	// a match the cap hid must not be counted as a vector-only neighbour.
	textMatched := matchedRows(snap, textRows)

	neighbours := semanticNeighbours(snap, query, allowed)

	fused := make(map[int]*fusion, len(textHits)+len(neighbours))
	order := make([]*fusion, 0, len(textHits)+len(neighbours))
	add := func(row int) *fusion {
		f, ok := fused[row]
		if !ok {
			f = &fusion{row: row}
			fused[row] = f
			order = append(order, f)
		}
		return f
	}
	for i, hit := range textHits {
		row, ok := snap.ident[hitIdent(hit)]
		if !ok {
			continue
		}
		f := add(row)
		f.textRank = i + 1
		f.score += rrfScore(i + 1)
	}
	for i, cand := range neighbours {
		f := add(cand.row)
		f.semRank = i + 1
		f.score += rrfScore(i + 1)
	}

	// An exact ID match is the strongest signal a user can give, so it is pinned
	// above anything the two rankings produced.
	exactRow := exactIDRow(snap, allowed, strings.TrimSpace(q.Q))
	if exactRow >= 0 {
		add(exactRow)
	}

	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if ea, eb := a.row == exactRow, b.row == exactRow; ea != eb {
			return ea
		}
		if a.score != b.score {
			return a.score > b.score
		}
		return recordLess(&snap.recs[a.row], &snap.recs[b.row])
	})

	facets := newFacets()
	var extra []int // fused rows the text path never matched
	for _, f := range order {
		countRecordFacets(facets, &snap.recs[f.row])
		if _, ok := textMatched[f.row]; !ok {
			extra = append(extra, f.row)
		}
	}
	limit := min(clampLimit(q.Limit), len(order))
	terms := tokenize(q.Q)
	hits := make([]Hit, 0, limit)
	for _, f := range order[:limit] {
		rec := &snap.recs[f.row]
		hits = append(hits, Hit{
			ID:        rec.ID,
			DocID:     rec.DocID,
			DocTitle:  rec.DocTitle,
			Level:     rec.Level,
			Status:    rec.Status,
			Verdict:   rec.Verdict,
			Title:     rec.Title,
			Snippet:   makeSnippet(rec, terms, snippetLen),
			Href:      rec.Href,
			MatchKind: fusionKind(f),
		})
	}
	resp := Response{Query: q.Q, Hits: hits, Semantic: state}
	if textResp.Total > 0 {
		// The text path counts every filtered match, while the fused candidate
		// list is capped; taking its counts keeps Hybrid in step with the text
		// path an un-semantic search would report. Only a fused row absent from
		// the text match set is counted on top.
		resp.Total, resp.Facets = textResp.Total+len(extra), textResp.Facets
		for _, row := range extra {
			countRecordFacets(resp.Facets, &snap.recs[row])
		}
	} else {
		// A semantic-only query: the fused candidates are the whole match set.
		resp.Total, resp.Facets = len(order), facets
	}
	return resp
}

// matchedRows maps the text index's matched rows onto snapshot rows, so the
// fusion can tell a text match the hit cap hid from a vector-only neighbour.
func matchedRows(snap semanticSnapshot, rows []uint32) map[int]struct{} {
	recs := snap.base.Records()
	out := make(map[int]struct{}, len(rows))
	for _, row := range rows {
		if snapRow, ok := snap.ident[recordIdent(recs[row])]; ok {
			out[snapRow] = struct{}{}
		}
	}
	return out
}

// fusion is one record's position in the text list, the vector list, or both.
type fusion struct {
	row      int
	score    float64
	textRank int
	semRank  int
}

// semanticCandidate is one vector neighbour: a record row and its cosine.
type semanticCandidate struct {
	row   int
	score float32
}

// semanticNeighbours scans the flat vector store for the rows in scope whose
// cosine clears the floor, best first.
func semanticNeighbours(snap semanticSnapshot, query []int8, allowed map[string]struct{}) []semanticCandidate {
	cands := make([]semanticCandidate, 0, semanticCandidates)
	for key, row := range snap.rows {
		if _, ok := allowed[key]; !ok {
			continue
		}
		sim := cosine(query, snap.vecs[row*snap.dims:(row+1)*snap.dims])
		if sim < semanticCosineMin {
			continue
		}
		cands = append(cands, semanticCandidate{row: row, score: sim})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return recordLess(&snap.recs[cands[i].row], &snap.recs[cands[j].row])
	})
	if len(cands) > semanticCandidates {
		cands = cands[:semanticCandidates]
	}
	return cands
}

// allowedKeys is the set of record keys the query's filters accept. It reuses
// the text index's scope so both fusion sides filter identically.
func (e *SemanticEngine) allowedKeys(q Query, base *TextIndex) map[string]struct{} {
	if base == nil {
		return map[string]struct{}{}
	}
	records := base.Records()
	out := make(map[string]struct{}, len(records))
	for _, doc := range base.scope(q) {
		out[semanticKey(records[doc])] = struct{}{}
	}
	return out
}

// exactIDRow returns the first in-scope row whose ID matches the query exactly,
// or -1. Rows are visited in index order so the pin is deterministic.
func exactIDRow(snap semanticSnapshot, allowed map[string]struct{}, query string) int {
	if query == "" {
		return -1
	}
	best := -1
	for key, row := range snap.rows {
		if _, ok := allowed[key]; !ok {
			continue
		}
		if !strings.EqualFold(snap.recs[row].ID, query) {
			continue
		}
		if best < 0 || row < best {
			best = row
		}
	}
	return best
}

// fusionKind names how a fused candidate was found.
func fusionKind(f *fusion) string {
	switch {
	case f.textRank > 0 && f.semRank > 0:
		return "both"
	case f.semRank > 0:
		return "semantic"
	default:
		return "text"
	}
}

// rrfScore is the reciprocal rank contribution of one list position.
func rrfScore(rank int) float64 {
	return 1 / float64(semanticRRFK+rank)
}

// embedQuery embeds and quantises the query, reporting false on failure so the
// caller can fall back to full text.
func (e *SemanticEngine) embedQuery(text string, dims int) ([]int8, bool) {
	emb := e.cfg.Embedder
	if emb == nil {
		return nil, false
	}
	vector, err := emb.Encode(text)
	if err != nil {
		return nil, false
	}
	return quantize(vector, dims)
}

// textFallback answers q from the text index alone.
func (e *SemanticEngine) textFallback(q Query, base *TextIndex) Response {
	if base == nil {
		return Response{Query: q.Q, Hits: []Hit{}, Facets: newFacets()}
	}
	return base.Search(q)
}

// withSemantic overwrites the response's semantic block with the engine's state.
func withSemantic(resp Response, state Semantic) Response {
	resp.Semantic = state
	return resp
}

// degrade publishes a non-ready state with an empty vector store but keeps the
// text index, so full-text search keeps answering through Hybrid.
func (e *SemanticEngine) degrade(state Semantic, base *TextIndex) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.state = state
	e.snap = semanticSnapshot{base: base}
	e.prevCache = map[string]cachedVec{}
}

// memoryPressed reports whether the vector store would take more than a quarter
// of the process memory limit.
func (e *SemanticEngine) memoryPressed(records, dims int) bool {
	needed := int64(records) * (int64(dims)*2 + semanticRecordBytes)
	var limit int64
	if e.cfg.MemoryLimit != nil {
		limit = e.cfg.MemoryLimit()
	} else {
		limit = debug.SetMemoryLimit(-1)
	}
	return limit > 0 && needed > limit/4
}

// isClosed reports whether Close already ran.
func (e *SemanticEngine) isClosed() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.closed
}

// countRecordFacets bumps the four facet dimensions for one record.
func countRecordFacets(facets Facets, rec *Record) {
	countFacet(facets["doc"], rec.DocID)
	countFacet(facets["level"], rec.Level)
	countFacet(facets["status"], rec.Status)
	countFacet(facets["verdict"], rec.Verdict)
}

// semanticKey names a record in the vector store; hand-built records without a
// key fall back to their hit identity so they are still indexed.
func semanticKey(rec Record) string {
	if rec.Key != "" {
		return rec.Key
	}
	return recordIdent(rec)
}

// recordIdent is the identity a text Hit carries, used to map BM25 hits back to
// vector rows.
func recordIdent(rec Record) string {
	return rec.DocID + "\x00" + rec.ID + "\x00" + rec.Href
}

// hitIdent spells a Hit's identity the same way recordIdent spells a Record's.
func hitIdent(h Hit) string {
	return h.DocID + "\x00" + h.ID + "\x00" + h.Href
}

// BuildSemanticText flattens a record into the text the embedder sees: the ID,
// document title and title, the body, the rationale, then the attribute tags and
// the head of the attribute text. Empty parts are omitted and the whole input is
// capped.
func BuildSemanticText(rec Record) string {
	lines := make([]string, 0, 4)
	head := make([]string, 0, 3)
	for _, part := range []string{rec.ID, rec.DocTitle, rec.Title} {
		if part = strings.TrimSpace(part); part != "" {
			head = append(head, part)
		}
	}
	if len(head) > 0 {
		lines = append(lines, strings.Join(head, " "))
	}
	if body := strings.TrimSpace(rec.Body); body != "" {
		lines = append(lines, body)
	}
	if rationale := strings.TrimSpace(rec.Rationale); rationale != "" {
		lines = append(lines, "Rationale: "+rationale)
	}
	if attrs := semanticAttrsLine(rec); attrs != "" {
		lines = append(lines, "Attributes: "+attrs)
	}
	return strings.TrimSpace(truncateRunes(strings.Join(lines, "\n"), semanticTextLimit))
}

// semanticAttrsLine joins the attribute tags with the capped attribute text.
func semanticAttrsLine(rec Record) string {
	parts := make([]string, 0, len(rec.AttrTags)+1)
	parts = append(parts, rec.AttrTags...)
	if rest := truncateRunes(strings.TrimSpace(rec.AttrsText), semanticAttrsLimit); rest != "" {
		parts = append(parts, rest)
	}
	return strings.Join(parts, " ")
}

// quantize L2-normalises a vector when it is not already unit length and scales
// it to the int8 range. An all-zero vector is the embedder's answer for text
// whose tokens are all out of vocabulary: it quantises to a zero row, whose
// cosine is 0 against everything and so never clears the neighbour floor, which
// keeps one unreadable record from degrading the whole index. ok is false only
// for a degenerate input — a wrong length or a non-finite component.
func quantize(vector []float32, dims int) ([]int8, bool) {
	if dims <= 0 || len(vector) != dims {
		return nil, false
	}
	var sum float64
	for _, x := range vector {
		sum += float64(x) * float64(x)
	}
	norm := math.Sqrt(sum)
	if math.IsNaN(norm) || math.IsInf(norm, 0) {
		return nil, false
	}
	scale := 1.0
	if norm > 0 && math.Abs(norm-1) > semanticNormTolerance {
		scale = 1 / norm
	}
	out := make([]int8, dims)
	for i, x := range vector {
		v := math.Round(float64(x) * scale * semanticInt8Scale)
		if v > semanticInt8Scale {
			v = semanticInt8Scale
		}
		if v < -semanticInt8Scale {
			v = -semanticInt8Scale
		}
		out[i] = int8(v)
	}
	return out, true
}

// cosine is the int8 dot product over the quantised scale, accumulated in int32.
func cosine(a, b []int8) float32 {
	var dot int32
	for i := range a {
		dot += int32(a[i]) * int32(b[i])
	}
	return float32(dot) / (semanticInt8Scale * semanticInt8Scale)
}
