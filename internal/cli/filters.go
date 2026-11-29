package cli

import "github.com/spf13/cobra"

// relaxedFilterUsage is the shared help text for --relaxed-filter, kept in
// one place so every command that accepts --filter documents it identically.
const relaxedFilterUsage = "Allow the filter to reference attributes not declared in any schema.yaml (warn instead of error). Attributes present on a requirement are always allowed."

// disjointCheckUsage is the shared help text for --disjoint-check, which
// `check` and `watch` both accept with the same effect.
const disjointCheckUsage = "Check that trace-linked requirements have overlapping values for the named array-typed attribute (e.g. variant). Repeatable. Also settable via x-reqmd.disjoint-check in schema.yaml."

// resultsUsage is the shared help text for --results. Every command that
// accepts it loads the same ephemeral verification results; each appends its
// own sentence for what those results change in its output.
const resultsUsage = "Load ephemeral verification results (CTRF .ctrf.json or manual-results dirs with schema.yaml). Repeatable; a path may be a dir (walked, auto-detected) or a single CTRF file."

// outcomeChecksUsage is what --results adds on the checking commands.
const outcomeChecksUsage = "Runs the outcome-gated checks (missing-verdict, failing-verdict) in addition to the standard trace checks."

// debounceUsage is the shared help text for --debounce, which `watch` and
// `serve` both accept with the same meaning.
const debounceUsage = "Debounce window for file events."

// withConsequence appends one command's own sentence to a shared flag text.
func withConsequence(usage, consequence string) string {
	if consequence == "" {
		return usage
	}
	return usage + " " + consequence
}

// addRelaxedFilterFlag registers --relaxed-filter on cmd, storing the value in
// target. Commands pair it with their --filter flag; see filter.CompileForDocs.
func addRelaxedFilterFlag(cmd *cobra.Command, target *bool) {
	cmd.Flags().BoolVar(target, "relaxed-filter", false, relaxedFilterUsage)
}

// addDisjointCheckFlag registers --disjoint-check on cmd, storing the values
// in target.
func addDisjointCheckFlag(cmd *cobra.Command, target *[]string) {
	cmd.Flags().StringArrayVar(target, "disjoint-check", nil, disjointCheckUsage)
}

// addResultsFlag registers --results on cmd, storing the paths in target.
// consequence is the command's own sentence, appended to the shared text.
func addResultsFlag(cmd *cobra.Command, target *[]string, consequence string) {
	cmd.Flags().StringArrayVar(target, "results", nil, withConsequence(resultsUsage, consequence))
}

// specFlags are the flags every command that loads a tree through spec.Load
// accepts.
type specFlags struct {
	filterExpr    string
	relaxedFilter bool
	resultsPaths  []string
}

// register adds --filter, --relaxed-filter, and (when resultsConsequence is not
// empty) --results. The per-command filter text stays where it is written; the
// relaxed-filter, disjoint-check and results texts are shared, because
// hand-written copies of each had drifted.
func (s *specFlags) register(cmd *cobra.Command, filterUsage, resultsConsequence string) {
	cmd.Flags().StringVar(&s.filterExpr, "filter", "", filterUsage)
	addRelaxedFilterFlag(cmd, &s.relaxedFilter)
	if resultsConsequence != "" {
		addResultsFlag(cmd, &s.resultsPaths, resultsConsequence)
	}
}
