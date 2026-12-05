# Package: skills

<!-- reqmd: generated -->

## internal/skills/skills.go
### CODE-skills-files-19fe250: files
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/skills/skills.go
x-reqmd.source-line: 12
x-reqmd.symbol-kind: var
trace: []
```

go:embed */SKILL.md

### CODE-skills-Skill-efe6c36: Skill
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/skills/skills.go
x-reqmd.source-line: 16
x-reqmd.symbol-kind: type
trace: []
```

Skill is one bundled Agent Skill: the folder name doubles as the skill's
`name` frontmatter field, as the Agent Skills spec requires.

### CODE-skills-All-6cb67a4: All
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/skills/skills.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: function
trace: []
```

All returns the bundled skills, sorted by name. The embedded filesystem is
fixed at build time, so a read failure is a build error, not a run-time one.

### CODE-skills-FileName-c64cd88: FileName
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/skills/skills.go
x-reqmd.source-line: 41
x-reqmd.symbol-kind: const
trace: []
```

FileName is the name every agent expects inside a skill folder.

