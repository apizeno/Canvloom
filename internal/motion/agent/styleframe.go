package agent

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol"
)

// StyleframeSpec defines a single planned visual Styleframe target (Q4-05).
type StyleframeSpec struct {
	StyleframeID  string   `json:"styleframeId"` // sf-01 | sf-02
	CandidateID   string   `json:"candidateId"`
	SceneID       string   `json:"sceneId"`
	TargetTimeSec float64  `json:"targetTimeSec"`
	AspectRatio   string   `json:"aspectRatio"`
	Width         int      `json:"width"`
	Height        int      `json:"height"`
	VisualSubject string   `json:"visualSubject"`
	Composition   string   `json:"composition"`
	Hierarchy     []string `json:"hierarchy,omitempty"`
	OnScreenCopy  []string `json:"onScreenCopy,omitempty"`
	AssetRefs     []string `json:"assetRefs,omitempty"`
	RenderMethod  string   `json:"renderMethod"` // html_svg_canvas | image_gen
	Usage         string   `json:"usage"`        // reference_only | production_asset
	Feasibility   string   `json:"feasibility"`  // supported | degraded | infeasible
}

// StyleframeCritiqueDimensions holds nullable 0-100 scores for VLM Styleframe review (Q4-08).
type StyleframeCritiqueDimensions struct {
	SubjectAccuracy  *float64 `json:"subjectAccuracy"`
	Composition      *float64 `json:"composition"`
	Typography       *float64 `json:"typography"`
	ColorAndMaterial *float64 `json:"colorAndMaterial"`
	Hierarchy        *float64 `json:"hierarchy"`
	PromptAdherence  *float64 `json:"promptAdherence"`
	Feasibility      *float64 `json:"feasibility"`
}

// StyleframeCritiqueReport records real VLM (or explicit no-vision) review of a rendered Styleframe.
type StyleframeCritiqueReport struct {
	SchemaVersion        string                       `json:"schemaVersion"`    // "1.0"
	EvaluationStatus     string                       `json:"evaluationStatus"` // evaluated | partial | not_evaluated_no_vision | failed
	Passed               bool                         `json:"passed"`
	HasBlockingDefects   bool                         `json:"hasBlockingDefects"`
	Dimensions           StyleframeCritiqueDimensions `json:"dimensions"`
	Defects              []critic.VisualDefect        `json:"defects,omitempty"`
	ExtractedLayoutNotes []string                     `json:"extractedLayoutNotes,omitempty"` // observed layout/subject notes from actual render
	Summary              string                       `json:"summary"`
	Model                string                       `json:"model,omitempty"`
	Usage                *protocol.Usage              `json:"usage,omitempty"`
	Diagnostics          *critic.CritiqueDiagnostics  `json:"diagnostics,omitempty"`
}

// StyleframeArtifact is the persisted, versioned record of one real Styleframe (Q4-05/Q4-06).
// Preserves HTML, rendered image asset ID/SHA-256, technical check, and review evidence.
type StyleframeArtifact struct {
	Spec              StyleframeSpec            `json:"spec"`
	Version           int                       `json:"version"` // 1 = initial, 2 = revised
	HTML              string                    `json:"-"`
	HTMLSHA256        string                    `json:"htmlSha256"`
	HTMLAssetID       string                    `json:"htmlAssetId,omitempty"`   // persisted HTML snapshot in asset.Service
	RenderStatus      string                    `json:"renderStatus"`            // pending | rendered | blank_rejected | render_failed | skipped
	PersistenceStatus string                    `json:"persistenceStatus"`       // pending | persisted | failed | not_configured
	CaptureSource     string                    `json:"captureSource,omitempty"` // client_isolated_sandbox_evidence
	AssetID           string                    `json:"assetId,omitempty"`
	AssetURL          string                    `json:"assetUrl,omitempty"`
	ImageSHA256       string                    `json:"imageSha256,omitempty"`
	ImageWidth        int                       `json:"imageWidth,omitempty"`
	ImageHeight       int                       `json:"imageHeight,omitempty"`
	ImageBytes        int                       `json:"imageBytes,omitempty"`
	ServerBlankChk    bool                      `json:"serverBlankChecked,omitempty"`
	Technical         critic.TechnicalReport    `json:"technical"`
	ReviewStatus      string                    `json:"reviewStatus"` // pending | passed | revised_passed | needs_revision | not_evaluated_no_vision | not_evaluated_budget | user_confirmed | failed
	UserConfirmed     bool                      `json:"userConfirmed,omitempty"`
	Critique          *StyleframeCritiqueReport `json:"critique,omitempty"`
}

// StyleframeConsistencyItem records alignment between one Styleframe and its matching final motion frame (Q4-11).
type StyleframeConsistencyItem struct {
	StyleframeID       string   `json:"styleframeId"`
	SceneID            string   `json:"sceneId"`
	TargetTimeSec      float64  `json:"targetTimeSec"`
	MatchedFrameTime   *float64 `json:"matchedFrameTime,omitempty"`
	SameSubject        *bool    `json:"sameSubject,omitempty"`
	StructurePreserved *bool    `json:"structurePreserved,omitempty"`
	CompositionAligned *bool    `json:"compositionAligned,omitempty"`
	PaletteConsistent  *bool    `json:"paletteConsistent,omitempty"`
	FocusPreserved     *bool    `json:"focusPreserved,omitempty"`
	TextLayoutAligned  *bool    `json:"textLayoutAligned,omitempty"`
	Status             string   `json:"status"` // consistent | minor_drift | major_drift | not_evaluated_no_vision | not_evaluated_budget | anchor_missing
	Notes              string   `json:"notes,omitempty"`
}

// StyleframeConsistencyReport summarizes end-to-end Styleframe -> Final Motion consistency (Q4-11).
type StyleframeConsistencyReport struct {
	Status                string                      `json:"status"` // evaluated | partial | not_evaluated_no_vision | not_evaluated_budget | not_applicable
	ArtDirectionHashMatch bool                        `json:"artDirectionHashMatch"`
	Items                 []StyleframeConsistencyItem `json:"items,omitempty"`
	Summary               string                      `json:"summary,omitempty"`
	Reason                string                      `json:"reason,omitempty"`
}

// PlanStyleframeSpecs deterministically selects 1..count key Styleframe targets from
// the CreativeBrief and MotionSpec (never every scene or every frame).
func PlanStyleframeSpecs(
	count int,
	candidateID string,
	aspectRatio string,
	brief *CreativeBrief,
	sp *spec.MotionSpec,
	analysis TaskAnalysis,
) []StyleframeSpec {
	if count <= 0 || sp == nil || len(sp.Scenes) == 0 {
		return nil
	}
	if count > 2 {
		count = 2
	}
	w, h := spec.DimensionsForRatio(aspectRatio)
	// Scale to crisp preview dimensions (long edge 960px).
	if w >= h && w > 960 {
		h = int(float64(h) * 960.0 / float64(w))
		w = 960
	} else if h > w && h > 960 {
		w = int(float64(w) * 960.0 / float64(h))
		h = 960
	}

	// Pick hero scene first (prefer middle/climax scene, e.g., scene 2 of 4 for B01 exploded cutaway / B02 core diagram).
	heroIdx := 0
	if len(sp.Scenes) >= 3 {
		heroIdx = 1
	} else if len(sp.Scenes) == 2 {
		heroIdx = 1
	}
	// If brief specified explicit Priority-1 KeyFrameTarget, honor its sceneId if present.
	if brief != nil {
		for _, kf := range brief.KeyFramesSpec {
			if kf.Priority == 1 {
				for idx, sc := range sp.Scenes {
					if sc.ID == kf.SceneID {
						heroIdx = idx
						break
					}
				}
				break
			}
		}
	}

	selectedIndices := []int{heroIdx}
	if count >= 2 && len(sp.Scenes) >= 2 {
		secIdx := 0
		if heroIdx == 0 {
			secIdx = len(sp.Scenes) - 1
		}
		selectedIndices = append(selectedIndices, secIdx)
	}

	out := make([]StyleframeSpec, 0, len(selectedIndices))
	for i, sIdx := range selectedIndices {
		sc := sp.Scenes[sIdx]
		mid := sc.Start + (sc.End-sc.Start)*0.5
		if mid < 0.2 {
			mid = 0.2
		}
		subj := sc.Visual
		comp := sp.ArtDirection.Composition
		var hierarchy []string
		if brief != nil {
			if len(brief.Subjects) > 0 {
				subj = brief.Subjects[0].Name + ": " + brief.Subjects[0].Structure
			}
			if brief.Composition.FocalZone != "" {
				comp = brief.Composition.FocalZone + "; " + brief.Composition.TextAndLabelZones
			}
			hierarchy = append([]string(nil), brief.Composition.Hierarchy...)
		}
		out = append(out, StyleframeSpec{
			StyleframeID:  fmt.Sprintf("sf-%02d", i+1),
			CandidateID:   candidateID,
			SceneID:       sc.ID,
			TargetTimeSec: float64(int(mid*100+0.5)) / 100.0,
			AspectRatio:   aspectRatio,
			Width:         w,
			Height:        h,
			VisualSubject: subj,
			Composition:   comp,
			Hierarchy:     hierarchy,
			RenderMethod:  "html_svg_canvas",
			Usage:         "reference_only",
			Feasibility:   "supported",
		})
	}
	return out
}

// StyleframeCritiqueJSONSchema returns a strict JSON Schema for VLM Styleframe review.
func StyleframeCritiqueJSONSchema() map[string]any {
	nullableNum := map[string]any{"type": []string{"number", "null"}}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"passed", "summary", "dimensions", "defects", "extractedLayoutNotes"},
		"properties": map[string]any{
			"passed":  map[string]any{"type": "boolean"},
			"summary": map[string]any{"type": "string"},
			"dimensions": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required":             []string{"subjectAccuracy", "composition", "typography", "colorAndMaterial", "hierarchy", "promptAdherence", "feasibility"},
				"properties": map[string]any{
					"subjectAccuracy":  nullableNum,
					"composition":      nullableNum,
					"typography":       nullableNum,
					"colorAndMaterial": nullableNum,
					"hierarchy":        nullableNum,
					"promptAdherence":  nullableNum,
					"feasibility":      nullableNum,
				},
			},
			"defects": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"id", "category", "type", "severity", "elementHint", "evidence", "suggestion"},
					"properties": map[string]any{
						"id":          map[string]any{"type": "string"},
						"category":    map[string]any{"type": "string", "enum": []string{"vlm_visual_defect", "subjective_aesthetic"}},
						"type":        map[string]any{"type": "string"},
						"severity":    map[string]any{"type": "string", "enum": []string{"critical", "major", "minor"}},
						"elementHint": map[string]any{"type": "string"},
						"evidence":    map[string]any{"type": "string"},
						"suggestion":  map[string]any{"type": "string"},
					},
				},
			},
			"extractedLayoutNotes": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "string"},
			},
		},
	}
}

// ParseStyleframeCritique parses VLM Styleframe review JSON and authoritatively
// computes Passed & HasBlockingDefects on the backend (blocking defects can never
// be disguised as passed).
func ParseStyleframeCritique(raw, refusal, modelID string) (*StyleframeCritiqueReport, error) {
	if cat, reason := critic.DetectImageInabilityOrRefusal(raw, refusal); cat != "" {
		return nil, fmt.Errorf("%s: %s", cat, reason)
	}
	s := extractJSONObject(raw)
	if s == "" {
		return nil, fmt.Errorf("invalid_json: no JSON object in styleframe critique")
	}
	var parsed struct {
		Passed               bool                         `json:"passed"`
		Summary              string                       `json:"summary"`
		Dimensions           StyleframeCritiqueDimensions `json:"dimensions"`
		Defects              []critic.VisualDefect        `json:"defects"`
		ExtractedLayoutNotes []string                     `json:"extractedLayoutNotes"`
	}
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		return nil, fmt.Errorf("invalid_json: %w", err)
	}

	hasBlocking := false
	for i := range parsed.Defects {
		d := &parsed.Defects[i]
		d.Evidence = critic.SanitizeSnippet(d.Evidence, 220)
		d.Suggestion = critic.SanitizeSnippet(d.Suggestion, 220)
		if critic.IsBlockingVisualDefect(*d) {
			hasBlocking = true
		}
	}

	// Authoritative backend pass rule: blocking defects ALWAYS force Passed=false.
	// Also check average of non-null dimensions >= 75 when available.
	vals := []*float64{
		parsed.Dimensions.SubjectAccuracy,
		parsed.Dimensions.Composition,
		parsed.Dimensions.Typography,
		parsed.Dimensions.ColorAndMaterial,
		parsed.Dimensions.Hierarchy,
		parsed.Dimensions.PromptAdherence,
		parsed.Dimensions.Feasibility,
	}
	sum := 0.0
	cnt := 0
	for _, v := range vals {
		if v != nil {
			sum += *v
			cnt++
		}
	}
	evalStatus := "evaluated"
	if cnt == 0 {
		evalStatus = "partial"
	} else if cnt < len(vals) {
		evalStatus = "partial"
	}

	authoritativePass := !hasBlocking && cnt > 0 && (sum/float64(cnt)) >= 75.0
	return &StyleframeCritiqueReport{
		SchemaVersion:        "1.0",
		EvaluationStatus:     evalStatus,
		Passed:               authoritativePass,
		HasBlockingDefects:   hasBlocking,
		Dimensions:           parsed.Dimensions,
		Defects:              parsed.Defects,
		ExtractedLayoutNotes: parsed.ExtractedLayoutNotes,
		Summary:              critic.SanitizeSnippet(parsed.Summary, 300),
		Model:                modelID,
	}, nil
}

// buildStyleframeDesignNote distills concrete visual & layout anchors from an
// actually rendered Styleframe artifact for FrozenArtDirection and Implementer.
func buildStyleframeDesignNote(sf StyleframeArtifact) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("[%s scene=%s t=%.2fs %dx%d usage=%s asset=%s sha256=%.12s]",
		sf.Spec.StyleframeID, sf.Spec.SceneID, sf.Spec.TargetTimeSec,
		sf.ImageWidth, sf.ImageHeight, sf.Spec.Usage, sf.AssetID, sf.ImageSHA256))
	if sf.Spec.VisualSubject != "" {
		parts = append(parts, "subject="+sf.Spec.VisualSubject)
	}
	if sf.Spec.Composition != "" {
		parts = append(parts, "composition="+sf.Spec.Composition)
	}
	if sf.Critique != nil && len(sf.Critique.ExtractedLayoutNotes) > 0 {
		parts = append(parts, "observed="+strings.Join(sf.Critique.ExtractedLayoutNotes, "; "))
	}
	return strings.Join(parts, " | ")
}

// ExtractBoundedSVGSubjectSnippet extracts a compact, sanitized SVG subject snippet
// from a verified static Styleframe HTML for text-only Implementer guidance (Q4 req #4).
// Strictly bounded in size so it never bloats Implementer context.
func ExtractBoundedSVGSubjectSnippet(sf StyleframeArtifact, maxChars int) string {
	if sf.RenderStatus != "rendered" || !sf.Technical.Passed || sf.HTML == "" {
		return ""
	}
	if maxChars <= 0 {
		maxChars = 1600
	}
	lower := strings.ToLower(sf.HTML)
	start := strings.Index(lower, "<svg")
	end := strings.LastIndex(lower, "</svg>")
	if start < 0 || end <= start {
		return ""
	}
	svg := strings.TrimSpace(sf.HTML[start : end+len("</svg>")])
	if len(svg) <= maxChars {
		return svg
	}
	// If SVG is larger than budget, return only its opening <svg ...> + <defs> / top group IDs summary.
	var summary strings.Builder
	summary.WriteString(fmt.Sprintf("<!-- Styleframe %s SVG structure summary (full SVG %d chars exceeded %d-char snippet budget; preserve viewBox, coordinate system, and group hierarchy) -->\n", sf.Spec.StyleframeID, len(svg), maxChars))
	if gt := strings.Index(svg, ">"); gt > 0 && gt < 300 {
		summary.WriteString(svg[:gt+1])
	}
	return summary.String()
}
