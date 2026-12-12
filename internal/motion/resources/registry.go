package resources

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Selection holds the matched M4 resources for a single Motion Agent run.
type Selection struct {
	Profile    *StyleProfile    `json:"profile,omitempty"`
	Knowledge  []KnowledgeEntry `json:"knowledge"`
	Cases      []CaseEntry      `json:"cases"`
	Primitives []PrimitiveInfo  `json:"primitives"`
}

// Catalog summarizes all registered M4 resources for inspection endpoints.
type Catalog struct {
	Profiles   []StyleProfile   `json:"profiles"`
	Knowledge  []KnowledgeEntry `json:"knowledge"`
	Cases      []CaseEntry      `json:"cases"`
	Primitives []PrimitiveInfo  `json:"primitives"`
}

// Registry stores curated knowledge, reference cases, style profiles, and primitives.
type Registry struct {
	mu                sync.RWMutex
	profiles          []StyleProfile
	knowledge         []KnowledgeEntry
	externalKnowledge []KnowledgeEntry
	cases             []CaseEntry
	primitives        []PrimitiveInfo
}

// SetApprovedKnowledge replaces the locally approved M8 candidates used by retrieval.
// Candidates remain outside the built-in catalog and are only advisory context.
func (r *Registry) SetApprovedKnowledge(entries []KnowledgeEntry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.externalKnowledge = append([]KnowledgeEntry(nil), entries...)
}

var defaultReg = NewRegistry()

// DefaultRegistry returns the built-in M4 resource registry.
func DefaultRegistry() *Registry {
	return defaultReg
}

// NewRegistry creates a Registry loaded with all built-in M4 resources.
func NewRegistry() *Registry {
	return &Registry{
		profiles:   builtinProfiles(),
		knowledge:  builtinKnowledge(),
		cases:      builtinCases(),
		primitives: builtinPrimitives(),
	}
}

// Catalog returns all built-in profiles, knowledge entries, cases, and primitives.
func (r *Registry) Catalog() Catalog {
	r.mu.RLock()
	defer r.mu.RUnlock()
	knowledge := append([]KnowledgeEntry(nil), r.knowledge...)
	knowledge = append(knowledge, r.externalKnowledge...)
	return Catalog{
		Profiles:   append([]StyleProfile(nil), r.profiles...),
		Knowledge:  knowledge,
		Cases:      append([]CaseEntry(nil), r.cases...),
		Primitives: append([]PrimitiveInfo(nil), r.primitives...),
	}
}

// SelectForTask retrieves the most relevant StyleProfile, knowledge entries,
// reference cases, and motion primitives for a generation request.
func (r *Registry) SelectForTask(prompt, stylePreset, aspectRatio string) Selection {
	profile := r.ResolveProfile(stylePreset)

	queryLower := strings.ToLower(strings.TrimSpace(prompt + " " + stylePreset + " " + aspectRatio))
	boostTags := map[string]int{}
	if profile != nil {
		for _, t := range profile.CaseTags {
			boostTags[strings.ToLower(t)] += 3
		}
		for _, t := range profile.KnowledgeTags {
			boostTags[strings.ToLower(t)] += 2
		}
	}
	if aspectRatio == "9:16" || aspectRatio == "3:4" || aspectRatio == "2:3" {
		boostTags["vertical"] += 3
		boostTags["9:16"] += 3
	}

	selectedKB := r.rankKnowledge(queryLower, boostTags, 3)
	selectedCases := r.rankCases(queryLower, boostTags, 2)
	selectedPrims := r.rankPrimitives(queryLower, selectedCases, 6)

	return Selection{
		Profile:    profile,
		Knowledge:  selectedKB,
		Cases:      selectedCases,
		Primitives: selectedPrims,
	}
}

// KnowledgeIDs returns IDs of selected knowledge entries.
func (s Selection) KnowledgeIDs() []string {
	out := make([]string, 0, len(s.Knowledge))
	for _, k := range s.Knowledge {
		out = append(out, k.ID)
	}
	return out
}

// CaseIDs returns IDs of selected reference cases.
func (s Selection) CaseIDs() []string {
	out := make([]string, 0, len(s.Cases))
	for _, c := range s.Cases {
		out = append(out, c.ID)
	}
	return out
}

// PrimitiveIDs returns IDs of selected primitives.
func (s Selection) PrimitiveIDs() []string {
	out := make([]string, 0, len(s.Primitives))
	for _, p := range s.Primitives {
		out = append(out, p.ID)
	}
	return out
}

// ProfileID returns the matched StyleProfile ID or empty string.
func (s Selection) ProfileID() string {
	if s.Profile == nil {
		return ""
	}
	return s.Profile.ID
}

// RenderPlanningContext formats the StyleProfile, knowledge rules, and reference
// case blueprints for the Director/Planning stage.
func (s Selection) RenderPlanningContext() string {
	var b strings.Builder
	if s.Profile != nil {
		b.WriteString("### Style Profile (Advisory — User Intent, Colors & Assets Always Override)\n")
		b.WriteString(fmt.Sprintf("- Profile: %s (%s)\n", s.Profile.Name, s.Profile.ID))
		b.WriteString(fmt.Sprintf("- Composition: %s\n", s.Profile.Composition))
		b.WriteString(fmt.Sprintf("- Palette Guidance: %s\n", s.Profile.PaletteGuidance))
		b.WriteString(fmt.Sprintf("- Motion Language: %s\n", s.Profile.MotionLanguage))
		if len(s.Profile.AntiPatterns) > 0 {
			b.WriteString(fmt.Sprintf("- Avoid: %s\n", strings.Join(s.Profile.AntiPatterns, "; ")))
		}
		b.WriteString("\n")
	}

	if len(s.Knowledge) > 0 {
		b.WriteString("### Curated Motion Knowledge\n")
		for _, k := range s.Knowledge {
			b.WriteString(fmt.Sprintf("- [%s] %s: %s\n", k.ID, k.Title, k.Summary))
			for _, rule := range k.Rules {
				b.WriteString(fmt.Sprintf("  * %s\n", rule))
			}
		}
		b.WriteString("\n")
	}

	if len(s.Cases) > 0 {
		b.WriteString("### Reference Case Blueprints (Adapt Structure, Never Copy Verbatim)\n")
		for _, c := range s.Cases {
			b.WriteString(fmt.Sprintf("- [%s] %s (%s, %ds): %s\n", c.ID, c.Title, c.Category, c.DurationSec, c.Concept))
			b.WriteString(fmt.Sprintf("  * Composition: %s | Motion: %s\n", c.Composition, c.MotionLanguage))
			if len(c.SceneBlueprint) > 0 {
				b.WriteString(fmt.Sprintf("  * Blueprint: %s\n", strings.Join(c.SceneBlueprint, " -> ")))
			}
			if len(c.RecommendedPrimitives) > 0 {
				b.WriteString(fmt.Sprintf("  * Suggested Primitives: %s\n", strings.Join(c.RecommendedPrimitives, ", ")))
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// RenderImplementationContext formats the registered deterministic primitives
// and engineering guardrails for the Implementation stage.
func (s Selection) RenderImplementationContext() string {
	var b strings.Builder
	b.WriteString("### Registered Deterministic Primitives (window.CanvloomPrimitives)\n")
	for _, p := range s.Primitives {
		b.WriteString(fmt.Sprintf("- `%s` (%s): %s\n  Signature: `%s`\n", p.ID, p.Category, p.Description, p.Signature))
	}
	return strings.TrimSpace(b.String())
}

func (r *Registry) rankKnowledge(query string, boost map[string]int, limit int) []KnowledgeEntry {
	r.mu.RLock()
	knowledge := append([]KnowledgeEntry(nil), r.knowledge...)
	knowledge = append(knowledge, r.externalKnowledge...)
	r.mu.RUnlock()
	type scored struct {
		entry KnowledgeEntry
		score int
	}
	list := make([]scored, 0, len(knowledge))
	for _, k := range knowledge {
		sc := 1
		// Always favor technical-implementation & visual-design baseline
		if k.Topic == "technical-implementation" || k.Topic == "visual-design" {
			sc += 2
		}
		for _, tag := range k.Tags {
			tl := strings.ToLower(tag)
			if strings.Contains(query, tl) {
				sc += 4
			}
			sc += boost[tl]
		}
		list = append(list, scored{entry: k, score: sc})
	}
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].score > list[j].score
	})
	if limit > len(list) {
		limit = len(list)
	}
	out := make([]KnowledgeEntry, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, list[i].entry)
	}
	return out
}

func (r *Registry) rankCases(query string, boost map[string]int, limit int) []CaseEntry {
	type scored struct {
		entry CaseEntry
		score int
	}
	list := make([]scored, 0, len(r.cases))
	for _, c := range r.cases {
		sc := 0
		if strings.Contains(query, strings.ToLower(c.Category)) {
			sc += 3
		}
		for _, tag := range c.Tags {
			tl := strings.ToLower(tag)
			if strings.Contains(query, tl) {
				sc += 4
			}
			sc += boost[tl]
		}
		list = append(list, scored{entry: c, score: sc})
	}
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].score > list[j].score
	})
	if limit > len(list) {
		limit = len(list)
	}
	out := make([]CaseEntry, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, list[i].entry)
	}
	return out
}

func (r *Registry) rankPrimitives(query string, cases []CaseEntry, limit int) []PrimitiveInfo {
	caseBoost := map[string]int{}
	for _, c := range cases {
		for _, pid := range c.RecommendedPrimitives {
			caseBoost[pid] += 5
		}
	}
	type scored struct {
		entry PrimitiveInfo
		score int
	}
	list := make([]scored, 0, len(r.primitives))
	for _, p := range r.primitives {
		sc := 1 + caseBoost[p.ID]
		for _, tag := range p.Tags {
			if strings.Contains(query, strings.ToLower(tag)) {
				sc += 3
			}
		}
		list = append(list, scored{entry: p, score: sc})
	}
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].score > list[j].score
	})
	if limit > len(list) {
		limit = len(list)
	}
	out := make([]PrimitiveInfo, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, list[i].entry)
	}
	return out
}
