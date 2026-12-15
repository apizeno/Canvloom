package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestOrchestrator_StandardTwoStageFlow(t *testing.T) {
	orch := NewOrchestrator(nil)
	calls := 0
	mockInvoke := func(_ context.Context, _ protocol.ChatRequest) (*protocol.ChatResult, error) {
		calls++
		if calls == 1 {
			return &protocol.ChatResult{
				Text:  `{"title":"Kinetic Logo","intent":{"type":"brand-intro","objective":"Reveal logo"},"canvas":{"duration":8},"artDirection":{"concept":"Swiss red & obsidian","palette":["#09090b","#ffffff","#ef4444"],"typography":"Bold geometric","composition":"Centered","motionLanguage":"Crisp snap"},"scenes":[{"id":"s01","start":0,"end":4,"purpose":"hook","visual":"Lines draw","engine":"gsap-svg"},{"id":"s02","start":4,"end":8,"purpose":"resolve","visual":"Logo locks in","engine":"gsap-svg"}]}`,
				Usage: &protocol.Usage{PromptTokens: 100, CompletionTokens: 120, TotalTokens: 220},
			}, nil
		}
		return &protocol.ChatResult{
			Text:         "```html\n<!doctype html><html><head><title>Test</title></head><body><div id=\"a\">Hi</div><script>const tl = gsap.timeline({paused:true}); window.CanvloomMotion.registerTimeline(tl, 8);</script></body></html>\n```",
			FinishReason: "stop",
			Usage:        &protocol.Usage{PromptTokens: 200, CompletionTokens: 300, TotalTokens: 500},
		}, nil
	}

	res, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Brand logo reveal",
		StylePreset: "logo-sweep-intro",
		AspectRatio: "16:9",
		DurationSec: 8,
		Mode:        "standard",
		ModelID:     "test-model",
	}, mockInvoke)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 LLM calls in standard mode, got %d", calls)
	}
	if res.Spec == nil || res.Spec.Title != "Kinetic Logo" || len(res.Spec.Scenes) != 2 {
		t.Fatalf("expected validated MotionSpec, got %+v", res.Spec)
	}
	if len(res.SkillRefs) < 4 {
		t.Fatalf("expected 4 skillRefs across planning & implementing, got %v", res.SkillRefs)
	}
	if res.StyleProfileID != "logo-sweep-intro" {
		t.Fatalf("expected styleProfileId logo-sweep-intro, got %q", res.StyleProfileID)
	}
	if len(res.KnowledgeRefs) == 0 || len(res.CaseRefs) == 0 || len(res.PrimitiveRefs) == 0 {
		t.Fatalf("expected non-empty M4 resource refs, got kb=%v cases=%v prims=%v", res.KnowledgeRefs, res.CaseRefs, res.PrimitiveRefs)
	}
	if !strings.Contains(res.HTML, "/motion/canvloom-primitives.js") || !strings.Contains(res.HTML, "connect-src 'none'") {
		t.Fatalf("expected trusted runtime, primitives & strict CSP in output HTML, got %q", res.HTML)
	}
	if res.TotalTokens != 720 {
		t.Fatalf("expected aggregated 720 tokens, got %d", res.TotalTokens)
	}
}

func TestOrchestrator_AutoRecoversTruncatedHTML(t *testing.T) {
	orch := NewOrchestrator(nil)
	calls := 0
	mockInvoke := func(_ context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error) {
		calls++
		if req.MaxTokens == nil || *req.MaxTokens <= 0 {
			t.Fatalf("expected explicit MaxTokens on call %d", calls)
		}
		switch calls {
		case 1:
			return &protocol.ChatResult{
				Text: `{"title":"Camera","intent":{"type":"product-explainer","objective":"Show layers"},"canvas":{"duration":8},"artDirection":{"concept":"Tech","palette":["#071318","#fff","#10b981"],"typography":"Sans","composition":"Center","motionLanguage":"Crisp"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"demo","visual":"Explode","engine":"gsap-svg"}]}`,
			}, nil
		case 2:
			// Simulate truncated response (finish_reason=length, missing </script> and </html>)
			return &protocol.ChatResult{
				Text:         "<!doctype html><html><body><svg><path d=\"M0 0",
				FinishReason: "length",
			}, nil
		default:
			// Recovery pass succeeds cleanly
			return &protocol.ChatResult{
				Text:         "<!doctype html><html><head><title>Fixed</title></head><body><div id=\"stage\">OK</div><script>const tl = gsap.timeline({paused:true}); window.CanvloomMotion.registerTimeline(tl, 8);</script></body></html>",
				FinishReason: "stop",
			}, nil
		}
	}

	res, err := orch.Generate(context.Background(), GenerateInput{
		Prompt:      "Exploded camera",
		AspectRatio: "16:9",
		DurationSec: 8,
		Mode:        "standard",
		ModelID:     "test-model",
	}, mockInvoke)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected 3 calls (planning + truncated implementing + tech-repair), got %d", calls)
	}
	if res.FinishReason != "stop" || !strings.Contains(res.HTML, "registerTimeline") {
		t.Fatalf("expected recovered HTML with registerTimeline, got finishReason=%q html=%q", res.FinishReason, res.HTML)
	}
}
