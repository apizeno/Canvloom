package templates

import (
	"strings"
	"testing"
)

func TestT7NewYearModularTemplateSpecShotsGraphAndPatchUndo(t *testing.T) {
	ts := NewYearCodeRainFireworksSpec()
	if ts.Version != "3.1.0-reference-rebuild" {
		t.Fatalf("expected version 3.1.0-reference-rebuild, got %q", ts.Version)
	}
	if err := ValidateTemplateSpec(ts); err != nil {
		t.Fatalf("ValidateTemplateSpec failed: %v", err)
	}
	if len(ts.Shots) != 8 {
		t.Fatalf("expected 8 modular shots S01_code_rain_intro..S08_greeting_lockup, got %d", len(ts.Shots))
	}
	if len(ts.ObjectGraph) < 8 {
		t.Fatalf("expected >=8 causal ObjectGraph nodes, got %d", len(ts.ObjectGraph))
	}
	if len(ts.TransitionGraph) != 7 {
		t.Fatalf("expected 7 causal TransitionGraph edges, got %d", len(ts.TransitionGraph))
	}
	if len(ts.AudioPlan.SFXCues) != 14 {
		t.Fatalf("expected 14 timed audio SFX cues, got %d", len(ts.AudioPlan.SFXCues))
	}

	// Negative test: invalid ShotSpec rejected fail-closed
	bad := ts
	bad.Shots = append([]ShotSpec(nil), ts.Shots...)
	bad.Shots[0].SeekSafe = false
	if err := ValidateTemplateSpec(bad); err == nil {
		t.Fatalf("expected ValidateTemplateSpec to reject seekSafe=false shot")
	}

	// Local Patch + Undo across 15+ editable fields
	base := RenderParams{
		AspectRatio: "16:9",
		Seed:        20270101,
		Palette:     "midnight_cyber",
		TextSlots: map[string]string{
			"title":     "2026 年度数字记忆",
			"year":      "2027",
			"greeting":  "新年快乐",
			"greetings": "新年快乐|岁岁安康|事事顺意",
			"dateText":  "2027.01.01",
			"rainColor": "#d83d91",
			"textColor": "#f8d8a5",
		},
		Keywords: []string{"米兰冬奥会", "春晚机器人", "AI 智能体", "美加墨世界杯", "名古屋亚运会", "你我在线", "记忆打包"},
	}
	resBefore := RenderNewYearCodeRainFireworks(base)
	if !resBefore.FallbackUsed {
		t.Fatalf("expected FallbackUsed=true when logoUrl omitted")
	}
	// Fixed seed determinism check
	resRepeat := RenderNewYearCodeRainFireworks(base)
	if resRepeat.HTMLSHA256 != resBefore.HTMLSHA256 {
		t.Fatalf("expected deterministic HTML SHA-256 on repeat render")
	}

	strPtr := func(s string) *string { return &s }
	boolPtr := func(b bool) *bool { return &b }
	patch := TemplatePatch{
		PatchID:             "patch-v31-full",
		Year:                strPtr("2028"),
		Keywords:            []string{"新程", "共创", "星辰"},
		Greeting:            strPtr("岁岁平安"),
		Greetings:           []string{"岁岁平安", "万事胜意", "星河长明"},
		DateText:            strPtr("2028.01.01"),
		Subtitle:            strPtr("CANVLOOM STUDIO"),
		Palette:             strPtr("warm_gold_gala"),
		RainColor:           strPtr("#38bdf8"),
		TextColor:           strPtr("#fde047"),
		CodeCharset:         strPtr("01★2028"),
		FireworkColors:      strPtr("gold,rose,cyan"),
		CountdownBeatSec:    strPtr("0.75"),
		CountdownEnabled:    boolPtr(false),
		ParticleTextEnabled: boolPtr(true),
		ParticleDensity:     strPtr("1.25"),
		ParticleSpeed:       strPtr("1.15"),
		VisualIntensity:     strPtr("1.20"),
		LogoURL:             strPtr("/api/v1/assets/ast-governed-logo/content"),
	}
	patched, undoSnap, err := ApplyTemplatePatch(ts, base, patch)
	if err != nil {
		t.Fatalf("ApplyTemplatePatch failed: %v", err)
	}
	resPatched := RenderNewYearCodeRainFireworks(patched)
	if resPatched.HTMLSHA256 == resBefore.HTMLSHA256 {
		t.Fatalf("expected patched render HTML SHA-256 to change")
	}
	if resPatched.ResolvedParams["year"] != "2028" ||
		resPatched.ResolvedParams["greetings"] != "岁岁平安|万事胜意|星河长明" ||
		resPatched.ResolvedParams["rainColor"] != "#38bdf8" ||
		resPatched.ResolvedParams["countdownEnabled"] != "false" {
		t.Fatalf("patched params mismatch: %+v", resPatched.ResolvedParams)
	}
	if resPatched.FallbackUsed {
		t.Fatalf("expected FallbackUsed=false when valid logoUrl patched")
	}
	for _, scriptPath := range []string{
		"/motion/templates/newyear_v3/effects/CodeTextAnimator.js",
		"/motion/templates/newyear_v3/effects/StarDropEffect.js",
		"/motion/templates/newyear_v3/effects/RippleEffect.js",
		"/motion/templates/newyear_v3/effects/ParticleFormation.js",
		"/motion/templates/newyear_v3/effects/GreetingReveal.js",
		"/motion/templates/newyear_v3/effects/ClimaxBurst.js",
		"/motion/templates/newyear_v3/effects/ClosingLockup.js",
		"/motion/templates/newyear_v3/shots/s01_code_rain_intro.js",
		"/motion/templates/newyear_v3/shots/s02_star_drop.js",
		"/motion/templates/newyear_v3/shots/s08_greeting_lockup.js",
	} {
		if !strings.Contains(resPatched.HTML, scriptPath) {
			t.Fatalf("expected rendered HTML to load modular script %s", scriptPath)
		}
	}
	if strings.Contains(resPatched.HTML, "Math.random") {
		t.Fatalf("rendered HTML must not contain Math.random")
	}

	// Undo restores exact prior HTML SHA-256 with zero cross-slot contamination
	resUndo := RenderNewYearCodeRainFireworks(undoSnap)
	if resUndo.HTMLSHA256 != resBefore.HTMLSHA256 {
		t.Fatalf("Undo did not restore exact prior HTML SHA-256: got %s want %s", resUndo.HTMLSHA256, resBefore.HTMLSHA256)
	}
}
