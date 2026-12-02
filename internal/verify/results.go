// Package verify loads ephemeral verification results (CTRF reports and
// manual markdown results) and synthesizes them into model.Document
// instances so the existing graph pipeline can run outcome-gated checks.
//
// Results are not persisted in the spec repo — they are loaded per
// `reqmd check --results <path>` invocation, merged into a measureID →
// latestResult map, and injected into the graph as pseudo-requirements.
package verify

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dVoo/reqmd/internal/graph"
	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/dVoo/reqmd/internal/schema"
)

// Outcome is the reqmd verdict axis derived from a verification result.
type Outcome string

// Verification result outcomes.
const (
	OutcomePass         Outcome = "pass"
	OutcomeFail         Outcome = "fail"
	OutcomeSkipped      Outcome = "skipped"
	OutcomeInconclusive Outcome = "inconclusive"
)

// Result is one verification result, already mapped to a measure ID (and,
// for case-keyed runs, to a test-case identity). Multiple results for the
// same measure are merged by VerifiedAt (latest wins) before synthesis.
//
// The identity fields (Name, CaseKey, Verifies, Description) back the
// requirement → test-case → result chain model. Today only MeasureID is
// populated and Name is captured from CTRF; CaseKey/Verifies/Description
// are the v2 fields parsed in the binding phase that introduces synthesized
// test cases.
type Result struct {
	// MeasureID is the verification-measure requirement ID this result
	// applies to. May include a `~N` version pin (e.g. "TST-UNT-001~3").
	MeasureID  string
	Outcome    Outcome
	VerifiedAt time.Time
	// Evidence is a URI/path to the source report or record carrying the
	// "corresponding verification measure data".
	Evidence string
	// Verifier is the person/role/system that produced the result.
	Verifier string
	// Source is the file path the result was loaded from (for error
	// messages and graph node File field).
	Source string
	// Name is the human-readable test/case name from the source report
	// (e.g. CTRF tests[].name). Used as the synthesized case title.
	Name string
	// CaseKey is the stable test-case identity when the run is case-keyed
	// (explicit extra.x-reqmd.case, or the normalized (suite, name)).
	// Empty for the degenerate single-result-per-measure model (pattern A).
	CaseKey string
	// Verifies lists the upstream requirement IDs this result's test case
	// exercises (extra.x-reqmd.verifies), with optional `~N` pins. Empty
	// when the result binds directly to MeasureID.
	Verifies []string
	// Description is the Markdown body of the synthesized test case
	// (extra.x-reqmd.description). Used only when the result binds to a
	// synthesized case, never when it binds to an authored node.
	Description string
}

// ResultKey identifies a merged verification slot: the binding target
// (an authored requirement ID, or a synthesized test-case ID "TC:<case>")
// plus the test-case key. Case is empty for the degenerate single-result
// model (patterns A/B/F); two results sharing a key collapse into one via
// latest-wins merging.
type ResultKey struct {
	Target string // binding target, pin stripped
	Case   string // test-case key ("" = single-result-per-target model)
}

// resultKeyFor computes the merge key for a result.
func resultKeyFor(r Result) ResultKey {
	bare, _, _ := model.StripPin(r.MeasureID)
	return ResultKey{Target: bare, Case: r.CaseKey}
}

// MergeLatest returns, for each (target, case) key, the result with the
// latest VerifiedAt. Ties are broken by lexical order of Source, then by
// outcome severity (fail > inconclusive > skipped > pass) so that a failure is
// never hidden by a pass listed first — the merge depends only on content, not
// on the order of tests[] in the input. The `~N` pin is stripped from the key
// so results pinned to different versions of the same measure collapse to one
// entry (the pin is preserved on the synthesized trace edge, not the result
// identity).
func MergeLatest(results []Result) map[ResultKey]Result {
	byKey := make(map[ResultKey]Result)
	for _, r := range results {
		key := resultKeyFor(r)
		if existing, ok := byKey[key]; ok {
			switch {
			case r.VerifiedAt.After(existing.VerifiedAt):
				byKey[key] = r
			case r.VerifiedAt.Equal(existing.VerifiedAt) && r.Source < existing.Source:
				byKey[key] = r
			case r.VerifiedAt.Equal(existing.VerifiedAt) && r.Source == existing.Source &&
				outcomeSeverity(r.Outcome) > outcomeSeverity(existing.Outcome):
				byKey[key] = r
			}
		} else {
			byKey[key] = r
		}
	}
	return byKey
}

// outcomeSeverity ranks outcomes for MergeLatest's tie-break: the strict
// aggregation rule (any fail means fail) applies to results that are otherwise
// indistinguishable.
func outcomeSeverity(o Outcome) int {
	switch o {
	case OutcomeFail:
		return 3
	case OutcomeInconclusive:
		return 2
	case OutcomeSkipped:
		return 1
	default:
		return 0
	}
}

// LoadMerged loads results from the given paths and merges them by
// (target, case) key (latest verdict wins). Returns the merged map, any
// warnings as graph findings, and an error. When paths is empty/nil, returns
// (nil, nil, nil) — callers should check for nil before calling Synthesize.
//
// reg is the invocation's one schema registry: a manual-results document
// schema composes a vendored $id exactly like a spec document's, so it resolves
// through the same registry, and the registry's directories are never results
// documents.
func LoadMerged(paths []string, reg *schema.SchemaRegistry) (map[ResultKey]Result, []graph.CheckResult, error) {
	if len(paths) == 0 {
		return nil, nil, nil
	}
	results, warnings, err := loadResults(paths, reg)
	if err != nil {
		return nil, nil, err
	}
	return MergeLatest(results), warnings, nil
}

// loadResults walks the given paths and loads verification results from
// each. A path may be:
//   - a directory: walked; `.ctrf.json` and CTRF-shaped `.json` files are
//     parsed as CTRF, directories containing `schema.yaml` are loaded as
//     manual results via parser.Discover, other files are skipped.
//   - a file: parsed as CTRF if `.ctrf.json` or CTRF-shaped `.json`.
//
// Returns the loaded results and any warnings as graph findings (one
// CodeUnboundResult per CTRF test that declares x-reqmd but binds nothing);
// errors abort loading.
func loadResults(paths []string, reg *schema.SchemaRegistry) ([]Result, []graph.CheckResult, error) {
	var results []Result
	var warnings []graph.CheckResult

	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, nil, fmt.Errorf("results path %s: %w", p, err)
		}

		if info.IsDir() {
			rs, ws, err := loadDir(p, reg)
			if err != nil {
				return nil, nil, fmt.Errorf("results dir %s: %w", p, err)
			}
			results = append(results, rs...)
			warnings = append(warnings, ws...)
		} else {
			// Single file: must be CTRF.
			rs, ws, err := loadCTRFFile(p)
			if err != nil {
				return nil, nil, fmt.Errorf("results file %s: %w", p, err)
			}
			results = append(results, rs...)
			warnings = append(warnings, ws...)
		}
	}

	return results, warnings, nil
}

// readInRoot reads one file from the walked results tree through the walk
// root, refusing paths that escape it.
func readInRoot(root *os.Root, dir, path string) ([]byte, error) {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return nil, fmt.Errorf("resolving %s under %s: %w", path, dir, err)
	}
	f, err := root.Open(rel)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return data, nil
}

// ctrfPending is one CTRF file read during the walk: the bytes the shape check
// already needed, so loadCTRFData does not read it a second time.
type ctrfPending struct {
	path string
	data []byte
}

// loadDirCTRF reads the CTRF-shaped .json files of one walked results directory.
// The read goes through the directory's canonical path — os.Root refuses a path
// whose components include a symlink — which must stay inside realRoot, the
// resolved results directory the user named: a link that leaves it is refused
// loudly rather than followed.
func loadDirCTRF(root *os.Root, realRoot, path string) ([]ctrfPending, error) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if rel, err := filepath.Rel(realRoot, real); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("%s is a symbolic link outside the results directory", path)
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var files []ctrfPending
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		file := filepath.Join(path, name)
		// A non-regular entry (FIFO, device) would block the read forever.
		if _, err := parser.RegularMode(file, e); err != nil {
			return nil, err
		}
		data, err := readInRoot(root, realRoot, filepath.Join(real, name))
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", file, err)
		}
		// CTRF by extension needs no probe; a plain .json is read once and
		// shape-checked, and a non-CTRF `.json` (coverage.json, etc.) is skipped.
		if strings.HasSuffix(name, ".ctrf.json") || looksLikeCTRF(data) {
			files = append(files, ctrfPending{file, data})
		}
	}
	return files, nil
}

// loadDir walks a results directory. CTRF files (`.ctrf.json` or
// CTRF-shaped `.json`) are parsed directly. Subdirectories with a
// `schema.yaml` are loaded as manual-results document dirs via
// parser.Discover. Non-CTRF files (coverage.json, junit.xml, etc.) are
// skipped silently.
//
// Each `.json` file is read once: the bytes are used for the CTRF shape check
// and, if it passes, for the full parse.
func loadDir(dir string, reg *schema.SchemaRegistry) ([]Result, []graph.CheckResult, error) {
	var results []Result
	var warnings []graph.CheckResult

	var ctrfFiles []ctrfPending
	var manualDirs []string

	// Reads go through an os.Root so a symlink inside the walked tree cannot
	// redirect a read outside the user-supplied results directory.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("opening results dir %s: %w", dir, err)
	}
	defer func() { _ = root.Close() }()
	realRoot, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("resolving results dir %s: %w", dir, err)
	}

	// The walk follows symlinked directories (a CI job that links its output dir
	// into place is ordinary) and visits each canonical directory once. A plain
	// filepath.Walk skips a symlinked results directory entirely, which loads no
	// results at all and leaves a failing verdict unreported.
	err = parser.WalkDirs(dir, reg.Dirs(), func(path string) error {
		// Check for schema.yaml → manual-results doc dir.
		if info, err := os.Stat(filepath.Join(path, "schema.yaml")); err == nil && info.Mode().IsRegular() {
			manualDirs = append(manualDirs, path)
			return filepath.SkipDir // don't descend into schema dirs
		}
		files, err := loadDirCTRF(root, realRoot, path)
		ctrfFiles = append(ctrfFiles, files...)
		return err
	})
	if err != nil {
		return nil, nil, fmt.Errorf("walking %s: %w", dir, err)
	}

	for _, cf := range ctrfFiles {
		rs, ws, err := loadCTRFData(cf.data, cf.path)
		if err != nil {
			return nil, nil, fmt.Errorf("CTRF %s: %w", cf.path, err)
		}
		results = append(results, rs...)
		warnings = append(warnings, ws...)
	}

	for _, d := range manualDirs {
		rs, err := loadManualDir(d, reg)
		if err != nil {
			return nil, nil, fmt.Errorf("manual results %s: %w", d, err)
		}
		results = append(results, rs...)
	}

	return results, warnings, nil
}

// loadManualDir parses a manual-results document dir via the standard
// parser pipeline and extracts result attrs from each requirement.
func loadManualDir(dir string, reg *schema.SchemaRegistry) ([]Result, error) {
	docs, err := parser.Discover(dir, parser.ParseOptions{Registry: reg})
	if err != nil {
		return nil, fmt.Errorf("discovering %s: %w", dir, err)
	}
	var results []Result
	for _, doc := range docs {
		for _, req := range doc.Requirements() {
			r, ok := resultFromReq(req)
			if !ok {
				continue
			}
			results = append(results, r)
		}
	}
	return results, nil
}

// resultFromReq builds a Result from a parsed manual-results requirement.
// Returns ok=false if the requirement has no `x-reqmd.outcome` attr (not a
// result). Result attributes are tool-owned and namespaced under x-reqmd.*.
func resultFromReq(req *model.Node) (Result, bool) {
	outcomeRaw, ok := req.Attrs[model.AttrResultOutcome]
	if !ok {
		return Result{}, false
	}
	outcomeStr, ok := outcomeRaw.(string)
	if !ok {
		return Result{}, false
	}
	r := Result{
		Outcome: Outcome(outcomeStr),
		Source:  req.Source,
	}
	// trace → measure ID (first ref; may include ~N pin).
	if trace, ok := req.Attrs[model.AttrTrace].([]any); ok && len(trace) > 0 {
		if s, ok := trace[0].(string); ok {
			r.MeasureID = s
		}
	}
	if r.MeasureID == "" {
		r.MeasureID = req.ID
	}
	if ev, ok := req.Attrs[model.AttrResultEvidence].(string); ok {
		r.Evidence = ev
	}
	if v, ok := req.Attrs[model.AttrResultVerifier].(string); ok {
		r.Verifier = v
	}
	if va, ok := req.Attrs[model.AttrResultVerifiedAt].(string); ok {
		r.VerifiedAt = parseVerifiedAt(va)
	}
	return r, true
}

// parseVerifiedAt accepts an RFC 3339 date-time (like CTRF's `stop`) or a
// bare `YYYY-MM-DD` date, which means midnight UTC. Unparsable values yield
// the zero time.
func parseVerifiedAt(v string) time.Time {
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t
	}
	if t, err := time.Parse("2006-01-02", v); err == nil {
		return t
	}
	return time.Time{}
}
