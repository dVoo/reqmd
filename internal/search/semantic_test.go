package search

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"unicode/utf8"

	"github.com/dVoo/reqmd/internal/model"
)

// fakeEmbedder is a deterministic stand-in for go-potion. Texts map to hashed
// unit vectors unless a test pins an exact vector; counters are atomic so the
// concurrency test can run under -race.
type fakeEmbedder struct {
	dims int

	mu     sync.Mutex
	pinned map[string][]float32
	err    error
	// onMany runs inside EncodeMany, so a test can cancel the build once a
	// batch's vectors exist but before the engine publishes them.
	onMany func()

	manyCalls atomic.Int64
	manyTexts atomic.Int64
	oneCalls  atomic.Int64
	dimsCalls atomic.Int64
	closes    atomic.Int64
}

func newFakeEmbedder(dims int) *fakeEmbedder {
	return &fakeEmbedder{dims: dims, pinned: map[string][]float32{}}
}

func (f *fakeEmbedder) Dims() int {
	f.dimsCalls.Add(1)
	return f.dims
}

func (f *fakeEmbedder) Encode(text string) ([]float32, error) {
	f.oneCalls.Add(1)
	return f.vector(text)
}

func (f *fakeEmbedder) EncodeMany(texts []string) ([][]float32, error) {
	f.manyCalls.Add(1)
	f.manyTexts.Add(int64(len(texts)))
	f.mu.Lock()
	hook := f.onMany
	f.mu.Unlock()
	if hook != nil {
		hook()
	}
	out := make([][]float32, len(texts))
	for i, text := range texts {
		v, err := f.vector(text)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

func (f *fakeEmbedder) Close() error {
	f.closes.Add(1)
	return nil
}

func (f *fakeEmbedder) vector(text string) ([]float32, error) {
	f.mu.Lock()
	pinned, ok := f.pinned[text]
	err := f.err
	f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if ok {
		return pinned, nil
	}
	return hashVector(text, f.dims), nil
}

// pin makes BuildSemanticText(rec) embed to v.
func (f *fakeEmbedder) pin(rec Record, v []float32) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pinned[BuildSemanticText(rec)] = v
}

func (f *fakeEmbedder) setErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// closeGuardEmbedder records any Encode that runs after Close, the read/write
// pair a race detector flags when the engine does not serialise them.
type closeGuardEmbedder struct {
	*fakeEmbedder
	closed    atomic.Bool
	lateCalls atomic.Int64
}

func (c *closeGuardEmbedder) Encode(text string) ([]float32, error) {
	// Probe for the whole call, not just at entry, yielding so the window is
	// wide: the engine must hold its read lock so Close cannot flip the flag
	// while an encode is running.
	for i := 0; i < 64; i++ {
		if c.closed.Load() {
			c.lateCalls.Add(1)
			break
		}
		runtime.Gosched()
	}
	return c.fakeEmbedder.Encode(text)
}

func (c *closeGuardEmbedder) Close() error {
	c.closed.Store(true)
	return c.fakeEmbedder.Close()
}

// hashVector derives a deterministic unit vector from text (FNV-1a seeded
// xorshift), so distinct texts are near-orthogonal without any randomness.
func hashVector(text string, dims int) []float32 {
	h := uint64(1469598103934665603)
	for i := 0; i < len(text); i++ {
		h ^= uint64(text[i])
		h *= 1099511628211
	}
	v := make([]float32, dims)
	var sum float64
	for i := range v {
		h ^= h << 13
		h ^= h >> 7
		h ^= h << 17
		x := float64(int64(h%2001)-1000) / 1000
		v[i] = float32(x)
		sum += x * x
	}
	norm := math.Sqrt(sum)
	for i := range v {
		v[i] = float32(float64(v[i]) / norm)
	}
	return v
}

// basis returns the i-th axis of the fake embedding space.
func basis(dims, i int) []float32 {
	v := make([]float32, dims)
	v[i] = 1
	return v
}

// testRecords builds n synthetic requirements with stable keys and bodies.
func testRecords(n int) []Record {
	recs := make([]Record, n)
	for i := range recs {
		recs[i] = Record{
			Key:      fmt.Sprintf("doc/R-%03d", i),
			ID:       fmt.Sprintf("R-%03d", i),
			DocID:    "doc",
			DocTitle: "Doc",
			Level:    "system-requirements",
			Status:   "approved",
			Verdict:  "pass",
			Title:    fmt.Sprintf("Requirement %d", i),
			Body:     fmt.Sprintf("Body of requirement %d covering topic %d.", i, i),
			Href:     fmt.Sprintf("doc.html#R-%03d", i),
		}
	}
	return recs
}

func buildEngine(t *testing.T, emb Embedder, recs []Record, cfg SemanticConfig) *SemanticEngine {
	t.Helper()
	cfg.Embedder = emb
	e := NewSemanticEngine(cfg)
	e.Build(context.Background(), recs, NewTextIndex(recs))
	return e
}

func TestBuildSemanticText(t *testing.T) {
	rec := Record{
		ID:        "SYS-001",
		DocTitle:  "System Requirements",
		Title:     "Brake pressure",
		Body:      "The system shall hold pressure.",
		Rationale: "Safety.",
		AttrTags:  []string{"safety.asil=D"},
		AttrsText: "safety.asil D owner braking",
	}
	got := BuildSemanticText(rec)
	want := "SYS-001 System Requirements Brake pressure\nThe system shall hold pressure.\nRationale: Safety.\nAttributes: safety.asil=D safety.asil D owner braking"
	if got != want {
		t.Fatalf("BuildSemanticText =\n%q\nwant\n%q", got, want)
	}
	// The document title is an independently indexed field, so it must reach the
	// embedder even when the record has no other text.
	if got := BuildSemanticText(Record{DocTitle: "Only Doc"}); got != "Only Doc" {
		t.Errorf("doc-title-only text = %q, want %q", got, "Only Doc")
	}

	if got := BuildSemanticText(Record{}); got != "" {
		t.Errorf("empty record text = %q, want empty", got)
	}

	// Long prose is truncated on a rune boundary at the documented cap.
	long := Record{ID: "X-1", Body: strings.Repeat("é", 3000)}
	text := BuildSemanticText(long)
	if n := utf8.RuneCountInString(text); n != semanticTextLimit {
		t.Errorf("truncated length = %d runes, want %d", n, semanticTextLimit)
	}
	if !utf8.ValidString(text) {
		t.Error("truncated text split a rune")
	}

	// The free-form attribute text is capped; tags stay whole.
	attrs := Record{ID: "X-1", AttrTags: []string{"a=1"}, AttrsText: strings.Repeat("y", 400)}
	line := BuildSemanticText(attrs)
	if strings.Count(line, "y") != semanticAttrsLimit {
		t.Errorf("attribute text length = %d, want %d", strings.Count(line, "y"), semanticAttrsLimit)
	}
	if !strings.HasPrefix(line, "X-1\nAttributes: a=1 ") {
		t.Errorf("attribute line = %q", line)
	}
}

func TestQuantizeCosineAccuracy(t *testing.T) {
	const dims = 256
	rnd := rand.New(rand.NewSource(7))
	for i := 0; i < 64; i++ {
		a, b := randomUnit(rnd, dims), randomUnit(rnd, dims)
		qa, ok := quantize(a, dims)
		if !ok {
			t.Fatalf("quantize rejected a random unit vector")
		}
		qb, ok := quantize(b, dims)
		if !ok {
			t.Fatalf("quantize rejected a random unit vector")
		}
		want := floatCosine(a, b)
		got := float64(cosine(qa, qb))
		if math.Abs(got-want) > 0.02 {
			t.Fatalf("cosine %d: quantised %v vs float %v", i, got, want)
		}
	}

	// A non-unit vector is normalised first, so it quantises like its unit form.
	v := randomUnit(rand.New(rand.NewSource(11)), dims)
	scaled := make([]float32, dims)
	for i := range v {
		scaled[i] = v[i] * 3
	}
	qUnit, _ := quantize(v, dims)
	qScaled, ok := quantize(scaled, dims)
	if !ok {
		t.Fatal("quantize rejected a scaled vector")
	}
	if sim := cosine(qUnit, qScaled); sim < 0.999 {
		t.Errorf("normalisation changed the vector: cosine %v", sim)
	}

	if _, ok := quantize([]float32{1}, dims); ok {
		t.Error("quantize accepted a wrong-length vector")
	}
	// An all-zero vector is the embedder's answer for out-of-vocabulary text: it
	// must quantise to a stored zero row, which never clears the cosine floor.
	zero, ok := quantize(make([]float32, dims), dims)
	if !ok || len(zero) != dims {
		t.Fatalf("quantize(zero) = %d int8, ok = %v; want a %d-int8 zero row", len(zero), ok, dims)
	}
	for i, v := range zero {
		if v != 0 {
			t.Fatalf("zero row[%d] = %d, want 0", i, v)
		}
	}
	bad := make([]float32, dims)
	bad[3] = float32(math.NaN())
	if _, ok := quantize(bad, dims); ok {
		t.Error("quantize accepted a NaN vector")
	}
}

func TestSemanticVectorStoreSizes(t *testing.T) {
	recs := testRecords(5)
	for _, dims := range []int{128, 256} {
		t.Run(fmt.Sprintf("%dd", dims), func(t *testing.T) {
			e := buildEngine(t, newFakeEmbedder(dims), recs, SemanticConfig{Model: "fake"})
			if got := e.State().Status; got != semanticReady {
				t.Fatalf("status = %q, want ready", got)
			}
			if e.snap.dims != dims {
				t.Errorf("dims = %d, want %d", e.snap.dims, dims)
			}
			if len(e.snap.vecs) != len(recs)*dims {
				t.Errorf("vector store = %d int8, want %d", len(e.snap.vecs), len(recs)*dims)
			}
			if e.State().Indexed != len(recs) {
				t.Errorf("Indexed = %d, want %d", e.State().Indexed, len(recs))
			}
			// dims must come from the embedder, so a second engine with another
			// embedder sizes differently from the same record set.
			if dims == 128 {
				other := buildEngine(t, newFakeEmbedder(256), recs, SemanticConfig{})
				if len(other.snap.vecs) != len(recs)*256 {
					t.Errorf("256d embedder store = %d", len(other.snap.vecs))
				}
			}
		})
	}
}

// TestSemanticBasePublishedWithState pins the pair a serve request reads: the
// base an engine reports is the index its vectors were built from, published
// under the same lock as the state. serve used to track the base beside Build,
// where two overlapping builds could assign it out of order and leave an engine
// reporting ready for an index that was no longer published.
func TestSemanticBasePublishedWithState(t *testing.T) {
	recs := testRecords(10)
	first := NewTextIndex(recs)
	e := NewSemanticEngine(SemanticConfig{Embedder: newFakeEmbedder(128), Model: "fake"})
	e.Build(context.Background(), recs, first)
	if got := e.Base(); got != first {
		t.Fatalf("Base() = %p, want the built index %p", got, first)
	}
	if got := e.State(); got.Status != semanticReady || got.Indexed != len(recs) {
		t.Fatalf("after first build: %+v", got)
	}

	// A cancelled build keeps the previous snapshot, base included: vectors in
	// flight describe a tree the engine never published.
	edited := append([]Record(nil), recs...)
	edited[0].Body += " edit"
	editedIdx := NewTextIndex(edited)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	e.Build(cancelled, edited, editedIdx)
	if e.Base() != first {
		t.Error("a cancelled build moved the base")
	}
	if got := e.State(); got.Status != semanticReady || got.Indexed != len(recs) {
		t.Errorf("a cancelled build changed the state: %+v", got)
	}

	// A completed build moves state and base together.
	e.Build(context.Background(), edited, editedIdx)
	if got := e.Base(); got != editedIdx {
		t.Errorf("Base() = %p, want the index the vectors were built from %p", got, editedIdx)
	}
	if got := e.State(); got.Status != semanticReady {
		t.Errorf("after second build: %+v", got)
	}
}

func TestSemanticIncrementalCache(t *testing.T) {
	emb := newFakeEmbedder(128)
	recs := testRecords(50)
	e := NewSemanticEngine(SemanticConfig{Embedder: emb, Model: "fake"})

	e.Build(context.Background(), recs, NewTextIndex(recs))
	if got := emb.manyTexts.Load(); got != 50 {
		t.Fatalf("first build encoded %d texts, want 50", got)
	}
	if got := emb.manyCalls.Load(); got != 1 {
		t.Fatalf("first build made %d EncodeMany calls, want 1", got)
	}

	changed := append([]Record(nil), recs...)
	changed[3].Body += " now with an extra clause"
	e.Build(context.Background(), changed, NewTextIndex(changed))
	if got := emb.manyTexts.Load(); got != 51 {
		t.Errorf("rebuild encoded %d texts total, want 51 (exactly 1 new)", got)
	}
	if got := emb.manyCalls.Load(); got != 2 {
		t.Errorf("rebuild made %d EncodeMany calls, want 2", got)
	}

	shrunk := append(append([]Record(nil), changed[:10]...), changed[11:]...)
	e.Build(context.Background(), shrunk, NewTextIndex(shrunk))
	if got := emb.manyTexts.Load(); got != 51 {
		t.Errorf("deleting a record encoded %d extra texts, want 0", got-51)
	}
	if _, ok := e.prevCache[recs[10].Key]; ok {
		t.Errorf("deleted key %q stayed in the cache", recs[10].Key)
	}
	if len(e.prevCache) != 49 {
		t.Errorf("cache holds %d entries, want 49", len(e.prevCache))
	}
	if e.State().Indexed != 49 {
		t.Errorf("Indexed = %d, want 49", e.State().Indexed)
	}
}

// TestSemanticEscapeHatches pins that every hatch trips before the embedder
// runs, and that the memory hatch uses exactly the documented per-record
// overhead: a quarter of the limit is the boundary, one byte less trips it.
func TestSemanticMemoryHatchBoundary(t *testing.T) {
	const dims = 128
	recs := testRecords(10)
	needed := int64(len(recs) * (dims*2 + semanticRecordBytes))
	if needed != 6560 {
		t.Fatalf("per-record overhead = %d bytes, want 6560 (dims*2+%d per record)", needed, semanticRecordBytes)
	}
	for _, tc := range []struct {
		name  string
		limit int64
		want  string
	}{
		// needed == limit/4 is not "more than a quarter".
		{name: "exactly a quarter", limit: needed * 4, want: semanticReady},
		{name: "one byte over a quarter", limit: needed*4 - 1, want: semanticDisabledMemory},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := buildEngine(t, newFakeEmbedder(dims), recs, SemanticConfig{
				Model:       "fake",
				MemoryLimit: func() int64 { return tc.limit },
			})
			if got := e.State().Status; got != tc.want {
				t.Fatalf("status = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSemanticEscapeHatches(t *testing.T) {
	cases := []struct {
		name string
		cfg  SemanticConfig
		recs []Record
		want string
	}{
		{
			name: "max reqs",
			cfg:  SemanticConfig{MaxReqs: 2},
			recs: testRecords(3),
			want: semanticDisabledLimit,
		},
		{
			name: "memory",
			cfg:  SemanticConfig{MemoryLimit: func() int64 { return 4000 }},
			recs: testRecords(5), // 5*(128*2+400) = 3280 > 4000/4
			want: semanticDisabledMemory,
		},
		{
			name: "memory per-record overhead",
			cfg:  SemanticConfig{MemoryLimit: func() int64 { return 16000 }},
			recs: testRecords(10), // 10*(128*2+400) = 6560 > 4000/4, but 3520 with the old 96
			want: semanticDisabledMemory,
		},
		{
			name: "embedder error",
			cfg:  SemanticConfig{},
			recs: testRecords(3),
			want: semanticError,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			emb := newFakeEmbedder(128)
			if tc.want == semanticError {
				emb.setErr(errors.New("model exploded"))
			}
			cfg := tc.cfg
			cfg.Embedder = emb
			cfg.Model = "fake"
			e := NewSemanticEngine(cfg)
			e.Build(context.Background(), tc.recs, NewTextIndex(tc.recs))

			state := e.State()
			if state.Status != tc.want {
				t.Fatalf("status = %q, want %q", state.Status, tc.want)
			}
			if !state.Enabled {
				t.Error("Enabled = false, want true for a configured embedder")
			}
			if state.Indexed != 0 {
				t.Errorf("Indexed = %d, want 0", state.Indexed)
			}
			if len(e.snap.vecs) != 0 {
				t.Errorf("vector store holds %d int8, want empty", len(e.snap.vecs))
			}
			if tc.want != semanticError && emb.manyCalls.Load() != 0 {
				t.Errorf("embedder ran %d times before the hatch", emb.manyCalls.Load())
			}
			// Full-text search must keep answering through the engine.
			resp := e.Hybrid(Query{Q: "topic", Limit: 5})
			if len(resp.Hits) == 0 {
				t.Fatal("hatched engine returned no full-text hits")
			}
			if resp.Semantic.Status != tc.want {
				t.Errorf("response status = %q, want %q", resp.Semantic.Status, tc.want)
			}
		})
	}
}

// TestSemanticZeroVectorRecord pins that one out-of-vocabulary record — which
// go-potion embeds as all zeros — cannot degrade the whole index.
func TestSemanticZeroVectorRecord(t *testing.T) {
	const dims = 128
	emb := newFakeEmbedder(dims)
	recs := testRecords(3)
	emb.mu.Lock()
	emb.pinned["quasar"] = basis(dims, 1)
	emb.mu.Unlock()
	emb.pin(recs[0], basis(dims, 1))
	emb.pin(recs[1], make([]float32, dims)) // every token out of vocabulary
	emb.pin(recs[2], basis(dims, 1))
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})

	state := e.State()
	if state.Status != semanticReady {
		t.Fatalf("status = %q, want ready: one zero embedding must not degrade the index", state.Status)
	}
	if state.Indexed != len(recs) {
		t.Errorf("Indexed = %d, want %d", state.Indexed, len(recs))
	}
	row := e.snap.rows[semanticKey(recs[1])]
	for i, v := range e.snap.vecs[row*dims : (row+1)*dims] {
		if v != 0 {
			t.Fatalf("zero-vector row[%d] = %d, want a stored zero row", i, v)
		}
	}

	// The zero row's cosine is 0, so it never ranks as a neighbour.
	resp := e.Hybrid(Query{Q: "quasar", Limit: 10})
	if len(resp.Hits) != 2 {
		t.Fatalf("hits = %q, want the two real neighbours", hitIDs(resp))
	}
	for _, hit := range resp.Hits {
		if hit.ID == recs[1].ID {
			t.Errorf("zero-vector record outranked a real neighbour: %q", hitIDs(resp))
		}
	}
}

// TestSemanticCosineFloor pins the neighbour floor: a vector just below it is
// not a candidate, a vector just above it is.
func TestSemanticCosineFloor(t *testing.T) {
	const dims = 128
	emb := newFakeEmbedder(dims)
	recs := testRecords(2)
	emb.mu.Lock()
	emb.pinned["quasar"] = basis(dims, 0)
	emb.mu.Unlock()
	emb.pin(recs[0], nearVector(dims, 0, 1, 0.24))
	emb.pin(recs[1], nearVector(dims, 0, 1, 0.26))
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})

	query, ok := quantize(basis(dims, 0), dims)
	if !ok {
		t.Fatal("quantize rejected the query vector")
	}
	cos := func(rec Record) float32 {
		row := e.snap.rows[semanticKey(rec)]
		return cosine(query, e.snap.vecs[row*dims:(row+1)*dims])
	}
	// The quantised cosines must still straddle the floor, or this proves nothing.
	if below := cos(recs[0]); below >= semanticCosineMin {
		t.Fatalf("cosine %v is not below the floor %v", below, semanticCosineMin)
	}
	if above := cos(recs[1]); above < semanticCosineMin {
		t.Fatalf("cosine %v is not above the floor %v", above, semanticCosineMin)
	}

	resp := e.Hybrid(Query{Q: "quasar", Limit: 10})
	if got := hitIDs(resp); got != recs[1].ID {
		t.Errorf("hits = %q, want only %q above the cosine floor", got, recs[1].ID)
	}
}

// TestSemanticRRFConstant pins reciprocal rank fusion: k is 60 and rank 1 is
// worth 1/61.
func TestSemanticRRFConstant(t *testing.T) {
	if semanticRRFK != 60 {
		t.Errorf("semanticRRFK = %d, want 60", semanticRRFK)
	}
	for _, tc := range []struct {
		rank int
		want float64
	}{
		{rank: 1, want: 1.0 / 61},
		{rank: 2, want: 1.0 / 62},
		{rank: 60, want: 1.0 / 120},
	} {
		if got := rrfScore(tc.rank); got != tc.want {
			t.Errorf("rrfScore(%d) = %v, want %v", tc.rank, got, tc.want)
		}
	}
}

// TestSemanticHybridLimitClamp pins that a hybrid answer keeps the documented
// default and maximum even when the query asks for more.
func TestSemanticHybridLimitClamp(t *testing.T) {
	recs := testRecords(semanticCandidates + 20)
	for i := range recs {
		recs[i].Body = "widget widget"
	}
	e := buildEngine(t, newFakeEmbedder(128), recs, SemanticConfig{Model: "fake"})

	for _, tc := range []struct {
		name  string
		limit int
		want  int
	}{
		{name: "absent", limit: 0, want: defaultLimit},
		{name: "above maximum", limit: 1000, want: maxLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := e.Hybrid(Query{Q: "widget", Limit: tc.limit})
			if resp.Total != len(recs) {
				t.Fatalf("total = %d, want %d", resp.Total, len(recs))
			}
			if len(resp.Hits) != tc.want {
				t.Errorf("hits = %d, want %d", len(resp.Hits), tc.want)
			}
		})
	}
}

// TestSemanticMaxReqsBeforeDims pins decision D7: the record-count hatch trips
// before the model's dimensions are ever read.
func TestSemanticMaxReqsBeforeDims(t *testing.T) {
	emb := newFakeEmbedder(128)
	recs := testRecords(3)
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake", MaxReqs: 2})

	if got := e.State().Status; got != semanticDisabledLimit {
		t.Fatalf("status = %q, want %q", got, semanticDisabledLimit)
	}
	if got := emb.dimsCalls.Load(); got != 0 {
		t.Errorf("Dims called %d times for a hatched build, want 0", got)
	}
	if got := emb.manyCalls.Load(); got != 0 {
		t.Errorf("embedder ran %d times for a hatched build, want 0", got)
	}
}

// fusionRecords is the fixture the fusion, filter and pinning tests share.
func fusionRecords(dims int, emb *fakeEmbedder) []Record {
	recs := []Record{
		{
			Key: "doc/AA-001", ID: "AA-001", DocID: "doc", DocTitle: "Doc",
			Level: "system-requirements", Status: "approved", Verdict: "pass",
			Title: "alpha beta", Body: "alpha beta gamma alpha beta",
			AttrTags: []string{"safety.asil=D"}, Href: "doc.html#AA-001",
		},
		{
			Key: "doc/BB-001", ID: "BB-001", DocID: "doc", DocTitle: "Doc",
			Level: "system-requirements", Status: "approved", Verdict: "pass",
			Title: "diagnostics", Body: "alpha alpha alpha beta",
			AttrTags: []string{"safety.asil=D"}, Href: "doc.html#BB-001",
		},
		{
			Key: "doc/CC-001", ID: "CC-001", DocID: "doc", DocTitle: "Doc",
			Level: "system-requirements", Status: "approved", Verdict: "pass",
			Title: "unrelated", Body: "nothing relevant here",
			AttrTags: []string{"safety.asil=C"}, Href: "doc.html#CC-001",
		},
	}
	// The query "alpha beta" embeds to the second axis; AA is a near neighbour,
	// BB is orthogonal, CC is the exact neighbour.
	emb.mu.Lock()
	emb.pinned["alpha beta"] = basis(dims, 1)
	emb.mu.Unlock()
	emb.pin(recs[0], nearVector(dims, 1, 0, 0.9))
	emb.pin(recs[1], basis(dims, 0))
	emb.pin(recs[2], basis(dims, 1))
	return recs
}

// nearVector returns a unit vector leaning toward axis primary at cosine want,
// with the remaining magnitude on axis secondary.
func nearVector(dims, primary, secondary int, want float32) []float32 {
	v := make([]float32, dims)
	v[primary] = want
	v[secondary] = float32(math.Sqrt(1 - float64(want)*float64(want)))
	return v
}

func TestSemanticHybridFusion(t *testing.T) {
	emb := newFakeEmbedder(128)
	recs := fusionRecords(128, emb)
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})

	resp := e.Hybrid(Query{Q: "alpha beta", Limit: 10})
	if resp.Semantic.Status != semanticReady {
		t.Fatalf("status = %q, want ready", resp.Semantic.Status)
	}
	if resp.Total != 3 {
		t.Fatalf("total = %d, want 3 (the text match plus the vector-only record)", resp.Total)
	}
	if len(resp.Hits) != 3 {
		t.Fatalf("hits = %d, want 3 fused hits", len(resp.Hits))
	}
	kinds := make(map[string]string, len(resp.Hits))
	index := make(map[string]int, len(resp.Hits))
	for i, hit := range resp.Hits {
		kinds[hit.ID] = hit.MatchKind
		index[hit.ID] = i
	}
	if kinds["AA-001"] != "both" {
		t.Errorf("AA-001 matchKind = %q, want both", kinds["AA-001"])
	}
	if kinds["BB-001"] != "text" {
		t.Errorf("BB-001 matchKind = %q, want text", kinds["BB-001"])
	}
	if kinds["CC-001"] != "semantic" {
		t.Errorf("CC-001 matchKind = %q, want semantic", kinds["CC-001"])
	}
	// AA ranks in both lists, so RRF puts it above either single-list record.
	if index["AA-001"] > index["BB-001"] {
		t.Errorf("record in both lists ranked below the text-only record: %v", index)
	}
	if index["AA-001"] > index["CC-001"] {
		t.Errorf("record in both lists ranked below the semantic-only record: %v", index)
	}
	if got := resp.Facets["doc"]["doc"]; got != 3 {
		t.Errorf("facet doc=doc = %d, want 3 (the text match plus the vector-only record)", got)
	}
	if got := resp.Facets["status"]["approved"]; got != 3 {
		t.Errorf("facet status=approved = %d, want 3 (the text matches plus the vector-only record)", got)
	}

	// The limit is applied last, after fusion.
	if got := e.Hybrid(Query{Q: "alpha beta", Limit: 1}); len(got.Hits) != 1 {
		t.Errorf("limit 1 returned %d hits, want 1", len(got.Hits))
	}
}

func TestSemanticHybridTotalMatchesTextPath(t *testing.T) {
	emb := newFakeEmbedder(128)
	recs := make([]Record, 200)
	for i := range recs {
		doc := fmt.Sprintf("doc%d", i%4)
		recs[i] = Record{
			Key: fmt.Sprintf("%s/R-%03d", doc, i), ID: fmt.Sprintf("R-%03d", i), DocID: doc, DocTitle: "Doc",
			Level: "system-requirements", Status: "approved", Verdict: "pass",
			Title: fmt.Sprintf("Requirement %d", i), Body: "topic topic requirement body",
			Href: fmt.Sprintf("%s.html#R-%03d", doc, i),
		}
	}
	// The last-ranked text match is also the best vector neighbour: it matched
	// text, so it is in the text path's counts and must not be counted again.
	emb.mu.Lock()
	emb.pinned["topic"] = basis(128, 1)
	emb.mu.Unlock()
	emb.pin(recs[len(recs)-1], basis(128, 1))
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})

	text := NewTextIndex(recs).Search(Query{Q: "topic", Limit: 10})
	if text.Total != 200 {
		t.Fatalf("text total = %d, want 200", text.Total)
	}
	resp := e.Hybrid(Query{Q: "topic", Limit: 10})
	if resp.Total != text.Total {
		t.Errorf("hybrid total = %d, want the text path's %d", resp.Total, text.Total)
	}
	if !reflect.DeepEqual(resp.Facets, text.Facets) {
		t.Errorf("hybrid facets = %v, want the text path's %v", resp.Facets, text.Facets)
	}
	if got := resp.Facets["doc"]["doc0"]; got != 50 {
		t.Errorf("facet doc=doc0 = %d, want 50", got)
	}
	if len(resp.Hits) != 10 {
		t.Errorf("hits = %d, want 10", len(resp.Hits))
	}
	// The premise: the neighbour is a vector candidate whose text rank the cap
	// hid, so the fusion really does see a semantic-only fused row here.
	if resp.Hits[1].ID != "R-199" || resp.Hits[1].MatchKind != "semantic" {
		t.Errorf("hit 2 = %q (%q), want the hidden text match as a semantic candidate",
			resp.Hits[1].ID, resp.Hits[1].MatchKind)
	}
}

// TestSemanticHybridTotalNoDoubleCount pins that a text match the fusion's
// candidate cap hid is still a text match: it may not be counted again as a
// vector-only neighbour.
func TestSemanticHybridTotalNoDoubleCount(t *testing.T) {
	emb := newFakeEmbedder(128)
	const n = 80
	recs := make([]Record, n)
	for i := range recs {
		id := fmt.Sprintf("R-%02d", i)
		doc := fmt.Sprintf("doc%02d", i) // one document each, so canonical order is record order
		recs[i] = Record{
			Key: doc + "/" + id, ID: id, DocID: doc, DocTitle: "Doc",
			Level: "system-requirements", Status: "approved", Verdict: "pass",
			Title: "Requirement", Body: "topic topic requirement body",
			Href: doc + ".html#" + id,
		}
	}
	emb.mu.Lock()
	emb.pinned["topic"] = basis(128, 1)
	emb.mu.Unlock()
	// Every record is pinned exactly, so the only neighbour is record 69: the
	// 70th text match, which the fusion's 60-candidate cap hides.
	for i := range recs {
		v := basis(128, 0)
		if i == 69 {
			v = basis(128, 1)
		}
		emb.pin(recs[i], v)
	}
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})

	idx := NewTextIndex(recs)
	textResp, rows := idx.search(Query{Q: "topic"}, semanticCandidates)
	if textResp.Total != n {
		t.Fatalf("text total = %d, want %d", textResp.Total, n)
	}
	for _, row := range rows[:semanticCandidates] {
		if idx.Records()[row].ID == recs[69].ID {
			t.Fatalf("record %s is not hidden by the candidate cap", recs[69].ID)
		}
	}

	resp := e.Hybrid(Query{Q: "topic", Limit: maxLimit})
	if resp.Total != textResp.Total {
		t.Errorf("hybrid total = %d, want the text path's %d: the hidden text match was counted twice",
			resp.Total, textResp.Total)
	}
	if got := facetSum(resp.Facets["doc"]); got != textResp.Total {
		t.Errorf("doc facet sum = %d, want %d", got, textResp.Total)
	}
}

// facetSum adds up one facet dimension.
func facetSum(m map[string]int) int {
	total := 0
	for _, n := range m {
		total += n
	}
	return total
}

func TestSemanticHybridSemanticOnlyCounts(t *testing.T) {
	emb := newFakeEmbedder(128)
	recs := testRecords(3)
	emb.mu.Lock()
	emb.pinned["quasar"] = basis(128, 1)
	emb.mu.Unlock()
	for _, rec := range recs {
		emb.pin(rec, basis(128, 1))
	}
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})

	// No record holds the word, so the text path matches nothing and the counts
	// fall back to the fused candidates.
	if text := NewTextIndex(recs).Search(Query{Q: "quasar", Limit: 10}); text.Total != 0 {
		t.Fatalf("text total = %d, want 0", text.Total)
	}
	resp := e.Hybrid(Query{Q: "quasar", Limit: 10})
	if resp.Total != 3 {
		t.Errorf("semantic-only total = %d, want 3", resp.Total)
	}
	if got := resp.Facets["doc"]["doc"]; got != 3 {
		t.Errorf("semantic-only facet doc=doc = %d, want 3", got)
	}
	for _, hit := range resp.Hits {
		if hit.MatchKind != "semantic" {
			t.Errorf("hit %q matchKind = %q, want semantic", hit.ID, hit.MatchKind)
		}
	}
}

func TestSemanticHybridFilters(t *testing.T) {
	emb := newFakeEmbedder(128)
	recs := fusionRecords(128, emb)
	other := Record{
		Key: "other/DD-001", ID: "DD-001", DocID: "other", DocTitle: "Other",
		Level: "system-requirements", Status: "draft", Verdict: "fail",
		Title: "alpha beta", Body: "alpha alpha alpha beta alpha beta",
		AttrTags: []string{"safety.asil=C"}, Href: "other.html#DD-001",
	}
	emb.pin(other, basis(128, 1))
	recs = append(recs, other)
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})

	resp := e.Hybrid(Query{Q: "alpha beta", Doc: "doc", Limit: 10})
	if resp.Total != 3 {
		t.Fatalf("doc filter total = %d, want 3 (the two text matches plus the vector-only record)", resp.Total)
	}
	for _, hit := range resp.Hits {
		if hit.DocID != "doc" {
			t.Errorf("doc filter let through %q", hit.DocID)
		}
	}
	if _, ok := resp.Facets["doc"]["other"]; ok {
		t.Error("doc facet counted a filtered-out record")
	}

	// The vector side honours the same attribute filter as the text side.
	resp = e.Hybrid(Query{Q: "alpha beta", Attrs: []string{"safety.asil=C"}, Limit: 10})
	for _, hit := range resp.Hits {
		if hit.ID != "CC-001" && hit.ID != "DD-001" {
			t.Errorf("attr filter let through %q", hit.ID)
		}
	}
	if resp.Total != 2 {
		t.Errorf("attr filter total = %d, want 2 (the text match plus the vector-only match)", resp.Total)
	}

	// Status and verdict filters apply to the vector side too.
	resp = e.Hybrid(Query{Q: "alpha beta", Status: "draft", Limit: 10})
	if resp.Total != 1 || resp.Hits[0].ID != "DD-001" {
		t.Errorf("status filter hits = %+v", resp.Hits)
	}

	// Filters that match nothing produce no hits and empty facets.
	resp = e.Hybrid(Query{Q: "alpha beta", Verdict: "skipped", Limit: 10})
	if resp.Total != 0 || len(resp.Hits) != 0 {
		t.Errorf("unmatched filter returned %d hits", len(resp.Hits))
	}
}

func TestSemanticHybridExactIDPinned(t *testing.T) {
	emb := newFakeEmbedder(128)
	exact := Record{
		Key: "doc/SYS-002", ID: "SYS-002", DocID: "doc", DocTitle: "Doc",
		Level: "system-requirements", Status: "approved", Verdict: "pass",
		Title: "Second system requirement", Body: "nothing to match here",
		Href: "doc.html#SYS-002",
	}
	rival := Record{
		Key: "doc/BRK-001", ID: "BRK-001", DocID: "doc", DocTitle: "Doc",
		Level: "system-requirements", Status: "approved", Verdict: "pass",
		Title: "Brake rival", Body: "sys 002 sys 002",
		Href: "doc.html#BRK-001",
	}
	recs := []Record{exact, rival}
	emb.mu.Lock()
	emb.pinned["SYS-002"] = basis(128, 1)
	emb.mu.Unlock()
	emb.pin(exact, basis(128, 0)) // not a neighbour
	emb.pin(rival, basis(128, 1)) // best neighbour AND text match
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})

	// The text side ranks the exact match first (ID boost) and the rival second;
	// the rival adds a semantic rank 1, so its fused score (1/61+1/62) beats the
	// exact match's (1/61). Only the exact-ID pin can put SYS-002 first.
	textHits := NewTextIndex(recs).Search(Query{Q: "SYS-002", Limit: semanticCandidates}).Hits
	if len(textHits) != 2 || textHits[0].ID != "SYS-002" || textHits[1].ID != "BRK-001" {
		t.Fatalf("text ranking = %+v, want SYS-002 then BRK-001", textHits)
	}

	resp := e.Hybrid(Query{Q: "SYS-002", Limit: 10})
	if len(resp.Hits) != 2 {
		t.Fatalf("hits = %d, want 2", len(resp.Hits))
	}
	if resp.Hits[0].ID != "SYS-002" {
		t.Errorf("exact ID match not pinned: order = %q, %q", resp.Hits[0].ID, resp.Hits[1].ID)
	}
	if resp.Hits[0].MatchKind != "text" {
		t.Errorf("exact ID matchKind = %q, want text", resp.Hits[0].MatchKind)
	}
	if resp.Hits[1].MatchKind != "both" {
		t.Errorf("rival matchKind = %q, want both", resp.Hits[1].MatchKind)
	}
}

func TestSemanticHybridFallback(t *testing.T) {
	emb := newFakeEmbedder(128)
	recs := testRecords(4)
	base := NewTextIndex(recs)

	// Before the first build finishes the engine is indexing and already has a
	// text index to fall back to; Hybrid answers full text.
	fresh := NewSemanticEngine(SemanticConfig{Embedder: emb, Model: "fake"})
	fresh.snap = semanticSnapshot{base: base}
	resp := fresh.Hybrid(Query{Q: "topic", Limit: 5})
	if len(resp.Hits) == 0 {
		t.Fatal("not-ready engine returned no hits")
	}
	if resp.Semantic.Status != semanticIndexing {
		t.Errorf("status = %q, want indexing", resp.Semantic.Status)
	}
	for _, hit := range resp.Hits {
		if hit.MatchKind != "text" {
			t.Errorf("matchKind = %q, want text", hit.MatchKind)
		}
	}

	// An empty query never embeds and reports facets over every record.
	ready := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})
	before := emb.oneCalls.Load()
	resp = ready.Hybrid(Query{Limit: 5})
	if len(resp.Hits) != 0 {
		t.Errorf("empty query returned %d hits", len(resp.Hits))
	}
	if got := resp.Facets["doc"]["doc"]; got != 4 {
		t.Errorf("empty query facet = %d, want 4", got)
	}
	if got := emb.oneCalls.Load(); got != before {
		t.Errorf("empty query embedded %d times", got-before)
	}

	// A nil text index must not panic; the engine reports no hits.
	noText := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})
	noText.Build(context.Background(), recs, nil)
	resp = noText.Hybrid(Query{Q: "topic", Limit: 5})
	if len(resp.Hits) != 0 {
		t.Errorf("nil index returned %d hits", len(resp.Hits))
	}
	if resp.Facets == nil {
		t.Error("nil index response has no facets")
	}
}

func TestSemanticHybridPunctuationQuery(t *testing.T) {
	emb := newFakeEmbedder(128)
	recs := fusionRecords(128, emb)
	// Pinned so an embedded "!!!" would come back as a semantic hit; gating on
	// the tokeniser is what keeps it out.
	emb.mu.Lock()
	emb.pinned["!!!"] = basis(128, 1)
	emb.mu.Unlock()
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})

	before := emb.oneCalls.Load()
	resp := e.Hybrid(Query{Q: "!!!", Limit: 10})
	if got := emb.oneCalls.Load(); got != before {
		t.Errorf("punctuation-only query embedded %d times", got-before)
	}
	if len(resp.Hits) != 0 || resp.Total != 0 {
		t.Errorf("punctuation-only query returned %d hits (total %d)", len(resp.Hits), resp.Total)
	}
	// Both paths report the in-scope facets an empty token list produces.
	text := NewTextIndex(recs).Search(Query{Q: "!!!", Limit: 10})
	if !reflect.DeepEqual(resp.Facets, text.Facets) {
		t.Errorf("hybrid facets = %v, want the text path's %v", resp.Facets, text.Facets)
	}
	if got := resp.Facets["doc"]["doc"]; got != len(recs) {
		t.Errorf("facet doc=doc = %d, want %d", got, len(recs))
	}
}

func TestSemanticDuplicateKeys(t *testing.T) {
	emb := newFakeEmbedder(128)
	base := func(id, href, title string) Record {
		return Record{
			Key: "doc/DUP-001", ID: id, DocID: "doc", DocTitle: "Doc",
			Level: "system-requirements", Status: "approved", Verdict: "pass",
			Title: title, Body: "alpha beta", Href: href,
		}
	}
	recs := []Record{base("DUP-001", "doc.html#DUP-001", "first"), base("DUP-002", "doc.html#DUP-002", "second")}
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})

	if len(e.snap.recs) != 1 || e.snap.recs[0].ID != "DUP-001" {
		t.Fatalf("kept records = %+v, want only the first", e.snap.recs)
	}
	if got := e.snap.rows["doc/DUP-001"]; got != 0 {
		t.Errorf("key row = %d, want 0", got)
	}
	if len(e.snap.ident) != 1 || e.snap.ident[recordIdent(recs[0])] != 0 {
		t.Errorf("identity rows = %v, want the first record at row 0", e.snap.ident)
	}
	if got := e.State().Indexed; got != 1 {
		t.Errorf("Indexed = %d, want 1", got)
	}

	// The duplicate is never a vector candidate and never maps a hit onto the
	// wrong row, so every hit is the record the vectors and text agree on.
	resp := e.Hybrid(Query{Q: "alpha beta", Limit: 10})
	for _, hit := range resp.Hits {
		if hit.ID != "DUP-001" {
			t.Errorf("duplicate key produced hit %q", hit.ID)
		}
	}
}

func TestSemanticSkipsImportedRecords(t *testing.T) {
	d := testDoc()
	nodes := []*model.Node{
		{ID: "SYS-001", Kind: model.KindRequirement, Title: "Real", Body: "authored requirement"},
		{ID: "SRC-001", Kind: model.KindRequirement, Title: "Proxy", Body: "imported proxy",
			Attrs: map[string]any{"x-reqmd.imported": true}},
	}
	var recs []Record
	for _, n := range nodes {
		if rec, ok := RecordFrom(d, n); ok {
			recs = append(recs, rec)
		}
	}
	if len(recs) != 1 {
		t.Fatalf("projected %d records, want 1: %+v", len(recs), recs)
	}
	emb := newFakeEmbedder(128)
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})
	if got := emb.manyTexts.Load(); got != 1 {
		t.Errorf("embedded %d texts, want 1", got)
	}
	if len(e.snap.rows) != 1 {
		t.Errorf("indexed %d rows, want 1", len(e.snap.rows))
	}
	for key := range e.snap.rows {
		if strings.Contains(key, "SRC-001") {
			t.Errorf("imported proxy %q was embedded", key)
		}
	}
}

func TestSemanticBuildCancellation(t *testing.T) {
	emb := newFakeEmbedder(128)
	first := testRecords(3)
	e := buildEngine(t, emb, first, SemanticConfig{Model: "fake"})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	second := testRecords(5)
	e.Build(ctx, second, NewTextIndex(second))

	state := e.State()
	if state.Status != semanticReady || state.Indexed != 3 {
		t.Fatalf("cancelled build changed the state: %+v", state)
	}
	if len(e.snap.recs) != 3 || len(e.snap.vecs) != 3*128 {
		t.Errorf("cancelled build changed the snapshot: %d recs, %d int8", len(e.snap.recs), len(e.snap.vecs))
	}
	if got := emb.manyTexts.Load(); got != 3 {
		t.Errorf("cancelled build encoded %d texts, want the original 3", got)
	}
}

func TestSemanticBuildCancelledDuringLastBatch(t *testing.T) {
	emb := newFakeEmbedder(128)
	first := testRecords(3)
	e := buildEngine(t, emb, first, SemanticConfig{Model: "fake"})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The cancel lands while the batch is being encoded, so only the check
	// right before the publish keeps the stale build out.
	emb.mu.Lock()
	emb.onMany = cancel
	emb.mu.Unlock()

	second := testRecords(5)
	e.Build(ctx, second, NewTextIndex(second))

	state := e.State()
	if state.Status != semanticReady || state.Indexed != 3 {
		t.Fatalf("build cancelled after the last batch published: %+v", state)
	}
	if len(e.snap.recs) != 3 || len(e.snap.vecs) != 3*128 {
		t.Fatalf("cancelled build changed the snapshot: %d recs, %d int8", len(e.snap.recs), len(e.snap.vecs))
	}
	if got := e.snap.base.Len(); got != 3 {
		t.Errorf("snapshot base has %d records, want the previous 3", got)
	}
}

func TestSemanticClose(t *testing.T) {
	emb := newFakeEmbedder(128)
	recs := testRecords(3)
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})
	e.Close()
	e.Close() // idempotent: the embedder is released exactly once
	if emb.closes.Load() != 1 {
		t.Errorf("Close calls on the embedder = %d, want 1", emb.closes.Load())
	}
	if got := e.State().Status; got != semanticOff {
		t.Errorf("status after Close = %q, want off", got)
	}
	if len(e.snap.vecs) != 0 || len(e.prevCache) != 0 {
		t.Error("Close kept the vector store or the cache alive")
	}
	e.Build(context.Background(), recs, NewTextIndex(recs))
	if len(e.snap.vecs) != 0 {
		t.Error("Build after Close rebuilt the index")
	}
}

func TestSemanticHybridConcurrentWithBuild(t *testing.T) {
	emb := newFakeEmbedder(128)
	recs := testRecords(40)
	base := NewTextIndex(recs)
	e := NewSemanticEngine(SemanticConfig{Embedder: emb, Model: "fake"})
	e.Build(context.Background(), recs, base)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			edited := append([]Record(nil), recs...)
			edited[i%len(edited)].Body += " edit"
			e.Build(context.Background(), edited, NewTextIndex(edited))
		}
	}()
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				resp := e.Hybrid(Query{Q: "topic 3", Limit: 5})
				if resp.Semantic.Status != semanticReady {
					t.Errorf("status = %q, want ready", resp.Semantic.Status)
					return
				}
				if len(resp.Hits) > 5 {
					t.Errorf("limit ignored under concurrency: %d hits", len(resp.Hits))
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestSemanticCloseConcurrentWithHybrid(t *testing.T) {
	emb := &closeGuardEmbedder{fakeEmbedder: newFakeEmbedder(128)}
	recs := fusionRecords(128, emb.fakeEmbedder)
	e := buildEngine(t, emb, recs, SemanticConfig{Model: "fake"})

	var started sync.WaitGroup
	started.Add(8)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 1; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				e.Hybrid(Query{Q: "alpha beta", Limit: 5})
				if i == 1 {
					started.Done()
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(stop)
		started.Wait()
		e.Close()
	}()
	wg.Wait()

	if got := emb.closes.Load(); got != 1 {
		t.Errorf("embedder Close calls = %d, want 1", got)
	}
	if got := emb.lateCalls.Load(); got != 0 {
		t.Errorf("%d encodes started after Close", got)
	}
	if got := e.State().Status; got != semanticOff {
		t.Errorf("status after Close = %q, want off", got)
	}
}

// randomUnit returns a pseudo-random unit vector from rnd.
func randomUnit(rnd *rand.Rand, dims int) []float32 {
	v := make([]float32, dims)
	var sum float64
	for i := range v {
		x := rnd.Float64()*2 - 1
		v[i] = float32(x)
		sum += x * x
	}
	norm := math.Sqrt(sum)
	for i := range v {
		v[i] = float32(float64(v[i]) / norm)
	}
	return v
}

// floatCosine is the float32 reference the quantised cosine is compared to.
func floatCosine(a, b []float32) float64 {
	var dot float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}
	return dot
}

// TestTextCandidateCapForHybrid pins the two caps: the exported Search keeps
// the documented 50-hit ceiling, while the unexported cap lets the fusion see
// semanticCandidates text rows.
func TestTextCandidateCapForHybrid(t *testing.T) {
	recs := make([]Record, semanticCandidates+10)
	for i := range recs {
		id := fmt.Sprintf("R-%02d", i)
		recs[i] = Record{
			Key:      "d/" + id,
			ID:       id,
			DocID:    "d",
			DocTitle: "Widgets",
			Title:    "widget",
			Body:     "widget",
			Href:     "doc.html#" + id,
		}
	}
	idx := NewTextIndex(recs)

	if got := len(idx.Search(Query{Q: "widget", Limit: 100}).Hits); got != maxLimit {
		t.Fatalf("Search hits = %d, want the documented cap %d", got, maxLimit)
	}
	resp, rows := idx.search(Query{Q: "widget"}, semanticCandidates)
	if got := len(resp.Hits); got != semanticCandidates {
		t.Fatalf("candidate hits = %d, want %d", got, semanticCandidates)
	}
	if len(rows) != resp.Total {
		t.Fatalf("candidate rows = %d, want the matched total %d", len(rows), resp.Total)
	}
}
