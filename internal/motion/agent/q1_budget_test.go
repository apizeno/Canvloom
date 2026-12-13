package agent

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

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
	if out == nil || out.RunReport == nil || !out.RunReport.Truncated || out.RunReport.TechnicalPassed {
		t.Fatalf("expected RunReport to explicitly record truncated & failed technical state, got %+v", out)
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
