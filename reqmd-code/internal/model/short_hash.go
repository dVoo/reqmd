package model

import (
	"fmt"
	"strings"
)

// ShortHash produces a stable 7-hex-char FNV-1a-64 hash over (pkg, name),
// masked to 28 bits. It exists as a single shared utility so the cobra
// `extract` command and any future entry point produce byte-identical
// IDs for the same source. Two callers previously duplicated this
// function; keeping it here removes the maintenance hazard.
//
// The FNV-1a-64 offset basis and prime are the standard constants
// (0xcbf29ce484222325 and 0x100000001b3, respectively). The 28-bit
// mask is "7 hex chars" — long enough to make accidental collisions
// negligible for any realistic source tree, short enough to keep IDs
// readable in generated .md files.
//
// A single XOR of the ':' separator is mixed in between the pkg and
// name halves: adding the separator as a normal hashed byte would
// self-cancel under XOR, so the explicit XOR is what disambiguates
// ("x:y") from ("x::y") and similar.
func ShortHash(pkg, name string) string {
	h := uint64(14695981039346656037) // FNV-1a-64 offset basis
	for i := range len(pkg) {
		h ^= uint64(pkg[i])
		h *= 1099511628211 // FNV-1a-64 prime
	}
	h ^= uint64(':')
	for i := range len(name) {
		h ^= uint64(name[i])
		h *= 1099511628211
	}
	return fmt.Sprintf("%07x", h&0xfffffff)
}

// RefSegment rewrites a symbol name into the readable segment of a generated
// reqmd ID. reqmd's trace-ref grammar allows only ASCII there
// ([A-Za-z0-9_]+), so a symbol named `función` — a legal identifier in Python,
// Rust and C — would otherwise produce an ID no ref could match, and
// reqmd-import would reject the whole bundle.
//
// ASCII word characters survive unchanged, so every existing ID stays
// byte-identical; every other rune becomes '_'. That substitution is lossy on
// purpose and carries no uniqueness duty: an ID always ends in ShortHash over
// the raw name, which still separates `función` from `funcion`.
func RefSegment(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		switch {
		case r == '_' ||
			r >= '0' && r <= '9' ||
			r >= 'a' && r <= 'z' ||
			r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}
