package lang

import (
	"path/filepath"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// IsTestFile reports whether path follows one of the supported languages'
// test-file conventions. It is language-agnostic on purpose: a resolver that
// sees only a symbol should not need to know which language produced it.
//
//	Go         *_test.go
//	Python     test_*.py, *_test.py
//	Rust       tests/*.rs, *_test.rs
//	C/C++      test_*.c/.cc/.cpp/.cxx, *_test.c/.cc/.cpp/.cxx
//
// A new language adds its convention here, and can still mark inline tests
// through model.Symbol.IsTest.
func IsTestFile(path string) bool {
	p := filepath.ToSlash(path)
	base := filepath.Base(p)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	switch ext {
	case ".go":
		return strings.HasSuffix(base, "_test.go")
	case ".py":
		return strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.py")
	case ".rs":
		return strings.HasSuffix(base, "_test.rs") || strings.HasPrefix(p, "tests/") || strings.Contains(p, "/tests/")
	case ".c", ".cc", ".cpp", ".cxx":
		return strings.HasPrefix(stem, "test_") || strings.HasSuffix(stem, "_test")
	}
	return false
}

// hasAncestorKind reports whether any ancestor of node has one of the given
// tree-sitter node kinds. Every language uses it to reject declarations local
// to a function/class body rather than top-level symbols; variadic because some
// languages spell the same scope several ways (Go's function, method and
// func-literal).
func hasAncestorKind(node *sitter.Node, kinds ...string) bool {
	if node == nil || len(kinds) == 0 {
		return false
	}
	for p := node.Parent(); p != nil; p = p.Parent() {
		for _, k := range kinds {
			if p.Kind() == k {
				return true
			}
		}
	}
	return false
}

// captureText returns a captured node's text, or "" when absent.
func captureText(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	return node.Utf8Text(src)
}

// moduleNameFromFile returns the file's basename without its extension, the
// default package/module name for languages whose package is the file.
func moduleNameFromFile(file string) string {
	if file == "" {
		return ""
	}
	dir, base := "", file
	if i := strings.LastIndexAny(base, "/\\"); i >= 0 {
		dir, base = base[:i], base[i+1:]
	}
	if i := strings.LastIndex(base, "."); i >= 0 {
		base = base[:i]
	}
	// A Python package's `__init__` module is named after its directory, not
	// "__init__": the parent directory is the importable package name (and the
	// literal underscores would otherwise need Markdown escaping in headings).
	if base == "__init__" {
		if i := strings.LastIndexAny(dir, "/\\"); i >= 0 {
			dir = dir[i+1:]
		}
		if dir != "" && dir != "." {
			return dir
		}
	}
	return base
}
