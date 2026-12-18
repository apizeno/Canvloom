package critic

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

func makeSolidTestB64(c color.RGBA) string {
	img := image.NewRGBA(image.Rect(0, 0, 64, 36))
	for y := 0; y < 36; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestDeduplicateCapturedFramesProtectsAnomaliesAndTransitions(t *testing.T) {
	grayA := makeSolidTestB64(color.RGBA{120, 120, 120, 255})
	graySame := makeSolidTestB64(color.RGBA{121, 121, 121, 255})
	brightB := makeSolidTestB64(color.RGBA{230, 230, 230, 255})

	frames := []FrameSample{
		{Index: 1, TimeSec: 0.2, Event: "opening", Base64: grayA},
		{Index: 2, TimeSec: 1.5, Event: "scene_mid", Base64: graySame},                // duplicate -> droppable
		{Index: 3, TimeSec: 2.5, Event: "scene_mid", Base64: graySame},                // protected by Layer 1.5 anomaly timestamp!
		{Index: 4, TimeSec: 3.8, Event: "transition_pre", Base64: graySame},           // protected transition -> MUST KEEP
		{Index: 5, TimeSec: 4.5, Event: "scene_mid", Base64: graySame, IsBlank: true}, // blank anomaly -> MUST KEEP
		{Index: 6, TimeSec: 5.5, Event: "scene_mid", Base64: brightB},                 // distinct -> MUST KEEP
		{Index: 7, TimeSec: 7.8, Event: "ending", Base64: brightB},                    // ending -> MUST KEEP
	}

	res := DeduplicateCapturedFrames(frames, []float64{2.5}, 3.5)
	if res.FramesBeforeDedup != 7 || res.FramesAfterDedup != 6 {
		t.Fatalf("expected 7->6 dedup (dropping only t=1.5s), got %d->%d dropped=%v", res.FramesBeforeDedup, res.FramesAfterDedup, res.DroppedTimestamps)
	}
	if len(res.DroppedTimestamps) != 1 || res.DroppedTimestamps[0] != 1.5 {
		t.Fatalf("expected only t=1.5s dropped, got %v", res.DroppedTimestamps)
	}
}

func TestAdaptiveSamplingPreservesCommonAnchorsAndQL2RepairGate(t *testing.T) {
	sp := &spec.MotionSpec{
		SchemaVersion: "2.0",
		Canvas:        spec.CanvasSpec{Width: 1920, Height: 1080, FPS: 60, Duration: 8},
		Scenes: []spec.Scene{
			{ID: "s01", Start: 0, End: 4, Purpose: "a", Visual: "v1", Engine: "gsap-svg"},
			{ID: "s02", Start: 4, End: 8, Purpose: "b", Visual: "v2", Engine: "gsap-svg"},
		},
	}

	plan := BuildAdaptiveSamplingPlan(8, sp, "standard", "gemini.generate", nil, []float64{2.7})
	if plan.MaxLongEdgePx != 512 || plan.MaxFrames != 5 {
		t.Fatalf("expected Gemini adaptive cap 512px / 5 frames, got %dpx / %d", plan.MaxLongEdgePx, plan.MaxFrames)
	}
	foundAnchor := false
	for _, pf := range plan.PlannedFrames {
		if pf.TimeSec == 2.7 {
			foundAnchor = true
		}
	}
	if !foundAnchor {
		t.Fatalf("expected prior common anchor t=2.7s preserved in sampling plan: %+v", plan.PlannedFrames)
	}

	// High-quality draft with subjective-only major suggestion should STOP rather than burn budget.
	score80 := 80.0
	subjCrit := &VisualCritiqueReport{
		EvaluationStatus: "evaluated",
		Passed:           false,
		ArtisticScore:    &score80,
		Defects: []VisualDefect{
			{ID: "d1", Category: "subjective_aesthetic", Severity: "major", Type: "pacing", Evidence: "could feel warmer"},
		},
	}
	dec := DecideQL2Repair(subjCrit, nil, true, 4)
	if dec.Action != "stop_accept" || !dec.SubjectiveOnlyDefects {
		t.Fatalf("expected stop_accept for subjective-only high-quality draft, got %+v", dec)
	}

	// Localized blocking defect on verified bound object should prefer local_patch_first.
	locCrit := &VisualCritiqueReport{
		EvaluationStatus: "evaluated",
		Passed:           false,
		Defects: []VisualDefect{
			{ID: "d2", Category: "vlm_visual_defect", Severity: "major", Type: "text_overlap", ElementHint: "obj-title"},
		},
	}
	bindRep := &ObjectBindingReport{
		Items: []ObjectBindingAuditItem{
			{ObjectID: "obj-title", VerifiedCapabilities: []spec.EditableCapability{{Property: "position", Verified: true}}},
		},
	}
	dec2 := DecideQL2Repair(locCrit, bindRep, true, 4)
	if dec2.Action != "local_patch_first" || len(dec2.TargetObjectIDs) != 1 || dec2.TargetObjectIDs[0] != "obj-title" {
		t.Fatalf("expected local_patch_first targeting obj-title, got %+v", dec2)
	}
}
