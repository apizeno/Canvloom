package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestQ6NarrativeDirectorGenresAndAntiTemplating(t *testing.T) {
	cases := []struct {
		name           string
		prompt         string
		wantCategory   string
		wantMode       string
		wantFreeform   bool
		wantTextless   bool
		wantMultiTheme bool
	}{
		{
			name:         "science explainer",
			prompt:       "制作一段8秒科普动画，讲解芯片带通滤波和信号放大原理",
			wantCategory: "explainer_science",
			wantMode:     "progressive_explanation",
			wantFreeform: false,
		},
		{
			name:         "industrial breakdown",
			prompt:       "3D 爆炸拆解一款精密机械相机镜头组的内部光学结构",
			wantCategory: "industrial_breakdown",
			wantMode:     "structural_reveal",
			wantFreeform: false,
		},
		{
			name:         "brand narrative",
			prompt:       "黑金极简品牌宣传片，展示高端几何色块变形与节奏感",
			wantCategory: "brand_narrative",
			wantMode:     "emotional_montage",
			wantFreeform: true,
		},
		{
			name:         "festive ceremonial",
			prompt:       "新春佳节红金动态贺卡，喜庆灯笼与仪式感祝福",
			wantCategory: "festive_ceremonial",
			wantMode:     "emotional_montage",
			wantFreeform: true,
		},
		{
			name:         "emotional mood",
			prompt:       "一段治愈系诗意情绪动画，表现雨夜窗边的安静氛围感",
			wantCategory: "emotional_mood",
			wantMode:     "emotional_montage",
			wantFreeform: true,
		},
		{
			name:         "abstract visual",
			prompt:       "一段抽象视觉艺术动画，几何律动与流体光影自由演变",
			wantCategory: "abstract_visual",
			wantMode:     "non_linear_visual",
			wantFreeform: true,
		},
		{
			name:           "textless multi-theme freeform",
			prompt:         "不要文字，纯视觉无字幕的多主题非线性光影实验片",
			wantCategory:   "general",
			wantMode:       "pure_visual",
			wantFreeform:   true,
			wantTextless:   true,
			wantMultiTheme: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := GenerateInput{Prompt: tc.prompt, DurationSec: 8, AspectRatio: "16:9", Language: "zh", Mode: "standard"}
			analysis := AnalyzeTask(in)
			prof := BuildNarrativeProfile(in, analysis)

			if prof.ContentCategory != tc.wantCategory {
				t.Errorf("category=%q, want %q", prof.ContentCategory, tc.wantCategory)
			}
			if prof.NarrativeMode != tc.wantMode {
				t.Errorf("mode=%q, want %q", prof.NarrativeMode, tc.wantMode)
			}
			if prof.IsFreeformVisualMode() != tc.wantFreeform {
				t.Errorf("freeform=%v, want %v", prof.IsFreeformVisualMode(), tc.wantFreeform)
			}
			if prof.AllowTextless != tc.wantTextless {
				t.Errorf("allowTextless=%v, want %v", prof.AllowTextless, tc.wantTextless)
			}
			if prof.AllowMultiTheme != tc.wantMultiTheme {
				t.Errorf("allowMultiTheme=%v, want %v", prof.AllowMultiTheme, tc.wantMultiTheme)
			}

			block := BuildNarrativePlanningBlock(prof, true, false, "zh")
			if tc.wantFreeform {
				if !strings.Contains(block, "ANTI-TEMPLATING") {
					t.Errorf("freeform task must include ANTI-TEMPLATING guidance, got: %s", block)
				}
			} else {
				if !strings.Contains(block, "Terminology Clarity") || !strings.Contains(block, "Visual-Semantic Alignment") {
					t.Errorf("explainer/industrial task must include Terminology Clarity and Visual-Semantic Alignment")
				}
			}
			if tc.wantTextless && !strings.Contains(block, "TEXTLESS / PURE VISUAL") {
				t.Errorf("textless task must explicitly honor textless constraint")
			}
		})
	}
}

func TestQ6UserExplicitConstraintsAndNarrativeOverridePreservation(t *testing.T) {
	allowTextless := true
	in := GenerateInput{
		Prompt:      "科普解释光合作用",
		DurationSec: 8,
		AspectRatio: "16:9",
		Language:    "zh",
		NarrativeOverride: &NarrativeOverride{
			Audience:               "小学生",
			AudienceKnowledgeLevel: "novice",
			CoreThesis:             "叶子用阳光把水和空气变成植物的食物。",
			AllowTextless:          &allowTextless,
			FactConstraints:        []string{"不要出现化学方程式"},
		},
	}
	analysis := AnalyzeTask(in)
	prof := BuildNarrativeProfile(in, analysis)

	if prof.Audience != "小学生" || prof.AudienceKnowledgeLevel != "novice" {
		t.Fatalf("expected user override to update profile audience/level, got %+v", prof)
	}
	if prof.CoreThesisOverride != "叶子用阳光把水和空气变成植物的食物。" {
		t.Fatalf("expected coreThesisOverride preserved")
	}

	// Verify inferences mark OverriddenByUser=true while userConstraints are immutable.
	overriddenFound := false
	for _, inf := range prof.DirectorInferences {
		if inf.Field == "audience" && inf.OverriddenByUser && inf.Value == "小学生" {
			overriddenFound = true
		}
	}
	if !overriddenFound {
		t.Fatalf("expected audience inference marked OverriddenByUser=true, got %+v", prof.DirectorInferences)
	}

	// Apply to a parsed spec and verify overrides win.
	sp := &spec.MotionSpec{SchemaVersion: "1.0", Title: "光合作用"}
	ApplyNarrativeProfileToSpec(sp, prof, true, true)
	if sp.SchemaVersion != "2.0" {
		t.Fatalf("expected spec upgraded to 2.0 when enableSpecV2=true")
	}
	if sp.Narrative.CoreThesis != "叶子用阳光把水和空气变成植物的食物。" {
		t.Fatalf("expected user-overridden coreThesis enforced on spec, got %q", sp.Narrative.CoreThesis)
	}
	if sp.Narrative.ExternalFactChecked {
		t.Fatalf("ExternalFactChecked must stay false")
	}
}

func TestQ6OrchestratorPlanningAndImplementingContextAndCallBudget(t *testing.T) {
	orch := NewOrchestrator(nil)

	v2SpecJSON := `{
		"schemaVersion": "2.0",
		"title": "芯片滤波机制",
		"intent": {"type": "knowledge-explainer", "objective": "用直观类比解释滤波再放大", "audience": "普通大众"},
		"narrative": {
			"contentCategory": "explainer_science",
			"narrativeMode": "progressive_explanation",
			"audience": "普通大众",
			"audienceKnowledgeLevel": "general",
			"coreThesis": "先筛除杂波，再放大有效信号。",
			"viewerTakeaway": "明白先去噪再放大的必要性。",
			"terminologyGloss": [{"term": "带通滤波", "plainAnalogy": "只放行目标频率的筛网", "visualEntityId": "obj-filter"}],
			"factBoundaries": [{"kind": "conceptual_illustration", "statement": "波形为概念示意"}],
			"externalFactChecked": false
		},
		"semanticBindings": [
			{"concept": "滤波", "visualEntityId": "obj-filter", "visualForm": "双栅格通道", "motionBehavior": "杂波衰减，主波穿透"}
		],
		"canvas": {"width": 1920, "height": 1080, "fps": 60, "duration": 8},
		"seed": 2026,
		"artDirection": {"concept": "纸墨图解", "palette": ["#F4F2EB", "#182A34", "#0F766E"], "typography": "无衬线", "composition": "居中", "motionLanguage": "清晰"},
		"scenes": [
			{
				"id": "s01", "start": 0, "end": 8, "purpose": "mechanism", "narrativeBeat": "过滤与放大", "visual": "信号通过筛网", "engine": "gsap-svg",
				"objects": [
					{"id": "obj-title", "label": "主标题", "role": "headline", "renderKind": "html", "lifecycle": [0.1, 7.8], "copyText": "先筛噪，再放大", "editableProps": ["text", "position", "timing"]},
					{"id": "obj-filter", "label": "滤波闸门", "role": "hero_subject", "renderKind": "svg", "lifecycle": [0.2, 7.8], "editableProps": ["position", "scale"]},
					{"id": "obj-bg-canvas", "label": "粒子画布", "role": "decoration", "renderKind": "canvas-custom", "lifecycle": [0, 8], "editableProps": ["text", "visibility"]}
				]
			}
		]
	}`

	annotatedHTML := `<!doctype html><html><head><meta charset="utf-8"></head><body>
		<div data-cv-scene="s01">
			<h1 data-cv-obj="obj-title" data-cv-role="headline" data-cv-text="obj-title">先筛噪，再放大</h1>
			<svg viewBox="0 0 1920 1080"><g data-cv-obj="obj-filter" data-cv-role="hero_subject"><rect width="200" height="100"/></g></svg>
			<canvas data-cv-obj="obj-bg-canvas" data-cv-role="decoration" width="1920" height="1080"></canvas>
		</div>
		<script>
			const CV_TIMINGS = { "obj-title": { start: 0.1, end: 7.8 } };
			const tl = gsap.timeline({ paused: true });
			tl.to('[data-cv-obj="obj-title"]', { opacity: 1, duration: 1 }, 0.1);
			window.CanvloomMotion.registerTimeline(tl, 8);
		</script>
	</body></html>`

	runWithFlags := func(flags Q6RequestedFlags, mode string) (*GenerateOutput, []protocol.ChatRequest) {
		var captured []protocol.ChatRequest
		out, err := orch.Generate(context.Background(), GenerateInput{
			Prompt:      "制作一段8秒科普动画，讲解芯片滤波与信号放大原理",
			AspectRatio: "16:9",
			DurationSec: 8,
			Language:    "zh",
			Mode:        mode,
			ModelID:     "gemini-4-neon",
			Q6Flags:     flags,
		}, func(ctx context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error) {
			captured = append(captured, req)
			if len(captured) == 1 && mode != "fast" {
				return &protocol.ChatResult{Text: v2SpecJSON, FinishReason: "stop", Usage: &protocol.Usage{PromptTokens: 1000, CompletionTokens: 600, TotalTokens: 1600}}, nil
			}
			return &protocol.ChatResult{Text: annotatedHTML, FinishReason: "stop", Usage: &protocol.Usage{PromptTokens: 1200, CompletionTokens: 800, TotalTokens: 2000}}, nil
		})
		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		return out, captured
	}

	// Baseline (Q6 OFF) vs Q6 Narrative+SpecV2 ON
	baseOut, baseReqs := runWithFlags(Q6RequestedFlags{}, "standard")
	q6Out, q6Reqs := runWithFlags(Q6RequestedFlags{EnableNarrativeDirector: true, EnableMotionSpecV2: true}, "standard")

	if len(baseReqs) != 2 || len(q6Reqs) != 2 {
		t.Fatalf("expected zero extra calls (2 calls each), got base=%d q6=%d", len(baseReqs), len(q6Reqs))
	}
	// Verify narrative & binding contracts actually entered Planning and Implementing requests.
	if !strings.Contains(q6Reqs[0].Messages[0].Content, "Narrative Director Contract (Q6-A)") {
		t.Fatalf("expected Q6-A Narrative Director contract in Planning system prompt")
	}
	if !strings.Contains(q6Reqs[0].Messages[0].Content, "MotionSpec 2.0 Object Contract") {
		t.Fatalf("expected Q6-B MotionSpec 2.0 contract in Planning system prompt")
	}
	if !strings.Contains(q6Reqs[1].Messages[0].Content, "先筛除杂波，再放大有效信号") {
		t.Fatalf("expected CoreThesis actively injected into Implementing system prompt")
	}
	if !strings.Contains(q6Reqs[1].Messages[0].Content, "data-cv-obj") {
		t.Fatalf("expected data-cv-obj contract actively injected into Implementing system prompt")
	}
	// Verify baseline did NOT receive Q6 prompt injections.
	if strings.Contains(baseReqs[0].Messages[0].Content, "Narrative Director Contract") {
		t.Fatalf("baseline Static Compatibility must not inject Q6 prompts")
	}
	// Verify M3 static binding audit ran and produced accurate metrics.
	if q6Out.ObjectBindingReport == nil {
		t.Fatalf("expected ObjectBindingReport populated when SpecV2 is enabled")
	}
	if q6Out.ObjectBindingReport.DeclaredObjects != 3 || q6Out.ObjectBindingReport.UniqueMatchedObjects != 3 || q6Out.ObjectBindingReport.EditableObjectCount != 2 {
		t.Fatalf("unexpected binding report: %+v", q6Out.ObjectBindingReport)
	}
	if !q6Out.ObjectBindingReport.StaticOnly {
		t.Fatalf("ObjectBindingReport.StaticOnly must always be true")
	}

	// Fast mode with NarrativeDirector ON must stay 1 call total.
	fastOut, fastReqs := runWithFlags(Q6RequestedFlags{EnableNarrativeDirector: true}, "fast")
	if len(fastReqs) != 1 || fastOut.RunReport.TotalCalls != 1 {
		t.Fatalf("expected Fast mode to stay 1 call with NarrativeDirector ON, got %d", len(fastReqs))
	}
	if !strings.Contains(fastReqs[0].Messages[0].Content, "Narrative Guidance (Fast") {
		t.Fatalf("expected lightweight Fast narrative guidance injected")
	}

	// Log actual context delta for engineering report transparency.
	planDelta := q6Out.RunReport.PromptFootprints[0].SystemChars - baseOut.RunReport.PromptFootprints[0].SystemChars
	implDelta := q6Out.RunReport.PromptFootprints[1].SystemChars - baseOut.RunReport.PromptFootprints[1].SystemChars
	t.Logf("Q6 context delta: planning +%d chars (+%d est tok), implementing +%d chars (+%d est tok)",
		planDelta,
		q6Out.RunReport.PromptFootprints[0].EstimatedTotalInputToken-baseOut.RunReport.PromptFootprints[0].EstimatedTotalInputToken,
		implDelta,
		q6Out.RunReport.PromptFootprints[1].EstimatedTotalInputToken-baseOut.RunReport.PromptFootprints[1].EstimatedTotalInputToken,
	)
	_ = fmt.Sprint(json.Valid([]byte(v2SpecJSON)))
}
