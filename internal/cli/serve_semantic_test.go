package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode"

	"github.com/dVoo/reqmd/internal/search"
	"github.com/dVoo/reqmd/internal/workspace"
)

// fakeEmbedder is a deterministic search.Embedder: a tiny synonym table maps
// words onto concept dimensions, so a test gets a real semantic neighbour
// (cosine 1) without a network, a model cache or a real model.
type fakeEmbedder struct {
	dims    int
	synonym map[string]int
	calls   atomic.Int64
	// fail makes every batch embedding report an error, so a test can degrade a
	// live engine without unloading it.
	fail atomic.Bool
}

// newFakeEmbedder returns a fake whose "temperature" family shares a concept
// with "heat", which no requirement spells.
func newFakeEmbedder() *fakeEmbedder {
	return &fakeEmbedder{
		dims: 8,
		synonym: map[string]int{
			"temperature": 0, "thermal": 0, "heat": 0,
			"telemetry": 1, "metrics": 1, "metric": 1,
			"client": 2, "consumer": 2,
		},
	}
}

// Dims is the fake's width.
func (f *fakeEmbedder) Dims() int { return f.dims }

// Close is a no-op: the fake holds no weights.
func (f *fakeEmbedder) Close() error { return nil }

// Encode embeds one text.
func (f *fakeEmbedder) Encode(text string) ([]float32, error) {
	f.calls.Add(1)
	return f.encode(text), nil
}

// EncodeMany embeds a batch, or reports the armed failure.
func (f *fakeEmbedder) EncodeMany(texts []string) ([][]float32, error) {
	if f.fail.Load() {
		return nil, errors.New("embedding failed")
	}
	out := make([][]float32, len(texts))
	for i, text := range texts {
		out[i] = f.encode(text)
	}
	return out, nil
}

// encode sets one component per concept word the text contains.
func (f *fakeEmbedder) encode(text string) []float32 {
	vec := make([]float32, f.dims)
	for _, word := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r)
	}) {
		if concept, ok := f.synonym[word]; ok {
			vec[concept] = 1
		}
	}
	return vec
}

// fakeFactory is an embedder factory returning one fake and counting calls.
func fakeFactory(emb *fakeEmbedder, calls *atomic.Int64) embedderFactory {
	return func(context.Context) (search.Embedder, error) {
		calls.Add(1)
		return emb, nil
	}
}

// gatedEmbedder blocks EncodeMany while the gate is armed, so a test can look at
// the palette status while a rebuild is in flight.
type gatedEmbedder struct {
	*fakeEmbedder
	armed   atomic.Bool
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

// newGatedEmbedder returns a gated fake; release it to let a rebuild finish.
func newGatedEmbedder() *gatedEmbedder {
	return &gatedEmbedder{
		fakeEmbedder: newFakeEmbedder(),
		started:      make(chan struct{}, 1),
		release:      make(chan struct{}),
	}
}

// open releases the gate, at most once, so a failed assertion cannot leave the
// build blocked in a shutdown that waits for it.
func (g *gatedEmbedder) open() { g.once.Do(func() { close(g.release) }) }

// EncodeMany signals once and blocks while the gate is armed.
func (g *gatedEmbedder) EncodeMany(texts []string) ([][]float32, error) {
	if g.armed.Load() {
		select {
		case g.started <- struct{}{}:
		default:
		}
		<-g.release
	}
	return g.fakeEmbedder.EncodeMany(texts)
}

// slowEmbedder blocks the build until the build context is cancelled, and counts
// the Close calls the engine's shutdown makes.
type slowEmbedder struct {
	*fakeEmbedder
	ctx     context.Context
	started chan struct{}
	closes  atomic.Int64
}

// EncodeMany parks until the build is cancelled: shutdown must release it.
func (e *slowEmbedder) EncodeMany([]string) ([][]float32, error) {
	select {
	case e.started <- struct{}{}:
	default:
	}
	<-e.ctx.Done()
	return nil, e.ctx.Err()
}

// Close counts the releases of the embedder.
func (e *slowEmbedder) Close() error {
	e.closes.Add(1)
	return nil
}

// semanticServe starts a serveData over root with the given semantic settings and
// a fake embedder, and stops the background build when the test ends.
func semanticServe(t *testing.T, root string, opts semanticOptions, factory embedderFactory) *serveData {
	t.Helper()
	srv, _, err := newServeDataWith(context.Background(), root, serveOptions{Semantic: opts, NewEmbedder: factory})
	if err != nil {
		t.Fatalf("newServeDataWith: %v", err)
	}
	t.Cleanup(srv.closeSemantic)
	return srv
}

// waitSemanticStatus waits for the background build to reach want.
func waitSemanticStatus(t *testing.T, srv *serveData, want string) search.Semantic {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		state, _ := srv.semanticState(srv.publishedIndex())
		if state.Status == want {
			return state
		}
		if time.Now().After(deadline) {
			t.Fatalf("semantic status = %+v, want %q", state, want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestServeSemanticFlags pins the flag rules of section 2.5 without starting a
// server: an explicit model implies --semantic, the env var only picks a preset,
// and neither a bad preset nor a negative budget survives validation.
func TestServeSemanticFlags(t *testing.T) {
	noEnv := func(string) string { return "" }
	env := func(key string) string {
		if key == "REQMD_SEMANTIC_MODEL" {
			return "multilingual"
		}
		return ""
	}
	cases := []struct {
		name     string
		enabled  bool
		model    string
		modelSet bool
		maxReqs  int
		lookup   func(string) string
		want     semanticOptions
		wantErr  string
	}{
		{
			name: "default off", model: defaultSemanticModel, maxReqs: defaultSemanticMaxReqs,
			lookup: noEnv, want: semanticOptions{Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs},
		},
		{
			name: "explicit flag", enabled: true, model: "base-4m", maxReqs: 10,
			lookup: noEnv, want: semanticOptions{Enabled: true, Model: "base-4m", MaxReqs: 10},
		},
		{
			name: "model implies semantic", model: "multilingual", modelSet: true, maxReqs: defaultSemanticMaxReqs,
			lookup: noEnv, want: semanticOptions{Enabled: true, Model: "multilingual", MaxReqs: defaultSemanticMaxReqs},
		},
		{
			name: "env alone stays off", model: defaultSemanticModel, maxReqs: defaultSemanticMaxReqs,
			lookup: env, want: semanticOptions{Model: "multilingual", MaxReqs: defaultSemanticMaxReqs},
		},
		{
			name: "flag beats env", enabled: true, model: "base-4m", modelSet: true, maxReqs: defaultSemanticMaxReqs,
			lookup: env, want: semanticOptions{Enabled: true, Model: "base-4m", MaxReqs: defaultSemanticMaxReqs},
		},
		{
			name: "unknown preset", enabled: true, model: "enormous", maxReqs: defaultSemanticMaxReqs,
			lookup: noEnv, wantErr: "blink-8m, multilingual, base-4m",
		},
		{
			name: "negative budget", enabled: true, model: defaultSemanticModel, maxReqs: -1,
			lookup: noEnv, wantErr: "--semantic-max-reqs",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveSemanticFlags(tc.enabled, tc.model, tc.modelSet, tc.maxReqs, tc.lookup)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want one containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveSemanticFlags: %v", err)
			}
			if got != tc.want {
				t.Errorf("options = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestServeSemanticBadFlagsExitOne pins the two fail-fast flags: a plain error
// from RunE is exit code 1, and it names every preset the user could pick.
func TestServeSemanticBadFlagsExitOne(t *testing.T) {
	root := writeSearchSpec(t)

	out, err := runCmd(t, NewRootCmd(""), "serve", root, "--semantic-model", "enormous")
	if err == nil {
		t.Fatalf("unknown --semantic-model started serve; output: %s", out)
	}
	for _, preset := range semanticPresetNames {
		if !strings.Contains(err.Error(), preset) {
			t.Errorf("error %q does not list preset %q", err, preset)
		}
	}

	out, err = runCmd(t, NewRootCmd(""), "serve", root, "--semantic", "--semantic-max-reqs", "-1")
	if err == nil {
		t.Fatalf("negative --semantic-max-reqs started serve; output: %s", out)
	}
	if !strings.Contains(err.Error(), "--semantic-max-reqs") {
		t.Errorf("error %q does not name the flag", err)
	}
}

// TestResolveModelCacheDir pins the cache-dir precedence and the one failure
// mode: no env var and no user cache dir is an error, not a panic.
func TestResolveModelCacheDir(t *testing.T) {
	userCache := func() (string, error) { return "/home/u/.cache", nil }
	cases := []struct {
		name    string
		env     map[string]string
		cache   func() (string, error)
		want    string
		wantErr bool
	}{
		{
			name:  "reqmd dir wins",
			env:   map[string]string{"REQMD_MODEL_DIR": "/models", "GO_POTION_HOME": "/potion"},
			cache: userCache, want: "/models",
		},
		{
			name:  "potion home next",
			env:   map[string]string{"GO_POTION_HOME": "/potion"},
			cache: userCache, want: "/potion",
		},
		{
			name:  "user cache fallback",
			env:   map[string]string{},
			cache: userCache, want: "/home/u/.cache/reqmd/models",
		},
		{
			name:    "unresolvable",
			env:     map[string]string{},
			cache:   func() (string, error) { return "", errors.New("no home") },
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveModelCacheDir(func(key string) string { return tc.env[key] }, tc.cache)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("dir = %q, want an error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveModelCacheDir: %v", err)
			}
			if got != tc.want {
				t.Errorf("dir = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestServeSemanticIndexingReachesReady pins the background build and the hybrid
// answer: serve reports indexing first, then fuses vector neighbours into the
// text hits, and an exact ID stays pinned at rank 1.
func TestServeSemanticIndexingReachesReady(t *testing.T) {
	root := writeSearchSpec(t)
	emb := newFakeEmbedder()
	var calls atomic.Int64
	srv := semanticServe(t, root, semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs}, fakeFactory(emb, &calls))

	state := waitSemanticStatus(t, srv, statusSemanticReady)
	if !state.Enabled || state.Model != defaultSemanticModel {
		t.Errorf("state = %+v, want an enabled blink-8m engine", state)
	}
	// The imported proxy is never indexed: three authored requirements remain.
	if state.Indexed != 3 {
		t.Errorf("indexed = %d, want 3", state.Indexed)
	}

	// "heat" appears in no requirement, so every hit came from the vector side.
	semanticOnly, _ := serveSearch(t, srv, "/api/search?q=heat")
	if semanticOnly.Total == 0 {
		t.Fatal("no semantic neighbour for a synonym query")
	}
	for _, hit := range semanticOnly.Hits {
		if hit.MatchKind != "semantic" {
			t.Errorf("hit %s matchKind = %q, want semantic", hit.ID, hit.MatchKind)
		}
	}
	if semanticOnly.Semantic.Status != statusSemanticReady {
		t.Errorf("semantic block = %+v, want ready", semanticOnly.Semantic)
	}

	// "temperature" is in two titles, so both lists carry the same records.
	both, _ := serveSearch(t, srv, "/api/search?q=temperature")
	if len(both.Hits) != 2 {
		t.Fatalf("hits = %v, want the two temperature requirements", searchIDs(both))
	}
	for _, hit := range both.Hits {
		if hit.MatchKind != "both" {
			t.Errorf("hit %s matchKind = %q, want both", hit.ID, hit.MatchKind)
		}
	}

	// An exact ID outranks whatever the two rankings produced.
	exact, _ := serveSearch(t, srv, "/api/search?q=SYS-002&limit=5")
	if len(exact.Hits) == 0 || exact.Hits[0].ID != "SYS-002" {
		t.Fatalf("hits = %v, want SYS-002 at rank 1", searchIDs(exact))
	}
}

// TestServeSemanticEditDuringLoadKeepsLoad pins that an edit only cancels a
// build: cancelling an in-flight model load would restart the download and
// re-print the "loading model" line for the same run.
func TestServeSemanticEditDuringLoadKeepsLoad(t *testing.T) {
	root := writeSearchSpec(t)
	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int64
	factory := func(ctx context.Context) (search.Embedder, error) {
		if calls.Add(1) == 1 {
			close(started)
		}
		select {
		case <-release:
			return newFakeEmbedder(), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	srv, _, err := newServeDataWith(context.Background(), root, serveOptions{
		Semantic:    semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs},
		NewEmbedder: factory,
	})
	if err != nil {
		t.Fatalf("newServeDataWith: %v", err)
	}
	t.Cleanup(srv.closeSemantic)

	<-started
	// Two edits land while the model is loading: both must be recorded, not
	// turned into a cancelled load.
	srv.kickSemantic()
	srv.kickSemantic()
	close(release)

	waitSemanticStatus(t, srv, statusSemanticReady)
	if got := calls.Load(); got != 1 {
		t.Errorf("the model was loaded %d times, want the one load to survive the edits", got)
	}
}

// TestServeSemanticMaxReqsHatch pins decision D7's ordering: the count hatch
// runs before the model is loaded, so an oversized tree never downloads weights,
// and the endpoint keeps answering full-text hits.
func TestServeSemanticMaxReqsHatch(t *testing.T) {
	root := writeSearchSpec(t)
	var calls atomic.Int64
	srv := semanticServe(t, root, semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: 1},
		func(context.Context) (search.Embedder, error) {
			calls.Add(1)
			return newFakeEmbedder(), nil
		})

	waitSemanticStatus(t, srv, statusSemanticLimit)
	if calls.Load() != 0 {
		t.Errorf("the model was loaded %d times for an oversized tree, want 0", calls.Load())
	}
	resp, _ := serveSearch(t, srv, "/api/search?q=platform")
	if len(resp.Hits) != 1 || resp.Hits[0].ID != "SYS-001" || resp.Hits[0].MatchKind != "text" {
		t.Errorf("hits = %+v, want the SYS-001 text hit", resp.Hits)
	}
	if resp.Semantic.Status != statusSemanticLimit || !resp.Semantic.Enabled {
		t.Errorf("semantic block = %+v, want disabled_limit", resp.Semantic)
	}
}

// TestServeSemanticLoadFailure pins the degradation: a model that cannot load is
// reported as an error status, and the server keeps answering from text.
func TestServeSemanticLoadFailure(t *testing.T) {
	root := writeSearchSpec(t)
	srv := semanticServe(t, root, semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs},
		func(context.Context) (search.Embedder, error) {
			return nil, errors.New("no weights")
		})

	waitSemanticStatus(t, srv, statusSemanticError)
	resp, rec := serveSearch(t, srv, "/api/search?q=platform")
	if rec.Code != 200 || len(resp.Hits) != 1 || resp.Hits[0].ID != "SYS-001" {
		t.Fatalf("hits = %+v, want the text hit to survive the failure", resp.Hits)
	}
	if resp.Semantic.Status != statusSemanticError {
		t.Errorf("semantic block = %+v, want error", resp.Semantic)
	}
}

// TestServeSemanticOffWithoutFlag pins the default path: no engine, no vectors,
// and the response says semantic search is off.
func TestServeSemanticOffWithoutFlag(t *testing.T) {
	root := writeSearchSpec(t)
	srv := semanticServe(t, root, semanticOptions{Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs}, nil)

	resp, _ := serveSearch(t, srv, "/api/search?q=platform")
	if len(resp.Hits) != 1 || resp.Hits[0].MatchKind != "text" {
		t.Errorf("hits = %+v, want the plain text hit", resp.Hits)
	}
	if resp.Semantic.Enabled || resp.Semantic.Status != statusSemanticOff {
		t.Errorf("semantic block = %+v, want off", resp.Semantic)
	}
}

// TestServeSemanticRebuildReportsIndexing pins the stale-tree window: between an
// edit and the rebuilt vectors, the engine is still ready for the tree it
// indexed, so the handler must answer from the published index instead and the
// palette must not claim ready.
func TestServeSemanticRebuildReportsIndexing(t *testing.T) {
	root := writeSearchSpec(t)
	emb := newGatedEmbedder()
	srv := semanticServe(t, root, semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs},
		func(context.Context) (search.Embedder, error) { return emb, nil })
	// Registered after semanticServe, so it runs before the shutdown that waits
	// for the build: a failing assertion must not deadlock the cleanup.
	t.Cleanup(emb.open)
	waitSemanticStatus(t, srv, statusSemanticReady)

	emb.armed.Store(true)
	// Replace the draft telemetry requirement, so the edit changes both the
	// index and one record's vector.
	writeFile(t, root, "sys/sys.md", "# System\n\n"+
		mdReq("SYS-001", "Platform temperature", "status: approved\nvariant: [Base]\n")+
		mdReq("SYS-003", "Fresh telemetry gauge", "status: approved\nvariant: [Base]\n"))
	if err := srv.apply(workspace.ChangeSet{Paths: []string{filepath.Join(root, "sys", "sys.md")}}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	<-emb.started // the rebuild is embedding the edited tree

	state, engine := srv.semanticState(srv.publishedIndex())
	if state.Status == statusSemanticReady || engine != nil {
		t.Fatalf("state = %+v during a rebuild, want indexing and no hybrid path", state)
	}
	resp, _ := serveSearch(t, srv, "/api/search?q=telemetry")
	if got := searchIDs(resp); len(got) != 1 || got[0] != "SYS-003" {
		t.Fatalf("hits = %v during a rebuild, want the edited tree's SYS-003", got)
	}
	if resp.Semantic.Status != statusSemanticIndexing {
		t.Errorf("semantic block = %+v, want indexing", resp.Semantic)
	}
	// An empty query must read the same index, or its facets contradict the hits.
	facets, _ := serveSearch(t, srv, "/api/search?doc=sys")
	if got := facets.Facets["doc"]["sys"]; got != 2 {
		t.Errorf("facets[doc][sys] = %d during a rebuild, want the tree's two requirements", got)
	}

	emb.open()
	waitSemanticStatus(t, srv, statusSemanticReady)
	// The rebuilt vectors follow the edit: the deleted requirement is gone and the
	// new one keeps the anchor its page uses.
	resp, _ = serveSearch(t, srv, "/api/search?q=telemetry")
	if len(resp.Hits) != 1 || resp.Hits[0].ID != "SYS-003" || resp.Hits[0].Href != "sys-requirements.html#SYS-003" {
		t.Fatalf("hits = %+v after the rebuild, want SYS-003 with its page anchor", resp.Hits)
	}
	if resp.Semantic.Status != statusSemanticReady || resp.Semantic.Indexed != 3 {
		t.Errorf("semantic block = %+v, want ready over the three authored requirements", resp.Semantic)
	}
}

// TestServeSemanticRebuildAfterReady pins a rebuild long after the engine is
// ready: the edit re-indexes, and the hybrid hits and their hrefs follow it.
func TestServeSemanticRebuildAfterReady(t *testing.T) {
	root := writeSearchSpec(t)
	var calls atomic.Int64
	srv := semanticServe(t, root, semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs},
		fakeFactory(newFakeEmbedder(), &calls))
	waitSemanticStatus(t, srv, statusSemanticReady)

	// "heat" reaches the temperature family through the vector side only.
	before, _ := serveSearch(t, srv, "/api/search?q=heat")
	if ids := searchIDs(before); !slices.Contains(ids, "SYS-001") {
		t.Fatalf("hits = %v, want SYS-001 among the vector neighbours", ids)
	}

	writeFile(t, root, "sys/sys.md", "# System\n\n"+
		mdReq("SYS-010", "Thermal envelope", "status: approved\nvariant: [Base]\n")+
		mdReq("SYS-002", "Draft telemetry", "status: draft\nvariant: [Premium]\n"))
	if err := srv.apply(workspace.ChangeSet{Paths: []string{filepath.Join(root, "sys", "sys.md")}}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	waitSemanticStatus(t, srv, statusSemanticReady)

	after, _ := serveSearch(t, srv, "/api/search?q=heat")
	ids := searchIDs(after)
	if !slices.Contains(ids, "SYS-010") || slices.Contains(ids, "SYS-001") {
		t.Fatalf("hits = %v, want the edited tree's SYS-010 and not the removed SYS-001", ids)
	}
	for _, hit := range after.Hits {
		if hit.ID == "SYS-010" && hit.Href != "sys-requirements.html#SYS-010" {
			t.Errorf("hit href = %q, want the edited requirement's anchor", hit.Href)
		}
	}
}

// TestServeSemanticShutdownDuringBuild pins the shutdown contract: cancelling
// serve closes the engine exactly once, releases the build, and leaves no
// goroutine behind.
func TestServeSemanticShutdownDuringBuild(t *testing.T) {
	root := writeSearchSpec(t)
	ctx, cancel := context.WithCancel(context.Background())
	loaded := make(chan *slowEmbedder, 1)
	before := runtime.NumGoroutine()
	srv, _, err := newServeDataWith(ctx, root, serveOptions{
		Semantic: semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs},
		NewEmbedder: func(buildCtx context.Context) (search.Embedder, error) {
			emb := &slowEmbedder{fakeEmbedder: newFakeEmbedder(), ctx: buildCtx, started: make(chan struct{}, 1)}
			loaded <- emb
			return emb, nil
		},
	})
	if err != nil {
		t.Fatalf("newServeDataWith: %v", err)
	}
	emb := <-loaded
	<-emb.started

	cancel()
	srv.closeSemantic()
	srv.closeSemantic() // shutdown is idempotent: the weights are released once
	if got := emb.closes.Load(); got != 1 {
		t.Errorf("embedder closed %d times, want exactly 1", got)
	}
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutines = %d, want no more than the %d before the build", runtime.NumGoroutine(), before)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestServeSemanticDisabledMemory pins decision D7's memory hatch as the handler
// reports it: the engine's own status is relayed, and text search keeps working.
func TestServeSemanticDisabledMemory(t *testing.T) {
	root := writeSearchSpec(t)
	var calls atomic.Int64
	srv, _, err := newServeDataWith(context.Background(), root, serveOptions{
		Semantic:    semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs},
		NewEmbedder: fakeFactory(newFakeEmbedder(), &calls),
		// Smaller than one record's vectors, so the hatch refuses the index.
		MemoryLimit: func() int64 { return 100 },
	})
	if err != nil {
		t.Fatalf("newServeDataWith: %v", err)
	}
	t.Cleanup(srv.closeSemantic)

	waitSemanticStatus(t, srv, "disabled_memory")
	resp, _ := serveSearch(t, srv, "/api/search?q=platform")
	if len(resp.Hits) != 1 || resp.Hits[0].ID != "SYS-001" || resp.Hits[0].MatchKind != "text" {
		t.Fatalf("hits = %+v, want the full-text hit", resp.Hits)
	}
	if !resp.Semantic.Enabled || resp.Semantic.Status != "disabled_memory" {
		t.Errorf("semantic block = %+v, want the engine's disabled_memory status", resp.Semantic)
	}
}

// TestServeSemanticTreeShrinkLeavesDisabledLimit pins the hatch as a per-tree
// decision: a run that was disabled_limit and whose tree then shrinks below
// --semantic-max-reqs moves to indexing and on to ready.
func TestServeSemanticTreeShrinkLeavesDisabledLimit(t *testing.T) {
	root := writeSearchSpec(t) // three authored requirements
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var loads atomic.Int64
	srv, _, err := newServeDataWith(context.Background(), root, serveOptions{
		Semantic: semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: 2},
		NewEmbedder: func(ctx context.Context) (search.Embedder, error) {
			loads.Add(1)
			select {
			case started <- struct{}{}:
			default:
			}
			select {
			case <-release:
				return newFakeEmbedder(), nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
	})
	if err != nil {
		t.Fatalf("newServeDataWith: %v", err)
	}
	t.Cleanup(srv.closeSemantic)

	waitSemanticStatus(t, srv, statusSemanticLimit)
	if got := loads.Load(); got != 0 {
		t.Fatalf("the model was loaded %d times for an oversized tree, want 0", got)
	}

	// The tree shrinks below the hatch: two requirements remain.
	sysPath := filepath.Join(root, "sys", "sys.md")
	swPath := filepath.Join(root, "sw", "sw.md")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+
		mdReq("SYS-001", "Platform temperature", "status: approved\nvariant: [Base]\n")+
		mdReq("SYS-002", "Draft telemetry", "status: draft\nvariant: [Premium]\n"))
	if err := os.Remove(swPath); err != nil {
		t.Fatalf("removing %s: %v", swPath, err)
	}
	if err := srv.apply(workspace.ChangeSet{Paths: []string{sysPath, swPath}}); err != nil {
		t.Fatalf("apply: %v", err)
	}

	<-started // the load is in flight: the status must say indexing, not the hatch
	if state, _ := srv.semanticState(srv.publishedIndex()); state.Status != statusSemanticIndexing {
		t.Fatalf("semantic status = %+v during the load, want indexing", state)
	}
	close(release)
	state := waitSemanticStatus(t, srv, statusSemanticReady)
	if state.Indexed != 2 {
		t.Errorf("indexed = %d, want the shrunk tree's two requirements", state.Indexed)
	}
}

// TestServeSemanticBuildWithDeadContextDoesNotLoad pins the startup race: a build
// whose context died before it reached the load must not download the model, and
// must not leave the loading flag set for every later edit to wait on.
func TestServeSemanticBuildWithDeadContextDoesNotLoad(t *testing.T) {
	root := writeSearchSpec(t)
	srv, _, err := newServeData(root, nil, nil) // semantic off, so no load starts
	if err != nil {
		t.Fatalf("newServeData: %v", err)
	}
	t.Cleanup(srv.closeSemantic)
	srv.semantic = semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs}
	var loads atomic.Int64
	srv.newEmbedder = func(ctx context.Context) (search.Embedder, error) {
		loads.Add(1)
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return newFakeEmbedder(), nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	srv.buildSemantic(ctx)

	if got := loads.Load(); got != 0 {
		t.Errorf("a build whose context was already dead loaded the model %d times, want 0", got)
	}
	srv.semanticMu.Lock()
	loading := srv.engineLoading
	srv.semanticMu.Unlock()
	if loading {
		t.Error("a cancelled build left the loading flag set: a later edit would never load the model")
	}
}

// TestServeSearchHybridKeepsEngineState pins that a hybrid answer keeps the state
// its own snapshot was fused under: the handler reads a state before it asks the
// engine, and installing that read afterwards would let a response claim ready
// while its hits came from the engine's text-only fallback.
func TestServeSearchHybridKeepsEngineState(t *testing.T) {
	root := writeSearchSpec(t)
	emb := newFakeEmbedder()
	srv := semanticServe(t, root, semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs},
		func(context.Context) (search.Embedder, error) { return emb, nil })
	waitSemanticStatus(t, srv, statusSemanticReady)
	idx := srv.publishedIndex()
	state, engine := srv.semanticState(idx)
	if engine == nil || state.Status != statusSemanticReady {
		t.Fatalf("state = %+v engine = %v, want a ready engine", state, engine)
	}

	// The engine degrades between that read and the fusion: a rebuild over an
	// edited record whose embedding fails.
	emb.fail.Store(true)
	recs := slices.Clone(idx.Records())
	recs[0].Title += " (edited)"
	engine.Build(context.Background(), recs, idx)
	if got := engine.State().Status; got == statusSemanticReady {
		t.Fatalf("engine status = %q, want a degraded state", got)
	}

	resp := answerSearch(state, engine, idx, search.Query{Q: "temperature"})
	if resp.Semantic.Status == state.Status {
		t.Errorf("semantic block = %+v, want the state the hits were answered under", resp.Semantic)
	}
	for _, hit := range resp.Hits {
		if hit.MatchKind == "semantic" && resp.Semantic.Status != statusSemanticReady {
			t.Errorf("hit %s is semantic under status %q", hit.ID, resp.Semantic.Status)
		}
	}
	// The endpoint answers under the same contract.
	endpoint, _ := serveSearch(t, srv, "/api/search?q=temperature")
	for _, hit := range endpoint.Hits {
		if hit.MatchKind == "semantic" && endpoint.Semantic.Status != statusSemanticReady {
			t.Errorf("hit %s is semantic under status %q", hit.ID, endpoint.Semantic.Status)
		}
	}
}

// TestServeSemanticConcurrentSearch hits the endpoint from several readers while
// a semantic rebuild swaps the index and the vectors, under -race.
func TestServeSemanticConcurrentSearch(t *testing.T) {
	root := writeSearchSpec(t)
	var calls atomic.Int64
	srv := semanticServe(t, root, semanticOptions{Enabled: true, Model: defaultSemanticModel, MaxReqs: defaultSemanticMaxReqs},
		fakeFactory(newFakeEmbedder(), &calls))
	waitSemanticStatus(t, srv, statusSemanticReady)

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				rec := httptest.NewRecorder()
				srv.searchHandler(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/search?q=telemetry&doc=sys", nil))
				if rec.Code != http.StatusOK {
					t.Errorf("status = %d during a rebuild", rec.Code)
					return
				}
			}
		}()
	}

	sysPath := filepath.Join(root, "sys", "sys.md")
	for i := range 5 {
		writeFile(t, root, "sys/sys.md", "# System\n\n"+
			mdReq("SYS-001", "Platform temperature", "status: approved\nvariant: [Base]\n")+
			mdReq(fmt.Sprintf("SYS-%03d", i+2), "Draft telemetry", "status: draft\nvariant: [Premium]\n"))
		if err := srv.apply(workspace.ChangeSet{Paths: []string{sysPath}}); err != nil {
			t.Fatalf("apply: %v", err)
		}
	}
	close(stop)
	wg.Wait()

	waitSemanticStatus(t, srv, statusSemanticReady)
	resp, _ := serveSearch(t, srv, "/api/search?q=telemetry")
	if len(resp.Hits) != 1 || resp.Hits[0].ID != "SYS-006" {
		t.Fatalf("hits = %v, want the last edit's SYS-006", searchIDs(resp))
	}
}
