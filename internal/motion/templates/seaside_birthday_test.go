package templates

import (
	"strings"
	"testing"
)

func TestT5SeasideBirthday13BeatNarrativeAndAudioPlanUnit(t *testing.T) {
	reg := DefaultRegistry()
	specDecl, ok := reg.Get(TemplateIDSeasideBirthdayPostcard)
	if !ok {
		t.Fatalf("seaside birthday template must be registered")
	}
	if specDecl.Version != "2.0.0-t5" {
		t.Fatalf("expected version 2.0.0-t5, got %q", specDecl.Version)
	}

	// Verify 6 original MIT SFX cues + original MIT birthday BGM (20.0s)
	if len(specDecl.AudioPlan.SFXCues) != 6 {
		t.Fatalf("expected 6 SFX cues (waves, heart like, photo drop, paper flip, candle blow, smoke sparkle), got %d", len(specDecl.AudioPlan.SFXCues))
	}
	if specDecl.AudioPlan.BGMSlot.License != "MIT" || specDecl.AudioPlan.BGMSlot.PlaceholderKind != "licensed_asset" {
		t.Fatalf("expected original MIT licensed_asset birthday BGM, got %+v", specDecl.AudioPlan.BGMSlot)
	}
	if err := ValidateAudioPlan(specDecl.AudioPlan, 20.0); err != nil {
		t.Fatalf("birthday audio plan validation failed: %v", err)
	}

	// Render with custom parameters + overlong text clamping + missing photo fallback
	res, err := reg.ResolveTemplateInstance(TemplateIDSeasideBirthdayPostcard, RenderParams{
		AspectRatio: "16:9",
		Palette:     "warm_sunset",
		TextSlots: map[string]string{
			"openingTitle": strings.Repeat("今天的海想寄给你超长测试", 4),
			"recipient":    "Dear 小夏",
			"postcardNote": "下一次看海，我们一起",
			"message":      strings.Repeat("愿你新的一岁如海风自由生日快乐", 6),
			"closingTitle": "今天的海，寄给过生日的你",
			"signoff":      "挚友留",
		},
	}, nil)
	if err != nil {
		t.Fatalf("resolve birthday template failed: %v", err)
	}
	if !res.FallbackUsed || !res.StrictCSPEnabled {
		t.Fatalf("expected fallbackUsed=true (no photo) and strictCspEnabled=true, got %+v", res)
	}
	if len(res.DegradedReasons) == 0 {
		t.Fatalf("expected overlong clamping notes in DegradedReasons")
	}

	// Verify all key 13-beat DOM objects & readable text exist in rendered HTML
	requiredTokens := []string{
		`id="obj-opening-title"`,
		`id="obj-like-heart"`,
		`id="obj-heart-cloud"`,
		`id="obj-photo-slot"`,
		`id="obj-recipient"`,
		`id="obj-postcard-note"`,
		`id="obj-strawberry-cake"`,
		`id="obj-candle-flame"`,
		`id="obj-smoke-happy-birthday"`,
		`id="obj-handwritten-blessing"`,
		`Happy Birthday`,
		`id="obj-closing-title"`,
		`缺省插画`,
	}
	for _, tok := range requiredTokens {
		if !strings.Contains(res.HTML, tok) {
			t.Fatalf("missing required 13-beat birthday HTML token %q", tok)
		}
	}
	if res.Spec == nil || res.Spec.Validate() != nil {
		t.Fatalf("birthday MotionSpec v2 validation failed")
	}
}
