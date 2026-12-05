package search

import "encoding/json"

// Query is one search request: free text plus optional AND-combined filters.
// Limit is clamped by the index (default 20, max 50).
type Query struct {
	Q       string
	Doc     string
	Level   string
	Status  string
	Verdict string
	Attrs   []string
	Limit   int
}

// Hit is one result row, spelled as the client reads it. Snippet is plain text;
// the client escapes and highlights it, so no HTML ever leaves Go.
type Hit struct {
	ID        string `json:"id"`
	DocID     string `json:"docId"`
	DocTitle  string `json:"docTitle"`
	Level     string `json:"level"`
	Status    string `json:"status"`
	Verdict   string `json:"verdict"`
	Title     string `json:"title"`
	Snippet   string `json:"snippet"`
	Href      string `json:"href"`
	MatchKind string `json:"matchKind"`
}

// Semantic reports the state of the optional semantic engine. CS1 only ever
// reports the disabled state.
type Semantic struct {
	Enabled bool   `json:"enabled"`
	Status  string `json:"status"`
	Model   string `json:"model,omitempty"`
	Indexed int    `json:"indexed,omitempty"`
}

// Facets holds the counts per facet dimension: doc, level, status, verdict.
type Facets map[string]map[string]int

// Response is the /api/search envelope.
type Response struct {
	Query    string   `json:"query"`
	Total    int      `json:"total"`
	Hits     []Hit    `json:"hits"`
	Facets   Facets   `json:"facets"`
	Semantic Semantic `json:"semantic"`
}

// CompactRecord is the export-index form: metadata and tags only, with no body,
// rationale or attribute text.
type CompactRecord struct {
	ID       string   `json:"id"`
	Title    string   `json:"t"`
	DocID    string   `json:"d"`
	DocTitle string   `json:"dt"`
	Level    string   `json:"l,omitempty"`
	Status   string   `json:"s,omitempty"`
	Verdict  string   `json:"v,omitempty"`
	AttrTags []string `json:"a,omitempty"`
	Href     string   `json:"h"`
}

// compactScriptPrefix assigns the index to the window global the client reads.
const compactScriptPrefix = "window.__REQMD_SEARCH_INDEX__="

// CompactScript renders "window.__REQMD_SEARCH_INDEX__=<json>;\n", sorted and
// byte-deterministic (json.Marshal escapes <,>,& so </script> cannot break out).
func CompactScript(recs []Record) ([]byte, error) {
	sorted := make([]Record, len(recs))
	copy(sorted, recs)
	SortRecords(sorted)
	compact := make([]CompactRecord, len(sorted))
	for i := range sorted {
		r := &sorted[i]
		compact[i] = CompactRecord{
			ID:       r.ID,
			Title:    r.Title,
			DocID:    r.DocID,
			DocTitle: r.DocTitle,
			Level:    r.Level,
			Status:   r.Status,
			Verdict:  r.Verdict,
			AttrTags: r.AttrTags,
			Href:     r.Href,
		}
	}
	payload, err := json.Marshal(compact)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(compactScriptPrefix)+len(payload)+2)
	out = append(out, compactScriptPrefix...)
	out = append(out, payload...)
	out = append(out, ';', '\n')
	return out, nil
}
