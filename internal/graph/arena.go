package graph

import "unsafe"

// This file holds the graph's two string-compaction mechanisms: the requirement
// ID arena (one contiguous byte buffer plus an open-addressed slot index) and
// the interner for the repeated short strings. Both replace per-node string
// headers, which on a million requirements cost more than the data.

const (
	fnvOffset64 = 14695981039346656037
	fnvPrime64  = 1099511628211
)

// hashID is FNV-1a over the ID bytes. A string map would need the ID as a
// string to hash it, which is exactly the header the arena removes; hashing the
// bytes keeps the index build allocation-free.
func hashID(s string) uint32 {
	h := uint64(fnvOffset64)
	for i := range len(s) {
		h ^= uint64(s[i])
		h *= fnvPrime64
	}
	return uint32(h)
}

// idIndex is the graph's requirement-ID storage: every ID's bytes in one
// contiguous buffer, in slot order, with offsets naming each slot's range, and
// an open-addressed table mapping ID bytes to slot. Slots are dense
// [0, len(offsets)-1) and are assigned in build order, so the arena and the
// node slice are always aligned.
type idIndex struct {
	bytes   []byte
	offsets []uint32 // len(slots)+1; slot i is bytes[offsets[i]:offsets[i+1]]
	hash    []uint32 // slot+1, 0 marks an empty bucket
	mask    uint32
}

// reserve sizes the arena for n slots and their total ID bytes. Every slot is
// inserted before any lookup between builds, so the table is sized for a load
// factor of at most one half and never has to grow.
func (x *idIndex) reserve(n, idBytes int) {
	x.bytes = make([]byte, 0, idBytes)
	x.offsets = make([]uint32, 1, n+1)
	size := 8
	for size < 2*n {
		size <<= 1
	}
	x.hash = make([]uint32, size)
	x.mask = uint32(size - 1)
}

// str returns slot i's requirement ID. The arena is immutable once the build
// finishes, so the string aliases it instead of copying its bytes.
func (x *idIndex) str(i uint32) string {
	lo, hi := x.offsets[i], x.offsets[i+1]
	if lo == hi {
		return ""
	}
	return unsafe.String(&x.bytes[lo], hi-lo)
}

// lookup returns the slot holding the given ID.
func (x *idIndex) lookup(id string) (uint32, bool) {
	if len(x.hash) == 0 {
		return 0, false
	}
	for i := hashID(id) & x.mask; ; i = (i + 1) & x.mask {
		h := x.hash[i]
		if h == 0 {
			return 0, false
		}
		if slot := h - 1; x.str(slot) == id {
			return slot, true
		}
	}
}

// insert appends id as the next slot and indexes it. Only the build inserts:
// once it finishes the arena is immutable, which is what makes the zero-copy
// string idIndex.str returns safe to keep.
func (x *idIndex) insert(id string) {
	x.bytes = append(x.bytes, id...)
	x.offsets = append(x.offsets, uint32(len(x.bytes)))
	slot := uint32(len(x.offsets) - 2)
	if len(x.hash) == 0 {
		return
	}
	for i := hashID(id) & x.mask; ; i = (i + 1) & x.mask {
		if x.hash[i] == 0 {
			x.hash[i] = slot + 1
			return
		}
	}
}

// interner deduplicates a stream of repeated short values (the
// schema-enumerated status, disposition, verify and outcome values, or
// requirement titles) into one dense table, so a node stores a two- or
// four-byte id instead of a string header. Index 0 is the empty value.
//
// A T narrower than the number of distinct values sets overflow: the build
// reports it rather than silently merging two values under the full-table
// sentinel.
type interner[T ~uint16 | ~uint32] struct {
	values   []string
	index    map[string]T
	overflow bool
}

func newInterner[T ~uint16 | ~uint32]() interner[T] {
	return interner[T]{values: []string{""}, index: map[string]T{"": 0}}
}

// intern returns s's id (0 for the empty string).
func (in *interner[T]) intern(s string) T {
	if s == "" {
		return 0
	}
	if id, ok := in.index[s]; ok {
		return id
	}
	id := T(len(in.values))
	if int(id) != len(in.values) {
		// The id cannot name one more value: T is full.
		in.overflow = true
		return 0
	}
	in.values = append(in.values, s)
	in.index[s] = id
	return id
}

// str returns the value with the given id.
func (in *interner[T]) str(id T) string {
	return in.values[id]
}

// release drops the dedupe map: the table is read-only after the build, and the
// map is pure build state.
func (in *interner[T]) release() {
	in.index = nil
}
