package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/dVoo/reqmd/internal/reporter"
	"github.com/dVoo/reqmd/internal/workspace"
)

// TestWriteWatchEventCountsErrorsOnce pins the NDJSON contract: a cycle's
// "errors" is the one number the workspace already composed from graph
// findings, Pass 1 validation errors and parse errors. Adding the report's
// counts on top would report two errors for one bad attribute.
func TestWriteWatchEventCountsErrorsOnce(t *testing.T) {
	res := workspace.Result{
		Reqs:     3,
		Errors:   2, // one graph finding + one Pass 1 finding, as workspace counts them
		Warnings: 1,
		Duration: 5 * time.Millisecond,
	}
	report := &reporter.Report{
		TotalReqs:   3,
		ValErrors:   []reporter.ValidationError{{File: "a.md", ReqID: "REQ-1", Message: "bad"}},
		ParseErrors: []reporter.ParseError{{File: "b.md", Message: "boom"}},
	}

	var buf bytes.Buffer
	if err := writeWatchEvent(&buf, "cycle", res, report); err != nil {
		t.Fatalf("writeWatchEvent: %v", err)
	}
	var ev watchEvent
	if err := json.Unmarshal(buf.Bytes(), &ev); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if ev.Errors != 2 {
		t.Errorf("errors = %d, want 2 (the workspace total, not the report counts added again)", ev.Errors)
	}
	if ev.Warnings != 1 || ev.Reqs != 3 {
		t.Errorf("event = %+v, want warnings 1 and reqs 3", ev)
	}
}

// TestWriteWatchErrorEmitsEvent pins the failure channel: when a cycle cannot be
// applied, an NDJSON consumer must learn it, or it keeps the last good counts
// while the tree stopped being checkable.
func TestWriteWatchErrorEmitsEvent(t *testing.T) {
	var buf bytes.Buffer
	if err := writeWatchError(&buf, errors.New("discovering documents: no schema.yaml found under spec")); err != nil {
		t.Fatalf("writeWatchError: %v", err)
	}
	var ev watchEvent
	if err := json.Unmarshal(buf.Bytes(), &ev); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if ev.Event != "error" || ev.Error == "" {
		t.Errorf("event = %+v, want an error event carrying the failure", ev)
	}
}
