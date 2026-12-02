package schema

import "testing"

// The 50k benchmark answers one question with a number: how much does a tree of
// realistic requirement attrs cost when the library validator runs instead of
// the accept-only fast path? `reqmd check` validates one instance per
// requirement, so the per-instance difference is the whole story of Pass 1.
//
// The schema below exercises every rule the fast path implements (enum, pattern,
// integer bounds, array items with an enum, additionalProperties: false) and
// stays eligible for it, so both engines run the same rules on the same bytes.

const bench50kItems = 50_000

// bench50kSchema is a plausible document schema: flat, strict, and inside the
// fast path's whitelist.
func bench50kSchema() map[string]any {
	return map[string]any{
		"$schema":              Draft2020Schema,
		"$id":                  "bench50k",
		"title":                "Benchmark 50k",
		"type":                 "object",
		"additionalProperties": false,
		"required":             []any{"priority"},
		"properties": map[string]any{
			"priority": map[string]any{"type": "string", "enum": []any{"Low", "Medium", "High"}},
			"code":     map[string]any{"type": "string", "pattern": "^[A-Z]{2}[0-9]{2}$"},
			"weight":   map[string]any{"type": "integer", "minimum": 1, "maximum": 10},
			"tags":     map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": []any{"x", "y", "z"}}},
			"owner":    map[string]any{"type": "string"},
		},
	}
}

// bench50kAttrs renders one instance of a deterministic mix: every 50th is
// invalid, cycling through the six rejection rules, so the benchmark measures
// the reject path too - that is the path where the library's error tree costs
// the most and the fast path bails out to it anyway.
func bench50kAttrs(i int) map[string]any {
	a := map[string]any{
		"priority": "High",
		"code":     "AB12",
		"weight":   5,
		"tags":     []any{"x", "y"},
		"owner":    "team-a",
	}
	if i%50 != 0 {
		return a
	}
	switch (i / 50) % 6 {
	case 0:
		a["priority"] = "Urgent" // enum
	case 1:
		a["code"] = "ab12" // pattern
	case 2:
		a["weight"] = 0 // minimum
	case 3:
		delete(a, "priority") // required
	case 4:
		a["surprise"] = 1 // additionalProperties
	default:
		a["tags"] = []any{"x", "nope"} // items enum
	}
	return a
}

// BenchmarkValidate50k compares the three ways Pass 1 can spend an instance:
// the library validator, the accept-only fast path, and Compiled.Validate, which
// is what internal/parser actually calls (it normalizes first, then picks).
//
// Run it with:
//
//	go test ./internal/schema/ -run '^$' -bench BenchmarkValidate50k -benchmem -benchtime=20x
func BenchmarkValidate50k(b *testing.B) {
	c, err := Compile(bench50kSchema(), ".", nil)
	if err != nil {
		b.Fatalf("Compile: %v", err)
	}
	if c.fast == nil {
		b.Fatal("schema is not fast-path eligible; the comparison would be meaningless")
	}

	raw := make([]map[string]any, bench50kItems)
	norm := make([]map[string]any, bench50kItems)
	for i := range raw {
		raw[i] = bench50kAttrs(i)
		if norm[i], err = normalizeAttrs(raw[i]); err != nil {
			b.Fatalf("normalizeAttrs(%d): %v", i, err)
		}
	}

	// Both engines must agree on every instance, otherwise the benchmark is
	// measuring two different answers.
	for i := range norm {
		fast := c.fast.accept(norm[i])
		lib := c.sch.Validate(norm[i]) == nil
		if fast != lib {
			b.Fatalf("parity violation at item %d: fast=%v library=%v", i, fast, lib)
		}
	}

	perItem := func(nsPerOp int64) float64 { return float64(nsPerOp) / bench50kItems }

	b.Run("library", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for i := range norm {
				_ = c.sch.Validate(norm[i])
			}
		}
		b.ReportMetric(perItem(b.Elapsed().Nanoseconds()/int64(b.N))/1e3, "us/item")
	})

	b.Run("fast", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for i := range norm {
				_ = c.fast.accept(norm[i])
			}
		}
		b.ReportMetric(perItem(b.Elapsed().Nanoseconds()/int64(b.N))/1e3, "us/item")
	})

	b.Run("compiled", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for i := range raw {
				_ = c.Validate(raw[i])
			}
		}
		b.ReportMetric(perItem(b.Elapsed().Nanoseconds()/int64(b.N))/1e3, "us/item")
	})
}
