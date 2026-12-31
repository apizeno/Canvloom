package templates

import (
	"strings"
	"testing"
)

func TestT3TemplateSelectionAndParameterizationContractUnit(t *testing.T) {
	reg := DefaultRegistry()

	// 1. Valid selection via deterministic prompt matcher (both templates, 0 LLM calls)
	selNY := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		Prompt:      "制作一段2027代码雨和烟花跨年倒计时短片",
		AspectRatio: "16:9",
		Palette:     "midnight_cyber",
		FieldValues: map[string]string{"title": "2027 跨年盛典", "year": "2027", "greeting": "万事顺遂"},
		Keywords:    []string{"代码雨", "烟花", "新篇章"},
	})
	if !selNY.Accepted || selNY.TemplateID != TemplateIDNewYearCodeRainFireworks || selNY.ModelCalls != 0 || !selNY.LockedConstraints.StrictCSP || !selNY.LockedConstraints.LockedLayout {
		t.Fatalf("expected valid New Year selection, got %+v", selNY)
	}

	selSea := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		Prompt:      "制作一张海边日落生日明信片祝福短片",
		AspectRatio: "9:16",
		Palette:     "sunset_coral",
		FieldValues: map[string]string{
			"recipient": "致小夏",
			"title":     "海边生日快乐",
			"message":   "愿海风与星光常伴你左右",
			"date":      "2026.12.27",
			"location":  "青岛 · 海岸线",
			"signature": "你的老朋友",
		},
		AssetBindings: map[string]string{"photoUrl": "/api/v1/assets/photo-123/content"},
	})
	if !selSea.Accepted || selSea.TemplateID != TemplateIDSeasideBirthdayPostcard || selSea.AspectRatio != "9:16" || selSea.AssetBindings["photoUrl"] == "" {
		t.Fatalf("expected valid Seaside selection, got %+v", selSea)
	}

	// Parameterized RenderParams MUST produce valid MotionSpec v2
	rendered, err := reg.ResolveTemplateInstance(selNY.TemplateID, selNY.RenderParams, nil)
	if err != nil || rendered == nil || rendered.Spec == nil || rendered.Spec.Validate() != nil {
		t.Fatalf("expected valid MotionSpec v2 from parameterized template, err=%v", err)
	}

	// 2. Unknown template ID -> rejected with safe fallback metadata
	unk := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		MockProposalJSON: `{"templateId":"tpl-nonexistent-999","confidence":0.95,"reason":"hallucinated"}`,
	})
	if unk.Accepted || !unk.FallbackUsed || !hasIssueCode(unk.ValidationIssues, "unknown_template_id") {
		t.Fatalf("expected unknown template ID rejected, got %+v", unk)
	}

	// 3. Raw HTML/CSS/GSAP/unknown object override -> rejected
	rawOverride := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		MockProposalJSON: `{"templateId":"tpl-newyear-code-rain-fireworks","rawHtml":"<div>hack</div>","rawGsap":"gsap.to()"}`,
	})
	if rawOverride.Accepted || !hasIssueCode(rawOverride.ValidationIssues, "raw_layout_override_forbidden") {
		t.Fatalf("expected raw HTML/GSAP override rejected, got %+v", rawOverride)
	}

	// 4. Malformed proposal JSON -> invalid_selection_json + fallback
	badJSON := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		MockProposalJSON: `{not-valid-json`,
		StrictMode:       true,
	})
	if badJSON.Accepted || !badJSON.FallbackUsed || !hasIssueCode(badJSON.ValidationIssues, "invalid_selection_json") {
		t.Fatalf("expected invalid_selection_json, got %+v", badJSON)
	}

	// 5. Missing required fields, overlong text, invalid palette, invalid aspectRatio, unknown slot
	messy := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		PreferredTemplateID: TemplateIDNewYearCodeRainFireworks,
		AspectRatio:         "4:3",
		Palette:             "neon_rainbow_invalid",
		FieldValues: map[string]string{
			"title":        strings.Repeat("超长标题测试", 10),
			"unknownField": "should be stripped",
		},
	})
	if !messy.FallbackUsed || messy.AspectRatio != "16:9" || messy.Palette != "midnight_cyber" {
		t.Fatalf("expected fallback defaults for invalid aspectRatio/palette, got %+v", messy)
	}
	for _, code := range []string{"invalid_aspect_ratio", "invalid_palette", "unknown_slot", "text_clamped_max_chars", "missing_required_field_fallback"} {
		if !hasIssueCode(messy.ValidationIssues, code) {
			t.Fatalf("expected validation issue %q, got %+v", code, messy.ValidationIssues)
		}
	}
	if _, leaked := messy.FieldValues["unknownField"]; leaked {
		t.Fatalf("unknown slot must be stripped from FieldValues")
	}

	// 6. Cross-slot reuse (logoUrl on seaside, photoUrl on newyear) & external URL -> rejected
	crossSea := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		PreferredTemplateID: TemplateIDSeasideBirthdayPostcard,
		AssetBindings: map[string]string{
			"logoUrl":  "/api/v1/assets/logo-1/content",
			"photoUrl": "https://evil.example/ext.png",
		},
		StrictMode: true,
	})
	if crossSea.Accepted || !hasIssueCode(crossSea.ValidationIssues, "invalid_asset_slot_reuse") || !hasIssueCode(crossSea.ValidationIssues, "external_asset_forbidden") {
		t.Fatalf("expected cross-slot reuse and external URL rejected, got %+v", crossSea)
	}
	if len(crossSea.AssetBindings) != 0 {
		t.Fatalf("invalid asset bindings must not survive: %+v", crossSea.AssetBindings)
	}

	// 7. Incompatible template version
	badVer := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		PreferredTemplateID: TemplateIDNewYearCodeRainFireworks,
		TemplateVersion:     "9.9.9-incompatible",
		StrictMode:          true,
	})
	if badVer.Accepted || !hasIssueCode(badVer.ValidationIssues, "incompatible_template_version") {
		t.Fatalf("expected incompatible_template_version, got %+v", badVer)
	}

	// 8. Better-version preservation rule
	preserve, reason := ShouldPreserveBetterVersion(true, 96.0, nil, &unk)
	if !preserve || reason == "" {
		t.Fatalf("expected rejected/nil candidate to preserve existing better version")
	}
	degradedCand := &RenderResult{
		HTML:            rendered.HTML,
		Spec:            rendered.Spec,
		FallbackUsed:    true,
		DegradedReasons: []string{"asset_governance_rejected:photoUrl"},
	}
	preserveDeg, _ := ShouldPreserveBetterVersion(true, 95.0, degradedCand, &selSea)
	if !preserveDeg {
		t.Fatalf("expected degraded candidate to preserve existing high-scoring version")
	}

	// 9. Explicit user selection priority (Priority 1) MUST NOT be overridden by Mock Proposal or keywords
	explicitWins := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		Prompt:              "海边生日明信片祝福",
		PreferredTemplateID: TemplateIDNewYearCodeRainFireworks,
		MockProposalJSON:    `{"templateId":"tpl-seaside-birthday-postcard","confidence":0.95,"reason":"mock proposal"}`,
	})
	if !explicitWins.Accepted || explicitWins.TemplateID != TemplateIDNewYearCodeRainFireworks || explicitWins.SelectorMode != "explicit_user_selection" {
		t.Fatalf("explicit user selection must take priority 1 over mock proposal and keywords, got %+v", explicitWins)
	}

	// 10. Ambiguous prompt (Priority 4) falls back safely to default template with fallbackUsed=true
	ambig := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		Prompt: "随便做一段抽象测试动画",
	})
	if !ambig.Accepted || !ambig.FallbackUsed || ambig.SelectorMode != "fallback_default" || !hasIssueCode(ambig.ValidationIssues, "ambiguous_template_intent") {
		t.Fatalf("expected ambiguous prompt to trigger safe default fallback, got %+v", ambig)
	}

	// 11. Prompt-based selection with BOTH logoUrl and photoUrl retains ONLY the matched template's slot
	//     and records a structured warning for the stripped cross-template slot (Option A)
	bothSea := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		Prompt: "海边生日明信片祝福",
		AssetBindings: map[string]string{
			"logoUrl":  "/api/v1/assets/logo-1/content",
			"photoUrl": "/api/v1/assets/photo-1/content",
		},
	})
	if !bothSea.Accepted || bothSea.TemplateID != TemplateIDSeasideBirthdayPostcard {
		t.Fatalf("expected seaside prompt selection accepted, got %+v", bothSea)
	}
	if bothSea.AssetBindings["photoUrl"] != "/api/v1/assets/photo-1/content" || bothSea.AssetBindings["logoUrl"] != "" {
		t.Fatalf("seaside prompt selection must retain ONLY photoUrl, got %+v", bothSea.AssetBindings)
	}
	if !hasIssueCode(bothSea.ValidationIssues, "invalid_asset_slot_reuse") {
		t.Fatalf("expected structured invalid_asset_slot_reuse warning for stripped logoUrl, got %+v", bothSea.ValidationIssues)
	}

	bothNY := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		Prompt: "2027代码雨烟花跨年倒计时",
		AssetBindings: map[string]string{
			"logoUrl":  "/api/v1/assets/logo-1/content",
			"photoUrl": "/api/v1/assets/photo-1/content",
		},
	})
	if !bothNY.Accepted || bothNY.TemplateID != TemplateIDNewYearCodeRainFireworks {
		t.Fatalf("expected newyear prompt selection accepted, got %+v", bothNY)
	}
	if bothNY.AssetBindings["logoUrl"] != "/api/v1/assets/logo-1/content" || bothNY.AssetBindings["photoUrl"] != "" {
		t.Fatalf("newyear prompt selection must retain ONLY logoUrl, got %+v", bothNY.AssetBindings)
	}
	if !hasIssueCode(bothNY.ValidationIssues, "invalid_asset_slot_reuse") {
		t.Fatalf("expected structured invalid_asset_slot_reuse warning for stripped photoUrl, got %+v", bothNY.ValidationIssues)
	}
}

func hasIssueCode(issues []TemplateValidationIssue, code string) bool {
	for _, it := range issues {
		if it.Code == code {
			return true
		}
	}
	return false
}
