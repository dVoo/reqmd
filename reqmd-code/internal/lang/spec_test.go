package lang

import (
	"strings"
	"sync"
	"testing"
)

// getSpec returns a language's Spec, failing the test when it is unsupported.
func getSpec(t *testing.T, name string) *Spec {
	t.Helper()
	s, ok := Get(name)
	if !ok {
		t.Fatalf("language %q not supported (have %d)", name, len(All()))
	}
	return s
}

// TestRegistry pins the table: every language is reachable by name and by
// extension, All is sorted, and every query compiles against its grammar.
func TestRegistry(t *testing.T) {
	names := []string{"c", "cpp", "go", "python", "rust"}
	all := All()
	if len(all) != len(names) {
		t.Fatalf("All() has %d languages, want %d", len(all), len(names))
	}
	for i, want := range names {
		if all[i].Name() != want {
			t.Errorf("All()[%d] = %q, want %q", i, all[i].Name(), want)
		}
		s := getSpec(t, want)
		if s.queryText() == "" {
			t.Errorf("%s: empty query", want)
		}
		if s.grammar() == nil {
			t.Errorf("%s: nil grammar", want)
		}
		for _, ext := range s.Extensions() {
			if got, _ := ForExtension(ext); got != s {
				t.Errorf("ForExtension(%q) = %v, want %s", ext, got, want)
			}
		}
	}
	if _, ok := Get("cobol"); ok {
		t.Error(`Get("cobol") unexpectedly succeeded`)
	}
}

// TestNewSpecRejectsMissingClassify pins the init-time guard: a docSpec with no
// classifier would panic later, on a nil call, so newSpec must reject it up
// front, the way it rejects an unknown capture.
func TestNewSpecRejectsMissingClassify(t *testing.T) {
	spec := getSpec(t, "go")
	defer func() {
		if got, _ := recover().(string); !strings.Contains(got, "no classify") {
			t.Fatalf("panic = %v, want a missing-classify message", got)
		}
	}()
	newSpec("broken", nil, spec.grammar(), "queries/go.scm", nil, pkgRule{fromFile: true}, docSpec{}, nil)
}

// TestParseConcurrent proves the shared compiled query is safe to use from
// several goroutines (the extractor parses files in parallel).
func TestParseConcurrent(t *testing.T) {
	const src = `package p

// Foo does foo.
func Foo() {}

type T struct{}

func (t *T) Bar() {}
`
	want, err := getSpec(t, "go").Parse("a.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(want) != 3 {
		t.Fatalf("got %d symbols, want 3", len(want))
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			got, err := getSpec(t, "go").Parse("a.go", []byte(src))
			if err != nil || len(got) != len(want) {
				t.Errorf("concurrent Parse = %d symbols, %v; want %d", len(got), err, len(want))
			}
		})
	}
	wg.Wait()
}
