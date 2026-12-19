package agent

import (
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// Q7AStyleframeEvidence records the honest, step-by-step execution evidence chain for Q7-A Native Styleframe.
// Every boolean reflects an actual production stage outcome, never a mocked claim.
type Q7AStyleframeEvidence struct {
	Planned              bool   `json:"planned"`
	ImageAPICalled       bool   `json:"imageApiCalled"`
	ImageGenerated       bool   `json:"imageGenerated"`
	GatePassed           bool   `json:"gatePassed"`
	FrozenInArtDirection bool   `json:"frozenInArtDirection"`
	AttachedToTextModel  bool   `json:"attachedToTextModel"`
	AttachedImageCount   int    `json:"attachedImageCount"`
	AttachedProtocol     string `json:"attachedProtocol,omitempty"`
	AttachedBytes        int    `json:"attachedBytes,omitempty"`
	AssetID              string `json:"assetId,omitempty"`
	AssetSHA256          string `json:"assetSha256,omitempty"`
	UsageClass           string `json:"usageClass,omitempty"` // always reference_only
	ArtDirectionHash     string `json:"artDirectionHash,omitempty"`
	DegradedReason       string `json:"degradedReason,omitempty"`
	HumanQualityImproved string `json:"humanQualityImproved"` // always "not_evaluated" in offline M3
}

// Q7BProductionAssetEvidence records the honest execution evidence chain for Q7-B Production Assets.
type Q7BProductionAssetEvidence struct {
	Planned                    bool     `json:"planned"`
	NativeGenerationNeeded     bool     `json:"nativeGenerationNeeded"`
	DecisionReason             string   `json:"decisionReason,omitempty"`
	PlannedRole                string   `json:"plannedRole,omitempty"` // hero_subject | background_texture | decorative_element | procedural_only
	ImageAPICalled             bool     `json:"imageApiCalled"`
	ImageGenerated             bool     `json:"imageGenerated"`
	GatePassed                 bool     `json:"gatePassed"`
	PersistedAndPinned         bool     `json:"persistedAndPinned"`
	AuthorizedInAssetManifest  bool     `json:"authorizedInAssetManifest"`
	BoundInHTML                bool     `json:"boundInHtml"`
	MaterializedInSandbox      string   `json:"materializedInSandbox"`      // filled by browser E2E; "not_evaluated_backend" on server
	LoadedAndAnimatedInRuntime string   `json:"loadedAndAnimatedInRuntime"` // filled by browser E2E; "not_evaluated_backend" on server
	ExportedInMP4              string   `json:"exportedInMp4"`              // filled by browser E2E; "not_evaluated_backend" on server
	AssetIDs                   []string `json:"assetIds,omitempty"`
	DegradedReason             string   `json:"degradedReason,omitempty"`
	HumanQualityImproved       string   `json:"humanQualityImproved"` // always "not_evaluated" in offline M3
}

// Q7MultimodalReport aggregates Q7-A and Q7-B planning, quota arbitration, and evidence chains.
type Q7MultimodalReport struct {
	QuotaArbitrationPolicy  string                      `json:"quotaArbitrationPolicy,omitempty"`
	AssetPlan               *AssetPlan                  `json:"assetPlan,omitempty"`
	StyleframeEvidence      *Q7AStyleframeEvidence      `json:"styleframeEvidence,omitempty"`
	ProductionAssetEvidence *Q7BProductionAssetEvidence `json:"productionAssetEvidence,omitempty"`
}

// Q7MultimodalPlanDecision captures deterministic M3 planning & shared-quota arbitration
// before any image generation API is invoked.
type Q7MultimodalPlanDecision struct {
	RunStyleframe          bool
	StyleframeSkipReason   string
	RunProductionAsset     bool
	ProductionAssetNeeded  bool
	ProductionAssetRole    string // hero_subject | background_texture | decorative_element | procedural_only
	ProductionAssetReason  string
	ProductionSkipReason   string
	QuotaArbitrationPolicy string
	AssetPlan              *AssetPlan
}

// PlanQ7Multimodal deterministically decides:
//  1. Whether Q7-B actually needs a native raster production asset vs procedural HTML/SVG.
//  2. What visual role a production asset plays (hero_subject / background_texture / decorative_element),
//     keeping text, data charts, and infographics strictly procedural.
//  3. How Q7-A (styleframe) and Q7-B (production asset) share the single unified ImageCallsCap
//     without double-dipping budget.
func PlanQ7Multimodal(
	prompt string,
	explicitImagePrompt string,
	analysis TaskAnalysis,
	flags Q7EffectiveFlags,
	textCaps ModelCapabilities,
	imageCallsCap int,
) Q7MultimodalPlanDecision {
	dec := Q7MultimodalPlanDecision{
		ProductionAssetRole: "procedural_only",
	}

	wantA := flags.NativeStyleframe
	wantB := flags.MultimodalAssets
	if !wantA && !wantB {
		dec.QuotaArbitrationPolicy = "q7_disabled"
		return dec
	}

	// Step 1: Decide whether Q7-B actually warrants native raster generation.
	role, needed, reason := classifyQ7ProductionAssetNeed(prompt, explicitImagePrompt, analysis)
	dec.ProductionAssetNeeded = needed
	dec.ProductionAssetRole = role
	dec.ProductionAssetReason = reason

	// Build lightweight deterministic AssetPlan aligned with Q4-14 AssetPlanner contract.
	plan := &AssetPlan{
		SchemaVersion:  "1.0",
		PureTextViable: true,
		Items:          make([]PlannedAsset, 0, 2),
	}
	if wantB {
		if needed {
			plan.Items = append(plan.Items, PlannedAsset{
				ID:                "q7-prod-asset-1",
				Name:              "Q7 Multimodal Production Asset (" + role + ")",
				Category:          AssetMissingExternal,
				Role:              role,
				Necessity:         "optional",
				RecommendedEngine: "image-gen+gsap-html",
				Feasibility:       "supported",
				FallbackStrategy:  "degrade to procedural HTML/SVG composition if image generation is unavailable or blocked",
			})
		} else {
			plan.Items = append(plan.Items, PlannedAsset{
				ID:                "q7-procedural-primary",
				Name:              "Procedural Vector & Typography Layer",
				Category:          AssetProceduralSupported,
				Role:              "diagram",
				Necessity:         "required",
				RecommendedEngine: "gsap-svg",
				Feasibility:       "supported",
				FallbackStrategy:  "pure procedural HTML/SVG rendering with crisp vector text and charts",
			})
			plan.DegradationNotes = append(plan.DegradationNotes, "Q7-B skipped native raster generation: "+reason)
		}
	}
	dec.AssetPlan = plan

	// Step 2: Check text model vision capability for Q7-A before allocating any image quota.
	aEligible := wantA
	if wantA && !textCaps.SupportsVision {
		aEligible = false
		dec.StyleframeSkipReason = "text model does not support vision input; native styleframe skipped to avoid unattached image spend"
	}

	bEligible := wantB && needed
	if wantB && !needed {
		dec.ProductionSkipReason = "procedural HTML/SVG preferred for this task: " + reason
	}

	// Step 3: Arbitrate shared ImageCallsCap across Q7-A and Q7-B (never double-dip!).
	if imageCallsCap <= 0 {
		dec.QuotaArbitrationPolicy = "zero_image_quota"
		if aEligible {
			dec.StyleframeSkipReason = "imageCallsCap is 0 (blocked by mode, authorization, or budget cap)"
		}
		if bEligible {
			dec.ProductionSkipReason = "imageCallsCap is 0 (blocked by mode, authorization, or budget cap)"
		}
		return dec
	}

	switch {
	case aEligible && bEligible:
		if imageCallsCap >= 2 {
			dec.QuotaArbitrationPolicy = "dual_quota_both_styleframe_and_asset"
			dec.RunStyleframe = true
			dec.RunProductionAsset = true
		} else {
			// Single shared image slot (e.g. Standard mode cap=1): prioritize tangible production asset
			// over reference-only styleframe so the user receives a real bound asset without exceeding budget.
			dec.QuotaArbitrationPolicy = "production_asset_priority_when_cap_is_1"
			dec.RunProductionAsset = true
			dec.RunStyleframe = false
			dec.StyleframeSkipReason = "quota_arbitration: shared imageCallsCap=1 prioritized for Q7-B production_asset over Q7-A styleframe"
		}
	case aEligible:
		dec.QuotaArbitrationPolicy = "styleframe_only"
		dec.RunStyleframe = true
	case bEligible:
		dec.QuotaArbitrationPolicy = "production_asset_only"
		dec.RunProductionAsset = true
	default:
		dec.QuotaArbitrationPolicy = "no_eligible_image_task"
	}

	return dec
}

// classifyQ7ProductionAssetNeed determines whether a prompt benefits from a native raster
// production asset or is better served by pure procedural HTML/SVG (charts, math, typography).
func classifyQ7ProductionAssetNeed(prompt, explicitImagePrompt string, analysis TaskAnalysis) (role string, needed bool, reason string) {
	if strings.TrimSpace(explicitImagePrompt) != "" {
		return "hero_subject", true, "explicit imagePrompt supplied by caller"
	}
	lower := strings.ToLower(strings.TrimSpace(prompt))

	// Explicit visual/photorealistic/product/material/background cues -> native raster adds real value.
	heroKeywords := []string{
		"product", "bottle", "phone", "watch", "headphone", "shoe", "car", "camera", "speaker", "packaging",
		"产品", "手表", "耳机", "手机", "汽车", "包装", "实物", "工业设计", "写实", "渲染", "材质", "主体",
	}
	for _, kw := range heroKeywords {
		if strings.Contains(lower, kw) {
			return "hero_subject", true, "prompt requests photorealistic/product hero subject (" + kw + "); on-screen typography stays procedural"
		}
	}
	bgKeywords := []string{
		"texture", "background", "landscape", "cinematic", "atmosphere", "nebula", "fabric", "marble", "studio lighting", "illustration", "art", "poster",
		"背景", "纹理", "材质", "风景", "氛围", "插画", "艺术", "海报", "光影", "质感", "素材", "图像",
	}
	for _, kw := range bgKeywords {
		if strings.Contains(lower, kw) {
			return "background_texture", true, "prompt benefits from rich raster background/texture/illustration (" + kw + "); typography stays procedural"
		}
	}

	// Pure procedural domains (charts, math, data tables, kinetic typography) -> skip raster generation.
	proceduralKeywords := []string{
		"bar chart", "line chart", "pie chart", "histogram", "equation", "formula", "theorem", "flowchart", "diagram", "code snippet", "terminal",
		"柱状图", "折线图", "饼图", "公式", "定理", "流程图", "数据图表", "数学", "纯文字", "纯排版",
	}
	for _, kw := range proceduralKeywords {
		if strings.Contains(lower, kw) {
			return "procedural_only", false, "data chart / math / diagram task (" + kw + ") is strictly more accurate with procedural HTML/SVG"
		}
	}
	if analysis.WorkType == "data_story" || analysis.WorkType == "explainer" {
		return "procedural_only", false, "workType=" + analysis.WorkType + " prefers crisp procedural SVG/HTML diagrams over raster images"
	}

	// Default when user explicitly opted into Q7-B for general/brand/showcase prompts: generate 1 hero visual asset.
	return "hero_subject", true, "caller opted into Q7-B multimodal assets for visual showcase (" + analysis.WorkType + "); text remains procedural"
}

// BuildQ7NativeStyleframeArtifact constructs a versioned StyleframeArtifact and FrozenArtDirection
// from a persisted reference_only native image asset.
func BuildQ7NativeStyleframeArtifact(
	prompt string,
	aspectRatio string,
	assetID string,
	assetURL string,
	sha256Hex string,
	width int,
	height int,
	sizeBytes int,
) (StyleframeArtifact, FrozenArtDirection) {
	sfSpec := StyleframeSpec{
		StyleframeID:  "sf-q7-01",
		CandidateID:   "q7-native-styleframe",
		SceneID:       "s01",
		TargetTimeSec: 0.5,
		AspectRatio:   aspectRatio,
		Width:         width,
		Height:        height,
		VisualSubject: strings.TrimSpace(prompt),
		Composition:   "Native visual styleframe reference (composition, lighting, palette, material direction)",
		RenderMethod:  "image_gen",
		Usage:         "reference_only",
		Feasibility:   "supported",
	}
	art := StyleframeArtifact{
		Spec:              sfSpec,
		Version:           1,
		RenderStatus:      "rendered",
		PersistenceStatus: "persisted",
		CaptureSource:     "q7_native_image_gen",
		AssetID:           assetID,
		AssetURL:          assetURL,
		ImageSHA256:       sha256Hex,
		ImageWidth:        width,
		ImageHeight:       height,
		ImageBytes:        sizeBytes,
		ReviewStatus:      "not_evaluated_offline",
	}
	frozen := FrozenArtDirection{
		Version:           1,
		SourceCandidateID: "q7-native-styleframe",
		VisualGoal:        strings.TrimSpace(prompt),
		Materials:         "Follow attached native visual styleframe for palette, lighting, and material feel; implement crisp typography procedurally in HTML/SVG.",
		StyleframeEvidence: []spec.StyleframeRef{
			{
				StyleframeID:       "sf-q7-01",
				Version:            1,
				SceneID:            "s01",
				TargetTimeSec:      0.5,
				AssetID:            assetID,
				ImageSHA256:        sha256Hex,
				Usage:              "reference_only",
				VisualReviewStatus: "not_evaluated_offline",
			},
		},
	}
	frozen.Hash = frozen.ComputeHash()
	return art, frozen
}
