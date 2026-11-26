// Connected-topology benchmark corpus.
//
// Unlike the clones topology, which replicates a real spec tree, this
// generator builds a synthetic but fully connected V-model: one shared
// stakeholder layer, one shared system layer, and componentCount software/test
// component pairs beneath it. Every trace reference resolves, every requirement
// above the test layer has an inbound link, and ids/prefixes are unique, so
// check/export benchmarks measure traversal, not error reporting.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	topologyClones    = "clones"
	topologyConnected = "connected"

	// componentCount is how many software/test component pairs a connected
	// corpus has.
	componentCount = 20
	// softwareFilesPerDoc splits a component's software requirements over
	// several .md files so multi-file documents are exercised.
	softwareFilesPerDoc = 3
	// versionEvery gives every Nth requirement `version: 1`; the trace refs
	// pointing at it carry a matching ~1 pin, so ~1/3 of refs are pinned and
	// no pin is stale.
	versionEvery = 3
	// minConnectedReqs keeps every layer and every component non-empty.
	minConnectedReqs = componentCount * 10

	// ctrfBaseMS is a fixed epoch so a generated report is byte-identical
	// across runs.
	ctrfBaseMS = 1700000000000
)

// Layer shares of -totalreqs. The test layer takes the remainder (~32%), so
// the shared upper layers stay at ~18% of the corpus.
const (
	stakeholderShare = 10
	systemShare      = 8
	softwareShare    = 50
)

// connectedPlan is the requirement budget of a connected corpus.
type connectedPlan struct {
	Stakeholder int
	System      int
	Software    []int // requirements per component
	Tests       []int // requirements per component
}

func (p connectedPlan) softwareCount() int { return sum(p.Software) }
func (p connectedPlan) testCount() int     { return sum(p.Tests) }

func (p connectedPlan) reqCount() int {
	return p.Stakeholder + p.System + p.softwareCount() + p.testCount()
}

func sum(ns []int) int {
	total := 0
	for _, n := range ns {
		total += n
	}
	return total
}

// planConnected splits total into the V-model layers.
func planConnected(total int) connectedPlan {
	plan := connectedPlan{
		Stakeholder: total * stakeholderShare / 100,
		System:      total * systemShare / 100,
	}
	software := total * softwareShare / 100
	plan.Software = splitEven(software, componentCount)
	plan.Tests = splitEven(total-plan.Stakeholder-plan.System-software, componentCount)
	return plan
}

// splitEven divides n over k buckets, giving the first n%k buckets one extra.
func splitEven(n, k int) []int {
	out := make([]int, k)
	for i := range out {
		out[i] = n / k
		if i < n%k {
			out[i]++
		}
	}
	return out
}

// generatedReq is one requirement of a layer. Version is recorded here (as
// well as being written to the block) because a downstream trace ref needs it
// to decide whether it carries a ~1 pin.
type generatedReq struct {
	ID      string
	Title   string
	Attrs   []string // reqmd fields in schema order; trace is prepended
	Traces  []string
	Version bool
}

// generatedDoc is one document directory: schema.yaml plus its Markdown files.
type generatedDoc struct {
	Dir    string
	Schema string
	Files  []generatedFile
}

type generatedFile struct {
	Name string
	Body string
}

// writeConnected generates a connected corpus under dst and, when
// emitResults is set, a CTRF report covering the test layer there. It returns
// the requirement budget it generated.
func writeConnected(dst string, total int, emitResults string) (connectedPlan, error) {
	if total < minConnectedReqs {
		return connectedPlan{}, fmt.Errorf("-totalreqs %d is too small: need at least %d for %d components", total, minConnectedReqs, componentCount)
	}
	plan := planConnected(total)

	// Layer 1: stakeholder goals. The root layer traces to nothing.
	stakeholder := make([]generatedReq, plan.Stakeholder)
	for i := range stakeholder {
		stakeholder[i] = generatedReq{
			ID:      fmt.Sprintf("STK-%04d", i+1),
			Title:   fmt.Sprintf("Stakeholder goal %d", i+1),
			Attrs:   []string{"priority: " + priorities[i%len(priorities)]},
			Version: isVersioned(i + 1),
		}
	}

	// Layer 2: system requirements, each tracing to the stakeholder goals it
	// covers.
	system := make([]generatedReq, plan.System)
	for i := range system {
		system[i] = generatedReq{
			ID:      fmt.Sprintf("SYS-%04d", i+1),
			Title:   fmt.Sprintf("System requirement %d", i+1),
			Attrs:   []string{"priority: " + priorities[i%len(priorities)]},
			Version: isVersioned(i + 1),
		}
		for _, s := range coverUpstream(i, len(stakeholder), len(system)) {
			system[i].Traces = append(system[i].Traces, ref("stakeholder", stakeholder[s]))
		}
	}

	// Layer 3: software requirements, grouped per component.
	software := make([][]generatedReq, componentCount)
	flatSoftware := 0
	for c := range software {
		software[c] = make([]generatedReq, plan.Software[c])
		for i := range software[c] {
			variant := "[Base]"
			if i%2 == 1 {
				variant = "[Base, Premium]"
			}
			software[c][i] = generatedReq{
				ID:      fmt.Sprintf("SW-%03d-%04d", c+1, i+1),
				Title:   fmt.Sprintf("Component %03d software requirement %d", c+1, i+1),
				Attrs:   []string{"variant: " + variant},
				Version: isVersioned(i + 1),
			}
		}
		flatSoftware += len(software[c])
	}
	for flat := range flatSoftware {
		c, i := componentOf(plan.Software, flat)
		for _, s := range coverUpstream(flat, len(system), flatSoftware) {
			software[c][i].Traces = append(software[c][i].Traces, ref("system", system[s]))
		}
	}

	// Layer 4: test specifications, one document per component, tracing to the
	// software requirements they cover (so every software req has an inbound).
	softwareRefs := make([]string, 0, flatSoftware)
	for c := range software {
		docID := softwareDocID(c)
		for _, req := range software[c] {
			softwareRefs = append(softwareRefs, ref(docID, req))
		}
	}
	tests := make([][]generatedReq, componentCount)
	flatTests := 0
	for c := range tests {
		tests[c] = make([]generatedReq, plan.Tests[c])
		for i := range tests[c] {
			verify, testType := "Test", "unit"
			if i%5 == 0 {
				verify = "Review"
			}
			if i%2 == 1 {
				testType = "integration"
			}
			tests[c][i] = generatedReq{
				ID:    fmt.Sprintf("TST-%03d-%04d", c+1, i+1),
				Title: fmt.Sprintf("Component %03d test %d", c+1, i+1),
				// disposition is required by mandatory-disposition.
				Attrs:   []string{"verify: " + verify, "test-type: " + testType, "disposition: implemented"},
				Version: isVersioned(i + 1),
			}
		}
		flatTests += len(tests[c])
	}
	for flat := range flatTests {
		c, i := componentOf(plan.Tests, flat)
		for _, s := range coverUpstream(flat, len(softwareRefs), flatTests) {
			tests[c][i].Traces = append(tests[c][i].Traces, softwareRefs[s])
		}
	}

	docs := []generatedDoc{
		{Dir: "01-stakeholder", Schema: stakeholderSchema,
			Files: renderReqs("Bench Stakeholder Goals", stakeholder, []string{"goals.md"})},
		{Dir: "02-system", Schema: systemSchema,
			Files: renderReqs("Bench System Requirements", system, []string{"features.md"})},
	}
	softwareFiles := []string{"requirements-a.md", "requirements-b.md", "requirements-c.md"}[:softwareFilesPerDoc]
	for c := range software {
		docs = append(docs, generatedDoc{
			Dir:    fmt.Sprintf("03-software/comp-%03d", c+1),
			Schema: softwareSchema(c + 1),
			Files:  renderReqs(fmt.Sprintf("Bench Software Components %03d", c+1), software[c], softwareFiles),
		})
	}
	for c := range tests {
		docs = append(docs, generatedDoc{
			Dir:    fmt.Sprintf("04-tests/comp-%03d", c+1),
			Schema: testSchema(c + 1),
			Files:  renderReqs(fmt.Sprintf("Bench Test Specifications %03d", c+1), tests[c], []string{"specs.md"}),
		})
	}

	for _, doc := range docs {
		if err := writeDoc(dst, doc); err != nil {
			return plan, err
		}
	}

	if emitResults != "" {
		ids := make([]string, 0, flatTests)
		for c := range tests {
			for _, req := range tests[c] {
				ids = append(ids, req.ID)
			}
		}
		if err := writeCTRFResults(emitResults, ids); err != nil {
			return plan, err
		}
	}
	return plan, nil
}

func softwareDocID(component int) string {
	return fmt.Sprintf("software-comp-%03d", component+1)
}

// componentOf maps a flat requirement index back to (component, index within
// component) for a per-component split.
func componentOf(perComponent []int, flat int) (component, index int) {
	for c, n := range perComponent {
		if flat < n {
			return c, flat
		}
		flat -= n
	}
	return len(perComponent) - 1, perComponent[len(perComponent)-1] - 1
}

// coverUpstream returns the upstream indexes the i-th of `downstream`
// requirements traces to: its contiguous share of the `upstream` range.
// Every downstream requirement therefore has at least one outbound trace and
// every upstream requirement has at least one inbound trace, in both
// directions of fan-out — which is what keeps the corpus coverage-clean.
func coverUpstream(i, upstream, downstream int) []int {
	start, end := i*upstream/downstream, (i+1)*upstream/downstream
	if end <= start {
		end = start + 1
	}
	out := make([]int, 0, end-start)
	for k := start; k < end; k++ {
		out = append(out, k)
	}
	return out
}

var priorities = []string{"Critical", "High", "Medium"}

// isVersioned reports whether the n-th (1-based) requirement of a layer
// declares `version: 1`.
func isVersioned(n int) bool { return n%versionEvery == 0 }

// ref renders the qualified trace reference to an upstream requirement, with a
// ~1 pin when that requirement is versioned so the pin is current.
func ref(docID string, upstream generatedReq) string {
	if upstream.Version {
		return docID + "/" + upstream.ID + "~1"
	}
	return docID + "/" + upstream.ID
}

// renderReqs splits reqs over len(fileNames) Markdown files; the document title
// goes into the first file.
func renderReqs(title string, reqs []generatedReq, fileNames []string) []generatedFile {
	if len(reqs) < len(fileNames) {
		fileNames = fileNames[:len(reqs)]
	}
	blocks := make([]string, len(reqs))
	for i, req := range reqs {
		blocks[i] = renderReq(req)
	}
	files := make([]generatedFile, len(fileNames))
	for f, name := range fileNames {
		var b strings.Builder
		if f == 0 {
			fmt.Fprintf(&b, "# %s\n\n", title)
		}
		start, end := f*len(reqs)/len(fileNames), (f+1)*len(reqs)/len(fileNames)
		for _, block := range blocks[start:end] {
			b.WriteString(block)
		}
		files[f] = generatedFile{Name: name, Body: b.String()}
	}
	return files
}

// renderReq renders one requirement in the layout reqmd expects: the reqmd
// block directly after the heading (a prose gap would make it a section), then
// a body with a rationale line.
func renderReq(req generatedReq) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s: %s\n%s\n", req.ID, req.Title, attrFenceAlt)
	if len(req.Traces) > 0 {
		fmt.Fprintf(&b, "trace: [%s]\n", strings.Join(req.Traces, ", "))
	}
	for _, attr := range req.Attrs {
		b.WriteString(attr)
		b.WriteByte('\n')
	}
	if req.Version {
		b.WriteString("version: 1\n")
	}
	fmt.Fprintf(&b, "```\nThe requirement %s states a single observable behaviour, with `inline code`, an [example link](https://example.com/%s), and enough prose that Markdown parsing costs what it costs in a hand-written spec.\n\nIt holds for every supported variant and is verified by at least one downstream measure.\n\n*Rationale:* %s exists to satisfy the upstream requirement it traces to.\n\n",
		req.ID, strings.ToLower(req.ID), req.ID)
	return b.String()
}

// writeDoc writes one document directory. Generated corpora are private to the
// exporting user.
func writeDoc(root string, doc generatedDoc) error {
	dir := filepath.Join(root, doc.Dir)
	if err := os.MkdirAll(dir, outputDirPerm); err != nil {
		return fmt.Errorf("creating %s: %w", dir, err)
	}
	files := append([]generatedFile{{Name: "schema.yaml", Body: doc.Schema}}, doc.Files...)
	for _, f := range files {
		p := filepath.Join(dir, f.Name)
		if err := os.WriteFile(p, []byte(f.Body), outputFilePerm); err != nil {
			return fmt.Errorf("writing %s: %w", p, err)
		}
	}
	return nil
}

// CTRF report subset. Only the fields reqmd's loader reads are meaningful;
// `extra.x-reqmd.id` binds a test to the measure it verifies
// (internal/verify/ctrf.go).
type ctrfReport struct {
	Results ctrfResults `json:"results"`
}

type ctrfResults struct {
	Tool    ctrfTool    `json:"tool"`
	Summary ctrfSummary `json:"summary"`
	Tests   []ctrfTest  `json:"tests"`
}

type ctrfTool struct {
	Name string `json:"name"`
}

type ctrfSummary struct {
	Start   int64 `json:"start"`
	Stop    int64 `json:"stop"`
	Tests   int   `json:"tests"`
	Passed  int   `json:"passed"`
	Failed  int   `json:"failed"`
	Skipped int   `json:"skipped"`
	Pending int   `json:"pending"`
	Other   int   `json:"other"`
}

type ctrfTest struct {
	Extra    map[string]any `json:"extra"`
	Name     string         `json:"name"`
	Status   string         `json:"status"`
	Start    int64          `json:"start"`
	Stop     int64          `json:"stop"`
	Duration int64          `json:"duration"`
	Flaky    bool           `json:"flaky"`
}

// writeCTRFResults writes one passing test per measure ID, with deterministic
// millisecond timings.
func writeCTRFResults(path string, measureIDs []string) error {
	report := ctrfReport{Results: ctrfResults{
		Tool:  ctrfTool{Name: "reqmd-bench-gen"},
		Tests: make([]ctrfTest, 0, len(measureIDs)),
	}}
	clock := int64(ctrfBaseMS)
	for i, id := range measureIDs {
		duration := int64(4 + (i*37)%480)
		report.Results.Tests = append(report.Results.Tests, ctrfTest{
			Name:     "Test" + strings.ReplaceAll(id, "-", "_"),
			Status:   "passed",
			Duration: duration,
			Start:    clock,
			Stop:     clock + duration,
			Extra:    map[string]any{"x-reqmd": map[string]string{"id": id}},
		})
		clock += duration + 1
	}
	summary := &report.Results.Summary
	summary.Tests = len(report.Results.Tests)
	summary.Passed = summary.Tests
	summary.Start = ctrfBaseMS
	summary.Stop = clock

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding CTRF report: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), outputDirPerm); err != nil {
		return fmt.Errorf("creating %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, append(data, '\n'), outputFilePerm); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

const stakeholderSchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "bench-stakeholder-goals"
title: "Bench Stakeholder Goals"
type: object
required:
  - priority
properties:
  priority:
    type: string
    enum: [Critical, High, Medium]
additionalProperties: false

x-reqmd:
  level: stakeholder-needs
  document-id: stakeholder
  id-prefix: STK-
`

const systemSchema = `$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "bench-system-requirements"
title: "Bench System Requirements"
type: object
required:
  - priority
properties:
  priority:
    type: string
    enum: [Critical, High, Medium]
additionalProperties: false

x-reqmd:
  level: system-requirements
  document-id: system
  id-prefix: SYS-
  upstream:
    sources:
      - ../01-stakeholder/
  requires-trace-from: [software-requirements]
`

// softwareSchema and testSchema render a component's schema; {comp} is the
// zero-padded component number.
func softwareSchema(component int) string {
	return strings.ReplaceAll(softwareSchemaTemplate, "{comp}", fmt.Sprintf("%03d", component))
}

func testSchema(component int) string {
	return strings.ReplaceAll(testSchemaTemplate, "{comp}", fmt.Sprintf("%03d", component))
}

const softwareSchemaTemplate = `$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "bench-software-{comp}"
title: "Bench Software Components {comp}"
type: object
required:
  - variant
properties:
  variant:
    type: array
    items:
      type: string
      enum: [Base, Premium]
additionalProperties: false

x-reqmd:
  level: software-requirements
  document-id: software-comp-{comp}
  id-prefix: SW-{comp}-
  upstream:
    sources:
      - ../../02-system/
  requires-trace-from: [test-specs]
`

const testSchemaTemplate = `$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "bench-tests-{comp}"
title: "Bench Test Specifications {comp}"
type: object
required:
  - verify
  - test-type
properties:
  verify:
    type: string
    enum: [Test, Review]
  test-type:
    type: string
    enum: [unit, integration]
additionalProperties: false

x-reqmd:
  level: test-specs
  document-id: tests-comp-{comp}
  id-prefix: TST-{comp}-
  mandatory-disposition: true
  upstream:
    sources:
      - ../../03-software/comp-{comp}/
`
