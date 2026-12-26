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
	Capability     string `json:"capability"` // vision | image_generation | three_hybrid_webgl | video_understanding | output_token_ceiling | billing_observability | fast_mode_cap
	Status         string `json:"status"`     // available | degraded | unavailable | capped
	Reason         string `json:"reason"`
	FallbackAction string `json:"fallbackAction"`
}

// ModePolicy is the authoritative, measurable policy contract differentiating
// Fast, Standard (Static Compatibility default), and Pro execution tiers (Q8-01, Q8.6).
type ModePolicy struct {
	SchemaVersion               string                  `json:"schemaVersion"`
	Mode                        string                  `json:"mode"`            // fast | standard | pro
	EntryMode                   string                  `json:"entryMode"`       // free | template | pro
	DefaultStrategy             string                  `json:"defaultStrategy"` // static_compatibility
	PlanningEnabled             bool                    `json:"planningEnabled"`
	PlanningMaxAttempts         int                     `json:"planningMaxAttempts"`
	ImplementingMaxOutputTokens int                     `json:"implementingMaxOutputTokens"`
	TechnicalRepairMaxAttempts  int                     `json:"technicalRepairMaxAttempts"`
	MaxCalls                    int                     `json:"maxCalls"`
	MaxCandidates               int                     `json:"maxCandidates"`
	AutoCritiqueDefault         bool                    `json:"autoCritiqueDefault"`
	AutoCritiqueEffective       bool                    `json:"autoCritiqueEffective"`
	CritiqueSamplingDepth       string                  `json:"critiqueSamplingDepth"` // none | standard | deep
	CritiqueMaxFrames           int                     `json:"critiqueMaxFrames"`
	MaxArtisticRepairRounds     int                     `json:"maxArtisticRepairRounds"`
	StyleframePolicy            string                  `json:"styleframePolicy"`  // skipped | opt_in_only | active
	MultimodalPolicy            string                  `json:"multimodalPolicy"`  // disabled | authorized_only | active
	ThreeHybridPolicy           string                  `json:"threeHybridPolicy"` // disabled | opt_in_only | active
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

	policy := ModePolicy{
		SchemaVersion:               "1.0",
		Mode:                        mode,
		EntryMode:                   entryMode,
		DefaultStrategy:             "static_compatibility",
		PlanningEnabled:             mode != "fast",
		PlanningMaxAttempts:         in.BudgetPlan.Planning.MaxAttempts,
		ImplementingMaxOutputTokens: in.BudgetPlan.Implementing.MaxOutputTokens,
		TechnicalRepairMaxAttempts:  in.BudgetPlan.Repair.MaxAttempts,
		MaxCalls:                    in.BudgetPlan.MaxCalls,
		MaxCandidates:               1,
		DeduplicationGuards: []string{
			"single_authoritative_budget_tracker",
			"single_planning_pass",
			"skill_knowledge_token_dedup",
			"no_nested_quality_loop",
		},
	}

	switch mode {
	case "fast":
		policy.AutoCritiqueDefault = false
		policy.AutoCritiqueEffective = false
		policy.CritiqueSamplingDepth = "none"
		policy.CritiqueMaxFrames = 0
		policy.MaxArtisticRepairRounds = MaxRepairRoundsForMode(mode, in.DisableQualityLoop)
		policy.StyleframePolicy = "skipped"
		policy.MultimodalPolicy = "disabled"
		policy.ThreeHybridPolicy = "disabled"
	case "pro":
		policy.AutoCritiqueDefault = !in.DisableQualityLoop
		policy.AutoCritiqueEffective = policy.AutoCritiqueDefault && in.Capabilities.SupportsVision
		policy.CritiqueSamplingDepth = "deep"
		policy.CritiqueMaxFrames = critic.MaxFramesPro
		policy.MaxArtisticRepairRounds = MaxRepairRoundsForMode(mode, in.DisableQualityLoop)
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
		policy.AutoCritiqueDefault = !in.DisableQualityLoop
		policy.AutoCritiqueEffective = policy.AutoCritiqueDefault && in.Capabilities.SupportsVision
		policy.CritiqueSamplingDepth = "standard"
		policy.CritiqueMaxFrames = critic.MaxFramesStandard
		policy.MaxArtisticRepairRounds = MaxRepairRoundsForMode(mode, in.DisableQualityLoop)
		if in.CreativeDesignEnabled && complexity == "high" {
			policy.MaxCandidates = 2
		}
		policy.StyleframePolicy = "opt_in_only"
		policy.MultimodalPolicy = "authorized_only"
		policy.ThreeHybridPolicy = "opt_in_only"
	}

	if in.Q7Flags != nil {
		if mode != "fast" {
			if in.Q7Flags.NativeStyleframe || in.CreativeDesignEnabled {
				policy.StyleframePolicy = "active"
			}
			if in.Q7Flags.MultimodalAssets || in.AuthorizedAssetCount > 0 {
				policy.MultimodalPolicy = "active"
			}
			if in.Q7Flags.ThreeHybrid {
				policy.ThreeHybridPolicy = "active"
			}
		} else if in.Q7Flags.Configured["threeHybrid"] || in.Q7Flags.Configured["nativeStyleframe"] || in.CreativeDesignEnabled {
			policy.CapabilityDegradations = append(policy.CapabilityDegradations, CapabilityDegradation{
				Capability:     "fast_mode_cap",
				Status:         "capped",
				Reason:         "fast mode prioritizes low-latency single-pass generation and disables multi-stage styleframe/3D/creative exploration",
				FallbackAction: "execute_fast_single_pass_without_heavy_stages",
			})
		}
	} else if mode != "fast" && in.CreativeDesignEnabled {
		policy.StyleframePolicy = "active"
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

	if in.Q7Flags != nil {
		if in.Q7Flags.Configured["nativeStyleframe"] && !in.Q7Flags.Available["nativeStyleframe"] {
			policy.CapabilityDegradations = append(policy.CapabilityDegradations, CapabilityDegradation{
				Capability:     "image_generation",
				Status:         "degraded",
				Reason:         "native styleframe requested without available/authorized image generation route",
				FallbackAction: "continue_procedural_only_without_paid_image_calls",
			})
		}
		if in.Q7Flags.Configured["multimodalAssets"] && !in.Q7Flags.Available["multimodalAssets"] && in.AuthorizedAssetCount == 0 {
			policy.CapabilityDegradations = append(policy.CapabilityDegradations, CapabilityDegradation{
				Capability:     "image_generation",
				Status:         "degraded",
				Reason:         "multimodal production assets requested without available/authorized image service or local assets",
				FallbackAction: "continue_procedural_only_without_paid_image_calls",
			})
		}
		if in.Q7Flags.ThreeHybrid && mode != "fast" {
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

	for _, deg := range policy.CapabilityDegradations {
		if deg.Status == "degraded" || deg.Status == "capped" {
			policy.Degraded = true
			break
		}
	}

	return policy
}
