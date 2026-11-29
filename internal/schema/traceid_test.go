package schema

import (
	"testing"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/reqmd-import/exchange"
)

// TestTraceRefPatternMatchesRenderer guards the one value that exists twice:
// reqmd validates every trace ref against the built-in pattern, while the
// renderer rejects a ref before writing it, using its own copy (reqmd-import is
// a separate module and must not link reqmd core). Nothing but this test binds
// the two, so a change on either side fails here instead of in a user's tree.
func TestTraceRefPatternMatchesRenderer(t *testing.T) {
	var trace map[string]any
	for _, a := range builtinDefs {
		if a.Name == model.AttrTrace {
			trace = a.Definition
		}
	}
	if trace == nil {
		t.Fatal("trace is not a built-in attribute")
	}
	items, ok := trace["items"].(map[string]any)
	if !ok {
		t.Fatal("trace has no item definition")
	}
	pattern, _ := items["pattern"].(string)
	if pattern == "" {
		t.Fatal("trace items have no pattern")
	}
	if got := exchange.TraceRefPattern.String(); got != pattern {
		t.Errorf("trace-ref grammar drifted between the two modules:\n  exchange.IsTraceRef: %s\n  builtin trace items: %s", got, pattern)
	}
}
