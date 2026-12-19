package agent

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// Q7AStyleframeEvidence records the honest, step-by-step execution evidence chain for Q7-A Native Styleframe.
// Every boolean reflects an actual production stage outcome, never a mocked claim.
type Q7AStyleframeEvidence struct {
	Planned               bool   `json:"planned"`
	ImageAPICalled        bool   `json:"imageApiCalled"`
	ImageGenerated        bool   `json:"imageGenerated"`
	GatePassed            bool   `json:"gatePassed"`
	FrozenInArtDirection  bool   `json:"frozenInArtDirection"`
	AttachmentPrepared    bool   `json:"attachmentPrepared"`
	SentToTextModel       bool   `json:"sentToTextModel"`
	ProviderResponded     bool   `json:"providerResponded"`
	AttachedToTextModel   bool   `json:"attachedToTextModel"`
	FinalCandidateSource  string `json:"finalCandidateSource,omitempty"` // implementing | technical_recovery_without_styleframe | failed
	AttachedImageCount    int    `json:"attachedImageCount"`
	AttachedProtocol      string `json:"attachedProtocol,omitempty"`
	AttachedBytes         int    `json:"attachedBytes,omitempty"`
	AssetID               string `json:"assetId,omitempty"`
	AssetSHA256           string `json:"assetSha256,omitempty"`
	UsageClass            string `json:"usageClass,omitempty"` // always reference_only
	TargetAspectRatio     string `json:"targetAspectRatio,omitempty"`
	RequestedSize         string `json:"requestedSize,omitempty"`
	ActualWidth           int    `json:"actualWidth,omitempty"`
	ActualHeight          int    `json:"actualHeight,omitempty"`
	ActualAspectRatio     string `json:"actualAspectRatio,omitempty"`
	AspectRatioMatched    bool   `json:"aspectRatioMatched"`
	AspectDegradationNote string `json:"aspectDegradationNote,omitempty"`
	ArtDirectionHash      string `json:"artDirectionHash,omitempty"`
	DegradedReason        string `json:"degradedReason,omitempty"`
	HumanQualityImproved  string `json:"humanQualityImproved"` // always "not_evaluated" in offline M3/M4
}

// Q7BProductionAssetEvidence records the honest execution evidence chain for Q7-B Production Assets,
// strictly separating newly generated Q7-B assets from pre-existing user assets (P1-15).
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
	BoundInHTML                bool     `json:"boundInHtml"`                // true ONLY if THIS run's newly generated Q7-B asset is statically bound in HTML
	MaterializedInSandbox      string   `json:"materializedInSandbox"`      // filled by browser E2E; "not_evaluated_backend" on server
	LoadedAndAnimatedInRuntime string   `json:"loadedAndAnimatedInRuntime"` // filled by browser E2E; "not_evaluated_backend" on server
	ExportedInMP4              string   `json:"exportedInMp4"`              // filled by browser E2E; "not_evaluated_backend" on server
	AssetIDs                   []string `json:"assetIds,omitempty"`
	GeneratedAssetIDs          []string `json:"generatedAssetIds,omitempty"`
	UserProvidedAssetIDs       []string `json:"userProvidedAssetIds,omitempty"`
	BoundGeneratedAssetIDs     []string `json:"boundGeneratedAssetIds,omitempty"`
	BoundUserAssetIDs          []string `json:"boundUserAssetIds,omitempty"`
	UnusedGeneratedAssetIDs    []string `json:"unusedGeneratedAssetIds,omitempty"`
	DegradedReason             string   `json:"degradedReason,omitempty"`
	HumanQualityImproved       string   `json:"humanQualityImproved"` // always "not_evaluated" in offline M3/M4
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

// ResolveStyleframeImageSize selects the requested image dimensions matching the target Motion
// aspect ratio so 16:9 / 9:16 works do not silently request square 1024x1024 styleframes (P1-13).
func ResolveStyleframeImageSize(aspectRatio string) (requestedSize string, targetRatio float64) {
	switch strings.TrimSpace(aspectRatio) {
	case "9:16":
		return "1024x1792", 9.0 / 16.0
	case "1:1":
		return "1024x1024", 1.0
	case "4:3":
		return "1536x1024", 4.0 / 3.0
	case "3:4":
		return "1024x1536", 3.0 / 4.0
	default: // 16:9 and other widescreen defaults
		return "1792x1024", 16.0 / 9.0
	}
}

// EvaluateAspectRatioMatch compares the actual persisted image dimensions against the target aspect ratio.
// Never pretends a square image is a 16:9 or 9:16 styleframe (P1-13).
func EvaluateAspectRatioMatch(targetAspectRatio string, actualW, actualH int) (actualRatioStr string, matched bool, note string) {
	if actualW <= 0 || actualH <= 0 {
		return "unknown", false, "actual image dimensions unavailable"
	}
	actualRatio := float64(actualW) / float64(actualH)
	actualRatioStr = fmt.Sprintf("%.2f:1 (%dx%d)", actualRatio, actualW, actualH)
	_, targetRatio := ResolveStyleframeImageSize(targetAspectRatio)
	if targetRatio <= 0 {
		targetRatio = 16.0 / 9.0
	}
	relDiff := math.Abs(actualRatio-targetRatio) / targetRatio
	if relDiff <= 0.15 {
		return actualRatioStr, true, ""
	}
	return actualRatioStr, false, fmt.Sprintf("provider returned %dx%d (ratio %.2f) for target %s (ratio %.2f); using as composition/palette reference with aspect mismatch noted", actualW, actualH, actualRatio, targetAspectRatio, targetRatio)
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

// containsKeyword matches ASCII keywords strictly on word boundaries (preventing "art" from matching "chart"),
// while matching CJK / non-ASCII phrases directly by substring.
func containsKeyword(lower, kw string) bool {
	if kw == "" {
		return false
	}
	isASCII := true
	for _, r := range kw {
		if r > 127 {
			isASCII = false
			break
		}
	}
	if !isASCII {
		return strings.Contains(lower, kw)
	}
	start := 0
	for {
		idx := strings.Index(lower[start:], kw)
		if idx < 0 {
			return false
		}
		abs := start + idx
		leftOK := abs == 0 || !isASCIIWordChar(rune(lower[abs-1]))
		end := abs + len(kw)
		rightOK := end >= len(lower) || !isASCIIWordChar(rune(lower[end]))
		if leftOK && rightOK {
			return true
		}
		start = abs + 1
	}
}

func isASCIIWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// classifyQ7ProductionAssetNeed determines whether a prompt benefits from a native raster
// production asset or is better served by pure procedural HTML/SVG (charts, math, typography).
// P1-12: Procedural/chart/formula/typography checks run BEFORE generic product/background cues
// unless explicit photorealistic/material/asset cues are also requested for a hybrid work.
func classifyQ7ProductionAssetNeed(prompt, explicitImagePrompt string, analysis TaskAnalysis) (role string, needed bool, reason string) {
	if strings.TrimSpace(explicitImagePrompt) != "" {
		return "hero_subject", true, "explicit imagePrompt supplied by caller"
	}
	lower := strings.ToLower(strings.TrimSpace(prompt))

	// Explicit visual-material/photorealistic/raster-asset cues that indicate real hybrid asset need.
	explicitVisualCues := []string{
		"photorealistic", "studio lighting", "studio photo", "3d render", "texture", "marble", "nebula", "illustration", "backdrop", "product shot",
		"写实", "摄影", "棚拍", "材质", "纹理", "插画", "实拍", "渲染图", "背景图", "视觉素材",
	}
	matchedVisualCue := ""
	for _, kw := range explicitVisualCues {
		if containsKeyword(lower, kw) {
			matchedVisualCue = kw
			break
		}
	}

	// 1. Check pure procedural domains FIRST (charts, math, diagrams, pure typography)
	// so "product sales bar chart" / "产品销量柱状图" does NOT mis-trigger on "product"/"产品"!
	proceduralKeywords := []string{
		"bar chart", "line chart", "pie chart", "scatter plot", "histogram", "chart", "graph", "dashboard",
		"equation", "formula", "theorem", "flowchart", "diagram", "code snippet", "terminal", "kinetic typography", "text only",
		"柱状图", "折线图", "饼图", "散点图", "图表", "数据图", "公式", "定理", "流程图", "架构图", "结构图", "纯文字", "纯排版", "动效文字",
	}
	for _, kw := range proceduralKeywords {
		if containsKeyword(lower, kw) {
			if matchedVisualCue != "" {
				// Hybrid task: chart/text + explicitly requested visual texture/backdrop/photo.
				return "background_texture", true, "hybrid task combines procedural chart/text (" + kw + ") with requested raster visual cue (" + matchedVisualCue + ")"
			}
			return "procedural_only", false, "data chart / math / diagram / typography task (" + kw + ") is strictly more accurate with procedural HTML/SVG"
		}
	}
	if (analysis.WorkType == "data_story" || analysis.WorkType == "explainer") && matchedVisualCue == "" {
		return "procedural_only", false, "workType=" + analysis.WorkType + " prefers crisp procedural SVG/HTML diagrams over raster images"
	}

	// 2. Hero product / physical subject cues -> native raster hero_subject (typography stays procedural).
	heroKeywords := []string{
		"product", "bottle", "phone", "watch", "headphone", "headphones", "shoe", "sneaker", "car", "camera", "speaker", "packaging", "perfume",
		"产品", "手表", "耳机", "手机", "汽车", "相机", "包装", "香水", "实物", "工业设计", "主体",
	}
	for _, kw := range heroKeywords {
		if containsKeyword(lower, kw) {
			return "hero_subject", true, "prompt requests photorealistic/product hero subject (" + kw + "); on-screen typography stays procedural"
		}
	}

	// 3. Atmospheric / artistic / background cues (word-boundary safe: "art" will NOT match "chart").
	bgKeywords := []string{
		"background", "landscape", "cinematic", "atmosphere", "fabric", "fine art", "artwork", "art", "poster",
		"背景", "风景", "氛围", "艺术", "海报", "光影", "质感", "素材", "图像",
	}
	if matchedVisualCue != "" {
		return "background_texture", true, "prompt requests raster visual texture/illustration (" + matchedVisualCue + "); typography stays procedural"
	}
	for _, kw := range bgKeywords {
		if containsKeyword(lower, kw) {
			return "background_texture", true, "prompt benefits from rich raster background/texture/illustration (" + kw + "); typography stays procedural"
		}
	}

	// Default when caller explicitly opted into Q7-B for general/brand/showcase prompts: generate 1 hero visual asset.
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
