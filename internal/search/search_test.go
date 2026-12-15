package search

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

// testDoc is the document context the projection tests use.
func testDoc() Doc {
	return Doc{
		ID:    "system",
		Title: "System Requirements",
		Type:  "system-requirements",
		Href:  func(id string) string { return "02-system.html#" + id },
		Verdict: func(string) string {
			return "pass"
		},
	}
}

func TestRecordFromExclusions(t *testing.T) {
	d := testDoc()
	cases := []struct {
		name string
		doc  Doc
		node *model.Node
		ok   bool
	}{
		{name: "nil node", doc: d, node: nil, ok: false},
		{name: "section", doc: d, node: &model.Node{ID: "SEC-1", Kind: model.KindSection}, ok: false},
		{name: "verification result", doc: d, node: &model.Node{ID: "RESULT:SYS-001"}, ok: false},
		{name: "test case", doc: d, node: &model.Node{ID: "TC:braking"}, ok: false},
		{name: "imported bool", doc: d, node: &model.Node{ID: "SYS-9", Attrs: map[string]any{"x-reqmd.imported": true}}, ok: false},
		{name: "imported string", doc: d, node: &model.Node{ID: "SYS-9", Attrs: map[string]any{"x-reqmd.imported": "true"}}, ok: false},
		{name: "imported false", doc: d, node: &model.Node{ID: "SYS-9", Attrs: map[string]any{"x-reqmd.imported": false}}, ok: true},
		{name: "requirement", doc: d, node: &model.Node{ID: "SYS-001", Title: "Thermal warning"}, ok: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec, ok := RecordFrom(tc.doc, tc.node)
			if ok != tc.ok {
				t.Fatalf("ok = %v, want %v", ok, tc.ok)
			}
			if !ok {
				return
			}
			if rec.ID != tc.node.ID {
				t.Errorf("ID = %q, want %q", rec.ID, tc.node.ID)
			}
		})
	}
}

func TestRecordFromDefaults(t *testing.T) {
	n := &model.Node{ID: "SYS-001", Title: "Thermal warning", Body: "The system **shall** warn."}

	rec, ok := RecordFrom(Doc{}, n)
	if !ok {
		t.Fatal("plain requirement was rejected")
	}
	if rec.Key != "SYS-001" {
		t.Errorf("Key = %q, want %q", rec.Key, "SYS-001")
	}
	if rec.Status != "approved" {
		t.Errorf("Status = %q, want approved", rec.Status)
	}
	if rec.Verdict != "none" {
		t.Errorf("Verdict = %q, want none", rec.Verdict)
	}
	if rec.Href != "" {
		t.Errorf("Href = %q, want empty", rec.Href)
	}
	if rec.Body != "The system shall warn." {
		t.Errorf("Body = %q, want stripped prose", rec.Body)
	}

	// The document context supplies every other field.
	rec, ok = RecordFrom(testDoc(), n)
	if !ok {
		t.Fatal("requirement with a document context was rejected")
	}
	if rec.Key != "system/SYS-001" {
		t.Errorf("Key = %q, want system/SYS-001", rec.Key)
	}
	if rec.DocTitle != "System Requirements" || rec.Type != "system-requirements" {
		t.Errorf("DocTitle/Type = %q/%q", rec.DocTitle, rec.Type)
	}
	if rec.Verdict != "pass" {
		t.Errorf("Verdict = %q, want pass", rec.Verdict)
	}
	if rec.Href != "02-system.html#SYS-001" {
		t.Errorf("Href = %q", rec.Href)
	}

	// An empty verdict callback result reads as "none".
	rec, _ = RecordFrom(Doc{ID: "d", Verdict: func(string) string { return "" }}, n)
	if rec.Verdict != "none" {
		t.Errorf("Verdict = %q, want none for an empty callback result", rec.Verdict)
	}

	// A declared status wins over the default.
	rec, _ = RecordFrom(Doc{}, &model.Node{ID: "SYS-2", Attrs: map[string]any{"status": "draft"}})
	if rec.Status != "draft" {
		t.Errorf("Status = %q, want draft", rec.Status)
	}
}

func TestRecordFromProseLimits(t *testing.T) {
	n := &model.Node{
		ID:        "SYS-001",
		Body:      strings.Repeat("é", 2500),
		Rationale: strings.Repeat("ü", 700),
	}
	rec, ok := RecordFrom(Doc{}, n)
	if !ok {
		t.Fatal("requirement rejected")
	}
	if got := len([]rune(rec.Body)); got != recordBodyLimit {
		t.Errorf("body runes = %d, want %d", got, recordBodyLimit)
	}
	if got := len([]rune(rec.Rationale)); got != recordRationaleLimit {
		t.Errorf("rationale runes = %d, want %d", got, recordRationaleLimit)
	}
	if !strings.HasPrefix(rec.Body, "é") || strings.ContainsRune(rec.Body, '\uFFFD') {
		t.Error("body was not cut on a rune boundary")
	}
}

func TestProjectAttrs(t *testing.T) {
	attrs := map[string]any{
		"safety":      map[string]any{"asil": "D", "critical": true, "ratio": 1.5},
		"interfaces":  []any{map[string]any{"protocol": "CAN"}, map[string]any{"protocol": "LIN"}},
		"modes":       []any{"eco", "sport"},
		"list":        []string{"alpha", "beta"},
		"nested":      map[string]string{"mode": "fast"},
		"doc":         "https://example.com/spec",
		"boundary":    strings.Repeat("b", 48),
		"toolong":     strings.Repeat("c", 49),
		"prose":       "this is a long prose sentence that must stay out of the tag list",
		"status":      "approved",
		"disposition": "deferred",
		"verify":      "test",
		"version":     3,
		"nothing":     nil,
		attrImported:  true,
	}

	text, tags := projectAttrs(attrs)

	for _, want := range []string{
		"safety.asil D",
		"safety.critical true",
		"safety.ratio 1.5",
		"interfaces.protocol CAN",
		"interfaces.protocol LIN",
		"modes eco",
		"modes sport",
		"list alpha",
		"nested.mode fast",
		"boundary " + strings.Repeat("b", 48),
		"toolong " + strings.Repeat("c", 49),
		"prose this is a long prose sentence",
		"disposition deferred",
		"doc https://example.com/spec",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("AttrsText %q missing %q", text, want)
		}
	}
	// Promoted built-ins, nil values and imported proxies stay out of the text.
	for _, unwanted := range []string{"status", "version", "approved", "nothing", "imported"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("AttrsText %q should not contain %q", text, unwanted)
		}
	}

	wantTags := []string{
		"boundary=" + strings.Repeat("b", 48),
		"disposition=deferred",
		"interfaces.protocol=CAN",
		"interfaces.protocol=LIN",
		"list=alpha",
		"list=beta",
		"modes=eco",
		"modes=sport",
		"nested.mode=fast",
		"safety.asil=D",
		"safety.critical=true",
		"verify=test",
	}
	if strings.Join(tags, "|") != strings.Join(wantTags, "|") {
		t.Errorf("AttrTags = %q, want %q", tags, wantTags)
	}
	if !sortedAndUnique(tags) {
		t.Errorf("AttrTags are not sorted and deduplicated: %q", tags)
	}

	// Projection is deterministic.
	text2, tags2 := projectAttrs(attrs)
	if text2 != text || strings.Join(tags2, "|") != strings.Join(tags, "|") {
		t.Error("projectAttrs is not deterministic")
	}

	// The depth cap drops a pathological schema.
	deep := map[string]any{"leaf": "deepvalue"}
	for i := 0; i < 12; i++ {
		deep = map[string]any{"n": deep}
	}
	deepText, _ := projectAttrs(map[string]any{"deep": deep})
	if strings.Contains(deepText, "deepvalue") {
		t.Errorf("depth cap not applied: %q", deepText)
	}
}

// sortedAndUnique reports whether tags are sorted with no duplicates.
func sortedAndUnique(tags []string) bool {
	for i := 1; i < len(tags); i++ {
		if tags[i-1] >= tags[i] {
			return false
		}
	}
	return true
}

func TestStripMarkdown(t *testing.T) {
	src := "# Thermal warning\n\n" +
		"The **system** shall _warn_ the driver when `temp` exceeds 80.\n\n" +
		"> Note: see [the spec](https://example.com/spec) and ![diagram](./d.png).\n\n" +
		"- first bullet\n" +
		"1. numbered bullet\n\n" +
		"| id | value |\n|---|---|\n| A | 1 |\n\n" +
		"```mermaid\nflowchart TD\n  A[Start] --> B[End]\n  classDef hot fill:#f00\n```\n"
	got := StripMarkdown(src)

	for _, want := range []string{
		"Thermal warning",
		"system shall warn the driver",
		"Note: see the spec and diagram.",
		"first bullet",
		"numbered bullet",
		"id value",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("StripMarkdown(%q) = %q, missing %q", src, got, want)
		}
	}
	for _, unwanted := range []string{
		"```", "~~~", "**", "`", "#", ">", "|---", "flowchart", "classDef", "https://example.com",
		"http", "./d.png", "[]((",
	} {
		if strings.Contains(got, unwanted) {
			t.Errorf("StripMarkdown left %q in %q", unwanted, got)
		}
	}
	if strings.Contains(got, "  ") {
		t.Errorf("whitespace not collapsed: %q", got)
	}
	if got != strings.TrimSpace(got) {
		t.Errorf("output is not trimmed: %q", got)
	}

	// The tilde fence form drops mermaid too, and a non-mermaid block keeps its
	// text but loses the markers.
	tildes := "Intro\n\n~~~mermaid\ngraph TD\ntildekeyword\n~~~\n\n```go\nfunc main() {}\n```\n"
	got = StripMarkdown(tildes)
	for _, unwanted := range []string{"~~~", "```", "graph TD", "tildekeyword"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("tilde strip left %q in %q", unwanted, got)
		}
	}
	if !strings.Contains(got, "func main()") {
		t.Errorf("code block content dropped: %q", got)
	}
	// Diagram keywords never reach the index.
	rec, ok := RecordFrom(Doc{}, &model.Node{
		ID:   "SYS-001",
		Body: "The system shall warn.\n\n```mermaid\nflowchart TD\nclassDef hot fill:#f00\n```\n",
	})
	if !ok {
		t.Fatal("requirement rejected")
	}
	if hits := NewTextIndex([]Record{rec}).Search(Query{Q: "flowchart classDef"}); len(hits.Hits) != 0 {
		t.Errorf("mermaid keywords are searchable: %q", hitIDs(hits))
	}

	// Identifier underscores survive emphasis stripping.
	if got := StripMarkdown("CAN_FRAME stays"); got != "CAN_FRAME stays" {
		t.Errorf("intra-word underscore stripped: %q", got)
	}
}

func TestSortRecordsDeterministic(t *testing.T) {
	base := sampleRecords()
	shuffled := append([]Record(nil), base...)
	for i := 0; i < 3; i++ {
		rand.New(rand.NewSource(int64(i))).Shuffle(len(shuffled), func(a, b int) {
			shuffled[a], shuffled[b] = shuffled[b], shuffled[a]
		})
		SortRecords(shuffled)
		if !sameRecords(shuffled, base) {
			t.Fatalf("sort from shuffle %d = %v, want %v", i, shuffled, base)
		}
	}

	// Two indexes over differently ordered copies give the same hit order.
	reversed := make([]Record, len(base))
	for i, r := range base {
		reversed[len(base)-1-i] = r
	}
	q := Query{Q: "thermal"}
	first := NewTextIndex(append([]Record(nil), base...)).Search(q)
	second := NewTextIndex(reversed).Search(q)
	if len(first.Hits) == 0 {
		t.Fatal("no hits")
	}
	if hitIDs(first) != hitIDs(second) {
		t.Errorf("hit order differs: %q vs %q", hitIDs(first), hitIDs(second))
	}

	// Href outranks ID: same document, and the href order is the opposite of the
	// ID order, so sorting by ID alone would invert the result.
	tied := []Record{
		{DocID: "a", Href: "z.html#A-1", ID: "A-1"},
		{DocID: "a", Href: "a.html#Z-9", ID: "Z-9"},
	}
	SortRecords(tied)
	if tied[0].ID != "Z-9" || tied[1].ID != "A-1" {
		t.Errorf("order = %q,%q, want the href order to outrank the ID order", tied[0].ID, tied[1].ID)
	}
}

func TestSearchTieBreakCanonicalOrder(t *testing.T) {
	// Same document, identical text: the scores tie, so the canonical
	// (DocID, Href, ID) order decides. The href order is the opposite of the ID
	// order, and the Key order agrees with the ID order, so a tie-break on
	// either would invert the result.
	p1 := Record{Key: "a/SYS-9", ID: "SYS-9", DocID: "a", DocTitle: "A", Title: "shared token", Href: "p1.html#SYS-9"}
	p2 := Record{Key: "a/SYS-1", ID: "SYS-1", DocID: "a", DocTitle: "A", Title: "shared token", Href: "p2.html#SYS-1"}
	for _, tc := range []struct {
		name string
		recs []Record
	}{
		{name: "insertion order", recs: []Record{p1, p2}},
		{name: "reversed", recs: []Record{p2, p1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := NewTextIndex(tc.recs).Search(Query{Q: "shared"})
			if got := hitIDs(resp); got != "SYS-9,SYS-1" {
				t.Errorf("hits = %q, want the href order SYS-9,SYS-1", got)
			}
		})
	}
}

// hitIDs joins a response's hit IDs for order comparisons.
func hitIDs(r Response) string {
	ids := make([]string, len(r.Hits))
	for i, h := range r.Hits {
		ids[i] = h.ID
	}
	return strings.Join(ids, ",")
}

// sameRecords reports whether two record slices hold the same records in the
// same order.
func sameRecords(a, b []Record) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Key != b[i].Key || a[i].ID != b[i].ID || a[i].DocID != b[i].DocID || a[i].Href != b[i].Href {
			return false
		}
	}
	return true
}

// sampleRecords is a small cross-document record set, in canonical order.
func sampleRecords() []Record {
	return []Record{
		{Key: "software/SW-001", ID: "SW-001", DocID: "software", DocTitle: "Software", Type: "software-requirements", Status: "approved", Verdict: "pass", Title: "Thermal sensor driver", Href: "03-software.html#SW-001", Body: "reads the thermal sensor", AttrTags: []string{"safety.asil=D"}},
		{Key: "software/SW-002", ID: "SW-002", DocID: "software", DocTitle: "Software", Type: "software-requirements", Status: "draft", Verdict: "fail", Title: "Sensor calibration", Href: "03-software.html#SW-002", Body: "calibrates at boot", AttrTags: []string{"safety.asil=B"}},
		{Key: "system/SYS-001", ID: "SYS-001", DocID: "system", DocTitle: "System", Type: "system-requirements", Status: "approved", Verdict: "pass", Title: "Thermal warning", Href: "02-system.html#SYS-001", Body: "shows a thermal warning", AttrTags: []string{"safety.asil=D"}},
		{Key: "system/SYS-002", ID: "SYS-002", DocID: "system", DocTitle: "System", Type: "system-requirements", Status: "draft", Verdict: "skipped", Title: "Braking control", Href: "02-system.html#SYS-002", Body: "applies the brakes", AttrTags: nil},
		{Key: "tests/TC-001", ID: "TC-001", DocID: "tests", DocTitle: "Tests", Type: "test-specs", Status: "approved", Verdict: "inconclusive", Title: "Thermal bench test", Href: "05-tests.html#TC-001", Body: "runs the thermal bench", AttrTags: []string{"safety.asil=D"}},
	}
}

func TestSearchTokenize(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{in: "SYS-001", want: []string{"sys-001", "sys", "001"}},
		{in: "CAN_FRAME", want: []string{"can_frame", "can", "frame"}},
		{in: "Requirements", want: []string{"requirement"}},
		{in: "a 42 temp", want: []string{"42", "temp"}},
		{in: "disjoint-check", want: []string{"disjoint-check", "disjoint", "check"}},
		// The apostrophe is not an identifier rune, so the possessive splits and
		// its "s" is dropped as a single-character term.
		{in: "driver's", want: []string{"driver"}},
		// Both normalisations of the same word are one term.
		{in: "cafe\u0301", want: []string{"café"}},
		{in: "café", want: []string{"café"}},
	}
	for _, tc := range cases {
		if got := strings.Join(tokenize(tc.in), ","); got != strings.Join(tc.want, ",") {
			t.Errorf("tokenize(%q) = %q, want %q", tc.in, got, strings.Join(tc.want, ","))
		}
	}
}

func TestSearchUnicodeNormalization(t *testing.T) {
	// A decomposed (NFD) body must be found by a precomposed (NFC) query and the
	// other way round: tokenize normalizes both sides to NFC.
	cases := []struct {
		name  string
		query string
		body  string
	}{
		{name: "composed query, decomposed body", query: "café", body: "the cafe\u0301 menu"},
		{name: "decomposed query, composed body", query: "cafe\u0301", body: "the café menu"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := Record{Key: "a/CAFE-1", ID: "CAFE-1", DocID: "a", DocTitle: "A", Title: "Menu", Body: tc.body}
			resp := NewTextIndex([]Record{rec}).Search(Query{Q: tc.query})
			if got := hitIDs(resp); got != "CAFE-1" {
				t.Errorf("query %q on body %q = %q, want CAFE-1", tc.query, tc.body, got)
			}
		})
	}

	// A combining mark continues a word but never starts one.
	if got := strings.Join(tokenize("\u0301café"), ","); got != "café" {
		t.Errorf("tokenize with a leading combining mark = %q, want %q", got, "café")
	}
	if got := tokenize("\u0301"); len(got) != 0 {
		t.Errorf("tokenize(%q) = %q, want no terms", "\u0301", got)
	}
}

func TestTextIndexRanking(t *testing.T) {
	recs := []Record{
		{Key: "a/SYS-001", ID: "SYS-001", DocID: "a", DocTitle: "A", Title: "Temperature warning display"},
		{Key: "a/OTHER-1", ID: "OTHER-1", DocID: "a", DocTitle: "A", Title: "Temperature sensor"},
		{Key: "a/BRAKE-1", ID: "BRAKE-1", DocID: "a", DocTitle: "A", Title: "Braking control"},
		{Key: "b/MENTION-1", ID: "MENTION-1", DocID: "b", DocTitle: "B", Title: "Mentions sys-001 in prose"},
	}
	x := NewTextIndex(recs)
	if x.Len() != len(recs) {
		t.Fatalf("Len = %d, want %d", x.Len(), len(recs))
	}

	// Exact ID, case-insensitive, ranks first.
	t.Run("exact id first", func(t *testing.T) {
		resp := x.Search(Query{Q: "  sys-001 "})
		if len(resp.Hits) == 0 || resp.Hits[0].ID != "SYS-001" {
			t.Fatalf("hits = %q, want SYS-001 first", hitIDs(resp))
		}
		if resp.Hits[0].MatchKind != "text" {
			t.Errorf("MatchKind = %q, want text", resp.Hits[0].MatchKind)
		}
	})

	// An ID prefix match outranks a prose mention.
	t.Run("id prefix", func(t *testing.T) {
		resp := x.Search(Query{Q: "SYS-0"})
		if len(resp.Hits) < 2 {
			t.Fatalf("hits = %q, want at least two", hitIDs(resp))
		}
		if resp.Hits[0].ID != "SYS-001" || resp.Hits[1].ID != "MENTION-1" {
			t.Errorf("hits = %q, want SYS-001 then MENTION-1", hitIDs(resp))
		}
	})

	// A title-only match is found.
	t.Run("title only", func(t *testing.T) {
		resp := x.Search(Query{Q: "braking"})
		if len(resp.Hits) != 1 || resp.Hits[0].ID != "BRAKE-1" {
			t.Fatalf("hits = %q, want BRAKE-1 only", hitIDs(resp))
		}
	})

	// Multi-word queries prefer the record matching every term.
	t.Run("multi word", func(t *testing.T) {
		resp := x.Search(Query{Q: "temperature sensor"})
		if len(resp.Hits) < 2 || resp.Hits[0].ID != "OTHER-1" {
			t.Fatalf("hits = %q, want OTHER-1 first", hitIDs(resp))
		}
	})

	// The last term matches by vocabulary prefix, so live typing finds it.
	t.Run("last term prefix", func(t *testing.T) {
		resp := x.Search(Query{Q: "temperat"})
		if resp.Total != 2 {
			t.Fatalf("total = %d, want 2 (hits %q)", resp.Total, hitIDs(resp))
		}
	})

	// Limits are clamped.
	t.Run("limit", func(t *testing.T) {
		if got := len(x.Search(Query{Q: "temperature", Limit: 1}).Hits); got != 1 {
			t.Errorf("limit 1 returned %d hits", got)
		}
		if resp := x.Search(Query{Q: "temperature", Limit: 0}); resp.Total == 0 || len(resp.Hits) != resp.Total {
			t.Errorf("default limit returned %d of %d", len(resp.Hits), resp.Total)
		}
	})

	// An empty query yields no hits but still reports facets.
	t.Run("empty query", func(t *testing.T) {
		resp := x.Search(Query{})
		if resp.Hits == nil || len(resp.Hits) != 0 || resp.Total != 0 {
			t.Fatalf("resp = %+v, want non-nil empty hits", resp)
		}
		if resp.Facets["doc"]["a"] != 3 || resp.Facets["doc"]["b"] != 1 {
			t.Errorf("facets = %+v", resp.Facets)
		}
		if resp.Semantic.Status != "off" {
			t.Errorf("semantic status = %q, want off", resp.Semantic.Status)
		}
	})
}

func TestSearchPrefixShare(t *testing.T) {
	// Two equally long records hold one occurrence each: the exact word in one,
	// a vocabulary extension of it in the other. The exact word must win, because
	// the expansion scores at prefixShare of an exact term.
	recs := []Record{
		{Key: "a/EXACT-1", ID: "EXACT-1", DocID: "a", DocTitle: "A", Title: "term"},
		{Key: "a/EXTEND-1", ID: "EXTEND-1", DocID: "a", DocTitle: "A", Title: "termzz"},
	}
	x := NewTextIndex(recs)
	if x.lengths[0] != x.lengths[1] {
		t.Fatalf("lengths = %v, want the equal lengths the comparison needs", x.lengths)
	}
	resp := x.Search(Query{Q: "term"})
	if got := hitIDs(resp); got != "EXACT-1,EXTEND-1" {
		t.Errorf("hits = %q, want the exact word first", got)
	}
	// The expansion still finds the extended word, so live typing keeps working.
	if resp.Total != 2 {
		t.Errorf("total = %d, want 2", resp.Total)
	}
}

func TestSearchPrefixTermCap(t *testing.T) {
	// More vocabulary extensions than maxPrefixTerms, so the scan has to stop at
	// the cap instead of scoring every extension.
	recs := []Record{{Key: "a/EXACT-1", ID: "EXACT-1", DocID: "a", DocTitle: "A", Title: "baseline"}}
	for i := 0; i < maxPrefixTerms+40; i++ {
		id := fmt.Sprintf("EXT-%03d", i)
		title := "baseline" + string(rune('a'+i/26)) + string(rune('a'+i%26))
		recs = append(recs, Record{Key: "a/" + id, ID: id, DocID: "a", DocTitle: "A", Title: title})
	}
	resp := NewTextIndex(recs).Search(Query{Q: "baseline", Limit: maxLimit})
	if want := maxPrefixTerms + 1; resp.Total != want {
		t.Errorf("total = %d, want %d (the exact term plus the cap)", resp.Total, want)
	}
	if len(resp.Hits) == 0 || resp.Hits[0].ID != "EXACT-1" {
		t.Errorf("hits = %q, want the exact term first", hitIDs(resp))
	}
}

func TestClampLimit(t *testing.T) {
	const n = 60
	recs := make([]Record, n)
	for i := range recs {
		id := fmt.Sprintf("C-%03d", i)
		recs[i] = Record{Key: "a/" + id, ID: id, DocID: "a", DocTitle: "A", Title: "commonword"}
	}
	x := NewTextIndex(recs)

	cases := []struct {
		name string
		q    Query
		want int
	}{
		{name: "absent", q: Query{Q: "commonword"}, want: defaultLimit},
		{name: "zero", q: Query{Q: "commonword", Limit: 0}, want: defaultLimit},
		{name: "negative", q: Query{Q: "commonword", Limit: -5}, want: defaultLimit},
		{name: "at maximum", q: Query{Q: "commonword", Limit: maxLimit}, want: maxLimit},
		{name: "above maximum", q: Query{Q: "commonword", Limit: 1000}, want: maxLimit},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := x.Search(tc.q)
			if resp.Total != n {
				t.Fatalf("total = %d, want %d", resp.Total, n)
			}
			if len(resp.Hits) != tc.want {
				t.Errorf("hits = %d, want %d", len(resp.Hits), tc.want)
			}
		})
	}
	// No limit ever returns more than the maximum.
	if got := len(x.Search(Query{Q: "commonword", Limit: 10_000}).Hits); got > maxLimit {
		t.Errorf("hits = %d, want at most %d", got, maxLimit)
	}
}

func TestSearchDocTitle(t *testing.T) {
	// Only the document title carries the term: the ID, title, attribute text,
	// rationale and body must not match it.
	x := NewTextIndex([]Record{
		{Key: "a/BRAKE-1", ID: "BRAKE-1", DocID: "a", DocTitle: "Braking subsystem", Title: "Warning lamp"},
		{Key: "a/FIRE-1", ID: "FIRE-1", DocID: "a", DocTitle: "Thermal subsystem", Title: "Heat detector"},
	})
	if resp := x.Search(Query{Q: "braking"}); hitIDs(resp) != "BRAKE-1" || resp.Total != 1 {
		t.Fatalf("hits = %q, total = %d, want BRAKE-1 only", hitIDs(resp), resp.Total)
	}

	// A title match outranks a document-title match at equal term frequency:
	// both records hold one "zebra", but weightTitle exceeds weightDocTitle.
	tied := NewTextIndex([]Record{
		{Key: "a/TITLE-1", ID: "TITLE-1", DocID: "a", DocTitle: "alpha", Title: "zebra"},
		{Key: "a/DOCTITLE-1", ID: "DOCTITLE-1", DocID: "a", DocTitle: "zebra", Title: "alpha"},
	})
	// The document title counts toward the recorded length: 3 ID sub-tokens at
	// weightID, one title token and one document-title token.
	if want := float32(3*weightID + weightTitle + weightDocTitle); tied.lengths[0] != want || tied.lengths[1] != want {
		t.Fatalf("lengths = %v, want %v", tied.lengths, want)
	}
	if resp := tied.Search(Query{Q: "zebra"}); hitIDs(resp) != "TITLE-1,DOCTITLE-1" {
		t.Errorf("hits = %q, want the title match first", hitIDs(resp))
	}

	// Every record of a document carries its title, so weightDocTitle sits below
	// weightAttrsText: an attribute line that carries the term must not be
	// flooded by a document title that merely repeats it.
	if weightDocTitle != 2.0 || weightDocTitle >= weightAttrsText {
		t.Fatalf("weightDocTitle = %v, want 2.0 and below weightAttrsText %v", weightDocTitle, weightAttrsText)
	}

	// At equal term frequency and equal weighted length, weightAttrsText (2.5)
	// outranks weightDocTitle (2.0): the container title a record inherits from
	// its document must never beat the attribute that names the same word.
	equal := NewTextIndex([]Record{
		{Key: "a/DOC-3", ID: "DOC-3", DocID: "a", DocTitle: "zebra", Title: "alpha",
			AttrsText: "beta"},
		{Key: "a/ATT-3", ID: "ATT-3", DocID: "a", DocTitle: "alpha", Title: "beta",
			AttrsText: "zebra"},
	})
	if equal.lengths[0] != equal.lengths[1] {
		t.Fatalf("lengths = %v, want the equal shape this case needs", equal.lengths)
	}
	if resp := equal.Search(Query{Q: "zebra"}); hitIDs(resp) != "ATT-3,DOC-3" {
		t.Errorf("hits = %q, want the attribute-text match first", hitIDs(resp))
	}

	// Length normalisation is part of the score, so a document title can still
	// win against a long attribute line: that is a length effect, not a weight
	// one, and the projection keeps every attribute word so it stays that way.
	fields := NewTextIndex([]Record{
		{Key: "a/DOCTITLE-2", ID: "DOCTITLE-2", DocID: "a", DocTitle: "zebra", Title: "alpha"},
		{Key: "a/ATTRS-2", ID: "ATTRS-2", DocID: "a", DocTitle: "alpha", Title: "beta",
			AttrsText: "zebra safety.asil=D owner brake pedal"},
	})
	if resp := fields.Search(Query{Q: "zebra"}); hitIDs(resp) != "DOCTITLE-2,ATTRS-2" {
		t.Errorf("hits = %q, want the shorter document title first", hitIDs(resp))
	}
}

func TestSearchFiltersAndFacets(t *testing.T) {
	x := NewTextIndex(sampleRecords())

	t.Run("empty query with filters", func(t *testing.T) {
		resp := x.Search(Query{Doc: "software"})
		if len(resp.Hits) != 0 || resp.Total != 0 {
			t.Fatalf("hits = %q, want none", hitIDs(resp))
		}
		if resp.Facets["doc"]["software"] != 2 || len(resp.Facets["doc"]) != 1 {
			t.Errorf("doc facets = %v", resp.Facets["doc"])
		}
		if resp.Facets["status"]["approved"] != 1 || resp.Facets["status"]["draft"] != 1 {
			t.Errorf("status facets = %v", resp.Facets["status"])
		}
	})

	cases := []struct {
		name string
		q    Query
		want string
	}{
		{name: "doc", q: Query{Q: "thermal", Doc: "software"}, want: "SW-001"},
		{name: "level", q: Query{Q: "thermal", Type: "test-specs"}, want: "TC-001"},
		{name: "status", q: Query{Q: "calibration", Status: "draft"}, want: "SW-002"},
		{name: "verdict", q: Query{Q: "brakes", Verdict: "skipped"}, want: "SYS-002"},
		{name: "attr", q: Query{Q: "calibration", Attrs: []string{"safety.asil=B"}}, want: "SW-002"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := x.Search(tc.q)
			if got := hitIDs(resp); got != tc.want {
				t.Errorf("hits = %q, want %q", got, tc.want)
			}
			if resp.Total != len(resp.Hits) {
				t.Errorf("total = %d, hits = %d", resp.Total, len(resp.Hits))
			}
		})
	}

	// Filters combine with AND, and facets cover only the filtered set.
	resp := x.Search(Query{Q: "thermal", Attrs: []string{"safety.asil=D"}, Doc: "system"})
	if got := hitIDs(resp); got != "SYS-001" {
		t.Fatalf("hits = %q, want SYS-001", got)
	}
	if len(resp.Facets["doc"]) != 1 || resp.Facets["doc"]["system"] != 1 {
		t.Errorf("doc facets = %v, want only system", resp.Facets["doc"])
	}
	if resp.Facets["status"]["approved"] != 1 || len(resp.Facets["status"]) != 1 {
		t.Errorf("status facets = %v", resp.Facets["status"])
	}
	if resp.Facets["verdict"]["pass"] != 1 || len(resp.Facets["verdict"]) != 1 {
		t.Errorf("verdict facets = %v", resp.Facets["verdict"])
	}
	if resp.Facets["type"]["system-requirements"] != 1 {
		t.Errorf("type facets = %v", resp.Facets["type"])
	}

	// A filter that matches nothing yields no hits and empty facet buckets.
	resp = x.Search(Query{Q: "thermal", Status: "withdrawn"})
	if resp.Total != 0 || len(resp.Hits) != 0 {
		t.Errorf("hits = %q, want none", hitIDs(resp))
	}
	if len(resp.Facets["status"]) != 0 {
		t.Errorf("status facets = %v, want empty", resp.Facets["status"])
	}
}

func TestSearchSnippets(t *testing.T) {
	recs := []Record{
		{
			Key: "body/1", ID: "BODY-1", DocID: "body", DocTitle: "Body", Title: "Body match",
			Body: "The system shall display a warning when the zebra temperature exceeds 80 degrees.",
			// The rationale also matches: the body must win.
			Rationale: "zebra rationale marker",
		},
		{
			Key: "rat/2", ID: "RAT-2", DocID: "rat", DocTitle: "Rat", Title: "Rationale match",
			Rationale: "the zebra rationale explains the requirement",
		},
		{
			Key: "attrs/3", ID: "ATTR-3", DocID: "attrs", DocTitle: "Attrs", Title: "Attr match",
			AttrsText: "safety zebra driver",
		},
	}
	x := NewTextIndex(recs)

	byID := func(resp Response, id string) Hit {
		for _, h := range resp.Hits {
			if h.ID == id {
				return h
			}
		}
		t.Fatalf("hit %s missing from %q", id, hitIDs(resp))
		return Hit{}
	}
	resp := x.Search(Query{Q: "zebra"})
	if s := byID(resp, "BODY-1").Snippet; !strings.Contains(s, "zebra temperature") || strings.Contains(s, "rationale marker") {
		t.Errorf("snippet = %q, want the body window", s)
	}
	if s := byID(resp, "RAT-2").Snippet; !strings.Contains(s, "rationale explains") {
		t.Errorf("snippet = %q, want the rationale", s)
	}
	if s := byID(resp, "ATTR-3").Snippet; !strings.Contains(s, "safety zebra") {
		t.Errorf("snippet = %q, want the attribute text", s)
	}
	for _, h := range resp.Hits {
		if strings.ContainsAny(h.Snippet, "<>\uFFFD") {
			t.Errorf("snippet %q is not plain text", h.Snippet)
		}
	}

	// An ID-only match falls back to the head of the body.
	long := strings.Repeat("alpha beta gamma delta ", 40)
	fallback := NewTextIndex([]Record{{
		Key: "id/1", ID: "ZEBRA-1", DocID: "id", DocTitle: "Id", Title: "Head", Body: long,
	}})
	hits := fallback.Search(Query{Q: "ZEBRA-1"})
	if len(hits.Hits) == 0 {
		t.Fatal("no hit for the ID query")
	}
	snippet := hits.Hits[0].Snippet
	if got := len([]rune(snippet)); got > snippetFallbackLen {
		t.Errorf("fallback snippet runes = %d, want <= %d", got, snippetFallbackLen)
	}
	if !strings.HasPrefix(snippet, "alpha beta gamma") || !strings.HasSuffix(snippet, "…") {
		t.Errorf("fallback snippet = %q", snippet)
	}

	// A match deep in a long body is windowed and bounded.
	deepBody := strings.Repeat("alpha beta gamma delta ", 100) + "the zebra appears here"
	deep := NewTextIndex([]Record{{Key: "deep/1", ID: "DEEP-1", DocID: "deep", DocTitle: "Deep", Title: "Deep", Body: deepBody}})
	hits = deep.Search(Query{Q: "zebra"})
	if len(hits.Hits) == 0 {
		t.Fatal("no hit for the deep query")
	}
	snippet = hits.Hits[0].Snippet
	if got := len([]rune(snippet)); got > snippetLen {
		t.Errorf("snippet runes = %d, want <= %d", got, snippetLen)
	}
	if !strings.Contains(snippet, "zebra") {
		t.Errorf("snippet = %q, want the matching window", snippet)
	}
}

func TestCompactScript(t *testing.T) {
	recs := make([]Record, 0, len(sampleRecords())+1)
	recs = append(recs, sampleRecords()...)
	recs = append(recs, Record{
		Key: "x/XSS-1", ID: "XSS-1", DocID: "x", DocTitle: "X", Title: "</script><script>alert(1)</script>",
		Body: "SECRETBODY", Rationale: "SECRETRATIONALE", AttrsText: "SECRETATTRSTEXT",
		Href: "x.html#XSS-1",
	})

	first, err := CompactScript(recs)
	if err != nil {
		t.Fatalf("CompactScript: %v", err)
	}
	second, err := CompactScript(recs)
	if err != nil {
		t.Fatalf("CompactScript: %v", err)
	}
	if string(first) != string(second) {
		t.Error("CompactScript is not byte-deterministic")
	}
	script := string(first)
	if !strings.HasPrefix(script, "window.__REQMD_SEARCH_INDEX__=") {
		t.Errorf("missing window assignment: %q", script[:40])
	}
	if !strings.HasSuffix(script, ";\n") {
		t.Errorf("missing trailing newline: %q", script[len(script)-5:])
	}
	for _, unwanted := range []string{"</script", "\"body\"", "\"rationale\"", "\"attstext\"", "SECRETBODY", "SECRETRATIONALE", "SECRETATTRSTEXT"} {
		if strings.Contains(script, unwanted) {
			t.Errorf("CompactScript leaked %q", unwanted)
		}
	}

	payload := strings.TrimSuffix(strings.TrimPrefix(script, "window.__REQMD_SEARCH_INDEX__="), ";\n")
	var compact []CompactRecord
	if err := json.Unmarshal([]byte(payload), &compact); err != nil {
		t.Fatalf("payload is not JSON: %v", err)
	}
	want := append([]Record(nil), recs...)
	SortRecords(want)
	if len(compact) != len(want) {
		t.Fatalf("records = %d, want %d", len(compact), len(want))
	}
	for i := range want {
		if compact[i].ID != want[i].ID || compact[i].Href != want[i].Href || compact[i].Type != want[i].Type {
			t.Errorf("record %d = %+v, want %s (type %q)", i, compact[i], want[i].ID, want[i].Type)
		}
	}
	if !strings.Contains(payload, `"ty":`) {
		t.Errorf("compact payload missing the document-type \"ty\" key: %s", payload)
	}

	// An empty set still emits an array, not null.
	empty, err := CompactScript(nil)
	if err != nil {
		t.Fatalf("CompactScript: %v", err)
	}
	if got := string(empty); got != "window.__REQMD_SEARCH_INDEX__=[];\n" {
		t.Errorf("empty script = %q", got)
	}
}

func TestResponseJSONShape(t *testing.T) {
	resp := NewTextIndex(sampleRecords()).Search(Query{Q: "thermal", Limit: 1})
	if len(resp.Hits) != 1 {
		t.Fatalf("hits = %d, want 1", len(resp.Hits))
	}
	payload, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{`"query":`, `"total":`, `"hits":`, `"facets":`, `"semantic":`, `"docId":`, `"docTitle":`, `"matchKind":"text"`} {
		if !strings.Contains(string(payload), key) {
			t.Errorf("response JSON %s missing %s", payload, key)
		}
	}
}

func TestSearchConcurrent(t *testing.T) {
	x := NewTextIndex(sampleRecords())
	queries := []Query{
		{Q: "thermal"},
		{Q: "thermal", Doc: "system"},
		{Q: "sensor", Status: "draft"},
		{Q: "SYS-001"},
		{},
	}
	want := make([]string, len(queries))
	for i, q := range queries {
		want[i] = hitIDs(x.Search(q))
	}

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for n := 0; n < 20; n++ {
				i := (g + n) % len(queries)
				if got := hitIDs(x.Search(queries[i])); got != want[i] {
					t.Errorf("goroutine %d: hits = %q, want %q", g, got, want[i])
					return
				}
			}
		}(g)
	}
	wg.Wait()
}

func TestProjectAttrsItemRefValuesSearchable(t *testing.T) {
	attrs := map[string]any{
		"depends-on": "power/POWER-001~2",
		"links":      map[string]any{"peer": []any{"peer/PEER-001", "power/POWER-002"}},
	}
	text, tags := projectAttrs(attrs)
	for _, want := range []string{"depends-on power/POWER-001~2", "links.peer peer/PEER-001", "links.peer power/POWER-002"} {
		if !strings.Contains(text, want) {
			t.Errorf("projectAttrs text missing %q: %q", want, text)
		}
	}
	if !strings.Contains(strings.Join(tags, " "), "depends-on=power/POWER-001~2") {
		t.Errorf("projectAttrs tags missing item-ref value: %v", tags)
	}
}
