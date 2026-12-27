package api

import (
	"context"
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// TestQ8VisualQualityRunReportDefaultOffAndOptIn verifies:
//   - Default Static Compatibility keeps VisualQualityDiagnostics == nil (default OFF).
//   - Opt-in diagnostic report propagates cleanly through QualityRun.BuildRunReportLocked().
//   - Zero real paid model calls (0 text calls, 0 image calls, no external network).
func TestQ8VisualQualityRunReportDefaultOffAndOptIn(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_ = ctx

	plan := agent.BudgetPlan{Mode: "standard", MaxCalls: 6}
	tracker := agent.NewBudgetTracker(plan)

	// 1. Default Static Compatibility -> VisualQualityDiagnostics MUST be nil!
	defaultRun := &agent.QualityRun{
		RunID:   "qrun-vq-default",
		Mode:    "standard",
		Tracker: tracker,
		BaseReport: agent.RunReport{
			SchemaVersion: "1.0",
			Status:        "succeeded",
			BudgetPlan:    plan,
		},
	}
	defaultRun.Lock()
	repDefault := defaultRun.BuildRunReportLocked()
	defaultRun.Unlock()
	if repDefault.VisualQualityDiagnostics != nil {
		t.Fatalf("expected VisualQualityDiagnostics=nil by default under Static Compatibility, got %+v", repDefault.VisualQualityDiagnostics)
	}
	if repDefault.TotalCalls != 0 || repDefault.ImageCalls != 0 {
		t.Fatalf("expected 0 text & 0 image calls, got text=%d image=%d", repDefault.TotalCalls, repDefault.ImageCalls)
	}

	// 2. Explicit opt-in diagnostics -> attaches structured contracts without altering Static Compatibility or triggering model calls!
	sp := &spec.MotionSpec{
		SchemaVersion: spec.SchemaVersionV2,
		Title:         "Opt-In Visual Diagnostic",
		Canvas:        spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 8},
		Scenes: []spec.Scene{{
			ID: "s01", Start: 0, End: 8, Purpose: "reveal", Visual: "zoom",
			Objects: []spec.SceneObject{{ID: "o1", Label: "Decor", Role: "decoration", RenderKind: "svg", Lifecycle: [2]float64{0, 8}}},
		}},
	}
	vq := &critic.VisualQualityDiagnosticReport{
		SchemaVersion:     "1.0",
		DiagnosticOnly:    true,
		DefaultPolicyKept: "static_compatibility",
		NarrativeCoverage: critic.EvaluateNarrativeCoverage(sp),
		SemanticAssets: critic.ClassifySemanticAssets([]critic.SemanticAssetInput{{
			AssetID: "ast-placeholder", FileName: "b01_real_blender.glb",
			UsageClass: "production_asset", GovernancePresent: true, Verified: true,
			IsGLB: true, GLBLoadedInRuntime: true, PrimitiveCount: 4, MaterialCount: 4,
			GeometrySummary: "four_color_blocks",
		}}),
		ArtisticQuality: "NOT_PROVEN",
	}

	optInRun := &agent.QualityRun{
		RunID:                    "qrun-vq-optin",
		Mode:                     "standard",
		Tracker:                  agent.NewBudgetTracker(plan),
		VisualQualityDiagnostics: vq,
		BaseReport: agent.RunReport{
			SchemaVersion: "1.0",
			Status:        "succeeded",
			BudgetPlan:    plan,
		},
	}
	optInRun.Lock()
	repOptIn := optInRun.BuildRunReportLocked()
	optInRun.Unlock()

	if repOptIn.VisualQualityDiagnostics == nil {
		t.Fatalf("expected VisualQualityDiagnostics propagated in BuildRunReportLocked")
	}
	if !repOptIn.VisualQualityDiagnostics.DiagnosticOnly ||
		repOptIn.VisualQualityDiagnostics.DefaultPolicyKept != "static_compatibility" ||
		repOptIn.VisualQualityDiagnostics.ArtisticQuality != "NOT_PROVEN" {
		t.Fatalf("unexpected diagnostic policy fields: %+v", repOptIn.VisualQualityDiagnostics)
	}
	if !repOptIn.VisualQualityDiagnostics.SemanticAssets.HasPlaceholderGeometry {
		t.Fatalf("expected placeholder GLB flagged in SemanticAssets")
	}
	if !repOptIn.VisualQualityDiagnostics.NarrativeCoverage.DecorationOnly {
		t.Fatalf("expected decoration-only narrative flagged")
	}
	if repOptIn.TotalCalls != 0 || repOptIn.ImageCalls != 0 {
		t.Fatalf("zero-paid diagnostic MUST make 0 text & 0 image calls, got text=%d image=%d", repOptIn.TotalCalls, repOptIn.ImageCalls)
	}
}
