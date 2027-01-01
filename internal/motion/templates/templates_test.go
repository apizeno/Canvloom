package templates

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/apizeno/Canvloom/internal/motion/critic"
)

const sampleTinyPNGDataURL = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

func buildT1VariantMatrix() map[string]map[string]RenderParams {
	longText := strings.Repeat("超长测试文案OverflowCheck2027", 6)
	return map[string]map[string]RenderParams{
		TemplateIDNewYearCodeRainFireworks: {
			"default": {
				AspectRatio: "16:9",
				Seed:        20270101,
				Palette:     "midnight_cyber",
				TextSlots: map[string]string{
					"title":    "CANVLOOM 2027",
					"year":     "2027",
					"greeting": "新年快乐 · 万事胜意",
					"dateText": "2027.01.01 · 00:00",
				},
				Keywords:   []string{"CREATE", "SHIP", "INSPIRE"},
				AssetSlots: map[string]string{"logoUrl": sampleTinyPNGDataURL},
			},
			"boundary_min_short": {
				AspectRatio: "16:9",
				Seed:        1,
				Palette:     "midnight_cyber",
				TextSlots:   map[string]string{"title": "HI", "year": "27", "greeting": "福", "dateText": "1.1"},
				Keywords:    []string{"A", "B", "C"},
				AssetSlots:  map[string]string{"logoUrl": sampleTinyPNGDataURL},
			},
			"boundary_alt_palette_seed": {
				AspectRatio: "16:9",
				Seed:        998877,
				Palette:     "warm_gold_gala",
				TextSlots:   map[string]string{"title": "GOLDEN GALA", "year": "2028", "greeting": "岁岁常欢愉 · 年年皆胜意", "dateText": "2028.01.01"},
				Keywords:    []string{"DESIGN", "MOTION", "CRAFT"},
				AssetSlots:  map[string]string{"logoUrl": sampleTinyPNGDataURL},
			},
			"boundary_special_chars": {
				AspectRatio: "16:9",
				Seed:        4242,
				Palette:     "midnight_cyber",
				TextSlots:   map[string]string{"title": "A&B <2027> \"LIVE\"", "year": "2027", "greeting": "祝你 <平安> & 喜乐", "dateText": "2027/01/01"},
				Keywords:    []string{"C++", "AI&3D", "<GO>"},
			},
			"missing_optional_asset": {
				AspectRatio: "16:9",
				Seed:        20270101,
				Palette:     "midnight_cyber",
				TextSlots:   map[string]string{"title": "NO LOGO FALLBACK", "year": "2027", "greeting": "无 Logo 自动渲染星芒徽章"},
				Keywords:    []string{"SAFE", "CLEAN", "READY"},
				AssetSlots:  map[string]string{},
			},
			"overlong_text": {
				AspectRatio: "16:9",
				Seed:        20270101,
				Palette:     "warm_gold_gala",
				TextSlots:   map[string]string{"title": longText, "year": "202799999999", "greeting": longText, "dateText": longText},
				Keywords:    []string{longText, longText, longText},
			},
			"portrait_9_16": {
				AspectRatio: "9:16",
				Seed:        20270101,
				Palette:     "midnight_cyber",
				TextSlots:   map[string]string{"title": "PORTRAIT 2027", "year": "2027", "greeting": "竖屏跨年烟花祝福", "dateText": "2027.01.01"},
				Keywords:    []string{"CODE", "RAIN", "SPARK"},
			},
		},
		TemplateIDSeasideBirthdayPostcard: {
			"default": {
				AspectRatio: "16:9",
				Seed:        20270618,
				Palette:     "azure_breeze",
				TextSlots: map[string]string{
					"openingTitle": "来自海边的生日明信片",
					"recipient":    "Dear 林夏",
					"message":      "愿你新的一岁如海风自由，所行皆坦途，生日快乐！",
					"dateText":     "2027.06.18",
					"locationText": "SANYA BAY",
					"signoff":      "With Warmth · 挚友留",
				},
				AssetSlots: map[string]string{"photoUrl": sampleTinyPNGDataURL},
			},
			"boundary_min_short": {
				AspectRatio: "16:9",
				Seed:        1,
				Palette:     "azure_breeze",
				TextSlots:   map[string]string{"openingTitle": "生贺", "recipient": "友", "message": "快乐！", "dateText": "6.1", "locationText": "SEA", "signoff": "我"},
				AssetSlots:  map[string]string{"photoUrl": sampleTinyPNGDataURL},
			},
			"boundary_alt_palette_seed": {
				AspectRatio: "16:9",
				Seed:        776655,
				Palette:     "warm_sunset",
				TextSlots:   map[string]string{"openingTitle": "SUNSET POSTCARD", "recipient": "Dear Alex", "message": "Wishing you calm tides and bright horizons ahead.", "dateText": "2027.08.20", "locationText": "MALIBU", "signoff": "Always · Sam"},
				AssetSlots:  map[string]string{"photoUrl": sampleTinyPNGDataURL},
			},
			"boundary_special_chars": {
				AspectRatio: "16:9",
				Seed:        8888,
				Palette:     "azure_breeze",
				TextSlots:   map[string]string{"openingTitle": "Sea & Sun <2027>", "recipient": "A&B", "message": "Happy \"Birthday\" <3 & warm wishes!", "dateText": "2027/06/18", "locationText": "BAY #1", "signoff": "Me & You"},
			},
			"missing_optional_asset": {
				AspectRatio: "16:9",
				Seed:        20270618,
				Palette:     "azure_breeze",
				TextSlots:   map[string]string{"openingTitle": "无照片默认海景插画", "recipient": "Dear 林夏", "message": "缺少照片时自动渲染灯塔与帆船矢量插画，绝无空白破洞。", "signoff": "挚友留"},
				AssetSlots:  map[string]string{},
			},
			"overlong_text": {
				AspectRatio: "16:9",
				Seed:        20270618,
				Palette:     "warm_sunset",
				TextSlots:   map[string]string{"openingTitle": longText, "recipient": longText, "message": longText, "dateText": longText, "locationText": longText, "signoff": longText},
			},
			"portrait_9_16": {
				AspectRatio: "9:16",
				Seed:        20270618,
				Palette:     "warm_sunset",
				TextSlots:   map[string]string{"openingTitle": "海边竖屏生日明信片", "recipient": "Dear 林夏", "message": "海风与落日都为你而来，祝你生日快乐！", "dateText": "2027.06.18", "locationText": "SANYA", "signoff": "挚友留"},
			},
		},
	}
}

func TestT1TemplateSpecsAndProvenance(t *testing.T) {
	specs := ListT1Templates()
	if len(specs) < 4 {
		t.Fatalf("expected >=4 registered templates (including user HTML adapters), got %d", len(specs))
	}
	for _, ts := range specs {
		if ts.TemplateID == "" || ts.Version == "" || ts.License == "" {
			t.Fatalf("missing template identity/license: %+v", ts)
		}
		if !ts.Security.StrictCSP || ts.Security.Sandbox != "allow-scripts" || !ts.Security.ExternalNetworkForbidden || !ts.Security.DeterministicSeedRequired {
			t.Fatalf("security contract violated on %s: %+v", ts.TemplateID, ts.Security)
		}
		if len(ts.Scenes) < 4 {
			t.Fatalf("expected >=4 scenes on %s, got %d", ts.TemplateID, len(ts.Scenes))
		}
		for _, sc := range ts.Scenes {
			if !sc.LockedLayout {
				t.Fatalf("template %s scene %s must have lockedLayout=true", ts.TemplateID, sc.SceneID)
			}
		}
		if ts.AudioPlan.BGMSlot.License == "" || ts.AudioPlan.BGMSlot.SHA256 == "" {
			t.Fatalf("template %s BGM placeholder must reserve license & sha256", ts.TemplateID)
		}
		isAdapter := ts.Renderer.Engine == "legacy-html-canvas-adapter-v1"
		if !isAdapter && len(ts.AudioPlan.SFXCues) < 4 {
			t.Fatalf("template %s expected >=4 audio cues, got %d", ts.TemplateID, len(ts.AudioPlan.SFXCues))
		}
		for _, cue := range ts.AudioPlan.SFXCues {
			if cue.CueID == "" || cue.License == "" || cue.SHA256 == "" {
				t.Fatalf("template %s audio cue missing provenance: %+v", ts.TemplateID, cue)
			}
		}
		for _, am := range ts.AssetManifest {
			if am.AssetID == "" || am.License == "" || am.SHA256 == "" {
				t.Fatalf("template %s asset manifest entry missing license/sha256: %+v", ts.TemplateID, am)
			}
		}
	}
}

func TestT1TemplatesAllParameterVariantsDeterministicAndValid(t *testing.T) {
	matrix := buildT1VariantMatrix()
	exportDir := strings.TrimSpace(os.Getenv("CANVLOOM_T1_EXPORT_DIR"))

	for tplID, variants := range matrix {
		for variantName, params := range variants {
			t.Run(tplID+"/"+variantName, func(t *testing.T) {
				res1, err := RenderTemplate(tplID, params)
				if err != nil {
					t.Fatalf("RenderTemplate failed: %v", err)
				}
				res2, err := RenderTemplate(tplID, params)
				if err != nil {
					t.Fatalf("RenderTemplate second pass failed: %v", err)
				}
				if res1.HTMLSHA256 != res2.HTMLSHA256 {
					t.Fatalf("non-deterministic HTML output for %s/%s", tplID, variantName)
				}
				if err := res1.Spec.Validate(); err != nil {
					t.Fatalf("MotionSpec validation failed: %v", err)
				}
				tech := critic.RunTechnicalCheck(res1.HTML, res1.Spec)
				if !tech.Passed {
					t.Fatalf("technical hard-gate failed: %+v", tech)
				}
				bindRep := critic.AuditHTMLObjectBindings(res1.HTML, res1.Spec)
				if bindRep == nil || bindRep.EditableObjectCount < 4 {
					t.Fatalf("expected >=4 verified editable object bindings, got %+v", bindRep)
				}
				// Verify zero external URLs (only standard W3C SVG xmlns allowed)
				stripped := strings.ReplaceAll(res1.HTML, "http://www.w3.org/2000/svg", "")
				if strings.Contains(stripped, "http://") || strings.Contains(stripped, "https://") {
					t.Fatalf("template HTML must not reference external URLs")
				}
				// Verify missing optional asset fallback
				if variantName == "missing_optional_asset" && !res1.FallbackUsed {
					t.Fatalf("expected FallbackUsed=true when optional asset omitted")
				}
				// Verify overlong text clamped cleanly
				if variantName == "overlong_text" {
					for k, v := range res1.ResolvedParams {
						if k == "keywords" {
							continue
						}
						if utf8.RuneCountInString(v) > 52 {
							t.Fatalf("param %q was not clamped within maxChars: len=%d val=%q", k, utf8.RuneCountInString(v), v)
						}
					}
				}
				// Verify 9:16 portrait dimensions
				if variantName == "portrait_9_16" && (res1.Width != 540 || res1.Height != 960) {
					t.Fatalf("expected 540x960 for 9:16, got %dx%d", res1.Width, res1.Height)
				}

				if exportDir != "" {
					outDir := filepath.Join(exportDir, tplID)
					_ = os.MkdirAll(outDir, 0o755)
					_ = os.WriteFile(filepath.Join(outDir, variantName+".html"), []byte(res1.HTML), 0o644)
					metaBytes, _ := json.MarshalIndent(map[string]any{
						"templateId":      res1.TemplateID,
						"templateVersion": res1.TemplateVer,
						"variant":         variantName,
						"aspectRatio":     res1.AspectRatio,
						"width":           res1.Width,
						"height":          res1.Height,
						"seed":            res1.Seed,
						"htmlSha256":      res1.HTMLSHA256,
						"fallbackUsed":    res1.FallbackUsed,
						"audioPlan":       res1.AudioPlan,
						"assetManifest":   res1.AssetManifest,
						"resolvedParams":  res1.ResolvedParams,
					}, "", "  ")
					_ = os.WriteFile(filepath.Join(outDir, variantName+".json"), metaBytes, 0o644)
				}
			})
		}
	}
}

func TestT2RegistryValidationGovernanceStrictCSPAndAudio(t *testing.T) {
	reg := DefaultRegistry()

	// 1. Unknown template rejected with structured error
	_, err := reg.ResolveTemplateInstance("tpl-nonexistent-999", RenderParams{}, nil)
	if err == nil || !strings.Contains(err.Error(), "unknown_template") {
		t.Fatalf("expected unknown_template error, got %v", err)
	}

	// 2. Unsupported aspect ratio rejected
	_, err = reg.ResolveTemplateInstance(TemplateIDNewYearCodeRainFireworks, RenderParams{AspectRatio: "21:9"}, nil)
	if err == nil || !strings.Contains(err.Error(), "unsupported_aspect_ratio") {
		t.Fatalf("expected unsupported_aspect_ratio error, got %v", err)
	}

	// 3. External URL in asset slot rejected before rendering
	_, err = reg.ResolveTemplateInstance(TemplateIDNewYearCodeRainFireworks, RenderParams{
		AssetSlots: map[string]string{"logoUrl": "https://evil.invalid/logo.png"},
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "external_asset_forbidden") {
		t.Fatalf("expected external_asset_forbidden error, got %v", err)
	}

	// 4. Strict CSP meta tag actually injected & EnforceStrictCSP rejects external links
	res, err := reg.ResolveTemplateInstance(TemplateIDNewYearCodeRainFireworks, RenderParams{}, nil)
	if err != nil {
		t.Fatalf("resolve default failed: %v", err)
	}
	if !res.StrictCSPEnabled || !strings.Contains(res.HTML, "Content-Security-Policy") {
		t.Fatalf("expected real Strict CSP meta tag in rendered HTML")
	}
	if res.AudioPlan.BGMSlot.PlaceholderKind != "licensed_asset" || res.AudioPlan.BGMSlot.License != "MIT" || res.AudioPlan.BGMSlot.SHA256 == "" {
		t.Fatalf("expected original MIT licensed_asset audio plan with SHA-256: %+v", res.AudioPlan)
	}
	if _, cspErr := EnforceStrictCSP(`<html><head></head><body><img src="https://cdn.example.com/a.png"/></body></html>`); cspErr == nil {
		t.Fatalf("expected EnforceStrictCSP to reject external network URL")
	}

	// 5. Asset governance verifier: fail-closed on rejected asset -> fallback emblem used & 0 authorizedAssets
	failVerifier := func(slotID, assetID string) (*VerifiedAssetEvidence, error) {
		return &VerifiedAssetEvidence{AssetID: assetID, UsageClass: "reference_only", Verified: true}, nil
	}
	resFail, err := reg.ResolveTemplateInstance(TemplateIDSeasideBirthdayPostcard, RenderParams{
		AssetSlots: map[string]string{"photoUrl": "/api/v1/assets/ast-ref-only/content"},
	}, failVerifier)
	if err != nil {
		t.Fatalf("fail-closed governance should degrade to fallback cleanly, got error: %v", err)
	}
	if !resFail.FallbackUsed || len(resFail.AuthorizedAssets) != 0 || len(resFail.DegradedReasons) == 0 {
		t.Fatalf("expected fail-closed fallback & degradedReasons, got fallback=%t auth=%d degraded=%v", resFail.FallbackUsed, len(resFail.AuthorizedAssets), resFail.DegradedReasons)
	}

	// 6. Verified production_asset enters AuthorizedAssets & Spec.AssetManifest
	okVerifier := func(slotID, assetID string) (*VerifiedAssetEvidence, error) {
		return &VerifiedAssetEvidence{
			AssetID: assetID, URL: "/api/v1/assets/" + assetID + "/content",
			MimeType: "image/png", SHA256: "abc123", UsageClass: "production_asset",
			OriginKind: "user_upload", License: "CC0-1.0", Verified: true,
		}, nil
	}
	resOK, err := reg.ResolveTemplateInstance(TemplateIDSeasideBirthdayPostcard, RenderParams{
		AssetSlots: map[string]string{"photoUrl": "/api/v1/assets/ast-verified-1/content"},
	}, okVerifier)
	if err != nil {
		t.Fatalf("verified production_asset failed: %v", err)
	}
	if resOK.FallbackUsed || len(resOK.AuthorizedAssets) != 1 || !resOK.AuthorizedAssets[0].AuthorizedForProduction {
		t.Fatalf("expected verified production_asset in AuthorizedAssets, got fallback=%t auth=%+v", resOK.FallbackUsed, resOK.AuthorizedAssets)
	}

	// 7. Audio plan timing, duplicate assetId, fade, & misleading fixture license validation
	badPlan := NewYearCodeRainFireworksSpec().AudioPlan
	badPlan.SFXCues[0].TimeSec = 99.0
	if err := ValidateAudioPlan(badPlan, 10.0); err == nil {
		t.Fatalf("expected ValidateAudioPlan to reject out-of-range cue timeSec")
	}

	dupPlan := NewYearCodeRainFireworksSpec().AudioPlan
	dupPlan.SFXCues[0].AssetID = dupPlan.BGMSlot.AssetID
	if err := ValidateAudioPlan(dupPlan, 10.0); err == nil || !strings.Contains(err.Error(), "duplicate_audio_asset_id") {
		t.Fatalf("expected duplicate_audio_asset_id error, got %v", err)
	}

	overFadePlan := NewYearCodeRainFireworksSpec().AudioPlan
	overFadePlan.BGMSlot.FadeInSec = 6.0
	overFadePlan.BGMSlot.FadeOutSec = 6.0
	if err := ValidateAudioPlan(overFadePlan, 10.0); err == nil || !strings.Contains(err.Error(), "invalid_audio_timing") {
		t.Fatalf("expected fade duration overflow rejection, got %v", err)
	}

	overSfxPlan := NewYearCodeRainFireworksSpec().AudioPlan
	overSfxPlan.SFXCues[0].TimeSec = 9.5
	overSfxPlan.SFXCues[0].DurationSec = 1.5
	if err := ValidateAudioPlan(overSfxPlan, 10.0); err == nil || !strings.Contains(err.Error(), "invalid_audio_timing") {
		t.Fatalf("expected SFX duration overflow rejection, got %v", err)
	}

	misleadingLicPlan := NewYearCodeRainFireworksSpec().AudioPlan
	misleadingLicPlan.BGMSlot.PlaceholderKind = "synthetic_test_tone"
	misleadingLicPlan.BGMSlot.License = "Commercial-Pro-Licensed"
	if err := ValidateAudioPlan(misleadingLicPlan, 20.0); err == nil || !strings.Contains(err.Error(), "misleading_audio_fixture_license") {
		t.Fatalf("expected misleading_audio_fixture_license rejection, got %v", err)
	}
}
