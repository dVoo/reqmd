package cli

import (
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/reporter"
)

// listText, listJSON, statsText and statsJSON render through the streaming
// writers the ls and stats commands use.
func listText(t *testing.T, docs []reporter.DocumentSummary) string {
	t.Helper()
	var b strings.Builder
	if err := reporter.FormatListTo(&b, docs); err != nil {
		t.Fatalf("FormatListTo: %v", err)
	}
	return b.String()
}

func listJSON(t *testing.T, docs []reporter.DocumentSummary) string {
	t.Helper()
	var b strings.Builder
	if err := reporter.FormatListJSONTo(&b, docs); err != nil {
		t.Fatalf("FormatListJSONTo: %v", err)
	}
	return b.String()
}

func statsText(t *testing.T, docs []reporter.DocumentSummary, totalReqs int) string {
	t.Helper()
	var b strings.Builder
	if err := reporter.FormatStatsTo(&b, docs, totalReqs); err != nil {
		t.Fatalf("FormatStatsTo: %v", err)
	}
	return b.String()
}

func statsJSON(t *testing.T, docs []reporter.DocumentSummary, totalReqs int) string {
	t.Helper()
	var b strings.Builder
	if err := reporter.FormatStatsJSONTo(&b, docs, totalReqs); err != nil {
		t.Fatalf("FormatStatsJSONTo: %v", err)
	}
	return b.String()
}

func TestListCmd_Filter(t *testing.T) {
	root := writeVariantSpec(t)

	out, err := runCmd(t, newListCmd(), root)
	if err != nil {
		t.Fatalf("ls failed: %v", err)
	}
	if !strings.Contains(out, "SW-001") || !strings.Contains(out, "SW-002") {
		t.Fatalf("unfiltered ls should list both requirements:\n%s", out)
	}

	out, err = runCmd(t, newListCmd(), "--filter", `"Base" in variant`, root)
	if err != nil {
		t.Fatalf("ls --filter failed: %v", err)
	}
	if !strings.Contains(out, "SW-001") {
		t.Fatalf("filtered ls should list SW-001:\n%s", out)
	}
	if strings.Contains(out, "SW-002") {
		t.Fatalf("filtered ls should not list SW-002:\n%s", out)
	}
}

func TestListCmd_FilterJSON(t *testing.T) {
	root := writeVariantSpec(t)

	out, err := runCmd(t, newListCmd(), "--filter", `"Premium" in variant`, "--json", root)
	if err != nil {
		t.Fatalf("ls --filter --json failed: %v", err)
	}
	if strings.Contains(out, "SW-001") {
		t.Fatalf("JSON ls should exclude SW-001:\n%s", out)
	}
	if !strings.Contains(out, "SW-002") {
		t.Fatalf("JSON ls should include SW-002:\n%s", out)
	}
}

func TestStatsCmd_Filter(t *testing.T) {
	root := writeVariantSpec(t)

	out, err := runCmd(t, newStatsCmd(), "--filter", `"Premium" in variant`, root)
	if err != nil {
		t.Fatalf("stats --filter failed: %v", err)
	}
	// Only SW-002 (Premium) is counted. The variant breakdown renders only
	// string-typed attributes, so assert on the requirement counts instead.
	if !strings.Contains(out, "Requirements: 1") {
		t.Fatalf("filtered stats should count 1 requirement:\n%s", out)
	}
	if strings.Contains(out, "Requirements: 2") {
		t.Fatalf("filtered stats should not count the Base requirement:\n%s", out)
	}
	if strings.Contains(out, "Base") {
		t.Fatalf("filtered stats should not include Base variant:\n%s", out)
	}
}

func TestListCmd_ShowsItems(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", variantSchema)
	writeFile(t, root, "sw/sw.md", "# Software\n\nIntro prose for the doc.\n\n## Sub System\n\n### SW-001: Base parser\n```reqmd\nstatus: approved\nvariant: [Base]\n```\n")

	out, err := runCmd(t, newListCmd(), root)
	if err != nil {
		t.Fatalf("ls failed: %v", err)
	}
	if !strings.Contains(out, "section") {
		t.Fatalf("ls should show the ## Sub System section:\n%s", out)
	}
	if !strings.Contains(out, "Sub System") {
		t.Fatalf("ls should show the section title:\n%s", out)
	}
	if !strings.Contains(out, "SW-001") {
		t.Fatalf("ls should still list requirements:\n%s", out)
	}
	// Filtering prunes requirements and the folders they leave empty: the
	// "Sub System" folder held only SW-001, so it disappears with it. Sections
	// that carry prose of their own (the document preamble) survive.
	out, err = runCmd(t, newListCmd(), "--filter", `"Premium" in variant`, root)
	if err != nil {
		t.Fatalf("ls --filter failed: %v", err)
	}
	if strings.Contains(out, "Sub System") {
		t.Fatalf("filtered ls should drop a folder whose requirements were all pruned:\n%s", out)
	}
	// The preamble is a leaf section with prose, so exactly one section row
	// survives (ls prints titles, not bodies).
	if got := strings.Count(out, "section"); got != 1 {
		t.Fatalf("filtered ls should keep only the preamble section, got %d section rows:\n%s", got, out)
	}
	if strings.Contains(out, "SW-001") {
		t.Fatalf("filtered ls should not list SW-001:\n%s", out)
	}
}

func TestListCmd_ItemsJSON(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", variantSchema)
	writeFile(t, root, "sw/sw.md", "# Software\n\nIntro prose for the doc.\n\n## Sub System\n\n### SW-001: Base parser\n```reqmd\nstatus: approved\nvariant: [Base]\n```\n")

	out, err := runCmd(t, newListCmd(), "--json", root)
	if err != nil {
		t.Fatalf("ls --json failed: %v", err)
	}
	if !strings.Contains(out, `"type": "section"`) {
		t.Fatalf("ls --json should include the section row:\n%s", out)
	}
	if !strings.Contains(out, `"type": "req"`) {
		t.Fatalf("ls --json should include requirement rows:\n%s", out)
	}
}

func TestStatsCmd_ShowsItems(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", variantSchema)
	writeFile(t, root, "sw/sw.md", "# Software\n\nIntro prose for the doc.\n\n## Sub System\n\n### SW-001: Base parser\n```reqmd\nstatus: approved\nvariant: [Base]\n```\n")

	out, err := runCmd(t, newStatsCmd(), root)
	if err != nil {
		t.Fatalf("stats failed: %v", err)
	}
	if !strings.Contains(out, "1 reqs, 2 items") {
		t.Fatalf("stats should count the section and the intro block:\n%s", out)
	}
	if !strings.Contains(out, "type:") || !strings.Contains(out, "section") {
		t.Fatalf("stats should include a type breakdown:\n%s", out)
	}
}

// listingSchema declares the `note` attribute used for multi-line values.
const listingSchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
title: "Listing fixture"
type: object
properties:
  note:
    type: string
additionalProperties: false
`

// writeListingSpec writes a document whose listing exercises every shape the
// body-less parse has to reproduce: a prose preamble (the level-0 node), a
// folder section, a save prose-only leaf section, a multi-line attribute value,
// and a file the fast scanner declines (inline markup in a heading) so the
// block-parser fallback is on the path too.
func writeListingSpec(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "sw/schema.yaml", listingSchema)
	writeFile(t, root, "sw/sw.md", `Preamble prose before the title.

# Software

Intro prose after the title.

## Sub System

### SW-001: Base parser

`+"```reqmd\ntrace: [STK-001]\nnote: |\n  first line\n  second line\n```"+`

## Notes

Prose-only leaf section.
`)
	writeFile(t, root, "sw/extra.md", `## SW-002: **bold** heading

`+"```reqmd\nstatus: approved\n```"+`
`)
	return root
}

// TestListStats_ListingParseParity pins that the prose-dropping parse renders
// exactly what a full parse renders: ls (text and JSON) and stats must stay
// byte-identical, including the level-0 preamble row, section rows, multi-line
// attribute values and document order.
func TestListStats_ListingParseParity(t *testing.T) {
	root := writeListingSpec(t)

	full, err := parser.Discover(root, parser.ParseOptions{})
	if err != nil {
		t.Fatalf("full parse: %v", err)
	}
	listing, err := parser.Discover(root, parser.ParseOptions{DropBodies: true, EmitHeadinglessRoot: true})
	if err != nil {
		t.Fatalf("listing parse: %v", err)
	}

	fullRows, listingRows := buildDocSummaries(full), buildDocSummaries(listing)
	if got, want := listText(t, listingRows), listText(t, fullRows); got != want {
		t.Fatalf("the ls table differs between parse modes\n--- listing ---\n%s\n--- full ---\n%s", got, want)
	}
	if got, want := listJSON(t, listingRows), listJSON(t, fullRows); got != want {
		t.Fatalf("the ls JSON differs between parse modes\n--- listing ---\n%s\n--- full ---\n%s", got, want)
	}
	if got, want := statsText(t, listingRows, 2), statsText(t, fullRows, 2); got != want {
		t.Fatalf("the stats table differs between parse modes\n--- listing ---\n%s\n--- full ---\n%s", got, want)
	}
	if got, want := statsJSON(t, listingRows, 2), statsJSON(t, fullRows, 2); got != want {
		t.Fatalf("the stats JSON differs between parse modes\n--- listing ---\n%s\n--- full ---\n%s", got, want)
	}

	// Guard the fixture against degenerating into "all modes drop the section":
	// the preamble (level-0) and both named sections must be listed.
	out := listText(t, listingRows)
	for _, want := range []string{"section", "Sub System", "Notes"} {
		if !strings.Contains(out, want) {
			t.Fatalf("listing should contain %q:\n%s", want, out)
		}
	}

	// The listing parse must not retain prose.
	var walk func(nodes []*model.Node)
	walk = func(nodes []*model.Node) {
		for _, n := range nodes {
			if n.Body != "" || n.Rationale != "" {
				t.Fatalf("listing parse kept prose on %q: %q", n.Title, n.Body)
			}
			walk(n.Children)
		}
	}
	for _, doc := range listing {
		walk(doc.Nodes)
	}
}
