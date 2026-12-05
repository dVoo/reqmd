package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dVoo/reqmd/internal/skills"
	"github.com/spf13/cobra"
)

// skillRoots are the well-known Agent Skills roots. Every vendor accepts the
// same <root>/<skill>/SKILL.md layout, so one file serves all of them; only the
// root differs per agent, and only `agents` is vendor-neutral.
var skillRoots = []skillRoot{
	{"agents", ".agents/skills", ".agents/skills"},
	{"claude", ".claude/skills", ".claude/skills"},
	{"copilot", ".github/skills", ".copilot/skills"},
	{"cursor", ".cursor/skills", ".cursor/skills"},
	{"gemini", ".gemini/skills", ".gemini/skills"},
}

type skillRoot struct {
	Name   string
	Local  string // relative to the working directory
	Global string // relative to the home directory
}

// What the write policy did with one skill file.
const (
	skillInstalled = "installed"
	skillUpdated   = "updated"
	skillUnchanged = "unchanged"
)

type skillInstallConfig struct {
	Targets []string
	Global  bool
	Dir     string
}

func newSkillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "skill",
		Aliases: []string{"skills"},
		Short:   "Install the bundled Agent Skills",
	}
	cmd.AddCommand(newSkillInstallCmd())
	return cmd
}

func newSkillInstallCmd() *cobra.Command {
	var cfg skillInstallConfig

	var names []string
	for _, s := range skills.All() {
		names = append(names, s.Name)
	}

	cmd := &cobra.Command{
		Use:   "install",
		Short: "Write the bundled skills into an agent's skill root",
		Long: `Install the Agent Skills bundled in this binary into an agent's skill directory.

The layout is the agent-skills.io one — <root>/<skill>/SKILL.md — read by
Claude Code, GitHub Copilot, Codex, Cursor and Gemini CLI. The default root is
.agents/skills, the vendor-neutral one; add --target for agents that only read
their own root. Re-running after a reqmd upgrade rewrites changed files and
leaves identical ones alone, so it is also the update path.

Bundled skills: ` + strings.Join(names, ", ") + `

Roots:
  agents   .agents/skills    ⏐ ~/.agents/skills     (Codex, Cursor, Copilot)
  claude   .claude/skills    ⏐ ~/.claude/skills     (Claude Code)
  copilot  .github/skills    ⏐ ~/.copilot/skills    (GitHub Copilot)
  cursor   .cursor/skills    ⏐ ~/.cursor/skills     (Cursor)
  gemini   .gemini/skills    ⏐ ~/.gemini/skills     (Gemini CLI)

--global installs under the home directory instead of the working directory.
--dir writes to an explicit root and cannot be combined with an explicit
--target or --global.`,
		Example: `  reqmd skill install
  reqmd skill install --target claude
  reqmd skill install --target agents,claude --global
  reqmd skill install --dir ~/.pi/agent/skills`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runSkillInstall(cfg, cmd.Flags().Changed("target"), cmd.ErrOrStderr())
		},
	}
	cmd.Flags().StringSliceVar(&cfg.Targets, "target", []string{"agents"}, "Roots to install into: agents, claude, copilot, cursor, gemini, all")
	cmd.Flags().BoolVar(&cfg.Global, "global", false, "Install under the home directory instead of the working directory")
	cmd.Flags().StringVar(&cfg.Dir, "dir", "", "Explicit skill root to install into")
	return cmd
}

// skillInstallRoots resolves the flags to one root per target, in flag order
// and without duplicates, so `--target agents,all` writes and reports once.
func skillInstallRoots(cfg skillInstallConfig, targetSet bool) ([]string, error) {
	if cfg.Dir != "" {
		if targetSet {
			return nil, errors.New("--dir cannot be combined with --target")
		}
		if cfg.Global {
			return nil, errors.New("--dir cannot be combined with --global")
		}
		return []string{cfg.Dir}, nil
	}

	var base string
	if cfg.Global {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("resolving home directory: %w (use --dir to pick a root)", err)
		}
		base = home
	}

	var out []string
	seen := make(map[string]bool, len(skillRoots))
	add := func(r skillRoot) {
		root := r.Local
		if base != "" {
			root = filepath.Join(base, r.Global)
		}
		if !seen[root] {
			seen[root] = true
			out = append(out, root)
		}
	}
	for _, target := range cfg.Targets {
		if target == "all" {
			for _, r := range skillRoots {
				add(r)
			}
			continue
		}
		r, ok := lookupSkillRoot(target)
		if !ok {
			return nil, fmt.Errorf("unknown --target %q: want agents, claude, copilot, cursor, gemini or all", target)
		}
		add(r)
	}
	return out, nil
}

func lookupSkillRoot(name string) (skillRoot, bool) {
	for _, r := range skillRoots {
		if r.Name == name {
			return r, true
		}
	}
	return skillRoot{}, false
}

func runSkillInstall(cfg skillInstallConfig, targetSet bool, w io.Writer) error {
	roots, err := skillInstallRoots(cfg, targetSet)
	if err != nil {
		return err
	}

	bundled := skills.All()
	for _, root := range roots {
		counts := map[string]int{}
		for _, s := range bundled {
			status, err := installSkill(root, s)
			if err != nil {
				return err
			}
			counts[status]++
			fmt.Fprintf(w, "%s  %s\n", status, filepath.Join(root, s.Name, skills.FileName))
		}
		fmt.Fprintf(w, "%s: %d installed, %d updated, %d unchanged\n",
			root, counts[skillInstalled], counts[skillUpdated], counts[skillUnchanged])
	}
	return nil
}

// installSkill writes one skill into root, rewriting the file only when its
// content actually changed so a re-run keeps timestamps and reports no drift.
func installSkill(root string, s skills.Skill) (string, error) {
	path := filepath.Join(root, s.Name, skills.FileName)

	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("%s is a symlink; remove it so the skill can be installed", path)
	}

	existing, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return "", fmt.Errorf("creating %s: %w", filepath.Dir(path), err)
		}
		return skillInstalled, os.WriteFile(path, s.Content, 0o644)
	case err != nil:
		return "", fmt.Errorf("reading %s: %w", path, err)
	case bytes.Equal(existing, s.Content):
		return skillUnchanged, nil
	}
	return skillUpdated, os.WriteFile(path, s.Content, 0o644)
}
