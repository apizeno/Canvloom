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

func TestM4P118SetImageFrameSingleAxisPreservationAndSVGRejection(t *testing.T) {
	f64Ptr := func(v float64) *float64 { return &v }
	strPtr := func(v string) *string { return &v }
	sp := &spec.MotionSpec{
		SchemaVersion: spec.SchemaVersionV2,
		Title:         "M4 P1-18 Image Frame Parity",
		Canvas:        spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 4},
		Scenes: []spec.Scene{
			{
				ID: "s01", Start: 0, End: 4,
				Objects: []spec.SceneObject{
					{
						ID: "obj-html-img", Label: "HTML Image", Role: "hero_subject", RenderKind: "image_layer",
						Lifecycle: [2]float64{0, 4}, EditableProps: []string{"replace_asset", "set_image_frame"},
					},
					{
						ID: "obj-svg-img", Label: "SVG Image", Role: "decoration", RenderKind: "image_layer",
						Lifecycle: [2]float64{0, 4}, EditableProps: []string{"replace_asset", "set_image_frame"},
					},
				},
			},
		},
	}
	doc := `<!doctype html><html><head><meta charset="utf-8"></head><body>
<div data-cv-scene="s01">
  <img id="img1" data-cv-obj="obj-html-img" data-cv-asset-id="ast_1" src="/api/v1/assets/ast_1/content" style="width:300px;height:200px;" />
  <svg width="300" height="200"><image id="svgimg1" data-cv-obj="obj-svg-img" data-cv-asset-id="ast_2" href="/api/v1/assets/ast_2/content" width="300" height="200" /></svg>
</div>
<script>const tl=gsap.timeline({paused:true});tl.to('#img1',{x:10,duration:4});CanvloomMotion.registerTimeline(tl,4);</script>
</body></html>`

	// 1. Single-axis posX=20 on HTML <img> -> posY defaults to 50.0, both recorded in Spec & CSS.
	res1, err := ApplyPatch(doc, sp, MotionPatchRequest{
		Source:          "user_direct",
		TargetObjectIDs: []string{"obj-html-img"},
		Ops:             []MotionPatchOp{{Op: OpSetImageFrame, ObjectID: "obj-html-img", PosX: f64Ptr(20)}},
	})
	if err != nil || !res1.Applied {
		t.Fatalf("step 1 posX=20 failed: err=%v res=%+v", err, res1)
	}
	if !strings.Contains(res1.NewHTML, "object-position: 20.0% 50.0% !important") {
		t.Fatalf("expected object-position 20.0%% 50.0%% after posX=20, html=%s", res1.NewHTML)
	}

	// 2. Subsequent single-axis posY=80 on HTML <img> -> MUST preserve posX=20.0 (never reset to 50.0)!
	res2, err := ApplyPatch(res1.NewHTML, res1.NewSpec, MotionPatchRequest{
		Source:          "user_direct",
		TargetObjectIDs: []string{"obj-html-img"},
		Ops:             []MotionPatchOp{{Op: OpSetImageFrame, ObjectID: "obj-html-img", PosY: f64Ptr(80)}},
	})
	if err != nil || !res2.Applied {
		t.Fatalf("step 2 posY=80 failed: err=%v res=%+v", err, res2)
	}
	if !strings.Contains(res2.NewHTML, "object-position: 20.0% 80.0% !important") {
		t.Fatalf("P1-18: expected preserved posX=20.0%% with new posY=80.0%%, html=%s", res2.NewHTML)
	}
	frame := res2.NewSpec.Scenes[0].Objects[0].AssetBinding.Frame
	if frame == nil || frame.PosX == nil || frame.PosY == nil || *frame.PosX != 20 || *frame.PosY != 80 {
		t.Fatalf("P1-18: MotionSpec frame mismatch with rendered CSS: %+v", frame)
	}

	// 3. SVG <image> with posX MUST be explicitly rejected (never mutate Spec without real rendering)!
	svgBad, err := ApplyPatch(res2.NewHTML, res2.NewSpec, MotionPatchRequest{
		Source:          "user_direct",
		TargetObjectIDs: []string{"obj-svg-img"},
		Ops:             []MotionPatchOp{{Op: OpSetImageFrame, ObjectID: "obj-svg-img", PosX: f64Ptr(30)}},
	})
	if err == nil || svgBad.FallbackReason != "svg_image_position_unsupported" {
		t.Fatalf("P1-18: expected svg_image_position_unsupported for SVG <image> posX, err=%v reason=%q", err, svgBad.FallbackReason)
	}

	// 4. SVG <image> with supported fit="cover" + cropInset succeeds with preserveAspectRatio & clip-path.
	crop := [4]float64{5, 10, 5, 10}
	svgOK, err := ApplyPatch(res2.NewHTML, res2.NewSpec, MotionPatchRequest{
		Source:          "user_direct",
		TargetObjectIDs: []string{"obj-svg-img"},
		Ops:             []MotionPatchOp{{Op: OpSetImageFrame, ObjectID: "obj-svg-img", Fit: strPtr("cover"), CropInset: &crop}},
	})
	if err != nil || !svgOK.Applied {
		t.Fatalf("P1-18: SVG <image> fit+cropInset failed: err=%v res=%+v", err, svgOK)
	}
	if !strings.Contains(svgOK.NewHTML, `preserveAspectRatio="xMidYMid slice"`) || !strings.Contains(svgOK.NewHTML, "clip-path: inset(5.0% 10.0% 5.0% 10.0%) !important") {
		t.Fatalf("P1-18: expected SVG preserveAspectRatio & clip-path, html=%s", svgOK.NewHTML)
	}
}
