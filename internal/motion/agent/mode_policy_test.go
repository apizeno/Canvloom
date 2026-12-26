package agent

import "testing"

func TestResolveModePolicy_MeasurableTierDifferences(t *testing.T) {
	caps := ResolveModelCapabilities("gemini-4-neon", "gemini.generate", nil)
	planner := BudgetPlanner{}

	fastPlan := planner.Resolve(BudgetRequest{Mode: "fast", Complexity: "medium", DurationSeconds: 8}, caps)
	stdPlan := planner.Resolve(BudgetRequest{Mode: "standard", Complexity: "medium", DurationSeconds: 8}, caps)
	proPlan := planner.Resolve(BudgetRequest{Mode: "pro", Complexity: "medium", DurationSeconds: 8}, caps)

	fastPolicy := ResolveModePolicy(ModePolicyInput{
		Mode:         "fast",
		EntryMode:    EntryModeFree,
		Complexity:   "medium",
		BudgetPlan:   fastPlan,
		Capabilities: caps,
	})
	stdPolicy := ResolveModePolicy(ModePolicyInput{
		Mode:         "standard",
		EntryMode:    EntryModeFree,
		Complexity:   "medium",
		BudgetPlan:   stdPlan,
		Capabilities: caps,
	})
	proPolicy := ResolveModePolicy(ModePolicyInput{
		Mode:         "pro",
		EntryMode:    EntryModePro,
		Complexity:   "medium",
		BudgetPlan:   proPlan,
		Capabilities: caps,
	})

	// Measurable planning, budget, call cap, critique sampling, and repair differences.
	if fastPolicy.PlanningEnabled {
		t.Fatalf("expected fast mode to skip planning")
	}
	if !stdPolicy.PlanningEnabled || !proPolicy.PlanningEnabled {
		t.Fatalf("expected standard and pro modes to enable planning")
	}
	if !(fastPolicy.ImplementingMaxOutputTokens < stdPolicy.ImplementingMaxOutputTokens &&
		stdPolicy.ImplementingMaxOutputTokens < proPolicy.ImplementingMaxOutputTokens) {
		t.Fatalf("expected strictly increasing implementing budgets fast(%d) < standard(%d) < pro(%d)",
			fastPolicy.ImplementingMaxOutputTokens, stdPolicy.ImplementingMaxOutputTokens, proPolicy.ImplementingMaxOutputTokens)
	}
	if !(fastPolicy.MaxCalls < stdPolicy.MaxCalls && stdPolicy.MaxCalls < proPolicy.MaxCalls) {
		t.Fatalf("expected strictly increasing maxCalls fast(%d) < standard(%d) < pro(%d)",
			fastPolicy.MaxCalls, stdPolicy.MaxCalls, proPolicy.MaxCalls)
	}
	if !(fastPolicy.MaxArtisticRepairRounds < stdPolicy.MaxArtisticRepairRounds &&
		stdPolicy.MaxArtisticRepairRounds < proPolicy.MaxArtisticRepairRounds) {
		t.Fatalf("expected strictly increasing artistic repair rounds fast(%d) < standard(%d) < pro(%d)",
			fastPolicy.MaxArtisticRepairRounds, stdPolicy.MaxArtisticRepairRounds, proPolicy.MaxArtisticRepairRounds)
	}
	if fastPolicy.CritiqueMaxFrames != 0 || stdPolicy.CritiqueMaxFrames != 8 || proPolicy.CritiqueMaxFrames != 12 {
		t.Fatalf("unexpected critique sampling depth frames: fast=%d std=%d pro=%d",
			fastPolicy.CritiqueMaxFrames, stdPolicy.CritiqueMaxFrames, proPolicy.CritiqueMaxFrames)
	}
	// Static Compatibility default baseline preserved on Standard and Pro when Q3-Q7 are not opted in.
	if stdPolicy.DefaultStrategy != "static_compatibility" || stdPolicy.StyleframePolicy != "opt_in_only" || stdPolicy.ThreeHybridPolicy != "opt_in_only" {
		t.Fatalf("expected standard mode to preserve static_compatibility baseline, got %+v", stdPolicy)
	}
	if len(stdPolicy.DeduplicationGuards) < 4 {
		t.Fatalf("expected deduplication guards to be recorded, got %v", stdPolicy.DeduplicationGuards)
	}
}

func TestResolveModePolicy_CrossModelDegradation(t *testing.T) {
	// Pure-text model with small output ceiling (8192) and no vision / no image generation service.
	textOnlyCaps := ResolveModelCapabilities("deepseek-chat", "openai.chat", nil)
	if textOnlyCaps.SupportsVision {
		t.Fatalf("expected deepseek-chat to default to non-vision")
	}

	planner := BudgetPlanner{}
	proPlan := planner.Resolve(BudgetRequest{Mode: "pro", Complexity: "high", DurationSeconds: 10}, textOnlyCaps)
	q7 := ResolveQ7Flags(Q7RequestedFlags{
		EnableNativeStyleframe: true,
		EnableMultimodalAssets: true,
	}, false)

	policy := ResolveModePolicy(ModePolicyInput{
		Mode:         "pro",
		EntryMode:    EntryModeTemplate,
		Complexity:   "high",
		BudgetPlan:   proPlan,
		Capabilities: textOnlyCaps,
		Q7Flags:      &q7,
	})

	if policy.EntryMode != EntryModeTemplate {
		t.Fatalf("expected template entryMode, got %q", policy.EntryMode)
	}
	if !policy.AutoCritiqueDefault || policy.AutoCritiqueEffective {
		t.Fatalf("expected autoCritiqueDefault=true and autoCritiqueEffective=false for pure-text model, got %+v", policy)
	}
	if !policy.Degraded {
		t.Fatalf("expected Degraded=true for pure-text model with constrained output & unavailable image service")
	}

	seen := map[string]bool{}
	for _, d := range policy.CapabilityDegradations {
		seen[d.Capability+":"+d.Status] = true
	}
	for _, want := range []string{
		"vision:degraded",
		"image_generation:degraded",
		"output_token_ceiling:degraded",
		"billing_observability:unavailable",
	} {
		if !seen[want] {
			t.Fatalf("missing expected capability degradation %q in %+v", want, policy.CapabilityDegradations)
		}
	}
}

func TestResolveModePolicy_FastModeCapsHeavyFlags(t *testing.T) {
	caps := ResolveModelCapabilities("gemini-4-neon", "gemini.generate", nil)
	planner := BudgetPlanner{}
	fastPlan := planner.Resolve(BudgetRequest{Mode: "fast", Complexity: "medium"}, caps)
	q7 := ResolveQ7Flags(Q7RequestedFlags{EnableThreeHybrid: true}, true)

	policy := ResolveModePolicy(ModePolicyInput{
		Mode:         "fast",
		Complexity:   "medium",
		BudgetPlan:   fastPlan,
		Capabilities: caps,
		Q7Flags:      &q7,
	})

	if policy.ThreeHybridPolicy != "disabled" || !policy.Degraded {
		t.Fatalf("expected fast mode to cap threeHybrid and mark degraded, got %+v", policy)
	}
}
