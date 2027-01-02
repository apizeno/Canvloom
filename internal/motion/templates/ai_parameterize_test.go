package templates

import (
	"strings"
	"testing"
)

func TestParseStrictAIParameterProposalMatrix(t *testing.T) {
	validJSON := `{"templateId":"tpl-product-launch-showcase","templateVersion":"1.0.0-stage4","aspectRatio":"9:16","palette":"daylight_studio","assetMode":"single_image","productName":"NOVA X","launchHeadline":"轻盈降噪 新声登场","subtitle":"随时随地沉浸聆听","ctaText":"探索 NOVA X","features":["主动降噪","轻量化设计","长续航体验"]}`

	t.Run("valid_bare_json", func(t *testing.T) {
		prop, issues, err := ParseStrictAIParameterProposal(validJSON)
		if err != nil || len(issues) != 0 || prop == nil {
			t.Fatalf("expected valid bare JSON to pass, err=%v issues=%+v", err, issues)
		}
		if prop.ProductName != "NOVA X" || len(prop.Features) != 3 {
			t.Fatalf("unexpected parsed proposal: %+v", prop)
		}
	})

	t.Run("valid_single_markdown_fence", func(t *testing.T) {
		wrapped := "```json\n" + validJSON + "\n```"
		prop, _, err := ParseStrictAIParameterProposal(wrapped)
		if err != nil || prop == nil || prop.ProductName != "NOVA X" {
			t.Fatalf("expected single ```json fence to pass, err=%v prop=%+v", err, prop)
		}
	})

	negCases := []struct {
		name     string
		raw      string
		wantCode string
	}{
		{"empty_output", "   ", "invalid_json_envelope"},
		{"surrounding_prose_forbidden", "Sure! Here is the JSON:\n" + validJSON, "invalid_json_envelope"},
		{"nested_markdown_fence", "```json\n{\"productName\":\"```\"}\n```", "invalid_json_envelope"},
		{"invalid_json_syntax", `{"productName": "NOVA X",}`, "invalid_json"},
		{"duplicate_json_key", `{"productName":"NOVA X","productName":"FAKE Y"}`, "duplicate_json_key"},
		{"multiple_json_objects", `{"productName":"NOVA X"}{"productName":"SECOND"}`, "multiple_json_objects"},
		{"wrong_type_features", `{"productName":"NOVA X","features":"not-an-array"}`, "invalid_proposal_schema"},
		{"unknown_field", `{"productName":"NOVA X","unexpectedKey":123}`, "unknown_proposal_field"},
		{"raw_html_injection_key", `{"productName":"NOVA X","rawHtml":"<script>alert(1)</script>"}`, "forbidden_proposal_field"},
		{"raw_gsap_injection_key", `{"productName":"NOVA X","rawGsap":"gsap.to('#x',{x:1})"}`, "forbidden_proposal_field"},
		{"motion_spec_injection_key", `{"productName":"NOVA X","motionSpec":{"scenes":[]}}`, "forbidden_proposal_field"},
		{"budget_override_injection_key", `{"productName":"NOVA X","maxCostUsd":999}`, "forbidden_proposal_field"},
		{"html_script_in_value", `{"productName":"<script>alert(1)</script>"}`, "code_or_url_injection_forbidden"},
		{"gsap_code_in_value", `{"launchHeadline":"gsap.timeline().to(x)"}`, "code_or_url_injection_forbidden"},
		{"external_url_in_value", `{"subtitle":"https://evil.example.com/a.png"}`, "code_or_url_injection_forbidden"},
		{"base64_in_value", `{"subtitle":"data:image/png;base64,AAAA"}`, "code_or_url_injection_forbidden"},
		{"oversized_payload", `{"productName":"` + strings.Repeat("a", AIParamMaxResponseBytes+10) + `"}`, "response_too_large"},
	}

	for _, tc := range negCases {
		t.Run(tc.name, func(t *testing.T) {
			prop, issues, err := ParseStrictAIParameterProposal(tc.raw)
			if err == nil || prop != nil {
				t.Fatalf("case %s: expected rejection, got prop=%+v", tc.name, prop)
			}
			if len(issues) == 0 || issues[0].Code != tc.wantCode {
				t.Fatalf("case %s: want issue code %q, got %+v", tc.name, tc.wantCode, issues)
			}
		})
	}
}

func TestReconcileAIParameterProposalAuthorityAndFactGuard(t *testing.T) {
	ts := ProductLaunchShowcaseSpec()
	verifiedAssets := map[string]string{
		"productImageUrl": "/api/v1/assets/asset-prod-1/content",
	}

	t.Run("normal_zh_9x16_three_user_facts", func(t *testing.T) {
		req := AIParameterizationRequest{
			TemplateID:              TemplateIDProductLaunchShowcase,
			Prompt:                  "给 NOVA X 耳机制作一条用于抖音的 13 秒新品宣传动效，突出主动降噪、轻量化和长续航，使用我上传的产品图片。",
			Language:                "zh",
			AspectRatio:             "16:9",
			AspectRatioLocked:       false,
			AuthorizedAssetBindings: verifiedAssets,
		}
		prop := &AIParameterProposal{
			TemplateID:      TemplateIDProductLaunchShowcase,
			TemplateVersion: ts.Version,
			AspectRatio:     "9:16",
			Palette:         "daylight_studio",
			AssetMode:       "single_image",
			ProductName:     "NOVA X",
			LaunchHeadline:  "静谧随行 · 轻盈登场",
			Subtitle:        "主动降噪与长续航兼得",
			CTAText:         "立即了解 NOVA X",
			Features:        []string{"主动降噪 · 专注纯粹声音", "轻量化机身 · 舒适久戴", "长续航陪伴 · 告别频繁充电"},
		}
		res := ReconcileAIParameterProposal(ts, req, prop, verifiedAssets)
		if !res.Accepted || !res.RequiresUserConfirmation || res.RuntimeVerified {
			t.Fatalf("unexpected acceptance/confirmation/runtime state: %+v", res)
		}
		if res.AspectRatio != "9:16" || res.FieldValues["productName"] != "NOVA X" || len(res.Features) != 3 {
			t.Fatalf("unexpected reconciled output: ar=%s name=%s features=%v", res.AspectRatio, res.FieldValues["productName"], res.Features)
		}
		if len(res.BlockedClaims) != 0 {
			t.Fatalf("expected 0 blocked claims for grounded facts, got %v", res.BlockedClaims)
		}
	})

	t.Run("fabricated_commercial_specs_and_solis_leak_blocked", func(t *testing.T) {
		req := AIParameterizationRequest{
			TemplateID:              TemplateIDProductLaunchShowcase,
			Prompt:                  "Create a 13s product launch motion for NOVA X headphones highlighting active noise cancellation and lightweight build.",
			Language:                "en",
			AuthorizedAssetBindings: verifiedAssets,
		}
		prop := &AIParameterProposal{
			TemplateID:      TemplateIDProductLaunchShowcase,
			TemplateVersion: ts.Version,
			AspectRatio:     "16:9",
			AssetMode:       "layered_hardware", // AI must NOT force layered_hardware
			ProductName:     "NOVA X",
			LaunchHeadline:  "Award-Winning #1 Best-Seller",
			Subtitle:        "Only $199 with FDA Certified Audio",
			Features: []string{
				"48 dB Active Noise Cancellation",
				"118 dB · SOLIS A1 Master Sound",
				"Lightweight Ergonomic Build",
			},
		}
		res := ReconcileAIParameterProposal(ts, req, prop, verifiedAssets)
		if res.AssetMode != ProductLaunchAssetModeSingleImage {
			t.Fatalf("AI must not switch single_image to layered_hardware, got %q", res.AssetMode)
		}
		// Only the grounded 3rd feature should survive; fabricated 48 dB and SOLIS A1 leak must be blocked.
		if len(res.Features) != 1 || res.Features[0] != "Lightweight Ergonomic Build" {
			t.Fatalf("expected only grounded feature to survive, got %v (blocked=%v)", res.Features, res.BlockedClaims)
		}
		if len(res.BlockedClaims) < 3 {
			t.Fatalf("expected fabricated headline, subtitle, 48 dB, and SOLIS leak to be blocked, got %v", res.BlockedClaims)
		}
		if res.FieldValues["subtitle"] != "" {
			t.Fatalf("fabricated $199/FDA subtitle must not enter confirmed fieldValues, got %q", res.FieldValues["subtitle"])
		}
	})

	t.Run("user_locked_and_user_cleared_fields_preserved", func(t *testing.T) {
		req := AIParameterizationRequest{
			TemplateID:        TemplateIDProductLaunchShowcase,
			Prompt:            "给 KRONO M1 相机做新品展示",
			AspectRatio:       "16:9",
			AspectRatioLocked: true,
			FieldStates: map[string]FieldStateInput{
				"productName": {Mode: FieldModeUserInput, Value: "KRONO M1", Locked: true},
				"subtitle":    {Mode: FieldModeUserCleared},
				"features":    {Mode: FieldModeUserCleared},
			},
			AuthorizedAssetBindings: verifiedAssets,
		}
		prop := &AIParameterProposal{
			TemplateID:      TemplateIDProductLaunchShowcase,
			TemplateVersion: ts.Version,
			AspectRatio:     "9:16",
			ProductName:     "AI OVERRIDE BRAND",
			LaunchHeadline:  "光学雕塑 · 真实定格",
			Subtitle:        "AI tried to repopulate cleared subtitle",
			Features:        []string{"AI tried to repopulate cleared feature"},
		}
		res := ReconcileAIParameterProposal(ts, req, prop, verifiedAssets)
		if res.AspectRatio != "16:9" || res.FieldProvenance["aspectRatio"] != ProvenanceUserInput {
			t.Fatalf("locked aspectRatio must be preserved, got %s (%s)", res.AspectRatio, res.FieldProvenance["aspectRatio"])
		}
		if res.FieldValues["productName"] != "KRONO M1" || res.FieldProvenance["productName"] != ProvenanceUserInput {
			t.Fatalf("locked productName must be preserved, got %s", res.FieldValues["productName"])
		}
		if res.FieldValues["subtitle"] != "" || res.FieldProvenance["subtitle"] != ProvenanceUserCleared {
			t.Fatalf("user_cleared subtitle must stay empty, got %q (%s)", res.FieldValues["subtitle"], res.FieldProvenance["subtitle"])
		}
		if len(res.Features) != 0 || res.FieldProvenance["features"] != ProvenanceUserCleared {
			t.Fatalf("user_cleared features must stay empty, got %v (%s)", res.Features, res.FieldProvenance["features"])
		}
		if res.RenderParams.Keywords == nil || len(res.RenderParams.Keywords) != 0 {
			t.Fatalf("RenderParams.Keywords must be explicit empty slice []string{}, got %#v", res.RenderParams.Keywords)
		}
	})
}

func TestSelectorProductLaunchFeatures3x28AndAssetModeEnum(t *testing.T) {
	reg := DefaultRegistry()
	longFeature := "极简一体化光学机身设计支持全天候便携随行拍摄" // 22 runes (>16, <=28)
	sel := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		PreferredTemplateID: TemplateIDProductLaunchShowcase,
		FieldValues: map[string]string{
			"productName":    "KRONO M1",
			"launchHeadline": "光学雕塑",
			"assetMode":      "single_image",
		},
		Keywords: []string{longFeature, "卖点二", "卖点三", "多余的第四项"},
	})
	if !sel.Accepted {
		t.Fatalf("expected valid product launch selection to pass, issues=%+v", sel.ValidationIssues)
	}
	if len(sel.Keywords) != 3 {
		t.Fatalf("expected product launch features clamped to 3 items, got %d (%v)", len(sel.Keywords), sel.Keywords)
	}
	if sel.Keywords[0] != longFeature {
		t.Fatalf("product launch feature <=28 runes must NOT be truncated to 16 runes; got %q", sel.Keywords[0])
	}

	// Invalid assetMode must be rejected in strictMode.
	badMode := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		PreferredTemplateID: TemplateIDProductLaunchShowcase,
		StrictMode:          true,
		FieldValues: map[string]string{
			"assetMode": "arbitrary_3d_explode",
		},
	})
	if badMode.Accepted {
		t.Fatalf("expected invalid assetMode to be rejected in strictMode")
	}
}
