package critic

import (
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

func hasIssueCode(issues []VisualQualityIssue, code string) bool {
	for _, iss := range issues {
		if iss.Code == code {
			return true
		}
	}
	return false
}

func TestQ8VisualQualityContentHollowness(t *testing.T) {
	// 1. No primary subject + only decorative shapes + large empty region + static keyframes
	boxes := []CompositionObjectBox{
		{ObjectID: "dec-1", SceneID: "s01", Role: "decoration", X: 0.1, Y: 0.1, Width: 0.08, Height: 0.08, Visible: true, IsDecorative: true, SampledTimeSec: 0.5},
		{ObjectID: "dec-1", SceneID: "s01", Role: "decoration", X: 0.12, Y: 0.1, Width: 0.08, Height: 0.08, Visible: true, IsDecorative: true, SampledTimeSec: 4.0},
	}
	comp := EvaluateCompositionQuality(boxes, 0.2)
	if comp.HasPrimarySubject {
		t.Fatalf("expected HasPrimarySubject=false for decoration-only scene")
	}
	if comp.LargeEmptyRegionRatio <= 0.78 {
		t.Fatalf("expected largeEmptyRegionRatio > 0.78, got %.3f", comp.LargeEmptyRegionRatio)
	}
	for _, want := range []string{"missing_primary_subject", "excessive_empty_canvas", "low_inter_keyframe_information_delta"} {
		if !hasIssueCode(comp.Issues, want) {
			t.Fatalf("expected issue code %q in %+v", want, comp.Issues)
		}
	}

	// 2. Text present but unrelated to any subject
	sp := &spec.MotionSpec{
		SchemaVersion: spec.SchemaVersionV2,
		Title:         "Minimal Brand",
		Canvas:        spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 8},
		Scenes: []spec.Scene{{
			ID: "s01", Start: 0, End: 8, Purpose: "abstract", Visual: "blocks",
			Objects: []spec.SceneObject{
				{ID: "txt-1", Label: "Random", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0, 8}, CopyText: "HELLO"},
			},
		}},
	}
	nar := EvaluateNarrativeCoverage(sp)
	if !nar.TextSubjectMismatch || !hasIssueCode(nar.Issues, "text_without_related_subject") {
		t.Fatalf("expected text_without_related_subject, got %+v", nar)
	}
}

func TestQ8VisualQualityPlaceholderGLBAndSemanticAssets(t *testing.T) {
	contract := ClassifySemanticAssets([]SemanticAssetInput{
		{
			AssetID: "ast-4blocks", FileName: "b01_real_blender.glb", Source: "blender_4.2.23_lts",
			UsageClass: "production_asset", GovernancePresent: true, Verified: true,
			RequestedForProduction: true, IsGLB: true, GLBLoadedInRuntime: true,
			PrimitiveCount: 4, MaterialCount: 4, GeometrySummary: "four_color_blocks",
		},
		{
			AssetID: "ast-cyl", FileName: "cyl_box.glb", Source: "test",
			UsageClass: "production_asset", GovernancePresent: true, Verified: true,
			IsGLB: true, GLBLoadedInRuntime: true, PrimitiveCount: 2, MaterialCount: 1,
			GeometrySummary: "single_cylinder simple_box",
		},
		{
			AssetID: "ast-blender-nosem", FileName: "camera_raw.glb", Source: "blender",
			UsageClass: "production_asset", GovernancePresent: true, Verified: true,
			IsGLB: true, GLBLoadedInRuntime: true, PrimitiveCount: 3, MaterialCount: 1,
			SemanticPartNames: nil,
		},
		{
			AssetID: "ast-sem-test", FileName: "camera_test_fixture.glb", Source: "test_fixture",
			UsageClass: "production_asset", GovernancePresent: true, Verified: true,
			IsGLB: true, GLBLoadedInRuntime: true, PrimitiveCount: 12, MaterialCount: 4,
			SemanticPartNames: []string{"housing", "lens", "soc", "battery"},
		},
		{
			AssetID: "ast-nogov", FileName: "legacy.png", UsageClass: "",
			GovernancePresent: false, Verified: false, RequestedForProduction: true,
		},
		{
			AssetID: "ast-ref", FileName: "styleframe.png", UsageClass: "reference_only",
			GovernancePresent: true, Verified: true, RequestedForProduction: true,
		},
		{
			AssetID: "ast-commercial-3d", FileName: "watch_pro.glb", Source: "studio_cad",
			UsageClass: "production_asset", GovernancePresent: true, Verified: true,
			IsGLB: true, GLBLoadedInRuntime: true, PrimitiveCount: 48, MaterialCount: 6,
			SemanticPartNames: []string{"case", "bezel", "dial", "hands", "strap"},
		},
	})

	if !contract.HasPlaceholderGeometry || !contract.HasUnverifiedGovernance || contract.AllCommercialReady {
		t.Fatalf("unexpected aggregate flags: %+v", contract)
	}
	byID := map[string]SemanticAssetEntry{}
	for _, e := range contract.Entries {
		byID[e.AssetID] = e
	}

	// Placeholder GLBs MUST NOT be semantic_3d_asset, commercial_ready_asset, OR authorizedForProduction even when usageClass=production_asset & GLBLoadedInRuntime=true!
	for _, pid := range []string{"ast-4blocks", "ast-cyl", "ast-blender-nosem"} {
		e := byID[pid]
		if e.AssetClass != AssetClassPlaceholderGeometry || e.AuthorizedForProduction || e.AllowedInCommercialEval || !e.TestAssetOnly || e.VisualSemanticsPassed {
			t.Fatalf("%s must be placeholder_geometry test-only with authorizedForProduction=false and visualSemanticsPassed=false, got %+v", pid, e)
		}
		if !e.EngineeringChainPassed {
			t.Fatalf("%s should honestly record engineeringChainPassed=true while visualSemanticsPassed=false", pid)
		}
	}
	if byID["ast-sem-test"].AssetClass != AssetClassTestAsset || byID["ast-sem-test"].AuthorizedForProduction || byID["ast-sem-test"].AllowedInCommercialEval || !byID["ast-sem-test"].HeuristicHintUsed {
		t.Fatalf("semantic test fixture must stay test_asset with authorizedForProduction=false and heuristicHintUsed=true: %+v", byID["ast-sem-test"])
	}
	if byID["ast-nogov"].AuthorizedForProduction || byID["ast-nogov"].GovernanceStatus != "missing" {
		t.Fatalf("missing governance must fail-closed: %+v", byID["ast-nogov"])
	}
	if byID["ast-ref"].AssetClass != AssetClassReferenceOnly || byID["ast-ref"].AuthorizedForProduction || byID["ast-ref"].GovernanceStatus != "forbidden_for_production" {
		t.Fatalf("reference_only must never be authorized for production: %+v", byID["ast-ref"])
	}
	if byID["ast-commercial-3d"].AssetClass != AssetClassCommercialReady || !byID["ast-commercial-3d"].AuthorizedForProduction || !byID["ast-commercial-3d"].AllowedInCommercialEval || byID["ast-commercial-3d"].ClassificationBasis != "structured_governance_and_glb_metadata" {
		t.Fatalf("semantic multi-material 3D asset should classify as commercial_ready_asset via structured metadata: %+v", byID["ast-commercial-3d"])
	}

	// Filename alone (without structured semantic parts) MUST NEVER grant commercial_ready_asset or semantic_3d_asset.
	filenameOnly := ClassifySemanticAssets([]SemanticAssetInput{{
		AssetID: "ast-nice-name-no-parts", FileName: "luxury_watch_commercial_pro.glb", Source: "studio_cad",
		UsageClass: "production_asset", GovernancePresent: true, Verified: true,
		RequestedForProduction: true, IsGLB: true, GLBLoadedInRuntime: true,
		PrimitiveCount: 10, MaterialCount: 3, SemanticPartNames: nil,
	}})
	fnEntry := filenameOnly.Entries[0]
	if fnEntry.AssetClass != AssetClassPlaceholderGeometry || fnEntry.AuthorizedForProduction || fnEntry.AllowedInCommercialEval || fnEntry.VisualSemanticsPassed {
		t.Fatalf("filename alone without semantic part metadata must fail semantic 3D check: %+v", fnEntry)
	}
}

func TestQ8VisualQualityNarrativeAndTypography(t *testing.T) {
	// 1. Text occludes subject & graphic occludes text
	comp := EvaluateCompositionQuality([]CompositionObjectBox{
		{ObjectID: "hero-1", SceneID: "s01", Role: "hero_subject", X: 0.25, Y: 0.25, Width: 0.35, Height: 0.35, Visible: true, SampledTimeSec: 2.0, ContrastRatio: 6.0},
		{ObjectID: "title-1", SceneID: "s01", Role: "headline", X: 0.28, Y: 0.30, Width: 0.30, Height: 0.12, Visible: true, IsText: true, Text: "TITLE", SampledTimeSec: 2.0, ContrastRatio: 2.1},
	}, 12.0)
	if comp.OverlapStatus != "text_occludes_subject" || comp.TextVisibility != "occluded" || comp.ContrastStatus != "low_contrast" {
		t.Fatalf("expected overlap & low contrast detection, got %+v", comp)
	}

	// 2. Title-object mismatch, position-only transitions, missing closing takeaway
	sp := &spec.MotionSpec{
		SchemaVersion: spec.SchemaVersionV2,
		Title:         "Precision Camera Lens",
		Canvas:        spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 8},
		Scenes: []spec.Scene{
			{
				ID: "s01", Start: 0, End: 4, Purpose: "move shapes", Visual: "slide left",
				Objects: []spec.SceneObject{{ID: "o1", Label: "Red Square", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 4}}},
			},
			{
				ID: "s02", Start: 4, End: 8, Purpose: "move shapes", Visual: "slide right",
				Objects: []spec.SceneObject{{ID: "o2", Label: "Blue Circle", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{4, 8}}},
			},
		},
	}
	nar := EvaluateNarrativeCoverage(sp)
	if !nar.TextSubjectMismatch || !nar.PositionOnlyChanges || nar.HasClosingTakeaway {
		t.Fatalf("expected mismatch, position-only, and missing closing takeaway, got %+v", nar)
	}
}

func TestQ8VisualQualityExportIntegrity(t *testing.T) {
	bad := EvaluateExportIntegrity(ExportIntegrityContract{
		LogicalCanvasWidth: 960, LogicalCanvasHeight: 540,
		ExportViewportWidth: 800, ExportViewportHeight: 800,
		SubjectBoundsStatus: "clipped", TextVisibilityStatus: "occluded",
		MultiTimestampSubjectPresence: false, NonBlankFrames: false,
		SvgSnapshotStatus: "failed", FfmpegDecodeStatus: "failed",
		VideoDurationSec: 4.0, ExpectedDurationSec: 8.0,
		VideoFrameCount: 90, ExpectedMinFrames: 190,
	})
	if bad.Passed || len(bad.Issues) < 5 {
		t.Fatalf("expected export integrity failure with >=5 issues, got %+v", bad)
	}

	good := EvaluateExportIntegrity(ExportIntegrityContract{
		LogicalCanvasWidth: 960, LogicalCanvasHeight: 540,
		ExportViewportWidth: 960, ExportViewportHeight: 540,
		SubjectBoundsStatus: "ok", TextVisibilityStatus: "visible",
		MultiTimestampSubjectPresence: true, NonBlankFrames: true,
		SvgSnapshotStatus: "sanitized_ok", FfmpegDecodeStatus: "ok",
		VideoDurationSec: 8.0, ExpectedDurationSec: 8.0,
		VideoFrameCount: 192, ExpectedMinFrames: 190,
	})
	if !good.Passed || good.EvidenceStatus != "verified_passed" || len(good.Issues) != 0 {
		t.Fatalf("expected valid export integrity PASS (verified_passed), got %+v", good)
	}

	// Missing all evidence -> MUST be evidence_unavailable & Passed=false (never optimistic success!).
	unavail := EvaluateExportIntegrity(ExportIntegrityContract{
		LogicalCanvasWidth: 960, LogicalCanvasHeight: 540,
	})
	if unavail.Passed || unavail.EvidenceStatus != "evidence_unavailable" || len(unavail.MissingEvidenceFields) == 0 || !hasIssueCode(unavail.Issues, "export_evidence_unavailable") {
		t.Fatalf("missing export evidence must report evidence_unavailable and Passed=false, got %+v", unavail)
	}

	// FfmpegDecodeStatus=not_run MUST NEVER be interpreted as export success.
	notRun := EvaluateExportIntegrity(ExportIntegrityContract{
		LogicalCanvasWidth: 960, LogicalCanvasHeight: 540,
		ExportViewportWidth: 960, ExportViewportHeight: 540,
		SubjectBoundsStatus: "ok", TextVisibilityStatus: "visible",
		MultiTimestampSubjectPresence: true, NonBlankFrames: true,
		SvgSnapshotStatus: "ok", FfmpegDecodeStatus: "not_run",
	})
	if notRun.Passed || notRun.EvidenceStatus != "not_run" || !hasIssueCode(notRun.Issues, "export_step_not_run") {
		t.Fatalf("ffmpegDecodeStatus=not_run must report not_run and Passed=false, got %+v", notRun)
	}

	// Collector with NO probe, NO integrity report, and NO export evidence must never fill optimistic true/ok defaults.
	colRep := CollectVisualQualityDiagnostics(VisualQualityCollectionInput{
		Spec: &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "No Evidence",
			Canvas: spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			Scenes: []spec.Scene{{ID: "s01", Start: 0, End: 6, Purpose: "intro", Visual: "hero"}},
		},
	})
	ex := colRep.ExportIntegrity
	if ex == nil || ex.Passed || ex.EvidenceStatus != "evidence_unavailable" || ex.MultiTimestampSubjectPresence || ex.NonBlankFrames || ex.SvgSnapshotStatus != "not_provided" || ex.FfmpegDecodeStatus != "not_provided" {
		t.Fatalf("collector with missing export evidence must not fill optimistic defaults: %+v", ex)
	}
}

func TestQ8VisualQualityRecipeImpactAndSafeFallback(t *testing.T) {
	base := &spec.MotionSpec{
		SchemaVersion: spec.SchemaVersionV2,
		Title:         "Baseline",
		Canvas:        spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 8},
		Scenes: []spec.Scene{{
			ID: "s01", Start: 0, End: 8, Purpose: "show", Visual: "fade",
			Objects: []spec.SceneObject{{ID: "o1", Label: "Box", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 8}, CopyText: "HI"}},
		}},
	}

	// Sample 1: Product tech explainer (structural impact)
	techRecipe := &spec.MotionSpec{
		SchemaVersion: spec.SchemaVersionV2, Title: "Product Tech",
		Canvas: base.Canvas,
		Scenes: []spec.Scene{
			{ID: "s01", Start: 0, End: 4, Purpose: "assembled_overview", Visual: "zoom", Objects: []spec.SceneObject{{ID: "part-lens", Label: "Lens", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 4}, CopyText: "f/1.4 Optics"}}},
			{ID: "s02", Start: 4, End: 8, Purpose: "exploded_specs", Visual: "explode", Objects: []spec.SceneObject{{ID: "part-soc", Label: "SoC", Role: "diagram_part", RenderKind: "svg", Lifecycle: [2]float64{4, 8}, CopyText: "4nm ISP"}}},
		},
	}
	r1 := EvaluateRecipeImpact("recipe-3d-product-explainer", true, true, base, techRecipe)
	if r1.SurfaceOnly || !r1.EnteredPlanning || !r1.EnteredImplementing || !r1.AffectedSubjectStructure || !r1.AffectedSceneNarrative {
		t.Fatalf("expected structural impact for tech recipe, got %+v", r1)
	}

	// Sample 2: Brand narrative with surface-only decoration change -> MUST mark recipe_surface_only=true!
	surfaceOnlyBrand := &spec.MotionSpec{
		SchemaVersion: spec.SchemaVersionV2, Title: "Baseline",
		Canvas: base.Canvas,
		Scenes: []spec.Scene{{
			ID: "s01", Start: 0, End: 8, Purpose: "show", Visual: "rounded corners + gold border",
			Objects: []spec.SceneObject{
				{ID: "o1", Label: "Box", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 8}, CopyText: "HI"},
				{ID: "dec-line", Label: "Gold Line", Role: "decoration", RenderKind: "svg", Lifecycle: [2]float64{0, 8}},
			},
		}},
	}
	r2 := EvaluateRecipeImpact("recipe-brand-narrative", true, true, base, surfaceOnlyBrand)
	if !r2.SurfaceOnly {
		t.Fatalf("expected recipe_surface_only=true when only decorative styling changed, got %+v", r2)
	}

	// Sample 3: Multimodal + procedural hybrid (structural impact via new companion copy + subject)
	hybridRecipe := &spec.MotionSpec{
		SchemaVersion: spec.SchemaVersionV2, Title: "Hybrid",
		Canvas: base.Canvas,
		Scenes: []spec.Scene{{
			ID: "s01", Start: 0, End: 8, Purpose: "hero_asset_reveal", Visual: "parallax",
			Objects: []spec.SceneObject{
				{ID: "obj-user-asset-1", Label: "Product PNG", Role: "hero_subject", RenderKind: "html", Lifecycle: [2]float64{0, 8}},
				{ID: "obj-callout-1", Label: "Spec", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{1, 7}, CopyText: "CNC Aluminum"},
			},
		}},
	}
	r3 := EvaluateRecipeImpact("recipe-card-product-show", true, true, base, hybridRecipe)
	if r3.SurfaceOnly || !r3.AffectedTextObjectLinks {
		t.Fatalf("expected structural content impact for hybrid recipe, got %+v", r3)
	}

	// Safe fallback: candidate worse than original -> MUST preserve original!
	fbWorse := EvaluateVisualDiagnosticFallback("rev-000", 78.0, "rev-001", 62.0, true)
	if fbWorse.SelectedRevisionID != "rev-000" || !fbWorse.PreservedOriginal || fbWorse.AppliedLocalRepair {
		t.Fatalf("must preserve better original when candidate regresses: %+v", fbWorse)
	}
	// Safe fallback: no safe local repair -> MUST preserve original!
	fbNoRepair := EvaluateVisualDiagnosticFallback("rev-000", 70.0, "", 0, false)
	if fbNoRepair.SelectedRevisionID != "rev-000" || !fbNoRepair.PreservedOriginal {
		t.Fatalf("must preserve original when local repair unavailable: %+v", fbNoRepair)
	}
}
