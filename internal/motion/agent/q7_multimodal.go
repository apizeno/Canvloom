package agent

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"math"
	"net/http"
	"strings"
	"unicode"

	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol"
	xnethtml "golang.org/x/net/html"
)

// StyleframeDerivedAttachmentEvidence records an ephemeral derived vision attachment (P1-23)
// without masquerading as a persisted database asset.
type StyleframeDerivedAttachmentEvidence struct {
	SourceAssetID  string `json:"sourceAssetId"`
	OriginalSHA256 string `json:"originalSha256"`
	DerivedSHA256  string `json:"derivedSha256"`
	MimeType       string `json:"mimeType"`
	Width          int    `json:"width"`
	Height         int    `json:"height"`
	SizeBytes      int    `json:"sizeBytes"`
	UsageClass     string `json:"usageClass"` // always reference_only
	PersistedInDB  bool   `json:"persistedInDb"`
}

// VisualAttachmentPromptEntry describes one image actually attached to a multimodal LLM request
// in exact 1-based order so the model can unambiguously map each image slot to its AssetID,
// SemanticRole, and usageClass (P1-27).
type VisualAttachmentPromptEntry struct {
	OrderIndex   int
	UsageClass   string // visual_reference | reference_only | production_asset
	AssetID      string
	SemanticRole string
	Note         string
}

// FormatVisualAttachmentMapForPrompt emits a deterministic, model-readable 1-based index of all
// images actually attached to a stage request (never listing filtered or skipped assets).
func FormatVisualAttachmentMapForPrompt(stage string, entries []VisualAttachmentPromptEntry) string {
	if len(entries) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n\nVISUAL ATTACHMENT ORDER MAP (%s — exact 1-based order of attached images):\n", strings.TrimSpace(stage))
	for _, e := range entries {
		role := strings.TrimSpace(e.SemanticRole)
		if role == "" {
			role = "unspecified"
		}
		aid := strings.TrimSpace(e.AssetID)
		if aid == "" {
			aid = "n/a"
		}
		fmt.Fprintf(&b, "- Attachment #%d: usageClass=%s | assetId=%s | semanticRole=%s", e.OrderIndex, e.UsageClass, aid, role)
		if note := strings.TrimSpace(e.Note); note != "" {
			fmt.Fprintf(&b, " | %s", note)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// ProductionAssetAttachmentProvenance records per-asset, per-stage vision attachment provenance (P1-27),
// strictly separating authorized production assets from what the vision model actually received.
type ProductionAssetAttachmentProvenance struct {
	AssetID        string `json:"assetId"`
	SemanticRole   string `json:"semanticRole,omitempty"`
	OriginalSHA256 string `json:"originalSha256,omitempty"`
	DerivedSHA256  string `json:"derivedSha256,omitempty"`
	MimeType       string `json:"mimeType,omitempty"`
	Width          int    `json:"width,omitempty"`
	Height         int    `json:"height,omitempty"`
	SizeBytes      int    `json:"sizeBytes,omitempty"`
	Stage          string `json:"stage"`                // prepare | planning | implementing
	OrderIndex     int    `json:"orderIndex,omitempty"` // 1-based position in stage multimodal Images slice (0 when skipped)
	Attached       bool   `json:"attached"`
	SkipReason     string `json:"skipReason,omitempty"`
}

// PreparedProductionAssetAttachment binds a derived protocol.ImageInput to its authoritative asset metadata.
type PreparedProductionAssetAttachment struct {
	Image          protocol.ImageInput
	AssetID        string
	SemanticRole   string
	OriginalSHA256 string
	DerivedSHA256  string
	MimeType       string
	Width          int
	Height         int
	SizeBytes      int
}

// Q7AStyleframeEvidence records the honest, step-by-step execution evidence chain for Q7-A Native Styleframe.
// Every boolean reflects an actual production stage outcome, never a mocked claim.
type Q7AStyleframeEvidence struct {
	Planned              bool `json:"planned"`
	ImageAPICalled       bool `json:"imageApiCalled"`
	ImageGenerated       bool `json:"imageGenerated"`
	GatePassed           bool `json:"gatePassed"`
	FrozenInArtDirection bool `json:"frozenInArtDirection"`
	// Layer 1a: Planning multimodal attachment delivery (M4.5-A)
	PlanningAttachmentPrepared bool   `json:"planningAttachmentPrepared,omitempty"`
	SentToPlanningModel        bool   `json:"sentToPlanningModel,omitempty"`
	PlanningProviderResponded  bool   `json:"planningProviderResponded,omitempty"`
	AttachedToPlanningModel    bool   `json:"attachedToPlanningModel,omitempty"`
	PlanningAttachedProtocol   string `json:"planningAttachedProtocol,omitempty"`
	PlanningAttachedBytes      int    `json:"planningAttachedBytes,omitempty"`
	// Layer 1b: Implementing multimodal attachment delivery
	AttachmentPrepared   bool   `json:"attachmentPrepared"`
	SentToTextModel      bool   `json:"sentToTextModel"`
	ProviderResponded    bool   `json:"providerResponded"`
	AttachedToTextModel  bool   `json:"attachedToTextModel"`
	FinalCandidateSource string `json:"finalCandidateSource,omitempty"` // implementing | technical_recovery_without_styleframe | failed
	AttachedImageCount   int    `json:"attachedImageCount"`
	AttachedProtocol     string `json:"attachedProtocol,omitempty"`
	AttachedBytes        int    `json:"attachedBytes,omitempty"`
	// Layer 2: Structured VisualStyleContract validity & consumption in Implementing (M4.5-A)
	StyleframeContractValid                    bool     `json:"styleframeContractValid,omitempty"`
	StyleframeContractInjectedIntoImplementing bool     `json:"styleframeContractInjectedIntoImplementing,omitempty"`
	StyleframeContractErrors                   []string `json:"styleframeContractErrors,omitempty"`
	// Layer 3: Static consistency check ONLY (explicitly NOT perceptual fidelity or art quality)
	// Always reflects the FINAL selected candidate HTML; InitialDraftPaletteMatchedCount preserves
	// the discarded Implementing draft count when Technical Recovery replaces the candidate (P1-24).
	StaticConsistencyChecked         bool                                 `json:"staticConsistencyChecked,omitempty"`
	StaticConsistencyCandidateSource string                               `json:"staticConsistencyCandidateSource,omitempty"` // implementing | technical_recovery_without_styleframe
	StaticPaletteMatchedCount        int                                  `json:"staticPaletteMatchedCount,omitempty"`
	StaticPaletteTotalCount          int                                  `json:"staticPaletteTotalCount,omitempty"`
	InitialDraftPaletteMatchedCount  *int                                 `json:"initialDraftPaletteMatchedCount,omitempty"`
	StaticConsistencyNote            string                               `json:"staticConsistencyNote,omitempty"`
	ReusedExistingStyleframe         bool                                 `json:"reusedExistingStyleframe,omitempty"`
	ReusedFromAssetID                string                               `json:"reusedFromAssetId,omitempty"`
	ReuseRefPinned                   bool                                 `json:"reuseRefPinned,omitempty"`
	DerivedAttachmentUsed            bool                                 `json:"derivedAttachmentUsed,omitempty"`
	DerivedAttachmentSHA256          string                               `json:"derivedAttachmentSha256,omitempty"`
	DerivedAttachmentMime            string                               `json:"derivedAttachmentMime,omitempty"`
	DerivedAttachmentWidth           int                                  `json:"derivedAttachmentWidth,omitempty"`
	DerivedAttachmentHeight          int                                  `json:"derivedAttachmentHeight,omitempty"`
	DerivedAttachmentBytes           int                                  `json:"derivedAttachmentBytes,omitempty"`
	DerivedAttachment                *StyleframeDerivedAttachmentEvidence `json:"derivedAttachment,omitempty"`
	AssetID                          string                               `json:"assetId,omitempty"`
	AssetSHA256                      string                               `json:"assetSha256,omitempty"`
	UsageClass                       string                               `json:"usageClass,omitempty"` // always reference_only
	TargetAspectRatio                string                               `json:"targetAspectRatio,omitempty"`
	RequestedSize                    string                               `json:"requestedSize,omitempty"`
	ActualWidth                      int                                  `json:"actualWidth,omitempty"`
	ActualHeight                     int                                  `json:"actualHeight,omitempty"`
	ActualAspectRatio                string                               `json:"actualAspectRatio,omitempty"`
	AspectRatioMatched               bool                                 `json:"aspectRatioMatched"`
	AspectDegradationNote            string                               `json:"aspectDegradationNote,omitempty"`
	ArtDirectionHash                 string                               `json:"artDirectionHash,omitempty"`
	DegradedReason                   string                               `json:"degradedReason,omitempty"`
	HumanQualityImproved             string                               `json:"humanQualityImproved"` // always "not_evaluated" in offline M3/M4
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
	PlannedInSpec              bool     `json:"plannedInSpec"`
	ReconciledIntoSpec         bool     `json:"reconciledIntoSpec"`
	BoundInHTML                bool     `json:"boundInHtml"`             // true ONLY if THIS run's newly generated Q7-B asset is statically bound in HTML
	EditableImageLayerReady    bool     `json:"editableImageLayerReady"` // true ONLY if THIS run's production asset is uniquely bound in BOTH MotionSpec 2.0 and HTML with verified replace_asset
	EditableImageLayerObjectID string   `json:"editableImageLayerObjectId,omitempty"`
	ReconciliationDegradedNote string   `json:"reconciliationDegradedNote,omitempty"`
	MaterializedInSandbox      string   `json:"materializedInSandbox"`      // filled by browser E2E; "not_evaluated_backend" on server
	LoadedAndAnimatedInRuntime string   `json:"loadedAndAnimatedInRuntime"` // filled by browser E2E; "not_evaluated_backend" on server
	ExportedInMP4              string   `json:"exportedInMp4"`              // filled by browser E2E; "not_evaluated_backend" on server
	ModelReturned              string   `json:"modelReturned,omitempty"`
	RequestedSize              string   `json:"requestedSize,omitempty"`
	ActualWidth                int      `json:"actualWidth,omitempty"`
	ActualHeight               int      `json:"actualHeight,omitempty"`
	MimeType                   string   `json:"mimeType,omitempty"`
	SizeBytes                  int64    `json:"sizeBytes,omitempty"`
	SpecMismatches             []string `json:"specMismatches,omitempty"`
	AssetIDs                   []string `json:"assetIds,omitempty"`
	GeneratedAssetIDs          []string `json:"generatedAssetIds,omitempty"`
	UserProvidedAssetIDs       []string `json:"userProvidedAssetIds,omitempty"`
	BoundGeneratedAssetIDs     []string `json:"boundGeneratedAssetIds,omitempty"`
	BoundUserAssetIDs          []string `json:"boundUserAssetIds,omitempty"`
	UnusedGeneratedAssetIDs    []string `json:"unusedGeneratedAssetIds,omitempty"`
	// M4.5-B: Vision-aware production asset planning, choreography contract, & 3D boundary honesty
	PlanningAssetsAttachedCount                  int                                   `json:"planningAssetsAttachedCount,omitempty"`
	PlanningAssetsAttachedBytes                  int                                   `json:"planningAssetsAttachedBytes,omitempty"`
	SentToPlanningModel                          bool                                  `json:"sentToPlanningModel,omitempty"`
	PlanningProviderResponded                    bool                                  `json:"planningProviderResponded,omitempty"`
	AttachedToPlanningModel                      bool                                  `json:"attachedToPlanningModel,omitempty"`
	ImplementingAssetsAttachedCount              int                                   `json:"implementingAssetsAttachedCount,omitempty"`
	ImplementingAssetsAttachedBytes              int                                   `json:"implementingAssetsAttachedBytes,omitempty"`
	SentToImplementingModel                      bool                                  `json:"sentToImplementingModel,omitempty"`
	ImplementingProviderResponded                bool                                  `json:"implementingProviderResponded,omitempty"`
	AttachedToImplementingModel                  bool                                  `json:"attachedToImplementingModel,omitempty"`
	ChoreographyContractValid                    bool                                  `json:"choreographyContractValid,omitempty"`
	ChoreographyContractInjectedIntoImplementing bool                                  `json:"choreographyContractInjectedIntoImplementing,omitempty"`
	ChoreographyContractErrors                   []string                              `json:"choreographyContractErrors,omitempty"`
	SingleRasterMultiObjectRejected              bool                                  `json:"singleRasterMultiObjectRejected,omitempty"`
	FinalChoreographyVerified                    bool                                  `json:"finalChoreographyVerified,omitempty"`
	FinalChoreographyCandidateSource             string                                `json:"finalChoreographyCandidateSource,omitempty"` // implementing | technical_recovery | failed
	FinalChoreographyErrors                      []string                              `json:"finalChoreographyErrors,omitempty"`
	AttachmentProvenance                         []ProductionAssetAttachmentProvenance `json:"attachmentProvenance,omitempty"`
	RequiresTrue3D                               bool                                  `json:"requiresTrue3d,omitempty"`
	ThreeDSuitabilityNote                        string                                `json:"threeDSuitabilityNote,omitempty"`
	DegradedReason                               string                                `json:"degradedReason,omitempty"`
	HumanQualityImproved                         string                                `json:"humanQualityImproved"` // always "not_evaluated" in offline M3/M4/M4.5-B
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

// BuildPlanningAuthorizedAssetManifestBlock formats the server-authoritative production asset
// contract for the Planning prompt (P0-11) so the Planner explicitly registers image_layer objects
// with matching Object IDs, Asset IDs, lifecycles, and editable capabilities in MotionSpec 2.0.
// Strictly filters out reference_only and non-authorized entries.
func BuildPlanningAuthorizedAssetManifestBlock(manifest []spec.MotionAssetManifestEntry) string {
	var lines []string
	for _, entry := range manifest {
		if !entry.AuthorizedForProduction || entry.UsageClass != "production_asset" {
			continue
		}
		lines = append(lines, fmt.Sprintf(
			"- objectId=%q assetId=%q usageClass=%q originKind=%q mime=%q actualSize=%dx%d hasAlpha=%v sha256=%q label=%q",
			entry.ObjectID, entry.AssetID, entry.UsageClass, entry.OriginKind, entry.MimeType,
			entry.Width, entry.Height, entry.HasAlpha, entry.SHA256, entry.Label,
		))
	}
	if len(lines) == 0 {
		return ""
	}
	return "AUTHORIZED PRODUCTION ASSETS FOR PLANNING (SERVER-AUTHORITATIVE CONTRACT):\n" +
		"When using any authorized production asset below, you MUST declare it in the target scene's `objects[]` array with:\n" +
		"  - `id`: exact `objectId` from the manifest (never invent or rename it)\n" +
		"  - `renderKind`: \"image_layer\"\n" +
		"  - `lifecycle`: [scene.start, scene.end] (or valid sub-range within the scene)\n" +
		"  - `editableProps`: [\"position\", \"scale\", \"visibility\", \"zIndex\", \"replace_asset\", \"set_image_frame\"]\n" +
		"  - `assetBinding`: { \"assetId\": \"<assetId>\", \"usageClass\": \"production_asset\", \"originKind\": \"<originKind>\", \"sha256\": \"<sha256>\", \"width\": <W>, \"height\": <H>, \"internalPixelsEditable\": false }\n" +
		"Rules: NEVER reference `reference_only` assets as production objects, NEVER invent unauthorized asset IDs, and keep all typography/charts/labels procedural HTML/SVG.\n" +
		strings.Join(lines, "\n")
}

// ProductionAssetReconcileResult captures deterministic reconciliation between MotionSpec 2.0,
// the server-authoritative AssetManifest, and actual bound HTML <img> elements (P0-11, P0-14).
type ProductionAssetReconcileResult struct {
	PlannedInSpec             bool
	ReconciledIntoSpec        bool
	DeclaredByPlannerAssetIDs []string
	VerifiedPlannedAssetIDs   []string
	ReconciledAssetIDs        []string
	ReconciledObjectIDs       []string
	DegradedNotes             []string
	Mismatches                []string
}

// ReconcileProductionAssetObjects validates MotionSpec 2.0 image_layer bindings against the
// server-authoritative AssetManifest and actual HTML DOM (P0-11, P0-14).
//   - Already-declared Spec objects are verified against actual HTML <img> bindings (Spec-only is never enough).
//   - Conservatively reconciles an omitted production asset ONLY when all trusted-contract invariants hold
//     (authorized production_asset, explicit ObjectID, unique HTML <img> matching data-cv-obj + data-cv-asset-id + src
//     inside a declared data-cv-scene), granting ONLY the deterministically verifiable image-layer props
//     (["replace_asset", "set_image_frame"]) and recording degraded lifecycle/capability notes pending runtime verify.
//   - Never promotes reference_only assets and never fabricates objects from arbitrary <img> tags.
func ReconcileProductionAssetObjects(s *spec.MotionSpec, htmlStr string, manifest []spec.MotionAssetManifestEntry) ProductionAssetReconcileResult {
	var res ProductionAssetReconcileResult
	if s == nil || len(manifest) == 0 {
		return res
	}

	authByAssetID := make(map[string]spec.MotionAssetManifestEntry)
	manifestByAssetID := make(map[string]spec.MotionAssetManifestEntry)
	for _, entry := range manifest {
		if entry.AssetID != "" {
			manifestByAssetID[entry.AssetID] = entry
		}
		if entry.AuthorizedForProduction && entry.UsageClass == "production_asset" {
			authByAssetID[entry.AssetID] = entry
		}
	}

	// Parse HTML DOM first so BOTH declared objects and omitted objects are checked against real DOM bindings (P0-14).
	type imgBinding struct {
		objID   string
		assetID string
		src     string
		sceneID string
	}
	var htmlImgs []imgBinding
	if doc, parseErr := xnethtml.Parse(strings.NewReader(htmlStr)); parseErr == nil {
		var walk func(n *xnethtml.Node, currentScene string)
		walk = func(n *xnethtml.Node, currentScene string) {
			if n == nil {
				return
			}
			nextScene := currentScene
			if n.Type == xnethtml.ElementNode {
				var objAttr, assetAttr, srcAttr, sceneAttr string
				for _, a := range n.Attr {
					switch a.Key {
					case "data-cv-scene":
						sceneAttr = strings.TrimSpace(a.Val)
					case "data-cv-obj":
						objAttr = strings.TrimSpace(a.Val)
					case "data-cv-asset-id":
						assetAttr = strings.TrimSpace(a.Val)
					case "src":
						srcAttr = strings.TrimSpace(a.Val)
					}
				}
				if sceneAttr != "" {
					nextScene = sceneAttr
				}
				if strings.EqualFold(n.Data, "img") && (objAttr != "" || assetAttr != "") {
					htmlImgs = append(htmlImgs, imgBinding{
						objID:   objAttr,
						assetID: assetAttr,
						src:     srcAttr,
						sceneID: nextScene,
					})
				}
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c, nextScene)
			}
		}
		walk(doc, "")
	}

	findUniqueHTMLBinding := func(objID, assetID, url string) ([]imgBinding, bool) {
		var matched []imgBinding
		for _, im := range htmlImgs {
			if im.objID == objID && im.assetID == assetID && im.src == url {
				matched = append(matched, im)
			}
		}
		return matched, len(matched) == 1
	}

	declaredObjIDs := make(map[string]int)
	declaredAssetSet := make(map[string]bool)
	sceneByID := make(map[string]int, len(s.Scenes))
	for si := range s.Scenes {
		sc := &s.Scenes[si]
		sceneByID[sc.ID] = si
		for oi := range sc.Objects {
			obj := &sc.Objects[oi]
			if obj.ID != "" {
				declaredObjIDs[obj.ID]++
				if declaredObjIDs[obj.ID] > 1 {
					res.Mismatches = append(res.Mismatches, fmt.Sprintf("duplicate objectId %q declared in MotionSpec", obj.ID))
				}
			}
			if obj.AssetBinding != nil && strings.TrimSpace(obj.AssetBinding.AssetID) != "" {
				aid := strings.TrimSpace(obj.AssetBinding.AssetID)
				authEntry, ok := authByAssetID[aid]
				if !ok {
					if mEntry, exists := manifestByAssetID[aid]; exists && mEntry.UsageClass == "reference_only" {
						res.Mismatches = append(res.Mismatches, fmt.Sprintf("object %q references reference_only asset %q; production promotion forbidden", obj.ID, aid))
					} else {
						res.Mismatches = append(res.Mismatches, fmt.Sprintf("object %q references unauthorized asset %q", obj.ID, aid))
					}
					continue
				}
				if authEntry.ObjectID != "" && obj.ID != authEntry.ObjectID {
					res.Mismatches = append(res.Mismatches, fmt.Sprintf("object %q binds asset %q whose authoritative objectId is %q", obj.ID, aid, authEntry.ObjectID))
				}
				if strings.EqualFold(obj.RenderKind, "image_layer") {
					if !declaredAssetSet[aid] {
						declaredAssetSet[aid] = true
						res.DeclaredByPlannerAssetIDs = append(res.DeclaredByPlannerAssetIDs, aid)
					}
					// P0-14: Verify that the declared Spec object actually matches a unique DOM <img> inside its declared scene.
					matched, isUnique := findUniqueHTMLBinding(obj.ID, aid, authEntry.URL)
					if !isUnique {
						res.Mismatches = append(res.Mismatches, fmt.Sprintf("declared image_layer %q (asset %q) matched %d HTML <img> elements (expected 1)", obj.ID, aid, len(matched)))
					} else if matched[0].sceneID != "" && matched[0].sceneID != sc.ID {
						res.Mismatches = append(res.Mismatches, fmt.Sprintf("declared image_layer %q belongs to scene %q in Spec but resides in scene %q in HTML", obj.ID, sc.ID, matched[0].sceneID))
					} else {
						res.VerifiedPlannedAssetIDs = append(res.VerifiedPlannedAssetIDs, aid)
					}
				}
			}
		}
	}
	res.PlannedInSpec = len(res.VerifiedPlannedAssetIDs) > 0

	for _, entry := range manifest {
		if !entry.AuthorizedForProduction || entry.UsageClass != "production_asset" {
			continue
		}
		if declaredAssetSet[entry.AssetID] {
			continue
		}
		if entry.ObjectID == "" {
			res.Mismatches = append(res.Mismatches, fmt.Sprintf("production asset %q has no authoritative objectId; skipped reconciliation", entry.AssetID))
			continue
		}
		if declaredObjIDs[entry.ObjectID] > 0 {
			res.Mismatches = append(res.Mismatches, fmt.Sprintf("objectId %q already declared in Spec without binding to asset %q", entry.ObjectID, entry.AssetID))
			continue
		}
		matched, isUnique := findUniqueHTMLBinding(entry.ObjectID, entry.AssetID, entry.URL)
		if len(matched) == 0 {
			continue // asset unused or bound inconsistently
		}
		if !isUnique {
			res.Mismatches = append(res.Mismatches, fmt.Sprintf("multiple <img> nodes (%d) match objectId %q / assetId %q; ambiguous reconciliation refused", len(matched), entry.ObjectID, entry.AssetID))
			continue
		}
		targetSceneID := matched[0].sceneID
		si, sceneExists := sceneByID[targetSceneID]
		if !sceneExists {
			res.Mismatches = append(res.Mismatches, fmt.Sprintf("bound <img> %q resides in undeclared scene %q; reconciliation refused", entry.ObjectID, targetSceneID))
			continue
		}
		sc := &s.Scenes[si]
		if sc.End <= sc.Start {
			res.Mismatches = append(res.Mismatches, fmt.Sprintf("scene %q has invalid lifecycle [%.2f, %.2f]; reconciliation refused", sc.ID, sc.Start, sc.End))
			continue
		}
		label := strings.TrimSpace(entry.Label)
		if label == "" {
			label = "Authorized Production Asset"
		}
		// P0-14: Do NOT fabricate unproven position/scale/visibility/zIndex capabilities when Planner omitted the object.
		// Grant ONLY deterministically verifiable image-layer props and record degraded lifecycle/capability note pending runtime verify.
		sc.Objects = append(sc.Objects, spec.SceneObject{
			ID:             entry.ObjectID,
			Label:          label,
			Role:           "hero_subject",
			RenderKind:     "image_layer",
			CapabilityTier: "image_layer",
			Lifecycle:      [2]float64{sc.Start, sc.End},
			EditableProps:  []string{"replace_asset", "set_image_frame"},
			AssetBinding: &spec.ObjectAssetBinding{
				AssetID:                entry.AssetID,
				AssetSHA256:            entry.SHA256,
				URL:                    entry.URL,
				MimeType:               entry.MimeType,
				UsageClass:             entry.UsageClass,
				OriginKind:             entry.OriginKind,
				LayerKind:              "html_img",
				Width:                  entry.Width,
				Height:                 entry.Height,
				HasAlpha:               entry.HasAlpha,
				InternalPixelsEditable: false,
			},
		})
		declaredObjIDs[entry.ObjectID] = 1
		declaredAssetSet[entry.AssetID] = true
		res.ReconciledIntoSpec = true
		res.ReconciledAssetIDs = append(res.ReconciledAssetIDs, entry.AssetID)
		res.ReconciledObjectIDs = append(res.ReconciledObjectIDs, entry.ObjectID)
		res.DegradedNotes = append(res.DegradedNotes, fmt.Sprintf(
			"reconciled %q in scene %q with conservative props [replace_asset, set_image_frame] only; scene-span lifecycle [%.2f,%.2f] pending runtime verification",
			entry.ObjectID, sc.ID, sc.Start, sc.End,
		))
	}
	return res
}

const (
	// StyleframeMaxSourceBytes enforces the same 8 MiB ceiling as asset admission.
	StyleframeMaxSourceBytes = 8 * 1024 * 1024
	// StyleframeMaxDirectBytes triggers conditional high-quality JPEG downsampling only for oversized
	// raw styleframe attachments (>1.2 MiB) so small/crisp images remain untouched.
	StyleframeMaxDirectBytes = 1200 * 1024
	// StyleframeMaxEdgePx bounds the longest dimension of derived vision attachments while preserving
	// layout, lighting, color, and readable details.
	StyleframeMaxEdgePx = 1280
)

// PrepareStyleframeAttachment validates raw styleframe bytes (rejecting corrupt/undecodable/oversized/unsupported
// inputs per P1-23) and conditionally downsamples oversized reference_only styleframes using Go stdlib only.
// Returns the validated bytes to attach, real MIME, dimensions, whether a derived copy was produced, SHA-256, or error.
func PrepareStyleframeAttachment(rawBytes []byte, _ string) (outBytes []byte, outMime string, outW, outH int, derived bool, outSHA string, err error) {
	if len(rawBytes) == 0 {
		return nil, "", 0, 0, false, "", fmt.Errorf("styleframe bytes are empty")
	}
	if len(rawBytes) > StyleframeMaxSourceBytes {
		return nil, "", 0, 0, false, "", fmt.Errorf("styleframe size %d exceeds %d byte limit", len(rawBytes), StyleframeMaxSourceBytes)
	}
	detectedMime := http.DetectContentType(rawBytes)
	if detectedMime != "image/png" && detectedMime != "image/jpeg" {
		return nil, "", 0, 0, false, "", fmt.Errorf("unsupported styleframe MIME %q (only PNG/JPEG allowed)", detectedMime)
	}
	img, _, decErr := image.Decode(bytes.NewReader(rawBytes))
	if decErr != nil {
		return nil, "", 0, 0, false, "", fmt.Errorf("corrupt or undecodable styleframe image: %w", decErr)
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, "", 0, 0, false, "", fmt.Errorf("invalid styleframe dimensions %dx%d", w, h)
	}
	origSum := sha256.Sum256(rawBytes)
	origSHA := hex.EncodeToString(origSum[:])
	if len(rawBytes) <= StyleframeMaxDirectBytes && w <= StyleframeMaxEdgePx && h <= StyleframeMaxEdgePx {
		return rawBytes, detectedMime, w, h, false, origSHA, nil
	}

	targetW, targetH := w, h
	if w > StyleframeMaxEdgePx || h > StyleframeMaxEdgePx {
		if w >= h {
			targetW = StyleframeMaxEdgePx
			targetH = int(math.Round(float64(h) * float64(StyleframeMaxEdgePx) / float64(w)))
		} else {
			targetH = StyleframeMaxEdgePx
			targetW = int(math.Round(float64(w) * float64(StyleframeMaxEdgePx) / float64(h)))
		}
		if targetW < 1 {
			targetW = 1
		}
		if targetH < 1 {
			targetH = 1
		}
	}

	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	for dy := 0; dy < targetH; dy++ {
		sy := b.Min.Y + int(float64(dy)*float64(h)/float64(targetH))
		if sy >= b.Max.Y {
			sy = b.Max.Y - 1
		}
		for dx := 0; dx < targetW; dx++ {
			sx := b.Min.X + int(float64(dx)*float64(w)/float64(targetW))
			if sx >= b.Max.X {
				sx = b.Max.X - 1
			}
			r, g, bl, a := img.At(sx, sy).RGBA()
			// Composite against dark neutral studio canvas if alpha < opaque.
			if a < 0xffff {
				alpha := float64(a) / 65535.0
				r = uint32(float64(r)*alpha + 15.0*257.0*(1.0-alpha))
				g = uint32(float64(g)*alpha + 23.0*257.0*(1.0-alpha))
				bl = uint32(float64(bl)*alpha + 42.0*257.0*(1.0-alpha))
			}
			dst.SetRGBA(dx, dy, color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(bl >> 8), A: 255})
		}
	}

	var buf bytes.Buffer
	if encErr := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 90}); encErr != nil {
		return nil, "", 0, 0, false, "", fmt.Errorf("encode derived styleframe jpeg: %w", encErr)
	}
	derivedBytes := buf.Bytes()
	if len(derivedBytes) == 0 || len(derivedBytes) >= len(rawBytes) {
		return rawBytes, detectedMime, w, h, false, origSHA, nil
	}
	if http.DetectContentType(derivedBytes) != "image/jpeg" {
		return nil, "", 0, 0, false, "", fmt.Errorf("derived styleframe failed MIME verification")
	}
	dSum := sha256.Sum256(derivedBytes)
	return derivedBytes, "image/jpeg", targetW, targetH, true, hex.EncodeToString(dSum[:]), nil
}

// MergeVisualStyleContractIntoArtDirection freezes a validated Planner-derived VisualStyleContract
// into FrozenArtDirection, linking the original styleframe Asset ID, SHA-256, and Revision ID.
// Returns a new FrozenArtDirection copy with recomputed deterministic Hash.
func MergeVisualStyleContractIntoArtDirection(
	base *FrozenArtDirection,
	contract *spec.VisualStyleContract,
	assetID string,
	sha256Hex string,
	revisionID string,
) *FrozenArtDirection {
	var merged FrozenArtDirection
	if base != nil {
		merged = *base
	} else {
		merged = FrozenArtDirection{
			Version:           1,
			SourceCandidateID: "q7-native-styleframe",
		}
	}
	if contract != nil {
		cp := *contract
		if assetID != "" {
			cp.SourceStyleframeAssetID = assetID
		}
		if sha256Hex != "" {
			cp.SourceStyleframeSHA256 = sha256Hex
		}
		merged.VisualStyleContract = &cp
		if len(cp.Palette) > 0 {
			roles := make([]PaletteRole, 0, len(cp.Palette))
			for _, p := range cp.Palette {
				roles = append(roles, PaletteRole{
					Role: strings.TrimSpace(p.Role),
					Hex:  strings.TrimSpace(p.Hex),
				})
			}
			merged.Palette = roles
		}
		if strings.TrimSpace(cp.Composition) != "" {
			merged.Composition.FocalZone = strings.TrimSpace(cp.Composition)
		}
		if strings.TrimSpace(cp.NegativeSpace) != "" {
			merged.Composition.TextAndLabelZones = strings.TrimSpace(cp.NegativeSpace)
		}
		if strings.TrimSpace(cp.TypographyHierarchy) != "" {
			merged.Typography.ScaleHierarchy = strings.TrimSpace(cp.TypographyHierarchy)
		}
	}
	if assetID != "" {
		merged.SourceStyleframeAssetID = assetID
	}
	if sha256Hex != "" {
		merged.SourceStyleframeSHA256 = sha256Hex
	}
	if revisionID != "" {
		merged.RevisionID = revisionID
	}
	merged.Hash = merged.ComputeHash()
	return &merged
}

// EvaluateStyleframeStaticConsistency performs a lightweight static hex overlap check between
// generated HTML and a validated VisualStyleContract (Layer 3 evidence ONLY).
// Explicitly notes that static hex matching is NOT perceptual fidelity or human art quality.
func EvaluateStyleframeStaticConsistency(html string, contract *spec.VisualStyleContract) (matched, total int, note string) {
	if contract == nil || len(contract.Palette) == 0 {
		return 0, 0, "no_valid_styleframe_contract"
	}
	lowerHTML := strings.ToLower(html)
	seen := make(map[string]bool, len(contract.Palette))
	for _, p := range contract.Palette {
		hex := strings.ToLower(strings.TrimSpace(p.Hex))
		if hex == "" || seen[hex] {
			continue
		}
		seen[hex] = true
		total++
		if strings.Contains(lowerHTML, hex) {
			matched++
		}
	}
	return matched, total, "static_hex_overlap_only_not_perceptual_fidelity"
}

// MaxProductionAssetVisionAttachments caps how many production_asset previews are attached
// to Planning/Implementing vision calls to control payload size and input token cost (M4.5-B).
const MaxProductionAssetVisionAttachments = 2

// MaxTotalProductionAssetAttachmentBytes caps total derived preview bytes across all
// production_asset vision attachments in a single stage (P1-27).
const MaxTotalProductionAssetAttachmentBytes = 4 * 1024 * 1024

// VerifyFinalAssetChoreography verifies a MotionSpec's AssetChoreographyContract against the
// ACTUAL FINAL HTML candidate, final MotionSpec, and server-authoritative AssetManifest (P0-19).
// Strictly separates "Planning contract was valid" from "Final candidate actually honors choreography".
func VerifyFinalAssetChoreography(s *spec.MotionSpec, rawHTML string, authorized []spec.MotionAssetManifestEntry) (bool, []string) {
	if s == nil || s.AssetChoreography == nil {
		return false, nil
	}
	errs, _ := spec.ValidateAssetChoreography(s, authorized)
	doc, parseErr := xnethtml.Parse(strings.NewReader(rawHTML))
	if parseErr != nil {
		errs = append(errs, "final HTML parse failed: "+parseErr.Error())
		return false, errs
	}

	type domObjInfo struct {
		tag     string
		assetID string
		count   int
	}
	domByObj := make(map[string]*domObjInfo)
	var walk func(*xnethtml.Node)
	walk = func(n *xnethtml.Node) {
		if n.Type == xnethtml.ElementNode {
			var objID, assetID string
			for _, a := range n.Attr {
				switch strings.ToLower(a.Key) {
				case "data-cv-obj":
					objID = strings.TrimSpace(a.Val)
				case "data-cv-asset-id":
					assetID = strings.TrimSpace(a.Val)
				}
			}
			if objID != "" {
				info := domByObj[objID]
				if info == nil {
					info = &domObjInfo{tag: strings.ToLower(n.Data), assetID: assetID}
					domByObj[objID] = info
				}
				info.count++
				if assetID != "" && info.assetID == "" {
					info.assetID = assetID
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	for i, it := range s.AssetChoreography.Items {
		oid := strings.TrimSpace(it.ObjectID)
		aid := strings.TrimSpace(it.AssetID)
		info := domByObj[oid]
		if info == nil {
			errs = append(errs, fmt.Sprintf("final HTML missing choreography objectId %q", oid))
		} else {
			if info.tag != "img" && info.tag != "image" {
				errs = append(errs, fmt.Sprintf("final HTML objectId %q is <%s>, expected <img> or <image>", oid, info.tag))
			}
			if info.assetID != aid {
				errs = append(errs, fmt.Sprintf("final HTML objectId %q data-cv-asset-id=%q does not match choreography assetId=%q", oid, info.assetID, aid))
			}
		}
		for _, cid := range it.ProceduralCompanionIDs {
			cid = strings.TrimSpace(cid)
			if cid == "" {
				continue
			}
			cInfo := domByObj[cid]
			if cInfo == nil {
				errs = append(errs, fmt.Sprintf("final HTML missing procedural companion %q for items[%d]", cid, i))
			} else if (cInfo.tag == "img" || cInfo.tag == "image") && cInfo.assetID != "" {
				errs = append(errs, fmt.Sprintf("final HTML procedural companion %q is a bound raster <%s> (assetId=%q)", cid, cInfo.tag, cInfo.assetID))
			}
		}
	}
	return len(errs) == 0, errs
}

// EvaluateTrue3DSuitability provides a lightweight heuristic advisory for prompts asking for
// multi-angle 3D rotation or exploded internal hardware structure where 2D raster bitmaps hit
// a physical ceiling (reserved for future M4.5-C1 Three.js slice / M4.5-C2 optional external Blender GLB/glTF).
func EvaluateTrue3DSuitability(prompt string) (bool, string) {
	lower := strings.ToLower(strings.TrimSpace(prompt))
	if lower == "" {
		return false, ""
	}
	cn3D := []string{"爆炸图", "内部结构", "拆解", "360度", "360°", "多角度旋转", "三维建模", "三维展示", "立体拆解"}
	for _, kw := range cn3D {
		if strings.Contains(lower, kw) {
			return true, fmt.Sprintf("heuristic advisory: prompt mentions true-3D rotation or internal cutaway (%s); 2D raster bitmaps cannot provide rotatable 3D internal geometry — reserved for future M4.5-C1 (Three.js slice) / M4.5-C2 (optional external Blender GLB/glTF)", kw)
		}
	}
	en3D := []string{"exploded view", "internal structure", "360 rotation", "360-degree", "3d model", "turntable", "cutaway"}
	for _, kw := range en3D {
		if strings.Contains(lower, kw) {
			return true, fmt.Sprintf("heuristic advisory: prompt mentions true-3D rotation or internal cutaway (%s); 2D raster bitmaps cannot provide rotatable 3D internal geometry — reserved for future M4.5-C1 (Three.js slice) / M4.5-C2 (optional external Blender GLB/glTF)", kw)
		}
	}
	return false, ""
}

// BuildThreeHybridPlanningContract returns the concise, model-readable 3D Planning contract injected
// ONLY when Q7 enableThreeHybrid is explicitly enabled (P0-23, 0 extra LLM calls).
func BuildThreeHybridPlanningContract() string {
	return "\n\nTHREE.JS HYBRID 3D PLANNING CONTRACT (Q7 M4.5-C1 — opt-in enabled):\n" +
		"- For true 3D product teardowns, exploded assemblies, or perspective camera orbits, set scene `engine` to `\"three-hybrid\"`.\n" +
		"- Declare each independent 3D part in `scenes[].objects` with a stable `id`, `renderKind: \"three_object\"`, explicit `lifecycle: [startSec, endSec]`, and `editableProps: [\"set_three_part\", \"visibility\"]`.\n" +
		"- Pair 3D parts with crisp 2D HTML/SVG HUD titles and callout labels (`renderKind: \"html\"` or `\"svg\"`) synchronized via 3D-to-2D projection.\n" +
		"- Never rely on external CDNs, arbitrary remote model downloads, or uncontrollable independent requestAnimationFrame loops."
}

// BuildThreeHybridImplementingContract returns the concise, model-readable 3D Implementing contract
// injected ONLY when Q7 enableThreeHybrid is explicitly enabled (P0-23, 0 extra LLM calls).
func BuildThreeHybridImplementingContract() string {
	return "\n\nTHREE.JS HYBRID 3D IMPLEMENTING CONTRACT (Q7 M4.5-C1 — opt-in enabled):\n" +
		"- Load ONLY official local Three.js scripts: `<script src=\"/motion/vendor/three/three.min.js\"></script>` and `<script src=\"/motion/canvloom-three-bridge.js\"></script>`.\n" +
		"- Create the WebGL2 stage via `const stage = window.CanvloomThree.createStage('#three-mount', { width, height, fov })`; if `!stage || !stage.available`, abort 3D setup cleanly without faking a static image.\n" +
		"- Register every MotionSpec `three_object` part with matching stable ID via `stage.registerPart(id, obj3d, { explodeOffset: [x,y,z], lifecycle: [start,end] })` and emit a matching declarative registry marker `<span data-cv-obj=\"<id>\" data-cv-three-part=\"true\"></span>`.\n" +
		"- Bind all 3D motion, camera orbit/dolly, and HTML/SVG HUD 3D-to-2D `stage.projectToScreen(id)` updates exclusively to the single GSAP global timeline via `stage.bindToTimeline(tl, durationSec, frameFn)`.\n" +
		"- STRICT RULES: NEVER create an independent `requestAnimationFrame` render loop; NEVER load external CDN scripts or remote assets; keep StrictCSP and `sandbox=\"allow-scripts\"` intact."
}

// BuildAuthorizedGLBAssetsContract produces a concise structured contract describing server-authorized
// multi-part GLB 2.0 3D assemblies for existing Planning & Implementing prompts (P0-27, 0 extra LLM calls).
func BuildAuthorizedGLBAssetsContract(assets []spec.MotionAssetManifestEntry) string {
	var glbLines []string
	for _, a := range assets {
		if !a.AuthorizedForProduction || a.UsageClass != "production_asset" {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(a.MimeType), "model/gltf-binary") {
			continue
		}
		nodes := strings.Join(a.PartNodeNames, ", ")
		if nodes == "" {
			nodes = "(no named nodes)"
		}
		glbLines = append(glbLines, fmt.Sprintf("- assetId=%s | url=%s | sha256=%s | named3DParts=[%s]", a.AssetID, a.URL, a.SHA256, nodes))
	}
	if len(glbLines) == 0 {
		return ""
	}
	return "\n\nAUTHORIZED 3D GLB ASSEMBLY ASSETS (Q7 M4.5-C2 — multi-part 3D meshes, NOT single raster bitmaps):\n" +
		strings.Join(glbLines, "\n") + "\n" +
		"- Load `<script src=\"/motion/vendor/three/gltf-loader.min.js\"></script>` alongside Three.js and call `stage.loadGLBFromDataUrl(\"/api/v1/assets/<assetId>/content\", { '<partId>': { explodeOffset: [x,y,z], lifecycle: [start,end] } })`.\n" +
		"- Declare each independent named 3D part from `named3DParts` as a `renderKind: \"three_object\"` object in MotionSpec 2.0 (NEVER fabricate unauthorized asset IDs or hand-draw substitute primitives for an authorized GLB)."
}
