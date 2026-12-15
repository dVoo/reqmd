package parser

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dVoo/reqmd/internal/model"
)

// writeFactsTree lays out a two-document tree: sys is a root document with two
// requirements in one file, sw has two files and inherits a document default.
func writeFactsTree(t *testing.T) string {
	t.Helper()
	return writeFactsSpec(t, `
sys/schema.yaml:
  $schema: "https://json-schema.org/draft/2020-12/schema"
  $id: sys
  title: System
  type: object
  properties:
    variant:
      type: array
      items: {type: string}
  x-reqmd:
    document-id: sys
    type: system
sys/sys.md:
  # System

  ## SYS-001: Platform

  `+"```reqmd\nstatus: approved\nvariant: [Premium]\nversion: 4\n```\n"+`

  ## SYS-002: Second

  `+"```reqmd\nstatus: approved\nvariant: [Base]\n```\n"+`

sw/schema.yaml:
  $schema: "https://json-schema.org/draft/2020-12/schema"
  $id: sw
  title: Software
  type: object
  properties:
    variant:
      type: array
      items: {type: string}
  x-reqmd:
    document-id: sw
    type: software
    upstream: [sys]
    requires-trace-from: [system]
    disjoint-check: variant
sw/a.md:
  # Software A

  ## SW-001: Client

  `+"```reqmd\nstatus: approved\nvariant: [Base]\ntrace: [sys/SYS-001~2]\n```\n"+`

sw/b.md:
  # Software B

  ## SW-002: Server

  `+"```reqmd\nstatus: draft\nvariant: [Base]\n```\n"+`
`)
}

// writeFactsSpec materialises "relative/path: file body" blocks, one per entry,
// where an entry's body is the indented (two-space) lines that follow it.
func writeFactsSpec(t *testing.T, spec string) string {
	t.Helper()
	root := t.TempDir()
	var cur string
	var body []string
	flush := func() {
		if cur == "" {
			return
		}
		path := filepath.Join(root, cur)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.Join(body, "\n")), 0o600); err != nil {
			t.Fatal(err)
		}
		body = nil
	}
	for _, line := range strings.Split(strings.TrimLeft(spec, "\n"), "\n") {
		if name, rest, ok := strings.Cut(line, ":"); ok && !strings.HasPrefix(line, " ") && rest == "" {
			flush()
			cur = name
			continue
		}
		if strings.TrimSpace(line) == "" {
			body = append(body, "")
			continue
		}
		body = append(body, strings.TrimPrefix(line, "  "))
	}
	flush()
	return root
}

// factsIDs flattens a fact set back to (document, file, ID) triples so a test
// can assert order without depending on pointer identity.
func factsIDs(f *Facts) []string {
	var out []string
	for i := range f.Docs {
		for j := range f.Docs[i].Files {
			for _, req := range f.Docs[i].Files[j].Reqs {
				out = append(out, req.ID)
			}
		}
	}
	return out
}

// factDoc returns the document whose directory has the given base name.
func factDoc(t *testing.T, facts *Facts, base string) *model.DocFacts {
	t.Helper()
	for i := range facts.Docs {
		if filepath.Base(facts.Docs[i].Path) == base {
			return &facts.Docs[i]
		}
	}
	t.Fatalf("no document %q in %v", base, facts.Docs)
	return nil
}

// firstReq returns a document's first requirement fact.
func firstReq(t *testing.T, doc *model.DocFacts) model.ReqFact {
	t.Helper()
	if len(doc.Files) == 0 || len(doc.Files[0].Reqs) == 0 {
		t.Fatalf("document %s has no requirements", doc.Path)
	}
	return doc.Files[0].Reqs[0]
}

// valErrorIDs collects the requirement IDs a document's files failed
// validation for.
func valErrorIDs(doc model.DocFacts) []string {
	var out []string
	for _, file := range doc.Files {
		for _, ve := range file.ValErrors {
			out = append(out, ve.ReqID)
		}
	}
	return out
}

// TestStreamFacts_DocumentAndFileOrder pins the ordering the report depends on:
// documents in discovery order, a document's files in name order, requirements
// in document order, with the per-file h1 kept as the file's metadata.
func TestStreamFacts_DocumentAndFileOrder(t *testing.T) {
	root := writeFactsTree(t)
	facts, err := StreamFacts(root, FactsOptions{})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}

	if got, want := factsIDs(facts), []string{"SW-001", "SW-002", "SYS-001", "SYS-002"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("requirement order = %v, want %v", got, want)
	}
	if len(facts.Docs) != 2 {
		t.Fatalf("documents = %d, want 2", len(facts.Docs))
	}
	// Discovery is a walk, so the documents come in lexical directory order.
	if got := filepath.Base(facts.Docs[0].Path); got != "sw" {
		t.Fatalf("first document = %q, want sw (lexical walk order)", got)
	}
	sw := factDoc(t, facts, "sw")
	if len(sw.Files) != 2 {
		t.Fatalf("sw files = %d, want 2", len(sw.Files))
	}
	if got := filepath.Base(sw.Files[0].Reqs[0].File); got != "a.md" {
		t.Fatalf("first sw file = %q, want a.md", got)
	}
	if got := sw.Files[0].Meta.Title; got != "Software A" {
		t.Errorf("file title = %q, want the file's h1 %q", got, "Software A")
	}
	if got := sw.SchemaTitle; got != "sw — Software" {
		t.Errorf("schema title = %q, want %q", got, "sw — Software")
	}
}

// TestStreamFacts_ValidatesWhileAttrsLive pins that Pass-1 validation runs
// inside the stream: a schema violation becomes a per-requirement finding, and
// a document whose schema does not compile keeps its requirements but is never
// validated.
func TestStreamFacts_ValidatesWhileAttrsLive(t *testing.T) {
	root := writeFactsSpec(t, `
req/schema.yaml:
  $schema: "https://json-schema.org/draft/2020-12/schema"
  type: object
  required: [status]
req/req.md:
  # Spec

  ## REQ-001: Valid

  `+"```reqmd\nstatus: approved\n```\n"+`

  ## REQ-002: Missing status

  `+"```reqmd\nowner: alice\n```\n"+`

bad/schema.yaml:
  $schema: "https://json-schema.org/draft/2020-12/schema"
  type: object
  properties:
    status: {type: string}
bad/bad.md:
  # Bad

  ## BAD-001: Bad

  `+"```reqmd\nstatus: approved\n```\n"+`
`)
	facts, err := StreamFacts(root, FactsOptions{})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}

	got := factDoc(t, facts, "req").Files[0].ValErrors
	if len(got) != 1 {
		t.Fatalf("validation findings = %d, want 1: %+v", len(got), got)
	}
	ve := got[0]
	if ve.ReqID != "REQ-002" || !strings.HasSuffix(ve.File, "req.md") {
		t.Errorf("finding = %+v, want REQ-002 in req.md", ve)
	}
	if !strings.Contains(ve.Message, "status") {
		t.Errorf("message = %q, want it to name the missing status", ve.Message)
	}

	bad := factDoc(t, facts, "bad")
	if bad.SchemaErr == "" {
		t.Fatal("document with an uncompilable schema has no SchemaErr")
	}
	if got := valErrorIDs(*bad); len(got) != 0 {
		t.Errorf("uncompilable schema produced validation findings: %v", got)
	}
	if ids := factsIDs(&Facts{Docs: []model.DocFacts{*bad}}); len(ids) != 1 || ids[0] != "BAD-001" {
		t.Errorf("uncompilable-schema document requirements = %v, want [BAD-001]", ids)
	}
}

// TestStreamFacts_FilterMarksRequirements pins where --filter runs: inside the
// stream, per requirement, so the facts carry the match and the caller never
// needs the attribute maps again.
func TestStreamFacts_FilterMarksRequirements(t *testing.T) {
	root := writeFactsTree(t)

	all, err := StreamFacts(root, FactsOptions{})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}
	for _, doc := range all.Docs {
		for _, file := range doc.Files {
			for _, req := range file.Reqs {
				if !req.FilteredIn {
					t.Fatalf("%s is out of view without a filter", req.ID)
				}
			}
		}
	}

	facts, err := StreamFacts(root, FactsOptions{FilterExpr: `"Premium" in variant`})
	if err != nil {
		t.Fatalf("StreamFacts with filter: %v", err)
	}
	got := map[string]bool{}
	for _, doc := range facts.Docs {
		for _, file := range doc.Files {
			for _, req := range file.Reqs {
				got[req.ID] = req.FilteredIn
			}
		}
	}
	want := map[string]bool{"SYS-001": true, "SYS-002": false, "SW-001": false, "SW-002": false}
	for id, in := range want {
		if got[id] != in {
			t.Errorf("%s in view = %v, want %v", id, got[id], in)
		}
	}
}

// TestStreamFacts_RelaxedFilterWarnings pins the two relaxed-mode warnings and
// that they are decided after the stream: an undeclared attribute that some
// requirement carries is "not declared in any schema.yaml", while one nothing
// carries is "unknown".
func TestStreamFacts_RelaxedFilterWarnings(t *testing.T) {
	root := writeFactsTree(t)
	// `variant` is declared; `ticket` is on no requirement; `status` is a
	// built-in. Only an attribute that exists on a requirement but in no schema
	// yields the "not declared" spelling, so use the declared-nowhere attribute
	// the fixture's requirements do not carry for the "unknown" case.
	facts, err := StreamFacts(root, FactsOptions{FilterExpr: `len(variant) > 0`, RelaxedFilter: true})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}
	if len(facts.FilterWarnings) != 0 {
		t.Errorf("warnings for a declared attribute = %v, want none", facts.FilterWarnings)
	}

	facts, err = StreamFacts(root, FactsOptions{FilterExpr: `nope == 1`, RelaxedFilter: true})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}
	if len(facts.FilterWarnings) != 1 || !strings.Contains(facts.FilterWarnings[0], `unknown attribute "nope"`) {
		t.Errorf("warnings = %v, want one unknown-attribute warning", facts.FilterWarnings)
	}

	// An undeclared attribute that a requirement carries: strict mode rejects
	// it, relaxed mode filters and warns that no schema declares it.
	undeclared := writeFactsSpec(t, `
req/schema.yaml:
  $schema: "https://json-schema.org/draft/2020-12/schema"
  type: object
req/req.md:
  # Spec

  ## REQ-001: Alice

  `+"```reqmd\nstatus: approved\nowner: alice\n```\n"+`

  ## REQ-002: Bob

  `+"```reqmd\nstatus: approved\nowner: bob\n```\n"+`
`)
	if _, err := StreamFacts(undeclared, FactsOptions{FilterExpr: `owner == "alice"`}); !isFilterCompileErr(err) {
		t.Fatalf("strict mode error = %v, want a filter compile error", err)
	}
	facts, err = StreamFacts(undeclared, FactsOptions{FilterExpr: `owner == "alice"`, RelaxedFilter: true})
	if err != nil {
		t.Fatalf("StreamFacts relaxed: %v", err)
	}
	if len(facts.FilterWarnings) != 1 || !strings.Contains(facts.FilterWarnings[0], `not declared in any schema.yaml`) {
		t.Fatalf("warnings = %v, want one not-declared warning", facts.FilterWarnings)
	}
	if got := factsIDs(facts); len(got) != 2 {
		t.Fatalf("requirements = %v, want both kept as facts", got)
	}
	reqs := factDoc(t, facts, "req").Files[0].Reqs
	if !reqs[0].FilteredIn || reqs[1].FilteredIn {
		t.Error("relaxed filter did not scope the facts to REQ-001")
	}
}

func isFilterCompileErr(err error) bool {
	var fe *FilterError
	return errors.As(err, &fe) && !fe.Eval
}

// TestStreamFacts_ProjectionOptions pins what the projection keeps: titles and
// source-form refs are opt-in, and a trace ref is stored pin-stripped with the
// pin split out.
func TestStreamFacts_ProjectionOptions(t *testing.T) {
	root := writeFactsTree(t)

	plain, err := StreamFacts(root, FactsOptions{})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}
	ref := firstReq(t, factDoc(t, plain, "sw")).TraceRefs
	if len(ref) != 1 || ref[0].Ref != "sys/SYS-001" || ref[0].Pin != 2 || !ref[0].Pinned {
		t.Fatalf("trace refs = %+v, want sys/SYS-001 pinned at 2", ref)
	}
	if ref[0].SourceRef != "" {
		t.Errorf("source ref = %q, want it dropped without KeepSourceRefs", ref[0].SourceRef)
	}
	if got := firstReq(t, factDoc(t, plain, "sys")).Title; got != "" {
		t.Errorf("title = %q, want it dropped without KeepTitles", got)
	}

	kept, err := StreamFacts(root, FactsOptions{Fact: model.FactOptions{KeepTitles: true, KeepSourceRefs: true}})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}
	req := firstReq(t, factDoc(t, kept, "sw"))
	if req.Title != "Client" {
		t.Errorf("title = %q, want %q", req.Title, "Client")
	}
	if req.TraceRefs[0].SourceRef != "sys/SYS-001~2" {
		t.Errorf("source ref = %q, want the authored form", req.TraceRefs[0].SourceRef)
	}
}

// TestStreamFacts_DisjointAttrs pins that the disjoint-check set the facts are
// projected with merges the caller's flags with the schema declarations, and
// that values are only stored where the requirement declares them.
func TestStreamFacts_DisjointAttrs(t *testing.T) {
	root := writeFactsTree(t)
	facts, err := StreamFacts(root, FactsOptions{Fact: model.FactOptions{DisjointAttrs: []string{"variant"}}})
	if err != nil {
		t.Fatalf("StreamFacts: %v", err)
	}
	if got := strings.Join(facts.DisjointAttrs, ","); got != "variant" {
		t.Fatalf("disjoint attrs = %q, want the merged, sorted set", got)
	}
	sys := firstReq(t, factDoc(t, facts, "sys"))
	if got := strings.Join(sys.Disjoint["variant"], ","); got != "Premium" {
		t.Errorf("SYS-001 variant = %q, want Premium", got)
	}
	if _, ok := sys.Disjoint["variant"]; !ok {
		t.Error("a declared attribute must be stored")
	}
	// A disjoint-check name no schema declares cannot be projected, so it is a
	// startup error rather than a silently empty check.
	if _, err := StreamFacts(root, FactsOptions{Fact: model.FactOptions{DisjointAttrs: []string{"asil"}}}); err == nil ||
		!strings.Contains(err.Error(), `disjoint-check attribute "asil" is declared in no schema.yaml`) {
		t.Fatalf("StreamFacts(asil) error = %v, want an undeclared-attribute rejection", err)
	}
}

// TestStreamFacts_CollectsParseErrors pins that a structural parse failure is a
// report row, not an aborted stream: the files that did parse keep their facts
// and the failure comes back as a typed collection next to them, so `check` can
// print its report and exit 2.
func TestStreamFacts_CollectsParseErrors(t *testing.T) {
	root := writeFactsSpec(t, `
req/schema.yaml:
  $schema: "https://json-schema.org/draft/2020-12/schema"
  type: object
req/good.md:
  # Good

  ## R-001: fine

  `+"```reqmd\nstatus: approved\n```\n"+`
req/bad.md:
  # Level one requirement

  `+"```reqmd\nstatus: approved\n```\n"+`
`)
	facts, err := StreamFacts(root, FactsOptions{})
	if err == nil {
		t.Fatal("a file that does not parse must be reported")
	}
	var parseErrors ParseErrors
	if !errors.As(err, &parseErrors) {
		t.Fatalf("error = %v, want the collected parse errors", err)
	}
	if len(parseErrors) != 1 {
		t.Fatalf("parse errors = %v, want exactly the broken file", parseErrors)
	}
	pe := parseErrors[0]
	if !strings.HasSuffix(pe.File, "bad.md") {
		t.Errorf("file = %q, want the file that failed", pe.File)
	}
	if !strings.HasPrefix(pe.Message, "parsing: ") || !strings.Contains(pe.Message, "level-1 requirement") {
		t.Errorf("message = %q, want the parse failure without a repeated path", pe.Message)
	}
	if parseErrors.ExitCode() != 2 {
		t.Errorf("exit code = %d, want 2", parseErrors.ExitCode())
	}
	// The stream is still usable: the file that parsed contributed its facts and
	// its document, so the report shows what could be read.
	if facts == nil {
		t.Fatal("facts = nil, want the readable part of the tree")
	}
	if len(facts.Docs) != 1 {
		t.Fatalf("docs = %d, want the one document that still parses", len(facts.Docs))
	}
	var ids []string
	for _, file := range facts.Docs[0].Files {
		for _, req := range file.Reqs {
			ids = append(ids, req.ID)
		}
	}
	if len(ids) != 1 || ids[0] != "R-001" {
		t.Errorf("requirements = %v, want only R-001 from the file that parsed", ids)
	}
}

// TestDiscover_CollectsParseErrors pins the same contract on the content-tree
// path every listing and export reads: a file that does not parse is a collected
// failure and the documents around it still come back. The parsing file sorts
// first, because a document's title comes from its first file.
func TestDiscover_CollectsParseErrors(t *testing.T) {
	root := writeFactsSpec(t, `
req/schema.yaml:
  $schema: "https://json-schema.org/draft/2020-12/schema"
  type: object
req/a-good.md:
  # Good

  ## R-001: fine

  `+"```reqmd\nstatus: approved\n```\n"+`
req/b-bad.md:
  # Bad

  ## R-002: broken

  `+"```reqmd\nstatus: [unclosed\n```\n"+`
`)
	docs, err := Discover(root, ParseOptions{})
	var parseErrors ParseErrors
	if !errors.As(err, &parseErrors) {
		t.Fatalf("error = %v, want the collected parse errors", err)
	}
	if len(parseErrors) != 1 || !strings.HasSuffix(parseErrors[0].File, "b-bad.md") {
		t.Fatalf("parse errors = %v, want exactly the broken file", parseErrors)
	}
	if len(docs) != 1 {
		t.Fatalf("docs = %d, want the one document that still parses", len(docs))
	}
	var ids []string
	for _, node := range docs[0].Nodes {
		if node.ID != "" {
			ids = append(ids, node.ID)
		}
	}
	if len(ids) != 1 || ids[0] != "R-001" {
		t.Errorf("requirements = %v, want only R-001 from the file that parsed", ids)
	}
}

// TestFactsBudgetBlocksBeyondCap pins the byte bound of the streaming pool: a
// file holding the whole budget must block the next one until it releases, and
// a share larger than the budget must be clamped instead of deadlocking.
func TestFactsBudgetBlocksBeyondCap(t *testing.T) {
	budget := newFactsBudgetWithLimit(2)
	releaseAll := budget.acquire(4 * factsByteBudget) // clamped to the two tokens
	acquired := make(chan struct{})
	go func() {
		release := budget.acquire(factsByteToken)
		close(acquired)
		release()
	}()
	select {
	case <-acquired:
		t.Fatal("acquired past a fully held budget")
	case <-time.After(20 * time.Millisecond):
	}
	releaseAll()
	select {
	case <-acquired:
	case <-time.After(2 * time.Second):
		t.Fatal("budget stayed exhausted after the holder released")
	}
}

// TestFactsBudgetNoPartialDeadlock is the 1M-corpus regression: two workers
// whose shares together exceed the budget must not block each other forever.
// The channel-backed budget took its share token by token, so both held part of
// their share and neither could proceed - `check` hung instead of finishing.
func TestFactsBudgetNoPartialDeadlock(t *testing.T) {
	budget := newFactsBudgetWithLimit(4)
	releaseA := budget.acquire(3 * factsByteToken)

	acquired := make(chan struct{})
	go func() {
		release := budget.acquire(3 * factsByteToken) // 3+3 > 4: must wait for A
		close(acquired)
		release()
	}()
	select {
	case <-acquired:
		t.Fatal("second acquire went past the budget")
	case <-time.After(20 * time.Millisecond):
	}

	releaseA()
	select {
	case <-acquired:
	case <-time.After(2 * time.Second):
		t.Fatal("partial acquisition deadlocked the pool")
	}
}
