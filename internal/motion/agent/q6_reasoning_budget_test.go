package agent

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestQ6ThinkingTokenCostAccountingNoDoubleCountAndRound2Trace(t *testing.T) {
	inPrice := 2.0   // $2 / 1M input
	outPrice := 12.0 // $12 / 1M output

	// 1. Gemini zero-visible-output B02-01 Planning Attempt 1 (3040 input, 0 visible, 4096 thinking -> 4096 billable output).
	geminiZeroVis := &protocol.Usage{
		PromptTokens:            3040,
		CompletionTokens:        0,
		ReasoningTokens:         4096,
		ReasoningTokensObserved: true,
		BillableOutputTokens:    4096,
		TotalTokens:             7136,
	}
	gCost := EstimateCostForPricing(geminiZeroVis, &inPrice, &outPrice)
	if gCost == nil {
		t.Fatalf("expected non-nil cost for Gemini thinking-only call")
	}
	wantGCost := (3040.0/1e6)*2.0 + (4096.0/1e6)*12.0
	if math.Abs(*gCost-wantGCost) > 1e-9 {
		t.Fatalf("expected Gemini cost %.9f (billing 4096 thinking tokens), got %.9f", wantGCost, *gCost)
	}

	// 2. OpenAI Responses/Chat usage where CompletionTokens ALREADY includes ReasoningTokens -> ZERO double-counting!
	openaiUsage := &protocol.Usage{
		PromptTokens:     3040,
		CompletionTokens: 4096, // already includes 1200 reasoning tokens
		ReasoningTokens:  1200,
		TotalTokens:      7136,
	}
	oCost := EstimateCostForPricing(openaiUsage, &inPrice, &outPrice)
	if oCost == nil {
		t.Fatalf("expected non-nil cost for OpenAI call")
	}
	wantOCost := (3040.0/1e6)*2.0 + (4096.0/1e6)*12.0 // NOT 4096+1200!
	if math.Abs(*oCost-wantOCost) > 1e-9 {
		t.Fatalf("expected OpenAI cost %.9f without double-counting reasoning tokens, got %.9f", wantOCost, *oCost)
	}

	// 3. Missing pricing -> nil (unknown stays unknown, never forged as 0).
	if c := EstimateCostForPricing(geminiZeroVis, nil, &outPrice); c != nil {
		t.Fatalf("expected nil cost when pricing unknown, got %v", *c)
	}

	// 4. Cumulative 6-call sanitized Round-2 failure trace reconciliation.
	plan := (BudgetPlanner{}).Resolve(BudgetRequest{
		Mode:                     "standard",
		MaxCalls:                 6,
		InputPricePerMillionUSD:  &inPrice,
		OutputPricePerMillionUSD: &outPrice,
	}, ResolveModelCapabilities("gemini-4-neon", "gemini.generate", nil))
	tracker := NewBudgetTracker(plan)
	round2Calls := []protocol.Usage{
		// B01-01: planning 1, planning 2, implementing 1
		{PromptTokens: 3043, CompletionTokens: 1141, ReasoningTokens: 5003, ReasoningTokensObserved: true, BillableOutputTokens: 6144, TotalTokens: 9187},
		{PromptTokens: 3267, CompletionTokens: 5022, ReasoningTokens: 1122, ReasoningTokensObserved: true, BillableOutputTokens: 6144, TotalTokens: 9411},
		{PromptTokens: 1646, CompletionTokens: 11316, ReasoningTokens: 9164, ReasoningTokensObserved: true, BillableOutputTokens: 20480, TotalTokens: 22126},
		// B02-01: planning 1, planning 2, implementing 1
		{PromptTokens: 3040, CompletionTokens: 0, ReasoningTokens: 4096, ReasoningTokensObserved: true, BillableOutputTokens: 4096, TotalTokens: 7136},
		{PromptTokens: 3144, CompletionTokens: 2974, ReasoningTokens: 1122, ReasoningTokensObserved: true, BillableOutputTokens: 4096, TotalTokens: 7240},
		{PromptTokens: 1625, CompletionTokens: 6774, ReasoningTokens: 7562, ReasoningTokensObserved: true, BillableOutputTokens: 14336, TotalTokens: 15961},
	}
	for _, u := range round2Calls {
		resv, err := tracker.Reserve("round2-repro", 4096)
		if err != nil {
			t.Fatalf("reserve failed: %v", err)
		}
		uCopy := u
		tracker.Reconcile(resv, &uCopy, nil)
	}
	snap := tracker.Snapshot()
	if snap.UsedInputTokens != 15765 || snap.UsedOutputTokens != 27227 || snap.UsedReasoningTokens != 28069 || snap.UsedBillableOutputTokens != 55296 || snap.UsedTotalTokens != 71061 {
		t.Fatalf("unexpected 6-call Round-2 trace totals: %+v", snap)
	}
	if snap.KnownCostUSD == nil {
		t.Fatalf("expected reconciled cost across 6-call trace")
	}
	wantTotalCost := (15765.0/1e6)*2.0 + (55296.0/1e6)*12.0
	if math.Abs(*snap.KnownCostUSD-wantTotalCost) > 1e-6 {
		t.Fatalf("expected 6-call cost %.6f, got %.6f", wantTotalCost, *snap.KnownCostUSD)
	}
}

func TestQ6BudgetPlannerAwarenessAndDefaultZeroRegression(t *testing.T) {
	bp := BudgetPlanner{}
	g4Caps := ResolveModelCapabilities("gemini-4-neon", "gemini.generate", nil)
	g25Caps := ResolveModelCapabilities("gemini-2.5-pro", "gemini.generate", nil)
	gpt4oCaps := ResolveModelCapabilities("gpt-4o", "openai.chat", nil)

	// 1. Q3-Q6 ALL OFF -> exact historical default budgets, Reasoning MUST be nil!
	offPlan := bp.Resolve(BudgetRequest{Mode: "standard", Complexity: "medium"}, g4Caps)
	if offPlan.Planning.MaxOutputTokens != 4096 || offPlan.Implementing.MaxOutputTokens != 14336 || offPlan.Planning.Reasoning != nil || offPlan.Implementing.Reasoning != nil {
		t.Fatalf("Q6 OFF must preserve exact historical defaults with no reasoning override, got %+v", offPlan)
	}

	// 2. Q6 MotionSpecV2=ON + Gemini 4 (level mode) -> Planning=12288 (MEDIUM), Implementing=24576 (medium) / 32768 (high).
	v2Med := bp.Resolve(BudgetRequest{Mode: "standard", Complexity: "medium", NarrativeDirectorEnabled: true, MotionSpecV2Enabled: true}, g4Caps)
	if v2Med.Planning.MaxOutputTokens != 12288 || v2Med.Implementing.MaxOutputTokens != 24576 {
		t.Fatalf("expected Planning=12288 Implementing=24576 for Q6 V2 medium on Gemini 4, got plan=%d impl=%d", v2Med.Planning.MaxOutputTokens, v2Med.Implementing.MaxOutputTokens)
	}
	if v2Med.Planning.Reasoning == nil || v2Med.Planning.Reasoning.Mode != "level" || v2Med.Planning.Reasoning.Level != "MEDIUM" {
		t.Fatalf("expected level/MEDIUM reasoning for Gemini 4 planning, got %+v", v2Med.Planning.Reasoning)
	}
	v2High := bp.Resolve(BudgetRequest{Mode: "standard", Complexity: "high", NarrativeDirectorEnabled: true, MotionSpecV2Enabled: true}, g4Caps)
	if v2High.Implementing.MaxOutputTokens != 32768 {
		t.Fatalf("expected Implementing=32768 for Q6 V2 high on Gemini 4, got %d", v2High.Implementing.MaxOutputTokens)
	}

	// 3. Q6 MotionSpecV2=ON + Gemini 2.5 (budget mode) -> maps ONLY thinkingBudget, NEVER thinkingLevel.
	v2G25 := bp.Resolve(BudgetRequest{Mode: "standard", Complexity: "medium", MotionSpecV2Enabled: true}, g25Caps)
	if v2G25.Planning.Reasoning == nil || v2G25.Planning.Reasoning.Mode != "budget" || v2G25.Planning.Reasoning.Budget <= 0 || v2G25.Planning.Reasoning.Level != "" {
		t.Fatalf("expected budget-only reasoning for Gemini 2.5, got %+v", v2G25.Planning.Reasoning)
	}

	// 4. Q6 MotionSpecV2=ON + non-reasoning gpt-4o -> Reasoning=nil and clamped to modelCap=16384!
	v2GPT := bp.Resolve(BudgetRequest{Mode: "standard", Complexity: "medium", MotionSpecV2Enabled: true}, gpt4oCaps)
	if v2GPT.Planning.Reasoning != nil || v2GPT.Implementing.Reasoning != nil {
		t.Fatalf("must NOT send reasoning config to non-reasoning gpt-4o, got %+v", v2GPT.Planning.Reasoning)
	}
	if v2GPT.Implementing.MaxOutputTokens > 16384 {
		t.Fatalf("must clamp Implementing to modelCap=16384, got %d", v2GPT.Implementing.MaxOutputTokens)
	}

	// 5. Explicit job caps (MaxTotalTokens, MaxCalls, MaxCostUSD) CANNOT be bypassed!
	capped := bp.Resolve(BudgetRequest{
		Mode: "standard", Complexity: "high", MotionSpecV2Enabled: true,
		MaxTotalTokens: 16000, MaxCalls: 2,
	}, g4Caps)
	if capped.MaxCalls != 2 || capped.Planning.MaxOutputTokens+capped.Implementing.MaxOutputTokens > 16000 {
		t.Fatalf("job caps must never be bypassed: maxCalls=%d sum=%d", capped.MaxCalls, capped.Planning.MaxOutputTokens+capped.Implementing.MaxOutputTokens)
	}
}

func TestQ6TruncationStopGuardAndStrictV2EvalStop(t *testing.T) {
	orch := NewOrchestrator(nil)

	// 1. Repro B02-01 zero-visible-output MAX_TOKENS with NO headroom to raise budget or tighten reasoning:
	// MUST stop after 1 planning call (prohibiting identical doomed retry!) AND in StrictMotionSpecV2 stop before Implementing!
	calls := 0
	out, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:             "用极简纸墨风格做一段高质感知识科普开场",
		Mode:               "standard",
		DurationSec:        8,
		AspectRatio:        "16:9",
		Language:           "zh",
		ModelID:            "custom-small-model",
		Capabilities:       &ModelCapabilities{MaxOutputTokens: 6144, SupportsReasoning: false, Source: "explicit"},
		Q6Flags:            Q6RequestedFlags{EnableNarrativeDirector: true, EnableMotionSpecV2: true},
		StrictMotionSpecV2: true,
		DisableQualityLoop: true,
	}, func(ctx context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error) {
		calls++
		return &protocol.ChatResult{
			Text:         "",
			FinishReason: "MAX_TOKENS",
			Usage: &protocol.Usage{
				PromptTokens:            3040,
				CompletionTokens:        0,
				ReasoningTokens:         6144,
				ReasoningTokensObserved: true,
				BillableOutputTokens:    6144,
				TotalTokens:             9184,
			},
		}, nil
	})
	if err == nil {
		t.Fatalf("expected error in StrictMotionSpecV2 when V2 planning truncates")
	}
	if calls != 1 {
		t.Fatalf("expected 1 call total (no identical MAX_TOKENS retry, no wasted Implementing call), got %d", calls)
	}
	if out.PlanningStatus != "planning_v2_failed" {
		t.Fatalf("expected planning_v2_failed, got %q", out.PlanningStatus)
	}
	if len(out.RunReport.StageReports) != 1 || out.RunReport.StageReports[0].Status != "truncated_zero_visible_output" {
		t.Fatalf("expected truncated_zero_visible_output stage status, got %+v", out.RunReport.StageReports)
	}

	// 2. Normal user (!StrictMotionSpecV2) still degrades gracefully when planning fails,
	// but MUST mark ActiveInRun.MotionSpecV2=false so degraded fallback is never counted as V2 pass!
	calls2 := 0
	validHTML := `<!doctype html><html><body><div id="s">OK</div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`
	out2, err2 := orch.Generate(context.Background(), GenerateInput{
		Prompt:             "用极简纸墨风格做一段高质感知识科普开场",
		Mode:               "standard",
		DurationSec:        8,
		AspectRatio:        "16:9",
		Language:           "zh",
		ModelID:            "custom-small-model",
		Capabilities:       &ModelCapabilities{MaxOutputTokens: 6144, SupportsReasoning: false, Source: "explicit"},
		Q6Flags:            Q6RequestedFlags{EnableNarrativeDirector: true, EnableMotionSpecV2: true},
		StrictMotionSpecV2: false,
		DisableQualityLoop: true,
	}, func(ctx context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error) {
		calls2++
		if calls2 == 1 {
			return &protocol.ChatResult{Text: `{"schemaVersion":"2.0"`, FinishReason: "MAX_TOKENS"}, nil
		}
		return &protocol.ChatResult{Text: validHTML, FinishReason: "STOP"}, nil
	})
	if err2 != nil {
		t.Fatalf("expected graceful fallback for normal user (!StrictMotionSpecV2), got err: %v", err2)
	}
	if calls2 != 2 || out2.PlanningStatus != "planning_degraded" {
		t.Fatalf("expected 1 stopped planning call + 1 implementing call (total 2) with planning_degraded, got calls=%d status=%q", calls2, out2.PlanningStatus)
	}
	if out2.Q6Flags == nil || out2.Q6Flags.ActiveInRun["motionSpecV2"] || out2.Q6Flags.MotionSpecV2 {
		t.Fatalf("degraded fallback MUST NOT mark ActiveInRun[motionSpecV2]=true, got %+v", out2.Q6Flags)
	}

	// 3. Full V2 Planning + Implementing on Gemini 4 passes Reasoning={level, MEDIUM} and succeeds cleanly!
	var seenReasoning []*protocol.ReasoningConfig
	var seenMaxTokens []int
	v2Spec := `{"schemaVersion":"2.0","title":"纸墨科普","intent":{"type":"knowledge-explainer","objective":"解释原理"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨","palette":["#F6F2EA","#182A34"],"typography":"衬线","composition":"居中","motionLanguage":"克制"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"hook","visual":"大字标题","engine":"gsap-html","objects":[{"id":"obj-s01-title","label":"主标题","role":"headline","renderKind":"html","lifecycle":[0.2,7.8],"copyText":"见微知著","editableProps":["text","position","color"]}]}]}`
	v2HTML := `<!doctype html><html><body><div data-cv-scene="s01"><h1 data-cv-obj="obj-s01-title" data-cv-text="obj-s01-title">见微知著</h1></div><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-s01-title"]',{y:0,duration:1},0.2);window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`
	out3, err3 := orch.Generate(context.Background(), GenerateInput{
		Prompt:             "用极简纸墨风格做一段高质感知识科普开场",
		Mode:               "standard",
		DurationSec:        8,
		AspectRatio:        "16:9",
		Language:           "zh",
		ModelID:            "gemini-4-neon",
		ProtocolType:       "gemini.generate",
		Q6Flags:            Q6RequestedFlags{EnableNarrativeDirector: true, EnableMotionSpecV2: true, EnableLocalPatchEdit: true},
		StrictMotionSpecV2: true,
		DisableQualityLoop: true,
	}, func(ctx context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error) {
		seenReasoning = append(seenReasoning, req.Reasoning)
		if req.MaxTokens != nil {
			seenMaxTokens = append(seenMaxTokens, *req.MaxTokens)
		}
		if strings.Contains(req.Messages[0].Content, "Stage 1: Planning") {
			return &protocol.ChatResult{Text: v2Spec, FinishReason: "STOP", Usage: &protocol.Usage{PromptTokens: 3000, CompletionTokens: 1200, ReasoningTokens: 1500, ReasoningTokensObserved: true, BillableOutputTokens: 2700, TotalTokens: 5700}}, nil
		}
		return &protocol.ChatResult{Text: v2HTML, FinishReason: "STOP", Usage: &protocol.Usage{PromptTokens: 3200, CompletionTokens: 4500, ReasoningTokens: 2000, ReasoningTokensObserved: true, BillableOutputTokens: 6500, TotalTokens: 9700}}, nil
	})
	if err3 != nil {
		t.Fatalf("expected clean V2 generation on Gemini 4, got err: %v", err3)
	}
	if len(seenMaxTokens) != 2 || seenMaxTokens[0] != 12288 || seenMaxTokens[1] != 24576 {
		t.Fatalf("expected [12288, 24576] output budgets on Gemini 4 Q6 V2, got %v", seenMaxTokens)
	}
	if len(seenReasoning) != 2 || seenReasoning[0] == nil || seenReasoning[0].Mode != "level" || seenReasoning[0].Level != "MEDIUM" {
		t.Fatalf("expected level/MEDIUM reasoning forwarded on outbound requests, got %+v", seenReasoning)
	}
	if out3.ObjectBindingReport == nil || out3.ObjectBindingReport.EditableObjectCount != 1 {
		t.Fatalf("expected 1 verified editable object in V2 HTML, got %+v", out3.ObjectBindingReport)
	}
	if out3.RunReport.TotalReasoningTokens == nil || *out3.RunReport.TotalReasoningTokens != 3500 || out3.RunReport.TotalBillableOutputTokens == nil || *out3.RunReport.TotalBillableOutputTokens != 9200 {
		t.Fatalf("expected TotalReasoningTokens=3500 TotalBillableOutputTokens=9200, got %+v", out3.RunReport)
	}
}

func TestQ6StrictNativeV2ValidationOrderAndUnaccountedThinkingCost(t *testing.T) {
	orch := NewOrchestrator(nil)

	v1Spec := `{"schemaVersion":"1.0","title":"旧版规划","intent":{"type":"knowledge-explainer","objective":"科普"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨","palette":["#F6F2EA","#182A34"],"typography":"衬线","composition":"居中","motionLanguage":"克制"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"hook","visual":"大字标题","engine":"gsap-html"}]}`
	emptyObjV2 := `{"schemaVersion":"2.0","title":"伪V2","intent":{"type":"knowledge-explainer","objective":"科普"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨","palette":["#F6F2EA","#182A34"],"typography":"衬线","composition":"居中","motionLanguage":"克制"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"hook","visual":"大字标题","engine":"gsap-html","objects":[]}]}`
	incompleteObjV2 := `{"schemaVersion":"2.0","title":"不完整对象","intent":{"type":"knowledge-explainer","objective":"科普"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨","palette":["#F6F2EA","#182A34"],"typography":"衬线","composition":"居中","motionLanguage":"克制"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"hook","visual":"大字标题","engine":"gsap-html","objects":[{"id":"obj-1","label":"缺role与renderKind","lifecycle":[0,8]}]}]}`

	for _, tc := range []struct {
		name string
		json string
	}{
		{"valid_v1_rejected_in_strict_v2", v1Spec},
		{"empty_objects_v2_rejected_in_strict_v2", emptyObjV2},
		{"incomplete_object_contract_rejected_in_strict_v2", incompleteObjV2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			implCalled := false
			out, err := orch.Generate(context.Background(), GenerateInput{
				Prompt:             "极简纸墨科普",
				Mode:               "standard",
				DurationSec:        8,
				AspectRatio:        "16:9",
				Language:           "zh",
				ModelID:            "gemini-4-neon",
				ProtocolType:       "gemini.generate",
				Q6Flags:            Q6RequestedFlags{EnableNarrativeDirector: true, EnableMotionSpecV2: true},
				StrictMotionSpecV2: true,
				DisableQualityLoop: true,
				Budget:             &BudgetRequest{MaxCalls: 2},
			}, func(ctx context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error) {
				if !strings.Contains(req.Messages[0].Content, "Stage 1: Planning") {
					implCalled = true
				}
				return &protocol.ChatResult{Text: tc.json, FinishReason: "STOP"}, nil
			})
			if err == nil {
				t.Fatalf("expected strict V2 error for %s", tc.name)
			}
			if implCalled {
				t.Fatalf("strict V2 MUST stop before Stage 2 Implementing for %s", tc.name)
			}
			if out.PlanningStatus != "planning_v2_failed" {
				t.Fatalf("expected planning_v2_failed for %s, got %q", tc.name, out.PlanningStatus)
			}
		})
	}

	// Normal user (!StrictMotionSpecV2) receiving v1 spec MUST degrade gracefully WITHOUT mutating schemaVersion to 2.0!
	validHTML := `<!doctype html><html><body><div>OK</div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`
	outDeg, errDeg := orch.Generate(context.Background(), GenerateInput{
		Prompt:             "极简纸墨科普",
		Mode:               "standard",
		DurationSec:        8,
		AspectRatio:        "16:9",
		Language:           "zh",
		ModelID:            "gemini-4-neon",
		ProtocolType:       "gemini.generate",
		Q6Flags:            Q6RequestedFlags{EnableNarrativeDirector: true, EnableMotionSpecV2: true},
		StrictMotionSpecV2: false,
		DisableQualityLoop: true,
	}, func(ctx context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error) {
		if strings.Contains(req.Messages[0].Content, "Stage 1: Planning") {
			return &protocol.ChatResult{Text: v1Spec, FinishReason: "STOP"}, nil
		}
		return &protocol.ChatResult{Text: validHTML, FinishReason: "STOP"}, nil
	})
	if errDeg != nil {
		t.Fatalf("expected normal user graceful fallback, got err: %v", errDeg)
	}
	if outDeg.Spec == nil || outDeg.Spec.SchemaVersion == "2.0" {
		t.Fatalf("server MUST NOT mutate v1 schemaVersion to 2.0 to fake native V2 success, got %+v", outDeg.Spec)
	}
	if outDeg.Q6Flags == nil || outDeg.Q6Flags.ActiveInRun["motionSpecV2"] {
		t.Fatalf("degraded v1 fallback must mark ActiveInRun[motionSpecV2]=false, got %+v", outDeg.Q6Flags)
	}

	// P1: Unaccounted thinking tokens (missing thoughtsTokenCount with totalTokenCount gap) -> cost MUST be nil & unknownUsageCalls incremented!
	inP, outP := 2.0, 12.0
	gapUsage := &protocol.Usage{
		PromptTokens:            2000,
		CompletionTokens:        1000,
		ReasoningTokensObserved: false,
		BillableOutputTokens:    1000,
		TotalTokens:             7000,
		UnaccountedTokens:       4000,
	}
	if c := EstimateCostForPricing(gapUsage, &inP, &outP); c != nil {
		t.Fatalf("expected nil cost when unaccounted thinking tokens exist, got %v", *c)
	}
	plan := (BudgetPlanner{}).Resolve(BudgetRequest{
		Mode:                     "standard",
		InputPricePerMillionUSD:  &inP,
		OutputPricePerMillionUSD: &outP,
	}, ResolveModelCapabilities("gemini-4-neon", "gemini.generate", nil))
	tr := NewBudgetTracker(plan)
	resv, _ := tr.Reserve("planning", 4096)
	tr.Reconcile(resv, gapUsage, nil)
	snap := tr.Snapshot()
	if snap.KnownCostUSD != nil || snap.UnknownUsageCalls != 1 {
		t.Fatalf("expected KnownCostUSD=nil and UnknownUsageCalls=1 for unaccounted token gap, got %+v", snap)
	}
}
