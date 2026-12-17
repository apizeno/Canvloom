package critic

import (
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

func TestAuditHTMLObjectBindingsMixedHTMLSVGCanvasAndDuplicates(t *testing.T) {
	sp := &spec.MotionSpec{
		SchemaVersion: "2.0",
		Title:         "Mixed Binding Test",
		Canvas:        spec.CanvasSpec{Width: 1920, Height: 1080, FPS: 60, Duration: 8},
		Scenes: []spec.Scene{
			{
				ID: "s01", Start: 0, End: 8, Purpose: "demo", Visual: "mixed", Engine: "gsap-svg",
				Objects: []spec.SceneObject{
					{ID: "obj-html-title", Label: "Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0, 8}, EditableProps: []string{"text", "position", "timing"}},
					{ID: "obj-svg-hero", Label: "Hero", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 8}, EditableProps: []string{"position", "scale", "text"}},
					{ID: "obj-canvas-fx", Label: "Particles", Role: "decoration", RenderKind: "canvas-custom", Lifecycle: [2]float64{0, 8}, EditableProps: []string{"text", "position"}},
					{ID: "obj-dup", Label: "Duplicate", Role: "label", RenderKind: "html", Lifecycle: [2]float64{0, 8}, EditableProps: []string{"text", "position"}},
					{ID: "obj-missing", Label: "Missing", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{0, 8}, EditableProps: []string{"text"}},
				},
			},
		},
	}
	sp.Normalize(8, "16:9")

	htmlDoc := `<!doctype html><html><body>
		<div data-cv-scene="s01">
			<h1 data-cv-obj="obj-html-title" data-cv-text="obj-html-title">Hello</h1>
			<svg><g data-cv-obj="obj-svg-hero"><circle cx="100" cy="100" r="50"/></g></svg>
			<canvas data-cv-obj="obj-canvas-fx" width="960" height="540"></canvas>
			<span data-cv-obj="obj-dup">A</span>
			<span data-cv-obj="obj-dup">B</span>
			<div data-cv-obj="obj-unregistered">Extra</div>
		</div>
		<script>const CV_TIMINGS = { "obj-html-title": { start: 0, end: 8 } };</script>
	</body></html>`

	rep := AuditHTMLObjectBindings(htmlDoc, sp)
	if !rep.StaticOnly {
		t.Fatalf("expected StaticOnly=true")
	}
	if rep.DeclaredObjects != 5 {
		t.Fatalf("declared=%d, want 5", rep.DeclaredObjects)
	}
	if rep.UniqueMatchedObjects != 3 { // html-title, svg-hero, canvas-fx
		t.Fatalf("uniqueMatched=%d, want 3", rep.UniqueMatchedObjects)
	}
	if rep.EditableObjectCount != 2 { // html-title and svg-hero (partial); canvas-fx, dup, missing excluded
		t.Fatalf("editableObjectCount=%d, want 2", rep.EditableObjectCount)
	}
	if len(rep.MissingBindings) != 1 || rep.MissingBindings[0] != "obj-missing" {
		t.Fatalf("missingBindings=%v, want [obj-missing]", rep.MissingBindings)
	}
	if len(rep.DuplicateBindings) != 1 || rep.DuplicateBindings[0] != "obj-dup" {
		t.Fatalf("duplicateBindings=%v, want [obj-dup]", rep.DuplicateBindings)
	}
	if len(rep.UnregisteredObjects) != 1 || rep.UnregisteredObjects[0] != "obj-unregistered" {
		t.Fatalf("unregisteredObjects=%v, want [obj-unregistered]", rep.UnregisteredObjects)
	}
	if len(rep.UnsupportedObjects) != 1 || rep.UnsupportedObjects[0] != "obj-canvas-fx" {
		t.Fatalf("unsupportedObjects=%v, want [obj-canvas-fx]", rep.UnsupportedObjects)
	}

	// Verify duplicate object has zero verified capabilities.
	for _, it := range rep.Items {
		if it.ObjectID == "obj-dup" {
			for _, vc := range it.VerifiedCapabilities {
				if vc.Verified {
					t.Fatalf("duplicate binding must never have verified editable capability")
				}
			}
		}
		if it.ObjectID == "obj-svg-hero" && it.CapabilityTier != spec.CapabilityTierPartialBound {
			t.Fatalf("svg hero without text slot should be partial_bound, got %q", it.CapabilityTier)
		}
	}
}

func TestValidateAndClassifyRuntimeProbeOverlapAndSecurity(t *testing.T) {
	// 1. Security rejections: forged requestId, wrong session, oversized payload, too many objects.
	badReq := ValidateAndClassifyRuntimeProbe(RuntimeProbeSnapshot{RequestID: "forged", RunSessionID: "sess-1"}, "req-1", "sess-1")
	if badReq.Valid || !strings.Contains(badReq.RejectionReason, "requestId mismatch") {
		t.Fatalf("expected requestId mismatch rejection, got %+v", badReq)
	}
	badSess := ValidateAndClassifyRuntimeProbe(RuntimeProbeSnapshot{RequestID: "req-1", RunSessionID: "sess-other"}, "req-1", "sess-1")
	if badSess.Valid || !strings.Contains(badSess.RejectionReason, "runSessionId mismatch") {
		t.Fatalf("expected runSessionId mismatch rejection, got %+v", badSess)
	}
	oversized := ValidateAndClassifyRuntimeProbe(RuntimeProbeSnapshot{RequestID: "req-1", RunSessionID: "sess-1", RawByteSize: MaxProbePayloadBytes + 1}, "req-1", "sess-1")
	if oversized.Valid {
		t.Fatalf("expected oversized payload rejection")
	}

	// 2. Overlap classification: legitimate artistic overlaps vs intentional layout issue.
	snap := RuntimeProbeSnapshot{
		RequestID:      "req-2",
		RunSessionID:   "sess-1",
		TimeSec:        2.5,
		ViewportWidth:  960,
		ViewportHeight: 540,
		Objects: []RuntimeProbeObject{
			// Legitimate: background watermark under headline
			{ObjectID: "bg-watermark", Role: "background", Visible: true, EffectiveOpacity: 0.15, BBox: ProbeBBox{X: 0.1, Y: 0.1, Width: 0.8, Height: 0.5}},
			// Intentional layout issue: headline overlapping subtitle directly
			{ObjectID: "title-a", Role: "headline", Visible: true, EffectiveOpacity: 1.0, Text: "Main Title", BBox: ProbeBBox{X: 0.2, Y: 0.2, Width: 0.4, Height: 0.15}},
			{ObjectID: "sub-b", Role: "subtitle", Visible: true, EffectiveOpacity: 1.0, Text: "Colliding Subtitle", BBox: ProbeBBox{X: 0.22, Y: 0.22, Width: 0.4, Height: 0.15}},
			// Legitimate: parent-child containment
			{ObjectID: "card-parent", Role: "hero_subject", Visible: true, EffectiveOpacity: 1.0, BBox: ProbeBBox{X: 0.65, Y: 0.5, Width: 0.3, Height: 0.3}},
			{ObjectID: "card-child", Role: "label", ParentObjectID: "card-parent", Visible: true, EffectiveOpacity: 1.0, Text: "Inside Card", BBox: ProbeBBox{X: 0.7, Y: 0.55, Width: 0.2, Height: 0.1}},
			// Indeterminate: rotated text touching another text box
			{ObjectID: "rot-label", Role: "callout", Visible: true, EffectiveOpacity: 1.0, Rotated: true, Text: "Diagonal", BBox: ProbeBBox{X: 0.2, Y: 0.2, Width: 0.2, Height: 0.15}},
			// Legitimate: masked reveal transitioning in
			{ObjectID: "masked-note", Role: "callout", Visible: true, EffectiveOpacity: 0.2, HasClipOrMask: true, Clipped: true, ClippedEdges: []string{"left"}, BBox: ProbeBBox{X: -0.05, Y: 0.8, Width: 0.2, Height: 0.1}},
		},
	}

	res := ValidateAndClassifyRuntimeProbe(snap, "req-2", "sess-1")
	if !res.Valid {
		t.Fatalf("expected valid probe assessment, got %+v", res)
	}
	if res.HasHardFailure {
		t.Fatalf("overlap/layout heuristics MUST NEVER produce HasHardFailure=true")
	}

	cats := map[string]int{}
	for _, f := range res.Findings {
		cats[f.Category]++
		if f.IsHardFailure {
			t.Fatalf("finding %s must not be a hard failure", f.Code)
		}
	}
	if cats[FindingSuspectedLayoutIssue] == 0 {
		t.Errorf("expected suspected_layout_issue for title-a vs sub-b, got %+v", res.Findings)
	}
	if cats[FindingLegitimateArtisticOverlap] < 2 {
		t.Errorf("expected legitimate_artistic_overlap for background/parent-child/masked, got %+v", res.Findings)
	}
	if cats[FindingIndeterminate] == 0 {
		t.Errorf("expected indeterminate for rotated text AABB, got %+v", res.Findings)
	}
}

func TestAuditHTMLObjectBindingsTextSlotOwnershipAndAntiLeak(t *testing.T) {
	sp := &spec.MotionSpec{
		SchemaVersion: "2.0",
		Title:         "Text Ownership Boundary Test",
		Canvas:        spec.CanvasSpec{Width: 1920, Height: 1080, FPS: 60, Duration: 8},
		Scenes: []spec.Scene{
			{
				ID: "s01", Start: 0, End: 8, Purpose: "test", Visual: "ownership", Engine: "gsap-svg",
				Objects: []spec.SceneObject{
					{ID: "obj-a", Label: "Obj A (rogue cross text)", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0, 8}, EditableProps: []string{"text", "position"}},
					{ID: "obj-b", Label: "Obj B (owns child text)", Role: "subtitle", RenderKind: "html", Lifecycle: [2]float64{0, 8}, EditableProps: []string{"text", "position"}},
					{ID: "obj-mixed", Label: "Mixed HTML with icon", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{0, 8}, EditableProps: []string{"text"}},
					{ID: "obj-svg-tspan", Label: "SVG text with tspan", Role: "label", RenderKind: "svg", Lifecycle: [2]float64{0, 8}, EditableProps: []string{"text"}},
					{ID: "obj-svg-leaf", Label: "Pure SVG leaf text", Role: "label", RenderKind: "svg", Lifecycle: [2]float64{0, 8}, EditableProps: []string{"text"}},
				},
			},
		},
	}
	sp.Normalize(8, "16:9")

	// Rogue data-cv-text="obj-a" placed INSIDE obj-b!
	// obj-mixed has an <i> icon child -> cannot overwrite textContent safely.
	// obj-svg-tspan has <tspan> children -> cannot overwrite textContent safely.
	// obj-svg-leaf is a pure leaf <text> -> safe for svg_leaf_text.
	htmlDoc := `<!doctype html><html><body>
		<div data-cv-scene="s01">
			<div data-cv-obj="obj-a"><span class="wrap"><em>A</em></span></div>
			<div data-cv-obj="obj-b">
				<span data-cv-text="obj-a">ROGUE IN B</span>
				<span data-cv-text="obj-b">Valid B Text</span>
			</div>
			<div data-cv-obj="obj-mixed">Label <i>icon</i></div>
			<svg>
				<text data-cv-obj="obj-svg-tspan"><tspan x="0">Line 1</tspan><tspan x="0" dy="20">Line 2</tspan></text>
				<text data-cv-obj="obj-svg-leaf">Pure SVG Label</text>
			</svg>
		</div>
	</body></html>`

	rep := AuditHTMLObjectBindings(htmlDoc, sp)
	byID := map[string]ObjectBindingAuditItem{}
	for _, it := range rep.Items {
		byID[it.ObjectID] = it
	}

	if byID["obj-a"].HasTextSlot {
		t.Fatalf("obj-a must NOT gain text editing from a cross-object data-cv-text placed inside obj-b")
	}
	if !byID["obj-b"].HasTextSlot || byID["obj-b"].TextEditMode != "html_text_slot" {
		t.Fatalf("obj-b should have valid owned html_text_slot, got %+v", byID["obj-b"])
	}
	if byID["obj-mixed"].HasTextSlot {
		t.Fatalf("obj-mixed with child <i> icon must NOT allow unsafe text replacement")
	}
	if byID["obj-svg-tspan"].HasTextSlot {
		t.Fatalf("obj-svg-tspan with <tspan> children must NOT allow unsafe text replacement")
	}
	if !byID["obj-svg-leaf"].HasTextSlot || byID["obj-svg-leaf"].TextEditMode != "svg_leaf_text" {
		t.Fatalf("obj-svg-leaf should allow svg_leaf_text, got %+v", byID["obj-svg-leaf"])
	}
}
