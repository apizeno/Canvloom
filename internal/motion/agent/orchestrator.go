package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/resources"
	motionruntime "github.com/apizeno/Canvloom/internal/motion/runtime"
	"github.com/apizeno/Canvloom/internal/motion/skills"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol"
)

// TextInvoker abstracts the multi-protocol LLM call so the orchestrator stays provider-agnostic and testable.
type TextInvoker func(ctx context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error)

// GenerateInput captures a user's motion creation request.
type GenerateInput struct {
	Prompt                         string
	StylePreset                    string
	AspectRatio                    string
	DurationSec                    int
	LogoURL                        string
	Language                       string
	Mode                           string // fast | standard | pro
	EntryMode                      string // free | template | pro (Q8-16)
	RecipeID                       string // optional explicit trusted Motion Recipe ID (Q8-P0-04)
	ModelID                        string
	ProtocolType                   string
	Budget                         *BudgetRequest
	Capabilities                   *ModelCapabilities
	DisableDynamicBudget           bool
	DisableQualityLoop             bool
	EnableTaskRouting              bool
	DisableTaskRouting             bool
	EnableCreativeDesign           bool
	DisableCreativeDesign          bool
	EnableVisualReferences         bool
	DisableVisualReferences        bool
	EnableQ5Primitives             bool
	DisableQ5Primitives            bool
	ReferenceIDs                   []string
	Q6Flags                        Q6RequestedFlags
	StrictMotionSpecV2             bool
	NarrativeOverride              *NarrativeOverride
	Q7Flags                        Q7RequestedFlags
	Q7EffectiveFlags               *Q7EffectiveFlags
	AuthorizedAssets               []spec.MotionAssetManifestEntry
	SharedTracker                  *BudgetTracker
	JobDeadline                    time.Time
	Q7Report                       *Q7MultimodalReport
	EnableVisualQualityDiagnostics bool
	AssetGovernanceByID            map[string]critic.AssetGovernanceSnapshot
	NativeStyleframeImages         []protocol.ImageInput
	NativeStyleframeArtifact       *StyleframeArtifact
	NativeStyleframeArtDirection   *FrozenArtDirection
	ProductionAssetImages          []protocol.ImageInput
	ProductionAssetAttachments     []PreparedProductionAssetAttachment
}

// StageTrace records latency and status of each orchestration stage for observability.
type StageTrace struct {
	Stage      string   `json:"stage"`
	DurationMs int64    `json:"durationMs"`
	SkillRefs  []string `json:"skillRefs,omitempty"`
	Status     string   `json:"status"`
}

// StageExecutionReport records per-attempt budget, usage, truncation, and outcome (Q1-11).
type StageExecutionReport struct {
	Stage                string `json:"stage"`
	Attempt              int    `json:"attempt"`
	Status               string `json:"status"`
	PlannedOutputTokens  int    `json:"plannedOutputTokens"`
	InputTokens          *int   `json:"inputTokens,omitempty"`
	OutputTokens         *int   `json:"outputTokens,omitempty"`
	BillableOutputTokens *int   `json:"billableOutputTokens,omitempty"`
	TotalTokens          *int   `json:"totalTokens,omitempty"`
	ReasoningTokens      *int   `json:"reasoningTokens,omitempty"`
	DurationMs           int64  `json:"durationMs"`
	FinishReason         string `json:"finishReason,omitempty"`
	Truncated            bool   `json:"truncated"`
	Note                 string `json:"note,omitempty"`
}

// Run status constants distinguish clean success, degraded deliverables, and hard failures.
const (
	RunStatusSucceeded = "succeeded"
	RunStatusDegraded  = "degraded"
	RunStatusFailed    = "failed"
)

// RunReport provides a sanitized, structured summary of Q1 task analysis, resolved
// capabilities, dynamic budget allocation, per-stage execution, and degradation state (Q1-11).
type RunReport struct {
	SchemaVersion             string                                `json:"schemaVersion"`
	Status                    string                                `json:"status"` // succeeded | degraded | failed
	DynamicBudgetEnabled      bool                                  `json:"dynamicBudgetEnabled"`
	TaskAnalysis              TaskAnalysis                          `json:"taskAnalysis"`
	Capabilities              ModelCapabilities                     `json:"capabilities"`
	BudgetPlan                BudgetPlan                            `json:"budgetPlan"`
	ModePolicy                *ModePolicy                           `json:"modePolicy,omitempty"`
	PlanningStatus            string                                `json:"planningStatus"` // planning_succeeded | planning_repaired | planning_degraded | planning_failed | skipped_fast
	StageReports              []StageExecutionReport                `json:"stageReports"`
	TotalCalls                int                                   `json:"totalCalls"`
	TextCalls                 int                                   `json:"textCalls,omitempty"`
	ImageCalls                int                                   `json:"imageCalls,omitempty"`
	ImageCallsCap             int                                   `json:"imageCallsCap,omitempty"`
	ImageUnknownUsageCalls    int                                   `json:"imageUnknownUsageCalls,omitempty"`
	ImageLedger               []ImageCallLedgerEntry                `json:"imageLedger,omitempty"`
	UnknownUsageCalls         int                                   `json:"unknownUsageCalls"`
	UnknownPricingCalls       int                                   `json:"unknownPricingCalls,omitempty"`
	TotalInputTokens          *int                                  `json:"totalInputTokens,omitempty"`
	TotalOutputTokens         *int                                  `json:"totalOutputTokens,omitempty"`
	TotalBillableOutputTokens *int                                  `json:"totalBillableOutputTokens,omitempty"`
	TotalTokens               *int                                  `json:"totalTokens,omitempty"`
	TotalReasoningTokens      *int                                  `json:"totalReasoningTokens,omitempty"`
	EstimatedCostUSD          *float64                              `json:"estimatedCostUsd,omitempty"`
	CostEnforcementStatus     string                                `json:"costEnforcementStatus"`
	CostLimitExceeded         bool                                  `json:"costLimitExceeded"`
	CostOvershootUSD          *float64                              `json:"costOvershootUsd,omitempty"`
	TokenCapEnforcementStatus string                                `json:"tokenCapEnforcementStatus"`
	ProviderReturnedModel     string                                `json:"providerReturnedModel,omitempty"`
	Truncated                 bool                                  `json:"truncated"`
	TechnicalPassed           bool                                  `json:"technicalPassed"`
	BudgetExhausted           bool                                  `json:"budgetExhausted"`
	DegradedReasons           []string                              `json:"degradedReasons,omitempty"`
	RetrievalTrace            *RetrievalTrace                       `json:"retrievalTrace,omitempty"`
	QualityLoop               *QualityLoopReport                    `json:"qualityLoop,omitempty"`
	CreativeDesignEnabled     bool                                  `json:"creativeDesignEnabled,omitempty"`
	Exploration               *CreativeExplorationRecord            `json:"exploration,omitempty"`
	CreativeBrief             *CreativeBrief                        `json:"creativeBrief,omitempty"`
	FrozenArtDirection        *FrozenArtDirection                   `json:"frozenArtDirection,omitempty"`
	Styleframes               []StyleframeArtifact                  `json:"styleframes,omitempty"`
	DesignRevisions           []DesignRevisionEvent                 `json:"designRevisions,omitempty"`
	ConsistencyReport         *StyleframeConsistencyReport          `json:"consistencyReport,omitempty"`
	PromptFootprints          []PromptFootprint                     `json:"promptFootprints,omitempty"`
	DesignEvidenceAssetID     string                                `json:"designEvidenceAssetId,omitempty"`
	Q6Flags                   *Q6EffectiveFlags                     `json:"q6Flags,omitempty"`
	ObjectBindingReport       *critic.ObjectBindingReport           `json:"objectBindingReport,omitempty"`
	Q7Flags                   *Q7EffectiveFlags                     `json:"q7Flags,omitempty"`
	Q7Report                  *Q7MultimodalReport                   `json:"q7Report,omitempty"`
	AssetManifest             []spec.MotionAssetManifestEntry       `json:"assetManifest,omitempty"`
	AssetManifestAudit        *critic.AssetManifestAuditReport      `json:"assetManifestAudit,omitempty"`
	TemplateID                string                                `json:"templateId,omitempty"`
	TemplateVersion           string                                `json:"templateVersion,omitempty"`
	VisualQualityDiagnostics  *critic.VisualQualityDiagnosticReport `json:"visualQualityDiagnostics,omitempty"`
}

// GenerateOutput is the structured result returned by the Motion Agent Orchestrator.
type GenerateOutput struct {
	Status                string                           `json:"status"` // succeeded | degraded | failed
	HTML                  string                           `json:"html"`
	Spec                  *spec.MotionSpec                 `json:"spec,omitempty"`
	SkillRefs             []string                         `json:"skillRefs"`
	StyleProfileID        string                           `json:"styleProfileId,omitempty"`
	RecipeID              string                           `json:"recipeId,omitempty"`
	KnowledgeRefs         []string                         `json:"knowledgeRefs,omitempty"`
	CaseRefs              []string                         `json:"caseRefs,omitempty"`
	PrimitiveRefs         []string                         `json:"primitiveRefs,omitempty"`
	RetrievalTrace        *RetrievalTrace                  `json:"retrievalTrace,omitempty"`
	Stages                []StageTrace                     `json:"stages"`
	Mode                  string                           `json:"mode"`
	DurationSec           int                              `json:"durationSec"`
	AspectRatio           string                           `json:"aspectRatio"`
	PlanningStatus        string                           `json:"planningStatus,omitempty"`
	TaskAnalysis          *TaskAnalysis                    `json:"taskAnalysis,omitempty"`
	BudgetPlan            *BudgetPlan                      `json:"budgetPlan,omitempty"`
	ModePolicy            *ModePolicy                      `json:"modePolicy,omitempty"`
	RunReport             *RunReport                       `json:"runReport,omitempty"`
	Q6Flags               *Q6EffectiveFlags                `json:"q6Flags,omitempty"`
	ObjectBindingReport   *critic.ObjectBindingReport      `json:"objectBindingReport,omitempty"`
	Q7Flags               *Q7EffectiveFlags                `json:"q7Flags,omitempty"`
	Q7Report              *Q7MultimodalReport              `json:"q7Report,omitempty"`
	AssetManifest         []spec.MotionAssetManifestEntry  `json:"assetManifest,omitempty"`
	AssetManifestAudit    *critic.AssetManifestAuditReport `json:"assetManifestAudit,omitempty"`
	ProviderReturnedModel string                           `json:"providerReturnedModel,omitempty"`
	PromptTokens          int                              `json:"-"`
	CompTokens            int                              `json:"-"`
	TotalTokens           int                              `json:"-"`
	ReasoningTokens       int                              `json:"-"`
	FinishReason          string                           `json:"finishReason,omitempty"`
	Tracker               *BudgetTracker                   `json:"-"`
	Deadline              time.Time                        `json:"-"`
}

// Orchestrator coordinates multi-stage Motion planning (MotionSpec), skill routing, M4 resource retrieval,
// Q1 dynamic budget planning, and deterministic compilation.
type Orchestrator struct {
	skills    *skills.Registry
	resources *resources.Registry
	planner   BudgetPlanner
}

func NewOrchestrator(skillReg *skills.Registry) *Orchestrator {
	if skillReg == nil {
		skillReg = skills.NewBuiltinRegistry()
	}
	return &Orchestrator{
		skills:    skillReg,
		resources: resources.DefaultRegistry(),
		planner:   BudgetPlanner{},
	}
}

func (o *Orchestrator) Skills() *skills.Registry {
	return o.skills
}

func (o *Orchestrator) Resources() *resources.Registry {
	return o.resources
}

// Generate runs the requested execution tier (`fast` = 1 pass, `standard`/`pro` = Planning MotionSpec -> Implementing HTML)
// with Q1 task complexity analysis, dynamic BudgetPlanner, planning validation retries, and truncation detection.
func (o *Orchestrator) Generate(ctx context.Context, in GenerateInput, invoke TextInvoker) (*GenerateOutput, error) {
	mode := normalizeMode(in.Mode)
	lang := "zh"
	if strings.EqualFold(strings.TrimSpace(in.Language), "en") {
		lang = "en"
	}
	ratio := strings.TrimSpace(in.AspectRatio)
	if ratio == "" {
		ratio = "16:9"
	}
	dur := in.DurationSec
	if dur < 3 {
		dur = 8
	}
	if dur > 360 {
		dur = 360
	}

	// Q1-01: Lightweight deterministic task complexity analysis (zero extra LLM calls).
	analysis := AnalyzeTask(GenerateInput{
		Prompt:      in.Prompt,
		StylePreset: in.StylePreset,
		AspectRatio: ratio,
		DurationSec: dur,
		LogoURL:     in.LogoURL,
		Language:    lang,
		Mode:        mode,
		ModelID:     in.ModelID,
	})

	// Q1-02: Resolve model/provider capabilities conservatively with optional explicit override.
	caps := ResolveModelCapabilities(in.ModelID, in.ProtocolType, in.Capabilities)

	// Resolve Q6 flags BEFORE BudgetPlanner so Q6-aware budgets activate ONLY when Q6 is enabled.
	q6Flags := ResolveQ6Flags(in.Q6Flags, 0)

	// Defensive Q8-P0-05 fast-mode enforcement: never allow heavy Q7 stages (styleframe/multimodal/3D)
	// to leak into fast-mode prompts or execution even if caller passed raw Q7 flags directly.
	if mode == "fast" && in.Q7EffectiveFlags != nil {
		q7Fast := *in.Q7EffectiveFlags
		q7Fast.NativeStyleframe = false
		q7Fast.MultimodalAssets = false
		q7Fast.ThreeHybrid = false
		if q7Fast.Available != nil {
			availCopy := make(map[string]bool, len(q7Fast.Available))
			for k, v := range q7Fast.Available {
				availCopy[k] = v
			}
			availCopy["nativeStyleframe"] = false
			availCopy["multimodalAssets"] = false
			availCopy["threeHybrid"] = false
			q7Fast.Available = availCopy
		}
		in.Q7EffectiveFlags = &q7Fast
	}

	// Q1-04 / Q1-05 / Q1-07 / Q6: Resolve dynamic BudgetPlan intersected with provider capabilities & job caps.
	legacyMode := in.DisableDynamicBudget || isLegacyBudgetEnvEnabled()
	disableQL := in.DisableQualityLoop || IsQualityLoopDisabledEnv()
	budgetReq := BudgetRequest{
		Mode:                     mode,
		Complexity:               analysis.Complexity,
		DurationSeconds:          dur,
		SceneCount:               analysis.EstimatedScenes,
		DisableDynamicBudget:     legacyMode,
		DisableQualityLoop:       disableQL,
		NarrativeDirectorEnabled: q6Flags.NarrativeDirector,
		MotionSpecV2Enabled:      q6Flags.MotionSpecV2,
		StrictMotionSpecV2:       in.StrictMotionSpecV2,
	}
	if in.Budget != nil {
		budgetReq.MaxTotalTokens = in.Budget.MaxTotalTokens
		budgetReq.MaxCalls = in.Budget.MaxCalls
		budgetReq.MaxWallTimeSeconds = in.Budget.MaxWallTimeSeconds
		budgetReq.MaxCostUSD = in.Budget.MaxCostUSD
		budgetReq.InputPricePerMillionUSD = in.Budget.InputPricePerMillionUSD
		budgetReq.OutputPricePerMillionUSD = in.Budget.OutputPricePerMillionUSD
		budgetReq.AllowedModalities = in.Budget.AllowedModalities
		if in.Budget.DisableDynamicBudget {
			budgetReq.DisableDynamicBudget = true
		}
		if in.Budget.DisableQualityLoop {
			budgetReq.DisableQualityLoop = true
		}
	}
	var plan BudgetPlan
	var tracker *BudgetTracker
	if in.SharedTracker != nil {
		tracker = in.SharedTracker
		plan = tracker.Plan()
	} else {
		plan = o.planner.Resolve(budgetReq, caps)
		tracker = NewBudgetTracker(plan)
	}

	// Q1-05 / Q7 P1-10: Wire job-level MaxWallTimeSeconds directly into the invocation Context deadline
	// so even an in-flight streaming LLM call is canceled promptly on wall-time expiration.
	// When an upstream multimodal stage already computed an absolute JobDeadline, inherit it strictly
	// instead of granting a fresh full wall-time budget to the text stage.
	jobCtx := ctx
	var cancelJob context.CancelFunc
	var deadline time.Time
	if !in.JobDeadline.IsZero() {
		deadline = in.JobDeadline
		jobCtx, cancelJob = context.WithDeadline(ctx, deadline)
		defer cancelJob()
	} else if plan.MaxWallTimeSeconds > 0 {
		deadline = time.Now().Add(time.Duration(plan.MaxWallTimeSeconds) * time.Second)
		jobCtx, cancelJob = context.WithDeadline(ctx, deadline)
		defer cancelJob()
	}

	taskRoutingEnabled := ResolveTaskRoutingEnabled(in.EnableTaskRouting, in.DisableTaskRouting)
	disableTaskRouting := !taskRoutingEnabled
	visualRefsEnabled := ResolveVisualReferencesEnabled(in.EnableVisualReferences, in.DisableVisualReferences)
	q5PrimitivesEnabled := ResolveQ5PrimitivesEnabled(in.EnableQ5Primitives, in.DisableQ5Primitives)
	narrativeProfile := BuildNarrativeProfile(in, analysis)

	// Q5 deterministic visual reference selection (zero extra LLM calls, strict 6-gate admission)
	planVisRef := SelectVisualReferences(
		o.resources,
		visualRefsEnabled,
		caps.SupportsVision,
		"planning",
		analysis.WorkType,
		in.Prompt,
		in.ReferenceIDs,
		MaxQ5VisualRefImages,
	)
	implVisRef := SelectVisualReferences(
		o.resources,
		visualRefsEnabled,
		caps.SupportsVision,
		"implementing",
		analysis.WorkType,
		in.Prompt,
		in.ReferenceIDs,
		1, // Implementing stage receives at most 1 primary reference image
	)
	q5PrimBlock, q5PrimIDs, q5PrimTokens := BuildQ5PrimitivesPromptBlock(
		o.resources,
		q5PrimitivesEnabled,
		analysis.WorkType,
		in.Prompt,
	)

	var recipeRoute resources.RecipeRouteResult
	requestedRecipeID := strings.TrimSpace(in.RecipeID)
	recipeSource := "none"
	recipeDegradedReason := ""
	explicitRecipeGuidance := ""
	if requestedRecipeID != "" {
		if rec, ok := o.resources.GetRecipe(requestedRecipeID); ok {
			recCopy := rec
			recipeRoute = resources.RecipeRouteResult{
				Matched:    true,
				Recipe:     &recCopy,
				WorkType:   analysis.WorkType,
				Confidence: 1.0,
				Reasons:    []string{fmt.Sprintf("explicit user template selection: %s", rec.ID)},
			}
			recipeSource = "explicit_template"
			explicitRecipeGuidance = resources.FormatRecipeGuidance(rec)
		} else {
			recipeSource = "fallback_invalid_explicit"
			recipeDegradedReason = fmt.Sprintf("requested recipeId %q not found in trusted recipe registry", requestedRecipeID)
			if disableTaskRouting {
				recipeRoute = resources.RecipeRouteResult{
					Matched:        false,
					FallbackReason: "invalid_explicit_recipe_fallback_static",
					WorkType:       analysis.WorkType,
					Reasons:        []string{recipeDegradedReason},
				}
			} else {
				recipeRoute = o.resources.RouteRecipe(analysis.WorkType, analysis.SecondaryWorkTypes, analysis.AvailableTools)
			}
		}
	} else if disableTaskRouting {
		recipeRoute = resources.RecipeRouteResult{
			Matched:        false,
			FallbackReason: "disabled_by_ablation_switch",
			WorkType:       analysis.WorkType,
			Reasons:        []string{"DisableTaskRouting=true; Q2 static routing compatibility baseline"},
		}
	} else {
		recipeRoute = o.resources.RouteRecipe(analysis.WorkType, analysis.SecondaryWorkTypes, analysis.AvailableTools)
		if recipeRoute.Matched {
			recipeSource = "auto_routed"
		}
	}

	var recipeID, recipeVersion string
	var recipeSkills []string
	if recipeRoute.Matched && recipeRoute.Recipe != nil {
		recipeID = recipeRoute.Recipe.ID
		recipeVersion = recipeRoute.Recipe.Version
		recipeSkills = recipeRoute.Recipe.RecommendedSkills
	}

	retrievalTrace := &RetrievalTrace{
		SchemaVersion:            "1.1",
		TaskRoutingEnabled:       !disableTaskRouting,
		VisualReferencesEnabled:  visualRefsEnabled,
		Q5PrimitivesEnabled:      q5PrimitivesEnabled,
		VisualReferenceMode:      planVisRef.Mode,
		SelectedVisualReferences: planVisRef.SelectedIDs,
		RejectedVisualReferences: planVisRef.RejectedIDs,
		InjectedQ5Primitives:     q5PrimIDs,
		WorkType:                 analysis.WorkType,
		SecondaryWorkTypes:       analysis.SecondaryWorkTypes,
		StylePreset:              strings.TrimSpace(in.StylePreset),
		NegatedConcepts:          analysis.NegatedConcepts,
		RecipeMatched:            recipeRoute.Matched,
		RequestedRecipeID:        requestedRecipeID,
		RecipeID:                 recipeID,
		RecipeVersion:            recipeVersion,
		RecipeSource:             recipeSource,
		RecipeFallbackReason:     recipeRoute.FallbackReason,
		RecipeDegradedReason:     recipeDegradedReason,
		Gaps:                     appendUnique(append([]string(nil), analysis.CapabilityGaps...), recipeRoute.Gaps...),
		Stages:                   make([]StageRetrievalTrace, 0, 3),
		ReferenceSemantics:       "static_code_or_spec_mention_only",
		ActualQualityBenefit:     "not_evaluated_offline",
	}

	profile := o.resources.ResolveProfile(in.StylePreset)
	profileID := ""
	if profile != nil {
		profileID = profile.ID
	}

	modePolicy := ResolveModePolicy(ModePolicyInput{
		Mode:                  mode,
		EntryMode:             in.EntryMode,
		Complexity:            analysis.Complexity,
		BudgetPlan:            plan,
		Capabilities:          caps,
		DisableQualityLoop:    disableQL,
		CreativeDesignEnabled: ResolveCreativeDesignEnabled(in.EnableCreativeDesign, in.DisableCreativeDesign),
		Q6Flags:               q6Flags,
		Q7Flags:               in.Q7EffectiveFlags,
		AuthorizedAssetCount:  len(in.AuthorizedAssets),
	})

	out := &GenerateOutput{
		Mode:           mode,
		DurationSec:    dur,
		AspectRatio:    ratio,
		SkillRefs:      make([]string, 0),
		StyleProfileID: profileID,
		RecipeID:       recipeID,
		KnowledgeRefs:  make([]string, 0),
		CaseRefs:       make([]string, 0),
		PrimitiveRefs:  make([]string, 0),
		RetrievalTrace: retrievalTrace,
		Stages:         make([]StageTrace, 0, 4),
		TaskAnalysis:   &analysis,
		BudgetPlan:     &plan,
		ModePolicy:     &modePolicy,
		Q6Flags:        &q6Flags,
		Tracker:        tracker,
		Deadline:       deadline,
	}

	report := &RunReport{
		SchemaVersion:         "1.0",
		DynamicBudgetEnabled:  plan.DynamicEnabled,
		TaskAnalysis:          analysis,
		ModePolicy:            &modePolicy,
		Capabilities:          caps,
		BudgetPlan:            plan,
		CostEnforcementStatus: plan.CostEnforcementStatus,
		StageReports:          make([]StageExecutionReport, 0, 4),
		DegradedReasons:       make([]string, 0),
		RetrievalTrace:        retrievalTrace,
		Q6Flags:               &q6Flags,
		Q7Flags:               in.Q7EffectiveFlags,
		Q7Report:              in.Q7Report,
	}
	if plan.CapabilityConstrained || len(plan.ConstraintNotes) > 0 {
		report.DegradedReasons = appendUnique(report.DegradedReasons, plan.ConstraintNotes...)
	}

	var motionSpec *spec.MotionSpec
	acceptedPlanHadStyleframe := false
	acceptedPlanHadProdAssets := false

	// Stage 1: Planning (standard & pro tiers produce a validated MotionSpec storyboard with bounded retries)
	if mode == "fast" {
		report.PlanningStatus = "skipped_fast"
		out.PlanningStatus = "skipped_fast"
	} else {
		planStageBudget := StageBudgetTokens(mode, "planning")
		planSkRes := o.skills.SelectForTask(skills.TaskContext{
			Stage:               "planning",
			Intent:              in.Prompt,
			WorkType:            analysis.WorkType,
			SecondaryWorkTypes:  analysis.SecondaryWorkTypes,
			RecipeID:            recipeID,
			RecipeSkills:        recipeSkills,
			Style:               in.StylePreset,
			Language:            lang,
			NegatedConcepts:     analysis.NegatedConcepts,
			AvailableTools:      analysis.AvailableTools,
			ContextBudgetTokens: planStageBudget,
			DisableTaskRouting:  disableTaskRouting,
		})
		planSkillTopics, planSkillLines := ExtractSkillDedupContext(planSkRes.Selected)
		planResSel := o.resources.SelectForTaskStage(resources.TaskRetrievalRequest{
			Stage:                  "planning",
			Prompt:                 in.Prompt,
			StylePreset:            in.StylePreset,
			AspectRatio:            ratio,
			WorkType:               analysis.WorkType,
			SecondaryWorkTypes:     analysis.SecondaryWorkTypes,
			Language:               lang,
			AvailableTools:         analysis.AvailableTools,
			StageBudgetTokens:      planStageBudget,
			SkillsUsedTokens:       planSkRes.BudgetUsed,
			InjectedSkillTopics:    planSkillTopics,
			InjectedSkillRuleLines: planSkillLines,
			DisableTaskRouting:     disableTaskRouting,
		})
		planSkillCtx := planSkRes.RenderedText
		planIDs := planSkRes.SelectedIDs
		out.SkillRefs = appendUnique(out.SkillRefs, planIDs...)
		for _, k := range planResSel.Knowledge {
			out.KnowledgeRefs = appendUnique(out.KnowledgeRefs, k.ID)
		}
		for _, c := range planResSel.Cases {
			out.CaseRefs = appendUnique(out.CaseRefs, c.ID)
		}
		planTraceIdx := len(retrievalTrace.Stages)
		retrievalTrace.Stages = append(retrievalTrace.Stages, BuildStageTrace("planning", planSkRes, planResSel, false))
		retrievalTrace.Gaps = appendUnique(retrievalTrace.Gaps, planSkRes.Gaps...)
		retrievalTrace.Gaps = appendUnique(retrievalTrace.Gaps, planResSel.Gaps...)

		planResCtx := planResSel.RenderedText
		if planVisRef.PromptText != "" {
			if planResCtx != "" {
				planResCtx += "\n\n"
			}
			planResCtx += planVisRef.PromptText
		}
		planSys := buildPlanningSystemPrompt(lang, dur, ratio, in.StylePreset, in.LogoURL, planSkillCtx, planResCtx, analysis)
		if q6PlanBlock := BuildNarrativePlanningBlock(narrativeProfile, q6Flags.NarrativeDirector, q6Flags.MotionSpecV2, lang); q6PlanBlock != "" {
			planSys += q6PlanBlock
		}
		basePlanUser := fmt.Sprintf("Creative Brief: %s", strings.TrimSpace(in.Prompt))
		if planAssetBlock := BuildPlanningAuthorizedAssetManifestBlock(in.AuthorizedAssets); planAssetBlock != "" {
			basePlanUser += "\n\n" + planAssetBlock
		}

		maxPlanAttempts := plan.Planning.MaxAttempts
		if maxPlanAttempts < 1 {
			maxPlanAttempts = 1
		}
		var lastPlanErr string
		var lastPlanRaw string
		currentPlanOut := plan.Planning.MaxOutputTokens
		var currentPlanReason *protocol.ReasoningConfig
		if plan.Planning.Reasoning != nil {
			rc := *plan.Planning.Reasoning
			currentPlanReason = &rc
		}

		for attempt := 1; attempt <= maxPlanAttempts; attempt++ {
			if jobCtx.Err() != nil {
				report.PlanningStatus = "planning_failed"
				out.PlanningStatus = "planning_failed"
				report.DegradedReasons = appendUnique(report.DegradedReasons, fmt.Sprintf("planning canceled: %v", jobCtx.Err()))
				finalizeRunReport(report, tracker, false, false, true)
				out.Status = report.Status
				out.RunReport = report
				return out, fmt.Errorf("motion planning canceled: %w", jobCtx.Err())
			}

			resv, budErr := tracker.Reserve("planning", currentPlanOut)
			if budErr != nil {
				report.DegradedReasons = appendUnique(report.DegradedReasons, budErr.Error())
				if attempt == 1 {
					report.PlanningStatus = "planning_failed"
					out.PlanningStatus = "planning_failed"
					finalizeRunReport(report, tracker, false, false, true)
					out.Status = report.Status
					out.RunReport = report
					return out, fmt.Errorf("motion planning stage blocked by budget: %w", budErr)
				}
				break
			}

			planUser := basePlanUser
			if attempt > 1 && lastPlanErr != "" {
				specVerLabel := "MotionSpec v1.0"
				if q6Flags.MotionSpecV2 {
					specVerLabel = "MotionSpec v2.0"
				}
				planUser = fmt.Sprintf(
					"%s\n\nPLANNING RETRY (attempt %d/%d):\nYour previous MotionSpec JSON failed validation or was truncated (%s).\nReturn ONLY a complete, valid %s JSON object that fixes every issue above. Ensure every scene has a unique id, valid [start, end] covering the full %ds duration, non-empty visual description, supported engine (gsap-svg|gsap-html|gsap-canvas), and valid primitive names.",
					basePlanUser, attempt, maxPlanAttempts, lastPlanErr, specVerLabel, dur,
				)
				if lastPlanRaw != "" && len(lastPlanRaw) <= 600 {
					planUser += fmt.Sprintf("\nPrevious snippet:\n%s", lastPlanRaw)
				}
			}

			// M4.5-A Vision-Aware Planning: attach verified reference_only native styleframe directly
			// to the existing Planning call (zero extra model calls, zero standalone VLM calls),
			// keeping semantic roles distinct from historical visual references and authorized production assets.
			planImages := append([]protocol.ImageInput(nil), planVisRef.ProtocolImages...)
			planImageBytes := planVisRef.TotalImageBytes
			var planAttMap []VisualAttachmentPromptEntry
			for idx := range planVisRef.ProtocolImages {
				refLabel := fmt.Sprintf("visual-ref-%d", idx+1)
				if idx < len(planVisRef.AttachedImages) {
					refLabel = planVisRef.AttachedImages[idx].ReferenceID
				}
				planAttMap = append(planAttMap, VisualAttachmentPromptEntry{
					OrderIndex:   idx + 1,
					UsageClass:   "visual_reference",
					AssetID:      refLabel,
					SemanticRole: "historical_reference",
					Note:         "historical reference library example ONLY — DO NOT embed",
				})
			}
			q7PlanStyleframePrepared := false
			q7PlanStyleframeBytes := 0
			sfPromptAssetID := ""
			if in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
				sfPromptAssetID = strings.TrimSpace(in.Q7Report.StyleframeEvidence.AssetID)
			}
			if len(in.NativeStyleframeImages) > 0 {
				if caps.SupportsVision {
					for _, sfImg := range in.NativeStyleframeImages {
						planImages = append(planImages, sfImg)
						q7PlanStyleframeBytes += len(sfImg.Base64) * 3 / 4
						planAttMap = append(planAttMap, VisualAttachmentPromptEntry{
							OrderIndex:   len(planImages),
							UsageClass:   "reference_only",
							AssetID:      sfPromptAssetID,
							SemanticRole: "styleframe_reference",
							Note:         "art-direction reference ONLY — NEVER embed as <img> or data-cv-asset-id",
						})
					}
					planImageBytes += q7PlanStyleframeBytes
					q7PlanStyleframePrepared = true
					roleClarification := "\n\nNATIVE VISUAL STYLEFRAME FOR PLANNING (reference_only — DO NOT embed as <img> or data-cv-asset-id):\n" +
						"- Semantic role separation: The attached native styleframe is the authoritative visual direction reference for THIS piece (distinct from any historical reference library examples or authorized production assets).\n" +
						"- Derive and output an optional, concise `styleframeContract` object inside MotionSpec JSON with:\n" +
						"  * `palette`: 2..6 objects `[{\"hex\":\"#RRGGBB\",\"role\":\"background|primary_surface|hero_accent|ink_text\"}]` directly observed from the styleframe,\n" +
						"  * `composition`: <=200 chars describing focal framing & balance,\n" +
						"  * `negativeSpace`: <=160 chars describing breathing room & safe text zone,\n" +
						"  * `primaryMotifs`: 1..5 concise visual motifs observed in the styleframe,\n" +
						"  * `typographyHierarchy`: <=180 chars describing display/subtitle/label hierarchy,\n" +
						"  * `sceneMappings`: array mapping each `sceneId` (and optional `objectIds`) to `motifRef` and `motionIntent`.\n" +
						"- Priority rule: `styleframeContract` MUST harmonize with user hard constraints, server-authoritative AssetManifest, and StrictCSP; NEVER override them or embed the reference_only styleframe image."
					planUser += roleClarification
					if in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
						in.Q7Report.StyleframeEvidence.PlanningAttachmentPrepared = true
						in.Q7Report.StyleframeEvidence.PlanningAttachedProtocol = in.ProtocolType
						in.Q7Report.StyleframeEvidence.PlanningAttachedBytes = q7PlanStyleframeBytes
					}
				} else if in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
					in.Q7Report.StyleframeEvidence.PlanningAttachmentPrepared = false
					in.Q7Report.StyleframeEvidence.AttachedToPlanningModel = false
					if in.Q7Report.StyleframeEvidence.DegradedReason == "" {
						in.Q7Report.StyleframeEvidence.DegradedReason = "text model does not support vision input; native styleframe not attached to planning or implementing"
					}
				}
			}

			// M4.5-B / P1-27 Vision-Aware Production Asset Planning: attach bounded, server-verified production_asset
			// previews to the EXISTING Planning call (0 extra model calls), strictly separated from reference_only styleframes.
			q7PlanProdAssetsPrepared := false
			q7PlanProdAssetsBytes := 0
			var q7PlanProdProv []ProductionAssetAttachmentProvenance
			q7BEnabledPlan := in.Q7EffectiveFlags != nil && in.Q7EffectiveFlags.MultimodalAssets
			prodAttsPlan := in.ProductionAssetAttachments
			if len(prodAttsPlan) == 0 && len(in.ProductionAssetImages) > 0 {
				for idx, pImg := range in.ProductionAssetImages {
					prodAttsPlan = append(prodAttsPlan, PreparedProductionAssetAttachment{
						Image:     pImg,
						AssetID:   fmt.Sprintf("untracked-prod-%d", idx+1),
						MimeType:  pImg.MimeType,
						SizeBytes: len(pImg.Base64) * 3 / 4,
					})
				}
			}
			if q7BEnabledPlan && len(prodAttsPlan) > 0 {
				if caps.SupportsVision {
					for _, pa := range prodAttsPlan {
						planImages = append(planImages, pa.Image)
						orderIdx := len(planImages)
						sz := pa.SizeBytes
						if sz <= 0 {
							sz = len(pa.Image.Base64) * 3 / 4
						}
						q7PlanProdAssetsBytes += sz
						q7PlanProdProv = append(q7PlanProdProv, ProductionAssetAttachmentProvenance{
							AssetID:        pa.AssetID,
							SemanticRole:   pa.SemanticRole,
							OriginalSHA256: pa.OriginalSHA256,
							DerivedSHA256:  pa.DerivedSHA256,
							MimeType:       pa.MimeType,
							Width:          pa.Width,
							Height:         pa.Height,
							SizeBytes:      sz,
							Stage:          "planning",
							OrderIndex:     orderIdx,
							Attached:       false,
						})
						planAttMap = append(planAttMap, VisualAttachmentPromptEntry{
							OrderIndex:   orderIdx,
							UsageClass:   "production_asset",
							AssetID:      pa.AssetID,
							SemanticRole: pa.SemanticRole,
							Note:         "authorized production asset — bind via data-cv-asset-id",
						})
					}
					planImageBytes += q7PlanProdAssetsBytes
					q7PlanProdAssetsPrepared = true
					planUser += "\n\nAUTHORIZED PRODUCTION ASSETS ATTACHED FOR PLANNING (usageClass=production_asset — DISTINCT from reference_only styleframe):\n" +
						"- Inspect the attached production_asset image(s) directly so your MotionSpec scenes, framing, and procedural companion layers harmonize with the actual visual content.\n" +
						"- Output an optional concise `assetChoreography` object inside MotionSpec JSON with:\n" +
						"  * `items`: array of `{\"assetId\":\"...\",\"objectId\":\"...\",\"semanticRole\":\"hero_subject|background|material_texture|decorative_layer|detail_asset\",\"sceneIds\":[\"s01\"],\"motionRole\":\"...\",\"proceduralCompanionIds\":[\"obj-...\"],\"internalPixelsEditable\":false}`,\n" +
						"  * `cameraSynergyNote`: <=200 chars describing how camera motion and layer motion collaborate,\n" +
						"  * `proceduralBalance`: <=200 chars describing crisp procedural typography/HUD/diagram layers paired with the raster asset.\n" +
						"- STRICT HONESTY RULES: NEVER register the same single raster `assetId` as multiple separate objects pretending sub-regions of one composite bitmap are separable editable layers. Always keep `internalPixelsEditable: false`. Do NOT degenerate into a static image slideshow; pair with real procedural motion and Q5 primitives."
					if in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
						in.Q7Report.ProductionAssetEvidence.PlanningAssetsAttachedCount = len(prodAttsPlan)
						in.Q7Report.ProductionAssetEvidence.PlanningAssetsAttachedBytes = q7PlanProdAssetsBytes
					}
				} else if in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
					in.Q7Report.ProductionAssetEvidence.PlanningAssetsAttachedCount = 0
					in.Q7Report.ProductionAssetEvidence.AttachedToPlanningModel = false
					if len(planAttMap) > 0 && (q7PlanStyleframePrepared || q7PlanProdAssetsPrepared) {
						planUser += FormatVisualAttachmentMapForPrompt("planning", planAttMap)
					}

					if attempt == 1 {
						for _, pa := range prodAttsPlan {
							in.Q7Report.ProductionAssetEvidence.AttachmentProvenance = append(in.Q7Report.ProductionAssetEvidence.AttachmentProvenance, ProductionAssetAttachmentProvenance{
								AssetID:        pa.AssetID,
								SemanticRole:   pa.SemanticRole,
								OriginalSHA256: pa.OriginalSHA256,
								DerivedSHA256:  pa.DerivedSHA256,
								MimeType:       pa.MimeType,
								Width:          pa.Width,
								Height:         pa.Height,
								SizeBytes:      pa.SizeBytes,
								Stage:          "planning",
								OrderIndex:     0,
								Attached:       false,
								SkipReason:     "text_model_no_vision",
							})
						}
					}
				}
			}

			if len(planAttMap) > 0 && (q7PlanStyleframePrepared || q7PlanProdAssetsPrepared) {
				planUser += FormatVisualAttachmentMapForPrompt("planning", planAttMap)
			}
			if explicitRecipeGuidance != "" {
				planUser += "\n\n" + explicitRecipeGuidance
			}
			q7ThreeEnabledPlan := in.Q7EffectiveFlags != nil && in.Q7EffectiveFlags.ThreeHybrid
			if q7ThreeEnabledPlan {
				planUser += BuildThreeHybridPlanningContract()
				planUser += BuildAuthorizedGLBAssetsContract(in.AuthorizedAssets)
			}

			if attempt == 1 {
				retrievalTrace.Stages[planTraceIdx] = BuildStageTrace("planning", planSkRes, planResSel, true)
				if len(planVisRef.AttachedImages) > 0 {
					retrievalTrace.AttachedVisualReferences = append(retrievalTrace.AttachedVisualReferences, planVisRef.AttachedImages...)
				}
				report.PromptFootprints = append(report.PromptFootprints, PromptFootprint{
					Stage:                    "planning",
					SystemChars:              len(planSys),
					UserChars:                len(planUser),
					EstimatedResourceTokens:  planSkRes.BudgetUsed + planResSel.ResourcesTokens + planVisRef.EstimatedTextTokens,
					EstimatedTotalInputToken: resources.EstimateTokens(planSys) + resources.EstimateTokens(planUser),
					VisualRefImagesAttached:  len(planImages),
					ImageAttachmentBytes:     planImageBytes,
					AttachedVisualReferences: planVisRef.AttachedImages,
				})
			}
			planStart := time.Now()
			planRes, err := invoke(jobCtx, protocol.ChatRequest{
				Model:     in.ModelID,
				MaxTokens: intPtr(resv.GrantedOutputTokens),
				Reasoning: currentPlanReason,
				Messages: []protocol.ChatMessage{
					{Role: "system", Content: planSys},
					{Role: "user", Content: planUser, Images: planImages},
				},
			})
			elapsed := time.Since(planStart).Milliseconds()

			if err != nil {
				if q7PlanStyleframePrepared && in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
					in.Q7Report.StyleframeEvidence.SentToPlanningModel = false
					in.Q7Report.StyleframeEvidence.PlanningProviderResponded = false
					in.Q7Report.StyleframeEvidence.AttachedToPlanningModel = false
				}
				if q7PlanProdAssetsPrepared && in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
					in.Q7Report.ProductionAssetEvidence.SentToPlanningModel = false
					in.Q7Report.ProductionAssetEvidence.PlanningProviderResponded = false
					in.Q7Report.ProductionAssetEvidence.AttachedToPlanningModel = false
					for idx := range q7PlanProdProv {
						q7PlanProdProv[idx].Attached = false
						q7PlanProdProv[idx].SkipReason = "upstream_call_failed"
						in.Q7Report.ProductionAssetEvidence.AttachmentProvenance = append(in.Q7Report.ProductionAssetEvidence.AttachmentProvenance, q7PlanProdProv[idx])
					}
				}
				tracker.Reconcile(resv, nil, nil)
				out.Stages = append(out.Stages, StageTrace{
					Stage: "planning", DurationMs: elapsed,
					SkillRefs: planIDs, Status: "failed",
				})
				report.StageReports = append(report.StageReports, StageExecutionReport{
					Stage: "planning", Attempt: attempt, Status: "failed",
					PlannedOutputTokens: resv.GrantedOutputTokens,
					DurationMs:          elapsed, Note: "upstream call error",
				})
				if attempt == maxPlanAttempts || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					report.PlanningStatus = "planning_failed"
					out.PlanningStatus = "planning_failed"
					report.DegradedReasons = appendUnique(report.DegradedReasons, "planning stage failed")
					finalizeRunReport(report, tracker, false, false, true)
					out.Status = report.Status
					out.RunReport = report
					return out, fmt.Errorf("motion planning stage failed: %w", err)
				}
				lastPlanErr = err.Error()
				continue
			}

			if q7PlanStyleframePrepared && in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
				in.Q7Report.StyleframeEvidence.SentToPlanningModel = true
				in.Q7Report.StyleframeEvidence.PlanningProviderResponded = true
				in.Q7Report.StyleframeEvidence.AttachedToPlanningModel = true
			}
			if q7PlanProdAssetsPrepared && in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
				in.Q7Report.ProductionAssetEvidence.SentToPlanningModel = true
				in.Q7Report.ProductionAssetEvidence.PlanningProviderResponded = true
				in.Q7Report.ProductionAssetEvidence.AttachedToPlanningModel = true
				for idx := range q7PlanProdProv {
					q7PlanProdProv[idx].Attached = true
					in.Q7Report.ProductionAssetEvidence.AttachmentProvenance = append(in.Q7Report.ProductionAssetEvidence.AttachmentProvenance, q7PlanProdProv[idx])
				}
			}
			tracker.Reconcile(resv, planRes.Usage, nil)
			accumulateUsage(out, planRes.Usage)
			recordReturnedModel(out, report, planRes.Model)

			truncated := protocol.IsTruncatedFinishReason(planRes.FinishReason)
			stageRep := makeStageReport("planning", attempt, resv.GrantedOutputTokens, planRes.Usage, elapsed, planRes.FinishReason, truncated)

			if truncated {
				zeroVisible := strings.TrimSpace(planRes.Text) == "" || (planRes.Usage != nil && planRes.Usage.CompletionTokens == 0)
				if zeroVisible {
					stageRep.Status = "truncated_zero_visible_output"
					lastPlanErr = fmt.Sprintf("zero visible output truncated (finish_reason=%s; output budget consumed by reasoning/thinking)", planRes.FinishReason)
				} else {
					stageRep.Status = "truncated_planning_json"
					lastPlanErr = fmt.Sprintf("planning JSON truncated (finish_reason=%s)", planRes.FinishReason)
				}
				lastPlanRaw = truncateSnippet(planRes.Text, 400)
				stageRep.Note = lastPlanErr
				report.StageReports = append(report.StageReports, stageRep)

				// P1 Truncation-Aware Stop Guard: NEVER repeat an identical MAX_TOKENS request without
				// increasing output budget or tightening reasoning control!
				nextOut := currentPlanOut
				var nextReason *protocol.ReasoningConfig
				if currentPlanReason != nil {
					rc := *currentPlanReason
					nextReason = &rc
				}
				changedStrategy := false
				modelCap := caps.MaxOutputTokens
				if modelCap <= 0 {
					modelCap = 16384
				}
				if nextOut < modelCap {
					raised := minInt(modelCap, nextOut+4096)
					if plan.TotalTokenCap > 0 {
						snapNow := tracker.Snapshot()
						rem := plan.TotalTokenCap - snapNow.UsedTotalTokens
						if raised > rem {
							raised = rem
						}
					}
					if raised > nextOut {
						nextOut = raised
						changedStrategy = true
					}
				}
				if !changedStrategy && nextReason != nil {
					if nextReason.Mode == "level" && strings.EqualFold(nextReason.Level, "HIGH") {
						nextReason.Level = "MEDIUM"
						changedStrategy = true
					} else if nextReason.Mode == "level" && strings.EqualFold(nextReason.Level, "MEDIUM") {
						nextReason.Level = "LOW"
						changedStrategy = true
					} else if nextReason.Mode == "budget" && nextReason.Budget > 2048 {
						nextReason.Budget = maxInt(1024, nextReason.Budget/2)
						changedStrategy = true
					}
				}
				if attempt < maxPlanAttempts && changedStrategy {
					currentPlanOut = nextOut
					currentPlanReason = nextReason
					out.Stages = append(out.Stages, StageTrace{
						Stage: "planning", DurationMs: elapsed,
						SkillRefs: planIDs, Status: "retry",
					})
					continue
				}
				out.Stages = append(out.Stages, StageTrace{
					Stage: "planning", DurationMs: elapsed,
					SkillRefs: planIDs, Status: "truncated_stopped",
				})
				report.DegradedReasons = appendUnique(report.DegradedReasons, "planning stopped after MAX_TOKENS: no remaining budget or reasoning headroom to retry safely")
				break
			}

			parsed, parseErr := spec.ParseSpecJSON(planRes.Text, dur, ratio)
			if parseErr != nil {
				lastPlanErr = parseErr.Error()
				lastPlanRaw = truncateSnippet(planRes.Text, 400)
				stageRep.Status = "invalid_spec"
				stageRep.Note = lastPlanErr
				report.StageReports = append(report.StageReports, stageRep)
				out.Stages = append(out.Stages, StageTrace{
					Stage: "planning", DurationMs: elapsed,
					SkillRefs: planIDs, Status: "retry",
				})
				continue
			}
			for _, lr := range parsed.LifecycleRepairs {
				report.DegradedReasons = appendUnique(report.DegradedReasons, "lifecycle_clamped: "+lr.Message)
			}

			// P0: Validate RAW model-produced MotionSpec V2 contract BEFORE any server-side
			// ApplyNarrativeProfileToSpec / NormalizeV2 mutation so v1 or empty-object pseudo-v2
			// can NEVER masquerade as native V2 success!
			nativeV2OK := true
			var nativeV2Err error
			if q6Flags.MotionSpecV2 {
				if v2Err := validateNativeModelV2Spec(planRes.Text, parsed); v2Err != nil {
					nativeV2OK = false
					nativeV2Err = v2Err
					if in.StrictMotionSpecV2 {
						lastPlanErr = v2Err.Error()
						lastPlanRaw = truncateSnippet(planRes.Text, 400)
						stageRep.Status = "invalid_v2_spec"
						stageRep.Note = lastPlanErr
						report.StageReports = append(report.StageReports, stageRep)
						out.Stages = append(out.Stages, StageTrace{
							Stage: "planning", DurationMs: elapsed,
							SkillRefs: planIDs, Status: "retry",
						})
						continue
					}
				}
			}

			parsed.SkillRefs = planIDs
			applyV2Flag := q6Flags.MotionSpecV2 && nativeV2OK
			if q6Flags.NarrativeDirector || applyV2Flag {
				ApplyNarrativeProfileToSpec(parsed, narrativeProfile, q6Flags.NarrativeDirector, applyV2Flag)
			}
			if q6Flags.MotionSpecV2 && !nativeV2OK && nativeV2Err != nil {
				// Normal user graceful degradation: preserve spec, do NOT upgrade schemaVersion to 2.0,
				// and honestly mark MotionSpecV2 inactive in this run.
				q6Flags.MotionSpecV2 = false
				if q6Flags.ActiveInRun != nil {
					q6Flags.ActiveInRun["motionSpecV2"] = false
					q6Flags.ActiveInRun["localPatchEdit"] = false
				}
				q6Flags.LocalPatchEdit = false
				q6Flags.DegradedReasons = appendUnique(q6Flags.DegradedReasons, "native MotionSpecV2 validation failed ("+nativeV2Err.Error()+"); degraded to non-V2 path")
				report.DegradedReasons = appendUnique(report.DegradedReasons, "native MotionSpecV2 validation failed: "+nativeV2Err.Error())
			}
			if recipeRoute.Matched && recipeRoute.Recipe != nil {
				parsed.PrimitiveRefs = appendUnique(parsed.PrimitiveRefs, recipeRoute.Recipe.RecommendedPrimitives...)
			}
			for _, c := range planResSel.Cases {
				parsed.PrimitiveRefs = appendUnique(parsed.PrimitiveRefs, c.RecommendedPrimitives...)
			}
			motionSpec = parsed
			out.Spec = parsed
			acceptedPlanHadStyleframe = q7PlanStyleframePrepared
			acceptedPlanHadProdAssets = q7PlanProdAssetsPrepared

			if attempt == 1 {
				report.PlanningStatus = "planning_succeeded"
				stageRep.Status = "planning_succeeded"
			} else {
				report.PlanningStatus = "planning_repaired"
				stageRep.Status = "planning_repaired"
				stageRep.Note = fmt.Sprintf("repaired on attempt %d after: %s", attempt, lastPlanErr)
			}
			out.PlanningStatus = report.PlanningStatus
			report.StageReports = append(report.StageReports, stageRep)
			out.Stages = append(out.Stages, StageTrace{
				Stage: "planning", DurationMs: elapsed,
				SkillRefs: planIDs, Status: "succeeded",
			})
			break
		}

		if motionSpec == nil || (q6Flags.MotionSpecV2 && !motionSpec.IsV2()) {
			reason := "planning exhausted retries without a valid MotionSpec"
			if lastPlanErr != "" {
				reason = fmt.Sprintf("planning degraded after %d attempt(s): %s", maxPlanAttempts, lastPlanErr)
			} else if motionSpec != nil && q6Flags.MotionSpecV2 && !motionSpec.IsV2() {
				reason = "planning returned non-v2 MotionSpec while MotionSpecV2 was requested"
			}
			// P0-16 Strict No-Retry Gate: any Planning failure stops immediately before Implementing.
			if motionSpec == nil && in.Budget != nil && in.Budget.DisableRetries {
				report.PlanningStatus = "planning_failed"
				out.PlanningStatus = "planning_failed"
				report.DegradedReasons = appendUnique(report.DegradedReasons, reason)
				finalizeRunReport(report, tracker, false, false, true)
				out.Status = report.Status
				out.RunReport = report
				return out, fmt.Errorf("motion planning failed with disableRetries=true; stopped before implementing: %s", reason)
			}
			// P1 Strict V2 eval gate: do NOT waste Implementing calls generating unbound HTML when V2 planning failed.
			if in.StrictMotionSpecV2 && q6Flags.MotionSpecV2 {
				q6Flags.MotionSpecV2 = false
				if q6Flags.ActiveInRun != nil {
					q6Flags.ActiveInRun["motionSpecV2"] = false
					q6Flags.ActiveInRun["localPatchEdit"] = false
				}
				q6Flags.LocalPatchEdit = false
				report.PlanningStatus = "planning_v2_failed"
				out.PlanningStatus = "planning_v2_failed"
				report.DegradedReasons = appendUnique(report.DegradedReasons, reason)
				finalizeRunReport(report, tracker, true, false, true)
				out.Status = report.Status
				out.RunReport = report
				return out, fmt.Errorf("motion v2 planning failed; strict mode stopped before implementing: %s", reason)
			}
			// Normal user graceful degradation preserved, but honestly mark MotionSpecV2 inactive so it never counts as V2 pass.
			if q6Flags.MotionSpecV2 {
				q6Flags.MotionSpecV2 = false
				if q6Flags.ActiveInRun != nil {
					q6Flags.ActiveInRun["motionSpecV2"] = false
					q6Flags.ActiveInRun["localPatchEdit"] = false
				}
				q6Flags.LocalPatchEdit = false
				q6Flags.DegradedReasons = appendUnique(q6Flags.DegradedReasons, "MotionSpecV2 planning degraded; fallback run is not a valid V2 piece")
			}
			if motionSpec == nil {
				report.PlanningStatus = "planning_degraded"
				out.PlanningStatus = "planning_degraded"
				report.DegradedReasons = append(report.DegradedReasons, reason)
				out.Stages = append(out.Stages, StageTrace{
					Stage: "planning", DurationMs: 0,
					SkillRefs: planIDs, Status: "fallback",
				})
			}
		}
	}

	// P0-17 & P0-18: Strict 5-condition activation gate for VisualStyleContract.
	// Accept ONLY when:
	//  (1) Q7-A effective flag enabled,
	//  (2) text model supports vision,
	//  (3) verified server-governed reference_only styleframe exists for this run,
	//  (4) the accepted Planning attempt actually attached that styleframe, and
	//  (5) ValidateVisualStyleContract passes.
	// Otherwise, strip motionSpec.StyleframeContract = nil BEFORE buildImplementingUserPrompt
	// so neither Implementing HTTP bodies nor returned MotionSpec ever retain unauthorized/invalid contracts.
	var activeVisualContract *spec.VisualStyleContract
	activeArtDirection := in.NativeStyleframeArtDirection
	q7AEnabled := in.Q7EffectiveFlags != nil && in.Q7EffectiveFlags.NativeStyleframe
	hasVerifiedServerStyleframe := len(in.NativeStyleframeImages) > 0 &&
		in.Q7Report != nil &&
		in.Q7Report.StyleframeEvidence != nil &&
		in.Q7Report.StyleframeEvidence.GatePassed &&
		strings.TrimSpace(in.Q7Report.StyleframeEvidence.AssetID) != "" &&
		strings.TrimSpace(in.Q7Report.StyleframeEvidence.AssetSHA256) != "" &&
		in.Q7Report.StyleframeEvidence.UsageClass == "reference_only"
	if motionSpec != nil && motionSpec.StyleframeContract != nil {
		if !q7AEnabled || !caps.SupportsVision || !hasVerifiedServerStyleframe || !acceptedPlanHadStyleframe {
			// P0-17: Discard unauthorized or model-fabricated styleframeContract completely.
			motionSpec.StyleframeContract = nil
			if in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
				in.Q7Report.StyleframeEvidence.StyleframeContractValid = false
				in.Q7Report.StyleframeEvidence.StyleframeContractInjectedIntoImplementing = false
				in.Q7Report.StyleframeEvidence.StyleframeContractErrors = []string{"styleframeContract discarded: activation gate not satisfied (requires Q7-A enabled, vision model, verified server reference_only styleframe, and attached Planning attempt)"}
			}
		} else {
			// P0-17: Never trust model-authored assetId/sha256; unconditionally overwrite with server-authoritative values.
			sfAssetID := strings.TrimSpace(in.Q7Report.StyleframeEvidence.AssetID)
			sfSHA := strings.TrimSpace(in.Q7Report.StyleframeEvidence.AssetSHA256)
			motionSpec.StyleframeContract.SourceStyleframeAssetID = sfAssetID
			motionSpec.StyleframeContract.SourceStyleframeSHA256 = sfSHA
			contractErrs := spec.ValidateVisualStyleContract(motionSpec)
			if len(contractErrs) == 0 {
				activeVisualContract = motionSpec.StyleframeContract
				activeArtDirection = MergeVisualStyleContractIntoArtDirection(activeArtDirection, activeVisualContract, sfAssetID, sfSHA, "rev-000")
				motionSpec.ArtDirectionHash = activeArtDirection.Hash
				in.Q7Report.StyleframeEvidence.StyleframeContractValid = true
				in.Q7Report.StyleframeEvidence.FrozenInArtDirection = true
				in.Q7Report.StyleframeEvidence.ArtDirectionHash = activeArtDirection.Hash
			} else {
				// P0-18: Completely remove invalid styleframeContract before Implementing prompt serialization
				// and before returning out.Spec; keep errors ONLY in diagnostic evidence.
				motionSpec.StyleframeContract = nil
				in.Q7Report.StyleframeEvidence.StyleframeContractValid = false
				in.Q7Report.StyleframeEvidence.StyleframeContractInjectedIntoImplementing = false
				in.Q7Report.StyleframeEvidence.StyleframeContractErrors = contractErrs
				report.DegradedReasons = appendUnique(report.DegradedReasons, "styleframeContract validation failed; stripped invalid contract and fell back to base art direction")
			}
		}
	} else if q7AEnabled && caps.SupportsVision && hasVerifiedServerStyleframe && acceptedPlanHadStyleframe {
		in.Q7Report.StyleframeEvidence.StyleframeContractValid = false
		in.Q7Report.StyleframeEvidence.StyleframeContractErrors = []string{"planner omitted optional styleframeContract"}
	}

	// M4.5-B: Strict 5-condition activation gate for AssetChoreographyContract (mirrors M4.5-A P0-17/P0-18).
	// Accept ONLY when Q7-B is enabled, vision supported, verified server production_asset exists,
	// accepted Planning attempt attached production assets, and ValidateAssetChoreography passes.
	// Otherwise strip motionSpec.AssetChoreography = nil BEFORE buildImplementingUserPrompt and out.Spec.
	var activeAssetChoreography *spec.AssetChoreographyContract
	q7BEnabled := in.Q7EffectiveFlags != nil && in.Q7EffectiveFlags.MultimodalAssets
	hasVerifiedServerProdAsset := false
	for _, a := range in.AuthorizedAssets {
		if a.AuthorizedForProduction && a.UsageClass == "production_asset" && strings.TrimSpace(a.AssetID) != "" {
			hasVerifiedServerProdAsset = true
			break
		}
	}
	if motionSpec != nil && motionSpec.AssetChoreography != nil {
		if !q7BEnabled || !caps.SupportsVision || !hasVerifiedServerProdAsset || !acceptedPlanHadProdAssets {
			motionSpec.AssetChoreography = nil
			if in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
				in.Q7Report.ProductionAssetEvidence.ChoreographyContractValid = false
				in.Q7Report.ProductionAssetEvidence.ChoreographyContractInjectedIntoImplementing = false
				in.Q7Report.ProductionAssetEvidence.ChoreographyContractErrors = []string{"assetChoreography discarded: activation gate not satisfied"}
			}
		} else {
			chErrs, multiObjRejected := spec.ValidateAssetChoreography(motionSpec, in.AuthorizedAssets)
			if len(chErrs) == 0 {
				activeAssetChoreography = motionSpec.AssetChoreography
				if in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
					in.Q7Report.ProductionAssetEvidence.ChoreographyContractValid = true
				}
			} else {
				motionSpec.AssetChoreography = nil
				if in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
					in.Q7Report.ProductionAssetEvidence.ChoreographyContractValid = false
					in.Q7Report.ProductionAssetEvidence.ChoreographyContractInjectedIntoImplementing = false
					in.Q7Report.ProductionAssetEvidence.ChoreographyContractErrors = chErrs
					in.Q7Report.ProductionAssetEvidence.SingleRasterMultiObjectRejected = multiObjRejected
				}
				report.DegradedReasons = appendUnique(report.DegradedReasons, "assetChoreography validation failed; stripped invalid contract")
			}
		}
	}

	// Stage 2: Implementing (compile MotionSpec + task-routed skills + resources into deterministic GSAP 3 HTML)
	implStageBudget := StageBudgetTokens(mode, "implementing")
	var implSkRes skills.SkillSelectionResult
	if disableTaskRouting && mode == "fast" {
		legacyAll := o.skills.ListLegacyBaseline()
		rendered, ids := skills.RenderContext(legacyAll)
		implSkRes = skills.SkillSelectionResult{
			Selected:     legacyAll,
			RenderedText: rendered,
			SelectedIDs:  ids,
			BudgetUsed:   resources.EstimateTokens(rendered),
			BudgetCap:    implStageBudget,
		}
	} else {
		implSkRes = o.skills.SelectForTask(skills.TaskContext{
			Stage:               "implementing",
			Intent:              in.Prompt,
			WorkType:            analysis.WorkType,
			SecondaryWorkTypes:  analysis.SecondaryWorkTypes,
			RecipeID:            recipeID,
			RecipeSkills:        recipeSkills,
			Style:               in.StylePreset,
			Language:            lang,
			NegatedConcepts:     analysis.NegatedConcepts,
			AvailableTools:      analysis.AvailableTools,
			ContextBudgetTokens: implStageBudget,
			DisableTaskRouting:  disableTaskRouting,
		})
	}
	implSkillTopics, implSkillLines := ExtractSkillDedupContext(implSkRes.Selected)
	implResSel := o.resources.SelectForTaskStage(resources.TaskRetrievalRequest{
		Stage:                  "implementing",
		Prompt:                 in.Prompt,
		StylePreset:            in.StylePreset,
		AspectRatio:            ratio,
		WorkType:               analysis.WorkType,
		SecondaryWorkTypes:     analysis.SecondaryWorkTypes,
		Language:               lang,
		AvailableTools:         analysis.AvailableTools,
		StageBudgetTokens:      implStageBudget,
		SkillsUsedTokens:       implSkRes.BudgetUsed,
		InjectedSkillTopics:    implSkillTopics,
		InjectedSkillRuleLines: implSkillLines,
		DisableTaskRouting:     disableTaskRouting,
		EnableQ5Primitives:     q5PrimitivesEnabled,
	})
	implSkillCtx := implSkRes.RenderedText
	implIDs := implSkRes.SelectedIDs
	out.SkillRefs = appendUnique(out.SkillRefs, implIDs...)
	for _, k := range implResSel.Knowledge {
		out.KnowledgeRefs = appendUnique(out.KnowledgeRefs, k.ID)
	}
	for _, p := range implResSel.Primitives {
		out.PrimitiveRefs = appendUnique(out.PrimitiveRefs, p.ID)
	}
	implTraceIdx := len(retrievalTrace.Stages)
	retrievalTrace.Stages = append(retrievalTrace.Stages, BuildStageTrace("implementing", implSkRes, implResSel, false))
	retrievalTrace.Gaps = appendUnique(retrievalTrace.Gaps, implSkRes.Gaps...)
	retrievalTrace.Gaps = appendUnique(retrievalTrace.Gaps, implResSel.Gaps...)

	implResCtx := implResSel.RenderedText
	if q5PrimBlock != "" {
		if implResCtx != "" {
			implResCtx += "\n\n"
		}
		implResCtx += q5PrimBlock
		out.PrimitiveRefs = appendUnique(out.PrimitiveRefs, q5PrimIDs...)
	}
	if implVisRef.PromptText != "" {
		if implResCtx != "" {
			implResCtx += "\n\n"
		}
		implResCtx += implVisRef.PromptText
	}
	implSys := buildImplementingSystemPrompt(mode, lang, dur, ratio, in.StylePreset, in.LogoURL, implSkillCtx, implResCtx, analysis, !plan.DynamicEnabled)
	if mode == "fast" && q6Flags.NarrativeDirector {
		implSys += BuildFastNarrativeGuidance(narrativeProfile, true)
	}
	if q6ImplBlock := BuildImplementingNarrativeAndBindingBlock(motionSpec, q6Flags); q6ImplBlock != "" {
		implSys += q6ImplBlock
	}
	implUser := buildImplementingUserPrompt(in.Prompt, motionSpec)
	if explicitRecipeGuidance != "" {
		implUser += "\n\n" + explicitRecipeGuidance
	}
	if assetBlock := BuildAuthorizedAssetManifestPromptBlock(in.AuthorizedAssets); assetBlock != "" {
		implUser += "\n\n" + assetBlock
	}

	if jobCtx.Err() != nil {
		report.DegradedReasons = appendUnique(report.DegradedReasons, fmt.Sprintf("implementing canceled: %v", jobCtx.Err()))
		finalizeRunReport(report, tracker, false, false, true)
		out.Status = report.Status
		out.RunReport = report
		return out, fmt.Errorf("motion implementation canceled: %w", jobCtx.Err())
	}

	implResv, budErr := tracker.Reserve("implementing", plan.Implementing.MaxOutputTokens)
	if budErr != nil {
		report.DegradedReasons = appendUnique(report.DegradedReasons, budErr.Error())
		finalizeRunReport(report, tracker, false, false, true)
		out.Status = report.Status
		out.RunReport = report
		return out, fmt.Errorf("motion implementation stage blocked by budget: %w", budErr)
	}

	retrievalTrace.Stages[implTraceIdx] = BuildStageTrace("implementing", implSkRes, implResSel, true)
	if len(implVisRef.AttachedImages) > 0 {
		retrievalTrace.AttachedVisualReferences = append(retrievalTrace.AttachedVisualReferences, implVisRef.AttachedImages...)
	}

	// Q7-A Native Styleframe multimodal attachment (strictly gated by text model vision capability).
	// P1-14: Separate AttachmentPrepared (before HTTP call) from SentToTextModel / ProviderResponded (only after call succeeds).
	implImages := append([]protocol.ImageInput(nil), implVisRef.ProtocolImages...)
	implImageBytes := implVisRef.TotalImageBytes
	var implAttMap []VisualAttachmentPromptEntry
	for idx := range implVisRef.ProtocolImages {
		refLabel := fmt.Sprintf("visual-ref-%d", idx+1)
		if idx < len(implVisRef.AttachedImages) {
			refLabel = implVisRef.AttachedImages[idx].ReferenceID
		}
		implAttMap = append(implAttMap, VisualAttachmentPromptEntry{
			OrderIndex:   idx + 1,
			UsageClass:   "visual_reference",
			AssetID:      refLabel,
			SemanticRole: "historical_reference",
			Note:         "historical reference library example ONLY — DO NOT embed",
		})
	}
	q7StyleframePrepared := false
	q7StyleframeAttached := false
	q7StyleframeBytes := 0
	sfImplAssetID := ""
	if in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
		sfImplAssetID = strings.TrimSpace(in.Q7Report.StyleframeEvidence.AssetID)
	}
	if len(in.NativeStyleframeImages) > 0 {
		if caps.SupportsVision {
			for _, sfImg := range in.NativeStyleframeImages {
				implImages = append(implImages, sfImg)
				q7StyleframeBytes += len(sfImg.Base64) * 3 / 4
				implAttMap = append(implAttMap, VisualAttachmentPromptEntry{
					OrderIndex:   len(implImages),
					UsageClass:   "reference_only",
					AssetID:      sfImplAssetID,
					SemanticRole: "styleframe_reference",
					Note:         "art-direction reference ONLY — NEVER embed as <img> or data-cv-asset-id",
				})
			}
			implImageBytes += q7StyleframeBytes
			q7StyleframePrepared = true
			implUser += "\n\nNATIVE VISUAL STYLEFRAME (reference_only): Use the attached visual styleframe strictly as art-direction reference for palette, lighting, material mood, and composition. Do NOT embed it via <img> or data-cv-asset-id. Render all typography, data labels, and diagrams procedurally in crisp HTML/SVG."
			if in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
				in.Q7Report.StyleframeEvidence.AttachmentPrepared = true
				in.Q7Report.StyleframeEvidence.AttachedImageCount = len(in.NativeStyleframeImages)
				in.Q7Report.StyleframeEvidence.AttachedProtocol = in.ProtocolType
				in.Q7Report.StyleframeEvidence.AttachedBytes = q7StyleframeBytes
			}
		} else {
			if in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
				in.Q7Report.StyleframeEvidence.AttachmentPrepared = false
				in.Q7Report.StyleframeEvidence.AttachedToTextModel = false
				in.Q7Report.StyleframeEvidence.DegradedReason = "text model does not support vision input; native styleframe not attached"
			}
			if activeArtDirection != nil {
				activeArtDirection.DegradedWithoutVisual = true
				activeArtDirection.DegradationReason = "text model does not support vision input"
			}
		}
	}
	if activeVisualContract != nil {
		implUser += spec.FormatVisualStyleContractForPrompt(activeVisualContract)
		if in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
			in.Q7Report.StyleframeEvidence.StyleframeContractInjectedIntoImplementing = true
		}
	}
	// M4.5-B / P1-27: Attach verified production_asset previews & inject validated AssetChoreographyContract into Implementing.
	q7ImplProdAssetsPrepared := false
	q7ImplProdAssetsBytes := 0
	var q7ImplProdProv []ProductionAssetAttachmentProvenance
	prodAttsImpl := in.ProductionAssetAttachments
	if len(prodAttsImpl) == 0 && len(in.ProductionAssetImages) > 0 {
		for idx, pImg := range in.ProductionAssetImages {
			prodAttsImpl = append(prodAttsImpl, PreparedProductionAssetAttachment{
				Image:     pImg,
				AssetID:   fmt.Sprintf("untracked-prod-%d", idx+1),
				MimeType:  pImg.MimeType,
				SizeBytes: len(pImg.Base64) * 3 / 4,
			})
		}
	}
	if q7BEnabled && len(prodAttsImpl) > 0 {
		if caps.SupportsVision {
			for _, pa := range prodAttsImpl {
				implImages = append(implImages, pa.Image)
				orderIdx := len(implImages)
				sz := pa.SizeBytes
				if sz <= 0 {
					sz = len(pa.Image.Base64) * 3 / 4
				}
				q7ImplProdAssetsBytes += sz
				q7ImplProdProv = append(q7ImplProdProv, ProductionAssetAttachmentProvenance{
					AssetID:        pa.AssetID,
					SemanticRole:   pa.SemanticRole,
					OriginalSHA256: pa.OriginalSHA256,
					DerivedSHA256:  pa.DerivedSHA256,
					MimeType:       pa.MimeType,
					Width:          pa.Width,
					Height:         pa.Height,
					SizeBytes:      sz,
					Stage:          "implementing",
					OrderIndex:     orderIdx,
					Attached:       false,
				})
				implAttMap = append(implAttMap, VisualAttachmentPromptEntry{
					OrderIndex:   orderIdx,
					UsageClass:   "production_asset",
					AssetID:      pa.AssetID,
					SemanticRole: pa.SemanticRole,
					Note:         "authorized production asset — bind via data-cv-asset-id",
				})
			}
			implImageBytes += q7ImplProdAssetsBytes
			q7ImplProdAssetsPrepared = true
			if in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
				in.Q7Report.ProductionAssetEvidence.ImplementingAssetsAttachedCount = len(prodAttsImpl)
				in.Q7Report.ProductionAssetEvidence.ImplementingAssetsAttachedBytes = q7ImplProdAssetsBytes
			}
		} else if in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
			in.Q7Report.ProductionAssetEvidence.ImplementingAssetsAttachedCount = 0
			in.Q7Report.ProductionAssetEvidence.AttachedToImplementingModel = false
			for _, pa := range prodAttsImpl {
				in.Q7Report.ProductionAssetEvidence.AttachmentProvenance = append(in.Q7Report.ProductionAssetEvidence.AttachmentProvenance, ProductionAssetAttachmentProvenance{
					AssetID:        pa.AssetID,
					SemanticRole:   pa.SemanticRole,
					OriginalSHA256: pa.OriginalSHA256,
					DerivedSHA256:  pa.DerivedSHA256,
					MimeType:       pa.MimeType,
					Width:          pa.Width,
					Height:         pa.Height,
					SizeBytes:      pa.SizeBytes,
					Stage:          "implementing",
					OrderIndex:     0,
					Attached:       false,
					SkipReason:     "text_model_no_vision",
				})
			}
		}
	}
	if len(implAttMap) > 0 && (q7StyleframePrepared || q7ImplProdAssetsPrepared) {
		implUser += FormatVisualAttachmentMapForPrompt("implementing", implAttMap)
	}
	if activeAssetChoreography != nil {
		implUser += spec.FormatAssetChoreographyForPrompt(activeAssetChoreography)
		if in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
			in.Q7Report.ProductionAssetEvidence.ChoreographyContractInjectedIntoImplementing = true
		}
	}
	q7ThreeEnabledImpl := in.Q7EffectiveFlags != nil && in.Q7EffectiveFlags.ThreeHybrid
	if q7ThreeEnabledImpl {
		implUser += BuildThreeHybridImplementingContract()
		implUser += BuildAuthorizedGLBAssetsContract(in.AuthorizedAssets)
	}
	if activeArtDirection != nil {
		report.FrozenArtDirection = activeArtDirection
	}
	if in.NativeStyleframeArtifact != nil {
		report.Styleframes = append(report.Styleframes, *in.NativeStyleframeArtifact)
	}

	report.PromptFootprints = append(report.PromptFootprints, PromptFootprint{
		Stage:                    "implementing",
		SystemChars:              len(implSys),
		UserChars:                len(implUser),
		EstimatedResourceTokens:  implSkRes.BudgetUsed + implResSel.ResourcesTokens + q5PrimTokens + implVisRef.EstimatedTextTokens,
		EstimatedTotalInputToken: resources.EstimateTokens(implSys) + resources.EstimateTokens(implUser),
		VisualRefImagesAttached:  len(implImages),
		ImageAttachmentBytes:     implImageBytes,
		AttachedVisualReferences: implVisRef.AttachedImages,
		InjectedQ5Primitives:     q5PrimIDs,
	})
	implStart := time.Now()
	implRes, err := invoke(jobCtx, protocol.ChatRequest{
		Model:     in.ModelID,
		MaxTokens: intPtr(implResv.GrantedOutputTokens),
		Reasoning: plan.Implementing.Reasoning,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: implSys},
			{Role: "user", Content: implUser, Images: implImages},
		},
	})
	implElapsed := time.Since(implStart).Milliseconds()
	if err != nil {
		if q7StyleframePrepared && in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
			in.Q7Report.StyleframeEvidence.SentToTextModel = false
			in.Q7Report.StyleframeEvidence.ProviderResponded = false
			in.Q7Report.StyleframeEvidence.AttachedToTextModel = false
			in.Q7Report.StyleframeEvidence.FinalCandidateSource = "failed"
		}
		if q7ImplProdAssetsPrepared && in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
			in.Q7Report.ProductionAssetEvidence.SentToImplementingModel = false
			in.Q7Report.ProductionAssetEvidence.ImplementingProviderResponded = false
			in.Q7Report.ProductionAssetEvidence.AttachedToImplementingModel = false
			for idx := range q7ImplProdProv {
				q7ImplProdProv[idx].Attached = false
				q7ImplProdProv[idx].SkipReason = "upstream_call_failed"
				in.Q7Report.ProductionAssetEvidence.AttachmentProvenance = append(in.Q7Report.ProductionAssetEvidence.AttachmentProvenance, q7ImplProdProv[idx])
			}
		}
		tracker.Reconcile(implResv, nil, nil)
		out.Stages = append(out.Stages, StageTrace{
			Stage: "implementing", DurationMs: implElapsed,
			SkillRefs: implIDs, Status: "failed",
		})
		report.StageReports = append(report.StageReports, StageExecutionReport{
			Stage: "implementing", Attempt: 1, Status: "failed",
			PlannedOutputTokens: implResv.GrantedOutputTokens,
			DurationMs:          implElapsed, Note: "upstream call error",
		})
		report.DegradedReasons = appendUnique(report.DegradedReasons, "implementing stage failed")
		finalizeRunReport(report, tracker, false, false, true)
		out.Status = report.Status
		out.RunReport = report
		return out, fmt.Errorf("motion implementation stage failed: %w", err)
	}
	if q7StyleframePrepared {
		q7StyleframeAttached = true
		if in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
			in.Q7Report.StyleframeEvidence.SentToTextModel = true
			in.Q7Report.StyleframeEvidence.ProviderResponded = true
			in.Q7Report.StyleframeEvidence.AttachedToTextModel = true
			in.Q7Report.StyleframeEvidence.FinalCandidateSource = "implementing"
		}
	}
	if q7ImplProdAssetsPrepared && in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
		in.Q7Report.ProductionAssetEvidence.SentToImplementingModel = true
		in.Q7Report.ProductionAssetEvidence.ImplementingProviderResponded = true
		in.Q7Report.ProductionAssetEvidence.AttachedToImplementingModel = true
		for idx := range q7ImplProdProv {
			q7ImplProdProv[idx].Attached = true
			in.Q7Report.ProductionAssetEvidence.AttachmentProvenance = append(in.Q7Report.ProductionAssetEvidence.AttachmentProvenance, q7ImplProdProv[idx])
		}
	}
	tracker.Reconcile(implResv, implRes.Usage, nil)
	accumulateUsage(out, implRes.Usage)
	recordReturnedModel(out, report, implRes.Model)
	out.FinishReason = implRes.FinishReason

	implTruncated := protocol.IsTruncatedFinishReason(implRes.FinishReason)
	implStageRep := makeStageReport("implementing", 1, implResv.GrantedOutputTokens, implRes.Usage, implElapsed, implRes.FinishReason, implTruncated)

	html := motionruntime.SanitizeAndWrapHTML(implRes.Text)
	if html == "" {
		implStageRep.Status = "failed"
		implStageRep.Note = "empty HTML response"
		report.StageReports = append(report.StageReports, implStageRep)
		report.DegradedReasons = appendUnique(report.DegradedReasons, "model returned empty motion HTML")
		finalizeRunReport(report, tracker, implTruncated, false, true)
		out.Status = report.Status
		out.RunReport = report
		return out, fmt.Errorf("model returned empty motion HTML")
	}
	out.HTML = html
	var initialDraftStaticMatched int
	initialDraftStaticChecked := false
	if activeVisualContract != nil && in.Q7Report != nil && in.Q7Report.StyleframeEvidence != nil {
		matched, total, note := EvaluateStyleframeStaticConsistency(out.HTML, activeVisualContract)
		initialDraftStaticMatched = matched
		initialDraftStaticChecked = true
		in.Q7Report.StyleframeEvidence.StaticConsistencyChecked = true
		in.Q7Report.StyleframeEvidence.StaticConsistencyCandidateSource = "implementing"
		in.Q7Report.StyleframeEvidence.StaticPaletteMatchedCount = matched
		in.Q7Report.StyleframeEvidence.StaticPaletteTotalCount = total
		in.Q7Report.StyleframeEvidence.StaticConsistencyNote = note
	}

	tech := critic.RunTechnicalCheck(out.HTML, motionSpec)
	if implTruncated {
		if strings.TrimSpace(implRes.Text) == "" || (implRes.Usage != nil && implRes.Usage.CompletionTokens == 0) {
			implStageRep.Status = "truncated_zero_visible_output"
			implStageRep.Note = fmt.Sprintf("zero visible HTML output truncated (finish_reason=%s)", implRes.FinishReason)
		} else {
			implStageRep.Status = "truncated_html"
			implStageRep.Note = fmt.Sprintf("HTML output truncated (finish_reason=%s)", implRes.FinishReason)
		}
		out.Stages = append(out.Stages, StageTrace{
			Stage: "implementing", DurationMs: implElapsed,
			SkillRefs: implIDs, Status: "truncated",
		})
	} else {
		implStageRep.Status = "succeeded"
		out.Stages = append(out.Stages, StageTrace{
			Stage: "implementing", DurationMs: implElapsed,
			SkillRefs: implIDs, Status: "succeeded",
		})
	}
	report.StageReports = append(report.StageReports, implStageRep)

	// Stage 2.5: Bounded Automatic Technical Recovery (when truncated or failing deterministic hard-gates)
	finalTruncated := implTruncated
	finalTech := tech
	maxRepairAttempts := plan.Repair.MaxAttempts
	replacedByTechRepair := false

	for repairAttempt := 1; mode != "fast" && repairAttempt <= maxRepairAttempts && (!finalTech.Passed || finalTruncated); repairAttempt++ {
		if jobCtx.Err() != nil {
			report.DegradedReasons = appendUnique(report.DegradedReasons, "repair canceled by context")
			break
		}
		repResv, repBudErr := tracker.Reserve("tech-repair", plan.Repair.MaxOutputTokens)
		if repBudErr != nil {
			report.DegradedReasons = appendUnique(report.DegradedReasons, repBudErr.Error())
			break
		}

		repairStart := time.Now()
		var reasons []string
		if finalTruncated {
			reasons = append(reasons, fmt.Sprintf("previous output was truncated (finish_reason=%s) before closing </html> and <script>", out.FinishReason))
		}
		for _, iss := range finalTech.BlockingIssues {
			reasons = append(reasons, iss.Evidence)
		}
		repairPrompt := buildTechnicalRecoveryPrompt(implUser, strings.Join(reasons, "; "), dur, !plan.DynamicEnabled)

		repRes, repErr := invoke(jobCtx, protocol.ChatRequest{
			Model:     in.ModelID,
			MaxTokens: intPtr(repResv.GrantedOutputTokens),
			Reasoning: plan.Repair.Reasoning,
			Messages: []protocol.ChatMessage{
				{Role: "system", Content: implSys},
				{Role: "user", Content: repairPrompt},
			},
		})
		repElapsed := time.Since(repairStart).Milliseconds()

		if repErr != nil || repRes == nil {
			tracker.Reconcile(repResv, nil, nil)
			out.Stages = append(out.Stages, StageTrace{
				Stage: "tech-repair", DurationMs: repElapsed,
				SkillRefs: implIDs, Status: "failed",
			})
			report.StageReports = append(report.StageReports, StageExecutionReport{
				Stage: "tech-repair", Attempt: repairAttempt, Status: "failed",
				PlannedOutputTokens: repResv.GrantedOutputTokens,
				DurationMs:          repElapsed, Note: "upstream repair error",
			})
			break
		}

		tracker.Reconcile(repResv, repRes.Usage, nil)
		accumulateUsage(out, repRes.Usage)
		recordReturnedModel(out, report, repRes.Model)

		repTruncated := protocol.IsTruncatedFinishReason(repRes.FinishReason)
		repHTML := motionruntime.SanitizeAndWrapHTML(repRes.Text)
		repTech := critic.RunTechnicalCheck(repHTML, motionSpec)
		repStageRep := makeStageReport("tech-repair", repairAttempt, repResv.GrantedOutputTokens, repRes.Usage, repElapsed, repRes.FinishReason, repTruncated)

		improved := repHTML != "" && !repTruncated && (repTech.Passed || repTech.Score > finalTech.Score || finalTruncated)
		if improved {
			out.HTML = repHTML
			out.FinishReason = repRes.FinishReason
			finalTruncated = repTruncated
			finalTech = repTech
			replacedByTechRepair = true
			repStageRep.Status = "succeeded"
			out.Stages = append(out.Stages, StageTrace{
				Stage: "tech-repair", DurationMs: repElapsed,
				SkillRefs: implIDs, Status: "succeeded",
			})
		} else {
			if repTruncated {
				repStageRep.Status = "truncated"
				repStageRep.Note = fmt.Sprintf("repair output truncated (finish_reason=%s)", repRes.FinishReason)
			} else {
				repStageRep.Status = "failed"
				repStageRep.Note = "repair did not resolve blocking technical issues"
			}
			out.Stages = append(out.Stages, StageTrace{
				Stage: "tech-repair", DurationMs: repElapsed,
				SkillRefs: implIDs, Status: "failed",
			})
		}
		report.StageReports = append(report.StageReports, repStageRep)
	}

	if finalTruncated {
		report.DegradedReasons = appendUnique(report.DegradedReasons, fmt.Sprintf("final HTML output remained truncated (finish_reason=%s)", out.FinishReason))
	}
	if !finalTech.Passed {
		report.DegradedReasons = appendUnique(report.DegradedReasons, fmt.Sprintf("final HTML failed technical check (score=%.0f)", finalTech.Score))
	}

	hardFailed := finalTruncated || !finalTech.Passed
	// P0-23 & P1-31: Enforce Three.js experimental capability gate — when enableThreeHybrid is OFF (default),
	// strip any unauthorized local Three.js scripts so models cannot bypass the experimental gate.
	// P1-31: NEVER leave an unrenderable stripped 3D work marked as technically passed — re-audit technical
	// consistency across HTML & Spec and fail the technical report if Three.js runtime code/spec remains broken.
	q7ThreeAllowed := in.Q7EffectiveFlags != nil && in.Q7EffectiveFlags.ThreeHybrid
	q7ThreeActive := false
	if !q7ThreeAllowed {
		stripped, hadThree := motionruntime.StripUnauthorizedThreeScripts(out.HTML)
		if hadThree {
			out.HTML = stripped
			report.DegradedReasons = appendUnique(report.DegradedReasons, "unauthorized Three.js script stripped: enableThreeHybrid is disabled (Static Compatibility)")
		}
		htmlUsesThreeRuntime := strings.Contains(out.HTML, "CanvloomThree") || strings.Contains(out.HTML, "new THREE.") || strings.Contains(out.HTML, "window.THREE")
		specDeclaresThree := false
		if out.Spec != nil {
			for _, sc := range out.Spec.Scenes {
				if strings.EqualFold(strings.TrimSpace(sc.Engine), "three-hybrid") {
					specDeclaresThree = true
				}
				for _, obj := range sc.Objects {
					if obj.RenderKind == "three_object" {
						specDeclaresThree = true
					}
				}
			}
		}
		if hadThree || htmlUsesThreeRuntime || specDeclaresThree {
			finalTech = critic.RunTechnicalCheck(out.HTML, out.Spec)
			if htmlUsesThreeRuntime || specDeclaresThree {
				finalTech.Passed = false
				if finalTech.Score > 40 {
					finalTech.Score = 40
				}
				finalTech.Checks = append(finalTech.Checks, critic.TechCheckItem{
					ID:       "unauthorized_three_stripped_unrenderable",
					Passed:   false,
					Blocking: true,
					Detail:   "enableThreeHybrid is disabled; unauthorized Three.js scripts were stripped leaving unrenderable Three.js runtime references or three_object spec declarations",
				})
				hardFailed = true
				report.DegradedReasons = appendUnique(report.DegradedReasons, "unauthorized Three.js content cannot render with enableThreeHybrid disabled; technical gate marked failed")
			}
		}
	} else {
		q7ThreeActive = strings.Contains(out.HTML, "/motion/vendor/three/three.min.js") && strings.Contains(out.HTML, "CanvloomThree")
	}
	if len(in.AuthorizedAssets) > 0 || (in.Q7EffectiveFlags != nil && (in.Q7EffectiveFlags.MultimodalAssets || in.Q7EffectiveFlags.ThreeHybrid)) {
		assetAudit := critic.AuditHTMLAssetManifest(out.HTML, in.AuthorizedAssets)
		out.AssetManifest = append([]spec.MotionAssetManifestEntry(nil), in.AuthorizedAssets...)
		out.AssetManifestAudit = assetAudit
		report.AssetManifest = out.AssetManifest
		report.AssetManifestAudit = assetAudit
		if out.Spec != nil && len(out.AssetManifest) > 0 {
			out.Spec.AssetManifest = out.AssetManifest
		}
		var rasterOnlyAssets []spec.MotionAssetManifestEntry
		for _, a := range in.AuthorizedAssets {
			if !strings.EqualFold(strings.TrimSpace(a.MimeType), "model/gltf-binary") {
				rasterOnlyAssets = append(rasterOnlyAssets, a)
			}
		}
		var reconcileRes ProductionAssetReconcileResult
		if motionSpec != nil && len(rasterOnlyAssets) > 0 && assetAudit.Passed {
			reconcileRes = ReconcileProductionAssetObjects(motionSpec, out.HTML, rasterOnlyAssets)
			for _, mm := range reconcileRes.Mismatches {
				report.DegradedReasons = appendUnique(report.DegradedReasons, "production asset spec reconciliation: "+mm)
			}
		}
		if in.Q7EffectiveFlags != nil {
			q7Copy := *in.Q7EffectiveFlags
			if q7Copy.ActiveInRun == nil {
				q7Copy.ActiveInRun = map[string]bool{}
			}
			q7Copy.ActiveInRun["multimodalAssets"] = assetAudit.Passed && len(assetAudit.BoundProductionAssetIDs) > 0
			q7Copy.ActiveInRun["nativeStyleframe"] = q7StyleframeAttached
			q7Copy.ActiveInRun["threeHybrid"] = q7ThreeActive
			out.Q7Flags = &q7Copy
			report.Q7Flags = &q7Copy
		}
		if in.Q7Report != nil {
			if in.Q7Report.StyleframeEvidence != nil && q7StyleframeAttached {
				// P1-14 & P1-24: Match both "tech-repair" and legacy "repair" stage names AND recompute
				// static visual consistency against the actual FINAL HTML candidate when Technical Recovery replaced the draft.
				techRepairSucceeded := replacedByTechRepair
				for _, st := range out.Stages {
					if (st.Stage == "tech-repair" || st.Stage == "repair") && st.Status == "succeeded" {
						techRepairSucceeded = true
					}
				}
				if techRepairSucceeded {
					in.Q7Report.StyleframeEvidence.FinalCandidateSource = "technical_recovery_without_styleframe"
					if activeVisualContract != nil {
						finalMatched, finalTotal, finalNote := EvaluateStyleframeStaticConsistency(out.HTML, activeVisualContract)
						in.Q7Report.StyleframeEvidence.StaticConsistencyChecked = true
						in.Q7Report.StyleframeEvidence.StaticConsistencyCandidateSource = "technical_recovery_without_styleframe"
						in.Q7Report.StyleframeEvidence.StaticPaletteMatchedCount = finalMatched
						in.Q7Report.StyleframeEvidence.StaticPaletteTotalCount = finalTotal
						in.Q7Report.StyleframeEvidence.StaticConsistencyNote = finalNote
						if initialDraftStaticChecked {
							draftCount := initialDraftStaticMatched
							in.Q7Report.StyleframeEvidence.InitialDraftPaletteMatchedCount = &draftCount
						}
					}
				}
			}
			if in.Q7Report.ProductionAssetEvidence != nil {
				// P1-15: Attribute BoundInHTML strictly to THIS run's newly generated Q7-B assets,
				// never letting pre-existing user assets masquerade as newly generated Q7-B usage.
				boundSet := make(map[string]bool, len(assetAudit.BoundProductionAssetIDs))
				for _, bid := range assetAudit.BoundProductionAssetIDs {
					boundSet[bid] = true
				}
				var boundGen, unusedGen, boundUser []string
				for _, gid := range in.Q7Report.ProductionAssetEvidence.GeneratedAssetIDs {
					if boundSet[gid] {
						boundGen = append(boundGen, gid)
					} else {
						unusedGen = append(unusedGen, gid)
					}
				}
				for _, uid := range in.Q7Report.ProductionAssetEvidence.UserProvidedAssetIDs {
					if boundSet[uid] {
						boundUser = append(boundUser, uid)
					}
				}
				in.Q7Report.ProductionAssetEvidence.BoundGeneratedAssetIDs = boundGen
				in.Q7Report.ProductionAssetEvidence.UnusedGeneratedAssetIDs = unusedGen
				in.Q7Report.ProductionAssetEvidence.BoundUserAssetIDs = boundUser
				in.Q7Report.ProductionAssetEvidence.BoundInHTML = assetAudit.Passed && len(boundGen) > 0
				in.Q7Report.ProductionAssetEvidence.PlannedInSpec = reconcileRes.PlannedInSpec
				in.Q7Report.ProductionAssetEvidence.ReconciledIntoSpec = reconcileRes.ReconciledIntoSpec
				if len(reconcileRes.DegradedNotes) > 0 {
					in.Q7Report.ProductionAssetEvidence.ReconciliationDegradedNote = strings.Join(reconcileRes.DegradedNotes, "; ")
				}
				if len(reconcileRes.Mismatches) > 0 {
					in.Q7Report.ProductionAssetEvidence.SpecMismatches = append([]string(nil), reconcileRes.Mismatches...)
				}
				// P0-19: Re-verify AssetChoreographyContract against the ACTUAL FINAL HTML, MotionSpec,
				// and server-authoritative AssetManifest after Implementing / Technical Recovery.
				if activeAssetChoreography != nil && motionSpec != nil {
					candSrc := "implementing"
					if replacedByTechRepair {
						candSrc = "technical_recovery"
					} else {
						for _, st := range out.Stages {
							if (st.Stage == "tech-repair" || st.Stage == "repair") && st.Status == "succeeded" {
								candSrc = "technical_recovery"
								break
							}
						}
					}
					in.Q7Report.ProductionAssetEvidence.FinalChoreographyCandidateSource = candSrc
					finalOK, finalErrs := VerifyFinalAssetChoreography(motionSpec, out.HTML, in.AuthorizedAssets)
					if finalOK {
						in.Q7Report.ProductionAssetEvidence.FinalChoreographyVerified = true
					} else {
						in.Q7Report.ProductionAssetEvidence.FinalChoreographyVerified = false
						in.Q7Report.ProductionAssetEvidence.FinalChoreographyErrors = finalErrs
						motionSpec.AssetChoreography = nil
						if out.Spec != nil {
							out.Spec.AssetChoreography = nil
						}
						report.DegradedReasons = appendUnique(report.DegradedReasons, "final candidate assetChoreography consistency check failed; invalidated stale choreography contract")
					}
				}
			}
			out.Q7Report = in.Q7Report
			report.Q7Report = in.Q7Report
		}
		if !assetAudit.Passed {
			hardFailed = true
			for _, v := range assetAudit.Violations {
				report.DegradedReasons = appendUnique(report.DegradedReasons, fmt.Sprintf("asset manifest violation (%s): %s", v.Code, v.Detail))
			}
		}
	} else if in.Q7EffectiveFlags != nil {
		q7Copy := *in.Q7EffectiveFlags
		if q7Copy.ActiveInRun == nil {
			q7Copy.ActiveInRun = map[string]bool{}
		}
		q7Copy.ActiveInRun["nativeStyleframe"] = q7StyleframeAttached
		q7Copy.ActiveInRun["threeHybrid"] = q7ThreeActive
		out.Q7Flags = &q7Copy
		report.Q7Flags = &q7Copy
		if in.Q7Report != nil {
			out.Q7Report = in.Q7Report
			report.Q7Report = in.Q7Report
		}
	}
	if q6Flags.MotionSpecV2 {
		bindingRep := critic.AuditHTMLObjectBindings(out.HTML, motionSpec)
		out.ObjectBindingReport = bindingRep
		report.ObjectBindingReport = bindingRep
		if in.Q7Report != nil && in.Q7Report.ProductionAssetEvidence != nil {
			// P0-14: EditableImageLayerReady MUST be scoped strictly to THIS run's corresponding production asset(s),
			// never passing because an unrelated <img> object happens to be editable.
			targetAssetIDs := make(map[string]bool)
			for _, gid := range in.Q7Report.ProductionAssetEvidence.GeneratedAssetIDs {
				targetAssetIDs[gid] = true
			}
			if len(targetAssetIDs) == 0 {
				for _, entry := range in.AuthorizedAssets {
					if entry.AuthorizedForProduction && entry.UsageClass == "production_asset" && entry.AssetID != "" {
						targetAssetIDs[entry.AssetID] = true
					}
				}
			}
			// Build map of objectId -> bound assetId from MotionSpec 2.0
			specObjToAsset := make(map[string]string)
			if motionSpec != nil {
				for _, sc := range motionSpec.Scenes {
					for _, obj := range sc.Objects {
						if obj.AssetBinding != nil && obj.AssetBinding.AssetID != "" {
							specObjToAsset[obj.ID] = obj.AssetBinding.AssetID
						}
					}
				}
			}
			editableImgReady := false
			editableObjID := ""
			for _, item := range bindingRep.Items {
				if item.RenderKind != "image_layer" || item.Status != "unique_bound" {
					continue
				}
				boundAssetID := specObjToAsset[item.ObjectID]
				if !targetAssetIDs[boundAssetID] {
					continue
				}
				for _, capItem := range item.VerifiedCapabilities {
					if capItem.Property == "replace_asset" && capItem.Verified {
						editableImgReady = true
						editableObjID = item.ObjectID
						break
					}
				}
				if editableImgReady {
					break
				}
			}
			in.Q7Report.ProductionAssetEvidence.EditableImageLayerReady = editableImgReady
			in.Q7Report.ProductionAssetEvidence.EditableImageLayerObjectID = editableObjID
		}
		// Re-resolve Q6 effective flags with actual verified editable binding count.
		updatedQ6 := ResolveQ6Flags(in.Q6Flags, bindingRep.EditableObjectCount)
		q6Flags = updatedQ6
		out.Q6Flags = &q6Flags
		report.Q6Flags = &q6Flags
	}
	finalizeRunReport(report, tracker, finalTruncated, finalTech.Passed, hardFailed)
	retrievalTrace.ReferencedInOutput = ExtractReferencedResources(out.HTML, out.Spec, out.PrimitiveRefs)
	retrievalTrace.ReferencedPrimitivesCode = ScanReferencedPrimitivesInHTML(out.HTML, o.resources)
	out.Status = report.Status
	if in.EnableVisualQualityDiagnostics {
		govByID := in.AssetGovernanceByID
		if govByID == nil && len(in.AuthorizedAssets) > 0 {
			govByID = make(map[string]critic.AssetGovernanceSnapshot, len(in.AuthorizedAssets))
			for _, entry := range in.AuthorizedAssets {
				govByID[entry.AssetID] = critic.AssetGovernanceSnapshot{
					AssetID:           entry.AssetID,
					Exists:            true,
					FileName:          entry.Label,
					MimeType:          entry.MimeType,
					Source:            entry.OriginKind,
					GovernancePresent: entry.UsageClass != "",
					UsageClass:        entry.UsageClass,
					OriginKind:        entry.OriginKind,
					Verified:          entry.AuthorizedForProduction || entry.UsageClass == "reference_only",
				}
			}
		}
		report.VisualQualityDiagnostics = critic.CollectVisualQualityDiagnostics(critic.VisualQualityCollectionInput{
			Spec:                      out.Spec,
			RecipeID:                  out.RecipeID,
			RecipeEnteredPlanning:     out.RecipeID != "",
			RecipeEnteredImplementing: out.RecipeID != "",
			AssetManifest:             in.AuthorizedAssets,
			GovernanceByAssetID:       govByID,
		})
	}
	out.RunReport = report

	// Q1-03: Never report truncated/incomplete HTML or technical hard-gate failures as normal success.
	if finalTruncated && !finalTech.Passed {
		return out, fmt.Errorf("motion HTML truncated (finish_reason=%s) and failed technical verification", out.FinishReason)
	}
	if finalTruncated {
		return out, fmt.Errorf("motion HTML output was truncated/incomplete (finish_reason=%s)", out.FinishReason)
	}
	if recipeDegradedReason != "" {
		report.DegradedReasons = appendUnique(report.DegradedReasons, recipeDegradedReason)
	}
	ReconcileModePolicy(out.ModePolicy, report, out.Q7Flags, in.Q7Report, out.AssetManifestAudit)
	if !finalTech.Passed {
		return out, fmt.Errorf("motion HTML failed technical hard-gate verification (score=%.0f)", finalTech.Score)
	}
	if out.AssetManifestAudit != nil && !out.AssetManifestAudit.Passed {
		return out, fmt.Errorf("motion HTML violated server-authoritative AssetManifest (%d violation(s))", len(out.AssetManifestAudit.Violations))
	}

	return out, nil
}

// BuildAuthorizedAssetManifestPromptBlock formats the server-authoritative production asset manifest
// for Implementing prompts across both standard Generate and Q4 ImplementMotionRun.
func BuildAuthorizedAssetManifestPromptBlock(manifest []spec.MotionAssetManifestEntry) string {
	var lines []string
	for _, entry := range manifest {
		if !entry.AuthorizedForProduction || entry.UsageClass != "production_asset" {
			continue
		}
		lines = append(lines, fmt.Sprintf(
			"- assetId=%q url=%q mime=%q size=%dx%d objectId=%q label=%q",
			entry.AssetID, entry.URL, entry.MimeType, entry.Width, entry.Height, entry.ObjectID, entry.Label,
		))
	}
	if len(lines) == 0 {
		return ""
	}
	return "AUTHORIZED PRODUCTION ASSETS (SERVER-AUTHORITATIVE MANIFEST):\n" +
		"You MUST bind these verified local assets using <img data-cv-obj=\"<objectId>\" data-cv-asset-id=\"<assetId>\" src=\"<url>\" ...> and animate them with GSAP on the deterministic timeline.\n" +
		"NEVER invent unauthorized asset IDs, NEVER reference reference_only assets in HTML, and NEVER use external http(s):// image URLs.\n" +
		strings.Join(lines, "\n")
}

// IsLegacyBudgetEnvEnabled reports whether the legacy static budget compatibility env var is active.
func IsLegacyBudgetEnvEnabled() bool {
	return isLegacyBudgetEnvEnabled()
}

func isLegacyBudgetEnvEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("CANVLOOM_MOTION_LEGACY_BUDGET")))
	return v == "1" || v == "true" || v == "yes"
}

func intPtr(v int) *int { return &v }

func normalizeMode(m string) string {
	switch strings.ToLower(strings.TrimSpace(m)) {
	case "fast":
		return "fast"
	case "pro":
		return "pro"
	default:
		return "standard"
	}
}

func accumulateUsage(out *GenerateOutput, u *protocol.Usage) {
	if u == nil {
		return
	}
	out.PromptTokens += u.PromptTokens
	out.CompTokens += u.CompletionTokens
	tot := u.TotalTokens
	if tot == 0 && (u.PromptTokens > 0 || u.CompletionTokens > 0) {
		tot = u.PromptTokens + u.CompletionTokens
	}
	out.TotalTokens += tot
	out.ReasoningTokens += u.ReasoningTokens
}

func recordReturnedModel(out *GenerateOutput, report *RunReport, model string) {
	if m := strings.TrimSpace(model); m != "" {
		out.ProviderReturnedModel = m
		report.ProviderReturnedModel = m
	}
}

func makeStageReport(stage string, attempt, planned int, u *protocol.Usage, elapsedMs int64, finishReason string, truncated bool) StageExecutionReport {
	rep := StageExecutionReport{
		Stage:               stage,
		Attempt:             attempt,
		PlannedOutputTokens: planned,
		DurationMs:          elapsedMs,
		FinishReason:        finishReason,
		Truncated:           truncated,
	}
	if u != nil {
		in := u.PromptTokens
		out := u.CompletionTokens
		tot := u.TotalTokens
		if tot == 0 && (in > 0 || out > 0) {
			tot = in + out
		}
		rep.InputTokens = &in
		rep.OutputTokens = &out
		billable := u.EffectiveBillableOutputTokens()
		if billable > 0 {
			rep.BillableOutputTokens = &billable
		}
		rep.TotalTokens = &tot
		if u.ReasoningTokens > 0 || u.ReasoningTokensObserved {
			r := u.ReasoningTokens
			rep.ReasoningTokens = &r
		}
	}
	return rep
}

func finalizeRunReport(report *RunReport, tracker *BudgetTracker, truncated, techPassed, hardFailed bool) {
	snap := tracker.Snapshot()
	report.TextCalls = snap.CallsStarted
	report.ImageCalls = snap.ImageCallsStarted
	report.ImageCallsCap = snap.ImageCallsCap
	report.ImageUnknownUsageCalls = snap.ImageUnknownUsageCalls
	report.ImageLedger = snap.ImageLedger
	report.TotalCalls = snap.CallsStarted + snap.ImageCallsStarted
	report.UnknownUsageCalls = snap.UnknownUsageCalls + snap.ImageUnknownUsageCalls
	report.UnknownPricingCalls = snap.UnknownPricingCalls + snap.ImageUnknownPricingCalls
	if snap.UsedTotalTokens > 0 || snap.UsedInputTokens > 0 || snap.UsedOutputTokens > 0 || snap.UsedBillableOutputTokens > 0 {
		in := snap.UsedInputTokens
		out := snap.UsedOutputTokens
		tot := snap.UsedTotalTokens
		report.TotalInputTokens = &in
		report.TotalOutputTokens = &out
		if snap.UsedBillableOutputTokens > 0 {
			bill := snap.UsedBillableOutputTokens
			report.TotalBillableOutputTokens = &bill
		}
		report.TotalTokens = &tot
	}
	if snap.UsedReasoningTokens > 0 {
		r := snap.UsedReasoningTokens
		report.TotalReasoningTokens = &r
	}
	report.EstimatedCostUSD = snap.KnownCostUSD
	report.CostEnforcementStatus = report.BudgetPlan.CostEnforcementStatus
	if snap.ImageCallsStarted > 0 && snap.ImageUnknownPricingCalls > 0 {
		if report.CostEnforcementStatus == "post_call_enforced" {
			report.CostEnforcementStatus = "post_call_partial_unknown_pricing"
		}
	}
	if report.CostEnforcementStatus == "post_call_enforced" && snap.UnknownUsageCalls > 0 {
		report.CostEnforcementStatus = "post_call_partial_unknown_usage"
	}
	report.CostLimitExceeded = snap.CostLimitExceeded
	report.CostOvershootUSD = snap.CostOvershootUSD
	if report.BudgetPlan.TotalTokenCap <= 0 {
		report.TokenCapEnforcementStatus = "not_configured"
	} else if snap.UnknownUsageCalls > 0 {
		report.TokenCapEnforcementStatus = "best_effort_partial_unknown_usage"
	} else {
		report.TokenCapEnforcementStatus = "best_effort_enforced"
	}
	report.Truncated = truncated
	report.TechnicalPassed = techPassed
	report.BudgetExhausted = snap.Exhausted
	if snap.Exhausted && snap.ExhaustedReason != "" {
		report.DegradedReasons = appendUnique(report.DegradedReasons, snap.ExhaustedReason)
	}

	switch {
	case hardFailed || truncated || !techPassed || report.PlanningStatus == "planning_failed":
		report.Status = RunStatusFailed
	case report.PlanningStatus == "planning_degraded" ||
		report.BudgetExhausted ||
		report.CostLimitExceeded ||
		report.BudgetPlan.CapabilityConstrained ||
		len(report.DegradedReasons) > 0:
		report.Status = RunStatusDegraded
	default:
		report.Status = RunStatusSucceeded
	}
}

func truncateSnippet(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// validateNativeModelV2Spec verifies the raw model planning JSON BEFORE any server-side
// ParseSpecJSON/NormalizeV2/ApplyNarrativeProfileToSpec mutation. Rejects v1.0 specs,
// empty-object pseudo-v2 specs, and incomplete object contracts.
func validateNativeModelV2Spec(rawText string, parsed *spec.MotionSpec) error {
	if parsed == nil {
		return errors.New("native MotionSpecV2 missing parsed spec")
	}
	rawTrim := strings.TrimSpace(rawText)
	if start := strings.Index(rawTrim, "{"); start >= 0 {
		if end := strings.LastIndex(rawTrim, "}"); end > start {
			rawTrim = rawTrim[start : end+1]
		}
	}
	var rawSpec struct {
		SchemaVersion string `json:"schemaVersion"`
		Scenes        []struct {
			ID      string `json:"id"`
			Objects []struct {
				ID         string    `json:"id"`
				Role       string    `json:"role"`
				RenderKind string    `json:"renderKind"`
				Lifecycle  []float64 `json:"lifecycle"`
			} `json:"objects"`
		} `json:"scenes"`
	}
	if err := json.Unmarshal([]byte(rawTrim), &rawSpec); err != nil {
		return fmt.Errorf("native MotionSpecV2 raw JSON parse failed: %w", err)
	}
	if strings.TrimSpace(rawSpec.SchemaVersion) != "2.0" {
		return fmt.Errorf("model returned schemaVersion=%q instead of native \"2.0\"", rawSpec.SchemaVersion)
	}
	totalObjects := 0
	seenIDs := make(map[string]bool)
	for _, sc := range rawSpec.Scenes {
		for _, obj := range sc.Objects {
			id := strings.TrimSpace(obj.ID)
			if id == "" {
				return fmt.Errorf("scene %q contains object with empty id", sc.ID)
			}
			if seenIDs[id] {
				return fmt.Errorf("duplicate object id %q in native MotionSpecV2", id)
			}
			seenIDs[id] = true
			if strings.TrimSpace(obj.Role) == "" {
				return fmt.Errorf("object %q missing required role in raw model output", id)
			}
			rk := strings.TrimSpace(obj.RenderKind)
			if rk != "html" && rk != "svg" && rk != "image_layer" && rk != "three_object" && rk != "canvas-custom" && rk != "hybrid" {
				return fmt.Errorf("object %q has invalid/missing renderKind %q in raw model output", id, obj.RenderKind)
			}
			if len(obj.Lifecycle) != 2 || obj.Lifecycle[0] < 0 || obj.Lifecycle[1] <= obj.Lifecycle[0] {
				return fmt.Errorf("object %q has invalid lifecycle %v in raw model output", id, obj.Lifecycle)
			}
			totalObjects++
		}
	}
	if totalObjects == 0 {
		return errors.New("native MotionSpecV2 declares 0 objects across all scenes (empty-object pseudo-v2 rejected)")
	}
	return nil
}

func appendUnique(dst []string, items ...string) []string {
	seen := make(map[string]bool, len(dst))
	for _, s := range dst {
		seen[s] = true
	}
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			dst = append(dst, item)
		}
	}
	return dst
}

func buildPlanningSystemPrompt(lang string, durationSec int, aspectRatio, stylePreset, logoURL, skillContext, resourceContext string, analysis TaskAnalysis) string {
	w, h := spec.DimensionsForRatio(aspectRatio)
	langRule := "Write title, intent, artDirection, and scene descriptions in Simplified Chinese."
	if lang == "en" {
		langRule = "Write title, intent, artDirection, and scene descriptions in concise English."
	}
	styleNote := ""
	if strings.TrimSpace(stylePreset) != "" {
		styleNote = fmt.Sprintf("\n- Optional style direction hint: %s (adapt thoughtfully; user intent takes precedence).", stylePreset)
	}
	logoNote := ""
	if strings.TrimSpace(logoURL) != "" {
		logoNote = fmt.Sprintf("\n- User provided a brand Logo asset at %q; plan a clean reveal moment for it.", logoURL)
	}
	resBlock := ""
	if strings.TrimSpace(resourceContext) != "" {
		resBlock = "\n\n" + resourceContext
	}

	recommendedSpecEngine := analysis.RecommendedEngine
	if recommendedSpecEngine == "hybrid" {
		recommendedSpecEngine = "gsap-svg (or gsap-html / gsap-canvas per scene; never write \"hybrid\")"
	}

	return fmt.Sprintf(`You are the Canvloom Motion Creative Director (Stage 1: Planning).
%s
Canvas: %dx%d (%s), 60fps, total duration: %d seconds.%s%s
Task profile: purpose=%s, complexity=%s, estimatedScenes=%d, recommendedSceneEngine=%s.
%s%s

Output ONLY valid JSON matching MotionSpec v1.0 (no markdown prose outside JSON):
{
  "schemaVersion": "1.0",
  "title": "concise project title",
  "intent": {"type": "brand-intro|product-explainer|kinetic-type|data-story|narrative", "objective": "core communication goal", "audience": "target viewer"},
  "canvas": {"width": %d, "height": %d, "fps": 60, "duration": %d},
  "seed": 2026,
  "artDirection": {
    "concept": "distinctive visual metaphor (avoid generic web-app card clichés)",
    "palette": ["#hexBg", "#hexPrimary", "#hexAccent"],
    "typography": "font scale & hierarchy plan with high foreground/background contrast",
    "composition": "spatial framing, non-overlapping text/graphic zones, and >=6%% safe margin plan",
    "motionLanguage": "easing, stagger, and transition rhythm"
  },
  "scenes": [
    {"id": "s01", "start": 0, "end": 2.5, "purpose": "hook", "visual": "concrete visual state, subject geometry, callout anchors, & motion", "camera": "dolly-in", "engine": "gsap-svg", "primitives": ["maskReveal"], "transition": "continuous"}
  ],
  "qualityRequirements": ["readable copy with high contrast", "zero clipping or overlap", "callout lines anchored to visible targets", "clear focal hierarchy"]
}`, langRule, w, h, aspectRatio, durationSec, styleNote, logoNote, analysis.Purpose, analysis.Complexity, analysis.EstimatedScenes, recommendedSpecEngine, skillContext, resBlock, w, h, durationSec)
}

func buildImplementingSystemPrompt(mode, lang string, durationSec int, aspectRatio, stylePreset, logoURL, skillContext, primitiveContext string, analysis TaskAnalysis, legacyBudget bool) string {
	langRule := "Write all on-screen copy, labels, and typography in crisp Simplified Chinese."
	if lang == "en" {
		langRule = "Write all on-screen copy, labels, and typography in crisp English."
	}
	styleNote := ""
	if strings.TrimSpace(stylePreset) != "" {
		styleNote = fmt.Sprintf("\n- Style reference: %s (tailor visuals to the MotionSpec rather than generic templates).", stylePreset)
	}
	logoNote := ""
	if strings.TrimSpace(logoURL) != "" {
		logoNote = fmt.Sprintf("\n- Embed the user's Logo via <img src=%q style=\"object-fit:contain\" />.", logoURL)
	}
	primBlock := ""
	if strings.TrimSpace(primitiveContext) != "" {
		primBlock = "\n\n" + primitiveContext
	}

	// Q1-06: Remove arbitrary 3,500-7,000 char compression guidance for standard/pro modes.
	// Keep concise guidance only for fast mode or explicit legacy ablation mode.
	sizingRule := "- Prioritize visual craft, layered geometric detail, crisp typography, safe margins (>=6% padding so text never clips outside the viewport), high contrast between text and background shapes, accurate callout anchor alignment, clean reusable SVG/CSS definitions, and a 100% complete executable document including the GSAP <script> and closing </body></html>.\n- VIEWPORT RESPONSIVENESS (MANDATORY): Size the root stage to fill the live viewport (`width: 100vw; height: 100vh; overflow: hidden;` or `width: 100%; height: 100%` + SVG `viewBox`) so framing, object proportions, typography, and Three.js canvases remain identical across 540p preview/export and 1080p export. NEVER hardcode unscaled `width: 1920px; height: 1080px` CSS containers that overflow a 960x540 viewport."
	if mode == "fast" || legacyBudget {
		sizingRule = "- Keep SVG geometry and CSS clean and compact so the entire document including the GSAP <script> and closing </html> is never truncated."
	}

	return fmt.Sprintf(`You are the Canvloom Motion Engineer (Stage 2: Deterministic GSAP 3 Implementation).
Output ONLY a single complete, self-contained HTML5 document starting with <!doctype html> and ending with </html>.
%s
Canvas aspect ratio: %s | Total duration: %d seconds | Task complexity: %s (%s).%s%s
%s%s

Verified Local Runtime & Primitives Available (already loaded via local scripts):
- GSAP 3 global: gsap
- Trusted Runtime: window.CanvloomMotion.registerTimeline(tl, %d) and window.CanvloomMotion.createRng(seed)
- Verified Primitives: window.CanvloomPrimitives.{splitTextReveal, maskReveal, drawSvgPath, countUp, cameraPush, explodeLayers, lightSweep, staggerCards, heroParallax, glowPulse, barChartGrow, wipeTransition}
%s

Mandatory Script Structure:
<script>
  (function () {
    const DURATION = %d;
    const tl = gsap.timeline({ paused: true });
    // Build all scenes at exact timestamps on tl using GSAP + SVG/Canvas + CanvloomPrimitives
    window.CanvloomMotion.registerTimeline(tl, DURATION);
  })();
</script>`, langRule, aspectRatio, durationSec, analysis.Complexity, analysis.Purpose, styleNote, logoNote, skillContext, primBlock, durationSec, sizingRule, durationSec)
}

func buildTechnicalRecoveryPrompt(implUser, reasons string, dur int, legacyBudget bool) string {
	if legacyBudget {
		return fmt.Sprintf(
			"%s\n\nCRITICAL TECHNICAL RECOVERY:\nYour previous HTML failed deterministic verification (%s).\nRegenerate a MORE COMPACT, 100%% COMPLETE single HTML5 document (target 3,500-6,500 characters total so it NEVER truncates). Simplify verbose SVG paths while keeping crisp visual craft, and MUST include the full <script> with gsap.timeline + window.CanvloomMotion.registerTimeline(tl, %d) and closing </body></html>.",
			implUser, reasons, dur,
		)
	}
	return fmt.Sprintf(
		"%s\n\nTECHNICAL RECOVERY:\nYour previous HTML failed deterministic verification or was truncated (%s).\nReturn a 100%% COMPLETE, self-contained HTML5 document that fixes every listed issue while preserving visual richness, high-contrast non-overlapping typography, and safe margins. Reuse SVG <defs> / CSS classes instead of repetitive boilerplate, and MUST include balanced <script> tags with gsap.timeline + window.CanvloomMotion.registerTimeline(tl, %d) and closing </body></html>.",
		implUser, reasons, dur,
	)
}

func buildImplementingUserPrompt(brief string, sp *spec.MotionSpec) string {
	if sp == nil {
		return fmt.Sprintf("Motion Brief: %s", strings.TrimSpace(brief))
	}
	specBytes, _ := json.MarshalIndent(sp, "", "  ")
	return fmt.Sprintf("Original Brief: %s\n\nApproved MotionSpec Storyboard (follow scenes, palette, typography, and timestamps closely):\n```json\n%s\n```",
		strings.TrimSpace(brief), string(specBytes))
}
