package parser

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/dVoo/reqmd/internal/model"
	"github.com/dVoo/reqmd/internal/schema"
)

// DiscoverAtTag extracts the repository at the given git tag and returns the
// parsed documents plus each document's compiled schema projection. The schema
// registry is built for the snapshot itself: a canonical $id resolves to the
// snapshot's own vendored bytes (never the working tree's, which may hold
// uncommitted edits), the snapshot's own .reqmd/schemas directories are the ones
// indexed, and an explicitly configured schema directory is indexed from its
// snapshot copy when it lives inside the compared repository. Its directories are
// therefore excluded from the snapshot's document discovery too.
func DiscoverAtTag(root, tag string, explicitSchemaDirs []string) ([]model.Document, map[string]map[string]any, error) {
	if err := requireTag(root, tag); err != nil {
		return nil, nil, err
	}

	// Create temp dir.
	tmpDir, err := os.MkdirTemp("", "reqmd-baseline-*")
	if err != nil {
		return nil, nil, fmt.Errorf("creating temp dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	// Extract the repo at the tag: git archive tag | tar -xf - -C tmpDir.
	archive := exec.CommandContext(context.Background(), "git", "-C", root, "archive", tag)
	tar := exec.CommandContext(context.Background(), "tar", "-xf", "-", "-C", tmpDir)

	tar.Stdin, err = archive.StdoutPipe()
	if err != nil {
		return nil, nil, fmt.Errorf("piping git archive: %w", err)
	}

	if err = tar.Start(); err != nil {
		return nil, nil, fmt.Errorf("starting tar: %w", err)
	}

	// Start the git archive process (its stdout is piped to tar)
	if err = archive.Start(); err != nil {
		_ = tar.Wait()
		return nil, nil, fmt.Errorf("starting git archive: %w", err)
	}

	// Wait for both processes
	if err = archive.Wait(); err != nil {
		_ = tar.Wait()
		return nil, nil, fmt.Errorf("git archive %q failed: %w", tag, err)
	}
	if err = tar.Wait(); err != nil {
		return nil, nil, fmt.Errorf("tar extraction failed: %w", err)
	}

	// Discover docs in the extracted tree. A snapshot that cannot be parsed
	// (broken reqmd YAML, a schema that does not compile) comes back as
	// ParseErrors, which is the exit-2 class every tree command reports; the other
	// failures here (a missing tag, an unreadable root) are the command's own.
	reg, err := schema.NewSnapshotRegistry(explicitSchemaDirs, tmpDir, root)
	if err != nil {
		return nil, nil, fmt.Errorf("indexing the schema directories at tag %q: %w", tag, err)
	}
	docs, err := Discover(tmpDir, ParseOptions{Registry: reg})
	if err != nil {
		var parseErrors ParseErrors
		if !errors.As(err, &parseErrors) {
			return nil, nil, fmt.Errorf("discovering docs at tag %q: %w", tag, err)
		}
		// Name the repository paths the diff reports on, not the temp extraction
		// directory the rows were read from.
		for i := range parseErrors {
			parseErrors[i].File = relToTmpDir(tmpDir, parseErrors[i].File)
		}
		return nil, nil, parseErrors
	}

	// Rewrite paths to be relative to the repo root. git archive stores
	// files with paths relative to the repo root, so stripping the temp
	// dir prefix yields the original repo-relative path. Every node
	// (requirements and items) carries a Source path.
	for i := range docs {
		docs[i].Path = relToTmpDir(tmpDir, docs[i].Path)
		rewriteNodeSources(docs[i].Nodes, func(p string) string {
			return relToTmpDir(tmpDir, p)
		})
	}

	// Project each document's compiled schema: the diff compares the property
	// universe, and only the compiled form has followed a $ref, so an edit
	// confined to a composed base is visible. Compile hits the per-run cache the
	// discovery pass already filled.
	schemas := make(map[string]map[string]any, len(docs))
	for _, doc := range docs {
		dir := filepath.Join(tmpDir, doc.Path)
		raw, err := LoadSchema(dir)
		if err != nil {
			return nil, nil, ParseErrors{{File: filepath.Join(doc.Path, "schema.yaml"), Message: "loading schema: " + err.Error()}}
		}
		compiled, err := schema.Compile(raw, dir, reg)
		if err != nil {
			return nil, nil, ParseErrors{{File: filepath.Join(doc.Path, "schema.yaml"), Message: "compiling schema: " + err.Error()}}
		}
		schemas[doc.Path] = schema.Projection(compiled)
	}

	return docs, schemas, nil
}

// rewriteNodeSources applies fn to the Source of every node in the tree.
func rewriteNodeSources(nodes []*model.Node, fn func(string) string) {
	for _, n := range nodes {
		n.Source = fn(n.Source)
		rewriteNodeSources(n.Children, fn)
	}
}

// relToTmpDir returns path relative to the temp extraction directory.
func relToTmpDir(tmpDir, path string) string {
	if path == "" {
		return path
	}
	rel, err := filepath.Rel(tmpDir, path)
	if err != nil {
		return strings.TrimPrefix(path, tmpDir+string(filepath.Separator))
	}
	return rel
}

// requireTag validates that tag names a commit in the repository at root.
func requireTag(root, tag string) error {
	out, err := exec.CommandContext(context.Background(), "git", "-C", root, "rev-parse", "--verify", tag+"^{commit}").CombinedOutput()
	if err != nil {
		return fmt.Errorf("tag %q not found: %w: %s", tag, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// ListSubmodulesAtTag returns a map of submodule path → pinned commit SHA
// at the given git tag. Uses `git ls-tree -t <tag>` and filters for
// submodule entries (mode 160000, type commit). Returns an empty map
// if the tag has no submodules. Returns an error if the tag is invalid
// or the git command fails.
func ListSubmodulesAtTag(root, tag string) (map[string]string, error) {
	if err := requireTag(root, tag); err != nil {
		return nil, err
	}

	// Run git ls-tree -t <tag>
	//    Output format per line (space-separated, 4 fields):
	//      <mode> <type> <sha>\t<path>
	//    For submodules: mode=160000, type=commit
	out, err := exec.CommandContext(context.Background(), "git", "-C", root, "ls-tree", "-t", tag).Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s: %w", tag, err)
	}

	return parseLsTreeOutput(string(out)), nil
}

// parseLsTreeOutput parses the output of `git ls-tree -t <tag>` and
// returns only submodule entries (mode 160000, type commit) as
// path → SHA. Exposed as a separate function for unit testability.
//
// git ls-tree -t output format (one entry per line):
//
//	<mode> <type> <object>\t<file>
//
// Example:
//
//	160000 commit abc123def456...\tvendor/spec-a
//	100644 blob   789ghi012jkl...\tREADME.md
func parseLsTreeOutput(output string) map[string]string {
	result := make(map[string]string)
	if output == "" {
		return result
	}

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		// <mode> <type> <sha>\t<path>
		meta, path, found := strings.Cut(scanner.Text(), "\t")
		if !found {
			continue
		}
		fields := strings.Fields(meta)
		if len(fields) != 3 {
			continue
		}
		// Only submodules are pinned entries: mode 160000, type commit.
		if fields[0] == "160000" && fields[1] == "commit" {
			result[path] = fields[2]
		}
	}
	return result
}
