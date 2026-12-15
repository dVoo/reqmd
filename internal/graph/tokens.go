package graph

import (
	"fmt"
	"sort"
	"strings"
)

// TokenKind classifies what a declared document token selector matched.
type TokenKind uint8

const (
	// TokenNone is the zero kind: the token resolved to nothing.
	TokenNone TokenKind = iota
	// TokenDocumentID is an exact document-id selector.
	TokenDocumentID
	// TokenType is a document-type selector matching every document of that type.
	TokenType
)

// String returns the token kind spelling used in messages and suggestions.
func (k TokenKind) String() string {
	switch k {
	case TokenDocumentID:
		return "document-id"
	case TokenType:
		return "type"
	default:
		return "none"
	}
}

// resolveDocToken resolves one document-id or type token to the documents it
// names. A declared document-id wins over a type of the same name (the graph
// reports that collision as doc-token-collision, but the resolver stays
// deterministic on a broken tree).
func (g *Graph) resolveDocToken(token string) ([]uint32, TokenKind, bool) {
	if idx, ok := g.docByID[token]; ok {
		return []uint32{idx}, TokenDocumentID, true
	}
	if docs, ok := g.docByType[token]; ok && len(docs) > 0 {
		return docs, TokenType, true
	}
	return nil, TokenNone, false
}

// resolveCoverageSource resolves a coverage-expectation token (a document-id or
// a type name) to the set of documents that satisfy it. Returns nil when
// nothing matches.
func (g *Graph) resolveCoverageSource(from string) []uint32 {
	docs, _, _ := g.resolveDocToken(from)
	return docs
}

// suggestDocToken returns the closest declared document-id or type key for an
// unresolved token. An exact case-insensitive match always wins; otherwise the
// lowest Damerau-Levenshtein distance within maxEditDistance wins. Candidate
// keys are scanned document-id keys first, then type keys, each sorted, so a
// tie breaks deterministically.
func (g *Graph) suggestDocToken(token string) (string, TokenKind, bool) {
	ids := make([]string, 0, len(g.docByID))
	for k := range g.docByID {
		ids = append(ids, k)
	}
	sort.Strings(ids)
	types := make([]string, 0, len(g.docByType))
	for k := range g.docByType {
		types = append(types, k)
	}
	sort.Strings(types)

	// A case-insensitive exact match always wins: the token is almost always a
	// casing mistake, and distance 0 must outrank every fuzzy candidate.
	for _, k := range ids {
		if strings.EqualFold(token, k) {
			return k, TokenDocumentID, true
		}
	}
	for _, k := range types {
		if strings.EqualFold(token, k) {
			return k, TokenType, true
		}
	}

	limit := 2
	if len([]rune(token)) >= 10 {
		limit = 3
	}
	best := limit + 1
	bestKey := ""
	bestKind := TokenNone
	scan := func(keys []string, kind TokenKind) {
		for _, k := range keys {
			d := damerauLevenshtein(token, k)
			if d < best {
				best, bestKey, bestKind = d, k, kind
			}
		}
	}
	scan(ids, TokenDocumentID)
	scan(types, TokenType)
	if best > limit {
		return "", TokenNone, false
	}
	return bestKey, bestKind, true
}

// suggestDocTokenHint formats the fuzzy hint suffix an unresolved token gets,
// including the leading space so callers can append it directly to a message.
// It returns "" when no declared document-id or type is close enough.
func (g *Graph) suggestDocTokenHint(token string) string {
	candidate, kind, ok := g.suggestDocToken(token)
	if !ok {
		return ""
	}
	return fmt.Sprintf(" (did you mean %s %q?)", kind, candidate)
}

// damerauLevenshtein returns the unrestricted Damerau-Levenshtein edit
// distance between a and b, counted in runes: insert, delete, substitute, or
// transpose two adjacent runes each cost 1.
func damerauLevenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	maxDist := la + lb
	d := make([][]int, la+2)
	for i := range d {
		d[i] = make([]int, lb+2)
	}
	d[0][0] = maxDist
	for i := 0; i <= la; i++ {
		d[i+1][1] = i
		d[i+1][0] = maxDist
	}
	for j := 0; j <= lb; j++ {
		d[1][j+1] = j
		d[0][j+1] = maxDist
	}
	lastRow := make(map[rune]int, la)
	for i := 1; i <= la; i++ {
		lastMatchCol := 0
		for j := 1; j <= lb; j++ {
			i1 := lastRow[rb[j-1]]
			j1 := lastMatchCol
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
				lastMatchCol = j
			}
			d[i+1][j+1] = min(
				d[i][j]+cost,
				d[i+1][j]+1,
				d[i][j+1]+1,
				d[i1][j1]+(i-i1-1)+1+(j-j1-1),
			)
		}
		lastRow[ra[i-1]] = i
	}
	return d[la+1][lb+1]
}
