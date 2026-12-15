package agent

import (
	"os"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/resources"
	"github.com/apizeno/Canvloom/internal/motion/skills"
	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// IsDisableTaskRoutingEnvEnabled checks the Q3 ablation toggle env var.
func IsDisableTaskRoutingEnvEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("CANVLOOM_MOTION_DISABLE_TASK_ROUTING")))
	return v == "1" || v == "true" || v == "yes"
}

// StageRetrievalTrace records the exact selected, injected, and budgeted
// resources for a single orchestration stage (without leaking secrets or raw private text).
type StageRetrievalTrace struct {
	Stage                string                       `json:"stage"` // planning | implementing | repair
	SelectedSkills       []string                     `json:"selectedSkills"`
	InjectedSkills       []string                     `json:"injectedSkills"`
	SelectedKnowledge    []string                     `json:"selectedKnowledge"`
	InjectedKnowledge    []string                     `json:"injectedKnowledge"`
	SelectedCases        []string                     `json:"selectedCases,omitempty"`
	InjectedCases        []string                     `json:"injectedCases,omitempty"`
	SelectedPrimitives   []string                     `json:"selectedPrimitives,omitempty"`
	InjectedPrimitives   []string                     `json:"injectedPrimitives,omitempty"`
	SkillDecisions       []skills.SkillDecision       `json:"skillDecisions,omitempty"`
	ResourceDecisions    []resources.ResourceDecision `json:"resourceDecisions,omitempty"`
	BudgetCapTokens      int                          `json:"budgetCapTokens"`
	EstimatedSkillTokens int                          `json:"estimatedSkillTokens"`
	EstimatedResTokens   int                          `json:"estimatedResourceTokens"`
	EstimatedTotalTokens int                          `json:"estimatedTotalTokens"`
	BudgetOverflow       bool                         `json:"budgetOverflow,omitempty"`
	BudgetWarning        string                       `json:"budgetWarning,omitempty"`
	DeduplicatedCount    int                          `json:"deduplicatedCount,omitempty"`
	Gaps                 []string                     `json:"gaps,omitempty"`
}

// RetrievalTrace records end-to-end Q3 task routing, recipe selection, stage
// injection accounting, and verifiable output references. Explicitly separates
// selected vs injected vs referencedInOutput vs actualQualityBenefit.
type RetrievalTrace struct {
	SchemaVersion        string                `json:"schemaVersion"`
	TaskRoutingEnabled   bool                  `json:"taskRoutingEnabled"`
	WorkType             string                `json:"workType"`
	SecondaryWorkTypes   []string              `json:"secondaryWorkTypes,omitempty"`
	StylePreset          string                `json:"stylePreset,omitempty"`
	NegatedConcepts      []string              `json:"negatedConcepts,omitempty"`
	RecipeMatched        bool                  `json:"recipeMatched"`
	RecipeID             string                `json:"recipeId,omitempty"`
	RecipeVersion        string                `json:"recipeVersion,omitempty"`
	RecipeFallbackReason string                `json:"recipeFallbackReason,omitempty"`
	Gaps                 []string              `json:"gaps,omitempty"`
	Stages               []StageRetrievalTrace `json:"stages"`
	ReferencedInOutput   []string              `json:"referencedInOutput,omitempty"`
	ActualQualityBenefit string                `json:"actualQualityBenefit"` // always "not_evaluated_offline" until verified by live blind review
}

// StageBudgetTokens returns the shared context budget (estimated tokens) for
// Skills + Recipe + Knowledge + Cases + Primitives in a given stage and mode.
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

// BuildStageTrace constructs a sanitized StageRetrievalTrace from skill and resource results.
func BuildStageTrace(stage string, skRes skills.SkillSelectionResult, resSel resources.StageSelectionResult, injected bool) StageRetrievalTrace {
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
	if injected {
		st.InjectedSkills = append([]string(nil), skRes.SelectedIDs...)
		st.InjectedKnowledge = append([]string(nil), selKB...)
		st.InjectedCases = append([]string(nil), selCases...)
		st.InjectedPrimitives = append([]string(nil), selPrims...)
	}
	return st
}

// ExtractReferencedResources scans generated HTML and MotionSpec for verifiable
// usage of runtime contracts and selected CanvloomPrimitives (never guesses).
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
