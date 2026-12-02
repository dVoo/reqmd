package verify_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dVoo/reqmd/internal/schema"
	"github.com/dVoo/reqmd/internal/verify"
)

// vendoredResultsBase is a shared results schema reachable only through its $id:
// a manual-results document composes it exactly like a spec document composes a
// vendored base.
const vendoredResultsBase = `$schema: https://json-schema.org/draft/2020-12/schema
$id: https://example.test/reqmd/results-base.json
title: Manual results base
type: object
properties:
  x-reqmd.outcome:
    type: string
  x-reqmd.verifier:
    type: string
  x-reqmd.evidence:
    type: string
  x-reqmd.verified-at:
    type: string
`

// manualResultsSchema composes the base by its canonical $id.
const manualResultsSchema = `$schema: https://json-schema.org/draft/2020-12/schema
title: Manual results
type: object
allOf:
  - $ref: https://example.test/reqmd/results-base.json
x-reqmd:
  level: verify-results
`

// manualResultDoc is one manual-results requirement.
const manualResultDoc = `# Manual results

## RES-001: Review
` + "```reqmd" + `
x-reqmd.outcome: pass
x-reqmd.verifier: Jane
x-reqmd.verified-at: "2024-01-15"
trace:
  - MEAS-001
` + "```" + `
`

// TestLoadMerged_ComposesVendoredID: the manual-results walk loads its schemas
// through the invocation's one registry, so a results schema that composes a
// vendored $id compiles instead of telling the user to vendor what they already
// vendored.
func TestLoadMerged_ComposesVendoredID(t *testing.T) {
	root := t.TempDir()
	vendored := filepath.Join(root, "schemas")
	if err := os.MkdirAll(vendored, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeFixture(t, filepath.Join(vendored, "base.yaml"), vendoredResultsBase)

	results := filepath.Join(root, "results")
	if err := os.MkdirAll(filepath.Join(results, "manual"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeFixture(t, filepath.Join(results, "manual", "schema.yaml"), manualResultsSchema)
	writeFixture(t, filepath.Join(results, "manual", "results.md"), manualResultDoc)

	reg, err := schema.NewSchemaRegistry([]string{vendored}, "")
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	merged, _, err := verify.LoadMerged([]string{results}, reg)
	if err != nil {
		t.Fatalf("LoadMerged with a composed results schema: %v", err)
	}
	if _, ok := merged[verify.ResultKey{Target: "MEAS-001"}]; !ok {
		t.Fatalf("merged = %v, want the manual result for MEAS-001", merged)
	}

	// Without the registry the canonical $id resolves to nothing, which is the
	// "vendor this schema" error a user who already vendored it must not see.
	if _, _, err := verify.LoadMerged([]string{results}, nil); err == nil {
		t.Fatal("LoadMerged without the registry resolved the vendored $id")
	}
}

// TestLoadMerged_SchemaDirIsNotAResultsDocument: the results walk skips the
// registry's directories, so a schema directory that happens to live inside the
// results tree is never discovered as a results document.
func TestLoadMerged_SchemaDirIsNotAResultsDocument(t *testing.T) {
	root := t.TempDir()
	results := filepath.Join(root, "results")
	vendored := filepath.Join(results, "schemas")
	if err := os.MkdirAll(vendored, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeFixture(t, filepath.Join(vendored, "schema.yaml"), vendoredResultsBase)
	// A file the walk would read as a manual-results document if the schema
	// directory were treated as one.
	writeFixture(t, filepath.Join(vendored, "decoy.md"), `# Decoy

## DEC-001: Not a result
`+"```reqmd"+`
x-reqmd.outcome: fail
trace:
  - MEAS-999
`+"```"+`
`)

	if err := os.MkdirAll(filepath.Join(results, "manual"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	// This results schema states its own properties, so it compiles with or
	// without the registry: only the walk's skip set is under test.
	writeFixture(t, filepath.Join(results, "manual", "schema.yaml"), `$schema: https://json-schema.org/draft/2020-12/schema
title: Manual results
type: object
properties:
  x-reqmd.outcome:
    type: string
x-reqmd:
  level: verify-results
`)
	writeFixture(t, filepath.Join(results, "manual", "results.md"), manualResultDoc)

	reg, err := schema.NewSchemaRegistry([]string{vendored}, "")
	if err != nil {
		t.Fatalf("NewSchemaRegistry: %v", err)
	}
	merged, _, err := verify.LoadMerged([]string{results}, reg)
	if err != nil {
		t.Fatalf("LoadMerged: %v", err)
	}
	if _, ok := merged[verify.ResultKey{Target: "MEAS-999"}]; ok {
		t.Fatalf("merged = %v, want the schema directory skipped (no MEAS-999 result)", merged)
	}
	if _, ok := merged[verify.ResultKey{Target: "MEAS-001"}]; !ok {
		t.Fatalf("merged = %v, want the real manual result", merged)
	}

	// Without the skip set the schema directory is read as a results document,
	// which is exactly what the registry's directories must prevent.
	unskipped, _, err := verify.LoadMerged([]string{results}, nil)
	if err != nil {
		t.Fatalf("LoadMerged without a registry: %v", err)
	}
	if _, ok := unskipped[verify.ResultKey{Target: "MEAS-999"}]; !ok {
		t.Fatalf("merged = %v, want the decoy result when the schema directory is not skipped", unskipped)
	}
}
