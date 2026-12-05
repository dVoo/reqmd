// Package skills embeds the Agent Skills reqmd ships. The SKILL.md files live
// here so the binary and the Hugo site (mounted at static/skills) serve one
// copy; see site/hugo.yaml.
package skills

import (
	"embed"
	"sort"
)

//go:embed */SKILL.md
var files embed.FS

// Skill is one bundled Agent Skill: the folder name doubles as the skill's
// `name` frontmatter field, as the Agent Skills spec requires.
type Skill struct {
	Name    string
	Content []byte
}

// All returns the bundled skills, sorted by name. The embedded filesystem is
// fixed at build time, so a read failure is a build error, not a run-time one.
func All() []Skill {
	dirs, err := files.ReadDir(".")
	if err != nil {
		panic("skills: read embedded dir: " + err.Error())
	}
	out := make([]Skill, 0, len(dirs))
	for _, d := range dirs {
		content, err := files.ReadFile(d.Name() + "/" + FileName)
		if err != nil {
			panic("skills: read " + d.Name() + ": " + err.Error())
		}
		out = append(out, Skill{Name: d.Name(), Content: content})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// FileName is the name every agent expects inside a skill folder.
const FileName = "SKILL.md"
