package critic

import (
	"bytes"
	"encoding/base64"
	"image"
	"math"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// QualityLoopV2Status strictly separates six orthogonal evaluation/execution dimensions
// so technical pass, visual evaluation, content evaluation, repair, selection, and rollback
// are never conflated into a single ambiguous status enum (M5).
type QualityLoopV2Status struct {
	TechnicalStatus         string `json:"technicalStatus"`         // passed | failed
	VisualEvaluationStatus  string `json:"visualEvaluationStatus"`  // visually_passed | visually_failed | partial | not_visually_evaluated | evaluation_failed | skipped_budget
	ContentEvaluationStatus string `json:"contentEvaluationStatus"` // evaluated | not_evaluated
	RepairStatus            string `json:"repairStatus"`            // not_needed | local_repaired | full_repaired | repair_failed | skipped_budget
	SelectionStatus         string `json:"selectionStatus"`         // kept_initial | promoted_repaired | rolled_back_to_best | user_edited
	RolledBack              bool   `json:"rolledBack"`
	RollbackReason          string `json:"rollbackReason,omitempty"`
}

// FrameDedupResult transparently records safe frame deduplication counts and dropped timestamps.
type FrameDedupResult struct {
	Frames            []FrameSample `json:"frames"`
	FramesBeforeDedup int           `json:"framesBeforeDedup"`
	FramesAfterDedup  int           `json:"framesAfterDedup"`
	DroppedTimestamps []float64     `json:"droppedTimestamps,omitempty"`
}

// QL2RepairDecision captures the on-demand repair gate and local-patch-first routing outcome.
type QL2RepairDecision struct {
	Action                string   `json:"action"` // stop_accept | local_patch_first | full_repair_fallback | stop_budget
	Reason                string   `json:"reason"`
	TargetObjectIDs       []string `json:"targetObjectIds,omitempty"`
	BlockingDefectCount   int      `json:"blockingDefectCount"`
	SubjectiveOnlyDefects bool     `json:"subjectiveOnlyDefects"`
}

// BuildAdaptiveSamplingPlan constructs a protocol-aware sampling plan while preserving
// common anchor timestamps from prior rounds so before/after critiques remain comparable.
// Note: Gemini 512px / 5-8 frame defaults are experimental hypotheses pending live validation.
func BuildAdaptiveSamplingPlan(
	durationSec int,
	sp *spec.MotionSpec,
	mode string,
	protocolType string,
	anchors []spec.StyleframeRef,
	priorAnchors []float64,
) SamplingPlan {
	plan := BuildSamplingPlanWithAnchors(durationSec, sp, mode, anchors)
	isGemini := strings.EqualFold(strings.TrimSpace(protocolType), "gemini.generate")
	if isGemini {
		plan.MaxLongEdgePx = 512
		plan.JPEGQuality = 0.75
		targetCap := 5
		if strings.EqualFold(strings.TrimSpace(mode), "pro") {
			targetCap = 8
			plan.JPEGQuality = 0.78
		}
		if plan.MaxFrames > targetCap {
			plan.MaxFrames = targetCap
		}
		if len(plan.PlannedFrames) > plan.MaxFrames {
			// Keep opening, ending, and evenly spaced middle frames up to MaxFrames.
			kept := make([]PlannedFrame, 0, plan.MaxFrames)
			kept = append(kept, plan.PlannedFrames[0])
			if plan.MaxFrames > 2 {
				step := float64(len(plan.PlannedFrames)-2) / float64(plan.MaxFrames-2)
				for i := 0; i < plan.MaxFrames-2; i++ {
					idx := 1 + int(math.Floor(float64(i)*step))
					if idx >= len(plan.PlannedFrames)-1 {
						idx = len(plan.PlannedFrames) - 2
					}
					kept = append(kept, plan.PlannedFrames[idx])
				}
			}
			kept = append(kept, plan.PlannedFrames[len(plan.PlannedFrames)-1])
			for i := range kept {
				kept[i].Index = i + 1
			}
			plan.PlannedFrames = kept
		}
	}

	// Inject prior common anchor timestamps if missing (preserving repair comparability).
	for _, pt := range priorAnchors {
		covered := false
		for _, pf := range plan.PlannedFrames {
			if math.Abs(pf.TimeSec-pt) <= 0.35 {
				covered = true
				break
			}
		}
		if !covered && len(plan.PlannedFrames) < MaxFramesPro {
			plan.PlannedFrames = append(plan.PlannedFrames, PlannedFrame{
				Index:   len(plan.PlannedFrames) + 1,
				TimeSec: math.Round(pt*100) / 100,
				Event:   "prior_defect_anchor",
				Reason:  "common anchor preserved for before/after repair comparability",
			})
		}
	}
	return plan
}

var protectedDedupEvents = map[string]bool{
	"opening":             true,
	"ending":              true,
	"transition_pre":      true,
	"transition_post":     true,
	"styleframe_anchor":   true,
	"prior_defect_anchor": true,
}

// DeduplicateCapturedFrames removes adjacent near-static duplicate frames while strictly
// protecting opening/ending/transitions/anchors, blank frames, and any timestamp flagged
// by Layer 1.5 runtime probes (transient overlaps, clipping, or anomalies).
func DeduplicateCapturedFrames(
	frames []FrameSample,
	protectedTimestamps []float64,
	minPixelDiffThreshold float64,
) FrameDedupResult {
	if minPixelDiffThreshold <= 0 {
		minPixelDiffThreshold = 3.5 // 0-255 mean L1 luma difference threshold
	}
	res := FrameDedupResult{
		FramesBeforeDedup: len(frames),
	}
	if len(frames) <= 2 {
		res.Frames = append([]FrameSample(nil), frames...)
		res.FramesAfterDedup = len(res.Frames)
		return res
	}

	isProtected := func(f FrameSample) bool {
		if f.IsBlank || protectedDedupEvents[strings.ToLower(strings.TrimSpace(f.Event))] {
			return true
		}
		for _, pt := range protectedTimestamps {
			if math.Abs(f.TimeSec-pt) <= 0.4 {
				return true
			}
		}
		return false
	}

	kept := make([]FrameSample, 0, len(frames))
	var prevGrid []float64

	for i, f := range frames {
		grid := downsampleFrameLumaGrid(f.Base64)
		if i == 0 || i == len(frames)-1 || isProtected(f) || prevGrid == nil || grid == nil {
			kept = append(kept, f)
			prevGrid = grid
			continue
		}
		diff := meanAbsGridDiff(prevGrid, grid)
		if diff < minPixelDiffThreshold {
			res.DroppedTimestamps = append(res.DroppedTimestamps, f.TimeSec)
			continue
		}
		kept = append(kept, f)
		prevGrid = grid
	}

	res.Frames = kept
	res.FramesAfterDedup = len(kept)
	return res
}

// DecideQL2Repair implements on-demand repair gating and local-patch-first routing.
// High-quality drafts with zero critical/objective-major defects stop cleanly instead of
// burning remaining budget on low-ROI full regenerations.
func DecideQL2Repair(
	critique *VisualCritiqueReport,
	bindingRep *ObjectBindingReport,
	localPatchAvailable bool,
	remainingCalls int,
) QL2RepairDecision {
	if critique == nil {
		return QL2RepairDecision{Action: "stop_accept", Reason: "no visual critique report available"}
	}
	if critique.EvaluationStatus != "evaluated" && critique.EvaluationStatus != "partial" {
		return QL2RepairDecision{Action: "stop_accept", Reason: "visual critique did not complete (" + critique.EvaluationStatus + ")"}
	}
	if critique.Passed {
		return QL2RepairDecision{Action: "stop_accept", Reason: "visual critique passed quality gate with zero blocking defects"}
	}

	blocking := 0
	subjectiveMajor := 0
	var localizedObjects []string
	editableSet := make(map[string]bool)
	if bindingRep != nil {
		for _, it := range bindingRep.Items {
			for _, vc := range it.VerifiedCapabilities {
				if vc.Verified {
					editableSet[it.ObjectID] = true
					break
				}
			}
		}
	}

	for _, d := range critique.Defects {
		if IsBlockingVisualDefect(d) {
			blocking++
			if hint := strings.TrimSpace(d.ElementHint); hint != "" && editableSet[hint] {
				localizedObjects = append(localizedObjects, hint)
			}
		} else if d.Severity == "major" && d.Category == "subjective_aesthetic" {
			subjectiveMajor++
		}
	}

	// High-quality draft gate: if zero blocking objective defects exist and score is already strong (>= 78),
	// stop rather than triggering an expensive full rewrite for subjective suggestions alone.
	if blocking == 0 {
		if critique.ArtisticScore != nil && *critique.ArtisticScore >= 78.0 {
			return QL2RepairDecision{
				Action:                "stop_accept",
				Reason:                "high_quality_draft_subjective_only: zero blocking objective defects; stopping to avoid low-ROI rewrite",
				SubjectiveOnlyDefects: subjectiveMajor > 0,
			}
		}
		if subjectiveMajor == 0 {
			return QL2RepairDecision{
				Action: "stop_accept",
				Reason: "no critical or major visual defects to repair",
			}
		}
	}

	if remainingCalls < 2 {
		return QL2RepairDecision{
			Action:              "stop_budget",
			Reason:              "insufficient remaining call budget for repair + re-verify cycle",
			BlockingDefectCount: blocking,
		}
	}

	if localPatchAvailable && len(localizedObjects) > 0 && len(localizedObjects) == blocking {
		return QL2RepairDecision{
			Action:              "local_patch_first",
			Reason:              "all blocking defects map to verified bound objects; preferring local patch",
			TargetObjectIDs:     localizedObjects,
			BlockingDefectCount: blocking,
		}
	}

	return QL2RepairDecision{
		Action:              "full_repair_fallback",
		Reason:              "defects are global or lack verified object localization; falling back to bounded full repair",
		BlockingDefectCount: blocking,
	}
}

func downsampleFrameLumaGrid(b64 string) []float64 {
	if strings.TrimSpace(b64) == "" {
		return nil
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	const cols, rows = 16, 9
	grid := make([]float64, 0, cols*rows)
	for r := 0; r < rows; r++ {
		y := b.Min.Y + ((r*2+1)*h)/(rows*2)
		for c := 0; c < cols; c++ {
			x := b.Min.X + ((c*2+1)*w)/(cols*2)
			r16, g16, b16, _ := img.At(x, y).RGBA()
			luma := 0.2126*float64(r16>>8) + 0.7152*float64(g16>>8) + 0.0722*float64(b16>>8)
			grid = append(grid, luma)
		}
	}
	return grid
}

func meanAbsGridDiff(a, b []float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 255
	}
	sum := 0.0
	for i := range a {
		sum += math.Abs(a[i] - b[i])
	}
	return sum / float64(len(a))
}
