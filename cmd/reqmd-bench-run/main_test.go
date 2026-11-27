package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeltaPct(t *testing.T) {
	cases := []struct {
		name     string
		old, new int64
		want     float64
	}{
		{"identical", 100, 100, 0},
		{"faster", 100, 50, -50},
		{"slower", 100, 150, 50},
		{"rounds to two decimals", 3, 1, -66.67},
		{"zero baseline is unknown, not infinite", 0, 42, 0},
		{"negative baseline is n/a", 0, 0, 0},
	}
	for _, c := range cases {
		if got := deltaPct(c.old, c.new); got != c.want {
			t.Errorf("%s: deltaPct(%d, %d) = %v, want %v", c.name, c.old, c.new, got, c.want)
		}
	}
}

func TestReqsPerSec(t *testing.T) {
	if got := reqsPerSec(20000, 1000); got != 20000 {
		t.Errorf("reqsPerSec(20000, 1000) = %v, want 20000", got)
	}
	if got := reqsPerSec(20000, 500); got != 40000 {
		t.Errorf("reqsPerSec(20000, 500) = %v, want 40000", got)
	}
	if got := reqsPerSec(1234, 0); got != 0 {
		t.Errorf("reqsPerSec with no wall time = %v, want 0", got)
	}
}

func TestNewComparison(t *testing.T) {
	oldM := measurement{Scale: "20k reqs", Command: "check", TotalReqs: 20000, WallMs: 200, PeakRSSKB: 100 << 10}
	newM := measurement{Scale: "20k reqs", Command: "check", TotalReqs: 20000, WallMs: 150, PeakRSSKB: 80 << 10}
	c := newComparison(oldM, newM)
	if c.WallDeltaPct != -25 {
		t.Errorf("wall delta = %v, want -25", c.WallDeltaPct)
	}
	if c.RSSDeltaPct != -20 {
		t.Errorf("rss delta = %v, want -20", c.RSSDeltaPct)
	}
	if c.ReqsPerSecOld != 100000 || c.ReqsPerSecNew != 133333.3 {
		t.Errorf("reqs/sec = %v/%v, want 100000/133333.3", c.ReqsPerSecOld, c.ReqsPerSecNew)
	}
	if c.TotalReqs != 20000 || c.Command != "check" {
		t.Errorf("comparison lost its identity: %+v", c)
	}
}

func TestIdenticalBinariesAreZeroDelta(t *testing.T) {
	a := measurement{WallMs: 210, PeakRSSKB: 4096, TotalReqs: 100}
	c := newComparison(a, a)
	if c.WallDeltaPct != 0 || c.RSSDeltaPct != 0 {
		t.Errorf("same measurement must compare as 0%%: %+v", c)
	}
}

func TestParseEnv(t *testing.T) {
	m, pairs, err := parseEnv("GOMAXPROCS=4, GOMEMLIMIT=3GiB ,REQMD_GOGC=100")
	if err != nil {
		t.Fatalf("parseEnv: %v", err)
	}
	want := map[string]string{"GOMAXPROCS": "4", "GOMEMLIMIT": "3GiB", "REQMD_GOGC": "100"}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("env[%s] = %q, want %q", k, m[k], v)
		}
	}
	if len(pairs) != 3 || pairs[0] != "GOMAXPROCS=4" {
		t.Errorf("pairs = %v, want sorted K=V list", pairs)
	}

	if m, pairs, err := parseEnv(""); err != nil || len(m) != 0 || pairs != nil {
		t.Errorf("empty -env = (%v, %v, %v), want nothing", m, pairs, err)
	}

	for _, bad := range []string{"GOMAXPROCS", "=4", "A=1,A=2", "GOMAX PROCS=4"} {
		if _, _, err := parseEnv(bad); err == nil {
			t.Errorf("parseEnv(%q) accepted an invalid env", bad)
		}
	}
}

func TestEnvFor(t *testing.T) {
	if got := envFor(nil); got != nil {
		t.Errorf("envFor(nil) = %v, want nil (inherit)", got)
	}
	got := envFor([]string{"A=1"})
	if len(got) != len(os.Environ())+1 || got[len(got)-1] != "A=1" {
		t.Errorf("envFor did not append to the inherited environment")
	}
}

func TestCompareStreams(t *testing.T) {
	same := compareStreams("check --json", 0, 0, []byte("{}"), []byte("{}"))
	if !same.ok() || same.DiffHint != "" {
		t.Errorf("equal outputs flagged: %+v", same)
	}

	diffOut := compareStreams("check --json", 0, 0, []byte(`{"count":1}`), []byte(`{"count":2}`))
	if diffOut.ok() || diffOut.StdoutEqual {
		t.Errorf("differing stdout not flagged: %+v", diffOut)
	}
	if diffOut.DiffHint == "" {
		t.Error("differing stdout has no diff hint")
	}

	diffExit := compareStreams("check", 0, 1, nil, nil)
	if diffExit.ok() || diffExit.StdoutEqual != true {
		t.Errorf("differing exit codes not flagged: %+v", diffExit)
	}
	if diffExit.DiffHint == "" {
		t.Error("differing exit code has no diff hint")
	}

	// A differing exit code alone must not claim the stdout differed.
	if !diffExit.StdoutEqual {
		t.Error("identical empty stdout reported as different")
	}
}

func TestStdoutHintPointsAtFirstDifference(t *testing.T) {
	hint := stdoutHint([]byte("aaaa-bbbb"), []byte("aaaa-cbbb"))
	if want := "byte 5"; !strings.Contains(hint, want) {
		t.Errorf("hint %q does not name %q", hint, want)
	}
	if hint := stdoutHint(nil, []byte("x")); !strings.Contains(hint, "byte 0") {
		t.Errorf("hint %q does not name byte 0", hint)
	}
}

func TestCompareTrees(t *testing.T) {
	// pair writes two fresh dirs under its own root, so each case starts clean.
	pair := func(t *testing.T, oldFiles, newFiles map[string]string) (string, string) {
		t.Helper()
		root := t.TempDir()
		oldDir, newDir := filepath.Join(root, "old"), filepath.Join(root, "new")
		writeTree(t, oldDir, oldFiles)
		writeTree(t, newDir, newFiles)
		return oldDir, newDir
	}

	same := map[string]string{"a/one.csv": "id,title\n", "b/two.csv": "x\n"}
	oldDir, newDir := pair(t, same, same)
	if equal, hint := compareTrees(oldDir, newDir); !equal {
		t.Errorf("identical trees differ: %s", hint)
	}

	// Same paths, different bytes.
	oldDir, newDir = pair(t, same, map[string]string{"a/one.csv": "id,title\n", "b/two.csv": "y\n"})
	if equal, hint := compareTrees(oldDir, newDir); equal || !strings.Contains(hint, "content differs: b/two.csv") {
		t.Errorf("content change = (%v, %q), want mismatch naming b/two.csv", equal, hint)
	}

	// A file only the old binary wrote.
	oldDir, newDir = pair(t, same, map[string]string{"a/one.csv": "id,title\n"})
	if equal, hint := compareTrees(oldDir, newDir); equal || !strings.Contains(hint, "old writes b/two.csv only") {
		t.Errorf("missing file = (%v, %q), want old-only hint", equal, hint)
	}

	// A file only the new binary wrote.
	oldDir, newDir = pair(t, map[string]string{"a/one.csv": "id,title\n"}, map[string]string{"a/one.csv": "id,title\n", "c/three.csv": "z\n"})
	if equal, hint := compareTrees(oldDir, newDir); equal || !strings.Contains(hint, "new writes c/three.csv") {
		t.Errorf("extra file = (%v, %q), want new-only hint", equal, hint)
	}

	// Two absent dirs digest to nothing attached, and compare equal.
	root := t.TempDir()
	if equal, hint := compareTrees(filepath.Join(root, "missing-a"), filepath.Join(root, "missing-b")); !equal {
		t.Errorf("two absent dirs must compare equal, got %q", hint)
	}
}

func TestParityResultOK(t *testing.T) {
	yes, no := true, false
	cases := []struct {
		name string
		res  parityResult
		want bool
	}{
		{"all equal no files", parityResult{ExitOld: 0, ExitNew: 0, StdoutEqual: true}, true},
		{"all equal with files", parityResult{StdoutEqual: true, FilesEqual: &yes}, true},
		{"files differ", parityResult{StdoutEqual: true, FilesEqual: &no}, false},
		{"stdout differs", parityResult{StdoutEqual: false}, false},
		{"exit differs", parityResult{ExitOld: 0, ExitNew: 1, StdoutEqual: true}, false},
	}
	for _, c := range cases {
		if got := c.res.ok(); got != c.want {
			t.Errorf("%s: ok() = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestWithOut(t *testing.T) {
	plain := cmd{name: "check", args: []string{"check", "root"}}
	if got := plain.withOut("/tmp/x"); got.outDir != "" || got.args[1] != "root" {
		t.Errorf("withOut touched a command that writes no files: %+v", got)
	}

	html := cmd{name: "export html", args: []string{"export", "html", "root", "-o", "/tmp/out"}, outDir: "/tmp/out"}
	moved := html.withOut("/tmp/out-old")
	if moved.outDir != "/tmp/out-old" || moved.args[len(moved.args)-1] != "/tmp/out-old" {
		t.Errorf("withOut = %+v, want -o dir replaced", moved)
	}
	if html.args[len(html.args)-1] != "/tmp/out" {
		t.Errorf("withOut mutated the original args: %v", html.args)
	}
}

func TestBenchCommandsResults(t *testing.T) {
	names := func(cmds []cmd) []string {
		out := make([]string, 0, len(cmds))
		for _, c := range cmds {
			out = append(out, c.name)
		}
		return out
	}

	base := names(benchCommands("root", "/tmp/html", ""))
	if len(base) != 5 || base[0] != "check" || base[4] != "export html" {
		t.Errorf("without results = %v, want the five classic commands", base)
	}

	withResults := benchCommands("root", "/tmp/html", "/tmp/results.ctrf.json")
	if len(withResults) != 7 {
		t.Fatalf("with results = %v, want two extra commands", names(withResults))
	}
	for _, c := range withResults[5:] {
		if !strings.Contains(strings.Join(c.args, " "), "--results /tmp/results.ctrf.json") {
			t.Errorf("%s does not pass --results: %v", c.name, c.args)
		}
	}
}

func TestParityCommands(t *testing.T) {
	cmds := parityCommands("root", "/tmp/csv")
	want := []string{"check", "check --json", "ls --json", "stats --json", "export csv"}
	if len(cmds) != len(want) {
		t.Fatalf("parity commands = %d, want %d", len(cmds), len(want))
	}
	for i, c := range cmds {
		if c.name != want[i] {
			t.Errorf("parity command %d = %q, want %q", i, c.name, want[i])
		}
	}
	if cmds[4].outDir != "/tmp/csv" {
		t.Errorf("export csv does not declare its output dir: %+v", cmds[4])
	}
}

func TestDirHasFiles(t *testing.T) {
	root := t.TempDir()
	if dirHasFiles(filepath.Join(root, "missing")) {
		t.Error("missing dir reported as populated")
	}
	if err := os.MkdirAll(filepath.Join(root, "empty"), 0o750); err != nil {
		t.Fatal(err)
	}
	if dirHasFiles(filepath.Join(root, "empty")) {
		t.Error("empty dir reported as populated")
	}
	writeTree(t, root, map[string]string{"one/x.md": "x"})
	if !dirHasFiles(root) {
		t.Error("populated dir reported as empty")
	}
}

func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAccMeasurement(t *testing.T) {
	verbose := false
	flagVerbose = &verbose

	var a acc
	a.add(100, 2048, 0)
	a.add(50, 4096, 1)
	a.add(75, 1024, 0)

	m := a.measurement(measMeta{Scale: "20k reqs", Command: "check", TotalReqs: 20000, Docs: 3}, "old", 3)
	if m.WallMs != 75 {
		t.Errorf("median = %d, want 75", m.WallMs)
	}
	if m.PeakRSSKB != 4096 {
		t.Errorf("peak RSS = %d, want the max across runs (4096)", m.PeakRSSKB)
	}
	if m.ExitCode != 0 {
		t.Errorf("exit code = %d, want the last run's (0)", m.ExitCode)
	}
	if m.Command != "check" || m.Scale != "20k reqs" || m.Binary != "old" || m.Runs != 3 {
		t.Errorf("measurement lost its identity: %+v", m)
	}
	if m.AllWallMs != nil {
		t.Errorf("per-run walls recorded without -verbose: %v", m.AllWallMs)
	}

	var empty acc
	if got := empty.measurement(measMeta{Command: "check"}, "", 0); got.WallMs != 0 || got.PeakRSSKB != 0 {
		t.Errorf("empty accumulator = %+v, want zero measurement", got)
	}
}
