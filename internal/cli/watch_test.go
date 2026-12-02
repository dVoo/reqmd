package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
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
// while the tree stopped being checkable. The event carries exit_code 1 — the code
// a cold run fails a command-level cycle error with — never 0, which would read as
// "the tree is fine".
func TestWriteWatchErrorEmitsEvent(t *testing.T) {
	for _, err := range []error{
		errors.New(`compiling filter "nosuch == \"x\"": filter references unknown attribute "nosuch": not declared in any schema.yaml`),
		errors.New("discovering documents: no schema.yaml found under spec"),
	} {
		var buf bytes.Buffer
		if writeErr := writeWatchError(&buf, err); writeErr != nil {
			t.Fatalf("writeWatchError: %v", writeErr)
		}
		var ev watchEvent
		if unmarshalErr := json.Unmarshal(buf.Bytes(), &ev); unmarshalErr != nil {
			t.Fatalf("unmarshal: %v", unmarshalErr)
		}
		if ev.Event != "error" || ev.Error != err.Error() {
			t.Errorf("event = %+v, want an error event carrying the failure", ev)
		}
		if ev.ExitCode != 1 {
			t.Errorf("exit_code = %d, want 1 for %q", ev.ExitCode, err)
		}
		// An error event publishes no report, so its counts are zero by
		// construction rather than a measurement of the tree.
		if ev.Reqs != 0 || ev.Errors != 0 || ev.Warnings != 0 {
			t.Errorf("event = %+v, want reqs/errors/warnings at zero", ev)
		}
	}
}

// syncBuffer is a bytes.Buffer safe for concurrent use: the resident loop writes
// from its own goroutine while the test polls what it has written so far.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// events parses the NDJSON lines written so far, ignoring a line that is still
// being written.
func (b *syncBuffer) events(t *testing.T) []watchEvent {
	t.Helper()
	var out []watchEvent
	for _, line := range strings.Split(b.String(), "\n") {
		if line == "" {
			continue
		}
		var ev watchEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			continue // a partially written line
		}
		out = append(out, ev)
	}
	return out
}

// waitForEvent polls the resident loop's output until an event matching want
// appears. The loop is fed by a real filesystem watcher, so an edit made before
// the watcher was installed is simply lost: the caller rewrites (with different
// bytes, since an identical write is a no-op) while this waits.
func waitForEvent(t *testing.T, out *syncBuffer, what string, want func(watchEvent) bool) watchEvent {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		for _, ev := range out.events(t) {
			if want(ev) {
				return ev
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no %s event within the deadline; events so far:\n%s", what, out.String())
	return watchEvent{}
}

// watchFilterSchema declares the attribute the filter names, until the schema is
// written without it. note makes two spellings of the same state differ, which is
// what lets the test re-deliver an edit the watcher never saw.
func watchFilterSchema(withNosuch bool, note string) string {
	s := `$schema: https://json-schema.org/draft/2020-12/schema
title: Software
description: ` + note + `
type: object
properties:
  variant:
    type: string
    enum: [Base, Premium]
`
	if withNosuch {
		s += "  nosuch:\n    type: string\n"
	}
	return s + `x-reqmd:
  document-id: sw
`
}

// TestRunWatch_SurvivesAFilterFailureEndToEnd drives the resident loop the way a
// developer does: `watch --json` on a tree whose --filter compiles, then a schema
// edit that removes the declaration the filter names. The cycle cannot be
// applied, so the loop must emit the error event (exit_code 1, the message), stay
// alive, and converge on the cold answer once the declaration is back — a
// resident session that exited, or that reported a tree it could not check, would
// leave the developer with a false verdict.
func TestRunWatch_SurvivesAFilterFailureEndToEnd(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Parser", "status: approved\nvariant: Base\n"))
	schemaPath := filepath.Join(root, "sw", "schema.yaml")
	writeFile(t, root, "sw/schema.yaml", watchFilterSchema(true, "declared"))

	out := new(syncBuffer)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- runWatchContext(ctx, root, checkOptions{filterExpr: `variant == "Base" || nosuch == "x"`, jsonOutput: true}, 20*time.Millisecond, out)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Error("the watch loop did not stop after the context was cancelled")
		}
	})

	if ev := waitForEvent(t, out, "initial", func(ev watchEvent) bool { return ev.Event == "initial" }); ev.ExitCode != 0 || ev.Reqs != 1 {
		t.Fatalf("initial event = %+v, want exit_code 0 and one requirement", ev)
	}

	// Break the filter by removing the declaration it names, re-delivering the
	// edit until the watcher reports it.
	var errEv watchEvent
	deadline := time.Now().Add(10 * time.Second)
	for i := 0; errEv.Event == "" && time.Now().Before(deadline); i++ {
		writeFile(t, root, "sw/schema.yaml", watchFilterSchema(false, fmt.Sprintf("attempt %d", i)))
		for _, ev := range out.events(t) {
			if ev.Event == "error" {
				errEv = ev
			}
		}
		if errEv.Event == "" {
			time.Sleep(100 * time.Millisecond)
		}
	}
	if errEv.Event != "error" {
		t.Fatalf("no error event after the schema stopped declaring the filter's attribute; events:\n%s", out.String())
	}
	if errEv.ExitCode != 1 {
		t.Errorf("error event exit_code = %d, want 1", errEv.ExitCode)
	}
	if !strings.Contains(errEv.Error, `unknown attribute "nosuch"`) {
		t.Errorf("error event = %q, want the filter compile failure", errEv.Error)
	}

	// The fix: the declaration is back. The session is still alive (it never
	// exited), and the next applied cycle reports the cold answer.
	got := runWatchAgain(t, out, root, schemaPath, "fixed")
	if got.ExitCode != 0 {
		t.Errorf("update event exit_code = %d, want 0 after the fix (%+v)", got.ExitCode, got)
	}
	if got.Reqs != 1 {
		t.Errorf("update event reqs = %d, want 1", got.Reqs)
	}
	select {
	case err := <-done:
		t.Fatalf("the watch loop returned (%v) instead of staying alive", err)
	default:
	}
}

// runWatchAgain rewrites the schema with the declaration restored until the loop
// reports an applied cycle, and returns that event. A rewritten schema that the
// watcher never saw is retried with a different description, because an
// identical write is a no-op for the resident cycle.
func runWatchAgain(t *testing.T, out *syncBuffer, root, schemaPath, note string) watchEvent {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for i := 0; time.Now().Before(deadline); i++ {
		writeFile(t, root, "sw/schema.yaml", watchFilterSchema(true, fmt.Sprintf("%s %d", note, i)))
		for _, ev := range out.events(t) {
			if ev.Event == "update" {
				return ev
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("no applied cycle after the declaration was restored; events:\n%s", out.String())
	return watchEvent{}
}

// TestWatch_UncompilableFilterExitsOne pins the documented startup-failure list:
// a --filter that does not compile against the schemas on disk is a session that
// cannot start, so `watch` reports it and exits 1 like any other command that
// could not run — it never starts a loop that would have to evaluate the tree
// unfiltered.
func TestWatch_UncompilableFilterExitsOne(t *testing.T) {
	root := writeVariantSpec(t)
	done := make(chan error, 1)
	go func() {
		_, err := runCmd(t, NewRootCmd(""), "watch", root, "--filter", `nosuch == "x"`)
		done <- err
	}()
	finished := false
	t.Cleanup(func() {
		if finished {
			return
		}
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Error("watch is still running: an uncompilable --filter never failed the open")
		}
	})

	select {
	case err := <-done:
		finished = true
		if err == nil || !strings.Contains(err.Error(), `unknown attribute "nosuch"`) {
			t.Fatalf("watch with an uncompilable --filter = %v, want the compile failure", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("watch started its loop despite an uncompilable --filter")
	}
}
