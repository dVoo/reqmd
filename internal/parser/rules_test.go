package parser

import (
	"reflect"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

// TestStructuralRuleParity pins the three structural rules the parser reads on
// both of its paths — the byte scanner (fastscan.go) and the goldmark parse
// (parser.go): ATX headings, reqmd fence adjacency and the frontmatter
// delimiters. Each rule has exactly one implementation, and this table is the
// pin: a reintroduced second copy shows up here as a disagreement instead of as
// a silent change in `check` output.
func TestStructuralRuleParity(t *testing.T) {
	t.Run("atx heading", func(t *testing.T) {
		cases := []struct {
			line  string
			want  string // heading content, "" when the heading carries none
			level int
		}{
			{line: "#\tTitle", want: "Title", level: 1},
			{line: "# Title #", want: "Title", level: 1},
			{line: "##Foo"},
			{line: "######", level: 6},
			{line: "#", level: 1},
			{line: "##\tREQ-001: x", want: "REQ-001: x", level: 2},
			{line: "## Title ##", want: "Title", level: 2},
		}
		for _, c := range cases {
			level, content, ok := atxHeading([]byte(c.line))
			if ok != (c.level > 0) || level != c.level || string(content) != c.want {
				t.Errorf("atxHeading(%q) = (%d, %q, %v), want (%d, %q, %v)",
					c.line, level, content, ok, c.level, c.want, c.level > 0)
			}

			// findRootSplits reads the same rule: a level-2-or-deeper
			// requirement heading that a fence follows is a root split, and any
			// other line is not. A level-1 heading is the document title.
			src := c.line + "\n\n```reqmd\nstatus: approved\n```\n"
			wantSplits := 0
			if c.level > 1 {
				wantSplits = 1
			}
			if got := len(findRootSplits([]byte(src))); got != wantSplits {
				t.Errorf("findRootSplits(%q) found %d roots, want %d", c.line, got, wantSplits)
			}
		}
	})

	t.Run("attr fence adjacency", func(t *testing.T) {
		cases := []struct {
			name  string
			fence string
			want  bool
		}{
			{name: "bare fence", fence: "```reqmd", want: true},
			{name: "yaml fence", fence: "```yaml reqmd", want: true},
			{name: "tilde fence", fence: "~~~reqmd", want: true},
			{name: "indented one", fence: " ```reqmd", want: true},
			{name: "indented three", fence: "   ```reqmd", want: true},
			{name: "indented four", fence: "    ```reqmd", want: false},
			{name: "longer info string", fence: "```reqmdtool", want: false},
			{name: "other info string", fence: "```yaml", want: false},
		}
		for _, c := range cases {
			open := c.fence[firstNonSpace(c.fence):]
			closeFence := open[:3]
			head := "# Title\n\n## REQ-001: A requirement\n"
			src := head + "\n" + c.fence + "\nstatus: approved\n" + closeFence + "\n"

			if got := attrFenceAfter([]byte(src), len(head)); got != c.want {
				t.Errorf("%s: byte adjacency = %v, want %v", c.name, got, c.want)
			}
			nodes, _, _, err := ParseSrc([]byte(src), "t.md", ParseOptions{DropBodies: true})
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			if len(nodes) != 1 {
				t.Fatalf("%s: nodes = %d, want 1", c.name, len(nodes))
			}
			if got := nodes[0].Kind == model.KindRequirement; got != c.want {
				t.Errorf("%s: block parser kind = %v, want requirement=%v", c.name, nodes[0].Kind, c.want)
			}
		}
	})

	t.Run("frontmatter delimiters", func(t *testing.T) {
		cases := []struct {
			name    string
			src     string
			wantKey string
			wantErr bool
		}{
			{name: "closed by ---", src: "---\nkey: v\n---\n\n## REQ-001: x\n", wantKey: "v"},
			{name: "closed by ...", src: "---\nkey: v\n...\n\n## REQ-001: x\n", wantErr: true},
			{name: "closed by -----", src: "---\nkey: v\n-----\n\n## REQ-001: x\n", wantKey: "v"},
			{name: "opener indented four", src: "    ---\nkey: v\n    ---\n\n## REQ-001: x\n"},
			{name: "opener indented three", src: "   ---\nkey: v\n   ---\n\n## REQ-001: x\n", wantKey: "v"},
		}
		for _, c := range cases {
			src := []byte(c.src)
			_, _, fullMeta, fullErr := ParseSrc(src, "t.md", ParseOptions{})
			_, _, leanMeta, leanErr := ParseSrc(src, "t.md", ParseOptions{DropBodies: true})

			if (fullErr != nil) != c.wantErr || (leanErr != nil) != c.wantErr {
				t.Errorf("%s: full err = %v, block-parser err = %v, want error=%v", c.name, fullErr, leanErr, c.wantErr)
				continue
			}
			if c.wantErr {
				continue
			}
			// Both paths must read the same metadata: the declared key when the
			// dashes really were a frontmatter block, nothing otherwise.
			want := map[string]any{}
			if c.wantKey != "" {
				want["key"] = c.wantKey
			}
			if !reflect.DeepEqual(leanMeta, want) {
				t.Errorf("%s: block-parse frontmatter = %v, want %v", c.name, leanMeta, want)
			}
			if !reflect.DeepEqual(fullMeta, want) {
				t.Errorf("%s: full-parse frontmatter = %v, want %v", c.name, fullMeta, want)
			}
		}
	})

	// reqmd-suppress is tool metadata, not an attribute: it moves into the
	// suppression list on both parse paths and never reaches schema validation.
	t.Run("suppression extraction", func(t *testing.T) {
		src := []byte("# Title\n\n## REQ-001: x\n\n```reqmd\nstatus: approved\nreqmd-suppress: [version-pin, broken-ref]\n```\n")
		for _, opts := range []ParseOptions{{}, {DropBodies: true}} {
			nodes, _, _, err := ParseSrc(src, "t.md", opts)
			if err != nil {
				t.Fatalf("%+v: %v", opts, err)
			}
			reqs := model.CollectRequirements(nodes)
			if len(reqs) != 1 {
				t.Fatalf("%+v: requirements = %d, want 1", opts, len(reqs))
			}
			if _, ok := reqs[0].Attrs[model.AttrSuppress]; ok {
				t.Errorf("%+v: %s survived into the attribute map", opts, model.AttrSuppress)
			}
			if got, want := reqs[0].Attrs[model.AttrStatus], "approved"; got != want {
				t.Errorf("%+v: status = %v, want %v", opts, got, want)
			}
			want := []string{"version-pin", "broken-ref"}
			if len(reqs[0].Suppressions) != len(want) {
				t.Fatalf("%+v: suppressions = %v, want %v", opts, reqs[0].Suppressions, want)
			}
			for i := range want {
				if reqs[0].Suppressions[i] != want[i] {
					t.Errorf("%+v: suppressions = %v, want %v", opts, reqs[0].Suppressions, want)
				}
			}
		}
	})

	// The renderer's generated-content marker is tool metadata too: neither
	// parse path opens a content node for it, while any other HTML block does.
	t.Run("generated marker", func(t *testing.T) {
		for _, marker := range []string{generatedMarker, legacyGeneratedMarker} {
			src := []byte(marker + "\n\n## REQ-001: x\n\n```reqmd\nstatus: approved\n```\n")
			for _, opts := range []ParseOptions{{}, {DropBodies: true}} {
				nodes, _, _, err := ParseSrc(src, "t.md", opts)
				if err != nil {
					t.Fatalf("%q %+v: %v", marker, opts, err)
				}
				if len(nodes) != 1 || nodes[0].Kind != model.KindRequirement {
					t.Errorf("%q %+v: nodes = %s, want the one requirement", marker, opts, nodeStream(nodes, 0))
				}
			}
		}
		// A plain HTML comment is content, so the full parse keeps its
		// headingless node: the marker case above is a real distinction.
		src := []byte("<!-- other -->\n\n## REQ-001: x\n\n```reqmd\nstatus: approved\n```\n")
		nodes, _, _, err := ParseSrc(src, "t.md", ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(nodes) != 2 || nodes[0].Kind != model.KindSection {
			t.Fatalf("nodes = %s, want a headingless section and the requirement", nodeStream(nodes, 0))
		}
	})
}

// firstNonSpace returns the offset of s's first byte that is not a space.
func firstNonSpace(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			return i
		}
	}
	return len(s)
}
