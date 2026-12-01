package lang

import (
	"fmt"
	"strings"
	"testing"
)

// benchSource builds a Python file of n plain module-level functions: the
// generic per-symbol path, with no classes, decorators or methods.
func benchSource(n int) []byte {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "def f%d(a, b):\n    return a + b\n\n", i)
	}
	return []byte(b.String())
}

func BenchmarkParsePython(b *testing.B) {
	s, ok := Get("python")
	if !ok {
		b.Fatal("no python spec")
	}
	src := benchSource(400)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.Parse("bench.py", src); err != nil {
			b.Fatal(err)
		}
	}
}
