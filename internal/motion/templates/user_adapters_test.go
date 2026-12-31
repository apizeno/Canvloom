package templates

import (
	"strings"
	"testing"
)

func TestUserTemplatesRegisteredIndependently(t *testing.T) {
	reg := DefaultRegistry()

	sr, ok := reg.Get(TemplateIDStarRainNewYear)
	if !ok {
		t.Fatalf("expected %s to be registered in DefaultRegistry", TemplateIDStarRainNewYear)
	}
	xm, ok := reg.Get(TemplateIDChristmasCodeLetter)
	if !ok {
		t.Fatalf("expected %s to be registered in DefaultRegistry", TemplateIDChristmasCodeLetter)
	}

	if err := ValidateTemplateSpec(sr); err != nil {
		t.Fatalf("ValidateTemplateSpec(star-rain) failed: %v", err)
	}
	if err := ValidateTemplateSpec(xm); err != nil {
		t.Fatalf("ValidateTemplateSpec(christmas) failed: %v", err)
	}
	if sr.TemplateID == xm.TemplateID {
		t.Fatalf("templates must have distinct template IDs")
	}
	// Both user templates must now declare MIT-licensed formal audio (never silence placeholders)
	for _, ts := range []TemplateSpec{sr, xm} {
		if ts.AudioPlan.IsTestFixture || ts.AudioPlan.BGMSlot.PlaceholderKind != "licensed_asset" || ts.AudioPlan.BGMSlot.License != "MIT" || ts.AudioPlan.BGMSlot.SHA256 == "" {
			t.Fatalf("expected %s audioPlan to declare licensed MIT audio (IsTestFixture=false), got %+v", ts.TemplateID, ts.AudioPlan)
		}
		if len(ts.AudioPlan.SFXCues) < 5 {
			t.Fatalf("expected %s to declare >=5 timed MIT SFX cues, got %d", ts.TemplateID, len(ts.AudioPlan.SFXCues))
		}
		for _, cue := range ts.AudioPlan.SFXCues {
			if cue.PlaceholderKind != "licensed_asset" || cue.License != "MIT" || cue.SHA256 == "" {
				t.Fatalf("expected %s SFX cue %s to declare licensed MIT asset & SHA-256, got %+v", ts.TemplateID, cue.CueID, cue)
			}
		}
	}
}

func TestUserTemplatesStableObjectProbesDeclared(t *testing.T) {
	reg := DefaultRegistry()
	srRes, err := reg.ResolveTemplateInstance(TemplateIDStarRainNewYear, RenderParams{AspectRatio: "16:9", Seed: 20270101}, nil)
	if err != nil {
		t.Fatalf("resolve star-rain failed: %v", err)
	}
	for _, oid := range []string{
		"obj-code-rain", "obj-countdown", "obj-year-particles",
		"obj-greeting-1", "obj-greeting-2", "obj-greeting-3", "obj-starlight-horizon",
	} {
		if !strings.Contains(srRes.HTML, `data-cv-obj="`+oid+`"`) {
			t.Fatalf("star-rain HTML missing stable object probe %s", oid)
		}
	}

	xmRes, err := reg.ResolveTemplateInstance(TemplateIDChristmasCodeLetter, RenderParams{AspectRatio: "16:9", Seed: 777}, nil)
	if err != nil {
		t.Fatalf("resolve christmas failed: %v", err)
	}
	for _, oid := range []string{
		"obj-envelope", "obj-code-lines", "obj-star-drop", "obj-water-ripple",
		"obj-tree-particles", "obj-heart", "obj-letter", "obj-gift", "obj-merry-christmas",
	} {
		if !strings.Contains(xmRes.HTML, `data-cv-obj="`+oid+`"`) {
			t.Fatalf("christmas HTML missing stable object probe %s", oid)
		}
	}
}

func TestStarRainNewYearFieldsPatchUndoAndDeterminism(t *testing.T) {
	reg := DefaultRegistry()
	base := RenderParams{
		AspectRatio: "16:9",
		Seed:        20270101,
		TextSlots: map[string]string{
			"year":      "2027",
			"greeting1": "新年快乐",
			"greeting2": "岁岁安康",
			"greeting3": "事事顺意",
			"rainColor": "#d83d91",
			"textColor": "#f8d8a5",
			"duration":  "16.05",
			"fps":       "60",
		},
	}
	res1, err := reg.ResolveTemplateInstance(TemplateIDStarRainNewYear, base, nil)
	if err != nil {
		t.Fatalf("ResolveTemplateInstance(star-rain) failed: %v", err)
	}
	resRepeat, err := reg.ResolveTemplateInstance(TemplateIDStarRainNewYear, base, nil)
	if err != nil {
		t.Fatalf("repeat resolve failed: %v", err)
	}
	if res1.HTMLSHA256 != resRepeat.HTMLSHA256 {
		t.Fatalf("expected deterministic HTML SHA-256 on repeat resolve")
	}
	if !strings.Contains(res1.HTML, "/motion/templates/star_rain_newyear/adapter.js") {
		t.Fatalf("expected star_rain_newyear adapter script in HTML")
	}
	if strings.Contains(res1.HTML, "Math.random") {
		t.Fatalf("rendered HTML must not contain Math.random")
	}

	// Patch all required Star Rain editable slots + Undo
	ts, _ := reg.Get(TemplateIDStarRainNewYear)
	sp := func(s string) *string { return &s }
	patch := TemplatePatch{
		PatchID:    "patch-sr-1",
		Year:       sp("2028"),
		Greeting1:  sp("万事胜意"),
		Greeting2:  sp("平安喜乐"),
		Greeting3:  sp("星河长明"),
		RainColor:  sp("#38bdf8"),
		TextColor:  sp("#fde047"),
		Duration:   sp("18.00"),
		FPS:        sp("30"),
		AudioAsset: sp("/motion/audio/t5/t5_newyear_electronic_bgm.mp3"),
	}
	patched, undoSnap, err := ApplyTemplatePatch(ts, base, patch)
	if err != nil {
		t.Fatalf("ApplyTemplatePatch(star-rain) failed: %v", err)
	}
	resPatched, err := reg.ResolveTemplateInstance(TemplateIDStarRainNewYear, patched, nil)
	if err != nil {
		t.Fatalf("ResolveTemplateInstance(star-rain patched) failed: %v", err)
	}
	if resPatched.HTMLSHA256 == res1.HTMLSHA256 {
		t.Fatalf("expected patched HTML SHA-256 to change")
	}
	if resPatched.ResolvedParams["year"] != "2028" || resPatched.ResolvedParams["greeting1"] != "万事胜意" || resPatched.ResolvedParams["rainColor"] != "#38bdf8" || resPatched.ResolvedParams["fps"] != "30" {
		t.Fatalf("unexpected patched resolved params: %+v", resPatched.ResolvedParams)
	}

	// Undo restores exact prior HTML SHA-256
	resUndo, err := reg.ResolveTemplateInstance(TemplateIDStarRainNewYear, undoSnap, nil)
	if err != nil {
		t.Fatalf("ResolveTemplateInstance(star-rain undo) failed: %v", err)
	}
	if resUndo.HTMLSHA256 != res1.HTMLSHA256 {
		t.Fatalf("Undo did not restore exact prior SHA-256")
	}

	// Cross-template isolation: patching Christmas recipient slot onto Star Rain MUST fail
	if _, _, err := ApplyTemplatePatch(ts, base, TemplatePatch{PatchID: "bad-cross", Recipient: sp("Alice")}); err == nil {
		t.Fatalf("expected cross-template slot patch (recipient -> star-rain) to fail")
	}
}

func TestChristmasCodeLetterFieldsPatchUndoAndIsolation(t *testing.T) {
	reg := DefaultRegistry()
	base := RenderParams{
		AspectRatio: "16:9",
		Seed:        777,
		TextSlots: map[string]string{
			"recipient":       "my dear",
			"particleColor":   "#ff93bf",
			"backgroundColor": "#100d20",
			"heartColor":      "#ff488f",
			"replayEnabled":   "true",
		},
	}
	res1, err := reg.ResolveTemplateInstance(TemplateIDChristmasCodeLetter, base, nil)
	if err != nil {
		t.Fatalf("ResolveTemplateInstance(christmas) failed: %v", err)
	}
	if !strings.Contains(res1.HTML, "/motion/templates/christmas_code_letter/adapter.js") {
		t.Fatalf("expected christmas_code_letter adapter script in HTML")
	}
	if strings.Contains(res1.HTML, "data:font/") || strings.Contains(res1.HTML, "data:audio/") {
		t.Fatalf("Christmas public template HTML must not embed license_unknown Base64 font or audio")
	}

	ts, _ := reg.Get(TemplateIDChristmasCodeLetter)
	sp := func(s string) *string { return &s }
	bp := func(b bool) *bool { return &b }
	patch := TemplatePatch{
		PatchID:         "patch-xmas-1",
		Recipient:       sp("best friend"),
		CodeLines:       []string{`const to = "best friend";`, `gift.open();`},
		GreetingLines:   []string{"圣诞快乐，", "愿你常开心。"},
		ParticleColor:   sp("#a5f3fc"),
		BackgroundColor: sp("#090d1f"),
		HeartColor:      sp("#fb7185"),
		AudioAsset:      sp("/motion/audio/t5/t5_newyear_electronic_bgm.mp3"),
		ReplayEnabled:   bp(false),
	}
	patched, undoSnap, err := ApplyTemplatePatch(ts, base, patch)
	if err != nil {
		t.Fatalf("ApplyTemplatePatch(christmas) failed: %v", err)
	}
	resPatched, err := reg.ResolveTemplateInstance(TemplateIDChristmasCodeLetter, patched, nil)
	if err != nil {
		t.Fatalf("ResolveTemplateInstance(christmas patched) failed: %v", err)
	}
	if resPatched.HTMLSHA256 == res1.HTMLSHA256 {
		t.Fatalf("expected patched HTML SHA-256 to change")
	}
	if resPatched.ResolvedParams["recipient"] != "best friend" || resPatched.ResolvedParams["particleColor"] != "#a5f3fc" || resPatched.ResolvedParams["replayEnabled"] != "false" {
		t.Fatalf("unexpected christmas patched params: %+v", resPatched.ResolvedParams)
	}

	// Undo restores exact prior HTML SHA-256
	resUndo, err := reg.ResolveTemplateInstance(TemplateIDChristmasCodeLetter, undoSnap, nil)
	if err != nil {
		t.Fatalf("ResolveTemplateInstance(christmas undo) failed: %v", err)
	}
	if resUndo.HTMLSHA256 != res1.HTMLSHA256 {
		t.Fatalf("Undo did not restore exact prior SHA-256")
	}

	// Cross-template isolation: patching Star Rain greeting1 slot onto Christmas MUST fail
	if _, _, err := ApplyTemplatePatch(ts, base, TemplatePatch{PatchID: "bad-cross", Greeting1: sp("新年快乐")}); err == nil {
		t.Fatalf("expected cross-template slot patch (greeting1 -> christmas) to fail")
	}
}

func TestTemplateSelectorSwitchAndStateIsolation(t *testing.T) {
	reg := DefaultRegistry()

	selSR := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		Prompt: "星雨迎新 2027 岁岁安康 事事顺意",
	})
	if !selSR.Accepted || selSR.TemplateID != TemplateIDStarRainNewYear {
		t.Fatalf("expected selector to pick %s, got %+v", TemplateIDStarRainNewYear, selSR)
	}

	selXM := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		Prompt: "圣诞代码贺卡 Merry Christmas my dear",
	})
	if !selXM.Accepted || selXM.TemplateID != TemplateIDChristmasCodeLetter {
		t.Fatalf("expected selector to pick %s, got %+v", TemplateIDChristmasCodeLetter, selXM)
	}

	// Switching templates must not leak Star Rain fields into Christmas or vice versa
	if _, leaked := selXM.FieldValues["greeting1"]; leaked {
		t.Fatalf("Christmas selection leaked Star Rain field greeting1")
	}
	if _, leaked := selSR.FieldValues["recipient"]; leaked {
		t.Fatalf("Star Rain selection leaked Christmas field recipient")
	}
}
