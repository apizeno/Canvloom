package agent

import (
	"fmt"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/critic"
)

// EntryMode constants represent the three unified Motion Studio creation entrypoints (Q8-16).
// All three share the single authoritative backend orchestration, budget, and security pipeline.
const (
	EntryModeFree     = "free"
	EntryModeTemplate = "template"
	EntryModePro      = "pro"
)

// CapabilityDegradation records an explicit, machine-readable cross-model or environment
// capability fallback so the system never hangs or fabricates unverified activation (Q8.6 #5).
type CapabilityDegradation struct {
	Capability     string `json:"capability"` // vision | image_generation | native_styleframe | three_hybrid_webgl | video_understanding | output_token_ceiling | billing_observability | fast_mode_cap | recipe_template
	Status         string `json:"status"`     // available | degraded | unavailable | capped
	Reason         string `json:"reason"`
	FallbackAction string `json:"fallbackAction"`
}

// ModePolicy is the authoritative, measurable policy contract differentiating
// Fast, Standard (Static Compatibility default), and Pro execution tiers (Q8-01, Q8-P0-05).
// Separates requested, configured, available, planned, activeInRun, and degraded states.
type ModePolicy struct {
	SchemaVersion               string                  `json:"schemaVersion"`
	Mode                        string                  `json:"mode"`            // fast | standard | pro
	EntryMode                   string                  `json:"entryMode"`       // free | template | pro
	DefaultStrategy             string                  `json:"defaultStrategy"` // static_compatibility
	Requested                   map[string]bool         `json:"requested"`
	Configured                  map[string]bool         `json:"configured"`
	Available                   map[string]bool         `json:"available"`
	Planned                     map[string]bool         `json:"planned"`
	ActiveInRun                 map[string]bool         `json:"activeInRun"`
	PlanningEnabled             bool                    `json:"planningEnabled"`
	PlanningMaxAttempts         int                     `json:"planningMaxAttempts"`
	ImplementingMaxOutputTokens int                     `json:"implementingMaxOutputTokens"`
	TechnicalRepairMaxAttempts  int                     `json:"technicalRepairMaxAttempts"`
	MaxCalls                    int                     `json:"maxCalls"`
	MaxCandidates               int                     `json:"maxCandidates"`
	AutoCritiqueDefault         bool                    `json:"autoCritiqueDefault"`
	AutoCritiqueEffective       bool                    `json:"autoCritiqueEffective"`
	CritiqueSamplingDepth       string                  `json:"critiqueSamplingDepth"` // none | standard | deep
	CritiqueMaxFrames           int                     `json:"critiqueMaxFrames"`     // alias for AutoCritiqueMaxFrames
	AutoCritiqueMaxFrames       int                     `json:"autoCritiqueMaxFrames"`
	ManualSamplingMaxFrames     int                     `json:"manualSamplingMaxFrames"`
	MaxArtisticRepairRounds     int                     `json:"maxArtisticRepairRounds"`
	StyleframePolicy            string                  `json:"styleframePolicy"`  // skipped | opt_in_only | active | degraded
	MultimodalPolicy            string                  `json:"multimodalPolicy"`  // disabled | authorized_only | active | degraded
	ThreeHybridPolicy           string                  `json:"threeHybridPolicy"` // disabled | opt_in_only | active | degraded
	DeduplicationGuards         []string                `json:"deduplicationGuards"`
	CapabilityDegradations      []CapabilityDegradation `json:"capabilityDegradations,omitempty"`
	Degraded                    bool                    `json:"degraded"`
}

// ModePolicyInput aggregates already-resolved orchestrator state to produce a deterministic ModePolicy.
type ModePolicyInput struct {
	Mode                  string
	EntryMode             string
	Complexity            string
	BudgetPlan            BudgetPlan
	Capabilities          ModelCapabilities
	DisableQualityLoop    bool
	CreativeDesignEnabled bool
	Q6Flags               Q6EffectiveFlags
	Q7Flags               *Q7EffectiveFlags
	AuthorizedAssetCount  int
}

// NormalizeEntryMode normalizes the creation entrypoint; defaults to "free" (zero extra steps).
func NormalizeEntryMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case EntryModeTemplate, "recipe":
		return EntryModeTemplate
	case EntryModePro, "professional", "director":
		return EntryModePro
	default:
		return EntryModeFree
	}
}

// ResolveModePolicy builds the measurable Fast/Standard/Pro policy and explicit cross-model
// degradation table without duplicating BudgetPlanner, Q6Flags, or Q7Flags logic.
func ResolveModePolicy(in ModePolicyInput) ModePolicy {
	mode := normalizeMode(in.Mode)
	entryMode := NormalizeEntryMode(in.EntryMode)
	complexity := normalizeComplexity(in.Complexity)

	q7ReqSF := in.Q7Flags != nil && in.Q7Flags.Requested["nativeStyleframe"]
	q7ReqMA := in.Q7Flags != nil && in.Q7Flags.Requested["multimodalAssets"]
	q7Req3D := in.Q7Flags != nil && in.Q7Flags.Requested["threeHybrid"]
	q7CfgSF := in.Q7Flags != nil && in.Q7Flags.Configured["nativeStyleframe"]
	q7CfgMA := in.Q7Flags != nil && in.Q7Flags.Configured["multimodalAssets"]
	q7Cfg3D := in.Q7Flags != nil && in.Q7Flags.Configured["threeHybrid"]
	q7AvailSF := in.Q7Flags != nil && in.Q7Flags.Available["nativeStyleframe"] && mode != "fast"
	q7AvailMA := in.Q7Flags != nil && in.Q7Flags.Available["multimodalAssets"] && mode != "fast"
	q7Avail3D := in.Q7Flags != nil && in.Q7Flags.Available["threeHybrid"] && mode != "fast"

	autoCritDefault := mode != "fast" && !in.DisableQualityLoop
	autoCritEffective := autoCritDefault && in.Capabilities.SupportsVision
	manualMaxFrames := critic.MaxFramesStandard
	if mode == "pro" {
		manualMaxFrames = critic.MaxFramesPro
	}
	autoCritMaxFrames := 0
	if autoCritEffective {
		autoCritMaxFrames = manualMaxFrames
	}

	policy := ModePolicy{
		SchemaVersion:   "1.1",
		Mode:            mode,
		EntryMode:       entryMode,
		DefaultStrategy: "static_compatibility",
		Requested: map[string]bool{
			"planning":         mode != "fast",
			"autoCritique":     autoCritDefault,
			"creativeDesign":   in.CreativeDesignEnabled,
			"nativeStyleframe": q7ReqSF,
			"multimodalAssets": q7ReqMA,
			"threeHybrid":      q7Req3D,
		},
		Configured: map[string]bool{
			"planning":         mode != "fast",
			"autoCritique":     autoCritDefault,
			"creativeDesign":   in.CreativeDesignEnabled && mode != "fast",
			"nativeStyleframe": q7CfgSF && mode != "fast",
			"multimodalAssets": q7CfgMA && mode != "fast",
			"threeHybrid":      q7Cfg3D && mode != "fast",
		},
		Available: map[string]bool{
			"planning":         mode != "fast",
			"autoCritique":     autoCritEffective,
			"creativeDesign":   in.CreativeDesignEnabled && mode != "fast",
			"nativeStyleframe": q7AvailSF,
			"multimodalAssets": q7AvailMA || (in.AuthorizedAssetCount > 0 && mode != "fast"),
			"threeHybrid":      q7Avail3D,
		},
		Planned: map[string]bool{
			"planning":         mode != "fast",
			"autoCritique":     autoCritEffective,
			"creativeDesign":   in.CreativeDesignEnabled && mode != "fast",
			"nativeStyleframe": q7AvailSF,
			"multimodalAssets": q7AvailMA || (in.AuthorizedAssetCount > 0 && mode != "fast"),
			"threeHybrid":      q7Avail3D,
		},
		ActiveInRun: map[string]bool{
			"planning":         false,
			"autoCritique":     false,
			"creativeDesign":   false,
			"nativeStyleframe": false,
			"multimodalAssets": false,
			"threeHybrid":      false,
		},
		PlanningEnabled:             mode != "fast",
		PlanningMaxAttempts:         in.BudgetPlan.Planning.MaxAttempts,
		ImplementingMaxOutputTokens: in.BudgetPlan.Implementing.MaxOutputTokens,
		TechnicalRepairMaxAttempts:  in.BudgetPlan.Repair.MaxAttempts,
		MaxCalls:                    in.BudgetPlan.MaxCalls,
		MaxCandidates:               1,
		AutoCritiqueDefault:         autoCritDefault,
		AutoCritiqueEffective:       autoCritEffective,
		CritiqueMaxFrames:           autoCritMaxFrames,
		AutoCritiqueMaxFrames:       autoCritMaxFrames,
		ManualSamplingMaxFrames:     manualMaxFrames,
		MaxArtisticRepairRounds:     MaxRepairRoundsForMode(mode, in.DisableQualityLoop),
		DeduplicationGuards: []string{
			"single_authoritative_budget_tracker",
			"single_planning_pass",
			"skill_knowledge_token_dedup",
			"no_nested_quality_loop",
		},
	}

	switch mode {
	case "fast":
		policy.CritiqueSamplingDepth = "none"
		policy.StyleframePolicy = "skipped"
		policy.MultimodalPolicy = "disabled"
		policy.ThreeHybridPolicy = "disabled"
	case "pro":
		policy.CritiqueSamplingDepth = "deep"
		if in.CreativeDesignEnabled {
			if complexity == "high" {
				policy.MaxCandidates = 3
			} else {
				policy.MaxCandidates = 2
			}
		}
		policy.StyleframePolicy = "opt_in_only"
		policy.MultimodalPolicy = "authorized_only"
		policy.ThreeHybridPolicy = "opt_in_only"
	default: // standard
		policy.CritiqueSamplingDepth = "standard"
		if in.CreativeDesignEnabled && complexity == "high" {
			policy.MaxCandidates = 2
		}
		policy.StyleframePolicy = "opt_in_only"
		policy.MultimodalPolicy = "authorized_only"
		policy.ThreeHybridPolicy = "opt_in_only"
	}

	if mode == "fast" {
		if q7Cfg3D || q7CfgSF || q7CfgMA || in.CreativeDesignEnabled {
			policy.CapabilityDegradations = append(policy.CapabilityDegradations, CapabilityDegradation{
				Capability:     "fast_mode_cap",
				Status:         "capped",
				Reason:         "fast mode enforces low-latency single-pass generation and disables multi-stage styleframe/multimodal/3D/creative exploration",
				FallbackAction: "execute_fast_single_pass_without_heavy_stages_or_image_calls",
			})
		}
	} else {
		if q7AvailSF || in.CreativeDesignEnabled {
			policy.StyleframePolicy = "active"
		}
		if q7AvailMA || in.AuthorizedAssetCount > 0 {
			policy.MultimodalPolicy = "active"
		}
		if q7Avail3D {
			policy.ThreeHybridPolicy = "active"
		}
	}

	// Cross-model capability degradations (Q8.6 #5): always explicit, never silently fabricated.
	if mode != "fast" && !in.DisableQualityLoop && !in.Capabilities.SupportsVision {
		policy.CapabilityDegradations = append(policy.CapabilityDegradations, CapabilityDegradation{
			Capability:     "vision",
			Status:         "degraded",
			Reason:         "configured text model does not declare vision input support",
			FallbackAction: "skip_vlm_critique_and_visual_attachments_deliver_technical_verified_draft",
		})
	}

	if mode != "fast" && in.Q7Flags != nil {
		if q7CfgSF && !in.Q7Flags.Available["nativeStyleframe"] {
			policy.StyleframePolicy = "degraded"
			policy.CapabilityDegradations = append(policy.CapabilityDegradations, CapabilityDegradation{
				Capability:     "image_generation",
				Status:         "degraded",
				Reason:         "native styleframe requested without available/authorized image generation route or verified reference asset",
				FallbackAction: "continue_procedural_only_without_paid_image_calls",
			})
		}
		if q7CfgMA && !in.Q7Flags.Available["multimodalAssets"] && in.AuthorizedAssetCount == 0 {
			policy.MultimodalPolicy = "degraded"
			policy.CapabilityDegradations = append(policy.CapabilityDegradations, CapabilityDegradation{
				Capability:     "image_generation",
				Status:         "degraded",
				Reason:         "multimodal production assets requested without available/authorized image service or local assets",
				FallbackAction: "continue_procedural_only_without_paid_image_calls",
			})
		}
		if q7Avail3D {
			policy.CapabilityDegradations = append(policy.CapabilityDegradations, CapabilityDegradation{
				Capability:     "three_hybrid_webgl",
				Status:         "available",
				Reason:         "Three.js hybrid rendering enabled; requires browser WebGL context and server AssetManifest validation for GLB assets",
				FallbackAction: "fail_closed_invalid_render_if_webgl_unavailable_or_glb_invalid",
			})
		}
	}

	if in.BudgetPlan.CapabilityConstrained {
		policy.CapabilityDegradations = append(policy.CapabilityDegradations, CapabilityDegradation{
			Capability:     "output_token_ceiling",
			Status:         "degraded",
			Reason:         fmt.Sprintf("model maxOutputTokens (%d) constrained stage output targets", in.Capabilities.MaxOutputTokens),
			FallbackAction: "clamp_stage_output_tokens_to_provider_ceiling_and_record_constraint_notes",
		})
	}

	if !in.Capabilities.BillingObservable && in.BudgetPlan.MaxCostUSD == nil {
		policy.CapabilityDegradations = append(policy.CapabilityDegradations, CapabilityDegradation{
			Capability:     "billing_observability",
			Status:         "unavailable",
			Reason:         "provider does not report authoritative USD unit pricing",
			FallbackAction: "keep_estimated_cost_unknown_never_zero_fill",
		})
	}

	markDegradedFromList(&policy)
	return policy
}

// ReconcileModePolicy synchronizes ModePolicy with real post-execution outcomes (Q8-P0-05)
// so failed styleframe reuse, degraded recipe lookup, or inactive Q7 features are never
// misreported as active or non-degraded.
func ReconcileModePolicy(
	policy *ModePolicy,
	report *RunReport,
	q7Flags *Q7EffectiveFlags,
	q7Report *Q7MultimodalReport,
	audit *critic.AssetManifestAuditReport,
) {
	if policy == nil {
		return
	}
	if policy.ActiveInRun == nil {
		policy.ActiveInRun = map[string]bool{}
	}
	if report != nil {
		policy.ActiveInRun["planning"] = report.PlanningStatus == "planning_succeeded" || report.PlanningStatus == "planning_repaired"
		policy.ActiveInRun["creativeDesign"] = report.CreativeDesignEnabled && report.CreativeBrief != nil
	}

	sfActive := false
	maActive := false
	threeActive := false
	if q7Flags != nil && q7Flags.ActiveInRun != nil {
		sfActive = q7Flags.ActiveInRun["nativeStyleframe"]
		maActive = q7Flags.ActiveInRun["multimodalAssets"]
		threeActive = q7Flags.ActiveInRun["threeHybrid"]
	}
	if audit != nil && len(audit.BoundProductionAssetIDs) > 0 {
		maActive = true
	}
	policy.ActiveInRun["nativeStyleframe"] = sfActive
	policy.ActiveInRun["multimodalAssets"] = maActive
	policy.ActiveInRun["threeHybrid"] = threeActive

	// If native styleframe was planned/requested (in non-fast mode) but failed or did not activate, mark degraded.
	if policy.Mode != "fast" && (policy.Planned["nativeStyleframe"] || policy.Requested["nativeStyleframe"]) && !sfActive {
		reason := "native styleframe did not activate during run"
		if q7Report != nil && q7Report.StyleframeEvidence != nil && strings.TrimSpace(q7Report.StyleframeEvidence.DegradedReason) != "" {
			reason = q7Report.StyleframeEvidence.DegradedReason
		}
		policy.StyleframePolicy = "degraded"
		appendUniqueDegradation(policy, CapabilityDegradation{
			Capability:     "native_styleframe",
			Status:         "degraded",
			Reason:         reason,
			FallbackAction: "continue_without_styleframe_attachment_and_zero_extra_paid_image_calls",
		})
	}

	if policy.Mode != "fast" && policy.Requested["multimodalAssets"] && !maActive && q7Report != nil && q7Report.ProductionAssetEvidence != nil && strings.TrimSpace(q7Report.ProductionAssetEvidence.DegradedReason) != "" {
		policy.MultimodalPolicy = "degraded"
		appendUniqueDegradation(policy, CapabilityDegradation{
			Capability:     "image_generation",
			Status:         "degraded",
			Reason:         q7Report.ProductionAssetEvidence.DegradedReason,
			FallbackAction: "continue_procedural_only_without_paid_image_calls",
		})
	}

	if report != nil && report.RetrievalTrace != nil && strings.TrimSpace(report.RetrievalTrace.RecipeDegradedReason) != "" {
		appendUniqueDegradation(policy, CapabilityDegradation{
			Capability:     "recipe_template",
			Status:         "degraded",
			Reason:         report.RetrievalTrace.RecipeDegradedReason,
			FallbackAction: "fallback_to_default_routing_preserving_user_prompt",
		})
	}

	markDegradedFromList(policy)
}

func appendUniqueDegradation(policy *ModePolicy, d CapabilityDegradation) {
	for _, existing := range policy.CapabilityDegradations {
		if existing.Capability == d.Capability && existing.Reason == d.Reason {
			return
		}
	}
	policy.CapabilityDegradations = append(policy.CapabilityDegradations, d)
}

func markDegradedFromList(policy *ModePolicy) {
	for _, deg := range policy.CapabilityDegradations {
		if deg.Status == "degraded" || deg.Status == "capped" {
			policy.Degraded = true
			return
		}
	}
}
