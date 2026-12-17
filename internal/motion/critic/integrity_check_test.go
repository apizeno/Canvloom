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

func makePatternPNG(seed int, uniform bool) string {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			if uniform {
				img.Set(x, y, color.RGBA{R: 245, G: 242, B: 234, A: 255})
			} else if x >= (seed*4)%24 && x < ((seed*4)%24)+8 && y >= 8 && y < 24 {
				img.Set(x, y, color.RGBA{R: 20, G: 30, B: 40, A: 255})
			} else {
				img.Set(x, y, color.RGBA{R: 245, G: 242, B: 234, A: 255})
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestEvaluatePieceIntegrityMatrix(t *testing.T) {
	fTrue, fFalse := true, false
	dur8 := 8.0

	// 1. CSP / Runtime not loaded -> INVALID_RENDER (distinct from piece failure)
	r1 := EvaluatePieceIntegrity(IntegrityCheckInput{
		DeclaredDurationSec: 8,
		RuntimeLoaded:       &fFalse,
		GSAPLoaded:          &fFalse,
	})
	if r1.Status != IntegrityInvalidRender || !r1.InvalidRender || r1.Passed {
		t.Fatalf("expected INVALID_RENDER when runtime/GSAP not loaded, got %+v", r1)
	}

	// 2. B02-OFF pattern: normal opening (0.4s, 1.8s), then prolonged blank (3.2s, 4.8s, 6.2s, 7.6s) -> PIECE_INTEGRITY_FAILED
	r2 := EvaluatePieceIntegrity(IntegrityCheckInput{
		DeclaredDurationSec:    8,
		RuntimeLoaded:          &fTrue,
		GSAPLoaded:             &fTrue,
		ActualTimelineDuration: &dur8,
		Capture: &RenderCaptureResult{
			Status: "succeeded",
			Frames: []FrameSample{
				{Index: 1, TimeSec: 0.4, Base64: makePatternPNG(1, false)},
				{Index: 2, TimeSec: 1.8, Base64: makePatternPNG(2, false)},
				{Index: 3, TimeSec: 3.2, Base64: makePatternPNG(0, true), IsBlank: true},
				{Index: 4, TimeSec: 4.8, Base64: makePatternPNG(0, true), IsBlank: true},
				{Index: 5, TimeSec: 6.2, Base64: makePatternPNG(0, true), IsBlank: true},
				{Index: 6, TimeSec: 7.6, Base64: makePatternPNG(0, true), IsBlank: true},
			},
		},
	})
	if r2.Status != IntegrityPieceFailed || r2.InvalidRender || r2.Passed {
		t.Fatalf("expected PIECE_INTEGRITY_FAILED for B02-OFF post-transition blank, got %+v", r2)
	}
	if len(r2.Issues) == 0 || r2.Issues[0].Code != "post_transition_scene_missing" {
		t.Fatalf("expected post_transition_scene_missing code, got %+v", r2.Issues)
	}

	// 3. Legitimate brief blank transition (single frame 0.3s dip) -> PASSED!
	r3 := EvaluatePieceIntegrity(IntegrityCheckInput{
		DeclaredDurationSec:    8,
		RuntimeLoaded:          &fTrue,
		GSAPLoaded:             &fTrue,
		ActualTimelineDuration: &dur8,
		Capture: &RenderCaptureResult{
			Status: "succeeded",
			Frames: []FrameSample{
				{Index: 1, TimeSec: 0.5, Base64: makePatternPNG(1, false)},
				{Index: 2, TimeSec: 2.0, Base64: makePatternPNG(0, true), IsBlank: true},
				{Index: 3, TimeSec: 3.5, Base64: makePatternPNG(2, false)},
				{Index: 4, TimeSec: 6.5, Base64: makePatternPNG(3, false)},
			},
		},
	})
	if r3.Status != IntegrityPassed || !r3.Passed {
		t.Fatalf("expected legitimate brief transition blank to PASS, got %+v", r3)
	}

	// 4. Legitimate minimalist ending static hold (animated 0.5..4.5s, then 2.0s static lockup 5.5..7.5s) -> PASSED!
	holdImg := makePatternPNG(4, false)
	r4 := EvaluatePieceIntegrity(IntegrityCheckInput{
		DeclaredDurationSec:    8,
		RuntimeLoaded:          &fTrue,
		GSAPLoaded:             &fTrue,
		ActualTimelineDuration: &dur8,
		Capture: &RenderCaptureResult{
			Status: "succeeded",
			Frames: []FrameSample{
				{Index: 1, TimeSec: 0.5, Base64: makePatternPNG(1, false)},
				{Index: 2, TimeSec: 2.5, Base64: makePatternPNG(2, false)},
				{Index: 3, TimeSec: 5.5, Base64: holdImg},
				{Index: 4, TimeSec: 7.5, Base64: holdImg},
			},
		},
	})
	if r4.Status != IntegrityPassed || !r4.Passed {
		t.Fatalf("expected legitimate ending lockup hold to PASS, got %+v", r4)
	}

	// 5. Unintended full-piece static (identical frame across 0.4..7.6s + zero probe motion) -> PIECE_INTEGRITY_FAILED!
	staticImg := makePatternPNG(2, false)
	r5 := EvaluatePieceIntegrity(IntegrityCheckInput{
		DeclaredDurationSec:    8,
		RuntimeLoaded:          &fTrue,
		GSAPLoaded:             &fTrue,
		ActualTimelineDuration: &dur8,
		ProbeSnapshots: []RuntimeProbeSnapshot{
			{TimeSec: 0.4, Objects: []RuntimeProbeObject{{ObjectID: "obj-1", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1.0, BBox: ProbeBBox{X: 0.2, Y: 0.2, Width: 0.3, Height: 0.1}}}},
			{TimeSec: 7.6, Objects: []RuntimeProbeObject{{ObjectID: "obj-1", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1.0, BBox: ProbeBBox{X: 0.2, Y: 0.2, Width: 0.3, Height: 0.1}}}},
		},
		Capture: &RenderCaptureResult{
			Status: "succeeded",
			Frames: []FrameSample{
				{Index: 1, TimeSec: 0.4, Base64: staticImg},
				{Index: 2, TimeSec: 3.5, Base64: staticImg},
				{Index: 3, TimeSec: 7.6, Base64: staticImg},
			},
		},
	})
	if r5.Status != IntegrityPieceFailed || r5.Passed {
		t.Fatalf("expected full-piece static to fail integrity check, got %+v", r5)
	}

	// 6. JS runtime error + timeline duration mismatch + declared objects never rendered -> PIECE_INTEGRITY_FAILED
	shortDur := 1.2
	r6 := EvaluatePieceIntegrity(IntegrityCheckInput{
		DeclaredDurationSec:    8,
		RuntimeLoaded:          &fTrue,
		GSAPLoaded:             &fTrue,
		ActualTimelineDuration: &shortDur,
		JSErrors:               []string{"TypeError: Cannot read properties of null"},
		Spec: &spec.MotionSpec{
			SchemaVersion: "2.0",
			Scenes:        []spec.Scene{{ID: "s01", Objects: []spec.SceneObject{{ID: "obj-1"}}}},
		},
		ProbeSnapshots: []RuntimeProbeSnapshot{
			{TimeSec: 1.0, Objects: []RuntimeProbeObject{{ObjectID: "obj-1", ExistsAtRuntime: true, Visible: false, EffectiveOpacity: 0}}},
		},
	})
	if r6.Status != IntegrityPieceFailed || len(r6.Issues) < 3 {
		t.Fatalf("expected 3 blocking issues (js, duration, unrendered objects), got %+v", r6)
	}

	// 7. Insufficient evidence (no frames, no probes, no errors) -> INSUFFICIENT_EVIDENCE (never silently PASSED!)
	r7 := EvaluatePieceIntegrity(IntegrityCheckInput{DeclaredDurationSec: 8})
	if r7.Status != IntegrityInsufficientEvidence || r7.Passed || !r7.InsufficientEvidence || r7.FailureCategory != FailureCategoryInsufficientEvidence {
		t.Fatalf("expected INSUFFICIENT_EVIDENCE when no frames/probes supplied, got %+v", r7)
	}

	// 8. Runtime implementation JS error -> PIECE_INTEGRITY_FAILED with failureCategory=runtime_defect
	r8 := EvaluatePieceIntegrity(IntegrityCheckInput{
		DeclaredDurationSec: 8,
		RuntimeLoaded:       &fTrue,
		GSAPLoaded:          &fTrue,
		JSErrors:            []string{"TypeError in canvloom-primitives.js: wipeTransition failed"},
	})
	if r8.Status != IntegrityPieceFailed || r8.FailureCategory != FailureCategoryRuntimeDefect {
		t.Fatalf("expected runtime_defect failureCategory for primitives JS error, got %+v", r8)
	}
}
