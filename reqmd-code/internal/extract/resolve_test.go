package extract

import (
	"strings"
	"testing"

	"github.com/dVoo/reqmd/reqmd-import/exchange"
)

// TestDocSections covers moving doc comments out of requirement bodies: the
// intro becomes an untitled section, every heading becomes a section, and a
// heading inside a fenced block is left alone as prose.
func TestDocSections(t *testing.T) {
	doc := "Foo does foo.\n\nUsage:\n\n## Options\n\n- fast\n\n```\n## not a heading\n```\n\n## Notes\n\nCareful."
	got := docSections(doc)
	if len(got) != 3 {
		t.Fatalf("want intro + 2 sections, got %d: %+v", len(got), got)
	}
	if got[0].Title != "" || !strings.Contains(got[0].Body, "Foo does foo.") {
		t.Errorf("intro section = %+v, want untitled prose", got[0])
	}
	if got[1].Title != "Options" || !strings.Contains(got[1].Body, "- fast") {
		t.Errorf("first section = %+v, want Options with its prose", got[1])
	}
	if got[2].Title != "Notes" {
		t.Errorf("second section title = %q, want Notes", got[2].Title)
	}
	if !strings.Contains(got[1].Body, "## not a heading") {
		t.Errorf("a fenced heading must stay in the prose, got %q", got[1].Body)
	}
	if strings.Contains(got[2].Body, "not a heading") {
		t.Errorf("the fenced block must not leak into the next section, got %q", got[2].Body)
	}
	for _, sec := range got {
		if sec.Kind != exchange.KindSection {
			t.Errorf("doc section kind = %q, want section", sec.Kind)
		}
		if len(sec.Fields) > 0 {
			t.Errorf("doc section must carry no fields, got %v", sec.Fields)
		}
	}

	if empty := docSections("   \n"); empty != nil {
		t.Errorf("an empty doc comment yields no sections, got %+v", empty)
	}
}

// TestDocSections_GodocSeparator guards against a decorative rule becoming a
// setext heading: "-----" under a text line renders as an h2, which would turn
// a Godoc separator into a section that swallows the symbols after it.
func TestDocSections_GodocSeparator(t *testing.T) {
	doc := "First paragraph.\n\n" +
		"---------------------------------------------------------------------------\n" +
		" x-reqmd.requires-trace-from document default (SYS-FMT-003)\n" +
		" ---------------------------------------------------------------------------\n\n" +
		"Second paragraph.\n"
	got := docSections(doc)
	if len(got) != 1 {
		t.Fatalf("want a single intro section, got %d: %+v", len(got), got)
	}
	body := got[0].Body
	for _, banned := range []string{"-----", "------"} {
		if strings.Contains(body, banned) {
			t.Errorf("decorative rule leaked into the prose: %q", body)
		}
	}
	if !strings.Contains(body, "First paragraph.") || !strings.Contains(body, "Second paragraph.") {
		t.Errorf("prose around the separator was lost: %q", body)
	}
	if !strings.Contains(body, "x-reqmd.requires-trace-from document default") {
		t.Errorf("the separator's caption should survive as prose: %q", body)
	}
}

// TestFormatTraceRefErrors pins deterministic sort order and the cap.
func TestFormatTraceRefErrors(t *testing.T) {
	var errs []traceRefError
	for i := 0; i < 22; i++ {
		errs = append(errs, traceRefError{
			file:    "z.go",
			line:    100 - i,
			symbol:  "TestX",
			message: "unresolved symbol trace \"X\"",
		})
	}
	err := formatTraceRefErrors(errs)
	if err == nil {
		t.Fatal("want an error")
	}
	msg := err.Error()
	if !strings.HasPrefix(msg, "invalid reqmd:trace references:") {
		t.Errorf("message = %q", msg)
	}
	if !strings.Contains(msg, "z.go:79 (TestX)") || !strings.Contains(msg, "z.go:98 (TestX)") {
		t.Errorf("entries are not ascending by line:\n%s", msg)
	}
	if strings.Contains(msg, "z.go:99 (TestX)") {
		t.Errorf("cap not applied; 21st entry was printed:\n%s", msg)
	}
	if !strings.Contains(msg, "... and 2 more") {
		t.Errorf("missing cap notice:\n%s", msg)
	}
}
