package lang

// all is every supported language, sorted by name so `All` needs no work.
var all = []*Spec{specC, specCpp, specGo, specPython, specRust}

var byName = func() map[string]*Spec {
	m := make(map[string]*Spec, len(all))
	for _, s := range all {
		m[s.name] = s
	}
	return m
}()

// All returns every supported language, sorted by name.
func All() []*Spec { return all }

// Get fetches a language by name. Returns (nil, false) when unsupported.
func Get(name string) (*Spec, bool) {
	s, ok := byName[name]
	return s, ok
}

// ForExtension returns the language claiming the given file extension, matched
// exactly (no normalization).
func ForExtension(ext string) (*Spec, bool) {
	for _, s := range all {
		for _, e := range s.exts {
			if e == ext {
				return s, true
			}
		}
	}
	return nil, false
}

// init wires the two per-language behaviours that are not plain table data.
func init() {
	// Python's query intentionally matches one function/class node twice
	// (bare pattern + class-body/decorator pattern).
	specPython.dedupe = true
	// Rust marks inline tests from a #[test] attribute, which the query does
	// not capture.
	specRust.isTest = rustIsTest
}
