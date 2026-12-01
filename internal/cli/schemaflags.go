package cli

import (
	"os"
	"strings"

	"github.com/dVoo/reqmd/internal/schema"

	"github.com/spf13/cobra"
)

// schemaDirUsage is the shared help text for --schema-dir, kept in one place so
// every command that compiles a schema documents it identically.
const schemaDirUsage = "Index a directory of vendored schemas by $id, so a schema.yaml can $ref one by its canonical URL. Repeatable. A listed directory is never treated as a document directory, and its files are watched by watch/serve."

// addSchemaDirFlag registers the persistent --schema-dir flag every command that
// compiles a schema inherits.
func addSchemaDirFlag(cmd *cobra.Command) {
	cmd.PersistentFlags().StringArray("schema-dir", nil, schemaDirUsage)
}

// schemaDirectories returns the schema directories this invocation was given:
// the repeatable --schema-dir flag, then REQMD_SCHEMA_DIR split on the OS path
// list separator, with empty entries ignored.
func schemaDirectories(cmd *cobra.Command) []string {
	var dirs []string
	if cmd != nil {
		// A command executed on its own (as the command tests do) has no root
		// persistent flag, which simply means no directories were given.
		if vals, err := cmd.Root().PersistentFlags().GetStringArray("schema-dir"); err == nil {
			dirs = append(dirs, vals...)
		}
	}
	for _, dir := range strings.Split(os.Getenv("REQMD_SCHEMA_DIR"), string(os.PathListSeparator)) {
		if dir = strings.TrimSpace(dir); dir != "" {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// newSchemaRegistry builds the invocation's one schema registry from those
// directories and the tree being read.
func newSchemaRegistry(cmd *cobra.Command, root string) (*schema.SchemaRegistry, error) {
	return schema.NewSchemaRegistry(schemaDirectories(cmd), root)
}
