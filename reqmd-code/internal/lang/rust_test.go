package lang

import (
	"strings"
	"testing"

	"github.com/dVoo/reqmd/reqmd-code/internal/model"
)

// TestRustLanguageRegisters verifies that RustLanguage self-registered
// itself with the global lang.Registry on package init.
func TestRustLanguageRegisters(t *testing.T) {
	l, ok := Get("rust")
	if !ok {
		t.Fatal("rust language not registered")
	}
	if l.Name() != "rust" {
		t.Errorf("expected name=rust, got %q", l.Name())
	}
}

// TestBindDocAboveTestAttribute verifies that a doc comment above a
// `#[test]` attribute still binds to the function: the attribute sits
// between the comment and the item.
func TestBindDocAboveTestAttribute(t *testing.T) {
	const src = `/// reqmd:trace parse
#[test]
fn test_parse() {
    parse();
}
`
	syms, err := (getSpec(t, "rust")).Parse("a.rs", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	for _, s := range syms {
		if s.Name == "test_parse" {
			if !strings.Contains(s.Doc, "reqmd:trace parse") {
				t.Errorf("doc = %q, want the marker above #[test]", s.Doc)
			}
			return
		}
	}
	t.Fatalf("test_parse not extracted: %+v", syms)
}

// TestBindDocStopsAtInnerAttribute verifies that a module-level inner
// attribute does not let the crate doc bind to the first item.
func TestBindDocStopsAtInnerAttribute(t *testing.T) {
	const src = `// reqmd:trace outer
#![allow(dead_code)]

/// own doc
fn first() {}
`
	syms, err := (getSpec(t, "rust")).Parse("a.rs", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	for _, s := range syms {
		if s.Name == "first" {
			if strings.Contains(s.Doc, "reqmd:trace outer") {
				t.Errorf("doc = %q, must not cross the inner attribute", s.Doc)
			}
			return
		}
	}
	t.Fatalf("first not extracted: %+v", syms)
}

// TestBindDocStopsAtModuleDoc verifies that an inner doc comment (`//!`)
// does not bind to the first item: module docs are not item docs.
func TestBindDocStopsAtModuleDoc(t *testing.T) {
	const src = `//! reqmd:trace outer

fn first() {}
`
	syms, err := (getSpec(t, "rust")).Parse("a.rs", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	for _, s := range syms {
		if s.Name == "first" {
			if strings.Contains(s.Doc, "reqmd:trace outer") {
				t.Errorf("doc = %q, must not include the module doc", s.Doc)
			}
			return
		}
	}
	t.Fatalf("first not extracted: %+v", syms)
}

// TestParseSample verifies that Parse correctly identifies and classifies
// all top-level symbols in a representative Rust file: a const, a struct,
// an enum, a free function, a trait with a method signature, a static,
// and an impl block method. The impl method must not be double-counted as
// a free function, and its Receiver must be the impl'd type.
func TestRustParseSample(t *testing.T) {
	const src = `//! crate docs

/// Maximum buffer size.
const MAX: u32 = 100;

/// A 2d point.
struct Point {
    x: i32,
    y: i32,
}

/// Color palette.
enum Color {
    Red,
    Green,
}

/// Adds two numbers.
fn add(a: i32, b: i32) -> i32 {
    a + b
}

impl Point {
    /// Scales the point.
    fn scale(&self, f: i32) -> i32 {
        self.x * f
    }
}

/// Shape abstraction.
trait Shape {
    /// Computes the area.
    fn area(&self) -> i32;
}

/// Version string.
static VERSION: &str = "1.0";
`

	l := getSpec(t, "rust")
	syms, err := l.Parse("geom.rs", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(syms) != 8 {
		t.Fatalf("expected 8 symbols, got %d: %+v", len(syms), syms)
	}

	want := []struct {
		Kind     string
		Name     string
		Receiver string
		HasDoc   bool
	}{
		{"const", "MAX", "", true},
		{"type", "Point", "", true},
		{"type", "Color", "", true},
		{"function", "add", "", true},
		{"method", "scale", "Point", true},
		{"type", "Shape", "", true},
		{"method", "area", "Shape", false},
		{"var", "VERSION", "", true},
	}
	for i, w := range want {
		got := syms[i]
		if string(got.Kind) != w.Kind {
			t.Errorf("sym[%d] kind = %q, want %q", i, got.Kind, w.Kind)
		}
		if got.Name != w.Name {
			t.Errorf("sym[%d] name = %q, want %q", i, got.Name, w.Name)
		}
		if got.Receiver != w.Receiver {
			t.Errorf("sym[%d] %q receiver = %q, want %q", i, got.Name, got.Receiver, w.Receiver)
		}
		if w.HasDoc && got.Doc == "" {
			t.Errorf("sym[%d] %q: expected doc, got empty", i, w.Name)
		}
		if got.Package != "geom" {
			t.Errorf("sym[%d] package = %q, want geom", i, got.Package)
		}
		if got.StartLine < 1 || got.EndLine < got.StartLine {
			t.Errorf("sym[%d] bad span: %d..%d", i, got.StartLine, got.EndLine)
		}
	}
}

// TestParseTraitDefaultMethod verifies that a trait method with a default
// body (a `function_item`, not a `function_signature_item`) is still a method:
// its declaration_list belongs to the trait_item, so promotion applies.
func TestParseTraitDefaultMethod(t *testing.T) {
	const src = `trait Greeter {
    fn hello(&self) -> &str {
        "hi"
    }
}
`
	l := getSpec(t, "rust")
	syms, err := l.Parse("greet.rs", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(syms) != 2 {
		t.Fatalf("expected 2 symbols, got %d: %+v", len(syms), syms)
	}
	if syms[0].Kind != model.SymbolType || syms[0].Name != "Greeter" {
		t.Errorf("sym[0] = %+v, want type Greeter", syms[0])
	}
	if syms[1].Kind != model.SymbolMethod || syms[1].Name != "hello" || syms[1].Receiver != "Greeter" {
		t.Errorf("sym[1] = %+v, want method hello on Greeter", syms[1])
	}
}

// TestParseNestedFnStaysFunction pins the two-step promotion chain: only a
// function_item whose declaration_list belongs to an impl_item or trait_item is
// a method, so a `fn` inside a method body stays a function with no receiver.
func TestParseNestedFnStaysFunction(t *testing.T) {
	const src = `struct Widget { id: u32 }

impl Widget {
    fn draw(&self) {
        fn local() -> u32 { 1 }
        local();
    }
}
`
	syms, err := (getSpec(t, "rust")).Parse("widget.rs", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := map[string]struct {
		kind model.SymbolKind
		recv string
	}{
		"Widget": {model.SymbolType, ""},
		"draw":   {model.SymbolMethod, "Widget"},
		"local":  {model.SymbolFunction, ""},
	}
	got := make(map[string]model.Symbol, len(syms))
	for _, s := range syms {
		got[s.Name] = s
	}
	for name, w := range want {
		s, ok := got[name]
		if !ok {
			t.Fatalf("%s not extracted: %+v", name, syms)
		}
		if s.Kind != w.kind || s.Receiver != w.recv {
			t.Errorf("%s = kind %q receiver %q, want kind %q receiver %q",
				name, s.Kind, s.Receiver, w.kind, w.recv)
		}
	}
}

// TestParseExternPrototypeSkipped pins why the trait-signature pattern stays
// anchored on trait_item: `fn` prototypes inside an `extern "C" { ... }` block
// are function_signature_items too, and emitting them would invent free
// functions that do not exist.
func TestParseExternPrototypeSkipped(t *testing.T) {
	const src = `extern "C" {
    fn strlen(s: *const u8) -> usize;
}

fn wrapper() {}
`
	syms, err := (getSpec(t, "rust")).Parse("ffi.rs", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(syms) != 1 || syms[0].Name != "wrapper" || syms[0].Kind != model.SymbolFunction {
		t.Fatalf("got %+v, want only function wrapper", syms)
	}
}

// TestParseGenericImpl verifies that the receiver of a method on a generic
// impl (`impl Point<T>`) resolves to the base type identifier.
func TestParseGenericImpl(t *testing.T) {
	const src = `struct Cache<T> { v: T }

impl<T> Cache<T> {
    fn get(&self) -> &T {
        &self.v
    }
}
`
	l := getSpec(t, "rust")
	syms, err := l.Parse("cache.rs", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(syms) != 2 {
		t.Fatalf("expected 2 symbols, got %d: %+v", len(syms), syms)
	}
	if syms[1].Kind != model.SymbolMethod || syms[1].Receiver != "Cache" {
		t.Errorf("sym[1] = %+v, want method get on Cache", syms[1])
	}
}

// TestParseLocalItemsSkipped verifies that items declared inside
// function bodies (local consts, local structs) are not emitted as
// top-level symbols.
func TestParseLocalItemsSkipped(t *testing.T) {
	const src = `const GLOBAL: u32 = 1;

fn a() {
    const LOCAL: u32 = 5;
    struct Inner { v: u32 }
    let x = 1;
}

fn b() {
    const LOCAL: u32 = 6;
}
`
	l := getSpec(t, "rust")
	syms, err := l.Parse("local.rs", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	names := make(map[string]bool)
	for _, s := range syms {
		names[s.Name] = true
	}
	if names["LOCAL"] {
		t.Errorf("local const LOCAL must not be emitted")
	}
	if names["Inner"] {
		t.Errorf("local struct Inner must not be emitted")
	}
	if !names["GLOBAL"] || !names["a"] || !names["b"] {
		t.Errorf("missing top-level symbols; got %v (len=%d)", names, len(syms))
	}
}

// TestParseEmpty handles zero-byte input gracefully.
func TestRustParseEmpty(t *testing.T) {
	l := getSpec(t, "rust")
	syms, err := l.Parse("empty.rs", []byte(""))
	if err != nil {
		t.Fatalf("Parse empty: %v", err)
	}
	if len(syms) != 0 {
		t.Errorf("expected 0 symbols from empty input, got %d", len(syms))
	}
}

// TestCleanComment covers `//`, `///`, `//!`, `/* */`, `/** */` and
// `/*! */` comment forms.
func TestRustCleanComment(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"// hello", "hello"},
		{"/// doc line", "doc line"},
		{"//! inner doc", "inner doc"},
		{"// foo\n// bar", "foo\nbar"},
		{"/* hello */", "hello"},
		{"/** block doc */", "block doc"},
		{"/*! inner block */", "inner block"},
	}
	for _, c := range cases {
		if got := cleanRustComment(c.in); got != c.want {
			t.Errorf("cleanRustComment(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestBindDocIncludesDoc verifies that BindDoc attaches the full doc
// comment block (including a reqmd:trace marker) to the following item.
func TestRustBindDocIncludesDoc(t *testing.T) {
	const src = `/// Computes the result.
/// reqmd:trace REQ-MATH-001
fn compute() -> i32 {
    0
}
`
	l := getSpec(t, "rust")
	syms, err := l.Parse("doc.rs", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(syms) != 1 {
		t.Fatalf("expected 1 symbol, got %d", len(syms))
	}
	if got, want := syms[0].Doc, "Computes the result.\nreqmd:trace REQ-MATH-001"; got != want {
		t.Errorf("BindDoc = %q, want %q", got, want)
	}
}

// TestParseMarksTestAttributes pins IsTest detection, including path-qualified
// test attributes and inline test modules.
func TestParseMarksTestAttributes(t *testing.T) {
	const src = `#[test]
fn test_parse() {}

#[tokio::test]
async fn test_async() {}

#[cfg(test)]
fn cfg_only() {}

mod tests {
    #[test]
    fn helper_named() {}
}
`
	syms, err := (getSpec(t, "rust")).Parse("a.rs", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := map[string]bool{
		"test_parse":   true,
		"test_async":   true,
		"cfg_only":     false,
		"helper_named": true,
	}
	seen := make(map[string]bool, len(want))
	for _, s := range syms {
		if expect, ok := want[s.Name]; ok {
			seen[s.Name] = true
			if s.IsTest != expect {
				t.Errorf("%s IsTest = %v, want %v", s.Name, s.IsTest, expect)
			}
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("%s was not extracted", name)
		}
	}
}
