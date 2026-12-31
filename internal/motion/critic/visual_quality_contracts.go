package critic

import (
	"fmt"
	"math"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// SemanticAssetClass strictly classifies asset semantics & commercial readiness.
const (
	AssetClassPlaceholderGeometry = "placeholder_geometry"
	AssetClassTestAsset           = "test_asset"
	AssetClassReferenceOnly       = "reference_only"
	AssetClassProductionAsset     = "production_asset"
	AssetClassSemantic3DAsset     = "semantic_3d_asset"
	AssetClassCommercialReady     = "commercial_ready_asset"
)

// VisualQualityIssue is an explainable, structured diagnostic finding (never a bare boolean).
type VisualQualityIssue struct {
	Category          string    `json:"category"` // content_hollowness | subject_hierarchy | asset_semantics | typography_graphics_relation | motion_narrative | post_export_quality
	Code              string    `json:"code"`
	Severity          string    `json:"severity"` // info | warning | blocking_governance
	SceneID           string    `json:"sceneId,omitempty"`
	ObjectIDs         []string  `json:"objectIds,omitempty"`
	SampledTimestamps []float64 `json:"sampledTimestamps,omitempty"`
	MetricValue       string    `json:"metricValue,omitempty"`
	Reason            string    `json:"reason"`
	SuggestedAction   string    `json:"suggestedAction"`
	AutoRepairable    bool      `json:"autoRepairable"`
	FailClosed        bool      `json:"failClosed"`
	DiagnosticOnly    bool      `json:"diagnosticOnly"`
	AllowSafeDegrade  bool      `json:"allowSafeDegrade"`
}

// CompositionObjectBox represents a normalized [0,1] object bounding box at a sampled timestamp.
type CompositionObjectBox struct {
	ObjectID       string  `json:"objectId"`
	SceneID        string  `json:"sceneId,omitempty"`
	Role           string  `json:"role"` // hero_subject | headline | callout | decoration | background | product
	X              float64 `json:"x"`
	Y              float64 `json:"y"`
	Width          float64 `json:"width"`
	Height         float64 `json:"height"`
	Visible        bool    `json:"visible"`
	IsDecorative   bool    `json:"isDecorative"`
	IsText         bool    `json:"isText"`
	Text           string  `json:"text,omitempty"`
	ContrastRatio  float64 `json:"contrastRatio,omitempty"`
	SampledTimeSec float64 `json:"sampledTimeSec"`
}

// VisualMetricTrace links a computed diagnostic metric directly to its production source,
// scene, object, sampling timestamp, and explainable diagnostic reason.
type VisualMetricTrace struct {
	Metric         string  `json:"metric"`
	Value          string  `json:"value"`
	SceneID        string  `json:"sceneId,omitempty"`
	ObjectID       string  `json:"objectId,omitempty"`
	SampledTimeSec float64 `json:"sampledTimeSec"`
	Source         string  `json:"source"`
	Reason         string  `json:"reason"`
}

// CompositionQualityContract captures structured layout, density, hierarchy, and visibility diagnostics.
type CompositionQualityContract struct {
	HasPrimarySubject      bool                 `json:"hasPrimarySubject"`
	SubjectAreaRatio       float64              `json:"subjectAreaRatio"`
	VisualFocusCount       int                  `json:"visualFocusCount"`
	VisiblePrimaryCount    int                  `json:"visiblePrimaryCount"`
	TextBlockCount         int                  `json:"textBlockCount"`
	VisualElementAreaRatio float64              `json:"visualElementAreaRatio"`
	ContentDensity         float64              `json:"contentDensity"`
	LargeEmptyRegionRatio  float64              `json:"largeEmptyRegionRatio"`
	InterKeyframeInfoDelta float64              `json:"interKeyframeInfoDelta"`
	TextVisibility         string               `json:"textVisibility"` // visible | occluded | missing | out_of_safe_area
	ContrastStatus         string               `json:"contrastStatus"` // ok | low_contrast | unknown
	OverlapStatus          string               `json:"overlapStatus"`  // ok | text_occluded_by_graphic | text_occludes_subject
	SafeAreaStatus         string               `json:"safeAreaStatus"` // ok | out_of_safe_area
	SampledTimestamps      []float64            `json:"sampledTimestamps,omitempty"`
	MetricTraces           []VisualMetricTrace  `json:"metricTraces,omitempty"`
	Issues                 []VisualQualityIssue `json:"issues,omitempty"`
}

// SemanticAssetInput describes an asset candidate for zero-paid semantic & governance classification.
type SemanticAssetInput struct {
	AssetID                string   `json:"assetId"`
	FileName               string   `json:"fileName,omitempty"`
	MimeType               string   `json:"mimeType,omitempty"`
	Source                 string   `json:"source,omitempty"`
	UsageClass             string   `json:"usageClass,omitempty"`
	GovernancePresent      bool     `json:"governancePresent"`
	Verified               bool     `json:"verified"`
	RequestedForProduction bool     `json:"requestedForProduction"`
	IsGLB                  bool     `json:"isGlb"`
	GLBLoadedInRuntime     bool     `json:"glbLoadedInRuntime"`
	PrimitiveCount         int      `json:"primitiveCount,omitempty"`
	MaterialCount          int      `json:"materialCount,omitempty"`
	SemanticPartNames      []string `json:"semanticPartNames,omitempty"`
	GeometrySummary        string   `json:"geometrySummary,omitempty"` // e.g. "four_color_blocks", "single_cylinder", "simple_box"
}

// SemanticAssetEntry is the evaluated classification of a single asset.
type SemanticAssetEntry struct {
	AssetID                 string               `json:"assetId"`
	AssetClass              string               `json:"assetClass"`
	Source                  string               `json:"source,omitempty"`
	UsageClass              string               `json:"usageClass,omitempty"`
	GovernanceStatus        string               `json:"governanceStatus"` // verified | missing | unverified | forbidden_for_production
	Verified                bool                 `json:"verified"`
	EngineeringChainPassed  bool                 `json:"engineeringChainPassed"`
	VisualSemanticsPassed   bool                 `json:"visualSemanticsPassed"`
	AllowedInCommercialEval bool                 `json:"allowedInCommercialEval"`
	TestAssetOnly           bool                 `json:"testAssetOnly"`
	AuthorizedForProduction bool                 `json:"authorizedForProduction"`
	ClassificationBasis     string               `json:"classificationBasis,omitempty"` // structured_governance_and_glb_metadata | heuristic_filename_or_provenance_hint
	HeuristicHintUsed       bool                 `json:"heuristicHintUsed,omitempty"`
	HeuristicHintNote       string               `json:"heuristicHintNote,omitempty"`
	Issues                  []VisualQualityIssue `json:"issues,omitempty"`
}

// SemanticAssetContract aggregates all evaluated assets and enforces placeholder/governance boundaries.
type SemanticAssetContract struct {
	Entries                 []SemanticAssetEntry `json:"entries"`
	HasPlaceholderGeometry  bool                 `json:"hasPlaceholderGeometry"`
	HasUnverifiedGovernance bool                 `json:"hasUnverifiedGovernance"`
	AllCommercialReady      bool                 `json:"allCommercialReady"`
	Issues                  []VisualQualityIssue `json:"issues,omitempty"`
}

// SceneNarrativeRecord captures per-scene narrative responsibilities.
type SceneNarrativeRecord struct {
	SceneID          string   `json:"sceneId"`
	Theme            string   `json:"theme"`
	PrimaryObjectIDs []string `json:"primaryObjectIds"`
	CopyRole         string   `json:"copyRole"`
	MotionRole       string   `json:"motionRole"`
	SceneRelation    string   `json:"sceneRelation,omitempty"`
	HasInfoDelta     bool     `json:"hasInfoDelta"`
}

// NarrativeCoverageContract evaluates whether scenes, text, and motion form coherent storytelling.
type NarrativeCoverageContract struct {
	Scenes              []SceneNarrativeRecord `json:"scenes"`
	ClosingTakeaway     string                 `json:"closingTakeaway,omitempty"`
	HasClosingTakeaway  bool                   `json:"hasClosingTakeaway"`
	DecorationOnly      bool                   `json:"decorationOnly"`
	TextSubjectMismatch bool                   `json:"textSubjectMismatch"`
	PositionOnlyChanges bool                   `json:"positionOnlyChanges"`
	Issues              []VisualQualityIssue   `json:"issues,omitempty"`
}

// ExportIntegrityContract unifies preview-to-export technical & geometric verification.
type ExportIntegrityContract struct {
	EvidenceStatus                string               `json:"evidenceStatus"` // verified_passed | verified_failed | not_run | evidence_unavailable
	MissingEvidenceFields         []string             `json:"missingEvidenceFields,omitempty"`
	LogicalCanvasWidth            int                  `json:"logicalCanvasWidth"`
	LogicalCanvasHeight           int                  `json:"logicalCanvasHeight"`
	ExportViewportWidth           int                  `json:"exportViewportWidth"`
	ExportViewportHeight          int                  `json:"exportViewportHeight"`
	SubjectBoundsStatus           string               `json:"subjectBoundsStatus"` // ok | clipped | missing | not_provided
	TextVisibilityStatus          string               `json:"textVisibilityStatus"`
	MultiTimestampSubjectPresence bool                 `json:"multiTimestampSubjectPresence"`
	NonBlankFrames                bool                 `json:"nonBlankFrames"`
	SvgSnapshotStatus             string               `json:"svgSnapshotStatus"`  // ok | sanitized_ok | failed | not_provided | not_run
	FfmpegDecodeStatus            string               `json:"ffmpegDecodeStatus"` // ok | failed | not_run | not_provided
	VideoDurationSec              float64              `json:"videoDurationSec"`
	ExpectedDurationSec           float64              `json:"expectedDurationSec"`
	VideoFrameCount               int                  `json:"videoFrameCount"`
	ExpectedMinFrames             int                  `json:"expectedMinFrames"`
	Passed                        bool                 `json:"passed"`
	Issues                        []VisualQualityIssue `json:"issues,omitempty"`
}

// RecipeImpactReport evaluates whether a Recipe shaped actual content structure or only surface decoration.
type RecipeImpactReport struct {
	RecipeID                 string   `json:"recipeId"`
	EnteredPlanning          bool     `json:"enteredPlanning"`
	EnteredImplementing      bool     `json:"enteredImplementing"`
	AffectedSubjectStructure bool     `json:"affectedSubjectStructure"`
	AffectedTextObjectLinks  bool     `json:"affectedTextObjectLinks"`
	AffectedSceneNarrative   bool     `json:"affectedSceneNarrative"`
	SurfaceOnly              bool     `json:"recipe_surface_only"`
	Summary                  string   `json:"summary"`
	Details                  []string `json:"details,omitempty"`
}

// VisualQualityDiagnosticReport is the opt-in, default-OFF diagnostic bundle attached to RunReport.
type VisualQualityDiagnosticReport struct {
	SchemaVersion     string                      `json:"schemaVersion"`
	DiagnosticOnly    bool                        `json:"diagnosticOnly"`
	DefaultPolicyKept string                      `json:"defaultPolicyKept"` // static_compatibility
	CollectionSources []string                    `json:"collectionSources,omitempty"`
	Composition       *CompositionQualityContract `json:"composition,omitempty"`
	SemanticAssets    *SemanticAssetContract      `json:"semanticAssets,omitempty"`
	NarrativeCoverage *NarrativeCoverageContract  `json:"narrativeCoverage,omitempty"`
	ExportIntegrity   *ExportIntegrityContract    `json:"exportIntegrity,omitempty"`
	RecipeImpact      *RecipeImpactReport         `json:"recipeImpact,omitempty"`
	MetricTraces      []VisualMetricTrace         `json:"metricTraces,omitempty"`
	DiagnosticScore   float64                     `json:"diagnosticScore"`
	ArtisticQuality   string                      `json:"artisticQuality"` // always "NOT_PROVEN" for automated zero-paid diagnostics
	Issues            []VisualQualityIssue        `json:"issues,omitempty"`
}

// VisualFallbackDecision records safe fallback / better-version preservation without mutating Static Compatibility.
type VisualFallbackDecision struct {
	SelectedRevisionID string   `json:"selectedRevisionId"`
	PreservedOriginal  bool     `json:"preservedOriginal"`
	AppliedLocalRepair bool     `json:"appliedLocalRepair"`
	DegradedReason     string   `json:"degradedReason,omitempty"`
	BeforeScore        float64  `json:"beforeScore"`
	AfterScore         float64  `json:"afterScore"`
	DiffNotes          []string `json:"diffNotes,omitempty"`
}

func boxIntersectionArea(a, b CompositionObjectBox) float64 {
	x1 := math.Max(a.X, b.X)
	y1 := math.Max(a.Y, b.Y)
	x2 := math.Min(a.X+a.Width, b.X+b.Width)
	y2 := math.Min(a.Y+a.Height, b.Y+b.Height)
	if x2 <= x1 || y2 <= y1 {
		return 0
	}
	return (x2 - x1) * (y2 - y1)
}

// EvaluateCompositionQuality computes zero-paid layout, density, overlap, contrast, and safe-area diagnostics.
func EvaluateCompositionQuality(boxes []CompositionObjectBox, keyframeInfoDelta float64) *CompositionQualityContract {
	out := &CompositionQualityContract{
		InterKeyframeInfoDelta: math.Round(keyframeInfoDelta*1000) / 1000,
		TextVisibility:         "visible",
		ContrastStatus:         "unknown",
		OverlapStatus:          "ok",
		SafeAreaStatus:         "ok",
	}

	tsSeen := map[float64]bool{}
	var subjects []CompositionObjectBox
	var texts []CompositionObjectBox
	var graphics []CompositionObjectBox
	totalVisualArea := 0.0
	subjectArea := 0.0
	minContrast := math.Inf(1)

	for _, b := range boxes {
		if !b.Visible {
			continue
		}
		if !tsSeen[b.SampledTimeSec] {
			tsSeen[b.SampledTimeSec] = true
			out.SampledTimestamps = append(out.SampledTimestamps, b.SampledTimeSec)
		}
		area := math.Max(0, b.Width) * math.Max(0, b.Height)
		totalVisualArea += area
		if b.ContrastRatio > 0 && b.ContrastRatio < minContrast {
			minContrast = b.ContrastRatio
		}
		roleL := strings.ToLower(strings.TrimSpace(b.Role))
		isPrimary := !b.IsDecorative && (roleL == "hero_subject" || roleL == "product" || roleL == "main" || roleL == "diagram_part")
		if isPrimary {
			subjects = append(subjects, b)
			if area > subjectArea {
				subjectArea = area
			}
		}
		if b.IsText || roleL == "headline" || roleL == "callout" {
			texts = append(texts, b)
		} else if !b.IsDecorative {
			graphics = append(graphics, b)
		}
		if !b.IsDecorative && (b.X < 0.04 || b.Y < 0.04 || b.X+b.Width > 0.96 || b.Y+b.Height > 0.96) {
			out.SafeAreaStatus = "out_of_safe_area"
			if b.IsText {
				out.TextVisibility = "out_of_safe_area"
			}
			out.Issues = append(out.Issues, VisualQualityIssue{
				Category:          "typography_graphics_relation",
				Code:              "out_of_safe_area",
				Severity:          "warning",
				SceneID:           b.SceneID,
				ObjectIDs:         []string{b.ObjectID},
				SampledTimestamps: []float64{b.SampledTimeSec},
				MetricValue:       fmt.Sprintf("box=[%.2f,%.2f,%.2f,%.2f]", b.X, b.Y, b.Width, b.Height),
				Reason:            fmt.Sprintf("object %q extends outside 4%% safe-area margin", b.ObjectID),
				SuggestedAction:   "move_object_inside_safe_area_margin",
				AutoRepairable:    true,
				DiagnosticOnly:    true,
				AllowSafeDegrade:  true,
			})
		}
	}

	out.HasPrimarySubject = len(subjects) > 0
	out.VisiblePrimaryCount = len(subjects)
	out.TextBlockCount = len(texts)
	out.VisualFocusCount = len(subjects) + len(texts)
	out.SubjectAreaRatio = math.Round(math.Min(1.0, subjectArea)*1000) / 1000
	out.VisualElementAreaRatio = math.Round(math.Min(1.0, totalVisualArea)*1000) / 1000
	out.ContentDensity = out.VisualElementAreaRatio
	out.LargeEmptyRegionRatio = math.Round(math.Max(0.0, 1.0-out.VisualElementAreaRatio)*1000) / 1000

	if !math.IsInf(minContrast, 1) {
		if minContrast < 3.0 {
			out.ContrastStatus = "low_contrast"
			out.Issues = append(out.Issues, VisualQualityIssue{
				Category:         "typography_graphics_relation",
				Code:             "low_contrast",
				Severity:         "warning",
				MetricValue:      fmt.Sprintf("minContrast=%.2f", minContrast),
				Reason:           fmt.Sprintf("minimum foreground/background contrast %.2f is below 3.0", minContrast),
				SuggestedAction:  "increase_subject_or_text_contrast",
				DiagnosticOnly:   true,
				AllowSafeDegrade: true,
			})
		} else {
			out.ContrastStatus = "ok"
		}
	}

	if len(texts) == 0 {
		out.TextVisibility = "missing"
	}

	if !out.HasPrimarySubject {
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:          "subject_hierarchy",
			Code:              "missing_primary_subject",
			Severity:          "warning",
			SampledTimestamps: out.SampledTimestamps,
			MetricValue:       "visiblePrimaryCount=0",
			Reason:            "no visible non-decorative primary subject detected in sampled frames",
			SuggestedAction:   "add_concrete_primary_subject_with_clear_focal_hierarchy",
			DiagnosticOnly:    true,
			AllowSafeDegrade:  true,
		})
	} else if out.SubjectAreaRatio < 0.08 {
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:          "subject_hierarchy",
			Code:              "primary_subject_too_small",
			Severity:          "warning",
			SampledTimestamps: out.SampledTimestamps,
			MetricValue:       fmt.Sprintf("subjectAreaRatio=%.3f", out.SubjectAreaRatio),
			Reason:            fmt.Sprintf("primary subject area ratio %.3f is below 0.08 focal threshold", out.SubjectAreaRatio),
			SuggestedAction:   "scale_primary_subject_into_dominant_focal_zone",
			DiagnosticOnly:    true,
			AllowSafeDegrade:  true,
		})
	}

	if out.LargeEmptyRegionRatio > 0.78 {
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:          "content_hollowness",
			Code:              "excessive_empty_canvas",
			Severity:          "warning",
			SampledTimestamps: out.SampledTimestamps,
			MetricValue:       fmt.Sprintf("largeEmptyRegionRatio=%.3f", out.LargeEmptyRegionRatio),
			Reason:            fmt.Sprintf("empty canvas ratio %.3f exceeds 0.78; frame risks hollow composition", out.LargeEmptyRegionRatio),
			SuggestedAction:   "increase_meaningful_subject_and_supporting_information_density",
			DiagnosticOnly:    true,
			AllowSafeDegrade:  true,
		})
	}

	if keyframeInfoDelta >= 0 && keyframeInfoDelta < 1.0 && len(out.SampledTimestamps) >= 2 {
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:          "content_hollowness",
			Code:              "low_inter_keyframe_information_delta",
			Severity:          "warning",
			SampledTimestamps: out.SampledTimestamps,
			MetricValue:       fmt.Sprintf("keyframeInfoDelta=%.3f", keyframeInfoDelta),
			Reason:            fmt.Sprintf("inter-keyframe visual information delta %.3f is below 1.0", keyframeInfoDelta),
			SuggestedAction:   "introduce_meaningful_scene_progression_across_keyframes",
			DiagnosticOnly:    true,
			AllowSafeDegrade:  true,
		})
	}

	// Check text-vs-graphic and text-vs-subject occlusions.
	for _, tb := range texts {
		tbArea := math.Max(1e-6, tb.Width*tb.Height)
		for _, gb := range graphics {
			if gb.ObjectID == tb.ObjectID || gb.SampledTimeSec != tb.SampledTimeSec {
				continue
			}
			inter := boxIntersectionArea(tb, gb)
			if inter/tbArea >= 0.15 {
				out.TextVisibility = "occluded"
				roleL := strings.ToLower(gb.Role)
				if roleL == "hero_subject" || roleL == "product" {
					out.OverlapStatus = "text_occludes_subject"
				} else {
					out.OverlapStatus = "text_occluded_by_graphic"
				}
				out.Issues = append(out.Issues, VisualQualityIssue{
					Category:          "typography_graphics_relation",
					Code:              out.OverlapStatus,
					Severity:          "warning",
					SceneID:           tb.SceneID,
					ObjectIDs:         []string{tb.ObjectID, gb.ObjectID},
					SampledTimestamps: []float64{tb.SampledTimeSec},
					MetricValue:       fmt.Sprintf("overlapRatio=%.2f", inter/tbArea),
					Reason:            fmt.Sprintf("text %q overlaps %q by %.0f%%", tb.ObjectID, gb.ObjectID, (inter/tbArea)*100),
					SuggestedAction:   "separate_text_and_graphic_layout_slots",
					AutoRepairable:    true,
					DiagnosticOnly:    true,
					AllowSafeDegrade:  true,
				})
			}
		}
	}

	return out
}

// ClassifySemanticAssets strictly classifies assets and prevents placeholder/ungoverned/reference_only assets
// from masquerading as semantic or commercial-ready production assets.
func ClassifySemanticAssets(inputs []SemanticAssetInput) *SemanticAssetContract {
	out := &SemanticAssetContract{AllCommercialReady: len(inputs) > 0}

	for _, in := range inputs {
		entry := SemanticAssetEntry{
			AssetID:                in.AssetID,
			Source:                 in.Source,
			UsageClass:             in.UsageClass,
			Verified:               in.Verified,
			EngineeringChainPassed: in.GLBLoadedInRuntime || (!in.IsGLB && in.GovernancePresent),
		}

		srcL := strings.ToLower(strings.TrimSpace(in.Source + " " + in.FileName + " " + in.GeometrySummary))
		usageL := strings.ToLower(strings.TrimSpace(in.UsageClass))

		// 1. Governance fail-closed checks
		if !in.GovernancePresent {
			entry.AssetClass = AssetClassTestAsset
			entry.GovernanceStatus = "missing"
			entry.VisualSemanticsPassed = false
			entry.AuthorizedForProduction = false
			entry.AllowedInCommercialEval = false
			entry.TestAssetOnly = true
			entry.ClassificationBasis = "structured_governance_and_glb_metadata"
			out.HasUnverifiedGovernance = true
			out.AllCommercialReady = false
			iss := VisualQualityIssue{
				Category:         "asset_semantics",
				Code:             "missing_asset_governance",
				Severity:         "blocking_governance",
				ObjectIDs:        []string{in.AssetID},
				Reason:           fmt.Sprintf("asset %q lacks governance record; fail-closed for production", in.AssetID),
				SuggestedAction:  "re_govern_asset_with_verified_usage_class",
				FailClosed:       true,
				AllowSafeDegrade: true,
			}
			entry.Issues = append(entry.Issues, iss)
			out.Issues = append(out.Issues, iss)
			out.Entries = append(out.Entries, entry)
			continue
		}

		if usageL == "reference_only" {
			entry.AssetClass = AssetClassReferenceOnly
			entry.GovernanceStatus = "verified"
			entry.VisualSemanticsPassed = false
			entry.ClassificationBasis = "structured_governance_and_glb_metadata"
			if in.RequestedForProduction {
				entry.GovernanceStatus = "forbidden_for_production"
				iss := VisualQualityIssue{
					Category:         "asset_semantics",
					Code:             "reference_only_forbidden_in_production",
					Severity:         "blocking_governance",
					ObjectIDs:        []string{in.AssetID},
					Reason:           fmt.Sprintf("reference_only asset %q cannot be bound as production_asset", in.AssetID),
					SuggestedAction:  "keep_as_visual_reference_only_or_upload_production_asset",
					FailClosed:       true,
					AllowSafeDegrade: true,
				}
				entry.Issues = append(entry.Issues, iss)
				out.Issues = append(out.Issues, iss)
			}
			entry.AuthorizedForProduction = false
			entry.AllowedInCommercialEval = false
			out.AllCommercialReady = false
			out.Entries = append(out.Entries, entry)
			continue
		}

		if !in.Verified {
			entry.AssetClass = AssetClassTestAsset
			entry.GovernanceStatus = "unverified"
			entry.VisualSemanticsPassed = false
			entry.AuthorizedForProduction = false
			entry.AllowedInCommercialEval = false
			entry.TestAssetOnly = true
			entry.ClassificationBasis = "structured_governance_and_glb_metadata"
			out.HasUnverifiedGovernance = true
			out.AllCommercialReady = false
			iss := VisualQualityIssue{
				Category:         "asset_semantics",
				Code:             "unverified_asset_governance",
				Severity:         "blocking_governance",
				ObjectIDs:        []string{in.AssetID},
				Reason:           fmt.Sprintf("asset %q has verified=false; fail-closed for production", in.AssetID),
				SuggestedAction:  "verify_asset_governance_before_production_use",
				FailClosed:       true,
				AllowSafeDegrade: true,
			}
			entry.Issues = append(entry.Issues, iss)
			out.Issues = append(out.Issues, iss)
			out.Entries = append(out.Entries, entry)
			continue
		}

		entry.GovernanceStatus = "verified"

		// 2. Placeholder 3D / GLB geometry detection:
		// Separate structured GLB metadata checks from heuristic filename/provenance hints.
		heuristicPlaceholderHint := strings.Contains(srcL, "four_color_blocks") ||
			strings.Contains(srcL, "single_cylinder") ||
			strings.Contains(srcL, "simple_box") ||
			strings.Contains(srcL, "placeholder") ||
			strings.Contains(srcL, "b01_real_blender")
		structuredSemantic3DFailed := in.IsGLB && (len(in.SemanticPartNames) == 0 || (in.PrimitiveCount > 0 && in.PrimitiveCount <= 4 && in.MaterialCount <= 1))
		heuristicTestHint := strings.Contains(srcL, "test") || strings.Contains(srcL, "fixture")

		if in.IsGLB {
			if structuredSemantic3DFailed || heuristicPlaceholderHint {
				entry.AssetClass = AssetClassPlaceholderGeometry
				entry.VisualSemanticsPassed = false
				entry.AllowedInCommercialEval = false
				entry.TestAssetOnly = true
				entry.AuthorizedForProduction = false // Never authorize placeholder geometry for production even if usageClass=production_asset
				if structuredSemantic3DFailed {
					entry.ClassificationBasis = "structured_governance_and_glb_metadata"
				} else {
					entry.ClassificationBasis = "heuristic_filename_or_provenance_hint"
				}
				if heuristicPlaceholderHint {
					entry.HeuristicHintUsed = true
					entry.HeuristicHintNote = "matched filename/provenance test hint; structured GLB metadata is authoritative for semantic/commercial promotion"
				}
				out.HasPlaceholderGeometry = true
				out.AllCommercialReady = false
				iss := VisualQualityIssue{
					Category:         "asset_semantics",
					Code:             "placeholder_3d_geometry_detected",
					Severity:         "warning",
					ObjectIDs:        []string{in.AssetID},
					MetricValue:      fmt.Sprintf("primitives=%d,materials=%d,semanticParts=%d,basis=%s", in.PrimitiveCount, in.MaterialCount, len(in.SemanticPartNames), entry.ClassificationBasis),
					Reason:           fmt.Sprintf("GLB asset %q is placeholder/unsemantic geometry (loaded=%t); authorizedForProduction=false and cannot be marked semantic_3d_asset or commercial_ready_asset", in.AssetID, in.GLBLoadedInRuntime),
					SuggestedAction:  "use_engineering_chain_verification_only_or_supply_semantic_commercial_3d_asset",
					DiagnosticOnly:   true,
					AllowSafeDegrade: true,
				}
				entry.Issues = append(entry.Issues, iss)
				out.Issues = append(out.Issues, iss)
			} else if heuristicTestHint {
				entry.AssetClass = AssetClassTestAsset
				entry.VisualSemanticsPassed = false
				entry.AllowedInCommercialEval = false
				entry.TestAssetOnly = true
				entry.AuthorizedForProduction = false // Test assets must never be authorized for production
				entry.ClassificationBasis = "heuristic_filename_or_provenance_hint"
				entry.HeuristicHintUsed = true
				entry.HeuristicHintNote = "filename/source indicates test fixture; excluded from production authorization and commercial evaluation"
				out.AllCommercialReady = false
			} else if usageL == "production_asset" && in.GLBLoadedInRuntime && in.MaterialCount >= 2 && len(in.SemanticPartNames) >= 3 {
				entry.AssetClass = AssetClassCommercialReady
				entry.VisualSemanticsPassed = true
				entry.AllowedInCommercialEval = true
				entry.TestAssetOnly = false
				entry.AuthorizedForProduction = true
				entry.ClassificationBasis = "structured_governance_and_glb_metadata"
			} else if usageL == "production_asset" && len(in.SemanticPartNames) > 0 {
				entry.AssetClass = AssetClassSemantic3DAsset
				entry.VisualSemanticsPassed = true
				entry.AllowedInCommercialEval = false
				entry.TestAssetOnly = false
				entry.AuthorizedForProduction = true
				entry.ClassificationBasis = "structured_governance_and_glb_metadata"
				out.AllCommercialReady = false
			} else {
				entry.AssetClass = AssetClassPlaceholderGeometry
				entry.VisualSemanticsPassed = false
				entry.AllowedInCommercialEval = false
				entry.TestAssetOnly = true
				entry.AuthorizedForProduction = false
				entry.ClassificationBasis = "structured_governance_and_glb_metadata"
				out.HasPlaceholderGeometry = true
				out.AllCommercialReady = false
			}
		} else {
			entry.ClassificationBasis = "structured_governance_and_glb_metadata"
			if usageL == "production_asset" && !heuristicTestHint {
				entry.AssetClass = AssetClassProductionAsset
				entry.VisualSemanticsPassed = true
				entry.AllowedInCommercialEval = true
				entry.AuthorizedForProduction = true
			} else {
				entry.AssetClass = AssetClassTestAsset
				entry.VisualSemanticsPassed = false
				entry.AllowedInCommercialEval = false
				entry.TestAssetOnly = true
				entry.AuthorizedForProduction = false
				if heuristicTestHint {
					entry.HeuristicHintUsed = true
					entry.HeuristicHintNote = "filename/source indicates test asset; excluded from production authorization"
				}
				out.AllCommercialReady = false
			}
		}

		out.Entries = append(out.Entries, entry)
	}
	return out
}

// EvaluateNarrativeCoverage inspects a MotionSpec for narrative progression, text-subject alignment, and closing takeaway.
func EvaluateNarrativeCoverage(s *spec.MotionSpec) *NarrativeCoverageContract {
	out := &NarrativeCoverageContract{}
	if s == nil || len(s.Scenes) == 0 {
		out.DecorationOnly = true
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:         "motion_narrative",
			Code:             "empty_narrative_spec",
			Severity:         "warning",
			Reason:           "MotionSpec has no scenes to evaluate narrative coverage",
			SuggestedAction:  "provide_structured_scenes_with_primary_subjects_and_copy",
			DiagnosticOnly:   true,
			AllowSafeDegrade: true,
		})
		return out
	}

	nonDecorTotal := 0
	prevPurpose := ""
	repeatedPurposes := 0
	titleTokens := strings.Fields(strings.ToLower(s.Title))

	for i, sc := range s.Scenes {
		rec := SceneNarrativeRecord{
			SceneID:    sc.ID,
			Theme:      strings.TrimSpace(sc.Purpose),
			MotionRole: strings.TrimSpace(sc.Visual),
		}
		if i > 0 {
			rec.SceneRelation = fmt.Sprintf("follows:%s", s.Scenes[i-1].ID)
		}
		hasText := false
		hasSubject := false
		titleMatchesScene := false
		for _, obj := range sc.Objects {
			roleL := strings.ToLower(strings.TrimSpace(obj.Role))
			if roleL != "decoration" && roleL != "background" {
				nonDecorTotal++
			}
			if roleL == "hero_subject" || roleL == "product" || roleL == "diagram_part" {
				hasSubject = true
				rec.PrimaryObjectIDs = append(rec.PrimaryObjectIDs, obj.ID)
			}
			if strings.TrimSpace(obj.CopyText) != "" || roleL == "headline" || roleL == "callout" {
				hasText = true
				if rec.CopyRole == "" {
					rec.CopyRole = obj.Role + ":" + strings.TrimSpace(obj.CopyText)
				}
			}
			combined := strings.ToLower(obj.Label + " " + obj.CopyText + " " + obj.SemanticMeaning)
			for _, tok := range titleTokens {
				if len(tok) >= 2 && strings.Contains(combined, tok) {
					titleMatchesScene = true
				}
			}
		}
		if prevPurpose != "" && strings.EqualFold(prevPurpose, rec.Theme) && rec.Theme != "" {
			repeatedPurposes++
			rec.HasInfoDelta = false
		} else {
			rec.HasInfoDelta = rec.Theme != ""
		}
		prevPurpose = rec.Theme

		if hasText && !hasSubject {
			out.TextSubjectMismatch = true
			out.Issues = append(out.Issues, VisualQualityIssue{
				Category:         "typography_graphics_relation",
				Code:             "text_without_related_subject",
				Severity:         "warning",
				SceneID:          sc.ID,
				Reason:           fmt.Sprintf("scene %q contains text without a linked primary subject", sc.ID),
				SuggestedAction:  "bind_copy_to_concrete_scene_subject",
				DiagnosticOnly:   true,
				AllowSafeDegrade: true,
			})
		}
		if i == 0 && len(titleTokens) > 0 && hasSubject && !titleMatchesScene && len(sc.Objects) > 0 {
			out.TextSubjectMismatch = true
			out.Issues = append(out.Issues, VisualQualityIssue{
				Category:         "typography_graphics_relation",
				Code:             "title_object_mismatch",
				Severity:         "warning",
				SceneID:          sc.ID,
				Reason:           fmt.Sprintf("opening scene %q subjects/copy do not align with spec title %q", sc.ID, s.Title),
				SuggestedAction:  "align_headline_and_primary_subject_semantics",
				DiagnosticOnly:   true,
				AllowSafeDegrade: true,
			})
		}
		out.Scenes = append(out.Scenes, rec)
	}

	if nonDecorTotal == 0 {
		out.DecorationOnly = true
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:         "content_hollowness",
			Code:             "decoration_only_no_narrative",
			Severity:         "warning",
			Reason:           "all declared objects are decorative/background with zero narrative subjects",
			SuggestedAction:  "replace_decorative_placeholders_with_subject_and_copy_layers",
			DiagnosticOnly:   true,
			AllowSafeDegrade: true,
		})
	}

	if len(s.Scenes) >= 2 && repeatedPurposes >= len(s.Scenes)-1 {
		out.PositionOnlyChanges = true
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:         "motion_narrative",
			Code:             "position_only_scene_transitions",
			Severity:         "warning",
			Reason:           "consecutive scenes repeat identical purpose without narrative information delta",
			SuggestedAction:  "assign_distinct_information_progression_per_scene",
			DiagnosticOnly:   true,
			AllowSafeDegrade: true,
		})
	}

	last := s.Scenes[len(s.Scenes)-1]
	closingText := ""
	for _, obj := range last.Objects {
		if strings.TrimSpace(obj.CopyText) != "" {
			closingText = strings.TrimSpace(obj.CopyText)
			break
		}
	}
	if closingText == "" && strings.Contains(strings.ToLower(last.Purpose), "cta") {
		closingText = last.Purpose
	}
	out.ClosingTakeaway = closingText
	out.HasClosingTakeaway = closingText != ""
	if !out.HasClosingTakeaway {
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:         "motion_narrative",
			Code:             "missing_closing_takeaway",
			Severity:         "warning",
			SceneID:          last.ID,
			Reason:           fmt.Sprintf("final scene %q has no explicit closing takeaway or brand lockup copy", last.ID),
			SuggestedAction:  "add_concise_closing_takeaway_in_final_scene",
			DiagnosticOnly:   true,
			AllowSafeDegrade: true,
		})
	}
	return out
}

// EvaluateExportIntegrity validates logical canvas vs export viewport, non-blank frames, SVG snapshot, and FFmpeg output.
// Never defaults missing/not_run evidence to passed; explicitly distinguishes verified_passed, verified_failed,
// not_run, and evidence_unavailable.
func EvaluateExportIntegrity(in ExportIntegrityContract) *ExportIntegrityContract {
	out := in
	if strings.TrimSpace(out.SubjectBoundsStatus) == "" {
		out.SubjectBoundsStatus = "not_provided"
	}
	if strings.TrimSpace(out.TextVisibilityStatus) == "" {
		out.TextVisibilityStatus = "not_provided"
	}
	if strings.TrimSpace(out.SvgSnapshotStatus) == "" {
		out.SvgSnapshotStatus = "not_provided"
	}
	if strings.TrimSpace(out.FfmpegDecodeStatus) == "" {
		out.FfmpegDecodeStatus = "not_provided"
	}

	var missing []string
	hasHardFailure := false
	hasNotRun := false

	svgSt := strings.ToLower(strings.TrimSpace(out.SvgSnapshotStatus))
	ffSt := strings.ToLower(strings.TrimSpace(out.FfmpegDecodeStatus))
	subjSt := strings.ToLower(strings.TrimSpace(out.SubjectBoundsStatus))

	if subjSt == "not_provided" {
		missing = append(missing, "subjectBoundsStatus", "multiTimestampSubjectPresence")
	}
	if svgSt == "not_provided" || svgSt == "not_run" {
		missing = append(missing, "svgSnapshotStatus")
		if svgSt == "not_run" {
			hasNotRun = true
		}
	}
	if ffSt == "not_provided" || ffSt == "not_run" {
		missing = append(missing, "ffmpegDecodeStatus")
		if ffSt == "not_run" {
			hasNotRun = true
		}
	}

	if out.LogicalCanvasWidth > 0 && out.LogicalCanvasHeight > 0 && out.ExportViewportWidth > 0 && out.ExportViewportHeight > 0 {
		r1 := float64(out.LogicalCanvasWidth) / float64(out.LogicalCanvasHeight)
		r2 := float64(out.ExportViewportWidth) / float64(out.ExportViewportHeight)
		if math.Abs(r1-r2) > 0.05 {
			hasHardFailure = true
			out.Issues = append(out.Issues, VisualQualityIssue{
				Category:         "post_export_quality",
				Code:             "viewport_canvas_aspect_mismatch",
				Severity:         "warning",
				MetricValue:      fmt.Sprintf("logical=%dx%d,export=%dx%d", out.LogicalCanvasWidth, out.LogicalCanvasHeight, out.ExportViewportWidth, out.ExportViewportHeight),
				Reason:           "export viewport aspect ratio diverges from logical design canvas",
				SuggestedAction:  "align_export_viewport_with_logical_canvas_aspect",
				FailClosed:       true,
				AllowSafeDegrade: true,
			})
		}
	}

	if !out.NonBlankFrames {
		if ffSt == "not_provided" && svgSt == "not_provided" && subjSt == "not_provided" {
			missing = append(missing, "nonBlankFrames")
		} else if ffSt == "not_run" || ffSt == "not_provided" {
			missing = append(missing, "nonBlankFrames")
		} else {
			hasHardFailure = true
			out.Issues = append(out.Issues, VisualQualityIssue{
				Category:        "post_export_quality",
				Code:            "blank_exported_frames",
				Severity:        "blocking_governance",
				Reason:          "exported frames are blank or uniform",
				SuggestedAction: "inspect_svg_snapshot_and_runtime_seek_before_ffmpeg",
				FailClosed:      true,
			})
		}
	}

	if !out.MultiTimestampSubjectPresence && subjSt != "not_provided" {
		hasHardFailure = true
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:         "post_export_quality",
			Code:             "subject_missing_across_timestamps",
			Severity:         "warning",
			Reason:           "primary subject is not persistently present across sampled export timestamps",
			SuggestedAction:  "verify_subject_lifecycle_and_viewport_bounds",
			DiagnosticOnly:   true,
			AllowSafeDegrade: true,
		})
	}

	if svgSt == "failed" {
		hasHardFailure = true
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:        "post_export_quality",
			Code:            "svg_snapshot_failed",
			Severity:        "blocking_governance",
			Reason:          "SVG snapshot rasterization failed prior to FFmpeg encoding",
			SuggestedAction: "inspect_structured_svg_parser_error",
			FailClosed:      true,
		})
	}

	if ffSt == "failed" ||
		(ffSt == "ok" && out.ExpectedMinFrames > 0 && out.VideoFrameCount < out.ExpectedMinFrames) ||
		(ffSt == "ok" && out.ExpectedDurationSec > 0 && math.Abs(out.VideoDurationSec-out.ExpectedDurationSec) > 0.25) {
		hasHardFailure = true
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:        "post_export_quality",
			Code:            "ffmpeg_output_invalid",
			Severity:        "blocking_governance",
			MetricValue:     fmt.Sprintf("decode=%s,frames=%d/%d,dur=%.2f/%.2fs", out.FfmpegDecodeStatus, out.VideoFrameCount, out.ExpectedMinFrames, out.VideoDurationSec, out.ExpectedDurationSec),
			Reason:          "FFmpeg decode status, frame count, or duration failed integrity bounds",
			SuggestedAction: "re_encode_valid_frames_and_verify_ffprobe",
			FailClosed:      true,
		})
	}

	out.MissingEvidenceFields = missing

	if len(missing) > 0 {
		code := "export_evidence_unavailable"
		reason := fmt.Sprintf("export integrity evidence incomplete (missing: %s); cannot claim export verified_passed", strings.Join(missing, ", "))
		if hasNotRun {
			code = "export_step_not_run"
			reason = fmt.Sprintf("export verification step not run (missing/not_run: %s); FfmpegDecodeStatus=not_run never counts as export passed", strings.Join(missing, ", "))
		}
		out.Issues = append(out.Issues, VisualQualityIssue{
			Category:         "post_export_quality",
			Code:             code,
			Severity:         "info",
			MetricValue:      fmt.Sprintf("svg=%s,ffmpeg=%s,subjectBounds=%s", out.SvgSnapshotStatus, out.FfmpegDecodeStatus, out.SubjectBoundsStatus),
			Reason:           reason,
			SuggestedAction:  "run_browser_snapshot_and_ffmpeg_export_to_collect_verified_export_evidence",
			DiagnosticOnly:   true,
			AllowSafeDegrade: true,
		})
	}

	switch {
	case hasHardFailure:
		out.EvidenceStatus = "verified_failed"
		out.Passed = false
	case subjSt == "not_provided" && svgSt == "not_provided" && ffSt == "not_provided":
		out.EvidenceStatus = "evidence_unavailable"
		out.Passed = false
	case hasNotRun || len(missing) > 0:
		out.EvidenceStatus = "not_run"
		out.Passed = false
	default:
		out.EvidenceStatus = "verified_passed"
		out.Passed = true
	}
	return &out
}

// EvaluateRecipeImpact compares a baseline MotionSpec against a Recipe-guided MotionSpec to determine
// whether the Recipe genuinely influenced content structure or only changed surface decoration.
func EvaluateRecipeImpact(recipeID string, enteredPlanning, enteredImplementing bool, baseline, withRecipe *spec.MotionSpec) *RecipeImpactReport {
	rep := &RecipeImpactReport{
		RecipeID:            recipeID,
		EnteredPlanning:     enteredPlanning,
		EnteredImplementing: enteredImplementing,
	}
	if baseline == nil || withRecipe == nil {
		rep.SurfaceOnly = true
		rep.Summary = "insufficient baseline/recipe specs to prove structural impact"
		return rep
	}

	baseObjIDs := map[string]bool{}
	baseCopy := map[string]bool{}
	basePurposes := map[string]bool{}
	for _, sc := range baseline.Scenes {
		basePurposes[strings.TrimSpace(sc.Purpose)] = true
		for _, o := range sc.Objects {
			baseObjIDs[o.ID] = true
			if strings.TrimSpace(o.CopyText) != "" {
				baseCopy[strings.TrimSpace(o.CopyText)] = true
			}
		}
	}

	newSubjects := 0
	newLinkedCopy := 0
	newPurposes := 0
	for _, sc := range withRecipe.Scenes {
		if p := strings.TrimSpace(sc.Purpose); p != "" && !basePurposes[p] {
			newPurposes++
		}
		for _, o := range sc.Objects {
			roleL := strings.ToLower(o.Role)
			if !baseObjIDs[o.ID] && roleL != "decoration" && roleL != "background" {
				newSubjects++
			}
			if c := strings.TrimSpace(o.CopyText); c != "" && !baseCopy[c] {
				newLinkedCopy++
			}
		}
	}

	rep.AffectedSubjectStructure = newSubjects > 0
	rep.AffectedTextObjectLinks = newLinkedCopy > 0
	rep.AffectedSceneNarrative = newPurposes > 0
	rep.SurfaceOnly = !(rep.AffectedSubjectStructure || rep.AffectedTextObjectLinks || rep.AffectedSceneNarrative)

	if rep.SurfaceOnly {
		rep.Summary = fmt.Sprintf("recipe %q changed surface styling/decoration only (recipe_surface_only=true); NOT counted as content improvement", recipeID)
		rep.Details = append(rep.Details, "no_new_non_decorative_subjects", "no_new_text_object_links", "no_new_scene_narrative_progression")
	} else {
		rep.Summary = fmt.Sprintf("recipe %q influenced content structure (newSubjects=%d, newCopyLinks=%d, newScenePurposes=%d)", recipeID, newSubjects, newLinkedCopy, newPurposes)
	}
	return rep
}

// EvaluateVisualDiagnosticFallback enforces safe fallback: preserves original/better candidate,
// never overwrites a better version with a worse one, and never masks diagnostic failures as success.
func EvaluateVisualDiagnosticFallback(originalID string, originalScore float64, candidateID string, candidateScore float64, localRepairAllowed bool) VisualFallbackDecision {
	if !localRepairAllowed || candidateID == "" {
		return VisualFallbackDecision{
			SelectedRevisionID: originalID,
			PreservedOriginal:  true,
			AppliedLocalRepair: false,
			BeforeScore:        originalScore,
			AfterScore:         originalScore,
			DegradedReason:     "no_safe_local_repair_available_preserving_original",
		}
	}
	if candidateScore < originalScore {
		return VisualFallbackDecision{
			SelectedRevisionID: originalID,
			PreservedOriginal:  true,
			AppliedLocalRepair: false,
			BeforeScore:        originalScore,
			AfterScore:         candidateScore,
			DegradedReason:     fmt.Sprintf("candidate %s scored %.2f < original %s %.2f; rolled back to preserve better version", candidateID, candidateScore, originalID, originalScore),
			DiffNotes:          []string{"regression_blocked", "better_version_preserved"},
		}
	}
	return VisualFallbackDecision{
		SelectedRevisionID: candidateID,
		PreservedOriginal:  false,
		AppliedLocalRepair: true,
		BeforeScore:        originalScore,
		AfterScore:         candidateScore,
		DiffNotes:          []string{fmt.Sprintf("score_delta=%.2f", candidateScore-originalScore)},
	}
}
