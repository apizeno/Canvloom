package critic

import (
	"fmt"
	"math"
	"strings"
)

const (
	MaxProbeObjects      = 64
	MaxProbeTextChars    = 200
	MaxProbePayloadBytes = 65536

	FindingConfirmedTechAnomaly      = "confirmed_technical_anomaly"
	FindingSuspectedLayoutIssue      = "suspected_layout_issue"
	FindingLegitimateArtisticOverlap = "legitimate_artistic_overlap"
	FindingIndeterminate             = "indeterminate"
)

// ProbeBBox represents an element's viewport-normalized and pixel bounding box.
type ProbeBBox struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Px     float64 `json:"px,omitempty"`
	Py     float64 `json:"py,omitempty"`
	Pw     float64 `json:"pw,omitempty"`
	Ph     float64 `json:"ph,omitempty"`
}

// RuntimeProbeObject represents one object reported by the untrusted sandbox probe at timeSec.
type RuntimeProbeObject struct {
	ObjectID            string    `json:"objectId"`
	SceneID             string    `json:"sceneId,omitempty"`
	Role                string    `json:"role,omitempty"`
	Tag                 string    `json:"tag,omitempty"`
	IsSVG               bool      `json:"isSvg,omitempty"`
	ExistsAtRuntime     bool      `json:"existsAtRuntime"`
	Visible             bool      `json:"visible"`
	EffectiveOpacity    float64   `json:"effectiveOpacity"`
	HiddenByAncestor    bool      `json:"hiddenByAncestor,omitempty"`
	Clipped             bool      `json:"clipped,omitempty"`
	ClippedEdges        []string  `json:"clippedEdges,omitempty"`
	Rotated             bool      `json:"rotated,omitempty"`
	HasClipOrMask       bool      `json:"hasClipOrMask,omitempty"`
	ParentObjectID      string    `json:"parentObjectId,omitempty"`
	Text                string    `json:"text,omitempty"`
	ScrollWidth         int       `json:"scrollWidth,omitempty"`
	ClientWidth         int       `json:"clientWidth,omitempty"`
	ScrollHeight        int       `json:"scrollHeight,omitempty"`
	ClientHeight        int       `json:"clientHeight,omitempty"`
	TextOverflowClipped bool      `json:"textOverflowClipped,omitempty"`
	AncestorClipped     bool      `json:"ancestorClipped,omitempty"`
	IsDecorativeLayer   bool      `json:"isDecorativeLayer,omitempty"`
	BBox                ProbeBBox `json:"bbox"`
}

// RuntimeProbeLandmark captures a visible unregistered text/label element in the scene
// so Local Patch collision checks also protect unlabeled sibling typography (e.g. kickers/captions).
type RuntimeProbeLandmark struct {
	ID               string    `json:"id"`
	SceneID          string    `json:"sceneId,omitempty"`
	Text             string    `json:"text,omitempty"`
	Visible          bool      `json:"visible"`
	EffectiveOpacity float64   `json:"effectiveOpacity"`
	BBox             ProbeBBox `json:"bbox"`
}

// RuntimeProbeThreeInvalidReg records a rejected 3D Object3D registration from the runtime bridge.
type RuntimeProbeThreeInvalidReg struct {
	PartID string `json:"partId"`
	Reason string `json:"reason"`
}

// RuntimeProbeThreeStatus captures real Three.js runtime registration and health evidence
// reported by canvloom-runtime.js / canvloom-three-bridge.js during client-side runtime probing.
type RuntimeProbeThreeStatus struct {
	IsThreePiece             bool                          `json:"isThreePiece"`
	Available                bool                          `json:"available"`
	Reason                   string                        `json:"reason,omitempty"`
	Error                    string                        `json:"error,omitempty"`
	PartIDs                  []string                      `json:"partIds,omitempty"`
	DuplicatePartIDs         []string                      `json:"duplicatePartIds,omitempty"`
	AliasPartIDs             []string                      `json:"aliasPartIds,omitempty"`
	DetachedPartIDs          []string                      `json:"detachedPartIds,omitempty"`
	InvalidPartRegistrations []RuntimeProbeThreeInvalidReg `json:"invalidPartRegistrations,omitempty"`
	RendererInfo             string                        `json:"rendererInfo,omitempty"`
	RenderCount              int                           `json:"renderCount,omitempty"`
}

// RuntimeProbeSnapshot is the untrusted postMessage payload captured at a single timestamp.
type RuntimeProbeSnapshot struct {
	RequestID             string                   `json:"requestId"`
	RunSessionID          string                   `json:"runSessionId"`
	TimeSec               float64                  `json:"timeSec"`
	ViewportWidth         int                      `json:"viewportWidth"`
	ViewportHeight        int                      `json:"viewportHeight"`
	Objects               []RuntimeProbeObject     `json:"objects"`
	UnregisteredLandmarks []RuntimeProbeLandmark   `json:"unregisteredLandmarks,omitempty"`
	TruncatedObjects      bool                     `json:"truncatedObjects,omitempty"`
	ThreeStatus           *RuntimeProbeThreeStatus `json:"threeStatus,omitempty"`
	RawByteSize           int                      `json:"rawByteSize,omitempty"`
}

// ProbeFinding classifies a single geometric or runtime observation without
// conflating AABB intersection with artistic failure.
type ProbeFinding struct {
	Category      string   `json:"category"` // confirmed_technical_anomaly | suspected_layout_issue | legitimate_artistic_overlap | indeterminate
	Code          string   `json:"code"`
	ObjectIDs     []string `json:"objectIds"`
	TimeSec       float64  `json:"timeSec"`
	OverlapRatio  float64  `json:"overlapRatio,omitempty"`
	Detail        string   `json:"detail"`
	IsHardFailure bool     `json:"isHardFailure"` // false for all overlap/layout heuristics
}

// RuntimeProbeAssessment is the validated, bounded assessment of a sandbox probe snapshot.
type RuntimeProbeAssessment struct {
	Valid              bool           `json:"valid"`
	UntrustedInputNote string         `json:"untrustedInputNote"`
	RejectionReason    string         `json:"rejectionReason,omitempty"`
	TimeSec            float64        `json:"timeSec"`
	ObjectCount        int            `json:"objectCount"`
	Findings           []ProbeFinding `json:"findings,omitempty"`
	HasHardFailure     bool           `json:"hasHardFailure"`
}

// ValidateAndClassifyRuntimeProbe enforces host-side trust boundaries on untrusted
// iframe probe responses and classifies overlaps/clipping into four honest categories.
func ValidateAndClassifyRuntimeProbe(
	snap RuntimeProbeSnapshot,
	expectedRequestID string,
	expectedRunSessionID string,
) RuntimeProbeAssessment {
	res := RuntimeProbeAssessment{
		UntrustedInputNote: "probe data originates from sandboxed iframe and is advisory only; never authorizes code execution or bypasses server security checks",
		TimeSec:            snap.TimeSec,
	}

	if expectedRequestID != "" && snap.RequestID != expectedRequestID {
		res.RejectionReason = "requestId mismatch (possible stale or forged response)"
		return res
	}
	if expectedRunSessionID != "" && snap.RunSessionID != expectedRunSessionID {
		res.RejectionReason = "runSessionId mismatch (possible cross-session response)"
		return res
	}
	if snap.RawByteSize > MaxProbePayloadBytes {
		res.RejectionReason = fmt.Sprintf("probe payload %d bytes exceeds hard limit %d", snap.RawByteSize, MaxProbePayloadBytes)
		return res
	}
	if len(snap.Objects) > MaxProbeObjects {
		res.RejectionReason = fmt.Sprintf("probe object count %d exceeds hard limit %d", len(snap.Objects), MaxProbeObjects)
		return res
	}
	if math.IsNaN(snap.TimeSec) || math.IsInf(snap.TimeSec, 0) || snap.TimeSec < 0 {
		res.RejectionReason = "invalid probe timestamp"
		return res
	}

	// Sanitize and validate per-object fields.
	sanitized := make([]RuntimeProbeObject, 0, len(snap.Objects))
	for _, obj := range snap.Objects {
		if strings.TrimSpace(obj.ObjectID) == "" || len(obj.ObjectID) > 64 {
			res.RejectionReason = "invalid objectId in probe payload"
			return res
		}
		if !isFiniteBBox(obj.BBox) {
			res.Findings = append(res.Findings, ProbeFinding{
				Category:      FindingConfirmedTechAnomaly,
				Code:          "non_finite_bbox",
				ObjectIDs:     []string{obj.ObjectID},
				TimeSec:       snap.TimeSec,
				Detail:        "element produced non-finite bounding box coordinates",
				IsHardFailure: true,
			})
			res.HasHardFailure = true
			continue
		}
		if len([]rune(obj.Text)) > MaxProbeTextChars {
			runes := []rune(obj.Text)
			obj.Text = string(runes[:MaxProbeTextChars])
		}
		sanitized = append(sanitized, obj)
	}

	res.Valid = true
	res.ObjectCount = len(sanitized)

	// 1. Check viewport clipping on visible elements.
	for _, obj := range sanitized {
		if !obj.Visible || obj.HiddenByAncestor || obj.EffectiveOpacity <= 0.01 {
			continue
		}
		if obj.Clipped {
			role := strings.ToLower(strings.TrimSpace(obj.Role))
			switch {
			case role == "background" || role == "decoration" || obj.HasClipOrMask:
				res.Findings = append(res.Findings, ProbeFinding{
					Category:  FindingLegitimateArtisticOverlap,
					Code:      "artistic_bleed_or_masked_clip",
					ObjectIDs: []string{obj.ObjectID},
					TimeSec:   snap.TimeSec,
					Detail:    fmt.Sprintf("object %s (%s) extends beyond viewport as background/decoration/masked element", obj.ObjectID, role),
				})
			case obj.EffectiveOpacity < 0.35:
				res.Findings = append(res.Findings, ProbeFinding{
					Category:  FindingLegitimateArtisticOverlap,
					Code:      "transition_edge_entry_exit",
					ObjectIDs: []string{obj.ObjectID},
					TimeSec:   snap.TimeSec,
					Detail:    fmt.Sprintf("object %s is mid-transition (opacity=%.2f) near viewport edge", obj.ObjectID, obj.EffectiveOpacity),
				})
			case isTextRole(role) || strings.TrimSpace(obj.Text) != "":
				res.Findings = append(res.Findings, ProbeFinding{
					Category:  FindingSuspectedLayoutIssue,
					Code:      "suspected_text_viewport_clip",
					ObjectIDs: []string{obj.ObjectID},
					TimeSec:   snap.TimeSec,
					Detail:    fmt.Sprintf("visible text object %s clipped at edges %v", obj.ObjectID, obj.ClippedEdges),
				})
			default:
				res.Findings = append(res.Findings, ProbeFinding{
					Category:  FindingIndeterminate,
					Code:      "indeterminate_non_text_edge_bleed",
					ObjectIDs: []string{obj.ObjectID},
					TimeSec:   snap.TimeSec,
					Detail:    fmt.Sprintf("non-text object %s touches viewport boundary (%v)", obj.ObjectID, obj.ClippedEdges),
				})
			}
		}
	}

	// 2. Pairwise AABB intersection classification (NEVER equates AABB intersection with hard failure).
	for i := 0; i < len(sanitized); i++ {
		a := sanitized[i]
		if !a.Visible || a.HiddenByAncestor || a.EffectiveOpacity <= 0.01 {
			continue
		}
		for j := i + 1; j < len(sanitized); j++ {
			b := sanitized[j]
			if !b.Visible || b.HiddenByAncestor || b.EffectiveOpacity <= 0.01 {
				continue
			}
			ratio := bboxOverlapRatio(a.BBox, b.BBox)
			if ratio <= 0.05 {
				continue
			}

			finding := classifyPairOverlap(a, b, ratio, snap.TimeSec)
			res.Findings = append(res.Findings, finding)
		}
	}

	return res
}

func classifyPairOverlap(a, b RuntimeProbeObject, ratio, timeSec float64) ProbeFinding {
	roleA := strings.ToLower(strings.TrimSpace(a.Role))
	roleB := strings.ToLower(strings.TrimSpace(b.Role))

	// Parent-child nesting is legitimate structural containment.
	if a.ParentObjectID == b.ObjectID || b.ParentObjectID == a.ObjectID {
		return ProbeFinding{
			Category:     FindingLegitimateArtisticOverlap,
			Code:         "parent_child_containment",
			ObjectIDs:    []string{a.ObjectID, b.ObjectID},
			TimeSec:      timeSec,
			OverlapRatio: ratio,
			Detail:       "parent-child nested hierarchy overlap",
		}
	}

	// Background / decoration / watermark layers overlapping foreground are legitimate.
	if roleA == "background" || roleB == "background" || roleA == "decoration" || roleB == "decoration" {
		return ProbeFinding{
			Category:     FindingLegitimateArtisticOverlap,
			Code:         "background_or_decoration_layer",
			ObjectIDs:    []string{a.ObjectID, b.ObjectID},
			TimeSec:      timeSec,
			OverlapRatio: ratio,
			Detail:       "foreground element intentionally layered over background/decoration",
		}
	}

	// Masked / clipped reveal or mid-transition fade-in/out.
	if a.HasClipOrMask || b.HasClipOrMask || a.EffectiveOpacity < 0.35 || b.EffectiveOpacity < 0.35 {
		return ProbeFinding{
			Category:     FindingLegitimateArtisticOverlap,
			Code:         "mask_or_transition_overlap",
			ObjectIDs:    []string{a.ObjectID, b.ObjectID},
			TimeSec:      timeSec,
			OverlapRatio: ratio,
			Detail:       "overlap occurs under active mask/clip-path or low-opacity transition",
		}
	}

	// Rotated text or SVG path AABB overestimates actual ink coverage -> indeterminate.
	if a.Rotated || b.Rotated || (a.IsSVG && a.Tag == "path") || (b.IsSVG && b.Tag == "path") {
		return ProbeFinding{
			Category:     FindingIndeterminate,
			Code:         "rotated_or_svg_path_aabb_overestimate",
			ObjectIDs:    []string{a.ObjectID, b.ObjectID},
			TimeSec:      timeSec,
			OverlapRatio: ratio,
			Detail:       "AABB intersection involves rotated element or SVG path; ink overlap cannot be confirmed from AABB alone",
		}
	}

	// Two visible non-hierarchical text roles overlapping significantly -> suspected layout issue.
	if isTextRole(roleA) && isTextRole(roleB) && ratio >= 0.15 {
		return ProbeFinding{
			Category:     FindingSuspectedLayoutIssue,
			Code:         "suspected_text_text_overlap",
			ObjectIDs:    []string{a.ObjectID, b.ObjectID},
			TimeSec:      timeSec,
			OverlapRatio: ratio,
			Detail:       fmt.Sprintf("visible text objects %s and %s overlap (ratio=%.2f)", a.ObjectID, b.ObjectID, ratio),
		}
	}

	// Text overlapping a hero subject -> suspected layout issue if significant, else indeterminate.
	if (isTextRole(roleA) && roleB == "hero_subject") || (isTextRole(roleB) && roleA == "hero_subject") {
		if ratio >= 0.25 {
			return ProbeFinding{
				Category:     FindingSuspectedLayoutIssue,
				Code:         "suspected_text_subject_occlusion",
				ObjectIDs:    []string{a.ObjectID, b.ObjectID},
				TimeSec:      timeSec,
				OverlapRatio: ratio,
				Detail:       fmt.Sprintf("text and hero_subject AABBs overlap significantly (ratio=%.2f); verify visually", ratio),
			}
		}
	}

	return ProbeFinding{
		Category:     FindingIndeterminate,
		Code:         "indeterminate_aabb_intersection",
		ObjectIDs:    []string{a.ObjectID, b.ObjectID},
		TimeSec:      timeSec,
		OverlapRatio: ratio,
		Detail:       "AABB intersection alone does not confirm visual defect",
	}
}

func isTextRole(role string) bool {
	switch role {
	case "headline", "subtitle", "callout", "label":
		return true
	default:
		return false
	}
}

func isFiniteBBox(b ProbeBBox) bool {
	vals := []float64{b.X, b.Y, b.Width, b.Height}
	for _, v := range vals {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return b.Width >= 0 && b.Height >= 0
}

// bboxOverlapRatio returns intersectionArea / min(areaA, areaB), rounded to 3 decimals.
func bboxOverlapRatio(a, b ProbeBBox) float64 {
	areaA := a.Width * a.Height
	areaB := b.Width * b.Height
	if areaA <= 0 || areaB <= 0 {
		return 0
	}
	x1 := math.Max(a.X, b.X)
	y1 := math.Max(a.Y, b.Y)
	x2 := math.Min(a.X+a.Width, b.X+b.Width)
	y2 := math.Min(a.Y+a.Height, b.Y+b.Height)
	if x2 <= x1 || y2 <= y1 {
		return 0
	}
	inter := (x2 - x1) * (y2 - y1)
	denom := math.Min(areaA, areaB)
	if denom <= 0 {
		return 0
	}
	r := inter / denom
	return math.Round(r*1000) / 1000
}
