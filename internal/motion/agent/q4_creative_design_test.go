package agent

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
)

func TestQ4_ResolveCreativeDesignEnabledPrecedence(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN", "")
	t.Setenv("CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN", "")

	if ResolveCreativeDesignEnabled(false, false) {
		t.Fatal("default must be false (Static Compatibility)")
	}
	if !ResolveCreativeDesignEnabled(true, false) {
		t.Fatal("explicit request opt-in must enable Q4")
	}
	if ResolveCreativeDesignEnabled(true, true) {
		t.Fatal("explicit request disable must override enable")
	}

	t.Setenv("CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN", "1")
	if !ResolveCreativeDesignEnabled(false, false) {
		t.Fatal("env opt-in must enable Q4 when not disabled")
	}
	if ResolveCreativeDesignEnabled(false, true) {
		t.Fatal("request disable must override env opt-in")
	}

	t.Setenv("CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN", "1")
	if ResolveCreativeDesignEnabled(true, false) {
		t.Fatal("global force-disable env must override all opt-ins")
	}
}

func TestQ4_CreativeExplorerHardGatesAndDifferentiation(t *testing.T) {
	in := GenerateInput{
		Prompt:      "制作一段工业硬件分层拆解动画，不要卡片和霓虹",
		AspectRatio: "16:9",
		DurationSec: 8,
		Language:    "zh",
		Mode:        "pro",
	}
	analysis := AnalyzeTask(in)

	// 1. All candidates violate user negation or lack required subject -> failed_hard_constraints (never disguised as pass).
	badCands := []CreativeConcept{
		{
			CandidateID:    "concept-a",
			Title:          "霓虹卡片网格",
			Objective:      "展示硬件",
			SubjectDesign:  "卡片网格与赛博朋克霓虹仪表盘",
			VisualMetaphor: "dashboard card grid with neon glow",
			MotionLanguage: "stagger",
			// Model falsely claims supported; backend must override!
			Feasibility: ConceptFeasibility{Status: "supported", MeetsUserConstraints: true},
		},
	}
	badRec := EvaluateAndSelectCandidate(badCands, "concept-a", "model liked it", in, analysis, 8, false)
	if badRec.Status != "failed_hard_constraints" {
		t.Fatalf("expected failed_hard_constraints when all candidates violate negations, got %q", badRec.Status)
	}
	if badRec.Candidates[0].Feasibility.RespectsNegations {
		t.Fatal("expected deterministic RespectsNegations=false")
	}

	// 2. Two substantively distinct candidates: one requires unsupported WebGL, one uses supported SVG.
	goodCands := []CreativeConcept{
		{
			CandidateID:     "concept-a",
			Title:           "等轴测分层剖面拆解",
			Objective:       "讲清光学镜头与芯片结构",
			VisualMetaphor:  "精密工程制图等轴测爆炸视图",
			Differentiator:  "单一坐标系分层剖面与右侧标注轨道",
			SubjectDesign:   "等轴测智能硬件机身、4层光学镜组与主板芯片",
			MotionLanguage:  "沿等轴测主轴错时机械展开",
			RequiredEngines: []string{"gsap-svg"},
			EstimatedTier:   "standard",
		},
		{
			CandidateID:     "concept-b",
			Title:           "实时WebGL光追漫游",
			Objective:       "微观进入镜头内部",
			VisualMetaphor:  "微观电影级光追穿行",
			Differentiator:  "三维自由摄像机穿行",
			SubjectDesign:   "Three.js WebGL 三维网格与实时光追材质",
			MotionLanguage:  "自由三维推进",
			RequiredEngines: []string{"threejs"},
			EstimatedTier:   "rich",
		},
	}
	rec := EvaluateAndSelectCandidate(goodCands, "concept-b", "prefers 3d", in, analysis, 8, false)
	if rec.Status != "succeeded" {
		t.Fatalf("expected succeeded selecting supported concept-a over degraded concept-b, got %q (%s)", rec.Status, rec.SelectionRationale)
	}
	if rec.SelectedCandidateID != "concept-a" {
		t.Fatalf("expected concept-a to win over unsupported WebGL concept-b, got %q", rec.SelectedCandidateID)
	}
	if !rec.SubstantiveDiffVerified {
		t.Fatal("expected SubstantiveDiffVerified=true for genuinely distinct concepts")
	}
	if rec.Candidates[1].Feasibility.Status != "degraded_supported" {
		t.Fatalf("expected concept-b feasibility=degraded_supported, got %q", rec.Candidates[1].Feasibility.Status)
	}

	// 3. Palette-only clone detection.
	cloneOK, _ := VerifySubstantiveDifferentiation([]CreativeConcept{goodCands[0], goodCands[0]})
	if cloneOK {
		t.Fatal("identical concepts must fail substantive differentiation check")
	}
}

func TestQ4_AssetPlannerAntiFabricationAndCapabilityGap(t *testing.T) {
	in := GenerateInput{
		Prompt:      "用真实三维渲染展示芯片内部",
		AspectRatio: "16:9",
		DurationSec: 8,
		LogoURL:     "", // No user asset provided!
	}
	analysis := AnalyzeTask(in)
	plan := AssetPlan{
		Items: []PlannedAsset{
			{
				ID:           "fake-logo",
				Name:         "Brand Logo",
				Category:     AssetUserProvided, // Model hallucinated user_provided
				Role:         "brand_logo",
				UserAssetRef: "/fake/logo.png",
			},
		},
	}
	plan.NormalizeAndVerify(in, analysis)
	if plan.HasUserAssets {
		t.Fatal("HasUserAssets must be false when LogoURL is empty")
	}
	if plan.Items[0].Category != AssetMissingExternal || plan.Items[0].UserAssetRef != "" {
		t.Fatalf("fabricated user_provided asset must be downgraded to missing_external with empty ref, got %+v", plan.Items[0])
	}
	foundGap := false
	for _, it := range plan.Items {
		if it.Category == AssetUnsupportedCap {
			foundGap = true
		}
	}
	if !foundGap {
		t.Fatal("expected unsupported_capability item for webgl-3d-engine-unavailable")
	}
}

func TestQ4_FrozenArtDirectionCanonicalHashAndSpecPropagation(t *testing.T) {
	brief := &CreativeBrief{
		SchemaVersion: "1.0",
		Version:       1,
		CandidateID:   "concept-a",
		CoreConcept:   "Warm editorial hardware cutaway",
		ArtDirection: BriefArtDirection{
			VisualGoal: "Warm editorial cutaway",
			Palette: []PaletteRole{
				{Role: "background", Hex: "#F4F2EB"},
				{Role: "primary", Hex: "#182A34"},
			},
			Materials: "matte paper + brushed metal",
		},
		Composition: CompositionPlan{SafeMarginPercent: 7, FocalZone: "center-left", TextAndLabelZones: "right track"},
		Avoid:       []string{"text overlap"},
	}
	sfs := []StyleframeArtifact{
		{
			Spec:         StyleframeSpec{StyleframeID: "sf-01", SceneID: "s02", TargetTimeSec: 3.0, Usage: "reference_only", VisualSubject: "isometric lens"},
			Version:      1,
			RenderStatus: "rendered",
			ReviewStatus: "passed",
			AssetID:      "ast_123",
			ImageSHA256:  "abcdef0123456789",
			ImageWidth:   960,
			ImageHeight:  540,
		},
	}

	f1 := FreezeArtDirection(1, brief, nil, sfs, "")
	f2 := FreezeArtDirection(1, brief, nil, sfs, "")
	f2.FrozenAt = "2099-01-01T00:00:00Z" // Non-design timestamp MUST NOT affect canonical hash.
	if f1.Hash == "" || f1.Hash != f2.ComputeHash() {
		t.Fatalf("expected deterministic canonical hash ignoring FrozenAt, got %q vs %q", f1.Hash, f2.ComputeHash())
	}

	sp := &spec.MotionSpec{
		SchemaVersion: "1.0",
		Title:         "Test",
		Intent:        spec.Intent{Objective: "Explain"},
		Canvas:        spec.CanvasSpec{Width: 1920, Height: 1080, FPS: 60, Duration: 8},
		Scenes: []spec.Scene{
			{ID: "s01", Start: 0, End: 2, Visual: "intro"},
			{ID: "s02", Start: 2, End: 6, Visual: "cutaway"},
			{ID: "s03", Start: 6, End: 8, Visual: "outro"},
		},
	}
	ApplyFrozenArtDirectionToSpec(sp, f1, brief.Version)
	if sp.ArtDirectionHash != f1.Hash || len(sp.StyleframeRefs) != 1 || sp.StyleframeRefs[0].AssetID != "ast_123" {
		t.Fatalf("FrozenArtDirection not properly propagated to MotionSpec: %+v", sp)
	}

	// Anchor injection into SamplingPlan.
	samp := critic.BuildSamplingPlanWithAnchors(8, sp, "standard", sp.StyleframeRefs)
	foundAnchor := false
	for _, pf := range samp.PlannedFrames {
		if pf.Event == "styleframe_anchor" && pf.StyleframeID == "sf-01" && pf.SceneID == "s02" {
			foundAnchor = true
		}
	}
	if !foundAnchor {
		t.Fatalf("expected styleframe_anchor sf-01 in SamplingPlan, got %+v", samp.PlannedFrames)
	}
}

func TestQ4_PromptBuilderFootprintAndClicheSanitization(t *testing.T) {
	pb := PromptBuilder{}
	in := GenerateInput{Prompt: "科普动画讲解", AspectRatio: "16:9", DurationSec: 8, Language: "zh", Mode: "standard"}
	analysis := AnalyzeTask(in)
	sysP, _, fp := pb.BuildFusedPlanningPrompts(in, analysis, "skill", "crisp takeaway seal/summary hold", nil)
	if strings.Contains(sysP, "takeaway seal") {
		t.Fatal("expected cliché 'takeaway seal' to be sanitized out of planning prompt")
	}
	if fp.SystemChars != len(sysP) || fp.EstimatedTotalInputToken <= 0 {
		t.Fatalf("invalid PromptFootprint: %+v", fp)
	}
}

func TestQ4_ServerSideStyleframeBlankDetection(t *testing.T) {
	// 1. Solid flat gray PNG -> MUST be rejected as blank on server!
	solid := image.NewRGBA(image.Rect(0, 0, 128, 72))
	for y := 0; y < 72; y++ {
		for x := 0; x < 128; x++ {
			solid.Set(x, y, color.RGBA{240, 240, 240, 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, solid)
	b64Solid := base64.StdEncoding.EncodeToString(buf.Bytes())
	decSolid, err := critic.ValidateAndDecodeStyleframeImage("", b64Solid, "image/png")
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if !decSolid.IsBlank {
		t.Fatalf("expected server-side blank check to flag solid PNG (variance=%.2f)", decSolid.LumaVariance)
	}

	// 2. High-contrast geometric PNG -> MUST pass server-side blank check!
	rich := image.NewRGBA(image.Rect(0, 0, 128, 72))
	for y := 0; y < 72; y++ {
		for x := 0; x < 128; x++ {
			if (x/16+y/16)%2 == 0 {
				rich.Set(x, y, color.RGBA{20, 40, 60, 255})
			} else {
				rich.Set(x, y, color.RGBA{244, 242, 235, 255})
			}
		}
	}
	buf.Reset()
	_ = png.Encode(&buf, rich)
	b64Rich := base64.StdEncoding.EncodeToString(buf.Bytes())
	decRich, err := critic.ValidateAndDecodeStyleframeImage("", b64Rich, "image/png")
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if decRich.IsBlank || decRich.Width != 128 || decRich.Height != 72 {
		t.Fatalf("expected non-blank 128x72 image, got %+v", decRich)
	}
}

func TestQ4_B01B02ZeroPaidRoutingPreflight(t *testing.T) {
	cases := []struct {
		id              string
		mode            string
		prompt          string
		preset          string
		wantExplore     bool
		wantMinSF       int
		wantMaxCallsCap int
	}{
		{
			id:              "B01-01 Pro",
			mode:            "pro",
			prompt:          "用 3D 分层爆炸动画讲清智能硬件内部光学镜头、核心芯片与电池架构原理",
			preset:          "3d-product-explainer",
			wantExplore:     true,
			wantMinSF:       1,
			wantMaxCallsCap: 9,
		},
		{
			id:              "B02-01 Standard",
			mode:            "standard",
			prompt:          "用极简纸墨风格做一段高质感知识科普开场，强调节奏感与大字排印",
			preset:          "ink-knowledge",
			wantExplore:     false,
			wantMinSF:       1,
			wantMaxCallsCap: 6,
		},
	}
	for _, tc := range cases {
		in := GenerateInput{
			Prompt:      tc.prompt,
			StylePreset: tc.preset,
			AspectRatio: "16:9",
			DurationSec: 8,
			Language:    "zh",
			Mode:        tc.mode,
			ModelID:     "gpt-6.2-sol",
		}
		ta := AnalyzeTask(in)
		caps := ResolveModelCapabilities("gpt-6.2-sol", "openai.responses", nil)
		plan := (BudgetPlanner{}).Resolve(BudgetRequest{
			Mode:            tc.mode,
			Complexity:      ta.Complexity,
			DurationSeconds: 8,
		}, caps)
		explore := ShouldRunMultiCandidateExplorer(tc.mode, ta, plan.MaxCalls, true, caps.SupportsVision)
		remAfterPlan := plan.MaxCalls - 1
		if explore {
			remAfterPlan--
		}
		sfCount := TargetStyleframeCount(tc.mode, ta, remAfterPlan, true, caps.SupportsVision)
		t.Logf("%s: WorkType=%s Complexity=%s MaxCalls=%d Explore=%v RemAfterPlan=%d TargetStyleframes=%d",
			tc.id, ta.WorkType, ta.Complexity, plan.MaxCalls, explore, remAfterPlan, sfCount)
		if plan.MaxCalls != tc.wantMaxCallsCap {
			t.Fatalf("%s: expected MaxCalls=%d, got %d", tc.id, tc.wantMaxCallsCap, plan.MaxCalls)
		}
		if explore != tc.wantExplore {
			t.Fatalf("%s: expected explore=%v, got %v (complexity=%s)", tc.id, tc.wantExplore, explore, ta.Complexity)
		}
		if sfCount < tc.wantMinSF {
			t.Fatalf("%s: expected TargetStyleframeCount >= %d, got %d (complexity=%s rem=%d)", tc.id, tc.wantMinSF, sfCount, ta.Complexity, remAfterPlan)
		}
	}
}

func TestQ4_CloseoutUnreviewedBudgetStyleframeExcludedFromFreeze(t *testing.T) {
	brief := &CreativeBrief{
		SchemaVersion: "1.0",
		Version:       1,
		CandidateID:   "concept-a",
		CoreConcept:   "Optical cutaway",
		Composition:   CompositionPlan{SafeMarginPercent: 8},
	}
	sfUnreviewed := StyleframeArtifact{
		Spec:         StyleframeSpec{StyleframeID: "sf-01", SceneID: "s01", TargetTimeSec: 0.75, Usage: "reference_only"},
		Version:      2,
		RenderStatus: "rendered",
		ReviewStatus: "not_evaluated_budget",
		AssetID:      "ast_v2",
		ImageSHA256:  "hash_v2",
	}
	sfPassed := StyleframeArtifact{
		Spec:         StyleframeSpec{StyleframeID: "sf-02", SceneID: "s04", TargetTimeSec: 7.25, Usage: "reference_only"},
		Version:      1,
		RenderStatus: "rendered",
		ReviewStatus: "passed",
		AssetID:      "ast_sf2",
		ImageSHA256:  "hash_sf2",
	}

	// 1. B01 regression: sf-01 v2 (not_evaluated_budget) MUST be excluded while VLM-passed sf-02 v1 is kept!
	fMixed := FreezeArtDirection(1, brief, nil, []StyleframeArtifact{sfUnreviewed, sfPassed}, "")
	if fMixed.DegradedWithoutVisual {
		t.Fatalf("expected sf-02 v1 to satisfy visual freeze, got DegradedWithoutVisual=true")
	}
	if len(fMixed.StyleframeEvidence) != 1 || fMixed.StyleframeEvidence[0].StyleframeID != "sf-02" {
		t.Fatalf("expected only VLM-passed sf-02 in FrozenArtDirection, got %+v", fMixed.StyleframeEvidence)
	}
	if !strings.Contains(fMixed.DegradationReason, "sf-01 v2 excluded") {
		t.Fatalf("expected explicit exclusion note for sf-01 v2, got %q", fMixed.DegradationReason)
	}

	// 2. Only unreviewed_budget styleframe -> MUST degrade to Brief-only!
	fOnlyBudget := FreezeArtDirection(1, brief, nil, []StyleframeArtifact{sfUnreviewed}, "")
	if !fOnlyBudget.DegradedWithoutVisual || len(fOnlyBudget.StyleframeEvidence) != 0 {
		t.Fatalf("expected Brief-only degradation when only not_evaluated_budget styleframe exists, got %+v", fOnlyBudget)
	}

	// 3. Explicit user confirmation allows it while recording UserConfirmed=true separately from VisualReviewStatus!
	sfUserConf := sfUnreviewed
	sfUserConf.UserConfirmed = true
	fConf := FreezeArtDirection(1, brief, nil, []StyleframeArtifact{sfUserConf}, "")
	if fConf.DegradedWithoutVisual || len(fConf.StyleframeEvidence) != 1 || !fConf.StyleframeEvidence[0].UserConfirmed || fConf.StyleframeEvidence[0].VisualReviewStatus != "not_evaluated_budget" {
		t.Fatalf("expected distinct UserConfirmed=true with VisualReviewStatus=not_evaluated_budget, got %+v", fConf.StyleframeEvidence)
	}

	// 4. Non-vision model (not_evaluated_no_vision) remains legal.
	sfNoVis := sfUnreviewed
	sfNoVis.ReviewStatus = "not_evaluated_no_vision"
	fNoVis := FreezeArtDirection(1, brief, nil, []StyleframeArtifact{sfNoVis}, "")
	if fNoVis.DegradedWithoutVisual || len(fNoVis.StyleframeEvidence) != 1 {
		t.Fatalf("expected not_evaluated_no_vision to remain legal, got %+v", fNoVis)
	}
}

func TestQ4_CloseoutProDualStyleframeSamplingSlotAllocation(t *testing.T) {
	sp := &spec.MotionSpec{
		SchemaVersion: "1.0",
		Title:         "B01 Pro Cutaway",
		Canvas:        spec.CanvasSpec{Width: 1920, Height: 1080, FPS: 60, Duration: 8},
		Scenes: []spec.Scene{
			{ID: "s01", Start: 0, End: 2, Purpose: "hook", Visual: "establish", Primitives: []string{"cameraPush"}},
			{ID: "s02", Start: 2, End: 4.5, Purpose: "breakdown", Visual: "explode", Primitives: []string{"explodeLayers"}},
			{ID: "s03", Start: 4.5, End: 6.5, Purpose: "signal", Visual: "pulse", Primitives: []string{"glowPulse"}},
			{ID: "s04", Start: 6.5, End: 8, Purpose: "lockup", Visual: "reassemble", Primitives: []string{"cameraPush"}},
		},
	}
	anchors := []spec.StyleframeRef{
		{StyleframeID: "sf-01", Version: 1, SceneID: "s01", TargetTimeSec: 0.75, AssetID: "ast_1", ImageSHA256: "h1"},
		{StyleframeID: "sf-02", Version: 1, SceneID: "s04", TargetTimeSec: 7.25, AssetID: "ast_2", ImageSHA256: "h2"},
	}
	plan := critic.BuildSamplingPlanWithAnchors(8, sp, "pro", anchors)
	if plan.MaxFrames != critic.MaxFramesPro-2 {
		t.Fatalf("expected Pro video frame cap = %d (reserving 2 slots for Styleframe refs), got %d", critic.MaxFramesPro-2, plan.MaxFrames)
	}
	if len(plan.PlannedFrames)+len(anchors) > critic.MaxFramesPro {
		t.Fatalf("total multimodal images (%d + %d) exceeded MaxFramesPro (%d)", len(plan.PlannedFrames), len(anchors), critic.MaxFramesPro)
	}
	foundSF1, foundSF2 := false, false
	for _, pf := range plan.PlannedFrames {
		if pf.StyleframeID == "sf-01" && pf.Event == "styleframe_anchor" {
			foundSF1 = true
		}
		if pf.StyleframeID == "sf-02" && pf.Event == "styleframe_anchor" {
			foundSF2 = true
		}
	}
	if !foundSF1 || !foundSF2 {
		t.Fatalf("expected both sf-01 and sf-02 anchors in Pro SamplingPlan, got %+v", plan.PlannedFrames)
	}
}
