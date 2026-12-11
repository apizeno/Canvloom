package critic

import (
	"testing"
)

func TestComputeWeightedScoreMatchesRoadmapExample(t *testing.T) {
	// Exact example from Canvloom_v5.0_Motion_Agent_Roadmap.md Section 10.3:
	// 76*0.20 + 62*0.20 + 70*0.15 + 72*0.15 + 90*0.10 + 82*0.10 + 100*0.10 = 76.1
	d := Dimensions{
		Visual:     76,
		Motion:     62,
		Rhythm:     70,
		Creativity: 72,
		Intent:     90,
		Layout:     82,
		Technical:  100,
	}
	got := ComputeWeightedScore(d)
	if got != 76.1 {
		t.Fatalf("expected weighted score 76.1, got %.1f", got)
	}
}

func TestTechnicalHardGateBlocksPassingEvenWithHighAesthetics(t *testing.T) {
	// Missing gsap timeline and includes blocked external script
	badHTML := `<!doctype html><html><head><script src="https://evil.example/x.js"></script></head><body><div>Hello</div></body></html>`
	tech := RunTechnicalCheck(badHTML, nil)
	if tech.Passed {
		t.Fatalf("expected technical check to fail on external script + missing timeline")
	}

	// VLM tries to claim 95/100 and passed=true — backend MUST override and fail it!
	vlmJSON := `{
		"passed": true,
		"score": 99.9,
		"summary": "Looks great!",
		"dimensions": {"visual": 95, "motion": 95, "rhythm": 95, "creativity": 95, "intent": 95, "layout": 95, "technical": 100},
		"issues": []
	}`
	rep, err := ParseAndValidateCritique(vlmJSON, tech, "en", DefaultPassThreshold)
	if err != nil {
		t.Fatalf("ParseAndValidateCritique failed: %v", err)
	}
	if rep.Passed || rep.TechnicalPass {
		t.Fatalf("expected technical hard-gate to block passing, got passed=%v techPass=%v", rep.Passed, rep.TechnicalPass)
	}
	if rep.Status != "needs_review" {
		t.Fatalf("expected status needs_review when failed without fixedHtml, got %q", rep.Status)
	}
	if rep.Dimensions.Technical > 40 {
		t.Fatalf("expected technical dimension capped <= 40, got %.1f", rep.Dimensions.Technical)
	}
	if len(rep.StructuredIssues) == 0 {
		t.Fatalf("expected blocking technical issues to be surfaced")
	}
}

func TestTechnicalCheckPassesCleanDeterministicHTML(t *testing.T) {
	goodHTML := `<!doctype html><html><head><script src="/motion/gsap.min.js"></script></head><body><div id="stage">Hi</div><script>const tl = gsap.timeline({paused:true}); window.CanvloomMotion.registerTimeline(tl, 8);</script></body></html>`
	tech := RunTechnicalCheck(goodHTML, nil)
	if !tech.Passed || tech.Score != 100 {
		t.Fatalf("expected clean HTML to pass technical check with score 100, got passed=%v score=%.1f checks=%+v", tech.Passed, tech.Score, tech.Checks)
	}
}

func TestParseStructuredCritiqueIgnoresHallucinatedModelScore(t *testing.T) {
	goodHTML := `<!doctype html><html><head></head><body><script>const tl = gsap.timeline({paused:true}); window.CanvloomMotion.registerTimeline(tl, 8);</script></body></html>`
	tech := RunTechnicalCheck(goodHTML, nil)

	// Model claims score 99 but dimensions compute to 76.1
	vlmJSON := `{
		"passed": false,
		"score": 99,
		"summary": "Rhythm needs polish",
		"dimensions": {"visual": 76, "motion": 62, "rhythm": 70, "creativity": 72, "intent": 90, "layout": 82, "technical": 100},
		"issues": [
			{"id":"issue-01","sceneId":"s02","timeRange":[1.5,4],"severity":"major","type":"motion-rhythm","evidence":"Simultaneous linear movement","suggestion":"Stagger layers sequentially","repairScope":"scene"}
		],
		"fixedHtml": ""
	}`
	rep, err := ParseAndValidateCritique(vlmJSON, tech, "en", DefaultPassThreshold)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.Score != 76.1 {
		t.Fatalf("expected backend-computed score 76.1, got %.1f", rep.Score)
	}
	if rep.Passed {
		t.Fatalf("expected passed=false for score 76.1")
	}
	if rep.Status != "needs_review" {
		t.Fatalf("expected status needs_review when fixedHtml is empty, got %q", rep.Status)
	}
	if len(rep.ReviewLimitations) == 0 {
		t.Fatalf("expected honest keyframe limitation note")
	}
}
