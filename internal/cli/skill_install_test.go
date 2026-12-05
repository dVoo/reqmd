package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/skills"
)

// TestSkills_Embedded checks the bundled skills carry the frontmatter every
// agent needs, and that the folder name matches the declared skill name.
func TestSkills_Embedded(t *testing.T) {
	all := skills.All()
	if len(all) == 0 {
		t.Fatal("no skills embedded")
	}
	for _, s := range all {
		text := string(s.Content)
		if !strings.HasPrefix(text, "---\n") {
			t.Errorf("%s: SKILL.md does not start with YAML frontmatter", s.Name)
		}
		for _, want := range []string{"name: " + s.Name, "description: "} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: SKILL.md missing %q", s.Name, want)
			}
		}
	}
}

// TestSkillInstall_SameStatusesAcrossRuns is the update path: a fresh install
// reports installed, an untouched re-run unchanged, and a hand-edited file
// updated.
func TestSkillInstall_SameStatusesAcrossRuns(t *testing.T) {
	root := filepath.Join(t.TempDir(), "skills")

	var out bytes.Buffer
	if err := runSkillInstall(skillInstallConfig{Dir: root}, false, &out); err != nil {
		t.Fatalf("first install: %v", err)
	}
	if got := strings.Count(out.String(), skillInstalled+"  "); got != len(skills.All()) {
		t.Errorf("first run reported %d installed, want %d:\n%s", got, len(skills.All()), out.String())
	}

	out.Reset()
	if err := runSkillInstall(skillInstallConfig{Dir: root}, false, &out); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if got := strings.Count(out.String(), skillUnchanged+"  "); got != len(skills.All()) {
		t.Errorf("second run reported %d unchanged, want %d:\n%s", got, len(skills.All()), out.String())
	}

	edited := filepath.Join(root, skills.All()[0].Name, skills.FileName)
	writeFile(t, root, filepath.Join(skills.All()[0].Name, skills.FileName), "---\nname: x\ndescription: y\n---\nedited\n")

	out.Reset()
	if err := runSkillInstall(skillInstallConfig{Dir: root}, false, &out); err != nil {
		t.Fatalf("third install: %v", err)
	}
	if !strings.Contains(out.String(), skillUpdated+"  "+edited) {
		t.Errorf("edited file not reported updated:\n%s", out.String())
	}
	got := readFileString(t, edited)
	if got != string(skills.All()[0].Content) {
		t.Error("edited file was not restored to the bundled content")
	}
}

// TestSkillInstall_Roots pins the vendor roots, including the ones where the
// global layout differs from the project layout (copilot).
func TestSkillInstall_Roots(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	tests := []struct {
		name   string
		cfg    skillInstallConfig
		target bool
		want   []string
	}{
		{"default is agents only", skillInstallConfig{Targets: []string{"agents"}}, false, []string{".agents/skills"}},
		{"vendor pair", skillInstallConfig{Targets: []string{"agents", "claude"}}, true, []string{".agents/skills", ".claude/skills"}},
		{"copilot project", skillInstallConfig{Targets: []string{"copilot"}}, true, []string{".github/skills"}},
		{"copilot global", skillInstallConfig{Targets: []string{"copilot"}, Global: true}, true, []string{filepath.Join(home, ".copilot/skills")}},
		{"gemini global", skillInstallConfig{Targets: []string{"gemini"}, Global: true}, true, []string{filepath.Join(home, ".gemini/skills")}},
		{"all five", skillInstallConfig{Targets: []string{"all"}}, true, []string{
			".agents/skills", ".claude/skills", ".github/skills", ".cursor/skills", ".gemini/skills",
		}},
		{"dedup", skillInstallConfig{Targets: []string{"claude", "all"}}, true, []string{
			".claude/skills", ".agents/skills", ".github/skills", ".cursor/skills", ".gemini/skills",
		}},
		{"dir", skillInstallConfig{Dir: "/tmp/x/skills"}, false, []string{"/tmp/x/skills"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := skillInstallRoots(tt.cfg, tt.target)
			if err != nil {
				t.Fatalf("roots: %v", err)
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("roots = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestSkillInstall_FlagErrors checks the combinations that would otherwise
// silently ignore a flag.
func TestSkillInstall_FlagErrors(t *testing.T) {
	tests := []struct {
		name   string
		cfg    skillInstallConfig
		target bool
		want   string
	}{
		{"dir with target", skillInstallConfig{Dir: "x", Targets: []string{"agents"}}, true, "--dir cannot be combined with --target"},
		{"dir with global", skillInstallConfig{Dir: "x", Global: true}, false, "--dir cannot be combined with --global"},
		{"unknown target", skillInstallConfig{Targets: []string{"nope"}}, true, "unknown --target"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := skillInstallRoots(tt.cfg, tt.target)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want containing %q", err, tt.want)
			}
		})
	}
}

// TestSkillInstall_RejectsSymlink makes sure installation never writes through
// a link that points somewhere else.
func TestSkillInstall_RefusesSymlink(t *testing.T) {
	root := t.TempDir()
	victim := filepath.Join(t.TempDir(), "victim.md")
	if err := os.WriteFile(victim, []byte("keep me"), 0o600); err != nil {
		t.Fatal(err)
	}

	skill := skills.All()[0]
	dir := filepath.Join(root, skill.Name)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, filepath.Join(dir, skills.FileName)); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	err := runSkillInstall(skillInstallConfig{Dir: root}, false, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("err = %v, want a symlink error", err)
	}
	if got := readFileString(t, victim); got != "keep me" {
		t.Errorf("symlink target was modified: %q", got)
	}
}

// TestSkillInstall_CommandRejectsArgs keeps the command a pure flag surface.
func TestSkillInstall_CommandRejectsArgs(t *testing.T) {
	if _, err := runCmd(t, newSkillInstallCmd(), "extra"); err == nil {
		t.Fatal("expected an argument error")
	}
}
