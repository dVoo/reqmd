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
	ValidReqs        int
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
// Shared by ExitCode, Format, and FormatJSON so the summary numbers are
// computed the same way everywhere.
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
// requirement (duplicate document-id, dangling upstream source). They have no
// ReqID, so they are rendered in their own section.
func (r *Report) docFindings() []graph.CheckResult {
	var out []graph.CheckResult
	for _, gc := range r.GraphChecks {
		switch gc.Code {
		case graph.CodeDuplicateDocumentID, graph.CodeDanglingUpstream:
			out = append(out, gc)
		}
	}
	return out
}

// Format produces the per-file, per-requirement validation report
// as specified in the spec tree under spec/.
func (r *Report) Format() string {
	var b strings.Builder
	// FormatTo cannot fail when writing to a strings.Builder.
	_ = r.FormatTo(&b)
	return b.String()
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

			// Render status line
			if pass1Err != "" {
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
				switch {
				case hasError:
					fmt.Fprintf(b, "  ❌  %s  attributes valid (see trace checks below)\n", reqID)
				case hasWarn:
					fmt.Fprintf(b, "  ⚠  %s  attributes valid (see trace checks below)\n", reqID)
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
	valErrCount := len(r.ValErrors)
	warnCount, graphErrCount := r.counts()

	fmt.Fprintf(b, "Summary: %d total, %d valid, %d invalid, %d parse errors",
		r.TotalReqs, r.ValidReqs, valErrCount+graphErrCount, len(r.ParseErrors))
	if warnCount > 0 {
		fmt.Fprintf(b, ", %d warnings", warnCount)
	}
	b.WriteString("\n")
}

// FormatList produces a text table for `reqmd list`. Every node appears
// in document order with a leading Type column: requirements carry their
// ID (+ title) and attributes, containers and info items show their
// heading text with empty attribute cells.
func FormatList(docs []DocumentSummary) string {
	var b strings.Builder
	_ = FormatListTo(&b, docs)
	return b.String()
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
	typeWidth = 10
	idWidth   = 24
	attrWidth = 12
)

func writeList(b *bufio.Writer, docs []DocumentSummary) {
	for _, doc := range docs {
		fmt.Fprintf(b, "=== %s ===\n", doc.Path)
		// Header row
		fmt.Fprintf(b, "%-*s", typeWidth, "Type")
		b.WriteString(" | ")
		fmt.Fprintf(b, "%-*s", idWidth, "ID")
		b.WriteString(" | ")
		for _, prop := range doc.Properties {
			fmt.Fprintf(b, "%-*s", attrWidth, prop)
			b.WriteString(" | ")
		}
		b.WriteString("\n")
		b.WriteString(strings.Repeat("-", typeWidth+3+idWidth+3+len(doc.Properties)*(attrWidth+3)))
		b.WriteString("\n")

		for _, row := range doc.Rows {
			fmt.Fprintf(b, "%-*s", typeWidth, row.Kind.String())
			b.WriteString(" | ")
			displayID := row.ID
			if row.Title != "" {
				if displayID != "" {
					displayID = row.ID + ": " + row.Title
				} else {
					displayID = row.Title
				}
			}
			fmt.Fprintf(b, "%-*s", idWidth, displayID)
			b.WriteString(" | ")
			for _, prop := range doc.Properties {
				fmt.Fprintf(b, "%-*s", attrWidth, model.FormatAttr(row.Attrs[prop]))
				b.WriteString(" | ")
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
}

// FormatStats produces a stats breakdown. The per-document header shows
// requirement and item counts; a type breakdown section precedes the
// attribute-value breakdowns.
func FormatStats(docs []DocumentSummary, totalReqs int) string {
	var b strings.Builder

	fmt.Fprintf(&b, "Requirements: %d\n", totalReqs)
	fmt.Fprintf(&b, "Documents:    %d\n\n", len(docs))

	for _, doc := range docs {
		fmt.Fprintf(&b, "=== %s (%d reqs", doc.Path, doc.ReqCount)
		if doc.ItemCount > 0 {
			label := "items"
			if doc.ItemCount == 1 {
				label = "item"
			}
			fmt.Fprintf(&b, ", %d %s", doc.ItemCount, label)
		}
		b.WriteString(") ===\n")

		if doc.ItemCount > 0 {
			counts := map[string]int{}
			for _, row := range doc.Rows {
				counts[row.Kind.String()]++
			}
			if len(counts) > 0 {
				b.WriteString("  type:\n")
				for _, val := range sortedKeys(counts) {
					fmt.Fprintf(&b, "    %-20s %d\n", val, counts[val])
				}
			}
		}

		counts := attributeCounts(doc)
		for _, prop := range doc.Properties {
			if len(counts[prop]) == 0 {
				continue
			}
			fmt.Fprintf(&b, "  %s:\n", prop)
			for _, val := range sortedKeys(counts[prop]) {
				fmt.Fprintf(&b, "    %-20s %d\n", val, counts[prop][val])
			}
		}
		b.WriteString("\n")
	}
	return b.String()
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
	Valid  bool      `json:"valid"`
}

type jsonChk struct {
	ID        string `json:"id,omitempty"`
	Level     string `json:"level"`
	Code      string `json:"code,omitempty"`
	Direction string `json:"direction,omitempty"`
	Outcome   string `json:"outcome,omitempty"`
	Source    string `json:"source,omitempty"`
	Message   string `json:"message"`
}

type jsonParseErr struct {
	File    string `json:"file"`
	Message string `json:"message"`
}

type jsonListRow struct {
	Attrs map[string]any `json:"attrs,omitempty"`
	Type  string         `json:"type"`
	ID    string         `json:"id,omitempty"`
	Title string         `json:"title,omitempty"`
	Body  string         `json:"body,omitempty"`
}

type jsonStatsDoc struct {
	AttributeStats map[string]map[string]int `json:"attribute_stats"`
	Path           string                    `json:"path"`
	ReqCount       int                       `json:"req_count"`
	ItemCount      int                       `json:"item_count"`
}

// FormatJSON serializes the full check report as JSON.
func (r *Report) FormatJSON() string {
	var b strings.Builder
	if err := r.FormatJSONTo(&b); err != nil {
		return fmt.Sprintf(`{"error":"json marshal: %v"}`, err)
	}
	return b.String()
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
	warnCount, errorCount := r.counts()

	// Count invalid (pass 1 + graph ERROR)
	invalid := len(r.ValErrors) + errorCount

	summary := jsonSummary{
		Total:       r.TotalReqs,
		Valid:       r.ValidReqs,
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
			checks = append(checks, jsonChk{Level: graph.LevelError, Message: ve.Message})
		}
		// Trace graph results
		for _, gc := range r.graphChecksByReq[reqID] {
			checks = append(checks, jsonChk{
				Level:     gc.Level,
				Code:      gc.Code,
				Direction: gc.Direction,
				Outcome:   gc.Outcome,
				Source:    gc.File,
				Message:   gc.Message,
			})
		}

		// Valid = no ERROR-level checks
		valid := true
		for _, c := range checks {
			if c.Level == "ERROR" {
				valid = false
				break
			}
		}

		req := jsonReqResult{ID: reqID, Valid: valid}
		if len(checks) > 0 {
			req.Checks = checks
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
			Message:   gc.Message,
		}
		if withID {
			c.ID = gc.ReqID
		}
		out = append(out, c)
	}
	return out
}

// FormatListJSON serializes list output as JSON. All nodes appear in
// document order in the `rows` array with a `type` discriminator.
func FormatListJSON(docs []DocumentSummary) string {
	var b strings.Builder
	if err := FormatListJSONTo(&b, docs); err != nil {
		return fmt.Sprintf(`{"error":"json marshal: %v"}`, err)
	}
	return b.String()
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
			jrow := jsonListRow{Type: row.Kind.String(), ID: row.ID, Title: row.Title}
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

// FormatStatsJSON serializes stats output as JSON.
func FormatStatsJSON(docs []DocumentSummary, totalReqs int) string {
	var b strings.Builder
	if err := FormatStatsJSONTo(&b, docs, totalReqs); err != nil {
		return fmt.Sprintf(`{"error":"json marshal: %v"}`, err)
	}
	return b.String()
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
