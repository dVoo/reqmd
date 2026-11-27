//go:build race

package reporter

// raceEnabled marks an instrumented build, whose allocation counts are inflated
// and not comparable between code paths.
const raceEnabled = true
