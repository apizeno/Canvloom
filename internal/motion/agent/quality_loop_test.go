package agent

import (
	"testing"
	"time"

	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/protocol"
)

func fptr(v float64) *float64 { return &v }

func fullDims(v float64) critic.ArtisticDimensions {
	return critic.ArtisticDimensions{
		VisualBeauty: fptr(v),
		Creativity:   fptr(v),
		Motion:       fptr(v),
		VisualDetail: fptr(v),
		Rhythm:       fptr(v),
		Intent:       fptr(v),
		Consistency:  fptr(v),
	}
}

func TestQ2_ExplicitVisionDisableAndMultiModelPricingIsolation(t *testing.T) {
	// 1. Explicit VisionEnabled=false must disable vision even for inferred VLM (gpt-6.2-sol).
	disable := false
	caps := ResolveModelCapabilities("gpt-6.2-sol", "openai.responses", &ModelCapabilities{
		VisionEnabled: &disable,
	})
	if caps.SupportsVision {
		t.Fatalf("expected explicit VisionEnabled=false to disable vision on gpt-6.2-sol")
	}

	// 2. Multi-model pricing isolation: generator uses $5/$15, critic uses DIFFERENT pricing ($1/$3),
	// and a third call has unknown pricing (nil/nil) -> must NOT apply generator price and must mark partial unknown pricing.
	maxCost := 0.05
	genIn, genOut := 5.0, 15.0
	critIn, critOut := 1.0, 3.0
	plan := (BudgetPlanner{}).Resolve(BudgetRequest{
		Mode:                     "standard",
		Complexity:               "medium",
		DurationSeconds:          8,
		MaxCostUSD:               &maxCost,
		InputPricePerMillionUSD:  &genIn,
		OutputPricePerMillionUSD: &genOut,
	}, ResolveModelCapabilities("gpt-6.2-sol", "openai.responses", nil))

	tracker := NewBudgetTracker(plan)

	// Call 1 (generator): 1000 in + 1000 out at $5/$15 => $0.005 + $0.015 = $0.020
	r1, err := tracker.Reserve("implementing", 4096)
	if err != nil {
		t.Fatalf("reserve 1: %v", err)
	}
	tracker.ReconcileWithPricing(r1, &protocol.Usage{PromptTokens: 1000, CompletionTokens: 1000, TotalTokens: 2000}, &genIn, &genOut, nil)

	// Call 2 (different critic model): 2000 in + 1000 out at $1/$3 => $0.002 + $0.003 = $0.005 (total $0.025)
	r2, err := tracker.Reserve("critique", 3072)
	if err != nil {
		t.Fatalf("reserve 2: %v", err)
	}
	tracker.ReconcileWithPricing(r2, &protocol.Usage{PromptTokens: 2000, CompletionTokens: 1000, TotalTokens: 3000}, &critIn, &critOut, nil)

	snap2 := tracker.Snapshot()
	if snap2.KnownCostUSD == nil || *snap2.KnownCostUSD < 0.0249 || *snap2.KnownCostUSD > 0.0251 {
		t.Fatalf("expected multi-model cost $0.025 (not generator-priced $0.045), got %v", snap2.KnownCostUSD)
	}

	// Call 3 (critic model with unknown pricing): nil/nil pricing must stay unknown, increment UnknownPricingCalls.
	r3, err := tracker.Reserve("critique", 3072)
	if err != nil {
		t.Fatalf("reserve 3: %v", err)
	}
	tracker.ReconcileWithPricing(r3, &protocol.Usage{PromptTokens: 2000, CompletionTokens: 500, TotalTokens: 2500}, nil, nil, nil)

	snap3 := tracker.Snapshot()
	if snap3.UnknownPricingCalls != 1 {
		t.Fatalf("expected UnknownPricingCalls=1, got %d", snap3.UnknownPricingCalls)
	}
	if snap3.KnownCostUSD == nil || *snap3.KnownCostUSD < 0.0249 || *snap3.KnownCostUSD > 0.0251 {
		t.Fatalf("expected unknown-pricing call not to forge additional cost, got %v", snap3.KnownCostUSD)
	}
}

func TestQ2_RepairPlannerPrioritizationAndSkipRules(t *testing.T) {
	planner := RepairPlanner{}

	// Passed critique -> skip repair.
	pPass := planner.BuildPlan(&critic.VisualCritiqueReport{
		EvaluationStatus: "evaluated",
		Passed:           true,
	})
	if pPass.ShouldRepair {
		t.Fatalf("expected ShouldRepair=false when critique passed")
	}

	// Failed/not_evaluated critique -> skip blind repair.
	pNotEval := planner.BuildPlan(&critic.VisualCritiqueReport{
		EvaluationStatus: "not_evaluated",
		Passed:           false,
	})
	if pNotEval.ShouldRepair {
		t.Fatalf("expected ShouldRepair=false when evaluation is not_evaluated")
	}

	// Mixed defects -> prioritized critical (P1) > major visual (P2) > major subjective (P3) > minor (P4).
	pMixed := planner.BuildPlan(&critic.VisualCritiqueReport{
		EvaluationStatus: "evaluated",
		Passed:           false,
		Defects: []critic.VisualDefect{
			{ID: "d-minor", Category: "subjective_aesthetic", Severity: "minor", Type: "pacing", Evidence: "Slightly fast", Suggestion: "Add 0.2s hold"},
			{ID: "d-subj", Category: "subjective_aesthetic", Severity: "major", Type: "composition", Evidence: "Could balance better", Suggestion: "Adjust weight"},
			{ID: "d-crit", Category: "vlm_visual_defect", Severity: "critical", Type: "text_overlap", SceneID: "s02", Evidence: "Title collides with shape", Suggestion: "Move title to y=12%"},
			{ID: "d-vis", Category: "vlm_visual_defect", Severity: "major", Type: "contrast", SceneID: "s01", Evidence: "Low contrast label", Suggestion: "Lighten text to #fff"},
		},
	})
	if !pMixed.ShouldRepair || len(pMixed.Actions) != 4 {
		t.Fatalf("expected ShouldRepair=true with 4 prioritized actions, got %+v", pMixed)
	}
	wantOrder := []string{"d-crit", "d-vis", "d-subj", "d-minor"}
	for i, id := range wantOrder {
		if pMixed.Actions[i].DefectID != id {
			t.Fatalf("action[%d] = %s, want %s", i, pMixed.Actions[i].DefectID, id)
		}
	}
}

func TestQ2_CandidateSelectorRollbackIncomparableAndQ1DegradedPreservation(t *testing.T) {
	sel := CandidateSelector{}
	fullCov := []string{"visualBeauty", "creativity", "motion", "visualDetail", "rhythm", "intent", "consistency"}
	ts4 := []float64{0.25, 2.5, 5.0, 7.75}

	rev0 := CandidateRevision{
		RevisionID:   "rev-000",
		Round:        0,
		HTML:         "<!doctype html><html><body>v0</body></html>",
		HTMLSHA256:   HashHTML("v0"),
		Technical:    critic.TechnicalReport{Passed: true, Score: 100},
		RenderStatus: "succeeded",
		Eligible:     true,
		Critique: &critic.VisualCritiqueReport{
			SchemaVersion:     critic.VisualCritiqueSchemaVersion,
			EvaluationStatus:  "evaluated",
			Model:             "gpt-6.2-sol",
			Coverage:          fullCov,
			Dimensions:        fullDims(74),
			ArtisticScore:     fptr(74),
			Passed:            false,
			SampledFrameCount: 4,
			SampledTimestamps: ts4,
			Defects: []critic.VisualDefect{
				{ID: "d1", Category: "vlm_visual_defect", Severity: "critical", Type: "text_overlap"},
			},
		},
	}

	// Case A: Repair eliminates critical defect and raises score -> PROMOTE.
	rev1Better := rev0
	rev1Better.RevisionID = "rev-001"
	rev1Better.Round = 1
	rev1Better.Critique = &critic.VisualCritiqueReport{
		SchemaVersion:     critic.VisualCritiqueSchemaVersion,
		EvaluationStatus:  "evaluated",
		Model:             "gpt-6.2-sol",
		Coverage:          fullCov,
		Dimensions:        fullDims(88),
		ArtisticScore:     fptr(88),
		Passed:            true,
		SampledFrameCount: 4,
		SampledTimestamps: ts4,
		Defects:           nil,
	}
	if ok, reason := sel.ShouldPromoteCandidate(&rev0, rev1Better); !ok {
		t.Fatalf("expected better repair to be promoted, got rejected: %s", reason)
	}

	// Case B: Repair shrinks sampled frames (4 -> 2) -> INCOMPARABLE -> ROLLBACK.
	rev1Shrank := rev1Better
	rev1Shrank.Critique = &critic.VisualCritiqueReport{
		SchemaVersion:     critic.VisualCritiqueSchemaVersion,
		EvaluationStatus:  "evaluated",
		Model:             "gpt-6.2-sol",
		Coverage:          fullCov,
		Dimensions:        fullDims(95),
		ArtisticScore:     fptr(95),
		Passed:            true,
		SampledFrameCount: 2,
		SampledTimestamps: []float64{0.25, 7.75},
	}
	if ok, _ := sel.ShouldPromoteCandidate(&rev0, rev1Shrank); ok {
		t.Fatalf("expected repair with fewer sampled frames to be rejected as incomparable")
	}

	// Case C: Repair introduces intent_mismatch -> ROLLBACK.
	rev1Intent := rev1Better
	rev1Intent.Critique = &critic.VisualCritiqueReport{
		SchemaVersion:     critic.VisualCritiqueSchemaVersion,
		EvaluationStatus:  "evaluated",
		Model:             "gpt-6.2-sol",
		Coverage:          fullCov,
		Dimensions:        fullDims(85),
		ArtisticScore:     fptr(85),
		Passed:            false,
		SampledFrameCount: 4,
		SampledTimestamps: ts4,
		Defects: []critic.VisualDefect{
			{ID: "d2", Category: "vlm_visual_defect", Severity: "major", Type: "intent_mismatch"},
		},
	}
	if ok, _ := sel.ShouldPromoteCandidate(&rev0, rev1Intent); ok {
		t.Fatalf("expected repair introducing intent_mismatch to be rejected")
	}

	// Case D: Repair truncated or render_failed -> INELIGIBLE -> ROLLBACK.
	rev1Trunc := rev1Better
	rev1Trunc.Truncated = true
	if sel.IsEligible(rev1Trunc) {
		t.Fatalf("truncated candidate must not be eligible")
	}
	rev1RenderFail := rev1Better
	rev1RenderFail.RenderStatus = "render_failed"
	if sel.IsEligible(rev1RenderFail) {
		t.Fatalf("render_failed candidate must not be eligible")
	}

	// Case E: Preserving Q1 PriorDegradedReasons even when Q2 critique passes!
	plan := (BudgetPlanner{}).Resolve(BudgetRequest{Mode: "standard", Complexity: "medium", DurationSeconds: 8}, ResolveModelCapabilities("gpt-6.2-sol", "openai.responses", nil))
	run := &QualityRun{
		RunID:                "qrun-test-q1-preserve",
		Enabled:              true,
		Mode:                 "standard",
		MaxRepairRounds:      1,
		Tracker:              NewBudgetTracker(plan),
		BaseReport:           RunReport{SchemaVersion: "1.0", BudgetPlan: plan, PlanningStatus: "planning_degraded"},
		PriorDegradedReasons: []string{"planning degraded after 2 attempt(s): invalid JSON"},
		Revisions:            []CandidateRevision{rev1Better},
		ActiveRevisionID:     "rev-001",
		SelectedRevisionID:   "rev-001",
		QualityLoopStatus:    "passed",
	}
	rep := run.BuildRunReportLocked()
	if rep.Status != RunStatusDegraded {
		t.Fatalf("Q2 critique pass must NOT erase Q1 planning_degraded status; got %q", rep.Status)
	}
	if len(rep.DegradedReasons) == 0 {
		t.Fatalf("expected Q1 degraded reasons to be preserved in RunReport")
	}
}

func TestQ2_QualityRunStoreCapacityAndTTLEviction(t *testing.T) {
	store := NewQualityRunStore(2, 50*time.Millisecond)
	id1 := store.Create(&QualityRun{})
	id2 := store.Create(&QualityRun{})
	id3 := store.Create(&QualityRun{})

	if _, err := store.Get(id1); err != ErrRunNotFound {
		t.Fatalf("expected oldest run %s to be evicted at maxRuns=2, got err=%v", id1, err)
	}
	if _, err := store.Get(id2); err != nil {
		t.Fatalf("expected %s to exist, got %v", id2, err)
	}
	if _, err := store.Get(id3); err != nil {
		t.Fatalf("expected %s to exist, got %v", id3, err)
	}

	time.Sleep(70 * time.Millisecond)
	if _, err := store.Get(id3); err != ErrRunNotFound {
		t.Fatalf("expected %s to expire after TTL, got err=%v", id3, err)
	}
}

func TestCandidateSelector_ScoreScaleDriftCannotCauseFalseImprovement(t *testing.T) {
	sel := CandidateSelector{}
	score6 := 6.0
	score72 := 72.0
	tech := critic.TechnicalReport{Passed: true, Score: 100}
	ts := []float64{1.0, 2.5, 4.7, 7.75}
	cov := []string{"visualBeauty", "creativity", "motion", "visualDetail", "rhythm", "intent", "consistency"}

	// Same defect count (0 critical, 0 major), but baseline drifted to 0-10 scale (6.0) and candidate is 0-100 (72.0).
	// CandidateSelector MUST NOT promote candidate based on illusory 6.0 -> 72.0 score jump!
	best := CandidateRevision{
		RevisionID: "rev-000", HTML: "<html>v0</html>", Technical: tech, RenderStatus: "succeeded", Eligible: true,
		Critique: &critic.VisualCritiqueReport{
			SchemaVersion:     critic.VisualCritiqueSchemaVersion,
			ProtocolVersion:   critic.VisualCritiqueProtocolVersion,
			ScoreScale:        critic.ScoreScaleAmbiguousLow,
			EvaluationStatus:  "evaluated",
			Model:             "gpt-6.2-sol",
			Coverage:          cov,
			ArtisticScore:     &score6,
			SampledFrameCount: 4,
			SampledTimestamps: ts,
		},
	}
	candSameDefects := CandidateRevision{
		RevisionID: "rev-001", HTML: "<html>v1</html>", Technical: tech, RenderStatus: "succeeded", Eligible: true,
		Critique: &critic.VisualCritiqueReport{
			SchemaVersion:     critic.VisualCritiqueSchemaVersion,
			ProtocolVersion:   critic.VisualCritiqueProtocolVersion,
			ScoreScale:        critic.ScoreScale0To100,
			EvaluationStatus:  "evaluated",
			Model:             "gpt-6.2-sol",
			Coverage:          cov,
			ArtisticScore:     &score72,
			SampledFrameCount: 4,
			SampledTimestamps: ts,
		},
	}
	if promote, why := sel.ShouldPromoteCandidate(&best, candSameDefects); promote {
		t.Fatalf("expected scale-mismatched score jump (6.0 -> 72.0) to be rejected, got promote=true (%s)", why)
	}

	// However, severe-defect-first strategy MUST remain intact: if baseline had 1 critical defect and candidate eliminated it, promote!
	bestWithCrit := best
	bestWithCrit.Critique = &critic.VisualCritiqueReport{
		SchemaVersion:     critic.VisualCritiqueSchemaVersion,
		ProtocolVersion:   critic.VisualCritiqueProtocolVersion,
		ScoreScale:        critic.ScoreScaleAmbiguousLow,
		EvaluationStatus:  "evaluated",
		Model:             "gpt-6.2-sol",
		Coverage:          cov,
		ArtisticScore:     &score6,
		SampledFrameCount: 4,
		SampledTimestamps: ts,
		Defects:           []critic.VisualDefect{{ID: "d1", Category: "vlm_visual_defect", Type: "text_overlap", Severity: "critical", TimeRange: [2]float64{6.9, 7.75}}},
	}
	if promote, why := sel.ShouldPromoteCandidate(&bestWithCrit, candSameDefects); !promote {
		t.Fatalf("expected critical defect elimination to still promote under defect-first strategy, got promote=false (%s)", why)
	}

	// Protocol version mismatch must be rejected as incomparable.
	candProtoMismatch := candSameDefects
	candProtoMismatch.Critique = &critic.VisualCritiqueReport{
		SchemaVersion:     critic.VisualCritiqueSchemaVersion,
		ProtocolVersion:   "2.0",
		ScoreScale:        critic.ScoreScale0To100,
		EvaluationStatus:  "evaluated",
		Model:             "gpt-6.2-sol",
		Coverage:          cov,
		ArtisticScore:     &score72,
		SampledFrameCount: 4,
		SampledTimestamps: ts,
	}
	if promote, why := sel.ShouldPromoteCandidate(&best, candProtoMismatch); promote {
		t.Fatalf("expected protocol mismatch (2.1 -> 2.0) to be rejected, got promote=true (%s)", why)
	}
}
