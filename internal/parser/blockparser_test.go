package parser

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

// nodeStream renders the fields a body-less parse must preserve, one line per
// node, indented by depth so nesting is compared too. Body and Rationale are
// excluded on purpose: DropBodies discards them by definition.
func nodeStream(nodes []*model.Node, depth int) string {
	var b strings.Builder
	for _, n := range nodes {
		attrs, err := json.Marshal(n.Attrs)
		if err != nil {
			attrs = []byte(fmt.Sprintf("unmarshalable: %v", err))
		}
		fmt.Fprintf(&b, "%*s%d|L%d|line=%d|id=%q|title=%q|parent=%q|src=%q|sup=%v|attrs=%s\n",
			depth*2, "", n.Kind, n.Level, n.Line, n.ID, n.Title, n.ParentID, n.Source, n.Suppressions, attrs)
		b.WriteString(nodeStream(n.Children, depth+1))
	}
	return b.String()
}

// dropProseBlocks removes the headingless level-0 nodes. They exist only to hold
// prose that precedes the first heading — a block DropBodies discards by
// definition, so it is the one difference the two modes are allowed to have.
func dropProseBlocks(nodes []*model.Node) []*model.Node {
	kept := make([]*model.Node, 0, len(nodes))
	for _, n := range nodes {
		if n.Level > 0 {
			kept = append(kept, n)
		}
	}
	return kept
}

// compareParseModes asserts that a body-less parse produces the node stream, the
// document title and the frontmatter a full parse produces for the same input.
func compareParseModes(t *testing.T, name string, src []byte) {
	t.Helper()
	fullNodes, fullTitle, fullMeta, fullErr := ParseSrc(src, name, ParseOptions{})
	leanNodes, leanTitle, leanMeta, leanErr := ParseSrc(src, name, ParseOptions{DropBodies: true})

	if (fullErr == nil) != (leanErr == nil) {
		t.Fatalf("%s: full parse error = %v, body-less parse error = %v", name, fullErr, leanErr)
	}
	if fullErr != nil {
		if fullErr.Error() != leanErr.Error() {
			t.Errorf("%s: full parse error = %v, body-less parse error = %v", name, fullErr, leanErr)
		}
		return
	}
	if got, want := nodeStream(leanNodes, 0), nodeStream(dropProseBlocks(fullNodes), 0); got != want {
		t.Fatalf("%s: body-less tree differs from full tree\n--- body-less ---\n%s\n--- full ---\n%s", name, got, want)
	}
	if leanTitle != fullTitle {
		t.Errorf("%s: document title = %q, want %q", name, leanTitle, fullTitle)
	}
	if !reflect.DeepEqual(leanMeta, fullMeta) {
		t.Errorf("%s: frontmatter = %v, want %v", name, leanMeta, fullMeta)
	}
}

// TestListingParseMatchesFullParser pins the `ls`/`stats` parse mode: prose is
// dropped but the level-0 node holding it is kept, so the node stream is the
// full parse's, byte for byte, and only Body/Rationale are gone. Each fixture
// is a shape that decides what those commands print — a prose preamble, a
// document with no requirements at all, a prose-only leaf section, an attribute
// value spanning lines — or one the scanner hands to the block parser.
func TestListingParseMatchesFullParser(t *testing.T) {
	attr := "\n\n```reqmd\nstatus: approved\n```\n\n"
	fixtures := map[string]string{
		"headingless root":      "Preamble prose.\n\n# Title\n\nIntro after the title.\n\n## REQ-001: A" + attr,
		"prose only document":   "Only prose, no headings at all.\n\n- a list item\n\n> a quote\n",
		"sections only":         "# Title\n\n## Chapter\n\n### Sub\n",
		"multi-line attribute":  "## REQ-001: A\n\n```reqmd\ndescription: |\n  first line\n  second line\n```\n\nprose\n",
		"no root node":          "# Title\n\n## Chapter\n\nProse below a title.\n\n## REQ-001: A" + attr,
		"fallback marked up h":  "## REQ-001: **bold** heading" + attr,
		"fallback empty item":   "## REQ-001: A" + attr + "-\n\nmore prose\n",
		"fallback block scalar": "---\ndescription: >\n  folded\n---\n\nprose\n\n## REQ-001: A" + attr,
		"generated marker":      "<!-- reqmd: generated -->\n\n## REQ-001: A" + attr,
	}
	for name, src := range fixtures {
		t.Run(name, func(t *testing.T) {
			compareListingParse(t, name, []byte(src))
		})
	}

	files := 0
	for _, root := range []string{"../../spec", "../../quickstart"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".md") {
				return nil
			}
			src, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			files++
			compareListingParse(t, path, src)
			return nil
		})
		if err != nil {
			t.Fatalf("walking %s: %v", root, err)
		}
	}
	if files < 50 {
		t.Fatalf("compared only %d files; the spec trees are the point of this test", files)
	}
}

// compareListingParse asserts that ParseOptions{DropBodies, EmitHeadinglessRoot}
// produces the tree a full parse produces, minus every body and rationale.
func compareListingParse(t *testing.T, name string, src []byte) {
	t.Helper()
	fullNodes, fullTitle, fullMeta, fullErr := ParseSrc(src, name, ParseOptions{})
	listNodes, listTitle, listMeta, listErr := ParseSrc(src, name, ParseOptions{DropBodies: true, EmitHeadinglessRoot: true})

	if (fullErr == nil) != (listErr == nil) {
		t.Fatalf("%s: full parse error = %v, listing parse error = %v", name, fullErr, listErr)
	}
	if fullErr != nil {
		if fullErr.Error() != listErr.Error() {
			t.Errorf("%s: full parse error = %v, listing parse error = %v", name, fullErr, listErr)
		}
		return
	}
	if got, want := nodeStream(listNodes, 0), nodeStream(fullNodes, 0); got != want {
		t.Fatalf("%s: listing parse tree differs from the full parse\n--- listing ---\n%s\n--- full ---\n%s", name, got, want)
	}
	if listTitle != fullTitle {
		t.Errorf("%s: document title = %q, want %q", name, listTitle, fullTitle)
	}
	if !reflect.DeepEqual(listMeta, fullMeta) {
		t.Errorf("%s: frontmatter = %v, want %v", name, listMeta, fullMeta)
	}
	assertNoProse(t, name, listNodes)
}

// assertNoProse proves the listing parse really released the prose.
func assertNoProse(t *testing.T, name string, nodes []*model.Node) {
	t.Helper()
	for _, n := range nodes {
		if n.Body != "" || n.Rationale != "" {
			t.Errorf("%s: node %q kept prose (body=%q rationale=%q)", name, n.Title, n.Body, n.Rationale)
		}
		assertNoProse(t, name, n.Children)
	}
}

// TestBlockParserMatchesFullParser is the invariant behind the block-only fast
// path, checked against the real spec trees: skipping inline parsing may not
// change a single field of the extracted node stream.
func TestBlockParserMatchesFullParser(t *testing.T) {
	files := 0
	for _, root := range []string{"../../spec", "../../quickstart"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".md") {
				return nil
			}
			src, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			files++
			compareParseModes(t, path, src)
			return nil
		})
		if err != nil {
			t.Fatalf("walking %s: %v", root, err)
		}
	}
	if files < 50 {
		t.Fatalf("compared only %d files; the spec trees are the point of this test", files)
	}
}

// TestBlockParserAdversarialFixtures feeds the inputs where block-only and full
// parsing could drift: inline markup in headings, heading and fence delimiters,
// code that looks like a heading, container blocks and line endings.
func TestBlockParserAdversarialFixtures(t *testing.T) {
	attr := "\n\n```reqmd\nstatus: approved\n```\n\n"
	fixtures := map[string]string{
		"bold heading":         "## REQ-001: Follow the **bold** path" + attr,
		"emphasis heading":     "## REQ-001: The _only_ way" + attr,
		"both emphases":        "## REQ-001: **bold** and _em_" + attr,
		"code span heading":    "## REQ-001: Run `reqmd check`" + attr,
		"entity heading":       "## REQ-001: A &amp; B" + attr,
		"raw html heading":     "## REQ-001: A <em>tag</em> here" + attr,
		"html block start":     "## REQ-001: <div>starts as html" + attr,
		"link heading":         "## REQ-001: See [the spec](SPEC.md)" + attr,
		"escaped heading":      "## REQ-001: 5 \\* 3" + attr,
		"closing hashes":       "## REQ-001: Closing hashes ###" + attr,
		"hash-only heading":    "## ###" + attr,
		"empty heading":        "## " + attr,
		"setext heading":       "REQ-001: Setext title\n===================" + attr,
		"setext level two":     "REQ-001: Setext title\n-------------------" + attr,
		"setext trailing hash": "REQ-001: Q&A #\n---" + attr,
		"setext hash markup":   "REQ-001: a **b** #\n---" + attr,
		"link ref before attr": "## REQ-001: Link ref\n\n[ref]: /url\n\n" + attr,
		"link ref and text":    "## REQ-001: Link ref with text\n\n[ref]: /url\nprose\n\n" + attr,
		"link ref after attr":  "## REQ-001: Link ref after\n\n```reqmd\nstatus: approved\n```\n\n[ref]: /url\n",
		"setext wrapped lines": "REQ-001: A setext heading that\nwraps onto two lines\n===" + attr,
		"markup in last line":  "REQ-001: Setext heading\nwith **bold** tail\n===" + attr,
		// A marked-up continuation line that starts its own block must stay the
		// heading's text: re-emitting the lines into a fragment let a list marker
		// claim it, so the two parse modes read different titles.
		"markup in a list-like line":    "*emph* intro\n\t- REQ-9: nasty\n---" + attr,
		"markup in a heading-like line": "REQ-001: *emph* intro\n# not a heading\n---" + attr,
		"tilde fence":                   "## REQ-001: Tildes" + attr + "~~~go\n## not a heading\n~~~\n",
		"long fence":                    "## REQ-001: Four backticks" + attr + "````md\n## still not a heading\n```\n````\n",
		"indented code":                 "## REQ-001: Indented" + attr + "    ## fake heading\n    prose\n",
		"blockquote heading":            "## REQ-001: Quote follows" + attr + "> ## quoted heading\n> prose\n",
		"generated marker":              "<!-- reqmd: generated -->\n\n## REQ-001: Generated" + attr,
		"yaml reqmd fence":              "## REQ-001: Alt fence\n\n```yaml reqmd\nstatus: approved\ntrace: [STK-001]\n```\n",
		"no trailing newline":           "## REQ-001: No newline at EOF\n\n```reqmd\nstatus: approved\n```",
		"crlf file":                     "# CRLF Title\r\n\r\n## REQ-001: Windows line endings\r\n\r\n```reqmd\r\nstatus: approved\r\n```\r\n\r\nProse.\r\n",
		"crlf list":                     "## REQ-001: List\r\n\r\n```reqmd\r\nstatus: approved\r\n```\r\n\r\n- first\r\n- second\r\n",
		"crlf fence":                    "## REQ-001: Fence\r\n\r\n```reqmd\r\nstatus: approved\r\n```\r\n\r\n```go\r\nfmt.Println(1)\r\n```\r\n",
		"crlf blockquote":               "## REQ-001: Quote\r\n\r\n```reqmd\r\nstatus: approved\r\n```\r\n\r\n> quoted\r\n",
		"crlf table":                    "## REQ-001: Table\r\n\r\n```reqmd\r\nstatus: approved\r\n```\r\n\r\n| a | b |\r\n| - | - |\r\n| 1 | 2 |\r\n",
		"plain prose":                   "Intro prose before any heading.\n\n## REQ-001: After prose" + attr,
		"unclosed frontmatter":          "---\ntitle: never closed\n\n## REQ-001: Swallowed" + attr,
		"frontmatter":                   "---\ntitle: Frontmatter title\nowner: spec\n---\n\n# Doc Title\n\n## REQ-001: Has frontmatter" + attr,
		"h1 requirement":                "# REQ-001: h1 cannot be a requirement" + attr,
		"second h1":                     "# First\n\n# Second\n",
		"suppressions":                  "## REQ-001: Suppressed\n\n```reqmd\nstatus: approved\nreqmd-suppress: [version-pin, untraced]\n```\n",
	}
	for name, src := range fixtures {
		t.Run(name, func(t *testing.T) {
			compareParseModes(t, name, []byte(src))
		})
	}
}

// TestBodiesCarryNoCarriageReturns: a CRLF source must not leak \r into the body.
// The body is Markdown that is rendered again, and a stray \r inside a list,
// fence, blockquote or table cell ended up in exported CSV and HTML text.
func TestBodiesCarryNoCarriageReturns(t *testing.T) {
	for _, c := range []struct{ name, src string }{
		{"list", "## REQ-001: List\r\n\r\n```reqmd\r\nstatus: approved\r\n```\r\n\r\n- first\r\n- second\r\n"},
		{"fence", "## REQ-001: Fence\r\n\r\n```reqmd\r\nstatus: approved\r\n```\r\n\r\n```go\r\nfmt.Println(1)\r\n```\r\n"},
		{"blockquote", "## REQ-001: Quote\r\n\r\n```reqmd\r\nstatus: approved\r\n```\r\n\r\n> quoted\r\n"},
		{"table", "## REQ-001: Table\r\n\r\n```reqmd\r\nstatus: approved\r\n```\r\n\r\n| a | b |\r\n| - | - |\r\n| 1 | 2 |\r\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			nodes, _, _, err := ParseSrc([]byte(c.src), "crlf.md", ParseOptions{})
			if err != nil {
				t.Fatalf("ParseSrc: %v", err)
			}
			for _, n := range nodes {
				if strings.Contains(n.Body, "\r") {
					t.Errorf("body of %s carries a carriage return: %q", n.ID, n.Body)
				}
			}
		})
	}
}

// TestBlockParserMarksUpHeadingsExactly pins the titles the fast path must
// reproduce for marked-up headings — the fallback inline parse, not the raw
// source.
func TestBlockParserMarksUpHeadingsExactly(t *testing.T) {
	cases := []struct{ heading, want string }{
		{"## REQ-001: **bold** text", "REQ-001: bold text"},
		{"## REQ-001: _em_ text", "REQ-001: em text"},
		// A code span contributes its content, as inline parsing normalizes it.
		{"## REQ-001: `code` text", "REQ-001: code text"},
		// Entities are decoded by the text decoder during inline parsing.
		{"## REQ-001: a &amp; b", "REQ-001: a & b"},
		{"## REQ-001: <em>tag</em>", "REQ-001: tag"},
		{"## REQ-001: see [docs](x.md)", "REQ-001: see docs"},
		{"## REQ-001: 5 \\* 3", "REQ-001: 5 * 3"},
		{"## REQ-001: Closing ###", "REQ-001: Closing"},
		// A Setext heading keeps a trailing ` #` as text; only ATX strips it, so the
		// marked-up fallback must wrap a Setext heading as an underline.
		{"REQ-001: Q&A #\n---", "REQ-001: Q&A #"},
		{"REQ-001: a **b** #\n---", "REQ-001: a b #"},
	}
	for _, c := range cases {
		nodes, _, _, err := ParseSrc([]byte(c.heading+"\n"), "h.md", ParseOptions{DropBodies: true})
		if err != nil {
			t.Fatalf("%q: %v", c.heading, err)
		}
		if len(nodes) != 1 {
			t.Fatalf("%q: nodes = %d, want 1", c.heading, len(nodes))
		}
		if nodes[0].Title != c.want {
			t.Errorf("%q: title = %q, want %q", c.heading, nodes[0].Title, c.want)
		}
	}
}

// TestDropBodiesParseUsesScanner pins the body-less parse mode to the byte
// scanner: a construct Scan declines must show up as a fallback, so the scan
// really runs (the block parser alone would never touch the counter).
func TestDropBodiesParseUsesScanner(t *testing.T) {
	before := ScanFallbacks.Load()
	if _, _, _, err := ParseSrc([]byte("## REQ-001: **bold** heading\n"), "w.md", ParseOptions{DropBodies: true}); err != nil {
		t.Fatalf("fallback parse: %v", err)
	}
	if got := ScanFallbacks.Load(); got != before+1 {
		t.Fatalf("ScanFallbacks = %d, want %d: the body-less parse skipped the scanner", got, before+1)
	}
}
