package graph

import (
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

// tokenDocs builds documents that declare the given document-id and type, so a
// suggestion test needs no requirement nodes.
func tokenDocs(specs ...struct{ id, typ string }) []model.Document {
	docs := make([]model.Document, len(specs))
	for i, spec := range specs {
		docs[i] = model.Document{
			Path:   "/docs/" + spec.id,
			XReqmd: &model.XReqmd{DocumentID: spec.id, Type: spec.typ},
		}
	}
	return docs
}

func newTokenGraph(t *testing.T, docs []model.Document) *Graph {
	t.Helper()
	g, err := New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return g
}

// TestDamerauLevenshtein pins the edit distance, including the unrestricted
// transposition case ("ca" → "abc" is two edits, not three).
func TestDamerauLevenshtein(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"", "abc", 3},
		{"abc", "", 3},
		{"system-requirement", "system-requirements", 1},
		{"sys-mian", "sys-main", 1},
		{"ca", "abc", 2},
		{"same", "same", 0},
		{"héllo", "hello", 1},
	}
	for _, tc := range cases {
		if got := damerauLevenshtein(tc.a, tc.b); got != tc.want {
			t.Errorf("damerauLevenshtein(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

// TestResolveDocToken pins the two selectors: the exact document-id wins, and a
// type token resolves to every document declaring that type.
func TestResolveDocToken(t *testing.T) {
	g := newTokenGraph(t, tokenDocs(
		struct{ id, typ string }{"sys-main", "system-requirements"},
		struct{ id, typ string }{"sys-other", "system-requirements"},
	))

	docs, kind, ok := g.resolveDocToken("sys-main")
	if !ok || kind != TokenDocumentID || len(docs) != 1 || docs[0] != 0 {
		t.Errorf("resolveDocToken(sys-main) = %v, %v, %v; want [0], document-id, true", docs, kind, ok)
	}
	docs, kind, ok = g.resolveDocToken("system-requirements")
	if !ok || kind != TokenType || len(docs) != 2 {
		t.Errorf("resolveDocToken(system-requirements) = %v, %v, %v; want two docs, type, true", docs, kind, ok)
	}
	if docs, kind, ok := g.resolveDocToken("nope"); ok || kind != TokenNone || docs != nil {
		t.Errorf("resolveDocToken(nope) = %v, %v, %v; want nil, none, false", docs, kind, ok)
	}

	if got := g.resolveCoverageSource("system-requirements"); len(got) != 2 {
		t.Errorf("resolveCoverageSource(system-requirements) = %v, want two docs", got)
	}
}

// TestSuggestDocToken pins the fuzzy hint rules: case-insensitive exact wins,
// close ids/types get a hint, unrelated tokens do not, and a longer token may
// differ by three runes.
func TestSuggestDocToken(t *testing.T) {
	g := newTokenGraph(t, tokenDocs(
		struct{ id, typ string }{"sys-main", "system-requirements"},
		struct{ id, typ string }{"app", "app-requirements"},
	))
	cases := []struct {
		token     string
		want      string
		wantKind  TokenKind
		wantHint  string
		wantFound bool
	}{
		{
			token: "system-requirement", want: "system-requirements", wantKind: TokenType,
			wantHint: ` (did you mean type "system-requirements"?)`, wantFound: true,
		},
		{
			token: "sys-mian", want: "sys-main", wantKind: TokenDocumentID,
			wantHint: ` (did you mean document-id "sys-main"?)`, wantFound: true,
		},
		{
			token: "zzzzzzzzz", wantFound: false,
		},
		{
			token: "SYS-MAIN", want: "sys-main", wantKind: TokenDocumentID,
			wantHint: ` (did you mean document-id "sys-main"?)`, wantFound: true,
		},
		{
			token: "System-Requirements", want: "system-requirements", wantKind: TokenType,
			wantHint: ` (did you mean type "system-requirements"?)`, wantFound: true,
		},
	}
	for _, tc := range cases {
		got, kind, ok := g.suggestDocToken(tc.token)
		if ok != tc.wantFound || got != tc.want || (ok && kind != tc.wantKind) {
			t.Errorf("suggestDocToken(%q) = %q, %v, %v; want %q, %v, %v", tc.token, got, kind, ok, tc.want, tc.wantKind, tc.wantFound)
		}
		if hint := g.suggestDocTokenHint(tc.token); hint != tc.wantHint {
			t.Errorf("suggestDocTokenHint(%q) = %q, want %q", tc.token, hint, tc.wantHint)
		}
	}
}

// TestSuggestDocTokenThresholdAndTieBreak pins the distance budget (2, or 3 for
// a token of at least ten runes) and the deterministic document-id-before-type,
// then sorted-key tie-break.
func TestSuggestDocTokenThresholdAndTieBreak(t *testing.T) {
	long := newTokenGraph(t, tokenDocs(struct{ id, typ string }{"abcdefghij", "type-a"}))
	if got, _, ok := long.suggestDocToken("abcdefgxyz"); !ok || got != "abcdefghij" {
		t.Errorf("ten-rune token at distance 3 = %q, %v; want abcdefghij, true", got, ok)
	}

	short := newTokenGraph(t, tokenDocs(struct{ id, typ string }{"abcdefghi", "type-a"}))
	if got, _, ok := short.suggestDocToken("abcdefxyz"); ok {
		t.Errorf("nine-rune token at distance 3 = %q, %v; want no suggestion", got, ok)
	}

	tie := newTokenGraph(t, tokenDocs(
		struct{ id, typ string }{"aa-b", "type-one"},
		struct{ id, typ string }{"aa-c", "type-two"},
	))
	if got, kind, ok := tie.suggestDocToken("aa-x"); !ok || got != "aa-b" || kind != TokenDocumentID {
		t.Errorf("tie-break = %q, %v, %v; want aa-b, document-id, true (sorted ids first)", got, kind, ok)
	}
}

// TestUnknownTokenMessages pins the exact wording of both unresolved-token
// warnings, with and without a fuzzy hint.
func TestUnknownTokenMessages(t *testing.T) {
	docs := []model.Document{
		{
			Path:   "/docs/sys",
			XReqmd: &model.XReqmd{DocumentID: "sys-main", Type: "system-requirements"},
			Nodes:  []*model.Node{{Kind: model.KindRequirement, ID: "SYS-001", Source: "/docs/sys/sys.md", Attrs: map[string]any{}}},
		},
		{
			Path:   "/docs/app",
			XReqmd: &model.XReqmd{DocumentID: "app", Type: "app-requirements", Upstream: []string{"system-requirement"}},
			Nodes: []*model.Node{{Kind: model.KindRequirement, ID: "APP-001", Source: "/docs/app/app.md", Attrs: map[string]any{
				"requires-trace-from": []any{"sys-mian"},
			}}},
		},
	}
	g, err := New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var upstream, coverage []CheckResult
	for _, r := range g.CheckResults() {
		switch r.Code {
		case CodeUnknownUpstream:
			upstream = append(upstream, r)
		case CodeUnknownCoverageSource:
			coverage = append(coverage, r)
		}
	}
	wantUpstream := `unknown upstream token "system-requirement" (did you mean type "system-requirements"?)`
	if len(upstream) != 1 || upstream[0].Level != LevelWarning || upstream[0].Message != wantUpstream {
		t.Errorf("unknown upstream findings = %+v, want one WARNING %q", upstream, wantUpstream)
	}
	wantCoverage := `unknown coverage source "sys-mian" (did you mean document-id "sys-main"?)`
	if len(coverage) != 1 || coverage[0].Level != LevelWarning || coverage[0].Message != wantCoverage {
		t.Errorf("unknown coverage findings = %+v, want one WARNING %q", coverage, wantCoverage)
	}

	// An unrelated token keeps the message hint-free.
	docs[1].XReqmd.Upstream = []string{"zzzzzzzzz"}
	g, err = New(docs, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	found := false
	for _, r := range g.CheckResults() {
		if r.Code == CodeUnknownUpstream {
			found = true
			if want := `unknown upstream token "zzzzzzzzz"`; r.Message != want {
				t.Errorf("unrelated unknown upstream message = %q, want %q", r.Message, want)
			}
		}
	}
	if !found {
		t.Error("missing unknown-upstream finding for an unrelated token")
	}
}
