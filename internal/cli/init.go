package cli

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/parser"
	"github.com/spf13/cobra"
)

//go:embed init_templates/generic_schema.yaml
var genericSchemaTmpl string

//go:embed init_templates/generic_example.md
var genericExampleTmpl string

//go:embed init_templates/aspice_schema.yaml
var aspiceSchemaTmpl string

//go:embed init_templates/aspice_example.md
var aspiceExampleTmpl string

//go:embed init_templates/results_schema.yaml
var resultsSchemaTmpl string

//go:embed init_templates/results_example.md
var resultsExampleTmpl string

type initConfig struct {
	Dir      string
	Preset   string
	IDPrefix string
	Force    bool
}

func newInitCmd() *cobra.Command {
	var cfg initConfig

	cmd := &cobra.Command{
		Use:   "init <directory>",
		Short: "Scaffold a new requirements directory with schema.yaml and example",
		Long: `Scaffold a new requirements directory with schema.yaml and an example .md file.

Built-in presets:
  generic   Generic requirements template (default)
  aspice    Automotive SPICE-oriented template with ASIL and safety attributes
  results   Manual verification results template (review/inspection/analysis)

Custom presets:
  --preset <dir>   Use a directory containing schema.yaml.tmpl + example.md.tmpl
                   (or schema.yaml + any .md file). Templates support Go template
                   syntax with .ID, .Title, .Type, .DocumentID, and .IDPrefix
                   variables.

The built-in presets write a document type token and an explicit document-id
that is distinct from the type token; a custom preset can use the .DocumentID
template variable to write the same.`,
		Example: `  reqmd init my-project/
  reqmd init my-project/ --preset aspice
  reqmd init my-project/ --preset aspice --id-prefix REQ
  reqmd init my-results/ --preset results --id-prefix VR
  reqmd init my-project/ --preset ./my-preset/ --id-prefix MY`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg.Dir = args[0]
			return runInit(cfg)
		},
	}
	cmd.Flags().StringVar(&cfg.Preset, "preset", "generic", "Template preset (generic, aspice, results) or path to a custom preset directory")
	cmd.Flags().StringVar(&cfg.IDPrefix, "id-prefix", "", "x-reqmd id-prefix")
	cmd.Flags().BoolVar(&cfg.Force, "force", false, "Overwrite existing files")
	return cmd
}

// initPreset is a resolved preset: its template sources, the example's
// output filename, and whether each source is template text or verbatim.
type initPreset struct {
	schema      string
	example     string
	exampleName string
	schemaTmpl  bool
	exampleTmpl bool
}

func runInit(cfg initConfig) error {
	preset, err := resolveInitPreset(cfg.Preset)
	if err != nil {
		return err
	}

	// The prefix becomes part of every ID and heading, so values that cannot
	// survive that (whitespace breaks the heading, ": " splits the ID) are
	// rejected here rather than written into a tree that fails its own check.
	if cfg.IDPrefix != "" && strings.ContainsAny(cfg.IDPrefix, " \t\r\n:") {
		return fmt.Errorf("invalid --id-prefix %q: must not contain whitespace or ':'", cfg.IDPrefix)
	}

	// The messages spell the target once, cleaned: `reqmd init my-project/`
	// would otherwise print "my-project//".
	displayDir := filepath.Clean(cfg.Dir)

	// Create directory if needed
	if err := os.MkdirAll(cfg.Dir, 0o750); err != nil {
		return fmt.Errorf("creating directory %s: %w", cfg.Dir, err)
	}

	// Check for existing files
	schemaPath := filepath.Join(cfg.Dir, "schema.yaml")
	examplePath := filepath.Join(cfg.Dir, preset.exampleName)

	if !cfg.Force {
		for _, p := range []string{schemaPath, examplePath} {
			if _, err := os.Stat(p); err == nil {
				return fmt.Errorf("%s already exists; use --force to overwrite", p)
			}
		}
	}

	// Fill template data. The preset owns the schema identity: the id is the
	// directory basename, the type is the preset's, and the title is
	// "<dir> Requirements" ("<dir> Verification Results" for the results
	// preset). Each built-in preset also has a default prefix matching the
	// example's IDs, so `--id-prefix` overrides a scaffold that already passes
	// its own prefix check. document-id is a stable token derived from the
	// directory name and distinct from the type token, so the scaffold never
	// collides the document-id and type namespaces.
	dirName := filepath.Base(cfg.Dir)
	idPrefix := cfg.IDPrefix
	docType := "requirements"
	title := dirName + " Requirements"
	switch cfg.Preset {
	case "generic":
		if idPrefix == "" {
			idPrefix = "REQ"
		}
	case "aspice":
		if idPrefix == "" {
			idPrefix = "SAFE"
		}
	case "results":
		if idPrefix == "" {
			idPrefix = "VR"
		}
		docType = "verify-results"
		title = dirName + " Verification Results"
	}
	documentID := initDocumentID(dirName, docType)
	data := struct {
		ID         string
		Title      string
		Type       string
		DocumentID string
		IDPrefix   string
	}{
		ID:         dirName,
		Title:      title,
		Type:       docType,
		DocumentID: documentID,
		IDPrefix:   idPrefix,
	}

	// Render both files before writing either: a template failure must not leave
	// a schema.yaml behind, and the rendered example is parsed before anything
	// lands in the target.
	schemaOut, err := render("schema", preset.schema, data, preset.schemaTmpl)
	if err != nil {
		return fmt.Errorf("writing schema: %w", err)
	}
	exampleOut, err := render("example", preset.example, data, preset.exampleTmpl)
	if err != nil {
		return fmt.Errorf("writing example: %w", err)
	}
	if err := validateScaffold(preset.exampleName, cfg.Dir, schemaOut, exampleOut); err != nil {
		return err
	}

	if err := os.WriteFile(schemaPath, schemaOut, 0o644); err != nil {
		return fmt.Errorf("writing schema: %w", err)
	}
	if err := os.WriteFile(examplePath, exampleOut, 0o644); err != nil {
		return fmt.Errorf("writing example: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Initialized %s requirements in %s\n", cfg.Preset, displayDir)
	fmt.Fprintf(os.Stderr, "  %s\n", schemaPath)
	fmt.Fprintf(os.Stderr, "  %s\n", examplePath)
	fmt.Fprintf(os.Stderr, "Run: reqmd check %s/\n", displayDir)
	return nil
}

// initDocumentID derives a valid document-id token from a directory name that
// is guaranteed distinct from the preset's type token: invalid characters are
// collapsed to '-', the token is lowercased, and a collision with docType gets
// a '-doc' suffix.
func initDocumentID(dirName, docType string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(dirName) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
			lastDash = false
		case r == '-':
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	id := strings.Trim(b.String(), "-")
	if id == "" {
		id = "doc"
	}
	if id == docType {
		id += "-doc"
	}
	return id
}

// resolveInitPreset maps a preset name to its templates. Built-in names win
// over same-named directories in the working directory, because the flag's
// default value names a built-in.
func resolveInitPreset(name string) (initPreset, error) {
	switch name {
	case "generic":
		return initPreset{schema: genericSchemaTmpl, example: genericExampleTmpl, exampleName: "requirements.md", schemaTmpl: true, exampleTmpl: true}, nil
	case "aspice":
		return initPreset{schema: aspiceSchemaTmpl, example: aspiceExampleTmpl, exampleName: "requirements.md", schemaTmpl: true, exampleTmpl: true}, nil
	case "results":
		return initPreset{schema: resultsSchemaTmpl, example: resultsExampleTmpl, exampleName: "results.md", schemaTmpl: true, exampleTmpl: true}, nil
	}
	if !isDirPath(name) {
		return initPreset{}, fmt.Errorf("unknown preset %q; valid presets: generic, aspice, results, or a directory path", name)
	}
	dir, err := filepath.Abs(name)
	if err != nil {
		return initPreset{}, fmt.Errorf("resolving preset path: %w", err)
	}
	return loadCustomPreset(dir)
}

// countRequirements counts the requirement nodes in a parsed tree.
func countRequirements(docs []model.Document) int {
	n := 0
	var walk func(nodes []*model.Node)
	walk = func(nodes []*model.Node) {
		for _, node := range nodes {
			if node.Kind == model.KindRequirement {
				n++
			}
			walk(node.Children)
		}
	}
	for _, doc := range docs {
		walk(doc.Nodes)
	}
	return n
}

// isDirPath reports whether the preset string looks like a filesystem path
// (contains a path separator or ends in a known extension), as opposed to a
// named preset like "generic", "aspice", or "results".
func isDirPath(preset string) bool {
	if strings.ContainsAny(preset, "/\\.") || preset == "." || preset == ".." {
		return true
	}
	if _, err := os.Stat(preset); err == nil {
		return true
	}
	return false
}

// loadCustomPreset reads a schema and an example from a directory. Only the
// *.tmpl variants are Go templates; plain schema.yaml and *.md files are used
// verbatim, so a preset may contain arbitrary prose without template syntax.
//
// The example is chosen by preference (see exampleRank): example.md, then the
// file named after the preset, then any other .md, with README.md last — a
// README in a shared preset directory is not the requirements document.
func loadCustomPreset(dir string) (initPreset, error) {
	var p initPreset
	if b, err := os.ReadFile(filepath.Join(dir, "schema.yaml.tmpl")); err == nil {
		p.schema, p.schemaTmpl = string(b), true
	} else if b, err := os.ReadFile(filepath.Join(dir, "schema.yaml")); err == nil {
		p.schema = string(b)
	} else {
		return initPreset{}, fmt.Errorf("custom preset: no schema.yaml.tmpl or schema.yaml in %s", dir)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return initPreset{}, fmt.Errorf("reading custom preset dir: %w", err)
	}
	// Entries are sorted, so equal ranks keep the first name; a .tmpl variant
	// wins its rank because it is the more specific source.
	chosen, best := "", 4
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || (!strings.HasSuffix(name, ".md") && !strings.HasSuffix(name, ".md.tmpl")) {
			continue
		}
		rank := exampleRank(dir, name)
		if rank < best || (rank == best && strings.HasSuffix(name, ".tmpl") && !strings.HasSuffix(chosen, ".tmpl")) {
			chosen, best = name, rank
		}
	}
	if chosen == "" {
		return initPreset{}, fmt.Errorf("custom preset: no example.md.tmpl or .md file in %s", dir)
	}

	b, err := os.ReadFile(filepath.Join(dir, chosen))
	if err != nil {
		return initPreset{}, fmt.Errorf("reading example file %s: %w", filepath.Join(dir, chosen), err)
	}
	p.example = string(b)
	p.exampleTmpl = strings.HasSuffix(chosen, ".tmpl")
	p.exampleName = strings.TrimSuffix(chosen, ".tmpl")
	// The documented output of the template variant is requirements.md.
	if p.exampleTmpl && p.exampleName == "example.md" {
		p.exampleName = "requirements.md"
	}
	return p, nil
}

// exampleRank orders a preset directory's Markdown files; lower is preferred.
func exampleRank(dir, name string) int {
	stem := strings.TrimSuffix(name, ".tmpl")
	switch {
	case stem == "example.md":
		return 0
	case stem == filepath.Base(filepath.Clean(dir))+".md":
		return 1
	case !strings.EqualFold(stem, "README.md"):
		return 2
	default:
		return 3
	}
}

var initTemplateFuncs = template.FuncMap{"q": strconv.Quote, "id": prefixID}

// prefixID joins an id-prefix and a number, adding the separator hyphen only
// when the prefix does not already end with one: REQ -> REQ-001, REQ- -> REQ-001.
// The number is zero-padded to three digits, matching the scaffolded examples.
func prefixID(prefix string, n int) string {
	sep := "-"
	if strings.HasSuffix(prefix, "-") {
		sep = ""
	}
	return fmt.Sprintf("%s%s%03d", prefix, sep, n)
}

// render returns the bytes of a preset source, treating it as a Go template
// only when the source came from a .tmpl file. Template values are user data,
// so the built-in templates quote them with `q`; a raw value breaks the YAML
// around it.
func render(name, src string, data any, isTemplate bool) ([]byte, error) {
	if !isTemplate {
		return []byte(src), nil
	}
	tmpl, err := template.New(name).Funcs(initTemplateFuncs).Parse(src)
	if err != nil {
		return nil, fmt.Errorf("parsing template %s: %w", name, err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("rendering template %s: %w", name, err)
	}
	return buf.Bytes(), nil
}

// validateScaffold parses the rendered pair in a throwaway directory, so a
// preset whose example yields no requirement fails loudly instead of silently
// scaffolding an empty document. Error paths name the target, not the copy.
func validateScaffold(exampleName, target string, schema, example []byte) error {
	dir, err := os.MkdirTemp("", "reqmd-init-")
	if err != nil {
		return fmt.Errorf("validating scaffold: %w", err)
	}
	defer os.RemoveAll(dir)

	if err := os.WriteFile(filepath.Join(dir, "schema.yaml"), schema, 0o600); err != nil {
		return fmt.Errorf("validating scaffold: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, exampleName), example, 0o600); err != nil {
		return fmt.Errorf("validating scaffold: %w", err)
	}
	docs, err := parser.Discover(dir, parser.ParseOptions{})
	if err != nil {
		return fmt.Errorf("validating scaffold: %s", strings.ReplaceAll(err.Error(), dir, target))
	}
	if countRequirements(docs) == 0 {
		return fmt.Errorf("example %s contains no requirements", exampleName)
	}
	return nil
}
