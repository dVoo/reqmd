package parser

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

// scanTree runs Scan and turns a fallback into a skip reason, so a differential
// case can only fail on a *wrong* answer, never on a missing one.
func scanTree(t *testing.T, name string, src []byte, opts ScanOptions) ([]*model.Node, string, map[string]any, error, bool) {
	t.Helper()
	before := ScanFallbacks.Load()
	res, ok := Scan(src, opts)
	if !ok {
		if ScanFallbacks.Load() != before+1 {
			t.Errorf("%s: ok=false but ScanFallbacks did not advance", name)
		}
		return nil, "", nil, nil, false
	}
	// The scanner leaves Source to the caller, which knows the path.
	setNodeSource(res.Nodes, name)
	return res.Nodes, res.Title, res.Frontmatter, res.Err, true
}

func setNodeSource(nodes []*model.Node, source string) {
	for _, n := range nodes {
		n.Source = source
		setNodeSource(n.Children, source)
	}
}

// compareScan parses src both ways and asserts the scanner extracts exactly what
// the block parser extracts: same tree, ids, titles, parents, attributes,
// suppressions, frontmatter, title and error.
func compareScan(t *testing.T, name string, src []byte, opts ScanOptions) {
	t.Helper()
	got, gotTitle, gotMeta, gotErr, ok := scanTree(t, name, src, opts)
	if !ok {
		t.Logf("%s: scanner declined the file (fallback)", name)
		return
	}
	parseOpts := ParseOptions{DropBodies: !opts.EmitHeadinglessRoot, H1AsSection: opts.H1AsSection}
	want, wantTitle, wantMeta, wantErr := ParseSrc(src, name, parseOpts)

	if (gotErr == nil) != (wantErr == nil) {
		t.Fatalf("%s: scan error = %v, block-parser error = %v\n--- src ---\n%s", name, gotErr, wantErr, src)
	}
	if wantErr != nil {
		// The parser prefixes its messages with the file path; the scanner's
		// message is the same text without it (see ScanResult.Err).
		if !strings.HasSuffix(wantErr.Error(), gotErr.Error()) {
			t.Fatalf("%s: scan error = %q, block-parser error = %q", name, gotErr, wantErr)
		}
		return
	}
	if got, want := nodeStream(got, 0), nodeStream(want, 0); got != want {
		t.Fatalf("%s: scan tree differs\n--- scan ---\n%s\n--- block parser ---\n%s\n--- src ---\n%s", name, got, want, src)
	}
	if gotTitle != wantTitle {
		t.Fatalf("%s: title = %q, want %q", name, gotTitle, wantTitle)
	}
	if !reflect.DeepEqual(gotMeta, wantMeta) {
		t.Fatalf("%s: frontmatter = %v, want %v", name, gotMeta, wantMeta)
	}
}

// scanFixtures are the inputs where a byte scanner can drift from the block
// parser: fences and code that looks structural, containers, line endings,
// frontmatter, and the reqmd block itself.
func scanFixtures() map[string]string {
	attr := "\n\n```reqmd\nstatus: approved\n```\n\n"
	return map[string]string{
		"plain":                    "# Title\n\n## REQ-001: First" + attr + "Prose.\n\n### REQ-002: Nested" + attr,
		"nested backtick fence":    "## REQ-001: Fence" + attr + "````md\n```\n## REQ-999: code\n```\n````\n\n## REQ-002: After" + attr,
		"tilde fence":              "## REQ-001: Tilde" + attr + "~~~go\n## REQ-999: code\n~~~\n\n## REQ-002: After" + attr,
		"tilde reqmd block":        "## REQ-001: Tilde attrs\n\n~~~reqmd\nstatus: approved\n~~~\n",
		"long fence":               "## REQ-001: Four backticks" + attr + "````\n## REQ-999\n```\n````\n\n## REQ-002: After" + attr,
		"unclosed fence":           "## REQ-001: Unclosed" + attr + "```go\n## REQ-999\n",
		"indented code":            "## REQ-001: Indented" + attr + "    ## REQ-999: code\n    prose\n\n## REQ-002: After" + attr,
		"indented code in list":    "## REQ-001: List code" + attr + "- item\n\n      ## REQ-999: code\n      prose\n\n## REQ-002: After" + attr,
		"fence in list":            "## REQ-001: List fence" + attr + "- item\n\n  ```go\n## REQ-999\n  ```\n\n## REQ-002: After" + attr,
		"lazy blockquote":          "## REQ-001: Quote" + attr + "> quoted prose\n> ## REQ-999: quoted heading\n\n## REQ-002: After" + attr,
		"blockquote lazy line":     "para\n\n> quoted\nnot quoted\n\n## REQ-001: After" + attr,
		"setext vs break":          "## REQ-001: H2 setext\n------------------\n\n```reqmd\nstatus: approved\n```\n\nprose\n\n---\n\n## REQ-002: After" + attr,
		"setext h1":                "Document Title\n==============\n\n## REQ-001: First" + attr,
		"setext underlined attr":   "REQ-001: Setext requirement\n===========================\n\n```reqmd\nstatus: approved\n```\n",
		"setext multi-line":        "REQ-001: A setext heading that\nwraps onto two lines\n===\n\n```reqmd\nstatus: approved\n```\n",
		"headings in comment":      "<!--\n## REQ-999: commented\n-->\n\n## REQ-001: After" + attr,
		"generated marker":         "<!-- reqmd: generated -->\n\n## REQ-001: Generated" + attr,
		"relative link heading":    "## REQ-001: See [the spec](SPEC.md)" + attr,
		"escaped heading":          "## REQ-001: a\\_b and \\*c\\*" + attr,
		"bold heading":             "## REQ-001: Follow the **bold** path" + attr,
		"code span heading":        "## REQ-001: Run `reqmd check`" + attr,
		"entity heading":           "## REQ-001: A &amp; B" + attr,
		"closing hashes":           "## REQ-001: Closing hashes ###" + attr,
		"hash-only heading":        "## ###" + attr,
		"crlf":                     "# CRLF Title\r\n\r\n## REQ-001: Windows line endings\r\n\r\n```reqmd\r\nstatus: approved\r\n```\r\n\r\nProse.\r\n",
		"crlf fence body":          "## REQ-001: CRLF attrs\r\n\r\n```reqmd\r\nstatus: approved\r\ntrace: [STK-001]\r\n```\r\n",
		"malformed attr yaml":      "## REQ-001: Broken\n\n```reqmd\nstatus: approved\nbad line without colon\n```\n",
		"no trailing newline":      "## REQ-001: No newline at EOF\n\n```reqmd\nstatus: approved\n```",
		"frontmatter":              "---\ntitle: Frontmatter title\nowner: spec\n---\n\n# Doc Title\n\n## REQ-001: Has frontmatter" + attr,
		"frontmatter block scalar": "---\ndescription: >\n  folded text\n---\n\n## REQ-001: Falls back" + attr,
		"unclosed frontmatter":     "---\ntitle: never closed\n\n## REQ-001: Swallowed" + attr,
		"level-0 prose":            "Intro prose before any heading.\n\n## REQ-001: After prose" + attr,
		// A multi-line setext heading at the start of a file is one heading: the
		// paragraph that is still open on the second line must not open a
		// level-0 section that the underline then takes away again.
		"multi-line setext at start": "Intro prose line\nREQ-001: multi-line setext heading\n---" + attr,
		"bom":                        "\xef\xbb\xbf# BOM Doc\n\n## REQ-001: After the title" + attr,
		"bom before prose":           "\xef\xbb\xbfIntro prose\n\n## REQ-001: After the title" + attr,
		"level-0 after title":        "# Title\n\nProse between title and first heading.\n\n## REQ-001: First" + attr,
		"suppressions":               "## REQ-001: Suppressed\n\n```reqmd\nstatus: approved\nreqmd-suppress: [version-pin, untraced]\n```\n",
		"suppress scalar":            "## REQ-001: Scalar suppress\n\n```reqmd\nreqmd-suppress: version-pin\n```\n",
		"indented reqmd fence":       "## REQ-001: Indented attrs\n\n  ```reqmd\n  status: approved\n  ```\n",
		"attr fence after blank":     "## REQ-001: Blank lines\n\n\n\n```reqmd\nstatus: approved\n```\n",
		"section not requirement":    "## REQ-001: Section only\n\nprose\n\n```reqmd\nstatus: approved\n```\n",
		"link ref before attr":       "## REQ-001: Link ref\n\n[ref]: /url\n\n```reqmd\nstatus: approved\n```\n",
		"two h1":                     "# First\n\n# Second\n",
		"h1 requirement":             "# REQ-001: h1 cannot be a requirement\n\n```reqmd\nstatus: approved\n```\n",
		"list interrupts para":       "## REQ-001: List\n\nprose\n\n- item\n- item\n\n## REQ-002: After" + attr,
		"ordered list in para":       "## REQ-001: Ordered\n\nprose\n1. not a list (does not start at 1)\n2. still prose\n\n## REQ-002: After" + attr,
		"table":                      "## REQ-001: Table" + attr + "| a | b |\n|---|---|\n| 1 | 2 |\n\n## REQ-002: After" + attr,
		"html div block":             "## REQ-001: Div" + attr + "<div>\n## REQ-999: swallowed\n</div>\n\n## REQ-002: After" + attr,
		"thematic breaks":            "***\n\n___\n\n- - -\n\n## REQ-001: After" + attr,
		"fence not after heading":    "## REQ-001: Section\n\nprose\n\n```reqmd\nstatus: approved\n```\n",
		"unquote attr yaml":          "## REQ-001: Quoted\n\n```reqmd\nstatus: \"approved\"\ntrace: [STK-001]\n```\n",
		"suppress twice":             "## REQ-001: A\n\n```reqmd\nreqmd-suppress: [untraced]\n```\n\n## REQ-002: B\n\n```reqmd\nreqmd-suppress: [version-pin]\n```\n",
		// A long chain of nested list markers on one line: the scanner walks the
		// chain iteratively, and a thematic-break check that rescanned the line at
		// every level made it quadratic.
		"nested list markers": "## REQ-001: A" + attr + strings.Repeat("- ", 2000) + "item\n\n## REQ-002: After" + attr,
	}
}

// TestScanMatchesBlockParser is the differential gate: every field a body-less
// parse keeps must come out identical, and every construct the scanner cannot
// reproduce must come back as a fallback instead of a guess.
func TestScanMatchesBlockParser(t *testing.T) {
	for name, src := range scanFixtures() {
		t.Run(name, func(t *testing.T) {
			compareScan(t, name, []byte(src), ScanOptions{})
		})
	}
}

// TestScanHeadinglessRootSkipsUnicodeSpaceParagraph pins the level-0 node rule
// for a file whose only prose is Unicode whitespace: the block parser trims the
// paragraph away, so no headingless node may appear. A line holding only a form
// feed is not blank to an ASCII blank-line test, which is how the node appeared.
func TestScanHeadinglessRootSkipsUnicodeSpaceParagraph(t *testing.T) {
	for _, src := range []string{
		"\f",
		"\v",
		"\u00a0",
		"\f\f\n",
		"\f\n\n## REQ-001: A\n",
		"\f\n\nx\n\n## REQ-001: A\n",
	} {
		compareScan(t, "space.md", []byte(src), ScanOptions{EmitHeadinglessRoot: true})
	}
}

// TestScanMatchesFullParserWithHeadinglessRoot covers the `ls`/`stats` mode
// against the full parser: the level-0 headingless node must appear exactly where
// the full parse creates it, and Body/Rationale are the only fields allowed to
// differ (a body-less scan never retains prose).
func TestScanMatchesFullParserWithHeadinglessRoot(t *testing.T) {
	// The extra level-0 node must not make the scanner decline anything the
	// default mode claims; without this guard a regression that declines every
	// file would leave every comparison below vacuous.
	claimed := 0
	for name, src := range scanFixtures() {
		t.Run(name, func(t *testing.T) {
			_, claimedByDefault := Scan([]byte(src), ScanOptions{})
			before := ScanFallbacks.Load()
			compareScan(t, name, []byte(src), ScanOptions{EmitHeadinglessRoot: true})
			if ScanFallbacks.Load() == before {
				claimed++
				return
			}
			if claimedByDefault {
				t.Errorf("%s: emitted-headingless-root mode declined a file the default mode claims", name)
			}
		})
	}
	if claimed == 0 {
		t.Fatal("the scanner declined every fixture; the headingless-root comparisons are vacuous")
	}
}

// TestScanMatchesBlockParserWithH1Section covers the multi-file document mode,
// where a later file's h1 is a level-1 section instead of the title: the
// scanner must produce the same section node, title and error as the block
// parser.
func TestScanMatchesBlockParserWithH1Section(t *testing.T) {
	claimed := 0
	for name, src := range scanFixtures() {
		t.Run(name, func(t *testing.T) {
			before := ScanFallbacks.Load()
			compareScan(t, name, []byte(src), ScanOptions{H1AsSection: true})
			if ScanFallbacks.Load() == before {
				claimed++
			}
		})
	}
	if claimed == 0 {
		t.Fatal("the scanner declined every fixture; the H1AsSection comparisons are vacuous")
	}
}

func TestScanHeadinglessRoot(t *testing.T) {
	nodes, title, _, err, ok := scanTree(t, "x.md", []byte("intro\n\n# Title\n\nmore prose\n\n## REQ-001: A\n\n```reqmd\nstatus: approved\n```\n"), ScanOptions{EmitHeadinglessRoot: true})
	if !ok || err != nil {
		t.Fatalf("ok = %v, err = %v", ok, err)
	}
	if title != "Title" {
		t.Errorf("title = %q", title)
	}
	if len(nodes) != 3 || nodes[0].Level != 0 || nodes[1].Level != 0 || nodes[2].ID != "REQ-001" {
		t.Fatalf("unexpected tree:\n%s", nodeStream(nodes, 0))
	}
	// Without the option the prose nodes are absent, exactly as in a body-less parse.
	nodes, _, _, _, ok = scanTree(t, "x.md", []byte("intro\n\n## REQ-001: A\n\n```reqmd\nstatus: approved\n```\n"), ScanOptions{})
	if !ok || len(nodes) != 1 || nodes[0].ID != "REQ-001" {
		t.Fatalf("unexpected body-less tree:\n%s", nodeStream(nodes, 0))
	}
}

// TestScanFallbacks pins the constructs the scanner deliberately declines, so a
// future change to any of them is a decision, not an accident.
func TestScanFallbacks(t *testing.T) {
	cases := map[string]string{
		"block scalar frontmatter": "---\ndescription: >\n  folded\n---\n\n## REQ-001: A\n",
		"empty list item":          "## REQ-001: A\n\n```reqmd\nstatus: approved\n```\n\n-\n\n  ## REQ-999\n",
		"inline markup heading":    "## REQ-001: **bold**\n",
		"tab-indented fence body":  "## REQ-001: A\n\n  ```reqmd\n\tstatus: approved\n  ```\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			if _, ok := Scan([]byte(src), ScanOptions{}); ok {
				t.Fatalf("%s: Scanner accepted an input it should decline", name)
			}
		})
	}
}

// TestScanSpecTrees is the differential gate on real prose: every markdown file
// under spec/ and quickstart/ is compared, and the fallback rate is reported.
func TestScanSpecTrees(t *testing.T) {
	compareDirs(t, []string{"../../spec", "../../quickstart"})
}

func compareDirs(t *testing.T, roots []string) {
	t.Helper()
	claimed, fellBack := 0, 0
	for _, root := range roots {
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
			before := ScanFallbacks.Load()
			compareScan(t, path, src, ScanOptions{})
			if ScanFallbacks.Load() == before {
				claimed++
			} else {
				fellBack++
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walking %s: %v", root, err)
		}
	}
	total := claimed + fellBack
	// A floor, not an exact count: the spec tree legitimately shrinks when
	// generated proxies are regenerated (several packages merging into one
	// removes whole directories). The guard is here to catch a walk that
	// silently found nothing.
	if total < 50 {
		t.Fatalf("compared only %d files; the spec trees are the point of this test", total)
	}
	rate := float64(fellBack) / float64(total) * 100
	t.Logf("scan claimed %d of %d files (%.1f%% fallback)", claimed, total, rate)
	if rate > 30 {
		t.Errorf("fallback rate %.1f%% on %s exceeds the 30%% guard: the scanner is losing whole files", rate, roots)
	}
}

// scanFuzzSeeds is the fuzz seed corpus: the structural edge cases above, in the
// shapes a random mutation is most likely to expose.
func scanFuzzSeeds() [][]byte {
	var seeds [][]byte
	for _, src := range scanFixtures() {
		seeds = append(seeds, []byte(src))
	}
	extra := []string{
		"",
		"\n",
		"---\n---\n## REQ-001: A\n",
		"## \n\n```reqmd\n```\n",
		"#\n##\n###\n",
		"a\n=\n",
		"a\n-\n",
		"-\n",
		"- a\n",
		"- a\nb\n## REQ-001: A\n",
		"> a\n> b\n",
		">\n",
		"> ```\n## x\n> ```\n## REQ-001: A\n",
		"```\n```\n## REQ-001: A\n",
		"~~~reqmd\nstatus: approved\n~~~\n",
		"## REQ-001: A\n\n``` reqmd\nstatus: approved\n```\n",
		"## REQ-001: A\n\n```yaml reqmd\nstatus: approved\n```\n",
		"## REQ-001: A\n\n```reqmd\nreqmd-suppress:\n  - untraced\n```\n",
		"## REQ-001: A\n\n```reqmd\nstatus: [\n```\n",
		"<!-- a -->\n<!--\nb\n-->\n## REQ-001: A\n",
		"<div>\n\n## REQ-001: A\n",
		"<span>x</span>\n## REQ-001: A\n",
		"<?php\n?>\n## REQ-001: A\n",
		"<!DOCTYPE html>\n## REQ-001: A\n",
		"<![CDATA[\n]]>\n## REQ-001: A\n",
		"\r\n## REQ-001: A\r\n\r\n```reqmd\r\nstatus: approved\r\n```\r\n",
		"## REQ-001: A\n\n    code\n    more\n\n## REQ-002: B\n",
		"## A\n\n  ```reqmd\n   status: approved\n  ```\n",
		"## A\n\n  ```reqmd\nstatus: approved\n  ```\n",
		"## A #\n",
		"## A ###\n",
		"##A\n",
		"####### A\n",
		"\\## A\n",
		"a \\_ b\n===\n",
		"1. a\n2. b\n",
		"1) a\n",
		"* * *\n",
		"- - -\n",
		"---\n",
		"a\n---\nb\n",
	}
	for _, src := range extra {
		seeds = append(seeds, []byte(src))
	}
	return seeds
}

// FuzzScanMatchesBlockParser mutates the seed corpus and asserts the scanner
// either declines the input or extracts exactly what the block parser does.
func FuzzScanMatchesBlockParser(f *testing.F) {
	for _, seed := range scanFuzzSeeds() {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		// Alternate the options so the level-0 state machine and the multi-file
		// h1-section mode are both fuzzed.
		opts := ScanOptions{EmitHeadinglessRoot: len(src)%2 == 1, H1AsSection: len(src)&2 != 0}
		compareScan(t, "fuzz.md", src, opts)
	})
}

// BenchmarkScanVsBlockParser measures the whole-file path on prose-rich Markdown:
// the scanner should be an order of magnitude cheaper than a goldmark parse of
// the same bytes, and it must not allocate a builder per line.
func BenchmarkScanVsBlockParser(b *testing.B) {
	src := proseDocument(1 << 20)
	b.Run("scan", func(b *testing.B) {
		b.SetBytes(int64(len(src)))
		b.ReportAllocs()
		for b.Loop() {
			if _, ok := Scan(src, ScanOptions{}); !ok {
				b.Fatal("scanner declined the benchmark document")
			}
		}
	})
	b.Run("blockparser", func(b *testing.B) {
		b.SetBytes(int64(len(src)))
		b.ReportAllocs()
		// parseMDChunk directly, not ParseSrc: ParseSrc tries the scanner first
		// and the scanner claims this document, so both arms would measure the
		// same code and the comparison would report a 1:1 ratio forever.
		for b.Loop() {
			if _, _, _, err := parseMDChunk(src, "bench.md", ParseOptions{DropBodies: true}, 0); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// proseDocument builds roughly n bytes of the Markdown a real spec tree holds:
// requirements with reqmd blocks, prose, lists, tables, fences, block quotes.
func proseDocument(n int) []byte {
	var b strings.Builder
	b.WriteString("# Bench document\n\n")
	for i := 0; b.Len() < n; i++ {
		fmt.Fprintf(&b, "## REQ-%03d: A requirement heading used for benchmarking\n\n```reqmd\nstatus: approved\nversion: 1\ntrace:\n  - STK-001~2\n```\n\n", i%1000)
		b.WriteString("Short prose body for the requirement, with a `code span` and a\n[link](https://example.com) in it.\n\n")
		b.WriteString("- first list item\n- second list item\n  - nested item\n\n")
		b.WriteString("| Column | Meaning |\n|--------|---------|\n| a | b |\n\n")
		b.WriteString("```go\nfunc example() {}\n```\n\n")
		b.WriteString("> A block quote line.\n\n")
		b.WriteString("---\n\n")
	}
	return []byte(b.String())
}

// TestAttrBlockRanges pins the fence scanner a source rewrite (repin) uses: it
// must return the inner YAML of every block the parse reads as a requirement's
// reqmd block — an indented fence, a `~~~` fence and an unclosed fence that runs
// to EOF included — and nothing else.
func TestAttrBlockRanges(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "two blocks",
			src:  "# preamble\n```reqmd\na: 1\n```\nprose\n## heading\n```reqmd\nb: 2\n```\n",
			want: []string{"a: 1\n", "b: 2\n"},
		},
		{
			name: "indented two",
			src:  "## REQ-001\n  ```reqmd\n    a: 1\n  ```\n",
			want: []string{"    a: 1\n"},
		},
		{
			name: "tilde fence",
			src:  "## REQ-001\n~~~reqmd\na: 1\n~~~\n",
			want: []string{"a: 1\n"},
		},
		{
			name: "yaml variant",
			src:  "## REQ-001\n```yaml reqmd\nversion: 3\n```\n\n```yaml\nnot: a block\n```\n",
			want: []string{"version: 3\n"},
		},
		{
			name: "longer info string is not a block",
			src:  "## REQ-001\n```reqmdtool\na: 1\n```\n",
		},
		{
			name: "indented four is code",
			src:  "## REQ-001\n    ```reqmd\na: 1\n    ```\n",
		},
		{
			name: "reqmd fence inside another fence is an example",
			src:  "## REQ-001\n````markdown\n```reqmd\na: 1\n```\n````\n",
		},
		{
			name: "unclosed block yields a range to EOF",
			src:  "## REQ-001\n```reqmd\na: 1\n",
			want: []string{"a: 1\n"},
		},
	}
	for _, c := range cases {
		var got []string
		for _, r := range AttrBlockRanges([]byte(c.src)) {
			got = append(got, c.src[r.Start:r.End])
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: ranges = %q, want %q", c.name, got, c.want)
		}
	}
}
