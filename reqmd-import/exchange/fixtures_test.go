package exchange

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// schemaPath is the published contract this format claims to implement. The
// fixtures below are the shared corpus a third-party producer can copy: every
// valid bundle must satisfy both the schema (shape) and Build (semantics), and
// every invalid bundle names the rule it breaks.
const schemaPath = "../../site/static/exchange/v1/schema.json"

// validFixtures must pass the schema and Build.
var validFixtures = []string{
	"doors-sections.json",
	"code-proxies.json",
	"status-mapping.json",
	"cross-document-link.json",
	"schema-only.json",
}

// invalidFixtures must be rejected, at decode time (unknown or reserved field,
// nesting guard) or at build time (missing required field, bad grammar,
// duplicate key). TestFixtures_InvalidBundlesAreRejected asserts only that: which
// rule each one breaks, and the wording of its message, is the fixture's own
// business — the corpus's job is that the published schema and the renderer
// agree about what is legal, not to restate every error here.
var invalidFixtures = []string{
	"missing-kind.json",
	"requirement-without-key.json",
	"requirement-without-title.json",
	"duplicate-key.json",
	"unresolved-link.json",
	"link-to-section.json",
	"section-links.json",
	"unknown-document-link.json",
	"undeclared-field.json",
	"missing-required.json",
	"reserved-field.json",
	"reserved-properties.json",
	"fields-without-properties.json",
	"nested-field-value.json",
	"null-field-value.json",
	"null-list-item.json",
	"bad-attribute-name.json",
	"title-line-break.json",
	"body-heading.json",
	"key-with-slash.json",
	"ref-outside-id-grammar.json",
	"duplicate-derived-id.json",
	"duplicate-document-id.json",
	"escaping-dir.json",
	"duplicate-output-path.json",
	"empty-documents.json",
	"duplicate-document-key.json",
	"document-title-missing.json",
	"document-key-slash.json",
	"depth-budget.json",
	"wrong-schema-url.json",
}

// TestFixtures_SchemaAcceptsValidBundles is the neutrality check: the published
// schema alone accepts every well-formed bundle, with no Go-specific knowledge.
func TestFixtures_SchemaAcceptsValidBundles(t *testing.T) {
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read published schema: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("parse published schema: %v", err)
	}
	// The published schema declares Draft 2020-12 itself; no format assertions:
	// the corpus's job is shape, and a producer's tooling decides about formats.
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemaPath, doc); err != nil {
		t.Fatalf("add published schema: %v", err)
	}
	resolved, err := compiler.Compile(schemaPath)
	if err != nil {
		t.Fatalf("compile published schema: %v", err)
	}

	for _, name := range validFixtures {
		t.Run(name, func(t *testing.T) {
			var doc any
			if err := json.Unmarshal(readFixture(t, filepath.Join("valid", name)), &doc); err != nil {
				t.Fatalf("fixture is not valid JSON: %v", err)
			}
			if err := resolved.Validate(doc); err != nil {
				t.Errorf("published schema rejects a valid bundle: %v", err)
			}
		})
	}
}

// TestFixtures_ValidBundlesBuild verifies every valid fixture renders.
func TestFixtures_ValidBundlesBuild(t *testing.T) {
	for _, name := range validFixtures {
		t.Run(name, func(t *testing.T) {
			b, err := Decode(strings.NewReader(string(readFixture(t, filepath.Join("valid", name)))))
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			if _, err := b.Build(); err != nil {
				t.Errorf("valid fixture rejected: %v", err)
			}
		})
	}
}

// TestFixtures_InvalidBundlesAreRejected verifies the corpus's negative half:
// nothing in it renders. A rejection at decode time (unknown field, nesting
// guard) counts the same as one at build time — both are loud.
func TestFixtures_InvalidBundlesAreRejected(t *testing.T) {
	for _, name := range invalidFixtures {
		t.Run(name, func(t *testing.T) {
			b, err := Decode(strings.NewReader(string(readFixture(t, filepath.Join("invalid", name)))))
			if err != nil {
				return
			}
			if _, err := b.Build(); err == nil {
				t.Fatalf("invalid fixture %s was accepted", name)
			}
		})
	}
}

// TestFixtures_PublishedSchemaPinsTheTraceGrammar keeps the third copy of the
// trace-ref grammar honest: the renderer's copy is bound to reqmd's built-in by
// internal/schema's test, and the published schema is bound to the renderer's
// copy here. Otherwise a producer validating against schema.json could be told
// the opposite of what the renderer accepts.
func TestFixtures_PublishedSchemaPinsTheTraceGrammar(t *testing.T) {
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read published schema: %v", err)
	}
	var spec struct {
		Defs struct {
			Item struct {
				Properties struct {
					Refs struct {
						Items struct {
							Pattern string `json:"pattern"`
						} `json:"items"`
					} `json:"refs"`
				} `json:"properties"`
			} `json:"item"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse published schema: %v", err)
	}
	if got, want := spec.Defs.Item.Properties.Refs.Items.Pattern, TraceRefPattern.String(); got != want {
		t.Errorf("published schema refs pattern drifted from the renderer:\n  schema.json: %s\n  exchange:    %s", got, want)
	}
}

// readFixture loads one fixture from the corpus.
func readFixture(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", rel))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return data
}
