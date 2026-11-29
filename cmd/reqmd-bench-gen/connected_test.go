package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
)

// TestPlanConnectedSplitsTotalExactly guards the layer budget: the corpus must
// hit -totalreqs exactly, with the shared upper layers at ~15-20% of it.
func TestPlanConnectedSplitsTotalExactly(t *testing.T) {
	for _, total := range []int{400, 12345, 20000} {
		plan := planConnected(total, componentCount)
		if got := plan.reqCount(); got != total {
			t.Errorf("planConnected(%d).reqCount() = %d", total, got)
		}
		upper := plan.Stakeholder + plan.System
		if share := upper * 100 / total; share < 15 || share > 20 {
			t.Errorf("planConnected(%d): upper layers are %d%% of the corpus, want 15-20%%", total, share)
		}
		for c, n := range plan.Software {
			if n == 0 || plan.Tests[c] == 0 {
				t.Errorf("planConnected(%d): component %d has %d software / %d test reqs", total, c+1, n, plan.Tests[c])
			}
		}
	}
}

func TestWriteConnectedRejectsTinyTotal(t *testing.T) {
	if _, err := writeConnected(t.TempDir(), connectedOptions{Total: minConnectedReqs - 1}); err == nil {
		t.Fatal("writeConnected accepted a total too small for every component")
	}
}

// TestWriteConnectedCorpus asserts the structural soundness the connected
// topology promises: the layout, unique IDs, resolvable qualified traces,
// current version pins, required attributes, in/out connectivity above the
// leaf layer, and a CTRF report covering the test layer one-to-one.
func TestWriteConnectedCorpus(t *testing.T) {
	const total = 400
	dst := t.TempDir()
	resultsPath := filepath.Join(t.TempDir(), "nested", "bench.ctrf.json")

	plan, err := writeConnected(dst, connectedOptions{Total: total, Results: resultsPath})
	if err != nil {
		t.Fatalf("writeConnected: %v", err)
	}

	// Layout: shared upper layers plus one software/test pair per component,
	// where the software document spans several .md files.
	for _, dir := range []string{"01-stakeholder", "02-system"} {
		assertSchemaDoc(t, filepath.Join(dst, dir))
	}
	for c := 1; c <= componentCount; c++ {
		softwareDir := filepath.Join(dst, fmt.Sprintf("03-software/comp-%03d", c))
		assertSchemaDoc(t, softwareDir)
		md, globErr := filepath.Glob(filepath.Join(softwareDir, "*.md"))
		if globErr != nil {
			t.Fatalf("globbing %s: %v", softwareDir, globErr)
		}
		want := min(softwareFilesPerDoc, plan.Software[c-1])
		if len(md) != want {
			t.Errorf("%s: %d .md files, want %d", softwareDir, len(md), want)
		}
		assertSchemaDoc(t, filepath.Join(dst, fmt.Sprintf("04-tests/comp-%03d", c)))
	}

	corpus := readCorpus(t, dst)
	if got := len(corpus.reqs); got != plan.reqCount() {
		t.Fatalf("generated %d requirements, plan says %d", got, plan.reqCount())
	}
	if drift := len(corpus.reqs) - total; drift*100/total > 5 || -drift*100/total > 5 {
		t.Errorf("generated %d requirements, want %d +/-5%%", len(corpus.reqs), total)
	}
	for c := 1; c <= componentCount; c++ {
		if got := len(corpus.reqsByDir[filepath.Join(dst, fmt.Sprintf("03-software/comp-%03d", c))]); got != plan.Software[c-1] {
			t.Errorf("component %d: %d software requirements, plan says %d", c, got, plan.Software[c-1])
		}
	}

	checkConnectedCorpus(t, corpus)

	// CTRF: one passing test per test-layer requirement.
	testIDs := make(map[string]bool)
	for _, req := range corpus.reqs {
		if strings.HasPrefix(corpus.docIDs[req.dir], "tests-comp-") {
			testIDs[req.id] = true
		}
	}
	assertCTRFResults(t, resultsPath, testIDs)
}

// TestRunClonesRewritesCopy pins the clones topology, which now runs behind the
// -topology dispatch: each copy still gets its own tag on IDs and id-prefix.
func TestRunClonesRewritesCopy(t *testing.T) {
	src := t.TempDir()
	docDir := filepath.Join(src, "doc")
	if err := os.MkdirAll(docDir, 0o750); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(docDir, "schema.yaml"), "x-reqmd:\n  document-id: doc\n  id-prefix: SYS-\n")
	writeFile(t, filepath.Join(docDir, "a.md"), "## SYS-001: root\n```reqmd\npriority: High\n```\n\n"+
		"## SYS-002: child\n```reqmd\ntrace: [SYS-001]\n```\n")

	dst := t.TempDir()
	runClones(src, dst, 2, 0)

	for _, tag := range []string{"T00", "T01"} {
		copyDir := filepath.Join(dst, "spec_"+tag)
		if body := readFile(t, filepath.Join(copyDir, "doc", "schema.yaml")); !strings.Contains(body, "id-prefix: "+tag+"-SYS-") {
			t.Errorf("%s: id-prefix not tagged: %q", tag, body)
		}
		body := readFile(t, filepath.Join(copyDir, "doc", "a.md"))
		for _, want := range []string{"## " + tag + "-SYS-001: root", "## " + tag + "-SYS-002: child", "trace: [" + tag + "-SYS-001]"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: generated %q missing %q", tag, body, want)
			}
		}
	}
}

func assertSchemaDoc(t *testing.T, dir string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, "schema.yaml")); err != nil {
		t.Errorf("%s: no schema.yaml: %v", dir, err)
	}
}

// corpusReq is one requirement as reqmd would read it from the generated tree.
type corpusReq struct {
	id     string
	title  string
	file   string
	dir    string
	traces []string
	fields map[string]string
}

// generatedCorpus is a structural view of a generated tree.
type generatedCorpus struct {
	reqs      map[string]*corpusReq // by requirement ID
	reqsByDir map[string][]string   // document dir → IDs in document order
	docIDs    map[string]string     // document dir → document-id
	docDirs   map[string]string     // document-id → document dir
}

func readCorpus(t *testing.T, root string) *generatedCorpus {
	t.Helper()
	corpus := &generatedCorpus{
		reqs:      map[string]*corpusReq{},
		reqsByDir: map[string][]string{},
		docIDs:    map[string]string{},
		docDirs:   map[string]string{},
	}
	var markdown []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Base(p) == "schema.yaml" {
			id := yamlScalar(readFile(t, p), "document-id")
			if id == "" {
				t.Errorf("%s: no document-id", p)
				return nil
			}
			corpus.docIDs[filepath.Dir(p)] = id
			corpus.docDirs[id] = filepath.Dir(p)
			return nil
		}
		if strings.HasSuffix(p, ".md") {
			markdown = append(markdown, p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", root, err)
	}
	sort.Strings(markdown)
	for _, p := range markdown {
		parseReqFile(t, p, corpus)
	}
	return corpus
}

// parseReqFile reads requirement headings and their reqmd block. It is
// deliberately strict: a generated file that does not follow the layout reqmd
// expects (block directly after the heading) fails here.
func parseReqFile(t *testing.T, path string, corpus *generatedCorpus) {
	t.Helper()
	var cur *corpusReq
	inBlock := false
	for _, line := range strings.Split(readFile(t, path), "\n") {
		if strings.HasPrefix(line, "## ") {
			id, title, ok := strings.Cut(strings.TrimPrefix(line, "## "), ": ")
			if !ok {
				t.Fatalf("%s: requirement heading without title: %q", path, line)
			}
			if _, dup := corpus.reqs[id]; dup {
				t.Fatalf("%s: duplicate requirement ID %q", path, id)
			}
			dir := filepath.Dir(path)
			cur = &corpusReq{id: id, title: title, file: path, dir: dir, fields: map[string]string{}}
			corpus.reqs[id] = cur
			corpus.reqsByDir[dir] = append(corpus.reqsByDir[dir], id)
			continue
		}
		if cur == nil {
			continue
		}
		switch {
		case strings.HasPrefix(line, "```"):
			inBlock = !inBlock && strings.HasSuffix(line, "reqmd")
		case inBlock:
			key, value, ok := strings.Cut(line, ": ")
			if !ok {
				continue
			}
			if key == "trace" {
				cur.traces = flowList(value)
				continue
			}
			cur.fields[key] = value
		}
	}
}

// checkConnectedCorpus asserts trace resolution, connectivity, required
// attributes and current version pins for a whole generated corpus.
func checkConnectedCorpus(t *testing.T, corpus *generatedCorpus) {
	t.Helper()
	inbound := make(map[string]int, len(corpus.reqs))
	pinned, refs := 0, 0

	ids := make([]string, 0, len(corpus.reqs))
	for id := range corpus.reqs {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	for _, id := range ids {
		req := corpus.reqs[id]
		docID := corpus.docIDs[req.dir]
		required, known := requiredAttrs(docID)
		if !known {
			t.Errorf("%s: unknown document-id %q", id, docID)
		}
		for _, attr := range required {
			if req.fields[attr] == "" {
				t.Errorf("%s: required attribute %q missing (block: %v)", id, attr, req.fields)
			}
		}
		for _, ref := range req.traces {
			refs++
			if strings.Contains(ref, "~") {
				pinned++
			}
			checkTraceRef(t, corpus, req, ref)
			inbound[bareID(ref)]++
		}
	}

	// Connectivity: every requirement above the leaf layer traces up and is
	// traced to; the leaf layer only traces up.
	for _, id := range ids {
		req := corpus.reqs[id]
		docID := corpus.docIDs[req.dir]
		switch {
		case docID == "stakeholder":
			if len(req.traces) != 0 {
				t.Errorf("%s: root requirement has outbound traces %v", id, req.traces)
			}
		case strings.HasPrefix(docID, "tests-comp-"):
			if len(req.traces) == 0 {
				t.Errorf("%s: leaf requirement has no outbound trace", id)
			}
		default:
			if len(req.traces) == 0 {
				t.Errorf("%s: no outbound trace", id)
			}
			if inbound[id] == 0 {
				t.Errorf("%s: no inbound trace", id)
			}
		}
	}

	// ~1/3 of the requirements are versioned, so ~1/3 of the refs are pinned.
	if share := pinned * 100 / refs; share < 25 || share > 40 {
		t.Errorf("%d of %d trace refs carry a version pin (%d%%), want ~30%%", pinned, refs, share)
	}
}

// requiredAttrs returns the schema-required attributes of a layer.
func requiredAttrs(docID string) ([]string, bool) {
	switch {
	case docID == "stakeholder" || docID == "system":
		return []string{"priority"}, true
	case strings.HasPrefix(docID, "software-comp-"):
		return []string{"variant"}, true
	case strings.HasPrefix(docID, "tests-comp-"):
		return []string{"verify", "test-type", "disposition"}, true
	}
	return nil, false
}

// checkTraceRef asserts a trace ref resolves to a requirement in the document
// its qualified prefix names, and that its pin is current.
func checkTraceRef(t *testing.T, corpus *generatedCorpus, from *corpusReq, ref string) {
	t.Helper()
	docID, id, pin := splitRef(ref)
	target, ok := corpus.reqs[id]
	if !ok {
		t.Errorf("%s: trace ref %q does not resolve", from.id, ref)
		return
	}
	if docID != "" {
		dir, known := corpus.docDirs[docID]
		if !known {
			t.Errorf("%s: trace ref %q names unknown document-id", from.id, ref)
			return
		}
		if target.dir != dir {
			t.Errorf("%s: trace ref %q resolves to %s, not to document %q", from.id, ref, target.dir, docID)
		}
	}
	if pin != 0 && target.fields["version"] != strconv.Itoa(pin) {
		t.Errorf("%s: trace ref %q pins %d but the target is at version %q", from.id, ref, pin, target.fields["version"])
	}
}

func assertCTRFResults(t *testing.T, path string, wantIDs map[string]bool) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading CTRF report: %v", err)
	}
	if !strings.Contains(string(data), `"results"`) {
		t.Fatalf("CTRF report has no top-level results object:\n%s", data)
	}
	var report ctrfReport
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatalf("parsing CTRF report: %v", err)
	}
	if len(report.Results.Tests) != len(wantIDs) {
		t.Fatalf("CTRF report has %d tests, want one per test-layer requirement (%d)", len(report.Results.Tests), len(wantIDs))
	}
	if report.Results.Summary.Tests != len(wantIDs) || report.Results.Summary.Passed != len(wantIDs) {
		t.Errorf("CTRF summary = %+v, want %d passing tests", report.Results.Summary, len(wantIDs))
	}
	for _, test := range report.Results.Tests {
		if test.Status != "passed" {
			t.Errorf("CTRF test %q is %q, want passed", test.Name, test.Status)
		}
		if test.Duration <= 0 || test.Stop <= test.Start {
			t.Errorf("CTRF test %q has unrealistic timing start=%d stop=%d duration=%d", test.Name, test.Start, test.Stop, test.Duration)
		}
		binding, ok := test.Extra["x-reqmd"].(map[string]any)
		if !ok {
			t.Fatalf("CTRF test %q has no extra.x-reqmd binding: %v", test.Name, test.Extra)
		}
		id, _ := binding["id"].(string)
		if !wantIDs[id] {
			t.Errorf("CTRF test %q binds id %q, which is not a test-layer requirement", test.Name, id)
		}
		delete(wantIDs, id)
	}
	if len(wantIDs) != 0 {
		t.Errorf("test-layer requirements without a CTRF result: %v", wantIDs)
	}
}

// splitRef splits "doc-id/ID~N" into its document-id (empty for an unqualified
// ref), its bare ID and its pin (0 when unpinned).
func splitRef(ref string) (docID, id string, pin int) {
	ref, pinText, hasPin := strings.Cut(ref, "~")
	if hasPin {
		pin, _ = strconv.Atoi(pinText)
	}
	docID, id, _ = strings.Cut(ref, "/")
	if id == "" {
		id, docID = docID, ""
	}
	return docID, id, pin
}

func bareID(ref string) string {
	_, id, _ := splitRef(ref)
	return id
}

// flowList parses a YAML flow sequence value like "[A, B]".
func flowList(value string) []string {
	value = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(value), "["), "]")
	if value == "" {
		return nil
	}
	return strings.Split(value, ", ")
}

// yamlScalar returns the value of a top-level-or-nested `key: value` line.
func yamlScalar(body, key string) string {
	for _, line := range strings.Split(body, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), key+": "); ok {
			return rest
		}
	}
	return ""
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(body)
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), outputFilePerm); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

// TestWriteConnectedIsDeterministic guards reproducible corpora: two runs must
// produce byte-identical trees and CTRF reports.
func TestWriteConnectedIsDeterministic(t *testing.T) {
	resultsA := filepath.Join(t.TempDir(), "a.ctrf.json")
	resultsB := filepath.Join(t.TempDir(), "b.ctrf.json")
	dstA, dstB := t.TempDir(), t.TempDir()
	if _, err := writeConnected(dstA, connectedOptions{Total: 400, Results: resultsA}); err != nil {
		t.Fatalf("first run: %v", err)
	}
	if _, err := writeConnected(dstB, connectedOptions{Total: 400, Results: resultsB}); err != nil {
		t.Fatalf("second run: %v", err)
	}
	filesA, filesB := listFiles(t, dstA), listFiles(t, dstB)
	if strings.Join(filesA, "\n") != strings.Join(filesB, "\n") {
		t.Fatalf("file lists differ:\n%v\n%v", filesA, filesB)
	}
	for _, rel := range filesA {
		if a, b := readFile(t, filepath.Join(dstA, rel)), readFile(t, filepath.Join(dstB, rel)); a != b {
			t.Errorf("%s differs between runs", rel)
		}
	}
	if readFile(t, resultsA) != readFile(t, resultsB) {
		t.Error("CTRF report differs between runs")
	}
}

// listFiles returns every file under root as a slash path relative to root.
func listFiles(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return relErr
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", root, err)
	}
	sort.Strings(out)
	return out
}

// TestConnectedOptionsDefaults pins the zero options to the historical layout:
// every new option must be inert unless it is set, or the corpora the earlier
// bench results were captured against silently change.
func TestConnectedOptionsDefaults(t *testing.T) {
	var o connectedOptions
	if got := o.components(); got != componentCount {
		t.Errorf("components() = %d, want %d", got, componentCount)
	}
	if got, want := o.softwareDir(0), "03-software/comp-001"; got != want {
		t.Errorf("softwareDir(0) = %q, want %q", got, want)
	}
	if got, want := o.testDir(19), "04-tests/comp-020"; got != want {
		t.Errorf("testDir(19) = %q, want %q", got, want)
	}
	if got := o.fileNames("goals.md"); len(got) != 1 || got[0] != "goals.md" {
		t.Errorf("fileNames(goals.md) = %v, want the default name", got)
	}
	if got := o.renderReq(0, generatedReq{ID: "SYS-001", Title: "t"}); strings.Contains(got, "reqmd-suppress") || strings.Contains(got, "Verification notes") {
		t.Errorf("default renderReq carries prose:\n%s", got)
	}
}

// TestWriteConnectedFilesPerDoc asserts -files-per-doc splits every document's
// requirements over that many .md files without changing the requirement budget.
func TestWriteConnectedFilesPerDoc(t *testing.T) {
	const total, perDoc = 6000, 4
	opts := connectedOptions{Total: total, Docs: 20, FilesPerDoc: perDoc}
	dst := t.TempDir()
	plan, err := writeConnected(dst, opts)
	if err != nil {
		t.Fatalf("writeConnected: %v", err)
	}

	var mdFiles int
	err = filepath.WalkDir(dst, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return walkErr
		}
		mdFiles++
		if name := filepath.Base(p); !strings.HasPrefix(name, "part-") {
			t.Errorf("%s: file name is not a numbered part", p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", dst, err)
	}
	// 20 document dirs (2 shared + 9 component pairs) times 4 files.
	if want := 20 * perDoc; mdFiles != want {
		t.Errorf("%d .md files, want %d", mdFiles, want)
	}

	docs, err := parser.Discover(dst, parser.ParseOptions{})
	if err != nil {
		t.Fatalf("parser.Discover: %v", err)
	}
	reqs := 0
	for _, doc := range docs {
		reqs += len(doc.Requirements())
	}
	if reqs != plan.reqCount() {
		t.Errorf("%d requirements parsed, plan says %d", reqs, plan.reqCount())
	}
}

// TestWriteConnectedCollidingLeaves asserts -collide-leaf nests every document
// under a layer-shared leaf name while its upstream sources still resolve — the
// failure mode is a relative source depth that no longer reaches the parent
// document, which silently disables the boundary and coverage checks.
func TestWriteConnectedCollidingLeaves(t *testing.T) {
	dst := t.TempDir()
	opts := connectedOptions{Total: 6000, Docs: 20, CollideLeaf: true}
	if _, err := writeConnected(dst, opts); err != nil {
		t.Fatalf("writeConnected: %v", err)
	}

	docs, err := parser.Discover(dst, parser.ParseOptions{})
	if err != nil {
		t.Fatalf("parser.Discover: %v", err)
	}
	leaves := map[string]int{}
	for _, doc := range docs {
		leaves[filepath.Base(doc.Path)]++
	}
	// Every component's software and test document share their leaf name, and
	// nothing else collides.
	if leaves["spec"] != opts.components() || leaves["tests"] != opts.components() || len(leaves) != 4 {
		t.Errorf("document leaf names = %v, want %d colliding spec and tests leaves", leaves, opts.components())
	}

	// Boundary inference is what a wrong relative source depth breaks: the
	// shared upper documents stay connected, software is referenced by its test
	// document, and the test documents stay leaves.
	want := map[string]model.DocBoundary{
		"01-stakeholder": {IsRoot: true},
		"02-system":      {},
	}
	for c := range opts.components() {
		want[opts.softwareDir(c)] = model.DocBoundary{}
		want[opts.testDir(c)] = model.DocBoundary{IsLeaf: true}
	}
	boundaries := model.ComputeDocBoundaries(docs)
	for _, doc := range docs {
		rel, relErr := filepath.Rel(dst, doc.Path)
		if relErr != nil {
			t.Fatal(relErr)
		}
		if got, wantB := boundaries[doc.Path], want[rel]; got != wantB {
			t.Errorf("%s: boundary = %+v, want %+v (upstream sources do not resolve)", rel, got, wantB)
		}
	}
}

// TestWriteConnectedProse asserts -prose emits the Markdown constructs the
// corpus exists to exercise, and that reqmd still reads exactly the planned
// requirements from it: prose must never turn a requirement into a section.
func TestWriteConnectedProse(t *testing.T) {
	dst := t.TempDir()
	opts := connectedOptions{Total: 6000, Docs: 20, FilesPerDoc: 2, Prose: true}
	plan, err := writeConnected(dst, opts)
	if err != nil {
		t.Fatalf("writeConnected: %v", err)
	}

	docs, err := parser.Discover(dst, parser.ParseOptions{})
	if err != nil {
		t.Fatalf("parser.Discover: %v", err)
	}
	reqs := 0
	for _, doc := range docs {
		reqs += len(doc.Requirements())
	}
	if reqs != plan.reqCount() {
		t.Errorf("%d requirements parsed from the prose corpus, plan says %d", reqs, plan.reqCount())
	}

	// The lazy continuation is opt-in: -prose must stay claimable by the fast
	// scanner, or the fallback rate measures this fixture instead of real prose.
	stress := t.TempDir()
	stressOpts := opts
	stressOpts.ProseStress = true
	if _, err := writeConnected(stress, stressOpts); err != nil {
		t.Fatalf("writeConnected(stress): %v", err)
	}
	stressBody := readFile(t, filepath.Join(stress, opts.softwareDir(0), "part-002.md"))
	if !strings.Contains(stressBody, "> A lazy continuation") {
		t.Error("stress corpus is missing the lazy continuation it exists to exercise")
	}
	// The fixture's whole point is that the scanner's claim rate measures real
	// prose: assert it directly, or someone can add a declining construct to
	// proseChunk and silently turn the corpus into a 100 % fallback fixture.
	defaultSrc := []byte(readFile(t, filepath.Join(dst, opts.softwareDir(0), "part-002.md")))
	if _, claimed := parser.Scan(defaultSrc, parser.ScanOptions{}); !claimed {
		t.Error("-prose corpus is not claimable by the fast scanner; it cannot measure a fallback regression")
	}
	stressSrc := []byte(stressBody)
	if _, claimed := parser.Scan(stressSrc, parser.ScanOptions{}); claimed {
		t.Error("-prose-stress corpus must be declined by the fast scanner; the fallback path is unexercised otherwise")
	}

	body := readFile(t, filepath.Join(dst, opts.softwareDir(0), "part-002.md"))
	for _, want := range []string{
		"````text\n```go\n",           // nested backtick fence
		"~~~~~text\n~~~\n",            // nested tilde fence
		"    $ reqmd check spec/\n",   // indented code block
		"- first bullet",              // list
		"> A blockquote whose marker", // claimable blockquote
		"Verification notes\n------",  // Setext heading
		"<!--\n## NOT-A-REQ",          // HTML comment containing a heading
		"reqmd-suppress: [version-pin]",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing prose construct %q", "part-002.md", want)
		}
	}
}
