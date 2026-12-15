package skills

import (
	"embed"
	"fmt"
	"io/fs"
	"math"
	"sort"
	"strings"
	"unicode"
)

//go:embed builtin/*/SKILL.md
var builtinFS embed.FS

// Skill represents a parsed Motion Agent SKILL.md entry.
type Skill struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Stage          string   `json:"stage"`          // planning | implementing | repair | any
	Priority       string   `json:"priority"`       // core | domain
	Required       bool     `json:"required"`       // mandatory core skill never dropped by budget/relevance
	LegacyBaseline bool     `json:"legacyBaseline"` // true for original 4 Q2 skills
	Version        string   `json:"version"`
	License        string   `json:"license"`
	Tasks          []string `json:"tasks,omitempty"`
	Styles         []string `json:"styles,omitempty"`
	Tags           []string `json:"tags"`
	AntiTriggers   []string `json:"antiTriggers,omitempty"`
	Tools          []string `json:"tools,omitempty"`
	Body           string   `json:"-"`
	Source         string   `json:"source"`
	Enabled        bool     `json:"enabled"`
}

// TaskContext captures the unified stage and task metadata used for Q3 task-level
// skill routing without making extra model calls.
type TaskContext struct {
	Stage               string   `json:"stage"` // planning | implementing | repair
	Intent              string   `json:"intent"`
	WorkType            string   `json:"workType"`
	SecondaryWorkTypes  []string `json:"secondaryWorkTypes,omitempty"`
	RecipeID            string   `json:"recipeId,omitempty"`
	RecipeSkills        []string `json:"recipeSkills,omitempty"`
	Style               string   `json:"style,omitempty"`
	Language            string   `json:"language,omitempty"`
	RequiredEffects     []string `json:"requiredEffects,omitempty"`
	NegatedConcepts     []string `json:"negatedConcepts,omitempty"`
	AvailableTools      []string `json:"availableTools,omitempty"`
	DefectTypes         []string `json:"defectTypes,omitempty"`
	ContextBudgetTokens int      `json:"contextBudgetTokens"`
	DisableTaskRouting  bool     `json:"disableTaskRouting,omitempty"`
}

// SkillDecision records why a candidate skill was selected or excluded.
type SkillDecision struct {
	ID              string   `json:"id"`
	Version         string   `json:"version"`
	Source          string   `json:"source"`
	Priority        string   `json:"priority"`
	Required        bool     `json:"required,omitempty"`
	Selected        bool     `json:"selected"`
	Score           float64  `json:"score"`
	EstimatedTokens int      `json:"estimatedTokens"`
	Reasons         []string `json:"reasons,omitempty"`
	ExcludedReason  string   `json:"excludedReason,omitempty"`
}

// SkillSelectionResult holds selected skills, rendered prompt text, serialized
// budget usage, and full explainable decisions.
type SkillSelectionResult struct {
	Selected       []Skill         `json:"selected"`
	RenderedText   string          `json:"-"`
	SelectedIDs    []string        `json:"selectedIds"`
	Decisions      []SkillDecision `json:"decisions"`
	BudgetUsed     int             `json:"budgetUsed"`
	BudgetCap      int             `json:"budgetCap"`
	BudgetOverflow bool            `json:"budgetOverflow,omitempty"`
	Gaps           []string        `json:"gaps,omitempty"`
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
			if sk.Version == "" {
				sk.Version = "1.0.0"
			}
			if sk.Priority == "" {
				sk.Priority = "core"
			}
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

// ListLegacyBaseline returns only the original 4 Q2 core skills for ablation compatibility.
func (r *Registry) ListLegacyBaseline() []Skill {
	out := make([]Skill, 0, 4)
	for _, sk := range r.skills {
		if sk.Enabled && sk.LegacyBaseline {
			out = append(out, sk)
		}
	}
	return out
}

// SelectForStage returns the enabled legacy/core skills matching a given
// orchestration stage (kept backward-compatible for Q2 callers and ablation).
func (r *Registry) SelectForStage(stage string) []Skill {
	target := strings.ToLower(strings.TrimSpace(stage))
	out := make([]Skill, 0)
	for _, sk := range r.skills {
		if !sk.Enabled || !sk.LegacyBaseline {
			continue
		}
		if target == "" || sk.Stage == "" || sk.Stage == "any" || sk.Stage == target {
			out = append(out, sk)
		}
	}
	return out
}

// SelectForTask ranks and selects stage-appropriate core and domain skills under
// an explicit serialized token budget with deterministic, explainable decisions.
func (r *Registry) SelectForTask(ctx TaskContext) SkillSelectionResult {
	stage := strings.ToLower(strings.TrimSpace(ctx.Stage))
	budgetCap := ctx.ContextBudgetTokens
	if budgetCap <= 0 {
		budgetCap = 1400
	}

	// Q3-09 / Ablation compatibility mode: revert strictly to Q2 static stage skills
	if ctx.DisableTaskRouting {
		legacy := r.SelectForStage(stage)
		rendered, ids := RenderContext(legacy)
		decisions := make([]SkillDecision, 0, len(r.skills))
		legacySet := make(map[string]bool, len(ids))
		for _, id := range ids {
			legacySet[id] = true
		}
		for _, sk := range r.skills {
			est := estimateSkillTokens(sk)
			if legacySet[sk.ID] {
				decisions = append(decisions, SkillDecision{
					ID: sk.ID, Version: sk.Version, Source: sk.Source, Priority: sk.Priority,
					Required: sk.Required, Selected: true, Score: 10, EstimatedTokens: est,
					Reasons: []string{"legacy-q2-static-stage-match:" + stage},
				})
			} else {
				reason := "excluded_by_disable_task_routing_ablation"
				if sk.LegacyBaseline {
					reason = "stage_mismatch:" + sk.Stage
				}
				decisions = append(decisions, SkillDecision{
					ID: sk.ID, Version: sk.Version, Source: sk.Source, Priority: sk.Priority,
					Required: sk.Required, Selected: false, Score: 0, EstimatedTokens: est,
					ExcludedReason: reason,
				})
			}
		}
		used := estimateTokens(rendered)
		return SkillSelectionResult{
			Selected:       legacy,
			RenderedText:   rendered,
			SelectedIDs:    ids,
			Decisions:      decisions,
			BudgetUsed:     used,
			BudgetCap:      budgetCap,
			BudgetOverflow: used > budgetCap,
		}
	}

	toolSet := make(map[string]bool, len(ctx.AvailableTools))
	for _, t := range ctx.AvailableTools {
		toolSet[strings.ToLower(strings.TrimSpace(t))] = true
	}
	recipeSkillSet := make(map[string]bool, len(ctx.RecipeSkills))
	for _, id := range ctx.RecipeSkills {
		recipeSkillSet[strings.ToLower(strings.TrimSpace(id))] = true
	}
	negSet := make(map[string]bool, len(ctx.NegatedConcepts))
	for _, n := range ctx.NegatedConcepts {
		negSet[strings.ToLower(strings.TrimSpace(n))] = true
	}
	secSet := make(map[string]bool, len(ctx.SecondaryWorkTypes))
	for _, s := range ctx.SecondaryWorkTypes {
		secSet[strings.ToLower(strings.TrimSpace(s))] = true
	}

	intentLower := strings.ToLower(strings.TrimSpace(ctx.Intent + " " + strings.Join(ctx.RequiredEffects, " ")))
	styleLower := strings.ToLower(strings.TrimSpace(ctx.Style))
	workTypeLower := strings.ToLower(strings.TrimSpace(ctx.WorkType))

	type candidate struct {
		skill   Skill
		score   float64
		reasons []string
		excl    string
		estTok  int
	}

	cands := make([]candidate, 0, len(r.skills))
	gaps := make([]string, 0, 2)

	for _, sk := range r.skills {
		est := estimateSkillTokens(sk)
		if !sk.Enabled {
			cands = append(cands, candidate{skill: sk, excl: "disabled", estTok: est})
			continue
		}
		if stage != "" && sk.Stage != "" && sk.Stage != "any" && sk.Stage != stage {
			cands = append(cands, candidate{skill: sk, excl: "stage_mismatch:" + sk.Stage, estTok: est})
			continue
		}
		// Check tool availability when tools are declared
		if len(toolSet) > 0 && len(sk.Tools) > 0 {
			hasAnyTool := false
			for _, reqTool := range sk.Tools {
				if toolSet[strings.ToLower(reqTool)] {
					hasAnyTool = true
					break
				}
			}
			if !hasAnyTool && !sk.Required {
				cands = append(cands, candidate{skill: sk, excl: "unavailable_tools:" + strings.Join(sk.Tools, ","), estTok: est})
				gaps = append(gaps, "skill-tool-gap:"+sk.ID)
				continue
			}
		}

		// Mandatory core stage skills always qualify first
		if sk.Priority == "core" {
			reasons := []string{"core-stage-skill:" + stage}
			if sk.Required {
				reasons = append(reasons, "mandatory-contract")
			}
			cands = append(cands, candidate{skill: sk, score: 100.0, reasons: reasons, estTok: est})
			continue
		}

		// Domain skill scoring
		if blockedBy := matchAntiTrigger(sk.AntiTriggers, workTypeLower, styleLower, intentLower, negSet); blockedBy != "" {
			cands = append(cands, candidate{skill: sk, excl: "anti_trigger:" + blockedBy, estTok: est})
			continue
		}

		score := 0.0
		reasons := make([]string, 0, 4)

		if recipeSkillSet[strings.ToLower(sk.ID)] {
			score += 5.0
			reasons = append(reasons, "recipe-recommended:"+ctx.RecipeID)
		}
		for _, t := range sk.Tasks {
			tl := strings.ToLower(t)
			if workTypeLower != "" && tl == workTypeLower {
				score += 4.5
				reasons = append(reasons, "work-type:"+workTypeLower)
			} else if secSet[tl] {
				score += 2.5
				reasons = append(reasons, "secondary-work-type:"+tl)
			}
		}
		for _, st := range sk.Styles {
			sl := strings.ToLower(st)
			if styleLower != "" && (styleLower == sl || strings.Contains(styleLower, sl)) {
				score += 3.0
				reasons = append(reasons, "style-match:"+sl)
			}
		}
		tagHits := 0
		for _, tag := range sk.Tags {
			tl := strings.ToLower(tag)
			if negSet[tl] {
				score -= 4.0
				reasons = append(reasons, "negated:"+tl)
				continue
			}
			if containsCue(intentLower, tl) {
				score += 1.5
				tagHits++
			}
		}
		if tagHits > 0 {
			reasons = append(reasons, fmt.Sprintf("tag-hits:%d", tagHits))
		}

		// Relevance threshold for domain skills so unrelated/general tasks stay clean
		if score < 3.5 {
			cands = append(cands, candidate{
				skill:   sk,
				score:   math.Round(score*100) / 100,
				reasons: reasons,
				excl:    "below_relevance_threshold",
				estTok:  est,
			})
			continue
		}
		cands = append(cands, candidate{
			skill:   sk,
			score:   math.Round(score*100) / 100,
			reasons: reasons,
			estTok:  est,
		})
	}

	// Sort deterministically: required/core first, then descending score, then ID
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].skill.Required != cands[j].skill.Required {
			return cands[i].skill.Required
		}
		if (cands[i].excl == "") != (cands[j].excl == "") {
			return cands[i].excl == ""
		}
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].skill.ID < cands[j].skill.ID
	})

	selected := make([]Skill, 0, 4)
	decisions := make([]SkillDecision, 0, len(cands))
	usedTokens := 0
	budgetOverflow := false
	domainSelected := 0
	const maxDomainSkillsPerStage = 2

	for _, c := range cands {
		if c.excl != "" {
			decisions = append(decisions, SkillDecision{
				ID: c.skill.ID, Version: c.skill.Version, Source: c.skill.Source,
				Priority: c.skill.Priority, Required: c.skill.Required,
				Selected: false, Score: c.score, EstimatedTokens: c.estTok,
				Reasons: c.reasons, ExcludedReason: c.excl,
			})
			continue
		}
		if c.skill.Required {
			selected = append(selected, c.skill)
			usedTokens += c.estTok
			if usedTokens > budgetCap {
				budgetOverflow = true
			}
			decisions = append(decisions, SkillDecision{
				ID: c.skill.ID, Version: c.skill.Version, Source: c.skill.Source,
				Priority: c.skill.Priority, Required: true,
				Selected: true, Score: c.score, EstimatedTokens: c.estTok,
				Reasons: c.reasons,
			})
			continue
		}
		if c.skill.Priority == "domain" && domainSelected >= maxDomainSkillsPerStage {
			decisions = append(decisions, SkillDecision{
				ID: c.skill.ID, Version: c.skill.Version, Source: c.skill.Source,
				Priority: c.skill.Priority, Selected: false, Score: c.score,
				EstimatedTokens: c.estTok, Reasons: c.reasons,
				ExcludedReason: "domain_skill_quota_reached",
			})
			continue
		}
		if usedTokens+c.estTok > budgetCap {
			decisions = append(decisions, SkillDecision{
				ID: c.skill.ID, Version: c.skill.Version, Source: c.skill.Source,
				Priority: c.skill.Priority, Selected: false, Score: c.score,
				EstimatedTokens: c.estTok, Reasons: c.reasons,
				ExcludedReason: "context_budget_exceeded",
			})
			continue
		}
		selected = append(selected, c.skill)
		usedTokens += c.estTok
		if c.skill.Priority == "domain" {
			domainSelected++
		}
		decisions = append(decisions, SkillDecision{
			ID: c.skill.ID, Version: c.skill.Version, Source: c.skill.Source,
			Priority: c.skill.Priority, Selected: true, Score: c.score,
			EstimatedTokens: c.estTok, Reasons: c.reasons,
		})
	}

	rendered, ids := RenderContext(selected)
	actualEst := estimateTokens(rendered)
	if actualEst > budgetCap {
		budgetOverflow = true
	}

	return SkillSelectionResult{
		Selected:       selected,
		RenderedText:   rendered,
		SelectedIDs:    ids,
		Decisions:      decisions,
		BudgetUsed:     actualEst,
		BudgetCap:      budgetCap,
		BudgetOverflow: budgetOverflow,
		Gaps:           gaps,
	}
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
		if sk.Version != "" {
			b.WriteString(" (v")
			b.WriteString(sk.Version)
			b.WriteString(")")
		}
		b.WriteString(" ---\n")
		b.WriteString(strings.TrimSpace(sk.Body))
		b.WriteString("\n")
	}
	return b.String(), ids
}

func estimateSkillTokens(sk Skill) int {
	block, _ := RenderContext([]Skill{sk})
	return estimateTokens(block)
}

func estimateTokens(text string) int {
	if strings.TrimSpace(text) == "" {
		return 0
	}
	cjk := 0
	other := 0
	for _, r := range text {
		if unicode.Is(unicode.Han, r) || (r >= 0x3000 && r <= 0x303F) || (r >= 0xFF00 && r <= 0xFFEF) {
			cjk++
		} else {
			other++
		}
	}
	est := int(math.Ceil(float64(cjk)*1.5 + float64(other)/3.8))
	if est < 1 {
		est = 1
	}
	return est
}

func matchAntiTrigger(antiTriggers []string, workType, style, intent string, negSet map[string]bool) string {
	for _, at := range antiTriggers {
		al := strings.ToLower(strings.TrimSpace(at))
		if al == "" {
			continue
		}
		if al == "logo-only" && workType == "logo-intro" {
			return al
		}
		if al == "hardware-cutaway" && workType == "3d-product-explainer" {
			return al
		}
		if strings.Contains(workType, al) || strings.Contains(style, al) {
			return al
		}
	}
	return ""
}

func containsCue(text, cue string) bool {
	if text == "" || cue == "" {
		return false
	}
	return strings.Contains(text, cue)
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
		case "priority":
			sk.Priority = strings.ToLower(v)
		case "required":
			sk.Required = strings.EqualFold(v, "true")
		case "legacy_baseline":
			sk.LegacyBaseline = strings.EqualFold(v, "true")
		case "version":
			sk.Version = v
		case "license":
			sk.License = v
		case "tags":
			sk.Tags = parseFrontmatterList(v)
		case "tasks":
			sk.Tasks = parseFrontmatterList(v)
		case "styles":
			sk.Styles = parseFrontmatterList(v)
		case "anti_triggers":
			sk.AntiTriggers = parseFrontmatterList(v)
		case "tools":
			sk.Tools = parseFrontmatterList(v)
		}
	}
	return sk
}

func parseFrontmatterList(v string) []string {
	v = strings.Trim(v, "[]")
	var out []string
	for _, item := range strings.Split(v, ",") {
		t := strings.TrimSpace(item)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}
