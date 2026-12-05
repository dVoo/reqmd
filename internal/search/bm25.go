package search

import (
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Field weights and BM25 constants. The weights are BM25F-style: they both
// multiply a term's occurrence count and count toward the document length, so a
// match in a requirement ID outweighs one buried in the body. weightDocTitle
// sits below weightAttrsText because every record of a document carries the
// document title, so a higher weight floods a search for it.
const (
	weightID        = 5.0
	weightTitle     = 4.0
	weightDocTitle  = 2.0
	weightAttrsText = 2.5
	weightRationale = 1.5
	weightBody      = 1.0

	bm25K1 = 1.2
	bm25B  = 0.75
)

// Query limits and boosts.
const (
	defaultLimit  = 20
	maxLimit      = 50
	exactIDBoost  = 50.0
	prefixIDBoost = 20.0
	// prefixShare scores the last-token vocabulary prefix expansion at half
	// weight, so live typing cannot outrank an exact word match.
	prefixShare = 0.5
	// maxPrefixTerms bounds a short prefix's vocabulary expansion.
	maxPrefixTerms = 256
)

// Snippet bounds.
const (
	snippetLen         = 200
	snippetFallbackLen = 160
	// snippetLeadShare is the fraction of the window that precedes the match.
	snippetLeadShare = 3
)

// posting is one document's weighted term frequency.
type posting struct {
	doc    uint32
	weight float32
}

// TextIndex is an immutable BM25 index: built once from records and then read
// concurrently by HTTP handlers without locking.
type TextIndex struct {
	records  []Record
	lengths  []float32
	postings map[string][]posting
	vocab    []string
	avgLen   float32
}

// NewTextIndex builds the immutable index over recs. The caller keeps ownership
// of the slice but must not mutate it afterwards.
func NewTextIndex(recs []Record) *TextIndex {
	x := &TextIndex{
		records:  recs,
		lengths:  make([]float32, len(recs)),
		postings: make(map[string][]posting, len(recs)*8),
	}
	var total float64
	for i := range recs {
		r := &recs[i]
		counts := make(map[string]float32, 32)
		var length float32
		add := func(text string, weight float32) {
			for _, term := range tokenize(text) {
				counts[term] += weight
				length += weight
			}
		}
		add(r.ID, weightID)
		add(r.Title, weightTitle)
		add(r.DocTitle, weightDocTitle)
		add(r.AttrsText, weightAttrsText)
		add(r.Rationale, weightRationale)
		add(r.Body, weightBody)

		x.lengths[i] = length
		total += float64(length)
		for term, w := range counts {
			x.postings[term] = append(x.postings[term], posting{doc: uint32(i), weight: w})
		}
	}
	if len(recs) > 0 {
		x.avgLen = float32(total / float64(len(recs)))
	}
	x.vocab = make([]string, 0, len(x.postings))
	for term := range x.postings {
		x.vocab = append(x.vocab, term)
	}
	sort.Strings(x.vocab)
	return x
}

// Len returns the number of indexed records.
func (x *TextIndex) Len() int { return len(x.records) }

// Records returns the indexed records in index order. Do not mutate the result.
func (x *TextIndex) Records() []Record { return x.records }

// Search runs the query against the index. The zero-value Query returns no hits
// and facets over every record.
func (x *TextIndex) Search(q Query) Response {
	resp, _ := x.search(q, clampLimit(q.Limit))
	return resp
}

// search is Search with an explicit hit cap, so a hybrid can fuse more
// candidates than /api/search is allowed to return. It also returns every
// matched row in rank order: Hits is capped, while Total and Facets count the
// whole matched set, and a hybrid needs that set to count a vector-only
// neighbour on top of it without counting a cap-hidden text match twice.
func (x *TextIndex) search(q Query, cap int) (Response, []uint32) {
	resp := Response{
		Query:  q.Q,
		Hits:   []Hit{},
		Facets: newFacets(),
		// The text index alone is never semantic; a hybrid engine overwrites it.
		Semantic: Semantic{Status: "off"},
	}
	scope := x.scope(q)
	terms := tokenize(q.Q)
	trimmed := strings.TrimSpace(q.Q)

	if len(terms) == 0 {
		resp.Facets = x.facets(scope)
		return resp, nil
	}

	inScope := make(map[uint32]bool, len(scope))
	for _, doc := range scope {
		inScope[doc] = true
	}
	scores := make(map[uint32]float32, len(scope))
	for i, term := range terms {
		x.addTermScore(scores, inScope, term, 1)
		if i == len(terms)-1 {
			x.addPrefixScores(scores, inScope, term)
		}
	}

	type candidate struct {
		doc   uint32
		score float32
		exact bool
	}
	matched := make([]candidate, 0, len(scope))
	for _, doc := range scope {
		rec := &x.records[doc]
		score := scores[doc]
		exact := trimmed != "" && strings.EqualFold(rec.ID, trimmed)
		switch {
		case exact:
			score += exactIDBoost
		case trimmed != "" && hasPrefixFold(rec.ID, trimmed):
			score += prefixIDBoost
		}
		if score <= 0 {
			continue
		}
		matched = append(matched, candidate{doc: doc, score: score, exact: exact})
	}
	// An exact ID match always ranks first, then score, then canonical order so
	// the same records always produce the same hit sequence.
	sort.Slice(matched, func(i, j int) bool {
		a, b := matched[i], matched[j]
		if a.exact != b.exact {
			return a.exact
		}
		if a.score != b.score {
			return a.score > b.score
		}
		return recordLess(&x.records[a.doc], &x.records[b.doc])
	})

	resp.Total = len(matched)
	docs := make([]uint32, 0, len(matched))
	for _, m := range matched {
		docs = append(docs, m.doc)
	}
	resp.Facets = x.facets(docs)
	for _, m := range matched[:min(cap, len(matched))] {
		rec := &x.records[m.doc]
		resp.Hits = append(resp.Hits, Hit{
			ID:        rec.ID,
			DocID:     rec.DocID,
			DocTitle:  rec.DocTitle,
			Level:     rec.Level,
			Status:    rec.Status,
			Verdict:   rec.Verdict,
			Title:     rec.Title,
			Snippet:   makeSnippet(rec, terms, snippetLen),
			Href:      rec.Href,
			MatchKind: "text",
		})
	}
	return resp, docs
}

// clampLimit applies the documented default and maximum.
func clampLimit(limit int) int {
	if limit <= 0 {
		return defaultLimit
	}
	if limit > maxLimit {
		return maxLimit
	}
	return limit
}

// recordLess is the canonical record order (DocID, Href, ID) of decision 2.1,
// used to break score ties, so tied hits order as CompactScript does.
func recordLess(a, b *Record) bool {
	if a.DocID != b.DocID {
		return a.DocID < b.DocID
	}
	if a.Href != b.Href {
		return a.Href < b.Href
	}
	if a.ID != b.ID {
		return a.ID < b.ID
	}
	return a.Key < b.Key
}

// scope returns the indexes of the records that pass every filter, in record
// order.
func (x *TextIndex) scope(q Query) []uint32 {
	attrs := make([]string, 0, len(q.Attrs))
	for _, a := range q.Attrs {
		if a = strings.TrimSpace(a); a != "" {
			attrs = append(attrs, a)
		}
	}
	out := make([]uint32, 0, len(x.records))
	for i := range x.records {
		rec := &x.records[i]
		if q.Doc != "" && !strings.EqualFold(rec.DocID, q.Doc) {
			continue
		}
		if q.Level != "" && !strings.EqualFold(rec.Level, q.Level) {
			continue
		}
		if q.Status != "" && !strings.EqualFold(rec.Status, q.Status) {
			continue
		}
		if q.Verdict != "" && !strings.EqualFold(rec.Verdict, q.Verdict) {
			continue
		}
		if !hasAllTags(rec.AttrTags, attrs) {
			continue
		}
		out = append(out, uint32(i))
	}
	return out
}

// hasAllTags reports whether every "path=value" filter is present in tags.
func hasAllTags(tags, want []string) bool {
	for _, w := range want {
		found := false
		for _, tag := range tags {
			if strings.EqualFold(tag, w) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// addTermScore accumulates one term's BM25 contribution, scaled by factor, for
// every in-scope document.
func (x *TextIndex) addTermScore(scores map[uint32]float32, scope map[uint32]bool, term string, factor float64) {
	postings := x.postings[term]
	if len(postings) == 0 || x.avgLen <= 0 {
		return
	}
	idf := inverseDocFreq(len(x.records), len(postings))
	for _, p := range postings {
		if !scope[p.doc] {
			continue
		}
		tf := float64(p.weight)
		denom := tf + bm25K1*(1-bm25B+bm25B*float64(x.lengths[p.doc])/float64(x.avgLen))
		if denom <= 0 {
			continue
		}
		scores[p.doc] += float32(factor * idf * tf * (bm25K1 + 1) / denom)
	}
}

// addPrefixScores scores the vocabulary terms that extend the last query term
// at half weight, so typing "temperat" already finds "temperature".
func (x *TextIndex) addPrefixScores(scores map[uint32]float32, scope map[uint32]bool, term string) {
	if term == "" {
		return
	}
	i := sort.SearchStrings(x.vocab, term)
	for n := 0; i < len(x.vocab) && n < maxPrefixTerms; i++ {
		v := x.vocab[i]
		if !strings.HasPrefix(v, term) {
			break
		}
		if v == term {
			continue
		}
		x.addTermScore(scores, scope, v, prefixShare)
		n++
	}
}

// inverseDocFreq is the BM25 idf, floored above zero for terms in most
// documents.
func inverseDocFreq(total, df int) float64 {
	return math.Log(1 + (float64(total)-float64(df)+0.5)/(float64(df)+0.5))
}

// newFacets returns the four facet dimensions with non-nil maps, so JSON always
// carries the keys.
func newFacets() Facets {
	return Facets{
		"doc":     map[string]int{},
		"level":   map[string]int{},
		"status":  map[string]int{},
		"verdict": map[string]int{},
	}
}

// facets counts the four dimensions over the given records.
func (x *TextIndex) facets(docs []uint32) Facets {
	out := newFacets()
	for _, doc := range docs {
		rec := &x.records[doc]
		countFacet(out["doc"], rec.DocID)
		countFacet(out["level"], rec.Level)
		countFacet(out["status"], rec.Status)
		countFacet(out["verdict"], rec.Verdict)
	}
	return out
}

// countFacet bumps one facet value, ignoring values a record does not carry.
func countFacet(m map[string]int, value string) {
	if value == "" {
		return
	}
	m[value]++
}

// tokenize lowercases and splits s into identifier runs plus their alnum
// sub-tokens, so "SYS-001" also indexes "sys" and "001". The input is NFC
// normalized first, so a decomposed "cafe" + U+0301 is the same term as "café".
func tokenize(s string) []string {
	s = norm.NFC.String(s)
	out := make([]string, 0, 16)
	start := -1
	flush := func(end int) {
		if start < 0 {
			return
		}
		out = appendIdentifier(out, s[start:end])
		start = -1
	}
	for i, r := range s {
		if isIdentRune(r) {
			if start < 0 {
				start = i
			}
			continue
		}
		// A combining mark continues a run but never starts one, so a mark that
		// survived normalization extends the word instead of splitting it.
		if start >= 0 && unicode.Is(unicode.Mn, r) {
			continue
		}
		flush(i)
	}
	flush(len(s))
	return out
}

// isIdentRune reports the identifier characters: letters, digits, hyphen,
// underscore and slash. Everything else separates terms.
func isIdentRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '/'
}

// appendIdentifier emits one identifier run whole and then its alphanumeric
// sub-tokens, split on hyphen, underscore, slash and letter/digit transitions.
func appendIdentifier(out []string, run string) []string {
	low := strings.Map(unicode.ToLower, run)
	// The whole run and its single sub-token are often the same term; emit the
	// run's terms once so one occurrence counts once.
	var terms []string
	add := func(term string, ok bool) {
		if !ok {
			return
		}
		for _, t := range terms {
			if t == term {
				return
			}
		}
		terms = append(terms, term)
	}
	add(normalizeTerm(low))
	var sub strings.Builder
	flushSub := func() {
		if sub.Len() == 0 {
			return
		}
		add(normalizeTerm(sub.String()))
		sub.Reset()
	}
	var prevDigit, prevSet bool
	for _, r := range low {
		switch {
		case r == '-' || r == '_' || r == '/':
			flushSub()
			prevSet = false
		case unicode.IsDigit(r):
			if prevSet && !prevDigit {
				flushSub()
			}
			sub.WriteRune(r)
			prevDigit, prevSet = true, true
		default:
			if prevSet && prevDigit {
				flushSub()
			}
			sub.WriteRune(r)
			prevDigit, prevSet = false, true
		}
	}
	flushSub()
	return append(out, terms...)
}

// normalizeTerm applies the lightweight stemming: no single-character
// non-numeric terms, no trailing plural "s". A possessive needs no trim here:
// the apostrophe is not an identifier rune, so tokenize already splits it off.
func normalizeTerm(term string) (string, bool) {
	if utf8.RuneCountInString(term) >= 4 && strings.HasSuffix(term, "s") {
		term = term[:len(term)-1]
	}
	if utf8.RuneCountInString(term) < 2 && !allDigits(term) {
		return "", false
	}
	return term, true
}

// allDigits reports whether s is a non-empty run of ASCII digits.
func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// hasPrefixFold reports a case-insensitive prefix match.
func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

// makeSnippet returns plain text around the first query match, preferring the
// body and falling back to the rationale, the attribute text, then the body
// head.
func makeSnippet(rec *Record, terms []string, maxLen int) string {
	for _, field := range []string{rec.Body, rec.Rationale, rec.AttrsText} {
		if snippet, ok := matchWindow(field, terms, maxLen); ok {
			return snippet
		}
	}
	return clipRunes(rec.Body, snippetFallbackLen)
}

// matchWindow cuts a snippet around the earliest occurrence of any term.
func matchWindow(text string, terms []string, maxLen int) (string, bool) {
	if text == "" {
		return "", false
	}
	offset, ok := matchRuneOffset(text, terms)
	if !ok {
		return "", false
	}
	runes := []rune(text)
	if len(runes) <= maxLen {
		return strings.TrimSpace(text), true
	}
	start := offset - maxLen/snippetLeadShare
	if start < 0 {
		start = 0
	}
	prefix := ""
	if start > 0 {
		prefix = "…"
	}
	return prefix + clipRunes(string(runes[start:]), maxLen-len([]rune(prefix))), true
}

// matchRuneOffset returns the rune offset of the earliest case-insensitive term
// occurrence in text, or false. The byte index comes from the lowered copy, so it
// is converted to a rune offset before the caller slices the original: the window
// never lands mid-character. strings.ToLower maps runes one to one, so the two
// rune counts agree.
func matchRuneOffset(text string, terms []string) (int, bool) {
	lower := strings.ToLower(text)
	best := -1
	for _, term := range terms {
		if term == "" {
			continue
		}
		if i := strings.Index(lower, term); i >= 0 && (best < 0 || i < best) {
			best = i
		}
	}
	if best < 0 {
		return 0, false
	}
	return utf8.RuneCountInString(lower[:best]), true
}

// clipRunes returns at most max characters of s, ending with an ellipsis when it
// had to cut.
func clipRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return string(runes[:max-1]) + "…"
}
