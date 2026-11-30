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
