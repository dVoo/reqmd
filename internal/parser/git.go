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
//
// The compared repository is root's git work tree, not root itself: root is
// usually the spec tree, which is a subdirectory of the repository whose history
// is being compared. The whole repository is extracted, documents are discovered
// inside root's snapshot subtree, and the returned document paths are relative to
// root — the spelling the diff reports.
func DiscoverAtTag(root, tag string, explicitSchemaDirs []string) ([]model.Document, map[string]map[string]any, error) {
	if err := requireTag(root, tag); err != nil {
		return nil, nil, err
	}

	// Resolve the repository once. git archive lists paths from the work tree and
	// an in-repo --schema-dir is mapped by the same boundary, so using the spec
	// root here would put a sibling vendored/ outside the repository: it would be
	// indexed from the working tree, or fail when only the tag has it.
	toplevel, err := gitToplevel(root)
	if err != nil {
		return nil, nil, err
	}
	specRel, err := relWithin(toplevel, root)
	if err != nil {
		return nil, nil, err
	}

	// Create temp dir.
	tmpDir, err := os.MkdirTemp("", "reqmd-baseline-*")
	if err != nil {
		return nil, nil, fmt.Errorf("creating temp dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	// Extract the repository at the tag: git archive tag | tar -xf - -C tmpDir.
	archive := exec.CommandContext(context.Background(), "git", "-C", toplevel, "archive", tag)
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

	// The tag is reviewed-but-untrusted input and the parser follows symbolic
	// links, so a committed link to any readable file would publish that file as
	// spec content. Refuse a snapshot whose links leave the extraction.
	if err := refuseEscapingLinks(tmpDir); err != nil {
		return nil, nil, fmt.Errorf("tree at %q: %w", tag, err)
	}

	// The inspected tree inside the extraction. A ref that predates the spec root
	// entirely has nothing to compare, and the error names the repository path the
	// caller passed rather than the temp directory it was extracted into.
	inspectDir := filepath.Join(tmpDir, specRel)
	if st, statErr := os.Stat(inspectDir); statErr != nil || !st.IsDir() {
		return nil, nil, fmt.Errorf("%s does not exist in the tree at %q", filepath.ToSlash(specRel), tag)
	}

	// Discover docs in the extracted tree. A snapshot that cannot be parsed
	// (broken reqmd YAML, a schema that does not compile) comes back as
	// ParseErrors, which is the exit-2 class every tree command reports; the other
	// failures here (a missing tag, an unreadable root) are the command's own.
	reg, err := schema.NewSnapshotRegistry(explicitSchemaDirs, tmpDir, inspectDir, toplevel)
	if err != nil {
		return nil, nil, fmt.Errorf("indexing the schema directories at tag %q: %w", tag, err)
	}
	docs, err := Discover(inspectDir, ParseOptions{Registry: reg})
	if err != nil {
		var parseErrors ParseErrors
		if !errors.As(err, &parseErrors) {
			return nil, nil, fmt.Errorf("discovering docs at tag %q: %w", tag, err)
		}
		// Name the paths the diff reports on, not the temp extraction directory
		// the rows were read from.
		return nil, nil, rebaseErrors(parseErrors, inspectDir, tmpDir)
	}

	// Rewrite paths to be relative to the inspected tree, which is how the caller
	// spells them (the spec root, not the repository). Every node (requirements
	// and items) carries a Source path.
	for i := range docs {
		docs[i].Path = relToBase(inspectDir, docs[i].Path)
		rewriteNodeSources(docs[i].Nodes, func(p string) string {
			return relToBase(inspectDir, p)
		})
	}

	// Project each document's compiled schema: the diff compares the property
	// universe, and only the compiled form has followed a $ref, so an edit
	// confined to a composed base is visible. Compile hits the per-run cache the
	// discovery pass already filled.
	schemas := make(map[string]map[string]any, len(docs))
	for _, doc := range docs {
		dir := filepath.Join(inspectDir, doc.Path)
		raw, err := LoadSchema(dir)
		if err != nil {
			return nil, nil, schemaError(inspectDir, tmpDir, doc.Path, "loading schema", err)
		}
		compiled, err := schema.Compile(raw, dir, reg)
		if err != nil {
			return nil, nil, schemaError(inspectDir, tmpDir, doc.Path, "compiling schema", err)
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

// rebaseErrors rewrites the extraction paths a snapshot's parse errors embed
// into the spelling the caller reports: the file relative to the inspected spec
// root, and every temp path inside the message — bare or inside a file:// URL —
// relative to the spec root or, for a file outside it, to the repository root.
// Neither a row nor its message may name the temp extraction directory: it is
// unreadable to the developer and differs on every run.
func rebaseErrors(errs ParseErrors, inspectDir, tmpDir string) ParseErrors {
	for i := range errs {
		errs[i].File = relToBase(inspectDir, errs[i].File)
		errs[i].Message = rebaseMessage(errs[i].Message, inspectDir, tmpDir)
	}
	return errs
}

// rebaseMessage strips the extraction roots from a message, in both spellings
// the schema library uses: a bare path and a file:// URL.
func rebaseMessage(msg, inspectDir, tmpDir string) string {
	for _, root := range []string{inspectDir, tmpDir} {
		msg = strings.ReplaceAll(msg, "file://"+filepath.ToSlash(root)+"/", "")
		msg = strings.ReplaceAll(msg, root+string(filepath.Separator), "")
		msg = strings.ReplaceAll(msg, root, "")
	}
	return msg
}

// schemaError is one document schema's snapshot failure, spelled the way the
// caller reports it: the row names the document's own schema.yaml, and the
// message carries no extraction path.
func schemaError(inspectDir, tmpDir, docPath, verb string, err error) ParseErrors {
	row := ParseError{File: filepath.Join(docPath, "schema.yaml"), Message: verb + ": " + err.Error()}
	return rebaseErrors(ParseErrors{row}, inspectDir, tmpDir)
}

// refuseEscapingLinks fails when the extracted snapshot holds a symbolic link
// whose target lies outside root. A tag can commit `doc/leak.md -> /etc/passwd`
// and the document reads follow it, so without this check an untrusted tag
// publishes that file's contents as requirements.
func refuseEscapingLinks(root string) error {
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("resolving %s: %w", root, err)
	}
	return filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.Type()&os.ModeSymlink == 0 {
			return nil
		}
		// A dangling link is not followed by any read; the read reports it.
		target, err := filepath.EvalSymlinks(path)
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(rootReal, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("%s links outside the repository", filepath.ToSlash(relToBase(root, path)))
		}
		return nil
	})
}

// relToBase returns path relative to base: the spelling a caller reports. It
// never fails: a path it cannot relate falls back to its stripped form, and the
// caller reports the read that follows.
func relToBase(base, path string) string {
	if path == "" {
		return path
	}
	rel, err := filepath.Rel(base, path)
	if err != nil {
		return strings.TrimPrefix(path, base+string(filepath.Separator))
	}
	return rel
}

// gitToplevel resolves the working-tree root of the repository containing root:
// the boundary git archive lists paths from and an in-repo --schema-dir is mapped
// against.
func gitToplevel(root string) (string, error) {
	out, err := exec.CommandContext(context.Background(), "git", "-C", root, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", fmt.Errorf("resolving the repository root of %s: %w", root, err)
	}
	top := strings.TrimSpace(string(out))
	if top == "" {
		return "", fmt.Errorf("resolving the repository root of %s: git named no work tree", root)
	}
	return canonicalDir(top), nil
}

// relWithin returns p relative to base, both resolved the same way, and fails
// when p lies outside base: such a path is in no extraction of base.
func relWithin(base, p string) (string, error) {
	rel, err := filepath.Rel(canonicalDir(base), canonicalDir(p))
	if err != nil {
		return "", fmt.Errorf("resolving %s inside %s: %w", p, base, err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is outside the repository %s", p, base)
	}
	return rel, nil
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

	// Run git ls-tree -r -t <tag>: -r descends into nested trees, so a
	// submodule below another directory is found, not only top-level ones.
	//    Output format per line (space-separated, 4 fields):
	//      <mode> <type> <sha>\t<path>
	//    For submodules: mode=160000, type=commit
	out, err := exec.CommandContext(context.Background(), "git", "-C", root, "ls-tree", "-r", "-t", tag).Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s: %w", tag, err)
	}

	return parseLsTreeOutput(string(out)), nil
}

// parseLsTreeOutput parses the output of `git ls-tree -r -t <tag>` and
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
