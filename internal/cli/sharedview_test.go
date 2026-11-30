package cli

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestFilterView_CommandsAgreeOnDuplicateIDDeclarations pins the one filtered
// view every tree-reading command reports from. DUP-001 is declared twice — doc
// a's low-priority declaration comes first, doc b's high-priority one second —
// and the graph analyses the surviving (first) declaration only, so what a
// command shows and what it reports have to come from the same rule:
//
//	matches `priority == "low"`  → the surviving declaration is in view: doc a's
//	                               row plus its broken-ref and duplicate-id
//	                               findings.
//	matches `priority == "high"` → only a dropped declaration matched: doc b's
//	                               row, and no finding at all, because analysing
//	                               doc a would report a declaration the filter
//	                               excluded.
//
// check, ls, stats and export json must agree on both, per requirement row and
// per finding. They used to disagree: check applied the two-set rule while the
// spec pipeline (ls, stats, export) filtered the graph by the union of matched
// IDs, so export json wrote doc b's row next to doc a's findings.
func TestFilterView_CommandsAgreeOnDuplicateIDDeclarations(t *testing.T) {
	root := writeDuplicateUnderFilterSpec(t)
	cases := []struct {
		filter string
		rows   int
		// findings are the (req_id, code) pairs every command must report, in
		// a fixed order.
		findings []string
	}{
		{filter: `priority == "low"`, rows: 1, findings: []string{"DUP-001/broken-ref", "DUP-001/duplicate-id"}},
		{filter: `priority == "high"`, rows: 1},
	}
	for _, tc := range cases {
		t.Run(tc.filter, func(t *testing.T) {
			checkRows, checkFindings := runCheckView(t, root, tc.filter)
			if len(checkRows) != tc.rows {
				t.Fatalf("check rows = %v, want %d", checkRows, tc.rows)
			}
			if !slices.Equal(checkFindings, tc.findings) {
				t.Fatalf("check findings = %v, want %v", checkFindings, tc.findings)
			}

			lsRows := runListRows(t, root, tc.filter)
			if !slices.Equal(lsRows, checkRows) {
				t.Errorf("ls rows = %v, check rows = %v", lsRows, checkRows)
			}

			statsTotal := runStatsTotal(t, root, tc.filter)
			if statsTotal != len(checkRows) {
				t.Errorf("stats total = %d, check rows = %v", statsTotal, checkRows)
			}

			exportRows, exportFindings := runExportJSON(t, root, tc.filter)
			if !slices.Equal(exportRows, checkRows) {
				t.Errorf("export json rows = %v, check rows = %v", exportRows, checkRows)
			}
			if !slices.Equal(exportFindings, checkFindings) {
				t.Errorf("export json findings = %v, check findings = %v", exportFindings, checkFindings)
			}
		})
	}
}

// runCheckView returns check's requirement rows (doc basename + ID) and its
// findings as (req_id, code) pairs. A filtered run that reports findings also
// returns an exit-code error, which is the report being right, not the call
// failing.
func runCheckView(t *testing.T, root, filter string) (rows, findings []string) {
	t.Helper()
	out, _ := runCmd(t, newCheckCmd(), "--json", "--filter", filter, root)
	var rep struct {
		Documents []struct {
			Path string `json:"path"`
			Reqs []struct {
				ID     string `json:"id"`
				Checks []struct {
					Code string `json:"code"`
				} `json:"checks"`
			} `json:"requirements"`
		} `json:"documents"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("unmarshal check json: %v\n%s", err, out)
	}
	for _, doc := range rep.Documents {
		for _, r := range doc.Reqs {
			rows = append(rows, filepath.Base(doc.Path)+"/"+r.ID)
			for _, c := range r.Checks {
				findings = append(findings, r.ID+"/"+c.Code)
			}
		}
	}
	slices.Sort(rows)
	slices.Sort(findings)
	return rows, findings
}

// runListRows returns ls's requirement rows (doc basename + ID).
func runListRows(t *testing.T, root, filter string) []string {
	t.Helper()
	out, err := runCmd(t, newListCmd(), "--json", "--filter", filter, root)
	if err != nil {
		t.Fatalf("ls --filter %s: %v", filter, err)
	}
	var list struct {
		Documents []struct {
			Path string `json:"path"`
			Rows []struct {
				Type string `json:"type"`
				ID   string `json:"id"`
			} `json:"rows"`
		} `json:"documents"`
	}
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		t.Fatalf("unmarshal ls json: %v\n%s", err, out)
	}
	var rows []string
	for _, doc := range list.Documents {
		for _, row := range doc.Rows {
			if row.Type == "req" {
				rows = append(rows, filepath.Base(doc.Path)+"/"+row.ID)
			}
		}
	}
	slices.Sort(rows)
	return rows
}

// runStatsTotal returns stats's filtered requirement count.
func runStatsTotal(t *testing.T, root, filter string) int {
	t.Helper()
	out, err := runCmd(t, newStatsCmd(), "--json", "--filter", filter, root)
	if err != nil {
		t.Fatalf("stats --filter %s: %v", filter, err)
	}
	var stats struct {
		Total int `json:"total_requirements"`
	}
	if err := json.Unmarshal([]byte(out), &stats); err != nil {
		t.Fatalf("unmarshal stats json: %v\n%s", err, out)
	}
	return stats.Total
}

// runExportJSON exports the NDJSON tables and returns the requirement rows (doc
// basename + ID) and the findings as (req_id, code) pairs.
func runExportJSON(t *testing.T, root, filter string) (rows, findings []string) {
	t.Helper()
	dir := t.TempDir()
	if out, err := runCmd(t, newJSONCmd(), "--filter", filter, "-o", dir, root); err != nil {
		t.Fatalf("export json --filter %s: %v\n%s", filter, err, out)
	}
	for _, line := range ndjsonLines(t, filepath.Join(dir, "requirements.ndjson")) {
		var req struct {
			ID     string `json:"id"`
			Source string `json:"source"`
		}
		if err := json.Unmarshal(line, &req); err != nil {
			t.Fatalf("unmarshal requirement row: %v\n%s", err, line)
		}
		rows = append(rows, filepath.Base(filepath.Dir(req.Source))+"/"+req.ID)
	}
	for _, line := range ndjsonLines(t, filepath.Join(dir, "findings.ndjson")) {
		var f struct {
			ReqID string `json:"req_id"`
			Code  string `json:"code"`
		}
		if err := json.Unmarshal(line, &f); err != nil {
			t.Fatalf("unmarshal finding row: %v\n%s", err, line)
		}
		findings = append(findings, f.ReqID+"/"+f.Code)
	}
	slices.Sort(rows)
	slices.Sort(findings)
	return rows, findings
}

// ndjsonLines returns the non-empty lines of an NDJSON table.
func ndjsonLines(t *testing.T, path string) [][]byte {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	var lines [][]byte
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" {
			lines = append(lines, []byte(line))
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return lines
}
