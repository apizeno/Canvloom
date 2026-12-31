package agent

import (
	"os"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/resources"
	"github.com/apizeno/Canvloom/internal/motion/skills"
	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// IsDisableTaskRoutingEnvEnabled checks the global force-disable env var.
func IsDisableTaskRoutingEnvEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("CANVLOOM_MOTION_DISABLE_TASK_ROUTING")))
	return v == "1" || v == "true" || v == "yes"
}

// IsEnableTaskRoutingEnvEnabled checks the explicit experimental opt-in env var.
func IsEnableTaskRoutingEnvEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("CANVLOOM_MOTION_ENABLE_TASK_ROUTING")))
	return v == "1" || v == "true" || v == "yes"
}

// ResolveTaskRoutingEnabled resolves whether experimental Q3 task-level heavy
// knowledge routing is enabled under strict precedence:
//  1. Global force-disable env (CANVLOOM_MOTION_DISABLE_TASK_ROUTING=1) -> false
//  2. Explicit request disable (disableParam=true) -> false
//  3. Explicit opt-in (enableParam=true OR CANVLOOM_MOTION_ENABLE_TASK_ROUTING=1) -> true
//  4. Default (unspecified) -> false (Static Compatibility mode with F01 contract fix)
func ResolveTaskRoutingEnabled(enableParam, disableParam bool) bool {
	if IsDisableTaskRoutingEnvEnabled() {
		return false
	}
	if disableParam {
		return false
	}
	if enableParam || IsEnableTaskRoutingEnvEnabled() {
		return true
	}
	return false
}

// StageRetrievalTrace records the exact selected, actually injected, and
// deterministically estimated budget footprint for a single orchestration stage
// (never claiming estimated tokens are provider-billed tokens, and never
// leaking secrets or raw private knowledge bodies).
type StageRetrievalTrace struct {
	Stage                     string                       `json:"stage"` // planning | implementing | repair
	LLMInvoked                bool                         `json:"llmInvoked"`
	RecipeInjected            bool                         `json:"recipeInjected"`
	SelectedSkills            []string                     `json:"selectedSkills"`
	InjectedSkills            []string                     `json:"injectedSkills"`
	SelectedKnowledge         []string                     `json:"selectedKnowledge"`
	InjectedKnowledge         []string                     `json:"injectedKnowledge"`
	SelectedCases             []string                     `json:"selectedCases,omitempty"`
	InjectedCases             []string                     `json:"injectedCases,omitempty"`
	SelectedPrimitives        []string                     `json:"selectedPrimitives,omitempty"`
	InjectedPrimitives        []string                     `json:"injectedPrimitives,omitempty"`
	ExternalKnowledgeVersions []string                     `json:"externalKnowledgeVersions,omitempty"`
	SkillDecisions            []skills.SkillDecision       `json:"skillDecisions,omitempty"`
	ResourceDecisions         []resources.ResourceDecision `json:"resourceDecisions,omitempty"`
	BudgetCapTokens           int                          `json:"budgetCapTokens"`
	EstimatedSkillTokens      int                          `json:"estimatedSkillTokens"`
	EstimatedResTokens        int                          `json:"estimatedResourceTokens"`
	EstimatedTotalTokens      int                          `json:"estimatedTotalTokens"`
	BudgetOverflow            bool                         `json:"budgetOverflow,omitempty"`
	BudgetWarning             string                       `json:"budgetWarning,omitempty"`
	DeduplicatedCount         int                          `json:"deduplicatedCount,omitempty"`
	Gaps                      []string                     `json:"gaps,omitempty"`
}

// RetrievalTrace records end-to-end Q3 task routing, Q5 visual references & primitives,
// stage injection accounting, and static output references. Explicitly separates
// retrieved vs attached/injected vs static code mention vs runtime execution vs actualQualityBenefit.
type RetrievalTrace struct {
	SchemaVersion            string                    `json:"schemaVersion"`
	TaskRoutingEnabled       bool                      `json:"taskRoutingEnabled"`
	VisualReferencesEnabled  bool                      `json:"visualReferencesEnabled,omitempty"`
	Q5PrimitivesEnabled      bool                      `json:"q5PrimitivesEnabled,omitempty"`
	VisualReferenceMode      string                    `json:"visualReferenceMode,omitempty"` // disabled | vision_images | text_structured_fallback | no_admitted_reference_fallback
	SelectedVisualReferences []string                  `json:"selectedVisualReferences,omitempty"`
	RejectedVisualReferences map[string]string         `json:"rejectedVisualReferences,omitempty"`
	AttachedVisualReferences []AttachedVisualReference `json:"attachedVisualReferences,omitempty"`
	InjectedQ5Primitives     []string                  `json:"injectedQ5Primitives,omitempty"`
	WorkType                 string                    `json:"workType"`
	SecondaryWorkTypes       []string                  `json:"secondaryWorkTypes,omitempty"`
	StylePreset              string                    `json:"stylePreset,omitempty"`
	NegatedConcepts          []string                  `json:"negatedConcepts,omitempty"`
	RecipeMatched            bool                      `json:"recipeMatched"`
	RequestedRecipeID        string                    `json:"requestedRecipeId,omitempty"`
	RecipeID                 string                    `json:"recipeId,omitempty"`
	RecipeVersion            string                    `json:"recipeVersion,omitempty"`
	RecipeSource             string                    `json:"recipeSource,omitempty"` // explicit_template | auto_routed | fallback_invalid_explicit | none
	RecipeFallbackReason     string                    `json:"recipeFallbackReason,omitempty"`
	RecipeDegradedReason     string                    `json:"recipeDegradedReason,omitempty"`
	Gaps                     []string                  `json:"gaps,omitempty"`
	Stages                   []StageRetrievalTrace     `json:"stages"`
	ReferencedInOutput       []string                  `json:"referencedInOutput,omitempty"`
	ReferencedPrimitivesCode []string                  `json:"referencedPrimitivesInCode,omitempty"`
	ReferenceSemantics       string                    `json:"referenceSemantics"` // "static_code_or_spec_mention_only"
	ActualQualityBenefit     string                    `json:"actualQualityBenefit"`
}

// StageBudgetTokens returns the shared context budget (deterministic token estimate)
// for Skills + Recipe + Knowledge + Cases + Primitives in a given stage and mode.
func StageBudgetTokens(mode, stage string) int {
	m := normalizeMode(mode)
	switch strings.ToLower(strings.TrimSpace(stage)) {
	case "planning":
		if m == "pro" {
			return 2800
		}
		return 2300
	case "repair":
		return 1400
	default: // implementing
		if m == "fast" {
			return 1600
		}
		if m == "pro" {
			return 2600
		}
		return 2200
	}
}

// ExtractSkillDedupContext collects tags/topics and rule lines from selected skills
// so resources.SelectForTaskStage can perform cross-category deduplication.
func ExtractSkillDedupContext(selected []skills.Skill) (topics []string, ruleLines []string) {
	for _, sk := range selected {
		topics = appendUnique(topics, sk.Tags...)
		for _, line := range strings.Split(sk.Body, "\n") {
			trimmed := strings.TrimSpace(line)
			if len(trimmed) >= 24 && !strings.HasPrefix(trimmed, "#") {
				ruleLines = append(ruleLines, trimmed)
			}
		}
	}
	return topics, ruleLines
}

// BuildStageTrace constructs a sanitized StageRetrievalTrace strictly separating
// selected items from actually serialized/injected items. When llmInvoked is false
// (e.g. stage blocked by budget or canceled before sending a request), Injected*
// slices and RecipeInjected are strictly empty/false.
func BuildStageTrace(stage string, skRes skills.SkillSelectionResult, resSel resources.StageSelectionResult, llmInvoked bool) StageRetrievalTrace {
	selKB := make([]string, 0, len(resSel.Knowledge))
	for _, k := range resSel.Knowledge {
		selKB = append(selKB, k.ID)
	}
	selCases := make([]string, 0, len(resSel.Cases))
	for _, c := range resSel.Cases {
		selCases = append(selCases, c.ID)
	}
	selPrims := make([]string, 0, len(resSel.Primitives))
	for _, p := range resSel.Primitives {
		selPrims = append(selPrims, p.ID)
	}

	gaps := appendUnique(nil, skRes.Gaps...)
	gaps = appendUnique(gaps, resSel.Gaps...)

	st := StageRetrievalTrace{
		Stage:                stage,
		LLMInvoked:           llmInvoked,
		SelectedSkills:       append([]string(nil), skRes.SelectedIDs...),
		SelectedKnowledge:    selKB,
		SelectedCases:        selCases,
		SelectedPrimitives:   selPrims,
		SkillDecisions:       skRes.Decisions,
		ResourceDecisions:    resSel.Decisions,
		BudgetCapTokens:      resSel.BudgetCapTokens,
		EstimatedSkillTokens: skRes.BudgetUsed,
		EstimatedResTokens:   resSel.ResourcesTokens,
		EstimatedTotalTokens: resSel.TotalStageTokens,
		BudgetOverflow:       skRes.BudgetOverflow || resSel.BudgetOverflow,
		BudgetWarning:        resSel.BudgetWarning,
		DeduplicatedCount:    resSel.DeduplicatedCount,
		Gaps:                 gaps,
	}
	if llmInvoked {
		st.RecipeInjected = resSel.RecipeInjected
		st.InjectedSkills = append([]string(nil), skRes.SelectedIDs...)
		st.InjectedKnowledge = append([]string(nil), resSel.InjectedKnowledgeIDs...)
		st.InjectedCases = append([]string(nil), resSel.InjectedCaseIDs...)
		st.InjectedPrimitives = append([]string(nil), resSel.InjectedPrimitiveIDs...)
		st.ExternalKnowledgeVersions = append([]string(nil), resSel.ExternalKnowledgeVersions...)
	}
	return st
}

// ExtractReferencedResources scans generated HTML and MotionSpec for verifiable
// static mentions of runtime contracts and selected CanvloomPrimitives.
// Static mention is NOT proof of runtime execution or visual quality improvement.
func ExtractReferencedResources(html string, sp *spec.MotionSpec, primitiveIDs []string) []string {
	refs := make([]string, 0, 8)
	if strings.Contains(html, "CanvloomMotion.registerTimeline") {
		refs = appendUnique(refs, "runtime:registerTimeline")
	}
	if strings.Contains(html, "CanvloomMotion.createRng") {
		refs = appendUnique(refs, "runtime:createRng")
	}
	for _, pid := range primitiveIDs {
		if pid != "" && strings.Contains(html, pid) {
			refs = appendUnique(refs, "primitive:"+pid)
		}
	}
	if sp != nil {
		for _, sc := range sp.Scenes {
			for _, pid := range sc.Primitives {
				if pid != "" {
					refs = appendUnique(refs, "spec-primitive:"+pid)
				}
			}
		}
	}
	return refs
}
