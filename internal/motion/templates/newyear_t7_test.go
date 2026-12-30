package templates

import (
	"strings"
	"testing"
)

func TestT7NewYearModularTemplateSpecShotsGraphAndPatchUndo(t *testing.T) {
	ts := NewYearCodeRainFireworksSpec()
	if ts.Version != "3.0.0-t7" {
		t.Fatalf("expected version 3.0.0-t7, got %q", ts.Version)
	}
	if err := ValidateTemplateSpec(ts); err != nil {
		t.Fatalf("ValidateTemplateSpec failed: %v", err)
	}
	if len(ts.Shots) != 7 {
		t.Fatalf("expected 7 modular shots S01..S07, got %d", len(ts.Shots))
	}
	if len(ts.ObjectGraph) < 7 {
		t.Fatalf("expected >=7 causal ObjectGraph nodes, got %d", len(ts.ObjectGraph))
	}
	if len(ts.TransitionGraph) != 6 {
		t.Fatalf("expected 6 causal TransitionGraph edges, got %d", len(ts.TransitionGraph))
	}
	if len(ts.AudioPlan.SFXCues) != 12 {
		t.Fatalf("expected 12 timed audio SFX cues, got %d", len(ts.AudioPlan.SFXCues))
	}

	// Negative test: invalid ShotSpec rejected fail-closed
	bad := ts
	bad.Shots = append([]ShotSpec(nil), ts.Shots...)
	bad.Shots[0].SeekSafe = false
	if err := ValidateTemplateSpec(bad); err == nil {
		t.Fatalf("expected ValidateTemplateSpec to reject seekSafe=false shot")
	}

	// Local Patch + Undo across year, keywords, greeting, dateText, subtitle, palette, codeCharset, fireworkColors, countdownBeat, logoUrl
	base := RenderParams{
		AspectRatio: "16:9",
		Seed:        20270101,
		Palette:     "midnight_cyber",
		TextSlots: map[string]string{
			"title":    "2026 年度数字记忆",
			"year":     "2027",
			"greeting": "新年快乐",
			"dateText": "2027.01.01",
		},
		Keywords: []string{"米兰冬奥会", "春晚机器人", "AI 智能体", "美加墨世界杯", "名古屋亚运会", "你我在线", "记忆打包"},
	}
	resBefore := RenderNewYearCodeRainFireworks(base)
	if !resBefore.FallbackUsed {
		t.Fatalf("expected FallbackUsed=true when logoUrl omitted")
	}

	strPtr := func(s string) *string { return &s }
	patch := TemplatePatch{
		PatchID:          "patch-t7-full",
		Year:             strPtr("2028"),
		Keywords:         []string{"新程", "共创", "星辰"},
		Greeting:         strPtr("岁岁平安 · 万事胜意"),
		DateText:         strPtr("2028.01.01"),
		Subtitle:         strPtr("CANVLOOM STUDIO"),
		Palette:          strPtr("warm_gold_gala"),
		CodeCharset:      strPtr("01★2028"),
		FireworkColors:   strPtr("gold,rose,cyan"),
		CountdownBeatSec: strPtr("0.75"),
		LogoURL:          strPtr(sampleTinyPNGDataURL),
	}
	patched, undoSnap, err := ApplyTemplatePatch(ts, base, patch)
	if err != nil {
		t.Fatalf("ApplyTemplatePatch failed: %v", err)
	}
	resPatched := RenderNewYearCodeRainFireworks(patched)
	if resPatched.HTMLSHA256 == resBefore.HTMLSHA256 {
		t.Fatalf("expected patched render HTML SHA-256 to change")
	}
	if resPatched.ResolvedParams["year"] != "2028" || resPatched.ResolvedParams["greeting"] != "岁岁平安 · 万事胜意" {
		t.Fatalf("patched params mismatch: %+v", resPatched.ResolvedParams)
	}
	if resPatched.FallbackUsed {
		t.Fatalf("expected FallbackUsed=false when valid logoUrl patched")
	}
	if !strings.Contains(resPatched.HTML, "/motion/templates/newyear_v3/shots/s01_code_rain.js") ||
		!strings.Contains(resPatched.HTML, "/motion/templates/newyear_v3/shots/s07_blessing_coda.js") {
		t.Fatalf("expected rendered HTML to load all modular T7 shot scripts")
	}

	// Undo restores exact prior HTML SHA-256 with zero cross-slot contamination
	resUndo := RenderNewYearCodeRainFireworks(undoSnap)
	if resUndo.HTMLSHA256 != resBefore.HTMLSHA256 {
		t.Fatalf("Undo did not restore exact prior HTML SHA-256: got %s want %s", resUndo.HTMLSHA256, resBefore.HTMLSHA256)
	}
}
