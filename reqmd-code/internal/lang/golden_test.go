package lang

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/reqmd-code/internal/model"
)

// updateSymbolGolden rewrites every testdata/golden/<lang>/*.golden.json from
// the current parser.
var updateSymbolGolden = flag.Bool("update", false, "rewrite testdata/golden/*.golden.json from the current parser")

// goldenRoot holds exactly one representative source file per language under
// testdata/golden/<lang>/, plus the .golden.json that pins its symbols.
//
// The fixture's path is part of the contract, not an implementation detail: it
// is passed to Spec.Parse verbatim, so it becomes model.Symbol.File and — for
// every language but Go, which reads its package clause — the package name that
// every generated requirement ID hashes over. Renaming a fixture therefore
// renames requirements, which is why the files are committed rather than
// generated.
const goldenRoot = "testdata/golden"

// TestSymbolGolden pins each language's classification of one multi-construct
// fixture: kind, name, receiver, package, doc, line span and test marker, for
// every symbol, in Parse order. It is the extractor's regression gate — a
// difference here means a requirement ID, a doc-derived trace or a method's
// parent moved. Regenerate with `go test ./reqmd-code/internal/lang -update`
// only for an intended classification change.
//
// A fixture pins what the extractor does today, not what it should do: a
// construct that is currently misclassified (or dropped) stays in the fixture
// and is absent from, or marked as such in, its golden, so a later fix shows up
// here as an intended diff.
//
// The test drives Spec.Parse directly (not the CLI), so a failure points at the
// language table rather than at flag handling or output formatting.
func TestSymbolGolden(t *testing.T) {
	fixtures, goldens := scanGoldenTree(t)

	for _, spec := range All() {
		t.Run(spec.Name(), func(t *testing.T) {
			fx, ok := fixtures[spec.Name()]
			if !ok {
				t.Fatalf("no fixture in %s/%s; every language needs one", goldenRoot, spec.Name())
			}
			checkGoldenFixture(t, fx)
		})
	}

	for _, golden := range goldens {
		if _, ok := fixtures[golden.lang]; !ok || fixtures[golden.lang].golden != golden.path {
			t.Errorf("%s has no fixture; a golden is named after the fixture it pins", golden.path)
		}
	}
}

// fixture is one language's representative source file and its golden.
type fixture struct {
	spec   *Spec
	source string // on-disk path, e.g. testdata/golden/python/warehouse.py
	name   string // path given to Parse, e.g. golden/python/warehouse.py
	golden string // on-disk golden path, e.g. testdata/golden/python/warehouse.golden.json
}

// goldenFile is a .golden.json found in the tree, tagged with its language.
type goldenFile struct {
	lang string
	path string
}

// scanGoldenTree maps each language directory to its single fixture and lists
// every golden file, so a stale golden or a second fixture is reported instead
// of silently skipped by the walk.
func scanGoldenTree(t *testing.T) (map[string]fixture, []goldenFile) {
	t.Helper()
	fixtures := make(map[string]fixture)
	var goldens []goldenFile
	err := filepath.WalkDir(goldenRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(goldenRoot, path)
		if err != nil {
			return err
		}
		lang := filepath.Dir(rel)
		if strings.HasSuffix(path, ".golden.json") {
			goldens = append(goldens, goldenFile{lang: lang, path: path})
			return nil
		}
		spec, ok := Get(lang)
		if !ok {
			return fmt.Errorf("%s: no language named %q is registered", path, lang)
		}
		if !slices.Contains(spec.Extensions(), filepath.Ext(path)) {
			return fmt.Errorf("%s: %s does not claim %q", path, spec.Name(), filepath.Ext(path))
		}
		if prev, dup := fixtures[lang]; dup {
			return fmt.Errorf("%s: %s already has its fixture (%s); one per language", path, lang, prev.source)
		}
		stem := strings.TrimSuffix(path, filepath.Ext(path))
		fixtures[lang] = fixture{
			spec:   spec,
			source: path,
			name:   "golden/" + filepath.ToSlash(rel),
			golden: stem + ".golden.json",
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scanning %s: %v", goldenRoot, err)
	}
	return fixtures, goldens
}

// checkGoldenFixture parses one fixture and compares its symbols with the
// golden, rewriting the golden instead when -update is set.
func checkGoldenFixture(t *testing.T, fx fixture) {
	t.Helper()
	src, err := os.ReadFile(fx.source)
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	got, err := fx.spec.Parse(fx.name, src)
	if err != nil {
		t.Fatalf("Parse(%q): %v", fx.name, err)
	}
	gotJSON := marshalSymbols(t, got)

	if *updateSymbolGolden {
		if err := os.WriteFile(fx.golden, gotJSON, 0o644); err != nil {
			t.Fatalf("writing golden: %v", err)
		}
		return
	}

	wantJSON, err := os.ReadFile(fx.golden)
	if err != nil {
		t.Fatalf("reading golden (run with -update to create it): %v", err)
	}
	var want []model.Symbol
	if err := json.Unmarshal(wantJSON, &want); err != nil {
		t.Fatalf("%s is not a symbol list: %v", fx.golden, err)
	}
	if !slices.Equal(want, got) {
		t.Errorf("%s differs from %s; rerun with -update if the change is intended:\n%s",
			fx.name, fx.golden, diffSymbols(want, got))
		return
	}
	if !bytes.Equal(wantJSON, gotJSON) {
		t.Errorf("%s is not in canonical form; rerun with -update", fx.golden)
	}
}

// marshalSymbols renders symbols the way the goldens are committed: two-space
// indent, one array entry per line block, trailing newline.
func marshalSymbols(t *testing.T, syms []model.Symbol) []byte {
	t.Helper()
	if syms == nil {
		syms = []model.Symbol{}
	}
	b, err := json.MarshalIndent(syms, "", "  ")
	if err != nil {
		t.Fatalf("marshalling symbols: %v", err)
	}
	return append(b, '\n')
}

// diffSymbols reports the first difference between the golden and the parsed
// symbols, so a failure names one symbol instead of dumping the whole slice.
func diffSymbols(want, got []model.Symbol) string {
	if len(want) != len(got) {
		return fmt.Sprintf("symbol count: golden %d, parsed %d\n--- golden ---\n%s\n--- parsed ---\n%s",
			len(want), len(got), symbolSummary(want), symbolSummary(got))
	}
	for i := range want {
		if want[i] == got[i] {
			continue
		}
		return fmt.Sprintf("symbol %d (%s) differs:\n--- golden ---\n%s\n--- parsed ---\n%s",
			i, want[i].Name, describeSymbol(want[i]), describeSymbol(got[i]))
	}
	return ""
}

// symbolSummary lists the symbols as `line:kind name(receiver)`, one per line.
func symbolSummary(syms []model.Symbol) string {
	if len(syms) == 0 {
		return "(none)"
	}
	lines := make([]string, len(syms))
	for i, s := range syms {
		lines[i] = fmt.Sprintf("%4d:%-8s %s", s.StartLine, s.Kind, s.Name)
		if s.Receiver != "" {
			lines[i] += "(" + s.Receiver + ")"
		}
	}
	return strings.Join(lines, "\n")
}

// describeSymbol renders one symbol as indented JSON.
func describeSymbol(s model.Symbol) string {
	b, err := json.MarshalIndent(s, "  ", "  ")
	if err != nil {
		return fmt.Sprintf("  %+v", s)
	}
	return "  " + string(b)
}
