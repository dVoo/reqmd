package reporter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/graph"
)

// streamFixture exercises every branch both writers have: several documents,
// duplicate requirement IDs (suppression), pass-1 errors, graph checks at all
// three levels, a verdict, a multi-line "→ hint" message, parse errors, both
// finding sections, and an active filter.
func streamFixture() *Report {
	r := &Report{
		TotalReqs: 7,
		ValidReqs: 4,
		Filter:    `"Premium" in variant`,
		Strict:    true,
		DocHeaders: []DocHeader{
			{Path: "spec/03-software", Title: "Software", ReqCount: 5,
				ReqIDs: []string{"SW-001", "SW-002", "SW-001", "SW-003", "SW-004", "SW-005"}},
			{Path: "spec/04-tests", Title: "Tests", ReqCount: 2,
				ReqIDs: []string{"TC-001", "TC-002"}},
		},
		ValErrors: []ValidationError{
			{File: "spec/03-software/sw.md", ReqID: "SW-002",
				Message: "status must be one of [draft approved]\n  → hint: did you mean \"draft\" or \"approved\"?"},
		},
		ParseErrors: []ParseError{
			{File: "spec/04-tests", Message: "compiling schema: bad YAML"},
		},
		GraphChecks: []graph.CheckResult{
			{File: "spec/03-software", ReqID: "SW-001", Level: graph.LevelWarning, Code: graph.CodeBrokenRef,
				Message: `trace "SW-999" does not resolve`},
			{File: "spec/03-software", ReqID: "SW-003", Level: graph.LevelError, Code: graph.CodeCircular,
				Message: "circular trace chain"},
			{File: "spec/03-software", ReqID: "SW-004", Level: graph.LevelInfo, Code: graph.CodeVerdict,
				Message: "pass"},
			{File: "spec/04-tests", ReqID: "TC-001", Level: graph.LevelInfo, Code: graph.CodeVerdict,
				Message: "pass"},
			{File: "report.ctrf.json", ReqID: "RESULT:r1", Level: graph.LevelError, Code: graph.CodeFailingVerdict,
				Outcome: "fail", Message: "latest verdict is fail"},
			{Level: graph.LevelWarning, Code: graph.CodeUnboundResult, Message: "unbound-result: TEST-X"},
			{File: "spec/04-tests/schema.yaml", Level: graph.LevelError, Code: graph.CodeDuplicateDocumentID,
				Message: `document-id "tests" is declared twice`},
		},
	}
	r.NewIndex()
	return r
}

// referenceReport is the whole-tree JSON shape the pre-streaming FormatJSON
// marshalled in one call. Only the parity test needs it now.
type referenceReport struct {
	Documents        []jsonDocSection `json:"documents"`
	ParseErrors      []jsonParseErr   `json:"parse_errors"`
	Results          []jsonChk        `json:"results,omitempty"`
	DocumentFindings []jsonChk        `json:"document_findings,omitempty"`
	Summary          jsonSummary      `json:"summary"`
	Version          int              `json:"version"`
	ExitCode         int              `json:"exit_code"`
}

// referenceJSON rebuilds the report the pre-streaming way — one jsonReport value
// marshalled in a single call — so the streamed framing is compared against the
// algorithm it replaced, not against itself.
func referenceJSON(t *testing.T, r *Report) string {
	t.Helper()
	warnCount, errorCount := r.counts()
	jr := referenceReport{
		Version:  1,
		ExitCode: r.ExitCode(),
		Summary: jsonSummary{
			Total:       r.TotalReqs,
			Valid:       r.ValidReqs,
			Invalid:     len(r.ValErrors) + errorCount,
			ParseErrors: len(r.ParseErrors),
			Warnings:    warnCount,
			Filter:      r.Filter,
			Strict:      r.Strict,
		},
		Documents:   make([]jsonDocSection, 0, len(r.DocHeaders)),
		ParseErrors: make([]jsonParseErr, 0, len(r.ParseErrors)),
	}
	for _, dh := range r.DocHeaders {
		jr.Documents = append(jr.Documents, r.jsonSection(dh))
	}
	for _, pe := range r.ParseErrors {
		jr.ParseErrors = append(jr.ParseErrors, jsonParseErr(pe))
	}
	if findings := r.resultFindings(); len(findings) > 0 {
		jr.Results = jsonChecks(findings, true)
	}
	if findings := r.docFindings(); len(findings) > 0 {
		jr.DocumentFindings = jsonChecks(findings, false)
	}
	b, err := json.MarshalIndent(jr, "", "  ")
	if err != nil {
		t.Fatalf("marshal reference: %v", err)
	}
	return string(b) + "\n"
}

func TestFormatTo_MatchesFormat(t *testing.T) {
	r := streamFixture()

	var text bytes.Buffer
	if err := r.FormatTo(&text); err != nil {
		t.Fatalf("FormatTo: %v", err)
	}
	if got, want := text.String(), r.Format(); got != want {
		t.Errorf("FormatTo != Format\ngot:\n%s\nwant:\n%s", got, want)
	}

	var js bytes.Buffer
	if err := r.FormatJSONTo(&js); err != nil {
		t.Fatalf("FormatJSONTo: %v", err)
	}
	if got, want := js.String(), r.FormatJSON(); got != want {
		t.Errorf("FormatJSONTo != FormatJSON\ngot:\n%s\nwant:\n%s", got, want)
	}

	// Byte-identity with the single-marshal algorithm the streamer replaces.
	if got, want := js.String(), referenceJSON(t, r); got != want {
		t.Errorf("streamed JSON differs from json.MarshalIndent(jr) reference\ngot:\n%s\nwant:\n%s", got, want)
	}

	// Same document, decoded.
	var streamed, reference referenceReport
	if err := json.Unmarshal(js.Bytes(), &streamed); err != nil {
		t.Fatalf("unmarshal streamed: %v", err)
	}
	if err := json.Unmarshal([]byte(referenceJSON(t, r)), &reference); err != nil {
		t.Fatalf("unmarshal reference: %v", err)
	}
	if !reflect.DeepEqual(streamed, reference) {
		t.Errorf("decoded streamed JSON differs\nstreamed: %+v\nreference: %+v", streamed, reference)
	}
}

func TestFormatTo_EmptyReport(t *testing.T) {
	r := &Report{}
	var text, js bytes.Buffer
	if err := r.FormatTo(&text); err != nil {
		t.Fatalf("FormatTo: %v", err)
	}
	if err := r.FormatJSONTo(&js); err != nil {
		t.Fatalf("FormatJSONTo: %v", err)
	}
	if got, want := js.String(), referenceJSON(t, r); got != want {
		t.Errorf("empty report JSON\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// failAfterWriter accepts limit bytes, then fails. bufio.Writer latches the
// error, so both writers must surface it from the flush.
type failAfterWriter struct {
	limit int
	n     int
}

func (f *failAfterWriter) Write(p []byte) (int, error) {
	if f.n+len(p) > f.limit {
		allowed := f.limit - f.n
		f.n = f.limit
		return allowed, fmt.Errorf("write refused after %d bytes", f.limit)
	}
	f.n += len(p)
	return len(p), nil
}

func TestFormatTo_PropagatesWriteError(t *testing.T) {
	r := streamFixture()
	for _, limit := range []int{0, 1, 16, 512} {
		if err := r.FormatTo(&failAfterWriter{limit: limit}); err == nil {
			t.Errorf("FormatTo with limit %d returned no error", limit)
		}
		if err := r.FormatJSONTo(&failAfterWriter{limit: limit}); err == nil {
			t.Errorf("FormatJSONTo with limit %d returned no error", limit)
		}
	}
}

func TestFormatTo_SuccessfulWriter(t *testing.T) {
	r := &Report{DocHeaders: []DocHeader{{Path: "a", Title: "A", ReqIDs: []string{"R1"}}}}
	r.NewIndex()
	if err := r.FormatTo(io.Discard); err != nil {
		t.Fatalf("FormatTo: %v", err)
	}
	if err := r.FormatJSONTo(io.Discard); err != nil {
		t.Fatalf("FormatJSONTo: %v", err)
	}
}

// bigReport spreads n requirements over docs documents plus one finding each,
// the shape of a real spec tree: the non-streaming path holds every document's
// requirements at once, the streamer only the current document's.
func bigReport(docs, n int) *Report {
	per := n / docs
	r := &Report{TotalReqs: per * docs, ValidReqs: per * docs}
	for d := range docs {
		ids := make([]string, 0, per)
		for i := range per {
			ids = append(ids, fmt.Sprintf("SW-%02d-%05d", d, i))
		}
		r.DocHeaders = append(r.DocHeaders, DocHeader{
			Path: fmt.Sprintf("spec/%02d", d), Title: "Software", ReqCount: per, ReqIDs: ids,
		})
		for _, id := range ids {
			r.GraphChecks = append(r.GraphChecks, graph.CheckResult{
				File: "spec/03-software", ReqID: id, Level: graph.LevelWarning,
				Code: graph.CodeBrokenRef, Message: `trace "SW-000000" does not resolve`,
			})
		}
	}
	r.NewIndex()
	return r
}

// TestFormatJSONTo_Allocations pins the streaming win. The non-streaming path
// retains a jsonReport for the whole tree, marshals it into a []byte and copies
// that into a string; the streamer holds one document's sections at a time.
// encoding/json itself expands every block it writes (~3x its bytes), so the
// streamed floor is ~1/3 of the whole-tree figure at any document count — hence
// the 1/3 threshold, measured at ~0.28 for 40 documents below. What drops
// without a floor is retained memory: the whole-tree jsonReport value, its
// []byte and its string copy no longer coexist.
func TestFormatJSONTo_Allocations(t *testing.T) {
	if testing.Short() {
		t.Skip("allocation benchmark takes a second in -short mode")
	}
	if raceEnabled {
		t.Skip("allocation counts are inflated by the race detector")
	}
	r := bigReport(40, 20000)

	streamed := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			if err := r.FormatJSONTo(io.Discard); err != nil {
				b.Fatal(err)
			}
		}
	})
	buffered := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			if s := r.FormatJSON(); s == "" {
				b.Fatal("empty report")
			}
		}
	})

	sb, nb := streamed.AllocedBytesPerOp(), buffered.AllocedBytesPerOp()
	t.Logf("FormatJSONTo: %d B/op, %d allocs/op; FormatJSON: %d B/op, %d allocs/op",
		sb, streamed.AllocsPerOp(), nb, buffered.AllocsPerOp())
	if sb*3 >= nb {
		t.Errorf("streaming allocated %d B/op, expected under a third of %d B/op", sb, nb)
	}
}

// BenchmarkFormatJSON_Streaming is the reporting microbenchmark for
// FormatJSON vs FormatJSONTo(io.Discard) on a 10k-requirement report.
func BenchmarkFormatJSON_Streaming(b *testing.B) {
	r := bigReport(20, 10000)
	if !strings.Contains(r.FormatJSON(), `"SW-19-00499"`) {
		b.Fatal("fixture did not render the last requirement")
	}
	b.Run("FormatJSON", func(b *testing.B) {
		for b.Loop() {
			_ = r.FormatJSON()
		}
	})
	b.Run("FormatJSONTo", func(b *testing.B) {
		for b.Loop() {
			if err := r.FormatJSONTo(io.Discard); err != nil {
				b.Fatal(err)
			}
		}
	})
}
