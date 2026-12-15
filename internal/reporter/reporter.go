// Package reporter formats reqmd validation results, per-document
// listings, and statistics as human-readable text or JSON.
package reporter

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
)

// ValidationError describes a single requirement that failed validation.
type ValidationError struct {
	File    string
	ReqID   string
	Message string
	// Line is the 1-based line of the failing requirement's heading in File, 0
	// when the parser could not locate it.
	Line int
}

// ParseError describes a structural problem (file unreadable, bad YAML, etc.).
type ParseError struct {
	File    string
	Message string
}

// ExitCodeError wraps a desired process exit code so that main.go
// can set exit code via cobra error handling instead of os.Exit in command handlers.
type ExitCodeError struct {
	Code int
}

func (e *ExitCodeError) Error() string {
	return fmt.Sprintf("reqmd exited with code %d", e.Code)
}

// ExitCode returns the process exit code this error carries.
func (e *ExitCodeError) ExitCode() int { return e.Code }

// DocHeader holds per-document metadata for the validate output header.
type DocHeader struct {
	Path     string
	Title    string
	ReqIDs   []string
	ReqCount int
	// Unvalidated records that the document's schema failed to compile. Its
	// requirements were never validated, so they are listed with no validity
	// claim and are counted in neither the summary total nor valid/invalid.
	Unvalidated bool
}

// Report holds all results from a validation run.
type Report struct {
	valErrorsByReq   map[string][]ValidationError
	graphChecksByReq map[string][]graph.CheckResult
	Filter           string
	ValErrors        []ValidationError
	ParseErrors      []ParseError
	GraphChecks      []graph.CheckResult
	DocHeaders       []DocHeader
	TotalReqs        int
	// Strict promotes any WARNING-level finding to a failing exit code.
	// BROKEN references and missing coverage stay WARNING by default so
	// work-in-progress authoring does not fail; CI opts in to strict.
	Strict bool
}

// NewIndex populates the pre-indexed maps from the flat slices.
// Bucketing by reqID makes the per-reqID lookups in Format()/FormatJSON() O(1)
// instead of scanning all errors/checks per requirement.
func (r *Report) NewIndex() {
	r.valErrorsByReq = make(map[string][]ValidationError)
	for _, ve := range r.ValErrors {
		r.valErrorsByReq[ve.ReqID] = append(r.valErrorsByReq[ve.ReqID], ve)
	}
	r.graphChecksByReq = make(map[string][]graph.CheckResult)
	for _, gc := range r.GraphChecks {
		r.graphChecksByReq[gc.ReqID] = append(r.graphChecksByReq[gc.ReqID], gc)
	}
}

// ExitCode returns the appropriate exit code per the spec:
//
//	0 = all valid
//	1 = validation errors
//	2 = parse errors
//
// With Strict set, WARNING-level findings also exit 1: a partial-subtree
// check that only reports warnings must not be a false green in CI.
func (r *Report) ExitCode() int {
	if len(r.ParseErrors) > 0 {
		return 2
	}
	// Also check if any GraphChecks are ERROR level
	warnings, errors := r.counts()
	if errors > 0 {
		return 1
	}
	if len(r.ValErrors) > 0 {
		return 1
	}
	if r.Strict && warnings > 0 {
		return 1
	}
	return 0
}

// counts tallies WARNING and ERROR-level graph checks in a single pass.
// Shared by ExitCode and summaryCounts so the numbers are computed the same
// way everywhere.
func (r *Report) counts() (warnings, errors int) {
	for _, gc := range r.GraphChecks {
		switch gc.Level {
		case graph.LevelWarning:
			warnings++
		case graph.LevelError:
			errors++
		}
	}
	return warnings, errors
}

// summaryCounts returns the two summary tallies the text and JSON reports
// share: how many counted requirements are invalid, and how many graph findings
// are warnings. A requirement is invalid when it has at least one ERROR-level
// finding — a Pass-1 schema error or a graph check — and it is invalid exactly
// once however many findings it has, so the same ID declared twice and failing
// both times is one invalid requirement, not two. The count is taken over the
// rendered requirement rows, so it can never disagree with them: a requirement
// that passes the schema but fails a graph check is invalid and not also valid.
// Findings with no counted requirement — document-level findings, results-level
// findings attributed to synthesized nodes, findings in a document whose schema
// did not compile, findings for a requirement the --filter excluded — cannot
// inflate the tally.
func (r *Report) summaryCounts() (invalid, warnings int) {
	warnings, _ = r.counts()
	failed := make(map[string]struct{}, len(r.ValErrors))
	for _, ve := range r.ValErrors {
		failed[ve.ReqID] = struct{}{}
	}
	for _, gc := range r.GraphChecks {
		if gc.Level == graph.LevelError {
			failed[gc.ReqID] = struct{}{}
		}
	}
	for _, dh := range r.DocHeaders {
		if dh.Unvalidated {
			continue // never validated, so neither valid nor invalid
		}
		seen := make(map[string]struct{}, len(dh.ReqIDs))
		for _, id := range dh.ReqIDs {
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			if _, bad := failed[id]; bad {
				invalid++
			}
		}
	}
	return invalid, warnings
}

// resultFindings returns graph checks that belong to the verification
// results layer rather than to an authored requirement: findings attributed
// to synthesized nodes (RESULT:/TC: IDs) and loader warnings (unbound-result).
// These are rendered in a dedicated results section, never as
// requirement-attributed findings.
func (r *Report) resultFindings() []graph.CheckResult {
	var out []graph.CheckResult
	for _, gc := range r.GraphChecks {
		if gc.Code == graph.CodeUnboundResult ||
			strings.HasPrefix(gc.ReqID, "RESULT:") ||
			strings.HasPrefix(gc.ReqID, "TC:") {
			out = append(out, gc)
		}
	}
	return out
}

// docFindings returns graph checks that belong to a document rather than to a
// requirement (duplicate document-id, document-id/type collision, unknown
// upstream token). They have no ReqID, so they are rendered in their own section.
func (r *Report) docFindings() []graph.CheckResult {
	var out []graph.CheckResult
	for _, gc := range r.GraphChecks {
		switch gc.Code {
		case graph.CodeDuplicateDocumentID, graph.CodeDocTokenCollision, graph.CodeUnknownUpstream:
			out = append(out, gc)
		}
	}
	return out
}

// FormatTo streams the text report to w. bufio.Writer latches the first write
// error and reports it from Flush, so a failing writer aborts nothing early but
// is never silently dropped.
func (r *Report) FormatTo(w io.Writer) error {
	bw := bufio.NewWriter(w)
	r.writeText(bw)
	return bw.Flush()
}

func (r *Report) writeText(b *bufio.Writer) {
	// Parse errors first
	for _, pe := range r.ParseErrors {
		fmt.Fprintf(b, "PARSE ERROR — %s\n  %s\n\n", pe.File, pe.Message)
	}

	// Per-doc sections
	for _, dh := range r.DocHeaders {
		b.WriteString("=\n")
		fmt.Fprintf(b, "Schema : %s\n", dh.Title)
		fmt.Fprintf(b, "File   : %s  (%d requirements)\n", dh.Path, dh.ReqCount)
		b.WriteString("=\n")

		// Graph findings are bucketed per requirement ID, so a document that
		// defines the same ID N times would print every finding N times.
		// Render each ID once — the first occurrence keeps the full block.
		rendered := make(map[string]struct{}, len(dh.ReqIDs))
		for _, reqID := range dh.ReqIDs {
			if _, done := rendered[reqID]; done {
				continue
			}
			rendered[reqID] = struct{}{}

			// Find matching validation error (first only)
			var pass1Err string
			for _, ve := range r.valErrorsByReq[reqID] {
				pass1Err = ve.Message
				break
			}

			// Collect matching graph checks
			graphMsgs := r.graphChecksByReq[reqID]

			// Extract verdict info (if present) for the status line.
			verdict := ""
			verdictSource := ""
			for _, g := range graphMsgs {
				if g.Code == graph.CodeVerdict {
					verdict = g.Message
					verdictSource = g.File
					break
				}
			}

			// Render status line. A requirement of a document whose schema did
			// not compile carries no validity claim at all.
			if dh.Unvalidated {
				fmt.Fprintf(b, "  ⚠  %s  not validated: schema did not compile\n", reqID)
			} else if pass1Err != "" {
				fmt.Fprintf(b, "  ❌  %s  %s\n", reqID, pass1Err)
			} else {
				hasWarn := false
				hasError := false
				for _, g := range graphMsgs {
					switch g.Level {
					case graph.LevelWarning:
						hasWarn = true
					case graph.LevelError:
						hasError = true
					}
				}
				detail := findingsDetail(graphMsgs)
				switch {
				case hasError:
					fmt.Fprintf(b, "  ❌  %s  %s\n", reqID, detail)
				case hasWarn:
					fmt.Fprintf(b, "  ⚠  %s  %s\n", reqID, detail)
				case verdict != "":
					if verdictSource != "" {
						fmt.Fprintf(b, "  ✅  %s  all attributes valid (%s — %s)\n", reqID, verdict, verdictSource)
					} else {
						fmt.Fprintf(b, "  ✅  %s  all attributes valid (%s)\n", reqID, verdict)
					}
				default:
					fmt.Fprintf(b, "  ✅  %s  all attributes valid\n", reqID)
				}
			}

			// Render graph check detail lines (skip verdict INFO — already
			// shown in the status line annotation).
			for _, g := range graphMsgs {
				if g.Code == graph.CodeVerdict {
					continue
				}
				prefix := "⚠"
				switch g.Level {
				case graph.LevelError:
					prefix = "❌"
				case graph.LevelInfo:
					prefix = "✅"
				}
				fmt.Fprintf(b, "  %s  %s  %s\n", prefix, reqID, g.Message)
			}
		}
		b.WriteString("\n")
	}

	// Document-level findings (no owning requirement).
	if findings := r.docFindings(); len(findings) > 0 {
		b.WriteString("=\n")
		b.WriteString("Documents\n")
		b.WriteString("=\n")
		for _, f := range findings {
			prefix := "⚠"
			if f.Level == graph.LevelError {
				prefix = "❌"
			}
			fmt.Fprintf(b, "  %s  %s\n", prefix, f.Message)
			if f.File != "" {
				fmt.Fprintf(b, "     %s\n", f.File)
			}
		}
		b.WriteString("\n")
	}

	// Verification results section (findings attributed to synthesized
	// nodes or loader warnings) — distinct from requirement findings.
	if findings := r.resultFindings(); len(findings) > 0 {
		b.WriteString("=\n")
		b.WriteString("Verification results\n")
		b.WriteString("=\n")
		for _, f := range findings {
			prefix := "⚠"
			switch f.Level {
			case graph.LevelError:
				prefix = "❌"
			case graph.LevelInfo:
				prefix = "✅"
			}
			label := ""
			if f.ReqID != "" {
				label = f.ReqID + "  "
			}
			fmt.Fprintf(b, "  %s  %s%s\n", prefix, label, f.Message)
		}
		b.WriteString("\n")
	}

	// Summary line
	invalid, warnCount := r.summaryCounts()
	// TotalReqs is the number of rendered requirement rows of validated
	// documents, so the triple is self-consistent by construction.
	valid := r.TotalReqs - invalid

	fmt.Fprintf(b, "Summary: %d total, %d valid, %d invalid, %d parse errors",
		r.TotalReqs, valid, invalid, len(r.ParseErrors))
	if warnCount > 0 {
		fmt.Fprintf(b, ", %d warnings", warnCount)
	}
	b.WriteString("\n")
}

// traceCheckCodes are the graph findings that really are rendered as trace,
// coverage and verification-result checks. Any other failing finding — a
// duplicate ID, an attribute-level check — has no line there, so the status
// line must not point the reader at the trace checks for it.
var traceCheckCodes = map[string]bool{
	graph.CodeBrokenRef:             true,
	graph.CodeMissingParent:         true,
	graph.CodeCircular:              true,
	graph.CodeUndeclaredUpstream:    true,
	graph.CodeUnknownCoverageSource: true,
	graph.CodeMissingCoverage:       true,
	graph.CodeUntraced:              true,
	graph.CodeNoDownstream:          true,
	graph.CodeVersionPin:            true,
	graph.CodeFailingVerdict:        true,
	graph.CodeMissingVerdict:        true,
	graph.CodeUnboundResult:         true,
}

// findingsDetail is what a requirement's status line says when its findings
// render on the lines below it: the one finding kind it names if the ID is a
// duplicate, else the generic attribute verdict, which points at the trace
// checks only when the remaining findings are trace checks.
func findingsDetail(graphMsgs []graph.CheckResult) string {
	duplicate, nonTrace := false, false
	for _, g := range graphMsgs {
		if g.Level != graph.LevelError && g.Level != graph.LevelWarning {
			continue
		}
		switch {
		case g.Code == graph.CodeDuplicateID:
			duplicate = true
		case g.Code != "" && !traceCheckCodes[g.Code]:
			nonTrace = true
		}
	}
	switch {
	case duplicate:
		return "duplicate ID (see findings below)"
	case nonTrace:
		return "attributes valid (see findings below)"
	default:
		return "attributes valid (see trace checks below)"
	}
}

// FormatListTo streams the list table to w. Every column width is a constant
// (typeWidth, idWidth, attrWidth), so no row has to be measured and a row is
// written as soon as it is formatted — `ls` on a million nodes used to buffer
// the entire table just to print it.
func FormatListTo(w io.Writer, docs []DocumentSummary) error {
	bw := bufio.NewWriter(w)
	writeList(bw, docs)
	return bw.Flush()
}

const (
	kindWidth = 10
	idWidth   = 24
	attrWidth = 12
)

func writeList(b *bufio.Writer, docs []DocumentSummary) {
	for _, doc := range docs {
		fmt.Fprintf(b, "=== %s ===\n", doc.Path)
		// Header row
		fmt.Fprintf(b, "%-*s", kindWidth, "Kind")
		b.WriteString(" | ")
		fmt.Fprintf(b, "%-*s", idWidth, "ID")
		b.WriteString(" | ")
		for _, prop := range doc.Properties {
			fmt.Fprintf(b, "%-*s", attrWidth, sanitizeCell(prop))
			b.WriteString(" | ")
		}
		b.WriteString("\n")
		b.WriteString(strings.Repeat("-", kindWidth+3+idWidth+3+len(doc.Properties)*(attrWidth+3)))
		b.WriteString("\n")

		for _, row := range doc.Rows {
			fmt.Fprintf(b, "%-*s", kindWidth, row.Kind.String())
			b.WriteString(" | ")
			displayID := row.ID
			if row.Title != "" {
				if displayID != "" {
					displayID = row.ID + ": " + row.Title
				} else {
					displayID = row.Title
				}
			}
			fmt.Fprintf(b, "%-*s", idWidth, sanitizeCell(displayID))
			b.WriteString(" | ")
			for _, prop := range doc.Properties {
				fmt.Fprintf(b, "%-*s", attrWidth, sanitizeCell(model.FormatAttr(row.Attrs[prop])))
				b.WriteString(" | ")
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
}

// sanitizeCell keeps one table cell on one line: a value carrying a newline,
// carriage return or tab would break the row grid, and a pipe would read as a
// column separator. Each control run becomes a single space, so the column count
// and the widths stay fixed. Every cell goes through it, header property names
// and the ID/title column included; only the closed Kind enum is exempt.
func sanitizeCell(v string) string {
	if !strings.ContainsAny(v, "\r\n\t|") {
		return v
	}
	var b strings.Builder
	b.Grow(len(v))
	space := false
	for i := 0; i < len(v); i++ {
		c := v[i]
		if c == '\r' || c == '\n' || c == '\t' || c == '|' {
			c = ' '
		}
		if c == ' ' {
			if space {
				continue
			}
			space = true
		} else {
			space = false
		}
		b.WriteByte(c)
	}
	return strings.TrimRight(b.String(), " ")
}

// FormatStatsTo streams the stats breakdown to w: the per-document header
// shows requirement and item counts, and a node-kind breakdown section precedes
// the attribute-value breakdowns.
func FormatStatsTo(w io.Writer, docs []DocumentSummary, totalReqs int) error {
	bw := bufio.NewWriter(w)
	if err := writeStats(bw, docs, totalReqs); err != nil {
		return err
	}
	return bw.Flush()
}

func writeStats(b *bufio.Writer, docs []DocumentSummary, totalReqs int) error {
	fmt.Fprintf(b, "Requirements: %d\n", totalReqs)
	fmt.Fprintf(b, "Documents:    %d\n\n", len(docs))

	for _, doc := range docs {
		fmt.Fprintf(b, "=== %s (%d reqs", doc.Path, doc.ReqCount)
		if doc.ItemCount > 0 {
			label := "items"
			if doc.ItemCount == 1 {
				label = "item"
			}
			fmt.Fprintf(b, ", %d %s", doc.ItemCount, label)
		}
		b.WriteString(") ===\n")

		if doc.ItemCount > 0 {
			counts := map[string]int{}
			for _, row := range doc.Rows {
				counts[row.Kind.String()]++
			}
			if len(counts) > 0 {
				b.WriteString("  kind:\n")
				for _, val := range sortedKeys(counts) {
					fmt.Fprintf(b, "    %-20s %d\n", val, counts[val])
				}
			}
		}

		counts := attributeCounts(doc)
		for _, prop := range doc.Properties {
			if len(counts[prop]) == 0 {
				continue
			}
			fmt.Fprintf(b, "  %s:\n", prop)
			for _, val := range sortedKeys(counts[prop]) {
				fmt.Fprintf(b, "    %-20s %d\n", val, counts[prop][val])
			}
		}
		b.WriteString("\n")
	}
	return nil
}

// DocumentSummary is the data needed for list/stats display.
type DocumentSummary struct {
	Path       string
	Properties []string
	Rows       []NodeRow // every node in document order (reqs + items)
	ReqCount   int
	ItemCount  int
}

// NodeRow is a single row in list/stats output: a requirement or an
// information item (container/info), in document order.
type NodeRow struct {
	Attrs map[string]any
	ID    string
	Title string
	Kind  model.Kind
}

// attributeCounts tallies string attribute values per declared property
// across a document's rows. Properties with no string values are omitted.
// Shared by the text and JSON stats formatters so both report identical
// breakdowns.
func attributeCounts(doc DocumentSummary) map[string]map[string]int {
	out := make(map[string]map[string]int, len(doc.Properties))
	for _, prop := range doc.Properties {
		counts := map[string]int{}
		for _, row := range doc.Rows {
			if val, ok := row.Attrs[prop].(string); ok {
				counts[val]++
			}
		}
		if len(counts) > 0 {
			out[prop] = counts
		}
	}
	return out
}

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ---------------------------------------------------------------------------
// JSON output types (private — serialized via json.Marshal)
// ---------------------------------------------------------------------------

type jsonSummary struct {
	Filter      string `json:"filter,omitempty"`
	Total       int    `json:"total"`
	Valid       int    `json:"valid"`
	Invalid     int    `json:"invalid"`
	ParseErrors int    `json:"parse_errors"`
	Warnings    int    `json:"warnings"`
	Strict      bool   `json:"strict,omitempty"`
}

type jsonDocSection struct {
	Path     string          `json:"path"`
	Title    string          `json:"schema_title"`
	Reqs     []jsonReqResult `json:"requirements"`
	ReqCount int             `json:"req_count"`
}

type jsonReqResult struct {
	ID     string    `json:"id"`
	Checks []jsonChk `json:"checks,omitempty"`
	// Valid is omitted when the document's schema never compiled: there is
	// nothing to claim either way about such a requirement.
	Valid *bool `json:"valid,omitempty"`
}

type jsonChk struct {
	ID        string `json:"id,omitempty"`
	Level     string `json:"level"`
	Code      string `json:"code,omitempty"`
	Direction string `json:"direction,omitempty"`
	Outcome   string `json:"outcome,omitempty"`
	// Source is the requirement's .md file and Line its 1-based heading line, so
	// a finding can deep-link into the file. Line is omitted when unknown: no
	// consumer should ever see "line": 0.
	Source  string `json:"source,omitempty"`
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
}

type jsonParseErr struct {
	File    string `json:"file"`
	Message string `json:"message"`
}

type jsonListRow struct {
	Attrs map[string]any `json:"attrs,omitempty"`
	Kind  string         `json:"kind"`
	ID    string         `json:"id,omitempty"`
	Title string         `json:"title,omitempty"`
}

type jsonStatsDoc struct {
	AttributeStats map[string]map[string]int `json:"attribute_stats"`
	Path           string                    `json:"path"`
	ReqCount       int                       `json:"req_count"`
	ItemCount      int                       `json:"item_count"`
}

// FormatJSONTo streams the JSON report to w one document section at a time, so
// peak memory is one document's requirements instead of the whole tree's.
// The surrounding structure is written by hand with exactly the prefix/indent
// pairs json.MarshalIndent(jr, "", "  ") uses at each nesting level.
func (r *Report) FormatJSONTo(w io.Writer) error {
	bw := bufio.NewWriter(w)
	if err := r.writeJSON(bw); err != nil {
		return err
	}
	return bw.Flush()
}

func (r *Report) writeJSON(b *bufio.Writer) error {
	invalid, warnCount := r.summaryCounts()

	summary := jsonSummary{
		Total:       r.TotalReqs,
		Valid:       r.TotalReqs - invalid,
		Invalid:     invalid,
		ParseErrors: len(r.ParseErrors),
		Warnings:    warnCount,
		Filter:      r.Filter,
		Strict:      r.Strict,
	}

	// An array element sits at depth 2, so its fields are indented by the
	// element prefix (4) plus one indent step (2) — the same output as the
	// full-marshal form, without holding the whole slice.
	b.WriteString("{\n  \"documents\": [")
	for i, dh := range r.DocHeaders {
		raw, err := json.MarshalIndent(r.jsonSection(dh), "    ", "  ")
		if err != nil {
			return fmt.Errorf("json marshal: %w", err)
		}
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n    ")
		b.Write(raw)
	}
	if len(r.DocHeaders) > 0 {
		b.WriteString("\n  ")
	}
	b.WriteString("]")

	parseErrors := make([]jsonParseErr, 0, len(r.ParseErrors))
	for _, pe := range r.ParseErrors {
		parseErrors = append(parseErrors, jsonParseErr(pe))
	}
	if err := writeJSONField(b, "parse_errors", parseErrors); err != nil {
		return err
	}

	if findings := r.resultFindings(); len(findings) > 0 {
		if err := writeJSONField(b, "results", jsonChecks(findings, true)); err != nil {
			return err
		}
	}
	if findings := r.docFindings(); len(findings) > 0 {
		if err := writeJSONField(b, "document_findings", jsonChecks(findings, false)); err != nil {
			return err
		}
	}
	if err := writeJSONField(b, "summary", summary); err != nil {
		return err
	}

	b.WriteString(",\n  \"version\": 1,\n  \"exit_code\": ")
	b.WriteString(strconv.Itoa(r.ExitCode()))
	b.WriteString("\n}\n")
	return nil
}

// jsonSection builds one document's JSON section, the unit of streaming
// granularity. Requirements are de-duplicated exactly as Format does.
func (r *Report) jsonSection(dh DocHeader) jsonDocSection {
	doc := jsonDocSection{
		Path:     dh.Path,
		Title:    dh.Title,
		ReqCount: dh.ReqCount,
		Reqs:     make([]jsonReqResult, 0, len(dh.ReqIDs)),
	}

	rendered := make(map[string]struct{}, len(dh.ReqIDs))
	for _, reqID := range dh.ReqIDs {
		if _, done := rendered[reqID]; done {
			continue
		}
		rendered[reqID] = struct{}{}

		// Collect all checks for this req into a flat list
		var checks []jsonChk

		// Schema validation errors
		for _, ve := range r.valErrorsByReq[reqID] {
			// Attribute-validation failures carry a code like every graph
			// finding: consumers group findings by [level, code] and render the
			// code as the group label, so an empty code reads as a null heading.
			checks = append(checks, jsonChk{
				Level:   graph.LevelError,
				Code:    "schema",
				Source:  ve.File,
				Line:    ve.Line,
				Message: ve.Message,
			})
		}
		// Trace graph results
		for _, gc := range r.graphChecksByReq[reqID] {
			checks = append(checks, jsonChk{
				Level:     gc.Level,
				Code:      gc.Code,
				Direction: gc.Direction,
				Outcome:   gc.Outcome,
				Source:    gc.File,
				Line:      gc.Line,
				Message:   gc.Message,
			})
		}

		// Valid = no ERROR-level checks. A document whose schema did not
		// compile made no claim, so the field stays absent.
		req := jsonReqResult{ID: reqID}
		if len(checks) > 0 {
			req.Checks = checks
		}
		if !dh.Unvalidated {
			valid := true
			for _, c := range checks {
				if c.Level == graph.LevelError {
					valid = false
					break
				}
			}
			req.Valid = &valid
		}
		doc.Reqs = append(doc.Reqs, req)
	}
	return doc
}

// writeJSONField appends one top-level member, indented to depth 1 like
// json.MarshalIndent(jr, "", "  ") renders it.
func writeJSONField(b *bufio.Writer, name string, v any) error {
	raw, err := json.MarshalIndent(v, "  ", "  ")
	if err != nil {
		return fmt.Errorf("json marshal: %w", err)
	}
	b.WriteString(",\n  \"")
	b.WriteString(name)
	b.WriteString("\": ")
	b.Write(raw)
	return nil
}

// jsonChecks converts findings to their JSON form. withID is false for
// document-scoped findings, which carry no requirement ID.
func jsonChecks(findings []graph.CheckResult, withID bool) []jsonChk {
	out := make([]jsonChk, 0, len(findings))
	for _, gc := range findings {
		c := jsonChk{
			Level:     gc.Level,
			Code:      gc.Code,
			Direction: gc.Direction,
			Outcome:   gc.Outcome,
			Source:    gc.File,
			Line:      gc.Line,
			Message:   gc.Message,
		}
		if withID {
			c.ID = gc.ReqID
		}
		out = append(out, c)
	}
	return out
}

// FormatListJSONTo streams the list report to w one row at a time, so peak
// memory is one row's attributes instead of the whole report's — `ls --json` on
// a million rows used to materialize every document's rows before writing a
// byte. The surrounding structure is hand-framed with exactly the
// prefix/indent pairs json.MarshalIndent(jr, "", "  ") uses at each depth
// (document at 2, its fields at 3, rows at 4, row fields at 5).
func FormatListJSONTo(w io.Writer, docs []DocumentSummary) error {
	bw := bufio.NewWriter(w)
	if err := writeListJSON(bw, docs); err != nil {
		return err
	}
	return bw.Flush()
}

func writeListJSON(b *bufio.Writer, docs []DocumentSummary) error {
	b.WriteString(`{
  "documents": [`)
	for i, doc := range docs {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n    {\n      \"path\": ")
		writeJSONIndented(b, "", doc.Path)
		b.WriteString(",\n      \"properties\": ")
		if err := writeJSONIndented(b, "      ", doc.Properties); err != nil {
			return err
		}
		b.WriteString(",\n      \"rows\": [")
		for j, row := range doc.Rows {
			if j > 0 {
				b.WriteString(",")
			}
			jrow := jsonListRow{Kind: row.Kind.String(), ID: row.ID, Title: row.Title}
			if row.Kind == model.KindRequirement {
				jrow.Attrs = row.Attrs
			}
			b.WriteString("\n        ")
			if err := writeJSONIndented(b, listRowPrefix, jrow); err != nil {
				return err
			}
		}
		if len(doc.Rows) > 0 {
			b.WriteString("\n      ")
		}
		b.WriteString("]\n    }")
	}
	if len(docs) > 0 {
		b.WriteString("\n  ")
	}
	b.WriteString("]\n}\n")
	return nil
}

// listRowPrefix is the indentation of a row object inside a document's `rows`
// array (depth 4). json.MarshalIndent uses it as the indentation prefix, so the
// row's own fields land at depth 5 and its attrs object at depth 6, exactly as
// the whole-report marshal renders them.
const listRowPrefix = "        "

// writeJSONIndented marshals v with the indentation prefix of its nesting depth
// — the whitespace json.MarshalIndent would put before v's closing bracket —
// and appends it. An empty prefix means a single-line value (a string field).
func writeJSONIndented(b *bufio.Writer, prefix string, v any) error {
	var (
		raw []byte
		err error
	)
	if prefix == "" {
		raw, err = json.Marshal(v)
	} else {
		raw, err = json.MarshalIndent(v, prefix, "  ")
	}
	if err != nil {
		return fmt.Errorf("json marshal: %w", err)
	}
	b.Write(raw)
	return nil
}

// FormatStatsJSONTo streams the stats report to w one document at a time. Its
// per-document payload is already row-independent (attribute value counts), so
// the document is the streaming unit, exactly as in Report.FormatJSONTo.
func FormatStatsJSONTo(w io.Writer, docs []DocumentSummary, totalReqs int) error {
	bw := bufio.NewWriter(w)
	if err := writeStatsJSON(bw, docs, totalReqs); err != nil {
		return err
	}
	return bw.Flush()
}

func writeStatsJSON(b *bufio.Writer, docs []DocumentSummary, totalReqs int) error {
	// The pre-streaming value left Documents nil, so an empty run marshals
	// "documents": null. Keep that byte-exact.
	b.WriteString(`{
  "documents": `)
	if len(docs) == 0 {
		b.WriteString("null")
	} else {
		b.WriteString("[")
		for i, doc := range docs {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString("\n    ")
			jdoc := jsonStatsDoc{
				Path:           doc.Path,
				ReqCount:       doc.ReqCount,
				ItemCount:      doc.ItemCount,
				AttributeStats: attributeCounts(doc),
			}
			if err := writeJSONIndented(b, "    ", jdoc); err != nil {
				return err
			}
		}
		b.WriteString("\n  ]")
	}
	b.WriteString(",\n  \"total_requirements\": ")
	b.WriteString(strconv.Itoa(totalReqs))
	b.WriteString(",\n  \"total_documents\": ")
	b.WriteString(strconv.Itoa(len(docs)))
	b.WriteString("\n}\n")
	return nil
}
