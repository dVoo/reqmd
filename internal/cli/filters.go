package cli

import "github.com/spf13/cobra"

// relaxedFilterUsage is the shared help text for --relaxed-filter, kept in
// one place so every command that accepts --filter documents it identically.
const relaxedFilterUsage = "Allow the filter to reference attributes not declared in any schema.yaml (warn instead of error). Attributes present on a requirement are always allowed."

// addRelaxedFilterFlag registers --relaxed-filter on cmd, storing the value in
// target. Commands pair it with their --filter flag; see filter.CompileForDocs.
func addRelaxedFilterFlag(cmd *cobra.Command, target *bool) {
	cmd.Flags().BoolVar(target, "relaxed-filter", false, relaxedFilterUsage)
}

// specFlags are the flags every command that loads a tree through spec.Load
// accepts.
type specFlags struct {
	filterExpr    string
	relaxedFilter bool
	resultsPaths  []string
}

// register adds --filter, --relaxed-filter, and (when resultsUsage is not
// empty) --results. The per-command filter/results texts stay where they are
// written; only the relaxed-filter text is shared, because it means the same
// thing everywhere and three hand-written copies had drifted.
func (s *specFlags) register(cmd *cobra.Command, filterUsage, resultsUsage string) {
	cmd.Flags().StringVar(&s.filterExpr, "filter", "", filterUsage)
	addRelaxedFilterFlag(cmd, &s.relaxedFilter)
	if resultsUsage != "" {
		cmd.Flags().StringArrayVar(&s.resultsPaths, "results", nil, resultsUsage)
	}
}
