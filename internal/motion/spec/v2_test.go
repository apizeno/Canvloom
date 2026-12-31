package spec

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMotionSpecV1BackwardCompatibilityAndUnknownFieldPreservation(t *testing.T) {
	raw := `{
		"schemaVersion": "1.0",
		"title": "Legacy Industrial Cutaway",
		"intent": {"type": "product-explainer", "objective": "Show rotor structure"},
		"canvas": {"width": 1920, "height": 1080, "fps": 60, "duration": 8},
		"seed": 2026,
		"artDirection": {"concept": "Blueprint", "palette": ["#F4F2EB", "#182A34"], "typography": "Sans", "composition": "Centered", "motionLanguage": "Crisp"},
		"scenes": [
			{"id": "s01", "start": 0, "end": 4, "purpose": "establish", "visual": "Whole rotor", "engine": "gsap-svg"},
			{"id": "s02", "start": 4, "end": 8, "purpose": "detail", "visual": "Exploded core", "engine": "gsap-svg"}
		],
		"futureExtension": {"cameraRig": "three-orbit", "version": 3}
	}`

	sp, err := ParseSpecJSON(raw, 8, "16:9")
	if err != nil {
		t.Fatalf("v1 ParseSpecJSON failed: %v", err)
	}
	if sp.SchemaVersion != "1.0" {
		t.Fatalf("expected v1 schemaVersion preserved as 1.0, got %q", sp.SchemaVersion)
	}
	if sp.IsV2() {
		t.Fatalf("expected pure v1 spec not to be forcibly upgraded to v2")
	}

	// Round-trip serialization must preserve unknown future fields without silent deletion.
	b, err := json.Marshal(sp)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if !strings.Contains(string(b), `"futureExtension"`) || !strings.Contains(string(b), `"three-orbit"`) {
		t.Fatalf("expected unknown futureExtension preserved on round-trip, got: %s", string(b))
	}
}

func TestMotionSpecV2RoundTripAndCapabilityTiers(t *testing.T) {
	raw := `{
		"schemaVersion": "2.0",
		"title": "滤波与放大机制",
		"intent": {"type": "knowledge-explainer", "objective": "解释信号先滤波再放大", "audience": "普通大众"},
		"narrative": {
			"contentCategory": "explainer_science",
			"narrativeMode": "progressive_explanation",
			"audience": "普通大众",
			"audienceKnowledgeLevel": "general",
			"communicationPurpose": "inform_mechanism",
			"coreThesis": "先筛除杂波，再放大有效信号。",
			"viewerTakeaway": "理解为何不能直接放大原始信号。",
			"terminologyGloss": [
				{"term": "带通滤波", "plainAnalogy": "只放行目标频率的筛网", "visualEntityId": "obj-filter"}
			],
			"factBoundaries": [
				{"kind": "conceptual_illustration", "statement": "波形幅度为示意比例"}
			],
			"externalFactChecked": true,
			"userConstraints": [{"field": "durationSec", "value": "8"}],
			"directorInferences": [{"field": "audience", "value": "普通大众", "confidence": "medium"}]
		},
		"semanticBindings": [
			{"concept": "信号过滤", "visualEntityId": "obj-filter", "visualForm": "双栅格光闸", "motionBehavior": "杂波被挡回，主波穿透"}
		],
		"canvas": {"width": 1920, "height": 1080, "fps": 60, "duration": 8},
		"seed": 2026,
		"artDirection": {"concept": "纸墨图解", "palette": ["#F4F2EB", "#182A34", "#0F766E"], "typography": "无衬线", "composition": "三分法", "motionLanguage": "因果推进"},
		"scenes": [
			{
				"id": "s01", "start": 0, "end": 4, "purpose": "hook", "narrativeBeat": "原始信号含杂波", "visual": "左侧杂波进入", "engine": "gsap-svg",
				"objects": [
					{
						"id": "obj-title", "label": "主标题", "role": "headline", "renderKind": "html",
						"lifecycle": [0.1, 3.8], "copyText": "为什么不能直接放大？",
						"editableProps": ["text", "position", "color"]
					},
					{
						"id": "obj-filter", "label": "滤波闸门", "role": "hero_subject", "renderKind": "svg",
						"lifecycle": [0.5, 7.8], "persistsAcrossScenes": true, "crossSceneId": "persistent-filter",
						"editableCapabilities": [{"property": "position", "candidate": true, "verified": true}]
					},
					{
						"id": "obj-particles", "label": "背景噪点粒子", "role": "decoration", "renderKind": "canvas-custom",
						"lifecycle": [0.0, 4.0], "editableProps": ["text", "position", "visibility"]
					}
				],
				"relations": [
					{"from": "obj-title", "to": "obj-filter", "kind": "spatial_above"}
				]
			},
			{
				"id": "s02", "start": 4, "end": 8, "purpose": "mechanism", "narrativeBeat": "滤后放大", "visual": "右侧平滑放大", "engine": "gsap-svg",
				"objects": [
					{
						"id": "obj-clean-wave", "label": "放大后波形", "role": "diagram_part", "renderKind": "svg",
						"lifecycle": [4.2, 7.9], "dependsOn": ["obj-filter"],
						"motionAnchors": [{"timeSec": 4.2, "action": "draw", "targetProp": "strokeDashoffset"}]
					}
				]
			}
		]
	}`

	sp, err := ParseSpecJSON(raw, 8, "16:9")
	if err != nil {
		t.Fatalf("v2 ParseSpecJSON failed: %v", err)
	}
	if !sp.IsV2() {
		t.Fatalf("expected IsV2() == true")
	}
	if sp.Narrative.ExternalFactChecked {
		t.Fatalf("ExternalFactChecked must always normalize to false")
	}
	if !sp.Narrative.UserConstraints[0].Immutable || sp.Narrative.UserConstraints[0].Source != "user_explicit" {
		t.Fatalf("user constraint normalization failed: %+v", sp.Narrative.UserConstraints[0])
	}
	if !sp.Narrative.DirectorInferences[0].Overridable {
		t.Fatalf("director inference must be overridable")
	}

	// Verify model-supplied verified=true is never trusted before M3 HTML audit.
	filterObj := sp.Scenes[0].Objects[1]
	if filterObj.CapabilityTier != CapabilityTierSVGVector {
		t.Fatalf("expected svg_vector tier, got %q", filterObj.CapabilityTier)
	}
	if filterObj.EditableCapabilities[0].Verified {
		t.Fatalf("editable capability must stay unverified before deterministic HTML binding audit")
	}

	// Verify canvas-custom rejects DOM-editable props cleanly.
	canvasObj := sp.Scenes[0].Objects[2]
	if canvasObj.CapabilityTier != CapabilityTierCanvasCustom {
		t.Fatalf("expected canvas_custom tier, got %q", canvasObj.CapabilityTier)
	}
	for _, capItem := range canvasObj.EditableCapabilities {
		if capItem.Verified {
			t.Fatalf("canvas-custom capability %q must never be verified=true", capItem.Property)
		}
		if capItem.Property == "text" && capItem.Reason != "canvas_custom_not_dom_editable" {
			t.Fatalf("expected canvas_custom_not_dom_editable reason for text, got %q", capItem.Reason)
		}
	}

	// Round-trip check.
	encoded, err := json.Marshal(sp)
	if err != nil {
		t.Fatalf("marshal v2 failed: %v", err)
	}
	var decoded MotionSpec
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal round-trip failed: %v", err)
	}
	if decoded.DeclaredObjectCount() != 4 {
		t.Fatalf("expected 4 declared objects after round-trip, got %d", decoded.DeclaredObjectCount())
	}
}

func TestMotionSpecV2ValidationCatchesDuplicatesCyclesAndDanglingRefs(t *testing.T) {
	sp := &MotionSpec{
		SchemaVersion: "2.0",
		Title:         "Invalid V2",
		Intent:        Intent{Type: "product-explainer", Objective: "Test validation"},
		Canvas:        CanvasSpec{Width: 1920, Height: 1080, FPS: 60, Duration: 8},
		ArtDirection:  ArtDirection{Concept: "Test", Palette: []string{"#000000"}},
		SemanticBindings: []SemanticBinding{
			{Concept: "Missing", VisualEntityID: "obj-nonexistent", VisualForm: "Box", MotionBehavior: "Fade"},
		},
		Scenes: []Scene{
			{
				ID: "s01", Start: 0, End: 4, Purpose: "p1", Visual: "v1", Engine: "gsap-svg",
				Objects: []SceneObject{
					{ID: "obj-a", Label: "A", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 4}, ParentID: "obj-b", DependsOn: []string{"obj-b"}},
					{ID: "obj-b", Label: "B", Role: "diagram_part", RenderKind: "svg", Lifecycle: [2]float64{1, 4}, ParentID: "obj-a", DependsOn: []string{"obj-a"}},
				},
			},
			{
				ID: "s02", Start: 4, End: 8, Purpose: "p2", Visual: "v2", Engine: "gsap-svg",
				Objects: []SceneObject{
					{ID: "obj-a", Label: "Dup A", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{4, 8}},
				},
			},
		},
	}
	sp.Normalize(8, "16:9")
	errs := sp.ValidateDetailed(nil)
	joined := strings.Join(errs, " | ")
	for _, want := range []string{
		"duplicate object id",
		"parent-child cycle detected",
		"object dependency cycle detected",
		"missing visualEntityId",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected validation error containing %q, got: %s", want, joined)
		}
	}
}

func TestQ8M4LifecycleGateThreeTiersAndStructuredErrors(t *testing.T) {
	// 1. Legal transition (<= 0.25s pre-roll) -> passes without repair or error.
	legal := &MotionSpec{
		SchemaVersion: SchemaVersionV2,
		Canvas:        CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 8},
		Scenes: []Scene{{
			ID: "s04", Start: 6.0, End: 8.0,
			Objects: []SceneObject{{
				ID: "obj-legal-enter", Label: "Legal", Role: "headline", RenderKind: "html",
				Lifecycle: [2]float64{5.80, 8.0},
			}},
		}},
	}
	rep1, err1 := ClassifyAndRepairV2Lifecycles(legal)
	if len(rep1) != 0 || len(err1) != 0 {
		t.Fatalf("expected legal <=0.25s transition to have 0 repairs & 0 errors, got rep=%+v err=%+v", rep1, err1)
	}

	// 2. Repairable local window (reproduces M4-A3: obj-s04-horizon-sun [5.50, 8.00] in s04 [6.00, 8.00])
	repairable := &MotionSpec{
		SchemaVersion: SchemaVersionV2,
		Canvas:        CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 8},
		Scenes: []Scene{{
			ID: "s04", Start: 6.0, End: 8.0,
			Objects: []SceneObject{{
				ID: "obj-s04-horizon-sun", Label: "Sun", Role: "hero_subject", RenderKind: "svg",
				Lifecycle: [2]float64{5.50, 8.00},
			}},
		}},
	}
	rep2, err2 := ClassifyAndRepairV2Lifecycles(repairable)
	if len(err2) != 0 || len(rep2) != 1 {
		t.Fatalf("expected 1 repairable_local_window and 0 structural errors, got rep=%+v err=%+v", rep2, err2)
	}
	if rep2[0].Category != "repairable_local_window" || rep2[0].ObjectID != "obj-s04-horizon-sun" ||
		rep2[0].SceneID != "s04" || rep2[0].RepairedWindow != [2]float64{6.0, 8.0} {
		t.Fatalf("unexpected repair record: %+v", rep2[0])
	}
	if repairable.Scenes[0].Objects[0].Lifecycle != [2]float64{6.0, 8.0} {
		t.Fatalf("expected lifecycle clamped to [6.0, 8.0], got %+v", repairable.Scenes[0].Objects[0].Lifecycle)
	}

	// 3. Structural error (> 1.0s overshoot without persistsAcrossScenes) -> MUST reject with structured context.
	structural := &MotionSpec{
		SchemaVersion: SchemaVersionV2,
		Canvas:        CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 8},
		Scenes: []Scene{{
			ID: "s04", Start: 6.0, End: 8.0,
			Objects: []SceneObject{{
				ID: "obj-s04-broken-span", Label: "Broken", Role: "hero_subject", RenderKind: "svg",
				Lifecycle: [2]float64{1.0, 8.0},
			}},
		}},
	}
	rep3, err3 := ClassifyAndRepairV2Lifecycles(structural)
	if len(rep3) != 0 || len(err3) != 1 {
		t.Fatalf("expected 1 structural_error and 0 repairs, got rep=%+v err=%+v", rep3, err3)
	}
	if err3[0].Category != "structural_error" || err3[0].ObjectID != "obj-s04-broken-span" ||
		err3[0].SceneID != "s04" || err3[0].SuggestedAction == "" {
		t.Fatalf("expected structured error with objectId/sceneId/suggestedAction, got %+v", err3[0])
	}
	if v2Errs := structural.ValidateV2(); len(v2Errs) == 0 || !strings.Contains(v2Errs[0], "suggestedAction=") {
		t.Fatalf("expected ValidateV2 to include suggestedAction, got %v", v2Errs)
	}
}
