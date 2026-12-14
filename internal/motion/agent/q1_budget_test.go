package agent

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestQ1_TaskAnalysisAndDynamicBudgetDifferentiation(t *testing.T) {
	lowTask := AnalyzeTask(GenerateInput{
		Prompt:      "用我上传的 Logo 做一段极简电影感片头，斜向扫光掠过边缘",
		StylePreset: "logo-sweep-intro",
		DurationSec: 5,
		LogoURL:     "/api/v1/assets/logo.png",
	})
	medTask := AnalyzeTask(GenerateInput{
		Prompt:      "把品牌故事画成极简几何叙事动画，用色块变形与大字标题讲清理念",
		StylePreset: "minimal-brand",
		DurationSec: 8,
	})
	highTask := AnalyzeTask(GenerateInput{
		Prompt:      "用 3D 分层爆炸动画讲清智能硬件内部光学镜头、核心芯片与电池架构原理",
		StylePreset: "3d-product-explainer",
		DurationSec: 8,
	})

	if lowTask.Complexity != "low" {
		t.Fatalf("expected low complexity for 5s logo intro, got %s (score=%d)", lowTask.Complexity, lowTask.ComplexityScore)
	}
	if medTask.Complexity != "medium" {
		t.Fatalf("expected medium complexity for 8s brand narrative, got %s (score=%d)", medTask.Complexity, medTask.ComplexityScore)
	}
	if highTask.Complexity != "high" {
		t.Fatalf("expected high complexity for 3D exploded hardware, got %s (score=%d)", highTask.Complexity, highTask.ComplexityScore)
	}

	caps := ResolveModelCapabilities("gpt-6.2-sol", "openai.responses", nil)
	planner := BudgetPlanner{}
	pLow := planner.Resolve(BudgetRequest{Mode: "standard", Complexity: lowTask.Complexity, DurationSeconds: 5}, caps)
	pMed := planner.Resolve(BudgetRequest{Mode: "standard", Complexity: medTask.Complexity, DurationSeconds: 8}, caps)
	pHigh := planner.Resolve(BudgetRequest{Mode: "standard", Complexity: highTask.Complexity, DurationSeconds: 8}, caps)
	pProHigh := planner.Resolve(BudgetRequest{Mode: "pro", Complexity: highTask.Complexity, DurationSeconds: 8}, caps)
	pFastHigh := planner.Resolve(BudgetRequest{Mode: "fast", Complexity: highTask.Complexity, DurationSeconds: 8}, caps)

	if !(pLow.Implementing.MaxOutputTokens < pMed.Implementing.MaxOutputTokens && pMed.Implementing.MaxOutputTokens < pHigh.Implementing.MaxOutputTokens) {
		t.Fatalf("expected implementing tokens to scale with complexity: low=%d med=%d high=%d",
			pLow.Implementing.MaxOutputTokens, pMed.Implementing.MaxOutputTokens, pHigh.Implementing.MaxOutputTokens)
	}
	if !(pLow.Planning.MaxOutputTokens < pMed.Planning.MaxOutputTokens && pMed.Planning.MaxOutputTokens < pHigh.Planning.MaxOutputTokens) {
		t.Fatalf("expected planning tokens to scale with complexity: low=%d med=%d high=%d",
			pLow.Planning.MaxOutputTokens, pMed.Planning.MaxOutputTokens, pHigh.Planning.MaxOutputTokens)
	}
	if pProHigh.Implementing.MaxOutputTokens <= pHigh.Implementing.MaxOutputTokens {
		t.Fatalf("expected pro budget (%d) > standard budget (%d) for high complexity",
			pProHigh.Implementing.MaxOutputTokens, pHigh.Implementing.MaxOutputTokens)
	}
	if pFastHigh.Planning.MaxOutputTokens != 0 || pFastHigh.Repair.MaxAttempts != 0 {
		t.Fatalf("expected fast mode to skip planning and repair, got %+v", pFastHigh)
	}
}

func TestQ1_BudgetPlannerClampsToProviderCapabilityAndReportsConstraint(t *testing.T) {
	smallCaps := ResolveModelCapabilities("small-local-model", "openai.chat", &ModelCapabilities{
		MaxOutputTokens: 4096,
		ContextWindow:   16384,
	})
	plan := (BudgetPlanner{}).Resolve(BudgetRequest{
		Mode:            "pro",
		Complexity:      "high",
		DurationSeconds: 8,
	}, smallCaps)

	if !plan.CapabilityConstrained || len(plan.ConstraintNotes) == 0 {
		t.Fatalf("expected capability constraint to be flagged with actionable notes, got %+v", plan)
	}
	if plan.Implementing.MaxOutputTokens != 4096 || plan.Planning.MaxOutputTokens != 4096 {
		t.Fatalf("expected stage outputs clamped to 4096, got plan=%d impl=%d",
			plan.Planning.MaxOutputTokens, plan.Implementing.MaxOutputTokens)
	}
}

func TestQ1_PlanningRetryRepairsInvalidJSONWithErrorFeedback(t *testing.T) {
	orch := NewOrchestrator(nil)
	calls := 0
	var retryPromptSeen string
	var implSysPromptSeen string

	mockInvoke := func(_ context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error) {
		calls++
		switch calls {
		case 1:
			return &protocol.ChatResult{
				Text:         `{"title": "Broken", "scenes": []}`,
				FinishReason: "stop",
				Model:        "gpt-6.2-sol-2026",
				Usage:        &protocol.Usage{PromptTokens: 300, CompletionTokens: 80, TotalTokens: 380},
			}, nil
		case 2:
			retryPromptSeen = req.Messages[len(req.Messages)-1].Content
			return &protocol.ChatResult{
				Text:         `{"title":"Fixed Brand","intent":{"type":"brand-intro","objective":"Explain brand story"},"canvas":{"duration":8},"artDirection":{"concept":"Swiss grid","palette":["#111","#fff","#e11d48"],"typography":"Bold sans","composition":"Safe margins","motionLanguage":"Crisp"},"scenes":[{"id":"s01","start":0,"end":4,"purpose":"hook","visual":"Shape enters","engine":"gsap-svg"},{"id":"s02","start":4,"end":8,"purpose":"resolve","visual":"Headline locks in","engine":"gsap-svg"}]}`,
				FinishReason: "completed",
				Model:        "gpt-6.2-sol-2026",
				Usage:        &protocol.Usage{PromptTokens: 420, CompletionTokens: 160, TotalTokens: 580, ReasoningTokens: 45},
			}, nil
		default:
			implSysPromptSeen = req.Messages[0].Content
			return &protocol.ChatResult{
				Text:         "<!doctype html><html><head><title>Brand</title></head><body><svg id=\"s\" viewBox=\"0 0 1920 1080\"></svg><script>const tl = gsap.timeline({paused:true}); window.CanvloomMotion.registerTimeline(tl, 8);</script></body></html>",
				FinishReason: "completed",
				Model:        "gpt-6.2-sol-2026",
				Usage:        &protocol.Usage{PromptTokens: 600, CompletionTokens: 900, TotalTokens: 1500},
			}, nil
		}
	}

	out, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:       "把品牌故事画成极简几何叙事动画",
		DurationSec:  8,
		AspectRatio:  "16:9",
		Mode:         "standard",
		ModelID:      "gpt-6.2-sol",
		ProtocolType: "openai.responses",
	}, mockInvoke)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected 3 calls (failed plan + repaired plan + impl), got %d", calls)
	}
	if out.PlanningStatus != "planning_repaired" {
		t.Fatalf("expected planning_repaired, got %q", out.PlanningStatus)
	}
	if out.Status != RunStatusSucceeded || out.RunReport == nil || out.RunReport.Status != RunStatusSucceeded {
		t.Fatalf("expected clean repaired run to have status=succeeded, got out.Status=%q report=%+v", out.Status, out.RunReport)
	}
	if !strings.Contains(retryPromptSeen, "PLANNING RETRY") || !strings.Contains(retryPromptSeen, "at least one scene is required") {
		t.Fatalf("expected retry prompt to include prior validation error, got %q", retryPromptSeen)
	}
	if strings.Contains(implSysPromptSeen, "3,500-7,000") {
		t.Fatalf("expected Q1-06 short-HTML char target to be removed from standard prompt")
	}
	if out.RunReport == nil || out.RunReport.TotalCalls != 3 || out.RunReport.ProviderReturnedModel != "gpt-6.2-sol-2026" {
		t.Fatalf("unexpected RunReport: %+v", out.RunReport)
	}
	if out.RunReport.TotalReasoningTokens == nil || *out.RunReport.TotalReasoningTokens != 45 {
		t.Fatalf("expected reasoning tokens 45 in RunReport, got %+v", out.RunReport.TotalReasoningTokens)
	}
}

func TestQ1_PlanningExhaustedMarksDegradedNeverInfiniteRetry(t *testing.T) {
	orch := NewOrchestrator(nil)
	calls := 0
	mockInvoke := func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		calls++
		if calls <= 2 {
			return &protocol.ChatResult{
				Text:         "not json at all",
				FinishReason: "stop",
			}, nil
		}
		return &protocol.ChatResult{
			Text:         "<!doctype html><html><head><title>OK</title></head><body><div>OK</div><script>const tl = gsap.timeline({paused:true}); window.CanvloomMotion.registerTimeline(tl, 8);</script></body></html>",
			FinishReason: "stop",
		}, nil
	}

	out, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Brand motion",
		DurationSec: 8,
		Mode:        "standard",
		ModelID:     "gpt-6.2-sol",
	}, mockInvoke)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected bounded 2 planning attempts + 1 implementing = 3 calls, got %d", calls)
	}
	if out.PlanningStatus != "planning_degraded" {
		t.Fatalf("expected planning_degraded, got %q", out.PlanningStatus)
	}
	if out.Status != RunStatusDegraded || out.RunReport == nil || out.RunReport.Status != RunStatusDegraded {
		t.Fatalf("expected planning_degraded run to report status=degraded, got out.Status=%q report=%+v", out.Status, out.RunReport)
	}
	if out.RunReport == nil || out.RunReport.UnknownUsageCalls != 3 || out.RunReport.TotalTokens != nil {
		t.Fatalf("expected unknown usage to remain nil (not forged 0), got %+v", out.RunReport)
	}
}

func TestQ1_TruncatedOutputNeverReportedAsCleanSuccess(t *testing.T) {
	orch := NewOrchestrator(nil)
	calls := 0
	mockInvoke := func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		calls++
		if calls == 1 {
			return &protocol.ChatResult{
				Text: `{"title":"Hardware","intent":{"type":"product-explainer","objective":"Explode lens"},"canvas":{"duration":8},"artDirection":{"concept":"3D cutaway","palette":["#0b1014","#fff","#10b981"],"typography":"Sans","composition":"Center","motionLanguage":"Mechanical"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"demo","visual":"Lens layers separate","engine":"gsap-svg"}]}`,
			}, nil
		}
		// Both implementing and tech-repair get truncated with OpenAI Responses incomplete reason.
		return &protocol.ChatResult{
			Text:         "<!doctype html><html><body><svg><g id='lens'",
			FinishReason: "incomplete:max_output_tokens",
		}, nil
	}

	out, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:       "3D hardware lens breakdown",
		DurationSec:  8,
		Mode:         "standard",
		ModelID:      "gpt-6.2-sol",
		ProtocolType: "openai.responses",
	}, mockInvoke)
	if err == nil {
		t.Fatalf("expected error when final HTML remains truncated and fails technical verification")
	}
	if out == nil || out.RunReport == nil || !out.RunReport.Truncated || out.RunReport.TechnicalPassed || out.Status != RunStatusFailed || out.RunReport.Status != RunStatusFailed {
		t.Fatalf("expected RunReport to explicitly record failed/truncated state, got %+v", out)
	}
}

func TestQ1_ContextCancellationStopsImmediately(t *testing.T) {
	orch := NewOrchestrator(nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := 0
	_, err := orch.Generate(ctx, GenerateInput{
		Prompt:      "Brand intro",
		DurationSec: 8,
		Mode:        "standard",
		ModelID:     "gpt-6.2-sol",
	}, func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		called++
		return nil, context.Canceled
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if called != 0 {
		t.Fatalf("expected 0 model calls when context is already canceled, got %d", called)
	}
}

func TestQ1_BudgetTrackerAtomicConcurrencyAndHardCaps(t *testing.T) {
	plan := BudgetPlan{
		DynamicEnabled: true,
		Mode:           "pro",
		Complexity:     "high",
		TotalTokenCap:  10000,
		MaxCalls:       5,
	}
	tracker := NewBudgetTracker(plan)

	var wg sync.WaitGroup
	var succeeded atomic.Int32
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resv, err := tracker.Reserve("implementing", 3000)
			if err != nil {
				return
			}
			succeeded.Add(1)
			tracker.Reconcile(resv, &protocol.Usage{
				PromptTokens:     500,
				CompletionTokens: 1500,
				TotalTokens:      2000,
			}, nil)
		}()
	}
	wg.Wait()

	snap := tracker.Snapshot()
	if int(succeeded.Load()) > plan.MaxCalls {
		t.Fatalf("atomic call cap violated: succeeded=%d > maxCalls=%d", succeeded.Load(), plan.MaxCalls)
	}
	if snap.UsedTotalTokens > plan.TotalTokenCap {
		t.Fatalf("atomic token cap violated: used=%d > cap=%d", snap.UsedTotalTokens, plan.TotalTokenCap)
	}
	if !snap.Exhausted {
		t.Fatalf("expected budget tracker to report Exhausted after 16 competing reservations")
	}
}

func TestQ1_MaxCostUSDEnforcedWhenPricingKnownAndFlaggedWhenUnknown(t *testing.T) {
	orch := NewOrchestrator(nil)
	maxCost := 0.005
	inPrice := 5.0
	outPrice := 15.0

	// 1. With known pricing, planning consumes $0.015 (> $0.005) -> implementing must be blocked by ErrBudgetExceeded.
	calls := 0
	out, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Brand motion",
		DurationSec: 8,
		Mode:        "standard",
		ModelID:     "gpt-6.2-sol",
		Budget: &BudgetRequest{
			MaxCostUSD:               &maxCost,
			InputPricePerMillionUSD:  &inPrice,
			OutputPricePerMillionUSD: &outPrice,
		},
	}, func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		calls++
		return &protocol.ChatResult{
			Text: `{"title":"Costly","intent":{"type":"brand-intro","objective":"Test"},"canvas":{"duration":8},"artDirection":{"concept":"Clean","palette":["#111","#fff"]},"scenes":[{"id":"s01","start":0,"end":8,"visual":"Logo","engine":"gsap-svg"}]}`,
			Usage: &protocol.Usage{
				PromptTokens:     1000,
				CompletionTokens: 1000, // 0.005 + 0.015 = $0.020 > $0.005
				TotalTokens:      2000,
			},
		}, nil
	})
	if !errors.Is(err, ErrBudgetExceeded) {
		t.Fatalf("expected ErrBudgetExceeded when known cost exceeds MaxCostUSD, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected implementing call to be blocked after planning exceeded cost cap, got %d calls", calls)
	}
	if out == nil || out.RunReport == nil || out.RunReport.CostEnforcementStatus != "post_call_enforced" || out.RunReport.EstimatedCostUSD == nil || !out.RunReport.BudgetExhausted || !out.RunReport.CostLimitExceeded || out.RunReport.CostOvershootUSD == nil || *out.RunReport.CostOvershootUSD <= 0 || out.Status != RunStatusFailed {
		t.Fatalf("expected preserved failed RunReport with post_call_enforced cost cap and overshoot, got %+v", out)
	}

	// 2. Final-call overshoot: single fast-mode call succeeds technically, but post-call settled cost
	// exceeds MaxCostUSD even though Reserve() is never called again. Must record CostLimitExceeded,
	// CostOvershootUSD, BudgetExhausted, and status=degraded (never clean succeeded).
	outFinalOvershoot, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Brand motion",
		DurationSec: 8,
		Mode:        "fast",
		ModelID:     "gpt-6.2-sol",
		Budget: &BudgetRequest{
			MaxCostUSD:               &maxCost,
			InputPricePerMillionUSD:  &inPrice,
			OutputPricePerMillionUSD: &outPrice,
		},
	}, func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		return &protocol.ChatResult{
			Text:         "<!doctype html><html><head><title>OK</title></head><body><div>OK</div><script>const tl = gsap.timeline({paused:true}); window.CanvloomMotion.registerTimeline(tl, 8);</script></body></html>",
			FinishReason: "stop",
			Usage: &protocol.Usage{
				PromptTokens:     1000,
				CompletionTokens: 1000, // $0.020 > $0.005 -> overshoot $0.015
				TotalTokens:      2000,
			},
		}, nil
	})
	if err != nil {
		t.Fatalf("expected deliverable on final-call cost overshoot, got err=%v", err)
	}
	if outFinalOvershoot.Status != RunStatusDegraded || outFinalOvershoot.RunReport == nil || outFinalOvershoot.RunReport.Status != RunStatusDegraded {
		t.Fatalf("expected final-call cost overshoot to be marked degraded, got status=%q report=%+v", outFinalOvershoot.Status, outFinalOvershoot.RunReport)
	}
	if outFinalOvershoot.RunReport.CostEnforcementStatus != "post_call_enforced" || !outFinalOvershoot.RunReport.CostLimitExceeded || !outFinalOvershoot.RunReport.BudgetExhausted {
		t.Fatalf("expected CostLimitExceeded & BudgetExhausted on final-call overshoot, got %+v", outFinalOvershoot.RunReport)
	}
	if outFinalOvershoot.RunReport.CostOvershootUSD == nil || *outFinalOvershoot.RunReport.CostOvershootUSD < 0.0149 || *outFinalOvershoot.RunReport.CostOvershootUSD > 0.0151 {
		t.Fatalf("expected CostOvershootUSD ~= 0.015, got %v", outFinalOvershoot.RunReport.CostOvershootUSD)
	}

	// 3. Pricing known but upstream omits usage -> must flag post_call_partial_unknown_usage.
	outUnknownCostUsage, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Brand motion",
		DurationSec: 8,
		Mode:        "fast",
		ModelID:     "gpt-6.2-sol",
		Budget: &BudgetRequest{
			MaxCostUSD:               &maxCost,
			InputPricePerMillionUSD:  &inPrice,
			OutputPricePerMillionUSD: &outPrice,
		},
	}, func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		return &protocol.ChatResult{
			Text:         "<!doctype html><html><head><title>OK</title></head><body><div>OK</div><script>const tl = gsap.timeline({paused:true}); window.CanvloomMotion.registerTimeline(tl, 8);</script></body></html>",
			FinishReason: "stop",
			Usage:        nil,
		}, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if outUnknownCostUsage.RunReport == nil || outUnknownCostUsage.RunReport.CostEnforcementStatus != "post_call_partial_unknown_usage" {
		t.Fatalf("expected post_call_partial_unknown_usage, got %+v", outUnknownCostUsage.RunReport)
	}

	// 4. Without pricing, post-call cost cap cannot be enforced and MUST be explicitly flagged.
	planUnknown := (BudgetPlanner{}).Resolve(BudgetRequest{
		Mode:       "standard",
		Complexity: "medium",
		MaxCostUSD: &maxCost,
	}, ResolveModelCapabilities("gpt-6.2-sol", "openai.responses", nil))
	if planUnknown.CostEnforcementStatus != "unenforced_unknown_pricing" {
		t.Fatalf("expected unenforced_unknown_pricing, got %q", planUnknown.CostEnforcementStatus)
	}
	if len(planUnknown.ConstraintNotes) == 0 {
		t.Fatalf("expected explicit constraint note when MaxCostUSD cannot be enforced locally")
	}
}

func TestQ1_MaxWallTimeCancelsInFlightCallViaContext(t *testing.T) {
	orch := NewOrchestrator(nil)
	start := time.Now()
	out, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Brand motion",
		DurationSec: 8,
		Mode:        "fast",
		ModelID:     "gpt-6.2-sol",
		Budget: &BudgetRequest{
			MaxWallTimeSeconds: 1,
		},
	}, func(callCtx context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		select {
		case <-callCtx.Done():
			return nil, callCtx.Err()
		case <-time.After(5 * time.Second):
			return &protocol.ChatResult{Text: "<!doctype html><html></html>"}, nil
		}
	})
	elapsed := time.Since(start)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded from MaxWallTimeSeconds, got %v", err)
	}
	if elapsed >= 3*time.Second {
		t.Fatalf("expected in-flight call to cancel near 1s wall-time cap, took %v", elapsed)
	}
	if out == nil || out.RunReport == nil || len(out.RunReport.StageReports) != 1 || out.RunReport.StageReports[0].Status != "failed" {
		t.Fatalf("expected failed RunReport preserved on wall-time cancellation, got %+v", out)
	}
}

func TestQ1_MaxTotalTokensBestEffortAndUnknownUsageAccounting(t *testing.T) {
	orch := NewOrchestrator(nil)
	// Case A: Planning consumes 3500 total tokens against cap 4000 (remaining 500 < minViableStageTokens 1024) -> implementing blocked.
	calls := 0
	out, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Brand motion",
		DurationSec: 8,
		Mode:        "standard",
		ModelID:     "gpt-6.2-sol",
		Budget: &BudgetRequest{
			MaxTotalTokens: 4000,
		},
	}, func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		calls++
		return &protocol.ChatResult{
			Text:  `{"title":"Tight","intent":{"type":"brand-intro","objective":"Test"},"canvas":{"duration":8},"artDirection":{"concept":"Clean","palette":["#111","#fff"]},"scenes":[{"id":"s01","start":0,"end":8,"visual":"Logo","engine":"gsap-svg"}]}`,
			Usage: &protocol.Usage{PromptTokens: 2000, CompletionTokens: 1500, TotalTokens: 3500},
		}, nil
	})
	if !errors.Is(err, ErrBudgetExceeded) || calls != 1 {
		t.Fatalf("expected implementing blocked by MaxTotalTokens after planning used 3500/4000, calls=%d err=%v", calls, err)
	}
	if out == nil || out.RunReport == nil || out.RunReport.TokenCapEnforcementStatus != "best_effort_enforced" {
		t.Fatalf("expected best_effort_enforced in RunReport, got %+v", out)
	}

	// Case B: Upstream omits usage -> must flag best_effort_partial_unknown_usage rather than forging 0 tokens.
	outUnknown, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Brand motion",
		DurationSec: 8,
		Mode:        "fast",
		ModelID:     "gpt-6.2-sol",
		Budget: &BudgetRequest{
			MaxTotalTokens: 8000,
		},
	}, func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		return &protocol.ChatResult{
			Text:         "<!doctype html><html><head><title>OK</title></head><body><div>OK</div><script>const tl = gsap.timeline({paused:true}); window.CanvloomMotion.registerTimeline(tl, 8);</script></body></html>",
			FinishReason: "stop",
			Usage:        nil,
		}, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if outUnknown.RunReport == nil || outUnknown.RunReport.TokenCapEnforcementStatus != "best_effort_partial_unknown_usage" || outUnknown.RunReport.TotalTokens != nil {
		t.Fatalf("expected best_effort_partial_unknown_usage with nil TotalTokens, got %+v", outUnknown.RunReport)
	}
}

func TestQ1_FailurePathsPreserveRunReportAndTechnicalHardGate(t *testing.T) {
	orch := NewOrchestrator(nil)

	// 1. Planning upstream error still returns RunReport with planning_failed.
	outPlanErr, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Brand motion",
		DurationSec: 8,
		Mode:        "standard",
		ModelID:     "gpt-6.2-sol",
		Budget:      &BudgetRequest{MaxCalls: 1},
	}, func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		return nil, errors.New("simulated upstream 503")
	})
	if err == nil || outPlanErr == nil || outPlanErr.RunReport == nil || outPlanErr.RunReport.PlanningStatus != "planning_failed" || outPlanErr.Status != RunStatusFailed || outPlanErr.RunReport.Status != RunStatusFailed {
		t.Fatalf("expected RunReport preserved with status=failed on planning failure, got out=%+v err=%v", outPlanErr, err)
	}

	// 2. Non-truncated HTML that fails blocking technical checks (missing registerTimeline)
	// MUST return an error and status=failed (never counted as normal success).
	outTechFail, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Brand motion",
		DurationSec: 8,
		Mode:        "fast",
		ModelID:     "gpt-6.2-sol",
	}, func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		return &protocol.ChatResult{
			Text:         "<!doctype html><html><body><div>No GSAP timeline here</div></body></html>",
			FinishReason: "stop",
			Usage:        &protocol.Usage{PromptTokens: 100, CompletionTokens: 50, TotalTokens: 150},
		}, nil
	})
	if err == nil {
		t.Fatalf("expected error when non-truncated HTML fails technical hard-gate")
	}
	if outTechFail == nil || outTechFail.RunReport == nil || outTechFail.Status != RunStatusFailed || outTechFail.RunReport.Status != RunStatusFailed || outTechFail.RunReport.TechnicalPassed || len(outTechFail.RunReport.DegradedReasons) == 0 {
		t.Fatalf("expected status=failed, TechnicalPassed=false and DegradedReasons recorded, got out=%+v", outTechFail)
	}

	// 3. Truncated/incomplete HTML that still contains registerTimeline (passing technical regex checks)
	// MUST STILL return an error and status=failed (never counted as normal success).
	outTruncButTechPass, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Brand motion",
		DurationSec: 8,
		Mode:        "fast",
		ModelID:     "gpt-6.2-sol",
	}, func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		return &protocol.ChatResult{
			Text:         "<!doctype html><html><head><title>Cut</title></head><body><div>OK</div><script>const tl = gsap.timeline({paused:true}); window.CanvloomMotion.registerTimeline(tl, 8);</script></body></html>",
			FinishReason: "length",
			Usage:        &protocol.Usage{PromptTokens: 100, CompletionTokens: 8192, TotalTokens: 8292},
		}, nil
	})
	if err == nil {
		t.Fatalf("expected error when finish_reason=length indicates incomplete/truncated output")
	}
	if outTruncButTechPass == nil || outTruncButTechPass.RunReport == nil || outTruncButTechPass.Status != RunStatusFailed || outTruncButTechPass.RunReport.Status != RunStatusFailed || !outTruncButTechPass.RunReport.Truncated {
		t.Fatalf("expected status=failed and Truncated=true on incomplete output, got out=%+v", outTruncButTechPass)
	}
}
