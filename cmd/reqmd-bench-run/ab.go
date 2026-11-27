package main

// A/B mode and output-parity checking for the benchmark runner.
//
// The timed side runs both binaries over the same corpus, alternating which one
// goes first each round, and reports the median wall time and the exact peak RSS
// per binary plus the deltas between them. Parity is a separate, untimed pass:
// both binaries run once with stdout captured to a temp file and the results are
// compared byte for byte (and, for commands that write files, file by file).
// Capture never happens inside a timed run, because a pipe or a file target
// changes the writer's cost.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// comparison is the per-command A/B summary row. Deltas are new relative to
// old in percent, so negative means the new binary is faster or smaller.
type comparison struct {
	Scale         string  `json:"scale"`
	Command       string  `json:"command"`
	TotalReqs     int     `json:"total_reqs"`
	WallOldMs     int64   `json:"wall_old_ms"`
	WallNewMs     int64   `json:"wall_new_ms"`
	WallDeltaPct  float64 `json:"wall_delta_pct"`
	RSSOldKB      int64   `json:"rss_old_kb"`
	RSSNewKB      int64   `json:"rss_new_kb"`
	RSSDeltaPct   float64 `json:"rss_delta_pct"`
	ReqsPerSecOld float64 `json:"reqs_per_sec_old"`
	ReqsPerSecNew float64 `json:"reqs_per_sec_new"`
}

// parityResult is one command's untimed old-vs-new comparison. FilesEqual is
// nil for commands that write no files.
type parityResult struct {
	Scale       string `json:"scale,omitempty"`
	Command     string `json:"command"`
	ExitOld     int    `json:"exit_old"`
	ExitNew     int    `json:"exit_new"`
	StdoutEqual bool   `json:"stdout_equal"`
	FilesEqual  *bool  `json:"files_equal,omitempty"`
	DiffHint    string `json:"diff_hint,omitempty"`
}

// ok reports whether the two binaries agreed on this command.
func (p parityResult) ok() bool {
	if p.ExitOld != p.ExitNew || !p.StdoutEqual {
		return false
	}
	return p.FilesEqual == nil || *p.FilesEqual
}

// deltaPct is new relative to old, in percent, rounded to two decimals. A zero
// baseline yields 0: a percentage against nothing would read as a huge
// regression rather than as missing data.
func deltaPct(old, new int64) float64 {
	if old == 0 {
		return 0
	}
	return math.Round(float64(new-old)/float64(old)*10000) / 100
}

// reqsPerSec is the throughput of one measurement, rounded to one decimal.
func reqsPerSec(reqs int, wallMs int64) float64 {
	if wallMs <= 0 {
		return 0
	}
	return math.Round(float64(reqs)/(float64(wallMs)/1000)*10) / 10
}

func newComparison(oldM, newM measurement) comparison {
	return comparison{
		Scale:         oldM.Scale,
		Command:       oldM.Command,
		TotalReqs:     oldM.TotalReqs,
		WallOldMs:     oldM.WallMs,
		WallNewMs:     newM.WallMs,
		WallDeltaPct:  deltaPct(oldM.WallMs, newM.WallMs),
		RSSOldKB:      oldM.PeakRSSKB,
		RSSNewKB:      newM.PeakRSSKB,
		RSSDeltaPct:   deltaPct(oldM.PeakRSSKB, newM.PeakRSSKB),
		ReqsPerSecOld: reqsPerSec(oldM.TotalReqs, oldM.WallMs),
		ReqsPerSecNew: reqsPerSec(newM.TotalReqs, newM.WallMs),
	}
}

// parseEnv parses "K=V,K=V" into the process environment to pass to every run.
// It fails on anything that is not a K=V pair, because a typo would otherwise
// silently measure the unconfigured binary.
func parseEnv(s string) (map[string]string, []string, error) {
	m := map[string]string{}
	var pairs []string
	for part := range strings.SplitSeq(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, found := strings.Cut(part, "=")
		k = strings.TrimSpace(k)
		if !found || k == "" || strings.ContainsAny(k, " \t") {
			return nil, nil, fmt.Errorf("%q is not K=V", part)
		}
		if _, dup := m[k]; dup {
			return nil, nil, fmt.Errorf("%q is set twice", k)
		}
		m[k] = v
		pairs = append(pairs, k+"="+v)
	}
	slices.Sort(pairs)
	return m, pairs, nil
}

// envFor returns the child environment: nil keeps the harness environment when
// no -env was given.
func envFor(pairs []string) []string {
	if len(pairs) == 0 {
		return nil
	}
	return append(os.Environ(), pairs...)
}

// measurePair times both binaries on one command, alternating the order every
// round so that neither side systematically runs on a colder page cache. Each
// side writes to its own output directory, cleared before its timed run, so a
// write-if-changed exporter cannot make the second side look faster.
func measurePair(oldBin, newBin string, meta measMeta, c cmd, runs int) (measurement, measurement) {
	meta.Command = c.name
	oldCmd, newCmd := c, c
	if c.outDir != "" {
		oldCmd = c.withOut(c.outDir + "-old")
		newCmd = c.withOut(c.outDir + "-new")
	}
	type side struct {
		bin string
		c   cmd
		acc acc
	}
	oldSide := side{bin: oldBin, c: oldCmd}
	newSide := side{bin: newBin, c: newCmd}
	for i := range runs {
		order := []*side{&oldSide, &newSide}
		if i%2 == 1 {
			order = []*side{&newSide, &oldSide}
		}
		for _, s := range order {
			wall, rss, exit := measureOnce(s.bin, s.c)
			s.acc.add(wall, rss, exit)
		}
	}
	return oldSide.acc.measurement(meta, filepath.Base(oldBin), runs), newSide.acc.measurement(meta, filepath.Base(newBin), runs)
}

// runParity runs both binaries once per parity command, outside the timed runs,
// and compares exit codes, stdout bytes and produced files.
func runParity(oldBin, newBin string, cmds []cmd, work string) []parityResult {
	out := make([]parityResult, 0, len(cmds))
	for _, c := range cmds {
		out = append(out, checkParity(oldBin, newBin, c, work))
	}
	return out
}

func checkParity(oldBin, newBin string, c cmd, work string) parityResult {
	oldCmd, newCmd := c, c
	if c.outDir != "" {
		oldCmd = c.withOut(c.outDir + "-old")
		newCmd = c.withOut(c.outDir + "-new")
		_ = os.RemoveAll(oldCmd.outDir)
		_ = os.RemoveAll(newCmd.outDir)
	}
	oldExit, oldStdout := capture(oldBin, oldCmd.args, work)
	newExit, newStdout := capture(newBin, newCmd.args, work)
	res := compareStreams(c.name, oldExit, newExit, oldStdout, newStdout)
	if c.outDir != "" {
		equal, hint := compareTrees(oldCmd.outDir, newCmd.outDir)
		res.FilesEqual = &equal
		if hint != "" {
			res.DiffHint = joinHint(res.DiffHint, hint)
		}
		_ = os.RemoveAll(oldCmd.outDir)
		_ = os.RemoveAll(newCmd.outDir)
	}
	return res
}

// capture runs one binary with stdout redirected to a temp file and returns its
// exit code and the captured bytes. The file lives in the work dir and is
// deleted before returning.
func capture(bin string, args []string, work string) (int, []byte) {
	f, err := os.CreateTemp(work, "parity-stdout-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "parity capture: %v\n", err)
		return -1, nil
	}
	name := f.Name()
	defer func() { _ = os.Remove(name) }()
	c := exec.CommandContext(context.Background(), bin, args...)
	c.Env = runEnv
	c.Stdout = f
	c.Stderr = io.Discard
	runErr := c.Run()
	if closeErr := f.Close(); closeErr != nil {
		fmt.Fprintf(os.Stderr, "parity capture: %v\n", closeErr)
	}
	out, readErr := os.ReadFile(name)
	if readErr != nil {
		fmt.Fprintf(os.Stderr, "parity capture: %v\n", readErr)
	}
	exit := -1
	if c.ProcessState != nil {
		exit = c.ProcessState.ExitCode()
	}
	if runErr != nil && c.ProcessState == nil {
		fmt.Fprintf(os.Stderr, "parity run %s: %v\n", bin, runErr)
	}
	return exit, out
}

// compareStreams is the stdout/exit-code half of a parity check.
func compareStreams(name string, exitOld, exitNew int, oldOut, newOut []byte) parityResult {
	res := parityResult{
		Command:     name,
		ExitOld:     exitOld,
		ExitNew:     exitNew,
		StdoutEqual: bytes.Equal(oldOut, newOut),
	}
	if exitOld != exitNew {
		res.DiffHint = joinHint(res.DiffHint, fmt.Sprintf("exit %d vs %d", exitOld, exitNew))
	}
	if !res.StdoutEqual {
		res.DiffHint = joinHint(res.DiffHint, stdoutHint(oldOut, newOut))
	}
	return res
}

// stdoutHint locates the first differing byte and quotes a short excerpt of each
// side, so a report says where the outputs split rather than only that they did.
func stdoutHint(oldOut, newOut []byte) string {
	i := 0
	for i < len(oldOut) && i < len(newOut) && oldOut[i] == newOut[i] {
		i++
	}
	return fmt.Sprintf("stdout differs at byte %d (old %d B, new %d B): old %q new %q",
		i, len(oldOut), len(newOut), excerpt(oldOut, i), excerpt(newOut, i))
}

func excerpt(b []byte, from int) string {
	const n = 40
	if from >= len(b) {
		return "<eof>"
	}
	return string(b[from:min(from+n, len(b))])
}

func joinHint(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + "; " + b
}

// compareTrees compares two produced output directories file by file over sorted
// relative paths.
func compareTrees(dirOld, dirNew string) (bool, string) {
	oldFiles, newFiles := dirDigest(dirOld), dirDigest(dirNew)
	names := make([]string, 0, len(oldFiles)+len(newFiles))
	for name := range oldFiles {
		names = append(names, name)
	}
	for name := range newFiles {
		if _, ok := oldFiles[name]; !ok {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		hOld, inOld := oldFiles[name]
		hNew, inNew := newFiles[name]
		switch {
		case !inOld:
			return false, "new writes " + name
		case !inNew:
			return false, "old writes " + name + " only"
		case hOld != hNew:
			return false, "content differs: " + name
		}
	}
	return true, ""
}

// dirDigest maps every file under dir to its sha256, keyed by slash-relative
// path. A missing directory digests to an empty map, so a command that writes
// nothing is a visible mismatch instead of an error.
func dirDigest(dir string) map[string]string {
	digests := map[string]string{}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(dir, p)
		if relErr != nil {
			return nil
		}
		body, readErr := os.ReadFile(p)
		if readErr != nil {
			return nil
		}
		sum := sha256.Sum256(body)
		digests[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})
	return digests
}
