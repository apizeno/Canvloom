package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// IsDisableCreativeDesignEnvEnabled checks global force-disable for Q4 Creative Design.
func IsDisableCreativeDesignEnvEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN")))
	return v == "1" || v == "true" || v == "yes"
}

// IsEnableCreativeDesignEnvEnabled checks explicit experimental opt-in env var for Q4.
func IsEnableCreativeDesignEnvEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN")))
	return v == "1" || v == "true" || v == "yes"
}

// ResolveCreativeDesignEnabled resolves whether Q4 Creative Explorer / Brief / Styleframe
// is enabled under strict precedence (default false to preserve Static Compatibility):
//  1. Global force-disable env (CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN=1) -> false
//  2. Explicit request disable (disableParam=true) -> false
//  3. Explicit opt-in (enableParam=true OR CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN=1) -> true
//  4. Default (unspecified) -> false
func ResolveCreativeDesignEnabled(enableParam, disableParam bool) bool {
	if IsDisableCreativeDesignEnvEnabled() {
		return false
	}
	if disableParam {
		return false
	}
	if enableParam || IsEnableCreativeDesignEnvEnabled() {
		return true
	}
	return false
}

// NarrativeArc captures the 4-beat dramatic progression of a motion piece.
type NarrativeArc struct {
	Opening     string `json:"opening"`
	Development string `json:"development"`
	Climax      string `json:"climax"`
	Ending      string `json:"ending"`
}

// SubjectContract defines a hero visual subject so its structure, proportions,
// key parts, and appearance remain consistent across Styleframes and scenes.
type SubjectContract struct {
	Name             string   `json:"name"`
	Structure        string   `json:"structure"`
	KeyParts         []string `json:"keyParts,omitempty"`
	RelativeScale    string   `json:"relativeScale,omitempty"`
	SpatialRelation  string   `json:"spatialRelation,omitempty"`
	AppearanceAnchor string   `json:"appearanceAnchor"`
}

// PaletteRole binds a hex color to an explicit semantic visual role.
type PaletteRole struct {
	Role string `json:"role"` // background | primary | secondary | accent | text | surface
	Hex  string `json:"hex"`
	Note string `json:"note,omitempty"`
}

// TypographyRules defines explicit font scale, hierarchy, and contrast rules.
type TypographyRules struct {
	PrimaryStyle   string `json:"primaryStyle"`
	ScaleHierarchy string `json:"scaleHierarchy"`
	ContrastRule   string `json:"contrastRule"`
}

// CompositionPlan specifies spatial zones, safe margins, and information hierarchy.
type CompositionPlan struct {
	SafeMarginPercent int      `json:"safeMarginPercent"` // >= 6
	FocalZone         string   `json:"focalZone"`
	TextAndLabelZones string   `json:"textAndLabelZones"`
	Hierarchy         []string `json:"hierarchy"`
}

// KeyFrameTarget identifies a key scene/time beat that anchors Styleframe verification.
type KeyFrameTarget struct {
	SceneID        string  `json:"sceneId"`
	TargetTimeSec  float64 `json:"targetTimeSec"`
	Purpose        string  `json:"purpose"`
	VerifyFocus    string  `json:"verifyFocus"`
	Priority       int     `json:"priority"` // 1 = hero/primary, 2 = secondary
	RecommendedRef bool    `json:"recommendedRef,omitempty"`
}

// FeasibilitySummary records deterministic technical feasibility for a CreativeBrief.
type FeasibilitySummary struct {
	Status              string   `json:"status"` // supported | degraded_supported | infeasible
	RequiredEngines     []string `json:"requiredEngines"`
	MissingCapabilities []string `json:"missingCapabilities,omitempty"`
	Notes               []string `json:"notes,omitempty"`
}

// BriefArtDirection captures the creative brief's visual direction prior to Styleframe freezing.
type BriefArtDirection struct {
	VisualGoal string          `json:"visualGoal"`
	Palette    []PaletteRole   `json:"palette"`
	Typography TypographyRules `json:"typography"`
	Materials  string          `json:"materials"`
}

// CreativeBrief is the Q4-13 structured production brief separating explicit user
// hard requirements from Agent creative proposals.
type CreativeBrief struct {
	SchemaVersion string `json:"schemaVersion"` // "1.0"
	Version       int    `json:"version"`
	CandidateID   string `json:"candidateId"`

	// Explicit user requirements (non-negotiable).
	UserOriginalPrompt  string   `json:"userOriginalPrompt"`
	UserHardConstraints []string `json:"userHardConstraints"`
	UserNegations       []string `json:"userNegations,omitempty"`

	// Agent creative synthesis & visual design decisions.
	Objective       string             `json:"objective"`
	TargetAudience  string             `json:"targetAudience"`
	CoreConcept     string             `json:"coreConcept"`
	VisualMetaphor  string             `json:"visualMetaphor"`
	Subjects        []SubjectContract  `json:"subjects"`
	ArtDirection    BriefArtDirection  `json:"artDirection"`
	Composition     CompositionPlan    `json:"composition"`
	NarrativeArc    NarrativeArc       `json:"narrativeArc"`
	CameraAndRhythm string             `json:"cameraAndRhythm"`
	KeyFramesSpec   []KeyFrameTarget   `json:"keyFramesSpec"`
	AssetPlan       AssetPlan          `json:"assetPlan"`
	Feasibility     FeasibilitySummary `json:"feasibility"`
	Avoid           []string           `json:"avoid"`
	BudgetAndRisks  []string           `json:"budgetAndRisks,omitempty"`
}

// NormalizeAndValidate ensures CreativeBrief has safe defaults, preserves user
// hard constraints & negations, and strips unrequested cliché elements.
func (b *CreativeBrief) NormalizeAndValidate(in GenerateInput, analysis TaskAnalysis) []string {
	if b == nil {
		return []string{"creative brief is nil"}
	}
	if strings.TrimSpace(b.SchemaVersion) == "" {
		b.SchemaVersion = "1.0"
	}
	if b.Version <= 0 {
		b.Version = 1
	}
	if strings.TrimSpace(b.CandidateID) == "" {
		b.CandidateID = "concept-a"
	}
	b.UserOriginalPrompt = strings.TrimSpace(in.Prompt)
	b.UserHardConstraints = MergeUserHardConstraints(b.UserHardConstraints, in)
	b.UserNegations = appendUnique(b.UserNegations, analysis.NegatedConcepts...)

	if b.Composition.SafeMarginPercent < 6 {
		b.Composition.SafeMarginPercent = 6
	}
	if len(b.Avoid) == 0 {
		b.Avoid = []string{
			"overlapping text and subject geometry",
			"clipped typography outside safe margins",
			"unrequested decorative stamps, seals, or generic dashboard cards",
		}
	}
	b.AssetPlan.NormalizeAndVerify(in, analysis)

	var errs []string
	if strings.TrimSpace(b.CoreConcept) == "" {
		errs = append(errs, "creativeBrief.coreConcept is required")
	}
	if strings.TrimSpace(b.Objective) == "" {
		errs = append(errs, "creativeBrief.objective is required")
	}
	if len(b.Subjects) == 0 {
		errs = append(errs, "creativeBrief.subjects must describe at least one visual subject")
	}
	if len(b.ArtDirection.Palette) == 0 {
		errs = append(errs, "creativeBrief.artDirection.palette must include at least one color role")
	}
	return errs
}

// MergeUserHardConstraints deterministically extracts explicit user requirements
// from GenerateInput so Agent proposals can never silently drop them.
func MergeUserHardConstraints(existing []string, in GenerateInput) []string {
	out := make([]string, 0, len(existing)+5)
	for _, s := range existing {
		if t := strings.TrimSpace(s); t != "" {
			out = appendUnique(out, t)
		}
	}
	if ratio := strings.TrimSpace(in.AspectRatio); ratio != "" {
		out = appendUnique(out, "aspectRatio="+ratio)
	}
	if in.DurationSec > 0 {
		out = appendUnique(out, "durationSec="+itoa(in.DurationSec))
	}
	if lang := strings.TrimSpace(in.Language); lang != "" {
		out = appendUnique(out, "language="+lang)
	}
	if logo := strings.TrimSpace(in.LogoURL); logo != "" {
		out = appendUnique(out, "includeUserLogo="+logo)
	}
	return out
}

// DesignRevisionEvent records every explicit, traceable update or degradation
// to ArtDirection or Styleframe decisions (Q4-12).
type DesignRevisionEvent struct {
	Version    int    `json:"version"`
	Timestamp  string `json:"timestamp"`
	Stage      string `json:"stage"` // exploration | styleframe | freeze | implement | consistency
	Reason     string `json:"reason"`
	FromStatus string `json:"fromStatus,omitempty"`
	ToStatus   string `json:"toStatus"`
	Detail     string `json:"detail,omitempty"`
}

// FrozenArtDirection is the immutable, hashed artistic contract passed to
// MotionSpec, Implementer, QualityRun, VisualCritic, and RepairPlanner (Q4-09).
type FrozenArtDirection struct {
	Version                 int                       `json:"version"`
	FrozenAt                string                    `json:"frozenAt"`
	Hash                    string                    `json:"hash"`
	SourceCandidateID       string                    `json:"sourceCandidateId"`
	VisualGoal              string                    `json:"visualGoal"`
	SubjectAppearance       []SubjectContract         `json:"subjectAppearance"`
	Palette                 []PaletteRole             `json:"palette"`
	Typography              TypographyRules           `json:"typography"`
	Composition             CompositionPlan           `json:"composition"`
	LayoutRules             []string                  `json:"layoutRules"`
	Materials               string                    `json:"materials"`
	CameraAndMotionRules    []string                  `json:"cameraAndMotionRules"`
	Avoid                   []string                  `json:"avoid"`
	StyleframeEvidence      []spec.StyleframeRef      `json:"styleframeEvidence,omitempty"`
	StyleframeLayoutNotes   []string                  `json:"styleframeLayoutNotes,omitempty"`
	VisualStyleContract     *spec.VisualStyleContract `json:"visualStyleContract,omitempty"`
	SourceStyleframeAssetID string                    `json:"sourceStyleframeAssetId,omitempty"`
	SourceStyleframeSHA256  string                    `json:"sourceStyleframeSha256,omitempty"`
	RevisionID              string                    `json:"revisionId,omitempty"`
	DegradedWithoutVisual   bool                      `json:"degradedWithoutVisual,omitempty"`
	DegradationReason       string                    `json:"degradationReason,omitempty"`
}

// canonicalArtDirectionPayload defines the exact deterministic subset of fields
// hashed for FrozenArtDirection.Hash: excludes Hash itself and non-design
// metadata such as FrozenAt timestamp.
type canonicalArtDirectionPayload struct {
	Version                 int                       `json:"version"`
	SourceCandidateID       string                    `json:"sourceCandidateId"`
	VisualGoal              string                    `json:"visualGoal"`
	SubjectAppearance       []SubjectContract         `json:"subjectAppearance"`
	Palette                 []PaletteRole             `json:"palette"`
	Typography              TypographyRules           `json:"typography"`
	Composition             CompositionPlan           `json:"composition"`
	LayoutRules             []string                  `json:"layoutRules"`
	Materials               string                    `json:"materials"`
	CameraAndMotionRules    []string                  `json:"cameraAndMotionRules"`
	Avoid                   []string                  `json:"avoid"`
	StyleframeEvidence      []spec.StyleframeRef      `json:"styleframeEvidence,omitempty"`
	StyleframeLayoutNotes   []string                  `json:"styleframeLayoutNotes,omitempty"`
	VisualStyleContract     *spec.VisualStyleContract `json:"visualStyleContract,omitempty"`
	SourceStyleframeAssetID string                    `json:"sourceStyleframeAssetId,omitempty"`
	SourceStyleframeSHA256  string                    `json:"sourceStyleframeSha256,omitempty"`
	RevisionID              string                    `json:"revisionId,omitempty"`
	DegradedWithoutVisual   bool                      `json:"degradedWithoutVisual,omitempty"`
	DegradationReason       string                    `json:"degradationReason,omitempty"`
}

// ComputeHash deterministically computes the SHA-256 digest of FrozenArtDirection
// excluding Hash and FrozenAt so identical design contracts yield identical hashes.
func (f *FrozenArtDirection) ComputeHash() string {
	if f == nil {
		return ""
	}
	sfCopy := append([]spec.StyleframeRef(nil), f.StyleframeEvidence...)
	sort.Slice(sfCopy, func(i, j int) bool {
		if sfCopy[i].StyleframeID != sfCopy[j].StyleframeID {
			return sfCopy[i].StyleframeID < sfCopy[j].StyleframeID
		}
		return sfCopy[i].TargetTimeSec < sfCopy[j].TargetTimeSec
	})
	payload := canonicalArtDirectionPayload{
		Version:                 f.Version,
		SourceCandidateID:       strings.TrimSpace(f.SourceCandidateID),
		VisualGoal:              strings.TrimSpace(f.VisualGoal),
		SubjectAppearance:       f.SubjectAppearance,
		Palette:                 f.Palette,
		Typography:              f.Typography,
		Composition:             f.Composition,
		LayoutRules:             f.LayoutRules,
		Materials:               strings.TrimSpace(f.Materials),
		CameraAndMotionRules:    f.CameraAndMotionRules,
		Avoid:                   f.Avoid,
		StyleframeEvidence:      sfCopy,
		StyleframeLayoutNotes:   f.StyleframeLayoutNotes,
		VisualStyleContract:     f.VisualStyleContract,
		SourceStyleframeAssetID: strings.TrimSpace(f.SourceStyleframeAssetID),
		SourceStyleframeSHA256:  strings.TrimSpace(f.SourceStyleframeSHA256),
		RevisionID:              strings.TrimSpace(f.RevisionID),
		DegradedWithoutVisual:   f.DegradedWithoutVisual,
		DegradationReason:       strings.TrimSpace(f.DegradationReason),
	}
	b, _ := json.Marshal(payload)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// FreezeArtDirection builds a versioned, canonically hashed FrozenArtDirection
// derived from the selected CreativeBrief and actual rendered Styleframe artifacts.
func FreezeArtDirection(
	version int,
	brief *CreativeBrief,
	sp *spec.MotionSpec,
	styleframes []StyleframeArtifact,
	degradedReason string,
) *FrozenArtDirection {
	if version <= 0 {
		version = 1
	}
	out := &FrozenArtDirection{
		Version:  version,
		FrozenAt: time.Now().UTC().Format(time.RFC3339),
	}
	if brief != nil {
		out.SourceCandidateID = brief.CandidateID
		out.VisualGoal = brief.ArtDirection.VisualGoal
		if out.VisualGoal == "" {
			out.VisualGoal = brief.CoreConcept
		}
		out.SubjectAppearance = append([]SubjectContract(nil), brief.Subjects...)
		out.Palette = append([]PaletteRole(nil), brief.ArtDirection.Palette...)
		out.Typography = brief.ArtDirection.Typography
		out.Composition = brief.Composition
		out.Materials = brief.ArtDirection.Materials
		if brief.Composition.FocalZone != "" {
			out.LayoutRules = appendUnique(out.LayoutRules, "Focal zone: "+brief.Composition.FocalZone)
		}
		if brief.Composition.TextAndLabelZones != "" {
			out.LayoutRules = appendUnique(out.LayoutRules, "Text/label zone: "+brief.Composition.TextAndLabelZones)
		}
		margin := brief.Composition.SafeMarginPercent
		if margin < 6 {
			margin = 6
		}
		out.LayoutRules = appendUnique(out.LayoutRules, "Safe margin >= "+itoa(margin)+"%")
		if strings.TrimSpace(brief.CameraAndRhythm) != "" {
			out.CameraAndMotionRules = appendUnique(out.CameraAndMotionRules, strings.TrimSpace(brief.CameraAndRhythm))
		}
		out.Avoid = appendUnique(out.Avoid, brief.Avoid...)
	} else if sp != nil {
		out.SourceCandidateID = "spec-fallback"
		out.VisualGoal = sp.ArtDirection.Concept
		for idx, hexColor := range sp.ArtDirection.Palette {
			role := "accent"
			if idx == 0 {
				role = "background"
			} else if idx == 1 {
				role = "primary"
			}
			out.Palette = append(out.Palette, PaletteRole{Role: role, Hex: hexColor})
		}
		out.Typography = TypographyRules{PrimaryStyle: sp.ArtDirection.Typography}
		out.LayoutRules = appendUnique(out.LayoutRules, sp.ArtDirection.Composition)
		out.CameraAndMotionRules = appendUnique(out.CameraAndMotionRules, sp.ArtDirection.MotionLanguage)
	}

	// Separate VLM-approved styleframes first so they always take priority, while
	// blocking failed/blocking-defect and budget-unreviewed styleframes from automatic freeze.
	eligible := make([]StyleframeArtifact, 0, len(styleframes))
	rejectedReasons := make([]string, 0)
	for _, sf := range styleframes {
		if sf.RenderStatus != "rendered" || strings.TrimSpace(sf.AssetID) == "" || strings.TrimSpace(sf.ImageSHA256) == "" {
			continue
		}
		// Hard gate (Q4 P0 #3): styleframes with blocking visual defects or failed review
		// MUST NEVER be included as approved frozen visual references.
		if sf.ReviewStatus == "failed" || (sf.Critique != nil && sf.Critique.HasBlockingDefects) {
			rejectedReasons = append(rejectedReasons, fmt.Sprintf("%s v%d excluded due to blocking defects or failed review", sf.Spec.StyleframeID, sf.Version))
			continue
		}
		// Hard gate (Q4 Closeout #3): when VLM is available but review was skipped due to budget,
		// NEVER automatically treat the unreviewed revision as approved unless explicitly user-confirmed.
		if sf.ReviewStatus == "not_evaluated_budget" && !sf.UserConfirmed {
			rejectedReasons = append(rejectedReasons, fmt.Sprintf("%s v%d excluded: VLM review skipped due to budget (not approved for automatic freeze)", sf.Spec.StyleframeID, sf.Version))
			continue
		}
		if sf.ReviewStatus != "passed" && sf.ReviewStatus != "revised_passed" && sf.ReviewStatus != "not_evaluated_no_vision" && !sf.UserConfirmed && sf.ReviewStatus != "user_confirmed" {
			rejectedReasons = append(rejectedReasons, fmt.Sprintf("%s v%d excluded due to reviewStatus=%s", sf.Spec.StyleframeID, sf.Version, sf.ReviewStatus))
			continue
		}
		eligible = append(eligible, sf)
	}
	// Prefer VLM-approved (passed / revised_passed) before user_confirmed / not_evaluated_no_vision.
	sort.SliceStable(eligible, func(i, j int) bool {
		rank := func(s StyleframeArtifact) int {
			if s.ReviewStatus == "passed" || s.ReviewStatus == "revised_passed" {
				return 0
			}
			if s.UserConfirmed || s.ReviewStatus == "user_confirmed" {
				return 1
			}
			return 2
		}
		return rank(eligible[i]) < rank(eligible[j])
	})

	renderedApprovedCount := 0
	for _, sf := range eligible {
		renderedApprovedCount++
		usage := strings.TrimSpace(sf.Spec.Usage)
		if usage == "" {
			usage = "reference_only"
		}
		out.StyleframeEvidence = append(out.StyleframeEvidence, spec.StyleframeRef{
			StyleframeID:       sf.Spec.StyleframeID,
			Version:            sf.Version,
			SceneID:            sf.Spec.SceneID,
			TargetTimeSec:      sf.Spec.TargetTimeSec,
			AssetID:            sf.AssetID,
			ImageSHA256:        sf.ImageSHA256,
			HTMLSHA256:         sf.HTMLSHA256,
			Usage:              usage,
			VisualReviewStatus: sf.ReviewStatus,
			UserConfirmed:      sf.UserConfirmed || sf.ReviewStatus == "user_confirmed",
		})
		// Distill concrete visual constraints from the actual rendered Styleframe.
		note := buildStyleframeDesignNote(sf)
		if note != "" {
			out.StyleframeLayoutNotes = appendUnique(out.StyleframeLayoutNotes, note)
		}
	}

	if renderedApprovedCount == 0 {
		out.DegradedWithoutVisual = true
		if len(rejectedReasons) > 0 {
			out.DegradationReason = "no approved styleframes (" + strings.Join(rejectedReasons, "; ") + "); frozen from creative brief"
		} else if strings.TrimSpace(degradedReason) != "" {
			out.DegradationReason = strings.TrimSpace(degradedReason)
		} else {
			out.DegradationReason = "no rendered styleframe available; frozen from creative brief"
		}
	} else if len(rejectedReasons) > 0 {
		out.DegradationReason = strings.Join(rejectedReasons, "; ")
	} else if strings.TrimSpace(degradedReason) != "" {
		out.DegradationReason = strings.TrimSpace(degradedReason)
	}

	out.Hash = out.ComputeHash()
	return out
}

// ApplyFrozenArtDirectionToSpec propagates the frozen ArtDirection and Styleframe
// anchors into MotionSpec while preserving MotionSpec v1.0 compatibility.
func ApplyFrozenArtDirectionToSpec(sp *spec.MotionSpec, frozen *FrozenArtDirection, briefVersion int) {
	if sp == nil || frozen == nil {
		return
	}
	sp.ArtDirectionHash = frozen.Hash
	sp.CreativeBriefVersion = briefVersion
	if len(frozen.StyleframeEvidence) > 0 {
		sp.StyleframeRefs = append([]spec.StyleframeRef(nil), frozen.StyleframeEvidence...)
	}
	if frozen.VisualGoal != "" {
		sp.ArtDirection.Concept = frozen.VisualGoal
	}
	if len(frozen.Palette) > 0 {
		pal := make([]string, 0, len(frozen.Palette))
		for _, p := range frozen.Palette {
			if h := strings.TrimSpace(p.Hex); h != "" {
				pal = appendUnique(pal, h)
			}
		}
		if len(pal) > 0 {
			sp.ArtDirection.Palette = pal
		}
	}
	if frozen.Typography.PrimaryStyle != "" {
		sp.ArtDirection.Typography = strings.TrimSpace(frozen.Typography.PrimaryStyle + " | " + frozen.Typography.ScaleHierarchy)
	}
	if len(frozen.LayoutRules) > 0 {
		sp.ArtDirection.Composition = strings.Join(frozen.LayoutRules, "; ")
	}
	if len(frozen.CameraAndMotionRules) > 0 {
		sp.ArtDirection.MotionLanguage = strings.Join(frozen.CameraAndMotionRules, "; ")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
