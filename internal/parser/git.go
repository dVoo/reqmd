package parser

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/dVoo/reqmd/internal/model"
)

// DiscoverAtTagWithSchemas extracts the repo at the given git tag into a temp
// directory, runs the standard Discover pipeline, and returns the parsed
// documents plus the raw schema.yaml content for each document directory.
// DiscoverAtTagWithSchemas extracts the repository at the given git tag and
// returns the parsed documents plus the raw schema map per document path.
// An empty subdir extracts the whole repository; a subdir narrows both the
// archive and the discovery to that path, which is how a repository that also
// holds tutorial or fixture schema trees is diffed safely.
func DiscoverAtTagWithSchemas(root, tag, subdir string) ([]model.Document, map[string]map[string]any, error) {
	return discoverAtTag(root, tag, subdir)
}

// discoverAtTag extracts the repo at the given git tag and returns both the
// parsed documents and the raw schema maps per document path.
func discoverAtTag(root, tag, subdir string) ([]model.Document, map[string]map[string]any, error) {
	// Validate tag exists.
	verifyCmd := exec.CommandContext(context.Background(), "git", "-C", root, "rev-parse", "--verify", tag)
	if out, err := verifyCmd.CombinedOutput(); err != nil {
		return nil, nil, fmt.Errorf("tag %q not found: %w: %s", tag, err, strings.TrimSpace(string(out)))
	}

	// Create temp dir.
	tmpDir, err := os.MkdirTemp("", "reqmd-baseline-*")
	if err != nil {
		return nil, nil, fmt.Errorf("creating temp dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	// Extract the repo (or one subtree of it) at the tag:
	// git archive tag [-- subdir] | tar -xf - -C tmpDir.
	archiveArgs := []string{"-C", root, "archive", tag}
	if subdir != "" {
		archiveArgs = append(archiveArgs, "--", subdir)
	}
	archive := exec.CommandContext(context.Background(), "git", archiveArgs...)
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

	// Discover docs in the extracted tree (or in the extracted subtree).
	discoverRoot := tmpDir
	if subdir != "" {
		discoverRoot = filepath.Join(tmpDir, subdir)
	}
	docs, err := Discover(discoverRoot)
	if err != nil {
		return nil, nil, fmt.Errorf("discovering docs at tag %q: %w", tag, err)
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

	// Load raw schemas for each discovered document.
	schemas := make(map[string]map[string]any, len(docs))
	for _, doc := range docs {
		schema, err := LoadSchema(filepath.Join(tmpDir, doc.Path))
		if err != nil {
			return nil, nil, fmt.Errorf("loading schema for %s: %w", doc.Path, err)
		}
		schemas[doc.Path] = schema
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

// ListSubmodulesAtTag returns a map of submodule path → pinned commit SHA
// at the given git tag. Uses `git ls-tree -t <tag>` and filters for
// submodule entries (mode 160000, type commit). Returns an empty map
// if the tag has no submodules. Returns an error if the tag is invalid
// or the git command fails.
func ListSubmodulesAtTag(root, tag string) (map[string]string, error) {
	// 1. Validate tag exists
	//    git -C root rev-parse --verify <tag>^{commit}
	if err := exec.CommandContext(context.Background(), "git", "-C", root, "rev-parse", "--verify", tag+"^{commit}").Run(); err != nil {
		return nil, fmt.Errorf("tag %q not found", tag)
	}

	// 2. Run git ls-tree -t <tag>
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
	// Increase buffer size for very long paths (default 64KB may not be enough)
	const (
		scannerInitialBuf = 64 * 1024
		scannerMaxBuf     = 1024 * 1024
	)
	buf := make([]byte, 0, scannerInitialBuf)
	scanner.Buffer(buf, scannerMaxBuf)

	for scanner.Scan() {
		line := scanner.Bytes()
		// Find tab separator between metadata and path
		metaBytes, pathBytes, found := bytes.Cut(line, []byte{'\t'})
		if !found {
			continue
		}
		meta := string(metaBytes)
		path := string(pathBytes)

		// Parse mode type sha
		var mode, typeStr, sha string
		if _, err := fmt.Sscanf(meta, "%s %s %s", &mode, &typeStr, &sha); err != nil {
			continue
		}

		// Filter: only submodules (mode 160000, type commit)
		if mode == "160000" && typeStr == "commit" {
			result[path] = sha
		}
	}
	return result
}
