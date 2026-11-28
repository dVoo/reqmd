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
	"github.com/dVoo/reqmd/internal/model"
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

// ---------------------------------------------------------------------------
// ls --json / stats --json streaming
// ---------------------------------------------------------------------------

// referenceListReport is the pre-streaming list value: every document and all
// of its rows marshalled in one call.
type referenceListReport struct {
	Documents []referenceListDoc `json:"documents"`
}

type referenceListDoc struct {
	Path       string        `json:"path"`
	Properties []string      `json:"properties"`
	Rows       []jsonListRow `json:"rows"`
}

// listFixture exercises what the hand-framed list writer must reproduce:
// sections (no attrs) mixed with requirements, a nil and an empty properties
// list, multi-line and HTML/backslash/quote-escaped attribute values, unicode
// (multi-byte and astral), an omitted optional field, and an empty document
// whose rows array must still render as [].
func listFixture() []DocumentSummary {
	return []DocumentSummary{
		{
			Path:       "spec/03-software",
			Properties: []string{"status", "asil", "note"},
			ReqCount:   2,
			ItemCount:  2,
			Rows: []NodeRow{
				{Kind: model.KindSection, ID: "SW-000", Title: "Interfaces & <types>", Attrs: map[string]any{"status": "section"}},
				{Kind: model.KindRequirement, ID: "SW-001", Title: "Parse \"quoted\" input",
					Attrs: map[string]any{"status": "approved", "asil": "B", "note": "line one\nline two\ttabbed"}},
				{Kind: model.KindRequirement, ID: "SW-002", Title: "Übernehmen — 日本語 🚀",
					Attrs: map[string]any{"status": "draft", "note": `back\slash & <b>bold</b>`}},
				{Kind: model.KindSection, ID: "SW-003", Title: "Notes"},
			},
		},
		{Path: "spec/04-tests", ReqCount: 1, Rows: []NodeRow{{Kind: model.KindRequirement, ID: "TC-001"}}},
		{Path: "spec/05-empty", Properties: []string{}},
	}
}

func referenceListJSON(t *testing.T, docs []DocumentSummary) string {
	t.Helper()
	jr := referenceListReport{Documents: make([]referenceListDoc, 0, len(docs))}
	for _, doc := range docs {
		jdoc := referenceListDoc{
			Path:       doc.Path,
			Properties: doc.Properties,
			Rows:       make([]jsonListRow, 0, len(doc.Rows)),
		}
		for _, row := range doc.Rows {
			jrow := jsonListRow{Type: row.Kind.String(), ID: row.ID, Title: row.Title}
			if row.Kind == model.KindRequirement {
				jrow.Attrs = row.Attrs
			}
			jdoc.Rows = append(jdoc.Rows, jrow)
		}
		jr.Documents = append(jr.Documents, jdoc)
	}
	b, err := json.MarshalIndent(jr, "", "  ")
	if err != nil {
		t.Fatalf("marshal reference: %v", err)
	}
	return string(b) + "\n"
}

func TestFormatListJSONTo_MatchesMarshalIndent(t *testing.T) {
	for _, docs := range [][]DocumentSummary{listFixture(), {}, {{Path: "only"}}} {
		var got strings.Builder
		if err := FormatListJSONTo(&got, docs); err != nil {
			t.Fatalf("FormatListJSONTo: %v", err)
		}
		if want := referenceListJSON(t, docs); got.String() != want {
			t.Errorf("streamed list JSON differs from json.MarshalIndent\ngot:\n%s\nwant:\n%s", got.String(), want)
		}
		if wrapper := FormatListJSON(docs); wrapper != got.String() {
			t.Errorf("FormatListJSON != FormatListJSONTo\ngot:\n%s\nwant:\n%s", wrapper, got.String())
		}
	}
}

// referenceStatsReport is the pre-streaming stats value.
type referenceStatsReport struct {
	Documents         []jsonStatsDoc `json:"documents"`
	TotalRequirements int            `json:"total_requirements"`
	TotalDocuments    int            `json:"total_documents"`
}

func referenceStatsJSON(t *testing.T, docs []DocumentSummary, totalReqs int) string {
	t.Helper()
	jr := referenceStatsReport{TotalRequirements: totalReqs, TotalDocuments: len(docs)}
	for _, doc := range docs {
		jr.Documents = append(jr.Documents, jsonStatsDoc{
			Path:           doc.Path,
			ReqCount:       doc.ReqCount,
			ItemCount:      doc.ItemCount,
			AttributeStats: attributeCounts(doc),
		})
	}
	b, err := json.MarshalIndent(jr, "", "  ")
	if err != nil {
		t.Fatalf("marshal reference: %v", err)
	}
	return string(b) + "\n"
}

func TestFormatStatsJSONTo_MatchesMarshalIndent(t *testing.T) {
	for _, tc := range []struct {
		docs  []DocumentSummary
		total int
	}{
		{listFixture(), 3},
		{nil, 0},
		{[]DocumentSummary{{Path: "a"}}, 0},
	} {
		var got strings.Builder
		if err := FormatStatsJSONTo(&got, tc.docs, tc.total); err != nil {
			t.Fatalf("FormatStatsJSONTo: %v", err)
		}
		if want := referenceStatsJSON(t, tc.docs, tc.total); got.String() != want {
			t.Errorf("streamed stats JSON differs from json.MarshalIndent\ngot:\n%s\nwant:\n%s", got.String(), want)
		}
		if wrapper := FormatStatsJSON(tc.docs, tc.total); wrapper != got.String() {
			t.Errorf("FormatStatsJSON != FormatStatsJSONTo\ngot:\n%s\nwant:\n%s", wrapper, got.String())
		}
	}
}

// flushRecorder counts the writes a report is delivered in and remembers how
// much of it arrived in the first one. A materializing formatter hands over the
// whole report in a single Write; a streamer flushes every 4 KiB, long before
// the last document has been formatted.
type flushRecorder struct {
	buf        strings.Builder
	firstLen   int
	writes     int
	firstAtLen int
}

func (f *flushRecorder) Write(p []byte) (int, error) {
	if f.writes == 0 {
		f.firstLen = len(p)
		f.firstAtLen = f.buf.Len()
	}
	f.writes++
	return f.buf.Write(p)
}

// bigList spreads n requirement rows over docs documents, the shape of a real
// spec tree: the non-streaming writer holds every row of every document before
// the first byte leaves, the streamer one row.
func bigList(docs, n int) []DocumentSummary {
	per := n / docs
	out := make([]DocumentSummary, 0, docs)
	for d := range docs {
		props := []string{"status", "note"}
		rows := make([]NodeRow, 0, per)
		for i := range per {
			rows = append(rows, NodeRow{
				Kind: model.KindRequirement,
				ID:   fmt.Sprintf("SW-%02d-%05d", d, i),
				Attrs: map[string]any{
					"status": "approved", "note": "trace \"SW-000000\" does not resolve",
				},
			})
		}
		out = append(out, DocumentSummary{
			Path: fmt.Sprintf("spec/%02d", d), Properties: props, Rows: rows, ReqCount: per,
		})
	}
	return out
}

// TestFormatListJSONTo_StreamsIncrementally proves the output reaches the
// writer long before the last document is formatted: a whole-report marshal
// delivers its only Write after everything is built.
func TestFormatListJSONTo_StreamsIncrementally(t *testing.T) {
	docs := bigList(20, 20000)
	w := &flushRecorder{}
	if err := FormatListJSONTo(w, docs); err != nil {
		t.Fatalf("FormatListJSONTo: %v", err)
	}
	total := w.buf.Len()
	if total < 1<<20 {
		t.Fatalf("fixture rendered %d bytes, too small to prove streaming", total)
	}
	if w.firstLen > 64<<10 {
		t.Errorf("first write carried %d of %d bytes, expected incremental flushes", w.firstLen, total)
	}
	if w.writes < 100 {
		t.Errorf("report delivered in %d writes (%d bytes), expected many", w.writes, total)
	}
	if total != len(referenceListJSON(t, docs)) {
		t.Errorf("streamed %d bytes, reference renders %d", total, len(referenceListJSON(t, docs)))
	}

	sw := &flushRecorder{}
	stats := make([]DocumentSummary, 0, len(docs))
	for i, doc := range docs {
		stats = append(stats, DocumentSummary{
			Path: doc.Path, Properties: doc.Properties, Rows: doc.Rows, ReqCount: doc.ReqCount,
		})
		_ = i
	}
	if err := FormatStatsJSONTo(sw, stats, 20000); err != nil {
		t.Fatalf("FormatStatsJSONTo: %v", err)
	}
	if sw.writes < 2 || sw.firstLen > 64<<10 {
		t.Errorf("stats JSON: %d writes, first %d bytes — not incremental", sw.writes, sw.firstLen)
	}
}

func TestFormatListJSONTo_PropagatesWriteError(t *testing.T) {
	listLen := len(referenceListJSON(t, listFixture()))
	for _, limit := range []int{0, 1, 64, listLen / 2} {
		if err := FormatListJSONTo(&failAfterWriter{limit: limit}, listFixture()); err == nil {
			t.Errorf("FormatListJSONTo with limit %d returned no error", limit)
		}
		if err := FormatStatsJSONTo(&failAfterWriter{limit: limit}, listFixture(), 3); err == nil {
			t.Errorf("FormatStatsJSONTo with limit %d returned no error", limit)
		}
	}
}
