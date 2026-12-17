package patch

import (
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

func makePatchTestFixture() (string, *spec.MotionSpec) {
	sp := &spec.MotionSpec{
		SchemaVersion: "2.0",
		Title:         "Patch Test",
		Intent:        spec.Intent{Type: "knowledge-explainer", Objective: "Test local patch"},
		Canvas:        spec.CanvasSpec{Width: 1920, Height: 1080, FPS: 60, Duration: 8},
		ArtDirection:  spec.ArtDirection{Concept: "Clean", Palette: []string{"#F4F2EB", "#182A34"}},
		Scenes: []spec.Scene{
			{
				ID: "s01", Start: 0, End: 8, Purpose: "demo", Visual: "demo", Engine: "gsap-svg",
				Objects: []spec.SceneObject{
					{ID: "obj-title", Label: "Title", Role: "headline", RenderKind: "html", ZIndex: 20, Lifecycle: [2]float64{0.2, 7.5}, CopyText: "Old Title", EditableProps: []string{"text", "position", "scale", "color", "visibility", "zIndex", "timing"}},
					{ID: "obj-hero", Label: "Hero", Role: "hero_subject", RenderKind: "svg", ZIndex: 10, Lifecycle: [2]float64{0.5, 7.8}, DependsOn: []string{"obj-title"}, EditableProps: []string{"position", "scale", "color", "zIndex", "subtree"}},
					{ID: "obj-canvas", Label: "FX", Role: "decoration", RenderKind: "canvas-custom", Lifecycle: [2]float64{0, 8}, EditableProps: []string{"text", "position"}},
				},
			},
		},
	}
	sp.Normalize(8, "16:9")

	doc := `<!doctype html><html><head><meta charset="utf-8"></head><body>
		<div data-cv-scene="s01">
			<h1 data-cv-obj="obj-title" data-cv-text="obj-title">Old Title</h1>
			<svg viewBox="0 0 1920 1080">
				<g data-cv-obj="obj-hero"><rect id="hero-core" width="120" height="80" fill="#182A34"/></g>
			</svg>
			<canvas data-cv-obj="obj-canvas" width="960" height="540"></canvas>
		</div>
		<script>
			const CV_TIMINGS = { "obj-title": { start: 0.2, end: 7.5 } };
			const tl = gsap.timeline({ paused: true });
			tl.to('#hero-core', { x: 40, duration: 2 }, CV_TIMINGS["obj-title"].start);
			window.CanvloomMotion.registerTimeline(tl, 8);
		</script>
	</body></html>`
	return doc, sp
}

func TestPatchEngineAllSevenOpsAndSecurityBoundaries(t *testing.T) {
	doc, sp := makePatchTestFixture()

	strPtr := func(s string) *string { return &s }
	f64Ptr := func(f float64) *float64 { return &f }
	intPtr := func(n int) *int { return &n }
	boolPtr := func(b bool) *bool { return &b }

	// 1-6: Apply set_text, set_transform, set_style, set_z_index, set_visibility, set_timing atomically.
	res, err := ApplyPatch(doc, sp, MotionPatchRequest{
		Source:          "user_direct",
		TargetObjectIDs: []string{"obj-title"},
		Ops: []MotionPatchOp{
			{Op: OpSetText, ObjectID: "obj-title", Text: strPtr("New Crisp Title")},
			{Op: OpSetTransform, ObjectID: "obj-title", DX: f64Ptr(24), DY: f64Ptr(-12), Scale: f64Ptr(1.15)},
			{Op: OpSetStyle, ObjectID: "obj-title", Color: strPtr("#0F766E")},
			{Op: OpSetZIndex, ObjectID: "obj-title", ZIndex: intPtr(45)},
			{Op: OpSetVisibility, ObjectID: "obj-title", Visible: boolPtr(true)},
			{Op: OpSetTiming, ObjectID: "obj-title", StartSec: f64Ptr(0.35), EndSec: f64Ptr(7.2)},
		},
	})
	if err != nil || !res.Applied || !res.NonTargetCheckPassed {
		t.Fatalf("expected atomic patch success, err=%v res=%+v", err, res)
	}
	if !strings.Contains(res.NewHTML, "New Crisp Title") || !strings.Contains(res.NewHTML, "translate: 24.0px -12.0px") {
		t.Fatalf("patched HTML missing expected text/transform")
	}
	if !strings.Contains(res.NewHTML, "start: 0.35") || !strings.Contains(res.NewHTML, "end: 7.20") {
		t.Fatalf("patched HTML missing updated CV_TIMINGS")
	}
	if res.NewSpec.Scenes[0].Objects[0].CopyText != "New Crisp Title" || res.NewSpec.Scenes[0].Objects[0].ZIndex != 45 {
		t.Fatalf("spec not synchronized with patch: %+v", res.NewSpec.Scenes[0].Objects[0])
	}

	// 7: replace_object_subtree (valid SVG preserving #hero-core referenced by script).
	subRes, err := ApplyPatch(res.NewHTML, res.NewSpec, MotionPatchRequest{
		Source:          "user_nl_local",
		TargetObjectIDs: []string{"obj-hero"},
		Ops: []MotionPatchOp{
			{Op: OpReplaceObjectSubtree, ObjectID: "obj-hero", ReplacementHTML: strPtr(`<g data-cv-obj="obj-hero"><rect id="hero-core" width="160" height="90" fill="#0F766E"/></g>`)},
		},
	})
	if err != nil || !subRes.Applied || !subRes.NonTargetCheckPassed {
		t.Fatalf("expected valid subtree replacement, err=%v", err)
	}

	// Negative 1: replace_object_subtree dropping #hero-core referenced by script must be rejected!
	_, err = ApplyPatch(doc, sp, MotionPatchRequest{
		Source:          "user_nl_local",
		TargetObjectIDs: []string{"obj-hero"},
		Ops: []MotionPatchOp{
			{Op: OpReplaceObjectSubtree, ObjectID: "obj-hero", ReplacementHTML: strPtr(`<g data-cv-obj="obj-hero"><circle r="40"/></g>`)},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "broken_animation_selector_dependency") {
		t.Fatalf("expected broken_animation_selector_dependency rejection, got: %v", err)
	}

	// Negative 2: malicious script / onerror / CSS url() / external SVG use must all be rejected!
	maliciousPayloads := []string{
		`<g data-cv-obj="obj-hero"><script>alert(1)</script><rect id="hero-core"/></g>`,
		`<g data-cv-obj="obj-hero" onclick="evil()"><rect id="hero-core"/></g>`,
		`<g data-cv-obj="obj-hero" style="background:url(https://evil.test/x)"><rect id="hero-core"/></g>`,
		`<g data-cv-obj="obj-hero"><use href="https://evil.test/sprite.svg#a"/><rect id="hero-core"/></g>`,
	}
	for _, bad := range maliciousPayloads {
		if _, err := ApplyPatch(doc, sp, MotionPatchRequest{
			Source:          "user_nl_local",
			TargetObjectIDs: []string{"obj-hero"},
			Ops:             []MotionPatchOp{{Op: OpReplaceObjectSubtree, ObjectID: "obj-hero", ReplacementHTML: strPtr(bad)}},
		}); err == nil {
			t.Errorf("expected malicious payload rejected: %s", bad)
		}
	}

	// Negative 3: canvas-custom object must be rejected from DOM patching.
	if _, err := ApplyPatch(doc, sp, MotionPatchRequest{
		Source:          "user_direct",
		TargetObjectIDs: []string{"obj-canvas"},
		Ops:             []MotionPatchOp{{Op: OpSetText, ObjectID: "obj-canvas", Text: strPtr("Nope")}},
	}); err == nil || !strings.Contains(err.Error(), "canvas-custom") {
		t.Fatalf("expected canvas-custom rejection, got: %v", err)
	}

	// Negative 4: timing op on object without CV_TIMINGS must return timing_not_deterministically_editable.
	timRes, err := ApplyPatch(doc, sp, MotionPatchRequest{
		Source:          "user_direct",
		TargetObjectIDs: []string{"obj-hero"},
		Ops:             []MotionPatchOp{{Op: OpSetTiming, ObjectID: "obj-hero", StartSec: f64Ptr(1.0), EndSec: f64Ptr(6.0)}},
	})
	if err == nil || timRes.FallbackReason != "timing_not_deterministically_editable" {
		t.Fatalf("expected timing_not_deterministically_editable, err=%v reason=%q", err, timRes.FallbackReason)
	}
}
