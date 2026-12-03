package schema

// Validating the disjoint-check attribute set.
//
// `x-reqmd.disjoint-check` and --disjoint-check name the array-typed attributes
// whose values must overlap along a trace link. A name that no schema declares —
// a typo, or a rename that missed the schema — makes the check compare nothing
// and pass, which is worse than no check at all: it reports coverage that was
// never established. Such a name is a startup error, like a schema that does not
// compile.

import (
	"fmt"
	"slices"
)

// ValidateDisjointAttrs rejects a disjoint-check attribute that no compiled
// schema declares, or that every declaring schema types as something other than
// an array.
func ValidateDisjointAttrs(attrs []string, compiled []*Compiled) error {
	for _, attr := range attrs {
		declared, array := false, false
		for _, c := range compiled {
			if c == nil {
				continue
			}
			for _, p := range c.Props {
				if p.Name != attr {
					continue
				}
				declared = true
				// A schema that states no type leaves the value open; only a
				// stated non-array type rules it out.
				if p.Types == nil || slices.Contains(p.Types, "array") {
					array = true
				}
			}
		}
		switch {
		case !declared:
			return fmt.Errorf("disjoint-check attribute %q is declared in no schema.yaml", attr)
		case !array:
			return fmt.Errorf("disjoint-check attribute %q is not an array in any schema.yaml", attr)
		}
	}
	return nil
}
