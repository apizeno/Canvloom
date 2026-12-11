package skills

import (
	"embed"
	"io/fs"
	"sort"
	"strings"
)

//go:embed builtin/*/SKILL.md
var builtinFS embed.FS

// Skill represents a parsed Motion Agent SKILL.md entry.
type Skill struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Stage       string   `json:"stage"` // planning | implementing | critique | any
	Tags        []string `json:"tags"`
	Body        string   `json:"-"`
	Source      string   `json:"source"`
	Enabled     bool     `json:"enabled"`
}

// Registry manages built-in and routed Motion Agent skills.
type Registry struct {
	skills []Skill
}

// NewBuiltinRegistry loads all embedded SKILL.md definitions.
func NewBuiltinRegistry() *Registry {
	reg := &Registry{skills: make([]Skill, 0)}
	_ = fs.WalkDir(builtinFS, "builtin", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, "SKILL.md") {
			return nil
		}
		raw, readErr := builtinFS.ReadFile(path)
		if readErr != nil {
			return nil
		}
		sk := parseSkillMarkdown(string(raw))
		if sk.Name != "" {
			sk.ID = sk.Name
			sk.Source = "builtin"
			sk.Enabled = true
			reg.skills = append(reg.skills, sk)
		}
		return nil
	})
	sort.Slice(reg.skills, func(i, j int) bool { return reg.skills[i].ID < reg.skills[j].ID })
	return reg
}

// List returns metadata for all registered skills.
func (r *Registry) List() []Skill {
	out := make([]Skill, len(r.skills))
	copy(out, r.skills)
	return out
}

// SelectForStage returns the enabled skills matching a given orchestration stage.
func (r *Registry) SelectForStage(stage string) []Skill {
	target := strings.ToLower(strings.TrimSpace(stage))
	out := make([]Skill, 0)
	for _, sk := range r.skills {
		if !sk.Enabled {
			continue
		}
		if target == "" || sk.Stage == "" || sk.Stage == "any" || sk.Stage == target {
			out = append(out, sk)
		}
	}
	return out
}

// RenderContext formats selected skills into a clean prompt block and returns their IDs.
func RenderContext(selected []Skill) (string, []string) {
	if len(selected) == 0 {
		return "", nil
	}
	var b strings.Builder
	ids := make([]string, 0, len(selected))
	for _, sk := range selected {
		ids = append(ids, sk.ID)
		b.WriteString("\n--- SKILL: ")
		b.WriteString(sk.ID)
		b.WriteString(" ---\n")
		b.WriteString(strings.TrimSpace(sk.Body))
		b.WriteString("\n")
	}
	return b.String(), ids
}

func parseSkillMarkdown(raw string) Skill {
	var sk Skill
	text := strings.ReplaceAll(raw, "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		sk.Body = strings.TrimSpace(text)
		return sk
	}
	rest := text[4:]
	endIdx := strings.Index(rest, "\n---\n")
	if endIdx < 0 {
		sk.Body = strings.TrimSpace(text)
		return sk
	}
	front := rest[:endIdx]
	sk.Body = strings.TrimSpace(rest[endIdx+5:])

	for _, line := range strings.Split(front, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		switch k {
		case "name":
			sk.Name = v
		case "description":
			sk.Description = v
		case "stage":
			sk.Stage = strings.ToLower(v)
		case "tags":
			v = strings.Trim(v, "[]")
			for _, tag := range strings.Split(v, ",") {
				t := strings.TrimSpace(tag)
				if t != "" {
					sk.Tags = append(sk.Tags, t)
				}
			}
		}
	}
	return sk
}
