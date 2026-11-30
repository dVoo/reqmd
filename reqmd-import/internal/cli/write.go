package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dVoo/reqmd/reqmd-import/exchange"
)

// legacyMarker is the pre-rename marker emitted by reqmd-code before the
// renderer moved to reqmd-import. It is still recognized so a re-run
// overwrites an existing generated tree instead of mistaking it for
// hand-authored content.
const legacyMarker = "<!-- reqmd-code: generated -->"

// Status is what the write policy did with one rendered file.
type Status string

const (
	StatusNew       Status = "new"
	StatusUpdated   Status = "updated"
	StatusUnchanged Status = "unchanged"
	StatusSkipped   Status = "skipped"
)

// Outcome is one rendered file and the write policy's decision for it.
type Outcome struct {
	Path   string
	Status Status
}

// Wrote reports whether the file was created or overwritten.
func (o Outcome) Wrote() bool { return o.Status == StatusNew || o.Status == StatusUpdated }

// Write applies every rendered file under outDir, creating directories as
// needed. A file is only rewritten when its content changed; existing content
// without the generated marker is reported as skipped and left untouched, so
// hand-authored files are never clobbered.
func Write(outDir string, files []exchange.File) ([]Outcome, error) {
	out := make([]Outcome, 0, len(files))
	for _, f := range files {
		status, err := writeIfChanged(filepath.Join(outDir, f.Path), f.Data)
		if err != nil {
			return nil, fmt.Errorf("write %s: %w", f.Path, err)
		}
		out = append(out, Outcome{Path: f.Path, Status: status})
	}
	return out, nil
}

func writeIfChanged(path string, data []byte) (Status, error) {
	existing, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", err
		}
		return StatusNew, os.WriteFile(path, data, 0o644)
	}
	if err != nil {
		return "", err
	}
	if !isGenerated(existing) {
		return StatusSkipped, nil
	}
	if bytes.Equal(existing, data) {
		return StatusUnchanged, nil
	}
	return StatusUpdated, os.WriteFile(path, data, 0o644)
}

// isGenerated reports whether content carries the generated marker.
func isGenerated(content []byte) bool {
	return bytes.Contains(content, []byte(exchange.GeneratedMarker)) || bytes.Contains(content, []byte(legacyMarker))
}
